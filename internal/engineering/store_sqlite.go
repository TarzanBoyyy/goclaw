//go:build sqlite || sqliteonly

package engineering

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	st "github.com/nextlevelbuilder/goclaw/internal/store"
)

// SQLiteStore is the SQLite implementation of Store.
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore creates a new SQLiteStore.
func NewSQLiteStore(db *sql.DB) *SQLiteStore {
	return &SQLiteStore{db: db}
}

// ============================================================
// Subtasks
// ============================================================

func (s *SQLiteStore) CreateSubtask(ctx context.Context, sub *EngineeringSubtask) error {
	if sub.ID == uuid.Nil {
		sub.ID = uuid.Must(uuid.NewV7())
	}
	meta, _ := json.Marshal(sub.Metadata)
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_subtask
		  (id, parent_task_id, tenant_id, team_id, subtask_type, title, description,
		   status, owner_agent_id, sort_order, priority, blocked_reason, metadata,
		   started_at, completed_at, created_at, updated_at, created_by, updated_by)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		sub.ID.String(), sub.ParentTaskID.String(), sub.TenantID.String(), sub.TeamID.String(),
		sub.SubtaskType, sub.Title, sub.Description, sub.Status, nullUUID(sub.OwnerAgentID),
		sub.SortOrder, sub.Priority, sub.BlockedReason, string(meta),
		nullTime(sub.StartedAt), nullTime(sub.CompletedAt),
		sub.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
		sub.UpdatedAt.Format("2006-01-02T15:04:05.000Z"),
		nullUUID(sub.CreatedBy), nullUUID(sub.UpdatedBy),
	)
	return err
}

func (s *SQLiteStore) GetSubtask(ctx context.Context, id uuid.UUID) (*EngineeringSubtask, error) {
	row := s.txOrDB(ctx).QueryRowContext(ctx, `
		SELECT id, parent_task_id, tenant_id, team_id, subtask_type, title, description,
		       status, owner_agent_id, sort_order, priority, blocked_reason, metadata,
		       started_at, completed_at, created_at, updated_at, created_by, updated_by
		FROM engineering_subtask WHERE id = ?`, id.String())
	sub, err := scanSubtask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSubtaskNotFound
	}
	return sub, err
}

func (s *SQLiteStore) ListSubtasksByParentTask(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringSubtask, error) {
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, parent_task_id, tenant_id, team_id, subtask_type, title, description,
		       status, owner_agent_id, sort_order, priority, blocked_reason, metadata,
		       started_at, completed_at, created_at, updated_at, created_by, updated_by
		FROM engineering_subtask WHERE parent_task_id = ? ORDER BY sort_order, created_at`,
		parentTaskID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSubtasks(rows)
}

func (s *SQLiteStore) UpdateSubtask(ctx context.Context, id uuid.UUID, updates map[string]any) error {
	if len(updates) == 0 {
		return nil
	}
	query, args := buildSQLiteUpdate("engineering_subtask", id.String(), updates)
	_, err := s.txOrDB(ctx).ExecContext(ctx, query, args...)
	return err
}

func (s *SQLiteStore) DeleteSubtask(ctx context.Context, id uuid.UUID) error {
	_, err := s.txOrDB(ctx).ExecContext(ctx, "DELETE FROM engineering_subtask WHERE id = ?", id.String())
	return err
}

func (s *SQLiteStore) IsEngineeringEnabled(ctx context.Context, parentTaskID uuid.UUID) (bool, error) {
	var count int
	err := s.txOrDB(ctx).QueryRowContext(ctx,
		"SELECT COUNT(*) FROM engineering_subtask WHERE parent_task_id = ?",
		parentTaskID.String()).Scan(&count)
	return count > 0, err
}

// ============================================================
// Status history
// ============================================================

func (s *SQLiteStore) AppendStatusHistory(ctx context.Context, h *EngineeringSubtaskStatusHistory) error {
	if h.ID == uuid.Nil {
		h.ID = uuid.Must(uuid.NewV7())
	}
	meta, _ := json.Marshal(h.Metadata)
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_subtask_status_history
		  (id, subtask_id, parent_task_id, from_status, to_status, reason,
		   changed_by, changed_by_type, changed_at, metadata)
		VALUES (?,?,?,?,?,?,?,?,?,?)`,
		h.ID.String(), h.SubtaskID.String(), h.ParentTaskID.String(),
		h.FromStatus, h.ToStatus, h.Reason, nullUUID(h.ChangedBy),
		h.ChangedByType, h.ChangedAt.Format("2006-01-02T15:04:05.000Z"), string(meta),
	)
	return err
}

func (s *SQLiteStore) ListStatusHistory(ctx context.Context, subtaskID uuid.UUID) ([]EngineeringSubtaskStatusHistory, error) {
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, subtask_id, parent_task_id, from_status, to_status, reason,
		       changed_by, changed_by_type, changed_at, metadata
		FROM engineering_subtask_status_history
		WHERE subtask_id = ? ORDER BY changed_at`, subtaskID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []EngineeringSubtaskStatusHistory
	for rows.Next() {
		var h EngineeringSubtaskStatusHistory
		var metaRaw string
		var changedAt string
		if err := rows.Scan(&h.ID, &h.SubtaskID, &h.ParentTaskID, &h.FromStatus, &h.ToStatus,
			&h.Reason, &h.ChangedBy, &h.ChangedByType, &changedAt, &metaRaw); err != nil {
			return nil, err
		}
		if metaRaw != "" {
			_ = json.Unmarshal([]byte(metaRaw), &h.Metadata)
		}
		result = append(result, h)
	}
	return result, rows.Err()
}

// ============================================================
// Documents
// ============================================================

func (s *SQLiteStore) UpsertDocument(ctx context.Context, d *EngineeringDocument) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.Must(uuid.NewV7())
	}
	isActive := 0
	if d.IsActive {
		isActive = 1
	}
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT OR REPLACE INTO engineering_task_document
		  (id, parent_task_id, tenant_id, team_id, doc_type, title, content_markdown,
		   version, is_active, created_at, updated_at, created_by, updated_by)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		d.ID.String(), d.ParentTaskID.String(), d.TenantID.String(), d.TeamID.String(),
		d.DocType, d.Title, d.ContentMarkdown, d.Version, isActive,
		d.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
		d.UpdatedAt.Format("2006-01-02T15:04:05.000Z"),
		nullUUID(d.CreatedBy), nullUUID(d.UpdatedBy),
	)
	return err
}

func (s *SQLiteStore) UpdateDocument(ctx context.Context, id uuid.UUID, updates map[string]any) error {
	if len(updates) == 0 {
		return nil
	}
	query, args := buildSQLiteUpdate("engineering_task_document", id.String(), updates)
	_, err := s.txOrDB(ctx).ExecContext(ctx, query, args...)
	return err
}

func (s *SQLiteStore) GetDocument(ctx context.Context, parentTaskID uuid.UUID, docType string) (*EngineeringDocument, error) {
	row := s.txOrDB(ctx).QueryRowContext(ctx, `
		SELECT id, parent_task_id, tenant_id, team_id, doc_type, title, content_markdown,
		       version, is_active, created_at, updated_at, created_by, updated_by
		FROM engineering_task_document
		WHERE parent_task_id = ? AND doc_type = ? AND is_active = 1 LIMIT 1`,
		parentTaskID.String(), docType)
	doc, err := scanDocument(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDocumentNotFound
	}
	return doc, err
}

func (s *SQLiteStore) GetDocumentByID(ctx context.Context, id uuid.UUID) (*EngineeringDocument, error) {
	row := s.txOrDB(ctx).QueryRowContext(ctx, `
		SELECT id, parent_task_id, tenant_id, team_id, doc_type, title, content_markdown,
		       version, is_active, created_at, updated_at, created_by, updated_by
		FROM engineering_task_document WHERE id = ?`, id.String())
	doc, err := scanDocument(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDocumentNotFound
	}
	return doc, err
}

func (s *SQLiteStore) ListDocuments(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringDocument, error) {
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, parent_task_id, tenant_id, team_id, doc_type, title, content_markdown,
		       version, is_active, created_at, updated_at, created_by, updated_by
		FROM engineering_task_document
		WHERE parent_task_id = ? AND is_active = 1 ORDER BY doc_type`,
		parentTaskID.String())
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

func (s *SQLiteStore) GetDriveDoc(ctx context.Context, documentID uuid.UUID) (*DriveDocRow, error) {
	row := s.txOrDB(ctx).QueryRowContext(ctx, `
		SELECT id, document_id, drive_file_id, drive_mime, drive_url, embed_url,
		       thumbnail_url, owner_email, drive_modified, last_synced_at, sync_error,
		       raw, created_at, updated_at
		FROM engineering_drive_doc WHERE document_id = ?`, documentID.String())
	var d DriveDocRow
	if err := row.Scan(
		&d.ID, &d.DocumentID, &d.DriveFileID, &d.DriveMime, &d.DriveURL, &d.EmbedURL,
		&d.ThumbnailURL, &d.OwnerEmail, &d.DriveModified, &d.LastSyncedAt, &d.SyncError,
		&d.Raw, &d.CreatedAt, &d.UpdatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &d, nil
}

func (s *SQLiteStore) UpsertDriveDoc(ctx context.Context, d *DriveDocRow) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.Must(uuid.NewV7())
	}
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_drive_doc
		  (id, document_id, drive_file_id, drive_mime, drive_url, embed_url, thumbnail_url,
		   owner_email, drive_modified, last_synced_at, sync_error, raw, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(document_id) DO UPDATE SET
		  drive_file_id = excluded.drive_file_id,
		  drive_mime = excluded.drive_mime,
		  drive_url = excluded.drive_url,
		  embed_url = excluded.embed_url,
		  thumbnail_url = excluded.thumbnail_url,
		  owner_email = excluded.owner_email,
		  drive_modified = excluded.drive_modified,
		  last_synced_at = excluded.last_synced_at,
		  sync_error = excluded.sync_error,
		  raw = excluded.raw,
		  updated_at = excluded.updated_at`,
		d.ID.String(), d.DocumentID.String(), d.DriveFileID, d.DriveMime, d.DriveURL, d.EmbedURL,
		d.ThumbnailURL, d.OwnerEmail, nullTime(d.DriveModified), nullTime(d.LastSyncedAt),
		d.SyncError, string(d.Raw), d.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
		d.UpdatedAt.Format("2006-01-02T15:04:05.000Z"),
	)
	return err
}

func (s *SQLiteStore) ListStaleDriveDocs(ctx context.Context, limit int) ([]DriveDocRow, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT d.id, d.document_id, d.drive_file_id, d.drive_mime, d.drive_url, d.embed_url,
		       d.thumbnail_url, d.owner_email, d.drive_modified, d.last_synced_at,
		       d.sync_error, d.raw, d.created_at, d.updated_at
		FROM engineering_drive_doc d
		JOIN engineering_task_document doc ON doc.id = d.document_id
		JOIN team_tasks t ON t.id = doc.parent_task_id
		WHERE (d.last_synced_at IS NULL OR d.last_synced_at < datetime('now', '-5 minutes'))
		  AND t.status IN ('in_progress', 'in_review')
		ORDER BY COALESCE(d.last_synced_at, d.created_at) ASC
		LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DriveDocRow
	for rows.Next() {
		var d DriveDocRow
		if err := rows.Scan(
			&d.ID, &d.DocumentID, &d.DriveFileID, &d.DriveMime, &d.DriveURL, &d.EmbedURL,
			&d.ThumbnailURL, &d.OwnerEmail, &d.DriveModified, &d.LastSyncedAt,
			&d.SyncError, &d.Raw, &d.CreatedAt, &d.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// ============================================================
// Comments
// ============================================================

func (s *SQLiteStore) CreateComment(ctx context.Context, c *EngineeringComment) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.Must(uuid.NewV7())
	}
	meta, _ := json.Marshal(c.Metadata)
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_task_comment
		  (id, parent_task_id, subtask_id, tenant_id, team_id, author_agent_id,
		   author_user_id, comment_type, body, metadata, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		c.ID.String(), c.ParentTaskID.String(), nullUUID(c.SubtaskID),
		c.TenantID.String(), c.TeamID.String(), nullUUID(c.AuthorAgentID),
		c.AuthorUserID, c.CommentType, c.Body, string(meta),
		c.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
		c.UpdatedAt.Format("2006-01-02T15:04:05.000Z"),
	)
	return err
}

func (s *SQLiteStore) ListComments(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringComment, error) {
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, parent_task_id, subtask_id, tenant_id, team_id, author_agent_id,
		       author_user_id, comment_type, body, metadata, created_at, updated_at
		FROM engineering_task_comment WHERE parent_task_id = ? ORDER BY created_at`,
		parentTaskID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComments(rows)
}

func (s *SQLiteStore) ListCommentsBySubtask(ctx context.Context, subtaskID uuid.UUID) ([]EngineeringComment, error) {
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, parent_task_id, subtask_id, tenant_id, team_id, author_agent_id,
		       author_user_id, comment_type, body, metadata, created_at, updated_at
		FROM engineering_task_comment WHERE subtask_id = ? ORDER BY created_at`,
		subtaskID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanComments(rows)
}

// ============================================================
// Repo links
// ============================================================

func (s *SQLiteStore) CreateRepoLink(ctx context.Context, r *EngineeringRepoLink) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.Must(uuid.NewV7())
	}
	isPrimary := 0
	if r.IsPrimary {
		isPrimary = 1
	}
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_repo_link
		  (id, parent_task_id, subtask_id, repo_url, repo_name, branch_name,
		   pull_request_url, pull_request_number, commit_sha, link_type, is_primary,
		   created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.ID.String(), r.ParentTaskID.String(), nullUUID(r.SubtaskID),
		r.RepoURL, r.RepoName, r.BranchName, r.PullRequestURL, r.PullRequestNumber,
		r.CommitSHA, r.LinkType, isPrimary,
		r.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
		r.UpdatedAt.Format("2006-01-02T15:04:05.000Z"),
	)
	return err
}

func (s *SQLiteStore) GetRepoLink(ctx context.Context, id uuid.UUID) (*EngineeringRepoLink, error) {
	row := s.txOrDB(ctx).QueryRowContext(ctx, `
		SELECT id, parent_task_id, subtask_id, repo_url, repo_name, branch_name,
		       pull_request_url, pull_request_number, commit_sha, link_type, is_primary,
		       created_at, updated_at
		FROM engineering_repo_link WHERE id = ?`, id.String())
	r, err := scanRepoLink(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrRepoLinkNotFound
	}
	return r, err
}

func (s *SQLiteStore) ListRepoLinks(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringRepoLink, error) {
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, parent_task_id, subtask_id, repo_url, repo_name, branch_name,
		       pull_request_url, pull_request_number, commit_sha, link_type, is_primary,
		       created_at, updated_at
		FROM engineering_repo_link WHERE parent_task_id = ? ORDER BY created_at`,
		parentTaskID.String())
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

func (s *SQLiteStore) UpdateRepoLink(ctx context.Context, id uuid.UUID, updates map[string]any) error {
	if len(updates) == 0 {
		return nil
	}
	query, args := buildSQLiteUpdate("engineering_repo_link", id.String(), updates)
	_, err := s.txOrDB(ctx).ExecContext(ctx, query, args...)
	return err
}

func (s *SQLiteStore) DeleteRepoLink(ctx context.Context, id uuid.UUID) error {
	_, err := s.txOrDB(ctx).ExecContext(ctx, "DELETE FROM engineering_repo_link WHERE id = ?", id.String())
	return err
}

func (s *SQLiteStore) GetGithubEnrichment(ctx context.Context, repoLinkID uuid.UUID) (*st.GithubEnrichmentRow, error) {
	row := s.txOrDB(ctx).QueryRowContext(ctx, `
		SELECT id, repo_link_id, tenant_id, parent_task_id, link_type, pull_request_url,
		       pr_state, pr_title, pr_author, commits_ahead, commits_behind, additions,
		       deletions, changed_files, review_state, ci_state, ci_url, merged_at,
		       closed_at, enriched_at, enrich_error, raw, consecutive_failures, created_at, updated_at
		FROM engineering_github_enrichment WHERE repo_link_id = ?`, repoLinkID.String())
	return scanGithubEnrichmentRow(row)
}

func (s *SQLiteStore) UpsertGithubEnrichment(ctx context.Context, e *st.GithubEnrichmentRow) error {
	if e.ID == uuid.Nil { e.ID = uuid.Must(uuid.NewV7()) }
	now := time.Now().UTC()
	if e.CreatedAt == nil { e.CreatedAt = &now }
	e.UpdatedAt = &now
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_github_enrichment
		  (id, repo_link_id, tenant_id, parent_task_id, link_type, pull_request_url,
		   pr_state, pr_title, pr_author, commits_ahead, commits_behind, additions,
		   deletions, changed_files, review_state, ci_state, ci_url, merged_at,
		   closed_at, enriched_at, enrich_error, raw, consecutive_failures, created_at, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(repo_link_id) DO UPDATE SET
		  tenant_id=excluded.tenant_id, parent_task_id=excluded.parent_task_id,
		  link_type=excluded.link_type, pull_request_url=excluded.pull_request_url,
		  pr_state=excluded.pr_state, pr_title=excluded.pr_title, pr_author=excluded.pr_author,
		  commits_ahead=excluded.commits_ahead, commits_behind=excluded.commits_behind,
		  additions=excluded.additions, deletions=excluded.deletions, changed_files=excluded.changed_files,
		  review_state=excluded.review_state, ci_state=excluded.ci_state, ci_url=excluded.ci_url,
		  merged_at=excluded.merged_at, closed_at=excluded.closed_at, enriched_at=excluded.enriched_at,
		  enrich_error=excluded.enrich_error, raw=excluded.raw,
		  consecutive_failures=excluded.consecutive_failures, updated_at=excluded.updated_at`,
		e.ID.String(), e.RepoLinkID.String(), e.TenantID.String(), e.ParentTaskID.String(), e.LinkType,
		e.PullRequestURL, e.PRState, e.PRTitle, e.PRAuthor, e.CommitsAhead, e.CommitsBehind,
		e.Additions, e.Deletions, e.ChangedFiles, e.ReviewState, e.CIState, e.CIURL, nullTime(e.MergedAt),
		nullTime(e.ClosedAt), nullTime(e.EnrichedAt), e.EnrichError, string(e.Raw), e.ConsecutiveFailures,
		e.CreatedAt.Format("2006-01-02T15:04:05.000Z"), e.UpdatedAt.Format("2006-01-02T15:04:05.000Z"),
	)
	return err
}

func (s *SQLiteStore) ListStaleEnrichments(ctx context.Context, limit int) ([]st.GithubEnrichmentRow, error) {
	if limit <= 0 || limit > 100 { limit = 100 }
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, repo_link_id, tenant_id, parent_task_id, link_type, pull_request_url,
		       pr_state, pr_title, pr_author, commits_ahead, commits_behind, additions,
		       deletions, changed_files, review_state, ci_state, ci_url, merged_at,
		       closed_at, enriched_at, enrich_error, raw, consecutive_failures, created_at, updated_at
		FROM engineering_github_enrichment
		WHERE enriched_at IS NULL OR enriched_at < datetime('now', '-12 hours')
		ORDER BY COALESCE(enriched_at, created_at) ASC
		LIMIT ?`, limit)
	if err != nil { return nil, err }
	defer rows.Close()
	var out []st.GithubEnrichmentRow
	for rows.Next() {
		row, err := scanGithubEnrichmentRow(rows)
		if err != nil { return nil, err }
		out = append(out, *row)
	}
	return out, rows.Err()
}

// ============================================================
// Activity
// ============================================================

func (s *SQLiteStore) CreateActivity(ctx context.Context, a *EngineeringActivity) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.Must(uuid.NewV7())
	}
	meta, _ := json.Marshal(a.Metadata)
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_agent_activity
		  (id, parent_task_id, subtask_id, agent_id, activity_type, summary, metadata, created_at)
		VALUES (?,?,?,?,?,?,?,?)`,
		a.ID.String(), a.ParentTaskID.String(), nullUUID(a.SubtaskID), nullUUID(a.AgentID),
		a.ActivityType, a.Summary, string(meta),
		a.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
	)
	return err
}

func (s *SQLiteStore) ListActivity(ctx context.Context, parentTaskID uuid.UUID, limit int) ([]EngineeringActivity, error) {
	rows, err := s.txOrDB(ctx).QueryContext(ctx, `
		SELECT id, parent_task_id, subtask_id, agent_id, activity_type, summary, metadata, created_at
		FROM engineering_agent_activity
		WHERE parent_task_id = ? ORDER BY created_at DESC LIMIT ?`,
		parentTaskID.String(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []EngineeringActivity
	for rows.Next() {
		var a EngineeringActivity
		var metaRaw string
		if err := rows.Scan(&a.ID, &a.ParentTaskID, &a.SubtaskID, &a.AgentID,
			&a.ActivityType, &a.Summary, &metaRaw, &a.CreatedAt); err != nil {
			return nil, err
		}
		if metaRaw != "" {
			_ = json.Unmarshal([]byte(metaRaw), &a.Metadata)
		}
		result = append(result, a)
	}
	return result, rows.Err()
}

// ============================================================
// Progress snapshots
// ============================================================

func (s *SQLiteStore) InsertProgressSnapshot(ctx context.Context, snap *EngineeringProgressSnapshot) error {
	if snap.ID == uuid.Nil {
		snap.ID = uuid.Must(uuid.NewV7())
	}
	meta, _ := json.Marshal(snap.Metadata)
	_, err := s.txOrDB(ctx).ExecContext(ctx, `
		INSERT INTO engineering_progress_snapshot
		  (id, parent_task_id, progress_percent, progress_step, open_subtasks,
		   completed_subtasks, blocked_subtasks, in_review_subtasks, captured_at, metadata)
		VALUES (?,?,?,?,?,?,?,?,?,?)`,
		snap.ID.String(), snap.ParentTaskID.String(), snap.ProgressPercent, snap.ProgressStep,
		snap.OpenSubtasks, snap.CompletedSubtasks, snap.BlockedSubtasks,
		snap.InReviewSubtasks, snap.CapturedAt.Format("2006-01-02T15:04:05.000Z"), string(meta),
	)
	return err
}

func (s *SQLiteStore) LatestProgressSnapshot(ctx context.Context, parentTaskID uuid.UUID) (*EngineeringProgressSnapshot, error) {
	row := s.txOrDB(ctx).QueryRowContext(ctx, `
		SELECT id, parent_task_id, progress_percent, progress_step, open_subtasks,
		       completed_subtasks, blocked_subtasks, in_review_subtasks, captured_at, metadata
		FROM engineering_progress_snapshot
		WHERE parent_task_id = ? ORDER BY captured_at DESC LIMIT 1`,
		parentTaskID.String())
	var snap EngineeringProgressSnapshot
	var metaRaw string
	err := row.Scan(&snap.ID, &snap.ParentTaskID, &snap.ProgressPercent, &snap.ProgressStep,
		&snap.OpenSubtasks, &snap.CompletedSubtasks, &snap.BlockedSubtasks,
		&snap.InReviewSubtasks, &snap.CapturedAt, &metaRaw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if metaRaw != "" {
		_ = json.Unmarshal([]byte(metaRaw), &snap.Metadata)
	}
	return &snap, nil
}

// ============================================================
// Kanban board query
// ============================================================

func (s *SQLiteStore) QueryBoard(ctx context.Context, filter KanbanFilter) ([]EngineeringSubtask, error) {
	conditions := []string{}
	args := []any{}

	if filter.TenantID != nil {
		conditions = append(conditions, "tenant_id = ?")
		args = append(args, filter.TenantID.String())
	}
	if filter.TeamID != nil {
		conditions = append(conditions, "team_id = ?")
		args = append(args, filter.TeamID.String())
	}
	if len(filter.Status) > 0 {
		placeholders := strings.Repeat("?,", len(filter.Status))
		placeholders = placeholders[:len(placeholders)-1]
		conditions = append(conditions, fmt.Sprintf("status IN (%s)", placeholders))
		for _, st := range filter.Status {
			args = append(args, st)
		}
	}
	if len(filter.SubtaskType) > 0 {
		placeholders := strings.Repeat("?,", len(filter.SubtaskType))
		placeholders = placeholders[:len(placeholders)-1]
		conditions = append(conditions, fmt.Sprintf("subtask_type IN (%s)", placeholders))
		for _, t := range filter.SubtaskType {
			args = append(args, t)
		}
	}
	if filter.OwnerID != nil {
		conditions = append(conditions, "owner_agent_id = ?")
		args = append(args, filter.OwnerID.String())
	}
	if filter.OnlyBlocked {
		conditions = append(conditions, "status = 'BLOCKED'")
	}
	if filter.SearchText != "" {
		conditions = append(conditions, "(title LIKE ? OR description LIKE ?)")
		args = append(args, "%"+filter.SearchText+"%", "%"+filter.SearchText+"%")
	}
	if filter.HasPR {
		conditions = append(conditions, `EXISTS (
			SELECT 1 FROM engineering_repo_link rl
			WHERE rl.subtask_id = engineering_subtask.id AND rl.link_type = 'pr'
		)`)
	}

	where := ""
	if len(conditions) > 0 {
		where = "WHERE " + strings.Join(conditions, " AND ")
	}

	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}
	args = append(args, limit, offset)

	query := fmt.Sprintf(`
		SELECT id, parent_task_id, tenant_id, team_id, subtask_type, title, description,
		       status, owner_agent_id, sort_order, priority, blocked_reason, metadata,
		       started_at, completed_at, created_at, updated_at, created_by, updated_by
		FROM engineering_subtask %s
		ORDER BY sort_order, updated_at DESC
		LIMIT ? OFFSET ?`, where)

	rows, err := s.txOrDB(ctx).QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanSubtasks(rows)
}

// ============================================================
// SQLite helpers
// ============================================================

func buildSQLiteUpdate(table, id string, updates map[string]any) (string, []any) {
	setClauses := make([]string, 0, len(updates))
	args := make([]any, 0, len(updates)+1)
	for col, val := range updates {
		setClauses = append(setClauses, col+" = ?")
		args = append(args, val)
	}
	args = append(args, id)
	return fmt.Sprintf("UPDATE %s SET %s WHERE id = ?", table, strings.Join(setClauses, ", ")), args
}

func nullUUID(id *uuid.UUID) any {
	if id == nil || *id == uuid.Nil {
		return nil
	}
	return id.String()
}

// ============================================================
// Transaction support
// ============================================================

// RunInTx executes fn inside a SQLite transaction.
func (s *SQLiteStore) RunInTx(ctx context.Context, fn func(ctx context.Context) error) error {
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
func (s *SQLiteStore) txOrDB(ctx context.Context) DBExecutor {
	if tx, ok := ctx.Value(txKey{}).(*sql.Tx); ok {
		return tx
	}
	return s.db
}

func nullTime(t interface{ IsZero() bool }) any {
	if t == nil {
		return nil
	}
	return t
}
