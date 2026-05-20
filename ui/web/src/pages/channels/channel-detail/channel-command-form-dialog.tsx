import { useState, useEffect } from "react";
import { useTranslation } from "react-i18next";
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { ChannelCommandData, CreateCommandInput } from "../hooks/use-channel-commands";
import { normalizeTelegramCommand } from "../hooks/use-channel-commands";

const DEFAULT_HANDLER_KEYS = [
  "PM_NEW_TASK",
  "PM_CONFIRM_TASK",
  "PM_UPDATE_TASK_DRAFT",
  "PM_CANCEL_TASK_DRAFT",
  "PM_TASK_DRAFT_STATUS",
  "PM_HELP",
];

const SCOPE_TYPES = [
  "default",
  "all_private_chats",
  "all_group_chats",
  "all_chat_administrators",
  "chat",
];

interface CommandFormDialogProps {
  open: boolean;
  onClose: () => void;
  onSubmit: (input: CreateCommandInput) => Promise<void>;
  initial?: ChannelCommandData | null;
}

export function CommandFormDialog({ open, onClose, onSubmit, initial }: CommandFormDialogProps) {
  const { t } = useTranslation("channels");
  const isEdit = !!initial;

  const [command, setCommand] = useState("");
  const [description, setDescription] = useState("");
  const [agentId, setAgentId] = useState("pm-agent");
  const [handlerKey, setHandlerKey] = useState("PM_NEW_TASK");
  const [enabled, setEnabled] = useState(true);
  const [scopeType, setScopeType] = useState("default");
  const [saving, setSaving] = useState(false);
  const [errors, setErrors] = useState<Record<string, string>>({});

  useEffect(() => {
    if (open) {
      if (initial) {
        setCommand(initial.command);
        setDescription(initial.description);
        setAgentId(initial.agent_id || "pm-agent");
        setHandlerKey(initial.handler_key || "PM_NEW_TASK");
        setEnabled(initial.enabled);
        setScopeType(initial.scope_type || "default");
      } else {
        setCommand("");
        setDescription("");
        setAgentId("pm-agent");
        setHandlerKey("PM_NEW_TASK");
        setEnabled(true);
        setScopeType("default");
      }
      setErrors({});
    }
  }, [open, initial]);

  const validate = (): boolean => {
    const errs: Record<string, string> = {};
    const normalized = normalizeTelegramCommand(command);
    if (!normalized || !/^[a-z0-9_]{1,32}$/.test(normalized)) {
      errs.command = t("detail.commands.form.errors.commandInvalid");
    }
    if (!description.trim()) {
      errs.description = t("detail.commands.form.errors.descriptionRequired");
    } else if (description.length > 256) {
      errs.description = t("detail.commands.form.errors.descriptionTooLong");
    }
    setErrors(errs);
    return Object.keys(errs).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!validate()) return;
    setSaving(true);
    try {
      await onSubmit({
        command: normalizeTelegramCommand(command),
        description: description.trim(),
        agent_id: agentId,
        handler_key: handlerKey,
        enabled,
        scope_type: scopeType,
      });
      onClose();
    } catch {
      // error handled by hook
    } finally {
      setSaving(false);
    }
  };

  return (
    <Dialog open={open} onOpenChange={(v) => { if (!v) onClose(); }}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>
            {isEdit ? t("detail.commands.form.editTitle") : t("detail.commands.form.addTitle")}
          </DialogTitle>
        </DialogHeader>

        <form onSubmit={handleSubmit} className="space-y-4">
          {/* Command */}
          <div className="space-y-1.5">
            <Label htmlFor="cmd-command">{t("detail.commands.form.command")} *</Label>
            <div className="flex items-center gap-1">
              <span className="text-muted-foreground text-sm">/</span>
              <Input
                id="cmd-command"
                value={command}
                onChange={(e) => setCommand(e.target.value)}
                onBlur={() => setCommand(normalizeTelegramCommand(command))}
                placeholder="newtask"
                className="text-base md:text-sm"
                maxLength={32}
              />
            </div>
            {errors.command && (
              <p className="text-xs text-destructive">{errors.command}</p>
            )}
          </div>

          {/* Description */}
          <div className="space-y-1.5">
            <Label htmlFor="cmd-description">{t("detail.commands.form.description")} *</Label>
            <Input
              id="cmd-description"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder={t("detail.commands.form.descriptionPlaceholder")}
              className="text-base md:text-sm"
              maxLength={256}
            />
            {errors.description && (
              <p className="text-xs text-destructive">{errors.description}</p>
            )}
          </div>

          {/* Agent ID */}
          <div className="space-y-1.5">
            <Label htmlFor="cmd-agent">{t("detail.commands.form.agentId")}</Label>
            <Input
              id="cmd-agent"
              value={agentId}
              onChange={(e) => setAgentId(e.target.value)}
              placeholder="pm-agent"
              className="text-base md:text-sm"
            />
          </div>

          {/* Handler Key */}
          <div className="space-y-1.5">
            <Label>{t("detail.commands.form.handlerKey")}</Label>
            <Select value={handlerKey} onValueChange={setHandlerKey}>
              <SelectTrigger className="text-base md:text-sm">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {DEFAULT_HANDLER_KEYS.map((k) => (
                  <SelectItem key={k} value={k}>{k}</SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          {/* Scope Type */}
          <div className="space-y-1.5">
            <Label>{t("detail.commands.form.scopeType")}</Label>
            <Select value={scopeType} onValueChange={setScopeType}>
              <SelectTrigger className="text-base md:text-sm">
                <SelectValue />
              </SelectTrigger>
              <SelectContent>
                {SCOPE_TYPES.map((s) => (
                  <SelectItem key={s} value={s}>{s}</SelectItem>
                ))}
              </SelectContent>
            </Select>
          </div>

          {/* Enabled */}
          <div className="flex items-center justify-between">
            <Label htmlFor="cmd-enabled">{t("detail.commands.form.enabled")}</Label>
            <Switch
              id="cmd-enabled"
              checked={enabled}
              onCheckedChange={setEnabled}
            />
          </div>

          <DialogFooter>
            <Button type="button" variant="outline" onClick={onClose} disabled={saving}>
              {t("detail.commands.form.cancel")}
            </Button>
            <Button type="submit" disabled={saving}>
              {saving
                ? t("detail.commands.form.saving")
                : isEdit
                  ? t("detail.commands.form.update")
                  : t("detail.commands.form.create")}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
