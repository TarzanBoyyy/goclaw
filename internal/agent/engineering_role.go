package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/engineering"
)

type engineeringRoleConfig struct {
	AgentType string `json:"agent_type"`
}

// EngineeringRoleSection returns the engineering role section to inject
// into the system prompt, or an empty string if conditions are not met.
func EngineeringRoleSection(ctx context.Context, agentType string, parentTaskID string, subtasks []engineering.EngineeringSubtask) string {
	_ = ctx
	if agentType == "" {
		return ""
	}

	allowedType := subtaskTypeForAgent(agentType)
	if allowedType == "" {
		return ""
	}

	ordered := append([]engineering.EngineeringSubtask(nil), subtasks...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].SortOrder == ordered[j].SortOrder {
			return ordered[i].ID.String() < ordered[j].ID.String()
		}
		return ordered[i].SortOrder < ordered[j].SortOrder
	})

	var assigned *engineering.EngineeringSubtask
	for i := range ordered {
		s := &ordered[i]
		if s.SubtaskType == allowedType && s.Status != engineering.SubtaskStatusCompleted && s.Status != engineering.SubtaskStatusCancelled {
			assigned = s
			break
		}
	}

	var sb strings.Builder
	sb.WriteString("## Engineering Role\n\n")
	sb.WriteString(fmt.Sprintf("You are acting as: **%s** on this engineering task.\n\n", formatAgentRole(agentType)))
	if assigned != nil {
		sb.WriteString(fmt.Sprintf("Assigned subtask: **%s** (status: %s)\n", assigned.Title, assigned.Status))
	} else {
		sb.WriteString("Assigned subtask: none explicitly assigned yet\n")
	}
	if parentTaskID != "" {
		sb.WriteString(fmt.Sprintf("Parent task: %s\n\n", parentTaskID))
	}

	sb.WriteString("### Allowed Actions\n")
	if perm, ok := engineering.AgentPermissions[agentType]; ok {
		sb.WriteString(fmt.Sprintf("- Subtask types: %s\n", strings.Join(perm.AllowedSubtaskTypes, ", ")))
		sb.WriteString(fmt.Sprintf("- Target statuses: %s\n", strings.Join(perm.AllowedToStatuses, ", ")))
		sb.WriteString(fmt.Sprintf("- Document types: %s\n", strings.Join(perm.CanEditDocTypes, ", ")))
		sb.WriteString(fmt.Sprintf("- Add repo links: %v\n", perm.CanAddRepoLinks))
	}

	sb.WriteString("\n### You may NOT\n")
	sb.WriteString("- Set any subtask to COMPLETED (human gate required)\n")
	sb.WriteString("- Advance another agent's subtask\n")
	sb.WriteString("- Directly modify parent task status\n")

	return sb.String()
}

// EngineeringAgentTypeFromConfig extracts the engineering role agent_type from
// an agent's other_config JSON bag.
func EngineeringAgentTypeFromConfig(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}
	var cfg engineeringRoleConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return ""
	}
	return strings.TrimSpace(cfg.AgentType)
}

func subtaskTypeForAgent(agentType string) string {
	switch agentType {
	case "pm":
		return engineering.SubtaskTypePMAnalysis
	case "architect":
		return engineering.SubtaskTypeArchitecture
	case "developer":
		return engineering.SubtaskTypeImplementation
	case "reviewer":
		return engineering.SubtaskTypeReview
	case "qa":
		return engineering.SubtaskTypeQA
	case "devops":
		return engineering.SubtaskTypeDeploy
	default:
		return ""
	}
}

func formatAgentRole(agentType string) string {
	switch agentType {
	case "pm":
		return "Product Manager"
	case "architect":
		return "Architect"
	case "developer":
		return "Developer"
	case "reviewer":
		return "Reviewer"
	case "qa":
		return "QA Engineer"
	case "devops":
		return "DevOps"
	case "admin":
		return "Admin"
	default:
		return agentType
	}
}

func parseTaskID(taskID string) (uuid.UUID, error) {
	if taskID == "" {
		return uuid.Nil, fmt.Errorf("task id is required")
	}
	return uuid.Parse(taskID)
}
