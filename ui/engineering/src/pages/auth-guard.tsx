import { useEffect, useState, type ReactNode } from "react";
import { Navigate } from "react-router";
import {
  connectIfCredentialed,
  getConnectionState,
  loadCredentials,
  subscribeAuthFailure,
  subscribeConnectionState,
  type ConnectionState,
} from "../api/auth";

interface AuthGuardProps {
  children: ReactNode;
}

export function AuthGuard({ children }: AuthGuardProps) {
  const [state, setState] = useState<ConnectionState>(getConnectionState());

  useEffect(() => {
    const offState = subscribeConnectionState(setState);
    const offFail = subscribeAuthFailure(() => setState("disconnected"));
    connectIfCredentialed();
    return () => { offState(); offFail(); };
  }, []);

  if (!loadCredentials()) {
    return <Navigate to="/login" replace />;
  }

  if (state === "connected") return <>{children}</>;

  return (
    <div
      style={{
        minHeight: "100dvh",
        display: "grid",
        placeItems: "center",
        background: "var(--eng-bg)",
        color: "var(--eng-muted)",
        fontSize: 14,
      }}
    >
      {state === "connecting" ? "Connecting to goclaw…" : "Connection lost. Reconnecting…"}
    </div>
  );
}
