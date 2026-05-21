import { cn } from "@/lib/utils";

type EngineeringStatus =
  | "DRAFT" | "NEED_CLARIFICATION" | "READY"
  | "IN_PROGRESS" | "IN_REVIEW" | "QA_TESTING"
  | "BLOCKED" | "COMPLETED" | "CANCELLED";

type TeamStatus =
  | "pending" | "in_progress" | "in_review" | "blocked"
  | "completed" | "failed" | "cancelled" | "stale";

type Status = EngineeringStatus | TeamStatus | string;

const STATUS_CLASSES: Record<string, string> = {
  // Engineering statuses
  DRAFT:              "border-slate-400/40 bg-slate-500/10 text-slate-600 dark:text-slate-400",
  NEED_CLARIFICATION: "border-sky-400/40 bg-sky-500/10 text-sky-700 dark:text-sky-400",
  READY:              "border-cyan-400/40 bg-cyan-500/10 text-cyan-700 dark:text-cyan-400",
  IN_PROGRESS:        "border-blue-400/40 bg-blue-500/10 text-blue-700 dark:text-blue-400",
  IN_REVIEW:          "border-violet-400/40 bg-violet-500/10 text-violet-700 dark:text-violet-400",
  QA_TESTING:         "border-amber-400/40 bg-amber-500/10 text-amber-700 dark:text-amber-400",
  BLOCKED:            "border-red-400/40 bg-red-500/10 text-red-700 dark:text-red-400",
  COMPLETED:          "border-emerald-400/40 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400",
  CANCELLED:          "border-zinc-400/30 bg-zinc-500/10 text-zinc-500 dark:text-zinc-400",
  // Team task statuses
  pending:            "border-slate-400/40 bg-slate-500/10 text-slate-600 dark:text-slate-400",
  in_progress:        "border-blue-400/40 bg-blue-500/10 text-blue-700 dark:text-blue-400",
  in_review:          "border-violet-400/40 bg-violet-500/10 text-violet-700 dark:text-violet-400",
  blocked:            "border-red-400/40 bg-red-500/10 text-red-700 dark:text-red-400",
  completed:          "border-emerald-400/40 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400",
  failed:             "border-red-400/40 bg-red-500/10 text-red-700 dark:text-red-400",
  cancelled:          "border-zinc-400/30 bg-zinc-500/10 text-zinc-500 dark:text-zinc-400",
  stale:              "border-orange-400/40 bg-orange-500/10 text-orange-700 dark:text-orange-400",
};

const STATUS_LABELS: Record<string, string> = {
  DRAFT: "Draft", NEED_CLARIFICATION: "Needs Clarification", READY: "Ready",
  IN_PROGRESS: "In Progress", IN_REVIEW: "In Review", QA_TESTING: "QA Testing",
  BLOCKED: "Blocked", COMPLETED: "Completed", CANCELLED: "Cancelled",
  pending: "Pending", in_progress: "In Progress", in_review: "In Review",
  blocked: "Blocked", completed: "Completed", failed: "Failed",
  cancelled: "Cancelled", stale: "Stale",
};

interface StatusChipProps {
  status: Status;
  className?: string;
  label?: string;
}

export function StatusChip({ status, className, label }: StatusChipProps) {
  const classes = STATUS_CLASSES[status] ?? "border-muted-foreground/30 bg-muted text-muted-foreground";
  const displayLabel = label ?? STATUS_LABELS[status] ?? status;

  return (
    <span className={cn(
      "inline-flex items-center rounded-full border px-2 py-0.5 text-[10px] font-medium leading-none",
      classes,
      className,
    )}>
      {displayLabel}
    </span>
  );
}
