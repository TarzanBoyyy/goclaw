import { useMemo, useState } from "react";
import { useTranslation } from "react-i18next";
import { Loader2 } from "lucide-react";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Button } from "@/components/ui/button";
import { MarkdownRenderer } from "@/components/shared/markdown-renderer";
import { engineeringApi } from "@/api/engineering";
import { useHttp } from "@/hooks/use-ws";
import { toast } from "@/stores/use-toast-store";
import { formatDate } from "@/lib/format";
import type { EngineeringDocument } from "@/types/engineering";

interface EngineeringMarkdownModalProps {
  open: boolean;
  onClose: () => void;
  taskId: string;
  documents: EngineeringDocument[];
  initialDocType?: string;
  onSaved?: () => void;
}

export function EngineeringMarkdownModal({
  open,
  onClose,
  taskId,
  documents,
  initialDocType,
  onSaved,
}: EngineeringMarkdownModalProps) {
  const { t } = useTranslation("engineering");
  const http = useHttp();
  const [activeDocType, setActiveDocType] = useState(initialDocType ?? documents[0]?.docType ?? "");
  const [editMode, setEditMode] = useState(false);
  const [editContent, setEditContent] = useState("");
  const [saving, setSaving] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);
  const [localDocuments, setLocalDocuments] = useState(documents);

  const activeDocument = useMemo(
    () => localDocuments.find((doc) => doc.docType === activeDocType) ?? localDocuments[0],
    [activeDocType, localDocuments],
  );

  const isDirty = editMode && editContent !== (activeDocument?.contentMarkdown ?? "");

  const handleOpenChange = (nextOpen: boolean) => {
    if (!nextOpen) {
      if (isDirty && !window.confirm(t("doc.unsavedChanges", { defaultValue: "You have unsaved changes." }) + " " + t("doc.discardChanges", { defaultValue: "Discard changes?" }))) {
        return;
      }
      onClose();
    }
  };

  const handleEdit = () => {
    if (!activeDocument) return;
    setEditContent(activeDocument.contentMarkdown);
    setEditMode(true);
  };

  const handleCancel = () => {
    setEditMode(false);
    setEditContent(activeDocument?.contentMarkdown ?? "");
  };

  const handleSave = async () => {
    if (!activeDocument) return;
    setSaving(true);
    setSaveError(null);
    try {
      const updated = await engineeringApi.upsertDocument(http, taskId, {
        docType: activeDocument.docType,
        title: activeDocument.title,
        contentMarkdown: editContent,
      });
      setLocalDocuments((current) => current.map((doc) => (doc.docType === updated.docType ? updated : doc)));
      setEditMode(false);
      toast.success(t("doc.saved", { defaultValue: "Document saved" }));
      onSaved?.();
    } catch (e) {
      setSaveError(e instanceof Error ? e.message : "Failed to save document");
    } finally {
      setSaving(false);
    }
  };

  if (localDocuments.length === 0) return null;

  return (
    <Dialog open={open} onOpenChange={handleOpenChange}>
      <DialogContent className="flex max-h-[90vh] flex-col max-sm:inset-0 max-sm:translate-x-0 max-sm:translate-y-0 max-sm:rounded-none sm:max-w-4xl pointer-events-auto">
        <DialogHeader className="flex-row items-center justify-between gap-2 pb-2 text-left">
          <DialogTitle className="text-base">{t("modal.viewDocument")}</DialogTitle>
          <div className="ml-auto flex items-center gap-2">
            {!editMode ? (
              <Button variant="outline" size="sm" onClick={handleEdit}>
                {t("modal.edit")}
              </Button>
            ) : (
              <>
                <Button variant="outline" size="sm" onClick={handleCancel}>
                  {t("modal.cancel")}
                </Button>
                <Button size="sm" onClick={handleSave} disabled={saving} className="gap-1.5">
                  {saving && <Loader2 className="h-3.5 w-3.5 animate-spin" />}
                  {t("modal.save")}
                </Button>
              </>
            )}
          </div>
        </DialogHeader>

        <Tabs
          value={activeDocType}
          onValueChange={(value) => {
            setActiveDocType(value);
            setEditMode(false);
            setEditContent("");
          }}
          className="flex min-h-0 flex-1 flex-col"
        >
          <TabsList className="w-full flex-wrap justify-start overflow-x-auto">
            {localDocuments.map((doc) => (
              <TabsTrigger key={doc.docType} value={doc.docType} className="flex-none">
                {t(`docType.${doc.docType}`, { defaultValue: doc.docType })}
              </TabsTrigger>
            ))}
          </TabsList>

          {localDocuments.map((doc) => (
            <TabsContent key={doc.docType} value={doc.docType} className="mt-3 min-h-0 flex-1 overflow-hidden">
              <div className="flex h-full min-h-0 flex-col gap-3">
                {editMode && doc.docType === activeDocType ? (
                  <div className="flex flex-1 flex-col gap-2">
                    <textarea
                      value={editContent}
                      onChange={(event) => { setEditContent(event.target.value); setSaveError(null); }}
                      className="flex-1 min-h-[50vh] w-full resize-none rounded-md border bg-background p-3 font-mono text-base md:text-sm"
                    />
                    {saveError && (
                      <p className="rounded-md border border-destructive/30 bg-destructive/5 px-3 py-2 text-xs text-destructive">{saveError}</p>
                    )}
                  </div>
                ) : (
                  <div className="flex-1 overflow-y-auto rounded-md border bg-background p-3">
                    <MarkdownRenderer content={doc.contentMarkdown} />
                  </div>
                )}

                <div className="flex items-center justify-between gap-3 border-t pt-2 text-xs text-muted-foreground">
                  <span>{t("modal.version", { version: doc.version })}</span>
                  <span>·</span>
                  <span>{t("modal.updated", { date: formatDate(doc.updatedAt) })}</span>
                </div>
              </div>
            </TabsContent>
          ))}
        </Tabs>
      </DialogContent>
    </Dialog>
  );
}
