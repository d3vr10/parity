import { useEffect, useRef, useState, type RefObject } from "react";
import { Link, useNavigate } from "react-router-dom";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { getQueueSessionId } from "../lib/queue-session";
import { Shell, SettingsLink, Wordmark } from "../components/shell";
import { Button } from "../components/ui/button";
import { Card, CardContent, CardHeader } from "../components/ui/card";
import { presetLabel, type Preset } from "../types/preset";
import { LikeWindowDialog } from "./LikeWindowDialog";

function formatCooldown(until: string): string {
  const ms = new Date(until).getTime() - Date.now();
  if (ms <= 0) {
    return "0:00";
  }
  const sec = Math.ceil(ms / 1000);
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return `${m}:${s.toString().padStart(2, "0")}`;
}

export function QueuePage() {
  const auth = useAuth();
  const session = useSession();
  const navigate = useNavigate();
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const commitStarted = useRef(false);
  const acceptRef = useRef<HTMLButtonElement>(null);
  const { queue } = session;

  useEffect(() => {
    if (!auth.accessToken) {
      return;
    }
    const tick = () => session.refreshQueue().catch(() => {});
    tick();
    const id = setInterval(tick, 1000);
    return () => clearInterval(id);
  }, [auth.accessToken, session]);

  useEffect(() => {
    if (queue.state === "proposed" && queue.accept_card && acceptRef.current) {
      acceptRef.current.focus();
    }
  }, [queue.state, queue.accept_card?.proposal_id]);

  useEffect(() => {
    if (queue.state !== "committed" || !auth.accessToken || commitStarted.current) {
      return;
    }
    if (session.likeWindowCallId) {
      return;
    }
    if (!queue.partner_user_id || !queue.proposal_id) {
      return;
    }
    commitStarted.current = true;
    (async () => {
      try {
        const call = await api.startCall(
          auth.accessToken!,
          queue.partner_user_id!,
          queue.proposal_id!,
        );
        navigate(`/call/${call.call_id}`, {
          replace: true,
          state: {
            roomId: call.room_id,
            peerId: call.peer_id,
            partnerUserId: queue.partner_user_id,
            proposalId: queue.proposal_id,
          },
        });
      } catch (e) {
        commitStarted.current = false;
        setError(e instanceof Error ? e.message : String(e));
      }
    })();
  }, [queue.state, queue.partner_user_id, queue.proposal_id, auth.accessToken, navigate, session.likeWindowCallId]);

  const join = async () => {
    if (!auth.accessToken || !session.profile?.user_id) {
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await api.joinQueue(auth.accessToken, getQueueSessionId(session.profile.user_id));
      await session.refreshQueue();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  const leave = async () => {
    if (!auth.accessToken) {
      return;
    }
    setBusy(true);
    await api.leaveQueue(auth.accessToken);
    await session.refreshQueue();
    setBusy(false);
  };

  const accept = async () => {
    const card = queue.accept_card;
    if (!auth.accessToken || !card) {
      return;
    }
    setBusy(true);
    try {
      await api.acceptProposal(auth.accessToken, card.proposal_id, `accept:${card.proposal_id}`);
      await session.refreshQueue();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  const decline = async () => {
    const card = queue.accept_card;
    if (!auth.accessToken || !card) {
      return;
    }
    setBusy(true);
    try {
      await api.declineProposal(auth.accessToken, card.proposal_id, `decline:${card.proposal_id}`);
      await session.refreshQueue();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  const cooldownUntil = queue.decline_cooldown_until;
  const inCooldown = cooldownUntil && new Date(cooldownUntil).getTime() > Date.now();

  return (
    <Shell className="justify-between gap-6">
      <div className="flex items-center justify-between">
        <Wordmark />
        <div className="flex items-center gap-4">
          <Link to="/chat" className="text-sm text-muted hover:text-foreground">
            Messages
          </Link>
          <SettingsLink />
        </div>
      </div>

      {inCooldown ? (
        <Card>
          <CardHeader>
            <h2 className="font-display text-2xl">Paused</h2>
            <p className="text-muted">You can queue again in {formatCooldown(cooldownUntil!)}.</p>
          </CardHeader>
        </Card>
      ) : queue.state === "idle" ? (
        <Card>
          <CardHeader>
            <h2 className="font-display text-2xl">Ready when you are.</h2>
          </CardHeader>
          <CardContent>
            <Button className="w-full" onClick={join} disabled={busy}>
              Join queue
            </Button>
          </CardContent>
        </Card>
      ) : queue.state === "waiting" ? (
        <Card className="relative overflow-hidden">
          <div className="absolute inset-x-0 top-0 h-0.5 animate-pulse bg-primary/40 motion-reduce:animate-none" />
          <CardHeader>
            <h2 className="font-display text-2xl">Looking.</h2>
            {session.profile?.coarse_area ? (
              <p className="text-sm text-muted">
                Area: <span className="font-medium text-foreground">{session.profile.coarse_area}</span>
                {" · "}
                only others in the same area match
              </p>
            ) : null}
            <p className="font-mono text-sm tabular-nums text-muted">{queue.wait_seconds ?? 0}s</p>
            {queue.widening_search ? <p className="text-sm text-muted">Search is widening.</p> : null}
          </CardHeader>
          <CardContent>
            <Button variant="ghost" className="w-full" onClick={leave} disabled={busy}>
              Leave queue
            </Button>
          </CardContent>
        </Card>
      ) : queue.state === "proposed" && queue.accept_card ? (
        <AcceptCardView
          card={queue.accept_card}
          onAccept={accept}
          onDecline={decline}
          busy={busy}
          acceptRef={acceptRef}
        />
      ) : queue.state === "committed" ? (
        <Card>
          <CardHeader>
            <h2 className="font-display text-2xl">Connecting</h2>
          </CardHeader>
        </Card>
      ) : null}

      {error ? <p className="text-sm text-destructive">{error}</p> : null}

      <LikeWindowDialog />

      <p className="text-center text-xs text-muted">
        <Link to="/settings" className="underline-offset-2 hover:underline">
          Settings
        </Link>
      </p>
    </Shell>
  );
}

function AcceptCardView({
  card,
  onAccept,
  onDecline,
  busy,
  acceptRef,
}: {
  card: NonNullable<import("../api/client").QueueStatus["accept_card"]>;
  onAccept: () => void;
  onDecline: () => void;
  busy: boolean;
  acceptRef: RefObject<HTMLButtonElement | null>;
}) {
  const urgent = card.seconds_left <= 5;
  const want = card.partner_want_preset as Preset;
  const offer = card.partner_offer_preset as Preset;
  return (
    <Card>
      <CardHeader className="items-center text-center">
        <p
          className={`font-display text-5xl tabular-nums ${urgent ? "text-destructive" : "text-foreground"}`}
        >
          {Math.max(0, card.seconds_left)}s
        </p>
        <p className="text-sm">They want {presetLabel(want)}</p>
        <p className="text-sm">They offer {presetLabel(offer)}</p>
      </CardHeader>
      <CardContent className="flex flex-col gap-3">
        <Button
          ref={acceptRef}
          className="w-full"
          disabled={busy || card.you_accepted}
          onClick={onAccept}
        >
          {card.you_accepted ? "Waiting for them" : "Accept"}
        </Button>
        <Button variant="link" className="w-full" disabled={busy} onClick={onDecline}>
          Decline
        </Button>
      </CardContent>
    </Card>
  );
}
