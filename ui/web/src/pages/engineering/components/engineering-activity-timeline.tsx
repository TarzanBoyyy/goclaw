import { formatRelativeTime } from "@/lib/format";
import type { EngineeringActivity } from "@/types/engineering";
import { ActorTypeBadge } from "./actor-type-badge";

export function EngineeringActivityTimeline({ items }: { items: EngineeringActivity[] }) {
  return (
    <div className="space-y-3">
      {items.map((item) => (
        <div key={item.id} className="rounded-2xl border border-white/8 bg-black/10 p-4">
          <div className="flex flex-wrap items-center gap-2">
            <div className="text-sm font-medium text-[var(--eng-text)]">{item.actorName ?? "Unknown Actor"}</div>
            {item.actorType ? <ActorTypeBadge actorType={item.actorType} /> : null}
          </div>
          <div className="mt-2 text-sm text-[var(--eng-text)]">{item.summary}</div>
          <div className="mt-2 flex flex-wrap gap-3 text-xs text-[var(--eng-muted)]">
            {item.parentTaskLabel ? <span>{item.parentTaskLabel}</span> : null}
            {item.subtaskLabel ? <span>{item.subtaskLabel}</span> : null}
            {item.fromStatus && item.toStatus ? <span>{item.fromStatus} {"->"} {item.toStatus}</span> : null}
            <span>{formatRelativeTime(item.createdAt)}</span>
          </div>
        </div>
      ))}
    </div>
  );
}
