// Active team selection — persisted in localStorage so reloads remember which
// team the user was looking at. The UI exposes a switcher; without one the app
// auto-selects the first team returned by teams.list.

import { useEffect, useState } from "react";

const KEY = "engineering.activeTeamId";

const listeners = new Set<(id: string) => void>();

export function getActiveTeamId(): string {
  try { return localStorage.getItem(KEY) ?? ""; } catch { return ""; }
}

export function setActiveTeamId(id: string): void {
  try { localStorage.setItem(KEY, id); } catch { /* ignore */ }
  for (const fn of listeners) {
    try { fn(id); } catch { /* ignore */ }
  }
}

export function useActiveTeamId(): [string, (id: string) => void] {
  const [id, setId] = useState(getActiveTeamId());
  useEffect(() => {
    const fn = (next: string) => setId(next);
    listeners.add(fn);
    return () => { listeners.delete(fn); };
  }, []);
  return [id, setActiveTeamId];
}
