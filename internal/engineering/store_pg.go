package engineering

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// PGStore is the PostgreSQL implementation of Store.
type PGStore struct {
	db *sql.DB
}

// NewPGStore creates a new PGStore.
func NewPGStore(db *sql.DB) *PGStore {
	return &PGStore{db: db}
}

// ============================================================
// Subtasks
// ============================================================

func (s *PGStore) CreateSubtask(ctx context.Context, sub *EngineeringSubtask) error {
	if sub.ID == uuid.Nil {
		sub.ID = uuid.Must(uuid.NewV7())
	}
	meta, err := json.Marshal(sub.Metadata)
	if err != nil {
		meta = []byte("{}")
	}
	_, err = s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_subtask
		  (id, parent_task_id, tenant_id, team_id, subtask_type, title, description,
		   status, owner_agent_id, sort_order, priority, blocked_reason, metadata,
		   started_at, completed_at, created_at, updated_at, created_by, updated_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)`,
		sub.ID, sub.ParentTaskID, sub.TenantID, sub.TeamID, sub.SubtaskType, sub.Title,
		sub.Description, sub.Status, sub.OwnerAgentID, sub.SortOrder, sub.Priority,
		sub.BlockedReason, meta, sub.StartedAt, sub.CompletedAt,
		sub.CreatedAt, sub.UpdatedAt, sub.CreatedBy, sub.UpdatedBy,
	)
	return err
}

func (s *PGStore) GetSubtask(ctx context.Context, id uuid.UUID) (*EngineeringSubtask, error) {
	row := s.txOrDB(ctx).QueryRowContext(ctx, `
		SELECT id, parent_task_id, tenant_id, team_id, subtask_type, title, description,
		       status, owner_agent_id, sort_order, priority, blocked_reason, metadata,
		       started_at, completed_at, created_at, updated_at, created_by, updated_by
		FROM engineering_subtask WHERE id = $1`, id)
	sub, err := scanSubtask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSubtaskNotFound
	}
	return sub, err
}

func (s *PGStore) ListSubtasksByParentTask(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringSubtask, error) {
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, parent_task_id, tenant_id, team_id, subtask_type, title, description,
		       status, owner_agent_id, sort_order, priority, blocked_reason, metadata,
		       started_at, completed_at, created_at, updated_at, created_by, updated_by
		FROM engineering_subtask WHERE parent_task_id = $1 ORDER BY sort_order, created_at`, parentTaskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSubtasks(rows)
}

func (s *PGStore) UpdateSubtask(ctx context.Context, id uuid.UUID, updates map[string]any) error {
	if len(updates) == 0 {
		return nil
	}
	setClauses := make([]string, 0, len(updates))
	args := make([]any, 0, len(updates)+1)
	i := 1
	for col, val := range updates {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", col, i))
		args = append(args, val)
		i++
	}
	args = append(args, id)
	query := fmt.Sprintf("UPDATE engineering_subtask SET %s WHERE id = $%d",
		strings.Join(setClauses, ", "), i)
	_, err := s.txOrDB(ctx).ExecContext(ctx, query, args...)
	return err
}

func (s *PGStore) DeleteSubtask(ctx context.Context, id uuid.UUID) error {
	_, err := s.txOrDB(ctx).ExecContext(ctx, "DELETE FROM engineering_subtask WHERE id = $1", id)
	return err
}

func (s *PGStore) IsEngineeringEnabled(ctx context.Context, parentTaskID uuid.UUID) (bool, error) {
	var exists bool
	err := s.txOrDB(ctx).QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM engineering_subtask WHERE parent_task_id = $1)",
		parentTaskID).Scan(&exists)
	return exists, err
}

// ============================================================
// Status history
// ============================================================

func (s *PGStore) AppendStatusHistory(ctx context.Context, h *EngineeringSubtaskStatusHistory) error {
	if h.ID == uuid.Nil {
		h.ID = uuid.Must(uuid.NewV7())
	}
	meta, _ := json.Marshal(h.Metadata)
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_subtask_status_history
		  (id, subtask_id, parent_task_id, from_status, to_status, reason,
		   changed_by, changed_by_type, changed_at, metadata)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		h.ID, h.SubtaskID, h.ParentTaskID, h.FromStatus, h.ToStatus, h.Reason,
		h.ChangedBy, h.ChangedByType, h.ChangedAt, meta,
	)
	return err
}

func (s *PGStore) ListStatusHistory(ctx context.Context, subtaskID uuid.UUID) ([]EngineeringSubtaskStatusHistory, error) {
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, subtask_id, parent_task_id, from_status, to_status, reason,
		       changed_by, changed_by_type, changed_at, metadata
		FROM engineering_subtask_status_history
		WHERE subtask_id = $1 ORDER BY changed_at`, subtaskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []EngineeringSubtaskStatusHistory
	for rows.Next() {
		var h EngineeringSubtaskStatusHistory
		var metaRaw []byte
		if err := rows.Scan(&h.ID, &h.SubtaskID, &h.ParentTaskID, &h.FromStatus, &h.ToStatus,
			&h.Reason, &h.ChangedBy, &h.ChangedByType, &h.ChangedAt, &metaRaw); err != nil {
			return nil, err
		}
		if len(metaRaw) > 0 {
			_ = json.Unmarshal(metaRaw, &h.Metadata)
		}
		result = append(result, h)
	}
	return result, rows.Err()
}

// ============================================================
// Documents
// ============================================================

func (s *PGStore) UpsertDocument(ctx context.Context, d *EngineeringDocument) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.Must(uuid.NewV7())
	}
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_task_document
		  (id, parent_task_id, tenant_id, team_id, doc_type, title, content_markdown,
		   version, is_active, created_at, updated_at, created_by, updated_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		ON CONFLICT (id) DO UPDATE SET
		  title = EXCLUDED.title,
		  content_markdown = EXCLUDED.content_markdown,
		  version = engineering_task_document.version + 1,
		  updated_at = EXCLUDED.updated_at,
		  updated_by = EXCLUDED.updated_by`,
		d.ID, d.ParentTaskID, d.TenantID, d.TeamID, d.DocType, d.Title, d.ContentMarkdown,
		d.Version, d.IsActive, d.CreatedAt, d.UpdatedAt, d.CreatedBy, d.UpdatedBy,
	)
	return err
}

func (s *PGStore) UpdateDocument(ctx context.Context, id uuid.UUID, updates map[string]any) error {
	if len(updates) == 0 {
		return nil
	}
	setClauses := make([]string, 0, len(updates))
	args := make([]any, 0, len(updates)+1)
	i := 1
	for col, val := range updates {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", col, i))
		args = append(args, val)
		i++
	}
	args = append(args, id)
	query := fmt.Sprintf("UPDATE engineering_task_document SET %s WHERE id = $%d",
		strings.Join(setClauses, ", "), i)
	_, err := s.txOrDB(ctx).ExecContext(ctx, query, args...)
	return err
}

func (s *PGStore) GetDocument(ctx context.Context, parentTaskID uuid.UUID, docType string) (*EngineeringDocument, error) {
	row := s.txOrDB(ctx).QueryRowContext(ctx, `
		SELECT id, parent_task_id, tenant_id, team_id, doc_type, title, content_markdown,
		       version, is_active, created_at, updated_at, created_by, updated_by
		FROM engineering_task_document
		WHERE parent_task_id = $1 AND doc_type = $2 AND is_active = TRUE
		LIMIT 1`, parentTaskID, docType)
	doc, err := scanDocument(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDocumentNotFound
	}
	return doc, err
}

func (s *PGStore) GetDocumentByID(ctx context.Context, id uuid.UUID) (*EngineeringDocument, error) {
	row := s.txOrDB(ctx).QueryRowContext(ctx, `
		SELECT id, parent_task_id, tenant_id, team_id, doc_type, title, content_markdown,
		       version, is_active, created_at, updated_at, created_by, updated_by
		FROM engineering_task_document WHERE id = $1`, id)
	doc, err := scanDocument(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDocumentNotFound
	}
	return doc, err
}

func (s *PGStore) ListDocuments(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringDocument, error) {
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, parent_task_id, tenant_id, team_id, doc_type, title, content_markdown,
		       version, is_active, created_at, updated_at, created_by, updated_by
		FROM engineering_task_document
		WHERE parent_task_id = $1 AND is_active = TRUE
		ORDER BY doc_type`, parentTaskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []EngineeringDocument
	for rows.Next() {
		doc, err := scanDocumentRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *doc)
	}
	return result, rows.Err()
}

// ============================================================
// Comments
// ============================================================

func (s *PGStore) CreateComment(ctx context.Context, c *EngineeringComment) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.Must(uuid.NewV7())
	}
	meta, _ := json.Marshal(c.Metadata)
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_task_comment
		  (id, parent_task_id, subtask_id, tenant_id, team_id, author_agent_id,
		   author_user_id, comment_type, body, metadata, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		c.ID, c.ParentTaskID, c.SubtaskID, c.TenantID, c.TeamID, c.AuthorAgentID,
		c.AuthorUserID, c.CommentType, c.Body, meta, c.CreatedAt, c.UpdatedAt,
	)
	return err
}

func (s *PGStore) ListComments(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringComment, error) {
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, parent_task_id, subtask_id, tenant_id, team_id, author_agent_id,
		       author_user_id, comment_type, body, metadata, created_at, updated_at
		FROM engineering_task_comment
		WHERE parent_task_id = $1 ORDER BY created_at`, parentTaskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComments(rows)
}

func (s *PGStore) ListCommentsBySubtask(ctx context.Context, subtaskID uuid.UUID) ([]EngineeringComment, error) {
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, parent_task_id, subtask_id, tenant_id, team_id, author_agent_id,
		       author_user_id, comment_type, body, metadata, created_at, updated_at
		FROM engineering_task_comment
		WHERE subtask_id = $1 ORDER BY created_at`, subtaskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComments(rows)
}

// ============================================================
// Repo links
// ============================================================

func (s *PGStore) CreateRepoLink(ctx context.Context, r *EngineeringRepoLink) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.Must(uuid.NewV7())
	}
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_repo_link
		  (id, parent_task_id, subtask_id, repo_url, repo_name, branch_name,
		   pull_request_url, pull_request_number, commit_sha, link_type, is_primary,
		   created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		r.ID, r.ParentTaskID, r.SubtaskID, r.RepoURL, r.RepoName, r.BranchName,
		r.PullRequestURL, r.PullRequestNumber, r.CommitSHA, r.LinkType, r.IsPrimary,
		r.CreatedAt, r.UpdatedAt,
	)
	return err
}

func (s *PGStore) GetRepoLink(ctx context.Context, id uuid.UUID) (*EngineeringRepoLink, error) {
	row := s.txOrDB(ctx).QueryRowContext(ctx, `
		SELECT id, parent_task_id, subtask_id, repo_url, repo_name, branch_name,
		       pull_request_url, pull_request_number, commit_sha, link_type, is_primary,
		       created_at, updated_at
		FROM engineering_repo_link WHERE id = $1`, id)
	r, err := scanRepoLink(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrRepoLinkNotFound
	}
	return r, err
}

func (s *PGStore) ListRepoLinks(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringRepoLink, error) {
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, parent_task_id, subtask_id, repo_url, repo_name, branch_name,
		       pull_request_url, pull_request_number, commit_sha, link_type, is_primary,
		       created_at, updated_at
		FROM engineering_repo_link WHERE parent_task_id = $1 ORDER BY created_at`, parentTaskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []EngineeringRepoLink
	for rows.Next() {
		r, err := scanRepoLinkRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *r)
	}
	return result, rows.Err()
}

func (s *PGStore) UpdateRepoLink(ctx context.Context, id uuid.UUID, updates map[string]any) error {
	if len(updates) == 0 {
		return nil
	}
	setClauses := make([]string, 0, len(updates))
	args := make([]any, 0, len(updates)+1)
	i := 1
	for col, val := range updates {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", col, i))
		args = append(args, val)
		i++
	}
	args = append(args, id)
	query := fmt.Sprintf("UPDATE engineering_repo_link SET %s WHERE id = $%d",
		strings.Join(setClauses, ", "), i)
	_, err := s.txOrDB(ctx).ExecContext(ctx, query, args...)
	return err
}

func (s *PGStore) DeleteRepoLink(ctx context.Context, id uuid.UUID) error {
	_, err := s.txOrDB(ctx).ExecContext(ctx, "DELETE FROM engineering_repo_link WHERE id = $1", id)
	return err
}

// ============================================================
// Activity
// ============================================================

func (s *PGStore) CreateActivity(ctx context.Context, a *EngineeringActivity) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.Must(uuid.NewV7())
	}
	meta, _ := json.Marshal(a.Metadata)
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_agent_activity
		  (id, parent_task_id, subtask_id, agent_id, activity_type, summary, metadata, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		a.ID, a.ParentTaskID, a.SubtaskID, a.AgentID, a.ActivityType, a.Summary, meta, a.CreatedAt,
	)
	return err
}

func (s *PGStore) ListActivity(ctx context.Context, parentTaskID uuid.UUID, limit int) ([]EngineeringActivity, error) {
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, parent_task_id, subtask_id, agent_id, activity_type, summary, metadata, created_at
		FROM engineering_agent_activity
		WHERE parent_task_id = $1 ORDER BY created_at DESC LIMIT $2`, parentTaskID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []EngineeringActivity
	for rows.Next() {
		var a EngineeringActivity
		var metaRaw []byte
		if err := rows.Scan(&a.ID, &a.ParentTaskID, &a.SubtaskID, &a.AgentID,
			&a.ActivityType, &a.Summary, &metaRaw, &a.CreatedAt); err != nil {
			return nil, err
		}
		if len(metaRaw) > 0 {
			_ = json.Unmarshal(metaRaw, &a.Metadata)
		}
		result = append(result, a)
	}
	return result, rows.Err()
}

// ============================================================
// Progress snapshots
// ============================================================

func (s *PGStore) InsertProgressSnapshot(ctx context.Context, snap *EngineeringProgressSnapshot) error {
	if snap.ID == uuid.Nil {
		snap.ID = uuid.Must(uuid.NewV7())
	}
	meta, _ := json.Marshal(snap.Metadata)
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_progress_snapshot
		  (id, parent_task_id, progress_percent, progress_step, open_subtasks,
		   completed_subtasks, blocked_subtasks, in_review_subtasks, captured_at, metadata)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		snap.ID, snap.ParentTaskID, snap.ProgressPercent, snap.ProgressStep,
		snap.OpenSubtasks, snap.CompletedSubtasks, snap.BlockedSubtasks,
		snap.InReviewSubtasks, snap.CapturedAt, meta,
	)
	return err
}

func (s *PGStore) LatestProgressSnapshot(ctx context.Context, parentTaskID uuid.UUID) (*EngineeringProgressSnapshot, error) {
	row := s.txOrDB(ctx).QueryRowContext(ctx, `
		SELECT id, parent_task_id, progress_percent, progress_step, open_subtasks,
		       completed_subtasks, blocked_subtasks, in_review_subtasks, captured_at, metadata
		FROM engineering_progress_snapshot
		WHERE parent_task_id = $1 ORDER BY captured_at DESC LIMIT 1`, parentTaskID)
	var snap EngineeringProgressSnapshot
	var metaRaw []byte
	err := row.Scan(&snap.ID, &snap.ParentTaskID, &snap.ProgressPercent, &snap.ProgressStep,
		&snap.OpenSubtasks, &snap.CompletedSubtasks, &snap.BlockedSubtasks,
		&snap.InReviewSubtasks, &snap.CapturedAt, &metaRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if len(metaRaw) > 0 {
		_ = json.Unmarshal(metaRaw, &snap.Metadata)
	}
	return &snap, nil
}

// ============================================================
// Kanban board query
// ============================================================

func (s *PGStore) QueryBoard(ctx context.Context, filter KanbanFilter) ([]EngineeringSubtask, error) {
	args := []any{}
	conditions := []string{}
	i := 1

	if filter.TenantID != nil {
		conditions = append(conditions, fmt.Sprintf("tenant_id = $%d", i))
		args = append(args, *filter.TenantID)
		i++
	}
	if filter.TeamID != nil {
		conditions = append(conditions, fmt.Sprintf("team_id = $%d", i))
		args = append(args, *filter.TeamID)
		i++
	}
	if len(filter.Status) > 0 {
		placeholders := make([]string, len(filter.Status))
		for j, st := range filter.Status {
			placeholders[j] = fmt.Sprintf("$%d", i)
			args = append(args, st)
			i++
		}
		conditions = append(conditions, fmt.Sprintf("status IN (%s)", strings.Join(placeholders, ",")))
	}
	if len(filter.SubtaskType) > 0 {
		placeholders := make([]string, len(filter.SubtaskType))
		for j, t := range filter.SubtaskType {
			placeholders[j] = fmt.Sprintf("$%d", i)
			args = append(args, t)
			i++
		}
		conditions = append(conditions, fmt.Sprintf("subtask_type IN (%s)", strings.Join(placeholders, ",")))
	}
	if filter.OwnerID != nil {
		conditions = append(conditions, fmt.Sprintf("owner_agent_id = $%d", i))
		args = append(args, *filter.OwnerID)
		i++
	}
	if filter.OnlyBlocked {
		conditions = append(conditions, "status = 'BLOCKED'")
	}
	if filter.SearchText != "" {
		conditions = append(conditions, fmt.Sprintf("(title ILIKE $%d OR description ILIKE $%d)", i, i))
		args = append(args, "%"+filter.SearchText+"%")
		i++
	}
	if filter.HasPR {
		conditions = append(conditions, fmt.Sprintf(`EXISTS (
			SELECT 1 FROM engineering_repo_link rl
			WHERE rl.subtask_id = engineering_subtask.id AND rl.link_type = 'pr'
		)`))
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	offset := max(filter.Offset, 0)

	args = append(args, limit, offset)
	query := fmt.Sprintf(`
		SELECT id, parent_task_id, tenant_id, team_id, subtask_type, title, description,
		       status, owner_agent_id, sort_order, priority, blocked_reason, metadata,
		       started_at, completed_at, created_at, updated_at, created_by, updated_by
		FROM engineering_subtask %s
		ORDER BY sort_order, updated_at DESC
		LIMIT $%d OFFSET $%d`, where, i, i+1)

	rows, err := s.txOrDB(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSubtasks(rows)
}

// ============================================================
// Scan helpers
// ============================================================

type subtaskScanner interface {
	Scan(dest ...any) error
}

func scanSubtask(row subtaskScanner) (*EngineeringSubtask, error) {
	var sub EngineeringSubtask
	var metaRaw []byte
	err := row.Scan(
		&sub.ID, &sub.ParentTaskID, &sub.TenantID, &sub.TeamID, &sub.SubtaskType,
		&sub.Title, &sub.Description, &sub.Status, &sub.OwnerAgentID, &sub.SortOrder,
		&sub.Priority, &sub.BlockedReason, &metaRaw, &sub.StartedAt, &sub.CompletedAt,
		&sub.CreatedAt, &sub.UpdatedAt, &sub.CreatedBy, &sub.UpdatedBy,
	)
	if err != nil {
		return nil, err
	}
	if len(metaRaw) > 0 {
		_ = json.Unmarshal(metaRaw, &sub.Metadata)
	}
	return &sub, nil
}

func scanSubtasks(rows *sql.Rows) ([]EngineeringSubtask, error) {
	var result []EngineeringSubtask
	for rows.Next() {
		sub, err := scanSubtask(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, *sub)
	}
	return result, rows.Err()
}

type docScanner interface {
	Scan(dest ...any) error
}

func scanDocument(row docScanner) (*EngineeringDocument, error) {
	var d EngineeringDocument
	err := row.Scan(
		&d.ID, &d.ParentTaskID, &d.TenantID, &d.TeamID, &d.DocType, &d.Title,
		&d.ContentMarkdown, &d.Version, &d.IsActive, &d.CreatedAt, &d.UpdatedAt,
		&d.CreatedBy, &d.UpdatedBy,
	)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func scanDocumentRow(rows *sql.Rows) (*EngineeringDocument, error) {
	var d EngineeringDocument
	err := rows.Scan(
		&d.ID, &d.ParentTaskID, &d.TenantID, &d.TeamID, &d.DocType, &d.Title,
		&d.ContentMarkdown, &d.Version, &d.IsActive, &d.CreatedAt, &d.UpdatedAt,
		&d.CreatedBy, &d.UpdatedBy,
	)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

type repoLinkScanner interface {
	Scan(dest ...any) error
}

func scanRepoLink(row repoLinkScanner) (*EngineeringRepoLink, error) {
	var r EngineeringRepoLink
	err := row.Scan(
		&r.ID, &r.ParentTaskID, &r.SubtaskID, &r.RepoURL, &r.RepoName, &r.BranchName,
		&r.PullRequestURL, &r.PullRequestNumber, &r.CommitSHA, &r.LinkType, &r.IsPrimary,
		&r.CreatedAt, &r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func scanRepoLinkRow(rows *sql.Rows) (*EngineeringRepoLink, error) {
	var r EngineeringRepoLink
	err := rows.Scan(
		&r.ID, &r.ParentTaskID, &r.SubtaskID, &r.RepoURL, &r.RepoName, &r.BranchName,
		&r.PullRequestURL, &r.PullRequestNumber, &r.CommitSHA, &r.LinkType, &r.IsPrimary,
		&r.CreatedAt, &r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func scanComments(rows *sql.Rows) ([]EngineeringComment, error) {
	var result []EngineeringComment
	for rows.Next() {
		var c EngineeringComment
		var metaRaw []byte
		if err := rows.Scan(
			&c.ID, &c.ParentTaskID, &c.SubtaskID, &c.TenantID, &c.TeamID,
			&c.AuthorAgentID, &c.AuthorUserID, &c.CommentType, &c.Body, &metaRaw,
			&c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, err
		}
		if len(metaRaw) > 0 {
			_ = json.Unmarshal(metaRaw, &c.Metadata)
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

// ============================================================
// Transaction support
// ============================================================

type txKey struct{}

// RunInTx executes fn inside a PostgreSQL transaction.
func (s *PGStore) RunInTx(ctx context.Context, fn func(ctx context.Context) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	txCtx := context.WithValue(ctx, txKey{}, tx)
	if err := fn(txCtx); err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}

// txOrDB returns the *sql.Tx from ctx if present (inside RunInTx), otherwise s.db.
func (s *PGStore) txOrDB(ctx context.Context) DBExecutor {
	if tx, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		return tx
	}
	return s.db
}

// DBExecutor is the common interface between *sql.DB and *sql.Tx.
type DBExecutor interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}
