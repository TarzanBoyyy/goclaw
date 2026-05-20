-- Migration 000058: channel_commands table
-- Stores per-channel slash command registry (initially for Telegram).

CREATE TABLE IF NOT EXISTS channel_commands (
    id             UUID NOT NULL DEFAULT uuid_generate_v7(),
    tenant_id      UUID NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    channel_id     UUID NOT NULL REFERENCES channel_instances(id) ON DELETE CASCADE,
    command        VARCHAR(32)  NOT NULL,
    description    VARCHAR(256) NOT NULL DEFAULT '',
    agent_id       VARCHAR(255) NOT NULL DEFAULT '',
    handler_key    VARCHAR(100) NOT NULL DEFAULT '',
    enabled        BOOLEAN      NOT NULL DEFAULT TRUE,
    scope_type     VARCHAR(50)  NOT NULL DEFAULT 'default',
    scope_chat_id  VARCHAR(100),
    last_synced_at TIMESTAMPTZ,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    PRIMARY KEY (id),
    UNIQUE (channel_id, command)
);

CREATE INDEX IF NOT EXISTS idx_channel_commands_channel ON channel_commands(channel_id);
CREATE INDEX IF NOT EXISTS idx_channel_commands_tenant  ON channel_commands(tenant_id);
CREATE INDEX IF NOT EXISTS idx_channel_commands_enabled ON channel_commands(channel_id, enabled) WHERE enabled = TRUE;
