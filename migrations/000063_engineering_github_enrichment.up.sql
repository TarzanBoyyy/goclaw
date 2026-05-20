-- ============================================================
-- Migration 000063: Engineering GitHub Enrichment
-- ============================================================

CREATE TABLE engineering_github_enrichment (
    id                  UUID PRIMARY KEY DEFAULT uuid_generate_v7(),
    repo_link_id        UUID NOT NULL REFERENCES engineering_repo_link(id) ON DELETE CASCADE,
    tenant_id           UUID NOT NULL,
    parent_task_id       UUID NOT NULL REFERENCES team_tasks(id) ON DELETE CASCADE,
    link_type            TEXT NOT NULL,
    pull_request_url     TEXT,
    pr_state             TEXT,
    pr_title             TEXT,
    pr_author            TEXT,
    commits_ahead        INTEGER NOT NULL DEFAULT 0,
    commits_behind       INTEGER NOT NULL DEFAULT 0,
    additions            INTEGER NOT NULL DEFAULT 0,
    deletions            INTEGER NOT NULL DEFAULT 0,
    changed_files        INTEGER NOT NULL DEFAULT 0,
    review_state         TEXT,
    ci_state             TEXT,
    ci_url               TEXT,
    merged_at            TIMESTAMPTZ,
    closed_at            TIMESTAMPTZ,
    enriched_at          TIMESTAMPTZ,
    enrich_error         TEXT,
    raw                  JSONB NOT NULL DEFAULT '{}',
    consecutive_failures INTEGER NOT NULL DEFAULT 0,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(repo_link_id)
);

CREATE INDEX idx_eng_github_enrichment_parent ON engineering_github_enrichment(parent_task_id, enriched_at DESC);
CREATE INDEX idx_eng_github_enrichment_tenant ON engineering_github_enrichment(tenant_id, enriched_at DESC);
