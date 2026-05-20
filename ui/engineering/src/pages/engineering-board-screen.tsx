import type { CSSProperties, DragEvent } from "react";
import { useEffect, useMemo, useRef, useState } from "react";
import { useNavigate } from "react-router";
import { EngKanbanCard } from "./components/eng-kanban-card";
import { ProgressRing } from "./components/progress-ring";
import { useEngineeringToast } from "./use-engineering-toast";
import { useEngineeringTasks } from "../data/use-engineering-tasks";
import { useTeamEvents } from "../data/use-team-events";
import { useTeams } from "../data/use-teams";
import { useActiveTeamId, setActiveTeamId } from "../data/active-team";
import { changeWorkflowStatus } from "../data/task-mutations";
import { computeBoardAutoScrollDelta } from "./engineering-board-scroll";
import {
  WORKFLOW_STATUS_DISPLAY_ORDER,
  collapseBlocked,
  labelFor,
  parentStatusFromWorkflow,
  ParentStatus,
  WorkflowStatus,
} from "../lib/workflow-status";
import type { TeamTaskData } from "../types/team";
import { getWorkflowStatus } from "../types/team";
import { initialsOf, timeAgo } from "../lib/format";

interface EngineeringBoardScreenProps {
  searchQuery?: string;
}

const COLUMN_COLORS: Record<string, string> = {
  [WorkflowStatus.Draft]: "var(--eng-gray)",
  [WorkflowStatus.WaitingPMAnalysis]: "var(--eng-orange)",
  [WorkflowStatus.ReadyForEngineering]: "var(--eng-blue)",
  [WorkflowStatus.PMReview]: "var(--eng-blue)",
  [WorkflowStatus.ArchitecturePlanning]: "var(--eng-accent-2)",
  [WorkflowStatus.ArchitectureReady]: "var(--eng-accent-2)",
  [WorkflowStatus.CodingPlanReady]: "var(--eng-accent-2)",
  [WorkflowStatus.InDev]: "var(--eng-accent-2)",
  [WorkflowStatus.InReview]: "var(--eng-accent)",
  [WorkflowStatus.ReadyToMerge]: "var(--eng-yellow)",
  BLOCKED: "var(--eng-red)",
  [WorkflowStatus.Merged]: "var(--eng-green)",
  [WorkflowStatus.Deployed]: "var(--eng-green)",
  [WorkflowStatus.Completed]: "var(--eng-green)",
  [WorkflowStatus.Cancelled]: "var(--eng-gray)",
};

function ownerLabel(task: TeamTaskData): string {
  return task.owner_agent_key || task.owner_agent_id || "Unassigned";
}

function matchesQuery(task: TeamTaskData, q: string): boolean {
  if (!q) return true;
  const haystack = [
    task.identifier,
    task.subject,
    task.description,
    task.task_type,
    task.owner_agent_key,
    task.owner_agent_id,
    getWorkflowStatus(task),
  ]
    .filter(Boolean)
    .join(" ")
    .toLowerCase();
  return haystack.includes(q.toLowerCase());
}

export function EngineeringBoardScreen({ searchQuery = "" }: EngineeringBoardScreenProps) {
  const { teams } = useTeams();
  const [activeTeamId] = useActiveTeamId();
  const navigate = useNavigate();
  const { toast } = useEngineeringToast();

  // Auto-select first team on first load if nothing persisted yet.
  useEffect(() => {
    if (!activeTeamId && teams.length > 0) {
      setActiveTeamId(teams[0]!.id);
    }
  }, [activeTeamId, teams]);

  const { tasks, error, refresh } = useEngineeringTasks(activeTeamId);
  const { events } = useTeamEvents(activeTeamId, 12);

  const [blockedOnly, setBlockedOnly] = useState(false);
  const [draggedTaskId, setDraggedTaskId] = useState<string | null>(null);
  const [pendingMoves, setPendingMoves] = useState<Set<string>>(new Set());
  const boardScrollerRef = useRef<HTMLDivElement | null>(null);

  const visibleStatuses = useMemo(
    () =>
      blockedOnly
        ? (["BLOCKED"] as readonly string[])
        : WORKFLOW_STATUS_DISPLAY_ORDER,
    [blockedOnly],
  );

  const groupedCards = useMemo(() => {
    const groups: Record<string, TeamTaskData[]> = {};
    for (const status of WORKFLOW_STATUS_DISPLAY_ORDER) groups[status] = [];

    for (const task of tasks) {
      if (!matchesQuery(task, searchQuery)) continue;
      const ws = getWorkflowStatus(task);
      const colKey = collapseBlocked(ws);
      const bucket = groups[colKey];
      if (bucket) bucket.push(task);
    }
    // Stable order: by updated_at desc inside each column.
    for (const k of Object.keys(groups)) {
      groups[k]!.sort((a, b) => (b.updated_at ?? "").localeCompare(a.updated_at ?? ""));
    }
    return groups;
  }, [tasks, searchQuery]);

  const counts = useMemo(() => {
    const totals = {
      total: 0,
      completed: 0,
      inProgress: 0,
      inReview: 0,
      blocked: 0,
      todo: 0,
    };
    for (const task of tasks) {
      totals.total += 1;
      const parent = parentStatusFromWorkflow(getWorkflowStatus(task));
      if (parent === ParentStatus.Completed) totals.completed += 1;
      else if (parent === ParentStatus.InProgress) totals.inProgress += 1;
      else if (parent === ParentStatus.InReview) totals.inReview += 1;
      else if (parent === ParentStatus.Blocked) totals.blocked += 1;
      else if (parent === ParentStatus.Pending) totals.todo += 1;
    }
    return totals;
  }, [tasks]);

  const completionPercent = counts.total > 0 ? Math.round((counts.completed / counts.total) * 100) : 0;

  const performMove = async (taskId: string, toStatus: string) => {
    const task = tasks.find((t) => t.id === taskId);
    if (!task) return;
    const current = getWorkflowStatus(task);
    if (current === toStatus) return;

    setPendingMoves((prev) => {
      const next = new Set(prev);
      next.add(taskId);
      return next;
    });

    try {
      await changeWorkflowStatus(activeTeamId, taskId, toStatus);
      toast(`Moved ${task.identifier ?? task.id} → ${labelFor(toStatus)}`);
      // The server emits team.task.updated; useEngineeringTasks refetches via the
      // bus handler. Force a refresh too in case the event is delayed.
      void refresh();
    } catch (e) {
      toast(`Move failed: ${e instanceof Error ? e.message : String(e)}`);
    } finally {
      setPendingMoves((prev) => {
        const next = new Set(prev);
        next.delete(taskId);
        return next;
      });
    }
  };

  const handleDrop = (columnKey: string) => {
    if (!draggedTaskId) return;
    // Collapsed BLOCKED column: pick a sensible variant, default to BLOCKED_TECHNICAL.
    const target = columnKey === "BLOCKED" ? WorkflowStatus.BlockedTechnical : columnKey;
    void performMove(draggedTaskId, target);
    setDraggedTaskId(null);
  };

  const handleBoardDragOver = (event: DragEvent<HTMLDivElement>) => {
    event.preventDefault();
    const boardScroller = boardScrollerRef.current;
    if (!boardScroller) return;
    const delta = computeBoardAutoScrollDelta(boardScroller.getBoundingClientRect(), event.clientX);
    if (delta !== 0) {
      boardScroller.scrollBy({ left: delta, behavior: "auto" });
    }
  };

  const toggleBlockedOnly = () => {
    setBlockedOnly((current) => {
      const next = !current;
      toast(next ? "Showing blocked engineering subtasks" : "All workflow statuses visible");
      return next;
    });
  };

  return (
    <div
      style={{
        display: "grid",
        gridTemplateColumns: "minmax(0, 1fr) 304px",
        gap: 20,
        minWidth: 0,
      }}
    >
      <section style={{ minWidth: 0, display: "grid", gap: 16 }}>
        <div style={{ display: "flex", alignItems: "start", justifyContent: "space-between", gap: 16, flexWrap: "wrap" }}>
          <div>
            <h1 style={{ margin: 0, fontSize: 32, lineHeight: 1.1, color: "var(--eng-fg)" }}>Engineering Board</h1>
            <p style={{ margin: "6px 0 0", fontSize: 14, color: "var(--eng-muted)" }}>
              {activeTeamId
                ? `${counts.total} engineering ${counts.total === 1 ? "task" : "tasks"} in this team`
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
        </div>

        {error ? (
          <div style={errorBannerStyle} role="alert">{error}</div>
        ) : null}

        <div
          style={{
            display: "flex",
            flexWrap: "wrap",
            gap: 10,
            padding: 14,
            border: "1px solid var(--eng-border)",
            borderRadius: 14,
            background: "color-mix(in oklch, var(--eng-surface) 55%, transparent)",
          }}
        >
          <button
            type="button"
            onClick={toggleBlockedOnly}
            style={{
              ...secondaryButtonStyle,
              border: blockedOnly ? "1px solid color-mix(in oklch, var(--eng-red) 45%, var(--eng-border))" : secondaryButtonStyle.border,
              background: blockedOnly ? "color-mix(in oklch, var(--eng-red) 16%, var(--eng-surface-2))" : secondaryButtonStyle.background,
              color: blockedOnly ? "var(--eng-red)" : secondaryButtonStyle.color,
            }}
          >
            Only Blocked
          </button>
        </div>

        <div
          data-testid="engineering-board-scroller"
          ref={boardScrollerRef}
          onDragOver={handleBoardDragOver}
          style={{
            border: "1px solid var(--eng-border)",
            borderRadius: 14,
            background: "color-mix(in oklch, var(--eng-surface) 55%, transparent)",
            overflowX: "auto",
          }}
        >
          <div
            style={{
              display: "grid",
              gridAutoFlow: "column",
              gridAutoColumns: "280px",
              gap: 1,
              minHeight: 560,
            }}
          >
            {visibleStatuses.map((status) => {
              const color = COLUMN_COLORS[status] ?? "var(--eng-gray)";
              const columnCards = groupedCards[status] ?? [];

              return (
                <section
                  key={status}
                  style={{
                    background: "color-mix(in oklch, var(--eng-surface) 76%, black)",
                    minWidth: 0,
                    display: "grid",
                    gridTemplateRows: "auto minmax(0, 1fr)",
                  }}
                >
                  <div style={columnHeaderStyle}>
                    <div style={{ display: "flex", alignItems: "center", gap: 8, minWidth: 0 }}>
                      <span style={{ width: 8, height: 8, borderRadius: 999, background: color, boxShadow: `0 0 0 3px color-mix(in oklch, ${color} 18%, transparent)` }} />
                      <span style={columnLabelStyle}>{labelFor(status)}</span>
                      <span
                        style={{
                          ...countBadgeStyle,
                          background: `color-mix(in oklch, ${color} 16%, transparent)`,
                          color: color,
                          border: `1px solid color-mix(in oklch, ${color} 36%, var(--eng-border))`,
                        }}
                      >
                        {columnCards.length}
                      </span>
                    </div>
                  </div>

                  <div
                    onDragOver={(event) => event.preventDefault()}
                    onDrop={() => handleDrop(status)}
                    style={{
                      padding: 10,
                      display: "grid",
                      alignContent: "start",
                      gap: 9,
                      overflowY: "auto",
                      minHeight: 0,
                    }}
                  >
                    {columnCards.length === 0 ? (
                      <div style={emptyColumnStyle}>No tasks</div>
                    ) : (
                      columnCards.map((task) => {
                        const ws = getWorkflowStatus(task);
                        const owner = ownerLabel(task);
                        const blockedNote = ws.startsWith("BLOCKED_") ? labelFor(ws) : undefined;
                        const isPending = pendingMoves.has(task.id);

                        return (
                          <div
                            key={task.id}
                            style={{ minWidth: 0 }}
                            className={draggedTaskId === task.id || isPending ? "eng-kanban-dragging" : undefined}
                            onClick={() => navigate(`/task/${task.id}/overview`)}
                          >
                            <EngKanbanCard
                              taskId={task.identifier ?? task.id.slice(0, 8)}
                              discipline={task.task_type ?? ws}
                              title={task.subject}
                              parentRef={task.parent_id ? `Parent ${task.parent_id.slice(0, 8)}` : undefined}
                              ownerInitials={initialsOf(owner)}
                              ownerName={owner}
                              timeAgo={task.updated_at ? timeAgo(task.updated_at) : undefined}
                              progress={typeof task.progress_percent === "number" ? task.progress_percent : undefined}
                              blockedReason={blockedNote}
                              status={collapseBlocked(ws)}
                              draggable
                              onDragStart={() => setDraggedTaskId(task.id)}
                              onDragEnd={() => setDraggedTaskId(null)}
                            />
                          </div>
                        );
                      })
                    )}
                  </div>
                </section>
              );
            })}
          </div>
        </div>
      </section>

      <aside
        style={{ width: 304, display: "grid", gap: 16 }}
        className="max-[1180px]:hidden"
      >
        <div style={panelStyle}>
          <div style={panelHeadStyle}><h2 style={panelTitleStyle}>Project Overview</h2><span /></div>
          <div style={{ ...panelBodyStyle, display: "flex", alignItems: "center", gap: 16 }}>
            <ProgressRing percent={completionPercent} label={`${completionPercent}%`} sublabel="Complete" size={110} />
            <div style={{ flex: 1, display: "grid", gap: 10 }}>
              {[
                ["Completed", String(counts.completed), "var(--eng-green)"] as const,
                ["In Progress", String(counts.inProgress), "var(--eng-accent-2)"] as const,
                ["In Review", String(counts.inReview), "var(--eng-accent)"] as const,
                ["Blocked", String(counts.blocked), "var(--eng-red)"] as const,
                ["To Do", String(counts.todo), "var(--eng-muted)"] as const,
              ].map(([label, value, color]) => (
                <div key={label} style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 12, fontSize: 13 }}>
                  <span style={{ color }}>{label}</span>
                  <strong style={{ color: "var(--eng-fg)" }}>{value}</strong>
                </div>
              ))}
            </div>
          </div>
        </div>

        <div style={panelStyle}>
          <div style={panelHeadStyle}><h2 style={panelTitleStyle}>Active Subtasks</h2></div>
          <div style={{ ...panelBodyStyle, color: "var(--eng-muted)", fontSize: 13 }}>
            Subtasks arrive in Phase B.
          </div>
        </div>

        <div style={panelStyle}>
          <div style={panelHeadStyle}><h2 style={panelTitleStyle}>Recent Activity</h2></div>
          <div style={{ ...panelBodyStyle, display: "grid", gap: 10 }}>
            {events.length === 0 ? (
              <div style={{ color: "var(--eng-muted)", fontSize: 13 }}>No recent activity.</div>
            ) : (
              events.map((event) => (
                <div key={event.id} style={lineItemStyle}>
                  <span style={miniAvatarStyle}>{initialsOf(event.actor_id)}</span>
                  <div style={{ flex: 1, minWidth: 0, fontSize: 13, color: "var(--eng-fg)" }}>
                    <span style={{ fontWeight: 600 }}>{event.actor_id}</span>{" "}
                    <span style={{ color: "var(--eng-muted)" }}>· {event.event_type}</span>
                  </div>
                  <span style={{ fontSize: 12, color: "var(--eng-muted)" }}>{timeAgo(event.created_at)}</span>
                </div>
              ))
            )}
          </div>
        </div>
      </aside>
    </div>
  );
}

const secondaryButtonStyle: CSSProperties = {
  height: 40,
  borderRadius: 10,
  border: "1px solid var(--eng-border)",
  background: "var(--eng-surface-2)",
  color: "var(--eng-muted)",
  padding: "0 12px",
  fontWeight: 600,
  cursor: "pointer",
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

const columnHeaderStyle: CSSProperties = {
  minHeight: 47,
  padding: "10px 12px",
  borderBottom: "1px solid var(--eng-border)",
  position: "sticky",
  top: 0,
  display: "flex",
  alignItems: "center",
  justifyContent: "space-between",
  gap: 10,
  background: "color-mix(in oklch, var(--eng-surface) 92%, transparent)",
  backdropFilter: "blur(10px)",
  zIndex: 1,
};

const columnLabelStyle: CSSProperties = {
  fontFamily: "var(--font-mono, ui-monospace, monospace)",
  fontSize: 11,
  fontWeight: 700,
  letterSpacing: "0.04em",
  color: "var(--eng-fg)",
  whiteSpace: "nowrap",
  overflow: "hidden",
  textOverflow: "ellipsis",
};

const emptyColumnStyle: CSSProperties = {
  padding: "20px 8px",
  textAlign: "center",
  fontSize: 12,
  color: "var(--eng-subtle)",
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

const countBadgeStyle: CSSProperties = {
  display: "inline-flex",
  alignItems: "center",
  justifyContent: "center",
  minWidth: 24,
  height: 22,
  borderRadius: 999,
  padding: "0 8px",
  fontSize: 11,
  fontWeight: 700,
};

const lineItemStyle: CSSProperties = {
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
