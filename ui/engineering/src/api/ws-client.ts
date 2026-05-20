import { ApiError } from "./errors";
import type { ErrorShape, EventFrame, ResponseFrame } from "./protocol";
import { PROTOCOL_VERSION } from "./protocol";

type EventListener = (payload: unknown) => void;

interface PendingRequest {
  resolve: (payload: unknown) => void;
  reject: (error: ApiError) => void;
  timeout: ReturnType<typeof setTimeout>;
}

export type ConnectionState = "disconnected" | "connecting" | "connected";

export interface ConnectResponse {
  protocol?: number;
  role?: "owner" | "admin" | "operator" | "viewer";
  user_id?: string;
  tenant_id?: string;
  tenant_name?: string;
  tenant_slug?: string;
  is_owner?: boolean;
  is_master_scope?: boolean;
  edition?: "standard" | "lite";
  server?: { name?: string; version?: string };
}

export interface AuthCredentials {
  token: string;
  userId: string;
  tenantHint?: string;
}

let nextRequestId = 0;
function generateId(): string {
  nextRequestId += 1;
  return `req-${Date.now()}-${nextRequestId}`;
}

export class WsClient {
  private ws: WebSocket | null = null;
  private pending = new Map<string, PendingRequest>();
  private eventListeners = new Map<string, Set<EventListener>>();
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private reconnectAttempts = 0;
  private authenticated = false;
  private intentionalClose = false;
  private connectGeneration = 0;

  /** Server-assigned identity from connect response. Read-only after authenticate(). */
  identity: ConnectResponse = {};

  private readonly maxReconnectDelay = 30_000;
  private readonly baseReconnectDelay = 1_000;
  private readonly defaultTimeout = 30_000;

  /** Fired when the server rejects authentication (bad token, revoked tenant). */
  onAuthFailure: (() => void) | null = null;

  constructor(
    private url: string,
    private getCredentials: () => AuthCredentials | null,
    private onStateChange: (state: ConnectionState) => void,
  ) {}

  connect(): void {
    if (this.ws) return;
    const creds = this.getCredentials();
    if (!creds || !creds.token) {
      this.onStateChange("disconnected");
      return;
    }

    this.intentionalClose = false;
    this.onStateChange("connecting");

    const wsUrl = this.buildWsUrl();
    const socket = new WebSocket(wsUrl);
    const generation = ++this.connectGeneration;
    this.ws = socket;

    socket.onopen = () => {
      if (this.ws !== socket) return;
      this.reconnectAttempts = 0;
      this.authenticate(generation, creds);
    };

    socket.onmessage = (event) => {
      this.handleMessage(event.data as string);
    };

    socket.onclose = () => {
      if (this.ws !== socket) return;
      this.ws = null;
      this.authenticated = false;
      this.onStateChange("disconnected");
      this.rejectAllPending("Connection closed");
      if (!this.intentionalClose) this.scheduleReconnect();
    };

    socket.onerror = () => {
      // onclose will fire after onerror.
    };
  }

  disconnect(): void {
    this.intentionalClose = true;
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    if (this.ws) {
      const socket = this.ws;
      this.ws = null;
      socket.close();
    }
    this.authenticated = false;
    this.identity = {};
    this.rejectAllPending("Disconnected");
    this.onStateChange("disconnected");
  }

  get isConnected(): boolean {
    return this.authenticated && this.ws?.readyState === WebSocket.OPEN;
  }

  async call<T = unknown>(
    method: string,
    params?: Record<string, unknown>,
    timeoutMs?: number,
  ): Promise<T> {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      throw new ApiError("UNAVAILABLE", "WebSocket not connected");
    }

    const id = generateId();
    const timeout = timeoutMs ?? this.defaultTimeout;

    return new Promise<T>((resolve, reject) => {
      const timer = setTimeout(() => {
        this.pending.delete(id);
        reject(new ApiError("AGENT_TIMEOUT", `${method} timed out after ${timeout}ms`));
      }, timeout);

      this.pending.set(id, {
        resolve: resolve as (p: unknown) => void,
        reject,
        timeout: timer,
      });

      this.ws!.send(JSON.stringify({ type: "req", id, method, params }));
    });
  }

  on(event: string, listener: EventListener): () => void {
    let listeners = this.eventListeners.get(event);
    if (!listeners) {
      listeners = new Set();
      this.eventListeners.set(event, listeners);
    }
    listeners.add(listener);
    return () => {
      listeners!.delete(listener);
      if (listeners!.size === 0) this.eventListeners.delete(event);
    };
  }

  private buildWsUrl(): string {
    if (this.url.startsWith("ws://") || this.url.startsWith("wss://")) return this.url;
    const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
    const host = window.location.host;
    return `${proto}//${host}${this.url}`;
  }

  private async authenticate(generation: number, creds: AuthCredentials): Promise<void> {
    try {
      const res = await this.call<ConnectResponse>("connect", {
        token: creds.token,
        user_id: creds.userId,
        tenant_hint: creds.tenantHint ?? "",
        protocolVersion: PROTOCOL_VERSION,
      });
      if (this.connectGeneration !== generation) return;

      // Server accepted the WS but downgraded to viewer → token is invalid.
      if (creds.token && res?.role === "viewer") {
        this.intentionalClose = true;
        this.ws?.close();
        this.onAuthFailure?.();
        return;
      }

      this.authenticated = true;
      this.identity = res ?? {};
      this.onStateChange("connected");
    } catch (e) {
      if (this.connectGeneration !== generation) return;
      if (e instanceof ApiError && e.code === "TENANT_ACCESS_REVOKED") {
        this.intentionalClose = true;
        this.ws?.close();
        this.onAuthFailure?.();
        return;
      }
      this.intentionalClose = true;
      this.ws?.close();
    }
  }

  private handleMessage(data: string): void {
    let frame: { type: string };
    try {
      frame = JSON.parse(data);
    } catch {
      return;
    }
    if (frame.type === "res") this.handleResponse(frame as ResponseFrame);
    else if (frame.type === "event") this.handleEvent(frame as EventFrame);
  }

  private handleResponse(frame: ResponseFrame): void {
    const pending = this.pending.get(frame.id);
    if (!pending) return;
    this.pending.delete(frame.id);
    clearTimeout(pending.timeout);

    if (frame.ok) {
      pending.resolve(frame.payload);
    } else {
      const err = frame.error as ErrorShape;
      if (err.code === "TENANT_ACCESS_REVOKED") {
        this.onAuthFailure?.();
      }
      pending.reject(new ApiError(err.code, err.message, err.details, err.retryable));
    }
  }

  private handleEvent(frame: EventFrame): void {
    const targeted = this.eventListeners.get(frame.event);
    if (targeted) {
      for (const fn of targeted) {
        try { fn(frame.payload); } catch { /* one bad listener doesn't kill the others */ }
      }
    }
    const wildcard = this.eventListeners.get("*");
    if (wildcard) {
      for (const fn of wildcard) {
        try { fn({ event: frame.event, payload: frame.payload }); } catch { /* ignore */ }
      }
    }
  }

  private rejectAllPending(reason: string): void {
    for (const [, req] of this.pending) {
      clearTimeout(req.timeout);
      req.reject(new ApiError("UNAVAILABLE", reason));
    }
    this.pending.clear();
  }

  private scheduleReconnect(): void {
    if (this.reconnectTimer) return;
    this.reconnectAttempts += 1;
    const delay = Math.min(
      this.baseReconnectDelay * Math.pow(2, this.reconnectAttempts),
      this.maxReconnectDelay,
    );
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      this.connect();
    }, delay);
  }
}
