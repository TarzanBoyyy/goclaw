import { formatRelativeTime } from "@/lib/format";
import type { EngineeringComment } from "@/types/engineering";
import { ActorTypeBadge } from "./actor-type-badge";

export function EngineeringCommentsPanel({ comments }: { comments: EngineeringComment[] }) {
  return (
    <div className="space-y-3">
      {comments.map((comment) => (
        <div key={comment.id} className="rounded-2xl border border-white/8 bg-black/10 p-4">
          <div className="flex flex-wrap items-center gap-2">
            <div className="text-sm font-medium text-[var(--eng-text)]">{comment.authorDisplayName ?? "Unknown"}</div>
            {comment.actorType ? <ActorTypeBadge actorType={comment.actorType} /> : null}
            <span className="rounded-full border border-white/8 px-2 py-0.5 text-[10px] uppercase tracking-[0.12em] text-[var(--eng-muted)]">
              {comment.commentType.replace(/_/g, " ")}
            </span>
          </div>
          <p className="mt-2 text-sm leading-6 text-[var(--eng-text)]">{comment.body}</p>
          <div className="mt-2 text-xs text-[var(--eng-muted)]">{formatRelativeTime(comment.createdAt)}</div>
        </div>
      ))}
    </div>
  );
}
