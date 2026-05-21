# GoClaw Engineering Workflow + Integrations — FE Designer Brief

> Self-contained brief for designing the frontend of the GoClaw Engineering Workflow extension, including Git (GitHub) and Google Drive integrations. No backend reading required to design.

---

## 1. What we're building

A new layer on top of the existing GoClaw task system that turns engineering-enabled tasks into a structured workflow with subtasks, documents, comments, repository links, and progress tracking. Plus deep integrations with GitHub (read-only PR enrichment) and Google Drive (picker + embedded editor + content sync).

**The product gives users:**
- A dedicated `/engineering` kanban board grouped by 9 subtask statuses
- An **Engineering** tab inside any task detail dialog (only visible when the task has engineering subtasks)
- Visual indicators on cards: PR state, CI checks, Drive doc count
- Embedded Google Docs editing inside the task detail dialog
- A markdown modal for in-app docs (architecture plan, coding plan, QA report, etc.)

**Important constraints:**
- Mobile-first: 280px column width, `h-dvh`, 16px input font on mobile
- Reuse existing design tokens from the team board at `ui/web/src/pages/teams/board/`
- Existing components: Radix Dialog, Tailwind, Lucide icons, Framer Motion
- Engineering tab is **hidden** for non-engineering tasks — no UI change for generic tasks
- Backend-authoritative permissions; frontend gating is convenience only

---

## 2. Existing design baseline (don't break)

The current team kanban board sets the visual language we extend:

| Element | Spec |
|---|---|
| Column width | 280px fixed |
| Column padding | 12px horizontal, 8px vertical |
| Card padding | 12px (`p-3`) |
| Card border radius | `rounded-lg` (8px) |
| Card shadow | `shadow-sm` on hover `bg-accent/50` |
| Status dot | 10px circle with status color |
| Priority badge | `text-2xs font-mono`, `text-blue-500` for P-1 etc. |
| Owner display | emoji + name, truncated |
| Card density | line-clamp-2 on subject, very compact |
| Empty column | centered "No tasks" muted text |
| Locked indicator | green left border `border-l-2 border-l-green-500` + pulsing dot + "running" |
| Blocked indicator | amber left border `border-l-2 border-l-amber-500` + Ban icon |

Existing status colors (keep these for parent task status display):
- `pending`: slate-400
- `in_progress`: blue-500
- `completed`: green-500
- `blocked`: amber-500
- `failed`: red-500
- `cancelled`: gray-400

---

## 3. New status colors (engineering subtask statuses)

Subtask board has 9 columns. Pick distinct colors that don't collide with parent task colors:

| Subtask Status | Suggested color | Use case |
|---|---|---|
| `DRAFT` | slate-300 | Greyed out, not yet started |
| `NEED_CLARIFICATION` | yellow-500 | Attention needed, waiting on info |
| `READY` | sky-400 | Ready to pick up |
| `IN_PROGRESS` | blue-600 | Active work |
| `IN_REVIEW` | violet-500 | Code review in flight |
| `QA_TESTING` | indigo-500 | Validation phase |
| `BLOCKED` | red-500 | Hard stop |
| `COMPLETED` | emerald-500 | Done |
| `CANCELLED` | gray-500 | Abandoned |

Designer to confirm or adjust the palette so the 9 columns scan at a glance and the related-but-different ones (`READY` vs `IN_PROGRESS`, `IN_REVIEW` vs `QA_TESTING`) are visually distinct.

---

## 4. Page-level layout

### 4.1 Engineering Kanban Page (`/engineering`)

Full-width page, 9 columns, horizontal scroll.

```
┌─────────────────────────────────────────────────────────────────────────────┐
│ Engineering                                          [Filters] [+ Subtask]  │  ← header (sticky)
├─────────────────────────────────────────────────────────────────────────────┤
│ DRAFT(3) │ NEED_CLAR(1) │ READY(5) │ IN_PROG(8) │ IN_REVIEW(2) │ QA(1) │... │  ← columns scrollable horizontally
│ [card]   │ [card]       │ [card]   │ [card]     │ [card]       │ [card]│   │
│ [card]   │              │ [card]   │ [card]     │ [card]       │       │   │
│ [card]   │              │ [card]   │ [card]     │              │       │   │
│          │              │ [card]   │ [card]     │              │       │   │
│          │              │ [card]   │ [card]     │              │       │   │
│          │              │          │ [card]     │              │       │   │
│          │              │          │ [card]     │              │       │   │
│          │              │          │ [card]     │              │       │   │
└─────────────────────────────────────────────────────────────────────────────┘
```

**Header** (fixed): title, filter chips, search box, "Add subtask" button (opens modal that pre-selects parent task)

**Filter chips:**
- Team selector (multi-select dropdown if user belongs to multiple teams)
- Status (multi-select with color dots)
- Type (architecture / implementation / review / qa / deploy)
- Owner (avatar dropdown)
- "Only blocked" toggle
- "Has PR" toggle
- Search input (placeholder "Search subtasks…")

**Column header:**
- Status name (capitalized, with single space e.g. "In Progress")
- Status color dot to the left
- Count badge to the right

### 4.2 Task Detail Dialog (existing) → New Engineering tab

Existing tabs in `TaskDetailDialog`: Content, Attachments (V2), Comments (V2), Timeline (V2), Workflow Timeline (V2). We add one more: **Engineering** — visible only when the task has engineering subtasks.

```
┌─ Task #TSK-42 ─────────────────────────────────────────────── [×] ─┐
│ [in_review] [pr-12] Add OAuth provider                              │
│ ────────────────────────────────────────────────────────────────── │
│ [Content] [Engineering] [Attachments] [Comments] [Timeline]         │  ← tabs
├──────────────────────────────────────────────────────────────────── │
│                                                                      │
│  Engineering tab content (see Section 5)                            │
│                                                                      │
└──────────────────────────────────────────────────────────────────── ┘
```

---

## 5. Engineering tab content

The Engineering tab is the heart of the product. Show this layout (collapsible panels, mobile-friendly):

```
┌──────────────────────────────────────────────────────────────────────┐
│ ▼ Progress                                                            │
│   [████████████████████░░░░] 78% · Code review and QA                 │
│                                                                       │
│ ▼ Subtasks (5)                                              [+ Add]  │
│   ✓ Architecture (architect / approved)                              │
│   ✓ Implementation (alice / completed)                                │
│   ◐ Review (bob / in_review · approved · CI ✓)                       │
│   ○ QA Testing (qa-bot / qa_testing)                                  │
│   □ Deploy (draft)                                                    │
│                                                                       │
│ ▼ Repositories (1)                                          [+ Link] │
│   [PR card — see Section 6.1]                                        │
│                                                                       │
│ ▼ Documents (3)                                             [+ Add]  │
│   [Drive doc card] [Drive doc card] [Markdown doc card]              │
│                                                                       │
│ ▼ Discussion (4 comments)                                            │
│   [comment list with avatars]                                        │
│   [Add comment input]                                                 │
│                                                                       │
│ ▼ Activity                                                           │
│   [recent agent actions]                                             │
└──────────────────────────────────────────────────────────────────────┘
```

Each section is a `<details>` collapsible block. Default open: Progress, Subtasks, Repositories, Documents. Default closed: Discussion, Activity.

---

## 6. Component specs

### 6.1 RepoLinkCard (PR card)

Single card showing one GitHub PR with live enrichment overlay.

```
┌──────────────────────────────────────────────────────────────┐
│ [GitHub icon] org/repo  ·  [open]              [⟳] [open ↗] │  ← top: provider, repo path, PR state pill, refresh, external link
│ #123 Add OAuth provider                                       │  ← PR title (medium weight)
│ alice  ·  +412 / -87  ·  14 files                             │  ← author, diff stats
│ ┌─────────────────────────────────────────────────────────┐ │
│ │ ✓ Approved by 2  ·  ● CI passing  ·  synced 2m ago      │ │  ← review + CI state + sync time
│ └─────────────────────────────────────────────────────────┘ │
└──────────────────────────────────────────────────────────────┘
```

**PR state pill colors:**
- `open` → green-500 bg, white text
- `closed` → gray-500
- `merged` → purple-600
- `draft` → slate-400

**CI state dot:**
- `success` → emerald-500
- `failure` → red-500
- `pending` → yellow-500 (animated pulse)
- `cancelled` → gray-400

**Review state pill:**
- `approved` → emerald-500
- `changes_requested` → red-500
- `commented` → blue-500
- `pending` → slate-400 "Awaiting review"

**Sync states:**
- Fresh (< 5 min): "synced 2m ago" muted text
- Stale (> 5 min, < 1h): "synced 23m ago" muted text
- Error: red warning icon + "Sync failed: <reason>" + retry button
- Permanent error (404 PR deleted): muted card with "PR no longer accessible" + "Remove link" button

**Repo-only card** (when `link_type='repo'`, no PR):
Simpler — just GitHub icon + `org/repo` + branch name (if any) + commit count + external link. No state pills.

### 6.2 RepoLinkPanel

Container for repo cards in Engineering tab.

```
┌─ Repositories ─────────────────────── [+ Link] ─┐
│ [RepoLinkCard]                                  │
│ [RepoLinkCard]                                  │
│ Empty state: "No repositories linked. Paste a   │
│  GitHub repo or PR URL to get started."         │
└─────────────────────────────────────────────────┘
```

**Add Link dialog:**
- Single text input "Paste GitHub URL"
- Live URL validation (regex `^https://github\.com/`)
- Auto-detect link type from URL shape (repo vs PR)
- Submit → spinner → card appears with full enrichment

### 6.3 DriveDocCard

```
┌────────────────────────────────────────────────────────┐
│ [thumbnail 64×64]   Architecture Plan          [⟳][⤢] │
│                     Doc · alice@example.com           │
│                     Modified 2h ago · synced 5m ago   │
└────────────────────────────────────────────────────────┘
```

- Thumbnail loaded from `thumbnailUrl` (Google CDN); fallback to provider icon by mime
- File icon by `driveMime`:
  - Document → blue file icon
  - Spreadsheet → green file icon
  - Presentation → orange file icon
- Right side: refresh icon (⟳) and expand icon (⤢) → opens DriveDocViewer
- Hover: card lifts (`shadow`), icons fade in
- Click anywhere on card body → opens DriveDocViewer

### 6.4 DriveDocPanel

```
┌─ Documents (3) ──────────────────────── [+ Pick] ─┐
│ [DriveDocCard] [DriveDocCard] [MarkdownDocCard]   │  ← horizontal grid, 3 per row desktop, 1 mobile
│ Empty state: "No documents yet. Pick from Drive   │
│  or create a new doc."                            │
└───────────────────────────────────────────────────┘
```

**+ Pick button flow:**
1. If user not yet connected to Google → opens consent dialog "Connect Google Drive to attach documents" with [Connect] button
2. Click Connect → redirects to OAuth consent
3. Returns → Picker JS opens
4. User selects file → card appears

**Markdown doc cards** (for in-app `architecture_plan` etc.) look similar but show:
- Inline icon (no thumbnail) by doc_type
- Title
- "v3 · updated 2h ago"
- Click → opens EngineeringMarkdownModal

### 6.5 DriveDocViewer

Full-screen modal (mobile: `max-sm:inset-0`, desktop: 95vw × 90vh centered).

```
┌─────────────────────────────────────────────────────────────────────┐
│ Architecture Plan          [synced 2m]                  [⟳] [↗] [×]│  ← top bar
├──────────────────────────────────────────────┬──────────────────────┤
│                                              │ Owner                │
│                                              │ alice@example.com    │
│                                              │                      │
│              [Drive iframe]                  │ Modified             │
│                                              │ 2h ago               │
│              full Google Docs                │                      │
│              editing UI here                 │ Type                 │
│                                              │ Document             │
│                                              │                      │
│                                              │ Linked to            │
│                                              │ TSK-42 / Implement.. │
│                                              │                      │
│                                              │ [Remove from task]   │
└──────────────────────────────────────────────┴──────────────────────┘
```

**Behavior:**
- Iframe takes full left flex area, sidebar 280px on desktop
- Mobile: sidebar collapses into a top accordion
- Header: title, sync state, refresh, open-in-Drive (external icon), close
- Iframe `src`: `https://docs.google.com/document/d/{fileId}/edit?embedded=true&rm=minimal`
- Iframe `sandbox="allow-scripts allow-same-origin allow-popups allow-forms"`
- Loading: skeleton placeholder while iframe loads
- Error state: if iframe fails to load (Google session expired), show "Sign in to Google to view this document" with re-auth button

### 6.6 EngineeringSubtaskCard (kanban card)

Compact card on the `/engineering` board. Same density as existing team `KanbanCard` (~110px tall).

```
┌──────────────────────────────────────────────┐
│ TSK-42 P-1                       [Running ●] │  ← top: parent identifier, priority, running indicator
│ Implement OAuth handlers                     │  ← subtask title (line-clamp-2)
│ ⛔ Waiting on Architect                      │  ← (only if blocked) blocked reason snippet
│ alice  · implementation                      │  ← owner, type badge
│ [GitHub] [Drive] [● CI]      💬 4  📎 2  2h │  ← integration indicators + counts + last updated
└──────────────────────────────────────────────┘
```

**Integration indicators (left cluster, bottom row):**
- GitHub octicon (small) — visible if any repo link with `link_type='pr'` attached
- Drive icon (small) — visible if any Drive doc attached
- CI status dot — visible if PR has CI state; color matches CI state
- Tooltip on hover: "1 PR (open, CI passing)" / "2 Drive docs"

**Card border accents (priority order, only one wins):**
- Running (locked) → `border-l-2 border-l-green-500`
- Blocked → `border-l-2 border-l-red-500`
- Otherwise → no left border

### 6.7 IntegrationStatusBadge

Reusable small pill for sync state. Use across cards.

| State | Color | Icon | Label |
|---|---|---|---|
| Fresh | none | none | "synced 2m ago" muted |
| Stale | yellow-500 | clock | "synced 23m ago" |
| Syncing | blue-500 | spinner | "syncing…" |
| Error | red-500 | warning | "sync failed" + tooltip with reason |
| Permanent error | gray-400 | broken-link | "no longer available" |

### 6.8 OAuthSetupSection (Settings page)

```
┌─ Integrations ──────────────────────────────────────────┐
│                                                         │
│ GitHub                                                  │
│ Repository enrichment for engineering tasks            │
│                                                         │
│   ○ Not connected                                       │
│   [Connect] (admin only) → opens PAT input dialog       │
│                                                         │
│   ✓ Connected · last used 5 min ago     [Rotate] [×]   │
│                                                         │
│ ───────────────────────────────────────────────────── │
│                                                         │
│ Google Drive                                            │
│ Attach Drive docs to engineering tasks                 │
│                                                         │
│   ○ Not connected                                       │
│   [Connect] → OAuth consent flow                        │
│                                                         │
│   ✓ Connected as alice@example.com           [×]       │
│                                                         │
└─────────────────────────────────────────────────────────┘
```

GitHub PAT dialog:
- Single password-style input
- Helper text: "Paste a GitHub Personal Access Token with `repo:read` scope"
- Link to GitHub PAT settings page
- Save → backend validates scope, stores encrypted

---

## 7. EngineeringMarkdownModal (in-app docs)

For `architecture_plan`, `coding_plan`, `review_notes`, `qa_report`, `rollout_plan`, `retrospective`. Tabbed by `doc_type`.

```
┌──────────────────────────────────────────────────────────────────────────────┐
│ Documents — TSK-42 Add OAuth provider                          [Edit] [×]   │
├──────────────────────────────────────────────────────────────────────────────┤
│ [Architecture] [Coding Plan] [Review Notes] [QA Report] [Rollout]           │  ← tabs
├──────────────────────────────────────────────────────────────────────────────┤
│                                                                              │
│  # Architecture Plan                                                         │
│                                                                              │
│  [rendered markdown using existing project renderer]                         │
│                                                                              │
│                                                                              │
├──────────────────────────────────────────────────────────────────────────────┤
│ v3 · updated 2026-05-17 by architect-agent                                  │  ← footer
└──────────────────────────────────────────────────────────────────────────────┘
```

- Default: view mode (rendered markdown)
- [Edit] toggles to raw textarea + [Save] [Cancel]
- Empty doc tab: shows "No <doc_type> yet" + [Create] button
- Mobile: tabs become a horizontal scroll strip; modal full-screen

---

## 8. States to design (per component)

For every card / panel / modal listed above, design these states:

| State | Description |
|---|---|
| **Empty** | Component has no data (e.g. no repo links yet) |
| **Loading** | First fetch / refresh in progress (skeleton or spinner) |
| **Success** | Normal happy-path render |
| **Stale** | Data older than 5 min, gentle warning |
| **Error (transient)** | Sync failed but retry will work (red badge + retry button) |
| **Error (permanent)** | Resource gone (PR deleted, file lost access) — offer remove |
| **Auth required** | Token missing/revoked — offer reconnect button |
| **Read-only** | User lacks permission to edit — hide edit affordances |
| **Mobile (≤ 768px)** | Stacked / full-screen variants |

Especially important to mock:
- DriveDocViewer error state (iframe failed to load → re-auth flow)
- RepoLinkCard with PR rate-limited (yellow warning, "We'll retry in a few minutes")
- Subtask card on a slow connection (skeleton with placeholder shimmer)

---

## 9. User flows to wireframe

### Flow A — Attach a GitHub PR
1. User clicks [+ Link] in RepoLinkPanel
2. Dialog: paste URL input → live validation → submit
3. Card appears with loading skeleton
4. After ~2s, card hydrates with PR state, CI, review state
5. Click card → opens GitHub in new tab

### Flow B — Attach a Drive document (first time)
1. User clicks [+ Pick] in DriveDocPanel
2. Connect-Google consent dialog (if not connected)
3. User clicks Connect → OAuth consent in new tab → returns
4. Picker opens
5. User selects file
6. Card appears with sync spinner
7. After ~3s, card hydrates with thumbnail + metadata
8. User clicks card → DriveDocViewer opens with iframe

### Flow C — Edit a Drive document
1. User clicks DriveDocCard
2. DriveDocViewer modal opens, iframe loads
3. User edits inline (full Google Docs UI)
4. Closes modal → next open shows updated content (refresh icon for manual sync)

### Flow D — Workflow status auto-rolls up
1. User changes a subtask status from `IN_REVIEW` → `COMPLETED` via inline status pill on subtask row
2. Toast: "Subtask marked completed"
3. Progress bar animates to new percent
4. Parent task status indicator (top of dialog) may update from `in_review` → `in_progress` if QA still pending
5. Activity feed gets a new entry

### Flow E — Resolve a blocked subtask
1. Card has red-l border + "Blocked: <reason>" tooltip
2. User clicks subtask → opens inline edit
3. Status dropdown → user picks `READY` (allowed transition)
4. Reason field clears
5. Card border returns to normal

---

## 10. Responsive behavior

### Breakpoints
- Mobile: ≤ 640px (`max-sm`)
- Tablet: 641–1024px (`md`)
- Desktop: ≥ 1025px (`lg`)

### Mobile-specific rules
- Engineering tab in TaskDetailDialog: full-screen modal, tabs become horizontal scroll
- DriveDocViewer: full-screen, sidebar collapses to top accordion
- Kanban board: keep horizontal scroll (don't try to stack columns vertically)
- All inputs use `text-base md:text-sm` to prevent iOS auto-zoom
- Touch targets: ≥ 44px hit area on icon buttons (use existing `@media (pointer: coarse)` rule)

### Landscape phone
- TaskDetailDialog uses `landscape-compact` class to reduce vertical padding
- DriveDocViewer iframe takes more vertical space

---

## 11. Accessibility

- All status colors have a non-color signal (icon, text, or border style)
- Status badges include `aria-label` with full status name
- Iframe has `title="Drive document: <name>"`
- Keyboard navigation: Tab through subtask list; Enter to expand; arrow keys in kanban (focus moves between cards)
- Focus rings: existing `*:focus-visible` rule with accent outline
- Screen-reader-only text for icon-only buttons
- ARIA live region for sync state changes ("synced", "sync failed")

---

## 12. Empty states (write the copy)

| Component | Empty copy | CTA |
|---|---|---|
| RepoLinkPanel | "No repositories linked yet" | [+ Add link] |
| DriveDocPanel | "No documents yet" | [+ Pick from Drive] |
| Subtask list | "No subtasks. Use a template to get started." | [Use template] |
| Engineering board column | "No subtasks in {status}" | none |
| Discussion | "Start the discussion." | [Add comment] |
| Activity | "No activity yet" | none |

---

## 13. Sample data for designer to use

Use these realistic example values when designing:

```yaml
parentTask:
  identifier: TSK-42
  subject: "Add OAuth provider for SSO"
  status: in_review
  progressPercent: 78
  progressStep: "Code review and QA"

subtasks:
  - title: "Architecture: provider abstraction"
    status: COMPLETED
    type: architecture
    owner: "🏛️ architect-agent"
  - title: "Implement OAuth handlers"
    status: COMPLETED
    type: implementation
    owner: "👷 alice"
  - title: "Code review"
    status: IN_REVIEW
    type: review
    owner: "👀 bob"
  - title: "QA testing"
    status: QA_TESTING
    type: qa
    owner: "🧪 qa-bot"
  - title: "Deploy to staging"
    status: DRAFT
    type: deploy
    owner: null

repoLinks:
  - linkType: pr
    repoUrl: "https://github.com/acme/api"
    pullRequestUrl: "https://github.com/acme/api/pull/123"
    enrichment:
      prState: open
      prTitle: "Add OAuth provider for SSO (#123)"
      prAuthor: "alice"
      additions: 412
      deletions: 87
      changedFiles: 14
      reviewState: approved
      ciState: success
      enrichedAt: "2 minutes ago"

documents:
  - docType: drive
    title: "Architecture Plan"
    drive:
      driveMime: "application/vnd.google-apps.document"
      ownerEmail: "alice@example.com"
      driveModified: "2 hours ago"
      lastSyncedAt: "5 minutes ago"
      thumbnailUrl: "<google-cdn-url>"
  - docType: coding_plan
    title: "Coding Plan"
    version: 3
    updatedAt: "yesterday"

comments: 4
activity:
  - "alice updated coding plan · 12 min ago"
  - "github bot synced PR state · 15 min ago"
  - "bob requested changes on review · 30 min ago"
```

---

## 14. Out of scope (don't design)

- GitLab / Bitbucket UI (later phase)
- Webhook configuration UI (read-only integration only)
- Bi-directional Drive sync conflict UI (we use iframe, no conflicts)
- Subagent permission management UI (backend-only enforcement)
- The existing team kanban (`/teams/:teamId/board`) — unchanged
- Bulk edit / batch operations on subtasks
- Drag-and-drop between status columns (deferred)

---

## 15. Deliverables

For the designer:

1. **Visual designs** for each component listed in Section 6 (with all states from Section 8)
2. **Wireframes** for the 5 user flows in Section 9
3. **Mobile variants** of all dialogs and panels
4. **Color palette swatches** confirming the 9 subtask status colors don't conflict with the 6 parent task colors
5. **Empty state illustrations** (optional, but nice to have for the bigger panels)
6. **Component spec sheet** with paddings, font sizes, hit-area sizes (export to dev as Figma tokens or CSS vars)

Once designs are approved, the engineering team will implement them following the file structure under `ui/web/src/pages/engineering/`.

---

## 16. Open questions for designer to answer

1. **Subtask color palette** — confirm or adjust the 9-color scheme in Section 3 so similar statuses are still distinguishable
2. **Subtask card density on mobile** — is the 6-row layout (Section 6.6) too tall for phone-sized cards? Should we hide some rows on small screens?
3. **DriveDocCard thumbnail size** — 64×64 feels right for desktop; on mobile should it stay 64 or grow to 80?
4. **PR card vs repo card** — should they use the same shell with conditional fields, or two visually distinct components?
5. **Empty states** — illustrative drawings or just text-only with an icon? (existing GoClaw pages use text-only)
6. **Activity feed scope** — show last 10? last 5? "Show more" pagination?

---

End of brief. Ping the eng team for any backend/data shape questions; everything else is up to design.
