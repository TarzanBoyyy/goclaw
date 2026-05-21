import { useEffect, useState } from "react";
import { engineeringApi } from "@/api/engineering";
import { useHttp } from "@/hooks/use-ws";
import type { EngineeringBoardResult, KanbanFilter } from "@/types/engineering";
import { EngineeringBoardToolbar } from "./engineering-board-toolbar";
import { EngineeringKanbanBoard } from "./engineering-kanban-board";
import { EngineeringProgressSummary } from "./components/engineering-progress-summary";
import { EngineeringActivityTimeline } from "./components/engineering-activity-timeline";
import { listActivity } from "./mock-data";
import { EngineeringSubtaskDialog } from "./dialogs/engineering-subtask-dialog";

export function EngineeringKanbanPage() {
  const http = useHttp();
  const [filter, setFilter] = useState<KanbanFilter>({});
  const [board, setBoard] = useState<EngineeringBoardResult>({ subtasks: [], count: 0 });
  const [createOpen, setCreateOpen] = useState(false);

  useEffect(() => {
    let active = true;
    engineeringApi.listBoard(http, filter).then((next) => {
      if (active) setBoard(next);
    });
    return () => {
      active = false;
    };
  }, [filter, http]);

  const completed = board.subtasks.filter((item) => item.status === "COMPLETED").length;
  const inProgress = board.subtasks.filter((item) => item.status === "IN_PROGRESS").length;
  const inReview = board.subtasks.filter((item) => item.status === "IN_REVIEW").length;
  const blocked = board.subtasks.filter((item) => item.status === "BLOCKED").length;

  return (
    <div className="p-6">
      <EngineeringBoardToolbar filter={filter} onChange={setFilter} onCreate={() => setCreateOpen(true)} />
      <div className="mt-6 grid min-h-0 gap-6 xl:grid-cols-[minmax(0,1fr)_320px]">
        <div className="min-w-0 overflow-hidden">
          <EngineeringKanbanBoard subtasks={board.subtasks} />
        </div>
        <div className="space-y-4">
          <EngineeringProgressSummary
            percent={64}
            completed={completed}
            inProgress={inProgress}
            inReview={inReview}
            blocked={blocked}
            todo={Math.max(0, board.subtasks.length - completed - inProgress - inReview - blocked)}
          />
          <section className="engineering-panel rounded-[24px] border border-white/8 bg-white/4 p-5">
            <div className="text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">Active Subtasks</div>
            <div className="mt-4 space-y-2">
              {board.subtasks.filter((item) => item.status === "IN_PROGRESS").slice(0, 4).map((item) => (
                <div key={item.id} className="rounded-2xl border border-white/8 bg-black/10 px-3 py-2.5">
                  <div className="text-sm font-medium text-[var(--eng-text)]">{item.title}</div>
                  <div className="mt-1 text-xs text-[var(--eng-muted)]">{item.id} · {item.ownerDisplayName}</div>
                </div>
              ))}
            </div>
          </section>
          <section className="engineering-panel rounded-[24px] border border-white/8 bg-white/4 p-5">
            <div className="text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">Recent Activity</div>
            <div className="mt-4">
              <EngineeringActivityTimeline items={listActivity("task-wf-108").activity.slice(0, 4)} />
            </div>
          </section>
        </div>
      </div>
      <EngineeringSubtaskDialog open={createOpen} onOpenChange={setCreateOpen} />
    </div>
  );
}
