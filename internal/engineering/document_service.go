package engineering

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// DocumentService manages engineering markdown documents.
type DocumentService struct {
	engStore Store
}

// NewDocumentService creates a new DocumentService.
func NewDocumentService(engStore Store) *DocumentService {
	return &DocumentService{engStore: engStore}
}

// Upsert creates or updates the active document for (parentTaskID, docType).
// Version increments on every update. Only one is_active=true row per pair.
func (s *DocumentService) Upsert(ctx context.Context, input UpsertDocumentInput) (*EngineeringDocument, error) {
	if input.DocType == "" {
		return nil, ErrInvalidTransition
	}
	if input.Title == "" {
		return nil, ErrInvalidTransition
	}
	// Permission check for agent callers.
	if input.AgentType != "" {
		if err := CheckDocTypePermission(input.AgentType, input.DocType); err != nil {
			return nil, err
		}
	}

	existing, err := s.engStore.GetDocument(ctx, input.ParentTaskID, input.DocType)
	if err != nil && err != ErrDocumentNotFound {
		return nil, err
	}

	now := time.Now().UTC()
	if existing != nil {
		// Update existing document.
		updates := map[string]any{
			"title":            input.Title,
			"content_markdown": input.ContentMarkdown,
			"version":          existing.Version + 1,
			"updated_at":       now,
		}
		if input.UpdatedBy != nil {
			updates["updated_by"] = *input.UpdatedBy
		}
		if err := s.engStore.UpdateDocument(ctx, existing.ID, updates); err != nil {
			return nil, err
		}
		existing.Title = input.Title
		existing.ContentMarkdown = input.ContentMarkdown
		existing.Version++
		existing.UpdatedAt = now
		return existing, nil
	}

	// Create new document.
	doc := &EngineeringDocument{
		ID:              uuid.Must(uuid.NewV7()),
		ParentTaskID:    input.ParentTaskID,
		TenantID:        input.TenantID,
		TeamID:          input.TeamID,
		DocType:         input.DocType,
		Title:           input.Title,
		ContentMarkdown: input.ContentMarkdown,
		Version:         1,
		IsActive:        true,
		CreatedAt:       now,
		UpdatedAt:       now,
		UpdatedBy:       input.UpdatedBy,
	}
	if err := s.engStore.UpsertDocument(ctx, doc); err != nil {
		return nil, err
	}
	return doc, nil
}

// Get returns the active document for (parentTaskID, docType).
func (s *DocumentService) Get(ctx context.Context, parentTaskID uuid.UUID, docType string) (*EngineeringDocument, error) {
	return s.engStore.GetDocument(ctx, parentTaskID, docType)
}

// List returns all active documents for a parent task.
func (s *DocumentService) List(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringDocument, error) {
	return s.engStore.ListDocuments(ctx, parentTaskID)
}
