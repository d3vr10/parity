import { useState, type RefObject } from "react";
import { MicOffIcon, SignalHighIcon, SignalLowIcon, SignalMediumIcon, SignalZeroIcon, VideoOffIcon } from "lucide-react";
import { cn } from "../../lib/utils";
import { BoundVideo } from "./bound-video";
import { PeerFeedLoading } from "./peer-feed-loading";
import { ContactMark } from "../parity/contact-mark";
import { healthCopyThem, healthCopyYou, type ConnectionHealth } from "../../lib/call-quality";

export type Level = "text" | "voice" | "full";
export type { ConnectionHealth };

export type StageProps = {
  who: "you" | "them";
  label?: string;
  level: Level;
  health: ConnectionHealth;
  healthSince?: Date;
  videoRef: RefObject<HTMLVideoElement | null>;
  stream?: MediaStream | null;
  muted?: boolean;
  cameraOff?: boolean;
  audioLevel?: number;
  seed?: string;
  className?: string;
  mirrored?: boolean;
  /** When false, hides the in-stage level/health pill (top chip handles it). */
  chrome?: boolean;
};

export const levelLabel: Record<Level, string> = { text: "Text", voice: "Voice", full: "Full" };
export const healthCopy: Record<ConnectionHealth, string> = {
  good: "Connection is good",
  weak: "Connection is unstable",
  reconnecting: "Reconnecting",
  offline: "Connection lost",
};

function copyFor(who: StageProps["who"], health: ConnectionHealth) {
  return who === "you" ? healthCopyYou[health] : healthCopyThem[health];
}

export function HealthIcon({ health }: { health: ConnectionHealth }) {
  const Icon =
    health === "offline"
      ? SignalZeroIcon
      : health === "weak"
        ? SignalLowIcon
        : health === "reconnecting"
          ? SignalMediumIcon
          : SignalHighIcon;
  return (
    <Icon
      className={cn("size-4", health === "reconnecting" && "motion-safe:animate-pulse")}
      aria-hidden
    />
  );
}

export function VoiceBlob({
  who,
  audioLevel = 0,
  muted,
  seed = "neutral-call",
}: {
  who: StageProps["who"];
  audioLevel?: number;
  muted?: boolean;
  seed?: string;
}) {
  const active = Math.min(1, Math.max(0, audioLevel));
  const seedValue = [...seed].reduce((sum, char) => sum + char.charCodeAt(0), 0);
  const angle = seedValue % 360;
  const color = who === "you" ? "var(--you)" : "var(--them)";
  const tint = who === "you" ? "var(--you-tint)" : "var(--them-tint)";
  const wobble = muted ? 0 : active * 8;
  const path = `M50 ${10 - wobble / 2} C${77 + wobble} ${8 + wobble} ${91 + wobble / 2} 29 90 50 C${91 - wobble} ${73 - wobble} 74 91 50 ${90 + wobble / 2} C${25 - wobble / 2} 91 ${9 - wobble} 75 ${10 + wobble / 2} 50 C${7 + wobble} 25 28 ${8 - wobble / 2} 50 ${10 - wobble / 2}Z`;

  const sizeClass =
    who === "them"
      ? "relative size-32 max-h-[40%] max-w-[40%] sm:size-40"
      : "relative size-24 max-h-[40%] max-w-[40%] sm:size-32";

  return (
    <div
      className={sizeClass}
      aria-label={muted ? "Microphone muted" : active > 0.12 ? "Speaking" : "Quiet"}
    >
      <div
        className="absolute -inset-3 rounded-full border motion-safe:animate-[breathe_4s_ease-in-out_infinite] motion-reduce:animate-none"
        style={{
          borderColor: color,
          opacity: muted ? 0.24 : 0.18 + active * 0.35,
          transform: `scale(${1 + active * 0.09})`,
          transition: "opacity 180ms ease, transform 180ms ease",
        }}
        aria-hidden
      />
      <svg
        viewBox="0 0 100 100"
        className="relative size-full motion-reduce:[filter:none]"
        aria-hidden="true"
        style={{
          filter: `drop-shadow(0 0 ${8 + active * 8}px ${color})`,
          transition: "filter 180ms ease",
        }}
      >
        <defs>
          <linearGradient
            id={`blob-${who}-${seedValue}`}
            x1="0"
            x2="1"
            y1="0"
            y2="1"
            gradientTransform={`rotate(${angle} .5 .5)`}
          >
            <stop stopColor={color} />
            <stop offset="1" stopColor={tint} />
          </linearGradient>
        </defs>
        <path
          d={path}
          fill={`url(#blob-${who}-${seedValue})`}
          opacity={muted ? 0.62 : 0.95}
          style={{ transition: "d 180ms ease" }}
        />
      </svg>
      {muted ? (
        <span className="absolute -bottom-1 -right-1 rounded-full border border-card bg-card p-1 text-muted-foreground shadow-soft">
          <MicOffIcon className="size-3.5" aria-hidden />
        </span>
      ) : null}
    </div>
  );
}

export function MuteBadge({ className }: { className?: string }) {
  return (
    <div
      className={cn(
        "inline-flex items-center gap-1.5 rounded-full border border-border/80 bg-card/90 px-2 py-1 text-caption text-muted-foreground backdrop-blur-sm",
        className,
      )}
      role="status"
    >
      <MicOffIcon className="size-3.5" aria-hidden />
      <span>Muted</span>
    </div>
  );
}

export function CameraOffFallback({
  who,
  compact,
}: {
  who: StageProps["who"];
  compact?: boolean;
}) {
  const ring = who === "you" ? "border-you" : "border-them";
  return (
    <div className="relative flex flex-col items-center justify-center gap-3 text-center" role="status">
      <div
        className={cn(
          "flex items-center justify-center rounded-full border-2",
          ring,
          compact ? "size-14" : "size-[4.75rem] sm:size-24",
        )}
      >
        <ContactMark variant="someone" size={compact ? "md" : "lg"} decorative />
      </div>
      <span className="inline-flex items-center gap-1.5 rounded-full border border-border/80 bg-card/90 px-2 py-1 text-caption text-muted-foreground backdrop-blur-sm">
        <VideoOffIcon className="size-3.5" aria-hidden />
        Camera off
      </span>
    </div>
  );
}

export function Stage({
  who,
  level,
  health,
  videoRef,
  stream,
  muted,
  cameraOff,
  audioLevel = 0,
  seed,
  className,
  mirrored,
  chrome = true,
}: StageProps) {
  const isYou = who === "you";
  const visibleVideo = level === "full" && !cameraOff;
  const cameraOffStage = level === "full" && Boolean(cameraOff);
  const accessibleLabel = isYou ? "You" : "Your match";
  const collapsed = level === "text";
  const mirror = mirrored ?? isYou;
  const [videoLive, setVideoLive] = useState(false);
  const showLoading = visibleVideo && !videoLive && health !== "offline";

  return (
    <section
      className={cn(
        "relative flex min-h-0 w-full flex-1 items-center justify-center self-stretch overflow-hidden rounded-stage border bg-card shadow-soft",
        isYou && "min-h-0 flex-1",
        !isYou && "min-h-0 flex-1",
        health === "offline" && "opacity-80",
        collapsed && "pointer-events-none h-0 min-h-0 flex-none overflow-hidden border-0 opacity-0 shadow-none",
        className,
      )}
      aria-label={`${accessibleLabel}, ${levelLabel[level]} level`}
    >
      {visibleVideo ? (
        <BoundVideo
          sourceRef={videoRef}
          stream={stream}
          muted
          mirrored={mirror}
          label={`${accessibleLabel} video`}
          onLiveChange={setVideoLive}
          className="absolute inset-0 z-[1] size-full object-cover"
        />
      ) : null}
      {showLoading ? <PeerFeedLoading who={who} /> : null}
      <div
        className={cn(
          "absolute inset-0 bg-linear-to-b from-primary/10 via-transparent to-primary/20",
          visibleVideo && "hidden",
        )}
        aria-hidden
      />
      <div
        className={cn(
          "relative flex flex-col items-center justify-center gap-1 text-center",
          visibleVideo && "opacity-0",
        )}
      >
        {level === "text" ? (
          <div
            className="flex size-9 items-center justify-center rounded-full border-2"
            style={{
              borderColor: who === "you" ? "var(--you)" : "var(--them)",
              background: who === "you" ? "var(--you-tint)" : "var(--them-tint)",
            }}
            aria-hidden
          />
        ) : cameraOffStage ? (
          <CameraOffFallback who={who} />
        ) : (
          <VoiceBlob who={who} audioLevel={audioLevel} muted={muted} seed={seed} />
        )}
        {level === "text" ? (
          <p className="max-w-[14rem] text-caption text-muted-foreground">Text only</p>
        ) : null}
      </div>
      {muted && chrome && who === "them" ? <MuteBadge className="absolute left-3 top-3 z-10" /> : null}
      <div
        className={cn(
          "absolute flex items-center gap-2",
          isYou ? "inset-x-3 bottom-2 justify-center" : "inset-x-3 top-3 sm:inset-x-4 sm:top-4",
          !chrome && "hidden",
        )}
      >
        <div
          className={cn(
            "flex min-h-9 shrink-0 items-center gap-2 whitespace-nowrap rounded-full border bg-card/90 px-3 text-small font-bold shadow-soft backdrop-blur-sm",
            isYou ? "border-you/50 text-you-ink" : "border-them/50 text-them-ink",
          )}
        >
          <span>{levelLabel[level]}</span>
          {health === "good" ? (
            <span className="sr-only">{copyFor(who, health)}</span>
          ) : (
            <span title={copyFor(who, health)} className="inline-flex items-center gap-1">
              <HealthIcon health={health} />
              <span className="text-caption font-normal text-muted-foreground">
                {health === "weak" ? "Unstable" : health === "reconnecting" ? "Reconnecting…" : "Lost"}
              </span>
              <span className="sr-only">{copyFor(who, health)}</span>
            </span>
          )}
        </div>
      </div>
    </section>
  );
}
