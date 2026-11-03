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
  refreshAccessToken,
  registerWithInvite,
} from "./auth";

type AuthState = {
  accessToken: string | null;
  loading: boolean;
  register: (inviteCode: string) => Promise<void>;
  login: () => Promise<void>;
  logout: () => Promise<void>;
  wsTicket: () => Promise<string>;
};

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [accessToken, setAccessToken] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    refreshAccessToken()
      .then((token) => setAccessToken(token))
      .catch(() => setAccessToken(null))
      .finally(() => setLoading(false));
  }, []);

  const register = useCallback(async (inviteCode: string) => {
    const token = await registerWithInvite(inviteCode);
    setAccessToken(token);
  }, []);

  const login = useCallback(async () => {
    const token = await loginWithPasskey();
    setAccessToken(token);
  }, []);

  const logout = useCallback(async () => {
    await logoutSession();
    setAccessToken(null);
  }, []);

  const wsTicket = useCallback(async () => {
    if (!accessToken) {
      throw new Error("not signed in");
    }
    return fetchWsTicket(accessToken);
  }, [accessToken]);

  const value = useMemo(
    () => ({ accessToken, loading, register, login, logout, wsTicket }),
    [accessToken, loading, register, login, logout, wsTicket],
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
