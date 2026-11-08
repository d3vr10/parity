import { useCallback, useEffect, useRef, useState } from "react";
import { useNavigate } from "react-router-dom";
import { api, ApiError } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { getQueueSessionId } from "../lib/queue-session";
import { unlockAudio, sfx } from "../lib/sound";
import { AcceptCardOverlay } from "../components/accept-card";
import { JoinMoment } from "../components/join-moment";
import { PresetNest } from "../components/preset-nest";
import { SearchTrack } from "../components/search-track";
import { SectionHeader } from "../components/parity";
import { Shell } from "../components/shell";
import { Button } from "../components/ui/button";
import { LikeWindowDialog } from "./LikeWindowDialog";
import type { Preset } from "../types/preset";
import { parseDeadlineMs, useDeadlineClock } from "../lib/use-deadline-clock";

const MATCH_CLOSED = "That match did not go through. You are still in line.";
const WINDOW_ENDED = "That window ended. Join again when you are ready.";

export function QueuePage() {
  const auth = useAuth();
  const session = useSession();
  const navigate = useNavigate();
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  const [banner, setBanner] = useState<string | null>(null);
  const [joinDone, setJoinDone] = useState(false);
  const [want, setWant] = useState<Preset | "">("");
  const [offer, setOffer] = useState<Preset | "">("");
  const [preferSoftMatch, setPreferSoftMatch] = useState(false);
  const { queue } = session;
  const commitStarted = useRef(false);
  const lastAcceptCard = useRef(queue.accept_card);
  const acceptRef = useRef<HTMLButtonElement>(null);
  const prevState = useRef(session.queue.state);
  const [cooldownUntil, setCooldownUntil] = useState<number | null>(null);
  const cooldown = useDeadlineClock(cooldownUntil);

  useEffect(() => {
    const serverUntil = parseDeadlineMs(queue.decline_cooldown_until);
    if (serverUntil && serverUntil > Date.now()) {
      setCooldownUntil((prev) => Math.max(prev ?? 0, serverUntil));
    }
  }, [queue.decline_cooldown_until]);

  const completeJoin = useCallback(() => setJoinDone(true), []);

  useEffect(() => {
    if (queue.state !== "committed") {
      setJoinDone(false);
      commitStarted.current = false;
    }
  }, [queue.state]);

  useEffect(() => {
    const p = session.profile;
    if (p) {
      setWant(p.want_preset);
      setOffer(p.offer_preset);
    }
  }, [session.profile]);

  useEffect(() => {
    if (prevState.current === "proposed" && queue.state === "waiting") {
      setBanner(MATCH_CLOSED);
    }
    if (prevState.current === "proposed" && queue.state === "idle") {
      const until = parseDeadlineMs(queue.decline_cooldown_until);
      if (!until || until <= Date.now()) {
        setBanner(WINDOW_ENDED);
      }
    }
    prevState.current = queue.state;
  }, [queue.state, queue.decline_cooldown_until]);

  useEffect(() => {
    if (queue.accept_card) {
      lastAcceptCard.current = queue.accept_card;
    }
  }, [queue.accept_card]);

  useEffect(() => {
    if (queue.state === "proposed" && queue.accept_card) {
      acceptRef.current?.focus();
    }
  }, [queue.state, queue.accept_card?.proposal_id]);

  useEffect(() => {
    if (queue.state !== "committed" || !joinDone || !auth.accessToken || commitStarted.current) {
      return;
    }
    if (session.likeWindowCallId || !queue.partner_user_id || !queue.proposal_id) {
      return;
    }
    commitStarted.current = true;
    (async () => {
      try {
        const card = queue.accept_card ?? lastAcceptCard.current;
        const call = await api.startCall(
          auth.accessToken!,
          queue.partner_user_id!,
          queue.proposal_id!,
          offer || session.profile?.offer_preset || undefined,
          card?.partner_offer_preset,
          want || session.profile?.want_preset || undefined,
          card?.partner_want_preset,
        );
        const st = await api.getCallState(auth.accessToken!, call.call_id);
        if (st.state === "ended" || st.state === "closed") {
          commitStarted.current = false;
          setBanner(MATCH_CLOSED);
          await api.leaveQueue(auth.accessToken!);
          await session.refreshQueue();
          return;
        }
        await api.leaveQueue(auth.accessToken!).catch(() => {});
        await session.refreshQueue();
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
        const msg = e instanceof Error ? e.message : String(e);
        setError(msg);
        if (/already ended|call finished/i.test(msg)) {
          setBanner(MATCH_CLOSED);
        } else {
          setBanner(MATCH_CLOSED);
        }
        try {
          await api.leaveQueue(auth.accessToken!);
          await session.refreshQueue();
        } catch {
          /* ignore */
        }
      }
    })();
  }, [
    queue.state,
    queue.partner_user_id,
    queue.proposal_id,
    auth.accessToken,
    navigate,
    session.likeWindowCallId,
    joinDone,
  ]);

  const join = async () => {
    if (!auth.accessToken || !session.profile?.user_id || !want || !offer) {
      return;
    }
    unlockAudio();
    setBusy(true);
    setError(null);
    setBanner(null);
    try {
      await api.putProfile(auth.accessToken, {
        want_preset: want,
        offer_preset: offer,
        coarse_area: session.profile.coarse_area,
        relaxation_enabled: session.profile.relaxation_enabled,
      });
      await session.refreshProfile({ silent: true });
      await api.joinQueue(
        auth.accessToken,
        getQueueSessionId(session.profile.user_id),
        preferSoftMatch || undefined,
      );
      await session.refreshQueue();
      sfx.queueJoined();
    } catch (e) {
      if (e instanceof ApiError && e.status === 429) {
        const body = e.body as { retry_after_ms?: number } | undefined;
        const retry = typeof body?.retry_after_ms === "number" ? body.retry_after_ms : 0;
        if (retry > 0) {
          setCooldownUntil((prev) => Math.max(prev ?? 0, Date.now() + retry));
        }
        await session.refreshQueue();
      } else {
        if (e instanceof ApiError && e.status >= 500) {
          setError("Could not join the queue. Try again in a moment.");
        } else {
          setError(e instanceof Error ? e.message : String(e));
        }
      }
    } finally {
      setBusy(false);
    }
  };

  const leave = async () => {
    if (!auth.accessToken) {
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await api.leaveQueue(auth.accessToken);
      await session.refreshQueue();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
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
      const resp = await api.declineProposal(auth.accessToken, card.proposal_id, `decline:${card.proposal_id}`);
      const until = parseDeadlineMs(resp.decline_cooldown_until);
      if (until) {
        setCooldownUntil(until);
      }
      await session.refreshQueue();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  const enableSofterMatches = async () => {
    if (!auth.accessToken || !session.profile) {
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await api.leaveQueue(auth.accessToken);
      await api.joinQueue(
        auth.accessToken,
        getQueueSessionId(session.profile.user_id),
        true,
      );
      await session.refreshQueue();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  const widenSearch = async () => {
    if (!auth.accessToken || !session.profile) {
      return;
    }
    await api.putProfile(auth.accessToken, {
      want_preset: session.profile.want_preset,
      offer_preset: session.profile.offer_preset,
      coarse_area: session.profile.coarse_area,
      relaxation_enabled: true,
    });
    await session.refreshProfile();
  };

  const inCooldown = cooldown.active;
  const showJoin = queue.state === "committed" && !joinDone;
  const presetsReady = Boolean(want && offer);

  return (
    <Shell grain className="gap-10">

      {banner ? (
        <p className="min-h-[3rem] rounded-[var(--radius-panel)] border border-border bg-card px-4 py-3 text-sm text-foreground">
          {banner}
        </p>
      ) : null}

      {inCooldown ? (
        <div className="min-h-[8rem] space-y-2 rounded-[var(--radius-panel)] border border-border bg-card p-6 text-left">
          <p className="font-display text-[23px] font-semibold">Paused</p>
          <p className="tabular-nums text-muted-foreground">
            You can queue again in {cooldown.label}
          </p>
        </div>
      ) : queue.state === "idle" ? (
        <div className="flex flex-col items-start gap-10 pt-2">
          <SectionHeader
            align="start"
            size="page"
            title="Meet"
            description="Pick how you want to connect. You can change the level during the call — nothing is shared without a yes."
          />
          <PresetNest label="What you want" value={want} onChange={setWant} />
          <PresetNest label="What you offer" value={offer} onChange={setOffer} />
          <label className="flex max-w-sm cursor-pointer items-start gap-3 text-left text-sm text-muted-foreground">
            <input
              type="checkbox"
              className="mt-1 rounded border border-border"
              checked={preferSoftMatch}
              onChange={(e) => setPreferSoftMatch(e.target.checked)}
            />
            <span>
              Allow softer matches so we can pair you sooner if nobody fits your match preferences
              exactly.
            </span>
          </label>
          <Button
            className="w-full max-w-sm"
            onClick={join}
            disabled={busy || !presetsReady || inCooldown}
          >
            Find someone
          </Button>
        </div>
      ) : queue.state === "waiting" ? (
        <div className="flex flex-col items-start gap-8 pt-10">
          <SearchTrack
            waitSeconds={queue.wait_seconds ?? 0}
            joinedAt={queue.joined_at}
            widening={Boolean(queue.widening_search)}
            relaxationEnabled={session.profile?.relaxation_enabled ?? true}
            noMatchSuggestWiden={queue.no_match_suggest_widen}
            preferSoftMatch={queue.prefer_soft_match}
            onWiden={session.profile?.relaxation_enabled ? undefined : widenSearch}
            onEnableSoftMatch={queue.prefer_soft_match ? undefined : enableSofterMatches}
          />
          <Button variant="outline" className="w-full max-w-xs" onClick={leave} disabled={busy}>
            Leave queue
          </Button>
        </div>
      ) : queue.state === "committed" ? (
        <div className="min-h-[8rem] rounded-[var(--radius-panel)] border border-border bg-card p-6 text-left">
          <p className="font-display text-[23px] font-semibold">Connecting</p>
        </div>
      ) : null}

      {error ? <p className="text-sm text-destructive">{error}</p> : null}

      <AcceptCardOverlay
        open={queue.state === "proposed" && Boolean(queue.accept_card)}
        card={queue.accept_card}
        onAccept={accept}
        onDecline={decline}
        busy={busy}
        acceptRef={acceptRef}
      />

      {showJoin ? <JoinMoment onComplete={completeJoin} /> : null}

      <LikeWindowDialog />

    </Shell>
  );
}
