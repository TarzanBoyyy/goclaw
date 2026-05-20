package engineering

import (
	"errors"
	"testing"
)

func TestValidateTransition_ValidCases(t *testing.T) {
	cases := []struct {
		from string
		to   string
	}{
		{SubtaskStatusDraft, SubtaskStatusReady},
		{SubtaskStatusDraft, SubtaskStatusNeedClarification},
		{SubtaskStatusDraft, SubtaskStatusCancelled},
		{SubtaskStatusNeedClarification, SubtaskStatusReady},
		{SubtaskStatusNeedClarification, SubtaskStatusCancelled},
		{SubtaskStatusReady, SubtaskStatusInProgress},
		{SubtaskStatusReady, SubtaskStatusBlocked},
		{SubtaskStatusReady, SubtaskStatusCancelled},
		{SubtaskStatusInProgress, SubtaskStatusInReview},
		{SubtaskStatusInProgress, SubtaskStatusBlocked},
		{SubtaskStatusInProgress, SubtaskStatusNeedClarification},
		{SubtaskStatusInProgress, SubtaskStatusCancelled},
		{SubtaskStatusInReview, SubtaskStatusInProgress},
		{SubtaskStatusInReview, SubtaskStatusQATesting},
		{SubtaskStatusInReview, SubtaskStatusBlocked},
		{SubtaskStatusInReview, SubtaskStatusCancelled},
		{SubtaskStatusQATesting, SubtaskStatusInProgress},
		{SubtaskStatusQATesting, SubtaskStatusCompleted},
		{SubtaskStatusQATesting, SubtaskStatusBlocked},
		{SubtaskStatusQATesting, SubtaskStatusCancelled},
		{SubtaskStatusBlocked, SubtaskStatusReady},
		{SubtaskStatusBlocked, SubtaskStatusInProgress},
		{SubtaskStatusBlocked, SubtaskStatusNeedClarification},
		{SubtaskStatusBlocked, SubtaskStatusCancelled},
	}
	for _, tc := range cases {
		t.Run(tc.from+"->"+tc.to, func(t *testing.T) {
			if err := ValidateTransition(tc.from, tc.to); err != nil {
				t.Errorf("expected valid transition, got: %v", err)
			}
		})
	}
}

func TestValidateTransition_InvalidCases(t *testing.T) {
	cases := []struct {
		from string
		to   string
	}{
		{SubtaskStatusCompleted, SubtaskStatusInProgress},
		{SubtaskStatusCompleted, SubtaskStatusDraft},
		{SubtaskStatusCancelled, SubtaskStatusReady},
		{SubtaskStatusCancelled, SubtaskStatusInProgress},
		{SubtaskStatusDraft, SubtaskStatusInProgress},
		{SubtaskStatusDraft, SubtaskStatusCompleted},
		{SubtaskStatusReady, SubtaskStatusCompleted},
		{SubtaskStatusInProgress, SubtaskStatusDraft},
	}
	for _, tc := range cases {
		t.Run(tc.from+"->"+tc.to, func(t *testing.T) {
			err := ValidateTransition(tc.from, tc.to)
			if err == nil {
				t.Errorf("expected invalid transition error, got nil")
			}
			if !errors.Is(err, ErrInvalidTransition) {
				t.Errorf("expected ErrInvalidTransition, got: %v", err)
			}
		})
	}
}

func TestValidateTransition_UnknownFromStatus(t *testing.T) {
	err := ValidateTransition("UNKNOWN_STATUS", SubtaskStatusReady)
	if err == nil {
		t.Fatal("expected error for unknown from status")
	}
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("expected ErrInvalidTransition, got: %v", err)
	}
}

func TestIsValidStatus(t *testing.T) {
	valid := []string{
		SubtaskStatusDraft, SubtaskStatusNeedClarification, SubtaskStatusReady,
		SubtaskStatusInProgress, SubtaskStatusInReview, SubtaskStatusQATesting,
		SubtaskStatusBlocked, SubtaskStatusCompleted, SubtaskStatusCancelled,
	}
	for _, s := range valid {
		if !IsValidStatus(s) {
			t.Errorf("expected %q to be valid", s)
		}
	}
	if IsValidStatus("BANANAS") {
		t.Error("expected BANANAS to be invalid")
	}
}
