import { useTranslation } from "react-i18next";
import { Label } from "@/components/ui/label";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Switch } from "@/components/ui/switch";
import { ENGINEERING_STATUSES, ENGINEERING_SUBTASK_TYPES, type KanbanFilter } from "@/types/engineering";

interface EngineeringBoardToolbarProps {
  filter: KanbanFilter;
  onChange: (f: KanbanFilter) => void;
}

export function EngineeringBoardToolbar({ filter, onChange }: EngineeringBoardToolbarProps) {
  const { t } = useTranslation("engineering");
  const statusValue = filter.status ?? "__all__";
  const typeValue = filter.subtaskType ?? "__all__";

  const prettify = (value: string) => value.split("_").map((part) => part.charAt(0).toUpperCase() + part.slice(1)).join(" ");

  return (
    <div className="flex flex-wrap items-end gap-3 rounded-xl border bg-card p-3">
      <div className="min-w-[220px] flex-1">
        <Label className="mb-1 block text-xs text-muted-foreground">{t("search", { defaultValue: "Search" })}</Label>
        <Input
          value={filter.search ?? ""}
          onChange={(event) => onChange({ ...filter, search: event.target.value })}
          placeholder={t("searchPlaceholder", { defaultValue: "Search subtasks" })}
          className="text-base md:text-sm"
        />
      </div>

      <div className="min-w-[180px]">
        <Label className="mb-1 block text-xs text-muted-foreground">{t("status", { defaultValue: "Status" })}</Label>
        <Select
          value={statusValue}
          onValueChange={(value) => onChange({ ...filter, status: value === "__all__" ? undefined : (value as KanbanFilter["status"]) })}
        >
          <SelectTrigger className="w-full text-base md:text-sm">
            <SelectValue placeholder={t("all", { defaultValue: "All" })} />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="__all__">{t("all", { defaultValue: "All" })}</SelectItem>
            {ENGINEERING_STATUSES.map((status) => (
              <SelectItem key={status} value={status}>
                {t(`status.${status}`, { defaultValue: prettify(status) })}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <div className="min-w-[180px]">
        <Label className="mb-1 block text-xs text-muted-foreground">{t("subtaskType", { defaultValue: "Type" })}</Label>
        <Select
          value={typeValue}
          onValueChange={(value) => onChange({ ...filter, subtaskType: value === "__all__" ? undefined : value })}
        >
          <SelectTrigger className="w-full text-base md:text-sm">
            <SelectValue placeholder={t("all", { defaultValue: "All" })} />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="__all__">{t("all", { defaultValue: "All" })}</SelectItem>
            {ENGINEERING_SUBTASK_TYPES.map((type) => (
              <SelectItem key={type} value={type}>
                {t(`types.${type}`, { defaultValue: prettify(type) })}
              </SelectItem>
            ))}
          </SelectContent>
        </Select>
      </div>

      <div className="min-w-[180px] flex-1">
        <Label className="mb-1 block text-xs text-muted-foreground">{t("owner", { defaultValue: "Owner" })}</Label>
        <Input
          value={filter.ownerAgentId ?? ""}
          onChange={(event) => onChange({ ...filter, ownerAgentId: event.target.value || undefined })}
          placeholder={t("ownerPlaceholder", { defaultValue: "Owner agent ID" })}
          className="text-base md:text-sm"
        />
      </div>

      <label className="flex items-center gap-2 rounded-md border px-3 py-2">
        <Switch
          checked={!!filter.blocked}
          onCheckedChange={(checked) => onChange({ ...filter, blocked: checked ? true : undefined })}
        />
        <span className="text-sm">{t("blockedOnly", { defaultValue: "Blocked only" })}</span>
      </label>

      <label className="flex items-center gap-2 rounded-md border px-3 py-2">
        <Switch
          checked={!!filter.hasPR}
          onCheckedChange={(checked) => onChange({ ...filter, hasPR: checked ? true : undefined })}
        />
        <span className="text-sm">{t("hasPR", { defaultValue: "Has PR" })}</span>
      </label>
    </div>
  );
}
