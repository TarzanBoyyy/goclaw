package methods

import (
	"context"
	"encoding/json"
	"maps"
	"sync"
	"testing"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/bus"
	"github.com/nextlevelbuilder/goclaw/internal/gateway"
	"github.com/nextlevelbuilder/goclaw/internal/permissions"
	"github.com/nextlevelbuilder/goclaw/internal/store"
	"github.com/nextlevelbuilder/goclaw/pkg/protocol"
)

// Tests in this file cover the WS handler `teams.tasks.update-workflow-status`
// at the dispatch level — validation gate (§2.1) and IDOR / cross-team gate
// (§2.5). They use a stub TeamStore that records UpdateTask calls; the test
// client's send channel is nil, so responses are silently dropped (existing
// project pattern, see api_keys_tenant_guard_test.go). Assertions are made on
// observable side effects (no UpdateTask call when the gate rejects).

// stubWorkflowTeamStore embeds the full TeamStore interface so it compiles even
// though we only implement the two methods the handler reaches. Calling any
// other method on this stub panics with a nil-method dereference, which is the
// signal we want for "the handler called something it shouldn't".
type stubWorkflowTeamStore struct {
	store.TeamStore

	mu          sync.Mutex
	task        *store.TeamTaskData
	updateCalls []map[string]any
	getErr      error
	comments    []*store.TeamTaskCommentData
}

func (s *stubWorkflowTeamStore) GetTask(_ context.Context, _ uuid.UUID) (*store.TeamTaskData, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.getErr != nil {
		return nil, s.getErr
	}
	if s.task == nil {
		return nil, store.ErrTaskNotFound
	}
	// Return a deep copy so handler mutations cannot leak into the stub state
	// before persistence — replicates real-store fetch semantics.
	cloned := *s.task
	if s.task.Metadata != nil {
		cloned.Metadata = cloneMetadata(s.task.Metadata)
	}
	return &cloned, nil
}

func (s *stubWorkflowTeamStore) UpdateTask(_ context.Context, _ uuid.UUID, updates map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.updateCalls = append(s.updateCalls, updates)
	return nil
}

func (s *stubWorkflowTeamStore) AddTaskComment(_ context.Context, comment *store.TeamTaskCommentData) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.comments = append(s.comments, comment)
	return nil
}

func (s *stubWorkflowTeamStore) updateCallCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.updateCalls)
}

// cloneMetadata performs a shallow copy sufficient for our test assertions —
// values are only read, never deeply mutated.
func cloneMetadata(m map[string]any) map[string]any {
	out := make(map[string]any, len(m))
	maps.Copy(out, m)
	return out
}

func buildUpdateWorkflowReq(t *testing.T, params updateWorkflowStatusParams) *protocol.RequestFrame {
	t.Helper()
	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params: %v", err)
	}
	return &protocol.RequestFrame{
		Type:   protocol.FrameTypeRequest,
		ID:     "wf-req-1",
		Method: protocol.MethodTeamsTaskUpdateWorkflowStatus,
		Params: raw,
	}
}

func buildTaskCommentReq(t *testing.T, params taskCommentParams) *protocol.RequestFrame {
	t.Helper()
	raw, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params: %v", err)
	}
	return &protocol.RequestFrame{
		Type:   protocol.FrameTypeRequest,
		ID:     "comment-req-1",
		Method: protocol.MethodTeamsTaskComment,
		Params: raw,
	}
}

func TestHandleTaskComment_BroadcastsTenantScopedEvent(t *testing.T) {
	teamID := uuid.New()
	taskID := uuid.New()
	tenantID := uuid.New()

	stub := &stubWorkflowTeamStore{
		task: &store.TeamTaskData{
			BaseModel:  store.BaseModel{ID: taskID},
			TeamID:     teamID,
			TenantID:   tenantID,
			Subject:    "tenant scoped comment event",
			TaskNumber: 42,
		},
	}
	msgBus := bus.New()
	var got bus.Event
	msgBus.Subscribe("test", func(event bus.Event) {
		got = event
	})
	m := &TeamsMethods{teamStore: stub, msgBus: msgBus}
	client := gateway.NewTestClient(permissions.RoleAdmin, tenantID, "user-1")
	ctx := store.WithTenantID(context.Background(), tenantID)

	req := buildTaskCommentReq(t, taskCommentParams{
		TeamID:  teamID.String(),
		TaskID:  taskID.String(),
		Content: "hello",
	})

	m.handleTaskComment(ctx, client, req)

	if got.Name != protocol.EventTeamTaskCommented {
		t.Fatalf("broadcast event = %q, want %q", got.Name, protocol.EventTeamTaskCommented)
	}
	if got.TenantID != tenantID {
		t.Fatalf("broadcast TenantID = %v, want %v", got.TenantID, tenantID)
	}
}

// TestHandleUpdateWorkflowStatus_InvalidStatus_NoWrite covers spec §2.1:
// invalid `to_status` rejected at validation gate; the target task is not
// modified. The original spec text references `protocol.ErrValidation`, which
// does not exist in pkg/protocol/errors.go — the handler returns
// `protocol.ErrInvalidRequest`. This test pins the actual behaviour;
// tasks.md note 17.1 should record the divergence.
func TestHandleUpdateWorkflowStatus_InvalidStatus_NoWrite(t *testing.T) {
	teamID := uuid.New()
	taskID := uuid.New()
	tenantID := uuid.New()

	stub := &stubWorkflowTeamStore{
		task: &store.TeamTaskData{
			BaseModel: store.BaseModel{ID: taskID},
			TeamID:    teamID,
			Status:    store.TeamTaskStatusPending,
			Metadata: map[string]any{
				"workflowStatus": store.WorkflowStatusDraft,
			},
		},
	}
	m := &TeamsMethods{teamStore: stub}
	client := gateway.NewTestClient(permissions.RoleAdmin, tenantID, "user-1")

	req := buildUpdateWorkflowReq(t, updateWorkflowStatusParams{
		TeamID:   teamID.String(),
		TaskID:   taskID.String(),
		ToStatus: "NOT_A_REAL_STATUS",
	})

	m.handleTaskUpdateWorkflowStatus(context.Background(), client, req)

	if got := stub.updateCallCount(); got != 0 {
		t.Fatalf("UpdateTask must NOT be called for invalid status; got %d calls", got)
	}
	// Side-effect: stored task metadata still reflects the pre-call substatus.
	if got := stub.task.Metadata["workflowStatus"]; got != store.WorkflowStatusDraft {
		t.Fatalf("task metadata mutated despite validation failure: workflowStatus=%v", got)
	}
	if stub.task.Status != store.TeamTaskStatusPending {
		t.Fatalf("task.Status mutated despite validation failure: %q", stub.task.Status)
	}
}

// TestHandleUpdateWorkflowStatus_InvalidTeamID_NoWrite covers an adjacent
// validation: a malformed UUID for teamID is rejected before any store reach.
func TestHandleUpdateWorkflowStatus_InvalidTeamID_NoWrite(t *testing.T) {
	stub := &stubWorkflowTeamStore{}
	m := &TeamsMethods{teamStore: stub}
	client := gateway.NewTestClient(permissions.RoleAdmin, uuid.New(), "user-1")

	req := buildUpdateWorkflowReq(t, updateWorkflowStatusParams{
		TeamID:   "not-a-uuid",
		TaskID:   uuid.New().String(),
		ToStatus: store.WorkflowStatusInDev,
	})

	m.handleTaskUpdateWorkflowStatus(context.Background(), client, req)

	if got := stub.updateCallCount(); got != 0 {
		t.Fatalf("UpdateTask must NOT be called for malformed teamID; got %d calls", got)
	}
}

// TestHandleUpdateWorkflowStatus_CrossTeam_NoWrite covers spec §2.5:
// a request whose `team_id` does not match the loaded task's `TeamID` is
// blocked. The handler returns `ErrNotFound` (existence-hiding IDOR pattern,
// not `ErrForbidden` as the spec wording loosely suggests). The observable
// guarantee — the cross-team write is rejected and never reaches the store —
// is what this test pins. Note: in this codebase tenant isolation is enforced
// upstream (router scope guards + store-level WHERE tenant_id), so the
// handler-level cross-team check is the closest analogue at unit-test scope.
func TestHandleUpdateWorkflowStatus_CrossTeam_NoWrite(t *testing.T) {
	taskOwnerTeam := uuid.New()
	attackerTeam := uuid.New()
	taskID := uuid.New()
	tenantID := uuid.New()

	originalMetadata := map[string]any{
		"workflowStatus": store.WorkflowStatusInDev,
		"workflowStatusHistory": []any{
			map[string]any{
				"from":  "",
				"to":    store.WorkflowStatusInDev,
				"actor": "owner-1",
				"at":    "2026-05-01T00:00:00Z",
			},
		},
	}
	stub := &stubWorkflowTeamStore{
		task: &store.TeamTaskData{
			BaseModel: store.BaseModel{ID: taskID},
			TeamID:    taskOwnerTeam,
			Status:    store.TeamTaskStatusInProgress,
			Metadata:  cloneMetadata(originalMetadata),
		},
	}
	m := &TeamsMethods{teamStore: stub}
	client := gateway.NewTestClient(permissions.RoleAdmin, tenantID, "attacker-1")

	req := buildUpdateWorkflowReq(t, updateWorkflowStatusParams{
		TeamID:   attackerTeam.String(),
		TaskID:   taskID.String(),
		ToStatus: store.WorkflowStatusBlockedTechnical,
	})

	m.handleTaskUpdateWorkflowStatus(context.Background(), client, req)

	if got := stub.updateCallCount(); got != 0 {
		t.Fatalf("UpdateTask must NOT be called for cross-team request; got %d calls", got)
	}
	if got := stub.task.Metadata["workflowStatus"]; got != store.WorkflowStatusInDev {
		t.Fatalf("task metadata mutated by cross-team request: workflowStatus=%v", got)
	}
	if stub.task.Status != store.TeamTaskStatusInProgress {
		t.Fatalf("task.Status mutated by cross-team request: %q", stub.task.Status)
	}
	// Confirm history is intact (no rogue append).
	hist, _ := stub.task.Metadata["workflowStatusHistory"].([]any)
	if len(hist) != 1 {
		t.Fatalf("workflowStatusHistory mutated by cross-team request: len=%d", len(hist))
	}
}
