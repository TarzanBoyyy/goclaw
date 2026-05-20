package engineering

import "slices"

import "fmt"

// validTransitions defines the allowed status transitions per spec §5.3.
var validTransitions = map[string][]string{
	SubtaskStatusDraft:             {SubtaskStatusNeedClarification, SubtaskStatusReady, SubtaskStatusCancelled},
	SubtaskStatusNeedClarification: {SubtaskStatusReady, SubtaskStatusCancelled},
	SubtaskStatusReady:             {SubtaskStatusInProgress, SubtaskStatusBlocked, SubtaskStatusCancelled},
	SubtaskStatusInProgress:        {SubtaskStatusInReview, SubtaskStatusBlocked, SubtaskStatusNeedClarification, SubtaskStatusCancelled},
	SubtaskStatusInReview:          {SubtaskStatusInProgress, SubtaskStatusQATesting, SubtaskStatusBlocked, SubtaskStatusCancelled},
	SubtaskStatusQATesting:         {SubtaskStatusInProgress, SubtaskStatusCompleted, SubtaskStatusBlocked, SubtaskStatusCancelled},
	SubtaskStatusBlocked:           {SubtaskStatusReady, SubtaskStatusInProgress, SubtaskStatusNeedClarification, SubtaskStatusCancelled},
	SubtaskStatusCompleted:         {}, // terminal
	SubtaskStatusCancelled:         {}, // terminal
}

// ValidateTransition returns nil if the from→to transition is allowed,
// or ErrInvalidTransition otherwise.
func ValidateTransition(from, to string) error {
	allowed, ok := validTransitions[from]
	if !ok {
		return fmt.Errorf("%w: unknown from status %q", ErrInvalidTransition, from)
	}
	if slices.Contains(allowed, to) {
		return nil
	}
	return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, from, to)
}

// IsValidStatus returns true if s is a known subtask status.
func IsValidStatus(s string) bool {
	_, ok := validTransitions[s]
	return ok
}
