package tools

import (
	"context"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/engineering"
)

// engineeringWorkflowBackendAdapter wires the engineering workflow tool to the
// concrete engineering services used by the HTTP layer.
type engineeringWorkflowBackendAdapter struct {
	engStore   engineering.Store
	subtaskSvc *engineering.SubtaskService
	docSvc     *engineering.DocumentService
	commentSvc *engineering.CommentService
	repoLinkSvc *engineering.RepoLinkService
}

func NewEngineeringWorkflowBackendAdapter(
	engStore engineering.Store,
	subtaskSvc *engineering.SubtaskService,
	docSvc *engineering.DocumentService,
	commentSvc *engineering.CommentService,
	repoLinkSvc *engineering.RepoLinkService,
) *engineeringWorkflowBackendAdapter {
	return &engineeringWorkflowBackendAdapter{
		engStore:    engStore,
		subtaskSvc:  subtaskSvc,
		docSvc:      docSvc,
		commentSvc:  commentSvc,
		repoLinkSvc: repoLinkSvc,
	}
}

func (a *engineeringWorkflowBackendAdapter) GetSubtask(ctx context.Context, id uuid.UUID) (*engineering.EngineeringSubtask, error) {
	return a.subtaskSvc.Get(ctx, id)
}

func (a *engineeringWorkflowBackendAdapter) ListSubtasks(ctx context.Context, parentTaskID uuid.UUID) ([]engineering.EngineeringSubtask, error) {
	return a.subtaskSvc.List(ctx, parentTaskID)
}

func (a *engineeringWorkflowBackendAdapter) ListDocuments(ctx context.Context, parentTaskID uuid.UUID) ([]engineering.EngineeringDocument, error) {
	return a.docSvc.List(ctx, parentTaskID)
}

func (a *engineeringWorkflowBackendAdapter) ListComments(ctx context.Context, parentTaskID uuid.UUID) ([]engineering.EngineeringComment, error) {
	return a.commentSvc.List(ctx, parentTaskID)
}

func (a *engineeringWorkflowBackendAdapter) ListRepoLinks(ctx context.Context, parentTaskID uuid.UUID) ([]engineering.EngineeringRepoLink, error) {
	return a.repoLinkSvc.List(ctx, parentTaskID)
}

func (a *engineeringWorkflowBackendAdapter) ChangeSubtaskStatus(ctx context.Context, input engineering.ChangeStatusInput) (*engineering.EngineeringSubtask, error) {
	return a.subtaskSvc.ChangeStatus(ctx, input)
}

func (a *engineeringWorkflowBackendAdapter) UpsertDocument(ctx context.Context, input engineering.UpsertDocumentInput) (*engineering.EngineeringDocument, error) {
	return a.docSvc.Upsert(ctx, input)
}

func (a *engineeringWorkflowBackendAdapter) AddComment(ctx context.Context, input engineering.AddCommentInput) (*engineering.EngineeringComment, error) {
	return a.commentSvc.Add(ctx, input)
}

func (a *engineeringWorkflowBackendAdapter) AddRepoLink(ctx context.Context, input engineering.AddRepoLinkInput) (*engineering.EngineeringRepoLink, error) {
	return a.repoLinkSvc.Add(ctx, input)
}

func (a *engineeringWorkflowBackendAdapter) IsEngineeringEnabled(ctx context.Context, parentTaskID uuid.UUID) (bool, error) {
	return a.engStore.IsEngineeringEnabled(ctx, parentTaskID)
}
