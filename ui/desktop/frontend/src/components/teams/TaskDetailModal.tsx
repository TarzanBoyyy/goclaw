import { useState, useEffect } from 'react'
import { useTranslation } from 'react-i18next'
import { Combobox } from '../common/Combobox'
import { ConfirmDialog } from '../common/ConfirmDialog'
import { IconClose, IconTrash } from '../common/Icons'
import { TERMINAL_STATUSES, getEngineeringWorkflowStatus } from '../../types/team'
import { TaskDetailBody } from './task-detail-meta'
import type { TeamTaskData, TeamMemberData, TeamTaskAttachment } from '../../types/team'

interface TaskDetailModalProps {
  task: TeamTaskData
  members: TeamMemberData[]
  onClose: () => void
  onAssign: (taskId: string, agentKey: string) => Promise<unknown>
  onDelete: (taskId: string) => Promise<void>
  onFetchDetail?: (teamId: string, taskId: string) => Promise<{ task: TeamTaskData; attachments: TeamTaskAttachment[] } | null>
  onUpdateWorkflow?: (taskId: string, params: {
    action: string
    comment?: string
    payload?: Record<string, unknown>
  }) => Promise<TeamTaskData | undefined>
}

export function TaskDetailModal({ task, members, onClose, onAssign, onDelete, onFetchDetail, onUpdateWorkflow }: TaskDetailModalProps) {
  const { t } = useTranslation('teams')
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [attachments, setAttachments] = useState<TeamTaskAttachment[]>([])
  const [workflowUpdating, setWorkflowUpdating] = useState(false)

  useEffect(() => {
    if (!onFetchDetail) return
    onFetchDetail(task.team_id, task.id).then((res) => {
      if (res) setAttachments(res.attachments)
    })
  }, [task.id, task.team_id, onFetchDetail])

  const isTerminal = TERMINAL_STATUSES.has(task.status)
  const member = task.owner_agent_id ? members.find((m) => m.agent_id === task.owner_agent_id) : undefined

  const memberOptions = members.map((m) => ({
    value: m.agent_key || m.agent_id,
    label: `${m.emoji || ''} ${m.display_name || m.agent_key || m.agent_id}`.trim(),
  }))

  const handleDelete = async () => {
    try {
      await onDelete(task.id)
      onClose()
    } finally {
      setConfirmDelete(false)
    }
  }

  const handleWorkflowUpdate = async (params: {
    action: string
    comment?: string
    payload?: Record<string, unknown>
  }) => {
    if (!onUpdateWorkflow) return
    setWorkflowUpdating(true)
    try {
      await onUpdateWorkflow(task.id, params)
    } finally {
      setWorkflowUpdating(false)
    }
  }

  const workflowStatus = getEngineeringWorkflowStatus(task)
  const taskType = task.task_type || 'parent'

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50" onClick={onClose}>
      <div
        onClick={(e) => e.stopPropagation()}
        className="bg-surface-primary border border-border rounded-xl shadow-xl w-[95vw] max-w-4xl max-h-[85vh] flex flex-col mx-4"
      >
        {/* Header */}
        <div className="px-6 pt-5 pb-4 border-b border-border shrink-0">
          <div className="flex items-start gap-3">
            <div className="flex-1 min-w-0">
              <h3 className="text-base font-semibold text-text-primary leading-snug sm:text-lg mt-1">{task.subject}</h3>
            </div>
            <button onClick={onClose} className="text-text-muted hover:text-text-primary p-1.5 cursor-pointer shrink-0 rounded-lg hover:bg-surface-tertiary">
              <IconClose />
            </button>
          </div>
        </div>

        {/* Scrollable body */}
        <div className="flex-1 overflow-y-auto overscroll-contain space-y-4 px-6 py-4">
          <TaskDetailBody task={task} members={members} attachments={attachments} />
          <div className="rounded-lg border border-border p-4 space-y-3">
            <div>
              <h4 className="text-sm font-semibold text-text-primary">{t('engineeringWorkflow', 'Engineering Workflow')}</h4>
              <p className="text-xs text-text-muted mt-1">{workflowStatus}</p>
            </div>
            <div className="flex flex-wrap gap-2">
              {taskType === 'parent' && workflowStatus === 'DRAFT' && (
                <button onClick={() => handleWorkflowUpdate({ action: 'submit_for_pm_review' })} disabled={workflowUpdating} className="px-3 py-1.5 text-xs rounded-lg border border-border bg-surface-tertiary text-text-primary hover:bg-surface-secondary disabled:opacity-50 cursor-pointer">{t('submitForPmReview', 'Submit for PM Review')}</button>
              )}
              {taskType === 'parent' && (workflowStatus === 'DRAFT' || workflowStatus === 'PM_REVIEW' || workflowStatus === 'ARCHITECTURE_READY') && (
                <button onClick={() => handleWorkflowUpdate({ action: 'request_architecture' })} disabled={workflowUpdating} className="px-3 py-1.5 text-xs rounded-lg border border-border bg-surface-tertiary text-text-primary hover:bg-surface-secondary disabled:opacity-50 cursor-pointer">{t('requestArchitecture', 'Request Architecture')}</button>
              )}
              {taskType === 'parent' && (workflowStatus === 'PM_REVIEW' || workflowStatus === 'ARCHITECTURE_READY') && (
                <button onClick={() => handleWorkflowUpdate({ action: 'pm_approve' })} disabled={workflowUpdating} className="px-3 py-1.5 text-xs rounded-lg border border-border bg-surface-tertiary text-text-primary hover:bg-surface-secondary disabled:opacity-50 cursor-pointer">{t('pmApprove', 'PM Approve')}</button>
              )}
              {taskType === 'parent' && workflowStatus === 'PM_APPROVED' && (
                <button onClick={() => handleWorkflowUpdate({ action: 'assign_developer' })} disabled={workflowUpdating} className="px-3 py-1.5 text-xs rounded-lg border border-border bg-surface-tertiary text-text-primary hover:bg-surface-secondary disabled:opacity-50 cursor-pointer">{t('assignDeveloper', 'Assign Developer')}</button>
              )}
              {taskType === 'implementation_subtask' && workflowStatus === 'READY_FOR_DEV' && (
                <button onClick={() => handleWorkflowUpdate({ action: 'claim_task' })} disabled={workflowUpdating} className="px-3 py-1.5 text-xs rounded-lg border border-border bg-surface-tertiary text-text-primary hover:bg-surface-secondary disabled:opacity-50 cursor-pointer">{t('claimTask', 'Claim Task')}</button>
              )}
              {taskType === 'implementation_subtask' && workflowStatus === 'DEV_CLAIMED' && (
                <button onClick={() => handleWorkflowUpdate({ action: 'approve_coding' })} disabled={workflowUpdating} className="px-3 py-1.5 text-xs rounded-lg border border-border bg-surface-tertiary text-text-primary hover:bg-surface-secondary disabled:opacity-50 cursor-pointer">{t('startCoding', 'Start Coding')}</button>
              )}
              {taskType === 'implementation_subtask' && workflowStatus === 'CODING' && (
                <button onClick={() => handleWorkflowUpdate({ action: 'start_testing' })} disabled={workflowUpdating} className="px-3 py-1.5 text-xs rounded-lg border border-border bg-surface-tertiary text-text-primary hover:bg-surface-secondary disabled:opacity-50 cursor-pointer">{t('startTesting', 'Start Testing')}</button>
              )}
              {taskType === 'implementation_subtask' && workflowStatus === 'TESTING' && (
                <button onClick={() => handleWorkflowUpdate({ action: 'attach_mr', payload: { mergeRequestUrl: task.metadata?.mergeRequestUrl ?? '' } })} disabled={workflowUpdating} className="px-3 py-1.5 text-xs rounded-lg border border-border bg-surface-tertiary text-text-primary hover:bg-surface-secondary disabled:opacity-50 cursor-pointer">{t('attachMr', 'Attach MR')}</button>
              )}
              {workflowStatus === 'MR_CREATED' && (
                <button onClick={() => handleWorkflowUpdate({ action: 'start_review' })} disabled={workflowUpdating} className="px-3 py-1.5 text-xs rounded-lg border border-border bg-surface-tertiary text-text-primary hover:bg-surface-secondary disabled:opacity-50 cursor-pointer">{t('startReview', 'Start Review')}</button>
              )}
              {workflowStatus === 'IN_REVIEW' && (
                <button onClick={() => handleWorkflowUpdate({ action: 'mark_merged', payload: { mergeRequestUrl: task.metadata?.mergeRequestUrl ?? '', mergedAt: new Date().toISOString() } })} disabled={workflowUpdating} className="px-3 py-1.5 text-xs rounded-lg border border-border bg-surface-tertiary text-text-primary hover:bg-surface-secondary disabled:opacity-50 cursor-pointer">{t('markMerged', 'Mark Merged')}</button>
              )}
              {workflowStatus !== 'MERGED' && workflowStatus !== 'REJECTED' && (
                <button onClick={() => handleWorkflowUpdate({ action: 'reject', comment: 'Rejected from UI' })} disabled={workflowUpdating} className="px-3 py-1.5 text-xs rounded-lg border border-red-500/30 text-red-600 hover:bg-red-500/10 disabled:opacity-50 cursor-pointer">{t('rejectWorkflow', 'Reject')}</button>
              )}
            </div>
          </div>
        </div>

        {/* Footer */}
        <div className="flex items-center gap-3 px-6 py-3 border-t border-border shrink-0">
          {!isTerminal && (
            <div className="max-w-[240px]">
              <Combobox
                options={memberOptions}
                value={member?.agent_key || task.owner_agent_key || ''}
                onChange={(key) => onAssign(task.id, key)}
                placeholder={t('assignTo', 'Assign to...')}
              />
            </div>
          )}
          <div className="flex-1" />
          {isTerminal && (
            <button
              onClick={() => setConfirmDelete(true)}
              className="flex items-center gap-1.5 text-sm text-error hover:text-error/80 px-4 py-2 rounded-lg border border-error/30 hover:bg-error/10 transition-colors cursor-pointer"
            >
              <IconTrash />
              {t('delete', 'Delete')}
            </button>
          )}
        </div>

        <ConfirmDialog
          open={confirmDelete}
          onOpenChange={setConfirmDelete}
          title={t('deleteTask', 'Delete task?')}
          description={t('deleteTaskConfirm', 'This action cannot be undone.')}
          confirmLabel={t('delete', 'Delete')}
          variant="destructive"
          onConfirm={handleDelete}
        />
      </div>
    </div>
  )
}
