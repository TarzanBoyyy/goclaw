// Engineering workflow substatus model — keep in lock-step with
// internal/store/workflow_status.go. Any divergence breaks the engineering app.
//
// The Go file is the source of truth. When new substatuses are added there,
// add them here too and update WORKFLOW_STATUS_PARENT_MAP.

// --- Parent task statuses (subset of TeamTaskStatus*) ---

export const ParentStatus = {
  Pending: "pending",
  InProgress: "in_progress",
  Blocked: "blocked",
  Completed: "completed",
  Failed: "failed",
  InReview: "in_review",
  Cancelled: "cancelled",
} as const;

export type ParentStatusValue = (typeof ParentStatus)[keyof typeof ParentStatus];

// --- Engineering substatuses ---

export const WorkflowStatus = {
  // TODO group → pending
  Draft: "DRAFT",
  WaitingPMAnalysis: "WAITING_PM_ANALYSIS",
  ReadyForEngineering: "READY_FOR_ENGINEERING",

  // IN_PROGRESS group → in_progress
  PMReview: "PM_REVIEW",
  ArchitecturePlanning: "ARCHITECTURE_PLANNING",
  ArchitectureReady: "ARCHITECTURE_READY",
  CodingPlanReady: "CODING_PLAN_READY",
  InDev: "IN_DEV",
  InReview: "IN_REVIEW",
  ReadyToMerge: "READY_TO_MERGE",

  // BLOCKED group → blocked
  BlockedRequirement: "BLOCKED_REQUIREMENT",
  BlockedTechnical: "BLOCKED_TECHNICAL",
  BlockedDependency: "BLOCKED_DEPENDENCY",
  BlockedReview: "BLOCKED_REVIEW",

  // DONE group → completed
  Merged: "MERGED",
  Deployed: "DEPLOYED",
  Completed: "COMPLETED",
  Cancelled: "CANCELLED",
} as const;

export type WorkflowStatusValue = (typeof WorkflowStatus)[keyof typeof WorkflowStatus];

// --- Substatus → parent status mapping (mirror of WorkflowStatusParentMap) ---

export const WORKFLOW_STATUS_PARENT_MAP: Record<string, ParentStatusValue> = {
  [WorkflowStatus.Draft]: ParentStatus.Pending,
  [WorkflowStatus.WaitingPMAnalysis]: ParentStatus.Pending,
  [WorkflowStatus.ReadyForEngineering]: ParentStatus.Pending,

  [WorkflowStatus.PMReview]: ParentStatus.InProgress,
  [WorkflowStatus.ArchitecturePlanning]: ParentStatus.InProgress,
  [WorkflowStatus.ArchitectureReady]: ParentStatus.InProgress,
  [WorkflowStatus.CodingPlanReady]: ParentStatus.InProgress,
  [WorkflowStatus.InDev]: ParentStatus.InProgress,
  [WorkflowStatus.InReview]: ParentStatus.InProgress,
  [WorkflowStatus.ReadyToMerge]: ParentStatus.InProgress,

  [WorkflowStatus.BlockedRequirement]: ParentStatus.Blocked,
  [WorkflowStatus.BlockedTechnical]: ParentStatus.Blocked,
  [WorkflowStatus.BlockedDependency]: ParentStatus.Blocked,
  [WorkflowStatus.BlockedReview]: ParentStatus.Blocked,

  [WorkflowStatus.Merged]: ParentStatus.Completed,
  [WorkflowStatus.Deployed]: ParentStatus.Completed,
  [WorkflowStatus.Completed]: ParentStatus.Completed,
  [WorkflowStatus.Cancelled]: ParentStatus.Completed,
};

export function parentStatusFromWorkflow(workflow: string): ParentStatusValue {
  return WORKFLOW_STATUS_PARENT_MAP[workflow] ?? ParentStatus.Pending;
}

export function isValidWorkflowStatus(s: string): boolean {
  return s in WORKFLOW_STATUS_PARENT_MAP;
}

// --- Display order for kanban columns ---
//
// We display every distinct substatus as its own column, except the four
// BLOCKED_* values which collapse into one "Blocked" column. The collapsed
// column tracks the variant via metadata on the cards within it.

export const WORKFLOW_STATUS_DISPLAY_ORDER: readonly string[] = [
  WorkflowStatus.Draft,
  WorkflowStatus.WaitingPMAnalysis,
  WorkflowStatus.ReadyForEngineering,
  WorkflowStatus.PMReview,
  WorkflowStatus.ArchitecturePlanning,
  WorkflowStatus.ArchitectureReady,
  WorkflowStatus.CodingPlanReady,
  WorkflowStatus.InDev,
  WorkflowStatus.InReview,
  WorkflowStatus.ReadyToMerge,
  "BLOCKED",
  WorkflowStatus.Merged,
  WorkflowStatus.Deployed,
  WorkflowStatus.Completed,
  WorkflowStatus.Cancelled,
] as const;

const BLOCKED_VARIANTS = new Set<string>([
  WorkflowStatus.BlockedRequirement,
  WorkflowStatus.BlockedTechnical,
  WorkflowStatus.BlockedDependency,
  WorkflowStatus.BlockedReview,
]);

/**
 * Map a substatus to its column key. The four BLOCKED_* values collapse
 * to "BLOCKED" so a single visible column groups all blocker reasons.
 */
export function collapseBlocked(status: string): string {
  return BLOCKED_VARIANTS.has(status) ? "BLOCKED" : status;
}

// --- Display labels (en) ---
//
// Human-readable column titles. Backed by the same constants so any new
// substatus added in workflow_status.go must get a label here too.

export const WORKFLOW_STATUS_LABELS: Record<string, string> = {
  [WorkflowStatus.Draft]: "Draft",
  [WorkflowStatus.WaitingPMAnalysis]: "Waiting on PM",
  [WorkflowStatus.ReadyForEngineering]: "Ready for Eng",
  [WorkflowStatus.PMReview]: "PM Review",
  [WorkflowStatus.ArchitecturePlanning]: "Architecture",
  [WorkflowStatus.ArchitectureReady]: "Arch Ready",
  [WorkflowStatus.CodingPlanReady]: "Plan Ready",
  [WorkflowStatus.InDev]: "In Dev",
  [WorkflowStatus.InReview]: "In Review",
  [WorkflowStatus.ReadyToMerge]: "Ready to Merge",
  BLOCKED: "Blocked",
  [WorkflowStatus.BlockedRequirement]: "Blocked: Requirement",
  [WorkflowStatus.BlockedTechnical]: "Blocked: Technical",
  [WorkflowStatus.BlockedDependency]: "Blocked: Dependency",
  [WorkflowStatus.BlockedReview]: "Blocked: Review",
  [WorkflowStatus.Merged]: "Merged",
  [WorkflowStatus.Deployed]: "Deployed",
  [WorkflowStatus.Completed]: "Completed",
  [WorkflowStatus.Cancelled]: "Cancelled",
};

export function labelFor(status: string): string {
  return WORKFLOW_STATUS_LABELS[status] ?? status;
}
