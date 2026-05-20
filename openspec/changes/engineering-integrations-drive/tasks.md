## 1. Database

- [ ] 1.1 Decide between extending migration 000063 (if GitHub change not yet shipped) or adding a new migration 000064 (if GitHub already shipped). Default plan: 000064.
- [ ] 1.2 Create `migrations/000064_engineering_drive_doc.up.sql` with `engineering_drive_doc` per spec §18.1 (1:1 with `engineering_task_document` via UNIQUE FK on `document_id`).
- [ ] 1.3 Create matching `.down.sql`.
- [ ] 1.4 Bump `RequiredSchemaVersion` to 64 in `internal/upgrade/version.go` (or 63 if combined with GitHub).
- [ ] 1.5 Mirror in `internal/store/sqlitestore/schema.sql` + migrations map; bump `SchemaVersion`.

## 2. Auth + token storage

- [ ] 2.1 Reuse `oauth_credentials` table with per-user scoping. No schema change.
- [ ] 2.2 Add `internal/integrations/drive/auth.go` with `GetTokenSource(ctx, userID)` returning a refreshing token source. Refresh tokens persisted; access tokens minted on demand and not persisted.
- [ ] 2.3 OAuth start: `GET /v1/integrations/oauth/google/start` → redirect URL with state CSRF token.
- [ ] 2.4 OAuth callback: `GET /v1/integrations/oauth/google/callback` → exchange code, persist refresh token encrypted via `internal/crypto/`.
- [ ] 2.5 Revoke: `DELETE /v1/integrations/oauth/google/token` → calls Google revoke endpoint, removes row.
- [ ] 2.6 Status: read by frontend via existing `/v1/integrations/oauth/google/status` (added in this change).
- [ ] 2.7 Mark refresh token invalid only after 3 consecutive `invalid_grant` errors (per spec §19.6 first-failure rule).

## 3. Drive client

- [ ] 3.1 `internal/integrations/drive/client.go` wrapping `google.golang.org/api/drive/v3`.
- [ ] 3.2 Methods: `GetMetadata(fileID, fields)`, `ExportAsMarkdown(fileID)` (uses `Files.Export` for `text/markdown`).
- [ ] 3.3 Errors typed in `errors.go`: `ErrAuth`, `ErrQuota`, `ErrNotFound`, `ErrTransient`.
- [ ] 3.4 Map HTTP codes per spec §19.6.
- [ ] 3.5 Unit tests with mock client: each error path.

## 4. Picker token

- [ ] 4.1 `internal/integrations/drive/picker_token.go` with `MintPickerToken(ctx, userID) (token, expiresAt, err error)`.
- [ ] 4.2 Token lifetime: 1 hour. JWT signed with project's existing JWT key.
- [ ] 4.3 HTTP route: `GET /v1/integrations/drive/picker-token` returns `{ token, expiresAt, developerKey }`.
- [ ] 4.4 Auth: any authenticated user with valid Google OAuth.
- [ ] 4.5 If user has no Google OAuth → return 401 with redirect URL hint to `/v1/integrations/oauth/google/start`.

## 5. URL parser

- [ ] 5.1 `internal/integrations/drive/parser.go` with `ParseDriveURL(url string) (fileID string, err error)`.
- [ ] 5.2 Strict validation: `^https://(docs|drive)\.google\.com/`.
- [ ] 5.3 Extract file ID from common patterns: `/document/d/{id}/`, `/spreadsheets/d/{id}/`, `/presentation/d/{id}/`, `/file/d/{id}/`.
- [ ] 5.4 Unit tests.

## 6. Sync service

- [ ] 6.1 `internal/integrations/drive/sync.go` with `SyncDocument(ctx, documentID)` that fetches metadata + exports markdown + upserts `engineering_drive_doc` row + updates `engineering_task_document.content_markdown` and `version` and `updated_at`.
- [ ] 6.2 Wire into `DocumentService.Upsert` for `doc_type=drive`: synchronous on-attach.
- [ ] 6.3 Add `DocumentService.RefreshDrive(ctx, documentID)` for on-demand path.
- [ ] 6.4 On error: store `sync_error` on `engineering_drive_doc`. Do not change `content_markdown` if sync fails (preserve last good content).
- [ ] 6.5 Increment failure counter in `raw` JSONB; reset on success.

## 7. HTTP routes

- [ ] 7.1 `POST /v1/tasks/:taskId/engineering/documents/:id/refresh` — invokes `RefreshDrive()`.
- [ ] 7.2 `GET /v1/integrations/drive/picker-token` — mint Picker token.
- [ ] 7.3 `GET /v1/integrations/oauth/google/start` — OAuth redirect.
- [ ] 7.4 `GET /v1/integrations/oauth/google/callback` — OAuth callback.
- [ ] 7.5 `DELETE /v1/integrations/oauth/google/token` — revoke.
- [ ] 7.6 SSRF guard on document creation when `doc_type=drive`: validate URL against pattern; reject 400 if not a Google domain.

## 8. Aggregate payload extension

- [ ] 8.1 In `GET /v1/tasks/:taskId/engineering`, join `engineering_drive_doc` for documents where `doc_type='drive'`. Include `drive` field per spec §20.2.
- [ ] 8.2 Omit `drive` field for non-Drive documents.

## 9. Frontend

- [ ] 9.1 Update `ui/web/src/types/engineering.ts` (or `integrations.ts`) with `DriveDocBinding` type.
- [ ] 9.2 `DriveDocCard` component: thumbnail (or doc icon if missing), title, owner email, modified timestamp, sync state badge, refresh button. Click opens viewer.
- [ ] 9.3 `DriveDocPanel` component: list of cards + "Pick from Drive" button.
- [ ] 9.4 Picker flow: fetch picker token → if 401 redirect to `/start` and resume on callback → load `https://apis.google.com/js/api.js` (cache-safe, one-time) → open Picker → on selection POST `documents` with `doc_type=drive`.
- [ ] 9.5 `DriveDocViewer` modal: full-screen on mobile, large centered on desktop; iframe with `sandbox` + `referrerpolicy` + `loading="lazy"`; right-side metadata panel (title, owner, modified, sync state, file ID, View on Drive link).
- [ ] 9.6 `OAuthSetupSection` (Settings page): adds Google connect/disconnect alongside GitHub PAT setup.
- [ ] 9.7 Mobile: full-screen modal with `max-sm:inset-0`; metadata panel collapses below iframe at narrow widths.

## 10. CSP

- [ ] 10.1 Update server CSP header to add `frame-src https://docs.google.com https://drive.google.com`. No wildcards. Verify other directives unchanged.
- [ ] 10.2 Verify CSP via curl on a representative HTTP endpoint.

## 11. i18n

- [ ] 11.1 Backend keys: `MsgDriveAuthMissing`, `MsgDriveQuotaExceeded`, `MsgDriveFileNotFound`, `MsgDriveInvalidURL`. Translate to en/vi/zh.
- [ ] 11.2 Frontend strings: Pick from Drive, refresh, error tooltips, OAuth setup labels. en/vi/zh.

## 12. Build verification

- [ ] 12.1 `go build ./...`, `go build -tags sqliteonly ./...`, `go vet ./...`, `go fix ./...` clean.
- [ ] 12.2 `make test` passes.
- [ ] 12.3 Integration test (tag `integration`) with mocked Google API: attach Drive doc → metadata + content stored → refresh updates → revoke disables sync.
- [ ] 12.4 `pnpm build` + `pnpm lint` clean in `ui/web/`.
- [ ] 12.5 Manual: CSP header verified; iframe loads; sandbox flags applied; Drive content searchable via vault.
