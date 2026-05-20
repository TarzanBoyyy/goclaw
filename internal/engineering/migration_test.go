package engineering

import (
	"testing"

	"github.com/nextlevelbuilder/goclaw/internal/store"
)

func TestWorkflowStatusMapping(t *testing.T) {
	t.Parallel()

	expected := map[string]struct {
		count    int
		statuses []string
	}{
		store.WorkflowStatusDraft:              {count: 1, statuses: []string{SubtaskStatusDraft}},
		store.WorkflowStatusWaitingPMAnalysis:  {count: 1, statuses: []string{SubtaskStatusInProgress}},
		store.WorkflowStatusReadyForEngineering:{count: 2, statuses: []string{SubtaskStatusCompleted, SubtaskStatusReady}},
		store.WorkflowStatusPMReview:           {count: 2, statuses: []string{SubtaskStatusCompleted, SubtaskStatusReady}},
		store.WorkflowStatusArchitecturePlanning:{count: 2, statuses: []string{SubtaskStatusCompleted, SubtaskStatusInProgress}},
		store.WorkflowStatusArchitectureReady:  {count: 4, statuses: []string{SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusReady, SubtaskStatusReady}},
		store.WorkflowStatusCodingPlanReady:    {count: 4, statuses: []string{SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusReady, SubtaskStatusReady}},
		store.WorkflowStatusInDev:              {count: 4, statuses: []string{SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusInProgress, SubtaskStatusInProgress}},
		store.WorkflowStatusInReview:           {count: 5, statuses: []string{SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusInProgress}},
		store.WorkflowStatusReadyToMerge:       {count: 6, statuses: []string{SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusReady}},
		store.WorkflowStatusMerged:             {count: 6, statuses: []string{SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusInProgress}},
		store.WorkflowStatusDeployed:           {count: 7, statuses: []string{SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusInProgress}},
		store.WorkflowStatusCompleted:          {count: 7, statuses: []string{SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted}},
		store.WorkflowStatusCancelled:          {count: 7, statuses: []string{SubtaskStatusCancelled, SubtaskStatusCancelled, SubtaskStatusCancelled, SubtaskStatusCancelled, SubtaskStatusCancelled, SubtaskStatusCancelled, SubtaskStatusCancelled}},
		store.WorkflowStatusBlockedRequirement: {count: 1, statuses: []string{SubtaskStatusBlocked}},
		store.WorkflowStatusBlockedTechnical:   {count: 4, statuses: []string{SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusBlocked, SubtaskStatusInProgress}},
		store.WorkflowStatusBlockedDependency:  {count: 4, statuses: []string{SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusBlocked, SubtaskStatusInProgress}},
		store.WorkflowStatusBlockedReview:      {count: 5, statuses: []string{SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusCompleted, SubtaskStatusBlocked}},
	}

	if len(expected) != len(workflowStatusToSubtasks) {
		t.Fatalf("expected %d mappings, got %d", len(expected), len(workflowStatusToSubtasks))
	}

	for workflowStatus, want := range expected {
		templates, ok := workflowStatusToSubtasks[workflowStatus]
		if !ok {
			t.Fatalf("missing mapping for %s", workflowStatus)
		}
		if len(templates) != want.count {
			t.Fatalf("%s: expected %d subtasks, got %d", workflowStatus, want.count, len(templates))
		}
		for i, tmpl := range templates {
			if tmpl.Status != want.statuses[i] {
				t.Fatalf("%s: subtask %d expected status %s, got %s", workflowStatus, i, want.statuses[i], tmpl.Status)
			}
		}
	}
}

func TestDryRunNoWrites(t *testing.T) {
	t.Skip("integration DB required for write verification")
}

func TestIdempotency(t *testing.T) {
	t.Skip("integration DB required for idempotency verification")
}
