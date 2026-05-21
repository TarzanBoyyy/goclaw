import { FileText, GitPullRequest, MessageSquare, ShieldAlert } from "lucide-react";
import { Link } from "react-router";
import { formatRelativeTime } from "@/lib/format";
import type { EngineeringSubtask } from "@/types/engineering";
import { EngineeringStatusBadge } from "./components/engineering-status-badge";

export function EngineeringSubtaskCard({ subtask }: { subtask: EngineeringSubtask }) {
  const hasPR = (subtask.repoLinks ?? []).some((item) => item.linkType === "pr");
  return (
    <Link
      to={`/engineering/tasks/${subtask.parentTaskId}`}
      className="block rounded-[22px] border border-white/8 bg-[linear-gradient(180deg,rgba(17,24,37,0.92),rgba(11,17,26,0.96))] p-4 transition-transform transition-colors hover:-translate-y-0.5 hover:bg-white/6"
    >
      <div className="flex items-start justify-between gap-3">
        <div className="min-w-0">
          <div className="text-[11px] uppercase tracking-[0.16em] text-[var(--eng-muted)]">{subtask.id}</div>
          <div className="mt-2 line-clamp-2 text-sm font-medium text-[var(--eng-text)]">{subtask.title}</div>
        </div>
        <EngineeringStatusBadge status={subtask.status} />
      </div>
      <div className="mt-3 text-xs text-[var(--eng-muted)]">
        {subtask.parentTask?.identifier} · {subtask.parentTask?.subject}
      </div>
      <div className="mt-3 flex items-center gap-2 text-xs text-[var(--eng-muted)]">
        <span className="rounded-full border border-white/8 px-2 py-0.5">{subtask.subtaskType.replace(/_/g, " ")}</span>
        <span>{subtask.ownerEmoji} {subtask.ownerDisplayName}</span>
      </div>
      {subtask.blockedReason ? (
        <div className="mt-3 rounded-xl border border-red-400/12 bg-red-400/6 px-3 py-2 text-xs text-red-100">
          {subtask.blockedReason}
        </div>
      ) : null}
      <div className="mt-4 flex items-center justify-between text-xs text-[var(--eng-muted)]">
        <div className="flex items-center gap-2">
          <MessageSquare className="h-3.5 w-3.5" />
          <GitPullRequest className={`h-3.5 w-3.5 ${hasPR ? "text-cyan-200" : ""}`} />
          <FileText className="h-3.5 w-3.5" />
          <ShieldAlert className={`h-3.5 w-3.5 ${subtask.status === "BLOCKED" ? "text-red-200" : ""}`} />
        </div>
        <span>{formatRelativeTime(subtask.updatedAt)}</span>
      </div>
    </Link>
  );
}
