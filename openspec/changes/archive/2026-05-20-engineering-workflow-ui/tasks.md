## 1. Foundation: Design Tokens & Shared Utilities

- [ ] 1.1 Extract design tokens from `Web-Prototype/index.html` CSS `:root` and add as CSS custom properties scoped to `.engineering-theme` in `ui/web/src/index.css`
- [ ] 1.2 Create `ui/web/src/pages/teams/engineering/` directory structure with index barrel file
- [ ] 1.3 Create shared `EngineeringToast` hook (`use-engineering-toast.ts`) for toast notifications matching prototype behavior
- [ ] 1.4 Create shared `ProgressRing` component (`progress-ring.tsx`) — conic-gradient SVG/CSS ring with centered label
- [ ] 1.5 Create shared `StatusBadge` component (`status-badge.tsx`) — maps status strings to color variants from prototype

## 2. Engineering Layout Shell

- [ ] 2.1 Create `EngineeringLayout` component (`engineering-layout.tsx`) — sidebar + topbar shell matching prototype `.app` grid (232px sidebar, main content area)
- [ ] 2.2 Implement sidebar with brand logo, nav items (Dashboard, Engineering Board, Tasks, Docs, Integrations, Settings), project progress card, and collapse button
- [ ] 2.3 Implement topbar with global search input, mode-switch (GoClaw Board / Engineering Board), notification icons, and user avatar
- [ ] 2.4 Wire responsive breakpoints: collapse sidebar to 76px icon-only at ≤1180px, stack to top nav at ≤760px

## 3. Engineering Board (Enhanced Kanban)

- [ ] 3.1 Create `EngineeringBoardScreen` (`engineering-board-screen.tsx`) — wraps existing board with right-rail layout
- [ ] 3.2 Implement kanban columns for all 9 statuses (DRAFT, NEED_CLARIFICATION, READY, IN_PROGRESS, IN_REVIEW, QA_TESTING, BLOCKED, COMPLETED, CANCELLED) with colored dot, count badge, add button
- [ ] 3.3 Implement `KanbanCard` component with task ID, discipline badge, title, parent ref, owner avatar, time indicator, progress badge, blocked-note section
- [ ] 3.4 Implement drag-and-drop between columns (HTML5 draggable API matching prototype) with opacity/scale feedback and drop toast
- [ ] 3.5 Implement blocked-only filter toggle button — hides non-blocked columns, shows toast
- [ ] 3.6 Wire global search input to filter task cards by text content
- [ ] 3.7 Implement filter bar with Task Type, Discipline, Workflow Status, Owner selects and More Filters button
- [ ] 3.8 Implement right-rail panel (304px) with ProgressRing (project overview), Active Subtasks list, Recent Activity list; hide at ≤1180px

## 4. Project Overview Dashboard

- [ ] 4.1 Create `ProjectDashboardScreen` (`project-dashboard-screen.tsx`)
- [ ] 4.2 Implement metric grid (6 cards: Total Tasks, Active Subtasks, Completed Milestones, Lead Time Median, Blockers, Team Throughput) with trend indicators; red color for Blockers > 0
- [ ] 4.3 Implement Milestone Roadmap panel with milestone list, date ranges, and progress bars
- [ ] 4.4 Implement Sprint Breakdown panel with task counts by status
- [ ] 4.5 Implement Team Velocity panel
- [ ] 4.6 Implement Top Blockers panel listing blocked tasks with ID, title, and reason
- [ ] 4.7 Apply responsive layout: metric grid 6→3→1 columns across breakpoints

## 5. Task Detail — Overview Tab

- [ ] 5.1 Create `TaskDetailOverviewScreen` (`task-detail-overview-screen.tsx`)
- [ ] 5.2 Implement breadcrumb navigation (Tasks → Project → Task ID)
- [ ] 5.3 Implement meta-bar with 5 fields: Project, Owner, Priority (red for High), Parent Task, Status badge
- [ ] 5.4 Implement tab bar: Overview (active), Comments, Timeline, Attachments, Engineering (navigates to engineering tab)
- [ ] 5.5 Implement Task Description panel with body text and bullet list
- [ ] 5.6 Implement Key Metadata panel with task ID, created date, component badge, estimate, and tag badges
- [ ] 5.7 Implement Acceptance Criteria panel with checkmark-prefixed list items
- [ ] 5.8 Implement Progress panel with ProgressRing, current step label, progress bar, and date range
- [ ] 5.9 Implement right-aside panels: Owner, Current Workflow Stage, Blocked Dependencies, Related Subtasks

## 6. Task Detail — Engineering Tab

- [ ] 6.1 Create `TaskDetailEngineeringScreen` (`task-detail-engineering-screen.tsx`)
- [ ] 6.2 Implement Engineering Progress panel with ProgressRing, step/subtask counts grid, progress bar, and description
- [ ] 6.3 Implement Subtasks table (columns: #, Subtask, Status badge, Owner, Updated, Move action button) with Add Subtask button
- [ ] 6.4 Implement Engineering Comments panel with comment list (badge type + text + timestamp) and Add Comment button
- [ ] 6.5 Implement Documents panel (right aside) with list of doc links that open markdown modal
- [ ] 6.6 Implement Repository & PR Links panel with repo name badge and PR list with status badges
- [ ] 6.7 Implement Agent Activity panel with 4 metric cards (Commits, PRs, Runs, Tests)
- [ ] 6.8 Implement Task Actions panel with gate buttons (Approve PM Scope, Approve Architecture, Move to Review, Approve Review, Pass QA, Block Task) — each shows toast on click
- [ ] 6.9 Implement Move to Review primary button in page header with toast feedback

## 7. Markdown Document Viewer Modal

- [ ] 7.1 Create `MarkdownViewerModal` component (`markdown-viewer-modal.tsx`) — full modal with header, two-column body, footer
- [ ] 7.2 Implement view mode: render markdown content as HTML with h2/h3/p/ul/pre/code elements styled per prototype
- [ ] 7.3 Implement edit mode: replace content with full-height textarea on Edit button click
- [ ] 7.4 Implement Save button — updates doc status line and shows toast; Cancel button closes edit mode
- [ ] 7.5 Implement Open in new tab and Download buttons in toolbar
- [ ] 7.6 Wire modal open/close: opens from sidebar Docs nav item and from Documents panel in engineering tab

## 8. Integrations Hub

- [ ] 8.1 Create `IntegrationsOverviewScreen` (`integrations-overview-screen.tsx`) with four-tab navigation
- [ ] 8.2 Implement Connected Repositories panel with repo list (provider icon, name, URL, Connected badge)
- [ ] 8.3 Implement PR Enrichment summary panel and CI Check Status panel side-by-side
- [ ] 8.4 Implement Connected Cloud Documents doc-grid with doc-cards (thumbnail, title, sync badge, owner); clicking opens Drive modal
- [ ] 8.5 Implement Integration Analytics panel (right aside) with 4 metric cards
- [ ] 8.6 Implement Git Access panel and Drive Connection panel with Disconnect button (updates badge to red on click)
- [ ] 8.7 Implement Sync Status panel with per-integration status badges
- [ ] 8.8 Create `GitRepositoriesScreen` (`git-repositories-screen.tsx`) with repo table (Repository, Provider, Default Branch, Last Sync, Status, Actions) and Branches table
- [ ] 8.9 Create `PullRequestsScreen` (`pull-requests-screen.tsx`) with PR table, filter selects, search input, PR Summary panel, and Review Load panel
- [ ] 8.10 Create `CloudDocumentsScreen` (`cloud-documents-screen.tsx`) with filter bar, doc-grid, Sync Events list, Drive Summary panel, and Drive viewer modal trigger
- [ ] 8.11 Create `DriveViewerModal` component (`drive-viewer-modal.tsx`) — modal with sandboxed preview area and metadata sidebar; close button dismisses

## 9. Engineering Workflow Settings

- [ ] 9.1 Create `WorkflowSettingsScreen` (`workflow-settings-screen.tsx`) with 3-column layout (settings sidebar, main content, right-rail preview)
- [ ] 9.2 Implement settings sidebar nav with 9 items; Workflow item active by default with primary style
- [ ] 9.3 Implement Workflow Stages table (Order, Status, Description, Active badge, Human Gate, Edit/Delete actions) with Add Stage button
- [ ] 9.4 Implement Status Mapping panel below stages table
- [ ] 9.5 Implement Automation Rules panel with rules table
- [ ] 9.6 Implement right-rail preview panel (330px, hidden at ≤1180px)
- [ ] 9.7 Implement Save Changes primary button in header — shows toast on click

## 10. Routing & Navigation Wiring

- [ ] 10.1 Add new routes to `ui/web/src/routes.tsx` under `/teams/:teamId/engineering/` for: board, project, task/:taskId/overview, task/:taskId/engineering, integrations/overview, integrations/git, integrations/prs, integrations/docs, settings
- [ ] 10.2 Add Engineering Workflow entry point to the existing Teams page or team detail page (button/tab that navigates to engineering board)
- [ ] 10.3 Wire sidebar nav items in `EngineeringLayout` to correct routes using React Router `useNavigate`
- [ ] 10.4 Wire tab navigation in Task Detail screens (Overview ↔ Engineering tab)
- [ ] 10.5 Wire Integrations Hub tab navigation across all four sub-screens

## 11. Verification

- [ ] 11.1 Run `pnpm build` in `ui/web/` — zero TypeScript errors, zero build errors
- [ ] 11.2 Run `pnpm lint` in `ui/web/` — zero lint errors
- [ ] 11.3 Verify responsive layout at 360px, 768px, 1024px, 1440px — no horizontal overflow on any screen
- [ ] 11.4 Verify all interactive states work: drag-and-drop, modals open/close, gate button toasts, search filter, blocked filter toggle, tab navigation
