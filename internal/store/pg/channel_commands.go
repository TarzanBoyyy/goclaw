package pg

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/nextlevelbuilder/goclaw/internal/store"
)

// PGChannelCommandStore implements store.ChannelCommandStore backed by PostgreSQL.
type PGChannelCommandStore struct {
	db *sql.DB
}

// NewPGChannelCommandStore creates a new PGChannelCommandStore.
func NewPGChannelCommandStore(db *sql.DB) *PGChannelCommandStore {
	return &PGChannelCommandStore{db: db}
}

const channelCommandSelectCols = `id, tenant_id, channel_id, command, description,
 agent_id, handler_key, enabled, scope_type, scope_chat_id, last_synced_at,
 created_at, updated_at`

func (s *PGChannelCommandStore) scanCommand(row *sql.Row) (*store.ChannelCommandData, error) {
	var c store.ChannelCommandData
	err := row.Scan(
		&c.ID, &c.TenantID, &c.ChannelID, &c.Command, &c.Description,
		&c.AgentID, &c.HandlerKey, &c.Enabled, &c.ScopeType, &c.ScopeChatID, &c.LastSyncedAt,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *PGChannelCommandStore) scanCommands(rows *sql.Rows) ([]store.ChannelCommandData, error) {
	defer rows.Close()
	var result []store.ChannelCommandData
	for rows.Next() {
		var c store.ChannelCommandData
		if err := rows.Scan(
			&c.ID, &c.TenantID, &c.ChannelID, &c.Command, &c.Description,
			&c.AgentID, &c.HandlerKey, &c.Enabled, &c.ScopeType, &c.ScopeChatID, &c.LastSyncedAt,
			&c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			continue
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

func (s *PGChannelCommandStore) List(ctx context.Context, channelID uuid.UUID) ([]store.ChannelCommandData, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+channelCommandSelectCols+` FROM channel_commands
		 WHERE channel_id = $1 ORDER BY command ASC`, channelID)
	if err != nil {
		return nil, err
	}
	return s.scanCommands(rows)
}

func (s *PGChannelCommandStore) ListEnabled(ctx context.Context, channelID uuid.UUID) ([]store.ChannelCommandData, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT `+channelCommandSelectCols+` FROM channel_commands
		 WHERE channel_id = $1 AND enabled = TRUE ORDER BY command ASC`, channelID)
	if err != nil {
		return nil, err
	}
	return s.scanCommands(rows)
}

func (s *PGChannelCommandStore) Get(ctx context.Context, id uuid.UUID) (*store.ChannelCommandData, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT `+channelCommandSelectCols+` FROM channel_commands WHERE id = $1`, id)
	return s.scanCommand(row)
}

func (s *PGChannelCommandStore) GetByCommand(ctx context.Context, channelID uuid.UUID, command string) (*store.ChannelCommandData, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT `+channelCommandSelectCols+` FROM channel_commands
		 WHERE channel_id = $1 AND command = $2`, channelID, command)
	return s.scanCommand(row)
}

func (s *PGChannelCommandStore) Create(ctx context.Context, cmd *store.ChannelCommandData) error {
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

	_, err := s.db.ExecContext(ctx,
		`INSERT INTO channel_commands
		 (id, tenant_id, channel_id, command, description, agent_id, handler_key,
		  enabled, scope_type, scope_chat_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
		cmd.ID, cmd.TenantID, cmd.ChannelID, cmd.Command, cmd.Description,
		cmd.AgentID, cmd.HandlerKey, cmd.Enabled, cmd.ScopeType, cmd.ScopeChatID,
		now, now,
	)
	return err
}

func (s *PGChannelCommandStore) Update(ctx context.Context, id uuid.UUID, updates map[string]any) error {
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now()

	setClauses := make([]string, 0, len(updates))
	args := make([]any, 0, len(updates)+1)
	i := 1
	for k, v := range updates {
		setClauses = append(setClauses, fmt.Sprintf("%s = $%d", k, i))
		args = append(args, v)
		i++
	}
	args = append(args, id)

	query := fmt.Sprintf(
		`UPDATE channel_commands SET %s WHERE id = $%d`,
		strings.Join(setClauses, ", "), i,
	)
	_, err := s.db.ExecContext(ctx, query, args...)
	return err
}

func (s *PGChannelCommandStore) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM channel_commands WHERE id = $1`, id)
	return err
}

func (s *PGChannelCommandStore) MarkSynced(ctx context.Context, channelID uuid.UUID, syncedAt time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`UPDATE channel_commands SET last_synced_at = $1, updated_at = $2
		 WHERE channel_id = $3 AND enabled = TRUE`,
		syncedAt, time.Now(), channelID,
	)
	return err
}

func (s *PGChannelCommandStore) SeedDefaults(ctx context.Context, defaults []store.ChannelCommandData) error {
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
		_, err := s.db.ExecContext(ctx,
			`INSERT INTO channel_commands
			 (id, tenant_id, channel_id, command, description, agent_id, handler_key,
			  enabled, scope_type, scope_chat_id, created_at, updated_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
			 ON CONFLICT (channel_id, command) DO NOTHING`,
			d.ID, d.TenantID, d.ChannelID, d.Command, d.Description,
			d.AgentID, d.HandlerKey, d.Enabled, d.ScopeType, d.ScopeChatID,
			now, now,
		)
		if err != nil {
			return fmt.Errorf("seed command %q: %w", d.Command, err)
		}
	}
	return nil
}

// Ensure interface is satisfied at compile time.
var _ store.ChannelCommandStore = (*PGChannelCommandStore)(nil)
