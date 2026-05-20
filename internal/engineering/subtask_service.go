package engineering

import (
	"context"
	"log/slog"
	"sort"
	"time"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// SubtaskService manages engineering subtask lifecycle.
type SubtaskService struct {
	engStore   Store
	teamStore  store.TaskStore
	aggregator *EngineeringTaskStatusAggregator
}

// NewSubtaskService creates a new SubtaskService.
func NewSubtaskService(engStore Store, teamStore store.TaskStore, aggregator *EngineeringTaskStatusAggregator) *SubtaskService {
	return &SubtaskService{
		engStore:   engStore,
		teamStore:  teamStore,
		aggregator: aggregator,
	}
}

// Create creates a new engineering subtask and runs the aggregator.
func (s *SubtaskService) Create(ctx context.Context, input CreateSubtaskInput) (*EngineeringSubtask, error) {
	if input.SubtaskType == "" {
		return nil, ErrInvalidTransition // reuse; caller should check input
	}
	if input.Title == "" {
		return nil, ErrInvalidTransition
	}

	subtask := &EngineeringSubtask{
		ID:           uuid.Must(uuid.NewV7()),
		ParentTaskID: input.ParentTaskID,
		TenantID:     input.TenantID,
		TeamID:       input.TeamID,
		SubtaskType:  input.SubtaskType,
		Title:        input.Title,
		Description:  input.Description,
		Status:       SubtaskStatusDraft,
		OwnerAgentID: input.OwnerAgentID,
		SortOrder:    input.SortOrder,
		Priority:     input.Priority,
		CreatedBy:    input.CreatedBy,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}

	var result *EngineeringSubtask
	err := s.engStore.RunInTx(ctx, func(txCtx context.Context) error {
		if err := s.engStore.CreateSubtask(txCtx, subtask); err != nil {
			return err
		}

		// Record activity (best-effort inside tx).
		_ = s.recordActivity(txCtx, RecordActivityInput{
			ParentTaskID: input.ParentTaskID,
			SubtaskID:    &subtask.ID,
			ActivityType: ActivitySubtaskCreated,
			Summary:      strPtr("Subtask created: " + input.Title),
		})

		// Run aggregator inside the same transaction.
		if _, err := s.aggregator.Aggregate(txCtx, input.ParentTaskID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	result = subtask
	return result, nil
}

// Get returns a subtask by ID.
func (s *SubtaskService) Get(ctx context.Context, id uuid.UUID) (*EngineeringSubtask, error) {
	return s.engStore.GetSubtask(ctx, id)
}

// List returns all subtasks for a parent task.
func (s *SubtaskService) List(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringSubtask, error) {
	return s.engStore.ListSubtasksByParentTask(ctx, parentTaskID)
}

// Update updates mutable fields on a subtask.
func (s *SubtaskService) Update(ctx context.Context, input UpdateSubtaskInput) (*EngineeringSubtask, error) {
	updates := map[string]any{
		"updated_at": time.Now().UTC(),
	}
	if input.Title != nil {
		updates["title"] = *input.Title
	}
	if input.Description != nil {
		updates["description"] = *input.Description
	}
	if input.OwnerAgentID != nil {
		updates["owner_agent_id"] = *input.OwnerAgentID
	}
	if input.Priority != nil {
		updates["priority"] = *input.Priority
	}
	if input.BlockedReason != nil {
		updates["blocked_reason"] = *input.BlockedReason
	}
	if input.UpdatedBy != nil {
		updates["updated_by"] = *input.UpdatedBy
	}

	if err := s.engStore.UpdateSubtask(ctx, input.SubtaskID, updates); err != nil {
		return nil, err
	}
	return s.engStore.GetSubtask(ctx, input.SubtaskID)
}

// ChangeStatus transitions a subtask to a new status.
// All engineering writes (subtask update, history, activity, aggregation) run
// inside a single database transaction via RunInTx.
func (s *SubtaskService) ChangeStatus(ctx context.Context, input ChangeStatusInput) (*EngineeringSubtask, error) {
	subtask, err := s.engStore.GetSubtask(ctx, input.SubtaskID)
	if err != nil {
		return nil, err
	}

	// Gate: COMPLETED requires USER actor.
	if input.ToStatus == SubtaskStatusCompleted && input.ChangedByType != ChangedByUser {
		return nil, ErrGateRequiresHuman
	}

	// Validate transition.
	if err := ValidateTransition(subtask.Status, input.ToStatus); err != nil {
		return nil, err
	}

	// Permission check for agent callers.
	if input.AgentType != "" && input.ChangedByType != ChangedByUser {
		if err := CheckStatusPermission(input.AgentType, input.ToStatus); err != nil {
			return nil, err
		}
	}

	now := time.Now().UTC()
	fromStatus := subtask.Status

	err = s.engStore.RunInTx(ctx, func(txCtx context.Context) error {
		// Update subtask status.
		updates := map[string]any{
			"status":     input.ToStatus,
			"updated_at": now,
		}
		if input.ToStatus == SubtaskStatusInProgress && subtask.StartedAt == nil {
			updates["started_at"] = now
		}
		if input.ToStatus == SubtaskStatusCompleted {
			updates["completed_at"] = now
		}
		if input.ToStatus == SubtaskStatusBlocked && input.Reason != nil {
			updates["blocked_reason"] = *input.Reason
		}
		if err := s.engStore.UpdateSubtask(txCtx, input.SubtaskID, updates); err != nil {
			return err
		}

		// Append history.
		hist := &EngineeringSubtaskStatusHistory{
			ID:            uuid.Must(uuid.NewV7()),
			SubtaskID:     input.SubtaskID,
			ParentTaskID:  subtask.ParentTaskID,
			FromStatus:    &fromStatus,
			ToStatus:      input.ToStatus,
			Reason:        input.Reason,
			ChangedBy:     input.ChangedBy,
			ChangedByType: input.ChangedByType,
			ChangedAt:     now,
		}
		if err := s.engStore.AppendStatusHistory(txCtx, hist); err != nil {
			return err
		}

		// Gate advancement: when USER completes a subtask, advance the next
		// eligible DRAFT subtask to READY in the same transaction.
		if input.ToStatus == SubtaskStatusCompleted && input.ChangedByType == ChangedByUser {
			if err := s.advanceNextSubtask(txCtx, subtask.ParentTaskID, now); err != nil {
				slog.Warn("gate advancement failed", "parentTaskID", subtask.ParentTaskID, "error", err)
			}
		}

		// Record activity (best-effort inside tx).
		summary := fromStatus + " -> " + input.ToStatus
		_ = s.recordActivity(txCtx, RecordActivityInput{
			ParentTaskID: subtask.ParentTaskID,
			SubtaskID:    &input.SubtaskID,
			ActivityType: ActivitySubtaskStatusChanged,
			Summary:      &summary,
		})

		// Run aggregator inside the same transaction.
		if _, err := s.aggregator.Aggregate(txCtx, subtask.ParentTaskID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.engStore.GetSubtask(ctx, input.SubtaskID)
}

// advanceNextSubtask advances eligible DRAFT subtasks to READY after a prior
// completion. It runs inside the caller's transaction.
func (s *SubtaskService) advanceNextSubtask(ctx context.Context, parentTaskID uuid.UUID, now time.Time) error {
	subtasks, err := s.engStore.ListSubtasksByParentTask(ctx, parentTaskID)
	if err != nil {
		return err
	}

	sort.SliceStable(subtasks, func(i, j int) bool {
		if subtasks[i].SortOrder == subtasks[j].SortOrder {
			return subtasks[i].ID.String() < subtasks[j].ID.String()
		}
		return subtasks[i].SortOrder < subtasks[j].SortOrder
	})

	for i := range subtasks {
		sub := subtasks[i]
		if sub.Status != SubtaskStatusDraft {
			continue
		}
		eligible := true
		for _, prev := range subtasks {
			if prev.SortOrder >= sub.SortOrder {
				break
			}
			if prev.Status != SubtaskStatusCompleted && prev.Status != SubtaskStatusCancelled {
				eligible = false
				break
			}
		}
		if !eligible {
			continue
		}

		updates := map[string]any{
			"status":     SubtaskStatusReady,
			"updated_at": now,
		}
		if err := s.engStore.UpdateSubtask(ctx, sub.ID, updates); err != nil {
			return err
		}

		fromStatus := sub.Status
		reason := "auto-advanced after previous completion"
		hist := &EngineeringSubtaskStatusHistory{
			ID:            uuid.Must(uuid.NewV7()),
			SubtaskID:     sub.ID,
			ParentTaskID:  parentTaskID,
			FromStatus:    &fromStatus,
			ToStatus:      SubtaskStatusReady,
			Reason:        &reason,
			ChangedByType: ChangedBySystemAggregator,
			ChangedAt:     now,
		}
		if err := s.engStore.AppendStatusHistory(ctx, hist); err != nil {
			return err
		}

		summary := fromStatus + " -> " + SubtaskStatusReady
		_ = s.recordActivity(ctx, RecordActivityInput{
			ParentTaskID: parentTaskID,
			SubtaskID:    &sub.ID,
			ActivityType: ActivitySubtaskStatusChanged,
			Summary:      &summary,
		})
	}

	return nil
}

// Delete removes a subtask and runs the aggregator inside a transaction.
func (s *SubtaskService) Delete(ctx context.Context, id uuid.UUID) error {
	subtask, err := s.engStore.GetSubtask(ctx, id)
	if err != nil {
		return err
	}
	return s.engStore.RunInTx(ctx, func(txCtx context.Context) error {
		if err := s.engStore.DeleteSubtask(txCtx, id); err != nil {
			return err
		}
		_, _ = s.aggregator.Aggregate(txCtx, subtask.ParentTaskID)
		return nil
	})
}

// recordActivity is a best-effort helper — errors are intentionally ignored
// so activity logging never blocks the main operation.
func (s *SubtaskService) recordActivity(ctx context.Context, input RecordActivityInput) error {
	a := &EngineeringActivity{
		ID:           uuid.Must(uuid.NewV7()),
		ParentTaskID: input.ParentTaskID,
		SubtaskID:    input.SubtaskID,
		AgentID:      input.AgentID,
		ActivityType: input.ActivityType,
		Summary:      input.Summary,
		CreatedAt:    time.Now().UTC(),
	}
	return s.engStore.CreateActivity(ctx, a)
}

//go:fix inline
func strPtr(s string) *string { return &s }
