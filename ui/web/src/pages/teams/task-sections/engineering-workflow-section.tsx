import { useEffect, useMemo, useState, useCallback } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { MarkdownRenderer } from "@/components/shared/markdown-renderer";
import { Badge } from "@/components/ui/badge";
import { StatusChip } from "@/components/ui/status-chip";
import { LinearProgress } from "@/components/ui/linear-progress";
import { SectionHeader } from "@/components/ui/section-header";
import { engineeringApi } from "@/api/engineering";
import { useHttp } from "@/hooks/use-ws";
import { formatDate } from "@/lib/format";
import { cn } from "@/lib/utils";
import { EngineeringGateButtons } from "@/pages/engineering/engineering-gate-buttons";
import { RepoLinkPanel } from "@/pages/engineering/integrations/repo-link-panel";
import { DriveDocPanel } from "@/pages/engineering/integrations/drive-doc-panel";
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

const TAB_SCROLL = "min-h-0 max-h-[380px] overflow-y-auto overscroll-contain space-y-2 p-1";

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

  const loadAll = useCallback(async () => {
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
    if (documentsRes.status === "fulfilled") setDocuments(documentsRes.value.documents.filter((d) => d.isActive));
    if (repoLinksRes.status === "fulfilled") setRepoLinks(repoLinksRes.value.repoLinks);
    if (commentsRes.status === "fulfilled") setComments(commentsRes.value.comments);
    if (progressRes.status === "fulfilled") setProgress(progressRes.value);
    if (activityRes.status === "fulfilled") setActivity(activityRes.value.activity.slice(0, 20));
    setLoading(false);
  }, [http, taskId, t]);

  useEffect(() => {
    let cancelled = false;
    void (async () => { await loadAll(); if (cancelled) return; })();
    return () => { cancelled = true; };
  }, [loadAll]);

  const activeDocuments = useMemo(() => documents.filter((d) => d.isActive), [documents]);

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
      setError(t("page.loadError", { defaultValue: "Failed to add comment" }));
    } finally {
      setSubmitting(false);
    }
  };

  if (loading) {
    return (
      <div className="space-y-2 p-1">
        {[1, 2, 3].map((i) => (
          <div key={i} className="h-12 rounded-lg bg-muted animate-pulse" />
        ))}
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-3">
      {error && (
        <p className="rounded-md border border-destructive/30 bg-destructive/5 px-3 py-2 text-sm text-destructive">{error}</p>
      )}

      {/* Sticky top zone: progress + workflow status + gate buttons */}
      <div className="space-y-2">
        {progress && (
          <div className="space-y-1">
            <div className="flex items-center justify-between text-xs text-muted-foreground">
              <span>{t("progress.title")}</span>
              <span>{progress.progressPercent}%</span>
            </div>
            <LinearProgress value={progress.progressPercent} />
            {progress.progressStep && (
              <p className="text-xs text-muted-foreground">{progress.progressStep}</p>
            )}
          </div>
        )}

        {workflowStatus && (
          <div className="flex items-center gap-2">
            <span className="text-xs text-muted-foreground">Workflow:</span>
            <StatusChip status={workflowStatus} label={workflowStatus} />
          </div>
        )}

        <EngineeringGateButtons
          taskId={taskId}
          workflowStatus={workflowStatus}
          subtasks={subtasks}
          onSuccess={() => { void loadAll(); onRefresh?.(); }}
        />
      </div>

      {/* Tabs with internal scroll */}
      <Tabs defaultValue="subtasks" className="flex flex-col gap-2">
        <TabsList className="h-8 w-full justify-start gap-0.5 bg-muted/50 p-0.5">
          <TabsTrigger value="subtasks" className="h-7 px-2.5 text-xs">
            {t("rail.activeSubtasks", { defaultValue: "Subtasks" })}
            {subtasks.length > 0 && (
              <span className="ml-1 rounded-full bg-muted px-1 text-[10px] text-muted-foreground">{subtasks.length}</span>
            )}
          </TabsTrigger>
          <TabsTrigger value="documents" className="h-7 px-2.5 text-xs">
            {t("documents.title")}
            {activeDocuments.length > 0 && (
              <span className="ml-1 rounded-full bg-muted px-1 text-[10px] text-muted-foreground">{activeDocuments.length}</span>
            )}
          </TabsTrigger>
          <TabsTrigger value="repo" className="h-7 px-2.5 text-xs">
            {t("repoLinks.title")}
          </TabsTrigger>
          <TabsTrigger value="comments" className="h-7 px-2.5 text-xs">
            {t("comments.title")}
            {comments.length > 0 && (
              <span className="ml-1 rounded-full bg-muted px-1 text-[10px] text-muted-foreground">{comments.length}</span>
            )}
          </TabsTrigger>
          <TabsTrigger value="activity" className="h-7 px-2.5 text-xs">
            {t("activity.title")}
          </TabsTrigger>
        </TabsList>

        {/* Subtasks tab */}
        <TabsContent value="subtasks" className={TAB_SCROLL}>
          {subtasks.length === 0 ? (
            <p className="py-4 text-center text-xs text-muted-foreground">{t("page.emptyState", { defaultValue: "No subtasks" })}</p>
          ) : subtasks.map((subtask) => {
            const expanded = expandedSubtaskId === subtask.id;
            return (
              <div key={subtask.id} className="rounded-md border">
                <button
                  type="button"
                  className="flex w-full items-start gap-2 p-2.5 text-left"
                  onClick={() => setExpandedSubtaskId((c) => c === subtask.id ? null : subtask.id)}
                >
                  <div className="min-w-0 flex-1 space-y-1">
                    <div className="flex flex-wrap items-center gap-1.5">
                      <span className="text-sm font-medium">{subtask.title}</span>
                      <StatusChip status={subtask.status} label={t(`status.${subtask.status}`, { defaultValue: subtask.status })} />
                    </div>
                    {(subtask.ownerEmoji || subtask.ownerDisplayName) && (
                      <p className="text-xs text-muted-foreground">
                        {subtask.ownerEmoji ? `${subtask.ownerEmoji} ` : ""}{subtask.ownerDisplayName || subtask.ownerAgentKey}
                      </p>
                    )}
                    {subtask.status === "BLOCKED" && subtask.blockedReason && (
                      <p className="text-xs text-destructive">{subtask.blockedReason}</p>
                    )}
                  </div>
                </button>
                {expanded && (
                  <div className="border-t bg-muted/20 p-2.5 space-y-2">
                    {activeDocuments.length > 0 && (
                      <div className="space-y-1.5">
                        <SectionHeader title={t("documents.title")} />
                        {activeDocuments.map((doc) => (
                          <div key={doc.id} className="flex items-center justify-between gap-2 rounded border bg-background px-2.5 py-1.5 text-sm">
                            <span className="truncate text-xs">{t(`docType.${doc.docType}`, { defaultValue: doc.docType })}</span>
                            <Button variant="outline" size="sm" className="h-6 px-2 text-xs"
                              onPointerDown={(e) => { onDocumentPointerDown?.(); e.stopPropagation(); }}
                              onClick={(e) => { e.stopPropagation(); onViewDocument?.(doc, activeDocuments); }}
                            >
                              {t("modal.viewDocument")}
                            </Button>
                          </div>
                        ))}
                      </div>
                    )}
                  </div>
                )}
              </div>
            );
          })}
        </TabsContent>

        {/* Documents tab */}
        <TabsContent value="documents" className={TAB_SCROLL}>
          {activeDocuments.length === 0 ? (
            <p className="py-4 text-center text-xs text-muted-foreground">{t("documents.empty")}</p>
          ) : activeDocuments.map((doc) => (
            <div key={doc.id} className="flex items-center justify-between gap-2 rounded-md border bg-background px-3 py-2 text-sm">
              <div className="min-w-0">
                <p className="truncate font-medium text-sm">{doc.title}</p>
                <p className="text-xs text-muted-foreground">v{doc.version} · {t(`docType.${doc.docType}`, { defaultValue: doc.docType })}</p>
              </div>
              <Button variant="outline" size="sm"
                onPointerDown={(e) => { onDocumentPointerDown?.(); e.stopPropagation(); }}
                onClick={(e) => { e.stopPropagation(); onViewDocument?.(doc, activeDocuments); }}
              >
                {t("modal.viewDocument")}
              </Button>
            </div>
          ))}
          <div className="pt-1">
            <DriveDocPanel taskId={taskId} documents={documents} onRefresh={loadAll} onViewDoc={(doc) => onViewDocument?.(doc, documents)} />
          </div>
        </TabsContent>

        {/* Repo links tab */}
        <TabsContent value="repo" className={TAB_SCROLL}>
          <RepoLinkPanel taskId={taskId} repoLinks={repoLinks} onRefresh={loadAll} />
        </TabsContent>

        {/* Comments tab */}
        <TabsContent value="comments" className={cn(TAB_SCROLL, "space-y-3")}>
          {comments.length === 0 ? (
            <p className="py-4 text-center text-xs text-muted-foreground">{t("comments.empty")}</p>
          ) : comments.map((comment) => (
            <div key={comment.id} className="rounded-md border bg-background p-3 text-sm">
              <div className="flex items-center justify-between gap-2 text-xs text-muted-foreground mb-1.5">
                <span>{comment.authorAgentId || comment.authorUserId || "Unknown"}</span>
                <span>{formatDate(comment.createdAt)}</span>
              </div>
              <MarkdownRenderer content={comment.body} className="text-sm" />
            </div>
          ))}
          <div className="space-y-2 pt-1">
            <textarea
              className="min-h-[80px] w-full rounded-md border bg-background px-3 py-2 text-base md:text-sm placeholder:text-muted-foreground focus:outline-none focus:ring-1 focus:ring-ring"
              value={newComment}
              onChange={(e) => setNewComment(e.target.value)}
              placeholder={t("comments.placeholder")}
            />
            <div className="flex justify-end">
              <Button size="sm" disabled={submitting || !newComment.trim()} onClick={handleSubmitComment}>
                {t("comments.submit")}
              </Button>
            </div>
          </div>
        </TabsContent>

        {/* Activity tab */}
        <TabsContent value="activity" className={TAB_SCROLL}>
          {activity.length === 0 ? (
            <p className="py-4 text-center text-xs text-muted-foreground">{t("activity.empty")}</p>
          ) : activity.map((entry) => (
            <div key={entry.id} className="rounded-md border bg-background p-2.5 text-sm">
              <div className="flex flex-wrap items-center gap-2 text-xs text-muted-foreground mb-1">
                <Badge variant="outline" className="text-xs">{entry.activityType}</Badge>
                <span>{formatDate(entry.createdAt)}</span>
              </div>
              <p className="text-sm">{entry.summary || entry.activityType}</p>
            </div>
          ))}
        </TabsContent>
      </Tabs>
    </div>
  );
}
