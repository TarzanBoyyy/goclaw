package http

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/channels/telegram"
	"github.com/nextlevelbuilder/goclaw/internal/i18n"
	"github.com/nextlevelbuilder/goclaw/internal/permissions"
	"github.com/nextlevelbuilder/goclaw/internal/store"
	"github.com/nextlevelbuilder/goclaw/pkg/protocol"
)

var telegramCommandRe = regexp.MustCompile(`^[a-z0-9_]{1,32}$`)

// normalizeTelegramCommand strips leading slash, lowercases, replaces invalid chars with _,
// and trims to 32 characters.
func normalizeTelegramCommand(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "/")
	s = strings.ToLower(s)
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	result := b.String()
	if utf8.RuneCountInString(result) > 32 {
		runes := []rune(result)
		result = string(runes[:32])
	}
	return result
}

// ChannelCommandsHandler handles slash command CRUD + sync for channel instances.
type ChannelCommandsHandler struct {
	commandStore  store.ChannelCommandStore
	instanceStore store.ChannelInstanceStore
}

// NewChannelCommandsHandler creates a new ChannelCommandsHandler.
func NewChannelCommandsHandler(commandStore store.ChannelCommandStore, instanceStore store.ChannelInstanceStore) *ChannelCommandsHandler {
	return &ChannelCommandsHandler{
		commandStore:  commandStore,
		instanceStore: instanceStore,
	}
}

// RegisterRoutes registers all channel command routes on the given mux.
func (h *ChannelCommandsHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/channels/instances/{id}/commands", h.auth(h.handleList))
	mux.HandleFunc("POST /v1/channels/instances/{id}/commands", h.adminAuth(h.handleCreate))
	mux.HandleFunc("PATCH /v1/channels/instances/{id}/commands/{commandId}", h.adminAuth(h.handleUpdate))
	mux.HandleFunc("PATCH /v1/channels/instances/{id}/commands/{commandId}/disable", h.adminAuth(h.handleToggleEnabled))
	mux.HandleFunc("DELETE /v1/channels/instances/{id}/commands/{commandId}", h.adminAuth(h.handleDelete))
	mux.HandleFunc("POST /v1/channels/instances/{id}/commands/seed-defaults", h.adminAuth(h.handleSeedDefaults))
	mux.HandleFunc("POST /v1/channels/instances/{id}/commands/sync", h.adminAuth(h.handleSync))
}

func (h *ChannelCommandsHandler) auth(next http.HandlerFunc) http.HandlerFunc {
	return requireAuth("", next)
}

func (h *ChannelCommandsHandler) adminAuth(next http.HandlerFunc) http.HandlerFunc {
	return requireAuth(permissions.RoleAdmin, next)
}

// resolveChannelID parses the {id} path value and verifies the channel instance exists.
func (h *ChannelCommandsHandler) resolveChannelID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	locale := store.LocaleFromContext(r.Context())
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "instance"))
		return uuid.Nil, false
	}
	if _, err := h.instanceStore.Get(r.Context(), id); err != nil {
		writeError(w, http.StatusNotFound, protocol.ErrNotFound, i18n.T(locale, i18n.MsgInstanceNotFound))
		return uuid.Nil, false
	}
	return id, true
}

func (h *ChannelCommandsHandler) handleList(w http.ResponseWriter, r *http.Request) {
	channelID, ok := h.resolveChannelID(w, r)
	if !ok {
		return
	}
	cmds, err := h.commandStore.List(r.Context(), channelID)
	if err != nil {
		locale := store.LocaleFromContext(r.Context())
		slog.Error("channel_commands.list", "error", err)
		writeError(w, http.StatusInternalServerError, protocol.ErrInternal, i18n.T(locale, i18n.MsgFailedToList, "commands"))
		return
	}
	if cmds == nil {
		cmds = []store.ChannelCommandData{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"commands": cmds})
}

func (h *ChannelCommandsHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	locale := store.LocaleFromContext(r.Context())
	channelID, ok := h.resolveChannelID(w, r)
	if !ok {
		return
	}

	var body struct {
		Command     string  `json:"command"`
		Description string  `json:"description"`
		AgentID     string  `json:"agent_id"`
		HandlerKey  string  `json:"handler_key"`
		Enabled     *bool   `json:"enabled"`
		ScopeType   string  `json:"scope_type"`
		ScopeChatID *string `json:"scope_chat_id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidJSON))
		return
	}

	body.Command = normalizeTelegramCommand(body.Command)
	if !telegramCommandRe.MatchString(body.Command) {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidRequest, "command must be 1-32 chars, only a-z, 0-9, underscore"))
		return
	}
	if strings.TrimSpace(body.Description) == "" {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgRequired, "description"))
		return
	}
	if len(body.Description) > 256 {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidRequest, "description must be at most 256 characters"))
		return
	}

	enabled := true
	if body.Enabled != nil {
		enabled = *body.Enabled
	}
	scopeType := body.ScopeType
	if scopeType == "" {
		scopeType = "default"
	}

	cmd := &store.ChannelCommandData{
		ChannelID:   channelID,
		Command:     body.Command,
		Description: body.Description,
		AgentID:     body.AgentID,
		HandlerKey:  body.HandlerKey,
		Enabled:     enabled,
		ScopeType:   scopeType,
		ScopeChatID: body.ScopeChatID,
	}

	if err := h.commandStore.Create(r.Context(), cmd); err != nil {
		if strings.Contains(err.Error(), "unique") || strings.Contains(err.Error(), "UNIQUE") || strings.Contains(err.Error(), "duplicate") {
			writeError(w, http.StatusConflict, protocol.ErrAlreadyExists, i18n.T(locale, i18n.MsgCommandAlreadyExists, body.Command))
			return
		}
		slog.Error("channel_commands.create", "error", err)
		writeError(w, http.StatusInternalServerError, protocol.ErrInternal, i18n.T(locale, i18n.MsgFailedToCreate, "command", "internal error"))
		return
	}

	writeJSON(w, http.StatusCreated, cmd)
}

func (h *ChannelCommandsHandler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	locale := store.LocaleFromContext(r.Context())
	_, ok := h.resolveChannelID(w, r)
	if !ok {
		return
	}

	commandID, err := uuid.Parse(r.PathValue("commandId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "command"))
		return
	}

	var body map[string]any
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidJSON))
		return
	}

	// Normalize command if being updated
	if v, ok := body["command"]; ok {
		if s, ok := v.(string); ok {
			normalized := normalizeTelegramCommand(s)
			if !telegramCommandRe.MatchString(normalized) {
				writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidRequest, "command must be 1-32 chars, only a-z, 0-9, underscore"))
				return
			}
			body["command"] = normalized
		}
	}

	// Allowlist
	allowed := map[string]bool{
		"command": true, "description": true, "agent_id": true,
		"handler_key": true, "enabled": true, "scope_type": true, "scope_chat_id": true,
	}
	body = filterAllowedKeys(body, allowed)

	if err := h.commandStore.Update(r.Context(), commandID, body); err != nil {
		slog.Error("channel_commands.update", "error", err)
		writeError(w, http.StatusInternalServerError, protocol.ErrInternal, i18n.T(locale, i18n.MsgFailedToUpdate, "command", "internal error"))
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *ChannelCommandsHandler) handleToggleEnabled(w http.ResponseWriter, r *http.Request) {
	locale := store.LocaleFromContext(r.Context())
	_, ok := h.resolveChannelID(w, r)
	if !ok {
		return
	}

	commandID, err := uuid.Parse(r.PathValue("commandId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "command"))
		return
	}

	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidJSON))
		return
	}

	if err := h.commandStore.Update(r.Context(), commandID, map[string]any{"enabled": body.Enabled}); err != nil {
		slog.Error("channel_commands.toggle", "error", err)
		writeError(w, http.StatusInternalServerError, protocol.ErrInternal, i18n.T(locale, i18n.MsgFailedToUpdate, "command", "internal error"))
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "updated"})
}

func (h *ChannelCommandsHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	locale := store.LocaleFromContext(r.Context())
	_, ok := h.resolveChannelID(w, r)
	if !ok {
		return
	}

	commandID, err := uuid.Parse(r.PathValue("commandId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgInvalidID, "command"))
		return
	}

	if _, err := h.commandStore.Get(r.Context(), commandID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, protocol.ErrNotFound, i18n.T(locale, i18n.MsgCommandNotFound))
			return
		}
	}

	if err := h.commandStore.Delete(r.Context(), commandID); err != nil {
		slog.Error("channel_commands.delete", "error", err)
		writeError(w, http.StatusInternalServerError, protocol.ErrInternal, i18n.T(locale, i18n.MsgFailedToDelete, "command", "internal error"))
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
}

func (h *ChannelCommandsHandler) handleSeedDefaults(w http.ResponseWriter, r *http.Request) {
	locale := store.LocaleFromContext(r.Context())
	channelID, ok := h.resolveChannelID(w, r)
	if !ok {
		return
	}

	tenantID := store.TenantIDFromContext(r.Context())
	if tenantID == uuid.Nil {
		tenantID = store.MasterTenantID
	}

	defaults := store.DefaultPMCommands(channelID, tenantID)
	if err := h.commandStore.SeedDefaults(r.Context(), defaults); err != nil {
		slog.Error("channel_commands.seed_defaults", "error", err)
		writeError(w, http.StatusInternalServerError, protocol.ErrInternal, i18n.T(locale, i18n.MsgFailedToCreate, "default commands", "internal error"))
		return
	}

	cmds, _ := h.commandStore.List(r.Context(), channelID)
	if cmds == nil {
		cmds = []store.ChannelCommandData{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "seeded", "commands": cmds})
}

func (h *ChannelCommandsHandler) handleSync(w http.ResponseWriter, r *http.Request) {
	locale := store.LocaleFromContext(r.Context())
	channelID, ok := h.resolveChannelID(w, r)
	if !ok {
		return
	}

	// Load the channel instance to get type + credentials.
	inst, err := h.instanceStore.Get(r.Context(), channelID)
	if err != nil {
		writeError(w, http.StatusNotFound, protocol.ErrNotFound, i18n.T(locale, i18n.MsgInstanceNotFound))
		return
	}

	if inst.ChannelType != "telegram" {
		writeError(w, http.StatusBadRequest, protocol.ErrInvalidRequest, i18n.T(locale, i18n.MsgCommandNotTelegram))
		return
	}

	// Extract bot token from decrypted credentials (never log it).
	if len(inst.Credentials) == 0 {
		writeError(w, http.StatusBadRequest, protocol.ErrFailedPrecondition, i18n.T(locale, i18n.MsgCommandCredentialsMissing))
		return
	}
	var creds struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(inst.Credentials, &creds); err != nil || creds.Token == "" {
		writeError(w, http.StatusBadRequest, protocol.ErrFailedPrecondition, i18n.T(locale, i18n.MsgCommandCredentialsMissing))
		return
	}

	// Load enabled commands.
	cmds, err := h.commandStore.ListEnabled(r.Context(), channelID)
	if err != nil {
		slog.Error("channel_commands.sync.list", "error", err)
		writeError(w, http.StatusInternalServerError, protocol.ErrInternal, i18n.T(locale, i18n.MsgCommandSyncFailed, "failed to load commands"))
		return
	}

	// Call Telegram API via backend only — token never leaves server.
	if err := telegram.SyncCommandsToTelegram(r.Context(), creds.Token, cmds); err != nil {
		slog.Warn("channel_commands.sync.telegram", "channel_id", channelID, "error", err)
		writeError(w, http.StatusBadGateway, protocol.ErrInternal, i18n.T(locale, i18n.MsgCommandSyncFailed, err.Error()))
		return
	}

	// Mark synced timestamp.
	syncedAt := time.Now()
	if err := h.commandStore.MarkSynced(r.Context(), channelID, syncedAt); err != nil {
		slog.Warn("channel_commands.sync.mark_synced", "error", err)
		// Non-fatal — sync succeeded, just metadata update failed.
	}

	// Build response payload.
	type syncedCmd struct {
		Command     string `json:"command"`
		Description string `json:"description"`
	}
	synced := make([]syncedCmd, 0, len(cmds))
	for _, c := range cmds {
		synced = append(synced, syncedCmd{Command: c.Command, Description: c.Description})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"syncedCount": len(synced),
		"commands":    synced,
	})
}
