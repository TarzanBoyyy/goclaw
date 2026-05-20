-- ============================================================
-- Migration 000062: Engineering Workflow Tables
-- ============================================================

CREATE TABLE engineering_subtask (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    parent_task_id   UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    tenant_id        UUID NOT NULL,
    team_id          UUID NOT NULL,
    subtask_type     TEXT NOT NULL,
    title            TEXT NOT NULL,
    description      TEXT,
    status           TEXT NOT NULL DEFAULT 'DRAFT',
    owner_agent_id   UUID REFERENCES agents(id) ON DELETE SET NULL,
    sort_order       INTEGER NOT NULL DEFAULT 0,
    priority         TEXT,
    blocked_reason   TEXT,
    metadata         JSONB NOT NULL DEFAULT '{}',
    started_at       TIMESTAMPTZ,
    completed_at     TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by       UUID,
    updated_by       UUID
);
CREATE INDEX idx_eng_subtask_parent  ON engineering_subtask(parent_task_id);
CREATE INDEX idx_eng_subtask_team_st ON engineering_subtask(team_id, status);
CREATE INDEX idx_eng_subtask_tenant  ON engineering_subtask(tenant_id, parent_task_id);
CREATE INDEX idx_eng_subtask_owner   ON engineering_subtask(owner_agent_id) WHERE owner_agent_id IS NOT NULL;
CREATE INDEX idx_eng_subtask_updated ON engineering_subtask(updated_at DESC);

CREATE TABLE engineering_subtask_status_history (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    subtask_id       UUID NOT NULL REFERENCES engineering_subtask(id) ON DELETE CASCADE,
    parent_task_id   UUID NOT NULL,
    from_status      TEXT,
    to_status        TEXT NOT NULL,
    reason           TEXT,
    changed_by       UUID,
    changed_by_type  TEXT NOT NULL DEFAULT 'USER',
    changed_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata         JSONB NOT NULL DEFAULT '{}'
);
CREATE INDEX idx_eng_sth_subtask ON engineering_subtask_status_history(subtask_id, changed_at DESC);
CREATE INDEX idx_eng_sth_parent  ON engineering_subtask_status_history(parent_task_id, changed_at DESC);

CREATE TABLE engineering_task_document (
    id               UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    parent_task_id   UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    tenant_id        UUID NOT NULL,
    team_id          UUID NOT NULL,
    doc_type         TEXT NOT NULL,
    title            TEXT NOT NULL,
    content_markdown TEXT NOT NULL DEFAULT '',
    version          INTEGER NOT NULL DEFAULT 1,
    is_active        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by       UUID,
    updated_by       UUID
);
CREATE INDEX idx_eng_doc_parent ON engineering_task_document(parent_task_id);
CREATE INDEX idx_eng_doc_type   ON engineering_task_document(parent_task_id, doc_type) WHERE is_active = TRUE;

CREATE TABLE engineering_task_comment (
    id              UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    parent_task_id  UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    subtask_id      UUID REFERENCES engineering_subtask(id) ON DELETE SET NULL,
    tenant_id       UUID NOT NULL,
    team_id         UUID NOT NULL,
    author_agent_id UUID REFERENCES agents(id) ON DELETE SET NULL,
    author_user_id  TEXT,
    comment_type    TEXT NOT NULL DEFAULT 'GENERAL',
    body            TEXT NOT NULL,
    metadata        JSONB NOT NULL DEFAULT '{}',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_eng_comment_parent  ON engineering_task_comment(parent_task_id, created_at DESC);
CREATE INDEX idx_eng_comment_subtask ON engineering_task_comment(subtask_id) WHERE subtask_id IS NOT NULL;

CREATE TABLE engineering_repo_link (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    parent_task_id      UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    subtask_id          UUID REFERENCES engineering_subtask(id) ON DELETE SET NULL,
    repo_url            TEXT NOT NULL,
    repo_name           TEXT,
    branch_name         TEXT,
    pull_request_url    TEXT,
    pull_request_number TEXT,
    commit_sha          TEXT,
    link_type           TEXT NOT NULL DEFAULT 'repo',
    is_primary          BOOLEAN NOT NULL DEFAULT FALSE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_eng_repo_parent ON engineering_repo_link(parent_task_id);

CREATE TABLE engineering_agent_activity (
    id             UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    parent_task_id UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    subtask_id     UUID REFERENCES engineering_subtask(id) ON DELETE SET NULL,
    agent_id       UUID REFERENCES agents(id) ON DELETE SET NULL,
    activity_type  TEXT NOT NULL,
    summary        TEXT,
    metadata       JSONB NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_eng_activity_parent ON engineering_agent_activity(parent_task_id, created_at DESC);
CREATE INDEX idx_eng_activity_agent  ON engineering_agent_activity(agent_id) WHERE agent_id IS NOT NULL;

CREATE TABLE engineering_progress_snapshot (
    id                 UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    parent_task_id     UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    progress_percent   INTEGER NOT NULL CHECK (progress_percent BETWEEN 0 AND 100),
    progress_step      TEXT,
    open_subtasks      INTEGER NOT NULL DEFAULT 0,
    completed_subtasks INTEGER NOT NULL DEFAULT 0,
    blocked_subtasks   INTEGER NOT NULL DEFAULT 0,
    in_review_subtasks INTEGER NOT NULL DEFAULT 0,
    captured_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    metadata           JSONB NOT NULL DEFAULT '{}'
);
CREATE INDEX idx_eng_progress_parent ON engineering_progress_snapshot(parent_task_id, captured_at DESC);
