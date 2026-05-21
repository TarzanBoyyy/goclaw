import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";

export function RequestClarificationDialog({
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
          <DialogTitle className="text-xl">Request Clarification</DialogTitle>
        </DialogHeader>
        <div className="grid gap-4">
          <Input placeholder="Clarification title" className="border-white/8 bg-white/5 text-[var(--eng-text)]" />
          <Textarea placeholder="Clarification details" className="min-h-32 border-white/8 bg-white/5 text-[var(--eng-text)]" />
          <div className="rounded-2xl border border-amber-400/20 bg-amber-400/8 p-3 text-sm text-amber-100">
            Preview: status becomes NEED_CLARIFICATION, comment type becomes CLARIFICATION, and a history row is recorded.
          </div>
        </div>
        <div className="flex justify-end gap-2">
          <Button variant="ghost" onClick={() => onOpenChange(false)}>Cancel</Button>
          <Button className="rounded-xl bg-amber-300 text-slate-950 hover:bg-amber-200">Submit Request</Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
