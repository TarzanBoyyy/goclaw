import { useState } from "react";
import { useTranslation } from "react-i18next";
import {
  Plus, RefreshCw, Upload, Loader2, Pencil, Trash2, Terminal,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { EmptyState } from "@/components/shared/empty-state";
import { CommandFormDialog } from "./channel-command-form-dialog";
import {
  useChannelCommands,
  type ChannelCommandData,
  type CreateCommandInput,
} from "../hooks/use-channel-commands";
import type { ChannelInstanceData } from "@/types/channel";

interface ChannelCommandsTabProps {
  instance: ChannelInstanceData;
}

export function ChannelCommandsTab({ instance }: ChannelCommandsTabProps) {
  const { t } = useTranslation("channels");
  const isTelegram = instance.channel_type === "telegram";

  const {
    commands,
    loading,
    refetch,
    createCommand,
    updateCommand,
    toggleEnabled,
    deleteCommand,
    seedDefaults,
    syncToTelegram,
  } = useChannelCommands(isTelegram ? instance.id : undefined);

  const [formOpen, setFormOpen] = useState(false);
  const [editTarget, setEditTarget] = useState<ChannelCommandData | null>(null);
  const [syncing, setSyncing] = useState(false);
  const [seeding, setSeeding] = useState(false);

  if (!isTelegram) {
    return (
      <div className="rounded-lg border border-dashed p-8 text-center text-sm text-muted-foreground">
        {t("detail.commands.notSupported")}
      </div>
    );
  }

  const handleAdd = () => {
    setEditTarget(null);
    setFormOpen(true);
  };

  const handleEdit = (cmd: ChannelCommandData) => {
    setEditTarget(cmd);
    setFormOpen(true);
  };

  const handleFormSubmit = async (input: CreateCommandInput) => {
    if (editTarget) {
      await updateCommand(editTarget.id, input);
    } else {
      await createCommand(input);
    }
  };

  const handleToggle = async (cmd: ChannelCommandData) => {
    await toggleEnabled(cmd.id, !cmd.enabled);
  };

  const handleDelete = async (cmd: ChannelCommandData) => {
    if (!confirm(t("detail.commands.confirmDelete", { command: cmd.command }))) return;
    await deleteCommand(cmd.id);
  };

  const handleSeedDefaults = async () => {
    setSeeding(true);
    try {
      await seedDefaults();
    } finally {
      setSeeding(false);
    }
  };

  const handleSync = async () => {
    setSyncing(true);
    try {
      await syncToTelegram();
    } finally {
      setSyncing(false);
    }
  };

  const formatSynced = (ts?: string) => {
    if (!ts) return "—";
    try {
      return new Date(ts).toLocaleString();
    } catch {
      return ts;
    }
  };

  return (
    <div className="space-y-5">
      {/* Header */}
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div>
          <h3 className="text-sm font-semibold">
            {t("detail.commands.title")}
          </h3>
          <p className="mt-0.5 text-xs text-muted-foreground">
            {t("detail.commands.subtitle")}
          </p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            onClick={handleSeedDefaults}
            disabled={seeding}
          >
            {seeding
              ? <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
              : <Plus className="mr-1.5 h-3.5 w-3.5" />}
            {t("detail.commands.seedDefaults")}
          </Button>
          <Button
            variant="outline"
            size="sm"
            onClick={handleSync}
            disabled={syncing}
          >
            {syncing
              ? <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" />
              : <Upload className="mr-1.5 h-3.5 w-3.5" />}
            {t("detail.commands.syncToTelegram")}
          </Button>
          <Button size="sm" onClick={handleAdd}>
            <Plus className="mr-1.5 h-3.5 w-3.5" />
            {t("detail.commands.addCommand")}
          </Button>
          <Button
            variant="ghost"
            size="icon"
            className="h-8 w-8"
            onClick={() => refetch()}
            disabled={loading}
          >
            {loading
              ? <Loader2 className="h-3.5 w-3.5 animate-spin" />
              : <RefreshCw className="h-3.5 w-3.5" />}
          </Button>
        </div>
      </div>

      {/* Table or empty state */}
      {commands.length === 0 && !loading ? (
        <EmptyState
          icon={Terminal}
          title={t("detail.commands.emptyTitle")}
          description={t("detail.commands.emptyDescription")}
          action={
            <div className="flex flex-wrap gap-2 justify-center">
              <Button variant="outline" size="sm" onClick={handleSeedDefaults} disabled={seeding}>
                {seeding ? <Loader2 className="mr-1.5 h-3.5 w-3.5 animate-spin" /> : <Plus className="mr-1.5 h-3.5 w-3.5" />}
                {t("detail.commands.seedDefaults")}
              </Button>
              <Button size="sm" onClick={handleAdd}>
                <Plus className="mr-1.5 h-3.5 w-3.5" />
                {t("detail.commands.addCommand")}
              </Button>
            </div>
          }
        />
      ) : (
        <div className="overflow-x-auto rounded-md border">
          <table className="w-full min-w-[700px] text-sm">
            <thead>
              <tr className="border-b bg-muted/50">
                <th className="px-3 py-2 text-left font-medium text-xs uppercase tracking-wide text-muted-foreground">
                  {t("detail.commands.columns.command")}
                </th>
                <th className="px-3 py-2 text-left font-medium text-xs uppercase tracking-wide text-muted-foreground">
                  {t("detail.commands.columns.description")}
                </th>
                <th className="px-3 py-2 text-left font-medium text-xs uppercase tracking-wide text-muted-foreground">
                  {t("detail.commands.columns.agent")}
                </th>
                <th className="px-3 py-2 text-left font-medium text-xs uppercase tracking-wide text-muted-foreground">
                  {t("detail.commands.columns.handler")}
                </th>
                <th className="px-3 py-2 text-left font-medium text-xs uppercase tracking-wide text-muted-foreground">
                  {t("detail.commands.columns.enabled")}
                </th>
                <th className="px-3 py-2 text-left font-medium text-xs uppercase tracking-wide text-muted-foreground">
                  {t("detail.commands.columns.scope")}
                </th>
                <th className="px-3 py-2 text-left font-medium text-xs uppercase tracking-wide text-muted-foreground">
                  {t("detail.commands.columns.lastSynced")}
                </th>
                <th className="px-3 py-2 w-16" />
              </tr>
            </thead>
            <tbody>
              {commands.map((cmd) => (
                <tr key={cmd.id} className="border-b last:border-0 hover:bg-muted/20">
                  <td className="px-3 py-2 font-mono text-sm font-medium">
                    /{cmd.command}
                  </td>
                  <td className="px-3 py-2 text-muted-foreground max-w-[200px] truncate">
                    {cmd.description}
                  </td>
                  <td className="px-3 py-2 font-mono text-xs text-muted-foreground">
                    {cmd.agent_id || "—"}
                  </td>
                  <td className="px-3 py-2 font-mono text-xs text-muted-foreground">
                    {cmd.handler_key || "—"}
                  </td>
                  <td className="px-3 py-2">
                    <Switch
                      checked={cmd.enabled}
                      onCheckedChange={() => handleToggle(cmd)}
                      aria-label={cmd.enabled ? t("detail.commands.disable") : t("detail.commands.enable")}
                    />
                  </td>
                  <td className="px-3 py-2 text-xs text-muted-foreground">
                    {cmd.scope_type}
                  </td>
                  <td className="px-3 py-2 text-xs text-muted-foreground whitespace-nowrap">
                    {formatSynced(cmd.last_synced_at)}
                  </td>
                  <td className="px-3 py-2">
                    <div className="flex items-center gap-1 justify-end">
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-7 w-7 text-muted-foreground hover:text-foreground"
                        onClick={() => handleEdit(cmd)}
                        title={t("detail.commands.edit")}
                      >
                        <Pencil className="h-3.5 w-3.5" />
                      </Button>
                      <Button
                        variant="ghost"
                        size="icon"
                        className="h-7 w-7 text-muted-foreground hover:text-destructive"
                        onClick={() => handleDelete(cmd)}
                        title={t("detail.commands.delete")}
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </Button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      <CommandFormDialog
        open={formOpen}
        onClose={() => setFormOpen(false)}
        onSubmit={handleFormSubmit}
        initial={editTarget}
      />
    </div>
  );
}
