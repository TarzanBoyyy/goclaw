package store

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// GithubEnrichmentRow stores refreshed metadata for a GitHub pull request link.
type GithubEnrichmentRow struct {
	ID                  uuid.UUID       `json:"id" db:"id"`
	RepoLinkID          uuid.UUID       `json:"repoLinkId" db:"repo_link_id"`
	TenantID            uuid.UUID       `json:"tenantId,omitempty" db:"tenant_id"`
	ParentTaskID        uuid.UUID       `json:"parentTaskId,omitempty" db:"parent_task_id"`
	LinkType            string          `json:"linkType,omitempty" db:"link_type"`
	PullRequestURL      *string         `json:"pullRequestUrl,omitempty" db:"pull_request_url"`
	PRState             *string         `json:"prState,omitempty" db:"pr_state"`
	PRTitle             *string         `json:"prTitle,omitempty" db:"pr_title"`
	PRAuthor            *string         `json:"prAuthor,omitempty" db:"pr_author"`
	CommitsAhead        int             `json:"commitsAhead" db:"commits_ahead"`
	CommitsBehind       int             `json:"commitsBehind" db:"commits_behind"`
	Additions           int             `json:"additions" db:"additions"`
	Deletions           int             `json:"deletions" db:"deletions"`
	ChangedFiles        int             `json:"changedFiles" db:"changed_files"`
	ReviewState         *string         `json:"reviewState,omitempty" db:"review_state"`
	CIState             *string         `json:"ciState,omitempty" db:"ci_state"`
	CIURL               *string         `json:"ciUrl,omitempty" db:"ci_url"`
	MergedAt            *time.Time      `json:"mergedAt,omitempty" db:"merged_at"`
	ClosedAt            *time.Time      `json:"closedAt,omitempty" db:"closed_at"`
	EnrichedAt          *time.Time      `json:"enrichedAt,omitempty" db:"enriched_at"`
	EnrichError         *string         `json:"enrichError,omitempty" db:"enrich_error"`
	Raw                 json.RawMessage  `json:"raw,omitempty" db:"raw"`
	ConsecutiveFailures int             `json:"consecutiveFailures,omitempty" db:"consecutive_failures"`
	CreatedAt           *time.Time      `json:"createdAt,omitempty" db:"created_at"`
	UpdatedAt           *time.Time      `json:"updatedAt,omitempty" db:"updated_at"`
}
