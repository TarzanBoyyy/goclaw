## Why

The engineering workflow's value depends on AI agents being able to drive subtasks autonomously while humans retain approval authority at every gate. Today goclaw agents have access to `team_tasks` (the generic team tool) but no way to interact with the engineering subsystem — and there is no agent permission model preventing one agent from completing another's work, jumping gates, or directly mutating `team_tasks.status`.

This change ships **Approach A** from `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md` §11: a dedicated `engineering_workflow` tool with strict per-agent-type permissions, system prompt injection that tells each agent its role on the current task, and the human-gate enforcement that makes humans the only actor allowed to set subtasks `COMPLETED`. It also extends the agent type matrix to include `devops` so DevOps agents can own deploy subtasks without being granted blanket admin permissions.

## What Changes

- Add `internal/tools/engineering_workflow_tool.go` registering a single tool named `engineering_workflow` with 6 actions: `get_context`, `update_subtask_status`, `write_document`, `add_comment`, `add_repo_link`, `request_clarification`. No other actions.
- Resolve `agent_type` from `agents.other_config["agent_type"]`. Tool is registered per-agent only when `agent_type` is non-empty. Agents without `agent_type` do not see the tool.
- Finalize `internal/engineering/permissions.go` with the full `AgentPermissions` map per spec §11.4 covering `pm`, `architect`, `developer`, `reviewer`, `qa`, `admin`, plus a new `devops` entry: `AllowedSubtaskTypes: ["deploy"]`, `AllowedToStatuses: ["READY","IN_PROGRESS","BLOCKED","NEED_CLARIFICATION","CANCELLED"]`, `CanEditDocTypes: ["rollout_plan","release_note"]`, `CanAddRepoLinks: true`, `CanResolveBlocked: true`.
- Add gate advancement logic in `SubtaskService.ChangeStatus()`: when a subtask transitions to `COMPLETED` with `changed_by_type=USER`, the service finds the next `DRAFT` subtask in `sort_order` with no incomplete blockers and transitions it to `READY` in the same transaction.
- Add `EngineeringRoleInjector` in `internal/agent/resolver_helpers.go` that injects an "Engineering Role" section into the system prompt when (a) the agent has `agent_type` set, (b) the task is engineering-enabled, and (c) the agent has at least one assigned subtask (resolved via `owner_agent_id` or `subtask_type` permission match).
- Wire `changed_by_type` into `SubtaskService.ChangeStatus()`: derive from caller context (HTTP user → `USER`, agent tool call → mapped agent type → `PM_AGENT`/`ARCHITECTURE_AGENT`/`CODING_AGENT`/`REVIEW_AGENT`/`QA_AGENT`/`DEVOPS_AGENT`, internal aggregator → `SYSTEM_AGGREGATOR`).
- Add HTTP UI gate routes that wrap `SubtaskService.ChangeStatus()` with `changed_by_type=USER`: "Approve PM Scope", "Approve Architecture", "Move to Review", "Approve Review", "Pass QA", and (new) "Mark Deploy Complete".
- Reject every agent attempt to set a subtask to `COMPLETED` with `ErrGateRequiresHuman` (HTTP 422) regardless of agent type. `admin` is not a backdoor for completion — only `USER` actor via the UI gate route reaches `COMPLETED`.
- Add unit tests: each tool action × each agent type × allowed/forbidden combinations. Add unit tests for gate advancement (one subtask completed by USER advances the next). Add an integration test for the full agent flow: PM writes pm_analysis → human approves → architect dispatched → writes architecture_package → human approves → developer dispatched.
- Document the `agent_type` field in `agents.other_config` JSONB conventions in `docs/agent-identity-conventions.md`.
- **BREAKING**: none. Agents without `agent_type` see no tool change; existing handlers that don't inject `changed_by_type` continue to work (default `USER` via HTTP, `SYSTEM_AGGREGATOR` for internal calls).

## Capabilities

### New Capabilities

- `engineering-agent-tool`: Single `engineering_workflow` tool with 6 actions, conditionally registered per agent based on `agent_type` in `other_config`. Permission matrix enforces what each agent type can do.
- `engineering-human-gates`: HTTP UI gate routes that are the only call paths producing `changed_by_type=USER`. Agents physically cannot complete their own subtasks.
- `engineering-prompt-injection`: System prompt section explaining the agent's role, allowed actions, and explicit forbidden actions on every dispatched run.
- `engineering-devops-role`: New `devops` agent type with scoped subtask + doc permissions.

### Modified Capabilities

- `engineering-workflow-backend` — adds `changed_by_type` enforcement, gate advancement logic, and `devops` entry in the permission matrix. Behavioural extension only; existing requirements remain.

## Impact

- New: `internal/tools/engineering_workflow_tool.go`, prompt injector helpers in `internal/agent/`, additional unit + integration tests.
- Modified: `internal/engineering/permissions.go` (full matrix + devops), `internal/engineering/subtask_service.go` (gate advancement, `changed_by_type` plumbing), `internal/engineering/errors.go` (`ErrGateRequiresHuman`), `internal/gateway/gateway_tools_wiring.go` (conditional tool registration), `internal/http/engineering.go` (gate routes), `docs/agent-identity-conventions.md` (agent_type docs).
- Audit: every subtask status row gains a non-null `changed_by_type`; queries can filter agent vs human transitions for compliance.
- Loop-depth guard already in place from agent-hooks; no new infra needed.

## Dependencies

- Blocked by: `engineering-workflow-backend` (needs `engineering_subtask`, services, errors).
- Independent of: `engineering-workflow-frontend` (UI surfaces the gates but doesn't gate on them).
- Independent of: `engineering-workflow-data-migration` (gate behaviour applies regardless of backfill).
- Blocks: `engineering-integrations-github` and `engineering-integrations-drive` only loosely — those changes assume `add_repo_link` exists and the agent permission matrix is final.

## Out of Scope

- Subagent recursion-depth guards beyond what already exists in agent-hooks (M5).
- Auto-rollback on circuit-breaker trips (already covered by hook system C4 mitigation).
- Multi-step gate workflows (e.g. requiring 2 approvers). Single-approver model is sufficient for v1.
- Agent-type changes via UI; for now `agent_type` is set via direct DB write or admin CLI.
