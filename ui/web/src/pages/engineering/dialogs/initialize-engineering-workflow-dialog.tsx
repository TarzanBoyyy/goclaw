import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

export function InitializeEngineeringWorkflowDialog({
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
          <DialogTitle className="text-xl">Initialize Engineering Workflow</DialogTitle>
        </DialogHeader>
        <div className="grid gap-4 md:grid-cols-2">
          <label className="space-y-2 text-sm">
            <span className="text-[var(--eng-muted)]">Parent task</span>
            <Select defaultValue="WF-108">
              <SelectTrigger className="w-full border-white/8 bg-white/5 text-[var(--eng-text)]"><SelectValue /></SelectTrigger>
              <SelectContent><SelectItem value="WF-108">WF-108 Workflow engine orchestrator</SelectItem></SelectContent>
            </Select>
          </label>
          <label className="space-y-2 text-sm">
            <span className="text-[var(--eng-muted)]">Template</span>
            <Select defaultValue="fullstack">
              <SelectTrigger className="w-full border-white/8 bg-white/5 text-[var(--eng-text)]"><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="fullstack">Fullstack</SelectItem>
                <SelectItem value="backend">Backend</SelectItem>
                <SelectItem value="frontend">Frontend</SelectItem>
                <SelectItem value="general">General</SelectItem>
              </SelectContent>
            </Select>
          </label>
        </div>
        <div className="rounded-2xl border border-white/8 bg-black/10 p-4 text-sm text-[var(--eng-muted)]">
          Fullstack preview: PM Analysis {"->"} Architecture {"->"} Backend Implementation {"->"} Frontend Implementation {"->"} Code Review {"->"} QA Testing {"->"} Deploy
        </div>
        <div className="flex justify-end gap-2">
          <Button variant="ghost" onClick={() => onOpenChange(false)}>Cancel</Button>
          <Button className="rounded-xl bg-cyan-300 text-slate-950 hover:bg-cyan-200">Initialize Workflow</Button>
        </div>
      </DialogContent>
    </Dialog>
  );
}
