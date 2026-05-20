> **STATUS: SUPERSEDED — 2026-05-19**
>
> This change has been superseded by `engineering-app-phase-a`, which ships the same scope as a separate Vite SPA at `ui/engineering/` rather than embedding the prototype inside `ui/web/src/pages/teams/engineering/`. The split was driven by:
>
> - The original prototype-embedded approach tightly coupled engineering work to the Teams page, making it second-class. The replacement makes engineering a first-class destination.
> - Phase A delivers exactly the same kanban + task detail + dashboard + settings surface as listed below, plus a real backend WS method (`teams.tasks.update-workflow-status`) that this proposal explicitly punted on ("No backend changes required" in §Impact).
> - Out-of-scope items here (Markdown Document Viewer modal, Drive Document Viewer modal, Integrations Hub four sub-tabs, human gate action buttons, automation rules, milestone roadmap, sprint breakdown) are deferred to **Phase B** (subtasks/docs/comments/gates) and **Phase C** (integration provider registry) per `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md`.
>
> Do not implement tasks from this change. Archive after `engineering-app-phase-a` ships. Original content retained below for reference.
>
> ---

## Why

GoClaw's Teams UI currently shows a basic kanban board for task management but lacks the full engineering workflow experience needed for AI-agent-driven development: no project dashboard, no task detail engineering tab with human gates, no integrations hub (Git repos, PRs, cloud docs), and no workflow settings. The Web-Prototype design defines a complete, polished UI for this — implementing it closes the gap between the prototype and production.

## What Changes

- Add **Project Overview Dashboard** screen with milestone roadmap, metric grid, team velocity, and blocker tracking
- Add **Task Detail — Overview tab** with description, acceptance criteria, progress ring, owner, dependencies, and subtasks
- Add **Task Detail — Engineering tab** with subtask table, human gate action buttons, agent activity panel, PR links, and engineering comments
- Add **Integrations Hub** with four tabs: Overview, Git Repositories, Pull Requests, Cloud Documents
- Add **Markdown Document Viewer modal** with view/edit modes and save/cancel actions
- Add **Drive Document Viewer modal** (sandboxed iframe preview with metadata sidebar)
- Add **Engineering Workflow Settings** screen with workflow stages table, status mapping, automation rules, and settings sidebar nav
- Extend the existing **Engineering Board** (kanban) with right-rail panel (project overview ring, active subtasks, recent activity), blocked-only filter, drag-and-drop, and global search
- Wire all screens together with sidebar navigation and mode-switch (GoClaw Board / Engineering Board)

## Capabilities

### New Capabilities

- `project-dashboard`: Project overview dashboard with metrics, milestone roadmap, velocity chart, and blocker list
- `task-detail`: Task detail page with Overview and Engineering tabs, human gate actions, subtask table, agent activity
- `integrations-hub`: Integrations Hub with Git repos, PR enrichment, cloud document sync, and Drive viewer modal
- `engineering-board`: Enhanced kanban board with right-rail, drag-and-drop, blocked filter, global search
- `workflow-settings`: Engineering workflow settings screen with stage management, status mapping, automation rules

### Modified Capabilities

## Impact

- `ui/web/src/pages/teams/` — new sub-pages and components added alongside existing board
- `ui/web/src/routes.tsx` — new routes for task detail, integrations, project dashboard, settings
- `ui/web/src/components/` — shared modal components (markdown viewer, drive viewer)
- No backend changes required — UI uses existing team/task API hooks; new screens are read/display-only in this phase
- Design tokens extracted from `Web-Prototype/index.html` applied as CSS custom properties matching existing Tailwind setup
