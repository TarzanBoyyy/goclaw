import { LayoutGrid, ListTodo, FolderKanban, Activity, Plug, Wrench, Settings2, KanbanSquare, ChevronRight } from "lucide-react";
import { NavLink } from "react-router";
import { cn } from "@/lib/utils";

const items = [
  { to: "/engineering", label: "Dashboard", icon: LayoutGrid, end: true },
  { to: "/engineering/board", label: "Board", icon: KanbanSquare },
  { to: "/engineering/tasks/task-wf-108", label: "Tasks", icon: FolderKanban },
  { to: "/engineering/subtasks", label: "Subtasks", icon: ListTodo },
  { to: "/engineering/activity", label: "Activity", icon: Activity },
  { to: "/engineering/integrations", label: "Integrations", icon: Plug },
  { to: "/engineering/agent-workbench", label: "Agent Workbench", icon: Wrench },
  { to: "/engineering/settings", label: "Settings", icon: Settings2 },
];

export function EngineeringSidebar() {
  return (
    <aside className="engineering-panel flex h-full w-[264px] shrink-0 flex-col border-r border-white/6 bg-[linear-gradient(180deg,rgba(12,18,31,0.96),rgba(8,12,20,0.98))]">
      <div className="border-b border-white/6 px-5 py-5">
        <div className="flex items-center gap-3">
          <img src="/goclaw-icon.svg" alt="GoClaw" className="h-9 w-9 rounded-lg border border-white/10 bg-white/5 p-1.5" />
          <div>
            <div className="text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">GoClaw</div>
            <div className="text-base font-semibold text-[var(--eng-text)]">Engineering</div>
          </div>
        </div>
      </div>

      <nav className="flex-1 space-y-1 px-3 py-4">
        {items.map(({ to, label, icon: Icon, end }) => (
          <NavLink
            key={to}
            to={to}
            end={end}
            className={({ isActive }) =>
              cn(
                "group flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm text-[var(--eng-muted)] transition-colors hover:bg-white/6 hover:text-[var(--eng-text)]",
                isActive && "bg-white/8 text-[var(--eng-text)] shadow-[inset_0_0_0_1px_rgba(255,255,255,0.06)]",
              )
            }
          >
            <Icon className="h-4 w-4 shrink-0" />
            <span className="flex-1 truncate">{label}</span>
            <ChevronRight className="h-3.5 w-3.5 opacity-0 transition-opacity group-[.active]:opacity-100 group-hover:opacity-70" />
          </NavLink>
        ))}
      </nav>

      <div className="border-t border-white/6 p-4">
        <div className="rounded-2xl border border-white/8 bg-white/4 p-4">
          <div className="text-[11px] uppercase tracking-[0.18em] text-[var(--eng-muted)]">Project</div>
          <div className="mt-2 text-sm font-medium text-[var(--eng-text)]">Workflow Extension</div>
          <div className="text-sm text-[var(--eng-muted)]">Platform Initiative</div>
          <div className="mt-4 flex items-center justify-between text-xs text-[var(--eng-muted)]">
            <span>Overall Progress</span>
            <span className="text-[var(--eng-text)]">64%</span>
          </div>
          <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-white/6">
            <div className="h-full w-[64%] rounded-full bg-[linear-gradient(90deg,#4fd1ff,#71e5d1)]" />
          </div>
          <div className="mt-2 text-xs text-[var(--eng-muted)]">42 of 66 tasks completed</div>
        </div>
      </div>
    </aside>
  );
}
