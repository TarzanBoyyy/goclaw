import type { CSSProperties } from "react";
import { useMemo } from "react";
import { useEngineeringTasks } from "../data/use-engineering-tasks";
import { useTeamEvents } from "../data/use-team-events";
import { useTeams } from "../data/use-teams";
import { useActiveTeamId, setActiveTeamId } from "../data/active-team";
import { getWorkflowStatus } from "../types/team";
import {
  ParentStatus,
  WorkflowStatus,
  parentStatusFromWorkflow,
  labelFor,
} from "../lib/workflow-status";
import { initialsOf, timeAgo } from "../lib/format";
import { Events } from "../api/protocol";

interface MetricCard {
  label: string;
  value: number | string;
  tone?: string;
  hint?: string;
}

const DAY_MS = 24 * 60 * 60 * 1000;

export function ProjectDashboardScreen() {
  const { teams } = useTeams();
  const [activeTeamId] = useActiveTeamId();
  const { tasks, error: tasksError } = useEngineeringTasks(activeTeamId);
  const { events, error: eventsError } = useTeamEvents(activeTeamId, 200);

  const counts = useMemo(() => {
    const totals = { total: 0, todo: 0, inProgress: 0, inReview: 0, blocked: 0, completed: 0 };
    for (const task of tasks) {
      totals.total += 1;
      const parent = parentStatusFromWorkflow(getWorkflowStatus(task));
      if (parent === ParentStatus.Pending) totals.todo += 1;
      else if (parent === ParentStatus.InProgress) totals.inProgress += 1;
      else if (parent === ParentStatus.InReview) totals.inReview += 1;
      else if (parent === ParentStatus.Blocked) totals.blocked += 1;
      else if (parent === ParentStatus.Completed) totals.completed += 1;
    }
    return totals;
  }, [tasks]);

  const sevenDayCompleted = useMemo(() => {
    const cutoff = Date.now() - 7 * DAY_MS;
    return events.filter((e) => {
      if (e.event_type !== Events.TEAM_TASK_COMPLETED) return false;
      const t = Date.parse(e.created_at);
      return Number.isFinite(t) && t >= cutoff;
    }).length;
  }, [events]);

  const metrics: MetricCard[] = useMemo(
    () => [
      { label: "Total tasks", value: counts.total },
      { label: "In Progress", value: counts.inProgress, tone: "var(--eng-accent-2)" },
      { label: "In Review", value: counts.inReview, tone: "var(--eng-accent)" },
      { label: "Blocked", value: counts.blocked, tone: counts.blocked > 0 ? "var(--eng-red)" : undefined },
      { label: "Completed", value: counts.completed, tone: "var(--eng-green)" },
      { label: "Throughput (7d)", value: sevenDayCompleted, hint: "team.task.completed events" },
    ],
    [counts, sevenDayCompleted],
  );

  const velocity = useMemo(() => buildVelocity(events), [events]);

  const blockers = useMemo(() => {
    const list = tasks.filter((t) => getWorkflowStatus(t).startsWith("BLOCKED_"));
    list.sort((a, b) => (b.updated_at ?? "").localeCompare(a.updated_at ?? ""));
    return list.slice(0, 8);
  }, [tasks]);

  return (
    <div style={pageStyle}>
      <header style={headerStyle}>
        <div>
          <h1 style={pageTitleStyle}>Project Dashboard</h1>
          <p style={subtitleStyle}>
            {activeTeamId
              ? `Engineering snapshot for the active team (${counts.total} ${counts.total === 1 ? "task" : "tasks"})`
              : "Pick a team to begin"}
          </p>
        </div>
        {teams.length > 0 ? (
          <select
            value={activeTeamId}
            onChange={(e) => setActiveTeamId(e.target.value)}
            className="text-base md:text-sm"
            style={selectStyle}
          >
            {teams.map((team) => (
              <option key={team.id} value={team.id}>{team.name}</option>
            ))}
          </select>
        ) : null}
      </header>

      {tasksError ? <div style={errorBannerStyle}>{tasksError}</div> : null}
      {eventsError ? <div style={errorBannerStyle}>{eventsError}</div> : null}

      <section className="eng-project-metric-grid" style={metricGridStyle}>
        {metrics.map((m) => (
          <div key={m.label} style={metricCardStyle}>
            <span style={metricLabelStyle}>{m.label}</span>
            <strong style={{ ...metricValueStyle, color: m.tone ?? "var(--eng-fg)" }}>{m.value}</strong>
            {m.hint ? <span style={metricHintStyle}>{m.hint}</span> : null}
          </div>
        ))}
      </section>

      <section className="eng-project-grid-2" style={twoColStyle}>
        <div style={panelStyle}>
          <div style={panelHeadStyle}>
            <h2 style={panelTitleStyle}>Team Velocity</h2>
            <span style={hintStyle}>Tasks completed per day · last 7 days</span>
          </div>
          <div style={{ ...panelBodyStyle, display: "grid", gap: 10 }}>
            {velocity.maxCount === 0 ? (
              <p style={bodyMutedStyle}>No completions in the last 7 days.</p>
            ) : (
              <div style={chartStyle}>
                {velocity.bars.map((bar) => {
                  const heightPct = (bar.count / velocity.maxCount) * 100;
                  return (
                    <div key={bar.day} style={chartColumnStyle}>
                      <div style={chartBarColumnStyle}>
                        <div
                          style={{
                            height: `${Math.max(heightPct, 4)}%`,
                            background: "linear-gradient(180deg, var(--eng-accent), var(--eng-accent-2))",
                            borderRadius: 6,
                            width: 28,
                          }}
                          aria-label={`${bar.count} completions on ${bar.label}`}
                        />
                      </div>
                      <span style={chartLabelStyle}>{bar.label}</span>
                      <span style={chartCountStyle}>{bar.count}</span>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </div>

        <div style={panelStyle}>
          <div style={panelHeadStyle}>
            <h2 style={panelTitleStyle}>Top Blockers</h2>
            {blockers.length > 0 ? <span style={pillBadgeRedStyle}>{blockers.length}</span> : null}
          </div>
          <div style={{ ...panelBodyStyle, display: "grid", gap: 10 }}>
            {blockers.length === 0 ? (
              <p style={bodyMutedStyle}>No blocked tasks.</p>
            ) : (
              blockers.map((task) => {
                const ws = getWorkflowStatus(task);
                const owner = task.owner_agent_key || task.owner_agent_id || "Unassigned";
                return (
                  <div key={task.id} style={blockerRowStyle}>
                    <span style={taskIdStyle}>{task.identifier ?? task.id.slice(0, 8)}</span>
                    <div style={{ flex: 1, minWidth: 0 }}>
                      <strong style={{ ...bodyStrongStyle, display: "block" }}>{task.subject}</strong>
                      <span style={bodyMutedStyle}>
                        {labelFor(ws)} · {owner} · {task.updated_at ? `${timeAgo(task.updated_at)} ago` : ""}
                      </span>
                    </div>
                  </div>
                );
              })
            )}
          </div>
        </div>
      </section>

      <section className="eng-project-grid-2" style={twoColStyle}>
        <div style={panelStyle}>
          <div style={panelHeadStyle}><h2 style={panelTitleStyle}>Recent Engineering Activity</h2></div>
          <div style={{ ...panelBodyStyle, display: "grid", gap: 10 }}>
            {events.length === 0 ? (
              <p style={bodyMutedStyle}>No recent activity.</p>
            ) : (
              events.slice(0, 12).map((event) => (
                <div key={event.id} style={activityRowStyle}>
                  <span style={miniAvatarStyle}>{initialsOf(event.actor_id)}</span>
                  <div style={{ flex: 1, minWidth: 0, fontSize: 13 }}>
                    <span style={{ fontWeight: 600, color: "var(--eng-fg)" }}>{event.actor_id}</span>{" "}
                    <span style={{ color: "var(--eng-muted)" }}>· {event.event_type}</span>
                  </div>
                  <span style={{ fontSize: 12, color: "var(--eng-muted)" }}>{timeAgo(event.created_at)}</span>
                </div>
              ))
            )}
          </div>
        </div>

        <PhaseEmptyState
          title="Milestone Roadmap & Sprint Breakdown"
          phase="Phase B"
          description="Milestones and sprints are not modeled in goclaw today. They will appear here once Phase B introduces a milestone schema and sprint-level aggregation over engineering subtasks."
        />
      </section>
    </div>
  );
}

interface VelocityBar {
  day: string;
  label: string;
  count: number;
}

function buildVelocity(events: Array<{ event_type: string; created_at: string }>): { bars: VelocityBar[]; maxCount: number } {
  const days: VelocityBar[] = [];
  const now = new Date();
  for (let offset = 6; offset >= 0; offset -= 1) {
    const date = new Date(now);
    date.setDate(date.getDate() - offset);
    days.push({
      day: date.toISOString().slice(0, 10),
      label: date.toLocaleDateString(undefined, { weekday: "short" }),
      count: 0,
    });
  }
  for (const event of events) {
    if (event.event_type !== Events.TEAM_TASK_COMPLETED) continue;
    const dayKey = event.created_at.slice(0, 10);
    const bucket = days.find((d) => d.day === dayKey);
    if (bucket) bucket.count += 1;
  }
  const maxCount = days.reduce((m, b) => Math.max(m, b.count), 0);
  return { bars: days, maxCount };
}

interface PhaseEmptyStateProps {
  title: string;
  phase: "Phase B" | "Phase C";
  description: string;
}

function PhaseEmptyState({ title, phase, description }: PhaseEmptyStateProps) {
  return (
    <div style={panelStyle}>
      <div style={panelHeadStyle}>
        <h2 style={panelTitleStyle}>{title}</h2>
        <span style={phaseBadgeStyle}>{phase}</span>
      </div>
      <div style={{ ...panelBodyStyle, color: "var(--eng-muted)", fontSize: 13, lineHeight: 1.5 }}>
        {description}
      </div>
    </div>
  );
}

const _wfRef: typeof WorkflowStatus = WorkflowStatus; // keep import live for type-only consumers
void _wfRef;

const pageStyle: CSSProperties = {
  display: "grid",
  gap: 18,
  paddingBottom: 32,
};

const headerStyle: CSSProperties = {
  display: "flex",
  alignItems: "flex-start",
  justifyContent: "space-between",
  gap: 16,
  flexWrap: "wrap",
};

const pageTitleStyle: CSSProperties = {
  margin: 0,
  fontSize: 32,
  lineHeight: 1.08,
  color: "var(--eng-fg)",
};

const subtitleStyle: CSSProperties = {
  margin: "6px 0 0",
  fontSize: 14,
  color: "var(--eng-muted)",
};

const selectStyle: CSSProperties = {
  minWidth: 200,
  height: 40,
  borderRadius: 10,
  border: "1px solid var(--eng-border)",
  background: "var(--eng-surface-2)",
  color: "var(--eng-fg)",
  padding: "0 12px",
};

const errorBannerStyle: CSSProperties = {
  padding: "10px 14px",
  borderRadius: 10,
  border: "1px solid color-mix(in oklch, var(--eng-red) 35%, var(--eng-border))",
  background: "color-mix(in oklch, var(--eng-red) 10%, transparent)",
  color: "var(--eng-red)",
  fontSize: 13,
};

const metricGridStyle: CSSProperties = {
  display: "grid",
  gridTemplateColumns: "repeat(6, minmax(0, 1fr))",
  gap: 14,
};

const metricCardStyle: CSSProperties = {
  border: "1px solid var(--eng-border)",
  borderRadius: 12,
  padding: 16,
  background: "color-mix(in oklch, var(--eng-surface) 62%, transparent)",
  display: "grid",
  gap: 6,
  minHeight: 96,
};

const metricLabelStyle: CSSProperties = {
  fontSize: 12,
  color: "var(--eng-muted)",
  fontWeight: 600,
};

const metricValueStyle: CSSProperties = {
  fontSize: 26,
  fontWeight: 800,
};

const metricHintStyle: CSSProperties = {
  fontSize: 11,
  color: "var(--eng-subtle)",
};

const twoColStyle: CSSProperties = {
  display: "grid",
  gridTemplateColumns: "1fr 1fr",
  gap: 16,
};

const panelStyle: CSSProperties = {
  border: "1px solid var(--eng-border)",
  borderRadius: 14,
  background: "color-mix(in oklch, var(--eng-surface) 62%, transparent)",
  overflow: "hidden",
};

const panelHeadStyle: CSSProperties = {
  display: "flex",
  alignItems: "center",
  justifyContent: "space-between",
  gap: 10,
  padding: "14px 14px 10px",
  borderBottom: "1px solid var(--eng-border)",
};

const panelTitleStyle: CSSProperties = {
  margin: 0,
  fontSize: 15,
  fontWeight: 700,
  color: "var(--eng-fg)",
};

const panelBodyStyle: CSSProperties = {
  padding: 14,
};

const bodyMutedStyle: CSSProperties = {
  color: "var(--eng-muted)",
  fontSize: 13,
  margin: 0,
};

const bodyStrongStyle: CSSProperties = {
  color: "var(--eng-fg)",
  fontSize: 13,
};

const hintStyle: CSSProperties = {
  fontSize: 11,
  color: "var(--eng-muted)",
};

const phaseBadgeStyle: CSSProperties = {
  display: "inline-flex",
  alignItems: "center",
  borderRadius: 999,
  padding: "4px 10px",
  fontSize: 11,
  fontWeight: 700,
  background: "color-mix(in oklch, var(--eng-yellow) 14%, transparent)",
  color: "var(--eng-yellow)",
  border: "1px solid color-mix(in oklch, var(--eng-yellow) 35%, var(--eng-border))",
};

const pillBadgeRedStyle: CSSProperties = {
  display: "inline-flex",
  alignItems: "center",
  justifyContent: "center",
  minWidth: 24,
  height: 22,
  borderRadius: 999,
  padding: "0 8px",
  fontSize: 11,
  fontWeight: 700,
  color: "var(--eng-red)",
  background: "color-mix(in oklch, var(--eng-red) 16%, transparent)",
  border: "1px solid color-mix(in oklch, var(--eng-red) 42%, var(--eng-border))",
};

const blockerRowStyle: CSSProperties = {
  display: "flex",
  gap: 10,
  alignItems: "flex-start",
};

const taskIdStyle: CSSProperties = {
  color: "var(--eng-muted)",
  fontFamily: "var(--font-mono, ui-monospace, monospace)",
  fontSize: 12,
  flexShrink: 0,
};

const activityRowStyle: CSSProperties = {
  display: "flex",
  alignItems: "center",
  gap: 10,
};

const miniAvatarStyle: CSSProperties = {
  width: 26,
  height: 26,
  borderRadius: 999,
  background: "color-mix(in oklch, var(--eng-accent) 55%, var(--eng-surface))",
  color: "white",
  display: "inline-grid",
  placeItems: "center",
  fontSize: 11,
  fontWeight: 700,
  flexShrink: 0,
};

const chartStyle: CSSProperties = {
  display: "grid",
  gridTemplateColumns: "repeat(7, minmax(0, 1fr))",
  alignItems: "end",
  gap: 8,
  height: 180,
};

const chartColumnStyle: CSSProperties = {
  display: "grid",
  gridTemplateRows: "1fr auto auto",
  alignItems: "end",
  justifyItems: "center",
  gap: 4,
  height: "100%",
};

const chartBarColumnStyle: CSSProperties = {
  display: "flex",
  alignItems: "flex-end",
  height: "100%",
  width: "100%",
  justifyContent: "center",
};

const chartLabelStyle: CSSProperties = {
  fontSize: 11,
  color: "var(--eng-muted)",
  fontWeight: 600,
};

const chartCountStyle: CSSProperties = {
  fontSize: 10,
  color: "var(--eng-subtle)",
};
