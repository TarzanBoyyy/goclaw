package methods

import (
	"testing"
	"time"

	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// TestApplyWorkflowStatusUpdate_AppendsHistoryOnFirstTransition verifies that a task
// without a prior workflowStatus gains one entry in workflowStatusHistory with empty
// `from`, the new `to`, the caller's `actor`, and an RFC3339 `at` timestamp.
func TestApplyWorkflowStatusUpdate_AppendsHistoryOnFirstTransition(t *testing.T) {
	task := &store.TeamTaskData{}
	from, parent, changed := applyWorkflowStatusUpdate(task, store.WorkflowStatusInDev, "user-42", "moving forward")

	if !changed {
		t.Fatal("expected changed=true on first transition")
	}
	if from != "" {
		t.Errorf("from = %q, want \"\"", from)
	}
	if parent != store.TeamTaskStatusInProgress {
		t.Errorf("parent = %q, want %q", parent, store.TeamTaskStatusInProgress)
	}
	if got, ok := task.Metadata["workflowStatus"].(string); !ok || got != store.WorkflowStatusInDev {
		t.Errorf("metadata.workflowStatus = %v, want %q", task.Metadata["workflowStatus"], store.WorkflowStatusInDev)
	}
	if task.Status != store.TeamTaskStatusInProgress {
		t.Errorf("task.Status = %q, want %q", task.Status, store.TeamTaskStatusInProgress)
	}

	history, ok := task.Metadata["workflowStatusHistory"].([]any)
	if !ok {
		t.Fatalf("metadata.workflowStatusHistory missing or wrong type: %T", task.Metadata["workflowStatusHistory"])
	}
	if len(history) != 1 {
		t.Fatalf("history length = %d, want 1", len(history))
	}
	entry, ok := history[0].(map[string]any)
	if !ok {
		t.Fatalf("history[0] type = %T, want map[string]any", history[0])
	}
	if entry["from"] != nil {
		t.Errorf("history[0].from = %v, want nil", entry["from"])
	}
	if entry["to"] != store.WorkflowStatusInDev {
		t.Errorf("history[0].to = %v, want %q", entry["to"], store.WorkflowStatusInDev)
	}
	if entry["actor"] != "user-42" {
		t.Errorf("history[0].actor = %v, want \"user-42\"", entry["actor"])
	}
	if entry["note"] != "moving forward" {
		t.Errorf("history[0].note = %v, want %q", entry["note"], "moving forward")
	}
	atStr, ok := entry["at"].(string)
	if !ok {
		t.Fatalf("history[0].at type = %T, want string", entry["at"])
	}
	if _, err := time.Parse(time.RFC3339, atStr); err != nil {
		t.Errorf("history[0].at = %q, not RFC3339-parseable: %v", atStr, err)
	}
}

// TestApplyWorkflowStatusUpdate_SameStateIsIdempotent verifies that calling with
// the same substatus as the current value is a no-op: no history entry, no metadata
// change, no status change, and `changed=false` is returned.
func TestApplyWorkflowStatusUpdate_SameStateIsIdempotent(t *testing.T) {
	task := &store.TeamTaskData{
		Status: store.TeamTaskStatusInProgress,
		Metadata: map[string]any{
			"workflowStatus":        store.WorkflowStatusInDev,
			"workflowStatusHistory": []any{},
		},
	}
	from, parent, changed := applyWorkflowStatusUpdate(task, store.WorkflowStatusInDev, "user-42", "same")

	if changed {
		t.Error("expected changed=false on same-state transition")
	}
	if from != store.WorkflowStatusInDev {
		t.Errorf("from = %q, want %q", from, store.WorkflowStatusInDev)
	}
	if parent != store.TeamTaskStatusInProgress {
		t.Errorf("parent = %q, want %q", parent, store.TeamTaskStatusInProgress)
	}
	history := task.Metadata["workflowStatusHistory"].([]any)
	if len(history) != 0 {
		t.Errorf("history length after no-op = %d, want 0", len(history))
	}
}

// TestApplyWorkflowStatusUpdate_MirrorsParentStatus verifies that toStatus drives
// the parent task.Status via WorkflowStatusParentMap for representative cases
// across all four parent buckets (pending, in_progress, blocked, completed).
func TestApplyWorkflowStatusUpdate_MirrorsParentStatus(t *testing.T) {
	cases := []struct {
		name       string
		from       string
		to         string
		wantParent string
	}{
		{"draft to in_dev", store.WorkflowStatusDraft, store.WorkflowStatusInDev, store.TeamTaskStatusInProgress},
		{"in_dev to in_review", store.WorkflowStatusInDev, store.WorkflowStatusInReview, store.TeamTaskStatusInProgress},
		{"in_review to merged", store.WorkflowStatusInReview, store.WorkflowStatusMerged, store.TeamTaskStatusCompleted},
		{"in_dev to blocked_technical", store.WorkflowStatusInDev, store.WorkflowStatusBlockedTechnical, store.TeamTaskStatusBlocked},
		{"draft to waiting_pm_analysis", store.WorkflowStatusDraft, store.WorkflowStatusWaitingPMAnalysis, store.TeamTaskStatusPending},
		{"in_dev to cancelled", store.WorkflowStatusInDev, store.WorkflowStatusCancelled, store.TeamTaskStatusCompleted},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			task := &store.TeamTaskData{
				Status: store.ParentStatusFromWorkflow(tc.from),
				Metadata: map[string]any{
					"workflowStatus": tc.from,
				},
			}
			from, parent, changed := applyWorkflowStatusUpdate(task, tc.to, "user-1", "")
			if !changed {
				t.Fatal("expected changed=true on real transition")
			}
			if from != tc.from {
				t.Errorf("from = %q, want %q", from, tc.from)
			}
			if parent != tc.wantParent {
				t.Errorf("parent = %q, want %q", parent, tc.wantParent)
			}
			if task.Status != tc.wantParent {
				t.Errorf("task.Status = %q, want %q", task.Status, tc.wantParent)
			}
			if got := task.Metadata["workflowStatus"]; got != tc.to {
				t.Errorf("metadata.workflowStatus = %v, want %q", got, tc.to)
			}
		})
	}
}

// TestApplyWorkflowStatusUpdate_NilMetadataIsCreated verifies that the helper
// initializes the metadata map when the task arrives with metadata == nil.
func TestApplyWorkflowStatusUpdate_NilMetadataIsCreated(t *testing.T) {
	task := &store.TeamTaskData{Metadata: nil}
	_, _, changed := applyWorkflowStatusUpdate(task, store.WorkflowStatusDraft, "actor", "")
	if !changed {
		t.Fatal("expected changed=true")
	}
	if task.Metadata == nil {
		t.Fatal("expected Metadata to be initialized, still nil")
	}
	if got := task.Metadata["workflowStatus"]; got != store.WorkflowStatusDraft {
		t.Errorf("metadata.workflowStatus = %v, want %q", got, store.WorkflowStatusDraft)
	}
}

// TestApplyWorkflowStatusUpdate_HistoryGrowsAcrossTransitions verifies that
// successive transitions accumulate history entries in order.
func TestApplyWorkflowStatusUpdate_HistoryGrowsAcrossTransitions(t *testing.T) {
	task := &store.TeamTaskData{}

	steps := []string{
		store.WorkflowStatusDraft,
		store.WorkflowStatusInDev,
		store.WorkflowStatusInReview,
		store.WorkflowStatusMerged,
	}
	for i, step := range steps {
		_, _, changed := applyWorkflowStatusUpdate(task, step, "user-x", "")
		if !changed {
			t.Fatalf("step %d (%s): expected changed=true", i, step)
		}
	}

	history, ok := task.Metadata["workflowStatusHistory"].([]any)
	if !ok {
		t.Fatal("history missing")
	}
	if len(history) != len(steps) {
		t.Fatalf("history length = %d, want %d", len(history), len(steps))
	}
	// Verify each entry's `to` matches the corresponding step.
	for i, raw := range history {
		entry, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("history[%d] wrong type: %T", i, raw)
		}
		if entry["to"] != steps[i] {
			t.Errorf("history[%d].to = %v, want %q", i, entry["to"], steps[i])
		}
	}
}
