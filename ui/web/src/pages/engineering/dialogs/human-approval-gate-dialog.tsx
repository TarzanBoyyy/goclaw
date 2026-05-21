import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import type { EngineeringGate } from "@/types/engineering";

export function HumanApprovalGateDialog({
  open,
  onOpenChange,
  gate,
}: {
  open: boolean;
  onOpenChange: (next: boolean) => void;
  gate: EngineeringGate | null;
}) {
  if (!gate) return null;
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="engineering-modal max-w-xl border-white/10 bg-[var(--eng-panel)] text-[var(--eng-text)]">
        <DialogHeader>
          <DialogTitle className="text-xl">{gate.label}</DialogTitle>
        </DialogHeader>
        <div className="space-y-3 text-sm text-[var(--eng-muted)]">
          <p>Current status: {gate.currentStatus}</p>
          <p>New status: {gate.nextStatus}</p>
          <p>Next READY subtask: {gate.nextSubtaskLabel}</p>
          <p>Actor recorded as USER. Aggregator will run. Parent task status may change.</p>
          <p className="text-amber-200">Agents cannot set COMPLETED directly.</p>
        </div>
        <div className="flex justify-end gap-2">
          <Button variant="ghost" onClick={() => onOpenChange(false)}>Cancel</Button>
          <Button className="rounded-xl bg-cyan-300 text-slate-950 hover:bg-cyan-200">Confirm Approval</Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
