package engineering

import (
	"context"
)

// KanbanQueryService provides filtered board queries.
type KanbanQueryService struct {
	engStore Store
}

// NewKanbanQueryService creates a new KanbanQueryService.
func NewKanbanQueryService(engStore Store) *KanbanQueryService {
	return &KanbanQueryService{engStore: engStore}
}

// QueryBoard returns subtasks matching the given filter for kanban rendering.
func (s *KanbanQueryService) QueryBoard(ctx context.Context, filter KanbanFilter) ([]EngineeringSubtask, error) {
	return s.engStore.QueryBoard(ctx, filter)
}
