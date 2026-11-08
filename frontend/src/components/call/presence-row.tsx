import { TypeIcon, VideoIcon, Volume2Icon } from "lucide-react";
import { cn } from "../../lib/utils";
import { HealthIcon, healthCopy, levelLabel, type Level, type StageProps } from "./stage";

function LevelIcon({ level }: { level: Level }) {
  const Icon = level === "text" ? TypeIcon : level === "voice" ? Volume2Icon : VideoIcon;
  return <Icon className="size-3.5 shrink-0" aria-hidden />;
}

export type PresenceRowProps = Pick<StageProps, "who" | "level" | "health" | "seed"> & {
  typing?: boolean;
  className?: string;
};

export function PresenceRow({ who, level, health, seed = "neutral-call", typing, className }: PresenceRowProps) {
  const isYou = who === "you";
  const color = isYou ? "var(--you)" : "var(--them)";
  const tint = isYou ? "var(--you-tint)" : "var(--them-tint)";
  const label = isYou ? "You" : "Your match";

  return (
    <div
      className={cn(
        "flex h-12 shrink-0 items-center gap-2.5 rounded-panel border bg-card px-3 shadow-soft",
        isYou ? "border-you/40" : "border-them/40",
        className,
      )}
      aria-label={`${label}, ${levelLabel[level]}`}
    >
      <span
        className="size-7 shrink-0 rounded-full border-2"
        style={{ borderColor: color, background: tint }}
        aria-hidden
        title={seed}
      />
      <div
        className={cn(
          "flex min-h-8 items-center gap-1.5 rounded-full border bg-card px-2.5 text-caption font-bold",
          isYou ? "border-you/50 text-you-ink" : "border-them/50 text-them-ink",
        )}
      >
        <LevelIcon level={level} />
        <span>{levelLabel[level]}</span>
        <span title={healthCopy[health]}>
          <HealthIcon health={health} />
          <span className="sr-only">{healthCopy[health]}</span>
        </span>
      </div>
      {isYou ? <span className="text-caption text-muted-foreground">You</span> : null}
      {typing ? (
        <span className="ml-auto flex items-center gap-1 text-caption text-muted-foreground" role="status">
          <span className="sr-only">Typing</span>
          {[0, 1, 2].map((i) => (
            <span
              key={i}
              className="size-1 rounded-full bg-them motion-safe:animate-pulse"
              style={{ animationDelay: `${i * 120}ms` }}
              aria-hidden
            />
          ))}
        </span>
      ) : null}
    </div>
  );
}
