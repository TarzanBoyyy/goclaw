import { AgentRoleCard } from "./components/agent-role-card";
import { getTaskWorkspace } from "./mock-data";

export function EngineeringAgentWorkbenchPage() {
  const workspace = getTaskWorkspace("task-wf-108");

  return (
    <div className="space-y-6 p-6">
      <div>
        <h1 className="text-3xl font-semibold text-[var(--eng-text)]">Agent Workbench</h1>
        <p className="mt-2 text-sm text-[var(--eng-muted)]">Debug and visualize what agents see when operating inside the engineering workflow.</p>
      </div>
      <div className="grid gap-6 xl:grid-cols-[0.9fr_1.1fr]">
        <section className="engineering-panel rounded-[24px] border border-white/8 bg-white/4 p-5">
          <div className="text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">Assigned Subtask</div>
          <div className="mt-3 text-lg font-medium text-[var(--eng-text)]">{workspace.subtasks[0]?.title}</div>
          <div className="mt-2 text-sm text-[var(--eng-muted)]">{workspace.parentTask.identifier} · {workspace.parentTask.subject}</div>
          <div className="mt-4 space-y-2 text-sm text-[var(--eng-text)]">
            <div>Agent name: Coding Agent Alpha</div>
            <div>Agent type: CODING_AGENT</div>
            <div>Current status: {workspace.subtasks[0]?.status}</div>
            <div>Allowed next statuses: IN_PROGRESS, IN_REVIEW, NEED_CLARIFICATION, BLOCKED</div>
          </div>
        </section>
        <AgentRoleCard
          title="Engineering Role Prompt Preview"
          subtitle="The selected agent sees scoped workflow context, documents, repo links, comments, and recent activity without direct parent-task mutation powers."
          allowedActions={[
            "get_context",
            "update_subtask_status",
            "write_document",
            "add_comment",
            "add_repo_link",
            "request_clarification",
          ]}
          forbiddenActions={[
            "Cannot complete subtask directly",
            "Cannot update another agent's subtask",
            "Cannot set parent task status",
            "Cannot approve human gates",
            "Cannot bypass aggregator",
          ]}
        />
      </div>
    </div>
  );
}
