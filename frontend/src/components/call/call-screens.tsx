import { useEffect, useRef } from "react";
import { MicOffIcon, VideoOffIcon } from "lucide-react";
import { Button } from "../ui/button";
import { presetLabel, type Preset } from "../../types/preset";
import type { Level } from "./stage";
import type { MediaPermissionKind } from "../../lib/call-partner-label";

function levelWord(level: Level): string {
  const p: Preset = level === "full" ? "full" : level === "voice" ? "voice" : "text";
  return presetLabel(p).toLowerCase();
}

export function ConnectingScreen({
  visible,
  themLevel,
  partnerName,
}: {
  visible: boolean;
  themLevel: Level;
  partnerName: string;
}) {
  if (!visible) {
    return null;
  }
  return (
    <section className="screen on" aria-label="Connecting" role="status">
      <div className="box">
        <div className="spin" aria-hidden />
        <h2>
          Opening a <span>{levelWord(themLevel)}</span> channel
        </h2>
        <p>
          Setting up the link with {partnerName}. This takes a few seconds.
        </p>
      </div>
    </section>
  );
}

export function WaitingLikeScreen({
  visible,
  partnerName,
}: {
  visible: boolean;
  partnerName: string;
}) {
  if (!visible) {
    return null;
  }
  return (
    <section className="screen on" aria-label="Waiting for crew decision">
      <div className="box">
        <div className="spin" aria-hidden />
        <h2>Waiting for {partnerName}</h2>
        <p>Your choice is in. A match opens the chat.</p>
      </div>
    </section>
  );
}

export function PermissionDeniedScreen({
  visible,
  kind,
  onRetry,
  onContinueText,
}: {
  visible: boolean;
  kind: MediaPermissionKind;
  onRetry: () => void;
  onContinueText: () => void;
}) {
  if (!visible) {
    return null;
  }
  const camera = kind === "camera";
  return (
    <section className="screen on" aria-labelledby="dn-t" role="alertdialog">
      <div className="box">
        <div className="denied-ico">
          {camera ? (
            <VideoOffIcon className="ico" aria-hidden />
          ) : (
            <MicOffIcon className="ico" aria-hidden />
          )}
        </div>
        <h2 id="dn-t">{camera ? "Camera blocked" : "Microphone blocked"}</h2>
        <p>
          The channel cannot use your {camera ? "camera" : "microphone"}. Allow it in your browser, then try again. Or
          continue in Text, and nothing is lost.
        </p>
        <div className="acts">
          <Button size="block" className="min-w-[180px]" onClick={onRetry}>
            Try again
          </Button>
          <Button variant="ghost" size="block" className="min-w-[180px]" onClick={onContinueText}>
            Continue in Text
          </Button>
        </div>
      </div>
    </section>
  );
}

export function MutualLikeScreen({
  visible,
  partnerName,
  onOpenChat,
  onBackMeet,
}: {
  visible: boolean;
  partnerName: string;
  onOpenChat: () => void;
  onBackMeet: () => void;
}) {
  const mergeRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!visible) {
      return;
    }
    const id = requestAnimationFrame(() => mergeRef.current?.classList.add("merge"));
    return () => cancelAnimationFrame(id);
  }, [visible]);

  if (!visible) {
    return null;
  }
  return (
    <section className="screen on" aria-labelledby="mu-t">
      <div className="box">
        <div className="big-core" ref={mergeRef} aria-hidden>
          <i />
          <i />
        </div>
        <h2 id="mu-t">{partnerName} is in your crew</h2>
        <p>You both said yes. The chat is ready whenever you are.</p>
        <div className="acts">
          <Button size="block" className="min-w-[180px]" onClick={onOpenChat}>
            Open chat
          </Button>
          <Button variant="ghost" size="block" className="min-w-[180px]" onClick={onBackMeet}>
            Back to Meet
          </Button>
        </div>
      </div>
    </section>
  );
}