import type { CSSProperties } from "react";
import { useState, type FormEvent } from "react";
import { ProgressRing } from "./components/progress-ring";
import { StatusBadge } from "./components/status-badge";
import {
  contentGridStyle,
  crumbStyle,
  headerStackStyle,
  pageStyle,
  pageTitleStyle,
  panelStyle,
  progressFillStyle,
  progressTrackStyle,
  subtitleStyle,
  tabStyle,
  tabsStyle,
  titleRowStyle,
} from "./engineering-styles";
import { useEngineeringToast } from "./use-engineering-toast";
import { useTask } from "../data/use-task";
import { addComment, changeWorkflowStatus } from "../data/task-mutations";
import { getWorkflowStatus } from "../types/team";
import type { TeamTaskComment } from "../types/team";
import { WorkflowStatus, labelFor, parentStatusFromWorkflow } from "../lib/workflow-status";
import { initialsOf, shortId, timeAgo } from "../lib/format";

interface TaskDetailEngineeringScreenProps {
  teamId: string;
  taskId: string;
  onOpenOverviewTab?: () => void;
  onBack?: () => void;
}

const PAST_REVIEW_STATUSES = new Set<string>([
  WorkflowStatus.InReview,
  WorkflowStatus.ReadyToMerge,
  WorkflowStatus.Merged,
  WorkflowStatus.Deployed,
  WorkflowStatus.Completed,
  WorkflowStatus.Cancelled,
]);

export function TaskDetailEngineeringScreen({ teamId, taskId, onOpenOverviewTab, onBack }: TaskDetailEngineeringScreenProps) {
  const { detail, loading, error, refresh } = useTask(teamId, taskId);
  const { toast } = useEngineeringToast();
  const [moving, setMoving] = useState(false);
  const [moveError, setMoveError] = useState<string | null>(null);

  if (!detail && loading) return <div style={loadingStyle}>Loading task…</div>;
  if (!detail) {
    return (
      <div style={loadingStyle}>
        <div>{error ? `Error: ${error}` : "Task not found."}</div>
        {onBack ? (
          <button type="button" onClick={onBack} style={secondaryButtonStyle}>Back to board</button>
        ) : null}
      </div>
    );
  }

  const { task, comments } = detail;
  const ws = getWorkflowStatus(task);
  const parentStatus = ws ? parentStatusFromWorkflow(ws) : task.status;
  const progressPercent = typeof task.progress_percent === "number" ? task.progress_percent : 0;
  const stepLabel = task.progress_step || (ws ? labelFor(ws) : "");
  const moveDisabled = moving || PAST_REVIEW_STATUSES.has(ws);

  const handleMoveToReview = async () => {
    setMoving(true);
    setMoveError(null);
    try {
      await changeWorkflowStatus(teamId, taskId, WorkflowStatus.InReview, "Moved via engineering tab");
      toast(`${task.identifier ?? task.id} → In Review`);
      void refresh();
    } catch (e) {
      const msg = e instanceof Error ? e.message : String(e);
      setMoveError(msg);
      toast(`Move failed: ${msg}`);
    } finally {
      setMoving(false);
    }
  };

  return (
    <div style={pageStyle}>
      <div style={headerStackStyle}>
        <div style={crumbStyle}>
          <button type="button" onClick={onBack} style={crumbButtonStyle}>Tasks</button>
          <span style={crumbSepStyle}>›</span>
          <span>{task.identifier ?? shortId(task.id)}</span>
          <span style={crumbSepStyle}>›</span>
          <span>Engineering</span>
        </div>
        <div style={titleRowStyle}>
          <div>
            <h1 style={pageTitleStyle}>{task.subject}</h1>
            <p style={subtitleStyle}>
              {ws
                ? `Current stage: ${labelFor(ws)}`
                : "This task has no engineering workflow status yet."}
            </p>
          </div>
          <button
            type="button"
            onClick={handleMoveToReview}
            disabled={moveDisabled}
            style={{
              ...primaryButtonStyle,
              opacity: moveDisabled ? 0.5 : 1,
              cursor: moveDisabled ? "not-allowed" : "pointer",
            }}
          >
            {moving ? "Moving…" : "Move to Review"}
          </button>
        </div>
        <div style={tabsStyle}>
          <button type="button" onClick={onOpenOverviewTab} style={{ ...tabBaseStyle, color: "var(--eng-muted)" }}>
            <span>Overview</span>
          </button>
          <button type="button" style={{ ...tabBaseStyle, borderBottom: "2px solid var(--eng-accent)", color: "var(--eng-fg)" }}>
            <span>Engineering</span>
          </button>
        </div>
      </div>

      {moveError ? <div style={errorBannerStyle}>{moveError}</div> : null}
      {error ? <div style={errorBannerStyle}>{error}</div> : null}

      <div style={contentGridStyle}>
        <div style={mainStackStyle}>
          <div style={panelStyle}>
            <div style={panelHeadStyle}>
              <h2 style={panelTitleStyle}>Engineering Progress</h2>
              <StatusBadge status={parentStatus.toUpperCase()} />
            </div>
            <div style={{ ...panelBodyStyle, display: "flex", alignItems: "center", gap: 18 }}>
              <ProgressRing percent={progressPercent} label={`${progressPercent}%`} sublabel="Complete" size={116} />
              <div style={{ flex: 1, display: "grid", gap: 10 }}>
                <h3 style={sectionHeadingStyle}>{stepLabel || "—"}</h3>
                <div style={progressTrackStyle}>
                  <div style={{ ...progressFillStyle, width: `${progressPercent}%` }} />
                </div>
                <div style={rowBetweenStyle}>
                  <span style={bodyMutedStyle}>{task.created_at ? `Started ${timeAgo(task.created_at)} ago` : "—"}</span>
                  <span style={bodyMutedStyle}>{task.updated_at ? `Updated ${timeAgo(task.updated_at)} ago` : "—"}</span>
                </div>
              </div>
            </div>
          </div>

          <PhaseEmptyState
            title="Subtasks"
            phase="Phase B"
            description="Engineering subtasks split a parent task into named workflow units (PM analysis, architecture, implementation, review, QA). They will appear here once the engineering_subtask schema lands."
          />

          <PhaseEmptyState
            title="Documents"
            phase="Phase B"
            description="Markdown documents per stage (PM analysis, architecture plan, coding plan, QA report). Editable inline; a viewer modal will replace this empty state."
          />

          <PhaseEmptyState
            title="Repo Links"
            phase="Phase C"
            description="Links to GitHub, GitLab, or Bitbucket repositories, branches, and pull requests. Comes online with the integration provider registry."
          />

          <PhaseEmptyState
            title="Human Gates"
            phase="Phase B"
            description="Approval buttons (Approve PM Scope, Approve Architecture, Approve Review, Pass QA) replace this empty state when subtasks exist."
          />

          <CommentsPanel
            teamId={teamId}
            taskId={taskId}
            comments={comments}
            onPosted={refresh}
          />
        </div>

        <aside style={asideStackStyle}>
          <div style={panelStyle}>
            <div style={panelHeadStyle}><h2 style={panelTitleStyle}>Workflow Stage</h2></div>
            <div style={panelBodyStyle}>
              <strong style={{ ...bodyStrongStyle, color: "var(--eng-accent-2)" }}>{ws ? labelFor(ws) : "—"}</strong>
              <p style={{ ...bodyMutedStyle, marginTop: 8 }}>Parent: {parentStatus}</p>
            </div>
          </div>

          <div style={panelStyle}>
            <div style={panelHeadStyle}><h2 style={panelTitleStyle}>Status History</h2></div>
            <div style={{ ...panelBodyStyle, color: "var(--eng-muted)", fontSize: 13 }}>
              Status changes appear in the Overview tab's timeline. A dedicated history view ships in Phase B.
            </div>
          </div>
        </aside>
      </div>
    </div>
  );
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

interface CommentsPanelProps {
  teamId: string;
  taskId: string;
  comments: TeamTaskComment[];
  onPosted: () => Promise<void>;
}

function CommentsPanel({ teamId, taskId, comments, onPosted }: CommentsPanelProps) {
  const [body, setBody] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [postError, setPostError] = useState<string | null>(null);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (!body.trim() || submitting) return;
    setSubmitting(true);
    setPostError(null);
    try {
      await addComment(teamId, taskId, body.trim());
      setBody("");
      void onPosted();
    } catch (err) {
      setPostError(err instanceof Error ? err.message : String(err));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div style={panelStyle}>
      <div style={panelHeadStyle}>
        <h2 style={panelTitleStyle}>Comments</h2>
        <span style={smallBadgeStyle}>{comments.length}</span>
      </div>
      <div style={{ ...panelBodyStyle, display: "grid", gap: 14 }}>
        {comments.length === 0 ? (
          <p style={bodyMutedStyle}>No comments yet.</p>
        ) : (
          comments.map((c) => {
            const author = c.agent_key || c.user_id || (c.agent_id ? shortId(c.agent_id) : "system");
            return (
              <div key={c.id} style={{ display: "flex", gap: 10 }}>
                <span style={smallAvatarStyle}>{initialsOf(author)}</span>
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div style={{ display: "flex", gap: 8, alignItems: "baseline" }}>
                    <strong style={bodyStrongStyle}>{author}</strong>
                    <span style={{ fontSize: 11, color: "var(--eng-muted)" }}>{timeAgo(c.created_at)} ago</span>
                  </div>
                  <p style={{ ...bodyTextStyle, marginTop: 4, whiteSpace: "pre-wrap" }}>{c.content}</p>
                </div>
              </div>
            );
          })
        )}

        <form onSubmit={handleSubmit} style={{ display: "grid", gap: 8 }}>
          <textarea
            value={body}
            onChange={(e) => setBody(e.target.value)}
            placeholder="Add a comment…"
            rows={3}
            className="text-base md:text-sm"
            style={textareaStyle}
            disabled={submitting}
          />
          {postError ? <div style={{ fontSize: 12, color: "var(--eng-red)" }}>{postError}</div> : null}
          <div style={{ display: "flex", justifyContent: "flex-end" }}>
            <button type="submit" disabled={submitting || !body.trim()} style={primaryButtonStyle}>
              {submitting ? "Posting…" : "Post comment"}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

const loadingStyle: CSSProperties = {
  display: "grid",
  gap: 12,
  placeItems: "center",
  padding: 60,
  color: "var(--eng-muted)",
  fontSize: 14,
};

const crumbSepStyle: CSSProperties = { color: "var(--eng-muted)" };
const crumbButtonStyle: CSSProperties = {
  background: "transparent",
  border: "none",
  color: "var(--eng-muted)",
  cursor: "pointer",
  padding: 0,
  fontSize: 12,
};

const secondaryButtonStyle: CSSProperties = {
  minHeight: 40,
  borderRadius: 10,
  border: "1px solid var(--eng-border)",
  background: "var(--eng-surface-2)",
  color: "var(--eng-fg)",
  padding: "0 14px",
  fontWeight: 600,
  cursor: "pointer",
};
const primaryButtonStyle: CSSProperties = {
  minHeight: 40,
  borderRadius: 10,
  padding: "0 14px",
  border: "1px solid color-mix(in oklch, var(--eng-accent) 55%, var(--eng-border))",
  background: "linear-gradient(135deg, var(--eng-accent), var(--eng-accent-2))",
  color: "white",
  fontWeight: 700,
};

const errorBannerStyle: CSSProperties = {
  padding: "10px 14px",
  borderRadius: 10,
  border: "1px solid color-mix(in oklch, var(--eng-red) 35%, var(--eng-border))",
  background: "color-mix(in oklch, var(--eng-red) 10%, transparent)",
  color: "var(--eng-red)",
  fontSize: 13,
  marginBottom: 12,
};

const tabBaseStyle: CSSProperties = { ...tabStyle, display: "inline-flex", alignItems: "center", gap: 8 };

const smallBadgeStyle: CSSProperties = {
  display: "inline-flex",
  alignItems: "center",
  justifyContent: "center",
  minWidth: 22,
  height: 20,
  borderRadius: 999,
  padding: "0 7px",
  fontSize: 11,
  fontWeight: 700,
  border: "1px solid var(--eng-border)",
  background: "var(--eng-surface-2)",
  color: "var(--eng-fg)",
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

const mainStackStyle: CSSProperties = { display: "grid", gap: 16, minWidth: 0 };
const asideStackStyle: CSSProperties = { display: "grid", gap: 16, width: 304 };
const panelHeadStyle: CSSProperties = {
  minHeight: 48,
  padding: "12px 14px",
  borderBottom: "1px solid var(--eng-border)",
  display: "flex",
  alignItems: "center",
  justifyContent: "space-between",
  gap: 10,
};
const panelTitleStyle: CSSProperties = { fontSize: 15, fontWeight: 680, margin: 0 };
const panelBodyStyle: CSSProperties = { padding: 14 };
const sectionHeadingStyle: CSSProperties = { margin: 0, fontSize: 18, color: "var(--eng-fg)" };
const rowBetweenStyle: CSSProperties = { display: "flex", alignItems: "center", justifyContent: "space-between", gap: 12 };
const bodyMutedStyle: CSSProperties = { color: "var(--eng-muted)", fontSize: 13, margin: 0 };
const bodyStrongStyle: CSSProperties = { color: "var(--eng-fg)", fontSize: 13 };
const bodyTextStyle: CSSProperties = { color: "var(--eng-fg)", fontSize: 13, lineHeight: 1.5 };
const smallAvatarStyle: CSSProperties = {
  width: 30,
  height: 30,
  borderRadius: 999,
  display: "inline-grid",
  placeItems: "center",
  color: "white",
  background: "color-mix(in oklch, var(--eng-accent) 55%, var(--eng-surface))",
  fontWeight: 700,
  fontSize: 11,
  flexShrink: 0,
};
const textareaStyle: CSSProperties = {
  width: "100%",
  background: "var(--eng-surface-2)",
  border: "1px solid var(--eng-border)",
  borderRadius: 10,
  padding: "10px 12px",
  color: "var(--eng-fg)",
  resize: "vertical",
  outline: "none",
  fontFamily: "inherit",
};
