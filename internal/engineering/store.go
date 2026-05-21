package engineering

import (
	"context"

	"github.com/google/uuid"
	st "github.com/nextlevelbuilder/goclaw/internal/store"
)

// Store is the persistence interface for the engineering workflow subsystem.
// Both PostgreSQL and SQLite adapters implement this interface.
type Store interface {
	// --- Subtasks ---

	CreateSubtask(ctx context.Context, s *EngineeringSubtask) error
	GetSubtask(ctx context.Context, id uuid.UUID) (*EngineeringSubtask, error)
	ListSubtasksByParentTask(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringSubtask, error)
	UpdateSubtask(ctx context.Context, id uuid.UUID, updates map[string]any) error
	DeleteSubtask(ctx context.Context, id uuid.UUID) error

	// IsEngineeringEnabled returns true when at least one engineering_subtask
	// row exists for the given parent task.
	IsEngineeringEnabled(ctx context.Context, parentTaskID uuid.UUID) (bool, error)

	// --- Status history ---

	AppendStatusHistory(ctx context.Context, h *EngineeringSubtaskStatusHistory) error
	ListStatusHistory(ctx context.Context, subtaskID uuid.UUID) ([]EngineeringSubtaskStatusHistory, error)

	// --- Documents ---

	UpsertDocument(ctx context.Context, d *EngineeringDocument) error
	UpdateDocument(ctx context.Context, id uuid.UUID, updates map[string]any) error
	GetDocument(ctx context.Context, parentTaskID uuid.UUID, docType string) (*EngineeringDocument, error)
	GetDocumentByID(ctx context.Context, id uuid.UUID) (*EngineeringDocument, error)
	ListDocuments(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringDocument, error)
	GetDriveDoc(ctx context.Context, documentID uuid.UUID) (*DriveDocRow, error)
	UpsertDriveDoc(ctx context.Context, d *DriveDocRow) error

	// --- Comments ---

	CreateComment(ctx context.Context, c *EngineeringComment) error
	ListComments(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringComment, error)
	ListCommentsBySubtask(ctx context.Context, subtaskID uuid.UUID) ([]EngineeringComment, error)

	// --- Repo links ---

	CreateRepoLink(ctx context.Context, r *EngineeringRepoLink) error
	GetRepoLink(ctx context.Context, id uuid.UUID) (*EngineeringRepoLink, error)
	ListRepoLinks(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringRepoLink, error)
	UpdateRepoLink(ctx context.Context, id uuid.UUID, updates map[string]any) error
	DeleteRepoLink(ctx context.Context, id uuid.UUID) error

	// --- GitHub enrichment ---
	GetGithubEnrichment(ctx context.Context, repoLinkID uuid.UUID) (*st.GithubEnrichmentRow, error)
	UpsertGithubEnrichment(ctx context.Context, e *st.GithubEnrichmentRow) error
	ListStaleEnrichments(ctx context.Context, limit int) ([]st.GithubEnrichmentRow, error)

	// ListStaleDriveDocs returns Drive doc bindings whose last_synced_at is older
	// than 5 minutes and whose parent task is active (in_progress or in_review).
	ListStaleDriveDocs(ctx context.Context, limit int) ([]DriveDocRow, error)

	// --- Activity ---

	CreateActivity(ctx context.Context, a *EngineeringActivity) error
	ListActivity(ctx context.Context, parentTaskID uuid.UUID, limit int) ([]EngineeringActivity, error)

	// --- Progress snapshots ---

	InsertProgressSnapshot(ctx context.Context, s *EngineeringProgressSnapshot) error
	LatestProgressSnapshot(ctx context.Context, parentTaskID uuid.UUID) (*EngineeringProgressSnapshot, error)

	// --- Kanban ---

	QueryBoard(ctx context.Context, filter KanbanFilter) ([]EngineeringSubtask, error)

	// --- Transaction ---

	// RunInTx executes fn inside a database transaction.
	// If fn returns nil the transaction is committed; otherwise it is rolled back.
	// The context passed to fn is derived from ctx and should be used for all
	// store operations inside fn so they share the same transaction.
	RunInTx(ctx context.Context, fn func(ctx context.Context) error) error
}
