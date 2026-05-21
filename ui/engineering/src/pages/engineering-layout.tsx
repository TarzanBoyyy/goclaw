import { useMemo, useState } from "react";
import { Dialog as DialogPrimitive } from "radix-ui";
import { ChevronLeft, LogOut, Search, X } from "lucide-react";
import { useLocation, useNavigate } from "react-router";
import { useEngineeringToast } from "./use-engineering-toast";
import { useActiveTeamId } from "../data/active-team";
import { useEngineeringTasks } from "../data/use-engineering-tasks";
import { wsClient, clearCredentials } from "../api/auth";
import { ParentStatus, parentStatusFromWorkflow } from "../lib/workflow-status";
import { getWorkflowStatus } from "../types/team";
import { initialsOf } from "../lib/format";

interface EngineeringLayoutProps {
  children: React.ReactNode;
  searchQuery?: string;
  onSearchChange?: (q: string) => void;
}

interface NavItem {
  key: string;
  abbr: string;
  label: string;
  href?: string;
  action?: "docs";
}

export function EngineeringLayout({ children, searchQuery, onSearchChange }: EngineeringLayoutProps) {
  const location = useLocation();
  const navigate = useNavigate();
  const [docsOpen, setDocsOpen] = useState(false);
  const [collapsed, setCollapsed] = useState(false);
  const { message, show, toast } = useEngineeringToast();
  const [activeTeamId] = useActiveTeamId();
  const { tasks } = useEngineeringTasks(activeTeamId);
  const identity = wsClient.identity;

  const progress = useMemo(() => {
    if (tasks.length === 0) return { percent: 0, completed: 0, total: 0 };
    let completed = 0;
    for (const task of tasks) {
      if (parentStatusFromWorkflow(getWorkflowStatus(task)) === ParentStatus.Completed) completed += 1;
    }
    return {
      percent: Math.round((completed / tasks.length) * 100),
      completed,
      total: tasks.length,
    };
  }, [tasks]);

  const userIdLabel = identity.user_id ? truncateMiddle(identity.user_id, 18) : "—";
  const tenantLabel = identity.tenant_name || identity.tenant_slug || "Master tenant";
  const userInitials = initialsOf(identity.user_id ?? "?");

  const handleSignOut = () => {
    clearCredentials();
    wsClient.disconnect();
    toast("Signed out");
    navigate("/login", { replace: true });
  };

  const navItems = useMemo<NavItem[]>(() => [
    { key: "project", abbr: "DB", label: "Dashboard", href: `/project` },
    { key: "board", abbr: "EB", label: "Engineering Board", href: `/board` },
    { key: "task", abbr: "TS", label: "Tasks", href: `/board` },
    { key: "settings", abbr: "ST", label: "Settings", href: `/settings` },
  ], []);

  const docsMarkdown = `# Engineering Workflow\n\nThis shell hosts the GoClaw engineering workflow experience.\n\n## Navigation\n- Dashboard\n- Engineering Board\n- Tasks\n- Docs\n- Integrations\n- Settings\n\n## Notes\nThe board mode is active by default in this implementation.`;

  const handleNav = (item: NavItem) => {
    if (item.action === "docs") {
      setDocsOpen(true);
      return;
    }
    if (item.href) {
      navigate(item.href);
      toast(`${item.label} opened`);
    }
  };

  return (
    <div
      className="engineering-theme h-dvh w-full"
      style={{
        display: "grid",
        gridTemplateColumns: collapsed ? "76px minmax(0, 1fr)" : "232px minmax(0, 1fr)",
        height: "100dvh",
        background: "var(--eng-bg)",
        color: "var(--eng-fg)",
      }}
    >
      <aside
        style={{
          height: "100dvh",
          padding: "16px 12px",
          borderRight: "1px solid var(--eng-border)",
          background: "linear-gradient(180deg, var(--eng-sidebar), color-mix(in oklch, var(--eng-sidebar) 80%, black))",
          display: "flex",
          flexDirection: "column",
          gap: 14,
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: 12, minHeight: 48 }}>
          <div
            style={{
              width: 40,
              height: 40,
              borderRadius: 14,
              background: "linear-gradient(135deg, var(--eng-accent), var(--eng-accent-2))",
              clipPath: "polygon(0 40%, 14% 34%, 26% 48%, 39% 18%, 52% 75%, 66% 28%, 79% 58%, 100% 44%, 100% 100%, 0 100%)",
              boxShadow: "var(--eng-shadow)",
            }}
          />
          {!collapsed ? (
            <div style={{ minWidth: 0 }}>
              <strong style={{ display: "block", fontSize: 16 }}>GoClaw</strong>
              <span style={{ display: "block", fontSize: 12, color: "var(--eng-muted)" }}>{tenantLabel}</span>
            </div>
          ) : null}
        </div>

        <nav style={{ display: "flex", flexDirection: "column", gap: 8 }}>
          {navItems.map((item) => {
            const isActive = item.key === "task"
              ? location.pathname.startsWith("/task/")
              : location.pathname.startsWith(`/${item.key}`);
            return (
              <button
                key={item.key}
                type="button"
                onClick={() => handleNav(item)}
                style={{
                  display: "flex",
                  alignItems: "center",
                  gap: 12,
                  width: "100%",
                  borderRadius: 14,
                  border: `1px solid ${isActive ? "color-mix(in oklch, var(--eng-accent) 46%, var(--eng-border))" : "transparent"}`,
                  background: isActive ? "color-mix(in oklch, var(--eng-accent) 12%, var(--eng-surface-2))" : "transparent",
                  color: isActive ? "var(--eng-fg)" : "var(--eng-muted)",
                  padding: collapsed ? "12px 10px" : "12px 12px",
                  textAlign: "left",
                  cursor: "pointer",
                }}
              >
                <span
                  style={{
                    width: 34,
                    height: 34,
                    borderRadius: 10,
                    border: "1px solid var(--eng-border)",
                    background: isActive ? "color-mix(in oklch, var(--eng-accent) 18%, var(--eng-surface-3))" : "var(--eng-surface)",
                    display: "inline-grid",
                    placeItems: "center",
                    fontSize: 11,
                    fontWeight: 700,
                    flexShrink: 0,
                  }}
                >
                  {item.abbr}
                </span>
                {!collapsed ? <span style={{ fontSize: 14, fontWeight: 600 }}>{item.label}</span> : null}
              </button>
            );
          })}
        </nav>

        {!collapsed ? (
          <div
            style={{
              marginTop: 10,
              borderRadius: "var(--eng-radius)",
              border: "1px solid var(--eng-border)",
              background: "var(--eng-surface)",
              padding: 14,
              boxShadow: "var(--eng-shadow)",
            }}
          >
            <div style={{ fontSize: 12, color: "var(--eng-muted)", marginBottom: 8 }}>Project progress</div>
            <div style={{ fontSize: 24, fontWeight: 700, marginBottom: 10 }}>{progress.percent}%</div>
            <div
              style={{
                height: 10,
                borderRadius: 999,
                background: "color-mix(in oklch, var(--eng-fg) 10%, transparent)",
                overflow: "hidden",
                marginBottom: 10,
              }}
            >
              <div
                style={{
                  width: `${progress.percent}%`,
                  height: "100%",
                  borderRadius: 999,
                  background: "linear-gradient(90deg, var(--eng-accent), var(--eng-accent-2))",
                }}
              />
            </div>
            <div style={{ fontSize: 12, color: "var(--eng-muted)" }}>
              {progress.total === 0
                ? "No engineering tasks yet"
                : `${progress.completed} of ${progress.total} tasks`}
            </div>
          </div>
        ) : null}

        <div style={{ marginTop: "auto" }}>
          <button
            type="button"
            onClick={() => setCollapsed((value) => !value)}
            style={{
              width: "100%",
              borderRadius: 14,
              border: "1px solid var(--eng-border)",
              background: "var(--eng-surface)",
              color: "var(--eng-muted)",
              display: "flex",
              alignItems: "center",
              justifyContent: collapsed ? "center" : "space-between",
              padding: "11px 12px",
              cursor: "pointer",
            }}
          >
            {!collapsed ? <span style={{ fontSize: 13, fontWeight: 600 }}>Collapse</span> : null}
            <ChevronLeft size={16} style={{ transform: collapsed ? "rotate(180deg)" : undefined }} />
          </button>
        </div>
      </aside>

      <div style={{ display: "grid", gridTemplateRows: "68px minmax(0, 1fr)", minWidth: 0, minHeight: 0, overflow: "hidden" }}>
        <header
          style={{
            display: "grid",
            gridTemplateColumns: "minmax(280px, 610px) auto auto",
            alignItems: "center",
            gap: 16,
            padding: "12px 18px",
            borderBottom: "1px solid var(--eng-border)",
            backdropFilter: "blur(18px)",
            background: "color-mix(in oklch, var(--eng-bg) 78%, transparent)",
            minWidth: 0,
          }}
        >
          <label
            style={{
              display: "flex",
              alignItems: "center",
              gap: 10,
              minWidth: 0,
              borderRadius: 14,
              border: "1px solid var(--eng-border)",
              background: "var(--eng-surface)",
              padding: "0 14px",
              height: 44,
            }}
          >
            <Search size={16} color="var(--eng-subtle)" />
            <input
              type="text"
              value={searchQuery ?? ""}
              onChange={onSearchChange ? (e) => onSearchChange(e.target.value) : undefined}
              readOnly={!onSearchChange}
              placeholder="Search tasks, IDs, owners, or keywords..."
              className="text-base md:text-sm"
              style={{
                flex: 1,
                minWidth: 0,
                background: "transparent",
                border: "none",
                outline: "none",
                color: "var(--eng-fg)",
              }}
            />
          </label>

          <div style={{ display: "flex", alignItems: "center", justifyContent: "flex-end", gap: 10, minWidth: 0 }}>
            <div style={{ display: "flex", alignItems: "center", gap: 12, minWidth: 0, marginLeft: 4 }}>
              <div
                style={{
                  width: 40,
                  height: 40,
                  borderRadius: 999,
                  background: "linear-gradient(135deg, var(--eng-accent), var(--eng-accent-2))",
                  display: "grid",
                  placeItems: "center",
                  fontWeight: 700,
                  color: "white",
                  flexShrink: 0,
                }}
              >
                {userInitials}
              </div>
              <div style={{ minWidth: 0 }}>
                <div style={{ fontSize: 14, fontWeight: 700, whiteSpace: "nowrap", overflow: "hidden", textOverflow: "ellipsis" }}>
                  {userIdLabel}
                </div>
                <div style={{ fontSize: 12, color: "var(--eng-muted)" }}>{tenantLabel}</div>
              </div>
            </div>
            <button
              type="button"
              onClick={handleSignOut}
              aria-label="Sign out"
              title="Sign out"
              style={{
                width: 40,
                height: 40,
                borderRadius: 12,
                border: "1px solid var(--eng-border)",
                background: "var(--eng-surface)",
                color: "var(--eng-muted)",
                display: "inline-grid",
                placeItems: "center",
                cursor: "pointer",
              }}
            >
              <LogOut size={16} />
            </button>
          </div>
        </header>

        <main style={{ minWidth: 0, minHeight: 0, overflow: "auto", padding: 20 }}>{children}</main>
      </div>

      <div
        aria-live="polite"
        style={{
          position: "fixed",
          right: 20,
          bottom: 20,
          zIndex: 60,
          padding: "12px 14px",
          borderRadius: 14,
          border: "1px solid var(--eng-border)",
          background: "var(--eng-surface-2)",
          color: "var(--eng-fg)",
          boxShadow: "var(--eng-shadow)",
          opacity: show ? 1 : 0,
          visibility: show ? "visible" : "hidden",
          transform: show ? "translateY(0)" : "translateY(12px)",
          pointerEvents: "none",
          transition: "opacity 160ms ease, transform 160ms ease",
        }}
      >
        {message}
      </div>

      <DialogPrimitive.Root open={docsOpen} onOpenChange={setDocsOpen}>
        <DialogPrimitive.Portal>
          <DialogPrimitive.Overlay
            style={{ position: "fixed", inset: 0, background: "rgb(0 0 0 / 0.6)", zIndex: 70 }}
          />
          <DialogPrimitive.Content
            style={{
              position: "fixed",
              inset: "8vh 10vw",
              zIndex: 71,
              borderRadius: 20,
              border: "1px solid var(--eng-border)",
              background: "var(--eng-surface)",
              boxShadow: "var(--eng-shadow)",
              display: "grid",
              gridTemplateRows: "auto minmax(0, 1fr)",
              overflow: "hidden",
              outline: "none",
            }}
            className="pointer-events-auto max-sm:inset-0"
          >
            <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", padding: 18, borderBottom: "1px solid var(--eng-border)" }}>
              <div>
                <div style={{ fontSize: 16, fontWeight: 700 }}>Engineering Docs</div>
                <div style={{ fontSize: 12, color: "var(--eng-muted)" }}>Prototype overview for the board shell</div>
              </div>
              <button
                type="button"
                onClick={() => setDocsOpen(false)}
                style={{
                  width: 38,
                  height: 38,
                  borderRadius: 12,
                  border: "1px solid var(--eng-border)",
                  background: "var(--eng-surface-2)",
                  color: "var(--eng-muted)",
                  display: "grid",
                  placeItems: "center",
                  cursor: "pointer",
                }}
              >
                <X size={16} />
              </button>
            </div>
            <div style={{ overflow: "auto", padding: 20, color: "var(--eng-fg)", fontSize: 14, lineHeight: 1.7, whiteSpace: "pre-wrap" }}>
              {docsMarkdown}
            </div>
          </DialogPrimitive.Content>
        </DialogPrimitive.Portal>
      </DialogPrimitive.Root>
    </div>
  );
}

function truncateMiddle(value: string, max: number): string {
  if (value.length <= max) return value;
  const head = Math.ceil(max / 2) - 1;
  const tail = Math.floor(max / 2) - 2;
  return `${value.slice(0, head)}…${value.slice(value.length - tail)}`;
}
