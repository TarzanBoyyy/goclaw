## 1. SQLite SchemaVersion Fix

- [x] 1.1 Verify all migration patch keys for versions 30–63 exist in `internal/store/sqlitestore/schema.go` migrations map
- [x] 1.2 Add any missing no-op or DDL patch entries for versions 30–63 in the migrations map
- [x] 1.3 Bump `SchemaVersion` constant in `internal/store/sqlitestore/schema.go` from 29 to 63
- [x] 1.4 Verify `go build -tags sqliteonly ./...` passes after the bump
- [x] 1.5 Verify desktop edition starts without crashing with an existing DB at version 29

## 2. Metadata Backfill Wiring

- [x] 2.1 Read `internal/engineering/migration.go` to confirm `RunBackfill` function signature and idempotency guard
- [x] 2.2 Wire `engineering.RunBackfill(ctx, engineeringStore)` call in `cmd/gateway_setup.go` after engineering store initialization, in a background goroutine
- [x] 2.3 Add structured log lines: `slog.Info("engineering backfill started")` and `slog.Info("engineering backfill complete", "migrated", count)`
- [x] 2.4 Verify `go build ./...` passes after wiring
- [x] 2.5 Write a unit test confirming backfill is skipped for tasks already marked `engineeringWorkflowMigrated=true`

## 3. Background Integration Refresher

- [x] 3.1 Create `internal/integrations/refresher.go` with `EngineeringIntegrationRefresher` struct holding GitHub enrichment service and Drive sync service
- [x] 3.2 Implement `Refresh(ctx)` method: query up to 100 stale GitHub enrichments (`enriched_at < now()-5m`, parent task in_progress/in_review), skip rows with `consecutiveFailures >= 3` unless `enriched_at < now()-1h`
- [x] 3.3 Implement Drive doc refresh in same `Refresh(ctx)` method: query stale `engineering_drive_doc` rows with same staleness criteria
- [x] 3.4 Implement `consecutiveFailures` increment on error and reset on success in `raw` JSONB field
- [x] 3.5 Implement `X-RateLimit-Remaining < 200` pause for GitHub token in the refresher (reuse existing `github/client.go` rate limit logic)
- [x] 3.6 Broadcast `engineering.repo_link.updated` WS event after successful GitHub refresh (reuse existing event bus pattern)
- [x] 3.7 Broadcast `engineering.drive_doc.updated` WS event after successful Drive refresh
- [x] 3.8 Register `engineeringIntegrationRefresher` in `cmd/gateway_setup.go` on the cron scheduler lane with 5-minute interval
- [x] 3.9 Verify `go build ./...` passes
- [x] 3.10 Write unit tests for backoff logic (3 failures → skip, success → reset counter)

## 4. Frontend Integration Panels

- [x] 4.1 Create `ui/web/src/pages/engineering/integrations/` directory
- [x] 4.2 Create `repo-link-panel.tsx` — list of `RepoLinkCard` components + "Add link" dialog with GitHub URL validation (regex `^https://github\.com/`)
- [x] 4.3 Create `drive-doc-panel.tsx` — list of `DriveDocCard` components + "Pick from Drive" button that calls `GET /v1/integrations/drive/picker-token` and loads Google Picker JS lazily
- [x] 4.4 Handle no-Google-OAuth case in `drive-doc-panel.tsx`: redirect to `/v1/integrations/oauth/google/start` when picker-token returns 401
- [x] 4.5 Create `oauth-setup-section.tsx` — GitHub PAT input (admin-only) + Google connect/disconnect button with connection status display
- [x] 4.6 Wire `RepoLinkPanel` into `EngineeringWorkflowSection` as a collapsible "Repositories" section
- [x] 4.7 Wire `DriveDocPanel` into `EngineeringWorkflowSection` as part of the collapsible "Documents" section alongside existing in-app doc view buttons
- [x] 4.8 Add `OAuthSetupSection` to the config/settings page (find existing settings page location)
- [x] 4.9 Update `EngineeringSubtaskCard` to show GitHub icon when parent task has a PR link, Drive icon when Drive doc exists, CI status dot from `ciState` field
- [x] 4.10 Add `script-src https://apis.google.com` to CSP header in `internal/webui/handler.go` for Google Picker JS
- [x] 4.11 Add i18n keys for all new UI strings to `ui/web/src/i18n/locales/{en,vi,zh}/engineering.json`
- [x] 4.12 Run `pnpm lint && pnpm build` in `ui/web/` and fix any errors

## 5. Phase 15 Integration Tests

- [x] 5.1 Add test to `internal/http/engineering_integration_test.go`: attach GitHub PR URL → `engineering_github_enrichment` row created with correct fields
- [x] 5.2 Add test: attach Drive doc → `engineering_drive_doc` row created and `content_markdown` populated
- [x] 5.3 Add test: `POST .../repo-links/:id/refresh` → enrichment `enriched_at` updated
- [x] 5.4 Add test: revoked GitHub token (mock 401) → `enrich_error` set, HTTP 200 returned (error stored, not surfaced as 5xx)
- [x] 5.5 Add test: SSRF guard — non-GitHub URL returns HTTP 400
- [x] 5.6 Add test: SSRF guard — non-Google Drive URL for doc returns HTTP 400
- [ ] 5.7 Verify `go test -race ./internal/http/... -tags integration` passes (requires pgvector pg18 on port 5433)

## 6. Final Verification

- [x] 6.1 Run `go build ./...` — PG build passes
- [x] 6.2 Run `go build -tags sqliteonly ./...` — SQLite/desktop build passes
- [x] 6.3 Run `go vet ./...` — no issues
- [x] 6.4 Run `pnpm lint && pnpm build` in `ui/web/` — passes clean
- [x] 6.5 Confirm `SchemaVersion = 63` and `RequiredSchemaVersion = 63` match
