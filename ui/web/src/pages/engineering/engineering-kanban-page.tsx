import { useCallback, useEffect, useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { useParams } from "react-router";
import { CalendarClock, CircleDashed, ListTodo, Workflow } from "lucide-react";
import { engineeringApi } from "@/api/engineering";
import { useHttp } from "@/hooks/use-ws";
import { useWsEvent } from "@/hooks/use-ws-event";
import { toast } from "@/stores/use-toast-store";
import { formatRelativeTime } from "@/lib/format";
import { Button } from "@/components/ui/button";
import {
  Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter,
} from "@/components/ui/dialog";
import type {
  EngineeringActivity,
  EngineeringBoardResult,
  EngineeringProgressSnapshot,
  EngineeringSubtask,
  EngineeringSubtaskStatus,
  KanbanFilter,
} from "@/types/engineering";
import { EngineeringBoardToolbar } from "./engineering-board-toolbar";
import { EngineeringKanbanBoard } from "./engineering-kanban-board";

type TeamTaskUpdatedPayload = { parentTaskId?: string } | string | null | undefined;

function extractParentTaskId(payload: TeamTaskUpdatedPayload): string | undefined {
  if (typeof payload === "string") return payload;
  if (payload && typeof payload === "object" && "parentTaskId" in payload) {
    const value = (payload as { parentTaskId?: unknown }).parentTaskId;
    return typeof value === "string" ? value : undefined;
  }
  return undefined;
}

function ringDash(percent: number): { circumference: number; dashOffset: number } {
  const circumference = 2 * Math.PI * 44;
  const clamped = Math.max(0, Math.min(100, percent));
  return { circumference, dashOffset: circumference * (1 - clamped / 100) };
}

export function EngineeringKanbanPage() {
  const { t } = useTranslation("engineering");
  const http = useHttp();
  const params = useParams<{ teamId?: string; taskId?: string; parentTaskId?: string }>();
  const taskId = params.taskId ?? params.parentTaskId ?? "";

  const [filter, setFilter] = useState<KanbanFilter>(() => ({ teamId: params.teamId || undefined }));
  const [board, setBoard] = useState<EngineeringBoardResult>({ subtasks: [], count: 0 });
  const [progress, setProgress] = useState<EngineeringProgressSnapshot | null>(null);
  const [activity, setActivity] = useState<EngineeringActivity[]>([]);
  const [loadingBoard, setLoadingBoard] = useState(false);
  const [loadingRail, setLoadingRail] = useState(false);
  const [initOpen, setInitOpen] = useState(false);
  const [initTemplate, setInitTemplate] = useState("fullstack");
  const [initLoading, setInitLoading] = useState(false);

  useEffect(() => {
    setFilter((prev) => ({ ...prev, teamId: params.teamId || undefined }));
  }, [params.teamId]);

  const loadBoard = useCallback(async () => {
    setLoadingBoard(true);
    try {
      const result = await engineeringApi.listBoard(http, filter);
      setBoard(result);
    } catch (err) {
      toast.error(t("toast.loadBoardFailed", { defaultValue: "Failed to load engineering board" }), err instanceof Error ? err.message : undefined);
    } finally {
      setLoadingBoard(false);
    }
  }, [http, filter, t]);

  const loadRail = useCallback(async () => {
    setLoadingRail(true);
    try {
      const [progressResult, activityResult] = await Promise.all([
        engineeringApi.getProgress(http, taskId),
        engineeringApi.listActivity(http, ""),
      ]);
      setProgress(progressResult);
      setActivity(activityResult.activity.slice(0, 20));
    } catch {
      // keep rail resilient; main board already shows content
    } finally {
      setLoadingRail(false);
    }
  }, [http, taskId]);

  useEffect(() => { void loadBoard(); }, [loadBoard]);
  useEffect(() => { void loadRail(); }, [loadRail]);

  const handleStatusChange = useCallback(async (subtask: EngineeringSubtask, toStatus: EngineeringSubtaskStatus) => {
    const parentTaskId = taskId || subtask.parentTaskId;
    if (!parentTaskId || subtask.status === toStatus) return;

    const previous = board.subtasks;
    const optimistic = previous.map((item) => (item.id === subtask.id ? { ...item, status: toStatus } : item));
    setBoard((current) => ({ ...current, subtasks: optimistic }));

    try {
      const updated = await engineeringApi.changeStatus(http, parentTaskId, subtask.id, toStatus);
      setBoard((current) => ({
        ...current,
        subtasks: current.subtasks.map((item) => (item.id === updated.id ? updated : item)),
      }));
    } catch (err) {
      setBoard((current) => ({ ...current, subtasks: previous }));
      toast.error(t("toast.changeStatusFailed", { defaultValue: "Failed to update subtask status" }), err instanceof Error ? err.message : undefined);
    }
  }, [board.subtasks, http, taskId, t]);

  useWsEvent("team.task.updated", useCallback((payload: unknown) => {
    const parentTaskId = extractParentTaskId(payload as TeamTaskUpdatedPayload);
    if (!taskId || !parentTaskId || parentTaskId === taskId) {
      void loadBoard();
    }
  }, [loadBoard, taskId]));

  const handleInitWorkflow = useCallback(async () => {
    if (!taskId) return;
    setInitLoading(true);
    try {
      await engineeringApi.initEngineering(http, taskId);
      setInitOpen(false);
      void loadBoard();
    } catch (err) {
      toast.error(t("page.loadError", { defaultValue: "Failed to initialize workflow" }), err instanceof Error ? err.message : undefined);
    } finally {
      setInitLoading(false);
    }
  }, [http, taskId, loadBoard, t]);

  const inProgress = useMemo(
    () => board.subtasks.filter((subtask) => subtask.status === "IN_PROGRESS").slice(0, 10),
    [board.subtasks],
  );

  const aggregatePercent = useMemo(() => {
    if (board.subtasks.length === 0) return 0;
    const completed = board.subtasks.filter((subtask) => subtask.status === "COMPLETED").length;
    return Math.round((completed / board.subtasks.length) * 100);
  }, [board.subtasks]);
  const effectiveProgressPercent = progress?.progressPercent ?? aggregatePercent;
  const progressRing = ringDash(effectiveProgressPercent);

  return (
    <div className="flex flex-col md:h-full md:min-h-0 md:overflow-hidden">
      <div className="border-b px-4 py-3 safe-top safe-left safe-right">
        <EngineeringBoardToolbar filter={filter} onChange={setFilter} />
      </div>

      <div className="flex flex-1 md:min-h-0 md:overflow-hidden">
        <div className="min-w-0 flex-1 p-4 md:overflow-hidden">
          <div className="flex h-full min-h-0 flex-col gap-3">
            <div className="flex items-center justify-between gap-2 text-sm text-muted-foreground">
              <span>{loadingBoard ? t("loadingBoard", { defaultValue: "Loading board..." }) : t("boardCount", { defaultValue: "{{count}} subtasks", count: board.count })}</span>
              {taskId && <span className="font-mono text-xs">{taskId}</span>}
            </div>
            {!loadingBoard && board.subtasks.length === 0 && taskId ? (
              <div className="flex flex-1 flex-col items-center justify-center gap-3 py-16 text-center">
                <Workflow className="h-10 w-10 text-muted-foreground/40" />
                <div className="space-y-1">
                  <p className="text-sm font-medium">{t("emptyBoard", { defaultValue: "No subtasks yet" })}</p>
                  <p className="text-xs text-muted-foreground">{t("emptyBoardHint", { defaultValue: "Initialize the engineering workflow to create subtasks for this task." })}</p>
                </div>
                <Button size="sm" onClick={() => setInitOpen(true)} className="gap-1.5">
                  <Workflow className="h-3.5 w-3.5" />
                  {t("initWorkflow", { defaultValue: "Initialize workflow" })}
                </Button>
              </div>
            ) : !loadingBoard && board.subtasks.length === 0 ? (
              <div className="flex flex-1 flex-col items-center justify-center gap-2 py-16 text-center">
                <p className="text-sm text-muted-foreground">{t("emptyBoardFilter", { defaultValue: "No subtasks match this filter" })}</p>
                <Button size="sm" variant="outline" onClick={() => setFilter({})}>
                  {t("clearFilters", { defaultValue: "Clear filters" })}
                </Button>
              </div>
            ) : (
              <EngineeringKanbanBoard
                subtasks={board.subtasks}
                onStatusChange={handleStatusChange}
              />
            )}
          </div>
        </div>

        <aside className="hidden w-[304px] shrink-0 flex-col gap-4 border-l bg-muted/20 p-4 xl:flex safe-right">
          <section className="rounded-xl border bg-card p-4">
            <div className="mb-3 flex items-center gap-2 text-sm font-medium">
              <CircleDashed className="h-4 w-4" />
              {t("rail.overview", { defaultValue: "Project Overview" })}
            </div>
            <div className="flex items-center gap-4">
              <div className="relative h-24 w-24 shrink-0">
                <svg viewBox="0 0 100 100" className="h-24 w-24 -rotate-90">
                  <circle cx="50" cy="50" r="44" className="fill-none stroke-border" strokeWidth="10" />
                  <circle
                    cx="50"
                    cy="50"
                    r="44"
                    className="fill-none stroke-primary transition-all"
                    strokeWidth="10"
                    strokeLinecap="round"
                    strokeDasharray={progressRing.circumference}
                    strokeDashoffset={progressRing.dashOffset}
                  />
                </svg>
                <div className="absolute inset-0 flex items-center justify-center text-lg font-semibold">
                  {Math.round(effectiveProgressPercent)}%
                </div>
              </div>
              <div className="min-w-0 flex-1 space-y-1 text-sm">
                <div>{progress?.progressStep ?? t("noProgressStep", { defaultValue: "No progress step" })}</div>
                <div className="text-xs text-muted-foreground">
                  {loadingRail ? t("loadingRail", { defaultValue: "Updating..." }) : formatRelativeTime(progress?.capturedAt ?? new Date().toISOString())}
                </div>
              </div>
            </div>
          </section>

          <section className="rounded-xl border bg-card p-4">
            <div className="mb-3 flex items-center gap-2 text-sm font-medium">
              <ListTodo className="h-4 w-4" />
              {t("rail.activeSubtasks", { defaultValue: "Active subtasks" })}
            </div>
            <div className="space-y-2">
              {inProgress.length > 0 ? inProgress.map((subtask) => (
                <div key={subtask.id} className="rounded-lg border px-3 py-2 text-sm">
                  <div className="truncate font-medium">{subtask.title}</div>
                  <div className="truncate text-xs text-muted-foreground">{subtask.ownerDisplayName || subtask.ownerAgentId || subtask.subtaskType}</div>
                </div>
              )) : (
                <div className="text-sm text-muted-foreground">{t("none", { defaultValue: "None" })}</div>
              )}
            </div>
          </section>

          <section className="flex min-h-0 flex-1 flex-col rounded-xl border bg-card p-4">
            <div className="mb-3 flex items-center gap-2 text-sm font-medium">
              <CalendarClock className="h-4 w-4" />
              {t("rail.recentActivity", { defaultValue: "Recent activity" })}
            </div>
            <div className="min-h-0 flex-1 space-y-2 overflow-y-auto">
              {activity.slice(0, 20).map((item) => (
                <div key={item.id} className="rounded-lg border px-3 py-2 text-sm">
                  <div className="truncate font-medium">{item.summary || item.activityType}</div>
                  <div className="text-xs text-muted-foreground">{formatRelativeTime(item.createdAt)}</div>
                </div>
              ))}
              {activity.length === 0 && <div className="text-sm text-muted-foreground">{t("none", { defaultValue: "None" })}</div>}
            </div>
          </section>
        </aside>
      </div>

      {/* Init workflow dialog */}
      <Dialog open={initOpen} onOpenChange={setInitOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>{t("init.title", { defaultValue: "Initialize Engineering Workflow" })}</DialogTitle>
          </DialogHeader>
          <p className="text-sm text-muted-foreground">{t("init.description", { defaultValue: "Choose a workflow template to create the default subtasks for this task." })}</p>
          <div className="space-y-2">
            {[
              { value: "fullstack", labelKey: "init.templateFullstack", defaultLabel: "Fullstack — PM, Architecture, Backend, Frontend, Review, QA, Deploy" },
              { value: "backend",   labelKey: "init.templateBackend",   defaultLabel: "Backend — PM, Architecture, Backend, Review, QA" },
              { value: "frontend",  labelKey: "init.templateFrontend",  defaultLabel: "Frontend — PM, Architecture, Frontend, Review, QA" },
              { value: "general",   labelKey: "init.templateGeneral",   defaultLabel: "General — PM, Implementation, Review" },
            ].map((tpl) => (
              <button
                key={tpl.value}
                type="button"
                onClick={() => setInitTemplate(tpl.value)}
                className={`w-full rounded-lg border px-3 py-2.5 text-left text-sm transition-colors ${
                  initTemplate === tpl.value
                    ? "border-primary bg-primary/5 text-foreground"
                    : "border-border bg-background text-muted-foreground hover:border-primary/40 hover:text-foreground"
                }`}
              >
                {t(tpl.labelKey, { defaultValue: tpl.defaultLabel })}
              </button>
            ))}
          </div>
          <DialogFooter>
            <Button variant="outline" onClick={() => setInitOpen(false)}>
              {t("init.cancel", { defaultValue: "Cancel" })}
            </Button>
            <Button onClick={() => void handleInitWorkflow()} disabled={initLoading} className="gap-1.5">
              {initLoading && <span className="h-3.5 w-3.5 animate-spin rounded-full border-2 border-current border-t-transparent" />}
              {t("init.confirm", { defaultValue: "Initialize" })}
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  );
}
