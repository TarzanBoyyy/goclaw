import { useCallback, useEffect, useState } from "react";
import { wsClient, subscribeConnectionState, getConnectionState } from "../api/auth";
import { Methods, Events, TEAM_TASK_EVENTS } from "../api/protocol";
import type { TeamTaskData } from "../types/team";
import { isEngineeringTask } from "../types/team";

interface ListResult {
  tasks?: TeamTaskData[];
  team_tasks?: TeamTaskData[];
}

export interface UseEngineeringTasksResult {
  tasks: TeamTaskData[];
  loading: boolean;
  error: string | null;
  refresh: () => Promise<void>;
}

/**
 * Fetch the engineering-filtered tasks for the active team.
 * Engineering = task.metadata.workflowStatus is non-empty.
 *
 * Subscribes to TEAM_TASK_* events and refetches on any of them — debounced
 * lightly so a burst of events doesn't trigger a refetch storm.
 */
export function useEngineeringTasks(teamId: string): UseEngineeringTasksResult {
  const [tasks, setTasks] = useState<TeamTaskData[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    if (!teamId) {
      setTasks([]);
      return;
    }
    if (getConnectionState() !== "connected") return;
    setLoading(true);
    setError(null);
    try {
      const res = await wsClient.call<ListResult | TeamTaskData[]>(Methods.TEAMS_TASK_LIST, { teamId });
      const all = Array.isArray(res) ? res : (res?.tasks ?? res?.team_tasks ?? []);
      setTasks(all.filter(isEngineeringTask));
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setLoading(false);
    }
  }, [teamId]);

  useEffect(() => {
    refresh();
    const offState = subscribeConnectionState((s) => {
      if (s === "connected") void refresh();
    });

    let pending: ReturnType<typeof setTimeout> | null = null;
    const debouncedRefresh = () => {
      if (pending) clearTimeout(pending);
      pending = setTimeout(() => {
        pending = null;
        void refresh();
      }, 250);
    };

    const offs: Array<() => void> = [offState];
    for (const ev of TEAM_TASK_EVENTS) {
      offs.push(wsClient.on(ev, debouncedRefresh));
    }
    // Engineering board cares specifically when workflow status changes.
    offs.push(wsClient.on(Events.TEAM_TASK_UPDATED, debouncedRefresh));

    return () => {
      if (pending) clearTimeout(pending);
      for (const off of offs) off();
    };
  }, [refresh]);

  return { tasks, loading, error, refresh };
}
