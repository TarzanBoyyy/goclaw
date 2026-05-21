import { cn } from "@/lib/utils";

interface LinearProgressProps {
  value: number;
  showPercent?: boolean;
  size?: "sm" | "md";
  className?: string;
}

export function LinearProgress({ value, showPercent = false, size = "sm", className }: LinearProgressProps) {
  const clamped = Math.min(100, Math.max(0, value));
  const trackClass = size === "sm" ? "h-1" : "h-1.5";

  return (
    <div className={cn("flex items-center gap-1.5", className)}>
      <div className={cn("flex-1 overflow-hidden rounded-full bg-muted", trackClass)}>
        <div
          className={cn("h-full rounded-full bg-primary transition-all duration-300", trackClass)}
          style={{ width: `${clamped}%` }}
        />
      </div>
      {showPercent && (
        <span className="shrink-0 text-xs tabular-nums text-muted-foreground">{clamped}%</span>
      )}
    </div>
  );
}
