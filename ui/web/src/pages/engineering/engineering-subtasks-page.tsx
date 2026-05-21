import { Link } from "react-router";
import { listGlobalSubtasks } from "./mock-data";
import { EngineeringStatusBadge } from "./components/engineering-status-badge";

export function EngineeringSubtasksPage() {
  const rows = listGlobalSubtasks().subtasks;

  return (
    <div className="p-6">
      <div className="mb-6 flex items-end justify-between gap-4">
        <div>
          <h1 className="text-3xl font-semibold text-[var(--eng-text)]">Global Subtasks</h1>
          <p className="mt-2 text-sm text-[var(--eng-muted)]">Search and manage all engineering subtasks from one workspace.</p>
        </div>
        <button type="button" className="rounded-xl bg-cyan-300 px-3 py-2 text-sm font-medium text-slate-950">Create Subtask</button>
      </div>
      <div className="overflow-hidden rounded-[24px] border border-white/8 bg-[linear-gradient(180deg,rgba(15,21,34,0.9),rgba(10,14,22,0.98))]">
        <div className="grid grid-cols-[110px_1.6fr_1.2fr_150px_150px_120px_140px_120px] gap-3 border-b border-white/8 px-4 py-3 text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">
          <div>Subtask ID</div><div>Title</div><div>Parent Task</div><div>Type</div><div>Status</div><div>Owner</div><div>Blocked Reason</div><div>Actions</div>
        </div>
        {rows.map((row) => (
          <div key={row.id} className="grid grid-cols-[110px_1.6fr_1.2fr_150px_150px_120px_140px_120px] gap-3 border-b border-white/6 px-4 py-3 text-sm text-[var(--eng-text)]">
            <div>{row.id}</div>
            <div>{row.title}</div>
            <div>{row.parentTask?.identifier} {row.parentTask?.subject}</div>
            <div>{row.subtaskType.replace(/_/g, " ")}</div>
            <div><EngineeringStatusBadge status={row.status} /></div>
            <div>{row.ownerDisplayName}</div>
            <div className="text-[var(--eng-muted)]">{row.blockedReason ?? "—"}</div>
            <div><Link to={`/engineering/tasks/${row.parentTaskId}`} className="text-cyan-200">Open</Link></div>
          </div>
        ))}
      </div>
    </div>
  );
}
