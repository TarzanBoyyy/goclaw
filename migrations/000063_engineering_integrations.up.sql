CREATE TABLE engineering_github_enrichment (
    id TEXT PRIMARY KEY DEFAULT gen_random_uuid()::text,
    repo_link_id TEXT NOT NULL UNIQUE REFERENCES engineering_repo_link(id) ON DELETE CASCADE,
    pr_state TEXT,
    pr_title TEXT,
    pr_author TEXT,
    commits_ahead INTEGER DEFAULT 0,
    commits_behind INTEGER DEFAULT 0,
    additions INTEGER DEFAULT 0,
    deletions INTEGER DEFAULT 0,
    changed_files INTEGER DEFAULT 0,
    review_state TEXT,
    ci_state TEXT,
    ci_url TEXT,
    merged_at TIMESTAMPTZ,
    closed_at TIMESTAMPTZ,
    enriched_at TIMESTAMPTZ,
    enrich_error TEXT,
    raw JSONB DEFAULT '{}',
    created_at TIMESTAMPTZ DEFAULT now(),
    updated_at TIMESTAMPTZ DEFAULT now()
);
CREATE INDEX idx_github_enrichment_repo_link ON engineering_github_enrichment(repo_link_id);
