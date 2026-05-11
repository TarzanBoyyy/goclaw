package methods

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/bus"
	"github.com/nextlevelbuilder/goclaw/internal/gateway"
	"github.com/nextlevelbuilder/goclaw/internal/i18n"
	"github.com/nextlevelbuilder/goclaw/internal/permissions"
	"github.com/nextlevelbuilder/goclaw/internal/store"
	"github.com/nextlevelbuilder/goclaw/pkg/protocol"
)

func (m *TeamsMethods) handleTaskCreate(ctx context.Context, client *gateway.Client, req *protocol.RequestFrame) {
	var params taskCreateParams
	locale, ok := m.parseTaskParams(ctx, client, req, &params)
	if !ok {
		return
	}

	teamID, err := uuid.Parse(params.TeamID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "teamId")))
		return
	}

	if params.Subject == "" {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgRequired, "subject")))
		return
	}
	if len(params.Subject) > 500 {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, "subject too long"))
		return
	}
	if len(params.Description) > maxCommentLength {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, "description too long"))
		return
	}

	taskType := params.TaskType
	if taskType == "" {
		taskType = "general"
	}

	ch := params.Channel
	if ch == "" {
		ch = "dashboard"
	}
	cid := params.ChatID
	if cid == "" {
		cid = teamID.String()
	}

	task := &store.TeamTaskData{
		TeamID:      teamID,
		Subject:     params.Subject,
		Description: params.Description,
		Status:      store.TeamTaskStatusPending,
		Priority:    params.Priority,
		TaskType:    taskType,
		Metadata:    params.Metadata,
		UserID:      client.UserID(),
		Channel:     ch,
		ChatID:      cid,
	}

	if err := m.teamStore.CreateTask(ctx, task); err != nil {
		slog.Warn("teams.tasks.create failed", "team_id", teamID, "error", err)
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		return
	}

	// Auto-assign only when user explicitly specifies an agent.
	// Unassigned tasks stay pending (backlog) — user assigns via UI when ready.
	var autoAssignedAgentID uuid.UUID
	if params.AssignTo != "" {
		agentID, err := uuid.Parse(params.AssignTo)
		if err == nil {
			if err := m.teamStore.AssignTask(ctx, task.ID, agentID, teamID); err != nil {
				slog.Warn("teams.tasks.create auto-assign failed", "task_id", task.ID, "agent_id", agentID, "error", err)
			} else {
				task.Status = store.TeamTaskStatusInProgress
				task.OwnerAgentID = &agentID
				autoAssignedAgentID = agentID
			}
		}
	}

	client.SendResponse(protocol.NewOKResponse(req.ID, map[string]any{"task": task}))

	if m.msgBus != nil {
		m.msgBus.Broadcast(taskBusEvent(protocol.EventTeamTaskCreated, protocol.TeamTaskEventPayload{
			TeamID:     teamID.String(),
			TaskID:     task.ID.String(),
			TaskNumber: task.TaskNumber,
			Subject:    task.Subject,
			Status:     task.Status,
			UserID:     client.UserID(),
			Channel:    ch,
			ChatID:     cid,
			Timestamp:  taskNowUTC(),
			ActorType:  "human",
			ActorID:    client.UserID(),
		}))

		if autoAssignedAgentID != uuid.Nil {
			m.msgBus.Broadcast(taskBusEvent(protocol.EventTeamTaskAssigned, protocol.TeamTaskEventPayload{
				TeamID:        teamID.String(),
				TaskID:        task.ID.String(),
				Status:        store.TeamTaskStatusInProgress,
				OwnerAgentKey: autoAssignedAgentID.String(),
				UserID:        client.UserID(),
				Channel:       ch,
				ChatID:        cid,
				Timestamp:     taskNowUTC(),
				ActorType:     "human",
				ActorID:       client.UserID(),
			}))

			// Dispatch to assigned agent.
			m.dispatchTaskToAgent(ctx, task, task.ID, teamID, autoAssignedAgentID, client.UserID())
		}
	}
}

type taskWorkflowUpdateParams struct {
	TeamID               string         `json:"teamId"`
	TaskID               string         `json:"taskId"`
	WorkflowStatus       string         `json:"workflowStatus"`
	PMApproved           *bool          `json:"pmApproved"`
	ArchitectureApproved *bool          `json:"architectureApproved"`
	Repo                 string         `json:"repo"`
	BaseBranch           string         `json:"baseBranch"`
	BranchName           string         `json:"branchName"`
	MergeRequestURL      *string        `json:"mergeRequestUrl"`
	ArchitecturePackage  map[string]any `json:"architecturePackage"`
}

func (m *TeamsMethods) handleTaskWorkflowUpdate(ctx context.Context, client *gateway.Client, req *protocol.RequestFrame) {
	var params taskWorkflowUpdateParams
	locale, ok := m.parseTaskParams(ctx, client, req, &params)
	if !ok {
		return
	}

	teamID, err := uuid.Parse(params.TeamID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "teamId")))
		return
	}
	taskID, err := uuid.Parse(params.TaskID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "taskId")))
		return
	}
	if params.WorkflowStatus == "" {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgRequired, "workflowStatus")))
		return
	}
	if !(client.IsOwner() || permissions.HasMinRole(client.Role(), permissions.RoleAdmin)) {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrUnauthorized, "workflow update is admin/debug only; use workflow.transition"))
		return
	}

	task, err := m.teamStore.GetTask(ctx, taskID)
	if err != nil {
		if errors.Is(err, store.ErrTaskNotFound) {
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrNotFound, i18n.T(locale, i18n.MsgNotFound, "task", "")))
		} else {
			slog.Warn("teams.tasks.workflow.update get failed", "task_id", taskID, "error", err)
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		}
		return
	}
	if task.TeamID != teamID {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrNotFound, i18n.T(locale, i18n.MsgNotFound, "task", "")))
		return
	}

	metadata := make(map[string]any, len(task.Metadata)+7)
	for k, v := range task.Metadata {
		metadata[k] = v
	}
	metadata["workflowStatus"] = params.WorkflowStatus
	if params.PMApproved != nil {
		metadata["pmApproved"] = *params.PMApproved
	}
	if params.ArchitectureApproved != nil {
		metadata["architectureApproved"] = *params.ArchitectureApproved
	}
	if params.Repo != "" {
		metadata["repo"] = params.Repo
	}
	if params.BaseBranch != "" {
		metadata["baseBranch"] = params.BaseBranch
	}
	if params.BranchName != "" {
		metadata["branchName"] = params.BranchName
	}
	if params.MergeRequestURL != nil {
		metadata["mergeRequestUrl"] = *params.MergeRequestURL
	}
	if params.ArchitecturePackage != nil {
		metadata["architecturePackage"] = params.ArchitecturePackage
	}

	if err := m.teamStore.UpdateTask(ctx, taskID, map[string]any{"metadata": metadata}); err != nil {
		slog.Warn("teams.tasks.workflow.update failed", "task_id", taskID, "error", err)
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		return
	}

	updatedTask, err := m.teamStore.GetTask(ctx, taskID)
	if err != nil {
		slog.Warn("teams.tasks.workflow.update reload failed", "task_id", taskID, "error", err)
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		return
	}

	client.SendResponse(protocol.NewOKResponse(req.ID, map[string]any{"task": updatedTask}))

	if m.msgBus != nil {
		m.msgBus.Broadcast(taskBusEvent(protocol.EventTeamTaskUpdated, protocol.TeamTaskEventPayload{
			TeamID:    teamID.String(),
			TaskID:    taskID.String(),
			TaskNumber: updatedTask.TaskNumber,
			Subject:   updatedTask.Subject,
			Status:    updatedTask.Status,
			UserID:    client.UserID(),
			Channel:   updatedTask.Channel,
			ChatID:    updatedTask.ChatID,
			Timestamp: taskNowUTC(),
			ActorType: "human",
			ActorID:   client.UserID(),
		}))
	}
}

// --- Task Assign User (human developer) ---

type taskAssignUserParams struct {
	TeamID         string `json:"teamId"`
	TaskID         string `json:"taskId"`
	AssigneeUserID string `json:"assigneeUserId"`
	Repo           string `json:"repo"`
	BaseBranch     string `json:"baseBranch"`
	BranchName     string `json:"branchName"`
}

func (m *TeamsMethods) handleTaskAssignUser(ctx context.Context, client *gateway.Client, req *protocol.RequestFrame) {
	var params taskAssignUserParams
	locale, ok := m.parseTaskParams(ctx, client, req, &params)
	if !ok {
		return
	}

	teamID, err := uuid.Parse(params.TeamID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "teamId")))
		return
	}
	taskID, err := uuid.Parse(params.TaskID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "taskId")))
		return
	}

	task, err := m.teamStore.GetTask(ctx, taskID)
	if err != nil {
		if errors.Is(err, store.ErrTaskNotFound) {
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrNotFound, i18n.T(locale, i18n.MsgNotFound, "task", "")))
		} else {
			slog.Warn("teams.tasks.assign-user get failed", "task_id", taskID, "error", err)
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		}
		return
	}
	if task.TeamID != teamID {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrNotFound, i18n.T(locale, i18n.MsgNotFound, "task", "")))
		return
	}

	metadata := make(map[string]any, len(task.Metadata)+7)
	for k, v := range task.Metadata {
		metadata[k] = v
	}
	if params.AssigneeUserID != "" {
		metadata["assigneeUserId"] = params.AssigneeUserID
	}
	if params.Repo != "" {
		metadata["repo"] = params.Repo
	}
	if params.BaseBranch != "" {
		metadata["baseBranch"] = params.BaseBranch
	}
	if params.BranchName != "" {
		metadata["branchName"] = params.BranchName
	}

	pmApproved, _ := task.Metadata["pmApproved"].(bool)
	archApproved, _ := task.Metadata["architectureApproved"].(bool)
	if pmApproved && archApproved {
		metadata["workflowStatus"] = "READY_FOR_DEV"
	}

	updates := map[string]any{"metadata": metadata}
	if params.AssigneeUserID != "" {
		updates["assignee_user_id"] = params.AssigneeUserID
	}

	if err := m.teamStore.UpdateTask(ctx, taskID, updates); err != nil {
		slog.Warn("teams.tasks.assign-user failed", "task_id", taskID, "error", err)
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		return
	}

	updatedTask, err := m.teamStore.GetTask(ctx, taskID)
	if err != nil {
		slog.Warn("teams.tasks.assign-user reload failed", "task_id", taskID, "error", err)
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		return
	}

	client.SendResponse(protocol.NewOKResponse(req.ID, map[string]any{"task": updatedTask}))

	if m.msgBus != nil {
		m.msgBus.Broadcast(taskBusEvent(protocol.EventTeamTaskUpdated, protocol.TeamTaskEventPayload{
			TeamID:     teamID.String(),
			TaskID:     taskID.String(),
			TaskNumber: updatedTask.TaskNumber,
			Subject:    updatedTask.Subject,
			Status:     updatedTask.Status,
			UserID:     client.UserID(),
			Channel:    updatedTask.Channel,
			ChatID:     updatedTask.ChatID,
			Timestamp:  taskNowUTC(),
			ActorType:  "human",
			ActorID:    client.UserID(),
		}))
	}
}

// --- Task Children (list subtasks for a parent task) ---

type taskChildrenParams struct {
	TeamID       string `json:"teamId"`
	ParentTaskID string `json:"parentTaskId"`
}

func (m *TeamsMethods) handleTaskChildren(ctx context.Context, client *gateway.Client, req *protocol.RequestFrame) {
	var params taskChildrenParams
	locale, ok := m.parseTaskParams(ctx, client, req, &params)
	if !ok {
		return
	}

	teamID, err := uuid.Parse(params.TeamID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "teamId")))
		return
	}
	parentTaskID, err := uuid.Parse(params.ParentTaskID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "parentTaskId")))
		return
	}

	parentTask, err := m.teamStore.GetTask(ctx, parentTaskID)
	if err != nil {
		if errors.Is(err, store.ErrTaskNotFound) {
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrNotFound, i18n.T(locale, i18n.MsgNotFound, "task", "")))
		} else {
			slog.Warn("teams.tasks.children get parent failed", "task_id", parentTaskID, "error", err)
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		}
		return
	}
	if parentTask.TeamID != teamID {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrNotFound, i18n.T(locale, i18n.MsgNotFound, "task", "")))
		return
	}

	children, err := m.teamStore.ListTasksByParent(ctx, parentTaskID, teamID, 50)
	if err != nil {
		slog.Warn("teams.tasks.children failed", "parent_id", parentTaskID, "error", err)
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		return
	}
	if children == nil {
		children = []store.TeamTaskData{}
	}

	client.SendResponse(protocol.NewOKResponse(req.ID, map[string]any{
		"tasks": children,
		"count": len(children),
	}))
}

// --- Task Assign ---

type taskAssignParams struct {
	TeamID  string `json:"teamId"`
	TaskID  string `json:"taskId"`
	AgentID string `json:"agentId"`
}

func (m *TeamsMethods) handleTaskAssign(ctx context.Context, client *gateway.Client, req *protocol.RequestFrame) {
	var params taskAssignParams
	locale, ok := m.parseTaskParams(ctx, client, req, &params)
	if !ok {
		return
	}

	teamID, err := uuid.Parse(params.TeamID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "teamId")))
		return
	}
	taskID, err := uuid.Parse(params.TaskID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "taskId")))
		return
	}
	// Accept agent_key or UUID for assignee.
	agentID, err := resolveAgentUUIDCached(ctx, m.agentRouter, m.agentStore, params.AgentID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "agentId")))
		return
	}

	// Validate task belongs to team (prevent IDOR).
	task, err := m.teamStore.GetTask(ctx, taskID)
	if err != nil {
		if errors.Is(err, store.ErrTaskNotFound) {
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrNotFound, i18n.T(locale, i18n.MsgNotFound, "task", "")))
		} else {
			slog.Warn("teams.tasks.assign get failed", "task_id", taskID, "error", err)
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		}
		return
	}
	if task.TeamID != teamID {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrNotFound, i18n.T(locale, i18n.MsgNotFound, "task", "")))
		return
	}

	if err := m.teamStore.AssignTask(ctx, taskID, agentID, teamID); err != nil {
		slog.Warn("teams.tasks.assign failed", "task_id", taskID, "agent_id", agentID, "error", err)
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		return
	}

	client.SendResponse(protocol.NewOKResponse(req.ID, map[string]any{"ok": true}))

	if m.msgBus != nil {
		m.msgBus.Broadcast(taskBusEvent(protocol.EventTeamTaskAssigned, protocol.TeamTaskEventPayload{
			TeamID:    teamID.String(),
			TaskID:    taskID.String(),
			Status:    store.TeamTaskStatusInProgress,
			UserID:    client.UserID(),
			Channel:   task.Channel,
			ChatID:    task.ChatID,
			Timestamp: taskNowUTC(),
			ActorType: "human",
			ActorID:   client.UserID(),
		}))

		// Dispatch task to the assigned agent via message bus so the consumer
		// routes it through the agent loop.
		m.dispatchTaskToAgent(ctx, task, taskID, teamID, agentID, client.UserID())
	}
}

// --- Task Delete (hard-delete terminal-status tasks) ---

type taskDeleteParams struct {
	TeamID string `json:"teamId"`
	TaskID string `json:"taskId"`
}

func (m *TeamsMethods) handleTaskDelete(ctx context.Context, client *gateway.Client, req *protocol.RequestFrame) {
	var params taskDeleteParams
	locale, ok := m.parseTaskParams(ctx, client, req, &params)
	if !ok {
		return
	}

	teamID, err := uuid.Parse(params.TeamID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "teamId")))
		return
	}
	taskID, err := uuid.Parse(params.TaskID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "taskId")))
		return
	}

	// Validate task belongs to team (prevent IDOR).
	task, err := m.teamStore.GetTask(ctx, taskID)
	if err != nil {
		if errors.Is(err, store.ErrTaskNotFound) {
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrNotFound, i18n.T(locale, i18n.MsgNotFound, "task", "")))
		} else {
			slog.Warn("teams.tasks.delete get failed", "task_id", taskID, "error", err)
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		}
		return
	}
	if task.TeamID != teamID {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrNotFound, i18n.T(locale, i18n.MsgNotFound, "task", "")))
		return
	}

	if err := m.teamStore.DeleteTask(ctx, taskID, teamID); err != nil {
		if errors.Is(err, store.ErrTaskNotFound) {
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, "task is not in a deletable state"))
		} else {
			slog.Warn("teams.tasks.delete failed", "task_id", taskID, "error", err)
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		}
		return
	}

	client.SendResponse(protocol.NewOKResponse(req.ID, map[string]any{"ok": true}))

	if m.msgBus != nil {
		m.msgBus.Broadcast(taskBusEvent(protocol.EventTeamTaskDeleted, protocol.TeamTaskEventPayload{
			TeamID:    teamID.String(),
			TaskID:    taskID.String(),
			Status:    task.Status,
			UserID:    client.UserID(),
			Channel:   "dashboard",
			Timestamp: taskNowUTC(),
			ActorType: "human",
			ActorID:   client.UserID(),
		}))
	}
}

// --- Task Delete Bulk (hard-delete multiple terminal-status tasks) ---

type taskDeleteBulkParams struct {
	TeamID  string   `json:"teamId"`
	TaskIDs []string `json:"taskIds"`
}

func (m *TeamsMethods) handleTaskDeleteBulk(ctx context.Context, client *gateway.Client, req *protocol.RequestFrame) {
	var params taskDeleteBulkParams
	locale, ok := m.parseTaskParams(ctx, client, req, &params)
	if !ok {
		return
	}

	teamID, err := uuid.Parse(params.TeamID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "teamId")))
		return
	}
	if len(params.TaskIDs) == 0 {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, "taskIds is required"))
		return
	}

	taskUUIDs := make([]uuid.UUID, 0, len(params.TaskIDs))
	for _, raw := range params.TaskIDs {
		id, err := uuid.Parse(raw)
		if err != nil {
			continue // skip invalid IDs
		}
		taskUUIDs = append(taskUUIDs, id)
	}
	if len(taskUUIDs) == 0 {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, "no valid taskIds"))
		return
	}

	deleted, err := m.teamStore.DeleteTasks(ctx, taskUUIDs, teamID)
	if err != nil {
		slog.Warn("teams.tasks.delete-bulk failed", "team_id", teamID, "error", err)
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		return
	}

	client.SendResponse(protocol.NewOKResponse(req.ID, map[string]any{
		"deleted": len(deleted),
	}))

	// Broadcast delete event per task for real-time UI sync.
	if m.msgBus != nil {
		for _, id := range deleted {
			m.msgBus.Broadcast(taskBusEvent(protocol.EventTeamTaskDeleted, protocol.TeamTaskEventPayload{
				TeamID:    teamID.String(),
				TaskID:    id.String(),
				UserID:    client.UserID(),
				Channel:   "dashboard",
				Timestamp: taskNowUTC(),
				ActorType: "human",
				ActorID:   client.UserID(),
			}))
		}
	}
}

// dispatchTaskToAgent publishes a teammate-style inbound message so the
// gateway consumer picks it up and runs the assigned agent, then auto-completes
// the task on success or auto-fails on error.
func (m *TeamsMethods) dispatchTaskToAgent(ctx context.Context, task *store.TeamTaskData, taskID, teamID, agentID uuid.UUID, userID string) {
	// Block dispatch to the lead agent — causes dual-session loop.
	if team, err := m.teamStore.GetTeam(ctx, teamID); err == nil && team != nil && agentID == team.LeadAgentID {
		slog.Warn("teams.tasks.dispatch: blocked dispatch to lead agent",
			"task_id", taskID, "agent_id", agentID, "team_id", teamID)
		_ = m.teamStore.UpdateTask(ctx, taskID, map[string]any{
			"status": store.TeamTaskStatusFailed,
			"result": "Cannot dispatch task to the team lead — reassign to a team member",
		})
		return
	}

	ag, err := m.agentStore.GetByID(ctx, agentID)
	if err != nil {
		slog.Warn("teams.tasks.dispatch: cannot resolve agent", "agent_id", agentID, "error", err)
		return
	}

	// Build task prompt for the agent.
	content := fmt.Sprintf("[Assigned task #%d (id: %s)]: %s", task.TaskNumber, task.ID, task.Subject)
	if task.Description != "" {
		content += "\n\n" + task.Description
	}

	// Use the task's original channel/chat so completion announcements route
	// back to the user's real channel (e.g. Telegram) instead of void "dashboard".
	originChannel := task.Channel
	if originChannel == "" {
		originChannel = "dashboard"
	}
	fromAgent := "dashboard"
	if team, err := m.teamStore.GetTeam(ctx, teamID); err == nil && team != nil {
		if leadAg, err := m.agentStore.GetByID(ctx, team.LeadAgentID); err == nil {
			fromAgent = leadAg.AgentKey
		}
	}

	// Resolve peer kind from task metadata; fallback to "direct" for old tasks.
	originPeerKind := "direct"
	if task.Metadata != nil {
		if pk, ok := task.Metadata["peer_kind"].(string); ok && pk != "" {
			originPeerKind = pk
		}
	}

	meta := map[string]string{
		"origin_channel":   originChannel,
		"origin_peer_kind": originPeerKind,
		"origin_chat_id":   task.ChatID,
		"from_agent":       fromAgent,
		"to_agent":         ag.AgentKey,
		"team_task_id":     taskID.String(),
		"team_id":          teamID.String(),
	}
	// Pass team workspace and local key from task metadata.
	if task.Metadata != nil {
		if ws, _ := task.Metadata["team_workspace"].(string); ws != "" {
			meta["team_workspace"] = ws
		}
		if lk, _ := task.Metadata["local_key"].(string); lk != "" {
			meta["origin_local_key"] = lk
		}
	}
	// Preserve acting sender through dashboard dispatch: prefer the live WS
	// caller's sender (rarely set) then fall back to the stored origin sender
	// from the task at creation time. Without this, group-scope tasks
	// dispatched from the dashboard would hit the empty-sender DENY rule in
	// CheckFileWriterPermission (#915 Flow F).
	if dispatchSender := store.SenderIDFromContext(ctx); dispatchSender != "" {
		meta["origin_sender_id"] = dispatchSender
	} else if task.Metadata != nil {
		if taskSender, _ := task.Metadata["origin_sender_id"].(string); taskSender != "" {
			meta["origin_sender_id"] = taskSender
		}
	}
	// Propagate RBAC role so the teammate's permission checks can bypass
	// per-user grants for authenticated admin dispatchers (#915). Live WS
	// caller's role wins; falls back to role stored on the task at create.
	if dispatchRole := store.RoleFromContext(ctx); dispatchRole != "" {
		meta["origin_role"] = dispatchRole
	} else if task.Metadata != nil {
		if taskRole, _ := task.Metadata["origin_role"].(string); taskRole != "" {
			meta["origin_role"] = taskRole
		}
	}

	m.msgBus.PublishInbound(bus.InboundMessage{
		Channel:  "system",
		SenderID: "teammate:dashboard",
		ChatID:   teamID.String(),
		Content:  content,
		UserID:   userID,
		AgentID:  ag.AgentKey,
		TenantID: store.TenantIDFromContext(ctx),
		Metadata: meta,
	})
	slog.Info("teams.tasks.dispatch: sent task to agent",
		"task_id", taskID,
		"agent_key", ag.AgentKey,
		"team_id", teamID,
	)
}

// --- Workflow Transition (action-based with permission validation) ---

type workflowTransitionParams struct {
	TeamID  string         `json:"teamId"`
	TaskID  string         `json:"taskId"`
	Action  string         `json:"action"`
	Comment string         `json:"comment"`
	Payload map[string]any `json:"payload"`
}

func (m *TeamsMethods) handleWorkflowTransition(ctx context.Context, client *gateway.Client, req *protocol.RequestFrame) {
	var params workflowTransitionParams
	locale, ok := m.parseTaskParams(ctx, client, req, &params)
	if !ok {
		return
	}

	teamID, err := uuid.Parse(params.TeamID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "teamId")))
		return
	}
	taskID, err := uuid.Parse(params.TaskID)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "taskId")))
		return
	}
	if params.Action == "" {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgRequired, "action")))
		return
	}

	task, err := m.teamStore.GetTask(ctx, taskID)
	if err != nil {
		if errors.Is(err, store.ErrTaskNotFound) {
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrNotFound, i18n.T(locale, i18n.MsgNotFound, "task", "")))
		} else {
			slog.Warn("teams.tasks.workflow.transition get failed", "task_id", taskID, "error", err)
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		}
		return
	}
	if task.TeamID != teamID {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrNotFound, i18n.T(locale, i18n.MsgNotFound, "task", "")))
		return
	}

	team, err := m.teamStore.GetTeam(ctx, teamID)
	if err != nil {
		slog.Warn("teams.tasks.workflow.transition get team failed", "team_id", teamID, "error", err)
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		return
	}

	userID := client.UserID()
	workflowRoles := resolveWorkflowRoles(team, userID)
	isOwner := client.IsOwner()
	isAdmin := isOwner || permissions.HasMinRole(client.Role(), permissions.RoleAdmin)

	metadata := task.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}
	currentWorkflowStatus, _ := metadata["workflowStatus"].(string)
	if currentWorkflowStatus == "" {
		currentWorkflowStatus = "DRAFT"
	}
	taskType, _ := metadata["taskType"].(string)
	if taskType == "" {
		taskType = "parent"
	}
	currentReviewStatus, _ := metadata["reviewStatus"].(string)
	if currentReviewStatus == "" {
		currentReviewStatus = "PENDING"
	}
	discipline, _ := metadata["discipline"].(string)
	assigneeUserID, _ := metadata["assigneeUserId"].(string)
	reviewerUserID, _ := metadata["reviewerUserId"].(string)

	actor := workflowActorContext{UserID: userID, SystemRole: string(client.Role()), TeamRole: string(teamRoleFromSettings(team, userID)), WorkflowRoles: workflowRoles, IsOwner: isOwner, IsAdmin: isAdmin}
	rule, err := validateTransition(taskType, currentWorkflowStatus, currentReviewStatus, params.Action, isOwner, isAdmin, workflowRoles)
	if err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, err.Error()))
		return
	}
	if err := validateWorkflowActor(taskType, params.Action, metadata, actor); err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrUnauthorized, err.Error()))
		return
	}
	if err := validateWorkflowPayload(taskType, params.Action, metadata, params.Payload, params.Comment); err != nil {
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, err.Error()))
		return
	}

	if taskType == "architecture_review_subtask" {
		if err := validateDisciplineGuard(discipline, workflowRoles, isOwner, isAdmin); err != nil {
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, err.Error()))
			return
		}
		if err := validateReviewerGuard(reviewerUserID, userID, isOwner, isAdmin); err != nil {
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, err.Error()))
			return
		}
	}

	if taskType == "implementation_subtask" && (params.Action == "claim_task" || params.Action == "approve_coding" || params.Action == "start_testing" || params.Action == "attach_mr") {
		if err := validateAssigneeGuard(assigneeUserID, userID, isOwner, isAdmin); err != nil {
			client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInvalidRequest, err.Error()))
			return
		}
	}

	newMeta := make(map[string]any, len(metadata)+5)
	for k, v := range metadata {
		newMeta[k] = v
	}
	newMeta["workflowStatus"] = rule.nextWorkflowStatus
	if rule.reviewStatus != "" {
		newMeta["reviewStatus"] = rule.reviewStatus
		newMeta["reviewedBy"] = userID
		newMeta["reviewedAt"] = taskNowUTC()
	}
	if params.Comment != "" {
		newMeta["reviewComment"] = params.Comment
	}
	if rule.codingPlanReady != nil {
		newMeta["codingPlanReady"] = *rule.codingPlanReady
	}
	if params.Action == "reopen" {
		newMeta["reopenReason"] = params.Payload["reopenReason"]
		newMeta["approvedByHuman"] = params.Payload["approvedByHuman"]
		newMeta["reopen"] = params.Payload["reopen"]
	}

	if taskType == "architecture_review_subtask" && params.Action == "request_architecture_changes" {
		parentIDStr, _ := metadata["parentTaskId"].(string)
		if parentIDStr != "" {
			if parentID, err2 := uuid.Parse(parentIDStr); err2 == nil {
				if parentTask, err2 := m.teamStore.GetTask(ctx, parentID); err2 == nil && parentTask.TeamID == teamID {
					parentMeta := make(map[string]any, len(parentTask.Metadata)+3)
					for k, v := range parentTask.Metadata {
						parentMeta[k] = v
					}
					parentMeta["workflowStatus"] = "ARCHITECTURE_REQUESTED"
					parentMeta["architectureApproved"] = false
					_ = m.teamStore.UpdateTask(ctx, parentID, map[string]any{"metadata": parentMeta})
				}
			}
		}
	}

	if err := m.teamStore.UpdateTask(ctx, taskID, map[string]any{"metadata": newMeta}); err != nil {
		slog.Warn("teams.tasks.workflow.transition update failed", "task_id", taskID, "error", err)
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		return
	}

	if eventStore, ok := m.teamStore.(store.TaskCommentStore); ok {
		data, _ := json.Marshal(map[string]any{
			"action":                 params.Action,
			"previousWorkflowStatus": currentWorkflowStatus,
			"newWorkflowStatus":      rule.nextWorkflowStatus,
			"actorUserId":            userID,
			"comment":                params.Comment,
			"timestamp":              time.Now().UTC().Format(time.RFC3339),
		})
		_ = eventStore.RecordTaskEvent(ctx, &store.TeamTaskEventData{
			ID:        uuid.New(),
			TaskID:    taskID,
			EventType: "workflow.transition",
			ActorType: "human",
			ActorID:   userID,
			Data:      data,
			CreatedAt: time.Now().UTC(),
		})
	}

	updatedTask, err := m.teamStore.GetTask(ctx, taskID)
	if err != nil {
		slog.Warn("teams.tasks.workflow.transition reload failed", "task_id", taskID, "error", err)
		client.SendResponse(protocol.NewErrorResponse(req.ID, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, "")))
		return
	}

	client.SendResponse(protocol.NewOKResponse(req.ID, map[string]any{
		"task":                   updatedTask,
		"previousWorkflowStatus": currentWorkflowStatus,
		"newWorkflowStatus":      rule.nextWorkflowStatus,
		"action":                 params.Action,
	}))

	if m.msgBus != nil {
		m.msgBus.Broadcast(taskBusEvent(protocol.EventTeamTaskUpdated, protocol.TeamTaskEventPayload{
			TeamID:     teamID.String(),
			TaskID:     taskID.String(),
			TaskNumber: updatedTask.TaskNumber,
			Subject:    updatedTask.Subject,
			Status:     updatedTask.Status,
			UserID:     userID,
			Channel:    updatedTask.Channel,
			ChatID:     updatedTask.ChatID,
			Timestamp:  taskNowUTC(),
			ActorType:  "human",
			ActorID:    userID,
		}))
	}
}
