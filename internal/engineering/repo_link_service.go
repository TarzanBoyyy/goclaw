package engineering

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// RepoLinkService manages engineering repo/branch/PR/commit links.
type RepoLinkService struct {
	engStore Store
}

// NewRepoLinkService creates a new RepoLinkService.
func NewRepoLinkService(engStore Store) *RepoLinkService {
	return &RepoLinkService{engStore: engStore}
}

// validLinkTypes is the set of accepted link_type values.
var validLinkTypes = map[string]bool{
	LinkTypeRepo:   true,
	LinkTypeBranch: true,
	LinkTypePR:     true,
	LinkTypeCommit: true,
}

// Add creates a new repo link after validating field consistency.
func (s *RepoLinkService) Add(ctx context.Context, input AddRepoLinkInput) (*EngineeringRepoLink, error) {
	if input.RepoURL == "" {
		return nil, fmt.Errorf("%w: repo_url is required", ErrInvalidTransition)
	}
	if !validLinkTypes[input.LinkType] {
		return nil, fmt.Errorf("%w: invalid link_type %q", ErrInvalidTransition, input.LinkType)
	}
	// Consistency: PR link should have a PR URL.
	if input.LinkType == LinkTypePR && (input.PullRequestURL == nil || *input.PullRequestURL == "") {
		return nil, fmt.Errorf("%w: pull_request_url is required for link_type=pr", ErrInvalidTransition)
	}

	now := time.Now().UTC()
	r := &EngineeringRepoLink{
		ID:                uuid.Must(uuid.NewV7()),
		ParentTaskID:      input.ParentTaskID,
		SubtaskID:         input.SubtaskID,
		RepoURL:           input.RepoURL,
		RepoName:          input.RepoName,
		BranchName:        input.BranchName,
		PullRequestURL:    input.PullRequestURL,
		PullRequestNumber: input.PullRequestNumber,
		CommitSHA:         input.CommitSHA,
		LinkType:          input.LinkType,
		IsPrimary:         input.IsPrimary,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := s.engStore.CreateRepoLink(ctx, r); err != nil {
		return nil, err
	}
	return r, nil
}

// Get returns a repo link by ID.
func (s *RepoLinkService) Get(ctx context.Context, id uuid.UUID) (*EngineeringRepoLink, error) {
	return s.engStore.GetRepoLink(ctx, id)
}

// List returns all repo links for a parent task.
func (s *RepoLinkService) List(ctx context.Context, parentTaskID uuid.UUID) ([]EngineeringRepoLink, error) {
	return s.engStore.ListRepoLinks(ctx, parentTaskID)
}

// Update updates mutable fields on a repo link.
func (s *RepoLinkService) Update(ctx context.Context, input UpdateRepoLinkInput) (*EngineeringRepoLink, error) {
	updates := map[string]any{
		"updated_at": time.Now().UTC(),
	}
	if input.RepoName != nil {
		updates["repo_name"] = *input.RepoName
	}
	if input.BranchName != nil {
		updates["branch_name"] = *input.BranchName
	}
	if input.PullRequestURL != nil {
		updates["pull_request_url"] = *input.PullRequestURL
	}
	if input.PullRequestNumber != nil {
		updates["pull_request_number"] = *input.PullRequestNumber
	}
	if input.CommitSHA != nil {
		updates["commit_sha"] = *input.CommitSHA
	}
	if input.IsPrimary != nil {
		updates["is_primary"] = *input.IsPrimary
	}
	if err := s.engStore.UpdateRepoLink(ctx, input.RepoLinkID, updates); err != nil {
		return nil, err
	}
	return s.engStore.GetRepoLink(ctx, input.RepoLinkID)
}

// Delete removes a repo link.
func (s *RepoLinkService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.engStore.DeleteRepoLink(ctx, id)
}
