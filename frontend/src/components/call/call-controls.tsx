import type { ReactNode } from "react";
import {
  HeartIcon,
  MicIcon,
  MicOffIcon,
  PhoneOffIcon,
  TypeIcon,
  VideoIcon,
  VideoOffIcon,
  Volume2Icon,
} from "lucide-react";
import { Button } from "../ui/button";
import type { ControlBarProps } from "./control-bar";
import type { Level } from "./stage";
import { HealthIcon, type ConnectionHealth } from "./stage";
import { cn } from "../../lib/utils";

const iconFor = (level: Level) =>
  level === "text" ? TypeIcon : level === "voice" ? Volume2Icon : VideoIcon;

type CallControlsProps = ControlBarProps & {
  layout: "rail" | "row";
  sendLevel: Level;
  themHealth: ConnectionHealth;
  hideRail?: boolean;
};

function RailButton({
  label,
  onClick,
  children,
  className,
  pressed,
  disabled,
  dot,
}: {
  label: string;
  onClick?: () => void;
  children: ReactNode;
  className?: string;
  pressed?: boolean;
  disabled?: boolean;
  dot?: boolean;
}) {
  return (
    <Button
      type="button"
      size="icon"
      variant={pressed ? "default" : "outline"}
      className={cn("relative size-11 rounded-full bg-card/90 shadow-soft backdrop-blur-sm", className)}
      onClick={onClick}
      disabled={disabled}
      aria-label={label}
      title={label}
    >
      {children}
      {dot ? (
        <span className="absolute right-0.5 top-0.5 size-2 rounded-full bg-alert" aria-hidden />
      ) : null}
    </Button>
  );
}

export function CallControls({
  layout,
  sendLevel,
  themHealth,
  hideRail,
  liked,
  modeMe,
  escalation,
  onLike,
  onLeave,
  onOpenLevelSheet,
  micMuted = false,
  cameraOff = false,
  onToggleMic,
  onToggleCamera,
}: CallControlsProps) {
  const LevelIcon = iconFor(modeMe);
  const showDot = escalation.kind === "incoming" || escalation.kind === "outgoing";
  const showMic = sendLevel === "voice" || sendLevel === "full";
  const showCam = sendLevel === "full";

  const buttons = (
    <>
      <RailButton label="Connection status" disabled className="opacity-90">
        <HealthIcon health={themHealth} />
      </RailButton>
      <RailButton label="Choose sharing level" onClick={onOpenLevelSheet} dot={showDot}>
        <LevelIcon className="size-5" aria-hidden />
      </RailButton>
      {showMic ? (
        <RailButton
          label={micMuted ? "Unmute microphone" : "Mute microphone"}
          onClick={onToggleMic}
          pressed={micMuted}
          className={micMuted ? "border-alert/50 text-alert" : undefined}
        >
          {micMuted ? <MicOffIcon className="size-5" aria-hidden /> : <MicIcon className="size-5" aria-hidden />}
        </RailButton>
      ) : null}
      {showCam ? (
        <RailButton
          label={cameraOff ? "Turn camera on" : "Turn camera off"}
          onClick={onToggleCamera}
          pressed={cameraOff}
          className={cameraOff ? "border-alert/50 text-alert" : undefined}
        >
          {cameraOff ? <VideoOffIcon className="size-5" aria-hidden /> : <VideoIcon className="size-5" aria-hidden />}
        </RailButton>
      ) : null}
      <RailButton
        label={liked ? "Liked" : "Like"}
        onClick={onLike}
        disabled={liked}
        pressed={liked}
        className={liked ? "bg-you text-you-foreground" : undefined}
      >
        <HeartIcon className={cn("size-5", liked && "fill-current")} aria-hidden />
      </RailButton>
      <RailButton
        label="Leave meeting"
        onClick={onLeave}
        className="border-alert/50 text-alert hover:bg-alert-tint"
      >
        <PhoneOffIcon className="size-5" aria-hidden />
      </RailButton>
    </>
  );

  if (hideRail) {
    return null;
  }

  if (layout === "rail") {
    return (
      <div className="pointer-events-auto absolute right-2 bottom-[calc(env(safe-area-inset-bottom)+3.25rem)] z-30 flex flex-col items-center gap-2">
        {buttons}
      </div>
    );
  }

  return (
    <div className="pointer-events-auto flex shrink-0 items-center justify-center gap-3 px-2 pb-1">
      {buttons}
    </div>
  );
}

/** Legacy bottom bar; kept for compatibility. Prefer CallControls in meeting room. */
export function ControlBarFooter(props: ControlBarProps) {
  return (
    <div className="shrink-0 border-t border-border/80 bg-card/95 px-3 pb-[calc(env(safe-area-inset-bottom)+0.5rem)] pt-2 shadow-lift backdrop-blur-md">
      <CallControls
        {...props}
        layout="row"
        sendLevel={props.modeMe}
        themHealth="good"
        hideRail={false}
      />
    </div>
  );
}