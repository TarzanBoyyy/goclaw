import { useState, useEffect, useCallback, useMemo, useRef, memo, lazy, Suspense } from "react";
import { useTranslation } from "react-i18next";
import { useBoardStore } from "../stores/use-board-store";
import { toast } from "@/stores/use-toast-store";
import { buildTaskLookup, buildMemberLookup, buildEmojiLookup } from "./board-utils";
import { BoardToolbar } from "./board-toolbar";
import { KanbanBoard } from "./kanban-board";
import { TaskList } from "../task-sections";
import { CreateTaskDialog } from "./create-task-dialog";

const TaskDetailDialog = lazy(() =>
  import("../task-sections/task-detail-dialog").then((m) => ({ default: m.TaskDetailDialog }))
);
import { ConfirmDialog } from "@/components/shared/confirm-dialog";
import { useBoardTasks } from "./use-board-tasks";
import type {
  TeamTaskData, TeamTaskComment, TeamTaskEvent, TeamTaskAttachment,
  TeamMemberData, ScopeEntry,
} from "@/types/team";

type StatusFilter = "all" | "pending" | "in_progress" | "completed";

interface BoardContainerProps {
  teamId: string;
  members: TeamMemberData[];
  scopes: ScopeEntry[];
  isTeamV2: boolean;
  getTeamTasks: (teamId: string, status?: string, channel?: string, chatId?: string) => Promise<{ tasks: TeamTaskData[]; count: number }>;
  getTaskDetail: (teamId: string, taskId: string) => Promise<{ task: TeamTaskData; comments: TeamTaskComment[]; events: TeamTaskEvent[]; attachments: TeamTaskAttachment[] }>;
  getTaskLight: (teamId: string, taskId: string) => Promise<TeamTaskData>;
  deleteTask?: (teamId: string, taskId: string) => Promise<void>;
  deleteTasksBulk?: (teamId: string, taskIds: string[]) => Promise<number>;
  addTaskComment?: (teamId: string, taskId: string, content: string) => Promise<void>;
  createTask?: (teamId: string, params: { subject: string; description?: string; priority?: number; taskType?: string; assignTo?: string; channel?: string; chatId?: string }) => Promise<any>;
  onWorkspace?: () => void;
}

export const BoardContainer = memo(function BoardContainer({
  teamId, members, scopes, isTeamV2,
  getTeamTasks, getTaskDetail, getTaskLight, deleteTask, deleteTasksBulk, addTaskComment, createTask, onWorkspace,
}: BoardContainerProps) {
  const { t } = useTranslation("teams");
  const viewMode = useBoardStore((s) => s.viewMode);
  const groupBy = useBoardStore((s) => s.groupBy);

  const [statusFilter, setStatusFilter] = useState<StatusFilter>("all");
  const [selectedScope, setSelectedScope] = useState<ScopeEntry | null>(null);
  const [selectedTask, setSelectedTask] = useState<TeamTaskData | null>(null);
  const [deleteTargetId, setDeleteTargetId] = useState<string | null>(null);
  const [singleDeleting, setSingleDeleting] = useState(false);
  const [createOpen, setCreateOpen] = useState(false);

  const { tasks, initialized, refreshing, load } = useBoardTasks({
    teamId,
    getTeamTasks,
    getTaskLight,
    statusFilter,
    selectedScope,
  });

  // Lookups for name resolution
  const taskLookup = useMemo(() => buildTaskLookup(tasks), [tasks]);
  const memberLookup = useMemo(() => buildMemberLookup(members), [members]);
  const emojiLookup = useMemo(() => buildEmojiLookup(members), [members]);

  useEffect(() => { load(); }, [load]);

  // Re-fetch when filters change
  useEffect(() => {
    if (initialized) load();
  }, [statusFilter, selectedScope]);  

  // ── Callbacks for children ──

  const handleRefresh = useCallback(() => load(true), [load]);
  const handleCreateTask = useCallback(() => {
    if (createTask) {
      setCreateOpen(true);
    } else {
      toast.info(t("board.createViaChat"));
    }
  }, [createTask, t]);
  const handleTaskClick = useCallback((task: TeamTaskData) => setSelectedTask(task), []);
  const handleCloseDetail = useCallback(() => setSelectedTask(null), []);
  const handleNavigateTask = useCallback((taskId: string) => {
    const found = tasks.find((t) => t.id === taskId);
    if (found) setSelectedTask(found);
  }, [tasks]);

  const deleteTaskRef = useRef(deleteTask);
  deleteTaskRef.current = deleteTask;
  const handleDeleteTask = useCallback((taskId: string) => {
    if (!deleteTaskRef.current) return;
    setDeleteTargetId(taskId);
  }, []);

  const confirmDeleteTask = useCallback(async () => {
    if (!deleteTaskRef.current || !deleteTargetId) return;
    setSingleDeleting(true);
    try {
      await deleteTaskRef.current(teamId, deleteTargetId);
      setDeleteTargetId(null);
    } catch {
      // toast handled by hook
    } finally {
      setSingleDeleting(false);
    }
  }, [teamId, deleteTargetId, t]);

  return (
    <div className="flex flex-1 flex-col gap-3 p-3 sm:p-4 md:overflow-hidden">
      <BoardToolbar
        statusFilter={statusFilter}
        onStatusFilter={setStatusFilter}
        scopes={scopes}
        selectedScope={selectedScope}
        onScopeChange={setSelectedScope}
        spinning={refreshing}
        onRefresh={handleRefresh}
        onCreateTask={handleCreateTask}
        onWorkspace={onWorkspace}
      />

      <div className="flex flex-1 flex-col min-h-0 md:overflow-auto">
        {!initialized ? (
          <BoardSkeleton />
        ) : viewMode === "kanban" ? (
          <KanbanBoard
            tasks={tasks}
            isTeamV2={isTeamV2}
            groupBy={groupBy}
            emojiLookup={emojiLookup}
            memberLookup={memberLookup}
            taskLookup={taskLookup}
            onTaskClick={handleTaskClick}
            onDeleteTask={deleteTask ? handleDeleteTask : undefined}
          />
        ) : (
          <TaskList
            tasks={tasks}
            loading={!initialized}
            teamId={teamId}
            members={members}
            isTeamV2={isTeamV2}
            emojiLookup={emojiLookup}
            getTaskDetail={getTaskDetail}
            deleteTask={deleteTask}
            deleteTasksBulk={deleteTasksBulk}
            addTaskComment={addTaskComment}
          />
        )}
      </div>

      <ConfirmDialog
        open={!!deleteTargetId}
        onOpenChange={(v) => !v && setDeleteTargetId(null)}
        title={t("tasks.delete")}
        description={t("tasks.deleteConfirm")}
        confirmLabel={t("tasks.delete")}
        variant="destructive"
        onConfirm={confirmDeleteTask}
        loading={singleDeleting}
      />

      {selectedTask && (
        <Suspense fallback={null}>
          <TaskDetailDialog
            task={selectedTask}
            teamId={teamId}
            isTeamV2={isTeamV2}
            onClose={handleCloseDetail}
            getTaskDetail={getTaskDetail}
            deleteTask={deleteTask}
            taskLookup={taskLookup}
            memberLookup={memberLookup}
            emojiLookup={emojiLookup}
            onNavigateTask={handleNavigateTask}
          />
        </Suspense>
      )}

      {createTask && (
        <CreateTaskDialog
          open={createOpen}
          onOpenChange={setCreateOpen}
          teamId={teamId}
          members={members}
          selectedScope={selectedScope}
          createTask={createTask}
          onCreated={() => { setCreateOpen(false); load(true); }}
        />
      )}
    </div>
  );
});

function BoardSkeleton() {
  return (
    <div className="flex gap-3 overflow-x-auto p-4">
      {[1, 2, 3, 4].map((i) => (
        <div key={i} className="flex min-w-[280px] flex-1 max-w-[360px] shrink-0 flex-col gap-2 rounded-xl border bg-card p-3 shadow-sm">
          <div className="flex items-center gap-2 pb-1">
            <div className="h-2.5 w-2.5 rounded-full bg-muted animate-pulse" />
            <div className="h-3.5 w-20 rounded bg-muted animate-pulse" />
            <div className="ml-auto h-4 w-6 rounded-full bg-muted animate-pulse" />
          </div>
          {[1, 2, 3].map((j) => (
            <div key={j} className="rounded-lg border bg-background p-2.5 space-y-2">
              <div className="h-3 w-3/4 rounded bg-muted animate-pulse" />
              <div className="h-3 w-1/2 rounded bg-muted animate-pulse" />
              <div className="h-1.5 w-full rounded-full bg-muted animate-pulse" />
            </div>
          ))}
        </div>
      ))}
    </div>
  );
}
