import { useState } from "react";
import { motion, AnimatePresence } from "framer-motion";
import { X, MessageSquare, Paperclip, ExternalLink, ListTodo } from "lucide-react";
import { useTranslation } from "react-i18next";
import { useNavigate } from "react-router";
import { cn } from "@/lib/utils";
import { StatusChip } from "@/components/ui/status-chip";
import { IdLabel } from "@/components/ui/id-label";
import { LinearProgress } from "@/components/ui/linear-progress";
import type { ActiveTeamTask } from "@/types/chat";

type TaskFilter = "active" | "all";

interface TaskPanelProps {
  tasks: ActiveTeamTask[];
  allTasks?: ActiveTeamTask[];
  teamId?: string;
  open: boolean;
  onClose: () => void;
}

export function TaskPanel({ tasks, allTasks, teamId, open, onClose }: TaskPanelProps) {
  const { t } = useTranslation("chat");
  const navigate = useNavigate();
  const [filter, setFilter] = useState<TaskFilter>("active");

  const displayed = filter === "active" ? tasks : (allTasks ?? tasks);

  return (
    <AnimatePresence>
      {open && (
        <motion.div
          initial={{ x: "100%" }}
          animate={{ x: 0 }}
          exit={{ x: "100%" }}
          transition={{ type: "spring", damping: 30, stiffness: 300 }}
          className={cn(
            "flex h-full w-72 shrink-0 flex-col border-l bg-background",
            "max-sm:fixed max-sm:inset-y-0 max-sm:right-0 max-sm:z-50 max-sm:w-full max-sm:max-w-[85vw] max-sm:shadow-xl",
          )}
        >
          {/* Sticky header */}
          <div className="shrink-0 border-b">
            <div className="flex items-center justify-between px-3 py-2">
              <div className="flex items-center gap-2">
                <ListTodo className="h-4 w-4 text-muted-foreground" />
                <span className="text-sm font-medium">
                  {t("tasks.title", { defaultValue: "Tasks" })}
                </span>
                {displayed.length > 0 && (
                  <span className="rounded-full bg-muted px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground">
                    {displayed.length}
                  </span>
                )}
              </div>
              <button
                type="button"
                onClick={onClose}
                aria-label={t("tasks.closePanel", { defaultValue: "Close task panel" })}
                className="rounded-md p-1.5 text-muted-foreground hover:bg-accent hover:text-accent-foreground"
              >
                <X className="h-4 w-4" />
              </button>
            </div>

            {/* Sticky filter tabs */}
            <div className="flex gap-1 px-3 pb-2">
              <FilterPill
                active={filter === "active"}
                onClick={() => setFilter("active")}
                label={t("tasks.filterActive", { defaultValue: "Active" })}
                count={tasks.length}
              />
              <FilterPill
                active={filter === "all"}
                onClick={() => setFilter("all")}
                label={t("tasks.filterAll", { defaultValue: "All" })}
                count={(allTasks ?? tasks).length}
              />
            </div>
          </div>

          {/* Scrollable task list */}
          <div className="flex-1 overflow-y-auto overscroll-contain p-2 space-y-2">
            {displayed.length === 0 ? (
              <div className="flex flex-col items-center justify-center gap-2 py-10 text-center">
                <ListTodo className="h-8 w-8 text-muted-foreground/40" />
                <p className="text-xs text-muted-foreground">
                  {filter === "active"
                    ? t("tasks.noActive", { defaultValue: "No active tasks" })
                    : t("tasks.noTasks", { defaultValue: "No tasks" })}
                </p>
              </div>
            ) : (
              displayed.map((task) => <TaskCard key={task.taskId} task={task} teamId={teamId} />)
            )}
          </div>

          {/* Sticky footer */}
          {teamId && (
            <div className="shrink-0 border-t px-3 py-2">
              <button
                type="button"
                onClick={() => navigate(`/teams/${teamId}`)}
                className="flex w-full items-center gap-1.5 rounded-md px-2 py-1.5 text-xs text-muted-foreground hover:bg-accent hover:text-accent-foreground"
              >
                <ExternalLink className="h-3.5 w-3.5" />
                {t("tasks.openInBoard", { defaultValue: "Open in team board" })}
              </button>
            </div>
          )}
        </motion.div>
      )}
    </AnimatePresence>
  );
}

function FilterPill({ active, onClick, label, count }: {
  active: boolean;
  onClick: () => void;
  label: string;
  count?: number;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={cn(
        "flex items-center gap-1 rounded-full px-2.5 py-0.5 text-xs font-medium transition-colors",
        active
          ? "bg-primary text-primary-foreground"
          : "text-muted-foreground hover:bg-accent hover:text-accent-foreground",
      )}
    >
      {label}
      {count !== undefined && count > 0 && (
        <span className={cn(
          "rounded-full px-1 text-[10px]",
          active ? "bg-primary-foreground/20 text-primary-foreground" : "bg-muted text-muted-foreground",
        )}>
          {count}
        </span>
      )}
    </button>
  );
}

function TaskCard({ task, teamId }: { task: ActiveTeamTask; teamId?: string }) {
  const navigate = useNavigate();
  const pct = task.progressPercent;
  const isTerminal = task.status === "completed" || task.status === "failed" || task.status === "cancelled";
  const clickableTeamId = task.teamId ?? teamId;
  const isClickable = !!clickableTeamId;

  return (
    <div
      role={isClickable ? "button" : undefined}
      tabIndex={isClickable ? 0 : undefined}
      onClick={isClickable ? () => navigate(`/teams/${clickableTeamId}`) : undefined}
      onKeyDown={isClickable ? (e) => { if (e.key === "Enter" || e.key === " ") navigate(`/teams/${clickableTeamId}`); } : undefined}
      className={cn(
        "rounded-lg border bg-card p-2.5 text-xs shadow-sm transition-colors",
        isTerminal && "opacity-60",
        isClickable && "cursor-pointer hover:border-primary/30 hover:shadow-md",
      )}
    >
      {/* Top row: identifier + owner + counters */}
      <div className="flex items-center gap-1.5">
        <IdLabel>#{task.taskNumber}</IdLabel>
        <span className="truncate text-muted-foreground">
          {task.ownerDisplayName || task.ownerAgentKey || "unassigned"}
        </span>
        <span className="ml-auto flex shrink-0 items-center gap-2 text-muted-foreground">
          {(task.commentCount ?? 0) > 0 && (
            <span className="flex items-center gap-0.5">
              <MessageSquare className="h-3 w-3" /> {task.commentCount}
            </span>
          )}
          {(task.attachmentCount ?? 0) > 0 && (
            <span className="flex items-center gap-0.5">
              <Paperclip className="h-3 w-3" /> {task.attachmentCount}
            </span>
          )}
        </span>
      </div>

      {/* Subject */}
      <p className="mt-1.5 font-medium leading-snug">{task.subject}</p>

      {/* Status badge for terminal tasks */}
      {isTerminal && (
        <div className="mt-1.5">
          <StatusChip status={task.status} />
        </div>
      )}

      {/* Progress bar for active tasks */}
      {pct != null && !isTerminal && (
        <div className="mt-1.5">
          <LinearProgress value={pct} showPercent />
        </div>
      )}

      {/* Step message */}
      {task.progressStep && !isTerminal && (
        <p className="mt-1 leading-snug text-muted-foreground">
          {task.progressStep}
        </p>
      )}
    </div>
  );
}
