package engineering

import (
	"errors"
	"testing"
)

func TestCheckStatusPermission_CompletedAlwaysGateRequiresHuman(t *testing.T) {
	agentTypes := []string{"pm", "architect", "developer", "reviewer", "qa", "devops", "admin"}
	for _, at := range agentTypes {
		t.Run(at, func(t *testing.T) {
			err := CheckStatusPermission(at, SubtaskStatusCompleted)
			if !errors.Is(err, ErrGateRequiresHuman) {
				t.Errorf("agent type %q: expected ErrGateRequiresHuman for COMPLETED, got: %v", at, err)
			}
		})
	}
}

func TestCheckStatusPermission_AdminAllowedAll(t *testing.T) {
	statuses := []string{
		SubtaskStatusDraft, SubtaskStatusNeedClarification, SubtaskStatusReady,
		SubtaskStatusInProgress, SubtaskStatusInReview, SubtaskStatusQATesting,
		SubtaskStatusBlocked, SubtaskStatusCancelled,
	}
	for _, s := range statuses {
		if err := CheckStatusPermission("admin", s); err != nil {
			t.Errorf("admin should be allowed for %q, got: %v", s, err)
		}
	}
}

func TestCheckStatusPermission_PMAllowedStatuses(t *testing.T) {
	allowed := []string{SubtaskStatusDraft, SubtaskStatusNeedClarification, SubtaskStatusInProgress, SubtaskStatusBlocked, SubtaskStatusCancelled}
	for _, s := range allowed {
		if err := CheckStatusPermission("pm", s); err != nil {
			t.Errorf("pm should be allowed for %q, got: %v", s, err)
		}
	}
	// PM cannot set IN_REVIEW
	if err := CheckStatusPermission("pm", SubtaskStatusInReview); err == nil {
		t.Error("pm should NOT be allowed for IN_REVIEW")
	}
}

func TestCheckDocTypePermission_PMCanEditPMAnalysis(t *testing.T) {
	if err := CheckDocTypePermission("pm", DocTypePMAnalysis); err != nil {
		t.Errorf("pm should be allowed to edit pm_analysis, got: %v", err)
	}
}

func TestCheckDocTypePermission_PMCannotEditArchitecturePlan(t *testing.T) {
	err := CheckDocTypePermission("pm", DocTypeArchitecturePlan)
	if err == nil {
		t.Error("pm should NOT be allowed to edit architecture_plan")
	}
	if !errors.Is(err, ErrUnauthorizedTransition) {
		t.Errorf("expected ErrUnauthorizedTransition, got: %v", err)
	}
}

func TestCheckDocTypePermission_AdminAllowedAll(t *testing.T) {
	docTypes := []string{DocTypePMAnalysis, DocTypeArchitecturePlan, DocTypeCodingPlan, DocTypeQAReport, DocTypeRolloutPlan}
	for _, dt := range docTypes {
		if err := CheckDocTypePermission("admin", dt); err != nil {
			t.Errorf("admin should be allowed for %q, got: %v", dt, err)
		}
	}
}

func TestCheckRepoLinkPermission_DeveloperAllowed(t *testing.T) {
	if err := CheckRepoLinkPermission("developer"); err != nil {
		t.Errorf("developer should be allowed to add repo links, got: %v", err)
	}
}

func TestCheckRepoLinkPermission_PMNotAllowed(t *testing.T) {
	err := CheckRepoLinkPermission("pm")
	if err == nil {
		t.Error("pm should NOT be allowed to add repo links")
	}
	if !errors.Is(err, ErrUnauthorizedTransition) {
		t.Errorf("expected ErrUnauthorizedTransition, got: %v", err)
	}
}

func TestCheckStatusPermission_UnknownAgentType(t *testing.T) {
	err := CheckStatusPermission("unknown_type", SubtaskStatusInProgress)
	if err == nil {
		t.Error("expected error for unknown agent type")
	}
	if !errors.Is(err, ErrUnauthorizedTransition) {
		t.Errorf("expected ErrUnauthorizedTransition, got: %v", err)
	}
}
