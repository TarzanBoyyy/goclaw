package engineering

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// EngineeringTaskStatusAggregator is the sole authority for updating
// team_tasks.status for engineering-enabled tasks. It runs after every
// subtask mutation inside the same transaction.
type EngineeringTaskStatusAggregator struct {
	engStore  Store
	teamStore store.TaskStore
}

// NewAggregator creates a new EngineeringTaskStatusAggregator.
func NewAggregator(engStore Store, teamStore store.TaskStore) *EngineeringTaskStatusAggregator {
	return &EngineeringTaskStatusAggregator{
		engStore:  engStore,
		teamStore: teamStore,
	}
}

// Aggregate computes the parent task status from all subtasks, updates
// team_tasks.status + metadata mirror, and inserts a progress snapshot.
// Must be called inside the same DB transaction as the triggering subtask write.
func (a *EngineeringTaskStatusAggregator) Aggregate(ctx context.Context, parentTaskID uuid.UUID) (*AggregateResult, error) {
	subtasks, err := a.engStore.ListSubtasksByParentTask(ctx, parentTaskID)
	if err != nil {
		return nil, err
	}

	// Compute parent status via precedence rules (§6.4).
	parentStatus := computeParentStatus(subtasks)

	// Compute progress.
	progress := Calculate(subtasks)

	// Compute metadata.workflowStatus mirror (§6.5).
	workflowStatus := computeWorkflowMirror(subtasks)

	// Load parent task to update metadata.
	task, err := a.teamStore.GetTask(ctx, parentTaskID)
	if err != nil {
		return nil, err
	}

	if task.Metadata == nil {
		task.Metadata = make(map[string]any)
	}

	// Append workflowStatusHistory only when mirror stage changes.
	prevMirror, _ := task.Metadata["workflowStatus"].(string)
	if prevMirror != workflowStatus {
		store.AppendWorkflowHistory(task.Metadata, prevMirror, workflowStatus, "aggregator", "")
	}
	task.Metadata["workflowStatus"] = workflowStatus

	// Persist parent task update.
	updates := map[string]any{
		"status":           parentStatus,
		"progress_percent": progress.Percent,
		"progress_step":    progress.Step,
		"metadata":         task.Metadata,
	}
	if err := a.teamStore.UpdateTask(ctx, parentTaskID, updates); err != nil {
		return nil, err
	}

	// Insert progress snapshot.
	snap := buildProgressSnapshot(parentTaskID, subtasks, progress)
	if err := a.engStore.InsertProgressSnapshot(ctx, snap); err != nil {
		return nil, err
	}

	return &AggregateResult{
		ParentStatus:    parentStatus,
		WorkflowStatus:  workflowStatus,
		ProgressPercent: progress.Percent,
		ProgressStep:    progress.Step,
	}, nil
}

// computeParentStatus applies precedence rules §6.4. First match wins.
func computeParentStatus(subtasks []EngineeringSubtask) string {
	if len(subtasks) == 0 {
		return store.TeamTaskStatusPending
	}

	allCancelled := true
	allCompleted := true
	anyBlocked := false
	anyInReviewOrQA := false
	anyInProgress := false
	anyReadyOrNeedClarification := false

	for _, s := range subtasks {
		if s.Status != SubtaskStatusCancelled {
			allCancelled = false
		}
		if s.Status != SubtaskStatusCompleted && s.Status != SubtaskStatusCancelled {
			allCompleted = false
		}
		switch s.Status {
		case SubtaskStatusBlocked:
			anyBlocked = true
		case SubtaskStatusInReview, SubtaskStatusQATesting:
			anyInReviewOrQA = true
		case SubtaskStatusInProgress:
			anyInProgress = true
		case SubtaskStatusReady, SubtaskStatusNeedClarification:
			anyReadyOrNeedClarification = true
		}
	}

	switch {
	case allCancelled:
		return store.TeamTaskStatusCancelled
	case allCompleted:
		return store.TeamTaskStatusCompleted
	case anyBlocked && !anyInProgress && !anyInReviewOrQA:
		return store.TeamTaskStatusBlocked
	case anyInReviewOrQA:
		return store.TeamTaskStatusInReview
	case anyInProgress:
		return store.TeamTaskStatusInProgress
	case anyReadyOrNeedClarification:
		return store.TeamTaskStatusPending
	default:
		return store.TeamTaskStatusPending
	}
}

// computeWorkflowMirror maps aggregate subtask state to a metadata.workflowStatus
// mirror value per §6.5.
func computeWorkflowMirror(subtasks []EngineeringSubtask) string {
	if len(subtasks) == 0 {
		return store.WorkflowStatusDraft
	}

	allCancelled := true
	allCompleted := true
	anyBlocked := false
	blockedStatus := ""
	hasArchComplete := false
	hasImplInProgress := false
	hasImplInReview := false
	hasReviewComplete := false
	hasQAActive := false
	hasPMInProgress := false
	hasArchInProgress := false

	for _, s := range subtasks {
		if s.Status != SubtaskStatusCancelled {
			allCancelled = false
		}
		if s.Status != SubtaskStatusCompleted && s.Status != SubtaskStatusCancelled {
			allCompleted = false
		}
		if s.Status == SubtaskStatusBlocked {
			anyBlocked = true
			blockedStatus = inferBlockedMirror(s.SubtaskType)
		}
		switch s.SubtaskType {
		case SubtaskTypePMAnalysis, SubtaskTypePlanning:
			if s.Status == SubtaskStatusInProgress || s.Status == SubtaskStatusNeedClarification {
				hasPMInProgress = true
			}
		case SubtaskTypeArchitecture:
			if s.Status == SubtaskStatusInProgress {
				hasArchInProgress = true
			}
			if s.Status == SubtaskStatusCompleted {
				hasArchComplete = true
			}
		case SubtaskTypeImplementation, SubtaskTypeBackendImplementation, SubtaskTypeFrontendImplementation:
			if s.Status == SubtaskStatusInProgress {
				hasImplInProgress = true
			}
			if s.Status == SubtaskStatusInReview {
				hasImplInReview = true
			}
		case SubtaskTypeReview, SubtaskTypeCodeReview:
			if s.Status == SubtaskStatusCompleted {
				hasReviewComplete = true
			}
		case SubtaskTypeQA, SubtaskTypeQATesting:
			if s.Status == SubtaskStatusInProgress || s.Status == SubtaskStatusQATesting {
				hasQAActive = true
			}
		}
	}

	switch {
	case allCancelled:
		return store.WorkflowStatusCancelled
	case allCompleted:
		return store.WorkflowStatusCompleted
	case anyBlocked:
		return blockedStatus
	case hasQAActive:
		return store.WorkflowStatusReadyToMerge
	case hasReviewComplete:
		return store.WorkflowStatusReadyToMerge
	case hasImplInReview:
		return store.WorkflowStatusInReview
	case hasImplInProgress:
		return store.WorkflowStatusInDev
	case hasArchComplete && !hasImplInProgress:
		return store.WorkflowStatusArchitectureReady
	case hasArchInProgress:
		return store.WorkflowStatusArchitecturePlanning
	case hasPMInProgress:
		return store.WorkflowStatusWaitingPMAnalysis
	default:
		return store.WorkflowStatusDraft
	}
}

// inferBlockedMirror maps a blocked subtask type to the nearest BLOCKED_* mirror.
func inferBlockedMirror(subtaskType string) string {
	switch subtaskType {
	case SubtaskTypePMAnalysis, SubtaskTypePlanning:
		return store.WorkflowStatusBlockedRequirement
	case SubtaskTypeArchitecture:
		return store.WorkflowStatusBlockedTechnical
	case SubtaskTypeImplementation, SubtaskTypeBackendImplementation, SubtaskTypeFrontendImplementation:
		return store.WorkflowStatusBlockedDependency
	case SubtaskTypeReview, SubtaskTypeCodeReview:
		return store.WorkflowStatusBlockedReview
	default:
		return store.WorkflowStatusBlockedTechnical
	}
}

// buildProgressSnapshot constructs a snapshot row from current subtask state.
func buildProgressSnapshot(parentTaskID uuid.UUID, subtasks []EngineeringSubtask, progress ProgressResult) *EngineeringProgressSnapshot {
	var open, completed, blocked, inReview int
	for _, s := range subtasks {
		switch s.Status {
		case SubtaskStatusCompleted:
			completed++
		case SubtaskStatusBlocked:
			blocked++
		case SubtaskStatusInReview, SubtaskStatusQATesting:
			inReview++
		case SubtaskStatusCancelled:
			// not counted
		default:
			open++
		}
	}
	step := progress.Step
	return &EngineeringProgressSnapshot{
		ID:                uuid.Must(uuid.NewV7()),
		ParentTaskID:      parentTaskID,
		ProgressPercent:   progress.Percent,
		ProgressStep:      &step,
		OpenSubtasks:      open,
		CompletedSubtasks: completed,
		BlockedSubtasks:   blocked,
		InReviewSubtasks:  inReview,
		CapturedAt:        time.Now().UTC(),
	}
}
