import { Shield, Wrench } from "lucide-react";

export function AgentRoleCard({
  title,
  subtitle,
  allowedActions,
  forbiddenActions,
}: {
  title: string;
  subtitle: string;
  allowedActions: string[];
  forbiddenActions: string[];
}) {
  return (
    <section className="engineering-panel rounded-[24px] border border-white/8 bg-white/4 p-5">
      <div className="flex items-start justify-between gap-3">
        <div>
          <div className="text-lg font-medium text-[var(--eng-text)]">{title}</div>
          <div className="mt-1 text-sm text-[var(--eng-muted)]">{subtitle}</div>
        </div>
        <Wrench className="h-5 w-5 text-cyan-200" />
      </div>
      <div className="mt-5 grid gap-4 lg:grid-cols-2">
        <div className="rounded-2xl border border-white/6 bg-black/10 p-4">
          <div className="text-[11px] uppercase tracking-[0.16em] text-[var(--eng-muted)]">Allowed Tool Actions</div>
          <div className="mt-3 flex flex-wrap gap-2">
            {allowedActions.map((action) => (
              <span key={action} className="rounded-full border border-cyan-400/20 bg-cyan-400/10 px-2.5 py-1 text-xs text-cyan-200">
                {action}
              </span>
            ))}
          </div>
        </div>
        <div className="rounded-2xl border border-white/6 bg-black/10 p-4">
          <div className="flex items-center gap-2 text-[11px] uppercase tracking-[0.16em] text-[var(--eng-muted)]">
            <Shield className="h-3.5 w-3.5" />
            Forbidden Actions
          </div>
          <div className="mt-3 space-y-2">
            {forbiddenActions.map((action) => (
              <div key={action} className="rounded-xl border border-red-400/10 bg-red-400/5 px-3 py-2 text-sm text-red-200">
                {action}
              </div>
            ))}
          </div>
        </div>
      </div>
    </section>
  );
}
