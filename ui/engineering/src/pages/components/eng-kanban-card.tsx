interface EngKanbanCardProps {
  taskId: string;
  discipline: string;
  title: string;
  parentRef?: string;
  ownerInitials: string;
  ownerName: string;
  timeAgo?: string;
  progress?: number;
  blockedReason?: string;
  status: string;
  draggable?: boolean;
  onDragStart?: () => void;
  onDragEnd?: () => void;
}

const CARD_BADGE_COLORS: Record<string, string> = {
  DRAFT: "var(--eng-gray)",
  CANCELLED: "var(--eng-gray)",
  NEED_CLARIFICATION: "var(--eng-orange)",
  READY: "var(--eng-blue)",
  IN_PROGRESS: "var(--eng-accent-2)",
  IN_REVIEW: "var(--eng-accent)",
  QA_TESTING: "var(--eng-yellow)",
  BLOCKED: "var(--eng-red)",
  COMPLETED: "var(--eng-green)",
};

export function EngKanbanCard({
  taskId,
  discipline,
  title,
  parentRef,
  ownerInitials,
  ownerName,
  timeAgo,
  progress,
  blockedReason,
  status,
  draggable = false,
  onDragStart,
  onDragEnd,
}: EngKanbanCardProps) {
  const accent = CARD_BADGE_COLORS[status] ?? "var(--eng-gray)";

  return (
    <article
      draggable={draggable}
      onDragStart={onDragStart}
      onDragEnd={onDragEnd}
      style={{
        border: "1px solid var(--eng-border)",
        borderRadius: 10,
        background: "color-mix(in oklch, var(--eng-surface-2) 76%, transparent)",
        padding: 10,
        display: "grid",
        gap: 8,
        cursor: draggable ? "grab" : "default",
        transition: "transform 140ms ease, opacity 140ms ease, border-color 140ms ease, box-shadow 140ms ease",
        boxShadow: "0 10px 24px rgb(0 0 0 / 0.14)",
      }}
      className="eng-kanban-card"
    >
      <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 8 }}>
        <span
          style={{
            fontFamily: "var(--font-mono, ui-monospace, SFMono-Regular, Menlo, monospace)",
            fontSize: 11,
            fontWeight: 700,
            letterSpacing: "0.04em",
            color: "var(--eng-fg)",
          }}
        >
          {taskId}
        </span>
        <span
          style={{
            display: "inline-flex",
            alignItems: "center",
            borderRadius: 999,
            padding: "4px 8px",
            fontSize: 10,
            fontWeight: 700,
            letterSpacing: "0.04em",
            textTransform: "uppercase",
            background: `color-mix(in oklch, ${accent} 16%, transparent)`,
            color: accent,
            border: `1px solid color-mix(in oklch, ${accent} 36%, var(--eng-border))`,
          }}
        >
          {discipline}
        </span>
      </div>

      <div style={{ fontSize: 14, fontWeight: 600, lineHeight: 1.45, color: "var(--eng-fg)" }}>{title}</div>

      {parentRef ? (
        <div
          title={parentRef}
          style={{
            fontSize: 12,
            color: "var(--eng-muted)",
            whiteSpace: "nowrap",
            overflow: "hidden",
            textOverflow: "ellipsis",
          }}
        >
          {parentRef}
        </div>
      ) : null}

      <div style={{ display: "flex", alignItems: "center", justifyContent: "space-between", gap: 10 }}>
        <span style={{ display: "inline-flex", alignItems: "center", gap: 8, minWidth: 0 }}>
          <span
            style={{
              width: 22,
              height: 22,
              borderRadius: 999,
              background: "color-mix(in oklch, var(--eng-accent) 55%, var(--eng-surface))",
              color: "white",
              display: "inline-grid",
              placeItems: "center",
              fontSize: 10,
              fontWeight: 700,
              flexShrink: 0,
            }}
          >
            {ownerInitials}
          </span>
          <span
            style={{
              minWidth: 0,
              fontSize: 12,
              color: "var(--eng-fg)",
              whiteSpace: "nowrap",
              overflow: "hidden",
              textOverflow: "ellipsis",
            }}
          >
            {ownerName}
          </span>
        </span>

        {typeof progress === "number" ? (
          <span
            style={{
              display: "inline-flex",
              alignItems: "center",
              borderRadius: 999,
              padding: "4px 8px",
              fontSize: 11,
              fontWeight: 700,
              background: "color-mix(in oklch, var(--eng-accent-2) 16%, transparent)",
              color: "var(--eng-accent-2)",
              border: "1px solid color-mix(in oklch, var(--eng-accent-2) 36%, var(--eng-border))",
              flexShrink: 0,
            }}
          >
            {progress}%
          </span>
        ) : timeAgo ? (
          <span style={{ fontSize: 12, color: "var(--eng-muted)", flexShrink: 0 }}>{timeAgo}</span>
        ) : null}
      </div>

      {blockedReason ? (
        <div
          style={{
            marginTop: 2,
            paddingTop: 8,
            borderTop: "1px solid color-mix(in oklch, var(--eng-red) 28%, var(--eng-border))",
            color: "var(--eng-red)",
            fontSize: 12,
            lineHeight: 1.45,
          }}
        >
          {blockedReason}
        </div>
      ) : null}
    </article>
  );
}

export type { EngKanbanCardProps };
