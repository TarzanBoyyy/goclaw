## ADDED Requirements

### Requirement: GitHub enrichment table

The system SHALL define `engineering_github_enrichment` with a 1:1 FK to `engineering_repo_link(id)` `ON DELETE CASCADE` and `UNIQUE` constraint on `repo_link_id`. Fields per `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md` §18.1: `pr_state`, `pr_title`, `pr_author`, `commits_ahead`, `commits_behind`, `additions`, `deletions`, `changed_files`, `review_state`, `ci_state`, `ci_url`, `merged_at`, `closed_at`, `enriched_at`, `enrich_error`, `raw` JSONB.

#### Scenario: Migration applies on PG and SQLite
- **WHEN** migration 000063 runs against fresh PG and the SQLite mirror is initialised on a fresh desktop install
- **THEN** the table exists in both with correct columns and the unique index on `repo_link_id`.

### Requirement: PAT-based auth per tenant

The system SHALL store GitHub Personal Access Tokens per tenant in `oauth_credentials`, AES-256-GCM encrypted via `internal/crypto/`. Token write/delete routes SHALL require tenant admin (`requireTenantAdmin`); system-wide token writes SHALL require master scope.

#### Scenario: Token never appears in API responses
- **WHEN** any API endpoint returns OAuth status
- **THEN** the response indicates `configured: bool, scope: string, tokenLastUsed?: timestamp` only — never the token value.

### Requirement: PR URL validation (SSRF guard)

The system SHALL validate PR URLs at link-creation time against `^https://github\.com/[\w.-]+/[\w.-]+(/pull/\d+)?$`. Anything else MUST return HTTP 400 with no DB write.

#### Scenario: Non-GitHub URL rejected
- **WHEN** a caller posts `repo_url = "https://example.com/foo"` with `link_type=pr`
- **THEN** the API returns 400 and no `engineering_repo_link` row is written.

### Requirement: On-attach synchronous enrichment

When a `link_type=pr` repo link is created, the system SHALL synchronously call `github.EnrichRepoLink(ctx, repoLinkID)` before returning the API response. The response payload includes the new enrichment data.

#### Scenario: Card renders with full state immediately
- **WHEN** a user attaches a PR URL via UI
- **THEN** the card shows PR state, CI state, review state, and diff stats within the API response — not after a separate refresh.

### Requirement: On-demand refresh route

The system SHALL expose `POST /v1/tasks/:taskId/engineering/repo-links/:id/refresh` that re-fetches GitHub data and updates the enrichment row. Auth: caller must have parent task access.

#### Scenario: Refresh updates state
- **WHEN** a user clicks the refresh icon
- **THEN** the API call returns the updated enrichment data with a fresh `enriched_at`.

### Requirement: Background refresher cron

The system SHALL register a cron job `engineeringIntegrationRefresher` running every 5 minutes. The job SHALL refresh enrichments where `enriched_at < now() - 5m` AND the parent task status is `in_progress` or `in_review`. The job SHALL cap each tick at 100 refreshes.

#### Scenario: Stale active task is refreshed
- **WHEN** a task in `in_progress` has a PR link enriched 6 minutes ago
- **THEN** the next cron tick refreshes it.

#### Scenario: Completed task is not refreshed
- **WHEN** a task in `completed` has a stale PR link
- **THEN** the cron job ignores it.

### Requirement: Rate-limit awareness

The system SHALL respect GitHub primary and secondary rate limits. When `X-RateLimit-Remaining < 200` the background refresher SHALL pause for that token; on-demand refreshes are still allowed but surface a warning toast in the UI. On 403 secondary rate limit the client SHALL retry with exponential backoff up to 3 attempts. On 404 the enrichment row SHALL be marked `enrich_error="pr_deleted"` and stop retrying.

#### Scenario: Background pauses near limit
- **WHEN** the API returns `X-RateLimit-Remaining: 150` for tenant A's token
- **THEN** the next background tick skips tenant A's enrichments until the rate limit window resets.

### Requirement: Failure handling and backoff

Errors SHALL be stored in `enrich_error` (not just logs). The `raw` JSONB SHALL include `consecutiveFailures: int, lastErrorAt: timestamp`. After 3 consecutive failures the background refresh frequency SHALL drop to hourly for that row until a successful manual refresh resets the counter.

#### Scenario: Persistent failure backs off
- **WHEN** an enrichment fails 3 times in a row on background refresh
- **THEN** subsequent background ticks skip it for 1 hour and a manual refresh is required to re-enable normal cadence.

### Requirement: Aggregate engineering payload includes enrichment

`GET /v1/tasks/:taskId/engineering` SHALL include an `enrichment` object inside each `repoLinks` entry where `link_type=pr` and an enrichment row exists. Repo links of other types or without enrichment SHALL omit the field.

#### Scenario: Payload shape per spec §20.2
- **WHEN** the API returns the aggregate payload for an engineering-enabled task
- **THEN** every PR link includes `enrichment` with at minimum `prState`, `additions`, `deletions`, `changedFiles`, `reviewState`, `ciState`, `enrichedAt`.

### Requirement: Frontend renders enrichment

The `RepoLinkCard` (from `engineering-workflow-frontend`) SHALL display PR state badge, CI state dot, review state, diff stats, and a refresh button. When `enrich_error` is set, an error icon SHALL render with the message in a tooltip and the refresh button SHALL remain enabled.

#### Scenario: Failed enrichment shows error icon
- **WHEN** an enrichment has `enrich_error="pr_deleted"`
- **THEN** the card shows a red error icon, the tooltip reads "PR not found on GitHub (deleted or no access)", and a refresh button remains usable.
