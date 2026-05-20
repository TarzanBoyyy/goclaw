package engineering

// statusWeights maps subtask status to a progress weight (0-100).
// Cancelled subtasks are excluded from the denominator entirely.
var statusWeights = map[string]int{
	SubtaskStatusDraft:             0,
	SubtaskStatusNeedClarification: 5,
	SubtaskStatusReady:             10,
	SubtaskStatusInProgress:        50,
	SubtaskStatusInReview:          75,
	SubtaskStatusQATesting:         90,
	SubtaskStatusBlocked:           50, // retain current weight
	SubtaskStatusCompleted:         100,
	// SubtaskStatusCancelled is excluded from denominator
}

// Calculate computes the aggregate progress for a set of subtasks.
// Cancelled subtasks are excluded from the denominator.
func Calculate(subtasks []EngineeringSubtask) ProgressResult {
	if len(subtasks) == 0 {
		return ProgressResult{Percent: 0, Step: "No subtasks"}
	}

	total := 0
	sum := 0
	var currentStep string

	for _, s := range subtasks {
		if s.Status == SubtaskStatusCancelled {
			continue // excluded from denominator
		}
		w, ok := statusWeights[s.Status]
		if !ok {
			w = 0
		}
		sum += w
		total++

		// Track the "current step" as the first non-completed, non-cancelled subtask.
		if currentStep == "" && s.Status != SubtaskStatusCompleted && s.Status != SubtaskStatusCancelled {
			currentStep = s.Title
		}
	}

	if total == 0 {
		// All subtasks are cancelled.
		return ProgressResult{Percent: 0, Step: "All cancelled"}
	}

	percent := sum / total
	if currentStep == "" {
		currentStep = "All complete"
	}
	return ProgressResult{Percent: percent, Step: currentStep}
}
