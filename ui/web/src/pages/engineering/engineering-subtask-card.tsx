import { memo } from "react";
import { useTranslation } from "react-i18next";
import { GitBranch } from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { StatusChip } from "@/components/ui/status-chip";
import { IdLabel } from "@/components/ui/id-label";
import { formatRelativeTime } from "@/lib/format";
import { cn } from "@/lib/utils";
import { CIDot } from "./ci-dot";
import type { EngineeringSubtask, EngineeringSubtaskStatus } from "@/types/engineering";

// Left-border accent per status — gives instant visual scanning like Linear
const STATUS_BORDER: Record<EngineeringSubtaskStatus, string> = {
  DRAFT:              "border-l-slate-400/60",
  NEED_CLARIFICATION: "border-l-sky-400",
  READY:              "border-l-cyan-400",
  IN_PROGRESS:        "border-l-blue-500",
  IN_REVIEW:          "border-l-violet-500",
  QA_TESTING:         "border-l-amber-500",
  BLOCKED:            "border-l-red-500",
  COMPLETED:          "border-l-emerald-500",
  CANCELLED:          "border-l-zinc-400/40",
};

interface EngineeringSubtaskCardProps {
  subtask: EngineeringSubtask;
  onClick?: () => void;
}

export const EngineeringSubtaskCard = memo(function EngineeringSubtaskCard({ subtask, onClick }: EngineeringSubtaskCardProps) {
  const { t } = useTranslation("engineering");
  const hasPR = (subtask.repoLinks ?? []).some((link) => link.linkType === "pr");
  const prLink = (subtask.repoLinks ?? []).find((link) => link.linkType === "pr");
  const ciState = (prLink as any)?.enrichment?.ciState;
  const ownerLabel = [subtask.ownerEmoji, subtask.ownerDisplayName].filter(Boolean).join(" ").trim();
  const borderClass = STATUS_BORDER[subtask.status] ?? "border-l-muted-foreground/20";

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
        "group flex w-full cursor-grab flex-col gap-2 rounded-lg border border-l-2 bg-card p-3 text-left shadow-sm",
        "transition-all hover:border-primary/30 hover:shadow-md active:cursor-grabbing active:scale-[0.98]",
        "focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/50",
        borderClass,
      )}
    >
      {/* Top row: identifier + type badge */}
      <div className="flex items-center gap-1.5">
        {subtask.parentTask?.identifier && (
          <IdLabel>{subtask.parentTask.identifier}</IdLabel>
        )}
        <Badge variant="outline" className="ml-auto h-4 px-1.5 text-[10px]">
          {t(`types.${subtask.subtaskType}`, { defaultValue: subtask.subtaskType.replace(/_/g, " ") })}
        </Badge>
      </div>

      {/* Title */}
      <p className="line-clamp-2 text-sm font-medium leading-snug text-foreground">
        {subtask.title}
      </p>

      {/* Status chip */}
      <StatusChip
        status={subtask.status}
        label={t(`status.${subtask.status}`, { defaultValue: subtask.status })}
      />

      {/* Blocked reason */}
      {subtask.status === "BLOCKED" && subtask.blockedReason && (
        <div className="rounded-md border border-red-200 bg-red-50 px-2 py-1 text-xs text-red-700 dark:border-red-900/40 dark:bg-red-950/30 dark:text-red-400">
          {subtask.blockedReason}
        </div>
      )}

      {/* Bottom row: owner + indicators + time */}
      <div className="flex items-center gap-2 text-[11px] text-muted-foreground">
        {ownerLabel && (
          <span className="truncate">{ownerLabel}</span>
        )}
        <span className="ml-auto flex shrink-0 items-center gap-1.5">
          {hasPR && <GitBranch className="h-3 w-3" />}
          {ciState && <CIDot state={ciState} />}
          {subtask.updatedAt && (
            <span className="tabular-nums">{formatRelativeTime(subtask.updatedAt)}</span>
          )}
        </span>
      </div>
    </button>
  );
});
