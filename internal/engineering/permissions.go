package engineering

import "slices"

import "fmt"

// AgentPermission defines what an agent type is allowed to do.
type AgentPermission struct {
	AllowedSubtaskTypes []string
	AllowedToStatuses   []string
	CanEditDocTypes     []string
	CanAddRepoLinks     bool
	CanResolveBlocked   bool
}

// AgentPermissions maps agent_type → permission rules per spec §11.4.
var AgentPermissions = map[string]AgentPermission{
	"pm": {
		AllowedSubtaskTypes: []string{SubtaskTypePMAnalysis, SubtaskTypePlanning},
		AllowedToStatuses:   []string{SubtaskStatusDraft, SubtaskStatusNeedClarification, SubtaskStatusInProgress, SubtaskStatusBlocked, SubtaskStatusCancelled},
		CanEditDocTypes:     []string{DocTypePMAnalysis, DocTypeFullDescription},
		CanAddRepoLinks:     false,
		CanResolveBlocked:   false,
	},
	"architect": {
		AllowedSubtaskTypes: []string{SubtaskTypeArchitecture, SubtaskTypeCodeReview},
		AllowedToStatuses:   []string{SubtaskStatusDraft, SubtaskStatusReady, SubtaskStatusInProgress, SubtaskStatusInReview, SubtaskStatusNeedClarification, SubtaskStatusBlocked, SubtaskStatusCancelled},
		CanEditDocTypes:     []string{DocTypeArchitecturePlan, DocTypeArchitecturePackage, DocTypeReviewNotes, DocTypeReviewResult},
		CanAddRepoLinks:     false,
		CanResolveBlocked:   true,
	},
	"developer": {
		AllowedSubtaskTypes: []string{SubtaskTypeImplementation, SubtaskTypeBackendImplementation, SubtaskTypeFrontendImplementation},
		AllowedToStatuses:   []string{SubtaskStatusReady, SubtaskStatusInProgress, SubtaskStatusInReview, SubtaskStatusBlocked, SubtaskStatusNeedClarification, SubtaskStatusCancelled},
		CanEditDocTypes:     []string{DocTypeCodingPlan, DocTypeImplementationResult},
		CanAddRepoLinks:     true,
		CanResolveBlocked:   true,
	},
	"reviewer": {
		AllowedSubtaskTypes: []string{SubtaskTypeReview, SubtaskTypeCodeReview},
		AllowedToStatuses:   []string{SubtaskStatusInReview, SubtaskStatusBlocked, SubtaskStatusCancelled},
		CanEditDocTypes:     []string{DocTypeReviewNotes, DocTypeReviewResult},
		CanAddRepoLinks:     false,
		CanResolveBlocked:   true,
	},
	"qa": {
		AllowedSubtaskTypes: []string{SubtaskTypeQA, SubtaskTypeQATesting},
		AllowedToStatuses:   []string{SubtaskStatusQATesting, SubtaskStatusInProgress, SubtaskStatusBlocked, SubtaskStatusNeedClarification, SubtaskStatusCancelled},
		CanEditDocTypes:     []string{DocTypeQAReport, DocTypeQAResult},
		CanAddRepoLinks:     false,
		CanResolveBlocked:   true,
	},
	"devops": {
		AllowedSubtaskTypes: []string{SubtaskTypeDeploy},
		AllowedToStatuses:   []string{SubtaskStatusReady, SubtaskStatusInProgress, SubtaskStatusBlocked, SubtaskStatusNeedClarification, SubtaskStatusCancelled},
		CanEditDocTypes:     []string{DocTypeRolloutPlan, DocTypeReleaseNote},
		CanAddRepoLinks:     true,
		CanResolveBlocked:   true,
	},
	"admin": {
		// admin has all permissions — checked separately in CheckPermission.
		AllowedSubtaskTypes: nil, // nil = all
		AllowedToStatuses:   nil, // nil = all (except COMPLETED which is always USER-only)
		CanEditDocTypes:     nil, // nil = all
		CanAddRepoLinks:     true,
		CanResolveBlocked:   true,
	},
}

// CheckSubtaskTypePermission returns nil if agentType is allowed to own
// a subtask of the given subtaskType.
func CheckSubtaskTypePermission(agentType, subtaskType string) error {
	if agentType == "admin" {
		return nil
	}
	perm, ok := AgentPermissions[agentType]
	if !ok {
		return fmt.Errorf("%w: unknown agent type %q", ErrUnauthorizedTransition, agentType)
	}
	if slices.Contains(perm.AllowedSubtaskTypes, subtaskType) {
		return nil
	}
	return fmt.Errorf("%w: agent type %q cannot own subtask type %q", ErrUnauthorizedTransition, agentType, subtaskType)
}

// CheckStatusPermission returns nil if agentType is allowed to transition
// a subtask to toStatus. COMPLETED is always rejected for non-USER actors
// (enforced separately via ChangedByType in ChangeStatus).
func CheckStatusPermission(agentType, toStatus string) error {
	// COMPLETED is a human-gate-only transition — never allowed for agents.
	if toStatus == SubtaskStatusCompleted {
		return ErrGateRequiresHuman
	}
	if agentType == "admin" {
		return nil
	}
	perm, ok := AgentPermissions[agentType]
	if !ok {
		return fmt.Errorf("%w: unknown agent type %q", ErrUnauthorizedTransition, agentType)
	}
	if slices.Contains(perm.AllowedToStatuses, toStatus) {
		return nil
	}
	return fmt.Errorf("%w: agent type %q cannot transition to %q", ErrUnauthorizedTransition, agentType, toStatus)
}

// CheckDocTypePermission returns nil if agentType is allowed to edit
// a document of the given docType.
func CheckDocTypePermission(agentType, docType string) error {
	if agentType == "admin" {
		return nil
	}
	perm, ok := AgentPermissions[agentType]
	if !ok {
		return fmt.Errorf("%w: unknown agent type %q", ErrUnauthorizedTransition, agentType)
	}
	if slices.Contains(perm.CanEditDocTypes, docType) {
		return nil
	}
	return fmt.Errorf("%w: agent type %q cannot edit doc type %q", ErrUnauthorizedTransition, agentType, docType)
}

// CheckRepoLinkPermission returns nil if agentType is allowed to add repo links.
func CheckRepoLinkPermission(agentType string) error {
	if agentType == "admin" {
		return nil
	}
	perm, ok := AgentPermissions[agentType]
	if !ok {
		return fmt.Errorf("%w: unknown agent type %q", ErrUnauthorizedTransition, agentType)
	}
	if !perm.CanAddRepoLinks {
		return fmt.Errorf("%w: agent type %q cannot add repo links", ErrUnauthorizedTransition, agentType)
	}
	return nil
}
