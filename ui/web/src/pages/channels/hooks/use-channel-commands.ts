import { useCallback } from "react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useHttp } from "@/hooks/use-ws";
import { queryKeys } from "@/lib/query-keys";
import { toast } from "@/stores/use-toast-store";
import i18next from "i18next";
import { userFriendlyError } from "@/lib/error-utils";

export interface ChannelCommandData {
  id: string;
  channel_id: string;
  tenant_id?: string;
  command: string;
  description: string;
  agent_id: string;
  handler_key: string;
  enabled: boolean;
  scope_type: string;
  scope_chat_id?: string;
  last_synced_at?: string;
  created_at: string;
  updated_at: string;
}

export interface CreateCommandInput {
  command: string;
  description: string;
  agent_id?: string;
  handler_key?: string;
  enabled?: boolean;
  scope_type?: string;
  scope_chat_id?: string;
}

export interface UpdateCommandInput {
  command?: string;
  description?: string;
  agent_id?: string;
  handler_key?: string;
  enabled?: boolean;
  scope_type?: string;
  scope_chat_id?: string;
}

export interface SyncResult {
  ok: boolean;
  syncedCount: number;
  commands: { command: string; description: string }[];
}

/** Strips leading slash and normalizes a Telegram command string. */
export function normalizeTelegramCommand(s: string): string {
  s = s.trim().replace(/^\/+/, "").toLowerCase();
  s = s.replace(/[^a-z0-9_]/g, "_");
  return s.slice(0, 32);
}

export function useChannelCommands(channelId: string | undefined) {
  const http = useHttp();
  const queryClient = useQueryClient();

  const { data, isLoading: loading, refetch } = useQuery({
    queryKey: queryKeys.channels.commands(channelId ?? ""),
    queryFn: async () => {
      const res = await http.get<{ commands: ChannelCommandData[] }>(
        `/v1/channels/instances/${channelId}/commands`,
      );
      return res.commands ?? [];
    },
    staleTime: 30_000,
    enabled: !!channelId,
  });

  const commands = data ?? [];

  const invalidate = useCallback(() => {
    queryClient.invalidateQueries({
      queryKey: queryKeys.channels.commands(channelId ?? ""),
    });
  }, [queryClient, channelId]);

  const createCommand = useCallback(
    async (input: CreateCommandInput) => {
      if (!channelId) return;
      try {
        await http.post(`/v1/channels/instances/${channelId}/commands`, input);
        await invalidate();
        toast.success(i18next.t("channels:detail.commands.toast.created"));
      } catch (err) {
        toast.error(i18next.t("channels:detail.commands.toast.failedCreate"), userFriendlyError(err));
        throw err;
      }
    },
    [channelId, http, invalidate],
  );

  const updateCommand = useCallback(
    async (commandId: string, input: UpdateCommandInput) => {
      if (!channelId) return;
      try {
        await http.patch(
          `/v1/channels/instances/${channelId}/commands/${commandId}`,
          input,
        );
        await invalidate();
        toast.success(i18next.t("channels:detail.commands.toast.updated"));
      } catch (err) {
        toast.error(i18next.t("channels:detail.commands.toast.failedUpdate"), userFriendlyError(err));
        throw err;
      }
    },
    [channelId, http, invalidate],
  );

  const toggleEnabled = useCallback(
    async (commandId: string, enabled: boolean) => {
      if (!channelId) return;
      try {
        await http.patch(
          `/v1/channels/instances/${channelId}/commands/${commandId}/disable`,
          { enabled },
        );
        await invalidate();
      } catch (err) {
        toast.error(i18next.t("channels:detail.commands.toast.failedUpdate"), userFriendlyError(err));
        throw err;
      }
    },
    [channelId, http, invalidate],
  );

  const deleteCommand = useCallback(
    async (commandId: string) => {
      if (!channelId) return;
      try {
        await http.delete(
          `/v1/channels/instances/${channelId}/commands/${commandId}`,
        );
        await invalidate();
        toast.success(i18next.t("channels:detail.commands.toast.deleted"));
      } catch (err) {
        toast.error(i18next.t("channels:detail.commands.toast.failedDelete"), userFriendlyError(err));
        throw err;
      }
    },
    [channelId, http, invalidate],
  );

  const seedDefaults = useCallback(
    async () => {
      if (!channelId) return;
      try {
        await http.post(
          `/v1/channels/instances/${channelId}/commands/seed-defaults`,
          {},
        );
        await invalidate();
        toast.success(i18next.t("channels:detail.commands.toast.seeded"));
      } catch (err) {
        toast.error(i18next.t("channels:detail.commands.toast.failedSeed"), userFriendlyError(err));
        throw err;
      }
    },
    [channelId, http, invalidate],
  );

  const syncToTelegram = useCallback(
    async (): Promise<SyncResult | null> => {
      if (!channelId) return null;
      try {
        const res = await http.post<SyncResult>(
          `/v1/channels/instances/${channelId}/commands/sync`,
          {},
        );
        await invalidate();
        toast.success(
          i18next.t("channels:detail.commands.toast.synced", { count: res.syncedCount }),
        );
        return res;
      } catch (err) {
        toast.error(i18next.t("channels:detail.commands.toast.failedSync"), userFriendlyError(err));
        throw err;
      }
    },
    [channelId, http, invalidate],
  );

  return {
    commands,
    loading,
    refetch,
    createCommand,
    updateCommand,
    toggleEnabled,
    deleteCommand,
    seedDefaults,
    syncToTelegram,
  };
}
