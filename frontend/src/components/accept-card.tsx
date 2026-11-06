import type { RefObject } from "react";
import { useEffect, useRef } from "react";
import type { QueueStatus } from "../api/client";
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

function AcceptCardBody({
  card,
  onAccept,
  onDecline,
  busy,
  acceptRef,
}: {
  card: Card;
  onAccept: () => void;
  onDecline: () => void;
  busy: boolean;
  acceptRef: RefObject<HTMLButtonElement | null>;
}) {
  const want = card.partner_want_preset as Preset;
  const offer = card.partner_offer_preset as Preset;
  const progress = Math.max(0, Math.min(1, card.seconds_left / 20));
  const mode = `${presetLabel(want)} · ${presetLabel(offer)}`;

  const handleAccept = () => {
    sfx.youAccept();
    haptics.youAccept();
    onAccept();
  };

  return (
    <div className="flex flex-col gap-6 px-1 pb-2">
      <div className="flex justify-center" aria-hidden>
        <svg width="88" height="88" viewBox="0 0 88 88">
          <circle
            cx="44"
            cy="44"
            r="38"
            fill="none"
            stroke="var(--line)"
            strokeWidth="3"
          />
          <circle
            cx="44"
            cy="44"
            r="38"
            fill="none"
            stroke="var(--ink)"
            strokeWidth="2"
            strokeLinecap="round"
            strokeDasharray={`${2 * Math.PI * 38}`}
            strokeDashoffset={`${2 * Math.PI * 38 * (1 - progress)}`}
            transform="rotate(-90 44 44)"
          />
        </svg>
      </div>

      <div className="flex min-h-[120px] overflow-hidden rounded-[var(--radius-panel)] border-[1.5px] border-line">
        <div
          className={cn(
            "flex flex-1 flex-col items-center justify-end bg-you/0 p-3 transition-[background-color] duration-[240ms]",
            card.you_accepted && "bg-you",
          )}
          aria-label="You"
        >
          <span className="text-xs font-medium text-ink-soft">You</span>
        </div>
        <div className="seam-v" role="presentation" />
        <div
          className={cn(
            "flex flex-1 flex-col items-center justify-end bg-them/0 p-3 transition-[background-color] duration-[240ms]",
            card.partner_accepted && "bg-them",
          )}
          aria-label="Them"
        >
          <span className="text-xs font-medium text-ink-soft">Them</span>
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
      onAccept={onAccept}
      onDecline={onDecline}
      busy={busy}
      acceptRef={acceptRef}
    />
  );

  if (mobile) {
    return (
      <Drawer open={open} onOpenChange={() => {}}>
        <DrawerContent className="rounded-t-[var(--radius-sheet)] border-[1.5px] border-line bg-card px-6 pb-8">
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
        className="max-w-md rounded-[var(--radius-panel)] border-[1.5px] border-line shadow-lift"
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
