import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";

export function EngineeringSubtaskDialog({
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
          <DialogTitle className="text-xl">Create Engineering Subtask</DialogTitle>
        </DialogHeader>
        <div className="grid gap-4">
          <Input placeholder="Subtask title" className="border-white/8 bg-white/5 text-[var(--eng-text)]" />
          <Textarea placeholder="Description" className="min-h-32 border-white/8 bg-white/5 text-[var(--eng-text)]" />
        </div>
        <div className="flex justify-end gap-2">
          <Button variant="ghost" onClick={() => onOpenChange(false)}>Cancel</Button>
          <Button className="rounded-xl bg-cyan-300 text-slate-950 hover:bg-cyan-200">Save Subtask</Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
