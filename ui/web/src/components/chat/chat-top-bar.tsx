import { useState, useEffect } from "react";
import { useTranslation } from "react-i18next";
import { Loader2, Bot, Users, PanelRightOpen, PanelRightClose } from "lucide-react";
import { useHttp } from "@/hooks/use-ws";
import { useAuthStore } from "@/stores/use-auth-store";
import type { RunActivity, ActiveTeamTask } from "@/types/chat";
import type { AgentData } from "@/types/agent";
import type { SessionInfo } from "@/types/session";

interface ChatTopBarProps {
  agentId: string;
  isRunning: boolean;
  isBusy: boolean;
  activity: RunActivity | null;
  teamTasks: ActiveTeamTask[];
  onToggleTaskPanel?: () => void;
  taskPanelOpen?: boolean;
  /** Current session — when provided, the bar renders a context-usage badge. */
  session?: SessionInfo | null;
}

export function ChatTopBar({ agentId, isRunning, isBusy, activity, teamTasks, onToggleTaskPanel, taskPanelOpen, session }: ChatTopBarProps) {
  const http = useHttp();
  const { t } = useTranslation("chat");
  const connected = useAuthStore((s) => s.connected);
  const [agent, setAgent] = useState<{ name: string; emoji?: string } | null>(null);

  // Fetch agent display info (lightweight, cached per agentId)
  useEffect(() => {
    if (!connected || !agentId) return;
    setAgent(null);
    http
      .get<{ agents: AgentData[] }>("/v1/agents")
      .then((res) => {
        const found = (res.agents ?? []).find((a) => a.agent_key === agentId);
        if (found) {
          const emoji = found.emoji || undefined;
          setAgent({ name: found.display_name || found.agent_key, emoji });
        } else {
          setAgent({ name: agentId });
        }
      })
      .catch(() => setAgent({ name: agentId }));
  }, [http, connected, agentId]);

  const displayName = agent?.name ?? agentId;
  const emoji = agent?.emoji;
  const PanelIcon = taskPanelOpen ? PanelRightClose : PanelRightOpen;

  // Phase label via i18n
  const phaseLabel = activity
    ? t(`activity.${activity.phase}`, {
        defaultValue: activity.phase.replace(/_/g, " "),
      })
    : t("activity.running", { defaultValue: "Running…" });

  // Context-usage badge
  const usage = (() => {
    if (!session || !session.contextWindow || session.contextWindow <= 0) return null;
    const used = session.estimatedTokens ?? 0;
    const max = session.contextWindow;
    const percent = Math.min(100, Math.round((used / max) * 100));
    const color =
      percent >= 90 ? "text-destructive" : percent >= 75 ? "text-amber-600 dark:text-amber-400" : "text-muted-foreground";
    return { used, max, percent, color };
  })();

  const lastCompaction = (() => {
    const raw = session?.metadata?.last_compaction_at;
    if (!raw) return null;
    const d = new Date(raw);
    if (isNaN(d.getTime())) return null;
    return d;
  })();

  return (
    <div className="flex items-center justify-between border-b px-4 py-1.5 landscape-compact">
      <div className="flex items-center gap-2">
        {emoji ? (
          <span className="text-base">{emoji}</span>
        ) : (
          <Bot className="h-4 w-4 text-muted-foreground" />
        )}
        <span className="text-sm font-semibold">{displayName}</span>
      </div>

      <div className="flex items-center gap-2">
        {usage && (
          <div
            className={`hidden sm:flex items-center gap-1.5 rounded-md border px-2 py-0.5 text-[11px] ${usage.color}`}
            title={t("contextUsage.tooltip", {
              used: usage.used.toLocaleString(),
              max: usage.max.toLocaleString(),
              percent: usage.percent,
              compactions: session?.compactionCount ?? 0,
              lastCompact: lastCompaction ? lastCompaction.toLocaleString() : t("contextUsage.never"),
            })}
          >
            <span className="font-mono">
              {usage.used.toLocaleString()}/{usage.max.toLocaleString()}
            </span>
            <span className="opacity-70">({usage.percent}%)</span>
          </div>
        )}

        {isRunning ? (
          <div className="flex animate-in fade-in duration-150 items-center gap-1.5 text-xs text-muted-foreground">
            <span key={activity?.phase}>{phaseLabel}</span>
            <Loader2 className="h-3.5 w-3.5 animate-spin" />
          </div>
        ) : isBusy ? (
          <button
            type="button"
            onClick={onToggleTaskPanel}
            aria-label={t("tasks.title", { defaultValue: "Tasks" })}
            className="flex animate-in fade-in duration-150 items-center gap-1.5 rounded-md px-1.5 py-0.5 text-xs text-muted-foreground hover:bg-accent hover:text-accent-foreground"
          >
            <Users className="h-3.5 w-3.5" />
            <span>{t("tasks.teamActive", { count: teamTasks.length, defaultValue: "{{count}} task active" })}</span>
            <Loader2 className="h-3.5 w-3.5 animate-spin" />
          </button>
        ) : (
          <span className="animate-in fade-in duration-150 text-xs text-muted-foreground">
            {t("activity.ready", { defaultValue: "Ready" })}
          </span>
        )}

        {/* Task panel toggle */}
        {teamTasks.length > 0 && (
          <button
            type="button"
            onClick={onToggleTaskPanel}
            aria-label={taskPanelOpen
              ? t("tasks.closePanel", { defaultValue: "Close task panel" })
              : t("tasks.openPanel", { defaultValue: "Open task panel" })}
            className="relative rounded-md p-1.5 text-muted-foreground hover:bg-accent hover:text-accent-foreground"
          >
            <PanelIcon className="h-4 w-4" />
          </button>
        )}
      </div>
    </div>
  );
}
