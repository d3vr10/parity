import { useCallback, useEffect, useRef, useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import { api, ApiError, type ChatThread } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { getQueueSessionId } from "../lib/queue-session";
import { unlockAudio, sfx } from "../lib/sound";
import { AcceptCardOverlay } from "../components/accept-card";
import { JoinMoment } from "../components/join-moment";
import { SearchTrack } from "../components/search-track";
import { Button } from "../components/ui/button";
import { LevelPips } from "../components/vesper/pips";
import { RadarScanner } from "../components/vesper/radar";
import { VesperFace } from "../components/vesper/vesper-face";
import { MeetPreferencesPanel } from "../components/vesper/meet-preferences/meet-preferences-panel";
import { useMeetPreferences } from "../hooks/use-meet-preferences";
import { presetLabel } from "../types/preset";
import { parseDeadlineMs, useDeadlineClock } from "../lib/use-deadline-clock";
import { getCachedCrewThreads, setCachedCrewThreads } from "../lib/crew-threads-cache";
import { cacheCallRoute } from "../lib/call-route-cache";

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
  const { queue } = session;
  const commitStarted = useRef(false);
  const lastAcceptCard = useRef(queue.accept_card);
  const acceptRef = useRef<HTMLButtonElement>(null);
  const prevState = useRef(session.queue.state);
  const [cooldownUntil, setCooldownUntil] = useState<number | null>(null);
  const cooldown = useDeadlineClock(cooldownUntil);
  const [crewThreads, setCrewThreads] = useState<ChatThread[]>(
    () => getCachedCrewThreads()?.slice(0, 5) ?? [],
  );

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

  const meetPrefs = useMeetPreferences(
    auth.accessToken,
    session.profile ?? null,
    queue.state === "waiting",
    async () => {
      await session.refreshProfile({ silent: true });
    },
  );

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
    if (!queue.partner_user_id || !queue.proposal_id) {
      return;
    }
    session.setLikeWindowCallId(null);
    commitStarted.current = true;
    (async () => {
      try {
        const card = queue.accept_card ?? lastAcceptCard.current;
        const call = await api.startCall(
          auth.accessToken!,
          queue.partner_user_id!,
          queue.proposal_id!,
          card?.call_level,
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
        const route = {
          roomId: call.room_id,
          peerId: call.peer_id,
          partnerUserId: queue.partner_user_id!,
          proposalId: queue.proposal_id,
          partnerLabel: call.partner_label,
        };
        cacheCallRoute(call.call_id, route);
        navigate(`/call/${call.call_id}`, {
          replace: true,
          state: route,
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
    session,
    joinDone,
  ]);

  const join = async () => {
    if (!auth.accessToken || !session.profile?.user_id) {
      return;
    }
    unlockAudio();
    setBusy(true);
    setError(null);
    setBanner(null);
    try {
      await api.putProfile(auth.accessToken, {
        want_preset: meetPrefs.callLevel,
        offer_preset: meetPrefs.callLevel,
        coarse_area: session.profile.coarse_area,
        relaxation_enabled: meetPrefs.relaxation,
      });
      await session.refreshProfile({ silent: true });
      meetPrefs.clearPendingOnJoin();
      await api.joinQueue(auth.accessToken, getQueueSessionId(session.profile.user_id));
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
      sfx.declined();
      await session.refreshQueue();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  const widenThisSearch = async () => {
    if (!auth.accessToken) {
      return;
    }
    setBusy(true);
    setError(null);
    try {
      await api.widenQueueSearch(auth.accessToken);
      await session.refreshQueue();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };

  const inCooldown = cooldown.active;
  const showJoin = queue.state === "committed" && !joinDone;
  const scanning = queue.state === "waiting";
  const channelLocked = scanning || queue.state === "proposed" || queue.state === "committed";
  const callLabel = presetLabel(meetPrefs.summary.callLevel);

  useEffect(() => {
    if (!auth.accessToken) return;
    void api.listChatThreads(auth.accessToken).then((r) => {
      setCachedCrewThreads(r.threads);
      setCrewThreads(r.threads.slice(0, 5));
    });
  }, [auth.accessToken]);

  return (
    <div className="meet">
      {banner ? (
        <div className="notice" style={{ gridColumn: "1 / -1" }} role="status">
          {banner}
        </div>
      ) : null}

      <MeetPreferencesPanel prefs={meetPrefs} channelLocked={channelLocked} scanning={scanning} />

      <section
        className={
          scanning
            ? "stage scanning"
            : queue.state === "idle" && !inCooldown
              ? "stage meet-idle"
              : "stage"
        }
        aria-live="polite"
      >
        {inCooldown ? (
          <>
            <h1 className="headline">Paused</h1>
            <p className="lede tabular-nums">You can queue again in {cooldown.label}</p>
          </>
        ) : queue.state === "idle" ? (
          <>
            <RadarScanner />
            <div className="when-idle" style={{ display: "grid", gap: 12, justifyItems: "center" }}>
              <h1 className="headline">Channel is quiet.</h1>
              <p className="lede">
                Off shift. Open a <b>{callLabel}</b> channel and the back channel finds someone on your
                terms.
              </p>
            </div>
            <div className="actions when-idle">
              <Button onClick={() => void join()} disabled={busy || inCooldown}>
                Open channel
              </Button>
            </div>
            <a href="#meet-prefs" className="prefs-scroll-hint when-idle">
              Your preferences below
            </a>
          </>
        ) : scanning ? (
          <>
            <SearchTrack
              waitSeconds={queue.wait_seconds ?? 0}
              joinedAt={queue.joined_at}
              widening={Boolean(queue.widening_search)}
              searchStage={queue.search_stage}
              secondsUntilNextStage={queue.seconds_until_next_stage}
              strictSearch={queue.strict_search}
              relaxationEnabled={session.profile?.relaxation_enabled ?? true}
              noMatchSuggestWiden={queue.no_match_suggest_widen}
              preferSoftMatch={queue.widen_this_search ?? queue.prefer_soft_match}
              onWiden={
                queue.widen_this_search || queue.prefer_soft_match ? undefined : widenThisSearch
              }
              onEnableSoftMatch={
                queue.widen_this_search || queue.prefer_soft_match ? undefined : widenThisSearch
              }
            />
            <Button variant="ghost" onClick={() => void leave()} disabled={busy}>
              Stop scanning
            </Button>
          </>
        ) : queue.state === "committed" ? (
          <>
            <h1 className="headline">Connecting</h1>
            <p className="lede">Opening channel with your match…</p>
          </>
        ) : null}
        {error ? <p className="bad">{error}</p> : null}
      </section>

      <aside className="col" aria-label="Crew">
        <section className="panel" aria-labelledby="crew-t">
          <h2 className="ptitle" id="crew-t">
            Crew <small>Recent</small>
          </h2>
          <div className="crew">
            {crewThreads.length === 0 ? (
              <p className="px-[18px] py-3 text-muted-foreground">No recent threads yet.</p>
            ) : (
              crewThreads.map((t) => (
                <Link
                  key={t.thread_id}
                  to={`/chat/${t.thread_id}`}
                  className="person"
                >
                  <VesperFace
                    id={t.partner_user_id}
                    name={t.partner_label ?? "Crew"}
                    hasAvatar={t.has_avatar}
                    avatarVersion={t.avatar_version}
                  />
                  <span className="n">{t.partner_label ?? "Crew"}</span>
                  <span className="w">Thread</span>
                  <LevelPips level="text" className="pips" />
                </Link>
              ))
            )}
          </div>
        </section>
      </aside>

      <AcceptCardOverlay
        open={queue.state === "proposed" && Boolean(queue.accept_card)}
        card={queue.accept_card}
        onAccept={accept}
        onDecline={decline}
        busy={busy}
        acceptRef={acceptRef}
      />

      {showJoin ? <JoinMoment onComplete={completeJoin} /> : null}

    </div>
  );
}
