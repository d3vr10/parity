import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";
import { useIsLgUp } from "../../lib/use-media";
import { useCallViewportVars } from "../../hooks/use-call-viewport";
import { connDataAttr, levelDataAttr } from "../../lib/call-level-data";
import { Stage, type StageProps } from "./stage";
import { type ControlBarProps } from "./control-bar";
import { PartnerOverlay, type PartnerState } from "./partner-overlay";
import { SafetySheet } from "./safety-sheet";
import { EscalationCard } from "./escalation-card";
import { LevelSheet, type LevelSheetProps } from "./level-sheet";
import { YouSelfView } from "./self-view";
import { type InCallChatProps } from "./incall-chat";
import { CallTopChip } from "./call-top-chip";
import { CallControls } from "./call-controls";
import { VesperChatPanel, MessagePeek } from "./vesper-chat";
import { VoiceRingBars } from "./voice-ring";
import { cn } from "../../lib/utils";
import { ConnectingScreen, MutualLikeScreen, PermissionDeniedScreen } from "./call-screens";
import type { MediaPermissionKind } from "../../lib/call-partner-label";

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
  partnerLabel?: string;
  showConnecting?: boolean;
  mutualLike?: boolean;
  onOpenMutualChat?: () => void;
  onBackFromMutual?: () => void;
  crewResolution?: "pending" | "mutual" | "no_mutual" | "";
  postCallLiked?: boolean;
  earlyPreLike?: boolean;
  mediaPermissionDenied?: MediaPermissionKind | null;
  onRetryMediaPermission?: () => void;
  onContinueInText?: () => void;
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

function useCallElapsed(connected: boolean) {
  const [label, setLabel] = useState("0:00");
  const start = useRef<number | null>(null);
  useEffect(() => {
    if (!connected) {
      start.current = null;
      setLabel("0:00");
      return;
    }
    if (start.current == null) {
      start.current = Date.now();
    }
    const id = window.setInterval(() => {
      if (!start.current) return;
      const s = Math.floor((Date.now() - start.current) / 1000);
      const m = Math.floor(s / 60);
      setLabel(`${m}:${String(s % 60).padStart(2, "0")}`);
    }, 1000);
    return () => window.clearInterval(id);
  }, [connected]);
  return label;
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
    partnerLabel = "Match",
    showConnecting = false,
    mutualLike = false,
    onOpenMutualChat,
    onBackFromMutual,
    crewResolution = "",
    postCallLiked = false,
    earlyPreLike = false,
    mediaPermissionDenied = null,
    onRetryMediaPermission,
    onContinueInText,
  } = props;

  const callRef = useRef<HTMLElement>(null);
  const stageBoundsRef = useRef<HTMLDivElement>(null);
  const chromeRef = useRef<HTMLDivElement>(null);
  const isLg = useIsLgUp(1024);
  const isLandscape = useLandscapePhone();
  const isPanel = isLg || isLandscape;
  const keyboardUp = useCallViewportVars(callRef);

  const [swapped, setSwapped] = useState(false);
  const [chromeVisible, setChromeVisible] = useState(true);
  const [chatOpen, setChatOpen] = useState(isPanel);
  const [readCount, setReadCount] = useState(chat.messages.length);
  const [peek, setPeek] = useState<{ body: string; label: string } | null>(null);
  const elapsed = useCallElapsed(controls.connected);

  const themText = stageThem.level === "text";
  const themMedia = !themText;
  const showSelfView = stageYou.level === "full";
  const typingMode = !isPanel && themMedia && chatOpen && keyboardUp;
  const kbdOn = typingMode;

  const canSwap =
    !isPanel && stageYou.level === "full" && stageThem.level === "full";
  const connWeak =
    stageThem.health === "weak" ||
    stageThem.health === "reconnecting" ||
    stageThem.health === "offline";

  useEffect(() => {
    setChatOpen(isPanel);
  }, [isPanel]);

  useEffect(() => {
    if (chatOpen || kbdOn || connWeak) {
      setChromeVisible(true);
    }
  }, [chatOpen, kbdOn, connWeak]);

  const lockCallScroll = useCallback(() => {
    window.scrollTo(0, 0);
    document.documentElement.scrollTop = 0;
    document.body.scrollTop = 0;
    document.getElementById("main-content")?.scrollTo(0, 0);
    callRef.current?.scrollTo(0, 0);
  }, []);

  useLayoutEffect(() => {
    lockCallScroll();
  }, [lockCallScroll]);

  useEffect(() => {
    const el = callRef.current;
    if (!el) {
      return;
    }
    const pin = () => {
      if (el.scrollTop !== 0) {
        el.scrollTop = 0;
      }
    };
    pin();
    el.addEventListener("scroll", pin, { passive: true });
    return () => el.removeEventListener("scroll", pin);
  }, [lockCallScroll]);

  const mainStage = swapped ? stageYou : stageThem;
  const pipStage = swapped ? stageThem : stageYou;
  const dimStage = partner.status === "ended";

  const chatUnread = !chatOpen && chat.messages.length > readCount;

  useEffect(() => {
    if (chatOpen) {
      setReadCount(chat.messages.length);
      setPeek(null);
    }
  }, [chatOpen, chat.messages.length]);

  useEffect(() => {
    const last = chat.messages[chat.messages.length - 1];
    if (!last || last.mine || chatOpen) {
      return;
    }
    setReadCount((c) => Math.min(c, chat.messages.length - 1));
    setPeek({ body: last.body, label: partnerLabel });
    const id = window.setTimeout(() => setPeek(null), 5000);
    return () => window.clearTimeout(id);
  }, [chat.messages, chatOpen, partnerLabel]);

  const toggleChat = useCallback(() => {
    setChatOpen((v) => !v);
  }, []);

  const toggleStageChrome = useCallback(
    (e: React.MouseEvent) => {
      if (stageThem.level !== "full" || isPanel) {
        return;
      }
      const el = e.target as HTMLElement;
      if (
        el.closest("button, .pip-float, .esc, .peek, .controls, .hud, input, a, .chip, .pill")
      ) {
        return;
      }
      setChromeVisible((v) => !v);
    },
    [isPanel, stageThem.level],
  );

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      setChromeVisible(true);
      if (e.target instanceof HTMLInputElement || e.target instanceof HTMLTextAreaElement) {
        if (e.key === "Escape") {
          setChatOpen(false);
        }
        return;
      }
      if (e.key === "c" || e.key === "C") {
        if (themMedia) {
          setChatOpen(true);
        }
      }
      if (e.key === "Escape" && chatOpen) {
        setChatOpen(false);
      }
      if (e.key === "e" || e.key === "E") {
        controls.onLeave();
      }
      if (e.key === "l" || e.key === "L") {
        controls.onOpenLevelSheet();
      }
      if (e.key === "m" || e.key === "M") {
        controls.onToggleMic?.();
      }
      if (e.key === "v" || e.key === "V") {
        controls.onToggleCamera?.();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [chatOpen, themMedia, controls]);

  const callData = {
    "data-them": levelDataAttr(stageThem.level),
    "data-me": levelDataAttr(stageYou.level),
    "data-chat": chatOpen || isPanel ? "open" : "closed",
    "data-panel": isPanel ? "on" : "off",
    "data-ui": chromeVisible ? "on" : "off",
    "data-muted": stageYou.muted ? "on" : "off",
    "data-peermuted": stageThem.muted ? "on" : "off",
    "data-cam": stageYou.cameraOff ? "off" : "on",
    "data-peercam": stageThem.cameraOff ? "off" : "on",
    "data-conn": connDataAttr(stageThem.health),
    "data-typing": chat.partnerTyping ? "on" : "off",
    "data-err": mediaError ? "on" : "off",
    "data-kbd": kbdOn ? "on" : "off",
  };

  const overlayMobileChrome = !themText && !isPanel;

  useEffect(() => {
    if (!overlayMobileChrome) {
      return;
    }
    document.body.classList.add("in-call-overlay");
    document.body.dataset.callKbd = kbdOn ? "on" : "off";
    document.body.dataset.callUi = chromeVisible ? "on" : "off";
    return () => {
      document.body.classList.remove("in-call-overlay");
      delete document.body.dataset.callKbd;
      delete document.body.dataset.callUi;
    };
  }, [overlayMobileChrome, kbdOn, chromeVisible]);

  const vesperControls = (
    <CallControls
      ref={chromeRef}
      {...controls}
      layout="vesper"
      sendLevel={stageYou.level}
      chatOpen={chatOpen}
      onToggleChat={toggleChat}
      chatUnread={chatUnread}
      onOpenSafety={() => safety.onOpenChange(true)}
      showChat
      className={overlayMobileChrome ? "call-mobile-chrome" : undefined}
    />
  );

  const selfView = showSelfView ? (
    <YouSelfView
      {...pipStage}
      who={pipStage.who}
      seed={pipStage.seed ?? (swapped ? "them" : "you")}
      mirrored={pipStage.who === "you"}
      boundsRef={stageBoundsRef}
      controlBarRef={chromeRef}
      forceFloat={!isPanel}
      onSwap={canSwap ? () => setSwapped((v) => !v) : undefined}
      className={cn(themMedia && "pip-float")}
    />
  ) : null;

  return (
    <main
      ref={callRef}
      className="call"
      {...callData}
      style={{ width: "100%" }}
      aria-label="In-call channel"
    >
      <section
        className="stage"
        id="stage"
        ref={stageBoundsRef}
        aria-label={`Channel with ${partnerLabel}`}
        onClick={toggleStageChrome}
      >
        {themText ? null : (
          <ThemMedia
            stage={mainStage}
            dimStage={dimStage}
            swapped={swapped}
          />
        )}

        {!themText ? (
          <CallTopChip
            youLevel={stageYou.level}
            themLevel={stageThem.level}
            themHealth={stageThem.health}
            youMuted={stageYou.muted}
            themMuted={stageThem.muted}
            partnerName={partnerLabel}
            elapsed={elapsed}
          />
        ) : null}

        {controls.escalation.kind !== "idle" && !themText ? (
          <div className="hud" style={{ top: "auto", bottom: 120 }}>
            <EscalationCard
              state={controls.escalation}
              onCancel={controls.onCancelProposal}
              onRespond={controls.onRespond}
            />
          </div>
        ) : null}

        {selfView}

        <MessagePeek
          label={peek?.label ?? ""}
          body={peek?.body ?? ""}
          visible={Boolean(peek) && !chatOpen && themMedia}
          onOpen={() => setChatOpen(true)}
        />

        {!themText && isPanel ? vesperControls : null}
      </section>

      {overlayMobileChrome && typeof document !== "undefined"
        ? createPortal(vesperControls, document.body)
        : null}

      {themText ? (
        <>
          <div className="tbar">
            <CallTopChip
              youLevel={stageYou.level}
              themLevel={stageThem.level}
              themHealth={stageThem.health}
              youMuted={stageYou.muted}
              themMuted={stageThem.muted}
              partnerName={partnerLabel}
              elapsed={elapsed}
            />
          </div>
          <VesperChatPanel
            variant="docked"
            open
            chat={chat}
            mediaError={mediaError}
            onRetry={onRetry}
          />
          <CallControls
            {...controls}
            layout="vesper"
            sendLevel={stageYou.level}
            onOpenSafety={() => safety.onOpenChange(true)}
            showChat={false}
          />
        </>
      ) : isPanel ? (
        <VesperChatPanel
          variant="docked"
          open
          chat={chat}
          mediaError={mediaError}
          onRetry={onRetry}
        />
      ) : (
        <VesperChatPanel
          variant="drawer"
          open={chatOpen}
          onClose={() => setChatOpen(false)}
          chat={chat}
          mediaError={mediaError}
          onRetry={onRetry}
          typingMode={typingMode}
          onComposerFocus={() => {
            if (!isPanel) {
              setChatOpen(true);
            }
          }}
        />
      )}

      <footer className="hints call-hints" aria-hidden>
        <span>
          <span className="keyhint">M</span> Mute
        </span>
        <span>
          <span className="keyhint">V</span> Camera
        </span>
        <span>
          <span className="keyhint">C</span> Chat
        </span>
        <span>
          <span className="keyhint">L</span> Channel
        </span>
        <span>
          <span className="keyhint">E</span> End
        </span>
      </footer>

      <ConnectingScreen visible={showConnecting} themLevel={stageThem.level} partnerName={partnerLabel} />

      <PermissionDeniedScreen
        visible={mediaPermissionDenied != null}
        kind={mediaPermissionDenied ?? "camera"}
        onRetry={() => onRetryMediaPermission?.()}
        onContinueText={() => onContinueInText?.()}
      />

      <PartnerOverlay
        partner={partner}
        onBackToLobby={onBackToLobby}
        onLeave={onLeaveFromOverlay ?? controls.onLeave}
        liked={postCallLiked}
        earlyPreLike={earlyPreLike}
        crewResolution={crewResolution}
        partnerName={partnerLabel}
        onLike={onLikeFromOverlay}
        vesper
      />

      <MutualLikeScreen
        visible={mutualLike}
        partnerName={partnerLabel}
        onOpenChat={() => onOpenMutualChat?.()}
        onBackMeet={() => onBackFromMutual?.()}
      />

      <HiddenVideoElements stageThem={stageThem} stageYou={stageYou} />
      <LevelSheet {...levelSheet} partnerName={partnerLabel} />
      <SafetySheet {...safety} partnerName={partnerLabel} />
    </main>
  );
}

function ThemMedia({
  stage,
  dimStage,
  swapped,
}: {
  stage: StageProps;
  dimStage: boolean;
  swapped: boolean;
}) {
  const isVideo = stage.level === "full";
  const isVoice = stage.level === "voice";

  if (isVideo) {
    return (
      <div className={cn("media video", stage.cameraOff && "camoff")}>
        {dimStage ? <div className="absolute inset-0 z-10 bg-scrim" aria-hidden /> : null}
        <Stage
          {...stage}
          seed={stage.seed ?? (swapped ? "you" : "them")}
          mirrored={stage.who === "you"}
          chrome={false}
          className="!absolute inset-0 !min-h-0 !rounded-none !border-0 !shadow-none"
        />
        <div className="scan" aria-hidden />
        {stage.cameraOff ? (
          <div className="camoff-note">
            <span className="face">?</span>
            <span>Camera off</span>
          </div>
        ) : null}
      </div>
    );
  }

  if (isVoice) {
    return (
      <div className="media voice">
        {dimStage ? <div className="absolute inset-0 z-10 bg-scrim" aria-hidden /> : null}
        <VoiceRingBars />
        <Stage
          {...stage}
          chrome={false}
          className="sr-only !absolute size-px overflow-hidden opacity-0"
        />
      </div>
    );
  }

  return null;
}

function HiddenVideoElements({ stageThem, stageYou }: { stageThem: StageProps; stageYou: StageProps }) {
  return (
    <div
      className="pointer-events-none fixed top-0 left-0 -z-10 h-px w-px overflow-hidden opacity-[0.01]"
      aria-hidden
    >
      <video ref={stageThem.videoRef} className="h-px w-px min-h-[2px] min-w-[2px]" autoPlay playsInline />
      <video ref={stageYou.videoRef} className="h-px w-px min-h-[2px] min-w-[2px]" autoPlay playsInline muted />
    </div>
  );
}