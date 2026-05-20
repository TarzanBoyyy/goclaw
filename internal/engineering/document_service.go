package engineering

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	intdrive "github.com/nextlevelbuilder/goclaw/internal/integrations/drive"
	"github.com/nextlevelbuilder/goclaw/internal/store"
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
	if input.DocType == DocTypeDrive {
		fileID, parseErr := intdrive.ParseDriveURL(input.ContentMarkdown)
		if parseErr != nil {
			return nil, parseErr
		}
		meta, markdown, syncErr := intdrive.SyncDocument(ctx, intdrive.NewClient(nil), fileID)
		if meta == nil {
			meta = &intdrive.DriveFile{ID: fileID}
		}
		content := markdown
		if content == "" {
			content = input.ContentMarkdown
		}
		if existing == nil {
			existing = &EngineeringDocument{}
		}
		doc := &EngineeringDocument{
			ID:              existing.ID,
			ParentTaskID:     input.ParentTaskID,
			TenantID:         input.TenantID,
			TeamID:           input.TeamID,
			DocType:          input.DocType,
			Title:            input.Title,
			ContentMarkdown:  content,
			Version:          1,
			IsActive:         true,
			CreatedAt:        now,
			UpdatedAt:        now,
			UpdatedBy:        input.UpdatedBy,
		}
		if existing != nil && existing.ID != uuid.Nil {
			doc.ID = existing.ID
			doc.Version = existing.Version + 1
			doc.CreatedAt = existing.CreatedAt
		}
		if err := s.engStore.UpsertDocument(ctx, doc); err != nil {
			return nil, err
		}
		driveRow := &DriveDocRow{
			DocumentID:    doc.ID,
			DriveFileID:   fileID,
			DriveMime:     ptrString(meta.MimeType),
			DriveURL:      ptrString(meta.WebViewLink),
			EmbedURL:      ptrString(meta.EmbedLink),
			ThumbnailURL:  ptrString(meta.ThumbnailLink),
			DriveModified: meta.ModifiedTime,
			LastSyncedAt:  &now,
			Raw:           nil,
			CreatedAt:     now,
			UpdatedAt:     now,
		}
		if len(meta.Owners) > 0 {
			driveRow.OwnerEmail = ptrString(meta.Owners[0].EmailAddress)
		}
		if syncErr != nil {
			errMsg := syncErr.Error()
			driveRow.SyncError = &errMsg
		}
		if err := s.engStore.UpsertDriveDoc(ctx, driveRow); err != nil {
			return nil, err
		}
		doc.ContentMarkdown = content
		return doc, syncErr
	}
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

// RefreshDrive re-syncs a Drive-backed engineering document.
func (s *DocumentService) RefreshDrive(ctx context.Context, documentID uuid.UUID) (*EngineeringDocument, error) {
	doc, err := s.engStore.GetDocumentByID(ctx, documentID)
	if err != nil {
		return nil, err
	}
	if doc == nil || doc.DocType != DocTypeDrive {
		return nil, fmt.Errorf("document is not a drive doc")
	}
	driveRow, err := s.engStore.GetDriveDoc(ctx, documentID)
	if err != nil {
		return nil, err
	}
	if driveRow == nil {
		return nil, errors.New("missing drive binding")
	}
	userID := store.UserIDFromContext(ctx)
	tokenSource, err := intdrive.GetTokenSource(ctx, userID)
	if err != nil {
		return nil, err
	}
	client := intdrive.NewAuthedClient(tokenSource)
	meta, markdown, syncErr := intdrive.SyncDocument(ctx, client, driveRow.DriveFileID)
	now := time.Now().UTC()
	driveRow.UpdatedAt = now
	driveRow.LastSyncedAt = &now
	if syncErr != nil {
		errMsg := syncErr.Error()
		driveRow.SyncError = &errMsg
		driveRow.Raw = intdrive.NewSyncErrorPayload(syncErr)
		_ = s.engStore.UpsertDriveDoc(ctx, driveRow)
		return doc, syncErr
	}
	driveRow.SyncError = nil
	driveRow.Raw = nil
	if meta != nil {
		driveRow.DriveMime = ptrString(meta.MimeType)
		driveRow.DriveURL = ptrString(meta.WebViewLink)
		driveRow.EmbedURL = ptrString(meta.EmbedLink)
		driveRow.ThumbnailURL = ptrString(meta.ThumbnailLink)
		driveRow.DriveModified = meta.ModifiedTime
		if len(meta.Owners) > 0 {
			driveRow.OwnerEmail = ptrString(meta.Owners[0].EmailAddress)
		}
	}
	if syncErr == nil && markdown != "" {
		if err := s.engStore.UpdateDocument(ctx, doc.ID, map[string]any{"content_markdown": markdown, "updated_at": now}); err != nil {
			return nil, err
		}
		doc.ContentMarkdown = markdown
	}
	if err := s.engStore.UpsertDriveDoc(ctx, driveRow); err != nil {
		return nil, err
	}
	return doc, nil
}

func ptrString(s string) *string {
	if s == "" {
		return nil
	}
	v := s
	return &v
}
