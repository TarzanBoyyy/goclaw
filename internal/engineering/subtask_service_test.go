package engineering

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	st "github.com/nextlevelbuilder/goclaw/internal/store"
)

// ============================================================
// Minimal in-memory store stub for unit tests
// ============================================================

type stubStore struct {
	subtasks  map[uuid.UUID]*EngineeringSubtask
	history   []EngineeringSubtaskStatusHistory
	activity  []EngineeringActivity
	docs      map[uuid.UUID]*EngineeringDocument
	driveDocs map[uuid.UUID]*DriveDocRow
	comments  []EngineeringComment
	repoLinks map[uuid.UUID]*EngineeringRepoLink
	snapshots []EngineeringProgressSnapshot
}

func newStubStore() *stubStore {
	return &stubStore{
		subtasks:  make(map[uuid.UUID]*EngineeringSubtask),
		docs:      make(map[uuid.UUID]*EngineeringDocument),
		driveDocs: make(map[uuid.UUID]*DriveDocRow),
		repoLinks: make(map[uuid.UUID]*EngineeringRepoLink),
	}
}

func (s *stubStore) CreateSubtask(_ context.Context, sub *EngineeringSubtask) error {
	if sub.ID == uuid.Nil {
		sub.ID = uuid.Must(uuid.NewV7())
	}
	s.subtasks[sub.ID] = sub
	return nil
}
func (s *stubStore) GetSubtask(_ context.Context, id uuid.UUID) (*EngineeringSubtask, error) {
	sub, ok := s.subtasks[id]
	if !ok {
		return nil, ErrSubtaskNotFound
	}
	cp := *sub
	return &cp, nil
}
func (s *stubStore) ListSubtasksByParentTask(_ context.Context, parentTaskID uuid.UUID) ([]EngineeringSubtask, error) {
	var result []EngineeringSubtask
	for _, sub := range s.subtasks {
		if sub.ParentTaskID == parentTaskID {
			result = append(result, *sub)
		}
	}
	return result, nil
}
func (s *stubStore) UpdateSubtask(_ context.Context, id uuid.UUID, updates map[string]any) error {
	sub, ok := s.subtasks[id]
	if !ok {
		return ErrSubtaskNotFound
	}
	if v, ok := updates["status"]; ok {
		sub.Status = v.(string)
	}
	if v, ok := updates["blocked_reason"]; ok {
		if str, ok := v.(string); ok {
			sub.BlockedReason = &str
		}
	}
	return nil
}
func (s *stubStore) DeleteSubtask(_ context.Context, id uuid.UUID) error {
	delete(s.subtasks, id)
	return nil
}
func (s *stubStore) IsEngineeringEnabled(_ context.Context, _ uuid.UUID) (bool, error) {
	return len(s.subtasks) > 0, nil
}
func (s *stubStore) AppendStatusHistory(_ context.Context, h *EngineeringSubtaskStatusHistory) error {
	s.history = append(s.history, *h)
	return nil
}
func (s *stubStore) ListStatusHistory(_ context.Context, _ uuid.UUID) ([]EngineeringSubtaskStatusHistory, error) {
	return s.history, nil
}
func (s *stubStore) UpsertDocument(_ context.Context, doc *EngineeringDocument) error {
	if doc.ID == uuid.Nil {
		doc.ID = uuid.Must(uuid.NewV7())
	}
	s.docs[doc.ID] = doc
	return nil
}
func (s *stubStore) UpdateDocument(_ context.Context, id uuid.UUID, updates map[string]any) error {
	doc, ok := s.docs[id]
	if !ok {
		return ErrDocumentNotFound
	}
	if v, ok := updates["title"].(string); ok {
		doc.Title = v
	}
	if v, ok := updates["content_markdown"].(string); ok {
		doc.ContentMarkdown = v
	}
	if v, ok := updates["version"].(int); ok {
		doc.Version = v
	}
	return nil
}
func (s *stubStore) GetDocument(_ context.Context, parentTaskID uuid.UUID, docType string) (*EngineeringDocument, error) {
	for _, doc := range s.docs {
		if doc.ParentTaskID == parentTaskID && doc.DocType == docType && doc.IsActive {
			cp := *doc
			return &cp, nil
		}
	}
	return nil, ErrDocumentNotFound
}
func (s *stubStore) GetDocumentByID(_ context.Context, id uuid.UUID) (*EngineeringDocument, error) {
	if doc, ok := s.docs[id]; ok {
		cp := *doc
		return &cp, nil
	}
	return nil, ErrDocumentNotFound
}
func (s *stubStore) ListDocuments(_ context.Context, parentTaskID uuid.UUID) ([]EngineeringDocument, error) {
	var result []EngineeringDocument
	for _, doc := range s.docs {
		if doc.ParentTaskID == parentTaskID && doc.IsActive {
			result = append(result, *doc)
		}
	}
	return result, nil
}
func (s *stubStore) GetDriveDoc(_ context.Context, documentID uuid.UUID) (*DriveDocRow, error) {
	if d, ok := s.driveDocs[documentID]; ok {
		cp := *d
		return &cp, nil
	}
	return nil, nil
}
func (s *stubStore) UpsertDriveDoc(_ context.Context, d *DriveDocRow) error {
	if d.ID == uuid.Nil {
		d.ID = uuid.Must(uuid.NewV7())
	}
	s.driveDocs[d.DocumentID] = d
	return nil
}
func (s *stubStore) GetGithubEnrichment(_ context.Context, _ uuid.UUID) (*st.GithubEnrichmentRow, error) {
	return nil, ErrRepoLinkNotFound
}
func (s *stubStore) UpsertGithubEnrichment(_ context.Context, _ *st.GithubEnrichmentRow) error {
	return nil
}
func (s *stubStore) ListStaleEnrichments(_ context.Context, _ int) ([]st.GithubEnrichmentRow, error) {
	return nil, nil
}
func (s *stubStore) ListStaleDriveDocs(_ context.Context, _ int) ([]DriveDocRow, error) {
	return nil, nil
}
func (s *stubStore) CreateComment(_ context.Context, c *EngineeringComment) error {
	s.comments = append(s.comments, *c)
	return nil
}
func (s *stubStore) ListComments(_ context.Context, parentTaskID uuid.UUID) ([]EngineeringComment, error) {
	var result []EngineeringComment
	for _, c := range s.comments {
		if c.ParentTaskID == parentTaskID {
			result = append(result, c)
		}
	}
	return result, nil
}
func (s *stubStore) ListCommentsBySubtask(_ context.Context, subtaskID uuid.UUID) ([]EngineeringComment, error) {
	var result []EngineeringComment
	for _, c := range s.comments {
		if c.SubtaskID != nil && *c.SubtaskID == subtaskID {
			result = append(result, c)
		}
	}
	return result, nil
}
func (s *stubStore) CreateRepoLink(_ context.Context, r *EngineeringRepoLink) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.Must(uuid.NewV7())
	}
	s.repoLinks[r.ID] = r
	return nil
}
func (s *stubStore) GetRepoLink(_ context.Context, id uuid.UUID) (*EngineeringRepoLink, error) {
	if r, ok := s.repoLinks[id]; ok {
		cp := *r
		return &cp, nil
	}
	return nil, ErrRepoLinkNotFound
}
func (s *stubStore) ListRepoLinks(_ context.Context, parentTaskID uuid.UUID) ([]EngineeringRepoLink, error) {
	var result []EngineeringRepoLink
	for _, r := range s.repoLinks {
		if r.ParentTaskID == parentTaskID {
			result = append(result, *r)
		}
	}
	return result, nil
}
func (s *stubStore) UpdateRepoLink(_ context.Context, id uuid.UUID, updates map[string]any) error {
	r, ok := s.repoLinks[id]
	if !ok {
		return ErrRepoLinkNotFound
	}
	if v, ok := updates["branch_name"].(string); ok {
		r.BranchName = &v
	}
	return nil
}
func (s *stubStore) DeleteRepoLink(_ context.Context, id uuid.UUID) error {
	delete(s.repoLinks, id)
	return nil
}
func (s *stubStore) CreateActivity(_ context.Context, a *EngineeringActivity) error {
	s.activity = append(s.activity, *a)
	return nil
}
func (s *stubStore) ListActivity(_ context.Context, _ uuid.UUID, _ int) ([]EngineeringActivity, error) {
	return s.activity, nil
}
func (s *stubStore) InsertProgressSnapshot(_ context.Context, snap *EngineeringProgressSnapshot) error {
	s.snapshots = append(s.snapshots, *snap)
	return nil
}
func (s *stubStore) LatestProgressSnapshot(_ context.Context, _ uuid.UUID) (*EngineeringProgressSnapshot, error) {
	return nil, nil
}
func (s *stubStore) QueryBoard(_ context.Context, _ KanbanFilter) ([]EngineeringSubtask, error) {
	return nil, nil
}

func (s *stubStore) RunInTx(ctx context.Context, fn func(ctx context.Context) error) error {
	// In-memory stub: just execute the function directly (no real transaction).
	return fn(ctx)
}

// stubTaskStore is a minimal TaskStore stub for the aggregator.
type stubTaskStore struct {
	tasks map[uuid.UUID]*taskStub
}

type taskStub struct {
	status   string
	metadata map[string]any
}

func newStubTaskStore() *stubTaskStore {
	return &stubTaskStore{tasks: make(map[uuid.UUID]*taskStub)}
}

func (s *stubTaskStore) GetTask(_ context.Context, id uuid.UUID) (*taskStubResult, error) {
	t, ok := s.tasks[id]
	if !ok {
		return nil, errors.New("task not found")
	}
	return &taskStubResult{id: id, status: t.status, metadata: t.metadata}, nil
}

func (s *stubTaskStore) UpdateTask(_ context.Context, id uuid.UUID, updates map[string]any) error {
	t, ok := s.tasks[id]
	if !ok {
		s.tasks[id] = &taskStub{metadata: make(map[string]any)}
		t = s.tasks[id]
	}
	if v, ok := updates["status"]; ok {
		t.status = v.(string)
	}
	if v, ok := updates["metadata"]; ok {
		if m, ok := v.(map[string]any); ok {
			t.metadata = m
		}
	}
	return nil
}

// taskStubResult wraps the stub to satisfy the aggregator's GetTask call.
type taskStubResult struct {
	id       uuid.UUID
	status   string
	metadata map[string]any
}

// ============================================================
// Tests §5.4 and §5.5
// ============================================================

// TestChangeStatus_InvalidTransition covers §5.4.
func TestChangeStatus_InvalidTransition(t *testing.T) {
	st := newStubStore()
	parentID := uuid.New()
	sub := &EngineeringSubtask{
		ID:           uuid.Must(uuid.NewV7()),
		ParentTaskID: parentID,
		Status:       SubtaskStatusCompleted, // terminal
	}
	st.subtasks[sub.ID] = sub

	// Aggregator needs a task store — use a no-op one.
	// We test only the transition validation, which happens before aggregator.
	// Use a real aggregator with a stub that returns an error on GetTask
	// so we can confirm the transition check fires first.
	agg := &EngineeringTaskStatusAggregator{
		engStore:  st,
		teamStore: nil, // won't be reached
	}
	svc := NewSubtaskService(st, nil, agg)

	_, err := svc.ChangeStatus(context.Background(), ChangeStatusInput{
		SubtaskID:     sub.ID,
		ToStatus:      SubtaskStatusInProgress,
		ChangedByType: ChangedByUser,
	})
	if err == nil {
		t.Fatal("expected error for COMPLETED -> IN_PROGRESS transition")
	}
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got: %v", err)
	}
	// Subtask must be unchanged.
	if st.subtasks[sub.ID].Status != SubtaskStatusCompleted {
		t.Error("subtask status was mutated despite invalid transition")
	}
}

// TestChangeStatus_UnauthorizedAgent covers §5.5.
func TestChangeStatus_UnauthorizedAgent(t *testing.T) {
	st := newStubStore()
	parentID := uuid.New()
	sub := &EngineeringSubtask{
		ID:           uuid.Must(uuid.NewV7()),
		ParentTaskID: parentID,
		Status:       SubtaskStatusInProgress, // valid from-state for IN_REVIEW transition
	}
	st.subtasks[sub.ID] = sub

	agg := &EngineeringTaskStatusAggregator{engStore: st, teamStore: nil}
	svc := NewSubtaskService(st, nil, agg)

	// PM agent trying to set IN_REVIEW — valid transition but PM is not allowed.
	_, err := svc.ChangeStatus(context.Background(), ChangeStatusInput{
		SubtaskID:     sub.ID,
		ToStatus:      SubtaskStatusInReview,
		ChangedByType: ChangedByPMAgent,
		AgentType:     "pm",
	})
	if err == nil {
		t.Fatal("expected error for unauthorized PM -> IN_REVIEW")
	}
	if !errors.Is(err, ErrUnauthorizedTransition) {
		t.Errorf("expected ErrUnauthorizedTransition, got: %v", err)
	}
	if st.subtasks[sub.ID].Status != SubtaskStatusInProgress {
		t.Error("subtask status was mutated despite unauthorized transition")
	}
}

// TestChangeStatus_GateRequiresHuman verifies agents cannot set COMPLETED.
func TestChangeStatus_GateRequiresHuman(t *testing.T) {
	st := newStubStore()
	parentID := uuid.New()
	sub := &EngineeringSubtask{
		ID:           uuid.Must(uuid.NewV7()),
		ParentTaskID: parentID,
		Status:       SubtaskStatusQATesting,
	}
	st.subtasks[sub.ID] = sub

	agg := &EngineeringTaskStatusAggregator{engStore: st, teamStore: nil}
	svc := NewSubtaskService(st, nil, agg)

	_, err := svc.ChangeStatus(context.Background(), ChangeStatusInput{
		SubtaskID:     sub.ID,
		ToStatus:      SubtaskStatusCompleted,
		ChangedByType: ChangedByQAAgent, // agent, not USER
		AgentType:     "qa",
	})
	if err == nil {
		t.Fatal("expected ErrGateRequiresHuman for agent COMPLETED attempt")
	}
	if !errors.Is(err, ErrGateRequiresHuman) {
		t.Errorf("expected ErrGateRequiresHuman, got: %v", err)
	}
}

func TestAdvanceNextSubtask_PMAnalysisAdvancesArchitecture(t *testing.T) {
	st := newStubStore()
	parentID := uuid.New()
	pmID := uuid.Must(uuid.NewV7())
	archID := uuid.Must(uuid.NewV7())
	st.subtasks[pmID] = &EngineeringSubtask{ID: pmID, ParentTaskID: parentID, Status: SubtaskStatusCompleted, SortOrder: 1, SubtaskType: SubtaskTypePMAnalysis}
	st.subtasks[archID] = &EngineeringSubtask{ID: archID, ParentTaskID: parentID, Status: SubtaskStatusDraft, SortOrder: 2, SubtaskType: SubtaskTypeArchitecture}

	svc := NewSubtaskService(st, nil, nil)
	if err := svc.advanceNextSubtask(context.Background(), parentID, time.Now().UTC()); err != nil {
		t.Fatalf("advanceNextSubtask failed: %v", err)
	}

	if got := st.subtasks[archID].Status; got != SubtaskStatusReady {
		t.Fatalf("expected architecture READY, got %s", got)
	}
	if len(st.history) != 1 {
		t.Fatalf("expected 1 history entry, got %d", len(st.history))
	}
	if st.history[0].ChangedByType != ChangedBySystemAggregator {
		t.Fatalf("expected SYSTEM_AGGREGATOR history, got %s", st.history[0].ChangedByType)
	}
}

func TestAdvanceNextSubtask_ArchitectureAdvancesParallelImplementations(t *testing.T) {
	st := newStubStore()
	parentID := uuid.New()
	archID := uuid.Must(uuid.NewV7())
	implA := uuid.Must(uuid.NewV7())
	implB := uuid.Must(uuid.NewV7())
	st.subtasks[archID] = &EngineeringSubtask{ID: archID, ParentTaskID: parentID, Status: SubtaskStatusCompleted, SortOrder: 2, SubtaskType: SubtaskTypeArchitecture}
	st.subtasks[implA] = &EngineeringSubtask{ID: implA, ParentTaskID: parentID, Status: SubtaskStatusDraft, SortOrder: 3, SubtaskType: SubtaskTypeBackendImplementation}
	st.subtasks[implB] = &EngineeringSubtask{ID: implB, ParentTaskID: parentID, Status: SubtaskStatusDraft, SortOrder: 3, SubtaskType: SubtaskTypeFrontendImplementation}

	svc := NewSubtaskService(st, nil, nil)
	if err := svc.advanceNextSubtask(context.Background(), parentID, time.Now().UTC()); err != nil {
		t.Fatalf("advanceNextSubtask failed: %v", err)
	}

	if got := st.subtasks[implA].Status; got != SubtaskStatusReady {
		t.Fatalf("expected implA READY, got %s", got)
	}
	if got := st.subtasks[implB].Status; got != SubtaskStatusReady {
		t.Fatalf("expected implB READY, got %s", got)
	}
	if len(st.history) != 2 {
		t.Fatalf("expected 2 history entries, got %d", len(st.history))
	}
}

func TestAdvanceNextSubtask_NoNextDraftNoAdvance(t *testing.T) {
	st := newStubStore()
	parentID := uuid.New()
	pmID := uuid.Must(uuid.NewV7())
	readyID := uuid.Must(uuid.NewV7())
	st.subtasks[pmID] = &EngineeringSubtask{ID: pmID, ParentTaskID: parentID, Status: SubtaskStatusCompleted, SortOrder: 1}
	st.subtasks[readyID] = &EngineeringSubtask{ID: readyID, ParentTaskID: parentID, Status: SubtaskStatusReady, SortOrder: 2}

	svc := NewSubtaskService(st, nil, nil)
	if err := svc.advanceNextSubtask(context.Background(), parentID, time.Now().UTC()); err != nil {
		t.Fatalf("advanceNextSubtask failed: %v", err)
	}
	if len(st.history) != 0 {
		t.Fatalf("expected no history entries, got %d", len(st.history))
	}
}

func TestAdvanceNextSubtask_SkipsBlockedNextSubtask(t *testing.T) {
	st := newStubStore()
	parentID := uuid.New()
	pmID := uuid.Must(uuid.NewV7())
	blockedID := uuid.Must(uuid.NewV7())
	archID := uuid.Must(uuid.NewV7())
	st.subtasks[pmID] = &EngineeringSubtask{ID: pmID, ParentTaskID: parentID, Status: SubtaskStatusCompleted, SortOrder: 1, SubtaskType: SubtaskTypePMAnalysis}
	st.subtasks[blockedID] = &EngineeringSubtask{ID: blockedID, ParentTaskID: parentID, Status: SubtaskStatusBlocked, SortOrder: 2, SubtaskType: SubtaskTypeArchitecture}
	st.subtasks[archID] = &EngineeringSubtask{ID: archID, ParentTaskID: parentID, Status: SubtaskStatusDraft, SortOrder: 3, SubtaskType: SubtaskTypeArchitecture}

	svc := NewSubtaskService(st, nil, nil)
	if err := svc.advanceNextSubtask(context.Background(), parentID, time.Now().UTC()); err != nil {
		t.Fatalf("advanceNextSubtask failed: %v", err)
	}
	if got := st.subtasks[archID].Status; got != SubtaskStatusDraft {
		t.Fatalf("expected later draft to remain DRAFT because blocked blocker exists, got %s", got)
	}
	if len(st.history) != 0 {
		t.Fatalf("expected no history entries, got %d", len(st.history))
	}
}
