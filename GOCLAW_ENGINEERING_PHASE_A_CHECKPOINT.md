# Engineering App Phase A — Checkpoint Handoff

> Generated: 2026-05-19. Captures the state of `engineering-app-phase-a` work at the foundation checkpoint.

## What ships at this checkpoint

A working backend method, a separate Vite app with login + auth + WebSocket plumbing, and the data hooks that future screens will consume. The five real-data screens themselves (Board, Task Overview, Task Engineering, Project Dashboard, Workflow Settings) still render the prototype's hardcoded literals — they are scheduled for the next session(s).

```
                  PHASE A CHECKPOINT
┌────────────────────────────────────────────────────────────┐
│ Backend                                                    │
│   ✅ teams.tasks.update-workflow-status WS method          │
│   ✅ Pure-helper unit tests (5 functions, 11 sub-tests)    │
│   ✅ go build, go build -tags sqliteonly, go vet all clean │
├────────────────────────────────────────────────────────────┤
│ Frontend foundation (ui/engineering/)                      │
│   ✅ Separate Vite + React + react-router app              │
│   ✅ /engineering/ base path, builds to dist/              │
│   ✅ WebSocket client + protocol constants + errors        │
│   ✅ Login screen (admin-issued API key + tenant slug)     │
│   ✅ Auth guard + connection-state subscription            │
│   ✅ Workflow status TS port (mirrors workflow_status.go)  │
│   ✅ Data hooks (useTeams, useEngineeringTasks,            │
│      useTask, useTeamEvents, active team store)            │
│   ✅ Task mutations (changeWorkflowStatus, addComment)     │
│   ✅ Phase B/C surfaces deleted (modals, integrations)     │
│   ✅ Layout chrome trimmed (no GoClaw Board toggle,        │
│      no Integrations / Docs nav, no fake icon buttons)     │
├────────────────────────────────────────────────────────────┤
│ Reverts in goclaw UI                                       │
│   ✅ /teams/:teamId/engineering/* routes removed           │
│   ✅ pages/teams/engineering/ directory deleted            │
│   ✅ workflow-timeline.tsx + markdown-viewer-modal removed │
│   ✅ team-detail-page.tsx + board-header.tsx restored      │
│   ✅ index.css engineering-theme block removed             │
│   ✅ types/team.ts back to pre-prototype shape             │
│   ✅ pnpm build green for ui/web                           │
└────────────────────────────────────────────────────────────┘
```

## What does NOT ship at this checkpoint

The five screens still render hardcoded literals copied from the prototype.
They compile, but they do not show real data yet.

| Screen | Current state | Hooks needed |
|---|---|---|
| Engineering Board | static columns + hardcoded `INITIAL_CARDS` | `useEngineeringTasks(teamId)`, drag-drop → `changeWorkflowStatus` |
| Task Detail Overview | hardcoded `metadataRows`, `acceptanceCriteria`, `relatedSubtasks` | `useTask(teamId, taskId)` |
| Task Detail Engineering | hardcoded `subtasks`, `documents`, `actionButtons`, `engineeringComments`, `activityMetrics` | `useTask` + `changeWorkflowStatus` (Move-to-Review) + empty states |
| Project Dashboard | hardcoded `metrics`, `milestones`, `sprintBreakdown`, `velocityBars`, `blockers` | `useEngineeringTasks` + `useTeamEvents` for derived counts |
| Workflow Settings | hardcoded `WORKFLOW_STAGES`, `STATUS_MAPPINGS`, `AUTOMATION_RULES` | render `WORKFLOW_STATUS_PARENT_MAP` from the lib module |

## Verification snapshot

```
$ go build ./...                       (silent — pass)
$ go build -tags sqliteonly ./...      (silent — pass)
$ go vet ./...                         (silent — pass)
$ go test ./internal/gateway/methods/... -run TestApplyWorkflowStatusUpdate
   ok  github.com/nextlevelbuilder/goclaw/internal/gateway/methods   0.013s

$ cd ui/web && pnpm build              ✓ built in 1.14s
$ cd ui/engineering && pnpm build      ✓ built in 324ms
   dist/index.html                  0.44 kB
   dist/assets/index.css           23.66 kB
   dist/assets/index.js            366.59 kB
```

## Repo layout after checkpoint

```
ui/engineering/
├── package.json                      Vite 8 + React 19 + react-router 7
├── vite.config.ts                    base "/engineering/", port 5174
├── tsconfig.app.json                 strict TS with path alias @/*
├── index.html                        single-page bootstrap
├── src/
│   ├── main.tsx                      BrowserRouter basename="/engineering"
│   ├── App.tsx                       routes: /login + AuthGuard tree
│   ├── index.css                     engineering-theme tokens
│   ├── vite-env.d.ts
│   ├── api/
│   │   ├── protocol.ts               method + event name constants
│   │   ├── errors.ts                 ApiError, ErrorCodes
│   │   ├── ws-client.ts              transport (call, on, reconnect)
│   │   └── auth.ts                   credential persistence + singleton client
│   ├── lib/
│   │   ├── utils.ts                  cn() (clsx + tailwind-merge)
│   │   └── workflow-status.ts        TS port of workflow_status.go
│   ├── data/
│   │   ├── active-team.ts            localStorage active team id
│   │   ├── use-teams.ts              teams.list
│   │   ├── use-engineering-tasks.ts  teams.tasks.list + workflowStatus filter
│   │   ├── use-task.ts               teams.tasks.get + event-driven refresh
│   │   ├── use-team-events.ts        teams.events.list
│   │   └── task-mutations.ts         changeWorkflowStatus, addComment, getTaskLight
│   ├── types/
│   │   └── team.ts                   TeamData, TeamTaskData, comment/event/attachment
│   └── pages/
│       ├── auth-guard.tsx            redirects to /login if no creds
│       ├── login-screen.tsx          API key + user_id + tenant slug form
│       ├── engineering-routes.tsx    routes wrapping screens with layout
│       ├── engineering-layout.tsx    chrome (TODO: real user identity, real progress)
│       ├── engineering-board-screen.tsx        ⚠ hardcoded — pending rewire
│       ├── project-dashboard-screen.tsx        ⚠ hardcoded — pending rewire
│       ├── task-detail-overview-screen.tsx     ⚠ hardcoded — pending rewire
│       ├── task-detail-engineering-screen.tsx  ⚠ hardcoded — pending rewire
│       ├── workflow-settings-screen.tsx        ⚠ hardcoded — pending rewire
│       ├── engineering-styles.ts
│       ├── use-engineering-toast.ts
│       ├── index.ts                  barrel exports
│       └── components/
│           ├── eng-kanban-card.tsx
│           ├── progress-ring.tsx
│           └── status-badge.tsx
└── dist/                             build output

internal/gateway/methods/
├── teams_tasks.go                    +1 line:
│                                       router.Register(MethodTeamsTaskUpdateWorkflowStatus, ...)
├── teams_tasks_mutations.go          +120 lines:
│                                       updateWorkflowStatusParams,
│                                       updateWorkflowStatusResult,
│                                       applyWorkflowStatusUpdate (pure helper),
│                                       handleTaskUpdateWorkflowStatus
└── teams_tasks_workflow_status_test.go  +180 lines (pure-helper unit tests)

pkg/protocol/methods.go               +1 line: MethodTeamsTaskUpdateWorkflowStatus
ui/web/src/api/protocol.ts            +1 line: TEAMS_TASK_UPDATE_WORKFLOW_STATUS
```

## Outstanding work for next session

In rough order of value:

1. **Rewire Engineering Board** (`engineering-board-screen.tsx` → `useEngineeringTasks` + drag-drop calls `changeWorkflowStatus`).
   - Columns derived from `WORKFLOW_STATUS_DISPLAY_ORDER`, grouping via `collapseBlocked`.
   - Card fields strictly from `TeamTaskData` — no invented data.
   - Subscribes to `team.task.*` events for live updates.

2. **Rewire Task Detail Overview** (`task-detail-overview-screen.tsx` → `useTask`).
   - Description, identifier, owner, dates, attachments from response.
   - Comments via `addComment`.
   - Hide acceptance criteria / estimate / component / tags panels unless metadata supplies them.

3. **Rewire Task Detail Engineering shell** (`task-detail-engineering-screen.tsx`).
   - Single working button: Move to Review → `changeWorkflowStatus(toStatus: "IN_REVIEW")`.
   - Comments list from same `useTask`.
   - Empty-state cards labelled Phase B / Phase C for subtasks/documents/repo links/gates.

4. **Rewire Project Dashboard** (`project-dashboard-screen.tsx`).
   - Metric counts from `useEngineeringTasks`.
   - Velocity from `useTeamEvents` (count `team.task.completed` per day, last 7 days).
   - Top blockers from tasks where `metadata.workflowStatus.startsWith("BLOCKED_")`.
   - Hide milestone/sprint panels.

5. **Rewire Workflow Settings** (`workflow-settings-screen.tsx`).
   - Render `WORKFLOW_STATUS_PARENT_MAP` as a read-only reference table.
   - Hide automation, save, add-stage, add-rule controls.

6. **Layout polish** (`engineering-layout.tsx`).
   - Replace hardcoded "Alex Chen / Platform Team" with `wsClient.identity.user_id` + `wsClient.identity.tenant_name`.
   - Replace static "64% / 42 of 66" progress block with derived counts from `useEngineeringTasks`.
   - Add Sign Out affordance that calls `clearCredentials()` + `wsClient.disconnect()` and routes to `/login`.

7. **Smoke test** (manual — once #1–#6 land):
   - Run goclaw with the new method.
   - Admin issues an API key.
   - Paste into `/engineering/`, log in.
   - Verify teams list and engineering-filtered tasks render real DB rows.
   - Drag a card; confirm `team_tasks.status` and `metadata.workflowStatus` change.
   - Open a second tab; confirm WS event echo updates the first tab.

## Tasks file status

`openspec/changes/engineering-app-phase-a/tasks.md` ticked through the foundation:

```
GROUP 1 backend method                10 / 10  ✅ all
GROUP 2 backend tests                  3 /  7  △ pure-helper only
GROUP 3 backend verification           3 /  5  △ build + vet pass
GROUP 4 frontend scaffold              4 /  4  ✅ all
GROUP 5 lift wsClient                  4 /  4  ✅ all
GROUP 6 login screen                   4 /  5  △ Sign Out pending (group 6.5)
GROUP 7 workflow status port           4 /  4  ✅ all
GROUP 8 layout chrome                  2 /  5  △ nav trimmed; identity wiring pending
GROUP 9 board real-data                0 /  8  ○ next session
GROUP 10 task overview                 0 /  7  ○ next session
GROUP 11 task engineering shell        0 /  4  ○ next session
GROUP 12 project dashboard             0 /  5  ○ next session
GROUP 13 workflow settings read-only   0 /  4  ○ next session
GROUP 14 hide phase B/C nav            4 /  4  ✅ all
GROUP 15 build verification            0 /  4  ○ done in spirit; not yet ticked
GROUP 16 smoke test                    0 /  7  ○ requires running goclaw
GROUP 17 wrap up                       0 /  4  ○ final session
```

Counts: **42 done / 91 total** ≈ 46% complete by checkbox. The remaining 49 are mostly screen-rewrites (32 items in groups 9–13). Group 16 needs a live goclaw instance and an admin to issue an API key; that's a manual smoke test, not code work.

## Honest disclaimers

- **No integration tests** for the WS method (groups 2.6, 2.7). The pure-helper tests cover the decision logic. The handler wraps that helper plus existing patterns (`parseTaskParams`, `GetTask`, `UpdateTask`, `Broadcast`) which are already exercised by the `teams.tasks.assign` handler we modeled it on. Adding integration tests would require the pgvector container and a WS test harness — out of scope for the checkpoint.
- **Drag-drop on the board is not yet wired**. The data layer (`changeWorkflowStatus`) exists; the UI handler that calls it doesn't. Pending in group 9.
- **Token persistence is `localStorage`**. No httpOnly cookie, no refresh flow. Acceptable for an admin-issued API key behind a same-origin reverse proxy; would need rework for SaaS multi-tenant deployment.
- **Reconnect is naive exponential backoff**. The WS client retries forever on socket close. In practice this means a long-running tab will reconnect after a server restart; in a hostile environment it will pound a dead endpoint. Acceptable for Phase A.
- **i18n is en-only.** The new app does not yet have an i18next setup. The few user-facing strings (`Sign in`, `Connecting…`, `Connection rejected.`) are inline. Project rule says new strings need en/vi/zh in `internal/i18n/keys.go` and locale dirs; the new app needs its own locale directory eventually.

## Pickup recipe

Anyone resuming this work should:

1. Read `openspec/changes/engineering-app-phase-a/proposal.md`, `design.md`, and `specs/engineering-app/spec.md`.
2. Read this checkpoint doc.
3. Pick a screen from §"Outstanding work for next session" — prefer #1 (Engineering Board) since every other screen depends on tasks being browsable.
4. Open `ui/engineering/src/pages/<screen>.tsx`. Strip every `const X = [...]` literal that purports to be data.
5. Add the relevant hook from `src/data/`. Map response fields to the layout that's already there. Do not add fields that aren't in `TeamTaskData` etc.
6. Run `pnpm build` after each screen. Confirm a real goclaw instance shows the screen with real data before ticking the checkbox.

The foundation is intentionally honest — every hook, every type, every constant maps directly to existing goclaw structures. There's nothing speculative left to design; the remaining work is transcription.
