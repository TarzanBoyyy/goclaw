import type { DriveDocumentSummary } from "@/types/integrations";
import { IntegrationStatusBadge } from "../integration-status-badge";

export function DriveDocCard({
  document,
  onOpen,
}: {
  document: DriveDocumentSummary;
  onOpen: () => void;
}) {
  return (
    <button type="button" onClick={onOpen} className="w-full rounded-[24px] border border-white/8 bg-black/10 p-4 text-left transition-colors hover:bg-white/6">
      <div className="flex items-start justify-between gap-3">
        <div>
          <div className="text-base font-medium text-[var(--eng-text)]">{document.title}</div>
          <div className="mt-1 text-sm text-[var(--eng-muted)]">{document.ownerEmail}</div>
        </div>
        <IntegrationStatusBadge status={document.syncStatus === "connected" ? "healthy" : document.syncStatus === "stale" ? "warning" : "error"} />
      </div>
      <div className="mt-4 text-xs text-[var(--eng-muted)]">
        Last synced {new Date(document.lastSyncedAt).toLocaleTimeString()} · {document.mimeType}
      </div>
    </button>
  );
}
