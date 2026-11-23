import { useEffect, useRef, useState, type ReactNode, type RefObject } from "react";
import { EyeIcon, EyeOffIcon, ShieldIcon } from "lucide-react";
import { Button } from "../ui/button";
import { useIsLgUp } from "../../lib/use-media";
import { useVisualViewportHeight } from "../../hooks/use-visual-viewport";
import { MuteBadge, Stage, type StageProps } from "./stage";
import { type ControlBarProps } from "./control-bar";
import { PartnerOverlay, type PartnerState } from "./partner-overlay";
import { SafetySheet } from "./safety-sheet";
import { EscalationCard } from "./escalation-card";
import { LevelSheet, type LevelSheetProps } from "./level-sheet";
import { YouSelfView } from "./self-view";
import {
  ChatBubble,
  InCallChat,
  InCallComposer,
  InCallOverlayChat,
  type InCallChatProps,
} from "./incall-chat";
import { EmptyState } from "../parity";
import { TypingIndicator } from "../typing-indicator";
import { CallTopChip } from "./call-top-chip";
import { CallControls } from "./call-controls";
import { cn } from "../../lib/utils";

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

function useLandscapePhone() {
  const [landscape, setLandscape] = useState(false);
  useEffect(() => {
    const mq = window.matchMedia("(orientation: landscape) and (max-height: 499px)");
    const fn = () => setLandscape(mq.matches);
    fn();
    mq.addEventListener("change", fn);
    return () => mq.removeEventListener("change", fn);
  }, []);
  return landscape;
}

export function MeetingRoom(props: MeetingRoomProps) {
  const {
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
  } = props;

  const stageBoundsRef = useRef<HTMLDivElement>(null);
  const chromeRef = useRef<HTMLDivElement>(null);
  const isLg = useIsLgUp(1024);
  const isLandscape = useLandscapePhone();
  const isPanel = isLg || isLandscape;
  const [swapped, setSwapped] = useState(false);
  const [overlayHidden, setOverlayHidden] = useState(false);
  const [composerFocused, setComposerFocused] = useState(false);
  const keyboardFromViewport = useVisualViewportHeight();
  const keyboardOpen = composerFocused || keyboardFromViewport;

  const themText = stageThem.level === "text";
  const youText = stageYou.level === "text";
  const themMedia = !themText;
  const showSelfView = stageYou.level === "full";
  const canSwap =
    !isPanel && !youText && !themText && stageThem.level === "full" && stageYou.level === "full";

  useEffect(() => {
    if (!canSwap) {
      setSwapped(false);
    }
  }, [canSwap]);

  const mainStage = swapped ? stageYou : stageThem;
  const pipStage = swapped ? stageThem : stageYou;
  const showReconnectBanner =
    controls.reconnecting ||
    partner.status === "reconnecting" ||
    stageThem.health === "reconnecting";
  const dimStage = partner.status === "ended";

  const shield = (
    <Button
      variant="outline"
      size="icon"
      className="size-11 rounded-full border-alert text-alert bg-card/90 backdrop-blur-sm"
      onClick={() => safety.onOpenChange(true)}
      aria-label="Open safety options"
    >
      <ShieldIcon className="size-5" aria-hidden />
    </Button>
  );

  const selfView = showSelfView ? (
    <YouSelfView
      {...pipStage}
      who={pipStage.who}
      seed={pipStage.seed ?? (swapped ? "them" : "you")}
      mirrored={pipStage.who === "you"}
      boundsRef={stageBoundsRef}
      controlBarRef={chromeRef}
      forceFloat
      onSwap={canSwap ? () => setSwapped((v) => !v) : undefined}
    />
  ) : null;

  return (
    <div
      className="relative flex min-h-0 w-full flex-col overflow-hidden bg-background pt-[env(safe-area-inset-top)]"
      style={{ height: "var(--vvh, 100dvh)" }}
    >
      <main ref={stageBoundsRef} className="relative flex min-h-0 flex-1 flex-col overflow-hidden">
        {isPanel ? (
          <PanelLayout
            stageThem={stageThem}
            stageYou={stageYou}
            mainStage={mainStage}
            swapped={swapped}
            controls={controls}
            chat={chat}
            shield={shield}
            selfView={showSelfView ? (
              <YouSelfView
                {...stageYou}
                who="you"
                seed={stageYou.seed ?? "you"}
                mirrored
                boundsRef={stageBoundsRef}
                controlBarRef={chromeRef}
                forceFloat
              />
            ) : null}
            isLandscape={isLandscape}
          />
        ) : themText ? (
          <TextFirstMobile
            stageThem={stageThem}
            stageYou={stageYou}
            controls={controls}
            chat={chat}
            mediaError={mediaError}
            onRetry={onRetry}
            shield={shield}
            chromeRef={chromeRef}
            keyboardOpen={keyboardOpen}
          />
        ) : (
          <OverlayMobile
            stageThem={stageThem}
            stageYou={stageYou}
            mainStage={mainStage}
            swapped={swapped}
            controls={controls}
            chat={chat}
            mediaError={mediaError}
            onRetry={onRetry}
            shield={shield}
            overlayHidden={overlayHidden}
            onToggleOverlay={() => setOverlayHidden((v) => !v)}
            keyboardOpen={keyboardOpen}
            onComposerFocus={() => setComposerFocused(true)}
            onComposerBlur={() => setComposerFocused(false)}
            showReconnectBanner={showReconnectBanner}
            dimStage={dimStage}
            themMedia={themMedia}
            chromeRef={chromeRef}
            selfView={selfView}
          />
        )}

        <PartnerOverlay
          partner={partner}
          onBackToLobby={onBackToLobby}
          onLeave={onLeaveFromOverlay ?? controls.onLeave}
          liked={controls.liked}
          onLike={onLikeFromOverlay}
        />
      </main>

      <HiddenVideoElements stageThem={stageThem} stageYou={stageYou} />
      <LevelSheet {...levelSheet} />
      <SafetySheet {...safety} />
    </div>
  );
}

function PanelLayout({
  stageThem,
  stageYou,
  mainStage,
  swapped,
  controls,
  chat,
  shield,
  selfView,
  isLandscape,
}: {
  stageThem: StageProps;
  stageYou: StageProps;
  mainStage: StageProps;
  swapped: boolean;
  controls: ControlBarProps;
  chat: InCallChatProps;
  shield: ReactNode;
  selfView: ReactNode;
  isLandscape: boolean;
}) {
  const themText = stageThem.level === "text";
  return (
    <div className="relative flex min-h-0 flex-1 flex-row gap-2 p-2 lg:mx-auto lg:w-full lg:max-w-[1440px] lg:gap-3 lg:p-3">
      <div className="relative flex min-h-0 min-w-0 flex-1 flex-col gap-2">
        {!themText ? (
          <div className="relative min-h-0 flex-1 overflow-hidden rounded-stage border shadow-soft">
            <Stage
              {...mainStage}
              seed={mainStage.seed ?? (swapped ? "you" : "them")}
              mirrored={mainStage.who === "you"}
              chrome
            />
            {selfView}
          </div>
        ) : (
          <div className="flex min-h-0 flex-1 items-center justify-center rounded-stage border bg-card p-6 text-center text-muted-foreground">
            Text only
          </div>
        )}
        {!isLandscape ? (
          <CallControls {...controls} layout="row" sendLevel={stageYou.level} themHealth={stageThem.health} />
        ) : null}
      </div>
      <div
        className={cn(
          "flex min-h-0 min-w-0 flex-col gap-2 rounded-panel border bg-card p-2 shadow-soft",
          isLandscape ? "w-[42%]" : "w-[360px]",
        )}
      >
        <div className="flex items-start justify-between gap-2">
          <CallTopChip
            youLevel={stageYou.level}
            themLevel={stageThem.level}
            themHealth={stageThem.health}
            youMuted={stageYou.muted}
            themMuted={stageThem.muted}
          />
          {shield}
        </div>
        <InCallChat {...chat} />
        {isLandscape ? (
          <CallControls {...controls} layout="row" sendLevel={stageYou.level} themHealth={stageThem.health} />
        ) : null}
      </div>
    </div>
  );
}

function TextFirstMobile({
  stageThem,
  stageYou,
  controls,
  chat,
  mediaError,
  onRetry,
  shield,
  chromeRef,
  keyboardOpen,
}: {
  stageThem: StageProps;
  stageYou: StageProps;
  controls: ControlBarProps;
  chat: InCallChatProps;
  mediaError?: string | null;
  onRetry?: () => void;
  shield: ReactNode;
  chromeRef: RefObject<HTMLDivElement | null>;
  keyboardOpen: boolean;
}) {
  return (
    <div className="relative flex min-h-0 flex-1 flex-col px-2 pb-[calc(env(safe-area-inset-bottom)+0.5rem)] pt-12">
      <CallTopChip
        youLevel={stageYou.level}
        themLevel={stageThem.level}
        themHealth={stageThem.health}
        youMuted={stageYou.muted}
        themMuted={stageThem.muted}
        className="absolute left-2 top-2 z-40"
      />
      <div className="absolute right-2 top-2 z-40">{shield}</div>
      <h2 className="sr-only">In-call messages</h2>
      <div ref={chromeRef} className="flex min-h-0 flex-1 flex-col gap-2">
        <div
          className="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto py-2"
          role="log"
          aria-live="polite"
          aria-relevant="additions"
        >
          {chat.messages.length === 0 && !chat.partnerTyping ? (
            <EmptyState
              title="Say hello"
              body="Messages stay in this call only."
              illustration="quiet"
              size="compact"
              className="my-auto"
            />
          ) : null}
          {chat.messages.map((m) => (
            <ChatBubble key={m.id} body={m.body} mine={m.mine} />
          ))}
          {chat.partnerTyping ? <TypingIndicator /> : null}
        </div>
        {!keyboardOpen ? (
          <CallControls {...controls} layout="row" sendLevel={stageYou.level} themHealth={stageThem.health} />
        ) : null}
        <InCallComposer
          draft={chat.draft}
          connected={chat.connected}
          onDraftChange={chat.onDraftChange}
          onSend={chat.onSend}
        />
      </div>
      {mediaError ? (
        <MediaErrorPill message={mediaError} onRetry={onRetry} className="bottom-[calc(env(safe-area-inset-bottom)+0.5rem)]" />
      ) : null}
    </div>
  );
}

function OverlayMobile({
  stageThem,
  stageYou,
  mainStage,
  swapped,
  controls,
  chat,
  mediaError,
  onRetry,
  shield,
  overlayHidden,
  onToggleOverlay,
  keyboardOpen,
  onComposerFocus,
  onComposerBlur,
  showReconnectBanner,
  dimStage,
  themMedia,
  chromeRef,
  selfView,
}: {
  stageThem: StageProps;
  stageYou: StageProps;
  mainStage: StageProps;
  swapped: boolean;
  controls: ControlBarProps;
  chat: InCallChatProps;
  mediaError?: string | null;
  onRetry?: () => void;
  shield: ReactNode;
  overlayHidden: boolean;
  onToggleOverlay: () => void;
  keyboardOpen: boolean;
  onComposerFocus: () => void;
  onComposerBlur: () => void;
  showReconnectBanner: boolean;
  dimStage: boolean;
  themMedia: boolean;
  chromeRef: RefObject<HTMLDivElement | null>;
  selfView: ReactNode;
}) {
  return (
    <div className="relative min-h-0 flex-1">
      <div
        className={cn(
          "relative overflow-hidden bg-background",
          keyboardOpen && themMedia
            ? "absolute inset-x-2 top-2 z-0 h-24 rounded-panel border"
            : "absolute inset-0 z-0",
        )}
      >
        {dimStage ? <div className="absolute inset-0 z-10 bg-scrim" aria-hidden /> : null}
        <Stage
          {...mainStage}
          seed={mainStage.seed ?? (swapped ? "you" : "them")}
          mirrored={mainStage.who === "you"}
          chrome={false}
          className={cn(
            "absolute inset-0 min-h-0 rounded-none border-0 shadow-none",
            keyboardOpen && themMedia && "rounded-panel border",
          )}
        />
        {stageThem.muted ? (
          <div className="absolute left-3 top-14 z-20">
            <MuteBadge />
          </div>
        ) : null}
      </div>

      <CallTopChip
        youLevel={stageYou.level}
        themLevel={stageThem.level}
        themHealth={stageThem.health}
        youMuted={stageYou.muted}
        themMuted={stageThem.muted}
        className="absolute left-2 top-2 z-40"
      />
      <div className="absolute right-2 top-2 z-40 flex flex-col gap-2">
        {shield}
        <Button
          variant="outline"
          size="icon"
          className="size-11 rounded-full bg-card/90 backdrop-blur-sm"
          onClick={onToggleOverlay}
          aria-label={overlayHidden ? "Show chat overlay" : "Hide chat overlay"}
          aria-pressed={overlayHidden}
        >
          {overlayHidden ? <EyeOffIcon className="size-5" aria-hidden /> : <EyeIcon className="size-5" aria-hidden />}
        </Button>
      </div>

      {showReconnectBanner ? (
        <div
          className="absolute left-2 right-14 top-11 z-40 rounded-full border border-border/80 bg-card/85 px-3 py-1.5 text-caption text-muted-foreground shadow-soft backdrop-blur-md"
          role="status"
        >
          Reconnecting… the call continues.
        </div>
      ) : null}

      {controls.escalation.kind !== "idle" ? (
        <div className="absolute inset-x-2 top-[4.25rem] z-30 max-w-md">
          <EscalationCard
            state={controls.escalation}
            onCancel={controls.onCancelProposal}
            onRespond={controls.onRespond}
          />
        </div>
      ) : null}

      <div ref={chromeRef} className="pointer-events-none absolute inset-0 z-20">
        <InCallOverlayChat
          chat={chat}
          overlayHidden={overlayHidden}
          keyboardOpen={keyboardOpen}
          showHistoryHandle
          onComposerFocus={onComposerFocus}
          onComposerBlur={onComposerBlur}
        />
      </div>

      <CallControls
        {...controls}
        layout="rail"
        sendLevel={stageYou.level}
        themHealth={stageThem.health}
        hideRail={keyboardOpen && themMedia}
      />

      {!overlayHidden && mediaError ? (
        <MediaErrorPill
          message={mediaError}
          onRetry={onRetry}
          className="bottom-[calc(env(safe-area-inset-bottom)+4.5rem)]"
        />
      ) : null}

      {selfView}
    </div>
  );
}

function MediaErrorPill({
  message,
  onRetry,
  className,
}: {
  message: string;
  onRetry?: () => void;
  className?: string;
}) {
  return (
    <div
      className={cn(
        "pointer-events-auto absolute inset-x-3 z-[35] flex items-center justify-center gap-2 rounded-panel border border-alert/40 bg-alert-tint px-3 py-2 text-small text-alert-ink",
        className,
      )}
      role="alert"
    >
      <span>{message}</span>
      {onRetry ? (
        <Button size="sm" variant="outline" onClick={onRetry}>
          Try again
        </Button>
      ) : null}
    </div>
  );
}

function HiddenVideoElements({ stageThem, stageYou }: { stageThem: StageProps; stageYou: StageProps }) {
  return (
    <div className="pointer-events-none fixed top-0 left-0 -z-10 h-16 w-16 opacity-0" aria-hidden>
      <video ref={stageThem.videoRef} className="size-full" autoPlay playsInline />
      <video ref={stageYou.videoRef} className="size-full" autoPlay playsInline muted />
    </div>
  );
}