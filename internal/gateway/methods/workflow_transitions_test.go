package methods

import "testing"

func TestValidateWorkflowActor_PMApproveDeniedForDeveloper(t *testing.T) {
	metadata := map[string]any{"pmOwnerUserId": "pm.user"}
	actor := workflowActorContext{UserID: "fe.dev", WorkflowRoles: []string{"frontend_developer"}}

	if err := validateWorkflowActor("parent", "pm_approve", metadata, actor); err == nil {
		t.Fatalf("expected PM approval to deny frontend developer")
	}
}

func TestValidateWorkflowActor_PMApproveAllowedForHumanPM(t *testing.T) {
	metadata := map[string]any{"pmOwnerUserId": "pm.user"}
	actor := workflowActorContext{UserID: "pm.user", WorkflowRoles: []string{"pm"}}

	if err := validateWorkflowActor("parent", "pm_approve", metadata, actor); err != nil {
		t.Fatalf("expected PM approval to allow human PM: %v", err)
	}
}

func TestValidateWorkflowActor_BackendReviewDeniedForFrontendReviewer(t *testing.T) {
	metadata := map[string]any{
		"discipline":     "backend",
		"reviewerUserId": "be.lead",
	}
	actor := workflowActorContext{UserID: "be.lead", WorkflowRoles: []string{"frontend_reviewer"}}

	if err := validateWorkflowActor("architecture_review_subtask", "approve_architecture_review", metadata, actor); err == nil {
		t.Fatalf("expected backend review to deny frontend reviewer")
	}
}

func TestValidateWorkflowActor_BackendReviewAllowedForAssignedBackendReviewer(t *testing.T) {
	metadata := map[string]any{
		"discipline":     "backend",
		"reviewerUserId": "be.lead",
	}
	actor := workflowActorContext{UserID: "be.lead", WorkflowRoles: []string{"backend_reviewer"}}

	if err := validateWorkflowActor("architecture_review_subtask", "approve_architecture_review", metadata, actor); err != nil {
		t.Fatalf("expected backend review to allow assigned backend reviewer: %v", err)
	}
}

func TestValidateWorkflowActor_ClaimDeniedForWrongAssignee(t *testing.T) {
	metadata := map[string]any{"assigneeUserId": "be.dev"}
	actor := workflowActorContext{UserID: "fe.dev", WorkflowRoles: []string{"frontend_developer"}}

	if err := validateWorkflowActor("implementation_subtask", "claim_task", metadata, actor); err == nil {
		t.Fatalf("expected claim to deny wrong assignee")
	}
}

func TestValidateWorkflowPayload_MarkMergedRequiresMRURL(t *testing.T) {
	metadata := map[string]any{}
	payload := map[string]any{"mergedAt": "2026-05-11T00:00:00Z"}

	if err := validateWorkflowPayload("implementation_subtask", "mark_merged", metadata, payload, ""); err == nil {
		t.Fatalf("expected mark_merged to require mergeRequestUrl")
	}
}

func TestValidateWorkflowPayload_ReopenRequiresHumanReason(t *testing.T) {
	metadata := map[string]any{}
	payload := map[string]any{"reopen": true, "approvedByHuman": true}

	if err := validateWorkflowPayload("parent", "reopen", metadata, payload, ""); err == nil {
		t.Fatalf("expected reopen to require reopenReason")
	}
}

func TestValidateTransition_ArchitectureReviewUsesReviewStatus(t *testing.T) {
	rule, err := validateTransition("architecture_review_subtask", "ARCHITECTURE_READY", "PENDING", "approve_architecture_review", false, false, []string{"backend_reviewer"})
	if err != nil {
		t.Fatalf("expected architecture review transition to use reviewStatus: %v", err)
	}
	if rule.reviewStatus != "APPROVED" {
		t.Fatalf("reviewStatus = %q, want APPROVED", rule.reviewStatus)
	}
}
