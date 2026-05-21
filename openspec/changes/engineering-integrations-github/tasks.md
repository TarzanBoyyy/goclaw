## 1. Database

- [x] 1.1 Create `migrations/000063_engineering_integrations.up.sql` with `engineering_github_enrichment` table per spec §18.1 (1:1 with `engineering_repo_link` via UNIQUE FK).
- [x] 1.2 Create matching `.down.sql`.
- [x] 1.3 Bump `RequiredSchemaVersion` to 63 in `internal/upgrade/version.go`.
- [x] 1.4 Mirror in `internal/store/sqlitestore/schema.sql` + migrations map; bump `SchemaVersion`.
- [x] 1.5 Verify both fresh DBs start with the table present.

## 2. Auth storage

- [x] 2.1 Verify `oauth_credentials` table supports per-tenant scoping. Reuse without schema changes.
- [x] 2.2 Add helper `internal/integrations/github/auth.go` with `GetPAT(ctx, tenantID)` returning decrypted token, panicking on nil DB (caller's responsibility).
- [x] 2.3 Token write paths (`POST /v1/integrations/oauth/github/token`) gated by `requireTenantAdmin` for tenant tokens.
- [x] 2.4 Token revoke (`DELETE /v1/integrations/oauth/github/token`).
- [x] 2.5 Token status (`GET /v1/integrations/oauth/github/status`) returns `{configured, scope, tokenLastUsed}` — never the token value.

## 3. GitHub client

- [x] 3.1 Create `internal/integrations/github/client.go` wrapping `net/http` with: per-call retry (max 3 on 5xx + 403 secondary), `X-RateLimit-Remaining` parsing, exponential backoff with jitter.
- [x] 3.2 Methods: `GetPR(owner, repo, number)`, `GetPRReviews(...)`, `GetPRChecks(...)`. Use REST first; fall back to GraphQL only when needed for review state aggregation.
- [x] 3.3 Errors typed in `errors.go`: `ErrPRNotFound`, `ErrRateLimited`, `ErrAuth`, `ErrTransient`.
- [x] 3.4 Unit tests with httptest server: happy path, 403 secondary backoff, 404 mapping, 5xx transient retry.

## 4. URL parser

- [x] 4.1 `internal/integrations/github/parser.go` with `ParsePRURL(url string) (owner, repo string, number int, err error)`.
- [x] 4.2 Strict validation: `^https://github\.com/[\w.-]+/[\w.-]+/pull/\d+$`.
- [x] 4.3 Unit tests: valid URLs, invalid hosts, missing pull number, query strings stripped.

## 5. Enrichment service

- [x] 5.1 `internal/integrations/github/enrichment.go` with `EnrichRepoLink(ctx, repoLinkID)` doing: parse URL, fetch PR + reviews + checks, upsert `engineering_github_enrichment` row.
- [x] 5.2 On error: store error message in `enrich_error`, set `raw.consecutiveFailures += 1`, `raw.lastErrorAt = now`.
- [x] 5.3 On success: clear `enrich_error`, reset `raw.consecutiveFailures = 0`, set `enriched_at = now`.
- [x] 5.4 Wire enrichment call into `RepoLinkService.Add` (synchronous on-attach for `link_type=pr`).
- [x] 5.5 Add `RepoLinkService.Refresh(ctx, repoLinkID)` for on-demand path.

## 6. HTTP routes

- [x] 6.1 `POST /v1/tasks/:taskId/engineering/repo-links/:id/refresh` — invokes `Refresh()`.
- [x] 6.2 `GET /v1/integrations/oauth/github/status` — returns config status (no token).
- [x] 6.3 `POST /v1/integrations/oauth/github/token` — admin only, stores encrypted token.
- [x] 6.4 `DELETE /v1/integrations/oauth/github/token` — revoke.
- [x] 6.5 SSRF guard on link-creation: validate URL pattern; reject 400 if non-github.com.

## 7. Background refresher cron

- [x] 7.1 Add cron job `engineeringIntegrationRefresher` to scheduler, running every 5 min on the cron lane.
- [x] 7.2 Query: select up to 100 enrichments where `enriched_at < now() - 5m` AND parent task status IN ('in_progress', 'in_review') AND (`raw.consecutiveFailures < 3` OR `enriched_at < now() - 1h`).
- [x] 7.3 Worker pool size 10, per-tenant rate-limit gate.
- [x] 7.4 On success broadcast `team.task.updated` for parent task; UI reconciles via existing channel.
- [x] 7.5 Tests: cron picks up stale rows; skips completed tasks; respects backoff.

## 8. Aggregate payload extension

- [x] 8.1 In `GET /v1/tasks/:taskId/engineering`, join `engineering_github_enrichment` for `link_type=pr` rows. Include `enrichment` field per spec §20.2.
- [x] 8.2 Omit `enrichment` for non-PR repo links.

## 9. Frontend

- [x] 9.1 Update `ui/web/src/types/engineering.ts` (or create `integrations.ts`) with `GithubEnrichment` type.
- [x] 9.2 Update `RepoLinkCard` component to render: PR state badge, CI dot (success/failure/pending colours), review state badge, diff stats (additions/deletions/changedFiles), refresh button.
- [x] 9.3 Add `IntegrationStatusBadge` shared component (stale, error, syncing variants).
- [x] 9.4 Add `OAuthSetupSection` component for Settings page (PAT input, status, save, revoke). Admin only.
- [x] 9.5 Wire on-error tooltip with the message from `enrich_error`.
- [x] 9.6 Subtask card on the kanban gains a tiny CI dot when any linked PR has a CI state.

## 10. i18n

- [x] 10.1 Backend i18n keys: `MsgGithubAuthMissing`, `MsgGithubRateLimited`, `MsgGithubPRNotFound`, `MsgGithubInvalidURL`. Translate to en/vi/zh.
- [x] 10.2 Frontend strings: refresh, error tooltips, OAuth setup labels. en/vi/zh.

## 11. Build verification

- [x] 11.1 `go build ./...`, `go build -tags sqliteonly ./...`, `go vet ./...`, `go fix ./...` clean.
- [x] 11.2 `make test` passes.
- [x] 11.3 Integration test (tag `integration`): seed PR link → enrichment row populated → refresh updates state.
- [x] 11.4 Integration test: revoked token → `enrich_error` set → UI badge correct.
- [x] 11.5 `pnpm build` + `pnpm lint` clean in `ui/web/`.
