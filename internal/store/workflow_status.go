package store

import "time"

// Engineering workflow substatus constants — stored in task.metadata["workflowStatus"].
// These are the single source of truth for all substatus values used across
// backend handlers, agent tools, and frontend types.
const (
	// TODO group — maps to TeamTaskStatusPending
	WorkflowStatusDraft               = "DRAFT"
	WorkflowStatusWaitingPMAnalysis   = "WAITING_PM_ANALYSIS"
	WorkflowStatusReadyForEngineering = "READY_FOR_ENGINEERING"

	// IN_PROGRESS group — maps to TeamTaskStatusInProgress
	WorkflowStatusPMReview          = "PM_REVIEW"
	WorkflowStatusArchitecturePlanning = "ARCHITECTURE_PLANNING"
	WorkflowStatusArchitectureReady = "ARCHITECTURE_READY"
	WorkflowStatusCodingPlanReady   = "CODING_PLAN_READY"
	WorkflowStatusInDev             = "IN_DEV"
	WorkflowStatusInReview          = "IN_REVIEW"
	WorkflowStatusReadyToMerge      = "READY_TO_MERGE"

	// BLOCKED group — maps to TeamTaskStatusBlocked
	WorkflowStatusBlockedRequirement = "BLOCKED_REQUIREMENT"
	WorkflowStatusBlockedTechnical   = "BLOCKED_TECHNICAL"
	WorkflowStatusBlockedDependency  = "BLOCKED_DEPENDENCY"
	WorkflowStatusBlockedReview      = "BLOCKED_REVIEW"

	// DONE group — maps to TeamTaskStatusCompleted
	WorkflowStatusMerged    = "MERGED"
	WorkflowStatusDeployed  = "DEPLOYED"
	WorkflowStatusCompleted = "COMPLETED"
	WorkflowStatusCancelled = "CANCELLED"
)

// WorkflowStatusParentMap maps each engineering substatus to the canonical
// GoClaw task.status value. This is the single source of truth — all backend
// handlers and agent tools must use this map when auto-syncing task.status.
var WorkflowStatusParentMap = map[string]string{
	// TODO
	WorkflowStatusDraft:               TeamTaskStatusPending,
	WorkflowStatusWaitingPMAnalysis:   TeamTaskStatusPending,
	WorkflowStatusReadyForEngineering: TeamTaskStatusPending,

	// IN_PROGRESS
	WorkflowStatusPMReview:             TeamTaskStatusInProgress,
	WorkflowStatusArchitecturePlanning: TeamTaskStatusInProgress,
	WorkflowStatusArchitectureReady:    TeamTaskStatusInProgress,
	WorkflowStatusCodingPlanReady:      TeamTaskStatusInProgress,
	WorkflowStatusInDev:                TeamTaskStatusInProgress,
	WorkflowStatusInReview:             TeamTaskStatusInProgress,
	WorkflowStatusReadyToMerge:         TeamTaskStatusInProgress,

	// BLOCKED
	WorkflowStatusBlockedRequirement: TeamTaskStatusBlocked,
	WorkflowStatusBlockedTechnical:   TeamTaskStatusBlocked,
	WorkflowStatusBlockedDependency:  TeamTaskStatusBlocked,
	WorkflowStatusBlockedReview:      TeamTaskStatusBlocked,

	// DONE
	WorkflowStatusMerged:    TeamTaskStatusCompleted,
	WorkflowStatusDeployed:  TeamTaskStatusCompleted,
	WorkflowStatusCompleted: TeamTaskStatusCompleted,
	WorkflowStatusCancelled: TeamTaskStatusCompleted,
}

// DefaultWorkflowStatusForParent returns a sensible default substatus when a
// task has no workflowStatus set but has a known task.status.
var DefaultWorkflowStatusForParent = map[string]string{
	TeamTaskStatusPending:    WorkflowStatusDraft,
	TeamTaskStatusInProgress: WorkflowStatusPMReview,
	TeamTaskStatusBlocked:    WorkflowStatusBlockedDependency,
	TeamTaskStatusCompleted:  WorkflowStatusCompleted,
	TeamTaskStatusFailed:     WorkflowStatusCompleted,
	TeamTaskStatusInReview:   WorkflowStatusInReview,
	TeamTaskStatusCancelled:  WorkflowStatusCancelled,
}

// ParentStatusFromWorkflow returns the GoClaw task.status that corresponds to
// the given engineering substatus. Returns TeamTaskStatusPending ("pending") as
// a safe fallback for unknown values.
func ParentStatusFromWorkflow(workflowStatus string) string {
	if parent, ok := WorkflowStatusParentMap[workflowStatus]; ok {
		return parent
	}
	return TeamTaskStatusPending
}

// IsValidWorkflowStatus returns true if the given string is a known substatus.
func IsValidWorkflowStatus(s string) bool {
	_, ok := WorkflowStatusParentMap[s]
	return ok
}

// AppendWorkflowHistory appends one WorkflowStatusHistoryItem to
// metadata["workflowStatusHistory"]. It is a no-op when from == to to prevent
// duplicate records. Exported so both gateway/methods and tools packages can use it.
func AppendWorkflowHistory(metadata map[string]any, from, to, actor, note string) {
	if from == to {
		return
	}
	existing, _ := metadata["workflowStatusHistory"].([]any)
	item := map[string]any{
		"to":    to,
		"actor": actor,
		"at":    time.Now().UTC().Format(time.RFC3339),
		"note":  note,
	}
	if from == "" {
		item["from"] = nil
	} else {
		item["from"] = from
	}
	metadata["workflowStatusHistory"] = append(existing, item)
}
