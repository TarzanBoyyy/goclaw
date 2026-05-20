import { renderHook, act, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { Events, Methods } from "../api/protocol";

const listeners = new Map<string, Set<(payload: unknown) => void>>();

const taskId = "task-1";
const taskDetail1 = {
  task: {
    id: taskId,
    team_id: "team-1",
    subject: "Task",
    status: "pending",
    priority: 1,
    metadata: { workflowStatus: "DRAFT" },
  },
  comments: [{ id: "c1", task_id: taskId, content: "first", created_at: "2026-01-01T00:00:00Z" }],
  events: [],
  attachments: [],
};

const taskDetail2 = {
  ...taskDetail1,
  comments: [
    ...taskDetail1.comments,
    { id: "c2", task_id: taskId, content: "second", created_at: "2026-01-01T00:01:00Z" },
  ],
};

const call = vi.fn();

vi.mock("../api/auth", () => ({
  wsClient: {
    call,
    on: (event: string, listener: (payload: unknown) => void) => {
      let set = listeners.get(event);
      if (!set) {
        set = new Set();
        listeners.set(event, set);
      }
      set.add(listener);
      return () => set?.delete(listener);
    },
  },
  getConnectionState: () => "connected",
  subscribeConnectionState: () => () => {},
}));

describe("useTask comment refresh", () => {
  beforeEach(() => {
    listeners.clear();
    call.mockReset();
    call.mockResolvedValueOnce(taskDetail1).mockResolvedValueOnce(taskDetail2);
  });

  it("refreshes task comments when a comment event carries a nested task id", async () => {
    const { useTask } = await import("./use-task");
    const { result } = renderHook(() => useTask("team-1", taskId));

    await waitFor(() => expect(result.current.detail?.comments).toHaveLength(1));

    const handler = listeners.get(Events.TEAM_TASK_COMMENTED);
    expect(handler).toBeDefined();

    act(() => {
      handler?.forEach((fn) => fn({ task_id: { id: taskId } }));
    });

    await waitFor(() => expect(result.current.detail?.comments).toHaveLength(2));
    expect(call).toHaveBeenCalledWith(Methods.TEAMS_TASK_GET, { teamId: "team-1", taskId });
  });
});
