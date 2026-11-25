import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { api, ApiError, type Profile, type QueueStatus } from "./api/client";
import { useLocation } from "react-router-dom";
import { useAuth } from "./AuthContext";
import { useQueueTabPresence } from "./lib/queue-presence";
import { mergeQueuePatch, queueRealtime } from "./lib/queue-realtime";

type SessionState = {
  profile: Profile | null;
  profileLoading: boolean;
  needsProfile: boolean;
  needsUsername: boolean;
  queue: QueueStatus;
  refreshProfile: (opts?: { silent?: boolean }) => Promise<void>;
  refreshQueue: () => Promise<void>;
  likeWindowCallId: string | null;
  setLikeWindowCallId: (id: string | null) => void;
};

const SessionContext = createContext<SessionState | null>(null);

export function SessionProvider({ children }: { children: ReactNode }) {
  const auth = useAuth();
  const location = useLocation();
  const onCall = location.pathname.startsWith("/call/");
  const [profile, setProfile] = useState<Profile | null>(null);
  const [profileLoading, setProfileLoading] = useState(true);
  const [needsProfile, setNeedsProfile] = useState(false);
  const [needsUsername, setNeedsUsername] = useState(false);
  const [queue, setQueue] = useState<QueueStatus>({ state: "idle" });
  const [likeWindowCallId, setLikeWindowCallId] = useState<string | null>(() =>
    sessionStorage.getItem("parity.like_call_id"),
  );

  const refreshProfile = useCallback(async (opts?: { silent?: boolean }) => {
    if (!auth.accessToken) {
      setProfile(null);
      setNeedsProfile(false);
      setNeedsUsername(false);
      setProfileLoading(false);
      return;
    }
    if (!opts?.silent) {
      setProfileLoading(true);
    }
    try {
      const p = await api.getProfile(auth.accessToken);
      setProfile(p);
      const prefsIncomplete =
        p.preferences != null &&
        (!p.preferences.primary_intent || p.preferences.needs_onboarding);
      setNeedsProfile(
        !p.coarse_area || !p.want_preset || !p.offer_preset || prefsIncomplete,
      );
      setNeedsUsername(!p.username_set);
    } catch (e) {
      const msg = e instanceof Error ? e.message : String(e);
      if (/404|not found/i.test(msg)) {
        setProfile(null);
        setNeedsProfile(true);
        setNeedsUsername(true);
      } else {
        throw e;
      }
    } finally {
      setProfileLoading(false);
    }
  }, [auth.accessToken]);

  const queueRefreshGen = useRef(0);
  const queueRefreshInflight = useRef<Promise<void> | null>(null);

  const refreshQueue = useCallback(async () => {
    if (!auth.accessToken) {
      setQueue({ state: "idle" });
      return;
    }
    const gen = ++queueRefreshGen.current;
    const q = await api.queueStatus(auth.accessToken);
    if (gen === queueRefreshGen.current) {
      setQueue((prev) => mergeQueuePatch(prev, q));
    }
  }, [auth.accessToken]);

  useEffect(() => {
    if (!auth.accessToken) {
      return;
    }
    refreshQueue().catch(() => {});
  }, [auth.accessToken, refreshQueue]);

  useEffect(() => {
    if (queue.state === "committed" || queue.state === "proposed") {
      setLikeWindowCallId(null);
    }
  }, [queue.state]);

  const inQueue =
    queue.state === "waiting" || queue.state === "proposed" || queue.state === "committed";
  const queuePolling = inQueue && !onCall;

  useQueueTabPresence(auth.accessToken, queuePolling);

  useEffect(() => {
    if (!auth.accessToken || !queuePolling) {
      queueRealtime.stop();
      return;
    }
    queueRealtime.start(
      () => auth.wsTicket(),
      () => api.queueHeartbeat(auth.accessToken!),
      (patch) => {
        setQueue((prev) => {
          const next = mergeQueuePatch(prev, patch);
          if (next.state === "proposed" && !next.accept_card) {
            void refreshQueue();
          }
          return next;
        });
      },
    );
    return () => queueRealtime.stop();
  }, [auth.accessToken, auth.wsTicket, queuePolling, refreshQueue]);

  useEffect(() => {
    if (!auth.accessToken || !queuePolling) {
      return;
    }
    const tick = () => {
      if (queueRefreshInflight.current) {
        return;
      }
      queueRefreshInflight.current = refreshQueue()
        .catch(() => {})
        .finally(() => {
          queueRefreshInflight.current = null;
        });
    };
    tick();
    const id = window.setInterval(tick, 2_000);
    return () => window.clearInterval(id);
  }, [auth.accessToken, queuePolling, refreshQueue]);

  // HTTP backup when queue WS heartbeats fail (Valkey presence TTL is 45s).
  useEffect(() => {
    if (!auth.accessToken || !queuePolling) {
      return;
    }
    const beat = () => {
      void api.queueHeartbeat(auth.accessToken!).catch((e) => {
        if (e instanceof ApiError && e.status === 404) {
          setQueue((prev) => {
            const until = prev.decline_cooldown_until ? Date.parse(prev.decline_cooldown_until) : 0;
            if (until > Date.now()) {
              return {
                state: "idle",
                decline_cooldown_until: prev.decline_cooldown_until,
                decline_cooldown_retry_after_ms: Math.max(0, until - Date.now()),
                decline_cooldown_policy_ms: prev.decline_cooldown_policy_ms,
              };
            }
            return { state: "idle" };
          });
        }
      });
    };
    beat();
    const id = window.setInterval(beat, 15_000);
    return () => window.clearInterval(id);
  }, [auth.accessToken, queuePolling]);

  useEffect(() => {
    refreshProfile().catch(() => {
      setProfileLoading(false);
    });
  }, [refreshProfile]);

  useEffect(() => {
    if (likeWindowCallId) {
      sessionStorage.setItem("parity.like_call_id", likeWindowCallId);
    } else {
      sessionStorage.removeItem("parity.like_call_id");
    }
  }, [likeWindowCallId]);

  const value = useMemo(
    () => ({
      profile,
      profileLoading,
      needsProfile,
      needsUsername,
      queue,
      refreshProfile,
      refreshQueue,
      likeWindowCallId,
      setLikeWindowCallId,
    }),
    [
      profile,
      profileLoading,
      needsProfile,
      needsUsername,
      queue,
      refreshProfile,
      refreshQueue,
      likeWindowCallId,
    ],
  );

  return <SessionContext.Provider value={value}>{children}</SessionContext.Provider>;
}

export function useSession(): SessionState {
  const ctx = useContext(SessionContext);
  if (!ctx) {
    throw new Error("useSession outside SessionProvider");
  }
  return ctx;
}
