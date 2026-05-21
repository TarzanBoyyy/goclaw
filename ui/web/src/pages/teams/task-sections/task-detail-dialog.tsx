import { useState, useEffect, useCallback, useRef } from "react";
import {
  Dialog, DialogContent, DialogHeader, DialogTitle,
} from "@/components/ui/dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { ConfirmDialog } from "@/components/shared/confirm-dialog";
import {
  Trash2, ArrowUp, ArrowDown, ArrowRight, AlertTriangle, X,
} from "lucide-react";
import { useTranslation } from "react-i18next";
import { formatDate } from "@/lib/format";
import { useHttp } from "@/hooks/use-ws";
import { engineeringApi } from "@/api/engineering";
import { hasEngineeringSubtasks } from "@/types/engineering";
import type { EngineeringSubtask, EngineeringDocument } from "@/types/engineering";
import { useWsEvent } from "@/hooks/use-ws-event";
import { Events } from "@/api/protocol";
import type { TeamTaskData, TeamTaskComment, TeamTaskEvent, TeamTaskAttachment } from "@/types/team";
import type { TeamTaskEventPayload } from "@/types/team-events";
import { taskStatusBadgeVariant, isTerminalStatus } from "./task-utils";
import { TaskDetailContent } from "./task-detail-content";
import { TaskDetailAttachments } from "./task-detail-attachments";
import { TaskDetailComments } from "./task-detail-comments";
import { TaskDetailTimeline } from "./task-detail-timeline";
import { EngineeringWorkflowSection } from "./engineering-workflow-section";
import { EngineeringMarkdownModal } from "@/pages/engineering/engineering-markdown-modal";

/* ── Priority helpers (numeric: 1=low … 4=critical) ───────────── */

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

/* ── Metadata item ────────────────────────────────────────────── */

function MetaItem({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div>
      <dt className="text-xs text-muted-foreground mb-0.5">{label}</dt>
      <dd className="font-medium">{children}</dd>
    </div>
  );
}

/* ── Props ────────────────────────────────────────────────────── */

interface TaskDetailDialogProps {
  task: TeamTaskData;
  teamId: string;
  isTeamV2?: boolean;
  onClose: () => void;
  getTaskDetail: (teamId: string, taskId: string) => Promise<{
    task: TeamTaskData; comments: TeamTaskComment[];
    events: TeamTaskEvent[]; attachments: TeamTaskAttachment[];
  }>;
  deleteTask?: (teamId: string, taskId: string) => Promise<void>;
  onAddComment?: (teamId: string, taskId: string, content: string) => Promise<void>;
  taskLookup?: Map<string, string>;
  memberLookup?: Map<string, string>;
  emojiLookup?: Map<string, string>;
  onNavigateTask?: (taskId: string) => void;
}

export function TaskDetailDialog({
  task, teamId, isTeamV2, onClose,
  getTaskDetail, deleteTask, onAddComment, taskLookup, memberLookup, emojiLookup, onNavigateTask,
}: TaskDetailDialogProps) {
  const { t } = useTranslation("teams");
  const { t: tEng } = useTranslation("engineering");
  const http = useHttp();
  const [events, setEvents] = useState<TeamTaskEvent[]>([]);
  const [attachments, setAttachments] = useState<TeamTaskAttachment[]>([]);
  const [comments, setComments] = useState<TeamTaskComment[]>([]);
  const [subtasks, setSubtasks] = useState<EngineeringSubtask[]>([]);
  const [activeTab, setActiveTab] = useState<"overview" | "engineering">("overview");
  const [modalDoc, setModalDoc] = useState<EngineeringDocument | null>(null);
  const [modalDocs, setModalDocs] = useState<EngineeringDocument[]>([]);
  const openingDocumentRef = useRef(false);
  const [confirmDelete, setConfirmDelete] = useState(false);
  const [deleting, setDeleting] = useState(false);

  const loadDetail = useCallback(async () => {
    try {
      const res = await getTaskDetail(teamId, task.id);
      setEvents(res.events ?? []);
      setAttachments(res.attachments ?? []);
      setComments(res.comments ?? []);
    } catch { /* partial data acceptable */ }
  }, [getTaskDetail, teamId, task.id]);

  useEffect(() => {
    loadDetail();
    engineeringApi.listSubtasks(http, task.id)
      .then((r) => setSubtasks(r.subtasks))
      .catch(() => {});
  }, [loadDetail, http, task.id]);

  const isEngineeringEnabled = hasEngineeringSubtasks(subtasks);

  useEffect(() => {
    if (!isEngineeringEnabled) setActiveTab("overview");
  }, [isEngineeringEnabled]);

  const onCommentEvent = useCallback((payload: unknown) => {
    const p = payload as TeamTaskEventPayload;
    if (p?.task_id === task.id) loadDetail();
  }, [task.id, loadDetail]);
  useWsEvent(Events.TEAM_TASK_COMMENTED, onCommentEvent);

  const resolveMember = (id?: string) => (id && memberLookup?.get(id)) || undefined;
  const resolveEmoji = (id?: string) => (id && emojiLookup?.get(id)) || undefined;

  const handleDelete = async () => {
    if (!deleteTask) return;
    setDeleting(true);
    try { await deleteTask(teamId, task.id); onClose(); }
    catch { /* toast handled by hook */ }
    finally { setDeleting(false); setConfirmDelete(false); }
  };

  const ownerEmoji = resolveEmoji(task.owner_agent_id);
  const canDelete = deleteTask && isTerminalStatus(task.status);

  const handleAddComment = onAddComment
    ? async (content: string) => { await onAddComment(teamId, task.id, content); await loadDetail(); }
    : undefined;

  const overviewContent = (
    <div className="space-y-4">
      {/* Progress bar (V2) */}
      {isTeamV2 && task.progress_percent != null && task.progress_percent > 0 && !isTerminalStatus(task.status) && (() => {
        const pct = Math.min(100, Math.max(0, task.progress_percent));
        return (
          <div className="space-y-1">
            <div className="flex justify-between text-xs text-muted-foreground">
              <span>{t("tasks.detail.progress")}</span>
              <span>{pct}%</span>
            </div>
            <div className="h-2 w-full rounded-full bg-muted">
              <div className="h-2 rounded-full bg-primary transition-all" style={{ width: `${pct}%` }} />
            </div>
            {task.progress_step && <p className="text-xs text-muted-foreground">{task.progress_step}</p>}
          </div>
        );
      })()}

      {/* Follow-up banner (V2) */}
      {isTeamV2 && task.followup_at && task.status === "in_progress" && (
        <div className="rounded-md border border-amber-500/30 bg-amber-500/5 p-3">
          <p className="mb-1 text-xs font-semibold text-amber-700 dark:text-amber-400">
            {t("tasks.detail.followupStatus")}
          </p>
          {task.followup_message && (
            <p className="text-sm">
              <span className="text-xs text-muted-foreground">{t("tasks.detail.followupMessage")}</span>{" "}
              {task.followup_message}
            </p>
          )}
          <div className="mt-1 flex flex-wrap gap-3 text-xs text-muted-foreground">
            <span>
              {task.followup_max && task.followup_max > 0
                ? t("tasks.detail.followupCountMax", { count: task.followup_count ?? 0, max: task.followup_max })
                : t("tasks.detail.followupCount", { count: task.followup_count ?? 0 })}
            </span>
            {task.followup_at && (
              <span>
                {task.followup_max && task.followup_max > 0 && (task.followup_count ?? 0) >= task.followup_max
                  ? t("tasks.detail.followupDone")
                  : `${t("tasks.detail.followupNext")} ${formatDate(task.followup_at)}`}
              </span>
            )}
          </div>
        </div>
      )}

      {/* Metadata grid */}
      <dl className="grid grid-cols-1 gap-x-6 gap-y-3 rounded-lg bg-muted/30 p-4 text-sm sm:grid-cols-2 lg:grid-cols-3">
        <MetaItem label={t("tasks.detail.priority")}>
          <span className="flex items-center gap-1.5">
            <PriorityIcon priority={task.priority} />
            <span className="capitalize">{priorityLabel(task.priority)}</span>
          </span>
        </MetaItem>
        <MetaItem label={t("tasks.detail.owner")}>
          {ownerEmoji && <span className="mr-1">{ownerEmoji}</span>}
          {resolveMember(task.owner_agent_id) || task.owner_agent_key || "—"}
        </MetaItem>
        {task.task_type && task.task_type !== "general" && (
          <MetaItem label={t("tasks.detail.type")}>
            <Badge variant="outline" className="text-xs">{task.task_type}</Badge>
          </MetaItem>
        )}
        {task.created_at && (
          <MetaItem label={t("tasks.detail.created")}>{formatDate(task.created_at)}</MetaItem>
        )}
        {task.updated_at && (
          <MetaItem label={t("tasks.detail.updated")}>{formatDate(task.updated_at)}</MetaItem>
        )}
      </dl>

      {/* Blocked by */}
      {task.blocked_by && task.blocked_by.length > 0 && (
        <div className="text-sm">
          <span className="text-muted-foreground">{t("tasks.detail.blockedBy")}</span>
          <div className="mt-1 flex flex-wrap gap-1">
            {task.blocked_by.map((id) => (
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

      {/* Content sections */}
      <TaskDetailContent description={task.description} result={task.result} />

      {isTeamV2 && <TaskDetailAttachments attachments={attachments} />}

      {isTeamV2 && (
        <TaskDetailComments comments={comments} onAddComment={handleAddComment} />
      )}

      {isTeamV2 && (
        <TaskDetailTimeline events={events} resolveMember={resolveMember} />
      )}
    </div>
  );

  const bodyContent = isEngineeringEnabled ? (
    <>
      <div className="mb-4 flex shrink-0 gap-1 border-b">
        <button
          className={`border-b-2 px-3 py-1.5 text-sm font-medium transition-colors ${activeTab === "overview" ? "border-primary text-primary" : "border-transparent text-muted-foreground hover:text-foreground"}`}
          onClick={() => setActiveTab("overview")}
          type="button"
        >
          {t("tasks.detail.tabs.overview", { defaultValue: "Overview" })}
        </button>
        <button
          className={`border-b-2 px-3 py-1.5 text-sm font-medium transition-colors ${activeTab === "engineering" ? "border-primary text-primary" : "border-transparent text-muted-foreground hover:text-foreground"}`}
          onClick={() => setActiveTab("engineering")}
          type="button"
        >
          {tEng("tab.engineering")}
        </button>
      </div>

      {activeTab === "overview" ? overviewContent : (
        <EngineeringWorkflowSection
          taskId={task.id}
          workflowStatus={task.metadata?.workflowStatus}
          onRefresh={loadDetail}
          onDocumentPointerDown={() => { openingDocumentRef.current = true; }}
          onViewDocument={(doc, allDocs) => {
            openingDocumentRef.current = true;
            setModalDoc(doc);
            setModalDocs(allDocs);
          }}
        />
      )}
    </>
  ) : overviewContent;

  return (
    <>
      <Dialog open={!modalDoc} onOpenChange={() => {}}>
        <DialogContent showCloseButton={false} className="max-h-[85vh] w-[95vw] flex flex-col sm:max-w-4xl">
        {/* ── Header: badges + subject as title ── */}
        <DialogHeader>
          <div className="mb-1 flex items-center gap-2">
            {task.identifier && (
              <Badge variant="outline" className="font-mono text-xs">{task.identifier}</Badge>
            )}
            <Badge variant={taskStatusBadgeVariant(task.status)} className="text-xs">
              {task.status.replace(/_/g, " ")}
            </Badge>
          </div>
          <DialogTitle className="text-base sm:text-lg">{task.subject}</DialogTitle>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="absolute right-4 top-4 h-8 w-8"
            onClick={onClose}
          >
            <X className="h-4 w-4" />
            <span className="sr-only">{t("common:close", { defaultValue: "Close" })}</span>
          </Button>
        </DialogHeader>

        {/* ── Scrollable body ── */}
        <div className="min-h-0 overflow-y-auto -mx-4 px-4 sm:-mx-6 sm:px-6">
          {bodyContent}
        </div>

        {/* Footer */}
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

      {modalDoc && (
        <EngineeringMarkdownModal
          open={!!modalDoc}
          onClose={() => {
            openingDocumentRef.current = false;
            setModalDoc(null);
          }}
          taskId={task.id}
          documents={modalDocs}
          initialDocType={modalDoc.docType}
          onSaved={() => {
            engineeringApi.listDocuments(http, task.id)
              .then((r) => setModalDocs(r.documents.filter((doc) => doc.isActive)))
              .catch(() => {});
          }}
        />
      )}
    </>
  );
}
