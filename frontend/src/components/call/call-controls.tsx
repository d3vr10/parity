import { forwardRef, type ReactNode } from "react";
import {
  HeartIcon,
  MessageCircleIcon,
  MicIcon,
  MicOffIcon,
  PhoneOffIcon,
  ShieldIcon,
  VideoIcon,
  VideoOffIcon,
  WavesIcon,
} from "lucide-react";
import type { ControlBarProps } from "./control-bar";
import type { Level } from "./stage";
import { LevelPips } from "../vesper/pips";
import { cn } from "../../lib/utils";

type CallControlsProps = ControlBarProps & {
  layout: "rail" | "row" | "vesper";
  sendLevel: Level;
  themHealth?: string;
  hideRail?: boolean;
  chatOpen?: boolean;
  onToggleChat?: () => void;
  chatUnread?: boolean;
  onOpenSafety?: () => void;
  showChat?: boolean;
  className?: string;
};

export const CallControls = forwardRef<HTMLDivElement, CallControlsProps>(function CallControls(props, ref) {
  const {
    layout,
    sendLevel,
    hideRail,
    liked,
    escalation,
    onLike,
    onLeave,
    onOpenLevelSheet,
    micMuted = false,
    cameraOff = false,
    onToggleMic,
    onToggleCamera,
    chatOpen,
    onToggleChat,
    chatUnread,
    onOpenSafety,
    showChat = true,
    className,
  } = props;

  const showDot = escalation.kind === "incoming" || escalation.kind === "outgoing";
  const showMic = sendLevel === "voice" || sendLevel === "full";
  const showCam = sendLevel === "full";

  if (layout === "vesper") {
    return (
      <div ref={ref} className={cn("controls", className)} role="toolbar" aria-label="Channel controls">
        {showMic ? (
          <button
            type="button"
            className="ctl"
            aria-pressed={micMuted}
            aria-label={micMuted ? "Unmute microphone" : "Mute microphone"}
            title="Mute (M)"
            onClick={onToggleMic}
          >
            {micMuted ? <MicOffIcon className="ico" strokeWidth={1.6} /> : <MicIcon className="ico" strokeWidth={1.6} />}
          </button>
        ) : null}
        {showCam ? (
          <button
            type="button"
            className="ctl"
            aria-pressed={cameraOff}
            aria-label={cameraOff ? "Turn camera on" : "Turn camera off"}
            title="Camera (V)"
            onClick={onToggleCamera}
          >
            {cameraOff ? (
              <VideoOffIcon className="ico" strokeWidth={1.6} />
            ) : (
              <VideoIcon className="ico" strokeWidth={1.6} />
            )}
          </button>
        ) : null}
        {showChat ? (
          <button
            type="button"
            id="chatbtn"
            className={cn("ctl", chatUnread && "has-dot")}
            aria-label="Chat"
            aria-expanded={chatOpen}
            aria-controls="chatp"
            title="Chat (C)"
            onClick={onToggleChat}
          >
            <MessageCircleIcon className="ico" strokeWidth={1.6} />
            <i className="badge" aria-hidden />
          </button>
        ) : null}
        <button type="button" className={cn("ctl level", showDot && "has-dot")} title="Change channel (L)" onClick={onOpenLevelSheet}>
          <WavesIcon className="ico" strokeWidth={1.6} />
          <span className="lbl">Channel</span>
          <LevelPips level={sendLevel} />
          <i className="badge" aria-hidden />
        </button>
        <button
          type="button"
          className="ctl safety"
          aria-label="Safety"
          title="Safety"
          onClick={onOpenSafety}
        >
          <ShieldIcon className="ico" strokeWidth={1.6} />
        </button>
        <button
          type="button"
          className="ctl"
          aria-label={liked ? "Unlike (private)" : "Like (private)"}
          title={liked ? "Unlike" : "Like"}
          onClick={onLike}
          aria-pressed={liked}
        >
          <HeartIcon className={cn("ico", liked && "fill-you text-you")} strokeWidth={1.6} />
        </button>
        <button type="button" className="ctl end" title="End channel (E)" onClick={onLeave}>
          <PhoneOffIcon className="ico" strokeWidth={1.6} />
          <span className="lbl">End</span>
        </button>
      </div>
    );
  }

  if (hideRail) {
    return null;
  }

  const RailButton = ({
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
  }) => (
    <button
      type="button"
      className={cn(
        "ctl",
        className,
        dot && "has-dot",
        pressed && "[aria-pressed=true]",
      )}
      onClick={onClick}
      disabled={disabled}
      aria-label={label}
      aria-pressed={pressed}
    >
      {children}
    </button>
  );

  if (layout === "rail") {
    return (
      <div className="pointer-events-auto absolute right-2 bottom-[calc(env(safe-area-inset-bottom)+5rem)] z-30 flex flex-col gap-2">
        <RailButton label="Choose sharing level" onClick={onOpenLevelSheet} dot={showDot}>
          <WavesIcon className="ico" strokeWidth={1.6} />
        </RailButton>
        {showMic ? (
          <RailButton
            label={micMuted ? "Unmute" : "Mute"}
            onClick={onToggleMic}
            pressed={micMuted}
          >
            {micMuted ? <MicOffIcon className="ico" strokeWidth={1.6} /> : <MicIcon className="ico" strokeWidth={1.6} />}
          </RailButton>
        ) : null}
        <RailButton label="Leave" onClick={onLeave}>
          <PhoneOffIcon className="ico" strokeWidth={1.6} />
        </RailButton>
      </div>
    );
  }

  return (
    <div className="controls">
      <RailButton label="Level" onClick={onOpenLevelSheet} dot={showDot}>
        <WavesIcon className="ico" strokeWidth={1.6} />
      </RailButton>
      {showMic ? (
        <RailButton label="Mic" onClick={onToggleMic} pressed={micMuted}>
          {micMuted ? <MicOffIcon className="ico" strokeWidth={1.6} /> : <MicIcon className="ico" strokeWidth={1.6} />}
        </RailButton>
      ) : null}
      {showCam ? (
        <RailButton label="Camera" onClick={onToggleCamera} pressed={cameraOff}>
          {cameraOff ? <VideoOffIcon className="ico" strokeWidth={1.6} /> : <VideoIcon className="ico" strokeWidth={1.6} />}
        </RailButton>
      ) : null}
      <RailButton label="Like" onClick={onLike} pressed={liked}>
        <HeartIcon className={cn("ico", liked && "fill-you text-you")} strokeWidth={1.6} />
      </RailButton>
      <RailButton label="End" onClick={onLeave}>
        <PhoneOffIcon className="ico" strokeWidth={1.6} />
      </RailButton>
    </div>
  );
});

CallControls.displayName = "CallControls";

export function ControlBarFooter(props: ControlBarProps) {
  return <CallControls {...props} layout="row" sendLevel={props.modeMe} hideRail={false} />;
}