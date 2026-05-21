import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export function AddRepoLinkDialog({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (next: boolean) => void;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="engineering-modal max-w-2xl border-white/10 bg-[var(--eng-panel)] text-[var(--eng-text)]">
        <DialogHeader>
          <DialogTitle className="text-xl">Add Repo / PR Link</DialogTitle>
        </DialogHeader>
        <div className="grid gap-4 md:grid-cols-2">
          <Input placeholder="Repository name" className="border-white/8 bg-white/5 text-[var(--eng-text)]" />
          <Input placeholder="URL" className="border-white/8 bg-white/5 text-[var(--eng-text)]" />
          <Input placeholder="Branch" className="border-white/8 bg-white/5 text-[var(--eng-text)]" />
          <Input placeholder="PR number or Commit SHA" className="border-white/8 bg-white/5 text-[var(--eng-text)]" />
        </div>
        <div className="rounded-2xl border border-white/8 bg-black/10 p-4 text-sm text-[var(--eng-muted)]">
          Enrichment preview: PR state, CI state, review state, author, changed files, additions/deletions
        </div>
        <div className="flex justify-end gap-2">
          <Button variant="ghost" onClick={() => onOpenChange(false)}>Cancel</Button>
          <Button className="rounded-xl bg-cyan-300 text-slate-950 hover:bg-cyan-200">Attach Link</Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
