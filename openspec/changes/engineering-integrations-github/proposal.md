## Why

Once `engineering-workflow-backend` ships, engineers can attach repo links and PR URLs to subtasks via `engineering_repo_link`. Today those links are just strings — no PR state, no CI signal, no diff stats, no review state. To make engineering review human- and agent-actionable, we need to enrich repo links with live GitHub data.

This change ships a read-only GitHub integration that backs each `link_type=pr` row with an `engineering_github_enrichment` row containing PR state, review state, CI state, diff stats, and rate-limit-aware refresh.

## What Changes

- Add migration `000063_engineering_integrations.up.sql` introducing `engineering_github_enrichment` (1:1 with `engineering_repo_link` rows where `link_type=pr`). Bump `RequiredSchemaVersion` to 63. Mirror to SQLite schema + migrations map.
- Create `internal/integrations/github/` package: `client.go` (REST + GraphQL HTTP wrapper, retry-aware, rate-limit-aware), `parser.go` (PR URL → owner/repo/PR#), `enrichment.go` (`EnrichRepoLink(ctx, repoLinkID)`), `types.go`, `errors.go`.
- Three trigger paths per spec §19.3:
  - **On-attach**: synchronous enrichment fires before API response when a PR link is created.
  - **On-demand**: `POST /v1/tasks/:taskId/engineering/repo-links/:id/refresh` re-fetches.
  - **Background**: cron lane job `engineeringIntegrationRefresher` every 5 min, capped at 100 refreshes/tick, only for tasks with parent status `in_progress` or `in_review`.
- Auth storage: GitHub PAT stored per-tenant via existing `internal/oauth/` + `oauth_credentials` table, AES-256-GCM encrypted. Tenant admin only via `requireMasterScope`/`requireTenantAdmin`.
- Rate-limit handling: pause background refresher per token when `X-RateLimit-Remaining < 200`; on 403 secondary rate limit retry with exponential backoff up to 3x; on 404 mark `enrich_error="pr_deleted"` and stop retrying.
- Backoff: store `consecutiveFailures` counter in `raw` JSONB; after 3 failures background refresh frequency drops to hourly until next manual refresh.
- Frontend: extend the `RepoLinkPanel` from `engineering-workflow-frontend` with `RepoLinkCard` rendering PR state, review state, CI state, diff stats, refresh button, error indicator with tooltip.
- Add `IntegrationStatusBadge` for stale/error/syncing states.
- Add `OAuthSetupSection` to Settings for GitHub PAT configuration (admin only).
- SSRF protection: PR URL validation `^https://github\.com/[\w.-]+/[\w.-]+(/pull/\d+)?$`. Reject anything else with HTTP 400.
- Add `i18n` keys for all error/UI strings.
- **BREAKING**: none. Repo links without PR enrichment continue to render as before.

## Capabilities

### New Capabilities

- `engineering-integrations-github`: PR enrichment for `link_type=pr` repo links via REST + GraphQL. PAT-based auth (per tenant), rate-limit aware, three trigger paths. UI surfaces PR state + CI + reviews on every engineering subtask view.

### Modified Capabilities

- `engineering-workflow-frontend` — `RepoLinkPanel` and `RepoLinkCard` gain enrichment overlay. Backwards-compatible: cards render with basic data when enrichment is absent.

## Impact

- New: migration 000063, `internal/integrations/github/`, `internal/http/engineering_integrations_github.go`, frontend `repo-link-card.tsx` enhancements + `oauth-setup-section.tsx`.
- Modified: SQLite schema + version. Cron lane gains a new job. CSP headers unchanged (no iframes).
- External calls: GitHub REST + GraphQL. No outbound network unless explicitly configured.
- Auth surface: one new admin route family for PAT config; revoke supported.

## Dependencies

- Blocked by: `engineering-workflow-backend` (needs `engineering_repo_link`).
- Independent of: Drive integration, agent integration, data migration.
- Recommended after: `engineering-workflow-frontend` (the basic UI exists then for the enrichment to overlay).

## Out of Scope

- Write-side GitHub operations (creating PRs, posting reviews, merging). This is read-only.
- GitHub App authentication. PAT only in this phase.
- GitHub Enterprise Server URLs. github.com only in this phase.
- Cross-tenant token sharing. Each tenant brings its own PAT.
