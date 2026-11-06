import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { api, type Profile, type QueueStatus } from "./api/client";
import { useAuth } from "./AuthContext";
import { useQueueTabPresence } from "./lib/queue-presence";

type SessionState = {
  profile: Profile | null;
  profileLoading: boolean;
  needsProfile: boolean;
  needsUsername: boolean;
  queue: QueueStatus;
  refreshProfile: () => Promise<void>;
  refreshQueue: () => Promise<void>;
  likeWindowCallId: string | null;
  setLikeWindowCallId: (id: string | null) => void;
};

const SessionContext = createContext<SessionState | null>(null);

export function SessionProvider({ children }: { children: ReactNode }) {
  const auth = useAuth();
  const [profile, setProfile] = useState<Profile | null>(null);
  const [profileLoading, setProfileLoading] = useState(true);
  const [needsProfile, setNeedsProfile] = useState(false);
  const [needsUsername, setNeedsUsername] = useState(false);
  const [queue, setQueue] = useState<QueueStatus>({ state: "idle" });
  const [likeWindowCallId, setLikeWindowCallId] = useState<string | null>(() =>
    sessionStorage.getItem("parity.like_call_id"),
  );

  const refreshProfile = useCallback(async () => {
    if (!auth.accessToken) {
      setProfile(null);
      setNeedsProfile(false);
      setNeedsUsername(false);
      setProfileLoading(false);
      return;
    }
    setProfileLoading(true);
    try {
      const p = await api.getProfile(auth.accessToken);
      setProfile(p);
      setNeedsProfile(!p.coarse_area || !p.want_preset || !p.offer_preset);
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

  const refreshQueue = useCallback(async () => {
    if (!auth.accessToken) {
      setQueue({ state: "idle" });
      return;
    }
    const q = await api.queueStatus(auth.accessToken);
    setQueue(q);
  }, [auth.accessToken]);

  useEffect(() => {
    if (!auth.accessToken) {
      return;
    }
    refreshQueue().catch(() => {});
  }, [auth.accessToken, refreshQueue]);

  const queuePolling =
    queue.state === "waiting" ||
    queue.state === "proposed" ||
    queue.state === "committed" ||
    (queue.decline_cooldown_retry_after_ms ?? 0) > 0;

  useQueueTabPresence(auth.accessToken, queuePolling);

  useEffect(() => {
    if (!auth.accessToken || !queuePolling) {
      return;
    }
    const tick = () => refreshQueue().catch(() => {});
    tick();
    let ms = document.visibilityState === "visible" ? 1000 : 5000;
    let id = window.setInterval(tick, ms);
    const onVisibility = () => {
      tick();
      window.clearInterval(id);
      ms = document.visibilityState === "visible" ? 1000 : 5000;
      id = window.setInterval(tick, ms);
    };
    document.addEventListener("visibilitychange", onVisibility);
    window.addEventListener("focus", tick);
    return () => {
      window.clearInterval(id);
      document.removeEventListener("visibilitychange", onVisibility);
      window.removeEventListener("focus", tick);
    };
  }, [auth.accessToken, queuePolling, refreshQueue]);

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
