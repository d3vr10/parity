import { HeartIcon, PhoneOffIcon, TypeIcon, VideoIcon, Volume2Icon } from "lucide-react";
import { Button } from "../ui/button";
import type { EscalationUiState } from "./escalation-card";
import type { Level } from "./stage";
import { cn } from "../../lib/utils";

export type CanPropose = Record<2 | 3, { allowed: boolean; reasonCode?: string }>;

export type ControlBarProps = {
  connected: boolean;
  reconnecting: boolean;
  liked: boolean;
  modeMe: Level;
  modeThem: Level;
  canPropose: CanPropose;
  escalation: EscalationUiState;
  onPropose: (level: 2 | 3) => void;
  onCancelProposal: () => void;
  onRespond: (proposalId: string, accept: boolean) => void;
  onLowerToText: () => void;
  onLike: () => void;
  onLeave: () => void;
  onOpenLevelSheet: () => void;
};

const iconFor = (level: Level) =>
  level === "text" ? TypeIcon : level === "voice" ? Volume2Icon : VideoIcon;

export function ControlBar({
  liked,
  modeMe,
  escalation,
  onLike,
  onLeave,
  onOpenLevelSheet,
}: ControlBarProps) {
  const LevelIcon = iconFor(modeMe);
  const showDot = escalation.kind === "incoming" || escalation.kind === "outgoing";

  return (
    <div className="shrink-0 border-t border-border/80 bg-card/95 px-3 pb-[calc(env(safe-area-inset-bottom)+0.5rem)] pt-2 shadow-lift backdrop-blur-md">
      <div className="flex items-center justify-around">
        <div className="flex flex-col items-center gap-1">
          <Button
            size="icon"
            variant="outline"
            className="relative size-11 rounded-full"
            onClick={onOpenLevelSheet}
            aria-label="Choose sharing level"
          >
            <LevelIcon />
            {showDot ? (
              <span
                className="absolute right-0 top-0 size-2.5 rounded-full bg-alert"
                aria-label="Request pending"
              />
            ) : null}
          </Button>
          <span className="text-[11px] text-muted-foreground">Level</span>
        </div>
        <div className="flex flex-col items-center gap-1">
          <Button
            size="icon"
            variant={liked ? "default" : "outline"}
            className={cn("size-11 rounded-full", liked && "bg-you text-you-foreground")}
            aria-pressed={liked}
            disabled={liked}
            onClick={onLike}
            aria-label={liked ? "Liked" : "Like"}
          >
            <HeartIcon className={liked ? "fill-current" : undefined} />
          </Button>
          <span className="text-[11px] text-muted-foreground">{liked ? "Liked" : "Like"}</span>
        </div>
        <div className="flex flex-col items-center gap-1">
          <Button
            size="icon"
            variant="destructive"
            className="size-11 rounded-full"
            onClick={onLeave}
            aria-label="Leave meeting"
          >
            <PhoneOffIcon />
          </Button>
          <span className="text-[11px] text-alert-ink">Leave</span>
        </div>
      </div>
    </div>
  );
}
