// Auth credential persistence + a singleton WS client tied to those credentials.
//
// The engineering app accepts an admin-issued API key plus an optional tenant slug
// at the login screen, persists both in localStorage, and reuses them to open the
// goclaw WebSocket session via the existing `connect` handshake.

import { WsClient, type AuthCredentials, type ConnectionState, type ConnectResponse } from "./ws-client";

const KEY_API_KEY = "engineering.auth.apiKey";
const KEY_USER_ID = "engineering.auth.userId";
const KEY_TENANT_SLUG = "engineering.auth.tenantSlug";

export function loadCredentials(): AuthCredentials | null {
  try {
    const token = localStorage.getItem(KEY_API_KEY) ?? "";
    const userId = localStorage.getItem(KEY_USER_ID) ?? "";
    const tenantHint = localStorage.getItem(KEY_TENANT_SLUG) ?? "";
    if (!token || !userId) return null;
    return { token, userId, tenantHint };
  } catch {
    return null;
  }
}

export function saveCredentials(creds: AuthCredentials): void {
  localStorage.setItem(KEY_API_KEY, creds.token);
  localStorage.setItem(KEY_USER_ID, creds.userId);
  localStorage.setItem(KEY_TENANT_SLUG, creds.tenantHint ?? "");
}

export function clearCredentials(): void {
  localStorage.removeItem(KEY_API_KEY);
  localStorage.removeItem(KEY_USER_ID);
  localStorage.removeItem(KEY_TENANT_SLUG);
}

export type { AuthCredentials, ConnectionState, ConnectResponse };

// --- Singleton client wired against same-origin /ws path ---

const WS_PATH = "/ws";
let stateListeners = new Set<(s: ConnectionState) => void>();
let currentState: ConnectionState = "disconnected";
let authFailureListeners = new Set<() => void>();

function notifyState(s: ConnectionState): void {
  currentState = s;
  for (const fn of stateListeners) {
    try { fn(s); } catch { /* ignore */ }
  }
}

function notifyAuthFailure(): void {
  for (const fn of authFailureListeners) {
    try { fn(); } catch { /* ignore */ }
  }
}

export const wsClient = new WsClient(
  WS_PATH,
  loadCredentials,
  notifyState,
);

wsClient.onAuthFailure = notifyAuthFailure;

export function getConnectionState(): ConnectionState {
  return currentState;
}

export function subscribeConnectionState(listener: (s: ConnectionState) => void): () => void {
  stateListeners.add(listener);
  return () => { stateListeners.delete(listener); };
}

export function subscribeAuthFailure(listener: () => void): () => void {
  authFailureListeners.add(listener);
  return () => { authFailureListeners.delete(listener); };
}

/** Eagerly connect using whatever creds are in localStorage. Idempotent. */
export function connectIfCredentialed(): void {
  if (currentState === "connecting" || currentState === "connected") return;
  if (!loadCredentials()) return;
  wsClient.connect();
}
