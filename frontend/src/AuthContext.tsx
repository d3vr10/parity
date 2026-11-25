import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import {
  accessTokenExpiresAtMs,
  fetchWsTicket,
  loginWithPasskey,
  logoutSession,
  refreshAccessToken,
  registerWithInvite,
  registerWithInviteToken,
  restoreSession,
} from "./auth";
import { setAuthBridge } from "./api/auth-bridge";
import { api } from "./api/client";
import { clearCrewThreadsCache } from "./lib/crew-threads-cache";
import { clearSettingsDataCache } from "./lib/settings-data-cache";

type AuthState = {
  accessToken: string | null;
  loading: boolean;
  identityUnavailable: boolean;
  register: (inviteCode: string, username: string) => Promise<void>;
  registerWithLink: (inviteToken: string, username: string) => Promise<void>;
  login: () => Promise<void>;
  logout: () => Promise<void>;
  wsTicket: () => Promise<string>;
  adoptSession: (accessToken: string) => void;
};

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [accessToken, setAccessToken] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [identityUnavailable, setIdentityUnavailable] = useState(false);

  useEffect(() => {
    setAuthBridge({
      refresh: refreshAccessToken,
      onRefreshed: (token) => setAccessToken(token),
      onRefreshFailed: () => setAccessToken(null),
    });
    restoreSession()
      .then(({ accessToken: token, identityUnavailable: unavailable }) => {
        setAccessToken(token);
        setIdentityUnavailable(unavailable);
      })
      .finally(() => setLoading(false));
  }, []);

  useEffect(() => {
    if (!accessToken) {
      return;
    }
    const exp = accessTokenExpiresAtMs(accessToken);
    if (!exp) {
      return;
    }
    const refreshAt = exp - 60_000;
    const delay = Math.max(5_000, refreshAt - Date.now());
    const id = window.setTimeout(() => {
      refreshAccessToken()
        .then((token) => setAccessToken(token))
        .catch(() => setAccessToken(null));
    }, delay);
    return () => window.clearTimeout(id);
  }, [accessToken]);

  const registerWithLink = useCallback(async (inviteToken: string, username: string) => {
    const token = await registerWithInviteToken(inviteToken, username);
    setAccessToken(token);
    setIdentityUnavailable(false);
  }, []);

  const register = useCallback(async (inviteCode: string, username: string) => {
    const token = await registerWithInvite(inviteCode, username);
    setAccessToken(token);
    setIdentityUnavailable(false);
  }, []);

  const login = useCallback(async () => {
    const token = await loginWithPasskey();
    setAccessToken(token);
    setIdentityUnavailable(false);
  }, []);

  const logout = useCallback(async () => {
    if (accessToken) {
      try {
        await api.leaveQueue(accessToken);
      } catch {
        /* ignore */
      }
    }
    await logoutSession();
    clearSettingsDataCache();
    clearCrewThreadsCache();
    setAccessToken(null);
  }, [accessToken]);

  const wsTicket = useCallback(async () => {
    if (!accessToken) {
      throw new Error("not signed in");
    }
    return fetchWsTicket(accessToken);
  }, [accessToken]);

  const adoptSession = useCallback((token: string) => {
    setAccessToken(token);
    setIdentityUnavailable(false);
  }, []);

  const value = useMemo(
    () => ({
      accessToken,
      loading,
      identityUnavailable,
      register,
      registerWithLink,
      login,
      logout,
      wsTicket,
      adoptSession,
    }),
    [accessToken, loading, identityUnavailable, register, registerWithLink, login, logout, wsTicket, adoptSession],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth(): AuthState {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth outside AuthProvider");
  }
  return ctx;
}
