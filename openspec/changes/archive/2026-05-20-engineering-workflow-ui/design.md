## Context

The GoClaw web UI (`ui/web/`) is a React 19 + TypeScript + Tailwind CSS 4 + Radix UI SPA. The existing `ui/web/src/pages/teams/` directory has a working kanban board (`board/`) with task management hooks. The `Web-Prototype/index.html` is a complete, self-contained single-file prototype with 9 screens, design tokens as CSS custom properties, and vanilla JS interactions.

The task is to port the prototype's 9 screens into the existing React app as production components, wiring them into the existing routing and teams infrastructure.

## Goals / Non-Goals

**Goals:**
- Port all 9 prototype screens as React components under `ui/web/src/pages/teams/`
- Preserve prototype design tokens (oklch colors, spacing, typography, radius, shadow, motion)
- Wire screens into existing React Router routes
- Reuse existing hooks (`useTeams`, `use-board-tasks`) where data is available
- Implement all prototype interactions: drag-and-drop kanban, modals, tabs, filters, gate buttons, search
- Full responsive behavior matching prototype breakpoints (360px → 1920px)

**Non-Goals:**
- New backend API endpoints — all data comes from existing team/task APIs or static fixtures
- Real GitHub/GitLab/Drive OAuth integration — integrations hub shows connected state with mock data
- Real-time WebSocket updates for the board (existing polling is sufficient)
- i18n for new strings in this phase (English only, keys added to catalog as follow-up)

## Decisions

### D1: Co-locate new screens under `pages/teams/`
New screens (project dashboard, task detail, integrations, settings) live under `ui/web/src/pages/teams/` alongside the existing board. This keeps team-scoped UI together and avoids a new top-level page directory.

**Alternative considered:** New top-level `pages/engineering/` directory. Rejected — the prototype is explicitly scoped to a team's engineering workflow, not a global app section.

### D2: Design tokens as CSS custom properties in `index.css`
Extract prototype tokens (`--bg`, `--surface`, `--accent`, etc.) into `ui/web/src/index.css` as a `.engineering-theme` scope class applied to the engineering layout root. This avoids polluting the global token namespace while keeping tokens available to all child components via CSS inheritance.

**Alternative considered:** Tailwind config extension. Rejected — oklch colors with `color-mix()` are not natively supported in Tailwind 4 config without a plugin; CSS custom properties are simpler and match the prototype exactly.

### D3: Separate route per screen, shared layout shell
Each screen gets its own route under `/teams/:teamId/engineering/*`. A shared `EngineeringLayout` component provides the sidebar + topbar shell (matching the prototype's `.app` grid). Individual screen components render into the layout's content slot.

**Alternative considered:** Single page with JS `showScreen()` like the prototype. Rejected — React Router routes give proper URL addressability, back-button support, and lazy loading.

### D4: Reuse existing `useTeams` hook for data
Task data, member data, and team metadata come from the existing `useTeams()` hook. Integrations and settings screens use local mock state for this phase (no backend).

### D5: Drag-and-drop via `@dnd-kit/core`
The existing board already uses `@dnd-kit/core` (check `package.json`). Use the same library for the enhanced kanban. If not present, use HTML5 drag-and-drop API matching the prototype's `draggable` attribute approach.

## Risks / Trade-offs

- [oklch color support] → oklch is supported in all modern browsers (Chrome 111+, Firefox 113+, Safari 15.4+). Mitigation: add `@supports` fallback for older browsers if needed.
- [Mock data for integrations] → Integrations hub shows static data. Risk: users expect real data. Mitigation: clearly document as Phase 1 UI; backend integration is a follow-up change.
- [Token namespace collision] → `.engineering-theme` scope class prevents collision with existing Tailwind tokens. Mitigation: audit `index.css` before adding tokens.
- [Route conflicts] → New routes under `/teams/:teamId/engineering/` must not conflict with existing `/teams/:teamId` routes. Mitigation: use nested routes with explicit path prefixes.

## Migration Plan

1. Add CSS tokens to `index.css` (no breaking change)
2. Add new route entries to `routes.tsx` (additive, no existing routes changed)
3. Add new page components under `pages/teams/` (additive)
4. Update sidebar nav in `AppLayout` or `TeamsPage` to link to new screens (additive)
5. No database migrations, no API changes, no config changes required

## Open Questions

- Does `@dnd-kit/core` already exist in `ui/web/package.json`? (Check before implementing board drag-and-drop)
- Should the Engineering Board replace or augment the existing Teams board tab? (Assume: augment — add as a new "Engineering" tab alongside existing board)
