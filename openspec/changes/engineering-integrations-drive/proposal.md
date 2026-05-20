## Why

Engineering documents (architecture plans, coding plans, QA reports) often live in Google Drive — not in goclaw. Today there's no path to attach a Drive doc to an engineering subtask, surface it in the UI, or feed its content into the knowledge vault search. Engineers and AI agents need both the live editing experience (iframe viewer) AND the searchable text (synced markdown) without duplicating storage.

This change ships a Google Drive integration: OAuth picker flow, embedded iframe viewer with metadata sidebar, content sync into `engineering_task_document.content_markdown` for vault search, and revoke flow.

## What Changes

- Extend migration `000063_engineering_integrations.up.sql` (introduced in `engineering-integrations-github`) with the `engineering_drive_doc` table per spec §18.1: 1:1 with `engineering_task_document` rows where `doc_type='drive'`. If the GitHub change has already shipped, add a follow-up migration `000064_engineering_drive_doc.up.sql` with `engineering_drive_doc` only.
- `engineering_task_document.doc_type` gains a new permitted value: `drive`.
- Create `internal/integrations/drive/` package: `client.go` (Drive v3 wrapper), `picker_token.go` (mints short-lived JWT for Google Picker JS), `sync.go` (`SyncDocument(ctx, documentID)`), `parser.go` (Drive URL → file ID), `types.go`, `errors.go`.
- Auth: per-user OAuth via existing `internal/oauth/` and `oauth_credentials`. Refresh token persisted, access token minted on demand and never persisted. Scopes: `drive.readonly` + `drive.file`.
- Sync flow per spec §22.2: on attach (synchronous), refresh button (synchronous), and a future opt-in background path (out of scope here — content rarely changes).
- Frontend: `DriveDocCard` (thumbnail, title, sync state), `DriveDocPanel` (list + Pick from Drive button), `DriveDocViewer` (full-screen modal with sandboxed iframe + metadata sidebar), `OAuthSetupSection` (extends GitHub variant with Google connect/disconnect).
- Iframe security per spec §21.4: `sandbox="allow-scripts allow-same-origin allow-popups allow-forms"`, `referrerpolicy="no-referrer-when-downgrade"`, `loading="lazy"`. CSP `frame-src https://docs.google.com https://drive.google.com` only — no wildcards.
- SSRF guard: Drive URL validation `^https://(docs|drive)\.google\.com/`. Reject anything else 400.
- Drive doc content lands in `engineering_task_document.content_markdown` for vault search — single source of searchable text, no duplicate storage.
- Error handling per spec §19.6: 401 `invalid_grant` → mark `sync_error`, prompt reauth on next view (only invalidate refresh token after 3 consecutive failures); 403 `storageQuotaExceeded` → permanent error, refresh disabled; 404 `fileNotFound` → permanent, UI offers remove; 503 → exponential backoff up to 3 retries.
- Add `i18n` keys for all error/UI strings.
- **BREAKING**: none. Tasks without Drive docs are unchanged.

## Capabilities

### New Capabilities

- `engineering-integrations-drive`: Google Drive doc attachment with OAuth picker, sandboxed iframe viewer, content sync into vault, per-user auth, revocation flow.

### Modified Capabilities

- `engineering-workflow-frontend` — gains `DriveDocPanel` and `DriveDocViewer`. The Engineering tab's documents panel now distinguishes in-app docs (`doc_type` not `drive`) from Drive docs (`doc_type=drive`), routing each to the correct viewer.

## Impact

- New: migration 000064 (or extension of 000063), `internal/integrations/drive/`, `internal/http/engineering_integrations_drive.go`, frontend Drive UI components, CSP header update.
- Modified: SQLite schema + version. `engineering_task_document.doc_type` accepts `drive` (no schema change — already TEXT).
- External calls: Google Drive REST + Picker JS (loaded from `apis.google.com`). No outbound network unless a user authorises Google.
- Auth surface: per-user Google OAuth flow; no admin involvement.
- Vault: Drive content searchable via existing `vault_documents` infrastructure once it lands in `content_markdown`.

## Dependencies

- Blocked by: `engineering-workflow-backend` (needs `engineering_task_document`).
- Independent of: GitHub integration, agent integration, data migration.
- Recommended after: `engineering-workflow-frontend` (needs the Engineering tab documents panel).

## Out of Scope

- Two-way sync (editing markdown in goclaw → updating Drive). This is read-only sync from Drive into goclaw.
- Background refresher for Drive docs. Drive content rarely changes; users refresh manually. A background sync can be added later if needed.
- Non-Google document providers (Notion, Office 365, etc.).
- Service account auth. User OAuth only — every Drive doc is bound to the user who attached it.
- Bulk Drive import (folder of docs at once). One file per attach action.
