package engineering

import "errors"

// Domain errors for the engineering workflow subsystem.
var (
	// ErrSubtaskNotFound is returned when a subtask cannot be found.
	ErrSubtaskNotFound = errors.New("engineering subtask not found")

	// ErrParentTaskNotFound is returned when the parent task cannot be found.
	ErrParentTaskNotFound = errors.New("parent task not found")

	// ErrInvalidTransition is returned when a status transition is not allowed.
	ErrInvalidTransition = errors.New("invalid status transition")

	// ErrUnauthorizedTransition is returned when the agent type is not permitted
	// to perform the requested status transition or document edit.
	ErrUnauthorizedTransition = errors.New("agent type not authorized for this transition")

	// ErrGateRequiresHuman is returned when an agent attempts to set a subtask
	// to COMPLETED, which is a human-gate-only transition.
	ErrGateRequiresHuman = errors.New("this transition requires human approval via the UI")

	// ErrDocumentNotFound is returned when a document cannot be found.
	ErrDocumentNotFound = errors.New("engineering document not found")

	// ErrRepoLinkNotFound is returned when a repo link cannot be found.
	ErrRepoLinkNotFound = errors.New("engineering repo link not found")

	// ErrNotEngineeringEnabled is returned when an operation is attempted on a
	// task that has no engineering subtasks.
	ErrNotEngineeringEnabled = errors.New("task is not engineering-enabled")
)
