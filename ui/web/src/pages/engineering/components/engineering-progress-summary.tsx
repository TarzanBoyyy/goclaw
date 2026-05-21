interface EngineeringProgressSummaryProps {
  percent: number;
  completed: number;
  inProgress: number;
  inReview: number;
  blocked: number;
  todo: number;
}

export function EngineeringProgressSummary({
  percent,
  completed,
  inProgress,
  inReview,
  blocked,
  todo,
}: EngineeringProgressSummaryProps) {
  const stats = [
    { label: "Completed", value: completed, tone: "text-emerald-300" },
    { label: "In Progress", value: inProgress, tone: "text-cyan-300" },
    { label: "In Review", value: inReview, tone: "text-amber-300" },
    { label: "Blocked", value: blocked, tone: "text-red-300" },
    { label: "To Do", value: todo, tone: "text-slate-300" },
  ];

  return (
    <section className="engineering-panel rounded-[24px] border border-white/8 bg-white/4 p-5">
      <div className="flex items-end justify-between">
        <div>
          <div className="text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">Project Overview</div>
          <div className="mt-2 text-3xl font-semibold text-[var(--eng-text)]">{percent}%</div>
          <div className="text-sm text-[var(--eng-muted)]">Engineering progress</div>
        </div>
        <div className="h-16 w-16 rounded-full border border-white/8 bg-[radial-gradient(circle_at_top,rgba(79,209,255,0.25),transparent_60%)]" />
      </div>
      <div className="mt-4 h-2 overflow-hidden rounded-full bg-white/6">
        <div className="h-full rounded-full bg-[linear-gradient(90deg,#4fd1ff,#7ee6d6)]" style={{ width: `${percent}%` }} />
      </div>
      <div className="mt-5 grid grid-cols-2 gap-3">
        {stats.map((stat) => (
          <div key={stat.label} className="rounded-2xl border border-white/6 bg-black/10 px-3 py-2">
            <div className="text-[11px] uppercase tracking-[0.14em] text-[var(--eng-muted)]">{stat.label}</div>
            <div className={`mt-1 text-lg font-medium ${stat.tone}`}>{stat.value}</div>
          </div>
        ))}
      </div>
    </section>
  );
}
