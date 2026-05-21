## Context

The engineering workflow extension (Phases 1–12) is implemented across `internal/engineering/`, `internal/integrations/`, `internal/http/engineering.go`, `internal/tools/engineering_workflow_tool.go`, and `ui/web/src/pages/engineering/`. Five gaps remain before the feature is shippable:

1. **SQLite SchemaVersion = 29** while `RequiredSchemaVersion = 63` — desktop edition crashes on startup because the SQLite migration runner sees a version mismatch and refuses to start.
2. **No background integration refresher** — `internal/integrations/github/enrichment.go` and `internal/integrations/drive/sync.go` exist but are only called on-attach and on-demand. No cron job keeps data fresh.
3. **Frontend integration panels missing** — `RepoLinkPanel`, `DriveDocPanel`, `OAuthSetupSection` are not implemented. `EngineeringWorkflowSection` has no way to attach PRs or Drive docs. `EngineeringSubtaskCard` lacks GitHub/Drive/CI indicators.
4. **Metadata backfill not wired** — `internal/engineering/migration.go` implements the backfill logic but is never called. Existing tasks with `metadata.workflowStatus` never get `engineering_subtask` rows.
5. **Phase 15 e2e tests missing** — No integration tests cover the attach-PR, Drive-picker, error-path, or CSP scenarios.

## Goals / Non-Goals

**Goals:**
- Desktop edition starts without crashing (SQLite version fix)
- GitHub enrichment and Drive doc metadata stay fresh automatically (background refresher)
- Users can attach GitHub PRs and Google Drive docs via UI (frontend panels)
- Existing tasks with `metadata.workflowStatus` are backfilled on first boot (migration wiring)
- Key integration flows have e2e test coverage (Phase 15 tests)

**Non-Goals:**
- Re-implementing any already-working Phase 1–12 logic
- Adding new engineering workflow features beyond gap closure
- Changing the HTTP API surface or data model

## Decisions

### D1: SQLite SchemaVersion bump strategy
Bump `SchemaVersion` constant in `internal/store/sqlitestore/schema.go` from 29 to 63. The incremental patch entries for migrations 30–63 must already exist in the `migrations` map (added during Phases 1–12). If any are missing, add them as no-ops pointing to the engineering tables DDL already in `schema.sql`. This is the only safe path — the SQLite migration runner applies patches sequentially and will not skip gaps.

**Alternative considered:** Reset SchemaVersion to a lower number and re-derive. Rejected — would re-apply already-applied patches on existing desktop DBs, corrupting data.

### D2: Background refresher as a cron lane job
Implement `engineeringIntegrationRefresher` as a function registered in the existing cron scheduler (same pattern as `snapshotWorker` in `cmd/gateway_setup.go`). Run every 5 minutes. Cap at 100 enrichments per tick. Use `raw` JSONB `consecutiveFailures` counter for backoff — after 3 failures, skip until `enriched_at < now() - 1h`.

**Alternative considered:** Separate goroutine with a ticker. Rejected — the cron lane already provides concurrency control, observability, and graceful shutdown.

### D3: Frontend integration panels as a subfolder
Create `ui/web/src/pages/engineering/integrations/` with `repo-link-panel.tsx`, `drive-doc-panel.tsx`, `oauth-setup-section.tsx`. Wire panels into `EngineeringWorkflowSection` via two collapsible sections. Keep Google Picker JS loaded lazily (dynamic script tag on first click) to avoid adding it to the main bundle.

**Alternative considered:** Inline panels directly in `EngineeringWorkflowSection`. Rejected — file would become too large and panels are independently testable.

### D4: Metadata backfill at gateway startup
Call `engineering.RunBackfill(ctx, store)` from `cmd/gateway_setup.go` after the engineering store is wired, in a background goroutine (non-blocking). Log counts. The backfill is idempotent — safe to run on every startup, skips already-migrated tasks.

**Alternative considered:** CLI subcommand `goclaw engineering migrate`. Rejected — requires manual operator action; startup backfill is zero-friction and idempotent.

### D5: Phase 15 tests in `internal/http/`
Add tests to `internal/http/engineering_integration_test.go` (already exists). Cover: attach PR → enrichment row created, Drive doc attach → sync called, refresh endpoint → enrichment updated, revoked token → 401 mapped correctly, SSRF guard → 400 on bad URL.

## Risks / Trade-offs

- **SQLite patch gaps** → If any migration patch between 29 and 63 is missing from the `migrations` map, the runner will error. Mitigation: verify all patch keys exist before bumping the constant.
- **Background refresher rate limits** → GitHub PAT may hit secondary rate limits if many tasks have PRs. Mitigation: cap 100/tick, respect `X-RateLimit-Remaining < 200` pause already in `github/client.go`.
- **Google Picker JS CSP** → Loading `https://apis.google.com/js/api.js` requires `script-src` to include `apis.google.com`. Current CSP only has `frame-src`. Mitigation: add `apis.google.com` to `script-src` in `internal/webui/handler.go`.
- **Backfill on large deployments** → Tenants with thousands of tasks may cause a slow startup backfill. Mitigation: backfill runs in background goroutine, does not block server readiness.

## Migration Plan

1. Bump `SchemaVersion` — desktop users get the fix on next app update; existing DBs apply no-op patches.
2. Backfill wiring — runs automatically on first gateway startup after deploy; idempotent on subsequent restarts.
3. Frontend panels — purely additive; no existing UI changes.
4. Background refresher — registered at startup; first tick runs 5 minutes after boot.

Rollback: revert `SchemaVersion` bump and remove backfill call. No data is deleted by any of these changes.

## Open Questions

- Are all SQLite migration patch keys for versions 30–63 present in `schema.go`? (Must verify before shipping.)
- Does the Google Picker JS require a `script-src` CSP addition, or does it load via iframe only? (Check Picker v3 docs.)
