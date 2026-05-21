import { Link } from "react-router";
import { EngineeringProgressSummary } from "./components/engineering-progress-summary";
import { listActivity, listGlobalSubtasks } from "./mock-data";
import { EngineeringActivityTimeline } from "./components/engineering-activity-timeline";

export function EngineeringDashboardPage() {
  const subtasks = listGlobalSubtasks("task-wf-108").subtasks;
  const completed = subtasks.filter((item) => item.status === "COMPLETED").length;
  const inProgress = subtasks.filter((item) => item.status === "IN_PROGRESS").length;
  const inReview = subtasks.filter((item) => item.status === "IN_REVIEW").length;
  const blocked = subtasks.filter((item) => item.status === "BLOCKED").length;

  return (
    <div className="p-6">
      <div className="mb-6 flex items-end justify-between gap-4">
        <div>
          <div className="text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">Engineering Workspace</div>
          <h1 className="mt-2 text-3xl font-semibold text-[var(--eng-text)]">Command Center</h1>
          <p className="mt-2 text-sm text-[var(--eng-muted)]">A separate operations surface for engineering execution, approvals, integrations, and agent visibility.</p>
        </div>
        <Link to="/engineering/board" className="rounded-2xl border border-white/8 bg-white/5 px-4 py-2 text-sm text-[var(--eng-text)] transition-colors hover:bg-white/8">
          Open Engineering Board
        </Link>
      </div>

      <div className="grid gap-6 xl:grid-cols-[1.1fr_0.9fr]">
        <EngineeringProgressSummary
          percent={64}
          completed={completed}
          inProgress={inProgress}
          inReview={inReview}
          blocked={blocked}
          todo={Math.max(0, subtasks.length - completed - inProgress - inReview - blocked)}
        />
        <section className="engineering-panel rounded-[24px] border border-white/8 bg-white/4 p-5">
          <div className="text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">Recent Activity</div>
          <div className="mt-4">
            <EngineeringActivityTimeline items={listActivity("task-wf-108").activity.slice(0, 4)} />
          </div>
        </section>
      </div>
    </div>
  );
}
