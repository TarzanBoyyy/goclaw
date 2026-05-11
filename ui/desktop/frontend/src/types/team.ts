/** Team data types — simplified for desktop lite edition */

export interface TeamData {
  id: string
  name: string
  description?: string
  lead_agent_id: string
  lead_agent_key?: string
  lead_display_name?: string
  status: 'active' | 'archived'
  settings?: Record<string, unknown>
  member_count?: number
  members?: TeamMemberData[]
  created_at?: string
}

export interface TeamMemberData {
  team_id: string
  agent_id: string
  agent_key?: string
  display_name?: string
  emoji?: string
  role: 'lead' | 'member' | 'reviewer'
}

export type TaskStatus = 'pending' | 'blocked' | 'in_progress' | 'completed' | 'failed' | 'in_review' | 'cancelled' | 'stale'

export type EngineeringWorkflowStatus =
  | 'DRAFT'
  | 'PM_REVIEW'
  | 'ARCHITECTURE_REQUESTED'
  | 'ARCHITECTURE_READY'
  | 'PM_APPROVED'
  | 'READY_FOR_DEV'
  | 'DEV_CLAIMED'
  | 'CODING'
  | 'TESTING'
  | 'MR_CREATED'
  | 'IN_REVIEW'
  | 'MERGED'
  | 'REJECTED'

export interface EngineeringTaskMetadata {
  workflowStatus?: EngineeringWorkflowStatus
  pmApproved?: boolean
  architectureApproved?: boolean
  repo?: string
  baseBranch?: string
  branchName?: string
  assigneeUserId?: string
  mergeRequestUrl?: string | null
  architecturePackage?: {
    backendApiDesign?: string
    frontendDesign?: string
    databaseChanges?: string
    testCases?: string[]
  }
}

export interface TeamTaskData {
  id: string
  team_id: string
  task_number?: number
  identifier?: string
  task_type?: string
  subject: string
  description?: string
  result?: string
  status: TaskStatus
  priority: number
  owner_agent_id?: string
  owner_agent_key?: string
  assignee_user_id?: string
  blocked_by?: string[]
  metadata?: EngineeringTaskMetadata
  progress_percent?: number
  progress_step?: string
  locked_at?: string
  lock_expires_at?: string
  comment_count?: number
  attachment_count?: number
  created_at?: string
  updated_at?: string
}

export interface TeamTaskAttachment {
  id: string
  task_id: string
  team_id: string
  path: string
  file_size: number
  mime_type?: string
  created_at: string
  download_url?: string
}

/** Notification config stored in team.settings.notifications */
export interface TeamNotifyConfig {
  dispatched?: boolean
  progress?: boolean
  failed?: boolean
  completed?: boolean
  new_task?: boolean
  mode?: 'direct' | 'leader'
}

/** All kanban column statuses in display order */
export const KANBAN_STATUSES: TaskStatus[] = [
  'pending', 'blocked', 'in_progress', 'in_review', 'completed', 'failed', 'cancelled', 'stale',
]

export const ENGINEERING_WORKFLOW_STATUSES: EngineeringWorkflowStatus[] = [
  'DRAFT',
  'PM_REVIEW',
  'ARCHITECTURE_REQUESTED',
  'ARCHITECTURE_READY',
  'PM_APPROVED',
  'READY_FOR_DEV',
  'DEV_CLAIMED',
  'CODING',
  'TESTING',
  'MR_CREATED',
  'IN_REVIEW',
  'MERGED',
  'REJECTED',
]

/** Status dot color classes */
export const STATUS_COLORS: Record<TaskStatus, string> = {
  pending: 'bg-slate-400',
  blocked: 'bg-amber-500',
  in_progress: 'bg-blue-500',
  in_review: 'bg-violet-500',
  completed: 'bg-green-500',
  failed: 'bg-red-500',
  cancelled: 'bg-gray-400',
  stale: 'bg-orange-500',
}

/** Status badge classes (bg + text) */
export const STATUS_BADGE: Record<TaskStatus, string> = {
  pending: 'bg-slate-500/15 text-slate-600 dark:text-slate-400',
  blocked: 'bg-amber-500/15 text-amber-600 dark:text-amber-400',
  in_progress: 'bg-blue-500/15 text-blue-600 dark:text-blue-400',
  in_review: 'bg-violet-500/15 text-violet-600 dark:text-violet-400',
  completed: 'bg-emerald-500/15 text-emerald-600 dark:text-emerald-400',
  failed: 'bg-red-500/15 text-red-600 dark:text-red-400',
  cancelled: 'bg-gray-500/15 text-gray-500 dark:text-gray-400',
  stale: 'bg-orange-500/15 text-orange-600 dark:text-orange-400',
}

/** Priority badge classes */
export const PRIORITY_BADGE: Record<number, { label: string; cls: string }> = {
  0: { label: 'P-0', cls: 'bg-red-500/15 text-red-600 dark:text-red-400' },
  1: { label: 'P-1', cls: 'bg-amber-500/15 text-amber-600 dark:text-amber-400' },
  2: { label: 'P-2', cls: 'bg-blue-500/15 text-blue-600 dark:text-blue-400' },
  3: { label: 'P-3', cls: 'bg-slate-500/15 text-slate-600 dark:text-slate-400' },
}

/** Terminal task statuses (no further state transitions) */
export const TERMINAL_STATUSES: Set<TaskStatus> = new Set(['completed', 'failed', 'cancelled'])

/** Check if agent is actively running on a task */
export function isTaskLocked(task: TeamTaskData): boolean {
  if (!task.locked_at) return false
  const expiry = task.lock_expires_at ? new Date(task.lock_expires_at) : null
  return !expiry || expiry > new Date()
}

/** Group tasks by status for kanban columns */
export function groupByStatus(tasks: TeamTaskData[]): Map<TaskStatus, TeamTaskData[]> {
  const map = new Map<TaskStatus, TeamTaskData[]>()
  for (const s of KANBAN_STATUSES) map.set(s, [])
  for (const t of tasks) {
    const arr = map.get(t.status)
    if (arr) arr.push(t)
  }
  return map
}

export function getEngineeringWorkflowStatus(task: TeamTaskData): EngineeringWorkflowStatus {
  return task.metadata?.workflowStatus ?? 'DRAFT'
}

export function formatEngineeringWorkflowStatus(status: EngineeringWorkflowStatus): string {
  const labels: Record<EngineeringWorkflowStatus, string> = {
    DRAFT: 'Draft',
    PM_REVIEW: 'PM Review',
    ARCHITECTURE_REQUESTED: 'Architecture Requested',
    ARCHITECTURE_READY: 'Architecture Ready',
    PM_APPROVED: 'PM Approved',
    READY_FOR_DEV: 'Ready For Dev',
    DEV_CLAIMED: 'Dev Claimed',
    CODING: 'Coding',
    TESTING: 'Testing',
    MR_CREATED: 'MR Created',
    IN_REVIEW: 'In Review',
    MERGED: 'Merged',
    REJECTED: 'Rejected',
  }
  return labels[status] ?? status
}

export function groupByEngineeringWorkflowStatus(tasks: TeamTaskData[]) {
  const map = new Map<EngineeringWorkflowStatus, TeamTaskData[]>()
  for (const s of ENGINEERING_WORKFLOW_STATUSES) map.set(s, [])

  for (const task of tasks) {
    const status = getEngineeringWorkflowStatus(task)
    const group = map.get(status)
    if (group) group.push(task)
  }

  return map
}
