## 1. Database

- [x] 1.1 Decide between extending migration 000063 (if GitHub change not yet shipped) or adding a new migration 000064 (if GitHub already shipped). Default plan: 000064.
- [x] 1.2 Create `migrations/000064_engineering_drive_doc.up.sql` with `engineering_drive_doc` per spec §18.1 (1:1 with `engineering_task_document` via UNIQUE FK on `document_id`).
- [x] 1.3 Create matching `.down.sql`.
- [x] 1.4 Bump `RequiredSchemaVersion` to 64 in `internal/upgrade/version.go` (or 63 if combined with GitHub).
- [x] 1.5 Mirror in `internal/store/sqlitestore/schema.sql` + migrations map; bump `SchemaVersion`.

## 2. Auth + token storage

- [x] 2.1 Reuse `oauth_credentials` table with per-user scoping. No schema change.
- [x] 2.2 Add `internal/integrations/drive/auth.go` with `GetTokenSource(ctx, userID)` returning a refreshing token source. Refresh tokens persisted; access tokens minted on demand and not persisted.
- [x] 2.3 OAuth start: `GET /v1/integrations/oauth/google/start` → redirect URL with state CSRF token.
- [x] 2.4 OAuth callback: `GET /v1/integrations/oauth/google/callback` → exchange code, persist refresh token encrypted via `internal/crypto/`.
- [x] 2.5 Revoke: `DELETE /v1/integrations/oauth/google/token` → calls Google revoke endpoint, removes row.
- [x] 2.6 Status: read by frontend via existing `/v1/integrations/oauth/google/status` (added in this change).
- [x] 2.7 Mark refresh token invalid only after 3 consecutive `invalid_grant` errors (per spec §19.6 first-failure rule).

## 3. Drive client

- [x] 3.1 `internal/integrations/drive/client.go` wrapping `google.golang.org/api/drive/v3`.
- [x] 3.2 Methods: `GetMetadata(fileID, fields)`, `ExportAsMarkdown(fileID)` (uses `Files.Export` for `text/markdown`).
- [x] 3.3 Errors typed in `errors.go`: `ErrAuth`, `ErrQuota`, `ErrNotFound`, `ErrTransient`.
- [x] 3.4 Map HTTP codes per spec §19.6.
- [x] 3.5 Unit tests with mock client: each error path.

## 4. Picker token

- [x] 4.1 `internal/integrations/drive/picker_token.go` with `MintPickerToken(ctx, userID) (token, expiresAt, err error)`.
- [x] 4.2 Token lifetime: 1 hour. JWT signed with project's existing JWT key.
- [x] 4.3 HTTP route: `GET /v1/integrations/drive/picker-token` returns `{ token, expiresAt, developerKey }`.
- [x] 4.4 Auth: any authenticated user with valid Google OAuth.
- [x] 4.5 If user has no Google OAuth → return 401 with redirect URL hint to `/v1/integrations/oauth/google/start`.

## 5. URL parser

- [x] 5.1 `internal/integrations/drive/parser.go` with `ParseDriveURL(url string) (fileID string, err error)`.
- [x] 5.2 Strict validation: `^https://(docs|drive)\.google\.com/`.
- [x] 5.3 Extract file ID from common patterns: `/document/d/{id}/`, `/spreadsheets/d/{id}/`, `/presentation/d/{id}/`, `/file/d/{id}/`.
- [x] 5.4 Unit tests.

## 6. Sync service

- [x] 6.1 `internal/integrations/drive/sync.go` with `SyncDocument(ctx, documentID)` that fetches metadata + exports markdown + upserts `engineering_drive_doc` row + updates `engineering_task_document.content_markdown` and `version` and `updated_at`.
- [x] 6.2 Wire into `DocumentService.Upsert` for `doc_type=drive`: synchronous on-attach.
- [x] 6.3 Add `DocumentService.RefreshDrive(ctx, documentID)` for on-demand path.
- [x] 6.4 On error: store `sync_error` on `engineering_drive_doc`. Do not change `content_markdown` if sync fails (preserve last good content).
- [x] 6.5 Increment failure counter in `raw` JSONB; reset on success.

## 7. HTTP routes

- [x] 7.1 `POST /v1/tasks/:taskId/engineering/documents/:id/refresh` — invokes `RefreshDrive()`.
- [x] 7.2 `GET /v1/integrations/drive/picker-token` — mint Picker token.
- [x] 7.3 `GET /v1/integrations/oauth/google/start` — OAuth redirect.
- [x] 7.4 `GET /v1/integrations/oauth/google/callback` — OAuth callback.
- [x] 7.5 `DELETE /v1/integrations/oauth/google/token` — revoke.
- [x] 7.6 SSRF guard on document creation when `doc_type=drive`: validate URL against pattern; reject 400 if not a Google domain.

## 8. Aggregate payload extension

- [x] 8.1 In `GET /v1/tasks/:taskId/engineering`, join `engineering_drive_doc` for documents where `doc_type='drive'`. Include `drive` field per spec §20.2.
- [x] 8.2 Omit `drive` field for non-Drive documents.

## 9. Frontend

- [x] 9.1 Update `ui/web/src/types/engineering.ts` (or `integrations.ts`) with `DriveDocBinding` type.
- [x] 9.2 `DriveDocCard` component: thumbnail (or doc icon if missing), title, owner email, modified timestamp, sync state badge, refresh button. Click opens viewer.
- [x] 9.3 `DriveDocPanel` component: list of cards + "Pick from Drive" button.
- [x] 9.4 Picker flow: fetch picker token → if 401 redirect to `/start` and resume on callback → load `https://apis.google.com/js/api.js` (cache-safe, one-time) → open Picker → on selection POST `documents` with `doc_type=drive`.
- [x] 9.5 `DriveDocViewer` modal: full-screen on mobile, large centered on desktop; iframe with `sandbox` + `referrerpolicy` + `loading="lazy"`; right-side metadata panel (title, owner, modified, sync state, file ID, View on Drive link).
- [x] 9.6 `OAuthSetupSection` (Settings page): adds Google connect/disconnect alongside GitHub PAT setup.
- [x] 9.7 Mobile: full-screen modal with `max-sm:inset-0`; metadata panel collapses below iframe at narrow widths.

## 10. CSP

- [x] 10.1 Update server CSP header to add `frame-src https://docs.google.com https://drive.google.com`. No wildcards. Verify other directives unchanged.
- [x] 10.2 Verify CSP via curl on a representative HTTP endpoint.

## 11. i18n

- [x] 11.1 Backend keys: `MsgDriveAuthMissing`, `MsgDriveQuotaExceeded`, `MsgDriveFileNotFound`, `MsgDriveInvalidURL`. Translate to en/vi/zh.
- [x] 11.2 Frontend strings: Pick from Drive, refresh, error tooltips, OAuth setup labels. en/vi/zh.

## 12. Build verification

- [x] 12.1 `go build ./...`, `go build -tags sqliteonly ./...`, `go vet ./...`, `go fix ./...` clean.
- [x] 12.2 `make test` passes.
- [x] 12.3 Integration test (tag `integration`) with mocked Google API: attach Drive doc → metadata + content stored → refresh updates → revoke disables sync.
- [x] 12.4 `pnpm build` + `pnpm lint` clean in `ui/web/`.
- [x] 12.5 Manual: CSP header verified; iframe loads; sandbox flags applied; Drive content searchable via vault.
