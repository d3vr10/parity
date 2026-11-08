import { useEffect, useRef, useState } from "react";
import { ShieldIcon } from "lucide-react";
import { Button } from "../ui/button";
import { useIsLgUp } from "../../lib/use-media";
import { Stage, type StageProps } from "./stage";
import { ControlBar, type ControlBarProps } from "./control-bar";
import { PartnerOverlay, type PartnerState } from "./partner-overlay";
import { SafetySheet } from "./safety-sheet";
import { EscalationCard } from "./escalation-card";
import { LevelSheet, type LevelSheetProps } from "./level-sheet";
import { YouSelfView } from "./self-view";
import { PresenceRow } from "./presence-row";
import { InCallChat, type InCallChatProps } from "./incall-chat";

export type MeetingRoomProps = {
  stageThem: StageProps;
  stageYou: StageProps;
  controls: ControlBarProps;
  partner: PartnerState;
  mediaError?: string | null;
  onRetry?: () => void;
  safety: {
    open: boolean;
    onOpenChange: (open: boolean) => void;
    partnerUserId: string;
    onDone: () => void;
  };
  levelSheet: LevelSheetProps;
  onBackToLobby: () => void;
  onLeaveFromOverlay?: () => void;
  onLikeFromOverlay?: () => void;
  chat: InCallChatProps;
};

export function MeetingRoom({
  stageThem,
  stageYou,
  controls,
  partner,
  mediaError,
  onRetry,
  safety,
  levelSheet,
  onBackToLobby,
  onLeaveFromOverlay,
  onLikeFromOverlay,
  chat,
}: MeetingRoomProps) {
  const stageBoundsRef = useRef<HTMLDivElement>(null);
  const controlBarRef = useRef<HTMLDivElement>(null);
  const isLg = useIsLgUp(1024);
  const [swapped, setSwapped] = useState(false);
  const themText = stageThem.level === "text";
  const youText = stageYou.level === "text";
  const chatFirst = themText || youText;
  const canSwap = !isLg && !youText && !themText;

  useEffect(() => {
    if (!canSwap) {
      setSwapped(false);
    }
  }, [canSwap]);

  const mainStage = swapped ? stageYou : stageThem;
  const pipStage = swapped ? stageThem : stageYou;

  return (
    <div className="relative flex h-dvh min-h-0 w-full flex-col overflow-hidden bg-background pt-[env(safe-area-inset-top)]">
      <main
        ref={stageBoundsRef}
        className="relative flex min-h-0 flex-1 flex-col overflow-hidden p-2 lg:mx-auto lg:w-full lg:max-w-[1440px] lg:p-3"
      >
        <div className="relative flex min-h-0 w-full flex-1 flex-col gap-2 lg:flex-row lg:gap-3">
          <div className="relative flex min-h-0 min-w-0 flex-1 flex-col gap-2">
            {themText ? (
              <PresenceRow
                who="them"
                level={stageThem.level}
                health={stageThem.health}
                seed={stageThem.seed ?? "them"}
                typing={chat.partnerTyping}
                className="pr-14"
              />
            ) : null}
            <Stage {...mainStage} seed={mainStage.seed ?? (swapped ? "you" : "them")} mirrored={mainStage.who === "you"} />
            <Button
              variant="outline"
              size="icon"
              className="absolute right-2 top-2 z-40 size-11 rounded-full border-alert text-alert"
              onClick={() => safety.onOpenChange(true)}
              aria-label="Open safety options"
            >
              <ShieldIcon className="size-5" aria-hidden />
            </Button>
            {controls.escalation.kind !== "idle" ? (
              <div className="absolute inset-x-2 top-14 z-20 lg:inset-x-3">
                <EscalationCard
                  state={controls.escalation}
                  onCancel={controls.onCancelProposal}
                  onRespond={controls.onRespond}
                />
              </div>
            ) : null}
            {chatFirst ? <InCallChat {...chat} /> : null}
            {youText ? (
              <PresenceRow
                who="you"
                level={stageYou.level}
                health={stageYou.health}
                seed={stageYou.seed ?? "you"}
              />
            ) : null}
          </div>
          <YouSelfView
            {...pipStage}
            seed={pipStage.seed ?? (swapped ? "them" : "you")}
            mirrored={pipStage.who === "you"}
            boundsRef={stageBoundsRef}
            controlBarRef={controlBarRef}
            onSwap={canSwap ? () => setSwapped((v) => !v) : undefined}
          />
        </div>
        {mediaError ? (
          <div
            className="absolute inset-x-3 bottom-20 z-20 flex items-center justify-center gap-2 rounded-panel border border-alert/40 bg-alert-tint px-3 py-2 text-small text-alert-ink"
            role="alert"
          >
            <span>{mediaError}</span>
            {onRetry ? (
              <Button size="sm" variant="outline" onClick={onRetry}>
                Try again
              </Button>
            ) : null}
          </div>
        ) : null}
        <PartnerOverlay
          partner={partner}
          onBackToLobby={onBackToLobby}
          onLeave={onLeaveFromOverlay ?? controls.onLeave}
          liked={controls.liked}
          onLike={onLikeFromOverlay}
        />
      </main>
      <div ref={controlBarRef} className="relative z-20 shrink-0">
        <ControlBar {...controls} />
      </div>
      <div className="pointer-events-none fixed top-0 left-0 -z-10 h-16 w-16 opacity-0" aria-hidden>
        <video ref={stageThem.videoRef} className="size-full" autoPlay playsInline />
        <video ref={stageYou.videoRef} className="size-full" autoPlay playsInline muted />
      </div>
      <LevelSheet {...levelSheet} />
      <SafetySheet {...safety} />
    </div>
  );
}
