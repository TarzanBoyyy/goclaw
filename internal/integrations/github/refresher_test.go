package github

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	st "github.com/nextlevelbuilder/goclaw/internal/store"
)

// stubEngStore is an in-memory EngineeringStore for refresher tests.
type stubEngStore struct {
	mu       sync.Mutex
	rows     []st.GithubEnrichmentRow
	upserted []st.GithubEnrichmentRow
}

func (s *stubEngStore) ListStaleEnrichments(_ context.Context, limit int) ([]st.GithubEnrichmentRow, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := append([]st.GithubEnrichmentRow{}, s.rows...)
	if len(out) > limit {
		return out[:limit], nil
	}
	return out, nil
}

func (s *stubEngStore) UpsertGithubEnrichment(_ context.Context, e *st.GithubEnrichmentRow) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.upserted = append(s.upserted, *e)
	return nil
}

func (s *stubEngStore) lastUpserted() *st.GithubEnrichmentRow {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.upserted) == 0 {
		return nil
	}
	v := s.upserted[len(s.upserted)-1]
	return &v
}

func (s *stubEngStore) upsertCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.upserted)
}

func makePRRow(consecutiveFailures int, enrichedAt *time.Time) st.GithubEnrichmentRow {
	u := "https://github.com/org/repo/pull/1"
	return st.GithubEnrichmentRow{
		ID:                  uuid.New(),
		RepoLinkID:          uuid.New(),
		TenantID:            uuid.New(),
		PullRequestURL:      &u,
		ConsecutiveFailures: consecutiveFailures,
		EnrichedAt:          enrichedAt,
	}
}

// TestRefresher_BackoffSkipsAfterThreeFailures verifies that a row with
// ConsecutiveFailures >= 3 and enriched_at within the last hour is skipped.
func TestRefresher_BackoffSkipsAfterThreeFailures(t *testing.T) {
	recentlyEnriched := time.Now().Add(-10 * time.Minute)
	row := makePRRow(3, &recentlyEnriched)

	store := &stubEngStore{rows: []st.GithubEnrichmentRow{row}}
	clientCalled := false
	clientFactory := func(_ uuid.UUID) (*Client, error) {
		clientCalled = true
		return nil, errors.New("should not be called")
	}

	r := NewRefresher(store, clientFactory)
	r.tick(context.Background())

	if clientCalled {
		t.Error("clientFactory should not be called for a backed-off row (3 failures, enriched 10min ago)")
	}
	if store.upsertCount() != 0 {
		t.Errorf("expected 0 upserts for backed-off row, got %d", store.upsertCount())
	}
}

// TestRefresher_BackoffAllowsAfterOneHour verifies that a row with
// ConsecutiveFailures >= 3 but enriched_at older than 1 hour IS retried.
func TestRefresher_BackoffAllowsAfterOneHour(t *testing.T) {
	oldEnrichedAt := time.Now().Add(-90 * time.Minute)
	row := makePRRow(3, &oldEnrichedAt)

	store := &stubEngStore{rows: []st.GithubEnrichmentRow{row}}
	clientCalled := false
	clientFactory := func(_ uuid.UUID) (*Client, error) {
		clientCalled = true
		return nil, errors.New("simulated error")
	}

	r := NewRefresher(store, clientFactory)
	r.tick(context.Background())

	if !clientCalled {
		t.Error("expected clientFactory to be called for row older than 1 hour despite 3 failures")
	}
	last := store.lastUpserted()
	if last == nil {
		t.Fatal("expected an upsert to record the failure")
	}
	if last.ConsecutiveFailures != 4 {
		t.Errorf("expected ConsecutiveFailures=4 after failure, got %d", last.ConsecutiveFailures)
	}
}

// TestRefresher_SuccessResetsConsecutiveFailures verifies that a successful
// enrichment resets ConsecutiveFailures to 0.
func TestRefresher_SuccessResetsConsecutiveFailures(t *testing.T) {
	enrichedAt := time.Now().Add(-10 * time.Minute)
	row := makePRRow(2, &enrichedAt)

	store := &stubEngStore{rows: []st.GithubEnrichmentRow{row}}

	// Minimal GitHub API mock: PR + reviews + check-runs endpoints.
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && len(r.URL.Path) > 0:
			if contains(r.URL.Path, "/pulls/1/reviews") {
				_ = json.NewEncoder(w).Encode([]any{})
			} else if contains(r.URL.Path, "/check-runs") {
				_ = json.NewEncoder(w).Encode(map[string]any{"check_runs": []any{}})
			} else {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"number": 1, "state": "open", "title": "Test PR",
					"user": map[string]any{"login": "alice"},
					"additions": 10, "deletions": 2, "changed_files": 3,
					"html_url": "https://github.com/org/repo/pull/1",
					"head": map[string]any{"sha": "abc123"},
				})
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	clientFactory := func(_ uuid.UUID) (*Client, error) {
		c := NewClient("")
		c.baseURL = ts.URL
		return c, nil
	}

	r := NewRefresher(store, clientFactory)
	r.tick(context.Background())

	last := store.lastUpserted()
	if last == nil {
		t.Fatal("expected an upsert after successful enrichment")
	}
	if last.ConsecutiveFailures != 0 {
		t.Errorf("expected ConsecutiveFailures=0 after success, got %d", last.ConsecutiveFailures)
	}
}

// TestRefresher_FailureIncrementsConsecutiveFailures verifies that a failed
// enrichment increments ConsecutiveFailures by 1.
func TestRefresher_FailureIncrementsConsecutiveFailures(t *testing.T) {
	enrichedAt := time.Now().Add(-10 * time.Minute)
	row := makePRRow(1, &enrichedAt)

	store := &stubEngStore{rows: []st.GithubEnrichmentRow{row}}
	clientFactory := func(_ uuid.UUID) (*Client, error) {
		return nil, errors.New("simulated client error")
	}

	r := NewRefresher(store, clientFactory)
	r.tick(context.Background())

	last := store.lastUpserted()
	if last == nil {
		t.Fatal("expected an upsert to record failure")
	}
	if last.ConsecutiveFailures != 2 {
		t.Errorf("expected ConsecutiveFailures=2 after failure, got %d", last.ConsecutiveFailures)
	}
}

// TestRefresher_NilEnrichedAtNotBackedOff verifies that a row with nil
// enriched_at (never enriched) is always attempted regardless of failure count.
func TestRefresher_NilEnrichedAtNotBackedOff(t *testing.T) {
	row := makePRRow(5, nil)

	store := &stubEngStore{rows: []st.GithubEnrichmentRow{row}}
	clientCalled := false
	clientFactory := func(_ uuid.UUID) (*Client, error) {
		clientCalled = true
		return nil, errors.New("simulated error")
	}

	r := NewRefresher(store, clientFactory)
	r.tick(context.Background())

	if !clientCalled {
		t.Error("expected clientFactory to be called for row with nil enriched_at")
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(s) > 0 && containsStr(s, sub))
}

func containsStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
