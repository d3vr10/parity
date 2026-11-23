/** Lets the API client refresh the session without importing AuthContext (cycle-free). */

let refreshFn: (() => Promise<string>) | null = null;
let onRefreshed: ((token: string) => void) | null = null;
let onRefreshFailed: (() => void) | null = null;

export function setAuthBridge(handlers: {
  refresh: () => Promise<string>;
  onRefreshed: (token: string) => void;
  onRefreshFailed: () => void;
}) {
  refreshFn = handlers.refresh;
  onRefreshed = handlers.onRefreshed;
  onRefreshFailed = handlers.onRefreshFailed;
}

export async function tryRefreshAccessToken(): Promise<string | null> {
  if (!refreshFn) {
    return null;
  }
  try {
    const token = await refreshFn();
    onRefreshed?.(token);
    return token;
  } catch {
    onRefreshFailed?.();
    return null;
  }
}