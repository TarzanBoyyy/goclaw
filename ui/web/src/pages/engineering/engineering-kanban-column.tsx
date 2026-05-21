import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Badge } from "@/components/ui/badge";
import { ScrollArea } from "@/components/ui/scroll-area";
import { cn } from "@/lib/utils";
import type { EngineeringSubtask, EngineeringSubtaskStatus } from "@/types/engineering";
import { EngineeringSubtaskCard } from "./engineering-subtask-card";

interface EngineeringKanbanColumnProps {
  status: EngineeringSubtaskStatus;
  subtasks: EngineeringSubtask[];
  onCardClick?: (s: EngineeringSubtask) => void;
  onDrop?: (subtaskId: string, toStatus: EngineeringSubtaskStatus) => void;
}

const STATUS_META: Record<EngineeringSubtaskStatus, { dot: string; label: string }> = {
  DRAFT: { dot: "bg-slate-500", label: "Draft" },
  NEED_CLARIFICATION: { dot: "bg-sky-500", label: "Need clarification" },
  READY: { dot: "bg-emerald-500", label: "Ready" },
  IN_PROGRESS: { dot: "bg-blue-500", label: "In progress" },
  IN_REVIEW: { dot: "bg-violet-500", label: "In review" },
  QA_TESTING: { dot: "bg-amber-500", label: "QA testing" },
  BLOCKED: { dot: "bg-red-500", label: "Blocked" },
  COMPLETED: { dot: "bg-emerald-500", label: "Completed" },
  CANCELLED: { dot: "bg-zinc-500", label: "Cancelled" },
};

export function EngineeringKanbanColumn({ status, subtasks, onCardClick, onDrop }: EngineeringKanbanColumnProps) {
  const { t } = useTranslation("engineering");
  const meta = STATUS_META[status];
  const count = subtasks.length;
  const [isDragOver, setIsDragOver] = useState(false);

  const cards = useMemo(
    () => subtasks.map((subtask) => (
      <EngineeringSubtaskCard
        key={subtask.id}
        subtask={subtask}
        onClick={onCardClick ? () => onCardClick(subtask) : undefined}
      />
    )),
    [subtasks, onCardClick],
  );

  return (
    <section
      className={cn(
        "flex w-[280px] shrink-0 flex-col rounded-xl border bg-muted/20 transition-colors",
        isDragOver && "ring-2 ring-primary/40 bg-primary/5",
      )}
      onDragOver={(event) => { event.preventDefault(); setIsDragOver(true); }}
      onDragLeave={() => setIsDragOver(false)}
      onDrop={(event) => {
        event.preventDefault();
        setIsDragOver(false);
        if (!onDrop) return;
        const raw = event.dataTransfer.getData("application/json");
        if (!raw) return;
        try {
          const data = JSON.parse(raw) as { subtaskId?: string };
          if (data.subtaskId) onDrop(data.subtaskId, status);
        } catch {
          // ignore malformed drag payloads
        }
      }}
    >
      <header className="flex items-center gap-2 border-b px-3 py-3">
        <span className={cn("h-2.5 w-2.5 rounded-full", meta.dot)} />
        <h3 className="min-w-0 flex-1 truncate text-sm font-semibold">{t(`status.${status}`, { defaultValue: meta.label })}</h3>
        <Badge variant="secondary" className="text-2xs">
          {count}
        </Badge>
      </header>

      <ScrollArea className="min-h-0 flex-1">
        <div className="flex flex-col gap-2 p-2">
          {cards.length > 0 ? cards : (
            <div className="rounded-lg border border-dashed px-3 py-6 text-center text-xs text-muted-foreground">
              {t("emptyColumn", { defaultValue: "No subtasks" })}
            </div>
          )}
        </div>
      </ScrollArea>
    </section>
  );
}
