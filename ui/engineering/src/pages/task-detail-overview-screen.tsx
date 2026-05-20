import type { CSSProperties } from "react";
import { useState, type FormEvent } from "react";
import { ProgressRing } from "./components/progress-ring";
import { StatusBadge } from "./components/status-badge";
import {
  contentGridStyle,
  crumbStyle,
  headerStackStyle,
  metaBarStyle,
  metaItemStyle,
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
import { useTask } from "../data/use-task";
import { addComment } from "../data/task-mutations";
import { getWorkflowStatus } from "../types/team";
import type { TeamTaskComment } from "../types/team";
import { labelFor, parentStatusFromWorkflow } from "../lib/workflow-status";
import { initialsOf, shortId, timeAgo } from "../lib/format";

interface TaskDetailOverviewScreenProps {
  teamId: string;
  taskId: string;
  onOpenEngineeringTab?: () => void;
  onBack?: () => void;
}

function asString(v: unknown): string {
  return typeof v === "string" ? v : "";
}

function asStringArray(v: unknown): string[] {
  if (!Array.isArray(v)) return [];
  return v.filter((item): item is string => typeof item === "string");
}

export function TaskDetailOverviewScreen({ teamId, taskId, onOpenEngineeringTab, onBack }: TaskDetailOverviewScreenProps) {
  const { detail, loading, error, refresh } = useTask(teamId, taskId);

  if (!detail && loading) {
    return <div style={loadingStyle}>Loading task…</div>;
  }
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

  const { task, comments, attachments } = detail;
  const ws = getWorkflowStatus(task);
  const parentStatus = ws ? parentStatusFromWorkflow(ws) : task.status;
  const meta = (task.metadata ?? {}) as Record<string, unknown>;

  const acceptanceCriteria = asStringArray(meta.acceptanceCriteria);
  const tags = asStringArray(meta.tags);
  const estimate = asString(meta.estimate);
  const component = asString(meta.component);

  const ownerLabel = task.owner_agent_key || (task.owner_agent_id ? shortId(task.owner_agent_id) : "Unassigned");
  const blockedBy = task.blocked_by ?? [];
  const progressPercent = typeof task.progress_percent === "number" ? task.progress_percent : 0;
  const stepLabel = task.progress_step || (ws ? labelFor(ws) : "");

  return (
    <div style={pageStyle}>
      <div style={headerStackStyle}>
        <div style={crumbStyle}>
          <button type="button" onClick={onBack} style={crumbButtonStyle}>Tasks</button>
          <span style={crumbSepStyle}>›</span>
          <span>{task.identifier ?? shortId(task.id)}</span>
        </div>
        <div style={titleRowStyle}>
          <div>
            <h1 style={pageTitleStyle}>{task.subject}</h1>
            <p style={subtitleStyle}>{task.identifier ?? task.id}</p>
          </div>
          {onOpenEngineeringTab ? (
            <button type="button" onClick={onOpenEngineeringTab} style={secondaryButtonStyle}>Open Engineering Tab</button>
          ) : null}
        </div>
        <div style={metaBarStyle}>
          <MetaItem label="Owner" value={ownerLabel} />
          <MetaItem label="Priority" value={`P${task.priority}`} tone={task.priority <= 1 ? "var(--eng-red)" : undefined} />
          <MetaItem label="Status" badge>
            <StatusBadge status={parentStatus.toUpperCase()} />
          </MetaItem>
          <MetaItem label="Created" value={task.created_at ? timeAgo(task.created_at) : "—"} />
          <MetaItem label="Updated" value={task.updated_at ? timeAgo(task.updated_at) : "—"} last />
        </div>
        <div style={tabsStyle}>
          <button type="button" style={{ ...tabBaseStyle, borderBottom: "2px solid var(--eng-accent)", color: "var(--eng-fg)" }}>
            <span>Overview</span>
          </button>
          <button type="button" onClick={onOpenEngineeringTab} style={{ ...tabBaseStyle, color: "var(--eng-muted)" }}>
            <span>Engineering</span>
          </button>
        </div>
      </div>

      {error ? <div style={errorBannerStyle}>{error}</div> : null}

      <div style={contentGridStyle}>
        <div style={mainStackStyle}>
          <div style={panelStyle}>
            <div style={panelHeadStyle}><h2 style={panelTitleStyle}>Task Description</h2></div>
            <div style={panelBodyStyle}>
              {task.description ? (
                <p style={paragraphStyle}>{task.description}</p>
              ) : (
                <p style={bodyMutedStyle}>No description provided.</p>
              )}
            </div>
          </div>

          {acceptanceCriteria.length > 0 ? (
            <div style={panelStyle}>
              <div style={panelHeadStyle}><h2 style={panelTitleStyle}>Acceptance Criteria</h2></div>
              <div style={{ ...panelBodyStyle, display: "grid", gap: 10 }}>
                {acceptanceCriteria.map((item) => (
                  <div key={item} style={criteriaRowStyle}>
                    <span style={checkStyle}>•</span>
                    <span style={bodyTextStyle}>{item}</span>
                  </div>
                ))}
              </div>
            </div>
          ) : null}

          <div style={panelStyle}>
            <div style={panelHeadStyle}>
              <h2 style={panelTitleStyle}>Progress</h2>
              {ws ? <span style={pillBadgePurpleStyle}>{labelFor(ws)}</span> : null}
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

          {(estimate || component || tags.length > 0) ? (
            <div style={panelStyle}>
              <div style={panelHeadStyle}><h2 style={panelTitleStyle}>Key Metadata</h2></div>
              <div style={{ ...panelBodyStyle, display: "grid", gap: 12 }}>
                {estimate ? <div style={rowBetweenStyle}><span style={bodyMutedStyle}>Estimate</span><b style={bodyStrongStyle}>{estimate}</b></div> : null}
                {component ? <div style={rowBetweenStyle}><span style={bodyMutedStyle}>Component</span><span style={pillBadgePurpleStyle}>{component}</span></div> : null}
                {tags.length > 0 ? (
                  <div style={{ display: "flex", flexWrap: "wrap", gap: 8 }}>
                    {tags.map((tag) => <span key={tag} style={tagStyle}>{tag}</span>)}
                  </div>
                ) : null}
              </div>
            </div>
          ) : null}

          <CommentsPanel
            teamId={teamId}
            taskId={taskId}
            comments={comments}
            onPosted={refresh}
          />
        </div>

        <aside style={asideStackStyle}>
          <div style={panelStyle}>
            <div style={panelHeadStyle}><h2 style={panelTitleStyle}>Owner</h2></div>
            <div style={{ ...panelBodyStyle, display: "flex", alignItems: "center", gap: 12 }}>
              <span style={avatarStyle}>{initialsOf(ownerLabel)}</span>
              <div>
                <strong style={bodyStrongStyle}>{ownerLabel}</strong>
                {task.created_by_agent_key ? (
                  <div style={bodyMutedStyle}>Created by {task.created_by_agent_key}</div>
                ) : null}
              </div>
            </div>
          </div>

          {ws ? (
            <div style={panelStyle}>
              <div style={panelHeadStyle}><h2 style={panelTitleStyle}>Workflow Stage</h2></div>
              <div style={panelBodyStyle}>
                <strong style={{ ...bodyStrongStyle, color: "var(--eng-accent-2)" }}>{labelFor(ws)}</strong>
                <p style={{ ...bodyMutedStyle, marginTop: 8 }}>Parent status: {parentStatus}</p>
              </div>
            </div>
          ) : null}

          {blockedBy.length > 0 ? (
            <div style={panelStyle}>
              <div style={panelHeadStyle}>
                <h2 style={panelTitleStyle}>Blocked by</h2>
                <span style={pillBadgeRedStyle}>{blockedBy.length}</span>
              </div>
              <div style={{ ...panelBodyStyle, display: "grid", gap: 10 }}>
                {blockedBy.map((id) => (
                  <div key={id} style={rowBetweenStyle}>
                    <span style={bodyTextStyle}>Task</span>
                    <span style={taskIdStyle}>{shortId(id)}</span>
                  </div>
                ))}
              </div>
            </div>
          ) : null}

          {attachments.length > 0 ? (
            <div style={panelStyle}>
              <div style={panelHeadStyle}>
                <h2 style={panelTitleStyle}>Attachments</h2>
                <span style={smallBadgeStyle}>{attachments.length}</span>
              </div>
              <div style={{ ...panelBodyStyle, display: "grid", gap: 10 }}>
                {attachments.map((att) => (
                  <div key={att.id} style={rowBetweenStyle}>
                    <span style={bodyTextStyle}>{att.path.split("/").pop()}</span>
                    <span style={taskIdStyle}>{(att.file_size / 1024).toFixed(0)} KB</span>
                  </div>
                ))}
              </div>
            </div>
          ) : null}

          <div style={panelStyle}>
            <div style={panelHeadStyle}><h2 style={panelTitleStyle}>Related Subtasks</h2></div>
            <div style={{ ...panelBodyStyle, color: "var(--eng-muted)", fontSize: 13 }}>
              Subtasks arrive in Phase B.
            </div>
          </div>
        </aside>
      </div>
    </div>
  );
}

interface MetaItemProps {
  label: string;
  value?: string;
  tone?: string;
  badge?: boolean;
  last?: boolean;
  children?: React.ReactNode;
}

function MetaItem({ label, value, tone, badge, last, children }: MetaItemProps) {
  return (
    <div style={{ ...metaItemStyle, borderRight: last ? "none" : "1px solid var(--eng-border)" }}>
      <span style={metaLabelStyle}>{label}</span>
      {badge && children ? children : (
        <strong style={{ ...metaValueStyle, color: tone ?? "var(--eng-fg)" }}>{value ?? "—"}</strong>
      )}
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
const secondaryButtonStyle: CSSProperties = { minHeight: 40, borderRadius: 10, border: "1px solid var(--eng-border)", background: "var(--eng-surface-2)", color: "var(--eng-fg)", padding: "0 14px", fontWeight: 600, cursor: "pointer" };
const primaryButtonStyle: CSSProperties = {
  minHeight: 40,
  borderRadius: 10,
  padding: "0 14px",
  border: "1px solid color-mix(in oklch, var(--eng-accent) 55%, var(--eng-border))",
  background: "linear-gradient(135deg, var(--eng-accent), var(--eng-accent-2))",
  color: "white",
  fontWeight: 700,
  cursor: "pointer",
};
const errorBannerStyle: CSSProperties = {
  margin: "0 0 12px",
  padding: "10px 14px",
  borderRadius: 10,
  border: "1px solid color-mix(in oklch, var(--eng-red) 35%, var(--eng-border))",
  background: "color-mix(in oklch, var(--eng-red) 10%, transparent)",
  color: "var(--eng-red)",
  fontSize: 13,
};
const metaLabelStyle: CSSProperties = { color: "var(--eng-muted)", fontSize: 12 };
const metaValueStyle: CSSProperties = { fontSize: 14, fontWeight: 700 };
const tabBaseStyle: CSSProperties = { ...tabStyle, display: "inline-flex", alignItems: "center", gap: 8 };
const smallBadgeStyle: CSSProperties = { display: "inline-flex", alignItems: "center", justifyContent: "center", minWidth: 22, height: 20, borderRadius: 999, padding: "0 7px", fontSize: 11, fontWeight: 700, border: "1px solid var(--eng-border)", background: "var(--eng-surface-2)", color: "var(--eng-fg)" };
const mainStackStyle: CSSProperties = { display: "grid", gap: 16, minWidth: 0 };
const asideStackStyle: CSSProperties = { display: "grid", gap: 16, width: 304 };
const panelHeadStyle: CSSProperties = { minHeight: 48, padding: "12px 14px", borderBottom: "1px solid var(--eng-border)", display: "flex", alignItems: "center", justifyContent: "space-between", gap: 10 };
const panelTitleStyle: CSSProperties = { fontSize: 15, fontWeight: 680, margin: 0 };
const panelBodyStyle: CSSProperties = { padding: 14 };
const paragraphStyle: CSSProperties = { margin: 0, color: "var(--eng-fg)", fontSize: 14, lineHeight: 1.6, whiteSpace: "pre-wrap" };
const rowBetweenStyle: CSSProperties = { display: "flex", alignItems: "center", justifyContent: "space-between", gap: 12 };
const bodyMutedStyle: CSSProperties = { color: "var(--eng-muted)", fontSize: 13, margin: 0 };
const bodyStrongStyle: CSSProperties = { color: "var(--eng-fg)", fontSize: 13 };
const bodyTextStyle: CSSProperties = { color: "var(--eng-fg)", fontSize: 13, lineHeight: 1.5 };
const pillBadgePurpleStyle: CSSProperties = { display: "inline-flex", alignItems: "center", justifyContent: "center", borderRadius: 999, padding: "4px 10px", fontSize: 11, fontWeight: 700, color: "var(--eng-accent)", background: "color-mix(in oklch, var(--eng-accent) 16%, transparent)", border: "1px solid color-mix(in oklch, var(--eng-accent) 40%, var(--eng-border))" };
const pillBadgeRedStyle: CSSProperties = { display: "inline-flex", alignItems: "center", justifyContent: "center", minWidth: 24, height: 22, borderRadius: 999, padding: "0 8px", fontSize: 11, fontWeight: 700, color: "var(--eng-red)", background: "color-mix(in oklch, var(--eng-red) 16%, transparent)", border: "1px solid color-mix(in oklch, var(--eng-red) 42%, var(--eng-border))" };
const tagStyle: CSSProperties = { display: "inline-flex", alignItems: "center", borderRadius: 999, padding: "4px 10px", fontSize: 11, fontWeight: 600, background: "var(--eng-surface-2)", border: "1px solid var(--eng-border)", color: "var(--eng-fg)" };
const criteriaRowStyle: CSSProperties = { display: "flex", alignItems: "flex-start", gap: 10 };
const checkStyle: CSSProperties = { color: "var(--eng-green)", fontWeight: 700, lineHeight: 1.4 };
const sectionHeadingStyle: CSSProperties = { margin: 0, fontSize: 18, color: "var(--eng-fg)" };
const avatarStyle: CSSProperties = { width: 40, height: 40, borderRadius: 999, display: "inline-grid", placeItems: "center", color: "white", background: "color-mix(in oklch, var(--eng-accent) 58%, var(--eng-surface))", fontWeight: 700 };
const smallAvatarStyle: CSSProperties = { width: 30, height: 30, borderRadius: 999, display: "inline-grid", placeItems: "center", color: "white", background: "color-mix(in oklch, var(--eng-accent) 55%, var(--eng-surface))", fontWeight: 700, fontSize: 11, flexShrink: 0 };
const taskIdStyle: CSSProperties = { color: "var(--eng-muted)", fontFamily: "var(--font-mono, ui-monospace, monospace)", fontSize: 12 };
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
