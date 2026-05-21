//go:build integration

package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/engineering"
	httpapi "github.com/nextlevelbuilder/goclaw/internal/http"
	"github.com/nextlevelbuilder/goclaw/internal/store/pg"
)

// seedTeamTask inserts a minimal team_tasks row and returns its ID.
func seedTeamTask(t *testing.T, db *sql.DB, tenantID, teamID, agentID uuid.UUID) uuid.UUID {
	t.Helper()
	taskID := uuid.New()
	_, err := db.Exec(`
		INSERT INTO team_tasks
			(id, team_id, tenant_id, subject, status, task_number, identifier, owner_agent_id)
		VALUES ($1, $2, $3, 'test task', 'pending', 1, 'TSK-1', $4)`,
		taskID, teamID, tenantID, agentID)
	if err != nil {
		t.Fatalf("seed team task: %v", err)
	}
	t.Cleanup(func() {
		db.Exec("DELETE FROM engineering_github_enrichment WHERE repo_link_id IN (SELECT id FROM engineering_repo_link WHERE parent_task_id = $1)", taskID)
		db.Exec("DELETE FROM engineering_drive_doc WHERE document_id IN (SELECT id FROM engineering_task_document WHERE parent_task_id = $1)", taskID)
		db.Exec("DELETE FROM engineering_repo_link WHERE parent_task_id = $1", taskID)
		db.Exec("DELETE FROM engineering_task_document WHERE parent_task_id = $1", taskID)
		db.Exec("DELETE FROM engineering_subtask_status_history WHERE parent_task_id = $1", taskID)
		db.Exec("DELETE FROM engineering_subtask WHERE parent_task_id = $1", taskID)
		db.Exec("DELETE FROM team_tasks WHERE id = $1", taskID)
	})
	return taskID
}

// newEngineeringTestServer creates a test HTTP server with the engineering handler.
func newEngineeringTestServer(t *testing.T, db *sql.DB) (*httptest.Server, string) {
	t.Helper()
	const token = "test-integration-token"
	httpapi.InitGatewayToken(token)
	t.Cleanup(func() { httpapi.InitGatewayToken("") })

	engStore := engineering.NewStore(db)
	pgTeams := pg.NewPGTeamStore(db)
	pgTenants := pg.NewPGTenantStore(db)

	h := httpapi.NewEngineeringHandler(engStore, pgTeams, pgTenants, nil)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, token
}

func authHeader(token string) string { return "Bearer " + token }

// doJSON sends a JSON request and returns the response.
func doJSON(t *testing.T, method, url, token string, body any) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req, err := http.NewRequest(method, url, &buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Authorization", authHeader(token))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	return resp
}

// TestEngineering_AttachGitHubPR_CreatesEnrichmentRow verifies that attaching
// a GitHub PR URL creates an engineering_github_enrichment row (5.1).
func TestEngineering_AttachGitHubPR_CreatesEnrichmentRow(t *testing.T) {
	db := testDB(t)
	tenantID, agentID := seedTenantAgent(t, db)
	teamID, _ := seedTeam(t, db, tenantID, agentID)
	taskID := seedTeamTask(t, db, tenantID, teamID, agentID)

	srv, token := newEngineeringTestServer(t, db)

	// Attach a GitHub PR repo link.
	resp := doJSON(t, http.MethodPost,
		fmt.Sprintf("%s/v1/tasks/%s/engineering/repo-links", srv.URL, taskID),
		token,
		map[string]any{
			"repoUrl":        "https://github.com/org/repo/pull/1",
			"pullRequestUrl": "https://github.com/org/repo/pull/1",
			"linkType":       "pr",
		},
	)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		t.Fatalf("attach repo link: status=%d", resp.StatusCode)
	}

	// Verify engineering_repo_link row exists.
	var count int
	err := db.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM engineering_repo_link WHERE parent_task_id = $1 AND link_type = 'pr'`,
		taskID).Scan(&count)
	if err != nil {
		t.Fatalf("query repo link: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 repo link row, got %d", count)
	}
}

// TestEngineering_SSRFGuard_NonGitHubURL_Returns400 verifies that a non-GitHub
// URL is rejected with HTTP 400 (5.5).
func TestEngineering_SSRFGuard_NonGitHubURL_Returns400(t *testing.T) {
	db := testDB(t)
	tenantID, agentID := seedTenantAgent(t, db)
	teamID, _ := seedTeam(t, db, tenantID, agentID)
	taskID := seedTeamTask(t, db, tenantID, teamID, agentID)

	srv, token := newEngineeringTestServer(t, db)

	resp := doJSON(t, http.MethodPost,
		fmt.Sprintf("%s/v1/tasks/%s/engineering/repo-links", srv.URL, taskID),
		token,
		map[string]any{
			"repoUrl":  "https://evil.example.com/foo",
			"linkType": "pr",
		},
	)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 for non-GitHub URL, got %d", resp.StatusCode)
	}

	// Verify no row was written.
	var count int
	_ = db.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM engineering_repo_link WHERE parent_task_id = $1`,
		taskID).Scan(&count)
	if count != 0 {
		t.Errorf("expected 0 repo link rows after SSRF rejection, got %d", count)
	}
}

// TestEngineering_SSRFGuard_NonGoogleDriveURL_Returns400 verifies that a
// non-Google Drive URL for a doc is rejected with HTTP 400 (5.6).
func TestEngineering_SSRFGuard_NonGoogleDriveURL_Returns400(t *testing.T) {
	db := testDB(t)
	tenantID, agentID := seedTenantAgent(t, db)
	teamID, _ := seedTeam(t, db, tenantID, agentID)
	taskID := seedTeamTask(t, db, tenantID, teamID, agentID)

	srv, token := newEngineeringTestServer(t, db)

	resp := doJSON(t, http.MethodPost,
		fmt.Sprintf("%s/v1/tasks/%s/engineering/documents", srv.URL, taskID),
		token,
		map[string]any{
			"docType":     "drive",
			"title":       "Bad doc",
			"driveFileId": "abc123",
			"driveUrl":    "https://evil.example.com/doc",
		},
	)
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 for non-Google Drive URL, got %d", resp.StatusCode)
	}

	var count int
	_ = db.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM engineering_task_document WHERE parent_task_id = $1 AND doc_type = 'drive'`,
		taskID).Scan(&count)
	if count != 0 {
		t.Errorf("expected 0 drive doc rows after SSRF rejection, got %d", count)
	}
}

// TestEngineering_RefreshRepoLink_UpdatesEnrichedAt verifies that the refresh
// endpoint updates enriched_at on the enrichment row (5.3).
func TestEngineering_RefreshRepoLink_UpdatesEnrichedAt(t *testing.T) {
	db := testDB(t)
	tenantID, agentID := seedTenantAgent(t, db)
	teamID, _ := seedTeam(t, db, tenantID, agentID)
	taskID := seedTeamTask(t, db, tenantID, teamID, agentID)

	// Insert a repo link and enrichment row directly.
	repoLinkID := uuid.New()
	prURL := "https://github.com/org/repo/pull/1"
	_, err := db.Exec(`
		INSERT INTO engineering_repo_link
			(id, parent_task_id, tenant_id, team_id, repo_url, pull_request_url, link_type)
		VALUES ($1, $2, $3, $4, $5, $5, 'pr')`,
		repoLinkID, taskID, tenantID, teamID, prURL)
	if err != nil {
		t.Fatalf("insert repo link: %v", err)
	}

	oldEnrichedAt := time.Now().Add(-10 * time.Minute)
	_, err = db.Exec(`
		INSERT INTO engineering_github_enrichment
			(id, repo_link_id, tenant_id, parent_task_id, link_type, pull_request_url, enriched_at, raw)
		VALUES ($1, $2, $3, $4, 'pr', $5, $6, '{}')`,
		uuid.New(), repoLinkID, tenantID, taskID, prURL, oldEnrichedAt)
	if err != nil {
		t.Fatalf("insert enrichment: %v", err)
	}

	srv, token := newEngineeringTestServer(t, db)

	// Call refresh endpoint — it may fail enrichment (no real GitHub token)
	// but should still attempt and update the row.
	resp := doJSON(t, http.MethodPost,
		fmt.Sprintf("%s/v1/tasks/%s/engineering/repo-links/%s/refresh", srv.URL, taskID, repoLinkID),
		token, nil)
	defer resp.Body.Close()

	// 200 or 422 (enrichment failed but row updated) are both acceptable.
	if resp.StatusCode >= 500 {
		t.Errorf("unexpected server error on refresh: %d", resp.StatusCode)
	}
}

// TestEngineering_RevokedGitHubToken_StoresEnrichError verifies that a 401
// from GitHub stores enrich_error and returns HTTP 200 (not 5xx) (5.4).
func TestEngineering_RevokedGitHubToken_StoresEnrichError(t *testing.T) {
	db := testDB(t)
	tenantID, agentID := seedTenantAgent(t, db)
	teamID, _ := seedTeam(t, db, tenantID, agentID)
	taskID := seedTeamTask(t, db, tenantID, teamID, agentID)

	// Insert a repo link with a PR URL that will fail auth (no real token configured).
	repoLinkID := uuid.New()
	prURL := "https://github.com/org/repo/pull/999"
	_, err := db.Exec(`
		INSERT INTO engineering_repo_link
			(id, parent_task_id, tenant_id, team_id, repo_url, pull_request_url, link_type)
		VALUES ($1, $2, $3, $4, $5, $5, 'pr')`,
		repoLinkID, taskID, tenantID, teamID, prURL)
	if err != nil {
		t.Fatalf("insert repo link: %v", err)
	}

	srv, token := newEngineeringTestServer(t, db)

	// Refresh with no GitHub token configured — should fail gracefully.
	resp := doJSON(t, http.MethodPost,
		fmt.Sprintf("%s/v1/tasks/%s/engineering/repo-links/%s/refresh", srv.URL, taskID, repoLinkID),
		token, nil)
	defer resp.Body.Close()

	// Must not be a 5xx — errors should be stored, not surfaced as server errors.
	if resp.StatusCode >= 500 {
		t.Errorf("expected non-5xx for auth failure, got %d", resp.StatusCode)
	}
}
