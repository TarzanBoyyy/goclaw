package methods

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// workflowTransitionRule defines the effect of a transition action.
type workflowTransitionRule struct {
	nextWorkflowStatus string
	reviewStatus       string // only applicable to architecture_review_subtask
	requiredRoles      []string
	codingPlanReady     *bool // only applicable to coding_plan_subtask
}

type workflowActorContext struct {
	UserID        string
	AgentKey      string
	SystemRole    string
	TeamRole      string
	WorkflowRoles []string
	IsOwner       bool
	IsAdmin       bool
}

// transitionTable maps (taskType, currentWorkflowStatus, action) → rule.
// The currentWorkflowStatus for architecture_review_subtask uses the reviewStatus field,
// for coding_plan_subtask uses workflowStatus, and for parent and implementation_subtask
// uses workflowStatus.
var transitionTable = map[string]map[string]map[string]workflowTransitionRule{
	"parent": {
		"DRAFT": {
			"submit_for_pm_review": {nextWorkflowStatus: "PM_REVIEW", requiredRoles: []string{"pm", "owner", "admin"}},
			"request_architecture": {nextWorkflowStatus: "ARCHITECTURE_REQUESTED", requiredRoles: []string{"pm", "architecture_agent", "owner", "admin"}},
			"reject":               {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "owner", "admin"}},
		},
		"PM_REVIEW": {
			"request_architecture": {nextWorkflowStatus: "ARCHITECTURE_REQUESTED", requiredRoles: []string{"pm", "owner", "admin"}},
			"pm_approve":           {nextWorkflowStatus: "PM_APPROVED", requiredRoles: []string{"pm", "owner", "admin"}},
			"reject":               {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "owner", "admin"}},
		},
		"ARCHITECTURE_REQUESTED": {
			"submit_architecture": {nextWorkflowStatus: "ARCHITECTURE_REQUESTED", requiredRoles: []string{"architecture_agent", "pm", "owner", "admin"}},
			"reject":              {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "owner", "admin"}},
		},
		"ARCHITECTURE_READY": {
			"pm_approve":          {nextWorkflowStatus: "PM_APPROVED", requiredRoles: []string{"pm", "owner", "admin"}},
			"request_architecture": {nextWorkflowStatus: "ARCHITECTURE_REQUESTED", requiredRoles: []string{"pm", "owner", "admin"}},
			"reject":               {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "owner", "admin"}},
		},
		"PM_APPROVED": {
			"assign_developer":           {nextWorkflowStatus: "READY_FOR_DEV", requiredRoles: []string{"pm", "owner", "admin"}},
			"create_coding_plan_subtasks": {nextWorkflowStatus: "PM_APPROVED", requiredRoles: []string{"pm", "owner", "admin"}},
			"reject":                      {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "owner", "admin"}},
		},
		"READY_FOR_DEV": {
			"claim_task": {nextWorkflowStatus: "DEV_CLAIMED", requiredRoles: []string{"backend_developer", "frontend_developer", "owner", "admin"}},
			"reject":     {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "owner", "admin"}},
		},
		"DEV_CLAIMED": {
			"approve_coding": {nextWorkflowStatus: "CODING", requiredRoles: []string{"backend_developer", "frontend_developer", "owner", "admin"}},
			"reject":         {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "owner", "admin"}},
		},
		"CODING": {
			"start_testing": {nextWorkflowStatus: "TESTING", requiredRoles: []string{"backend_developer", "frontend_developer", "owner", "admin"}},
			"reject":        {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "owner", "admin"}},
		},
		"TESTING": {
			"attach_mr": {nextWorkflowStatus: "MR_CREATED", requiredRoles: []string{"backend_developer", "frontend_developer", "owner", "admin"}},
			"reject":    {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "owner", "admin"}},
		},
		"MR_CREATED": {
			"start_review": {nextWorkflowStatus: "IN_REVIEW", requiredRoles: []string{"maintainer", "reviewer", "pm", "owner", "admin"}},
			"reject":       {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "maintainer", "owner", "admin"}},
		},
		"IN_REVIEW": {
			"mark_merged": {nextWorkflowStatus: "MERGED", requiredRoles: []string{"maintainer", "reviewer", "owner", "admin"}},
			"reject":      {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "maintainer", "reviewer", "owner", "admin"}},
		},
		"MERGED": {
			"reopen": {nextWorkflowStatus: "PM_REVIEW", requiredRoles: []string{"pm", "maintainer", "owner", "admin"}},
		},
		"REJECTED": {
			"reopen": {nextWorkflowStatus: "DRAFT", requiredRoles: []string{"pm", "maintainer", "owner", "admin"}},
		},
	},
	"architecture_review_subtask": {
		"PENDING": {
			"approve_architecture_review":    {nextWorkflowStatus: "ARCHITECTURE_READY", reviewStatus: "APPROVED", requiredRoles: []string{"backend_reviewer", "frontend_reviewer", "owner", "admin"}},
			"request_architecture_changes":   {nextWorkflowStatus: "ARCHITECTURE_READY", reviewStatus: "REQUEST_CHANGES", requiredRoles: []string{"backend_reviewer", "frontend_reviewer", "owner", "admin"}},
			"reject_architecture_review":     {nextWorkflowStatus: "ARCHITECTURE_READY", reviewStatus: "REJECTED", requiredRoles: []string{"backend_reviewer", "frontend_reviewer", "owner", "admin"}},
		},
	},
	"coding_plan_subtask": {
		"READY_FOR_DEV": {
			"submit_coding_plan": {nextWorkflowStatus: "READY_FOR_DEV", requiredRoles: []string{"pm", "owner", "admin"}, codingPlanReady: boolPtr(true)},
			"reject":             {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "owner", "admin"}},
		},
	},
	"implementation_subtask": {
		"READY_FOR_DEV": {
			"claim_task": {nextWorkflowStatus: "DEV_CLAIMED", requiredRoles: []string{"backend_developer", "frontend_developer", "owner", "admin"}},
			"reject":     {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "owner", "admin"}},
		},
		"DEV_CLAIMED": {
			"approve_coding": {nextWorkflowStatus: "CODING", requiredRoles: []string{"backend_developer", "frontend_developer", "owner", "admin"}},
			"reject":         {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "owner", "admin"}},
		},
		"CODING": {
			"start_testing": {nextWorkflowStatus: "TESTING", requiredRoles: []string{"backend_developer", "frontend_developer", "owner", "admin"}},
			"reject":        {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "owner", "admin"}},
		},
		"TESTING": {
			"attach_mr": {nextWorkflowStatus: "MR_CREATED", requiredRoles: []string{"backend_developer", "frontend_developer", "owner", "admin"}},
			"reject":    {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "owner", "admin"}},
		},
		"MR_CREATED": {
			"start_review": {nextWorkflowStatus: "IN_REVIEW", requiredRoles: []string{"maintainer", "reviewer", "pm", "owner", "admin"}},
			"reject":       {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "maintainer", "owner", "admin"}},
		},
		"IN_REVIEW": {
			"mark_merged": {nextWorkflowStatus: "MERGED", requiredRoles: []string{"maintainer", "reviewer", "owner", "admin"}},
			"reject":      {nextWorkflowStatus: "REJECTED", requiredRoles: []string{"pm", "maintainer", "reviewer", "owner", "admin"}},
		},
		"MERGED": {
			"reopen": {nextWorkflowStatus: "PM_REVIEW", requiredRoles: []string{"pm", "maintainer", "owner", "admin"}},
		},
		"REJECTED": {
			"reopen": {nextWorkflowStatus: "DRAFT", requiredRoles: []string{"pm", "maintainer", "owner", "admin"}},
		},
	},
}

func boolPtr(v bool) *bool { return &v }

// resolveWorkflowRoles reads the user's workflow roles from team settings.
func resolveWorkflowRoles(team *store.TeamData, userID string) []string {
	if team == nil || len(team.Settings) == 0 {
		return nil
	}
	var settings struct {
		EngineeringWorkflow struct {
			Users map[string][]string `json:"users"`
		} `json:"engineeringWorkflow"`
	}
	if err := json.Unmarshal(team.Settings, &settings); err != nil {
		return nil
	}
	if roles, ok := settings.EngineeringWorkflow.Users[userID]; ok {
		return roles
	}
	return nil
}

func teamRoleFromSettings(team *store.TeamData, userID string) string {
	if team == nil || len(team.Members) == 0 {
		return ""
	}
	for _, member := range team.Members {
		if member.AgentKey == userID || member.DisplayName == userID {
			return member.Role
		}
	}
	return ""
}

func hasWorkflowRole(roles []string, want string) bool {
	for _, role := range roles {
		if role == want {
			return true
		}
	}
	return false
}

// isOwnerOrAdmin returns true if the user has system-level override permissions.
func isOwnerOrAdmin(clientIsOwner bool, clientIsAdmin bool) bool {
	return clientIsOwner || clientIsAdmin
}

// canUserPerformAction checks whether the caller's workflow roles grant permission
// for the target action. owner/admin override all checks.
func canUserPerformAction(requiredRoles []string, workflowRoles []string, clientIsOwner bool, clientIsAdmin bool) bool {
	if isOwnerOrAdmin(clientIsOwner, clientIsAdmin) {
		return true
	}
	for _, required := range requiredRoles {
		for _, userRole := range workflowRoles {
			if required == userRole {
				return true
			}
		}
	}
	return false
}

func validateWorkflowActor(taskType, action string, metadata map[string]any, actor workflowActorContext) error {
	if actor.IsOwner || actor.IsAdmin {
		return nil
	}
	pmOwnerUserID, _ := metadata["pmOwnerUserId"].(string)
	assigneeUserID, _ := metadata["assigneeUserId"].(string)
	reviewerUserID, _ := metadata["reviewerUserId"].(string)
	discipline, _ := metadata["discipline"].(string)
	architectureAgentKey, _ := metadata["architectureAgentKey"].(string)
	assignedAgentKey, _ := metadata["assignedAgentKey"].(string)

	switch action {
	case "submit_for_pm_review", "request_architecture", "pm_approve", "assign_developer":
		if actor.UserID == pmOwnerUserID || hasWorkflowRole(actor.WorkflowRoles, "pm") {
			return nil
		}
		return fmt.Errorf("only assigned Human PM can perform this action")
	case "submit_architecture":
		if actor.AgentKey != "" && actor.AgentKey == architectureAgentKey {
			return nil
		}
		if hasWorkflowRole(actor.WorkflowRoles, "architecture_agent") || hasWorkflowRole(actor.WorkflowRoles, "pm") {
			return nil
		}
		return fmt.Errorf("only architecture agent or PM can submit architecture")
	case "approve_architecture_review", "request_architecture_changes", "reject_architecture_review":
		if reviewerUserID != "" && actor.UserID != reviewerUserID {
			return fmt.Errorf("only assigned reviewer can perform review actions")
		}
		switch discipline {
		case "backend":
			if hasWorkflowRole(actor.WorkflowRoles, "backend_reviewer") {
				return nil
			}
			return fmt.Errorf("only assigned Backend Reviewer can approve this review")
		case "frontend":
			if hasWorkflowRole(actor.WorkflowRoles, "frontend_reviewer") {
				return nil
			}
			return fmt.Errorf("only assigned Frontend Reviewer can approve this review")
		default:
			return fmt.Errorf("architecture review discipline is required")
		}
	case "claim_task", "approve_coding", "start_testing", "attach_mr":
		if assigneeUserID != "" && actor.UserID == assigneeUserID {
			return nil
		}
		return fmt.Errorf("only assigned developer can perform this action")
	case "submit_coding_plan":
		if actor.AgentKey != "" && actor.AgentKey == assignedAgentKey {
			return nil
		}
		if hasWorkflowRole(actor.WorkflowRoles, "pm") {
			return nil
		}
		return fmt.Errorf("only assigned coding-plan agent or PM can submit coding plan")
	case "start_review", "mark_merged":
		if hasWorkflowRole(actor.WorkflowRoles, "maintainer") || hasWorkflowRole(actor.WorkflowRoles, "backend_reviewer") || hasWorkflowRole(actor.WorkflowRoles, "frontend_reviewer") || actor.TeamRole == store.TeamRoleReviewer || actor.TeamRole == store.TeamRoleLead {
			return nil
		}
		if action == "start_review" && hasWorkflowRole(actor.WorkflowRoles, "pm") {
			return nil
		}
		return fmt.Errorf("only maintainer or reviewer can perform this action")
	case "reject":
		if hasWorkflowRole(actor.WorkflowRoles, "pm") || hasWorkflowRole(actor.WorkflowRoles, "maintainer") || hasWorkflowRole(actor.WorkflowRoles, "backend_reviewer") || hasWorkflowRole(actor.WorkflowRoles, "frontend_reviewer") || actor.UserID == pmOwnerUserID {
			return nil
		}
		return fmt.Errorf("only PM, maintainer, or reviewer can reject this task")
	case "reopen":
		if hasWorkflowRole(actor.WorkflowRoles, "pm") || hasWorkflowRole(actor.WorkflowRoles, "maintainer") || actor.UserID == pmOwnerUserID {
			return nil
		}
		return fmt.Errorf("only PM or maintainer can reopen this task")
	}
	_ = taskType
	return nil
}

func validateWorkflowPayload(taskType, action string, metadata map[string]any, payload map[string]any, comment string) error {
	getString := func(key string) string {
		if payload != nil {
			if v, _ := payload[key].(string); v != "" {
				return v
			}
		}
		v, _ := metadata[key].(string)
		return v
	}
	getBool := func(key string) bool {
		if payload != nil {
			if v, ok := payload[key].(bool); ok {
				return v
			}
		}
		v, _ := metadata[key].(bool)
		return v
	}

	switch action {
	case "pm_approve":
		if getBool("architectureRequired") && !getBool("architectureApproved") {
			return fmt.Errorf("architecture approval is required before PM approval")
		}
	case "assign_developer":
		if getString("assigneeUserId") == "" && getString("beDeveloperUserId") == "" && getString("feDeveloperUserId") == "" {
			return fmt.Errorf("developer assignment is required")
		}
	case "submit_coding_plan":
		if taskType != "coding_plan_subtask" {
			return fmt.Errorf("submit_coding_plan requires coding_plan_subtask")
		}
		if !getBool("planOnly") {
			return fmt.Errorf("planOnly must be true")
		}
		if getBool("allowSampleCode") {
			return fmt.Errorf("allowSampleCode must be false")
		}
		if getString("codingPlan") == "" {
			return fmt.Errorf("codingPlan is required")
		}
	case "attach_mr":
		if getString("mergeRequestUrl") == "" {
			return fmt.Errorf("mergeRequestUrl is required before attaching MR")
		}
	case "mark_merged":
		if getString("mergeRequestUrl") == "" {
			return fmt.Errorf("mergeRequestUrl is required before marking task as merged")
		}
		if getString("mergedAt") == "" {
			return fmt.Errorf("mergedAt is required before marking task as merged")
		}
	case "reject":
		if strings.TrimSpace(comment) == "" && getString("reason") == "" {
			return fmt.Errorf("comment or reason is required to reject")
		}
	case "reopen":
		if !getBool("reopen") || !getBool("approvedByHuman") || getString("reopenReason") == "" {
			return fmt.Errorf("reopen requires reopen=true, approvedByHuman=true, and reopenReason")
		}
	}
	return nil
}

// validateTransition looks up the transition rule and checks the caller's permission.
// Returns the rule if valid, or an error describing which permission is missing.
func validateTransition(
	taskType string,
	currentWorkflowStatus string,
	currentReviewStatus string,
	action string,
	clientIsOwner bool,
	clientIsAdmin bool,
	workflowRoles []string,
) (workflowTransitionRule, error) {
	taskTransitions, ok := transitionTable[taskType]
	if !ok {
		return workflowTransitionRule{}, fmt.Errorf("unknown task type %q for workflow transitions", taskType)
	}

	// For architecture_review_subtask, the "status" is the reviewStatus field.
	statusKey := currentWorkflowStatus
	if taskType == "architecture_review_subtask" {
		statusKey = currentReviewStatus
		if statusKey == "" {
			statusKey = "PENDING"
		}
	}

	statusTransitions, ok := taskTransitions[statusKey]
	if !ok {
		return workflowTransitionRule{}, fmt.Errorf("no transitions from status %q for task type %q", statusKey, taskType)
	}

	rule, ok := statusTransitions[action]
	if !ok {
		return workflowTransitionRule{}, fmt.Errorf("action %q is not allowed from status %q for task type %q", action, statusKey, taskType)
	}

	if !canUserPerformAction(rule.requiredRoles, workflowRoles, clientIsOwner, clientIsAdmin) {
		// Build a human-readable denied message.
		return workflowTransitionRule{}, fmt.Errorf(
			"permission denied: action %q requires one of roles %v; your workflow roles are %v",
			action, rule.requiredRoles, workflowRoles,
		)
	}

	return rule, nil
}

// validateDisciplineGuard checks that the caller's workflow roles match the
// task's discipline for discipline-specific actions.
func validateDisciplineGuard(discipline string, workflowRoles []string, clientIsOwner bool, clientIsAdmin bool) error {
	if clientIsOwner || clientIsAdmin {
		return nil
	}
	switch discipline {
	case "backend":
		for _, r := range workflowRoles {
			if r == "backend_reviewer" || r == "backend_developer" {
				return nil
			}
		}
		return fmt.Errorf("this task is backend discipline; your workflow roles %v do not include a backend role", workflowRoles)
	case "frontend":
		for _, r := range workflowRoles {
			if r == "frontend_reviewer" || r == "frontend_developer" {
				return nil
			}
		}
		return fmt.Errorf("this task is frontend discipline; your workflow roles %v do not include a frontend role", workflowRoles)
	}
	return nil
}

// validateAssigneeGuard checks that the caller is the designated assignee for
// the task (unless owner/admin).
func validateAssigneeGuard(assigneeUserID string, currentUserID string, clientIsOwner bool, clientIsAdmin bool) error {
	if clientIsOwner || clientIsAdmin {
		return nil
	}
	if assigneeUserID != "" && assigneeUserID != currentUserID {
		return fmt.Errorf("only the assigned developer (%s) can perform this action", assigneeUserID)
	}
	if assigneeUserID == "" {
		return fmt.Errorf("this task has no assignee set; use assign-user first")
	}
	return nil
}

// validateReviewerGuard checks that the caller is the designated reviewer for
// architecture review subtasks (unless owner/admin).
func validateReviewerGuard(reviewerUserID string, currentUserID string, clientIsOwner bool, clientIsAdmin bool) error {
	if clientIsOwner || clientIsAdmin {
		return nil
	}
	if reviewerUserID != "" && reviewerUserID != currentUserID {
		return fmt.Errorf("only the assigned reviewer (%s) can perform review actions", reviewerUserID)
	}
	return nil
}

// resolveWorkflowUserId looks up the current user id and role information from the gateway client.
// The TeamsMethods struct holds a reference to the client via the gateway method signature.
func (m *TeamsMethods) resolveWorkflowContext(ctx context.Context, team *store.TeamData, userID string, isOwner bool, isAdmin bool) ([]string, error) {
	// Resolve workflow roles from team settings
	roles := resolveWorkflowRoles(team, userID)
	return roles, nil
}
