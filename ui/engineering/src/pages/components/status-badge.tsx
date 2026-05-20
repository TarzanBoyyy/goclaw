import { cn } from "@/lib/utils";

interface StatusBadgeProps {
  status: string;
  className?: string;
}

function getStatusVars(status: string) {
  switch (status) {
    case "READY":
      return { bg: "var(--eng-blue)", fg: "oklch(16% 0.03 250)" };
    case "IN_PROGRESS":
      return { bg: "var(--eng-accent-2)", fg: "oklch(16% 0.03 220)" };
    case "IN_REVIEW":
    case "MERGED":
      return { bg: "var(--eng-accent)", fg: "oklch(18% 0.05 292)" };
    case "QA_TESTING":
      return { bg: "var(--eng-yellow)", fg: "oklch(20% 0.04 88)" };
    case "BLOCKED":
    case "CHANGES_REQUESTED":
    case "Failed":
      return { bg: "var(--eng-red)", fg: "oklch(18% 0.05 28)" };
    case "COMPLETED":
    case "DONE":
    case "Connected":
    case "Passing":
    case "synced":
      return { bg: "var(--eng-green)", fg: "oklch(18% 0.05 148)" };
    case "NEED_CLARIFICATION":
      return { bg: "var(--eng-orange)", fg: "oklch(20% 0.05 58)" };
    case "DRAFT":
    case "CANCELLED":
    default:
      return { bg: "var(--eng-gray)", fg: "var(--eng-fg)" };
  }
}

export function StatusBadge({ status, className }: StatusBadgeProps) {
  const vars = getStatusVars(status);

  return (
    <span
      className={cn(className)}
      style={{
        display: "inline-flex",
        alignItems: "center",
        gap: 6,
        borderRadius: 999,
        padding: "4px 10px",
        fontSize: 11,
        fontWeight: 700,
        letterSpacing: "0.04em",
        textTransform: "uppercase",
        background: `color-mix(in oklch, ${vars.bg} 18%, transparent)`,
        color: vars.bg === "var(--eng-gray)" ? "var(--eng-muted)" : vars.bg,
        border: `1px solid color-mix(in oklch, ${vars.bg} 42%, var(--eng-border))`,
      }}
    >
      <span
        aria-hidden="true"
        style={{
          width: 6,
          height: 6,
          borderRadius: 999,
          background: vars.bg,
          boxShadow: `0 0 0 3px color-mix(in oklch, ${vars.bg} 18%, transparent)`,
        }}
      />
      {status.replace(/_/g, " ")}
    </span>
  );
}
