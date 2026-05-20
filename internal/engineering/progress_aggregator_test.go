package engineering

import (
	"testing"
)

// ============================================================
// Progress service tests (§4.8)
// ============================================================

func TestCalculate_AllCompleted(t *testing.T) {
	subtasks := []EngineeringSubtask{
		{Status: SubtaskStatusCompleted},
		{Status: SubtaskStatusCompleted},
	}
	r := Calculate(subtasks)
	if r.Percent != 100 {
		t.Errorf("all completed: want 100%%, got %d%%", r.Percent)
	}
}

func TestCalculate_CancelledExcludedFromDenominator(t *testing.T) {
	subtasks := []EngineeringSubtask{
		{Status: SubtaskStatusCompleted},
		{Status: SubtaskStatusCancelled},
	}
	r := Calculate(subtasks)
	// Only 1 non-cancelled subtask, it's COMPLETED → 100%
	if r.Percent != 100 {
		t.Errorf("cancelled excluded: want 100%%, got %d%%", r.Percent)
	}
}

func TestCalculate_AllCancelled(t *testing.T) {
	subtasks := []EngineeringSubtask{
		{Status: SubtaskStatusCancelled},
		{Status: SubtaskStatusCancelled},
	}
	r := Calculate(subtasks)
	if r.Percent != 0 {
		t.Errorf("all cancelled: want 0%%, got %d%%", r.Percent)
	}
}

func TestCalculate_MixedWeights(t *testing.T) {
	// COMPLETED(100) + IN_PROGRESS(50) = 150/2 = 75
	subtasks := []EngineeringSubtask{
		{Status: SubtaskStatusCompleted, Title: "done"},
		{Status: SubtaskStatusInProgress, Title: "wip"},
	}
	r := Calculate(subtasks)
	if r.Percent != 75 {
		t.Errorf("mixed: want 75%%, got %d%%", r.Percent)
	}
}

func TestCalculate_Empty(t *testing.T) {
	r := Calculate(nil)
	if r.Percent != 0 {
		t.Errorf("empty: want 0%%, got %d%%", r.Percent)
	}
}

// ============================================================
// Aggregator precedence rules tests (§4.7 / §16.1)
// ============================================================

func TestComputeParentStatus_AllCompleted(t *testing.T) {
	subtasks := []EngineeringSubtask{
		{Status: SubtaskStatusCompleted},
		{Status: SubtaskStatusCompleted},
	}
	got := computeParentStatus(subtasks)
	if got != "completed" {
		t.Errorf("all completed: want completed, got %q", got)
	}
}

func TestComputeParentStatus_AllCancelled(t *testing.T) {
	subtasks := []EngineeringSubtask{
		{Status: SubtaskStatusCancelled},
		{Status: SubtaskStatusCancelled},
	}
	got := computeParentStatus(subtasks)
	if got != "cancelled" {
		t.Errorf("all cancelled: want cancelled, got %q", got)
	}
}

func TestComputeParentStatus_AnyBlockedNoActive(t *testing.T) {
	subtasks := []EngineeringSubtask{
		{Status: SubtaskStatusBlocked},
		{Status: SubtaskStatusDraft},
	}
	got := computeParentStatus(subtasks)
	if got != "blocked" {
		t.Errorf("blocked+draft: want blocked, got %q", got)
	}
}

func TestComputeParentStatus_InProgressBeatsBlocked(t *testing.T) {
	subtasks := []EngineeringSubtask{
		{Status: SubtaskStatusInProgress},
		{Status: SubtaskStatusBlocked},
	}
	got := computeParentStatus(subtasks)
	if got != "in_progress" {
		t.Errorf("in_progress+blocked: want in_progress, got %q", got)
	}
}

func TestComputeParentStatus_InReviewBeatsInProgress(t *testing.T) {
	subtasks := []EngineeringSubtask{
		{Status: SubtaskStatusInReview},
		{Status: SubtaskStatusInProgress},
	}
	got := computeParentStatus(subtasks)
	if got != "in_review" {
		t.Errorf("in_review+in_progress: want in_review, got %q", got)
	}
}

func TestComputeParentStatus_AllDraft(t *testing.T) {
	subtasks := []EngineeringSubtask{
		{Status: SubtaskStatusDraft},
		{Status: SubtaskStatusDraft},
	}
	got := computeParentStatus(subtasks)
	if got != "pending" {
		t.Errorf("all draft: want pending, got %q", got)
	}
}

func TestComputeParentStatus_QATestingMapsToInReview(t *testing.T) {
	subtasks := []EngineeringSubtask{
		{Status: SubtaskStatusQATesting},
	}
	got := computeParentStatus(subtasks)
	if got != "in_review" {
		t.Errorf("qa_testing: want in_review, got %q", got)
	}
}

func TestComputeParentStatus_Empty(t *testing.T) {
	got := computeParentStatus(nil)
	if got != "pending" {
		t.Errorf("empty: want pending, got %q", got)
	}
}

func TestComputeParentStatus_CompletedAndCancelledAllDone(t *testing.T) {
	// Mix of completed + cancelled → all "done" → completed
	subtasks := []EngineeringSubtask{
		{Status: SubtaskStatusCompleted},
		{Status: SubtaskStatusCancelled},
	}
	got := computeParentStatus(subtasks)
	if got != "completed" {
		t.Errorf("completed+cancelled: want completed, got %q", got)
	}
}

func TestComputeParentStatus_ReadyMappedToPending(t *testing.T) {
	subtasks := []EngineeringSubtask{
		{Status: SubtaskStatusReady},
	}
	got := computeParentStatus(subtasks)
	if got != "pending" {
		t.Errorf("ready: want pending, got %q", got)
	}
}

func TestComputeParentStatus_NeedClarificationMappedToPending(t *testing.T) {
	subtasks := []EngineeringSubtask{
		{Status: SubtaskStatusNeedClarification},
	}
	got := computeParentStatus(subtasks)
	if got != "pending" {
		t.Errorf("need_clarification: want pending, got %q", got)
	}
}
