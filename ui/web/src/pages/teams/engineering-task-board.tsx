import { useMemo } from "react";
import { Badge } from "@/components/ui/badge";
import {
  ENGINEERING_WORKFLOW_STATUSES,
  groupByEngineeringWorkflowStatus,
  formatEngineeringWorkflowStatus,
  getEngineeringWorkflowStatus,
  type TeamTaskData,
} from "@/types/team";

interface EngineeringTaskBoardProps {
  tasks: TeamTaskData[];
  onTaskClick: (task: TeamTaskData) => void;
  taskLookup?: Map<string, string>;
  memberLookup?: Map<string, string>;
  emojiLookup?: Map<string, string>;
}

function formatTaskType(value?: string) {
  if (!value || value === "parent") return "Parent";
  if (value === "architecture_review_subtask") return "Architecture Review";
  if (value === "coding_plan_subtask") return "Coding Plan";
  if (value === "implementation_subtask") return "Implementation";
  return value.replace(/_/g, " ");
}

function formatDiscipline(value?: string) {
  if (!value) return "Fullstack";
  return value.charAt(0).toUpperCase() + value.slice(1);
}

export function EngineeringTaskBoard({ tasks, onTaskClick, taskLookup }: EngineeringTaskBoardProps) {
  const grouped = useMemo(() => groupByEngineeringWorkflowStatus(tasks), [tasks]);

  return (
    <div className="h-full min-w-0 w-full overflow-x-auto overflow-y-hidden overscroll-contain p-4">
      <div className="flex h-full min-w-max gap-3 scroll-smooth snap-x snap-mandatory">
        {ENGINEERING_WORKFLOW_STATUSES.map((status) => {
          const columnTasks = grouped.get(status) ?? [];

          return (
            <div
              key={status}
              className="flex h-full w-[300px] shrink-0 snap-start flex-col rounded-lg border bg-card"
            >
              <div className="flex items-center justify-between border-b px-3 py-2">
                <div>
                  <div className="text-xs font-semibold">{formatEngineeringWorkflowStatus(status)}</div>
                  <div className="text-xs text-muted-foreground">{columnTasks.length} tasks</div>
                </div>
                <Badge variant="secondary">{columnTasks.length}</Badge>
              </div>

              <div className="min-h-0 flex-1 space-y-2 overflow-y-auto overscroll-contain p-2">
                {columnTasks.length === 0 ? (
                  <div className="rounded-md border border-dashed p-3 text-center text-xs text-muted-foreground">
                    No tasks
                  </div>
                ) : (
                  columnTasks.map((task) => {
                    const metadata = task.metadata ?? {};
                    const workflowStatus = getEngineeringWorkflowStatus(task);
                    const parentID = metadata.parentTaskId || task.parent_id;
                    const actor = metadata.reviewerUserId || metadata.assigneeUserId || task.assignee_user_id || task.owner_agent_key;

                    return (
                      <div
                        key={task.id}
                        role="button"
                        tabIndex={0}
                        onClick={() => onTaskClick(task)}
                        onKeyDown={(e) => {
                          if (e.key === "Enter" || e.key === " ") onTaskClick(task);
                        }}
                        className="w-full cursor-pointer rounded-md border bg-background p-3 text-left transition hover:border-primary/40 hover:bg-muted/40"
                      >
                        <div className="flex items-start justify-between gap-2">
                          <div className="line-clamp-2 text-sm font-medium">{task.subject}</div>
                          <Badge variant="secondary" className="shrink-0 text-[10px]">
                            {formatEngineeringWorkflowStatus(workflowStatus)}
                          </Badge>
                        </div>

                        {task.description && (
                          <div className="mt-1 line-clamp-2 text-xs text-muted-foreground">
                            {task.description}
                          </div>
                        )}

                        <div className="mt-2 flex flex-wrap gap-1">
                          <Badge variant="outline" className="text-[10px]">{formatTaskType(metadata.taskType)}</Badge>
                          <Badge variant="outline" className="text-[10px]">{formatDiscipline(metadata.discipline)}</Badge>
                          {parentID && <Badge variant="outline" className="text-[10px] text-muted-foreground">Subtask</Badge>}
                          {metadata.reviewStatus && <Badge variant="outline" className="text-[10px]">{metadata.reviewStatus.replace(/_/g, " ")}</Badge>}
                          {metadata.pmApproved && <Badge variant="outline" className="text-[10px]">PM approved</Badge>}
                          {metadata.architectureApproved && <Badge variant="outline" className="text-[10px]">Arch ready</Badge>}
                          {metadata.codingPlanReady && <Badge variant="outline" className="text-[10px]">Plan ready</Badge>}
                        </div>

                        <div className="mt-2 space-y-1 text-xs text-muted-foreground">
                          {actor && <div className="truncate">{metadata.reviewerUserId ? "Reviewer" : "Assignee"}: {actor}</div>}
                          {parentID && <div className="truncate">Parent: {taskLookup?.get(parentID) || parentID.slice(0, 8)}</div>}
                          {metadata.repo && <div className="truncate">Repo: {metadata.repo}</div>}
                          {metadata.branchName && <div className="truncate">Branch: {metadata.branchName}</div>}
                        </div>

                        {metadata.mergeRequestUrl && (
                          <a
                            className="mt-2 inline-block text-[10px] text-primary underline-offset-2 hover:underline"
                            href={metadata.mergeRequestUrl}
                            target="_blank"
                            rel="noreferrer"
                            onClick={(e) => e.stopPropagation()}
                          >
                            MR
                          </a>
                        )}
                      </div>
                    );
                  })
                )}
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}
