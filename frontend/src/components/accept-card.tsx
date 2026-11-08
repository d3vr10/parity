import type { RefObject } from "react";
import { useEffect, useRef, useState } from "react";
import type { QueueStatus } from "../api/client";
import { useDeadlineClock } from "../lib/use-deadline-clock";
import { presetLabel, type Preset } from "../types/preset";
import { cn } from "../lib/utils";
import { Button } from "./ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "./ui/dialog";
import { Drawer, DrawerContent, DrawerDescription, DrawerHeader, DrawerTitle } from "./ui/drawer";
import { useIsMobile } from "../lib/use-media";
import { sfx } from "../lib/sound";
import { haptics } from "../lib/haptics";

type Card = NonNullable<QueueStatus["accept_card"]>;

const ACCEPT_WINDOW_MS = 20_000;
const RING_R = 38;
const RING_C = 2 * Math.PI * RING_R;

function AcceptCardBody({
  card,
  expiresAt,
  onAccept,
  onDecline,
  busy,
  acceptRef,
}: {
  card: Card;
  expiresAt: number;
  onAccept: () => void;
  onDecline: () => void;
  busy: boolean;
  acceptRef: RefObject<HTMLButtonElement | null>;
}) {
  const clock = useDeadlineClock(expiresAt, 100);
  const want = card.partner_want_preset as Preset;
  const offer = card.partner_offer_preset as Preset;
  const progress = Math.max(0, Math.min(1, clock.remainingMs / ACCEPT_WINDOW_MS));
  const mode = `${presetLabel(want)} · ${presetLabel(offer)}`;

  const handleAccept = () => {
    sfx.youAccept();
    haptics.youAccept();
    onAccept();
  };

  return (
    <div className="flex flex-col gap-6 px-1 pb-2">
      <div className="relative flex justify-center">
        <svg width="88" height="88" viewBox="0 0 88 88" aria-hidden>
          <circle
            cx="44"
            cy="44"
            r={RING_R}
            fill="var(--muted)"
            fillOpacity="0.45"
            stroke="var(--border)"
            strokeWidth="3"
          />
          <circle
            cx="44"
            cy="44"
            r={RING_R}
            fill="none"
            stroke="var(--foreground)"
            strokeWidth="3"
            strokeLinecap="round"
            strokeDasharray={RING_C}
            strokeDashoffset={RING_C * (1 - progress)}
            transform="rotate(-90 44 44)"
          />
        </svg>
        <span className="absolute inset-0 flex items-center justify-center font-display text-lg tabular-nums">
          {Math.max(0, clock.remainingSec)}
        </span>
        <span className="sr-only">{Math.max(0, clock.remainingSec)} seconds left to accept</span>
      </div>

      <div className="flex min-h-[120px] overflow-hidden rounded-[var(--radius-panel)] border border-border">
        <div
          className={cn(
            "flex flex-1 flex-col items-center justify-end bg-you/0 p-3 transition-[background-color] duration-[240ms]",
            card.you_accepted && "bg-you",
          )}
          aria-label="You"
        >
          <span className="text-xs font-medium text-muted-foreground">You</span>
        </div>
        <div className="seam-v" role="presentation" />
        <div
          className={cn(
            "flex flex-1 flex-col items-center justify-end bg-them/0 p-3 transition-[background-color] duration-[240ms]",
            card.partner_accepted && "bg-them",
          )}
          aria-label="Them"
        >
          <span className="text-xs font-medium text-muted-foreground">Them</span>
        </div>
      </div>

      <p className="text-center text-sm text-muted-foreground">{mode}</p>

      <div className="grid grid-cols-2 gap-3">
        <Button variant="outline" className="h-12" disabled={busy} onClick={onDecline}>
          Decline
        </Button>
        <Button
          ref={acceptRef}
          className="h-12"
          disabled={busy || card.you_accepted}
          onClick={handleAccept}
        >
          {card.you_accepted ? "Waiting for them" : "Accept"}
        </Button>
      </div>
      <p className="text-center text-xs text-muted-foreground">Declining pauses queueing for 30 s</p>
    </div>
  );
}

export function AcceptCardOverlay({
  open,
  card,
  onAccept,
  onDecline,
  busy,
  acceptRef,
}: {
  open: boolean;
  card: Card | undefined;
  onAccept: () => void;
  onDecline: () => void;
  busy: boolean;
  acceptRef: RefObject<HTMLButtonElement | null>;
}) {
  const mobile = useIsMobile();
  const announced = useRef(false);
  const [expiresAt, setExpiresAt] = useState(0);

  useEffect(() => {
    if (!card) {
      setExpiresAt(0);
      return;
    }
    setExpiresAt(Date.now() + Math.max(0, card.seconds_left) * 1000);
  }, [card?.proposal_id]);

  useEffect(() => {
    if (open && card && !announced.current) {
      announced.current = true;
      sfx.proposal();
      if (document.hidden) {
        const t = setTimeout(() => {
          if (document.hidden) {
            sfx.proposalReminder();
          }
        }, 10000);
        return () => clearTimeout(t);
      }
    }
    if (!open) {
      announced.current = false;
    }
  }, [open, card]);

  useEffect(() => {
    if (card?.partner_accepted && !card.you_accepted) {
      sfx.peerAccepts();
    }
  }, [card?.partner_accepted, card?.you_accepted]);

  if (!card) {
    return null;
  }

  const title = "Someone is ready to talk";
  const body = (
    <AcceptCardBody
      card={card}
      expiresAt={expiresAt}
      onAccept={onAccept}
      onDecline={onDecline}
      busy={busy}
      acceptRef={acceptRef}
    />
  );

  if (mobile) {
    return (
      <Drawer open={open} onOpenChange={() => {}}>
        <DrawerContent className="rounded-t-[var(--radius-sheet)] border border-border bg-card px-6 pb-8">
          <DrawerHeader className="text-left">
            <DrawerTitle className="font-display text-[23px] font-semibold">{title}</DrawerTitle>
            <DrawerDescription className="sr-only">
              Someone is ready to talk. You have 20 seconds.
            </DrawerDescription>
          </DrawerHeader>
          <div aria-live="polite" className="sr-only">
            {open ? "Someone is ready to talk. You have 20 seconds." : ""}
          </div>
          {body}
        </DrawerContent>
      </Drawer>
    );
  }

  return (
    <Dialog open={open} onOpenChange={() => {}}>
      <DialogContent
        className="max-w-md rounded-[var(--radius-panel)] border border-border shadow-lift"
        onPointerDownOutside={(e) => e.preventDefault()}
        onEscapeKeyDown={(e) => e.preventDefault()}
      >
        <DialogHeader>
          <DialogTitle className="font-display text-[23px] font-semibold">{title}</DialogTitle>
          <DialogDescription className="sr-only">
            Someone is ready to talk. You have 20 seconds.
          </DialogDescription>
        </DialogHeader>
        <div aria-live="polite" className="sr-only">
          {open ? "Someone is ready to talk. You have 20 seconds." : ""}
        </div>
        {body}
      </DialogContent>
    </Dialog>
  );
}
