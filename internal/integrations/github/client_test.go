package github

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestClientGetPRSuccess(t *testing.T) {
	var calls int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		if got := r.Header.Get("Authorization"); got != "Bearer tok" {
			t.Fatalf("Authorization header = %q", got)
		}
		w.Header().Set("X-RateLimit-Remaining", "17")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"number": 7, "state": "open", "title": "PR", "body": "body",
			"user": map[string]any{"login": "octo"},
			"additions": 1, "deletions": 2, "changed_files": 3,
			"html_url": "https://github.com/octo/goclaw/pull/7",
			"url": "https://api.github.com/repos/octo/goclaw/pulls/7",
			"merge_commit_sha": "deadbeef",
			"head": map[string]any{"sha": "abc123"},
			"draft": false,
		})
	}))
	defer ts.Close()

	c := NewClient("tok")
	c.baseURL = ts.URL
	pr, err := c.GetPR(context.Background(), "octo", "goclaw", 7)
	if err != nil {
		t.Fatalf("GetPR error = %v", err)
	}
	if pr.Title != "PR" || pr.User != "octo" || pr.Head.SHA != "abc123" {
		t.Fatalf("unexpected PR: %+v", pr)
	}
	if got := c.LastRateLimitRemaining(); got != 17 {
		t.Fatalf("LastRateLimitRemaining = %d", got)
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("request count = %d", got)
	}
}

func TestClientGetPRNotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	c := NewClient("")
	c.baseURL = ts.URL
	_, err := c.GetPR(context.Background(), "octo", "goclaw", 7)
	if !errors.Is(err, ErrPRNotFound) {
		t.Fatalf("error = %v", err)
	}
}

func TestClientRetriesOnSecondaryRateLimit(t *testing.T) {
	var calls int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := atomic.AddInt32(&calls, 1)
		if call < 3 {
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte("secondary rate limit"))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"number": 7, "state": "open", "title": "PR",
			"user": map[string]any{"login": "octo"},
			"head": map[string]any{"sha": "abc123"},
		})
	}))
	defer ts.Close()

	c := NewClient("")
	c.baseURL = ts.URL
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := c.GetPR(ctx, "octo", "goclaw", 7)
	if err != nil {
		t.Fatalf("GetPR error = %v", err)
	}
	if got := atomic.LoadInt32(&calls); got != 3 {
		t.Fatalf("request count = %d", got)
	}
}

func TestClientGetPRReviewsAndChecks(t *testing.T) {
	var calls int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		switch {
		case strings.HasSuffix(r.URL.Path, "/pulls/7"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"number": 7, "state": "open", "title": "PR",
				"user": map[string]any{"login": "octo"},
				"head": map[string]any{"sha": "abc123"},
			})
		case strings.HasSuffix(r.URL.Path, "/reviews"):
			_ = json.NewEncoder(w).Encode([]map[string]any{{"state": "APPROVED"}, {"state": "CHANGES_REQUESTED"}})
		case strings.HasSuffix(r.URL.Path, "/check-runs"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"check_runs": []map[string]any{{"conclusion": "success", "status": "completed", "html_url": "https://ci"}},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	c := NewClient("")
	c.baseURL = ts.URL
	reviews, err := c.GetPRReviews(context.Background(), "octo", "goclaw", 7)
	if err != nil {
		t.Fatalf("GetPRReviews error = %v", err)
	}
	if len(reviews) != 2 || reviews[0] != ReviewStateApproved || reviews[1] != ReviewStateChangesRequested {
		t.Fatalf("reviews = %#v", reviews)
	}
	state, err := c.GetPRChecks(context.Background(), "octo", "goclaw", 7)
	if err != nil {
		t.Fatalf("GetPRChecks error = %v", err)
	}
	if state == nil || *state != CIStateSuccess {
		t.Fatalf("CI state = %v", state)
	}
}
