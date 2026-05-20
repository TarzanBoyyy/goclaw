package engineering

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Subtask status constants.
const (
	SubtaskStatusDraft             = "DRAFT"
	SubtaskStatusNeedClarification = "NEED_CLARIFICATION"
	SubtaskStatusReady             = "READY"
	SubtaskStatusInProgress        = "IN_PROGRESS"
	SubtaskStatusInReview          = "IN_REVIEW"
	SubtaskStatusQATesting         = "QA_TESTING"
	SubtaskStatusBlocked           = "BLOCKED"
	SubtaskStatusCompleted         = "COMPLETED"
	SubtaskStatusCancelled         = "CANCELLED"
)

// Subtask type constants.
const (
	SubtaskTypePMAnalysis             = "pm_analysis"
	SubtaskTypePlanning               = "planning"
	SubtaskTypeArchitecture           = "architecture"
	SubtaskTypeBackendImplementation  = "backend_implementation"
	SubtaskTypeFrontendImplementation = "frontend_implementation"
	SubtaskTypeImplementation         = "implementation"
	SubtaskTypeReview                 = "review"
	SubtaskTypeCodeReview             = "code_review"
	SubtaskTypeQA                     = "qa"
	SubtaskTypeQATesting              = "qa_testing"
	SubtaskTypeDeploy                 = "deploy"
	SubtaskTypeCustom                 = "custom"
)

// Document type constants.
const (
	DocTypePMAnalysis          = "pm_analysis"
	DocTypeFullDescription     = "full_description"
	DocTypeArchitecturePlan    = "architecture_plan"
	DocTypeArchitecturePackage = "architecture_package"
	DocTypeCodingPlan          = "coding_plan"
	DocTypeImplementationResult = "implementation_result"
	DocTypeReviewNotes         = "review_notes"
	DocTypeReviewResult        = "review_result"
	DocTypeQAReport            = "qa_report"
	DocTypeQAResult            = "qa_result"
	DocTypeRolloutPlan         = "rollout_plan"
	DocTypeReleaseNote         = "release_note"
	DocTypeRetrospective       = "retrospective"
	DocTypeCustom              = "custom"
	DocTypeDrive               = "drive"
)

// Comment type constants.
const (
	CommentTypeGeneral        = "GENERAL"
	CommentTypeClarification  = "CLARIFICATION"
	CommentTypeDecision       = "DECISION"
	CommentTypeReviewComment  = "REVIEW_COMMENT"
	CommentTypeQAComment      = "QA_COMMENT"
	CommentTypeAgentNote      = "AGENT_NOTE"
)

// Link type constants.
const (
	LinkTypeRepo   = "repo"
	LinkTypeBranch = "branch"
	LinkTypePR     = "pr"
	LinkTypeCommit = "commit"
)

// ChangedByType constants for status history.
const (
	ChangedByUser              = "USER"
	ChangedByPMAgent           = "PM_AGENT"
	ChangedByArchitectureAgent = "ARCHITECTURE_AGENT"
	ChangedByCodingAgent       = "CODING_AGENT"
	ChangedByReviewAgent       = "REVIEW_AGENT"
	ChangedByQAAgent           = "QA_AGENT"
	ChangedByDevOpsAgent       = "DEVOPS_AGENT"
	ChangedBySystemAggregator  = "SYSTEM_AGGREGATOR"
)

// Activity type constants.
const (
	ActivitySubtaskCreated       = "subtask_created"
	ActivitySubtaskStatusChanged = "subtask_status_changed"
	ActivityDocumentCreated      = "document_created"
	ActivityDocumentUpdated      = "document_updated"
	ActivityCommentAdded         = "comment_added"
	ActivityRepoLinkAdded        = "repo_link_added"
	ActivityAggregationUpdated   = "aggregation_updated"
)

// EngineeringSubtask is the primary execution unit for engineering-enabled tasks.
type EngineeringSubtask struct {
	ID            uuid.UUID       `json:"id" db:"id"`
	ParentTaskID  uuid.UUID       `json:"parentTaskId" db:"parent_task_id"`
	TenantID      uuid.UUID       `json:"tenantId" db:"tenant_id"`
	TeamID        uuid.UUID       `json:"teamId" db:"team_id"`
	SubtaskType   string          `json:"subtaskType" db:"subtask_type"`
	Title         string          `json:"title" db:"title"`
	Description   *string         `json:"description,omitempty" db:"description"`
	Status        string          `json:"status" db:"status"`
	OwnerAgentID  *uuid.UUID      `json:"ownerAgentId,omitempty" db:"owner_agent_id"`
	SortOrder     int             `json:"sortOrder" db:"sort_order"`
	Priority      *string         `json:"priority,omitempty" db:"priority"`
	BlockedReason *string    `json:"blockedReason,omitempty" db:"blocked_reason"`
	Metadata      map[string]any   `json:"metadata,omitempty" db:"metadata"`
	StartedAt     *time.Time       `json:"startedAt,omitempty" db:"started_at"`
	CompletedAt   *time.Time       `json:"completedAt,omitempty" db:"completed_at"`
	CreatedAt     time.Time        `json:"createdAt" db:"created_at"`
	UpdatedAt     time.Time        `json:"updatedAt" db:"updated_at"`
	CreatedBy     *uuid.UUID       `json:"createdBy,omitempty" db:"created_by"`
	UpdatedBy     *uuid.UUID       `json:"updatedBy,omitempty" db:"updated_by"`
}

// EngineeringSubtaskStatusHistory is an immutable audit row for every status change.
type EngineeringSubtaskStatusHistory struct {
	ID            uuid.UUID      `json:"id" db:"id"`
	SubtaskID     uuid.UUID      `json:"subtaskId" db:"subtask_id"`
	ParentTaskID  uuid.UUID      `json:"parentTaskId" db:"parent_task_id"`
	FromStatus    *string        `json:"fromStatus,omitempty" db:"from_status"`
	ToStatus      string         `json:"toStatus" db:"to_status"`
	Reason        *string        `json:"reason,omitempty" db:"reason"`
	ChangedBy     *uuid.UUID     `json:"changedBy,omitempty" db:"changed_by"`
	ChangedByType string         `json:"changedByType" db:"changed_by_type"`
	ChangedAt     time.Time      `json:"changedAt" db:"changed_at"`
	Metadata      map[string]any `json:"metadata,omitempty" db:"metadata"`
}

// EngineeringDocument is a structured markdown document attached to a parent task.
type EngineeringDocument struct {
	ID              uuid.UUID  `json:"id" db:"id"`
	ParentTaskID    uuid.UUID  `json:"parentTaskId" db:"parent_task_id"`
	TenantID        uuid.UUID  `json:"tenantId" db:"tenant_id"`
	TeamID          uuid.UUID  `json:"teamId" db:"team_id"`
	DocType         string     `json:"docType" db:"doc_type"`
	Title           string     `json:"title" db:"title"`
	ContentMarkdown string     `json:"contentMarkdown" db:"content_markdown"`
	Version         int        `json:"version" db:"version"`
	IsActive        bool       `json:"isActive" db:"is_active"`
	CreatedAt       time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time  `json:"updatedAt" db:"updated_at"`
	CreatedBy       *uuid.UUID `json:"createdBy,omitempty" db:"created_by"`
	UpdatedBy       *uuid.UUID `json:"updatedBy,omitempty" db:"updated_by"`
}

// DriveDocRow stores Google Drive sync metadata for engineering documents.
type DriveDocRow struct {
	ID           uuid.UUID       `json:"id" db:"id"`
	DocumentID   uuid.UUID       `json:"documentId" db:"document_id"`
	DriveFileID  string          `json:"driveFileId" db:"drive_file_id"`
	DriveMime    *string         `json:"driveMime,omitempty" db:"drive_mime"`
	DriveURL     *string         `json:"driveUrl,omitempty" db:"drive_url"`
	EmbedURL     *string         `json:"embedUrl,omitempty" db:"embed_url"`
	ThumbnailURL *string         `json:"thumbnailUrl,omitempty" db:"thumbnail_url"`
	OwnerEmail   *string         `json:"ownerEmail,omitempty" db:"owner_email"`
	DriveModified *time.Time      `json:"driveModified,omitempty" db:"drive_modified"`
	LastSyncedAt  *time.Time      `json:"lastSyncedAt,omitempty" db:"last_synced_at"`
	SyncError     *string         `json:"syncError,omitempty" db:"sync_error"`
	Raw           json.RawMessage `json:"raw,omitempty" db:"raw"`
	CreatedAt    time.Time       `json:"createdAt" db:"created_at"`
	UpdatedAt    time.Time       `json:"updatedAt" db:"updated_at"`
}

// EngineeringDocumentWithDrive is returned when drive metadata is available.
type EngineeringDocumentWithDrive struct {
	EngineeringDocument
	Drive *DriveDocRow `json:"drive,omitempty"`
}

// EngineeringComment is an engineering-specific comment separate from TaskCommentStore.
type EngineeringComment struct {
	ID            uuid.UUID      `json:"id" db:"id"`
	ParentTaskID  uuid.UUID      `json:"parentTaskId" db:"parent_task_id"`
	SubtaskID     *uuid.UUID     `json:"subtaskId,omitempty" db:"subtask_id"`
	TenantID      uuid.UUID      `json:"tenantId" db:"tenant_id"`
	TeamID        uuid.UUID      `json:"teamId" db:"team_id"`
	AuthorAgentID *uuid.UUID     `json:"authorAgentId,omitempty" db:"author_agent_id"`
	AuthorUserID  *string        `json:"authorUserId,omitempty" db:"author_user_id"`
	CommentType   string         `json:"commentType" db:"comment_type"`
	Body          string         `json:"body" db:"body"`
	Metadata      map[string]any `json:"metadata,omitempty" db:"metadata"`
	CreatedAt     time.Time      `json:"createdAt" db:"created_at"`
	UpdatedAt     time.Time      `json:"updatedAt" db:"updated_at"`
}

// EngineeringRepoLink links a repo/branch/PR/commit to a parent task or subtask.
type EngineeringRepoLink struct {
	ID                uuid.UUID  `json:"id" db:"id"`
	ParentTaskID      uuid.UUID  `json:"parentTaskId" db:"parent_task_id"`
	SubtaskID         *uuid.UUID `json:"subtaskId,omitempty" db:"subtask_id"`
	RepoURL           string     `json:"repoUrl" db:"repo_url"`
	RepoName          *string    `json:"repoName,omitempty" db:"repo_name"`
	BranchName        *string    `json:"branchName,omitempty" db:"branch_name"`
	PullRequestURL    *string    `json:"pullRequestUrl,omitempty" db:"pull_request_url"`
	PullRequestNumber *string    `json:"pullRequestNumber,omitempty" db:"pull_request_number"`
	CommitSHA         *string    `json:"commitSha,omitempty" db:"commit_sha"`
	LinkType          string     `json:"linkType" db:"link_type"`
	IsPrimary         bool       `json:"isPrimary" db:"is_primary"`
	CreatedAt         time.Time  `json:"createdAt" db:"created_at"`
	UpdatedAt         time.Time  `json:"updatedAt" db:"updated_at"`
}

// EngineeringActivity is an action-level activity stream entry.
type EngineeringActivity struct {
	ID            uuid.UUID      `json:"id" db:"id"`
	ParentTaskID  uuid.UUID      `json:"parentTaskId" db:"parent_task_id"`
	SubtaskID     *uuid.UUID     `json:"subtaskId,omitempty" db:"subtask_id"`
	AgentID       *uuid.UUID     `json:"agentId,omitempty" db:"agent_id"`
	ActivityType  string         `json:"activityType" db:"activity_type"`
	Summary       *string        `json:"summary,omitempty" db:"summary"`
	Metadata      map[string]any `json:"metadata,omitempty" db:"metadata"`
	CreatedAt     time.Time      `json:"createdAt" db:"created_at"`
}

// EngineeringProgressSnapshot is an aggregated progress snapshot.
type EngineeringProgressSnapshot struct {
	ID                uuid.UUID      `json:"id" db:"id"`
	ParentTaskID      uuid.UUID      `json:"parentTaskId" db:"parent_task_id"`
	ProgressPercent   int            `json:"progressPercent" db:"progress_percent"`
	ProgressStep      *string        `json:"progressStep,omitempty" db:"progress_step"`
	OpenSubtasks      int            `json:"openSubtasks" db:"open_subtasks"`
	CompletedSubtasks int            `json:"completedSubtasks" db:"completed_subtasks"`
	BlockedSubtasks   int            `json:"blockedSubtasks" db:"blocked_subtasks"`
	InReviewSubtasks  int            `json:"inReviewSubtasks" db:"in_review_subtasks"`
	CapturedAt        time.Time      `json:"capturedAt" db:"captured_at"`
	Metadata          map[string]any `json:"metadata,omitempty" db:"metadata"`
}

// ProgressResult is the output of ProgressService.Calculate.
type ProgressResult struct {
	Percent int
	Step    string
}

// AggregateResult is the output of EngineeringTaskStatusAggregator.Aggregate.
type AggregateResult struct {
	ParentStatus    string
	WorkflowStatus  string
	ProgressPercent int
	ProgressStep    string
}

// CreateSubtaskInput is the input for SubtaskService.Create.
type CreateSubtaskInput struct {
	ParentTaskID uuid.UUID
	TenantID     uuid.UUID
	TeamID       uuid.UUID
	SubtaskType  string
	Title        string
	Description  *string
	OwnerAgentID *uuid.UUID
	SortOrder    int
	Priority     *string
	CreatedBy    *uuid.UUID
}

// UpdateSubtaskInput is the input for SubtaskService.Update.
type UpdateSubtaskInput struct {
	SubtaskID     uuid.UUID
	Title         *string
	Description   *string
	OwnerAgentID  *uuid.UUID
	Priority      *string
	BlockedReason *string
	UpdatedBy     *uuid.UUID
}

// ChangeStatusInput is the input for SubtaskService.ChangeStatus.
type ChangeStatusInput struct {
	SubtaskID     uuid.UUID
	ToStatus      string
	ChangedBy     *uuid.UUID
	ChangedByType string
	Reason        *string
	AgentType     string // used for permission check
}

// UpsertDocumentInput is the input for DocumentService.Upsert.
type UpsertDocumentInput struct {
	ParentTaskID    uuid.UUID
	TenantID        uuid.UUID
	TeamID          uuid.UUID
	DocType         string
	Title           string
	ContentMarkdown string
	AgentType       string // used for permission check
	UpdatedBy       *uuid.UUID
}

// AddCommentInput is the input for CommentService.Add.
type AddCommentInput struct {
	ParentTaskID  uuid.UUID
	SubtaskID     *uuid.UUID
	TenantID      uuid.UUID
	TeamID        uuid.UUID
	AuthorAgentID *uuid.UUID
	AuthorUserID  *string
	CommentType   string
	Body          string
}

// AddRepoLinkInput is the input for RepoLinkService.Add.
type AddRepoLinkInput struct {
	ParentTaskID      uuid.UUID
	SubtaskID         *uuid.UUID
	RepoURL           string
	RepoName          *string
	BranchName        *string
	PullRequestURL    *string
	PullRequestNumber *string
	CommitSHA         *string
	LinkType          string
	IsPrimary         bool
}

// UpdateRepoLinkInput is the input for RepoLinkService.Update.
type UpdateRepoLinkInput struct {
	RepoLinkID        uuid.UUID
	RepoName          *string
	BranchName        *string
	PullRequestURL    *string
	PullRequestNumber *string
	CommitSHA         *string
	IsPrimary         *bool
}

// RecordActivityInput is the input for AgentActivityService.Record.
type RecordActivityInput struct {
	ParentTaskID uuid.UUID
	SubtaskID    *uuid.UUID
	AgentID      *uuid.UUID
	ActivityType string
	Summary      *string
	Metadata     map[string]any
}

// KanbanFilter is the filter for KanbanQueryService.QueryBoard.
type KanbanFilter struct {
	TeamID      *uuid.UUID
	TenantID    *uuid.UUID
	Status      []string
	SubtaskType []string
	OwnerID     *uuid.UUID
	SearchText  string
	OnlyBlocked bool
	HasPR       bool
	Limit       int
	Offset      int
}
