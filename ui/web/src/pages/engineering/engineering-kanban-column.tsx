import { Plus } from "lucide-react";
import type { EngineeringSubtask, EngineeringSubtaskStatus } from "@/types/engineering";
import { EngineeringSubtaskCard } from "./engineering-subtask-card";

export function EngineeringKanbanColumn({
  status,
  subtasks,
}: {
  status: EngineeringSubtaskStatus;
  subtasks: EngineeringSubtask[];
}) {
  return (
    <section className="engineering-panel flex h-full w-[280px] shrink-0 flex-col rounded-[26px] border border-white/8 bg-[linear-gradient(180deg,rgba(14,20,33,0.84),rgba(10,14,24,0.92))] p-3">
      <div className="mb-3 flex items-center justify-between gap-2 px-1">
        <div>
          <div className="text-[11px] uppercase tracking-[0.16em] text-[var(--eng-muted)]">{status.replace(/_/g, " ")}</div>
          <div className="mt-1 text-sm font-medium text-[var(--eng-text)]">{subtasks.length} items</div>
        </div>
        <button type="button" className="rounded-xl border border-white/8 bg-white/5 p-2 text-[var(--eng-muted)] transition-colors hover:bg-white/8 hover:text-[var(--eng-text)]">
          <Plus className="h-4 w-4" />
        </button>
      </div>
      <div className="space-y-3 overflow-y-auto pr-1">
        {subtasks.map((subtask) => (
          <EngineeringSubtaskCard key={subtask.id} subtask={subtask} />
        ))}
      </div>
    </section>
  );
}
