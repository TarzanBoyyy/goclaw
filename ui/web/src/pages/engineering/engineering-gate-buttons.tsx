import { useState } from 'react'

interface EngineeringGateButtonsProps {
  taskId: string
  workflowStatus?: string
  onSuccess?: () => void
}

const GATE_ACTIONS: Record<string, { label: string; gate: string; description: string }> = {
  WAITING_PM_ANALYSIS: { label: 'Approve PM Scope', gate: 'approve-pm-scope', description: 'Mark PM analysis complete and advance to architecture' },
  PM_REVIEW: { label: 'Approve PM Scope', gate: 'approve-pm-scope', description: 'Mark PM analysis complete and advance to architecture' },
  ARCHITECTURE_PLANNING: { label: 'Approve Architecture', gate: 'approve-architecture', description: 'Mark architecture complete and advance to implementation' },
  ARCHITECTURE_READY: { label: 'Approve Architecture', gate: 'approve-architecture', description: 'Mark architecture complete and advance to implementation' },
  IN_DEV: { label: 'Move to Review', gate: 'move-to-review', description: 'Mark implementation complete and move to code review' },
  IN_REVIEW: { label: 'Approve Review', gate: 'approve-review', description: 'Approve the code review and advance to QA' },
  READY_TO_MERGE: { label: 'Pass QA', gate: 'pass-qa', description: 'Mark QA complete and advance to deployment' },
  MERGED: { label: 'Pass QA', gate: 'pass-qa', description: 'Mark QA complete and advance to deployment' },
  DEPLOYED: { label: 'Mark Deploy Complete', gate: 'mark-deploy-complete', description: 'Mark deployment complete and close the task' },
}

export function EngineeringGateButtons({ taskId, workflowStatus, onSuccess }: EngineeringGateButtonsProps) {
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  if (!workflowStatus) return null
  const action = GATE_ACTIONS[workflowStatus]
  if (!action) return null

  const handleGate = async () => {
    setLoading(true)
    setError(null)
    try {
      const res = await fetch(`/v1/tasks/${taskId}/engineering/gates/${action.gate}`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
      })
      if (!res.ok) {
        const body = await res.json().catch(() => ({}))
        throw new Error(body.message ?? `Gate action failed (${res.status})`)
      }
      onSuccess?.()
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Unknown error')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center gap-3">
        <button
          onClick={handleGate}
          disabled={loading}
          className="flex items-center gap-2 rounded-lg bg-primary px-4 py-2 text-sm font-medium text-primary-foreground transition-colors hover:bg-primary/90 disabled:opacity-50"
        >
          {loading && (
            <svg className="h-4 w-4 animate-spin" fill="none" viewBox="0 0 24 24">
              <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
              <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4z" />
            </svg>
          )}
          {action.label}
        </button>
        <p className="text-xs text-muted-foreground">{action.description}</p>
      </div>
      {error && <p className="rounded bg-red-50 px-3 py-2 text-xs text-red-600">{error}</p>}
    </div>
  )
}
