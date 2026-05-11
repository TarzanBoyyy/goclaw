import { useMemo } from 'react'
import { ENGINEERING_WORKFLOW_STATUSES, getEngineeringWorkflowStatus, formatEngineeringWorkflowStatus, groupByEngineeringWorkflowStatus } from '../../types/team'
import type { TeamTaskData } from '../../types/team'

interface EngineeringTaskBoardProps {
  tasks: TeamTaskData[]
  onTaskClick: (task: TeamTaskData) => void
}

export function EngineeringTaskBoard({ tasks, onTaskClick }: EngineeringTaskBoardProps) {
  const grouped = useMemo(() => groupByEngineeringWorkflowStatus(tasks), [tasks])

  return (
    <div className="flex-1 overflow-x-auto overflow-y-hidden p-3">
      <div className="flex h-full gap-3">
        {ENGINEERING_WORKFLOW_STATUSES.map((status) => {
          const columnTasks = grouped.get(status) ?? []
          return (
            <div key={status} className="flex w-[260px] shrink-0 flex-col rounded-xl border border-border bg-surface-secondary/50 max-h-full self-start">
              <div className="flex items-center gap-2 px-3 py-2.5 border-b border-border/60">
                <span className="text-[11px] font-semibold text-text-primary leading-tight">{formatEngineeringWorkflowStatus(status)}</span>
                <span className="ml-auto text-[10px] text-text-muted bg-surface-tertiary px-1.5 py-0.5 rounded-full">{columnTasks.length}</span>
              </div>
              <div className="flex flex-1 flex-col gap-2 overflow-y-auto overscroll-contain px-2 pb-2 pt-2">
                {columnTasks.length === 0 ? (
                  <div className="py-3 text-center text-[10px] text-text-muted opacity-50">No tasks</div>
                ) : columnTasks.map((task) => {
                  const workflow = getEngineeringWorkflowStatus(task)
                  return (
                    <button
                      key={task.id}
                      type="button"
                      onClick={() => onTaskClick(task)}
                      className="w-full rounded-lg border border-border bg-surface-primary p-3 text-left transition-colors hover:bg-accent/5 cursor-pointer"
                    >
                      <div className="flex items-start justify-between gap-2">
                        <span className="font-mono text-[10px] text-text-muted">{task.identifier || `#${task.task_number ?? ''}`}</span>
                        <span className="rounded bg-surface-tertiary px-1.5 py-0.5 text-[10px] text-text-muted">{workflow}</span>
                      </div>
                      <p className="mt-1 line-clamp-2 text-xs font-medium text-text-primary">{task.subject}</p>
                      {task.description && (
                        <p className="mt-1 line-clamp-3 text-[11px] leading-relaxed text-text-secondary">{task.description}</p>
                      )}
                      <div className="mt-2 space-y-1 text-[10px] text-text-muted">
                        {task.metadata?.repo && <div className="truncate">Repo: {task.metadata.repo}</div>}
                        {task.metadata?.baseBranch && <div className="truncate">Base: {task.metadata.baseBranch}</div>}
                        {(task.assignee_user_id || task.owner_agent_key) && <div className="truncate">Assignee: {task.assignee_user_id || task.owner_agent_key}</div>}
                      </div>
                    </button>
                  )
                })}
              </div>
            </div>
          )
        })}
      </div>
    </div>
  )
}
