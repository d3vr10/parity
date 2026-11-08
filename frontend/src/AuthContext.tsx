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
  fetchWsTicket,
  loginWithPasskey,
  logoutSession,
  registerWithInvite,
  registerWithInviteToken,
  restoreSession,
} from "./auth";
import { api } from "./api/client";

type AuthState = {
  accessToken: string | null;
  loading: boolean;
  identityUnavailable: boolean;
  register: (inviteCode: string, username: string) => Promise<void>;
  registerWithLink: (inviteToken: string, username: string) => Promise<void>;
  login: () => Promise<void>;
  logout: () => Promise<void>;
  wsTicket: () => Promise<string>;
};

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [accessToken, setAccessToken] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const [identityUnavailable, setIdentityUnavailable] = useState(false);

  useEffect(() => {
    restoreSession()
      .then(({ accessToken: token, identityUnavailable: unavailable }) => {
        setAccessToken(token);
        setIdentityUnavailable(unavailable);
      })
      .finally(() => setLoading(false));
  }, []);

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
    setAccessToken(null);
  }, [accessToken]);

  const wsTicket = useCallback(async () => {
    if (!accessToken) {
      throw new Error("not signed in");
    }
    return fetchWsTicket(accessToken);
  }, [accessToken]);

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
    }),
    [accessToken, loading, identityUnavailable, register, registerWithLink, login, logout, wsTicket],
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
