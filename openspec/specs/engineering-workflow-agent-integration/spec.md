## ADDED Requirements

### Requirement: engineering_workflow tool registration

The system SHALL register a tool named `engineering_workflow` for an agent if and only if `agents.other_config["agent_type"]` is a non-empty string. Agents without `agent_type` MUST NOT see the tool.

#### Scenario: Agent with agent_type sees tool
- **WHEN** the gateway resolves an agent with `other_config = {"agent_type": "pm"}`
- **THEN** the agent's tool registry includes `engineering_workflow`.

#### Scenario: Agent without agent_type does not see tool
- **WHEN** the gateway resolves an agent with `other_config` missing `agent_type` or set to an empty string
- **THEN** the agent's tool registry does not include `engineering_workflow`.

### Requirement: Tool actions are limited to six entries

The `engineering_workflow` tool SHALL expose exactly six actions: `get_context`, `update_subtask_status`, `write_document`, `add_comment`, `add_repo_link`, `request_clarification`. No other actions are exposed. The tool MUST NOT provide actions for setting parent task status, completing another agent's subtask, approving human gates, or invoking deploy.

#### Scenario: Unknown action rejected
- **WHEN** an agent invokes the tool with `action = "complete_parent_task"`
- **THEN** the tool returns an error and writes nothing.

### Requirement: Permission matrix per agent type

The system SHALL enforce per-`agent_type` permission rules covering `AllowedSubtaskTypes`, `AllowedToStatuses`, `CanEditDocTypes`, `CanAddRepoLinks`, `CanResolveBlocked`. Defined types are: `pm`, `architect`, `developer`, `reviewer`, `qa`, `devops`, `admin`. Enforcement happens server-side before any DB write.

#### Scenario: PM cannot edit architecture document
- **WHEN** an agent with `agent_type=pm` calls `write_document` with `doc_type=architecture_plan`
- **THEN** the call returns `ErrUnauthorizedTransition` (HTTP 403 if surfaced).

#### Scenario: DevOps owns deploy subtask
- **WHEN** an agent with `agent_type=devops` calls `update_subtask_status` on a subtask of `subtask_type=deploy`
- **THEN** the call succeeds within the allowed status set.

#### Scenario: DevOps cannot touch implementation subtasks
- **WHEN** an agent with `agent_type=devops` calls `update_subtask_status` on a subtask of `subtask_type=backend_implementation`
- **THEN** the call returns `ErrUnauthorizedTransition`.

### Requirement: COMPLETED is reachable only via human actor

The system SHALL reject any `update_subtask_status` call with `to_status = COMPLETED` whenever the actor is not `USER`. This applies to every agent type including `admin`.

#### Scenario: Admin agent attempts completion
- **WHEN** an agent with `agent_type=admin` calls `update_subtask_status(to_status=COMPLETED)`
- **THEN** the call returns `ErrGateRequiresHuman` (HTTP 422) and the subtask is unchanged.

#### Scenario: Human via UI completes subtask
- **WHEN** a human user invokes the `approve-pm-scope` gate route
- **THEN** the pm_analysis subtask transitions to `COMPLETED` with `changed_by_type = USER` and the gate advancement logic runs.

### Requirement: Gate advancement on USER completion

When a subtask transitions to `COMPLETED` with `changed_by_type = USER`, the system SHALL transition the next `DRAFT` subtask in `sort_order` (whose blockers are all `COMPLETED` or `CANCELLED`) to `READY` in the same transaction, with `changed_by_type = SYSTEM_AGGREGATOR`.

#### Scenario: PM approval advances architecture
- **WHEN** a human approves PM scope and pm_analysis transitions to COMPLETED
- **THEN** the architecture subtask becomes READY in the same transaction.

#### Scenario: No next DRAFT means no advance
- **WHEN** the last subtask transitions to COMPLETED
- **THEN** no advance occurs and the aggregator marks the parent task `completed`.

#### Scenario: Blocked next subtask is skipped
- **WHEN** the next subtask in `sort_order` has a blocker that is not yet COMPLETED
- **THEN** the gate advancement looks ahead for the first eligible subtask and advances it.

### Requirement: changed_by_type recorded on every history row

Every row in `engineering_subtask_status_history` SHALL have a non-null `changed_by_type` value from: `USER`, `PM_AGENT`, `ARCHITECTURE_AGENT`, `CODING_AGENT`, `REVIEW_AGENT`, `QA_AGENT`, `DEVOPS_AGENT`, `SYSTEM_AGGREGATOR`.

#### Scenario: Audit query separates humans from agents
- **WHEN** an auditor queries history with `WHERE changed_by_type = 'USER'`
- **THEN** only human-initiated transitions are returned.

### Requirement: Engineering Role injected into system prompt

The agent loop SHALL inject an "Engineering Role" section into the system prompt when (a) the agent has a non-empty `agent_type`, (b) the dispatched task is engineering-enabled, and (c) the agent has an assigned subtask resolved via `owner_agent_id` or by `subtask_type` permission match.

The injected section SHALL include: agent role label, assigned subtask title and status, parent task identifier and subject, the list of allowed `engineering_workflow` actions, and an explicit "you may NOT" list covering self-completion, cross-agent subtask advancement, and direct `team_tasks.status` writes.

#### Scenario: Architect dispatched to engineering task
- **WHEN** an architect agent is dispatched to a task with an architecture subtask in READY
- **THEN** the system prompt contains an "Engineering Role" section starting `You are acting as: ARCHITECT` and listing allowed actions.

#### Scenario: Non-engineering task does not inject section
- **WHEN** any agent is dispatched to a task with no engineering subtasks
- **THEN** the system prompt does not contain an "Engineering Role" section.

### Requirement: UI gate routes are USER-actor entry points

The HTTP API SHALL expose routes for human approval gates: `approve-pm-scope`, `approve-architecture`, `move-to-review`, `approve-review`, `pass-qa`, `mark-deploy-complete`. Each route invokes `SubtaskService.ChangeStatus` with the appropriate target subtask + status and `changed_by_type = USER`.

#### Scenario: Approve PM Scope completes pm_analysis
- **WHEN** a human user with team write access calls `POST /v1/tasks/:taskId/engineering/gates/approve-pm-scope`
- **THEN** the pm_analysis subtask transitions to COMPLETED, architecture subtask transitions to READY, and a `team.task.updated` event fires.

#### Scenario: Mark Deploy Complete finalises deploy
- **WHEN** a human user calls `POST /v1/tasks/:taskId/engineering/gates/mark-deploy-complete`
- **THEN** the deploy subtask transitions to COMPLETED and the aggregator marks the parent task `completed`.

### Requirement: DevOps agent type

The system SHALL recognise `agent_type=devops` with permissions: subtask types `deploy`, target statuses `READY|IN_PROGRESS|BLOCKED|NEED_CLARIFICATION|CANCELLED`, document types `rollout_plan|release_note`, repo link creation allowed, blocked-resolution allowed.

#### Scenario: DevOps writes rollout plan
- **WHEN** a devops agent calls `write_document(doc_type=rollout_plan)`
- **THEN** the call succeeds and the document is upserted.

#### Scenario: DevOps cannot write coding plan
- **WHEN** a devops agent calls `write_document(doc_type=coding_plan)`
- **THEN** the call returns `ErrUnauthorizedTransition`.
