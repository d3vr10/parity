import { MicOffIcon, TypeIcon, VideoIcon, Volume2Icon } from "lucide-react";
import { cn } from "../../lib/utils";
import { HealthIcon, healthCopy, levelLabel, type Level, type ConnectionHealth } from "./stage";

function LevelIcon({ level }: { level: Level }) {
  const Icon = level === "text" ? TypeIcon : level === "voice" ? Volume2Icon : VideoIcon;
  return <Icon className="size-3 shrink-0 opacity-80" aria-hidden />;
}

export function CallTopChip({
  youLevel,
  themLevel,
  themHealth,
  youMuted,
  themMuted,
  className,
}: {
  youLevel: Level;
  themLevel: Level;
  themHealth: ConnectionHealth;
  youMuted?: boolean;
  themMuted?: boolean;
  className?: string;
}) {
  return (
    <div
      className={cn(
        "flex max-w-[calc(100%-6.5rem)] items-center gap-2 rounded-full border border-border/80 bg-card/85 px-2.5 py-1.5 text-caption font-semibold shadow-soft backdrop-blur-md",
        className,
      )}
      aria-label={`You ${levelLabel[youLevel]}, them ${levelLabel[themLevel]}`}
    >
      <span className="flex items-center gap-1.5">
        <span className="size-2 shrink-0 rounded-full bg-you" aria-hidden />
        <LevelIcon level={youLevel} />
        <span className="text-you-ink">You: {levelLabel[youLevel]}</span>
        {youMuted ? <MicOffIcon className="size-3.5 text-muted-foreground" aria-label="You are muted" /> : null}
      </span>
      <span className="h-3 w-px bg-border" aria-hidden />
      <span className="flex min-w-0 items-center gap-1.5">
        <span className="size-2 shrink-0 rounded-full bg-them" aria-hidden />
        <LevelIcon level={themLevel} />
        <span className="truncate text-them-ink">Them: {levelLabel[themLevel]}</span>
        {themMuted ? <MicOffIcon className="size-3.5 text-muted-foreground" aria-label="They are muted" /> : null}
        <span title={healthCopy[themHealth]}>
          <HealthIcon health={themHealth} />
          <span className="sr-only">{healthCopy[themHealth]}</span>
        </span>
      </span>
    </div>
  );
}