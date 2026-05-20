package github

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type ReviewState string

type CIState string

const (
	ReviewStateApproved         ReviewState = "approved"
	ReviewStateChangesRequested ReviewState = "changes_requested"
	ReviewStateCommented        ReviewState = "commented"
	ReviewStatePending          ReviewState = "pending"

	CIStateSuccess CIState = "success"
	CIStateFailure CIState = "failure"
	CIStatePending CIState = "pending"
	CIStateUnknown CIState = "unknown"
)

type ParseResult struct {
	Owner  string
	Repo   string
	Number int
}

type PullRequest struct {
	Number         int         `json:"number"`
	State          string      `json:"state"`
	Title          string      `json:"title"`
	Body           string      `json:"body"`
	User           string      `json:"user"`
	Additions      int         `json:"additions"`
	Deletions      int         `json:"deletions"`
	ChangedFiles   int         `json:"changed_files"`
	MergedAt       *time.Time  `json:"merged_at"`
	ClosedAt       *time.Time  `json:"closed_at"`
	CreatedAt      *time.Time  `json:"created_at"`
	UpdatedAt      *time.Time  `json:"updated_at"`
	HTMLURL        string      `json:"html_url"`
	URL            string      `json:"url"`
	MergeCommitSHA string      `json:"merge_commit_sha"`
	Head           struct{ SHA string `json:"sha"` } `json:"head"`
	Draft          bool        `json:"draft"`
	ReviewState    ReviewState  `json:"review_state"`
	CIState        CIState     `json:"ci_state"`
	CIURL          string      `json:"ci_url"`
	Raw            json.RawMessage `json:"-"`
}

type GithubEnrichment struct {
	ID            uuid.UUID      `json:"id"`
	RepoLinkID    uuid.UUID      `json:"repo_link_id"`
	PRState       *string        `json:"pr_state,omitempty"`
	PRTitle       *string        `json:"pr_title,omitempty"`
	PRAuthor      *string        `json:"pr_author,omitempty"`
	CommitsAhead  int            `json:"commits_ahead"`
	CommitsBehind int            `json:"commits_behind"`
	Additions     int            `json:"additions"`
	Deletions     int            `json:"deletions"`
	ChangedFiles  int            `json:"changed_files"`
	ReviewState   *ReviewState   `json:"review_state,omitempty"`
	CIState       *CIState       `json:"ci_state,omitempty"`
	CIURL         *string        `json:"ci_url,omitempty"`
	MergedAt      *time.Time     `json:"merged_at,omitempty"`
	ClosedAt      *time.Time     `json:"closed_at,omitempty"`
	EnrichedAt    *time.Time     `json:"enriched_at,omitempty"`
	EnrichError   *string        `json:"enrich_error,omitempty"`
	Raw           json.RawMessage `json:"raw"`
	CreatedAt     *time.Time     `json:"created_at,omitempty"`
	UpdatedAt     *time.Time     `json:"updated_at,omitempty"`
}
