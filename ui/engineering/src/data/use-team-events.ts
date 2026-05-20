import { useCallback, useEffect, useState } from "react";
import { wsClient, subscribeConnectionState, getConnectionState } from "../api/auth";
import { Methods, TEAM_TASK_EVENTS } from "../api/protocol";
import type { TeamTaskEvent } from "../types/team";

interface ListResult {
  events?: TeamTaskEvent[];
}

export interface UseTeamEventsResult {
  events: TeamTaskEvent[];
  loading: boolean;
  error: string | null;
  refresh: () => Promise<void>;
}

export function useTeamEvents(teamId: string, limit = 50): UseTeamEventsResult {
  const [events, setEvents] = useState<TeamTaskEvent[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    if (!teamId) {
      setEvents([]);
      return;
    }
    if (getConnectionState() !== "connected") return;
    setLoading(true);
    setError(null);
    try {
      const res = await wsClient.call<ListResult | TeamTaskEvent[]>(Methods.TEAMS_EVENTS_LIST, { teamId, limit });
      const list = Array.isArray(res) ? res : (res?.events ?? []);
      setEvents(list);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setLoading(false);
    }
  }, [teamId, limit]);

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
      }, 500);
    };

    for (const ev of TEAM_TASK_EVENTS) {
      offs.push(wsClient.on(ev, debouncedRefresh));
    }

    return () => {
      if (pending) clearTimeout(pending);
      for (const off of offs) off();
    };
  }, [refresh]);

  return { events, loading, error, refresh };
}
