//go:build sqlite || sqliteonly

package sqlitestore

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// SQLiteChannelCommandStore implements store.ChannelCommandStore backed by SQLite.
type SQLiteChannelCommandStore struct {
	db *sql.DB
}

// NewSQLiteChannelCommandStore creates a new SQLiteChannelCommandStore.
func NewSQLiteChannelCommandStore(db *sql.DB) *SQLiteChannelCommandStore {
	return &SQLiteChannelCommandStore{db: db}
}

const channelCommandSelectCols = `id, tenant_id, channel_id, command, description,
 agent_id, handler_key, enabled, scope_type, scope_chat_id, last_synced_at,
 created_at, updated_at`

func (s *SQLiteChannelCommandStore) scanCommand(row *sql.Row) (*store.ChannelCommandData, error) {
	var c store.ChannelCommandData
	var enabledInt int
	var lastSynced nullSqliteTime
	createdAt, updatedAt := scanTimePair()

	err := row.Scan(
		&c.ID, &c.TenantID, &c.ChannelID, &c.Command, &c.Description,
		&c.AgentID, &c.HandlerKey, &enabledInt, &c.ScopeType, &c.ScopeChatID, &lastSynced,
		createdAt, updatedAt,
	)
	if err != nil {
		return nil, err
	}
	c.Enabled = enabledInt != 0
	c.CreatedAt = createdAt.Time
	c.UpdatedAt = updatedAt.Time
	if lastSynced.Valid {
		t := lastSynced.Time
		c.LastSyncedAt = &t
	}
	return &c, nil
}

func (s *SQLiteChannelCommandStore) scanCommands(rows *sql.Rows) ([]store.ChannelCommandData, error) {
	defer rows.Close()
	var result []store.ChannelCommandData
	for rows.Next() {
		var c store.ChannelCommandData
		var enabledInt int
		var lastSynced nullSqliteTime
		createdAt, updatedAt := scanTimePair()

		if err := rows.Scan(
			&c.ID, &c.TenantID, &c.ChannelID, &c.Command, &c.Description,
			&c.AgentID, &c.HandlerKey, &enabledInt, &c.ScopeType, &c.ScopeChatID, &lastSynced,
			createdAt, updatedAt,
		); err != nil {
			continue
		}
		c.Enabled = enabledInt != 0
		c.CreatedAt = createdAt.Time
		c.UpdatedAt = updatedAt.Time
		if lastSynced.Valid {
			t := lastSynced.Time
			c.LastSyncedAt = &t
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

func (s *SQLiteChannelCommandStore) List(ctx context.Context, channelID uuid.UUID) ([]store.ChannelCommandData, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+channelCommandSelectCols+` FROM channel_commands
		 WHERE channel_id = ? ORDER BY command ASC`, channelID.String())
	if err != nil {
		return nil, err
	}
	return s.scanCommands(rows)
}

func (s *SQLiteChannelCommandStore) ListEnabled(ctx context.Context, channelID uuid.UUID) ([]store.ChannelCommandData, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+channelCommandSelectCols+` FROM channel_commands
		 WHERE channel_id = ? AND enabled = 1 ORDER BY command ASC`, channelID.String())
	if err != nil {
		return nil, err
	}
	return s.scanCommands(rows)
}

func (s *SQLiteChannelCommandStore) Get(ctx context.Context, id uuid.UUID) (*store.ChannelCommandData, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT `+channelCommandSelectCols+` FROM channel_commands WHERE id = ?`, id.String())
	return s.scanCommand(row)
}

func (s *SQLiteChannelCommandStore) GetByCommand(ctx context.Context, channelID uuid.UUID, command string) (*store.ChannelCommandData, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT `+channelCommandSelectCols+` FROM channel_commands
		 WHERE channel_id = ? AND command = ?`, channelID.String(), command)
	return s.scanCommand(row)
}

func (s *SQLiteChannelCommandStore) Create(ctx context.Context, cmd *store.ChannelCommandData) error {
	if cmd.ID == uuid.Nil {
		cmd.ID = store.GenNewID()
	}
	now := time.Now()
	cmd.CreatedAt = now
	cmd.UpdatedAt = now

	tenantID := store.TenantIDFromContext(ctx)
	if tenantID == uuid.Nil {
		tenantID = store.MasterTenantID
	}
	cmd.TenantID = tenantID

	if cmd.ScopeType == "" {
		cmd.ScopeType = "default"
	}

	enabledInt := 0
	if cmd.Enabled {
		enabledInt = 1
	}

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO channel_commands
		 (id, tenant_id, channel_id, command, description, agent_id, handler_key,
		  enabled, scope_type, scope_chat_id, created_at, updated_at)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
		cmd.ID.String(), cmd.TenantID.String(), cmd.ChannelID.String(),
		cmd.Command, cmd.Description, cmd.AgentID, cmd.HandlerKey,
		enabledInt, cmd.ScopeType, cmd.ScopeChatID,
		now, now,
	)
	return err
}

func (s *SQLiteChannelCommandStore) Update(ctx context.Context, id uuid.UUID, updates map[string]any) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now()

	// Convert bool enabled to int for SQLite
	if v, ok := updates["enabled"]; ok {
		switch b := v.(type) {
		case bool:
			if b {
				updates["enabled"] = 1
			} else {
				updates["enabled"] = 0
			}
		}
	}

	setClauses := make([]string, 0, len(updates))
	args := make([]any, 0, len(updates)+1)
	for k, v := range updates {
		setClauses = append(setClauses, fmt.Sprintf("%s = ?", k))
		args = append(args, v)
	}
	args = append(args, id.String())

	query := fmt.Sprintf(
		`UPDATE channel_commands SET %s WHERE id = ?`,
		strings.Join(setClauses, ", "),
	)
	_, err := s.db.ExecContext(ctx, query, args...)
	return err
}

func (s *SQLiteChannelCommandStore) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM channel_commands WHERE id = ?`, id.String())
	return err
}

func (s *SQLiteChannelCommandStore) MarkSynced(ctx context.Context, channelID uuid.UUID, syncedAt time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE channel_commands SET last_synced_at = ?, updated_at = ?
		 WHERE channel_id = ? AND enabled = 1`,
		syncedAt, time.Now(), channelID.String(),
	)
	return err
}

func (s *SQLiteChannelCommandStore) SeedDefaults(ctx context.Context, defaults []store.ChannelCommandData) error {
	tenantID := store.TenantIDFromContext(ctx)
	if tenantID == uuid.Nil {
		tenantID = store.MasterTenantID
	}
	now := time.Now()
	for _, d := range defaults {
		if d.ID == uuid.Nil {
			d.ID = store.GenNewID()
		}
		d.TenantID = tenantID
		if d.ScopeType == "" {
			d.ScopeType = "default"
		}
		enabledInt := 0
		if d.Enabled {
			enabledInt = 1
		}
		_, err := s.db.ExecContext(ctx,
			`INSERT OR IGNORE INTO channel_commands
			 (id, tenant_id, channel_id, command, description, agent_id, handler_key,
			  enabled, scope_type, scope_chat_id, created_at, updated_at)
			 VALUES (?,?,?,?,?,?,?,?,?,?,?,?)`,
			d.ID.String(), d.TenantID.String(), d.ChannelID.String(),
			d.Command, d.Description, d.AgentID, d.HandlerKey,
			enabledInt, d.ScopeType, d.ScopeChatID,
			now, now,
		)
		if err != nil {
			return fmt.Errorf("seed command %q: %w", d.Command, err)
		}
	}
	return nil
}

// Ensure interface is satisfied at compile time.
var _ store.ChannelCommandStore = (*SQLiteChannelCommandStore)(nil)
