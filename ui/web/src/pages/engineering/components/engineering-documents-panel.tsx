import type { EngineeringDocument } from "@/types/engineering";

export function EngineeringDocumentsPanel({
  documents,
  onOpen,
}: {
  documents: EngineeringDocument[];
  onOpen: (docType: string) => void;
}) {
  return (
    <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
      {documents.map((doc) => (
        <button
          key={doc.id}
          type="button"
          onClick={() => onOpen(doc.docType)}
          className="rounded-2xl border border-white/8 bg-black/10 p-4 text-left transition-colors hover:bg-white/6"
        >
          <div className="text-[11px] uppercase tracking-[0.16em] text-[var(--eng-muted)]">{doc.docType.replace(/_/g, " ")}</div>
          <div className="mt-2 text-base font-medium text-[var(--eng-text)]">{doc.title}</div>
          <div className="mt-2 line-clamp-3 text-sm leading-6 text-[var(--eng-muted)]">{doc.contentMarkdown}</div>
        </button>
      ))}
    </div>
  );
}
