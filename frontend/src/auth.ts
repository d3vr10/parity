import {
  startAuthentication,
  startRegistration,
  type PublicKeyCredentialCreationOptionsJSON,
  type PublicKeyCredentialRequestOptionsJSON,
} from "@simplewebauthn/browser";
import { tryRefreshAccessToken } from "./api/auth-bridge";

const authBase = () => import.meta.env.VITE_IDENTITY_HTTP ?? "";

async function postJSON<T>(
  path: string,
  body?: unknown,
  accessToken?: string,
  retried = false,
): Promise<T> {
  const headers: Record<string, string> = { "Content-Type": "application/json" };
  if (accessToken) {
    headers.Authorization = `Bearer ${accessToken}`;
  }
  const res = await fetch(`${authBase()}${path}`, {
    method: "POST",
    headers,
    credentials: "include",
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (res.status === 401 && accessToken && !retried && path !== "/v1/auth/refresh") {
    const next = await tryRefreshAccessToken();
    if (next) {
      return postJSON(path, body, next, true);
    }
  }
  if (!res.ok) {
    const text = await res.text();
    throw new Error(text || res.statusText);
  }
  if (res.status === 204) {
    return undefined as T;
  }
  return (await res.json()) as T;
}

type BeginRegister = {
  user_id: string;
  session_id: string;
  options: { publicKey: PublicKeyCredentialCreationOptionsJSON };
};

type TokenResponse = { access_token: string };

export async function registerWithInvite(inviteCode: string, username: string): Promise<string> {
  const begin = await postJSON<BeginRegister & { username?: string }>("/v1/auth/register/begin", {
    invite_code: inviteCode,
    username: username.trim(),
  });
  return finishRegistration(begin, username);
}

export async function registerWithInviteToken(inviteToken: string, username: string): Promise<string> {
  const begin = await postJSON<BeginRegister & { username?: string }>("/v1/auth/register/begin", {
    invite_token: inviteToken,
    username: username.trim(),
  });
  return finishRegistration(begin, username);
}

async function finishRegistration(begin: BeginRegister, username: string): Promise<string> {
  const attResp = await startRegistration({
    optionsJSON: begin.options.publicKey,
  });
  const finish = await postJSON<TokenResponse>("/v1/auth/register/finish", {
    user_id: begin.user_id,
    session_id: begin.session_id,
    username: username.trim(),
    response: attResp,
  });
  return finish.access_token;
}

export async function checkUsernameAvailability(name: string): Promise<{ available: boolean; reason?: string }> {
  const res = await fetch(
    `${authBase()}/v1/auth/username/check?username=${encodeURIComponent(name.trim())}`,
  );
  if (!res.ok) {
    return { available: false, reason: "unavailable" };
  }
  return (await res.json()) as { available: boolean; reason?: string };
}

type BeginLogin = {
  session_id: string;
  options: { publicKey: PublicKeyCredentialRequestOptionsJSON };
};

export async function loginWithPasskey(): Promise<string> {
  const begin = await postJSON<BeginLogin>("/v1/auth/login/begin");
  const authResp = await startAuthentication({
    optionsJSON: begin.options.publicKey,
  });
  const finish = await postJSON<TokenResponse>("/v1/auth/login/finish", {
    session_id: begin.session_id,
    response: authResp,
  });
  return finish.access_token;
}

let refreshInFlight: Promise<string> | null = null;

/** Serialize refresh so Strict Mode / concurrent callers cannot rotate-reuse-revoke the family. */
export async function refreshAccessToken(): Promise<string> {
  if (refreshInFlight) {
    return refreshInFlight;
  }
  refreshInFlight = postJSON<TokenResponse>("/v1/auth/refresh")
    .then((res) => res.access_token)
    .finally(() => {
      refreshInFlight = null;
    });
  return refreshInFlight;
}

export function accessTokenExpiresAtMs(token: string): number | null {
  try {
    const part = token.split(".")[1];
    if (!part) {
      return null;
    }
    const json = JSON.parse(atob(part.replace(/-/g, "+").replace(/_/g, "/"))) as { exp?: number };
    return typeof json.exp === "number" ? json.exp * 1000 : null;
  } catch {
    return null;
  }
}

export async function restoreSession(): Promise<{
  accessToken: string | null;
  identityUnavailable: boolean;
}> {
  try {
    const accessToken = await refreshAccessToken();
    return { accessToken, identityUnavailable: false };
  } catch (e) {
    const msg = e instanceof Error ? e.message : String(e);
    const identityUnavailable =
      e instanceof TypeError ||
      /ECONNREFUSED|Failed to fetch|502|503|Bad Gateway|Service Unavailable|connect/i.test(
        msg,
      );
    return { accessToken: null, identityUnavailable };
  }
}

export async function logoutSession(): Promise<void> {
  await postJSON<void>("/v1/auth/logout");
}

export async function fetchWsTicket(accessToken: string): Promise<string> {
  const res = await postJSON<{ ticket: string }>("/v1/auth/ws-ticket", undefined, accessToken);
  return res.ticket;
}

export function gatewayWSURL(ticket: string, resume?: string): string {
  const base = import.meta.env.VITE_GATEWAY_WS ?? "ws://127.0.0.1:8081/ws";
  const url = new URL(base);
  url.searchParams.set("ticket", ticket);
  if (resume) {
    url.searchParams.set("resume", resume);
  }
  return url.toString();
}

/** @deprecated use gatewayWSURL */
export function gatewayURLWithTicket(ticket: string): string {
  return gatewayWSURL(ticket);
}
