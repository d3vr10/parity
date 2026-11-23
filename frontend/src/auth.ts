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

export async function addPasskeyOnDevice(accessToken: string): Promise<string | null> {
  return enrollPasskeyWithAccessToken(accessToken);
}

async function enrollPasskeyWithAccessToken(accessToken: string): Promise<string | null> {
  const begin = await postJSON<Omit<BeginRegister, "user_id"> & { session_id: string }>(
    "/v1/auth/passkeys/begin",
    undefined,
    accessToken,
  );
  const attResp = await startRegistration({
    optionsJSON: begin.options.publicKey,
  });
  const finish = await postJSON<TokenResponse & { ok?: boolean }>(
    "/v1/auth/passkeys/finish",
    {
      session_id: begin.session_id,
      response: attResp,
    },
    accessToken,
  );
  return finish.access_token ?? null;
}

export async function createDeviceLink(accessToken: string) {
  return postJSON<{ code: string; expires_at: string }>("/v1/auth/device-link/create", undefined, accessToken);
}

export async function redeemDeviceLink(code: string) {
  return postJSON<{ access_token: string; expires_at: string; scope: string }>("/v1/auth/device-link/redeem", {
    code: code.trim().toUpperCase(),
  });
}

/** Redeem a one-time link code, enroll a passkey, and return a full session access token. */
export async function completeDeviceLink(code: string): Promise<string> {
  const { access_token: enroll } = await redeemDeviceLink(code);
  const session = await enrollPasskeyWithAccessToken(enroll);
  if (!session) {
    throw new Error("Passkey added but sign-in failed. Try signing in with your passkey.");
  }
  return session;
}

export function googleAuthURL(opts?: { inviteCode?: string; inviteToken?: string; username?: string }): string {
  const q = new URLSearchParams();
  if (opts?.inviteCode) {
    q.set("invite_code", opts.inviteCode);
  }
  if (opts?.inviteToken) {
    q.set("invite_token", opts.inviteToken);
  }
  if (opts?.username) {
    q.set("username", opts.username);
  }
  const qs = q.toString();
  return `${authBase()}/v1/auth/google/start${qs ? `?${qs}` : ""}`;
}

export async function startEmailSignIn(body: {
  email: string;
  invite_code?: string;
  invite_token?: string;
  username?: string;
}): Promise<{ ok: boolean; dev_link?: string }> {
  return postJSON("/v1/auth/email/start", body);
}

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
