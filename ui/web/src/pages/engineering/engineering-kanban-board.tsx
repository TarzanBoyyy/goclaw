import type { EngineeringSubtask, EngineeringSubtaskStatus } from "@/types/engineering";
import { EngineeringKanbanColumn } from "./engineering-kanban-column";

interface EngineeringKanbanBoardProps {
  subtasks: EngineeringSubtask[];
  onStatusChange: (subtask: EngineeringSubtask, toStatus: EngineeringSubtaskStatus) => void;
  onCardClick?: (s: EngineeringSubtask) => void;
}

const STATUS_ORDER: EngineeringSubtaskStatus[] = [
  "DRAFT",
  "NEED_CLARIFICATION",
  "READY",
  "IN_PROGRESS",
  "IN_REVIEW",
  "QA_TESTING",
  "BLOCKED",
  "COMPLETED",
  "CANCELLED",
];

export function EngineeringKanbanBoard({ subtasks, onStatusChange, onCardClick }: EngineeringKanbanBoardProps) {
  return (
    <div className="flex h-full min-h-0 gap-3 overflow-x-auto pb-2">
      {STATUS_ORDER.map((status) => {
        const group = subtasks.filter((subtask) => subtask.status === status);
        return (
          <EngineeringKanbanColumn
            key={status}
            status={status}
            subtasks={group}
            onCardClick={onCardClick}
            onDrop={(subtaskId, toStatus) => {
              const subtask = subtasks.find((item) => item.id === subtaskId);
              if (subtask) onStatusChange(subtask, toStatus);
            }}
          />
        );
      })}
    </div>
  );
}
