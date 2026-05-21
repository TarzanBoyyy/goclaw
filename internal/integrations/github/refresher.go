package github

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	st "github.com/nextlevelbuilder/goclaw/internal/store"
)

type Refresher struct {
	engStore      EngineeringStore
	clientFactory func(tenantID uuid.UUID) (*Client, error)
	interval      time.Duration
	mu            sync.Mutex
	running       bool
}

type EngineeringStore interface {
	ListStaleEnrichments(ctx context.Context, limit int) ([]st.GithubEnrichmentRow, error)
	UpsertGithubEnrichment(ctx context.Context, e *st.GithubEnrichmentRow) error
}

func NewRefresher(engStore EngineeringStore, clientFactory func(tenantID uuid.UUID) (*Client, error)) *Refresher {
	return &Refresher{
		engStore:      engStore,
		clientFactory: clientFactory,
		interval:      5 * time.Minute,
	}
}

func (r *Refresher) Start(ctx context.Context) {
	r.mu.Lock()
	r.running = true
	r.mu.Unlock()

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			r.mu.Lock()
			r.running = false
			r.mu.Unlock()
			return
		case <-ticker.C:
			r.tick(ctx)
		}
	}
}

func (r *Refresher) tick(ctx context.Context) {
	rows, err := r.engStore.ListStaleEnrichments(ctx, 100)
	if err != nil {
		slog.Warn("github refresher: list stale", "error", err)
		return
	}

	sem := make(chan struct{}, 10)
	var wg sync.WaitGroup

	for _, row := range rows {
		if row.PullRequestURL == nil || *row.PullRequestURL == "" {
			continue
		}

		// Backoff: skip rows with ≥3 consecutive failures unless enriched_at is
		// older than 1 hour (hourly retry after persistent failures).
		if row.ConsecutiveFailures >= 3 {
			hourAgo := time.Now().Add(-1 * time.Hour)
			if row.EnrichedAt != nil && row.EnrichedAt.After(hourAgo) {
				continue
			}
		}

		wg.Add(1)
		sem <- struct{}{}
		go func(row st.GithubEnrichmentRow) {
			defer wg.Done()
			defer func() { <-sem }()

			client, err := r.clientFactory(row.TenantID)
			if err != nil {
				slog.Warn("github refresher: create client", "tenantID", row.TenantID, "error", err)
				r.recordFailure(ctx, row)
				return
			}

			enriched, err := EnrichRepoLink(ctx, client, row.RepoLinkID, *row.PullRequestURL)
			if err != nil {
				slog.Warn("github refresher: enrich", "repoLinkID", row.RepoLinkID, "error", err)
				r.recordFailure(ctx, row)
				return
			}

			updated := &st.GithubEnrichmentRow{
				ID:                 row.ID,
				RepoLinkID:         row.RepoLinkID,
				TenantID:           row.TenantID,
				ParentTaskID:       row.ParentTaskID,
				LinkType:           row.LinkType,
				PullRequestURL:     row.PullRequestURL,
				PRState:            enriched.PRState,
				PRTitle:            enriched.PRTitle,
				PRAuthor:           enriched.PRAuthor,
				CommitsAhead:       row.CommitsAhead,
				CommitsBehind:      row.CommitsBehind,
				Additions:          enriched.Additions,
				Deletions:          enriched.Deletions,
				ChangedFiles:       enriched.ChangedFiles,
				CIURL:              enriched.CIURL,
				MergedAt:           enriched.MergedAt,
				ClosedAt:           enriched.ClosedAt,
				EnrichedAt:         enriched.EnrichedAt,
				Raw:                enriched.Raw,
				ConsecutiveFailures: 0, // reset on success
			}
			if enriched.ReviewState != nil {
				v := string(*enriched.ReviewState)
				updated.ReviewState = &v
			}
			if enriched.CIState != nil {
				v := string(*enriched.CIState)
				updated.CIState = &v
			}

			if err := r.engStore.UpsertGithubEnrichment(ctx, updated); err != nil {
				slog.Warn("github refresher: save", "error", err)
			}
		}(row)
	}

	wg.Wait()
}

// recordFailure increments ConsecutiveFailures for a row after an enrichment error.
func (r *Refresher) recordFailure(ctx context.Context, row st.GithubEnrichmentRow) {
	row.ConsecutiveFailures++
	if err := r.engStore.UpsertGithubEnrichment(ctx, &row); err != nil {
		slog.Warn("github refresher: record failure", "error", err)
	}
}
