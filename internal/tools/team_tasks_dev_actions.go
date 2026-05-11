package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/store"
)

func (t *TeamTasksTool) executeListMyTasks(ctx context.Context, args map[string]any) *Result {
	team, _, err := t.manager.ResolveTeam(ctx)
	if err != nil {
		return ErrorResult(err.Error())
	}
	userID := store.UserIDFromContext(ctx)

	tasks, err := t.manager.Store().ListTasks(ctx, team.ID, "newest", "all", "", "", "", 100, 0)
	if err != nil {
		return ErrorResult("failed to list tasks: " + err.Error())
	}

	var myTasks []taskListItem
	for _, task := range tasks {
		tt, _ := task.Metadata["taskType"].(string)
		if tt != "implementation_subtask" {
			continue
		}
		assignedUserID, _ := task.Metadata["assigneeUserId"].(string)
		if assignedUserID != userID && task.AssigneeUserID != userID {
			continue
		}
		wfStatus, _ := task.Metadata["workflowStatus"].(string)
		if wfStatus != "READY_FOR_DEV" && wfStatus != "DEV_CLAIMED" &&
			wfStatus != "CODING" && wfStatus != "TESTING" &&
			wfStatus != "MR_CREATED" && wfStatus != "IN_REVIEW" {
			continue
		}
		myTasks = append(myTasks, t.toListItem(ctx, task))
	}

	b, _ := json.MarshalIndent(myTasks, "", "  ")
	return NewResult(string(b))
}

func (t *TeamTasksTool) executeGetTaskPackage(ctx context.Context, args map[string]any) *Result {
	team, _, err := t.manager.ResolveTeam(ctx)
	if err != nil {
		return ErrorResult(err.Error())
	}
	taskIDStr, _ := args["task_id"].(string)
	if taskIDStr == "" {
		return ErrorResult("task_id is required")
	}
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		return ErrorResult("invalid task_id: " + err.Error())
	}

	task, err := t.manager.Store().GetTask(ctx, taskID)
	if err != nil {
		return ErrorResult("task not found: " + err.Error())
	}
	if task.TeamID != team.ID {
		return ErrorResult("task does not belong to your team")
	}

	pkg := map[string]any{
		"task": t.toDetailItem(ctx, task),
	}

	if task.ParentID != nil {
		parent, err := t.manager.Store().GetTask(ctx, *task.ParentID)
		if err == nil && parent.TeamID == team.ID {
			pkg["parent_task"] = t.toDetailItem(ctx, parent)
		}
	}

	b, _ := json.MarshalIndent(pkg, "", "  ")
	return NewResult(string(b))
}

func (t *TeamTasksTool) executeDevClaim(ctx context.Context, args map[string]any) *Result {
	team, _, err := t.manager.ResolveTeam(ctx)
	if err != nil {
		return ErrorResult(err.Error())
	}
	taskIDStr, _ := args["task_id"].(string)
	if taskIDStr == "" {
		return ErrorResult("task_id is required")
	}
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		return ErrorResult("invalid task_id: " + err.Error())
	}

	task, err := t.manager.Store().GetTask(ctx, taskID)
	if err != nil {
		return ErrorResult("task not found: " + err.Error())
	}
	if task.TeamID != team.ID {
		return ErrorResult("task does not belong to your team")
	}

	metadata := make(map[string]any, len(task.Metadata)+3)
	for k, v := range task.Metadata {
		metadata[k] = v
	}
	metadata["workflowStatus"] = "DEV_CLAIMED"
	metadata["claimedBy"] = store.UserIDFromContext(ctx)
	metadata["claimedAt"] = time.Now().UTC().Format(time.RFC3339)

	if err := t.manager.Store().UpdateTask(ctx, taskID, map[string]any{"metadata": metadata}); err != nil {
		return ErrorResult("failed to claim task: " + err.Error())
	}

	return NewResult(fmt.Sprintf("Task %s claimed successfully", task.Identifier))
}

func (t *TeamTasksTool) executeDevStatusUpdate(ctx context.Context, args map[string]any) *Result {
	team, _, err := t.manager.ResolveTeam(ctx)
	if err != nil {
		return ErrorResult(err.Error())
	}
	taskIDStr, _ := args["task_id"].(string)
	if taskIDStr == "" {
		return ErrorResult("task_id is required")
	}
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		return ErrorResult("invalid task_id: " + err.Error())
	}
	newStatus, _ := args["workflowStatus"].(string)
	if newStatus == "" {
		return ErrorResult("workflowStatus is required")
	}

	allowed := map[string][]string{
		"READY_FOR_DEV": {"DEV_CLAIMED", "REJECTED"},
		"DEV_CLAIMED":   {"CODING", "REJECTED"},
		"CODING":        {"TESTING", "REJECTED"},
		"TESTING":       {"MR_CREATED", "REJECTED"},
		"MR_CREATED":    {"IN_REVIEW", "REJECTED"},
		"IN_REVIEW":     {"MERGED", "REJECTED"},
	}

	task, err := t.manager.Store().GetTask(ctx, taskID)
	if err != nil {
		return ErrorResult("task not found: " + err.Error())
	}
	if task.TeamID != team.ID {
		return ErrorResult("task does not belong to your team")
	}

	currentStatus, _ := task.Metadata["workflowStatus"].(string)
	allowedNext, ok := allowed[currentStatus]
	if !ok {
		return ErrorResult(fmt.Sprintf("no transitions from status %q", currentStatus))
	}
	valid := false
	for _, s := range allowedNext {
		if s == newStatus {
			valid = true
			break
		}
	}
	if !valid {
		return ErrorResult(fmt.Sprintf("cannot transition from %q to %q. Allowed: %v", currentStatus, newStatus, allowedNext))
	}

	metadata := make(map[string]any, len(task.Metadata)+1)
	for k, v := range task.Metadata {
		metadata[k] = v
	}
	metadata["workflowStatus"] = newStatus

	if err := t.manager.Store().UpdateTask(ctx, taskID, map[string]any{"metadata": metadata}); err != nil {
		return ErrorResult("failed to update status: " + err.Error())
	}

	return NewResult(fmt.Sprintf("Status updated to %s", newStatus))
}

func (t *TeamTasksTool) executeAttachMR(ctx context.Context, args map[string]any) *Result {
	team, _, err := t.manager.ResolveTeam(ctx)
	if err != nil {
		return ErrorResult(err.Error())
	}
	taskIDStr, _ := args["task_id"].(string)
	if taskIDStr == "" {
		return ErrorResult("task_id is required")
	}
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		return ErrorResult("invalid task_id: " + err.Error())
	}
	mrURL, _ := args["mergeRequestUrl"].(string)
	if mrURL == "" {
		return ErrorResult("mergeRequestUrl is required")
	}

	task, err := t.manager.Store().GetTask(ctx, taskID)
	if err != nil {
		return ErrorResult("task not found: " + err.Error())
	}
	if task.TeamID != team.ID {
		return ErrorResult("task does not belong to your team")
	}

	metadata := make(map[string]any, len(task.Metadata)+3)
	for k, v := range task.Metadata {
		metadata[k] = v
	}
	metadata["mergeRequestUrl"] = mrURL
	metadata["workflowStatus"] = "MR_CREATED"
	metadata["mrCreatedAt"] = time.Now().UTC().Format(time.RFC3339)

	if err := t.manager.Store().UpdateTask(ctx, taskID, map[string]any{"metadata": metadata}); err != nil {
		return ErrorResult("failed to attach MR: " + err.Error())
	}

	return NewResult(fmt.Sprintf("MR attached to task %s", task.Identifier))
}

func (t *TeamTasksTool) executeSubmitCodingPlan(ctx context.Context, args map[string]any) *Result {
	team, _, err := t.manager.ResolveTeam(ctx)
	if err != nil {
		return ErrorResult(err.Error())
	}
	taskIDStr, _ := args["task_id"].(string)
	if taskIDStr == "" {
		return ErrorResult("task_id is required")
	}
	plan, _ := args["text"].(string)
	if plan == "" {
		return ErrorResult("text is required with the coding plan")
	}
	taskID, err := uuid.Parse(taskIDStr)
	if err != nil {
		return ErrorResult("invalid task_id: " + err.Error())
	}

	task, err := t.manager.Store().GetTask(ctx, taskID)
	if err != nil {
		return ErrorResult("task not found: " + err.Error())
	}
	if task.TeamID != team.ID {
		return ErrorResult("task does not belong to your team")
	}
	if task.Metadata == nil {
		return ErrorResult("task metadata is required")
	}
	taskType, _ := task.Metadata["taskType"].(string)
	if taskType != "coding_plan_subtask" {
		return ErrorResult("submit_coding_plan requires coding_plan_subtask")
	}
	planOnly, _ := task.Metadata["planOnly"].(bool)
	if !planOnly {
		return ErrorResult("planOnly must be true")
	}
	allowSampleCode, _ := task.Metadata["allowSampleCode"].(bool)
	if allowSampleCode {
		return ErrorResult("allowSampleCode must be false")
	}

	metadata := make(map[string]any, len(task.Metadata)+3)
	for k, v := range task.Metadata {
		metadata[k] = v
	}
	metadata["codingPlan"] = plan
	metadata["codingPlanReady"] = true
	metadata["workflowStatus"] = "READY_FOR_DEV"

	if err := t.manager.Store().UpdateTask(ctx, taskID, map[string]any{"metadata": metadata}); err != nil {
		return ErrorResult("failed to submit coding plan: " + err.Error())
	}

	return NewResult(fmt.Sprintf("Coding plan submitted for task %s", task.Identifier))
}
