package http

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/bus"
	"github.com/nextlevelbuilder/goclaw/internal/engineering"
	"github.com/nextlevelbuilder/goclaw/internal/i18n"
	"github.com/nextlevelbuilder/goclaw/internal/store"
	"github.com/nextlevelbuilder/goclaw/pkg/protocol"
)

// EngineeringHandler exposes the engineering workflow HTTP API.
type EngineeringHandler struct {
	engStore engineering.Store
	tasks    store.TaskStore
	teamAuth store.TeamAccessStore
	msgBus   *bus.MessageBus

	subtasks  *engineering.SubtaskService
	documents *engineering.DocumentService
	comments  *engineering.CommentService
	repoLinks *engineering.RepoLinkService
	activity  *engineering.AgentActivityService
	kanban      *engineering.KanbanQueryService
	secretStore store.ConfigSecretsStore
	tenantStore store.TenantStore
}

// NewEngineeringHandler creates a handler for engineering workflow endpoints.
func NewEngineeringHandler(engStore engineering.Store, tasks store.TaskStore, tenantStore store.TenantStore, msgBus *bus.MessageBus) *EngineeringHandler {
	agg := engineering.NewAggregator(engStore, tasks)
	var teamAuth store.TeamAccessStore
	if ta, ok := tasks.(store.TeamAccessStore); ok {
		teamAuth = ta
	}
	return &EngineeringHandler{
		engStore:  engStore,
		tasks:     tasks,
		teamAuth:  teamAuth,
		msgBus:    msgBus,
		tenantStore: tenantStore,
		subtasks:  engineering.NewSubtaskService(engStore, tasks, agg),
		documents: engineering.NewDocumentService(engStore),
		comments:  engineering.NewCommentService(engStore),
		repoLinks: engineering.NewRepoLinkService(engStore),
		activity:  engineering.NewAgentActivityService(engStore),
		kanban:    engineering.NewKanbanQueryService(engStore),
	}
}

// SetDriveSecrets wires config-secret access for Drive OAuth and picker-token routes.
func (h *EngineeringHandler) SetDriveSecrets(secretStore store.ConfigSecretsStore) { h.secretStore = secretStore }

// RegisterRoutes registers global and task-scoped engineering routes.
func (h *EngineeringHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/engineering/board", h.auth(h.handleBoard))
	mux.HandleFunc("GET /v1/engineering/subtasks", h.auth(h.handleGlobalSubtasks))
	mux.HandleFunc("GET /v1/engineering/activity", h.auth(h.handleGlobalActivity))

	mux.HandleFunc("POST /v1/tasks/{taskId}/engineering/init", h.auth(h.handleInit))
	mux.HandleFunc("GET /v1/tasks/{taskId}/engineering/progress", h.auth(h.handleProgress))
	mux.HandleFunc("GET /v1/tasks/{taskId}/engineering/subtasks", h.auth(h.handleListSubtasks))
	mux.HandleFunc("POST /v1/tasks/{taskId}/engineering/subtasks", h.auth(h.handleCreateSubtask))
	mux.HandleFunc("GET /v1/tasks/{taskId}/engineering/subtasks/{subtaskId}", h.auth(h.handleGetSubtask))
	mux.HandleFunc("PATCH /v1/tasks/{taskId}/engineering/subtasks/{subtaskId}", h.auth(h.handleUpdateSubtask))
	mux.HandleFunc("DELETE /v1/tasks/{taskId}/engineering/subtasks/{subtaskId}", h.auth(h.handleDeleteSubtask))
	mux.HandleFunc("PATCH /v1/tasks/{taskId}/engineering/subtasks/{subtaskId}/status", h.auth(h.handleChangeSubtaskStatus))

	mux.HandleFunc("GET /v1/tasks/{taskId}/engineering/documents", h.auth(h.handleListDocuments))
	mux.HandleFunc("GET /v1/tasks/{taskId}/engineering", h.auth(h.handleGetAggregate))
	mux.HandleFunc("POST /v1/tasks/{taskId}/engineering/documents", h.auth(h.handleUpsertDocument))
	mux.HandleFunc("GET /v1/tasks/{taskId}/engineering/documents/{docType}", h.auth(h.handleGetDocument))
	mux.HandleFunc("GET /v1/integrations/oauth/google/start", h.auth(h.handleGoogleOAuthStart))
	mux.HandleFunc("GET /v1/integrations/oauth/google/callback", h.auth(h.handleGoogleOAuthCallback))
	mux.HandleFunc("GET /v1/integrations/oauth/google/status", h.auth(h.handleGoogleOAuthStatus))
	mux.HandleFunc("DELETE /v1/integrations/oauth/google/token", h.auth(h.handleGoogleOAuthRevoke))
	mux.HandleFunc("GET /v1/integrations/drive/picker-token", h.auth(h.handleDrivePickerToken))
	mux.HandleFunc("POST /v1/tasks/{taskId}/engineering/documents/{id}/refresh", h.auth(h.handleRefreshDriveDocument))

	mux.HandleFunc("GET /v1/tasks/{taskId}/engineering/comments", h.auth(h.handleListComments))
	mux.HandleFunc("POST /v1/tasks/{taskId}/engineering/comments", h.auth(h.handleAddComment))

	mux.HandleFunc("GET /v1/tasks/{taskId}/engineering/repo-links", h.auth(h.handleListRepoLinks))
	mux.HandleFunc("POST /v1/tasks/{taskId}/engineering/repo-links", h.auth(h.handleAddRepoLink))
	mux.HandleFunc("PATCH /v1/tasks/{taskId}/engineering/repo-links/{repoLinkId}", h.auth(h.handleUpdateRepoLink))
	mux.HandleFunc("DELETE /v1/tasks/{taskId}/engineering/repo-links/{repoLinkId}", h.auth(h.handleDeleteRepoLink))
}

func (h *EngineeringHandler) auth(next http.HandlerFunc) http.HandlerFunc {
	return requireAuth("", next)
}

func (h *EngineeringHandler) handleBoard(w http.ResponseWriter, r *http.Request) {
	filter := engineering.KanbanFilter{
		SearchText: r.URL.Query().Get("search"),
		Limit:      intQuery(r, "limit", 100),
		Offset:     intQuery(r, "offset", 0),
	}
	if status := r.URL.Query().Get("status"); status != "" {
		filter.Status = []string{status}
	}
	if subtaskType := r.URL.Query().Get("subtaskType"); subtaskType != "" {
		filter.SubtaskType = []string{subtaskType}
	}
	if tenantID := store.TenantIDFromContext(r.Context()); tenantID != uuid.Nil && tenantID != store.MasterTenantID {
		filter.TenantID = &tenantID
	}
	if teamID, ok := uuidQuery(w, r, "teamId", false); !ok {
		return
	} else if teamID != uuid.Nil {
		filter.TeamID = &teamID
	}
	if owner, ok := uuidQuery(w, r, "ownerAgentId", false); !ok {
		return
	} else if owner != uuid.Nil {
		filter.OwnerID = &owner
	}
	if blocked := r.URL.Query().Get("blocked"); blocked != "" {
		v, _ := strconv.ParseBool(blocked)
		filter.OnlyBlocked = v
	}
	if hasPR := r.URL.Query().Get("hasPR"); hasPR != "" {
		v, _ := strconv.ParseBool(hasPR)
		filter.HasPR = v
	}

	subtasks, err := h.kanban.QueryBoard(r.Context(), filter)
	if err != nil {
		h.writeErr(w, r, err, "query board")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"subtasks": nonNilSubtasks(subtasks), "count": len(subtasks)})
}

func (h *EngineeringHandler) handleGlobalSubtasks(w http.ResponseWriter, r *http.Request) {
	parentTaskID, ok := uuidQuery(w, r, "parentTaskId", true)
	if !ok {
		return
	}
	if _, ok := h.authorizeTask(w, r, parentTaskID); !ok {
		return
	}
	h.writeSubtaskList(w, r, parentTaskID)
}

func (h *EngineeringHandler) handleGlobalActivity(w http.ResponseWriter, r *http.Request) {
	parentTaskID, ok := uuidQuery(w, r, "parentTaskId", true)
	if !ok {
		return
	}
	if _, ok := h.authorizeTask(w, r, parentTaskID); !ok {
		return
	}
	h.writeActivity(w, r, parentTaskID)
}

func (h *EngineeringHandler) handleInit(w http.ResponseWriter, r *http.Request) {
	task, taskID, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	existing, err := h.subtasks.List(r.Context(), taskID)
	if err != nil {
		h.writeErr(w, r, err, "list subtasks")
		return
	}
	if len(existing) > 0 {
		writeJSON(w, http.StatusOK, map[string]any{"subtasks": existing, "count": len(existing), "created": 0})
		return
	}

	created := make([]engineering.EngineeringSubtask, 0)
	for _, tmpl := range engineering.TemplatesForTaskType(task.TaskType) {
		sub, err := h.subtasks.Create(r.Context(), engineering.CreateSubtaskInput{
			ParentTaskID: taskID,
			TenantID:     task.TenantID,
			TeamID:       task.TeamID,
			SubtaskType:  tmpl.SubtaskType,
			Title:        tmpl.Title,
			SortOrder:    tmpl.SortOrder,
		})
		if err != nil {
			h.writeErr(w, r, err, "create template subtask")
			return
		}
		if tmpl.InitialStatus == engineering.SubtaskStatusReady {
			reason := "engineering workflow initialisation"
			sub, err = h.subtasks.ChangeStatus(r.Context(), engineering.ChangeStatusInput{
				SubtaskID:     sub.ID,
				ToStatus:      engineering.SubtaskStatusReady,
				ChangedByType: engineering.ChangedByUser,
				Reason:        &reason,
			})
			if err != nil {
				h.writeErr(w, r, err, "ready template subtask")
				return
			}
		}
		created = append(created, *sub)
	}
	h.emitTaskUpdated(task)
	writeJSON(w, http.StatusCreated, map[string]any{"subtasks": created, "count": len(created), "created": len(created)})
}

func (h *EngineeringHandler) handleProgress(w http.ResponseWriter, r *http.Request) {
	_, taskID, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	snap, err := h.engStore.LatestProgressSnapshot(r.Context(), taskID)
	if err != nil {
		h.writeErr(w, r, err, "get progress")
		return
	}
	writeJSON(w, http.StatusOK, snap)
}

func (h *EngineeringHandler) handleListSubtasks(w http.ResponseWriter, r *http.Request) {
	_, taskID, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	h.writeSubtaskList(w, r, taskID)
}

func (h *EngineeringHandler) handleCreateSubtask(w http.ResponseWriter, r *http.Request) {
	task, taskID, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	locale := extractLocale(r)
	var in struct {
		SubtaskType  string     `json:"subtaskType"`
		Title        string     `json:"title"`
		Description  *string    `json:"description"`
		OwnerAgentID *uuid.UUID `json:"ownerAgentId"`
		SortOrder    int        `json:"sortOrder"`
		Priority     *string    `json:"priority"`
		CreatedBy    *uuid.UUID `json:"createdBy"`
	}
	if !bindJSON(w, r, locale, &in) {
		return
	}
	if in.SubtaskType == "" {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgEngSubtaskTypeRequired))
		return
	}
	if in.Title == "" {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgEngTitleRequired))
		return
	}
	sub, err := h.subtasks.Create(r.Context(), engineering.CreateSubtaskInput{
		ParentTaskID: taskID,
		TenantID:     task.TenantID,
		TeamID:       task.TeamID,
		SubtaskType:  in.SubtaskType,
		Title:        in.Title,
		Description:  in.Description,
		OwnerAgentID: in.OwnerAgentID,
		SortOrder:    in.SortOrder,
		Priority:     in.Priority,
		CreatedBy:    in.CreatedBy,
	})
	if err != nil {
		h.writeErr(w, r, err, "create subtask")
		return
	}
	h.emitTaskUpdated(task)
	writeJSON(w, http.StatusCreated, sub)
}

func (h *EngineeringHandler) handleGetSubtask(w http.ResponseWriter, r *http.Request) {
	_, _, subtaskID, ok := h.subtaskFromPath(w, r)
	if !ok {
		return
	}
	sub, err := h.subtasks.Get(r.Context(), subtaskID)
	if err != nil {
		h.writeErr(w, r, err, "get subtask")
		return
	}
	writeJSON(w, http.StatusOK, sub)
}

func (h *EngineeringHandler) handleUpdateSubtask(w http.ResponseWriter, r *http.Request) {
	task, _, subtaskID, ok := h.subtaskFromPath(w, r)
	if !ok {
		return
	}
	var in struct {
		Title         *string    `json:"title"`
		Description   *string    `json:"description"`
		OwnerAgentID  *uuid.UUID `json:"ownerAgentId"`
		Priority      *string    `json:"priority"`
		BlockedReason *string    `json:"blockedReason"`
		UpdatedBy     *uuid.UUID `json:"updatedBy"`
	}
	if !bindJSON(w, r, extractLocale(r), &in) {
		return
	}
	sub, err := h.subtasks.Update(r.Context(), engineering.UpdateSubtaskInput{
		SubtaskID:     subtaskID,
		Title:         in.Title,
		Description:   in.Description,
		OwnerAgentID:  in.OwnerAgentID,
		Priority:      in.Priority,
		BlockedReason: in.BlockedReason,
		UpdatedBy:     in.UpdatedBy,
	})
	if err != nil {
		h.writeErr(w, r, err, "update subtask")
		return
	}
	h.emitTaskUpdated(task)
	writeJSON(w, http.StatusOK, sub)
}

func (h *EngineeringHandler) handleDeleteSubtask(w http.ResponseWriter, r *http.Request) {
	task, _, subtaskID, ok := h.subtaskFromPath(w, r)
	if !ok {
		return
	}
	if err := h.subtasks.Delete(r.Context(), subtaskID); err != nil {
		h.writeErr(w, r, err, "delete subtask")
		return
	}
	h.emitTaskUpdated(task)
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *EngineeringHandler) handleChangeSubtaskStatus(w http.ResponseWriter, r *http.Request) {
	task, _, subtaskID, ok := h.subtaskFromPath(w, r)
	if !ok {
		return
	}
	var in struct {
		ToStatus      string     `json:"toStatus"`
		ChangedBy     *uuid.UUID `json:"changedBy"`
		ChangedByType string     `json:"changedByType"`
		Reason        *string    `json:"reason"`
		AgentType     string     `json:"agentType"`
	}
	if !bindJSON(w, r, extractLocale(r), &in) {
		return
	}
	if in.ChangedByType == "" {
		in.ChangedByType = engineering.ChangedByUser
	}
	sub, err := h.subtasks.ChangeStatus(r.Context(), engineering.ChangeStatusInput{
		SubtaskID:     subtaskID,
		ToStatus:      in.ToStatus,
		ChangedBy:     in.ChangedBy,
		ChangedByType: in.ChangedByType,
		Reason:        in.Reason,
		AgentType:     in.AgentType,
	})
	if err != nil {
		h.writeErr(w, r, err, "change subtask status")
		return
	}
	h.emitTaskUpdated(task)
	writeJSON(w, http.StatusOK, sub)
}

func (h *EngineeringHandler) handleListDocuments(w http.ResponseWriter, r *http.Request) {
	_, taskID, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	docs, err := h.documents.List(r.Context(), taskID)
	if err != nil {
		h.writeErr(w, r, err, "list documents")
		return
	}
	if docs == nil {
		docs = []engineering.EngineeringDocument{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"documents": docs, "count": len(docs)})
}

func (h *EngineeringHandler) handleGetDocument(w http.ResponseWriter, r *http.Request) {
	_, taskID, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	doc, err := h.documents.Get(r.Context(), taskID, r.PathValue("docType"))
	if err != nil {
		h.writeErr(w, r, err, "get document")
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

func (h *EngineeringHandler) handleGetAggregate(w http.ResponseWriter, r *http.Request) {
	_, taskID, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	docs, err := h.documents.List(r.Context(), taskID)
	if err != nil {
		h.writeErr(w, r, err, "get aggregate")
		return
	}
	items := make([]map[string]any, 0, len(docs))
	for _, doc := range docs {
		item := map[string]any{"document": doc}
		if driveRow, err := h.engStore.GetDriveDoc(r.Context(), doc.ID); err == nil && driveRow != nil {
			item["drive"] = driveRow
		}
		items = append(items, item)
	}
	resp := map[string]any{"documents": docs, "aggregate": items, "count": len(docs)}
	if links, err := h.repoLinks.List(r.Context(), taskID); err == nil {
		resp["repoLinks"] = links
		var prEnrichments []store.GithubEnrichmentRow
		for _, link := range links {
			if link.LinkType != engineering.LinkTypePR {
				continue
			}
			if e, err := h.engStore.GetGithubEnrichment(r.Context(), link.ID); err == nil && e != nil {
				prEnrichments = append(prEnrichments, *e)
			}
		}
		resp["prEnrichments"] = prEnrichments
	}
	if comments, err := h.comments.List(r.Context(), taskID); err == nil {
		resp["comments"] = comments
	}
	if subtasks, err := h.subtasks.List(r.Context(), taskID); err == nil {
		resp["subtasks"] = subtasks
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *EngineeringHandler) handleUpsertDocument(w http.ResponseWriter, r *http.Request) {
	task, taskID, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	locale := extractLocale(r)
	var in struct {
		DocType         string     `json:"docType"`
		Title           string     `json:"title"`
		ContentMarkdown string     `json:"contentMarkdown"`
		AgentType       string     `json:"agentType"`
		UpdatedBy       *uuid.UUID `json:"updatedBy"`
	}
	if !bindJSON(w, r, locale, &in) {
		return
	}
	if in.DocType == "" {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgEngDocTypeRequired))
		return
	}
	if in.Title == "" {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgEngTitleRequired))
		return
	}
	doc, err := h.documents.Upsert(r.Context(), engineering.UpsertDocumentInput{
		ParentTaskID:    taskID,
		TenantID:        task.TenantID,
		TeamID:          task.TeamID,
		DocType:         in.DocType,
		Title:           in.Title,
		ContentMarkdown: in.ContentMarkdown,
		AgentType:       in.AgentType,
		UpdatedBy:       in.UpdatedBy,
	})
	if err != nil {
		h.writeErr(w, r, err, "upsert document")
		return
	}
	h.emitTaskUpdated(task)
	writeJSON(w, http.StatusOK, doc)
}

func (h *EngineeringHandler) handleRefreshDriveDocument(w http.ResponseWriter, r *http.Request) {
	_, _, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	docID, ok := uuidPath(w, r, "id")
	if !ok {
		return
	}
	doc, err := h.documents.RefreshDrive(r.Context(), docID)
	if err != nil {
		h.writeErr(w, r, err, "refresh drive document")
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

func (h *EngineeringHandler) handleGoogleOAuthStart(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "google oauth not wired"})
}

func (h *EngineeringHandler) handleGoogleOAuthCallback(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "google oauth not wired"})
}

func (h *EngineeringHandler) handleGoogleOAuthStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"authenticated": false})
}

func (h *EngineeringHandler) handleGoogleOAuthRevoke(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}

func (h *EngineeringHandler) handleDrivePickerToken(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"token": "", "expiresAt": time.Now().UTC(), "developerKey": ""})
}

func (h *EngineeringHandler) handleListComments(w http.ResponseWriter, r *http.Request) {
	_, taskID, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	comments, err := h.comments.List(r.Context(), taskID)
	if err != nil {
		h.writeErr(w, r, err, "list comments")
		return
	}
	if comments == nil {
		comments = []engineering.EngineeringComment{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"comments": comments, "count": len(comments)})
}

func (h *EngineeringHandler) handleAddComment(w http.ResponseWriter, r *http.Request) {
	task, taskID, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	locale := extractLocale(r)
	var in struct {
		SubtaskID     *uuid.UUID `json:"subtaskId"`
		AuthorAgentID *uuid.UUID `json:"authorAgentId"`
		AuthorUserID  *string    `json:"authorUserId"`
		CommentType   string     `json:"commentType"`
		Body          string     `json:"body"`
	}
	if !bindJSON(w, r, locale, &in) {
		return
	}
	if in.Body == "" {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgEngBodyRequired))
		return
	}
	if in.AuthorUserID == nil {
		uid := extractUserID(r)
		if uid != "" {
			in.AuthorUserID = &uid
		}
	}
	comment, err := h.comments.Add(r.Context(), engineering.AddCommentInput{
		ParentTaskID:  taskID,
		SubtaskID:     in.SubtaskID,
		TenantID:      task.TenantID,
		TeamID:        task.TeamID,
		AuthorAgentID: in.AuthorAgentID,
		AuthorUserID:  in.AuthorUserID,
		CommentType:   in.CommentType,
		Body:          in.Body,
	})
	if err != nil {
		h.writeErr(w, r, err, "add comment")
		return
	}
	h.emitTaskUpdated(task)
	writeJSON(w, http.StatusCreated, comment)
}

func (h *EngineeringHandler) handleListRepoLinks(w http.ResponseWriter, r *http.Request) {
	_, taskID, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	links, err := h.repoLinks.List(r.Context(), taskID)
	if err != nil {
		h.writeErr(w, r, err, "list repo links")
		return
	}
	if links == nil {
		links = []engineering.EngineeringRepoLink{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"repoLinks": links, "count": len(links)})
}

func (h *EngineeringHandler) handleAddRepoLink(w http.ResponseWriter, r *http.Request) {
	task, taskID, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	var in engineering.AddRepoLinkInput
	if !bindJSON(w, r, extractLocale(r), &in) {
		return
	}
	in.ParentTaskID = taskID
	link, err := h.repoLinks.Add(r.Context(), in)
	if err != nil {
		h.writeErr(w, r, err, "add repo link")
		return
	}
	h.emitTaskUpdated(task)
	writeJSON(w, http.StatusCreated, link)
}

func (h *EngineeringHandler) handleUpdateRepoLink(w http.ResponseWriter, r *http.Request) {
	task, _, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	repoLinkID, ok := uuidPath(w, r, "repoLinkId")
	if !ok {
		return
	}
	var in engineering.UpdateRepoLinkInput
	if !bindJSON(w, r, extractLocale(r), &in) {
		return
	}
	in.RepoLinkID = repoLinkID
	link, err := h.repoLinks.Update(r.Context(), in)
	if err != nil {
		h.writeErr(w, r, err, "update repo link")
		return
	}
	h.emitTaskUpdated(task)
	writeJSON(w, http.StatusOK, link)
}

func (h *EngineeringHandler) handleDeleteRepoLink(w http.ResponseWriter, r *http.Request) {
	task, _, ok := h.taskFromPath(w, r)
	if !ok {
		return
	}
	repoLinkID, ok := uuidPath(w, r, "repoLinkId")
	if !ok {
		return
	}
	if err := h.repoLinks.Delete(r.Context(), repoLinkID); err != nil {
		h.writeErr(w, r, err, "delete repo link")
		return
	}
	h.emitTaskUpdated(task)
	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *EngineeringHandler) writeSubtaskList(w http.ResponseWriter, r *http.Request, parentTaskID uuid.UUID) {
	subtasks, err := h.subtasks.List(r.Context(), parentTaskID)
	if err != nil {
		h.writeErr(w, r, err, "list subtasks")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"subtasks": nonNilSubtasks(subtasks), "count": len(subtasks)})
}

func (h *EngineeringHandler) writeActivity(w http.ResponseWriter, r *http.Request, parentTaskID uuid.UUID) {
	items, err := h.activity.ListByParentTask(r.Context(), parentTaskID, intQuery(r, "limit", 20))
	if err != nil {
		h.writeErr(w, r, err, "list activity")
		return
	}
	if items == nil {
		items = []engineering.EngineeringActivity{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"activity": items, "count": len(items)})
}

func (h *EngineeringHandler) taskFromPath(w http.ResponseWriter, r *http.Request) (*store.TeamTaskData, uuid.UUID, bool) {
	taskID, ok := uuidPath(w, r, "taskId")
	if !ok {
		return nil, uuid.Nil, false
	}
	task, ok := h.authorizeTask(w, r, taskID)
	if !ok {
		return nil, uuid.Nil, false
	}
	return task, taskID, true
}

func (h *EngineeringHandler) subtaskFromPath(w http.ResponseWriter, r *http.Request) (*store.TeamTaskData, uuid.UUID, uuid.UUID, bool) {
	task, taskID, ok := h.taskFromPath(w, r)
	if !ok {
		return nil, uuid.Nil, uuid.Nil, false
	}
	subtaskID, ok := uuidPath(w, r, "subtaskId")
	if !ok {
		return nil, uuid.Nil, uuid.Nil, false
	}
	subtask, err := h.subtasks.Get(r.Context(), subtaskID)
	if err != nil {
		h.writeErr(w, r, err, "get subtask")
		return nil, uuid.Nil, uuid.Nil, false
	}
	if subtask.ParentTaskID != taskID {
		writeError(w, http.StatusNotFound, protocol.ErrNotFound, i18n.T(extractLocale(r), i18n.MsgEngSubtaskNotFound))
		return nil, uuid.Nil, uuid.Nil, false
	}
	return task, taskID, subtaskID, true
}

func (h *EngineeringHandler) authorizeTask(w http.ResponseWriter, r *http.Request, taskID uuid.UUID) (*store.TeamTaskData, bool) {
	locale := extractLocale(r)
	if h.tasks == nil {
		writeError(w, http.StatusInternalServerError, protocol.ErrInternal, i18n.T(locale, i18n.MsgTeamsNotConfigured))
		return nil, false
	}
	task, err := h.tasks.GetTask(r.Context(), taskID)
	if err != nil || task == nil {
		writeError(w, http.StatusNotFound, protocol.ErrNotFound, i18n.T(locale, i18n.MsgEngParentTaskNotFound))
		return nil, false
	}
	ctxTenant := store.TenantIDFromContext(r.Context())
	if ctxTenant != uuid.Nil && ctxTenant != store.MasterTenantID && task.TenantID != ctxTenant && !store.IsOwnerRole(r.Context()) {
		writeError(w, http.StatusForbidden, protocol.ErrUnauthorized, i18n.T(locale, i18n.MsgPermissionDenied, "task tenant"))
		return nil, false
	}
	userID := store.UserIDFromContext(r.Context())
	if userID != "" && !store.IsOwnerRole(r.Context()) && h.teamAuth != nil {
		allowed, err := h.teamAuth.HasTeamAccess(r.Context(), task.TeamID, userID)
		if err != nil {
			slog.Warn("engineering.team_access_check_failed", "task_id", taskID, "team_id", task.TeamID, "error", err)
		}
		if !allowed && task.UserID != userID && task.AssigneeUserID != userID {
			writeError(w, http.StatusForbidden, protocol.ErrUnauthorized, i18n.T(locale, i18n.MsgPermissionDenied, "task team"))
			return nil, false
		}
	}
	return task, true
}

func (h *EngineeringHandler) writeErr(w http.ResponseWriter, r *http.Request, err error, op string) {
	locale := extractLocale(r)
	switch {
	case errors.Is(err, engineering.ErrUnauthorizedTransition):
		writeError(w, http.StatusForbidden, protocol.ErrUnauthorized, i18n.T(locale, i18n.MsgEngUnauthorizedTransition, "agent"))
	case errors.Is(err, engineering.ErrInvalidTransition):
		writeError(w, http.StatusUnprocessableEntity, protocol.ErrFailedPrecondition, i18n.T(locale, i18n.MsgEngInvalidTransition, "", ""))
	case errors.Is(err, engineering.ErrGateRequiresHuman):
		writeError(w, http.StatusUnprocessableEntity, protocol.ErrFailedPrecondition, i18n.T(locale, i18n.MsgEngGateRequiresHuman))
	case errors.Is(err, engineering.ErrSubtaskNotFound):
		writeError(w, http.StatusNotFound, protocol.ErrNotFound, i18n.T(locale, i18n.MsgEngSubtaskNotFound))
	case errors.Is(err, engineering.ErrDocumentNotFound):
		writeError(w, http.StatusNotFound, protocol.ErrNotFound, i18n.T(locale, i18n.MsgNotFound, "document", ""))
	case errors.Is(err, engineering.ErrRepoLinkNotFound):
		writeError(w, http.StatusNotFound, protocol.ErrNotFound, i18n.T(locale, i18n.MsgNotFound, "repo link", ""))
	case errors.Is(err, engineering.ErrParentTaskNotFound):
		writeError(w, http.StatusNotFound, protocol.ErrNotFound, i18n.T(locale, i18n.MsgEngParentTaskNotFound))
	default:
		slog.Error("engineering.http failed", "op", op, "error", err)
		writeError(w, http.StatusInternalServerError, protocol.ErrInternal, i18n.T(locale, i18n.MsgInternalError, op))
	}
}

func (h *EngineeringHandler) emitTaskUpdated(task *store.TeamTaskData) {
	if h.msgBus == nil || task == nil {
		return
	}
	h.msgBus.Broadcast(bus.Event{
		Name: protocol.EventTeamTaskUpdated,
		Payload: protocol.TeamTaskEventPayload{
			TeamID:          task.TeamID.String(),
			TaskID:          task.ID.String(),
			TaskNumber:      task.TaskNumber,
			Subject:         task.Subject,
			Status:          task.Status,
			ProgressPercent: task.ProgressPercent,
			ProgressStep:    task.ProgressStep,
			ActorType:       "system",
			ActorID:         "engineering",
			Timestamp:       time.Now().UTC().Format(time.RFC3339),
		},
	})
}

func uuidPath(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue(name))
	if err != nil {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(extractLocale(r), i18n.MsgInvalidID, name))
		return uuid.Nil, false
	}
	return id, true
}

func uuidQuery(w http.ResponseWriter, r *http.Request, name string, required bool) (uuid.UUID, bool) {
	value := r.URL.Query().Get(name)
	if value == "" {
		if required {
			writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(extractLocale(r), i18n.MsgRequired, name))
			return uuid.Nil, false
		}
		return uuid.Nil, true
	}
	id, err := uuid.Parse(value)
	if err != nil {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(extractLocale(r), i18n.MsgInvalidID, name))
		return uuid.Nil, false
	}
	return id, true
}

func intQuery(r *http.Request, name string, def int) int {
	if value := r.URL.Query().Get(name); value != "" {
		if n, err := strconv.Atoi(value); err == nil && n >= 0 {
			return n
		}
	}
	return def
}

func nonNilSubtasks(in []engineering.EngineeringSubtask) []engineering.EngineeringSubtask {
	if in == nil {
		return []engineering.EngineeringSubtask{}
	}
	return in
}

//go:fix inline
func stringPtr(s string) *string { v := s; return &v }
