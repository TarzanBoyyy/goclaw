import { useEffect, useState, type FormEvent } from "react";
import { useNavigate } from "react-router";
import { saveCredentials, wsClient, subscribeConnectionState, getConnectionState } from "../api/auth";

const KEY_LAST_ERROR = "engineering.auth.lastError";

export function LoginScreen() {
  const navigate = useNavigate();
  const [token, setToken] = useState("");
  const [userId, setUserId] = useState("");
  const [tenantHint, setTenantHint] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string>(() => {
    try { return localStorage.getItem(KEY_LAST_ERROR) ?? ""; } catch { return ""; }
  });

  useEffect(() => {
    const off = subscribeConnectionState((s) => {
      if (s === "connected") {
        try { localStorage.removeItem(KEY_LAST_ERROR); } catch { /* ignore */ }
        setSubmitting(false);
        navigate("/board", { replace: true });
      }
      if (s === "disconnected" && submitting) {
        // We tried to connect but the socket dropped → most likely auth rejection.
        setSubmitting(false);
        const msg = "Connection rejected. Check your API key and tenant slug.";
        setError(msg);
        try { localStorage.setItem(KEY_LAST_ERROR, msg); } catch { /* ignore */ }
      }
    });
    return off;
  }, [navigate, submitting]);

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault();
    if (!token.trim() || !userId.trim()) {
      setError("API key and user ID are required.");
      return;
    }
    setError("");
    saveCredentials({ token: token.trim(), userId: userId.trim(), tenantHint: tenantHint.trim() || undefined });
    setSubmitting(true);
    if (getConnectionState() !== "disconnected") {
      wsClient.disconnect();
    }
    wsClient.connect();
  };

  return (
    <div
      style={{
        minHeight: "100dvh",
        display: "grid",
        placeItems: "center",
        background: "var(--eng-bg)",
        color: "var(--eng-fg)",
        padding: 20,
      }}
    >
      <form
        onSubmit={handleSubmit}
        style={{
          width: "100%",
          maxWidth: 420,
          background: "var(--eng-surface)",
          border: "1px solid var(--eng-border)",
          borderRadius: 16,
          padding: 28,
          display: "grid",
          gap: 18,
          boxShadow: "var(--eng-shadow)",
        }}
      >
        <div>
          <h1 style={{ margin: 0, fontSize: 22 }}>Engineering Workflow</h1>
          <p style={{ margin: "6px 0 0", fontSize: 13, color: "var(--eng-muted)" }}>
            Sign in with an admin-issued API key to connect to your goclaw instance.
          </p>
        </div>

        {error ? (
          <div
            role="alert"
            style={{
              fontSize: 13,
              color: "var(--eng-red)",
              border: "1px solid color-mix(in oklch, var(--eng-red) 35%, var(--eng-border))",
              background: "color-mix(in oklch, var(--eng-red) 10%, transparent)",
              borderRadius: 10,
              padding: "10px 12px",
            }}
          >
            {error}
          </div>
        ) : null}

        <label style={fieldStyle}>
          <span style={labelStyle}>API key</span>
          <input
            type="password"
            autoComplete="off"
            value={token}
            onChange={(e) => setToken(e.target.value)}
            placeholder="paste-key-here"
            className="text-base md:text-sm"
            style={inputStyle}
            required
          />
          <span style={hintStyle}>Ask your goclaw admin to create one via <code>POST /v1/api-keys</code>.</span>
        </label>

        <label style={fieldStyle}>
          <span style={labelStyle}>User ID</span>
          <input
            type="text"
            value={userId}
            onChange={(e) => setUserId(e.target.value)}
            placeholder="alice"
            className="text-base md:text-sm"
            style={inputStyle}
            required
          />
          <span style={hintStyle}>Your goclaw user identifier (free-form text).</span>
        </label>

        <label style={fieldStyle}>
          <span style={labelStyle}>Tenant slug (optional)</span>
          <input
            type="text"
            value={tenantHint}
            onChange={(e) => setTenantHint(e.target.value)}
            placeholder="acme"
            className="text-base md:text-sm"
            style={inputStyle}
          />
          <span style={hintStyle}>Leave blank to use the master tenant.</span>
        </label>

        <button
          type="submit"
          disabled={submitting}
          style={{
            ...primaryButtonStyle,
            opacity: submitting ? 0.6 : 1,
            cursor: submitting ? "wait" : "pointer",
          }}
        >
          {submitting ? "Connecting…" : "Sign in"}
        </button>
      </form>
    </div>
  );
}

const fieldStyle: React.CSSProperties = { display: "grid", gap: 6 };
const labelStyle: React.CSSProperties = { fontSize: 12, color: "var(--eng-muted)", fontWeight: 600 };
const hintStyle: React.CSSProperties = { fontSize: 11, color: "var(--eng-subtle)" };
const inputStyle: React.CSSProperties = {
  background: "var(--eng-surface-2)",
  border: "1px solid var(--eng-border)",
  borderRadius: 10,
  padding: "10px 12px",
  color: "var(--eng-fg)",
  outline: "none",
};
const primaryButtonStyle: React.CSSProperties = {
  marginTop: 4,
  minHeight: 42,
  borderRadius: 10,
  border: "1px solid color-mix(in oklch, var(--eng-accent) 55%, var(--eng-border))",
  background: "linear-gradient(135deg, var(--eng-accent), var(--eng-accent-2))",
  color: "white",
  fontWeight: 700,
  fontSize: 14,
};
