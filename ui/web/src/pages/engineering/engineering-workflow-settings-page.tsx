export function EngineeringWorkflowSettingsPage() {
  const stages = [
    "DRAFT",
    "NEED_CLARIFICATION",
    "READY",
    "IN_PROGRESS",
    "IN_REVIEW",
    "QA_TESTING",
    "BLOCKED",
    "COMPLETED",
    "CANCELLED",
  ];

  return (
    <div className="p-6">
      <div className="mb-6">
        <h1 className="text-3xl font-semibold text-[var(--eng-text)]">Engineering Workflow Settings</h1>
        <p className="mt-2 text-sm text-[var(--eng-muted)]">Configure workflow stages, human gates, permissions, templates, aggregator behavior, and audit surfaces.</p>
      </div>
      <div className="grid gap-6 xl:grid-cols-[1fr_360px]">
        <section className="overflow-hidden rounded-[24px] border border-white/8 bg-[linear-gradient(180deg,rgba(15,21,34,0.9),rgba(10,14,22,0.98))]">
          {stages.map((stage) => (
            <div key={stage} className="flex items-center justify-between border-b border-white/6 px-5 py-4">
              <div>
                <div className="text-sm font-medium text-[var(--eng-text)]">{stage.replace(/_/g, " ")}</div>
                <div className="mt-1 text-xs text-[var(--eng-muted)]">Allowed transitions and SLA controls for this stage.</div>
              </div>
              <button type="button" className="rounded-xl border border-white/8 bg-white/5 px-3 py-2 text-sm text-[var(--eng-text)]">Stage Settings</button>
            </div>
          ))}
        </section>
        <aside className="rounded-[24px] border border-white/8 bg-black/10 p-5">
          <div className="text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">Stage Settings</div>
          <div className="mt-4 space-y-3 text-sm text-[var(--eng-text)]">
            <div>Description: review-ready code with human gate before completion.</div>
            <div>Allowed transitions: READY {"->"} IN_PROGRESS {"->"} IN_REVIEW {"->"} COMPLETED</div>
            <div>Human gate rule: required before COMPLETED</div>
            <div>Assignees who can approve: Engineering Lead, Product Manager</div>
            <div>SLA: 24h target turnaround</div>
            <div>Automation notes: aggregator runs after each approved gate</div>
            <div>Stage color: cyan / amber / green depending on lane</div>
          </div>
          <button type="button" className="mt-5 rounded-xl bg-cyan-300 px-3 py-2 text-sm font-medium text-slate-950">Save changes</button>
        </aside>
      </div>
    </div>
  );
}
