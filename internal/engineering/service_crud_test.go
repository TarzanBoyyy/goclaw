package engineering

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestDocumentService_UpsertIncrementsVersionAndUsesDocumentStore(t *testing.T) {
	ctx := context.Background()
	st := newStubStore()
	svc := NewDocumentService(st)
	parentID := uuid.New()
	tenantID := uuid.New()
	teamID := uuid.New()

	doc, err := svc.Upsert(ctx, UpsertDocumentInput{
		ParentTaskID:    parentID,
		TenantID:        tenantID,
		TeamID:          teamID,
		DocType:         DocTypeArchitecturePlan,
		Title:           "Plan v1",
		ContentMarkdown: "one",
		AgentType:       "architect",
	})
	if err != nil {
		t.Fatalf("first upsert: %v", err)
	}
	if doc.Version != 1 {
		t.Fatalf("version = %d, want 1", doc.Version)
	}

	doc, err = svc.Upsert(ctx, UpsertDocumentInput{
		ParentTaskID:    parentID,
		TenantID:        tenantID,
		TeamID:          teamID,
		DocType:         DocTypeArchitecturePlan,
		Title:           "Plan v2",
		ContentMarkdown: "two",
		AgentType:       "architect",
	})
	if err != nil {
		t.Fatalf("second upsert: %v", err)
	}
	if doc.Version != 2 || doc.Title != "Plan v2" || doc.ContentMarkdown != "two" {
		t.Fatalf("doc after update = %#v, want version 2 latest content", doc)
	}
	if len(st.docs) != 1 {
		t.Fatalf("stored docs = %d, want 1 active document", len(st.docs))
	}
}

func TestCommentService_AddAndList(t *testing.T) {
	ctx := context.Background()
	st := newStubStore()
	svc := NewCommentService(st)
	parentID := uuid.New()
	subtaskID := uuid.New()

	comment, err := svc.Add(ctx, AddCommentInput{ParentTaskID: parentID, SubtaskID: &subtaskID, TenantID: uuid.New(), TeamID: uuid.New(), Body: "note"})
	if err != nil {
		t.Fatalf("add comment: %v", err)
	}
	if comment.CommentType != CommentTypeGeneral {
		t.Fatalf("comment type = %q, want %q", comment.CommentType, CommentTypeGeneral)
	}
	comments, err := svc.ListBySubtask(ctx, subtaskID)
	if err != nil || len(comments) != 1 {
		t.Fatalf("ListBySubtask len=%d err=%v, want 1 nil", len(comments), err)
	}
}

func TestRepoLinkService_CRUD(t *testing.T) {
	ctx := context.Background()
	st := newStubStore()
	svc := NewRepoLinkService(st)
	parentID := uuid.New()
	branch := "feature/x"

	link, err := svc.Add(ctx, AddRepoLinkInput{ParentTaskID: parentID, RepoURL: "https://example.com/repo", LinkType: LinkTypeBranch, BranchName: &branch})
	if err != nil {
		t.Fatalf("add repo link: %v", err)
	}
	links, err := svc.List(ctx, parentID)
	if err != nil || len(links) != 1 {
		t.Fatalf("List len=%d err=%v, want 1 nil", len(links), err)
	}
	branch2 := "feature/y"
	updated, err := svc.Update(ctx, UpdateRepoLinkInput{RepoLinkID: link.ID, BranchName: &branch2})
	if err != nil {
		t.Fatalf("update repo link: %v", err)
	}
	if updated.BranchName == nil || *updated.BranchName != branch2 {
		t.Fatalf("branch = %v, want %q", updated.BranchName, branch2)
	}
	if err := svc.Delete(ctx, link.ID); err != nil {
		t.Fatalf("delete repo link: %v", err)
	}
	links, _ = svc.List(ctx, parentID)
	if len(links) != 0 {
		t.Fatalf("links after delete = %d, want 0", len(links))
	}
}

func TestAgentActivityService_RecordAndList(t *testing.T) {
	ctx := context.Background()
	st := newStubStore()
	svc := NewAgentActivityService(st)
	parentID := uuid.New()
	summary := "created"

	if err := svc.Record(ctx, RecordActivityInput{ParentTaskID: parentID, ActivityType: ActivitySubtaskCreated, Summary: &summary}); err != nil {
		t.Fatalf("record activity: %v", err)
	}
	items, err := svc.ListByParentTask(ctx, parentID, 10)
	if err != nil || len(items) != 1 {
		t.Fatalf("activity len=%d err=%v, want 1 nil", len(items), err)
	}
}
