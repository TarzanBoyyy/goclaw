import type { ChatMessage } from "@/types/chat";

interface SystemNotificationProps {
  message: ChatMessage;
  onViewTasks?: () => void;
}

export function SystemNotification({ message, onViewTasks }: SystemNotificationProps) {
  const isTaskEvent = message.notificationType?.startsWith("team.task.");

  return (
    <div className="flex items-center gap-3 py-2 text-xs text-muted-foreground">
      <div className="h-px flex-1 bg-border" />
      <span className="shrink-0 whitespace-nowrap">{message.content}</span>
      {isTaskEvent && onViewTasks && (
        <button
          type="button"
          onClick={onViewTasks}
          className="shrink-0 whitespace-nowrap text-primary underline-offset-2 hover:underline"
        >
          View tasks
        </button>
      )}
      <div className="h-px flex-1 bg-border" />
    </div>
  );
}
