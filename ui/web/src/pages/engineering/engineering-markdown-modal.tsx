import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
import type { EngineeringDocument } from "@/types/engineering";

export function EngineeringMarkdownModal({
  open,
  onClose,
  documents,
  initialDocType,
  taskId,
  onSaved,
}: {
  open: boolean;
  onClose: () => void;
  documents: EngineeringDocument[];
  initialDocType?: string;
  taskId: string;
  onSaved?: () => void;
}) {
  const active = documents.find((item) => item.docType === initialDocType) ?? documents[0];
  if (!active) return null;

  return (
    <Dialog open={open} onOpenChange={(next) => !next && onClose()}>
      <DialogContent className="engineering-modal max-h-[90vh] max-w-5xl border-white/10 bg-[var(--eng-panel)] text-[var(--eng-text)]">
        <DialogHeader>
          <DialogTitle className="text-xl">{active.title}</DialogTitle>
        </DialogHeader>
        <Tabs defaultValue={active.docType} className="min-h-0">
          <TabsList className="w-full justify-start overflow-x-auto rounded-2xl bg-white/5 p-1">
            {documents.map((doc) => (
              <TabsTrigger key={doc.id} value={doc.docType}>{doc.docType.replace(/_/g, " ")}</TabsTrigger>
            ))}
          </TabsList>
          {documents.map((doc) => (
            <TabsContent key={doc.id} value={doc.docType} className="min-h-0 pt-4">
              <div className="grid gap-4 lg:grid-cols-[1.2fr_0.8fr]">
                <div className="min-h-[420px] rounded-[24px] border border-white/8 bg-black/10 p-5">
                  <div className="prose prose-invert max-w-none whitespace-pre-wrap text-sm leading-7">{doc.contentMarkdown}</div>
                </div>
                <div className="space-y-4">
                  <Textarea value={doc.contentMarkdown} readOnly className="min-h-[300px] border-white/8 bg-white/5 text-[var(--eng-text)]" />
                  <div className="rounded-2xl border border-white/8 bg-black/10 p-4 text-sm text-[var(--eng-muted)]">
                    Task: {taskId}
                    <br />
                    Version: {doc.version}
                    <br />
                    Last updated: {new Date(doc.updatedAt).toLocaleString()}
                  </div>
                </div>
              </div>
            </TabsContent>
          ))}
        </Tabs>
        <div className="flex items-center justify-between gap-3 border-t border-white/8 pt-3 text-sm text-[var(--eng-muted)]">
          <span>Version {active.version} · Author: Workflow Agent</span>
          <div className="flex gap-2">
            <Button variant="ghost">Open in new tab</Button>
            <Button variant="ghost">Download</Button>
            <Button variant="ghost" onClick={onSaved}>Save</Button>
            <Button variant="ghost" onClick={onClose}>Close</Button>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  );
}
