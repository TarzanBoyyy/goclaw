## Why

The engineering workflow extension (Phases 1–12) is largely implemented but has 5 critical gaps that prevent it from being production-ready: the SQLite `SchemaVersion` is stuck at 29 (desktop edition crashes on startup), the background integration refresher cron job is missing (GitHub/Drive data goes stale), the frontend integration panels are absent (users cannot attach PRs or Drive docs via UI), the metadata backfill is not wired to startup (existing tasks never migrate), and Phase 15 e2e integration tests are not written. These gaps block the feature from being shipped.

## What Changes

- **Fix SQLite `SchemaVersion`** — bump from 29 to 63 to match `RequiredSchemaVersion`, unblocking desktop edition startup
- **Implement background integration refresher** — cron job `engineeringIntegrationRefresher` that refreshes stale GitHub enrichments and Drive doc metadata every 5 minutes for active tasks, with per-provider rate limiting and exponential backoff after 3 consecutive failures
- **Build frontend integration panels** — `RepoLinkPanel`, `DriveDocPanel`, `OAuthSetupSection` components; wire them into `EngineeringWorkflowSection`; add Google Picker JS flow; add GitHub/Drive indicators on `EngineeringSubtaskCard`
- **Wire metadata backfill** — connect `internal/engineering/migration.go` to gateway startup so existing tasks with `metadata.workflowStatus` are backfilled to `engineering_subtask` rows on first boot
- **Write Phase 15 integration tests** — e2e tests for attach PR → enrichment renders, Drive picker → doc syncs, error paths (revoked tokens, deleted PRs, rate limits), and CSP verification

## Capabilities

### New Capabilities

- `engineering-integration-refresher`: Background cron job that keeps GitHub enrichment and Drive doc metadata fresh for active engineering tasks
- `engineering-frontend-integration-panels`: UI panels for attaching/viewing GitHub PRs and Google Drive docs within the engineering workflow task detail
- `engineering-oauth-settings`: Settings page section for configuring GitHub PAT and Google OAuth per tenant/user

### Modified Capabilities

- `engineering-workflow-core`: SQLite SchemaVersion bump + metadata backfill wiring (startup behavior change)

## Impact

- `internal/store/sqlitestore/schema.go` — `SchemaVersion` bump to 63
- `internal/engineering/migration.go` — wired into `cmd/gateway_setup.go` startup
- `internal/integrations/` — new background refresher cron job
- `ui/web/src/pages/engineering/integrations/` — new folder with 4 components
- `ui/web/src/pages/engineering/engineering-subtask-card.tsx` — add integration indicators
- `ui/web/src/pages/teams/task-sections/engineering-workflow-section.tsx` — wire new panels
- `ui/web/src/pages/config/` or `ui/web/src/pages/settings/` — add `OAuthSetupSection`
- `tests/integration/` or `internal/http/` — new e2e integration tests
