## 1. Permission matrix finalisation

- [x] 1.1 Update `internal/engineering/permissions.go` `AgentPermissions` map with full entries for `pm`, `architect`, `developer`, `reviewer`, `qa`, `admin` per spec §11.4.
- [x] 1.2 Add `devops` entry: `AllowedSubtaskTypes: ["deploy"]`, `AllowedToStatuses: ["READY","IN_PROGRESS","BLOCKED","NEED_CLARIFICATION","CANCELLED"]`, `CanEditDocTypes: ["rollout_plan","release_note"]`, `CanAddRepoLinks: true`, `CanResolveBlocked: true`.
- [x] 1.3 Document the matrix in `internal/engineering/permissions.go` package comment.
- [x] 1.4 Unit tests: every agent_type × every action returns the correct allow/deny.

## 2. changed_by_type plumbing

- [x] 2.1 Add `changed_by_type` enum constants: `USER`, `PM_AGENT`, `ARCHITECTURE_AGENT`, `CODING_AGENT`, `REVIEW_AGENT`, `QA_AGENT`, `DEVOPS_AGENT`, `SYSTEM_AGGREGATOR`.
- [x] 2.2 Update `SubtaskService.ChangeStatus(ctx, ChangeStatusInput)` to require an explicit `ChangedByType` field on input. No defaulting.
- [x] 2.3 HTTP handlers under `/v1/tasks/:taskId/engineering/subtasks/:id/status` SHALL set `ChangedByType = USER`.
- [x] 2.4 Gate routes (Approve PM Scope, Approve Architecture, etc.) SHALL set `ChangedByType = USER` and use a fixed target status per gate.
- [x] 2.5 Tool action `update_subtask_status` SHALL map `agent_type` → corresponding `_AGENT` constant.
- [x] 2.6 Aggregator-only writes SHALL use `SYSTEM_AGGREGATOR`.

## 3. Reject COMPLETED from agents

- [x] 3.1 Add `ErrGateRequiresHuman` to `internal/engineering/errors.go` if not already present from backend change.
- [x] 3.2 In `SubtaskService.ChangeStatus`, return `ErrGateRequiresHuman` whenever `to == COMPLETED` and `ChangedByType != USER` — regardless of agent type, including `admin`.
- [x] 3.3 HTTP map `ErrGateRequiresHuman` → 422.
- [x] 3.4 Unit test: every non-USER actor attempting `to_status = COMPLETED` returns 422 / `ErrGateRequiresHuman`.

## 4. Gate advancement logic

- [x] 4.1 In `SubtaskService.ChangeStatus`, after a successful `USER → COMPLETED` transition, look up sibling subtasks ordered by `sort_order`.
- [x] 4.2 Find the first `DRAFT` subtask whose blockers (defined as preceding subtasks of any type) are all `COMPLETED` or `CANCELLED`.
- [x] 4.3 Transition that subtask to `READY` in the same transaction with `ChangedByType = SYSTEM_AGGREGATOR` and a synthetic `reason = "auto-advanced after {previous} completion"`.
- [x] 4.4 Aggregator runs once at the end covering both writes.
- [x] 4.5 Unit test: completing pm_analysis advances architecture; completing architecture advances coding; completing review advances qa; completing qa advances deploy.
- [x] 4.6 Unit test: if there is no next DRAFT subtask, no advance happens and the call still succeeds.

## 5. Engineering Role injector

- [x] 5.1 Add `EngineeringRoleInjector` in `internal/agent/resolver_helpers.go` (or a new file in `internal/agent/`).
- [x] 5.2 Trigger conditions: agent `other_config.agent_type` is non-empty AND task is engineering-enabled AND agent has at least one assigned subtask via `owner_agent_id` or `subtask_type` permission match.
- [x] 5.3 Section text per spec §11.6: agent role, assigned subtask + status, parent identifier + subject, allowed `engineering_workflow` actions, explicit "you may NOT" list including no self-completion, no cross-agent advancement, no parent status writes.
- [x] 5.4 Unit test: injector returns expected text for each agent_type.
- [x] 5.5 Unit test: injector returns empty string when any trigger condition is false.

## 6. engineering_workflow tool

- [x] 6.1 Create `internal/tools/engineering_workflow_tool.go` implementing `Tool` interface with name `engineering_workflow`.
- [x] 6.2 Action `get_context`: returns subtask list, documents, comments, repo links for parent task scoped by team/tenant access.
- [x] 6.3 Action `update_subtask_status`: validates agent_type via permissions, sets `ChangedByType = {AGENT_TYPE}_AGENT`, calls `SubtaskService.ChangeStatus`. Rejects `to_status = COMPLETED` with `ErrGateRequiresHuman` 422.
- [x] 6.4 Action `write_document`: validates `doc_type` is in `CanEditDocTypes` for caller's agent_type. Calls `DocumentService.Upsert`.
- [x] 6.5 Action `add_comment`: any agent_type. Calls `CommentService.Add` with `comment_type` from the caller (default `AGENT_NOTE`).
- [x] 6.6 Action `add_repo_link`: only allowed when `CanAddRepoLinks=true`. Calls `RepoLinkService.Add`.
- [x] 6.7 Action `request_clarification`: atomic — sets the caller's subtask to `NEED_CLARIFICATION` and adds a `CLARIFICATION` comment in one transaction.
- [x] 6.8 Tool registration in `internal/gateway/gateway_tools_wiring.go`: only register when `agent.OtherConfig["agent_type"]` is a non-empty string.
- [x] 6.9 Unit tests for each action: happy path, permission denial, `ErrGateRequiresHuman` for COMPLETED.

## 7. UI gate routes

- [x] 7.1 Add gate routes under `/v1/tasks/:taskId/engineering/gates/{gate_name}` for: `approve-pm-scope`, `approve-architecture`, `move-to-review`, `approve-review`, `pass-qa`, `mark-deploy-complete`.
- [x] 7.2 Each route sets the correct subtask to its terminal status with `ChangedByType = USER`.
- [x] 7.3 Auth: caller must have team write access; tenant scope enforced upstream.
- [x] 7.4 Map errors to HTTP per spec.

## 8. Docs

- [x] 8.1 Document `agent_type` field in `docs/agent-identity-conventions.md`. Allowed values: pm, architect, developer, reviewer, qa, devops, admin.
- [x] 8.2 Add a section to `docs/01-agent-loop.md` describing the Engineering Role injection and its trigger conditions.

## 9. Integration test

- [x] 9.1 Tag `integration` test: full happy-path flow.
  - Seed a fullstack task (template creates pm_analysis + architecture + backend + frontend + review + qa + deploy subtasks).
  - PM agent (`agent_type=pm`) calls `get_context`, then `write_document(pm_analysis)`, then `update_subtask_status(IN_PROGRESS)`. Assert no advance to next subtask yet.
  - Hit `POST /gates/approve-pm-scope`. Assert pm_analysis is `COMPLETED`, architecture is `READY`, parent status mirror is `WAITING_PM_ANALYSIS` → `ARCHITECTURE_PLANNING` (or whichever mapping applies after pm complete + arch ready).
  - Architect agent (`agent_type=architect`) writes architecture_package, sets IN_PROGRESS.
  - Hit `/gates/approve-architecture`. Assert architecture COMPLETED, both implementation subtasks READY.
  - Repeat for review → qa → deploy with appropriate agent calls + gate hits.
  - Final assert: all subtasks COMPLETED, parent task `completed`, history contains 7 USER-actor rows + N `_AGENT` rows.

## 10. Build verification

- [x] 10.1 `go build ./...`, `go build -tags sqliteonly ./...`, `go vet ./...`, `go fix ./...` clean.
- [x] 10.2 `make test` and integration suite pass.
