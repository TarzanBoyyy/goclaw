import { cn } from "@/lib/utils";

interface IdLabelProps {
  children: React.ReactNode;
  className?: string;
}

export function IdLabel({ children, className }: IdLabelProps) {
  return (
    <span className={cn(
      "font-mono text-[11px] text-muted-foreground",
      className,
    )}>
      {children}
    </span>
  );
}
