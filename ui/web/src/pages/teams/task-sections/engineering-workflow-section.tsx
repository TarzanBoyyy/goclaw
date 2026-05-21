import { useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { MarkdownRenderer } from "@/components/shared/markdown-renderer";
import { engineeringApi } from "@/api/engineering";
import { useHttp } from "@/hooks/use-ws";
import { formatDate } from "@/lib/format";
import { EngineeringGateButtons } from "@/pages/engineering/engineering-gate-buttons";
import type {
  EngineeringActivity,
  EngineeringComment,
  EngineeringDocument,
  EngineeringProgressSnapshot,
  EngineeringRepoLink,
  EngineeringSubtask,
} from "@/types/engineering";

interface EngineeringWorkflowSectionProps {
  taskId: string;
  workflowStatus?: string;
  onRefresh?: () => void;
  onDocumentPointerDown?: () => void;
  onViewDocument?: (doc: EngineeringDocument, allDocs: EngineeringDocument[]) => void;
}

function groupByDocType(documents: EngineeringDocument[]): Record<string, EngineeringDocument[]> {
  return documents.reduce<Record<string, EngineeringDocument[]>>((acc, doc) => {
    const key = doc.docType;
    const list = acc[key] ?? (acc[key] = []);
    list.push(doc);
    return acc;
  }, {});
}

function statusClass(status: EngineeringSubtask["status"]): string {
  switch (status) {
    case "COMPLETED":
      return "border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-400";
    case "IN_PROGRESS":
    case "IN_REVIEW":
    case "QA_TESTING":
      return "border-blue-500/30 bg-blue-500/10 text-blue-700 dark:text-blue-400";
    case "BLOCKED":
      return "border-red-500/30 bg-red-500/10 text-red-700 dark:text-red-400";
    case "CANCELLED":
      return "border-muted-foreground/30 bg-muted text-muted-foreground";
    default:
      return "border-muted-foreground/20 bg-muted/60 text-foreground";
  }
}

export function EngineeringWorkflowSection({ taskId, workflowStatus, onRefresh, onDocumentPointerDown, onViewDocument }: EngineeringWorkflowSectionProps) {
  const { t } = useTranslation("engineering");
  const http = useHttp();

  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [subtasks, setSubtasks] = useState<EngineeringSubtask[]>([]);
  const [documents, setDocuments] = useState<EngineeringDocument[]>([]);
  const [repoLinks, setRepoLinks] = useState<EngineeringRepoLink[]>([]);
  const [comments, setComments] = useState<EngineeringComment[]>([]);
  const [progress, setProgress] = useState<EngineeringProgressSnapshot | null>(null);
  const [activity, setActivity] = useState<EngineeringActivity[]>([]);
  const [expandedSubtaskId, setExpandedSubtaskId] = useState<string | null>(null);
  const [newComment, setNewComment] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const loadAll = async () => {
    setLoading(true);
    setError(null);

    const results = await Promise.allSettled([
      engineeringApi.listSubtasks(http, taskId),
      engineeringApi.listDocuments(http, taskId),
      engineeringApi.listRepoLinks(http, taskId),
      engineeringApi.listComments(http, taskId),
      engineeringApi.getProgress(http, taskId),
      engineeringApi.listActivity(http, taskId),
    ]);

    const [subtasksRes, documentsRes, repoLinksRes, commentsRes, progressRes, activityRes] = results;

    if (subtasksRes.status === "fulfilled") setSubtasks(subtasksRes.value.subtasks);
    else setError(t("page.loadError", { defaultValue: "Failed to load engineering workflow" }));

    if (documentsRes.status === "fulfilled") setDocuments(documentsRes.value.documents.filter((doc) => doc.isActive));
    else setError(t("page.loadError", { defaultValue: "Failed to load engineering workflow" }));

    if (repoLinksRes.status === "fulfilled") setRepoLinks(repoLinksRes.value.repoLinks);
    else setError(t("page.loadError", { defaultValue: "Failed to load engineering workflow" }));

    if (commentsRes.status === "fulfilled") setComments(commentsRes.value.comments);
    else setError(t("page.loadError", { defaultValue: "Failed to load engineering workflow" }));

    if (progressRes.status === "fulfilled") setProgress(progressRes.value);
    else if (progressRes.status === "rejected") {
      const status = (progressRes.reason as { status?: number; message?: string } | undefined)?.status;
      if (status !== 404) setError(t("page.loadError", { defaultValue: "Failed to load engineering workflow" }));
    }

    if (activityRes.status === "fulfilled") setActivity(activityRes.value.activity.slice(0, 20));
    else setError(t("page.loadError", { defaultValue: "Failed to load engineering workflow" }));

    setLoading(false);
  };

  useEffect(() => {
    let cancelled = false;
    void (async () => {
      await loadAll();
      if (cancelled) return;
    })();

    return () => {
      cancelled = true;
    };
     
  }, [http, taskId]);

  const activeDocuments = useMemo(() => documents.filter((doc) => doc.isActive), [documents]);
  const groupedDocuments = useMemo(() => groupByDocType(activeDocuments), [activeDocuments]);

  const commentsBySubtask = useMemo(() => {
    const map = new Map<string, EngineeringComment[]>();
    comments.forEach((comment) => {
      if (!comment.subtaskId) return;
      const list = map.get(comment.subtaskId) ?? [];
      list.push(comment);
      map.set(comment.subtaskId, list);
    });
    return map;
  }, [comments]);

  const handleSubmitComment = async () => {
    const body = newComment.trim();
    if (!body) return;
    setSubmitting(true);
    try {
      await engineeringApi.addComment(http, taskId, { body });
      setNewComment("");
      const res = await engineeringApi.listComments(http, taskId);
      setComments(res.comments);
    } catch {
      setError(t("page.loadError", { defaultValue: "Failed to load engineering workflow" }));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="space-y-4">
      {loading && <p className="text-sm text-muted-foreground">Loading engineering workflow...</p>}
      {error && <p className="rounded-md border border-destructive/30 bg-destructive/5 px-3 py-2 text-sm text-destructive">{error}</p>}

      {!loading && progress && (
        <div className="space-y-1">
          <div className="flex justify-between text-xs text-muted-foreground">
            <span>{t("progress.title")}</span>
            <span>{progress.progressPercent}%</span>
          </div>
          <div className="h-2 w-full rounded-full bg-muted">
            <div className="h-2 rounded-full bg-primary transition-all" style={{ width: `${progress.progressPercent}%` }} />
          </div>
          {progress.progressStep && <p className="text-xs text-muted-foreground">{t("progress.step", { step: progress.progressStep })}</p>}
        </div>
      )}

      {workflowStatus && (
        <div className="flex items-center gap-2 text-sm">
          <span className="text-muted-foreground">Workflow status:</span>
          <Badge variant="outline" className="text-xs">
            {workflowStatus}
          </Badge>
        </div>
      )}

      <EngineeringGateButtons
        taskId={taskId}
        workflowStatus={workflowStatus}
        onSuccess={() => {
          void loadAll()
          onRefresh?.()
        }}
      />

      <Separator />

      <div className="space-y-3">
        <div className="flex items-center justify-between">
          <h3 className="text-sm font-medium">{t("rail.activeSubtasks", { defaultValue: "Subtasks" })}</h3>
        </div>
        {subtasks.length > 0 ? (
          <div className="space-y-2">
            {subtasks.map((subtask) => {
              const expanded = expandedSubtaskId === subtask.id;
              return (
                <div key={subtask.id} className="rounded-md border">
                  <button
                    type="button"
                    className="flex w-full flex-col gap-2 p-3 text-left"
                    onClick={() => setExpandedSubtaskId((current) => (current === subtask.id ? null : subtask.id))}
                  >
                    <div className="flex flex-wrap items-center gap-2">
                      <span className="text-sm font-medium">{subtask.title}</span>
                      <Badge variant="outline" className={`text-xs ${statusClass(subtask.status)}`}>
                        {t(`status.${subtask.status}`, { defaultValue: subtask.status })}
                      </Badge>
                    </div>
                    <div className="text-xs text-muted-foreground">
                      {(subtask.ownerEmoji || subtask.ownerDisplayName || subtask.ownerAgentKey) && (
                        <span>{subtask.ownerEmoji ? `${subtask.ownerEmoji} ` : ""}{subtask.ownerDisplayName || subtask.ownerAgentKey || "Unknown owner"}</span>
                      )}
                    </div>
                    {subtask.status === "BLOCKED" && subtask.blockedReason && (
                      <p className="text-xs text-destructive">{subtask.blockedReason}</p>
                    )}
                  </button>

                  {expanded && (
                    <div className="border-t bg-muted/20 p-3 space-y-3">
                      <div className="space-y-2">
                        <p className="text-xs font-medium uppercase tracking-wide text-muted-foreground">
                          {t("documents.title")}
                        </p>
                        {activeDocuments.length > 0 ? (
                          <div className="space-y-2">
                            {activeDocuments.map((doc) => (
                              <div key={doc.id} className="flex items-center justify-between gap-3 rounded-md border bg-background px-3 py-2 text-sm">
                                <div className="min-w-0">
                                  <p className="truncate font-medium">{t(`docType.${doc.docType}`, { defaultValue: doc.docType })}</p>
                                  <p className="truncate text-xs text-muted-foreground">{doc.title}</p>
                                </div>
                                <Button
                                  variant="outline"
                                  size="sm"
                                  onPointerDown={(event) => {
                                    onDocumentPointerDown?.();
                                    event.stopPropagation();
                                  }}
                                  onClick={(event) => {
                                    event.stopPropagation();
                                    onViewDocument?.(doc, activeDocuments);
                                  }}
                                >
                                  {t("modal.viewDocument")}
                                </Button>
                              </div>
                            ))}
                          </div>
                        ) : (
                          <p className="text-sm text-muted-foreground">{t("documents.empty")}</p>
                        )}
                      </div>

                      <div className="space-y-2">
                        <p className="text-xs font-medium uppercase tracking-wide text-muted-foreground">
                          {t("comments.title")}
                        </p>
                        {commentsBySubtask.get(subtask.id)?.length ? (
                          <div className="space-y-2">
                            {commentsBySubtask.get(subtask.id)?.map((comment) => (
                              <div key={comment.id} className="rounded-md border bg-background p-3 text-sm">
                                <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
                                  <span>{comment.authorAgentId || comment.authorUserId || t("page.emptyState", { defaultValue: "Unknown" })}</span>
                                  <span>{formatDate(comment.createdAt)}</span>
                                </div>
                                <MarkdownRenderer content={comment.body} className="mt-2 text-sm" />
                              </div>
                            ))}
                          </div>
                        ) : (
                          <p className="text-sm text-muted-foreground">{t("comments.empty")}</p>
                        )}
                      </div>
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        ) : (
          <p className="text-sm text-muted-foreground">{t("page.emptyState", { defaultValue: "No subtasks found" })}</p>
        )}
      </div>

      <Separator />

      <div className="space-y-3">
        <div className="flex items-center justify-between">
          <h3 className="text-sm font-medium">{t("documents.title")}</h3>
        </div>
        {activeDocuments.length > 0 ? (
          <div className="space-y-4">
            {Object.entries(groupedDocuments).map(([docType, docs]) => (
              <div key={docType} className="space-y-2">
                <p className="text-xs font-medium uppercase tracking-wide text-muted-foreground">
                  {t(`docType.${docType}`, { defaultValue: docType })}
                </p>
                <div className="space-y-2">
                  {docs.map((doc) => (
                    <div key={doc.id} className="flex items-center justify-between gap-3 rounded-md border bg-background px-3 py-2 text-sm">
                      <div className="min-w-0">
                        <p className="truncate font-medium">{doc.title}</p>
                        <p className="truncate text-xs text-muted-foreground">v{doc.version}</p>
                      </div>
                      <Button
                        variant="outline"
                        size="sm"
                        onPointerDown={(event) => {
                          onDocumentPointerDown?.();
                          event.stopPropagation();
                        }}
                        onClick={(event) => {
                          event.stopPropagation();
                          onViewDocument?.(doc, activeDocuments);
                        }}
                      >
                        {t("modal.viewDocument")}
                      </Button>
                    </div>
                  ))}
                </div>
              </div>
            ))}
          </div>
        ) : (
          <p className="text-sm text-muted-foreground">{t("documents.empty")}</p>
        )}
      </div>

      <Separator />

      <div className="space-y-3">
        <h3 className="text-sm font-medium">{t("repoLinks.title")}</h3>
        {repoLinks.length > 0 ? (
          <div className="space-y-2">
            {repoLinks.map((link) => (
              <div key={link.id} className="rounded-md border bg-background p-3 text-sm">
                <div className="flex flex-wrap items-center gap-2">
                  <Badge variant="outline" className="text-xs">{link.linkType}</Badge>
                  <a className="max-w-[40ch] truncate text-primary underline-offset-4 hover:underline" href={link.repoUrl} target="_blank" rel="noreferrer">
                    {link.repoUrl.length > 40 ? `${link.repoUrl.slice(0, 37)}...` : link.repoUrl}
                  </a>
                </div>
                <div className="mt-1 flex flex-wrap gap-2 text-xs text-muted-foreground">
                  {link.branchName && <span>{link.branchName}</span>}
                  {link.pullRequestNumber && <span>#{link.pullRequestNumber}</span>}
                </div>
              </div>
            ))}
          </div>
        ) : (
          <p className="text-sm text-muted-foreground">{t("repoLinks.empty")}</p>
        )}
      </div>

      <Separator />

      <div className="space-y-3">
        <h3 className="text-sm font-medium">{t("comments.title")}</h3>
        {comments.length > 0 ? (
          <div className="space-y-2">
            {comments.map((comment) => (
              <div key={comment.id} className="rounded-md border bg-background p-3 text-sm">
                <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground">
                  <span>{comment.authorAgentId || comment.authorUserId || t("page.emptyState", { defaultValue: "Unknown" })}</span>
                  <span>{formatDate(comment.createdAt)}</span>
                </div>
                <MarkdownRenderer content={comment.body} className="mt-2 text-sm" />
              </div>
            ))}
          </div>
        ) : (
          <p className="text-sm text-muted-foreground">{t("comments.empty")}</p>
        )}

        <div className="space-y-2">
          <textarea
            className="min-h-[96px] w-full rounded-md border bg-background px-3 py-2 text-base md:text-sm placeholder:text-muted-foreground focus:outline-none focus:ring-1 focus:ring-ring"
            value={newComment}
            onChange={(event) => setNewComment(event.target.value)}
            placeholder={t("comments.placeholder")}
          />
          <div className="flex justify-end">
            <Button size="sm" disabled={submitting || newComment.trim() === ""} onClick={handleSubmitComment}>
              {t("comments.submit")}
            </Button>
          </div>
        </div>
      </div>

      <Separator />

      <div className="space-y-3">
        <h3 className="text-sm font-medium">{t("activity.title")}</h3>
        {activity.length > 0 ? (
          <div className="space-y-2">
            {activity.map((entry) => (
              <div key={entry.id} className="rounded-md border bg-background p-3 text-sm">
                <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                  <Badge variant="outline" className="text-xs">{entry.activityType}</Badge>
                  <span>{formatDate(entry.createdAt)}</span>
                </div>
                <p className="mt-1 text-sm">{entry.summary || entry.activityType}</p>
              </div>
            ))}
          </div>
        ) : (
          <p className="text-sm text-muted-foreground">{t("activity.empty")}</p>
        )}
      </div>
    </div>
  );
}
