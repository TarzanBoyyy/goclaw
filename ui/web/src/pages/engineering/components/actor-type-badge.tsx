import { Badge } from "@/components/ui/badge";
import { cn } from "@/lib/utils";
import type { EngineeringActorType } from "@/types/engineering";

const ACTOR_CLASS: Record<EngineeringActorType, string> = {
  USER: "bg-white/6 text-slate-200 border-white/8",
  PM_AGENT: "bg-sky-500/10 text-sky-200 border-sky-500/20",
  ARCHITECTURE_AGENT: "bg-violet-500/10 text-violet-200 border-violet-500/20",
  CODING_AGENT: "bg-cyan-500/10 text-cyan-200 border-cyan-500/20",
  REVIEW_AGENT: "bg-amber-500/10 text-amber-200 border-amber-500/20",
  QA_AGENT: "bg-lime-500/10 text-lime-200 border-lime-500/20",
  SYSTEM_AGGREGATOR: "bg-emerald-500/10 text-emerald-200 border-emerald-500/20",
};

export function ActorTypeBadge({ actorType }: { actorType: EngineeringActorType }) {
  return (
    <Badge
      variant="outline"
      className={cn(
        "rounded-full px-2 py-0.5 text-[10px] font-medium tracking-[0.12em] uppercase",
        ACTOR_CLASS[actorType],
      )}
    >
      {actorType.replace(/_/g, " ")}
    </Badge>
  );
}
