import { ENGINEERING_STATUSES, type EngineeringSubtask } from "@/types/engineering";
import { EngineeringKanbanColumn } from "./engineering-kanban-column";

export function EngineeringKanbanBoard({ subtasks }: { subtasks: EngineeringSubtask[] }) {
  return (
    <div className="flex min-h-0 gap-4 overflow-x-auto pb-2">
      {ENGINEERING_STATUSES.map((status) => (
        <EngineeringKanbanColumn
          key={status}
          status={status}
          subtasks={subtasks.filter((item) => item.status === status)}
        />
      ))}
    </div>
  );
}
