package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/engineering"
	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// EngineeringWorkflowBackend provides the store access the tool needs.
type EngineeringWorkflowBackend interface {
	GetSubtask(ctx context.Context, id uuid.UUID) (*engineering.EngineeringSubtask, error)
	ListSubtasks(ctx context.Context, parentTaskID uuid.UUID) ([]engineering.EngineeringSubtask, error)
	ListDocuments(ctx context.Context, parentTaskID uuid.UUID) ([]engineering.EngineeringDocument, error)
	ListComments(ctx context.Context, parentTaskID uuid.UUID) ([]engineering.EngineeringComment, error)
	ListRepoLinks(ctx context.Context, parentTaskID uuid.UUID) ([]engineering.EngineeringRepoLink, error)
	ChangeSubtaskStatus(ctx context.Context, input engineering.ChangeStatusInput) (*engineering.EngineeringSubtask, error)
	UpsertDocument(ctx context.Context, input engineering.UpsertDocumentInput) (*engineering.EngineeringDocument, error)
	AddComment(ctx context.Context, input engineering.AddCommentInput) (*engineering.EngineeringComment, error)
	AddRepoLink(ctx context.Context, input engineering.AddRepoLinkInput) (*engineering.EngineeringRepoLink, error)
	IsEngineeringEnabled(ctx context.Context, parentTaskID uuid.UUID) (bool, error)
}

// EngineeringWorkflowTool exposes engineering workflow operations to agents.
type EngineeringWorkflowTool struct {
	backend   EngineeringWorkflowBackend
	agentType string // from agent other_config
}

func NewEngineeringWorkflowTool(backend EngineeringWorkflowBackend, agentType string) *EngineeringWorkflowTool {
	return &EngineeringWorkflowTool{backend: backend, agentType: agentType}
}

func (t *EngineeringWorkflowTool) Name() string { return "engineering_workflow" }

func (t *EngineeringWorkflowTool) Description() string {
	return "Inspect and update the engineering workflow for a task: read subtasks, documents, comments, repo links, and apply workflow updates."
}

func (t *EngineeringWorkflowTool) Parameters() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"action": map[string]any{
				"type": "string",
				"enum": []string{"get_context", "update_subtask_status", "write_document", "add_comment", "add_repo_link", "request_clarification"},
			},
			"task_id":          map[string]any{"type": "string"},
			"subtask_id":       map[string]any{"type": "string"},
			"to_status":        map[string]any{"type": "string"},
			"doc_type":         map[string]any{"type": "string"},
			"title":            map[string]any{"type": "string"},
			"content_markdown": map[string]any{"type": "string"},
			"body":             map[string]any{"type": "string"},
			"comment_type":     map[string]any{"type": "string"},
			"repo_url":         map[string]any{"type": "string"},
			"link_type":        map[string]any{"type": "string"},
		},
		"required": []string{"action"},
	}
}

func (t *EngineeringWorkflowTool) Execute(ctx context.Context, args map[string]any) *Result {
	action, _ := args["action"].(string)
	if action == "" {
		return ErrorResult("action is required")
	}

	switch action {
	case "get_context":
		return t.executeGetContext(ctx, args)
	case "update_subtask_status":
		return t.executeUpdateSubtaskStatus(ctx, args)
	case "write_document":
		return t.executeWriteDocument(ctx, args)
	case "add_comment":
		return t.executeAddComment(ctx, args)
	case "add_repo_link":
		return t.executeAddRepoLink(ctx, args)
	case "request_clarification":
		return t.executeRequestClarification(ctx, args)
	default:
		return ErrorResult(fmt.Sprintf("unknown action: %s", action))
	}
}

func (t *EngineeringWorkflowTool) executeGetContext(ctx context.Context, args map[string]any) *Result {
	taskID, err := parseUUIDArg(args, "task_id")
	if err != nil {
		return ErrorResult(err.Error())
	}
	if ok, err := t.backend.IsEngineeringEnabled(ctx, taskID); err != nil {
		return ErrorResult(err.Error())
	} else if !ok {
		return ErrorResult("task is not engineering-enabled")
	}

	subtasks, err := t.backend.ListSubtasks(ctx, taskID)
	if err != nil {
		return ErrorResult(err.Error())
	}
	docs, err := t.backend.ListDocuments(ctx, taskID)
	if err != nil {
		return ErrorResult(err.Error())
	}
	comments, err := t.backend.ListComments(ctx, taskID)
	if err != nil {
		return ErrorResult(err.Error())
	}
	repoLinks, err := t.backend.ListRepoLinks(ctx, taskID)
	if err != nil {
		return ErrorResult(err.Error())
	}

	payload := map[string]any{
		"task_id":    taskID.String(),
		"subtasks":   subtasks,
		"documents":  docs,
		"comments":   comments,
		"repo_links": repoLinks,
	}
	return resultFromJSON(payload)
}

func (t *EngineeringWorkflowTool) executeUpdateSubtaskStatus(ctx context.Context, args map[string]any) *Result {
	subtaskID, err := parseUUIDArg(args, "subtask_id")
	if err != nil {
		return ErrorResult(err.Error())
	}
	toStatus, _ := args["to_status"].(string)
	if toStatus == "" {
		return ErrorResult("to_status is required")
	}
	if err := engineering.CheckStatusPermission(t.agentType, toStatus); err != nil {
		return ErrorResult(err.Error())
	}

	changedByType, err := changedByTypeForAgent(t.agentType)
	if err != nil {
		return ErrorResult(err.Error())
	}

	subtask, err := t.backend.GetSubtask(ctx, subtaskID)
	if err != nil {
		return ErrorResult(err.Error())
	}

	updated, err := t.backend.ChangeSubtaskStatus(ctx, engineering.ChangeStatusInput{
		SubtaskID:     subtask.ID,
		ToStatus:      toStatus,
		ChangedByType: changedByType,
		ChangedBy:     agentIDFromCtx(ctx),
		AgentType:     t.agentType,
	})
	if err != nil {
		return ErrorResult(err.Error())
	}
	return resultFromJSON(map[string]any{"subtask": updated})
}

func (t *EngineeringWorkflowTool) executeWriteDocument(ctx context.Context, args map[string]any) *Result {
	taskID, err := parseUUIDArg(args, "task_id")
	if err != nil {
		return ErrorResult(err.Error())
	}
	docType, _ := args["doc_type"].(string)
	title, _ := args["title"].(string)
	content, _ := args["content_markdown"].(string)
	if docType == "" || title == "" {
		return ErrorResult("doc_type and title are required")
	}
	if err := engineering.CheckDocTypePermission(t.agentType, docType); err != nil {
		return ErrorResult(err.Error())
	}

	doc, err := t.backend.UpsertDocument(ctx, engineering.UpsertDocumentInput{
		ParentTaskID:    taskID,
		DocType:         docType,
		Title:           title,
		ContentMarkdown: content,
		AgentType:       t.agentType,
		UpdatedBy:       agentIDFromCtx(ctx),
	})
	if err != nil {
		return ErrorResult(err.Error())
	}
	return resultFromJSON(map[string]any{"document": doc})
}

func (t *EngineeringWorkflowTool) executeAddComment(ctx context.Context, args map[string]any) *Result {
	taskID, err := parseUUIDArg(args, "task_id")
	if err != nil {
		return ErrorResult(err.Error())
	}
	body, _ := args["body"].(string)
	if body == "" {
		return ErrorResult("body is required")
	}
	commentType, _ := args["comment_type"].(string)
	if commentType == "" {
		commentType = engineering.CommentTypeAgentNote
	}

	comment, err := t.backend.AddComment(ctx, engineering.AddCommentInput{
		ParentTaskID:  taskID,
		CommentType:   commentType,
		Body:          body,
		AuthorAgentID: agentIDFromCtx(ctx),
		AuthorUserID:  userIDPtrFromCtx(ctx),
	})
	if err != nil {
		return ErrorResult(err.Error())
	}
	return resultFromJSON(map[string]any{"comment": comment})
}

func (t *EngineeringWorkflowTool) executeAddRepoLink(ctx context.Context, args map[string]any) *Result {
	taskID, err := parseUUIDArg(args, "task_id")
	if err != nil {
		return ErrorResult(err.Error())
	}
	repoURL, _ := args["repo_url"].(string)
	linkType, _ := args["link_type"].(string)
	if repoURL == "" || linkType == "" {
		return ErrorResult("repo_url and link_type are required")
	}
	if err := engineering.CheckRepoLinkPermission(t.agentType); err != nil {
		return ErrorResult(err.Error())
	}

	link, err := t.backend.AddRepoLink(ctx, engineering.AddRepoLinkInput{
		ParentTaskID: taskID,
		RepoURL:      repoURL,
		LinkType:     linkType,
	})
	if err != nil {
		return ErrorResult(err.Error())
	}
	return resultFromJSON(map[string]any{"repo_link": link})
}

func (t *EngineeringWorkflowTool) executeRequestClarification(ctx context.Context, args map[string]any) *Result {
	subtaskID, err := parseUUIDArg(args, "subtask_id")
	if err != nil {
		return ErrorResult(err.Error())
	}
	body, _ := args["body"].(string)
	if body == "" {
		return ErrorResult("body is required")
	}

	subtask, err := t.backend.GetSubtask(ctx, subtaskID)
	if err != nil {
		return ErrorResult(err.Error())
	}
	if _, err := t.backend.ChangeSubtaskStatus(ctx, engineering.ChangeStatusInput{
		SubtaskID:     subtask.ID,
		ToStatus:      engineering.SubtaskStatusNeedClarification,
		ChangedByType: changedByTypeForAgentMust(t.agentType),
		ChangedBy:     agentIDFromCtx(ctx),
		AgentType:     t.agentType,
	}); err != nil {
		return ErrorResult(err.Error())
	}
	comment, err := t.backend.AddComment(ctx, engineering.AddCommentInput{
		ParentTaskID:  subtask.ParentTaskID,
		SubtaskID:     &subtask.ID,
		CommentType:   engineering.CommentTypeClarification,
		Body:          body,
		AuthorAgentID: agentIDFromCtx(ctx),
		AuthorUserID:  userIDPtrFromCtx(ctx),
	})
	if err != nil {
		return ErrorResult(err.Error())
	}
	return resultFromJSON(map[string]any{"status": "needs_clarification", "comment": comment})
}

func changedByTypeForAgent(agentType string) (string, error) {
	switch agentType {
	case "pm":
		return engineering.ChangedByPMAgent, nil
	case "architect":
		return engineering.ChangedByArchitectureAgent, nil
	case "developer":
		return engineering.ChangedByCodingAgent, nil
	case "reviewer":
		return engineering.ChangedByReviewAgent, nil
	case "qa":
		return engineering.ChangedByQAAgent, nil
	case "devops":
		return engineering.ChangedByDevOpsAgent, nil
	case "admin":
		return engineering.ChangedBySystemAggregator, nil
	default:
		return "", fmt.Errorf("unknown engineering agent type %q", agentType)
	}
}

func changedByTypeForAgentMust(agentType string) string {
	changedByType, err := changedByTypeForAgent(agentType)
	if err != nil {
		return engineering.ChangedBySystemAggregator
	}
	return changedByType
}

func agentIDFromCtx(ctx context.Context) *uuid.UUID {
	id := store.AgentIDFromContext(ctx)
	if id == uuid.Nil {
		return nil
	}
	return &id
}

func userIDPtrFromCtx(ctx context.Context) *string {
	if id := store.UserIDFromContext(ctx); id != "" {
		return &id
	}
	return nil
}

func parseUUIDArg(args map[string]any, key string) (uuid.UUID, error) {
	raw, ok := args[key]
	if !ok {
		return uuid.Nil, fmt.Errorf("%s is required", key)
	}
	val, ok := raw.(string)
	if !ok || val == "" {
		return uuid.Nil, fmt.Errorf("%s is required", key)
	}
	id, err := uuid.Parse(val)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid %s: %w", key, err)
	}
	return id, nil
}

func resultFromJSON(v any) *Result {
	b, err := json.Marshal(v)
	if err != nil {
		return ErrorResult(err.Error())
	}
	return NewResult(string(b))
}
