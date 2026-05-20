package github

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

func EnrichRepoLink(ctx context.Context, client *Client, repoLinkID uuid.UUID, prURL string) (*GithubEnrichment, error) {
	owner, repo, number, err := ParsePRURL(prURL)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidURL, err)
	}

	pr, err := client.GetPR(ctx, owner, repo, number)
	if err != nil {
		return nil, err
	}
	reviews, err := client.GetPRReviews(ctx, owner, repo, number)
	if err != nil {
		return nil, err
	}
	ci, err := client.GetPRChecks(ctx, owner, repo, number)
	if err != nil {
		return nil, err
	}

	reviewState := aggregateReviewState(reviews)
	ciState := *ci
	now := time.Now().UTC()
	raw, _ := json.Marshal(map[string]any{
		"pull_request": pr,
		"reviews":      reviews,
		"ci_state":     ciState,
	})
	prState := pr.State
	prTitle := pr.Title
	prAuthor := pr.User
	ciURL := pr.HTMLURL
	return &GithubEnrichment{
		RepoLinkID:    repoLinkID,
		PRState:       &prState,
		PRTitle:       &prTitle,
		PRAuthor:      &prAuthor,
		Additions:     pr.Additions,
		Deletions:     pr.Deletions,
		ChangedFiles:  pr.ChangedFiles,
		ReviewState:   &reviewState,
		CIState:       &ciState,
		CIURL:         &ciURL,
		MergedAt:      pr.MergedAt,
		ClosedAt:      pr.ClosedAt,
		EnrichedAt:    &now,
		Raw:           raw,
	}, nil
}

func aggregateReviewState(states []ReviewState) ReviewState {
	if len(states) == 0 {
		return ReviewStatePending
	}
	var hasApproved, hasChangesRequested bool
	for _, s := range states {
		switch s {
		case ReviewStateChangesRequested:
			hasChangesRequested = true
		case ReviewStateApproved:
			hasApproved = true
		}
	}
	switch {
	case hasChangesRequested:
		return ReviewStateChangesRequested
	case hasApproved:
		return ReviewStateApproved
	default:
		return ReviewStateCommented
	}
}
