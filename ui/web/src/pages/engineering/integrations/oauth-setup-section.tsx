import { Button } from "@/components/ui/button";
import type { OAuthConnectionState } from "@/types/integrations";
import { IntegrationStatusBadge } from "../integration-status-badge";

export function OAuthSetupSection({ connections }: { connections: OAuthConnectionState[] }) {
  return (
    <div className="grid gap-4 md:grid-cols-2">
      {connections.map((connection) => (
        <div key={connection.provider} className="rounded-[24px] border border-white/8 bg-black/10 p-4">
          <div className="flex items-start justify-between gap-3">
            <div>
              <div className="text-sm font-medium text-[var(--eng-text)]">{connection.provider === "github" ? "GitHub Access" : "Google Drive Access"}</div>
              <div className="mt-1 text-sm text-[var(--eng-muted)]">{connection.accountLabel ?? "No account connected"}</div>
            </div>
            <IntegrationStatusBadge status={connection.connected ? "healthy" : "disconnected"} />
          </div>
          <div className="mt-4 flex gap-2">
            <Button variant="outline" className="border-white/8 bg-white/5 text-[var(--eng-text)] hover:bg-white/8">Reconnect</Button>
            <Button variant="ghost">Revoke</Button>
          </div>
        </div>
      ))}
    </div>
  );
}
