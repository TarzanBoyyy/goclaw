import { memo } from "react";
import { useTranslation } from "react-i18next";
import { GitBranch } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { formatRelativeTime } from "@/lib/format";
import { cn } from "@/lib/utils";
import type { EngineeringSubtask, EngineeringSubtaskStatus } from "@/types/engineering";

interface EngineeringSubtaskCardProps {
  subtask: EngineeringSubtask;
  onClick?: () => void;
}

const STATUS_BADGE_CLASS: Record<EngineeringSubtaskStatus, string> = {
  DRAFT: "bg-slate-500/15 text-slate-700 border-slate-500/25 dark:text-slate-300",
  NEED_CLARIFICATION: "bg-sky-500/15 text-sky-700 border-sky-500/25 dark:text-sky-300",
  READY: "bg-emerald-500/15 text-emerald-700 border-emerald-500/25 dark:text-emerald-300",
  IN_PROGRESS: "bg-blue-500/15 text-blue-700 border-blue-500/25 dark:text-blue-300",
  IN_REVIEW: "bg-violet-500/15 text-violet-700 border-violet-500/25 dark:text-violet-300",
  QA_TESTING: "bg-amber-500/15 text-amber-700 border-amber-500/25 dark:text-amber-300",
  BLOCKED: "bg-red-500/15 text-red-700 border-red-500/25 dark:text-red-300",
  COMPLETED: "bg-emerald-500/15 text-emerald-700 border-emerald-500/25 dark:text-emerald-300",
  CANCELLED: "bg-zinc-500/15 text-zinc-700 border-zinc-500/25 dark:text-zinc-300",
};

function prettify(value: string): string {
  return value
    .split("_")
    .map((part) => part.charAt(0).toUpperCase() + part.slice(1))
    .join(" ");
}

export const EngineeringSubtaskCard = memo(function EngineeringSubtaskCard({ subtask, onClick }: EngineeringSubtaskCardProps) {
  const { t } = useTranslation("engineering");
  const hasPR = (subtask.repoLinks ?? []).some((link) => link.linkType === "pr");
  const ownerLabel = [subtask.ownerEmoji, subtask.ownerDisplayName].filter(Boolean).join(" ").trim();

  return (
    <button
      type="button"
      draggable
      onClick={onClick}
      onDragStart={(event) => {
        event.dataTransfer.effectAllowed = "move";
        event.dataTransfer.setData("application/json", JSON.stringify({ subtaskId: subtask.id }));
      }}
      className={cn(
        "group flex w-full cursor-grab flex-col gap-2 rounded-lg border bg-card p-3 text-left shadow-sm transition hover:border-primary/40 hover:shadow-md active:cursor-grabbing",
        onClick && "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50",
      )}
    >
      <div className="flex items-start gap-2">
        <div className="min-w-0 flex-1 space-y-1">
          {subtask.parentTask?.identifier && (
            <div className="truncate text-[11px] uppercase tracking-wide text-muted-foreground">
              {subtask.parentTask.identifier}
            </div>
          )}
          <div className="line-clamp-2 text-sm font-medium text-foreground">
            {subtask.title}
          </div>
        </div>
        {hasPR && <GitBranch className="mt-0.5 h-4 w-4 shrink-0 text-muted-foreground" />}
      </div>

      <div className="flex flex-wrap items-center gap-1.5">
        <Badge variant="outline" className="text-2xs">
          {t(`types.${subtask.subtaskType}`, { defaultValue: prettify(subtask.subtaskType) })}
        </Badge>
        <Badge variant="outline" className={cn("text-2xs", STATUS_BADGE_CLASS[subtask.status])}>
          {t(`status.${subtask.status}`, { defaultValue: prettify(subtask.status) })}
        </Badge>
      </div>

      {ownerLabel && (
        <div className="truncate text-xs text-muted-foreground">
          {ownerLabel}
        </div>
      )}

      {subtask.status === "BLOCKED" && subtask.blockedReason && (
        <div className="line-clamp-2 rounded-md bg-destructive/5 px-2 py-1 text-xs text-muted-foreground">
          {subtask.blockedReason}
        </div>
      )}

      <div className="mt-auto flex items-center justify-between gap-2 text-[11px] text-muted-foreground">
        <span className="truncate">{formatRelativeTime(subtask.updatedAt)}</span>
        {subtask.sortOrder != null && <span className="shrink-0">#{subtask.sortOrder}</span>}
      </div>
    </button>
  );
});
