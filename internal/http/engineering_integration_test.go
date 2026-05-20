//go:build integration

package http

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/nextlevelbuilder/goclaw/internal/bus"
	"github.com/nextlevelbuilder/goclaw/internal/engineering"
	"github.com/nextlevelbuilder/goclaw/internal/store"
	"github.com/nextlevelbuilder/goclaw/internal/store/pg"
)

const engineeringDefaultDSN = "postgres://postgres:test@localhost:5433/goclaw_test?sslmode=disable"

var (
	engineeringDBOnce sync.Once
	engineeringDB     *sql.DB
	engineeringDBErr  error
)

func engineeringTestDSN() string {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		dsn = engineeringDefaultDSN
	}
	return dsn
}

func engineeringTestDB(t *testing.T) *sql.DB {
	t.Helper()
	engineeringDBOnce.Do(func() {
		dsn := engineeringTestDSN()

		db, err := sql.Open("pgx", dsn)
		if err != nil {
			engineeringDBErr = err
			return
		}
		if err := db.Ping(); err != nil {
			engineeringDBErr = err
			return
		}

		migrationsURL := engineeringResolveMigrationsURL()
		if migrationsURL == "" {
			engineeringDBErr = fmt.Errorf("could not locate migrations directory")
			return
		}

		m, err := migrate.New(migrationsURL, dsn)
		if err != nil {
			engineeringDBErr = err
			return
		}
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			engineeringDBErr = err
			_, _ = m.Close()
			return
		}
		_, _ = m.Close()

		pg.InitSqlx(db)
		engineeringDB = db
	})
	if engineeringDBErr != nil {
		t.Skipf("test PG not available: %v", engineeringDBErr)
	}
	return engineeringDB
}

func engineeringResolveMigrationsURL() string {
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	for dir := wd; ; {
		candidate := filepath.Join(dir, "migrations")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return "file://" + candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func engineeringSeedTeamTask(t *testing.T, ctx context.Context, db *sql.DB, teams store.TeamStore, subject string) (tenantID, teamID, taskID uuid.UUID) {
	t.Helper()

	now := time.Now().UTC()
	tenantID = uuid.Must(uuid.NewV7())
	leadAgentID := uuid.Must(uuid.NewV7())
	leadAgentKey := "lead-" + leadAgentID.String()[:8]
	teamID = uuid.Must(uuid.NewV7())

	if _, err := db.ExecContext(ctx,
		`INSERT INTO tenants (id, name, slug, status, created_at, updated_at)
		 VALUES ($1, $2, $3, 'active', $4, $4)`,
		tenantID, "eng-tenant-"+tenantID.String()[:8], "eng"+tenantID.String()[:8], now,
	); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO agents (id, tenant_id, agent_key, agent_type, status, provider, model, owner_id)
		 VALUES ($1, $2, $3, 'predefined', 'active', 'test', 'test-model', 'test-owner')`,
		leadAgentID, tenantID, leadAgentKey,
	); err != nil {
		t.Fatalf("seed lead agent: %v", err)
	}

	teamCtx := store.WithTenantID(ctx, tenantID)
	team := &store.TeamData{
		BaseModel:   store.BaseModel{ID: teamID},
		Name:        "eng-team-" + teamID.String()[:8],
		LeadAgentID: leadAgentID,
		Status:      store.TeamStatusActive,
		CreatedBy:   "test-user",
	}
	if err := teams.CreateTeam(teamCtx, team); err != nil {
		t.Fatalf("CreateTeam: %v", err)
	}

	task := &store.TeamTaskData{
		BaseModel: store.BaseModel{ID: uuid.Must(uuid.NewV7())},
		TeamID:    teamID,
		TenantID:  tenantID,
		Subject:   subject,
		Status:    store.TeamTaskStatusPending,
	}
	if err := teams.CreateTask(teamCtx, task); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	taskID = task.ID

	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), `DELETE FROM engineering_subtask_status_history WHERE parent_task_id = $1`, taskID)
		_, _ = db.ExecContext(context.Background(), `DELETE FROM engineering_agent_activity WHERE parent_task_id = $1`, taskID)
		_, _ = db.ExecContext(context.Background(), `DELETE FROM engineering_progress_snapshot WHERE parent_task_id = $1`, taskID)
		_, _ = db.ExecContext(context.Background(), `DELETE FROM engineering_task_document WHERE parent_task_id = $1`, taskID)
		_, _ = db.ExecContext(context.Background(), `DELETE FROM engineering_task_comment WHERE parent_task_id = $1`, taskID)
		_, _ = db.ExecContext(context.Background(), `DELETE FROM engineering_repo_link WHERE parent_task_id = $1`, taskID)
		_, _ = db.ExecContext(context.Background(), `DELETE FROM engineering_subtask WHERE parent_task_id = $1`, taskID)
		_, _ = db.ExecContext(context.Background(), `DELETE FROM team_tasks WHERE tenant_id = $1`, tenantID)
		_, _ = db.ExecContext(context.Background(), `DELETE FROM agent_teams WHERE tenant_id = $1`, tenantID)
		_, _ = db.ExecContext(context.Background(), `DELETE FROM agents WHERE id = $1`, leadAgentID)
		_, _ = db.ExecContext(context.Background(), `DELETE FROM tenants WHERE id = $1`, tenantID)
	})

	return tenantID, teamID, taskID
}

func engineeringNewServer(t *testing.T, db *sql.DB) (*httptest.Server, store.TeamStore) {
	t.Helper()

	stores, err := pg.NewPGStores(store.StoreConfig{PostgresDSN: engineeringTestDSN()})
	if err != nil {
		t.Fatalf("NewPGStores: %v", err)
	}
	teamStore := stores.Teams
	if teamStore == nil {
		t.Fatal("NewPGStores returned nil Teams store")
	}
	InitTenantStore(stores.Tenants, bus.New())
	InitOwnerIDs(nil)
	t.Cleanup(func() {
		pkgTenantCache = nil
		InitOwnerIDs(nil)
		if stores.DB != nil {
			_ = stores.DB.Close()
		}
	})

	engStore := engineering.NewPGStore(db)
	h := NewEngineeringHandler(engStore, teamStore, bus.New())
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server, teamStore
}

func engineeringRequest(t *testing.T, client *http.Client, method, url string, body []byte, auth bool, tenantID uuid.UUID) *http.Response {
	t.Helper()
	var rdr *bytes.Reader
	if body == nil {
		rdr = bytes.NewReader(nil)
	} else {
		rdr = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, url, rdr)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	// "system" user is treated as owner by isHTTPOwnerID when ownerIDs is empty,
	// allowing the request to scope to any tenant via X-GoClaw-Tenant-Id.
	req.Header.Set("X-GoClaw-User-Id", "system")
	if tenantID != uuid.Nil {
		req.Header.Set("X-GoClaw-Tenant-Id", tenantID.String())
	}
	if auth {
		req.Header.Set("Authorization", "Bearer test-token")
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	return res
}

func TestEngineeringRoutes_AuthRequired(t *testing.T) {
	InitGatewayToken("test-token")
	t.Cleanup(func() { InitGatewayToken("") })

	server, _ := engineeringNewServer(t, engineeringTestDB(t))
	req, err := http.NewRequest(http.MethodGet, server.URL+"/v1/engineering/board", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusUnauthorized)
	}
}

func TestEngineeringRoutes_TaskRouteAuthRequired(t *testing.T) {
	InitGatewayToken("test-token")
	t.Cleanup(func() { InitGatewayToken("") })

	db := engineeringTestDB(t)
	server, teamsStore := engineeringNewServer(t, db)
	_, _, taskID := engineeringSeedTeamTask(t, context.Background(), db, teamsStore, "auth gate task")

	req, err := http.NewRequest(http.MethodPost, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/init", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	res, err := server.Client().Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", res.StatusCode, http.StatusUnauthorized)
	}
}

func TestEngineeringRoutes_TaskWorkflowRoutes(t *testing.T) {
	InitGatewayToken("test-token")
	t.Cleanup(func() { InitGatewayToken("") })

	db := engineeringTestDB(t)
	server, teamsStore := engineeringNewServer(t, db)
	tenantID, _, taskID := engineeringSeedTeamTask(t, context.Background(), db, teamsStore, "workflow task")
	engStore := engineering.NewPGStore(db)
	ctx := store.WithTenantID(context.Background(), tenantID)

	initRes := engineeringRequest(t, server.Client(), http.MethodPost, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/init", nil, true, tenantID)
	defer initRes.Body.Close()
	if initRes.StatusCode != http.StatusCreated {
		t.Fatalf("init status = %d, want %d", initRes.StatusCode, http.StatusCreated)
	}

	var initBody struct {
		Subtasks []engineering.EngineeringSubtask `json:"subtasks"`
		Count    int                              `json:"count"`
		Created  int                              `json:"created"`
	}
	if err := json.NewDecoder(initRes.Body).Decode(&initBody); err != nil {
		t.Fatalf("decode init response: %v", err)
	}
	if initBody.Count != 3 || initBody.Created != 3 || len(initBody.Subtasks) != 3 {
		t.Fatalf("init count = %d created = %d len = %d, want 3/3/3", initBody.Count, initBody.Created, len(initBody.Subtasks))
	}

	if err := engStore.InsertProgressSnapshot(ctx, &engineering.EngineeringProgressSnapshot{
		ParentTaskID:      taskID,
		ProgressPercent:   42,
		ProgressStep:      ptrString("implementation"),
		OpenSubtasks:      2,
		CompletedSubtasks: 1,
		BlockedSubtasks:   0,
		InReviewSubtasks:  0,
		CapturedAt:        time.Now().UTC(),
	}); err != nil {
		t.Fatalf("InsertProgressSnapshot: %v", err)
	}

	progressRes := engineeringRequest(t, server.Client(), http.MethodGet, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/progress", nil, true, tenantID)
	defer progressRes.Body.Close()
	if progressRes.StatusCode != http.StatusOK {
		t.Fatalf("progress status = %d, want %d", progressRes.StatusCode, http.StatusOK)
	}
	var progress engineering.EngineeringProgressSnapshot
	if err := json.NewDecoder(progressRes.Body).Decode(&progress); err != nil {
		t.Fatalf("decode progress response: %v", err)
	}
	if progress.ProgressPercent != 42 {
		t.Fatalf("progress percent = %d, want 42", progress.ProgressPercent)
	}

	listRes := engineeringRequest(t, server.Client(), http.MethodGet, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/subtasks", nil, true, tenantID)
	defer listRes.Body.Close()
	if listRes.StatusCode != http.StatusOK {
		t.Fatalf("list status = %d, want %d", listRes.StatusCode, http.StatusOK)
	}
	var listBody struct {
		Subtasks []engineering.EngineeringSubtask `json:"subtasks"`
		Count    int                              `json:"count"`
	}
	if err := json.NewDecoder(listRes.Body).Decode(&listBody); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if listBody.Count != 3 || len(listBody.Subtasks) != 3 {
		t.Fatalf("list count = %d len = %d, want 3/3", listBody.Count, len(listBody.Subtasks))
	}

	firstID := listBody.Subtasks[0].ID
	secondID := listBody.Subtasks[1].ID
	updatedTitle := "Updated PM Analysis"
	updateRes := engineeringRequest(t, server.Client(), http.MethodPatch, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/subtasks/"+firstID.String(), []byte(`{"title":"`+updatedTitle+`"}`), true, tenantID)
	defer updateRes.Body.Close()
	if updateRes.StatusCode != http.StatusOK {
		t.Fatalf("update status = %d, want %d", updateRes.StatusCode, http.StatusOK)
	}
	var updated engineering.EngineeringSubtask
	if err := json.NewDecoder(updateRes.Body).Decode(&updated); err != nil {
		t.Fatalf("decode update response: %v", err)
	}
	if updated.Title != updatedTitle {
		t.Fatalf("updated title = %q, want %q", updated.Title, updatedTitle)
	}

	deleteRes := engineeringRequest(t, server.Client(), http.MethodDelete, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/subtasks/"+secondID.String(), nil, true, tenantID)
	defer deleteRes.Body.Close()
	if deleteRes.StatusCode != http.StatusOK {
		t.Fatalf("delete status = %d, want %d", deleteRes.StatusCode, http.StatusOK)
	}

	listRes2 := engineeringRequest(t, server.Client(), http.MethodGet, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/subtasks", nil, true, tenantID)
	defer listRes2.Body.Close()
	if listRes2.StatusCode != http.StatusOK {
		t.Fatalf("list2 status = %d, want %d", listRes2.StatusCode, http.StatusOK)
	}
	if err := json.NewDecoder(listRes2.Body).Decode(&listBody); err != nil {
		t.Fatalf("decode list2 response: %v", err)
	}
	if listBody.Count != 2 || len(listBody.Subtasks) != 2 {
		t.Fatalf("list2 count = %d len = %d, want 2/2", listBody.Count, len(listBody.Subtasks))
	}

	boardRes := engineeringRequest(t, server.Client(), http.MethodGet, server.URL+"/v1/engineering/board", nil, true, tenantID)
	defer boardRes.Body.Close()
	if boardRes.StatusCode != http.StatusOK {
		t.Fatalf("board status = %d, want %d", boardRes.StatusCode, http.StatusOK)
	}
	var boardBody struct {
		Subtasks []engineering.EngineeringSubtask `json:"subtasks"`
		Count    int                              `json:"count"`
	}
	if err := json.NewDecoder(boardRes.Body).Decode(&boardBody); err != nil {
		t.Fatalf("decode board response: %v", err)
	}
	if boardBody.Count != 2 || len(boardBody.Subtasks) != 2 {
		t.Fatalf("board count = %d len = %d, want 2/2", boardBody.Count, len(boardBody.Subtasks))
	}

	globalSubtasksRes := engineeringRequest(t, server.Client(), http.MethodGet, server.URL+"/v1/engineering/subtasks?parentTaskId="+taskID.String(), nil, true, tenantID)
	defer globalSubtasksRes.Body.Close()
	if globalSubtasksRes.StatusCode != http.StatusOK {
		t.Fatalf("global subtasks status = %d, want %d", globalSubtasksRes.StatusCode, http.StatusOK)
	}
	if err := json.NewDecoder(globalSubtasksRes.Body).Decode(&listBody); err != nil {
		t.Fatalf("decode global subtasks response: %v", err)
	}
	if listBody.Count != 2 || len(listBody.Subtasks) != 2 {
		t.Fatalf("global subtasks count = %d len = %d, want 2/2", listBody.Count, len(listBody.Subtasks))
	}

	globalActivityRes := engineeringRequest(t, server.Client(), http.MethodGet, server.URL+"/v1/engineering/activity?parentTaskId="+taskID.String(), nil, true, tenantID)
	defer globalActivityRes.Body.Close()
	if globalActivityRes.StatusCode != http.StatusOK {
		t.Fatalf("global activity status = %d, want %d", globalActivityRes.StatusCode, http.StatusOK)
	}
	var activityBody struct {
		Activity []engineering.EngineeringActivity `json:"activity"`
		Count    int                               `json:"count"`
	}
	if err := json.NewDecoder(globalActivityRes.Body).Decode(&activityBody); err != nil {
		t.Fatalf("decode global activity response: %v", err)
	}
	if activityBody.Count != 4 || len(activityBody.Activity) != 4 {
		t.Fatalf("global activity count = %d len = %d, want 4/4", activityBody.Count, len(activityBody.Activity))
	}
}

func TestEngineeringRoutes_ContentRoutes(t *testing.T) {
	InitGatewayToken("test-token")
	t.Cleanup(func() { InitGatewayToken("") })

	db := engineeringTestDB(t)
	server, teamsStore := engineeringNewServer(t, db)
	tenantID, _, taskID := engineeringSeedTeamTask(t, context.Background(), db, teamsStore, "content task")
	ctx := store.WithTenantID(context.Background(), tenantID)
	_ = ctx

	docRes := engineeringRequest(t, server.Client(), http.MethodGet, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/documents", nil, true, tenantID)
	defer docRes.Body.Close()
	if docRes.StatusCode != http.StatusOK {
		t.Fatalf("documents list status = %d, want %d", docRes.StatusCode, http.StatusOK)
	}
	var docList struct {
		Documents []engineering.EngineeringDocument `json:"documents"`
		Count     int                               `json:"count"`
	}
	if err := json.NewDecoder(docRes.Body).Decode(&docList); err != nil {
		t.Fatalf("decode documents list: %v", err)
	}
	if docList.Count != 0 || len(docList.Documents) != 0 {
		t.Fatalf("initial documents count = %d len = %d, want 0/0", docList.Count, len(docList.Documents))
	}

	upsertBody := []byte(`{"docType":"architecture_plan","title":"Architecture Plan","contentMarkdown":"# Plan"}`)
	upsertRes := engineeringRequest(t, server.Client(), http.MethodPost, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/documents", upsertBody, true, tenantID)
	defer upsertRes.Body.Close()
	if upsertRes.StatusCode != http.StatusOK {
		t.Fatalf("upsert status = %d, want %d", upsertRes.StatusCode, http.StatusOK)
	}
	var doc engineering.EngineeringDocument
	if err := json.NewDecoder(upsertRes.Body).Decode(&doc); err != nil {
		t.Fatalf("decode upsert document: %v", err)
	}
	if doc.ID == uuid.Nil {
		t.Fatal("upserted document id is nil")
	}

	getDocRes := engineeringRequest(t, server.Client(), http.MethodGet, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/documents/architecture_plan", nil, true, tenantID)
	defer getDocRes.Body.Close()
	if getDocRes.StatusCode != http.StatusOK {
		t.Fatalf("get document status = %d, want %d", getDocRes.StatusCode, http.StatusOK)
	}
	var gotDoc engineering.EngineeringDocument
	if err := json.NewDecoder(getDocRes.Body).Decode(&gotDoc); err != nil {
		t.Fatalf("decode get document: %v", err)
	}
	if gotDoc.ID != doc.ID {
		t.Fatalf("get doc id = %s, want %s", gotDoc.ID, doc.ID)
	}

	docListRes := engineeringRequest(t, server.Client(), http.MethodGet, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/documents", nil, true, tenantID)
	defer docListRes.Body.Close()
	if docListRes.StatusCode != http.StatusOK {
		t.Fatalf("documents list2 status = %d, want %d", docListRes.StatusCode, http.StatusOK)
	}
	if err := json.NewDecoder(docListRes.Body).Decode(&docList); err != nil {
		t.Fatalf("decode documents list2: %v", err)
	}
	if docList.Count != 1 || len(docList.Documents) != 1 {
		t.Fatalf("documents count = %d len = %d, want 1/1", docList.Count, len(docList.Documents))
	}

	commentsRes := engineeringRequest(t, server.Client(), http.MethodGet, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/comments", nil, true, tenantID)
	defer commentsRes.Body.Close()
	if commentsRes.StatusCode != http.StatusOK {
		t.Fatalf("comments list status = %d, want %d", commentsRes.StatusCode, http.StatusOK)
	}
	var commentsList struct {
		Comments []engineering.EngineeringComment `json:"comments"`
		Count    int                              `json:"count"`
	}
	if err := json.NewDecoder(commentsRes.Body).Decode(&commentsList); err != nil {
		t.Fatalf("decode comments list: %v", err)
	}
	if commentsList.Count != 0 || len(commentsList.Comments) != 0 {
		t.Fatalf("initial comments count = %d len = %d, want 0/0", commentsList.Count, len(commentsList.Comments))
	}

	commentBody := []byte(`{"commentType":"GENERAL","body":"Looks good"}`)
	commentRes := engineeringRequest(t, server.Client(), http.MethodPost, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/comments", commentBody, true, tenantID)
	defer commentRes.Body.Close()
	if commentRes.StatusCode != http.StatusCreated {
		t.Fatalf("comment create status = %d, want %d", commentRes.StatusCode, http.StatusCreated)
	}
	var comment engineering.EngineeringComment
	if err := json.NewDecoder(commentRes.Body).Decode(&comment); err != nil {
		t.Fatalf("decode comment create: %v", err)
	}
	if comment.ID == uuid.Nil {
		t.Fatal("created comment id is nil")
	}

	commentsRes2 := engineeringRequest(t, server.Client(), http.MethodGet, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/comments", nil, true, tenantID)
	defer commentsRes2.Body.Close()
	if commentsRes2.StatusCode != http.StatusOK {
		t.Fatalf("comments list2 status = %d, want %d", commentsRes2.StatusCode, http.StatusOK)
	}
	if err := json.NewDecoder(commentsRes2.Body).Decode(&commentsList); err != nil {
		t.Fatalf("decode comments list2: %v", err)
	}
	if commentsList.Count != 1 || len(commentsList.Comments) != 1 {
		t.Fatalf("comments count = %d len = %d, want 1/1", commentsList.Count, len(commentsList.Comments))
	}

	repoListRes := engineeringRequest(t, server.Client(), http.MethodGet, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/repo-links", nil, true, tenantID)
	defer repoListRes.Body.Close()
	if repoListRes.StatusCode != http.StatusOK {
		t.Fatalf("repo links list status = %d, want %d", repoListRes.StatusCode, http.StatusOK)
	}
	var repoList struct {
		RepoLinks []engineering.EngineeringRepoLink `json:"repoLinks"`
		Count     int                               `json:"count"`
	}
	if err := json.NewDecoder(repoListRes.Body).Decode(&repoList); err != nil {
		t.Fatalf("decode repo list: %v", err)
	}
	if repoList.Count != 0 || len(repoList.RepoLinks) != 0 {
		t.Fatalf("initial repo links count = %d len = %d, want 0/0", repoList.Count, len(repoList.RepoLinks))
	}

	repoURL := "https://github.com/example/repo"
	repoAddBody := []byte(`{"repoURL":"` + repoURL + `","linkType":"repo","isPrimary":true}`)
	repoAddRes := engineeringRequest(t, server.Client(), http.MethodPost, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/repo-links", repoAddBody, true, tenantID)
	defer repoAddRes.Body.Close()
	if repoAddRes.StatusCode != http.StatusCreated {
		t.Fatalf("repo add status = %d, want %d", repoAddRes.StatusCode, http.StatusCreated)
	}
	var repo engineering.EngineeringRepoLink
	if err := json.NewDecoder(repoAddRes.Body).Decode(&repo); err != nil {
		t.Fatalf("decode repo add: %v", err)
	}
	if repo.ID == uuid.Nil {
		t.Fatal("created repo link id is nil")
	}

	repoUpdateBody := []byte(`{"repoName":"example","branchName":"main","isPrimary":false}`)
	repoUpdateRes := engineeringRequest(t, server.Client(), http.MethodPatch, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/repo-links/"+repo.ID.String(), repoUpdateBody, true, tenantID)
	defer repoUpdateRes.Body.Close()
	if repoUpdateRes.StatusCode != http.StatusOK {
		t.Fatalf("repo update status = %d, want %d", repoUpdateRes.StatusCode, http.StatusOK)
	}
	var repoUpdated engineering.EngineeringRepoLink
	if err := json.NewDecoder(repoUpdateRes.Body).Decode(&repoUpdated); err != nil {
		t.Fatalf("decode repo update: %v", err)
	}
	if repoUpdated.BranchName == nil || *repoUpdated.BranchName != "main" {
		t.Fatalf("branch name not updated: %#v", repoUpdated.BranchName)
	}

	repoDeleteRes := engineeringRequest(t, server.Client(), http.MethodDelete, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/repo-links/"+repo.ID.String(), nil, true, tenantID)
	defer repoDeleteRes.Body.Close()
	if repoDeleteRes.StatusCode != http.StatusOK {
		t.Fatalf("repo delete status = %d, want %d", repoDeleteRes.StatusCode, http.StatusOK)
	}

	repoListRes2 := engineeringRequest(t, server.Client(), http.MethodGet, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/repo-links", nil, true, tenantID)
	defer repoListRes2.Body.Close()
	if repoListRes2.StatusCode != http.StatusOK {
		t.Fatalf("repo links list2 status = %d, want %d", repoListRes2.StatusCode, http.StatusOK)
	}
	if err := json.NewDecoder(repoListRes2.Body).Decode(&repoList); err != nil {
		t.Fatalf("decode repo list2: %v", err)
	}
	if repoList.Count != 0 || len(repoList.RepoLinks) != 0 {
		t.Fatalf("repo links final count = %d len = %d, want 0/0", repoList.Count, len(repoList.RepoLinks))
	}
}

func ptrString(s string) *string { return &s }

func TestEngineeringRoutes_CreateAndGetSubtask(t *testing.T) {
	InitGatewayToken("test-token")
	t.Cleanup(func() { InitGatewayToken("") })

	db := engineeringTestDB(t)
	server, teamsStore := engineeringNewServer(t, db)
	tenantID, _, taskID := engineeringSeedTeamTask(t, context.Background(), db, teamsStore, "create subtask task")

	createBody := []byte(`{"subtaskType":"implementation","title":"Build route"}`)
	resp := engineeringRequest(t, server.Client(), http.MethodPost, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/subtasks", createBody, true, tenantID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	var created engineering.EngineeringSubtask
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.ID == uuid.Nil {
		t.Fatal("created subtask id is nil")
	}

	getResp := engineeringRequest(t, server.Client(), http.MethodGet, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/subtasks/"+created.ID.String(), nil, true, tenantID)
	defer getResp.Body.Close()
	if getResp.StatusCode != http.StatusOK {
		t.Fatalf("get status = %d, want %d", getResp.StatusCode, http.StatusOK)
	}

	var got engineering.EngineeringSubtask
	if err := json.NewDecoder(getResp.Body).Decode(&got); err != nil {
		t.Fatalf("decode get response: %v", err)
	}
	if got.ID != created.ID {
		t.Fatalf("get id = %s, want %s", got.ID, created.ID)
	}
}

func TestEngineeringRoutes_ErrorMapping(t *testing.T) {
	InitGatewayToken("test-token")
	t.Cleanup(func() { InitGatewayToken("") })

	db := engineeringTestDB(t)
	server, teamsStore := engineeringNewServer(t, db)
	tenantID, _, taskID := engineeringSeedTeamTask(t, context.Background(), db, teamsStore, "invalid transition task")

	createBody := []byte(`{"subtaskType":"implementation","title":"Invalid transition"}`)
	resp := engineeringRequest(t, server.Client(), http.MethodPost, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/subtasks", createBody, true, tenantID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	var created engineering.EngineeringSubtask
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}

	patchBody := []byte(`{"toStatus":"COMPLETED"}`)
	patchRes := engineeringRequest(t, server.Client(), http.MethodPatch, server.URL+"/v1/tasks/"+taskID.String()+"/engineering/subtasks/"+created.ID.String()+"/status", patchBody, true, tenantID)
	defer patchRes.Body.Close()
	if patchRes.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("patch status = %d, want %d", patchRes.StatusCode, http.StatusUnprocessableEntity)
	}
}
