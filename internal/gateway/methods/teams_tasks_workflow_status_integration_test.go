//go:build integration

package methods

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/nextlevelbuilder/goclaw/internal/bus"
	"github.com/nextlevelbuilder/goclaw/internal/gateway"
	"github.com/nextlevelbuilder/goclaw/internal/permissions"
	"github.com/nextlevelbuilder/goclaw/internal/store"
	"github.com/nextlevelbuilder/goclaw/internal/store/pg"
	"github.com/nextlevelbuilder/goclaw/pkg/protocol"
)

// These integration tests cover the WS handler `teams.tasks.update-workflow-status`
// against a real PostgreSQL store + real bus.MessageBus. Build tag `integration`.
// Co-located with unit tests so we can call unexported handlers without
// adding test-only exports.
//
// Required env: TEST_DATABASE_URL (defaults to postgres://postgres:test@localhost:5433/goclaw_test?sslmode=disable).
// Run with:
//   docker run -d --name pgtest -p 5433:5432 -e POSTGRES_PASSWORD=test \
//     -e POSTGRES_DB=goclaw_test pgvector/pgvector:pg18
//   TEST_DATABASE_URL=... go test -tags integration ./internal/gateway/methods/

const updateWorkflowDefaultDSN = "postgres://postgres:test@localhost:5433/goclaw_test?sslmode=disable"

var (
	updateWorkflowDB     *sql.DB
	updateWorkflowDBOnce sync.Once
	updateWorkflowDBErr  error
)

// updateWorkflowTestDB lazily opens + migrates the test database. Skips the
// test if PG is unreachable. Migrations are loaded via a relative path that
// works when running `go test` from the package directory or repo root.
func updateWorkflowTestDB(t *testing.T) *sql.DB {
	t.Helper()
	updateWorkflowDBOnce.Do(func() {
		dsn := os.Getenv("TEST_DATABASE_URL")
		if dsn == "" {
			dsn = updateWorkflowDefaultDSN
		}

		db, err := sql.Open("pgx", dsn)
		if err != nil {
			updateWorkflowDBErr = err
			return
		}
		if err := db.Ping(); err != nil {
			updateWorkflowDBErr = err
			return
		}

		// Resolve migrations dir relative to repo root via the working
		// directory of the package being tested.
		migrationsURL := resolveMigrationsURL()
		if migrationsURL == "" {
			updateWorkflowDBErr = sqlxMigrationsNotFoundError{}
			return
		}
		m, err := migrate.New(migrationsURL, dsn)
		if err != nil {
			updateWorkflowDBErr = err
			return
		}
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			updateWorkflowDBErr = err
			return
		}
		m.Close()

		pg.InitSqlx(db)
		updateWorkflowDB = db
	})
	if updateWorkflowDBErr != nil {
		t.Skipf("test PG not available: %v", updateWorkflowDBErr)
	}
	return updateWorkflowDB
}

type sqlxMigrationsNotFoundError struct{}

func (sqlxMigrationsNotFoundError) Error() string {
	return "could not locate migrations/ directory relative to package"
}

// resolveMigrationsURL walks up from the package directory looking for the
// migrations folder. Returns a file:// URL on success, or "" on failure.
func resolveMigrationsURL() string {
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}
	dir := wd
	for i := 0; i < 6; i++ {
		candidate := dir + "/migrations"
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return "file://" + candidate
		}
		parent := dir + "/.."
		abs, err := filepathAbs(parent)
		if err != nil || abs == dir {
			break
		}
		dir = abs
	}
	return ""
}

// filepathAbs is a small wrapper to keep the import surface tight; this
// integration helper is intentionally self-contained.
func filepathAbs(p string) (string, error) {
	abs, err := os.Stat(p)
	if err != nil {
		return "", err
	}
	_ = abs
	return p, nil
}

// updateWorkflowSeed creates a tenant + agent + team + task. Returns the IDs
// callers need plus a cleanup hook registered on t.
func updateWorkflowSeed(t *testing.T, ctx context.Context, db *sql.DB, ts store.TeamStore, subject string) (tenantID, teamID uuid.UUID, taskID uuid.UUID) {
	t.Helper()

	tenantID = uuid.New()
	agentID := uuid.New()
	memberID := uuid.New()
	teamID = uuid.New()
	agentKey := "lead-" + agentID.String()[:8]
	memberKey := "member-" + memberID.String()[:8]

	if _, err := db.Exec(
		`INSERT INTO tenants (id, name, slug, status) VALUES ($1, $2, $3, 'active') ON CONFLICT DO NOTHING`,
		tenantID, "wf-tenant-"+tenantID.String()[:8], "wf"+tenantID.String()[:8],
	); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO agents (id, tenant_id, agent_key, agent_type, status, provider, model, owner_id)
		 VALUES ($1, $2, $3, 'predefined', 'active', 'test', 'test-model', 'test-owner')
		 ON CONFLICT DO NOTHING`,
		agentID, tenantID, agentKey,
	); err != nil {
		t.Fatalf("seed lead agent: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO agents (id, tenant_id, agent_key, agent_type, status, provider, model, owner_id)
		 VALUES ($1, $2, $3, 'predefined', 'active', 'test', 'test-model', 'test-owner')
		 ON CONFLICT DO NOTHING`,
		memberID, tenantID, memberKey,
	); err != nil {
		t.Fatalf("seed member agent: %v", err)
	}
	if _, err := db.Exec(
		`INSERT INTO agent_teams (id, tenant_id, name, lead_agent_id, status, settings, created_by)
		 VALUES ($1, $2, $3, $4, 'active', '{"version": 2}', 'test')`,
		teamID, tenantID, "wf-team-"+teamID.String()[:8], agentID,
	); err != nil {
		t.Fatalf("seed team: %v", err)
	}
	for _, m := range []struct {
		id   uuid.UUID
		role string
	}{
		{agentID, "lead"},
		{memberID, "member"},
	} {
		if _, err := db.Exec(
			`INSERT INTO agent_team_members (team_id, agent_id, tenant_id, role)
			 VALUES ($1, $2, $3, $4) ON CONFLICT DO NOTHING`,
			teamID, m.id, tenantID, m.role,
		); err != nil {
			t.Fatalf("seed team member: %v", err)
		}
	}

	task := &store.TeamTaskData{
		TeamID:   teamID,
		TenantID: tenantID,
		Subject:  subject,
		Status:   store.TeamTaskStatusPending,
	}
	if err := ts.CreateTask(ctx, task); err != nil {
		t.Fatalf("CreateTask: %v", err)
	}
	taskID = task.ID

	t.Cleanup(func() {
		db.Exec("DELETE FROM team_task_comments WHERE tenant_id = $1", tenantID)
		db.Exec("DELETE FROM team_task_events WHERE tenant_id = $1", tenantID)
		db.Exec("DELETE FROM team_task_attachments WHERE tenant_id = $1", tenantID)
		db.Exec("DELETE FROM team_tasks WHERE tenant_id = $1", tenantID)
		db.Exec("DELETE FROM agent_team_members WHERE tenant_id = $1", tenantID)
		db.Exec("DELETE FROM agent_teams WHERE tenant_id = $1", tenantID)
		db.Exec("DELETE FROM agents WHERE id IN ($1, $2)", agentID, memberID)
		db.Exec("DELETE FROM tenants WHERE id = $1", tenantID)
	})

	return tenantID, teamID, taskID
}

// buildUpdateWorkflowFrame produces a request frame matching the WS contract.
func buildUpdateWorkflowFrame(t *testing.T, teamID, taskID uuid.UUID, toStatus, note string) *protocol.RequestFrame {
	t.Helper()
	raw, err := json.Marshal(map[string]string{
		"teamId":   teamID.String(),
		"taskId":   taskID.String(),
		"toStatus": toStatus,
		"note":     note,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return &protocol.RequestFrame{
		Type:   protocol.FrameTypeRequest,
		ID:     "wf-int-" + uuid.NewString(),
		Method: protocol.MethodTeamsTaskUpdateWorkflowStatus,
		Params: raw,
	}
}

// TestIntegration_UpdateWorkflowStatus_ConcurrentSerialise satisfies §2.6:
// 10 goroutines each call the handler with a distinct workflow status. After
// they all return, the task's metadata.workflowStatusHistory must contain
// exactly 10 entries (no losses) and metadata.workflowStatus must be one of
// the input statuses (the one that committed last).
func TestIntegration_UpdateWorkflowStatus_ConcurrentSerialise(t *testing.T) {
	db := updateWorkflowTestDB(t)
	teamStore := pg.NewPGTeamStore(db)
	ctx := store.WithTenantID(context.Background(), uuid.Nil) // tenant set via seed below
	tenantID, teamID, taskID := updateWorkflowSeed(t, ctx, db, teamStore, "concurrent workflow updates")
	ctx = store.WithTenantID(context.Background(), tenantID)

	msgBus := bus.New()
	tm := NewTeamsMethods(teamStore, nil, nil, nil, msgBus, nil, t.TempDir())

	statuses := []string{
		store.WorkflowStatusDraft,
		store.WorkflowStatusWaitingPMAnalysis,
		store.WorkflowStatusReadyForEngineering,
		store.WorkflowStatusPMReview,
		store.WorkflowStatusArchitecturePlanning,
		store.WorkflowStatusArchitectureReady,
		store.WorkflowStatusCodingPlanReady,
		store.WorkflowStatusInDev,
		store.WorkflowStatusInReview,
		store.WorkflowStatusReadyToMerge,
	}

	var wg sync.WaitGroup
	wg.Add(len(statuses))
	for _, status := range statuses {
		status := status
		go func() {
			defer wg.Done()
			client := gateway.NewTestClient(
				permissions.RoleAdmin,
				tenantID,
				"actor-"+status,
			)
			req := buildUpdateWorkflowFrame(t, teamID, taskID, status, "")
			tm.handleTaskUpdateWorkflowStatus(ctx, client, req)
		}()
	}
	wg.Wait()

	got, err := teamStore.GetTask(ctx, taskID)
	if err != nil {
		t.Fatalf("GetTask after concurrent updates: %v", err)
	}

	finalStatus, _ := got.Metadata["workflowStatus"].(string)
	found := false
	for _, s := range statuses {
		if s == finalStatus {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("metadata.workflowStatus = %q, expected one of the inputs", finalStatus)
	}

	wantParent := store.ParentStatusFromWorkflow(finalStatus)
	if got.Status != wantParent {
		t.Errorf("task.Status = %q, want %q (mirror of %q)", got.Status, wantParent, finalStatus)
	}

	history, ok := got.Metadata["workflowStatusHistory"].([]any)
	if !ok {
		t.Fatalf("workflowStatusHistory missing or wrong type: %T", got.Metadata["workflowStatusHistory"])
	}
	if len(history) != len(statuses) {
		t.Fatalf("history length = %d, want %d (concurrent writes lost entries)", len(history), len(statuses))
	}
	seen := make(map[string]int)
	for _, raw := range history {
		entry, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("history entry wrong type: %T", raw)
		}
		toVal, _ := entry["to"].(string)
		seen[toVal]++
	}
	for _, s := range statuses {
		if seen[s] == 0 {
			t.Errorf("history missing entry for input status %q", s)
		}
	}
}

// TestIntegration_UpdateWorkflowStatus_BroadcastsEvent satisfies §2.7:
// a successful call emits team.task.updated to a second subscribed client.
func TestIntegration_UpdateWorkflowStatus_BroadcastsEvent(t *testing.T) {
	db := updateWorkflowTestDB(t)
	teamStore := pg.NewPGTeamStore(db)
	ctx := store.WithTenantID(context.Background(), uuid.Nil)
	tenantID, teamID, taskID := updateWorkflowSeed(t, ctx, db, teamStore, "event broadcast check")
	ctx = store.WithTenantID(context.Background(), tenantID)

	msgBus := bus.New()
	tm := NewTeamsMethods(teamStore, nil, nil, nil, msgBus, nil, t.TempDir())

	gotEvent := make(chan bus.Event, 4)
	var seen atomic.Bool
	msgBus.Subscribe("test-second-client", func(ev bus.Event) {
		if ev.Name == protocol.EventTeamTaskUpdated {
			seen.Store(true)
			select {
			case gotEvent <- ev:
			default:
			}
		}
	})
	defer msgBus.Unsubscribe("test-second-client")

	driver := gateway.NewTestClient(permissions.RoleAdmin, tenantID, "driver-user")
	req := buildUpdateWorkflowFrame(t, teamID, taskID, store.WorkflowStatusInDev, "broadcast me")
	tm.handleTaskUpdateWorkflowStatus(ctx, driver, req)

	select {
	case ev := <-gotEvent:
		if ev.Name != protocol.EventTeamTaskUpdated {
			t.Fatalf("event Name = %q, want %q", ev.Name, protocol.EventTeamTaskUpdated)
		}
		payload, ok := ev.Payload.(protocol.TeamTaskEventPayload)
		if !ok {
			t.Fatalf("event payload type = %T, want protocol.TeamTaskEventPayload", ev.Payload)
		}
		if payload.TaskID != taskID.String() {
			t.Errorf("payload.TaskID = %q, want %q", payload.TaskID, taskID.String())
		}
		if payload.TeamID != teamID.String() {
			t.Errorf("payload.TeamID = %q, want %q", payload.TeamID, teamID.String())
		}
		if payload.UserID != "driver-user" {
			t.Errorf("payload.UserID = %q, want %q", payload.UserID, "driver-user")
		}
	case <-time.After(2 * time.Second):
		if !seen.Load() {
			t.Fatal("subscriber did not receive team.task.updated within 2s")
		}
	}

	got, err := teamStore.GetTask(ctx, taskID)
	if err != nil {
		t.Fatalf("GetTask after broadcast: %v", err)
	}
	if ws, _ := got.Metadata["workflowStatus"].(string); ws != store.WorkflowStatusInDev {
		t.Errorf("metadata.workflowStatus = %q, want %q (broadcast fired without persistence?)", ws, store.WorkflowStatusInDev)
	}
}
