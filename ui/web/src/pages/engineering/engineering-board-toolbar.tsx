import { Bookmark, Plus, SlidersHorizontal } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { KanbanFilter } from "@/types/engineering";

export function EngineeringBoardToolbar({
  filter,
  onChange,
  onCreate,
}: {
  filter: KanbanFilter;
  onChange: (next: KanbanFilter) => void;
  onCreate: () => void;
}) {
  return (
    <div>
      <div>
        <h1 className="text-3xl font-semibold text-[var(--eng-text)]">Engineering Board</h1>
        <p className="mt-2 text-sm text-[var(--eng-muted)]">Track engineering workflow from planning to delivery.</p>
      </div>
      <div className="mt-6 flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2.5">
          <FilterSelect
            label="Task Type"
            value={filter.subtaskType ?? "all"}
            onValueChange={(value) => onChange({ ...filter, subtaskType: value === "all" ? undefined : value })}
            options={["all", "frontend_implementation", "backend_implementation", "architecture", "review", "qa_testing"]}
          />
          <FilterSelect label="Discipline" value="all" onValueChange={() => undefined} options={["all", "Frontend", "Backend", "Architecture", "QA"]} />
          <FilterSelect
            label="Workflow Status"
            value={filter.status ?? "all"}
            onValueChange={(value) => onChange({ ...filter, status: value === "all" ? "" : value as KanbanFilter["status"] })}
            options={["all", "DRAFT", "NEED_CLARIFICATION", "READY", "IN_PROGRESS", "IN_REVIEW", "QA_TESTING", "BLOCKED", "COMPLETED", "CANCELLED"]}
          />
          <FilterSelect label="Owner" value="all" onValueChange={() => undefined} options={["all", "Frontend Systems", "Backend Services", "Review Ops", "Quality Team"]} />
          <Button variant="outline" size="sm" className="h-11 rounded-2xl border-white/8 bg-white/[0.03] px-4 text-[var(--eng-text)] hover:bg-white/8">
            <SlidersHorizontal className="h-4 w-4" />
            More Filters
          </Button>
        </div>
        <div className="flex flex-wrap items-center gap-2.5">
          <Button variant="outline" size="sm" className="h-11 rounded-2xl border-white/8 bg-white/[0.03] px-4 text-[var(--eng-text)] hover:bg-white/8">
            <Bookmark className="h-4 w-4" />
            Save View
          </Button>
          <Button size="sm" onClick={onCreate} className="h-11 rounded-2xl bg-cyan-300 px-4 text-slate-950 hover:bg-cyan-200">
            <Plus className="h-4 w-4" />
            Create Subtask
          </Button>
        </div>
      </div>
    </div>
  );
}

function FilterSelect({
  label,
  value,
  onValueChange,
  options,
}: {
  label: string;
  value: string;
  onValueChange: (value: string) => void;
  options: string[];
}) {
  return (
    <Select value={value} onValueChange={onValueChange}>
      <SelectTrigger className="h-11 min-w-36 rounded-2xl border-white/8 bg-white/[0.03] text-[var(--eng-text)]">
        <SelectValue placeholder={label} />
      </SelectTrigger>
      <SelectContent>
        {options.map((option) => (
          <SelectItem key={option} value={option}>
            {option === "all" ? label : option.replace(/_/g, " ")}
          </SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}
