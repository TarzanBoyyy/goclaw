package engineering

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// CommentService manages engineering-specific comments.
type CommentService struct {
	engStore Store
}

// NewCommentService creates a new CommentService.
func NewCommentService(engStore Store) *CommentService {
	return &CommentService{engStore: engStore}
}

// Add adds an engineering comment to a parent task (optionally scoped to a subtask).
func (s *CommentService) Add(ctx context.Context, input AddCommentInput) (*EngineeringComment, error) {
	if input.Body == "" {
		return nil, ErrInvalidTransition
	}
	commentType := input.CommentType
	if commentType == "" {
		commentType = CommentTypeGeneral
	}
	now := time.Now().UTC()
	c := &EngineeringComment{
		ID:            uuid.Must(uuid.NewV7()),
		ParentTaskID:  input.ParentTaskID,
		SubtaskID:     input.SubtaskID,
		TenantID:      input.TenantID,
		TeamID:        input.TeamID,
		AuthorAgentID: input.AuthorAgentID,
		AuthorUserID:  input.AuthorUserID,
		CommentType:   commentType,
		Body:          input.Body,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.engStore.CreateComment(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

// List returns all engineering comments for a parent task.
func (s *CommentService) List(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringComment, error) {
	return s.engStore.ListComments(ctx, parentTaskID)
}

// ListBySubtask returns engineering comments scoped to a specific subtask.
func (s *CommentService) ListBySubtask(ctx context.Context, subtaskID uuid.UUID) ([]EngineeringComment, error) {
	return s.engStore.ListCommentsBySubtask(ctx, subtaskID)
}
