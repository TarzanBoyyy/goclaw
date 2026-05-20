import { useCallback, useEffect, useState } from "react";
import { wsClient, subscribeConnectionState, getConnectionState } from "../api/auth";
import { Methods, Events } from "../api/protocol";
import type { TeamTaskAttachment, TeamTaskComment, TeamTaskData, TeamTaskEvent } from "../types/team";

export interface TaskDetail {
  task: TeamTaskData;
  comments: TeamTaskComment[];
  events: TeamTaskEvent[];
  attachments: TeamTaskAttachment[];
}

interface RawDetail {
  task?: TeamTaskData;
  team_task?: TeamTaskData;
  comments?: TeamTaskComment[];
  events?: TeamTaskEvent[];
  attachments?: TeamTaskAttachment[];
}

export interface UseTaskResult {
  detail: TaskDetail | null;
  loading: boolean;
  error: string | null;
  refresh: () => Promise<void>;
}

export function useTask(teamId: string, taskId: string): UseTaskResult {
  const [detail, setDetail] = useState<TaskDetail | null>(null);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    if (!teamId || !taskId) {
      setDetail(null);
      return;
    }
    if (getConnectionState() !== "connected") return;
    setLoading(true);
    setError(null);
    try {
      const res = await wsClient.call<RawDetail>(Methods.TEAMS_TASK_GET, { teamId, taskId });
      const task = res?.task ?? res?.team_task;
      if (!task) {
        setDetail(null);
        setError("Task response was missing the task field.");
        return;
      }
      setDetail({
        task,
        comments: res.comments ?? [],
        events: res.events ?? [],
        attachments: res.attachments ?? [],
      });
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setLoading(false);
    }
  }, [teamId, taskId]);

  useEffect(() => {
    refresh();
    const offs: Array<() => void> = [];
    offs.push(subscribeConnectionState((s) => {
      if (s === "connected") void refresh();
    }));

    let pending: ReturnType<typeof setTimeout> | null = null;
    const debouncedRefresh = () => {
      if (pending) clearTimeout(pending);
      pending = setTimeout(() => {
        pending = null;
        void refresh();
      }, 200);
    };

    // Refresh when this specific task changes.
    const handler = (event: string) => (raw: unknown) => {
      if (event === Events.TEAM_TASK_COMMENTED) {
        debouncedRefresh();
        return;
      }

      const payload = raw as { task_id?: string; taskId?: string } | null;
      const id = payload?.task_id ?? payload?.taskId;
      if (!id || id === taskId) debouncedRefresh();
    };
    for (const ev of [
      Events.TEAM_TASK_UPDATED,
      Events.TEAM_TASK_COMMENTED,
      Events.TEAM_TASK_PROGRESS,
      Events.TEAM_TASK_ATTACHMENT_ADDED,
      Events.TEAM_TASK_ASSIGNED,
      Events.TEAM_TASK_COMPLETED,
      Events.TEAM_TASK_REVIEWED,
      Events.TEAM_TASK_REJECTED,
      Events.TEAM_TASK_APPROVED,
    ]) {
      offs.push(wsClient.on(ev, handler(ev)));
    }

    return () => {
      if (pending) clearTimeout(pending);
      for (const off of offs) off();
    };
  }, [refresh, taskId]);

  return { detail, loading, error, refresh };
}
