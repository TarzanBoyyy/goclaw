import { useState, useEffect, useCallback } from "react";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { ConfirmDialog } from "@/components/shared/confirm-dialog";
import { Trash2, ArrowUp, ArrowDown, ArrowRight, AlertTriangle } from "lucide-react";
import { useTranslation } from "react-i18next";
import { formatDate } from "@/lib/format";
import { useAuthStore } from "@/stores/use-auth-store";
import { useWsEvent } from "@/hooks/use-ws-event";
import { Events } from "@/api/protocol";
import type { EngineeringTaskMetadata, TeamTaskData, TeamTaskComment, TeamTaskEvent, TeamTaskAttachment } from "@/types/team";
import { getEngineeringWorkflowStatus, formatEngineeringWorkflowStatus } from "@/types/team";
import type { TeamTaskEventPayload } from "@/types/team-events";
import { taskStatusBadgeVariant, isTerminalStatus } from "./task-utils";
import { TaskDetailContent } from "./task-detail-content";
import { TaskDetailAttachments } from "./task-detail-attachments";
import { TaskDetailComments } from "./task-detail-comments";
import { TaskDetailTimeline } from "./task-detail-timeline";

interface TaskChildrenSectionProps {
  title: string;
  tasks: TeamTaskData[];
  taskLookup?: Map<string, string>;
  onNavigateTask?: (taskId: string) => void;
}

function TaskChildrenSection({ title, tasks, taskLookup, onNavigateTask }: TaskChildrenSectionProps) {
  if (tasks.length === 0) return null;
  return (
    <div className="space-y-2 rounded-lg border bg-background p-3">
      <div className="text-sm font-semibold">{title}</div>
      <div className="space-y-2">
        {tasks.map((task) => {
          const md = (task.metadata ?? {}) as EngineeringTaskMetadata;
          return (
            <button
              key={task.id}
              type="button"
              onClick={() => onNavigateTask?.(task.id)}
              className="w-full rounded-md border px-3 py-2 text-left text-xs hover:bg-muted/40"
            >
              <div className="flex items-center justify-between gap-2">
                <span className="font-medium">{task.subject}</span>
                <Badge variant="outline" className="text-[10px]">{formatEngineeringWorkflowStatus(getEngineeringWorkflowStatus(task))}</Badge>
              </div>
              <div className="mt-1 flex flex-wrap gap-1 text-[10px] text-muted-foreground">
                <span>{String(md.taskType ?? "parent").replace(/_/g, " ")}</span>
                {md.discipline && <span>{md.discipline}</span>}
                {md.reviewStatus && <span>{md.reviewStatus.replace(/_/g, " ")}</span>}
                {md.reviewerUserId && <span>Reviewer: {md.reviewerUserId}</span>}
                {md.assigneeUserId && <span>Assignee: {md.assigneeUserId}</span>}
                {taskLookup?.has(task.id) && <span>Linked</span>}
              </div>
            </button>
          );
        })}
      </div>
    </div>
  );
}

const PRIORITY_CONFIG: Record<number, { icon: typeof ArrowUp; color: string; label: string }> = {
  4: { icon: AlertTriangle, color: "text-red-500", label: "critical" },
  3: { icon: ArrowUp, color: "text-orange-500", label: "high" },
  2: { icon: ArrowRight, color: "text-yellow-500", label: "medium" },
  1: { icon: ArrowDown, color: "text-muted-foreground", label: "low" },
};

function PriorityIcon({ priority }: { priority?: number }) {
  const cfg = priority != null ? PRIORITY_CONFIG[priority] : undefined;
  if (!cfg) return null;
  const Icon = cfg.icon;
  return <Icon className={`h-3.5 w-3.5 ${cfg.color}`} />;
}

function priorityLabel(priority?: number) {
  return priority != null ? (PRIORITY_CONFIG[priority]?.label ?? String(priority)) : "\u2014";
}

function actorHasRole(roles: string[] | undefined, want: string) {
  return roles?.includes(want) ?? false;
}

function workflowActionReason(action: string, task: TeamTaskData, userId: string, roles: string[] | undefined) {
  const meta = (task.metadata ?? {}) as EngineeringTaskMetadata;
  if (roles?.includes("owner") || roles?.includes("admin")) return "";
  switch (action) {
    case "pm_approve":
    case "request_architecture":
    case "assign_developer":
    case "submit_for_pm_review":
      if (userId && userId === meta.pmOwnerUserId) return "";
      if (actorHasRole(roles, "pm")) return "";
      return "Only assigned Human PM can do this.";
    case "approve_architecture_review":
    case "request_architecture_changes":
    case "reject_architecture_review":
      if (meta.discipline === "backend" && !actorHasRole(roles, "backend_reviewer")) return "Only assigned Backend Reviewer can approve this review.";
      if (meta.discipline === "frontend" && !actorHasRole(roles, "frontend_reviewer")) return "Only assigned Frontend Reviewer can approve this review.";
      return "";
    case "claim_task":
    case "approve_coding":
    case "start_testing":
    case "attach_mr":
      if (userId && userId === (meta.assigneeUserId ?? task.assignee_user_id)) return "";
      return "Only assigned developer can perform this action.";
    case "start_review":
    case "mark_merged":
      if (actorHasRole(roles, "maintainer") || actorHasRole(roles, "backend_reviewer") || actorHasRole(roles, "frontend_reviewer")) return "";
      return "Only maintainer or reviewer can perform this action.";
    default:
      return "";
  }
}

function MetaItem({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div>
      <dt className="mb-0.5 text-xs text-muted-foreground">{label}</dt>
      <dd className="font-medium">{children}</dd>
    </div>
  );
}

interface TaskDetailDialogProps {
  task: TeamTaskData;
  teamId: string;
  isTeamV2?: boolean;
  onClose: () => void;
  getTaskDetail: (teamId: string, taskId: string) => Promise<{
    task: TeamTaskData; comments: TeamTaskComment[];
    events: TeamTaskEvent[]; attachments: TeamTaskAttachment[];
  }>;
  getTaskChildren?: (teamId: string, parentTaskId: string) => Promise<{ tasks: TeamTaskData[]; count: number }>;
  deleteTask?: (teamId: string, taskId: string) => Promise<void>;
  onAddComment?: (teamId: string, taskId: string, content: string) => Promise<void>;
  updateTaskWorkflow?: (teamId: string, taskId: string, params: {
    action: string;
    comment?: string;
    payload?: Record<string, unknown>;
  }) => Promise<TeamTaskData>;
  onTaskUpdated?: (task: TeamTaskData) => void;
  taskLookup?: Map<string, string>;
  memberLookup?: Map<string, string>;
  emojiLookup?: Map<string, string>;
  onNavigateTask?: (taskId: string) => void;
}

export function TaskDetailDialog({
  task, teamId, isTeamV2, onClose,
  getTaskDetail, deleteTask, onAddComment, updateTaskWorkflow, taskLookup, memberLookup, emojiLookup, onNavigateTask,
  getTaskChildren,
  onTaskUpdated,
}: TaskDetailDialogProps) {
  const { t } = useTranslation("teams");
  const currentUserId = useAuthStore((s) => s.userId);
  const currentRole = useAuthStore((s) => s.role);
  const [currentTask, setCurrentTask] = useState(task);
  const [events, setEvents] = useState<TeamTaskEvent[]>([]);
  const [attachments, setAttachments] = useState<TeamTaskAttachment[]>([]);
  const [comments, setComments] = useState<TeamTaskComment[]>([]);
  const [childTasks, setChildTasks] = useState<TeamTaskData[]>([]);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [workflowUpdating, setWorkflowUpdating] = useState(false);

  const loadDetail = useCallback(async () => {
    try {
      const res = await getTaskDetail(teamId, currentTask.id);
      setCurrentTask(res.task ?? currentTask);
      setEvents(res.events ?? []);
      setAttachments(res.attachments ?? []);
      setComments(res.comments ?? []);
    } catch {
      /* partial data acceptable */
    }
  }, [getTaskDetail, teamId, currentTask.id]);

  useEffect(() => { setCurrentTask(task); }, [task]);
  useEffect(() => { loadDetail(); }, [loadDetail]);

  useEffect(() => {
    if (!getTaskChildren) return;
    const taskType = (currentTask.metadata?.taskType ?? "parent") as string;
    if (taskType !== "parent") {
      setChildTasks([]);
      return;
    }
    let cancelled = false;
    (async () => {
      try {
        const res = await getTaskChildren(teamId, currentTask.id);
        if (!cancelled) setChildTasks(res.tasks ?? []);
      } catch {
        if (!cancelled) setChildTasks([]);
      }
    })();
    return () => { cancelled = true; };
  }, [currentTask.id, currentTask.metadata?.taskType, getTaskChildren, teamId]);

  const onCommentEvent = useCallback((payload: unknown) => {
    const p = payload as TeamTaskEventPayload;
    if (p?.task_id === currentTask.id) loadDetail();
  }, [currentTask.id, loadDetail]);
  useWsEvent(Events.TEAM_TASK_COMMENTED, onCommentEvent);

  const resolveMember = (id?: string) => (id && memberLookup?.get(id)) || undefined;
  const resolveEmoji = (id?: string) => (id && emojiLookup?.get(id)) || undefined;

  const handleDelete = async () => {
    if (!deleteTask) return;
    setDeleting(true);
    try { await deleteTask(teamId, currentTask.id); onClose(); }
    catch { /* toast handled by hook */ }
    finally { setDeleting(false); setConfirmDelete(false); }
  };

  const ownerEmoji = resolveEmoji(currentTask.owner_agent_id);
  const canDelete = deleteTask && isTerminalStatus(currentTask.status);
  const metadata = (currentTask.metadata ?? {}) as EngineeringTaskMetadata;
  const workflowStatus = getEngineeringWorkflowStatus(currentTask);
  const workflowRoles = Array.isArray(metadata.workflowRoles) ? (metadata.workflowRoles as string[]) : [];
  const taskType = metadata.taskType ?? "parent";

  const actionButtons = [
    { action: "submit_for_pm_review", label: "Submit for PM Review", show: taskType === "parent" && workflowStatus === "DRAFT" },
    { action: "request_architecture", label: "Request Architecture", show: taskType === "parent" && (workflowStatus === "DRAFT" || workflowStatus === "PM_REVIEW" || workflowStatus === "ARCHITECTURE_READY") },
    { action: "pm_approve", label: "PM Approve", show: taskType === "parent" && (workflowStatus === "PM_REVIEW" || workflowStatus === "ARCHITECTURE_READY") },
    { action: "assign_developer", label: "Assign Developer", show: taskType === "parent" && workflowStatus === "PM_APPROVED" },
    { action: "claim_task", label: "Claim Task", show: taskType === "implementation_subtask" && workflowStatus === "READY_FOR_DEV" },
    { action: "approve_coding", label: "Start Coding", show: taskType === "implementation_subtask" && workflowStatus === "DEV_CLAIMED" },
    { action: "start_testing", label: "Start Testing", show: taskType === "implementation_subtask" && workflowStatus === "CODING" },
    { action: "attach_mr", label: "Attach MR", show: taskType === "implementation_subtask" && workflowStatus === "TESTING" },
    { action: "start_review", label: "Start Review", show: workflowStatus === "MR_CREATED" },
    { action: "mark_merged", label: "Mark Merged", show: workflowStatus === "IN_REVIEW" },
    { action: "reject", label: "Reject", show: workflowStatus !== "MERGED" && workflowStatus !== "REJECTED" },
  ].filter((item) => item.show).map((item) => ({
    ...item,
    reason: workflowActionReason(item.action, currentTask, currentUserId, workflowRoles.length > 0 ? workflowRoles : [currentRole].filter(Boolean)),
  }));

  const handleAddComment = onAddComment
    ? async (content: string) => { await onAddComment(teamId, currentTask.id, content); await loadDetail(); }
    : undefined;

  const handleWorkflowAction = async (
    action: string,
    payload: Record<string, unknown> = {},
    comment = "",
  ) => {
    if (!updateTaskWorkflow) return;
    setWorkflowUpdating(true);
    try {
      const updated = await updateTaskWorkflow(teamId, currentTask.id, { action, payload, comment });
      setCurrentTask(updated);
      onTaskUpdated?.(updated);
    } finally {
      setWorkflowUpdating(false);
    }
  };

  return (
    <Dialog open onOpenChange={() => onClose()}>
      <DialogContent className="flex max-h-[85vh] w-[95vw] flex-col sm:max-w-4xl">
        <DialogHeader>
          <div className="mb-1 flex items-center gap-2">
            {currentTask.identifier && (
              <Badge variant="outline" className="font-mono text-xs">{currentTask.identifier}</Badge>
            )}
            <Badge variant={taskStatusBadgeVariant(currentTask.status)} className="text-xs">
              {currentTask.status.replace(/_/g, " ")}
            </Badge>
          </div>
          <DialogTitle className="text-base sm:text-lg">{currentTask.subject}</DialogTitle>
        </DialogHeader>

        <div className="min-h-0 space-y-4 overflow-y-auto -mx-4 px-4 sm:-mx-6 sm:px-6">
          {isTeamV2 && currentTask.progress_percent != null && currentTask.progress_percent > 0 && !isTerminalStatus(currentTask.status) && (() => {
            const pct = Math.min(100, Math.max(0, currentTask.progress_percent));
            return (
              <div className="space-y-1">
                <div className="flex justify-between text-xs text-muted-foreground">
                  <span>{t("tasks.detail.progress")}</span>
                  <span>{pct}%</span>
                </div>
                <div className="h-2 w-full rounded-full bg-muted">
                  <div className="h-2 rounded-full bg-primary transition-all" style={{ width: `${pct}%` }} />
                </div>
                {currentTask.progress_step && <p className="text-xs text-muted-foreground">{currentTask.progress_step}</p>}
              </div>
            );
          })()}

          {isTeamV2 && currentTask.followup_at && currentTask.status === "in_progress" && (
            <div className="rounded-md border border-amber-500/30 bg-amber-500/5 p-3">
              <p className="mb-1 text-xs font-semibold text-amber-700 dark:text-amber-400">
                {t("tasks.detail.followupStatus")}
              </p>
              {currentTask.followup_message && (
                <p className="text-sm">
                  <span className="text-xs text-muted-foreground">{t("tasks.detail.followupMessage")}</span>{" "}
                  {currentTask.followup_message}
                </p>
              )}
              <div className="mt-1 flex flex-wrap gap-3 text-xs text-muted-foreground">
                <span>
                  {currentTask.followup_max && currentTask.followup_max > 0
                    ? t("tasks.detail.followupCountMax", { count: currentTask.followup_count ?? 0, max: currentTask.followup_max })
                    : t("tasks.detail.followupCount", { count: currentTask.followup_count ?? 0 })}
                </span>
                {currentTask.followup_at && (
                  <span>
                    {currentTask.followup_max && currentTask.followup_max > 0 && (currentTask.followup_count ?? 0) >= currentTask.followup_max
                      ? t("tasks.detail.followupDone")
                      : `${t("tasks.detail.followupNext")} ${formatDate(currentTask.followup_at)}`}
                  </span>
                )}
              </div>
            </div>
          )}

          <dl className="grid grid-cols-1 gap-x-6 gap-y-3 rounded-lg bg-muted/30 p-4 text-sm sm:grid-cols-2 lg:grid-cols-3">
            <MetaItem label={t("tasks.detail.priority")}>
              <span className="flex items-center gap-1.5">
                <PriorityIcon priority={currentTask.priority} />
                <span className="capitalize">{priorityLabel(currentTask.priority)}</span>
              </span>
            </MetaItem>
            <MetaItem label={t("tasks.detail.owner")}>
              {ownerEmoji && <span className="mr-1">{ownerEmoji}</span>}
              {resolveMember(currentTask.owner_agent_id) || currentTask.owner_agent_key || "\u2014"}
            </MetaItem>
            {currentTask.task_type && currentTask.task_type !== "general" && (
              <MetaItem label={t("tasks.detail.type")}>
                <Badge variant="outline" className="text-xs">{currentTask.task_type}</Badge>
              </MetaItem>
            )}
            {currentTask.created_at && (
              <MetaItem label={t("tasks.detail.created")}>{formatDate(currentTask.created_at)}</MetaItem>
            )}
            {currentTask.updated_at && (
              <MetaItem label={t("tasks.detail.updated")}>{formatDate(currentTask.updated_at)}</MetaItem>
            )}
          </dl>

          <div className="space-y-3 rounded-lg border bg-muted/20 p-4 text-sm">
            <div className="flex flex-wrap items-center gap-2">
              <h3 className="text-sm font-semibold">Engineering Workflow</h3>
              <Badge variant="secondary">{formatEngineeringWorkflowStatus(workflowStatus)}</Badge>
              {(metadata.taskType || currentTask.task_type) && <Badge variant="outline" className="text-[10px]">{String(metadata.taskType ?? currentTask.task_type ?? "parent").replace(/_/g, " ")}</Badge>}
              {metadata.discipline && <Badge variant="outline" className="text-[10px] capitalize">{metadata.discipline}</Badge>}
              {metadata.reviewStatus && (
                <Badge
                  variant="outline"
                  className={
                    "text-[10px] " +
                    (metadata.reviewStatus === "APPROVED"
                      ? "border-green-500/50 text-green-600 dark:text-green-400"
                      : metadata.reviewStatus === "REJECTED" || metadata.reviewStatus === "REQUEST_CHANGES"
                        ? "border-red-500/50 text-red-600 dark:text-red-400"
                        : "")
                  }
                >
                  {metadata.reviewStatus.replace(/_/g, " ")}
                </Badge>
              )}
              {metadata.pmApproved && <Badge variant="outline" className="text-[10px]">PM approved</Badge>}
              {metadata.architectureApproved && <Badge variant="outline" className="text-[10px]">Architecture ready</Badge>}
            </div>

            <dl className="grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-3">
              <MetaItem label="Raw Workflow Value">{String(metadata.workflowStatus ?? "DRAFT")}</MetaItem>
              <MetaItem label="GoClaw Status">{currentTask.status}</MetaItem>
              <MetaItem label="Task Type">{String(metadata.taskType ?? currentTask.task_type ?? "parent")}</MetaItem>
              <MetaItem label="Discipline">{String(metadata.discipline ?? "fullstack")}</MetaItem>
              <MetaItem label="Parent Task">{String(metadata.parentTaskId ?? currentTask.parent_id ?? "\u2014")}</MetaItem>
              <MetaItem label="PM Owner">{String(metadata.pmOwnerUserId ?? "\u2014")}</MetaItem>
              <MetaItem label="BE Reviewer">{String(metadata.beReviewerUserId ?? "\u2014")}</MetaItem>
              <MetaItem label="FE Reviewer">{String(metadata.feReviewerUserId ?? "\u2014")}</MetaItem>
              <MetaItem label="BE Developer">{String(metadata.beDeveloperUserId ?? "\u2014")}</MetaItem>
              <MetaItem label="FE Developer">{String(metadata.feDeveloperUserId ?? "\u2014")}</MetaItem>
              <MetaItem label="Reviewer User">{String(metadata.reviewerUserId ?? "\u2014")}</MetaItem>
              <MetaItem label="Assignee User">{String(metadata.assigneeUserId ?? currentTask.assignee_user_id ?? "\u2014")}</MetaItem>
              <MetaItem label="Review Status">{String(metadata.reviewStatus ?? "PENDING")}</MetaItem>
              <MetaItem label="PM Approved">{String(Boolean(metadata.pmApproved))}</MetaItem>
              <MetaItem label="Architecture Approved">{String(Boolean(metadata.architectureApproved))}</MetaItem>
              <MetaItem label="Coding Plan Ready">{String(Boolean(metadata.codingPlanReady))}</MetaItem>
              <MetaItem label="Repo">{String(metadata.repo ?? "\u2014")}</MetaItem>
              <MetaItem label="Base Branch">{String(metadata.baseBranch ?? "\u2014")}</MetaItem>
              <MetaItem label="Branch">{String(metadata.branchName ?? "\u2014")}</MetaItem>
              <MetaItem label="Merge request">
                {metadata.mergeRequestUrl ? (
                  <a className="text-primary underline-offset-2 hover:underline" href={String(metadata.mergeRequestUrl)} target="_blank" rel="noreferrer">
                    Open MR
                  </a>
                ) : "\u2014"}
              </MetaItem>
            </dl>

            {metadata.codingPlan && (
              <div className="rounded-md border bg-background p-3 text-xs text-muted-foreground">
                <div className="mb-1 font-medium text-foreground">Coding Plan</div>
                <pre className="max-h-32 overflow-auto whitespace-pre-wrap">{String(metadata.codingPlan)}</pre>
              </div>
            )}

            {metadata.architecturePackage && (
              <div className="rounded-md border bg-background p-3 text-xs text-muted-foreground">
                <div className="mb-1 font-medium text-foreground">Architecture Package</div>
                <pre className="max-h-32 overflow-auto whitespace-pre-wrap">{JSON.stringify(metadata.architecturePackage, null, 2)}</pre>
              </div>
            )}

            {(metadata.parentTaskId || currentTask.parent_id) && (
              <div className="flex items-center gap-2 text-xs text-muted-foreground">
                <span>Parent task:</span>
                <Badge
                  variant="outline"
                  className={"text-xs" + (onNavigateTask ? " max-w-[200px] cursor-pointer truncate hover:bg-accent" : " max-w-[200px] truncate")}
                  onClick={
                    onNavigateTask
                      ? () => onNavigateTask(String(metadata.parentTaskId || currentTask.parent_id || ""))
                      : undefined
                  }
                >
                  {taskLookup?.get(String(metadata.parentTaskId || currentTask.parent_id || "")) ||
                    String(metadata.parentTaskId || currentTask.parent_id).slice(0, 8)}
                </Badge>
              </div>
            )}

            <TaskChildrenSection title="Architecture Review Subtasks" tasks={childTasks.filter((t) => (t.metadata?.taskType ?? t.task_type) === "architecture_review_subtask")} taskLookup={taskLookup} onNavigateTask={onNavigateTask} />
            <TaskChildrenSection title="Coding Plan Subtasks" tasks={childTasks.filter((t) => (t.metadata?.taskType ?? t.task_type) === "coding_plan_subtask")} taskLookup={taskLookup} onNavigateTask={onNavigateTask} />
            <TaskChildrenSection title="Implementation Subtasks" tasks={childTasks.filter((t) => (t.metadata?.taskType ?? t.task_type) === "implementation_subtask")} taskLookup={taskLookup} onNavigateTask={onNavigateTask} />

            {updateTaskWorkflow && (
              <div className="flex flex-wrap gap-2">
                {actionButtons.map((item) => {
                  const disabled = workflowUpdating || !!item.reason;
                  const label = item.reason ? `${item.label} · ${item.reason}` : item.label;
                  return (
                    <Button
                      key={item.action}
                      size="sm"
                      variant={item.action === "reject" ? "destructive" : "outline"}
                      disabled={disabled}
                      title={item.reason || undefined}
                      onClick={() => {
                        if (item.action === "attach_mr") {
                          return handleWorkflowAction(item.action, { mergeRequestUrl: task.metadata?.mergeRequestUrl ?? "" });
                        }
                        if (item.action === "mark_merged") {
                          return handleWorkflowAction(item.action, { mergeRequestUrl: task.metadata?.mergeRequestUrl ?? "", mergedAt: new Date().toISOString() });
                        }
                        if (item.action === "reject") {
                          return handleWorkflowAction(item.action, {}, "Rejected from UI");
                        }
                        return handleWorkflowAction(item.action);
                      }}
                    >
                      {label}
                    </Button>
                  );
                })}
              </div>
            )}
          </div>

          {currentTask.blocked_by && currentTask.blocked_by.length > 0 && (
            <div className="text-sm">
              <span className="text-muted-foreground">{t("tasks.detail.blockedBy")}</span>
              <div className="mt-1 flex flex-wrap gap-1">
                {currentTask.blocked_by.map((id) => (
                  <Badge
                    key={id}
                    variant="outline"
                    className={"text-xs" + (onNavigateTask ? " cursor-pointer hover:bg-accent" : "")}
                    onClick={onNavigateTask ? () => onNavigateTask(id) : undefined}
                  >
                    {taskLookup?.get(id) || id.slice(0, 8)}
                  </Badge>
                ))}
              </div>
            </div>
          )}

          <Separator />

          <TaskDetailContent description={currentTask.description} result={currentTask.result} />

          {isTeamV2 && <TaskDetailAttachments attachments={attachments} />}

          {isTeamV2 && <TaskDetailComments comments={comments} onAddComment={handleAddComment} />}

          {isTeamV2 && <TaskDetailTimeline events={events} resolveMember={resolveMember} />}
        </div>

        {canDelete && (
          <div className="flex justify-end border-t pt-3">
            <Button variant="destructive" size="sm" onClick={() => setConfirmDelete(true)}>
              <Trash2 className="mr-1.5 h-3.5 w-3.5" />
              {t("tasks.delete")}
            </Button>
          </div>
        )}

        <ConfirmDialog
          open={confirmDelete}
          onOpenChange={setConfirmDelete}
          title={t("tasks.delete")}
          description={t("tasks.deleteConfirm")}
          confirmLabel={t("tasks.delete")}
          variant="destructive"
          onConfirm={handleDelete}
          loading={deleting}
        />
      </DialogContent>
    </Dialog>
  );
}
