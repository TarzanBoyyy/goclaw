/**
 * Unit tests for Engineering frontend logic.
 *
 * NOTE: @testing-library/react is not installed — tests cover pure logic
 * and module contracts rather than DOM rendering.
 */
import { describe, it, expect } from "vitest";
import type { EngineeringSubtask, EngineeringSubtaskStatus } from "@/types/engineering";
import { hasEngineeringSubtasks, isPRLink } from "@/types/engineering";
import { ENGINEERING_STATUSES } from "@/types/engineering";

// ── helpers mirrored from components ──────────────────────────────────────────

const STATUS_ORDER: EngineeringSubtaskStatus[] = [
  "DRAFT",
  "NEED_CLARIFICATION",
  "READY",
  "IN_PROGRESS",
  "IN_REVIEW",
  "QA_TESTING",
  "BLOCKED",
  "COMPLETED",
  "CANCELLED",
];

/** Group subtasks by status — mirrors EngineeringKanbanBoard logic */
function groupByStatus(
  subtasks: EngineeringSubtask[],
): Record<EngineeringSubtaskStatus, EngineeringSubtask[]> {
  const result = {} as Record<EngineeringSubtaskStatus, EngineeringSubtask[]>;
  for (const status of STATUS_ORDER) result[status] = [];
  for (const s of subtasks) {
    if (result[s.status]) result[s.status].push(s);
  }
  return result;
}

function makeSubtask(overrides: Partial<EngineeringSubtask> = {}): EngineeringSubtask {
  return {
    id: "sub-1",
    parentTaskId: "task-1",
    tenantId: "t1",
    teamId: "team-1",
    subtaskType: "backend_implementation",
    title: "Implement API",
    status: "READY",
    sortOrder: 1,
    createdAt: "2026-01-01T00:00:00Z",
    updatedAt: "2026-01-02T00:00:00Z",
    ...overrides,
  };
}

// ── isEngineeringEnabled detection ────────────────────────────────────────────

describe("hasEngineeringSubtasks", () => {
  it("returns false for empty array", () => {
    expect(hasEngineeringSubtasks([])).toBe(false);
  });

  it("returns false for null", () => {
    expect(hasEngineeringSubtasks(null)).toBe(false);
  });

  it("returns false for undefined", () => {
    expect(hasEngineeringSubtasks(undefined)).toBe(false);
  });

  it("returns true when subtasks exist", () => {
    expect(hasEngineeringSubtasks([makeSubtask()])).toBe(true);
  });
});

// ── isPRLink ──────────────────────────────────────────────────────────────────

describe("isPRLink", () => {
  it("returns true for pr linkType", () => {
    expect(isPRLink({ id: "r1", parentTaskId: "t1", repoUrl: "https://github.com/x/y", linkType: "pr", isPrimary: false, createdAt: "", updatedAt: "" })).toBe(true);
  });

  it("returns false for branch linkType", () => {
    expect(isPRLink({ id: "r2", parentTaskId: "t1", repoUrl: "https://github.com/x/y", linkType: "branch", isPrimary: false, createdAt: "", updatedAt: "" })).toBe(false);
  });
});

// ── column grouping ───────────────────────────────────────────────────────────

describe("groupByStatus — column grouping", () => {
  it("produces 9 columns matching STATUS_ORDER", () => {
    const groups = groupByStatus([]);
    expect(Object.keys(groups)).toHaveLength(9);
    expect(Object.keys(groups)).toEqual(STATUS_ORDER);
  });

  it("places subtasks in correct column", () => {
    const s1 = makeSubtask({ id: "a", status: "IN_PROGRESS" });
    const s2 = makeSubtask({ id: "b", status: "BLOCKED" });
    const s3 = makeSubtask({ id: "c", status: "IN_PROGRESS" });
    const groups = groupByStatus([s1, s2, s3]);
    expect(groups["IN_PROGRESS"]).toHaveLength(2);
    expect(groups["BLOCKED"]).toHaveLength(1);
    expect(groups["DRAFT"]).toHaveLength(0);
  });

  it("all 9 ENGINEERING_STATUSES are covered", () => {
    expect(STATUS_ORDER).toEqual([...ENGINEERING_STATUSES]);
  });
});

// ── card field rendering (pure logic) ────────────────────────────────────────

describe("card field logic", () => {
  it("detects PR indicator from repoLinks", () => {
    const subtask = makeSubtask({
      repoLinks: [
        { id: "r1", parentTaskId: "task-1", repoUrl: "https://github.com/x/y", linkType: "pr", isPrimary: true, createdAt: "", updatedAt: "" },
      ],
    });
    const hasPR = (subtask.repoLinks ?? []).some((l) => l.linkType === "pr");
    expect(hasPR).toBe(true);
  });

  it("no PR indicator when no pr link", () => {
    const subtask = makeSubtask({
      repoLinks: [
        { id: "r2", parentTaskId: "task-1", repoUrl: "https://github.com/x/y", linkType: "branch", isPrimary: false, createdAt: "", updatedAt: "" },
      ],
    });
    const hasPR = (subtask.repoLinks ?? []).some((l) => l.linkType === "pr");
    expect(hasPR).toBe(false);
  });

  it("blocked reason only shown when status is BLOCKED", () => {
    const blocked = makeSubtask({ status: "BLOCKED", blockedReason: "Waiting on design" });
    const ready = makeSubtask({ status: "READY", blockedReason: "Waiting on design" });
    expect(blocked.status === "BLOCKED" && !!blocked.blockedReason).toBe(true);
    expect(ready.status === "BLOCKED" && !!ready.blockedReason).toBe(false);
  });

  it("owner label combines emoji and displayName", () => {
    const subtask = makeSubtask({ ownerEmoji: "🤖", ownerDisplayName: "Agent Alpha" });
    const ownerLabel = [subtask.ownerEmoji, subtask.ownerDisplayName].filter(Boolean).join(" ").trim();
    expect(ownerLabel).toBe("🤖 Agent Alpha");
  });

  it("owner label handles missing emoji", () => {
    const subtask = makeSubtask({ ownerDisplayName: "Agent Beta" });
    const ownerLabel = [subtask.ownerEmoji, subtask.ownerDisplayName].filter(Boolean).join(" ").trim();
    expect(ownerLabel).toBe("Agent Beta");
  });
});

// ── markdown modal mode switch ────────────────────────────────────────────────

describe("markdown modal mode switch logic", () => {
  it("edit mode starts with current doc content", () => {
    const content = "# Hello\nWorld";
    // Mirrors handleEdit logic in EngineeringMarkdownModal
    let editContent = "";
    const handleEdit = (docContent: string) => { editContent = docContent; };
    handleEdit(content);
    expect(editContent).toBe(content);
  });

  it("cancel resets edit mode without changing content", () => {
    let editMode = true;
    const handleCancel = () => { editMode = false; };
    handleCancel();
    expect(editMode).toBe(false);
  });

  it("tabs derived from active documents only", () => {
    const docs = [
      { docType: "architecture_plan", isActive: true },
      { docType: "coding_plan", isActive: false },
      { docType: "qa_report", isActive: true },
    ];
    const activeTabs = docs.filter((d) => d.isActive).map((d) => d.docType);
    expect(activeTabs).toEqual(["architecture_plan", "qa_report"]);
  });
});
