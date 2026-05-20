import { useCallback, useEffect, useState } from "react";
import { wsClient, subscribeConnectionState, getConnectionState } from "../api/auth";
import { Methods } from "../api/protocol";
import type { TeamData } from "../types/team";

interface ListResult {
  teams?: TeamData[];
}

export interface UseTeamsResult {
  teams: TeamData[];
  loading: boolean;
  error: string | null;
  refresh: () => Promise<void>;
}

/** Fetches the caller's accessible teams via teams.list. Refreshes on demand. */
export function useTeams(): UseTeamsResult {
  const [teams, setTeams] = useState<TeamData[]>([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const refresh = useCallback(async () => {
    if (getConnectionState() !== "connected") return;
    setLoading(true);
    setError(null);
    try {
      const res = await wsClient.call<ListResult | TeamData[]>(Methods.TEAMS_LIST, {});
      const list = Array.isArray(res) ? res : (res?.teams ?? []);
      setTeams(list);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    refresh();
    const off = subscribeConnectionState((s) => {
      if (s === "connected") void refresh();
    });
    return off;
  }, [refresh]);

  return { teams, loading, error, refresh };
}
