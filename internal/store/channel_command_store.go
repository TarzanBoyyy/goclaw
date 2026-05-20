package store

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// ChannelCommandData represents a registered slash command for a channel instance.
type ChannelCommandData struct {
	BaseModel
	TenantID     uuid.UUID  `json:"tenant_id,omitempty" db:"tenant_id"`
	ChannelID    uuid.UUID  `json:"channel_id" db:"channel_id"`
	Command      string     `json:"command" db:"command"`           // stored without slash, e.g. "newtask"
	Description  string     `json:"description" db:"description"`
	AgentID      string     `json:"agent_id" db:"agent_id"`
	HandlerKey   string     `json:"handler_key" db:"handler_key"`
	Enabled      bool       `json:"enabled" db:"enabled"`
	ScopeType    string     `json:"scope_type" db:"scope_type"`
	ScopeChatID  *string    `json:"scope_chat_id,omitempty" db:"scope_chat_id"`
	LastSyncedAt *time.Time `json:"last_synced_at,omitempty" db:"last_synced_at"`
}

// DefaultPMCommands returns the default PM Agent slash commands for seeding.
func DefaultPMCommands(channelID, tenantID uuid.UUID) []ChannelCommandData {
	return []ChannelCommandData{
		{ChannelID: channelID, TenantID: tenantID, Command: "newtask", Description: "Submit a new task requirement", AgentID: "pm-agent", HandlerKey: "PM_NEW_TASK", Enabled: true, ScopeType: "default"},
		{ChannelID: channelID, TenantID: tenantID, Command: "confirm_task", Description: "Confirm draft and create GoClaw task", AgentID: "pm-agent", HandlerKey: "PM_CONFIRM_TASK", Enabled: true, ScopeType: "default"},
		{ChannelID: channelID, TenantID: tenantID, Command: "update_task_draft", Description: "Update a pending task draft", AgentID: "pm-agent", HandlerKey: "PM_UPDATE_TASK_DRAFT", Enabled: true, ScopeType: "default"},
		{ChannelID: channelID, TenantID: tenantID, Command: "cancel_task_draft", Description: "Cancel a pending task draft", AgentID: "pm-agent", HandlerKey: "PM_CANCEL_TASK_DRAFT", Enabled: true, ScopeType: "default"},
		{ChannelID: channelID, TenantID: tenantID, Command: "task_draft_status", Description: "Check pending task draft status", AgentID: "pm-agent", HandlerKey: "PM_TASK_DRAFT_STATUS", Enabled: true, ScopeType: "default"},
		{ChannelID: channelID, TenantID: tenantID, Command: "help", Description: "Show PM Agent commands", AgentID: "pm-agent", HandlerKey: "PM_HELP", Enabled: true, ScopeType: "default"},
	}
}

// ChannelCommandStore manages per-channel slash command registrations.
type ChannelCommandStore interface {
	// List returns all commands for a channel (enabled and disabled).
	List(ctx context.Context, channelID uuid.UUID) ([]ChannelCommandData, error)
	// ListEnabled returns only enabled commands for a channel.
	ListEnabled(ctx context.Context, channelID uuid.UUID) ([]ChannelCommandData, error)
	// Get returns a command by its ID.
	Get(ctx context.Context, id uuid.UUID) (*ChannelCommandData, error)
	// GetByCommand returns a command by channel + command name (without slash).
	GetByCommand(ctx context.Context, channelID uuid.UUID, command string) (*ChannelCommandData, error)
	// Create inserts a new command record.
	Create(ctx context.Context, cmd *ChannelCommandData) error
	// Update applies a partial update to a command record.
	Update(ctx context.Context, id uuid.UUID, updates map[string]any) error
	// Delete hard-deletes a command record.
	Delete(ctx context.Context, id uuid.UUID) error
	// MarkSynced updates last_synced_at for all commands of a channel.
	MarkSynced(ctx context.Context, channelID uuid.UUID, syncedAt time.Time) error
	// SeedDefaults inserts default commands, skipping any that already exist (idempotent).
	SeedDefaults(ctx context.Context, defaults []ChannelCommandData) error
}
