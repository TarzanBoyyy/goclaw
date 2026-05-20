package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const defaultAPIBase = "https://api.github.com"

type Client struct {
	httpClient *http.Client
	baseURL    string
	token      string

	mu                    sync.Mutex
	lastRateLimitRemaining int
}

func NewClient(token string) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 20 * time.Second},
		baseURL:    defaultAPIBase,
		token:      token,
	}
}

func (c *Client) LastRateLimitRemaining() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastRateLimitRemaining
}

func (c *Client) updateRateLimitRemaining(h http.Header) {
	if v := strings.TrimSpace(h.Get("X-RateLimit-Remaining")); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.mu.Lock()
			c.lastRateLimitRemaining = n
			c.mu.Unlock()
		}
	}
}

func (c *Client) doJSON(ctx context.Context, method, path string, out any) error {
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.baseURL, "/")+path, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
		if c.token != "" {
			req.Header.Set("Authorization", "Bearer "+c.token)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			if attempt < 3 {
				c.sleepBackoff(attempt)
				continue
			}
			return fmt.Errorf("%w: %v", ErrTransient, err)
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		c.updateRateLimitRemaining(resp.Header)
		if readErr != nil {
			return readErr
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if out == nil {
				return nil
			}
			return json.Unmarshal(body, out)
		}

		if resp.StatusCode == http.StatusNotFound {
			return ErrPRNotFound
		}
		if resp.StatusCode == http.StatusUnauthorized {
			return ErrAuth
		}
		if resp.StatusCode == http.StatusForbidden && isSecondaryRateLimit(body, resp.Header) {
			lastErr = ErrRateLimited
			if attempt < 3 {
				c.sleepBackoff(attempt)
				continue
			}
			return ErrRateLimited
		}
		if resp.StatusCode >= 500 && resp.StatusCode < 600 {
			lastErr = ErrTransient
			if attempt < 3 {
				c.sleepBackoff(attempt)
				continue
			}
			return ErrTransient
		}
		return fmt.Errorf("github api status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if lastErr != nil {
		return lastErr
	}
	return ErrTransient
}

func (c *Client) sleepBackoff(attempt int) {
	base := time.Duration(1<<uint(attempt-1)) * 150 * time.Millisecond
	if base <= 0 {
		base = 150 * time.Millisecond
	}
	jitter := time.Duration(rand.Int63n(int64(base / 2)))
	time.Sleep(base + jitter)
}

func isSecondaryRateLimit(body []byte, h http.Header) bool {
	if strings.EqualFold(strings.TrimSpace(h.Get("X-RateLimit-Remaining")), "0") {
		return true
	}
	return strings.Contains(strings.ToLower(string(body)), "secondary rate limit")
}

func (c *Client) GetPR(ctx context.Context, owner, repo string, number int) (*PullRequest, error) {
	var out struct {
		Number       int    `json:"number"`
		State        string `json:"state"`
		Title        string `json:"title"`
		Body         string `json:"body"`
		User         struct{ Login string `json:"login"` } `json:"user"`
		Additions    int    `json:"additions"`
		Deletions    int    `json:"deletions"`
		ChangedFiles int    `json:"changed_files"`
		MergedAt     *time.Time `json:"merged_at"`
		ClosedAt     *time.Time `json:"closed_at"`
		CreatedAt    *time.Time `json:"created_at"`
		UpdatedAt    *time.Time `json:"updated_at"`
		HTMLURL      string `json:"html_url"`
		URL          string `json:"url"`
		MergeCommitSHA string `json:"merge_commit_sha"`
		Head         struct{ SHA string `json:"sha"` } `json:"head"`
		Draft        bool   `json:"draft"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/repos/%s/%s/pulls/%d", owner, repo, number), &out); err != nil {
		return nil, err
	}
	return &PullRequest{
		Number:         out.Number,
		State:          out.State,
		Title:          out.Title,
		Body:           out.Body,
		User:           out.User.Login,
		Additions:      out.Additions,
		Deletions:      out.Deletions,
		ChangedFiles:   out.ChangedFiles,
		MergedAt:       out.MergedAt,
		ClosedAt:       out.ClosedAt,
		CreatedAt:      out.CreatedAt,
		UpdatedAt:      out.UpdatedAt,
		HTMLURL:        out.HTMLURL,
		URL:            out.URL,
		MergeCommitSHA: out.MergeCommitSHA,
		Head:           out.Head,
		Draft:          out.Draft,
		ReviewState:    ReviewStatePending,
		CIState:        CIStateUnknown,
	}, nil
}

func (c *Client) GetPRReviews(ctx context.Context, owner, repo string, number int) ([]ReviewState, error) {
	var out []struct {
		State string `json:"state"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/repos/%s/%s/pulls/%d/reviews", owner, repo, number), &out); err != nil {
		return nil, err
	}
	states := make([]ReviewState, 0, len(out))
	for _, r := range out {
		states = append(states, ReviewState(strings.ToLower(r.State)))
	}
	return states, nil
}

func (c *Client) GetPRChecks(ctx context.Context, owner, repo string, number int) (*CIState, error) {
	pr, err := c.GetPR(ctx, owner, repo, number)
	if err != nil {
		return nil, err
	}
	var out struct {
		CheckRuns []struct {
			Conclusion string `json:"conclusion"`
			Status     string `json:"status"`
			HTMLURL    string `json:"html_url"`
		} `json:"check_runs"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/repos/%s/%s/commits/%s/check-runs", owner, repo, pr.Head.SHA), &out); err != nil {
		if errors.Is(err, ErrPRNotFound) {
			return c.getCombinedStatus(ctx, owner, repo, pr.Head.SHA)
		}
		return nil, err
	}
	state := classifyCI(out.CheckRuns)
	return &state, nil
}

func (c *Client) getCombinedStatus(ctx context.Context, owner, repo, sha string) (*CIState, error) {
	var out struct{ State string `json:"state"` }
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/repos/%s/%s/commits/%s/status", owner, repo, sha), &out); err != nil {
		return nil, err
	}
	state := CIState(strings.ToLower(out.State))
	return &state, nil
}

func classifyCI(runs []struct {
	Conclusion string `json:"conclusion"`
	Status     string `json:"status"`
	HTMLURL    string `json:"html_url"`
}) CIState {
	if len(runs) == 0 {
		return CIStateUnknown
	}
	seenPending := false
	for _, run := range runs {
		switch strings.ToLower(run.Conclusion) {
		case "success":
			return CIStateSuccess
		case "failure", "cancelled", "timed_out", "action_required":
			return CIStateFailure
		case "neutral", "skipped":
			continue
		}
		switch strings.ToLower(run.Status) {
		case "queued", "in_progress", "requested", "waiting", "pending":
			seenPending = true
		}
	}
	if seenPending {
		return CIStatePending
	}
	return CIStateUnknown
}
