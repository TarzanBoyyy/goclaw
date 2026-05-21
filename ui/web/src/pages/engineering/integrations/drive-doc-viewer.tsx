import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import type { DriveDocumentSummary } from "@/types/integrations";
import { IntegrationStatusBadge } from "../integration-status-badge";

export function DriveDocViewer({
  document,
  open,
  onOpenChange,
}: {
  document: DriveDocumentSummary | null;
  open: boolean;
  onOpenChange: (next: boolean) => void;
}) {
  if (!document) return null;

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="engineering-modal max-w-6xl border-white/10 bg-[var(--eng-panel)] text-[var(--eng-text)]">
        <DialogHeader>
          <DialogTitle className="flex items-center justify-between gap-3 text-xl">
            <span>{document.title}</span>
            <IntegrationStatusBadge status={document.syncStatus === "connected" ? "healthy" : document.syncStatus === "stale" ? "warning" : "error"} />
          </DialogTitle>
        </DialogHeader>
        <div className="grid gap-4 lg:grid-cols-[1.4fr_0.6fr]">
          <div className="flex min-h-[520px] items-center justify-center rounded-[24px] border border-white/8 bg-black/20 text-sm text-[var(--eng-muted)]">
            Google Drive iframe preview
          </div>
          <aside className="space-y-3 rounded-[24px] border border-white/8 bg-black/10 p-4 text-sm text-[var(--eng-text)]">
            <div>Title: {document.title}</div>
            <div>Drive file ID: {document.driveFileId}</div>
            <div>Owner email: {document.ownerEmail}</div>
            <div>MIME type: {document.mimeType}</div>
            <div>Drive modified: {new Date(document.driveModifiedAt).toLocaleString()}</div>
            <div>Last synced: {new Date(document.lastSyncedAt).toLocaleString()}</div>
            <div>Indexed status: {document.indexed ? "Indexed" : "Pending"}</div>
            {document.syncError ? <div className="rounded-2xl border border-red-400/10 bg-red-400/5 px-3 py-2 text-red-100">{document.syncError}</div> : null}
          </aside>
        </div>
        <div className="flex justify-end gap-2">
          <Button variant="ghost">Open in Drive</Button>
          <Button variant="ghost">Refresh Sync</Button>
          <Button variant="ghost">Copy Link</Button>
          <Button variant="ghost" onClick={() => onOpenChange(false)}>Close</Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
