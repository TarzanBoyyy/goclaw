import type {
  EngineeringActivity,
  EngineeringBoardResult,
  EngineeringComment,
  EngineeringCommentsResult,
  EngineeringDocument,
  EngineeringDocumentsResult,
  EngineeringGate,
  EngineeringListResult,
  EngineeringParentTask,
  EngineeringProgressSnapshot,
  EngineeringRepoLink,
  EngineeringRepoLinksResult,
  EngineeringSubtask,
  EngineeringSubtaskStatus,
  EngineeringTaskWorkspace,
  KanbanFilter,
} from "@/types/engineering";
import type {
  DriveDocumentSummary,
  GitRepositorySummary,
  IntegrationOverview,
  OAuthConnectionState,
  PullRequestSummary,
} from "@/types/integrations";

export const USE_ENGINEERING_MOCKS = true;

const now = new Date("2026-05-21T10:15:00.000Z");

const parentTasks: EngineeringParentTask[] = [
  {
    id: "task-wf-108",
    identifier: "WF-108",
    subject: "Workflow engine orchestrator",
    description:
      "Build a dedicated engineering workflow orchestration layer that can coordinate PM, architecture, implementation, review, QA, and release work without coupling to the main task detail UI.",
    acceptanceCriteria: [
      "Standalone /engineering workspace ships inside the web app.",
      "Subtask lifecycle is visible and auditable end to end.",
      "Human gates are explicit and cannot be bypassed by agent roles.",
      "GitHub and Drive integration health is visible from the engineering workspace.",
    ],
    currentWorkflowStage: "Implementation",
    projectName: "Workflow Extension",
    projectInitiative: "Platform Initiative",
    ownerDisplayName: "Jane C.",
    ownerAvatar: "JC",
    priority: "High",
    status: "IN_PROGRESS",
    progressPercent: 64,
    blockedDependencies: ["QA error-state coverage", "GitHub review webhook parity"],
    relatedSubtasks: ["ENG-241", "ENG-243", "ENG-246"],
  },
  {
    id: "task-wf-104",
    identifier: "WF-104",
    subject: "Workflow engine",
    description: "Stabilize engine lifecycle, routing, and approval orchestration.",
    acceptanceCriteria: ["Rollup status is correct", "Human gates are enforced"],
    currentWorkflowStage: "Review",
    projectName: "Workflow Extension",
    projectInitiative: "Platform Initiative",
    ownerDisplayName: "Alex Chen",
    ownerAvatar: "AC",
    priority: "High",
    status: "IN_REVIEW",
    progressPercent: 78,
    blockedDependencies: [],
    relatedSubtasks: ["ENG-230"],
  },
];

let subtasks: EngineeringSubtask[] = [
  makeSubtask("ENG-241", "Frontend implementation", "Build standalone /engineering shell", "IN_PROGRESS", "task-wf-108", "Frontend Systems", "🚧", 1, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P0",
  }),
  makeSubtask("ENG-242", "Architecture", "Define interaction boundaries and router split", "COMPLETED", "task-wf-108", "Arch Review", "🏛", 2, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P1",
  }),
  makeSubtask("ENG-243", "Backend implementation", "Expose task engineering summary endpoint", "READY", "task-wf-108", "Backend Services", "🧩", 3, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P0",
  }),
  makeSubtask("ENG-244", "Review", "Audit human gate transitions", "IN_REVIEW", "task-wf-108", "Review Ops", "🕵️", 4, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P2",
  }),
  makeSubtask("ENG-245", "QA testing", "Write E2E coverage for status rails", "QA_TESTING", "task-wf-108", "Quality Team", "🧪", 5, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P1",
  }),
  makeSubtask("ENG-246", "Custom", "Clarify activity feed metadata shape", "NEED_CLARIFICATION", "task-wf-108", "PM Agent", "❓", 6, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P2",
  }),
  makeSubtask("ENG-247", "Frontend implementation", "Design empty and degraded integration states", "BLOCKED", "task-wf-108", "Design Systems", "🧱", 7, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P1",
    blockedReason: "Waiting on final Drive iframe permissions contract",
  }),
  makeSubtask("ENG-248", "Deploy", "Prepare rollout checklist and release notes", "DRAFT", "task-wf-108", "Release Ops", "🚀", 8, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P3",
  }),
  makeSubtask("ENG-249", "Backend implementation", "Retire embedded engineering tab fetches", "CANCELLED", "task-wf-108", "Backend Services", "🧩", 9, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P3",
  }),
  makeSubtask("ENG-250", "Deploy", "Define rollout plan and feature flags", "DRAFT", "task-wf-108", "Release Ops", "🚀", 10, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P2",
  }),
  makeSubtask("ENG-251", "Review", "Questions on audit-log retention window", "NEED_CLARIFICATION", "task-wf-108", "Review Ops", "🕵️", 11, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P2",
  }),
  makeSubtask("ENG-252", "Backend implementation", "Add unit tests for workflow templates", "READY", "task-wf-108", "Backend Services", "🧩", 12, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P1",
  }),
  makeSubtask("ENG-253", "Backend implementation", "Add API rate limiting for workflow executor", "READY", "task-wf-108", "Backend Services", "🧩", 13, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P1",
  }),
  makeSubtask("ENG-254", "Frontend implementation", "Implement retry and backoff logic", "IN_PROGRESS", "task-wf-108", "Frontend Systems", "🚧", 14, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P0",
  }),
  makeSubtask("ENG-255", "Frontend implementation", "Emit execution metrics and empty states", "IN_PROGRESS", "task-wf-108", "Frontend Systems", "🚧", 15, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P1",
  }),
  makeSubtask("ENG-256", "Review", "PR: add workflow state transitions", "IN_REVIEW", "task-wf-108", "Review Ops", "🕵️", 16, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P1",
  }),
  makeSubtask("ENG-257", "Review", "PR: logging and tracing improvements", "IN_REVIEW", "task-wf-108", "Review Ops", "🕵️", 17, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P2",
  }),
  makeSubtask("ENG-258", "QA testing", "Performance test executor throughput", "QA_TESTING", "task-wf-108", "Quality Team", "🧪", 18, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P1",
  }),
  makeSubtask("ENG-259", "QA testing", "Security scan on workflow endpoints", "QA_TESTING", "task-wf-108", "Quality Team", "🧪", 19, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P1",
  }),
  makeSubtask("ENG-260", "Backend implementation", "Waiting on secrets management access", "BLOCKED", "task-wf-108", "Backend Services", "🧩", 20, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P0",
    blockedReason: "Blocked by SEC-442 vault access approval",
  }),
  makeSubtask("ENG-261", "Frontend implementation", "Review error-state copy and docs", "BLOCKED", "task-wf-108", "Design Systems", "🧱", 21, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P2",
    blockedReason: "Blocked by design copy review from PM.",
  }),
  makeSubtask("ENG-262", "Architecture", "Add health check endpoints", "COMPLETED", "task-wf-108", "Arch Review", "🏛", 22, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P2",
  }),
  makeSubtask("ENG-263", "Backend implementation", "Dockerize executor service", "COMPLETED", "task-wf-108", "Backend Services", "🧩", 23, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P2",
  }),
  makeSubtask("ENG-264", "Architecture", "Finalize workflow schema v1", "COMPLETED", "task-wf-108", "Arch Review", "🏛", 24, {
    parentIdentifier: "WF-108",
    parentSubject: "Workflow engine orchestrator",
    priority: "P2",
  }),
  makeSubtask("ENG-230", "Review", "Verify aggregator math", "COMPLETED", "task-wf-104", "Review Ops", "🕵️", 10, {
    parentIdentifier: "WF-104",
    parentSubject: "Workflow engine",
    priority: "P2",
  }),
];

let documents: EngineeringDocument[] = [
  makeDocument("doc-1", "task-wf-108", "pm_analysis", "PM Analysis", "# PM Analysis\n\nScope the new engineering workspace and isolate it from the existing team board."),
  makeDocument("doc-2", "task-wf-108", "architecture_plan", "Architecture Plan", "# Architecture Plan\n\n- Standalone route shell\n- Dedicated router\n- Mock-backed API adapter\n- Preserve existing GoClaw task detail"),
  makeDocument("doc-3", "task-wf-108", "coding_plan", "Coding Plan", "# Coding Plan\n\nImplement the board shell first, then task detail, then integrations and settings."),
  makeDocument("doc-4", "task-wf-108", "review_notes", "Review Notes", "# Review Notes\n\nHuman gates must remain explicit and only user-confirmable."),
  makeDocument("doc-5", "task-wf-108", "qa_report", "QA Report", "# QA Report\n\nDrive viewer stale-state remains unverified on production tokens."),
  makeDocument("doc-6", "task-wf-108", "drive", "Engineering PRD", "# Drive Mirror\n\nExternal Drive document synced for stakeholder edits."),
];

let repoLinks: EngineeringRepoLink[] = [
  {
    id: "rl-1",
    parentTaskId: "task-wf-108",
    subtaskId: "ENG-241",
    repoUrl: "https://github.com/TarzanBoyyy/goclaw",
    repoName: "TarzanBoyyy/goclaw",
    branchName: "feat/engineering-app-phase-a",
    pullRequestUrl: "https://github.com/TarzanBoyyy/goclaw/pull/421",
    pullRequestNumber: "421",
    commitSha: "233c8876",
    linkType: "pr",
    isPrimary: true,
    createdAt: isoMinutesAgo(240),
    updatedAt: isoMinutesAgo(28),
  },
  {
    id: "rl-2",
    parentTaskId: "task-wf-108",
    subtaskId: "ENG-243",
    repoUrl: "https://github.com/TarzanBoyyy/goclaw",
    repoName: "TarzanBoyyy/goclaw",
    branchName: "feat/engineering-api-summary",
    linkType: "branch",
    isPrimary: false,
    createdAt: isoMinutesAgo(360),
    updatedAt: isoMinutesAgo(75),
  },
];

const gates: EngineeringGate[] = [
  makeGate("gate-1", "Approve PM Scope", "READY", "IN_PROGRESS", "Architecture becomes READY"),
  makeGate("gate-2", "Approve Architecture", "IN_REVIEW", "COMPLETED", "Backend Implementation becomes READY"),
  makeGate("gate-3", "Move to Review", "IN_PROGRESS", "IN_REVIEW", "Review stage becomes active"),
  makeGate("gate-4", "Approve Review", "IN_REVIEW", "COMPLETED", "QA Testing becomes READY"),
  makeGate("gate-5", "Pass QA", "QA_TESTING", "COMPLETED", "Rollout Plan becomes READY"),
  makeGate("gate-6", "Block Task", "IN_PROGRESS", "BLOCKED", "Parent status may drop to blocked"),
];

const repositories: GitRepositorySummary[] = [
  {
    id: "repo-1",
    name: "goclaw",
    owner: "TarzanBoyyy",
    defaultBranch: "main",
    branchHealth: "2 stale branches, 1 active release branch",
    lastCommitMessage: "chore(ui): revert all frontend changes — keep backend only",
    lastCommitAt: isoMinutesAgo(28),
    pullRequestCount: 4,
    ciState: "passing",
  },
  {
    id: "repo-2",
    name: "goclaw-docs",
    owner: "TarzanBoyyy",
    defaultBranch: "main",
    branchHealth: "Stable",
    lastCommitMessage: "docs: archive engineering app phase a decisions",
    lastCommitAt: isoMinutesAgo(120),
    pullRequestCount: 1,
    ciState: "pending",
  },
];

const pullRequests: PullRequestSummary[] = [
  {
    id: "pr-421",
    repository: "goclaw",
    number: 421,
    title: "Standalone engineering workspace shell",
    author: "alexchen",
    reviewers: ["janec", "review-bot"],
    status: "open",
    ciState: "passing",
    changedFiles: 27,
    additions: 1860,
    deletions: 143,
    updatedAt: isoMinutesAgo(28),
    url: "https://github.com/TarzanBoyyy/goclaw/pull/421",
  },
  {
    id: "pr-418",
    repository: "goclaw",
    number: 418,
    title: "Engineering activity enrichment API",
    author: "backend-systems",
    reviewers: ["review-bot"],
    status: "changes_requested",
    ciState: "failing",
    changedFiles: 13,
    additions: 640,
    deletions: 41,
    updatedAt: isoMinutesAgo(94),
    url: "https://github.com/TarzanBoyyy/goclaw/pull/418",
  },
];

const driveDocuments: DriveDocumentSummary[] = [
  {
    id: "drive-1",
    title: "Engineering Workflow PRD",
    ownerEmail: "alex.chen@goclaw.dev",
    mimeType: "application/vnd.google-apps.document",
    driveFileId: "1GoClawPrdAbc",
    syncStatus: "connected",
    driveModifiedAt: isoMinutesAgo(42),
    lastSyncedAt: isoMinutesAgo(20),
    indexed: true,
    url: "https://docs.google.com/document/d/1GoClawPrdAbc/edit",
  },
  {
    id: "drive-2",
    title: "QA Regression Matrix",
    ownerEmail: "qa@goclaw.dev",
    mimeType: "application/vnd.google-apps.spreadsheet",
    driveFileId: "1GoClawQaXyz",
    syncStatus: "stale",
    driveModifiedAt: isoMinutesAgo(18),
    lastSyncedAt: isoMinutesAgo(120),
    indexed: false,
    url: "https://docs.google.com/spreadsheets/d/1GoClawQaXyz/edit",
    syncError: "Last sync exceeded stale threshold after token refresh retry.",
  },
];

const oauthConnections: OAuthConnectionState[] = [
  {
    provider: "github",
    connected: true,
    accountLabel: "alexchen@goclaw.dev",
    lastValidatedAt: isoMinutesAgo(12),
  },
  {
    provider: "google",
    connected: true,
    accountLabel: "alex.chen@goclaw.dev",
    lastValidatedAt: isoMinutesAgo(24),
  },
];

let comments: EngineeringComment[] = [
  makeComment("c-1", "task-wf-108", "ENG-241", "GENERAL", "Sidebar/nav split is ready for implementation.", "Alex Chen", "USER", 61),
  makeComment("c-2", "task-wf-108", "ENG-246", "CLARIFICATION", "Need confirmation on the exact metadata payload for activity entries.", "PM Agent", "PM_AGENT", 74),
  makeComment("c-3", "task-wf-108", "ENG-244", "REVIEW_COMMENT", "Gate approval copy should explain that parent status is derived.", "Review Agent", "REVIEW_AGENT", 98),
  makeComment("c-4", "task-wf-108", "ENG-245", "QA_COMMENT", "Tablet breakpoint still needs a full regression pass.", "QA Agent", "QA_AGENT", 120),
];

let activity: EngineeringActivity[] = [
  makeActivity("a-1", "CODING_AGENT", "Coding Agent changed implementation READY -> IN_PROGRESS", "task-wf-108", "ENG-241", 10, {
    fromStatus: "READY",
    toStatus: "IN_PROGRESS",
  }),
  makeActivity("a-2", "USER", "User approved architecture and released frontend implementation", "task-wf-108", "ENG-242", 24, {
    fromStatus: "IN_REVIEW",
    toStatus: "COMPLETED",
  }),
  makeActivity("a-3", "SYSTEM_AGGREGATOR", "Aggregator recalculated parent progress to 64%", "task-wf-108", undefined, 39),
  makeActivity("a-4", "QA_AGENT", "QA requested clarification on tablet collapse behavior", "task-wf-108", "ENG-245", 57),
  makeActivity("a-5", "ARCHITECTURE_AGENT", "Architecture package updated", "task-wf-108", "ENG-242", 81),
  makeActivity("a-6", "CODING_AGENT", "PR link attached for /engineering shell", "task-wf-108", "ENG-241", 102),
];

export function listBoard(filter: KanbanFilter = {}): EngineeringBoardResult {
  const rows = filterSubtasks(enrichSubtasks(subtasks), filter);
  return { subtasks: rows, count: rows.length };
}

export function listGlobalSubtasks(parentTaskId?: string): EngineeringListResult {
  const rows = parentTaskId ? enrichSubtasks(subtasks.filter((item) => item.parentTaskId === parentTaskId)) : enrichSubtasks(subtasks.slice());
  return { subtasks: rows, count: rows.length };
}

export function getTaskWorkspace(taskId: string): EngineeringTaskWorkspace {
  const parentTask = parentTasks.find((task) => task.id === taskId) ?? parentTasks[0]!;
  const taskSubtasks = enrichSubtasks(subtasks.filter((item) => item.parentTaskId === parentTask.id));
  return {
    parentTask,
    subtasks: taskSubtasks,
    documents: documents.filter((item) => item.parentTaskId === parentTask.id),
    comments: comments.filter((item) => item.parentTaskId === parentTask.id),
    repoLinks: repoLinks.filter((item) => item.parentTaskId === parentTask.id),
    activity: activity.filter((item) => item.parentTaskId === parentTask.id),
    progress: getProgress(parentTask.id),
    gates,
  };
}

export function createSubtask(taskId: string, input: Partial<EngineeringSubtask>): EngineeringSubtask {
  const newSubtask = makeSubtask(
    input.id ?? `ENG-${250 + subtasks.length}`,
    input.subtaskType?.toString() ?? "Custom",
    input.title ?? "New engineering subtask",
    (input.status as EngineeringSubtaskStatus) ?? "DRAFT",
    taskId,
    input.ownerDisplayName ?? "Unassigned",
    input.ownerEmoji ?? "•",
    subtasks.length + 1,
    {
      priority: input.priority ?? "P2",
      blockedReason: input.blockedReason,
      parentIdentifier: parentTasks.find((task) => task.id === taskId)?.identifier ?? "WF-000",
      parentSubject: parentTasks.find((task) => task.id === taskId)?.subject ?? "Engineering workflow",
      subtaskType: input.subtaskType?.toString(),
    },
  );
  subtasks = [newSubtask, ...subtasks];
  activity = [
    makeActivity(`a-${activity.length + 1}`, "USER", `Created subtask ${newSubtask.id}`, taskId, newSubtask.id, 6),
    ...activity,
  ];
  return newSubtask;
}

export function updateSubtask(taskId: string, subtaskId: string, input: Partial<EngineeringSubtask>): EngineeringSubtask {
  let updated = subtasks.find((item) => item.id === subtaskId && item.parentTaskId === taskId);
  if (!updated) {
    updated = createSubtask(taskId, { id: subtaskId, ...input });
    return updated;
  }
  subtasks = subtasks.map((item) =>
    item.id === subtaskId && item.parentTaskId === taskId
      ? { ...item, ...input, updatedAt: now.toISOString() }
      : item,
  );
  return subtasks.find((item) => item.id === subtaskId && item.parentTaskId === taskId)!;
}

export function changeSubtaskStatus(taskId: string, subtaskId: string, toStatus: string, reason?: string): EngineeringSubtask {
  const current = subtasks.find((item) => item.id === subtaskId && item.parentTaskId === taskId);
  const next = updateSubtask(taskId, subtaskId, {
    status: toStatus as EngineeringSubtaskStatus,
    blockedReason: toStatus === "BLOCKED" ? reason ?? current?.blockedReason : current?.blockedReason,
  });
  activity = [
    makeActivity(
      `a-${activity.length + 1}`,
      "USER",
      `Status changed ${current?.status ?? "DRAFT"} -> ${toStatus}`,
      taskId,
      subtaskId,
      8,
      { fromStatus: current?.status, toStatus: toStatus as EngineeringSubtaskStatus, reason },
    ),
    ...activity,
  ];
  return next;
}

export function listDocuments(taskId: string): EngineeringDocumentsResult {
  const rows = documents.filter((item) => item.parentTaskId === taskId);
  return { documents: rows, count: rows.length };
}

export function upsertDocument(
  taskId: string,
  input: Pick<EngineeringDocument, "docType" | "title" | "contentMarkdown">,
): EngineeringDocument {
  const existing = documents.find((item) => item.parentTaskId === taskId && item.docType === input.docType);
  if (existing) {
    const updated = {
      ...existing,
      title: input.title,
      contentMarkdown: input.contentMarkdown,
      version: existing.version + 1,
      updatedAt: now.toISOString(),
    };
    documents = documents.map((item) => (item.id === existing.id ? updated : item));
    return updated;
  }
  const created = makeDocument(`doc-${documents.length + 1}`, taskId, input.docType, input.title, input.contentMarkdown);
  documents = [created, ...documents];
  return created;
}

export function listComments(taskId: string): EngineeringCommentsResult {
  const rows = comments.filter((item) => item.parentTaskId === taskId);
  return { comments: rows, count: rows.length };
}

export function addComment(
  taskId: string,
  input: Pick<EngineeringComment, "body"> & Partial<Pick<EngineeringComment, "subtaskId" | "commentType">>,
): EngineeringComment {
  const created = makeComment(
    `c-${comments.length + 1}`,
    taskId,
    input.subtaskId,
    input.commentType ?? "GENERAL",
    input.body,
    "Alex Chen",
    "USER",
    12,
  );
  comments = [created, ...comments];
  return created;
}

export function listRepoLinks(taskId: string): EngineeringRepoLinksResult {
  const rows = repoLinks.filter((item) => item.parentTaskId === taskId);
  return { repoLinks: rows, count: rows.length };
}

export function addRepoLink(taskId: string, input: Partial<EngineeringRepoLink>): EngineeringRepoLink {
  const created: EngineeringRepoLink = {
    id: `rl-${repoLinks.length + 1}`,
    parentTaskId: taskId,
    subtaskId: input.subtaskId,
    repoUrl: input.repoUrl ?? "https://github.com/TarzanBoyyy/goclaw",
    repoName: input.repoName ?? "TarzanBoyyy/goclaw",
    branchName: input.branchName,
    pullRequestUrl: input.pullRequestUrl,
    pullRequestNumber: input.pullRequestNumber,
    commitSha: input.commitSha,
    linkType: input.linkType ?? "repo",
    isPrimary: Boolean(input.isPrimary),
    createdAt: now.toISOString(),
    updatedAt: now.toISOString(),
  };
  repoLinks = [created, ...repoLinks];
  return created;
}

export function updateRepoLink(taskId: string, repoLinkId: string, input: Partial<EngineeringRepoLink>): EngineeringRepoLink {
  repoLinks = repoLinks.map((item) =>
    item.parentTaskId === taskId && item.id === repoLinkId
      ? { ...item, ...input, updatedAt: now.toISOString() }
      : item,
  );
  return repoLinks.find((item) => item.parentTaskId === taskId && item.id === repoLinkId)!;
}

export function getProgress(taskId: string): EngineeringProgressSnapshot {
  const taskSubtasks = subtasks.filter((item) => item.parentTaskId === taskId);
  const completed = taskSubtasks.filter((item) => item.status === "COMPLETED").length;
  const inReview = taskSubtasks.filter((item) => item.status === "IN_REVIEW").length;
  const blocked = taskSubtasks.filter((item) => item.status === "BLOCKED").length;
  return {
    id: `progress-${taskId}`,
    parentTaskId: taskId,
    progressPercent: Math.round((completed / Math.max(taskSubtasks.length, 1)) * 100) || parentTasks.find((task) => task.id === taskId)?.progressPercent || 0,
    progressStep: parentTasks.find((task) => task.id === taskId)?.currentWorkflowStage ?? "Implementation",
    openSubtasks: taskSubtasks.length - completed,
    completedSubtasks: completed,
    blockedSubtasks: blocked,
    inReviewSubtasks: inReview,
    capturedAt: now.toISOString(),
  };
}

export function listActivity(parentTaskId?: string) {
  const rows = parentTaskId ? activity.filter((item) => item.parentTaskId === parentTaskId) : activity.slice();
  return { activity: rows, count: rows.length };
}

export function getIntegrationOverview(): IntegrationOverview {
  return {
    systemHealth: "healthy",
    githubStatus: "healthy",
    driveStatus: "warning",
    repositories,
    pullRequests,
    driveDocuments,
    recentSyncActivity: [
      "GitHub PR enrichment refreshed 5 minutes ago",
      "Drive token validated 12 minutes ago",
      "QA matrix marked stale after refresh retry timeout",
    ],
    analytics: [
      { label: "Connected repositories", value: "2" },
      { label: "Open pull requests", value: "4", tone: "warning" },
      { label: "Drive documents indexed", value: "17", tone: "success" },
      { label: "System health", value: "Nominal", tone: "success" },
    ],
    securityNotes: [
      "GitHub PAT scoped to repository metadata and PR read access.",
      "Drive sync uses tenant-scoped OAuth tokens with refresh rotation.",
    ],
  };
}

export function getOAuthConnections(): OAuthConnectionState[] {
  return oauthConnections;
}

export function refreshRepoLink(repoLinkId: string): { status: string } {
  const current = repoLinks.find((item) => item.id === repoLinkId);
  if (current) {
    current.updatedAt = now.toISOString();
  }
  return { status: "refreshed" };
}

export function refreshDocument(documentId: string): { status: string } {
  const current = documents.find((item) => item.id === documentId);
  if (current) {
    current.updatedAt = now.toISOString();
  }
  return { status: "refreshed" };
}

function filterSubtasks(rows: EngineeringSubtask[], filter: KanbanFilter): EngineeringSubtask[] {
  return rows.filter((item) => {
    if (filter.teamId && item.teamId !== filter.teamId) return false;
    if (filter.status && item.status !== filter.status) return false;
    if (filter.subtaskType && item.subtaskType !== filter.subtaskType) return false;
    if (filter.ownerAgentId && item.ownerAgentId !== filter.ownerAgentId) return false;
    if (filter.blocked && item.status !== "BLOCKED") return false;
    if (filter.hasPR && !(item.repoLinks ?? []).some((link) => link.linkType === "pr")) return false;
    if (filter.search) {
      const haystack = [item.id, item.title, item.parentTask?.identifier, item.parentTask?.subject, item.ownerDisplayName]
        .filter(Boolean)
        .join(" ")
        .toLowerCase();
      if (!haystack.includes(filter.search.toLowerCase())) return false;
    }
    return true;
  });
}

function enrichSubtasks(rows: EngineeringSubtask[]): EngineeringSubtask[] {
  return rows.map((item) => ({
    ...item,
    repoLinks: repoLinks.filter((link) => link.subtaskId === item.id),
  }));
}

function makeSubtask(
  id: string,
  subtaskTypeLabel: string,
  title: string,
  status: EngineeringSubtaskStatus,
  parentTaskId: string,
  ownerDisplayName: string,
  ownerEmoji: string,
  sortOrder: number,
  extras: {
    parentIdentifier: string;
    parentSubject: string;
    priority?: string;
    blockedReason?: string;
    subtaskType?: string;
  },
): EngineeringSubtask {
  return {
    id,
    parentTaskId,
    tenantId: "tenant-1",
    teamId: "team-platform",
    subtaskType: extras.subtaskType ?? subtaskTypeLabel.toLowerCase().replace(/\s+/g, "_"),
    title,
    status,
    sortOrder,
    priority: extras.priority,
    blockedReason: extras.blockedReason,
    createdAt: isoMinutesAgo(sortOrder * 120),
    updatedAt: isoMinutesAgo(sortOrder * 18),
    ownerDisplayName,
    ownerEmoji,
    ownerAgentId: ownerDisplayName.toLowerCase().replace(/\s+/g, "-"),
    parentTask: {
      id: parentTaskId,
      identifier: extras.parentIdentifier,
      subject: extras.parentSubject,
      team_id: "team-platform",
    },
    repoLinks: [],
  };
}

function makeDocument(
  id: string,
  parentTaskId: string,
  docType: string,
  title: string,
  contentMarkdown: string,
): EngineeringDocument {
  return {
    id,
    parentTaskId,
    tenantId: "tenant-1",
    teamId: "team-platform",
    docType,
    title,
    contentMarkdown,
    version: 1,
    isActive: true,
    createdAt: isoMinutesAgo(480),
    updatedAt: isoMinutesAgo(40),
  };
}

function makeComment(
  id: string,
  parentTaskId: string,
  subtaskId: string | undefined,
  commentType: string,
  body: string,
  authorDisplayName: string,
  actorType: EngineeringComment["actorType"],
  minutesAgo: number,
): EngineeringComment {
  return {
    id,
    parentTaskId,
    subtaskId,
    tenantId: "tenant-1",
    teamId: "team-platform",
    commentType,
    body,
    authorDisplayName,
    actorType,
    createdAt: isoMinutesAgo(minutesAgo),
    updatedAt: isoMinutesAgo(minutesAgo),
  };
}

function makeActivity(
  id: string,
  actorType: EngineeringActivity["actorType"],
  summary: string,
  parentTaskId: string,
  subtaskId?: string,
  minutesAgo?: number,
  extras?: {
    fromStatus?: EngineeringSubtaskStatus;
    toStatus?: EngineeringSubtaskStatus;
    reason?: string;
  },
): EngineeringActivity {
  return {
    id,
    parentTaskId,
    subtaskId,
    actorType,
    actorName: actorTypeToName(actorType),
    activityType: summary.toLowerCase().replace(/\s+/g, "_"),
    summary,
    createdAt: isoMinutesAgo(minutesAgo ?? 10),
    fromStatus: extras?.fromStatus,
    toStatus: extras?.toStatus,
    reason: extras?.reason,
    parentTaskLabel: parentTasks.find((task) => task.id === parentTaskId)?.identifier,
    subtaskLabel: subtaskId,
  };
}

function makeGate(
  id: string,
  label: string,
  currentStatus: EngineeringSubtaskStatus,
  nextStatus: EngineeringSubtaskStatus,
  nextSubtaskLabel: string,
): EngineeringGate {
  return {
    id,
    label,
    description: `${label} records USER as the actor and triggers the aggregator.`,
    currentStatus,
    nextStatus,
    nextSubtaskLabel,
    approverRoles: ["Product Manager", "Engineering Lead"],
  };
}

function actorTypeToName(actorType: EngineeringActivity["actorType"]): string {
  switch (actorType) {
    case "PM_AGENT":
      return "PM Agent";
    case "ARCHITECTURE_AGENT":
      return "Architecture Agent";
    case "CODING_AGENT":
      return "Coding Agent";
    case "REVIEW_AGENT":
      return "Review Agent";
    case "QA_AGENT":
      return "QA Agent";
    case "SYSTEM_AGGREGATOR":
      return "System Aggregator";
    default:
      return "Alex Chen";
  }
}

function isoMinutesAgo(minutes: number): string {
  return new Date(now.getTime() - minutes * 60_000).toISOString();
}
