package engineering

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// AgentActivityService records and retrieves agent activity entries.
type AgentActivityService struct {
	engStore Store
}

// NewAgentActivityService creates a new AgentActivityService.
func NewAgentActivityService(engStore Store) *AgentActivityService {
	return &AgentActivityService{engStore: engStore}
}

// Record appends an activity entry. Errors are non-fatal — callers may ignore.
func (s *AgentActivityService) Record(ctx context.Context, input RecordActivityInput) error {
	a := &EngineeringActivity{
		ID:           uuid.Must(uuid.NewV7()),
		ParentTaskID: input.ParentTaskID,
		SubtaskID:    input.SubtaskID,
		AgentID:      input.AgentID,
		ActivityType: input.ActivityType,
		Summary:      input.Summary,
		Metadata:     input.Metadata,
		CreatedAt:    time.Now().UTC(),
	}
	return s.engStore.CreateActivity(ctx, a)
}

// ListByParentTask returns the most recent activity entries for a parent task.
func (s *AgentActivityService) ListByParentTask(ctx context.Context, parentTaskID uuid.UUID, limit int) ([]EngineeringActivity, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.engStore.ListActivity(ctx, parentTaskID, limit)
}
