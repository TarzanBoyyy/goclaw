# Agent Engineering Workflow Integration Design

**Date:** 2026-05-18  
**Status:** Approved  
**Scope:** Phase 7 of the GoClaw Engineering Workflow Extension — agent participation in engineering subtask lifecycle via a dedicated `engineering_workflow` tool with human-in-the-loop gate enforcement.

---

## 1. Problem Statement

The GoClaw Engineering Workflow Extension (see `GOCLAW_ENGINEERING_WORKFLOW_EXTENSION_PLAN.md`) introduces engineering subtasks, documents, comments, and repo links as first-class entities. Phases 1–6 build the data model, services, HTTP API, and frontend UI.

Phase 7 answers: **how do GoClaw agents participate in this workflow?**

Requirements from the flow document:
- Agents prepare work (analysis, architecture, coding plan, documents)
- Humans approve important gates
- Agents cannot complete the parent task directly
- Parent task status is updated only by the internal aggregator
- No separate server, no curl, no external source of truth

---

## 2. Approach: Dedicated `engineering_workflow` Tool

Agents interact with the engineering layer exclusively through a new tool: `engineering_workflow`. This is separate from the existing `team_tasks` tool, which remains unchanged.

**Why a dedicated tool:**
- Clean separation — `team_tasks` handles generic task operations, `engineering_workflow` handles engineering-specific operations
- Permission enforcement is centralized in one place
- Easy to gate per edition
- No noise for non-engineering agents (tool only registered when `agent_type` is set)

**What agents cannot do through this tool:**
- Set `team_tasks.status` directly
- Complete another agent's subtask
- Approve a human gate
- Mark parent task as done in any way

---

## 3. Architecture

```
GoClaw Agent (PM / Architect / Developer / Reviewer / QA)
    │
    │  uses engineering_workflow tool
    │  (only registered when agents.other_config.agent_type is set)
    ▼
internal/tools/engineering_workflow_tool.go
    │  resolves agent_type from agents.other_config
    │  calls permissions.CheckPermission()
    ▼
internal/engineering/ services
    │  SubtaskService, DocumentService, CommentService, RepoLinkService
    ▼
EngineeringTaskStatusAggregator
    │  sole writer of team_tasks.status for engineering tasks
    ▼
team_tasks.status updated atomically
```

---

## 4. Tool Actions

**File:** `internal/tools/engineering_workflow_tool.go`  
**LLM-facing tool name:** `engineering_workflow`

| Action | Who can call | What it does |
|---|---|---|
| `get_context` | all agent types | Read current subtask state, documents, comments, repo links for a parent task. Used to orient on dispatch. |
| `update_subtask_status` | role-scoped | Transition own subtask to a new status. Agent type determines allowed subtasks and target statuses. Cannot set `COMPLETED` — that requires human approval. |
| `write_document` | role-scoped | Upsert a markdown document. `doc_type` must be in agent's allowed list. Content is full markdown string. Version increments on every save. |
| `add_comment` | all agent types | Add an engineering comment with `comment_type` (`AGENT_NOTE`, `CLARIFICATION`, `DECISION`, `REVIEW_COMMENT`, `QA_COMMENT`). |
| `add_repo_link` | `developer`, `admin` | Save a repo/branch/PR/commit link against a coding subtask. |
| `request_clarification` | all agent types | Atomic shorthand: sets own subtask to `NEED_CLARIFICATION` + adds `CLARIFICATION` comment in one call. |

---

## 5. Agent Type System

`agent_type` is stored in `agents.other_config` JSONB under key `"agent_type"`. This follows the existing pattern used for `tts_voice_id`, `v3_pipeline_enabled`, etc.

### 5.1 Type → Role Mapping

| `agent_type` | Role | Allowed subtask types |
|---|---|---|
| `pm` | PM Agent | `pm_analysis`, `planning` |
| `architect` | Architecture Agent | `architecture` |
| `developer` | Coding Agent | `implementation`, `backend_implementation`, `frontend_implementation` |
| `reviewer` | Review Agent | `review`, `code_review` |
| `qa` | QA Agent | `qa`, `qa_testing` |
| `admin` | System / admin | all |

### 5.2 Resolution

```go
// internal/tools/engineering_workflow_tool.go
agentID := store.AgentIDFromCtx(ctx)
agent, _ := store.GetAgent(ctx, agentID)
agentType, _ := agent.OtherConfig["agent_type"].(string)
// fallback: "admin" if not set
```

---

## 6. Permission Matrix

**File:** `internal/engineering/permissions.go`

| Agent Type | Allowed Subtask Types | Allowed Status Transitions | Editable Doc Types | Repo Links |
|---|---|---|---|---|
| `pm` | `pm_analysis`, `planning` | `DRAFT`, `NEED_CLARIFICATION`, `IN_PROGRESS`, `BLOCKED`, `CANCELLED` | `pm_analysis`, `full_description` | No |
| `architect` | `architecture` | `DRAFT`, `READY`, `IN_PROGRESS`, `NEED_CLARIFICATION`, `BLOCKED`, `CANCELLED` | `architecture_plan`, `architecture_package` | No |
| `developer` | `implementation`, `backend_implementation`, `frontend_implementation` | `READY`, `IN_PROGRESS`, `IN_REVIEW`, `BLOCKED`, `NEED_CLARIFICATION`, `CANCELLED` | `coding_plan`, `implementation_result` | Yes |
| `reviewer` | `review`, `code_review` | `IN_REVIEW`, `BLOCKED`, `CANCELLED` | `review_notes`, `review_result` | No |
| `qa` | `qa`, `qa_testing` | `QA_TESTING`, `IN_PROGRESS`, `BLOCKED`, `NEED_CLARIFICATION`, `CANCELLED` | `qa_report`, `qa_result` | No |
| `admin` | all | all | all | Yes |

**Critical rule:** `COMPLETED` is not in any agent's `AllowedToStatuses`. Only a `USER` actor (human via HTTP) can set a subtask to `COMPLETED`. This enforces all 7 human-in-the-loop gates.

---

## 7. Human Gate Enforcement

Gates are enforced through the subtask status model. The `COMPLETED` transition is restricted to `changed_by_type=USER`.

### 7.1 Gate Table

| Gate | Human UI action | System effect |
|---|---|---|
| Gate 1: Task confirmation | Human creates task + initializes workflow | `pm_analysis` subtask created and set to `READY` |
| Gate 2: PM scope approval | "Approve PM Scope" button | `pm_analysis` → `COMPLETED` (USER). Architecture subtask → `READY` in same tx. |
| Gate 3: Architecture approval | "Approve Architecture" button | `architecture` → `COMPLETED` (USER). Coding subtask → `READY`. |
| Gate 4: Coding plan approval | "Move to Review" button | Coding subtask → `IN_REVIEW`. Review subtask → `READY`. |
| Gate 5: Code review approval | "Approve Review" button | `code_review` → `COMPLETED` (USER). QA subtask → `READY`. |
| Gate 6: QA pass | "Pass QA" button | `qa_testing` → `COMPLETED` (USER). Aggregator runs → if all required COMPLETED, parent → `completed`. |
| Gate 7: Final completion | Aggregator | Parent task status set to `completed` only when all required subtasks are `COMPLETED`. |

### 7.2 Gate Advancement Logic

In `SubtaskService.ChangeStatus()`: when a subtask transitions to `COMPLETED` with `changed_by_type=USER`, the service finds the next subtask in `sort_order` sequence that is `DRAFT` with no incomplete blockers and transitions it to `READY` in the same transaction.

### 7.3 `changed_by_type` Audit Trail

Every row in `engineering_subtask_status_history` records who made the change:

| Value | Meaning |
|---|---|
| `USER` | Human via HTTP API (UI button) |
| `PM_AGENT` | PM agent via `engineering_workflow` tool |
| `ARCHITECTURE_AGENT` | Architect agent via tool |
| `CODING_AGENT` | Developer agent via tool |
| `REVIEW_AGENT` | Reviewer agent via tool |
| `QA_AGENT` | QA agent via tool |
| `SYSTEM_AGGREGATOR` | Internal aggregation logic |

---

## 8. System Prompt Injection

When an agent with `agent_type` set is dispatched to an engineering-enabled task, the system prompt gains an **Engineering Role** section.

**Wiring location:** `internal/agent/resolver_helpers.go` — `EngineeringRoleInjector`

**Injection conditions:**
1. Agent has `agent_type` in `other_config`
2. Dispatched task is engineering-enabled (`IsEngineeringEnabled` returns true)
3. Agent has an assigned subtask — resolution order:
   a. First: find subtask where `owner_agent_id = agentID`
   b. Fallback: find first `READY` subtask whose `subtask_type` is in the agent's `AllowedSubtaskTypes`
   c. If neither found: inject a generic "you are an engineering agent" notice without subtask-specific details

**Example (architect agent):**
```
## Your Engineering Role
You are acting as: ARCHITECT
Your assigned subtask: Architecture Design (READY)
Parent task: TSK-100 — Add markdown modal viewer

You may use the engineering_workflow tool to:
- get_context: read the full task context and PM Analysis document
- write_document: create or update the ARCHITECTURE_PACKAGE document (doc_type: architecture_package)
- update_subtask_status: move your subtask to IN_PROGRESS, NEED_CLARIFICATION, or BLOCKED
- add_comment: leave technical decision notes (comment_type: AGENT_NOTE or DECISION)
- request_clarification: ask for clarification (sets subtask to NEED_CLARIFICATION)

You may NOT:
- Complete your subtask directly (human approval required)
- Update other agents' subtasks
- Set the parent task status directly
When your work is ready for human review, set status to IN_PROGRESS and write your document.
The human will review and approve, which advances the workflow.
```

---

## 9. Tool Registration

```go
// internal/gateway/gateway_tools_wiring.go
// Only register for agents with agent_type set
if agentType, ok := agent.OtherConfig["agent_type"].(string); ok && agentType != "" {
    registry.Register(NewEngineeringWorkflowTool(engineeringServices, agentType))
}
```

Agents without `agent_type` do not see the tool.

---

## 10. Error Handling

```go
// internal/engineering/errors.go
var ErrUnauthorizedTransition = errors.New("agent type not authorized for this status transition")
var ErrInvalidTransition      = errors.New("invalid status transition")
var ErrSubtaskNotFound        = errors.New("engineering subtask not found")
var ErrParentTaskNotFound     = errors.New("parent task not found")
var ErrGateRequiresHuman      = errors.New("this transition requires human approval via the UI")
```

| Error | HTTP status |
|---|---|
| `ErrUnauthorizedTransition` | 403 |
| `ErrInvalidTransition` | 422 |
| `ErrGateRequiresHuman` | 422 |
| `ErrSubtaskNotFound` | 404 |
| `ErrParentTaskNotFound` | 404 |

---

## 11. Invariants

- No agent may directly set `team_tasks.status` for engineering-enabled tasks
- No agent may set a subtask to `COMPLETED` — only `USER` actor via HTTP
- No agent may advance another agent's subtask to `READY` or `COMPLETED`
- No agent may complete the parent task in any way
- Non-engineering tasks are completely unaffected by the `engineering_workflow` tool
- The `team_tasks` tool is unchanged — existing agents continue to work as before

---

## 12. Example End-to-End Agent Flow

```
Human creates TSK-100 "Add markdown modal viewer"
    ↓
POST /v1/tasks/TSK-100/engineering/init (task_type=frontend)
    → creates: pm_analysis(READY), architecture(DRAFT), frontend_implementation(DRAFT),
               code_review(DRAFT), qa_testing(DRAFT)
    ↓
PM agent dispatched to TSK-100
    → engineering_workflow(get_context) — reads task description
    → engineering_workflow(update_subtask_status, to_status=IN_PROGRESS)
    → engineering_workflow(write_document, doc_type=pm_analysis, content="...")
    → engineering_workflow(update_subtask_status, to_status=IN_PROGRESS) [signals ready for review]
    ↓
Human reads PM Analysis document in Engineering tab
    → clicks "Approve PM Scope"
    → pm_analysis → COMPLETED (USER), architecture → READY
    ↓
Architect agent dispatched to TSK-100
    → engineering_workflow(get_context) — reads pm_analysis document
    → engineering_workflow(update_subtask_status, to_status=IN_PROGRESS)
    → engineering_workflow(write_document, doc_type=architecture_package, content="...")
    ↓
Human reads Architecture Package in markdown modal
    → clicks "Approve Architecture"
    → architecture → COMPLETED (USER), frontend_implementation → READY
    ↓
Developer agent dispatched to TSK-100
    → engineering_workflow(get_context) — reads architecture_package
    → engineering_workflow(update_subtask_status, to_status=IN_PROGRESS)
    → engineering_workflow(write_document, doc_type=coding_plan, content="...")
    → engineering_workflow(add_repo_link, branch_name="feat/markdown-modal", ...)
    → engineering_workflow(update_subtask_status, to_status=IN_REVIEW)
    ↓
Human clicks "Move to Review"
    → frontend_implementation → IN_REVIEW, code_review → READY
    ↓
Human reviewer approves PR
    → clicks "Approve Review"
    → code_review → COMPLETED (USER), qa_testing → READY
    ↓
QA validates
    → clicks "Pass QA"
    → qa_testing → COMPLETED (USER)
    → Aggregator: all required subtasks COMPLETED → parent TSK-100 → completed
```

---

## 13. Files to Create / Modify

| File | Action | Purpose |
|---|---|---|
| `internal/tools/engineering_workflow_tool.go` | Create | New `engineering_workflow` tool with 6 actions |
| `internal/engineering/permissions.go` | Update | Full `AgentPermissions` map with all 5 types |
| `internal/engineering/errors.go` | Update | Add `ErrGateRequiresHuman` |
| `internal/engineering/subtask_service.go` | Update | Wire `changed_by_type`, gate advancement logic |
| `internal/agent/resolver_helpers.go` | Update | Add `EngineeringRoleInjector` |
| `internal/gateway/gateway_tools_wiring.go` | Update | Conditional tool registration by `agent_type` |
| `migrations/000062_engineering_workflow.up.sql` | Create | Add `changed_by_type` column to history table |

---

## 14. Acceptance Criteria

- [ ] `engineering_workflow` tool registered only for agents with `agent_type` in `other_config`
- [ ] `get_context` returns full subtask list, documents, comments, repo links
- [ ] `update_subtask_status` enforces agent type permission — wrong type returns 403
- [ ] `update_subtask_status` rejects `COMPLETED` from agent with `ErrGateRequiresHuman` (422)
- [ ] `write_document` enforces `doc_type` permission per agent type
- [ ] `add_repo_link` only callable by `developer` and `admin`
- [ ] `request_clarification` sets subtask to `NEED_CLARIFICATION` and adds comment atomically
- [ ] `changed_by_type` correctly recorded in history for every mutation
- [ ] Gate advancement: human approval (USER → `COMPLETED`) advances next `DRAFT` subtask to `READY` in same tx
- [ ] No agent can advance another agent's subtask
- [ ] No agent can set `team_tasks.status` directly
- [ ] Engineering Role section injected into system prompt when conditions met
- [ ] Agents without `agent_type` do not see the tool
- [ ] Non-engineering tasks completely unaffected
- [ ] `team_tasks` tool unchanged — existing agents unaffected
