import { Bell, MoonStar, Search, Sparkles } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export function EngineeringTopbar() {
  return (
    <header className="border-b border-white/6 bg-black/10 px-6 py-4 backdrop-blur-xl">
      <div className="flex flex-wrap items-center gap-3">
        <div className="relative min-w-[320px] flex-1">
          <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-[var(--eng-muted)]" />
          <Input
            placeholder="Search tasks, IDs, owners, or keywords..."
            className="h-11 rounded-2xl border-white/8 bg-white/5 pl-9 text-sm text-[var(--eng-text)] placeholder:text-[var(--eng-muted)]"
          />
        </div>
        <div className="flex items-center gap-2 rounded-2xl border border-white/8 bg-white/5 px-3 py-2 text-sm text-[var(--eng-text)]">
          <Sparkles className="h-4 w-4 text-cyan-300" />
          <span>Engineering Workspace</span>
        </div>
        <Button variant="ghost" size="icon-sm" className="rounded-xl border border-white/8 bg-white/5 text-[var(--eng-muted)] hover:bg-white/8 hover:text-[var(--eng-text)]">
          <Bell />
        </Button>
        <Button variant="ghost" size="icon-sm" className="rounded-xl border border-white/8 bg-white/5 text-[var(--eng-muted)] hover:bg-white/8 hover:text-[var(--eng-text)]">
          <MoonStar />
        </Button>
        <div className="rounded-2xl border border-white/8 bg-white/5 px-3 py-2 text-right">
          <div className="text-sm font-medium text-[var(--eng-text)]">Alex Chen</div>
          <div className="text-xs text-[var(--eng-muted)]">Platform Team</div>
        </div>
      </div>
    </header>
  );
}
