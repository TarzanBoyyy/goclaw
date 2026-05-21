import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";
import type { EngineeringSubtaskStatus } from "@/types/engineering";

const STATUS_CLASS: Record<EngineeringSubtaskStatus, string> = {
  DRAFT: "border-white/10 bg-white/5 text-slate-300",
  NEED_CLARIFICATION: "border-amber-400/20 bg-amber-400/10 text-amber-200",
  READY: "border-sky-400/20 bg-sky-400/10 text-sky-200",
  IN_PROGRESS: "border-cyan-400/20 bg-cyan-400/10 text-cyan-200",
  IN_REVIEW: "border-violet-400/20 bg-violet-400/10 text-violet-200",
  QA_TESTING: "border-yellow-400/20 bg-yellow-400/10 text-yellow-200",
  BLOCKED: "border-red-400/20 bg-red-400/10 text-red-200",
  COMPLETED: "border-emerald-400/20 bg-emerald-400/10 text-emerald-200",
  CANCELLED: "border-slate-500/20 bg-slate-500/10 text-slate-400",
};

export function EngineeringStatusBadge({ status }: { status: EngineeringSubtaskStatus }) {
  return (
    <Badge
      variant="outline"
      className={cn(
        "rounded-full px-2.5 py-0.5 text-[10px] font-medium tracking-[0.12em] uppercase",
        STATUS_CLASS[status],
      )}
    >
      {status.replace(/_/g, " ")}
    </Badge>
  );
}
