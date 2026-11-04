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

type SessionState = {
  profile: Profile | null;
  profileLoading: boolean;
  needsProfile: boolean;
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
  const [queue, setQueue] = useState<QueueStatus>({ state: "idle" });
  const [likeWindowCallId, setLikeWindowCallId] = useState<string | null>(() =>
    sessionStorage.getItem("parity.like_call_id"),
  );

  const refreshProfile = useCallback(async () => {
    if (!auth.accessToken) {
      setProfile(null);
      setNeedsProfile(false);
      setProfileLoading(false);
      return;
    }
    setProfileLoading(true);
    try {
      const p = await api.getProfile(auth.accessToken);
      setProfile(p);
      setNeedsProfile(!p.coarse_area || !p.want_preset || !p.offer_preset);
    } catch (e) {
      const msg = e instanceof Error ? e.message : String(e);
      if (/404|not found/i.test(msg)) {
        setProfile(null);
        setNeedsProfile(true);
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
