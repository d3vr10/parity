import type { Preset } from "../types/preset";
import { tryRefreshAccessToken } from "./auth-bridge";

const apiBase = () => import.meta.env.VITE_API_BASE ?? "";

export class ApiError extends Error {
  status: number;
  body: unknown;

  constructor(message: string, status: number, body?: unknown) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.body = body;
  }
}

async function request<T>(
  path: string,
  accessToken: string,
  init?: RequestInit,
  retried = false,
): Promise<T> {
  const headers: Record<string, string> = {
    Authorization: `Bearer ${accessToken}`,
    ...(init?.body ? { "Content-Type": "application/json" } : {}),
  };
  const res = await fetch(`${apiBase()}${path}`, { ...init, headers });
  if (res.status === 401 && !retried) {
    const next = await tryRefreshAccessToken();
    if (next) {
      return request<T>(path, next, init, true);
    }
  }
  if (!res.ok) {
    const text = await res.text();
    let body: unknown = text;
    try {
      body = JSON.parse(text) as unknown;
    } catch {
      /* plain text */
    }
    throw new ApiError(text || res.statusText, res.status, body);
  }
  if (res.status === 204) {
    return undefined as T;
  }
  return (await res.json()) as T;
}

export type UserInterest = {
  topic_id: string;
  tier: "love" | "into";
};

/** Matchmaking prefs from profiles (catalog ids). See GET /v1/preferences/catalog. */
export type UserMatchPreferences = {
  catalog_version: number;
  primary_intent: string;
  secondary_intents: string[];
  topics?: string[];
  interests?: UserInterest[];
  languages?: string[];
  match_with: string;
  gender: string;
  needs_onboarding: boolean;
};

export type PreferencesCatalog = {
  version: number;
  intents: { id: string; label: string; dating_type: boolean }[];
  topics: { id: string; label: string; group_name: string }[];
  genders: { id: string; label: string }[];
  match_with: { id: string; label: string }[];
  languages?: { id: string; label: string }[];
};

export type Profile = {
  user_id: string;
  want_preset: Preset;
  offer_preset: Preset;
  coarse_area: string;
  relaxation_enabled: boolean;
  username?: string;
  display_name?: string;
  bio?: string;
  username_set?: boolean;
  username_change_available_at?: string;
  preferences?: UserMatchPreferences;
};

export type SearchStage = "exact" | "related" | "anyone" | "";

export type AcceptCard = {
  proposal_id: string;
  seconds_left: number;
  you_accepted: boolean;
  partner_accepted: boolean;
  call_level?: Preset;
};

export type QueueStatus = {
  state: "idle" | "waiting" | "proposed" | "committed";
  wait_seconds?: number;
  widening_search?: boolean;
  search_stage?: SearchStage;
  seconds_until_next_stage?: number;
  strict_search?: boolean;
  no_match_suggest_widen?: boolean;
  /** Per-search widen active for this queue entry only. */
  widen_this_search?: boolean;
  prefer_soft_match?: boolean;
  partner_user_id?: string;
  proposal_id?: string;
  joined_at?: string;
  decline_cooldown_until?: string;
  decline_cooldown_retry_after_ms?: number;
  decline_cooldown_policy_ms?: number;
  accept_card?: AcceptCard;
};

export type StartCallResult = {
  call_id: string;
  room_id: string;
  peer_id: string;
  partner_label?: string;
};

export type CrewResolution = "pending" | "mutual" | "no_mutual" | "";

export type CallStateResponse = {
  state: "pending" | "active" | "ended" | "closed" | "unspecified";
  your_decision?: "like" | "pass" | "";
  early_like?: boolean;
  decision_final?: boolean;
  resolution?: CrewResolution;
  like_window_ends_at?: string;
};

/** Server media snapshot (levels 1=text, 2=voice, 3=full). */
export type CallMediaState = {
  version: number;
  my_send: number;
  my_recv: number;
  partner_send: number;
  partner_recv: number;
  effective_out: number;
  effective_in: number;
  can_propose?: Record<string, { allowed: boolean; reason_code?: string }>;
};

export type ChatThread = {
  thread_id: string;
  call_id: string;
  partner_user_id: string;
  partner_label?: string;
  has_avatar?: boolean;
  avatar_version?: number;
  created_at?: string;
  pinned?: boolean;
  muted?: boolean;
  archived?: boolean;
};

export type PrivacyHide = {
  user_id: string;
  hide_avatar: boolean;
  hide_last_seen: boolean;
  hide_online: boolean;
};

export type PrivacySettings = {
  show_avatar: boolean;
  show_last_seen: boolean;
  show_online: boolean;
  hides: PrivacyHide[];
};

export type ChatMessage = {
  id: string;
  sender_user_id: string;
  body: string;
  created_at?: string;
  delivered_at?: string;
  read_at?: string;
};

async function publicGet<T>(path: string): Promise<T> {
  const res = await fetch(`${apiBase()}${path}`);
  if (!res.ok) {
    throw new ApiError(res.statusText, res.status);
  }
  return (await res.json()) as T;
}

export const api = {
  getProfile: (token: string) => request<Profile>("/v1/profile", token),
  putProfile: (token: string, body: Omit<Profile, "user_id" | "username" | "display_name" | "bio" | "username_set" | "username_change_available_at">) =>
    request<Profile>("/v1/profile", token, { method: "PUT", body: JSON.stringify(body) }),
  putSocialProfile: (
    token: string,
    body: { username?: string; display_name?: string; bio?: string },
  ) =>
    request<{ username?: string; display_name?: string; bio?: string; username_set?: boolean }>(
      "/v1/profile/social",
      token,
      { method: "PUT", body: JSON.stringify(body) },
    ),
  checkUsername: (token: string, username: string) =>
    request<{ available: boolean; error?: string }>(
      `/v1/username/check?username=${encodeURIComponent(username)}`,
      token,
    ),
  listContacts: (token: string) =>
    request<{
      contacts: {
        contact_id: string;
        partner_user_id: string;
        thread_id: string;
        partner_label?: string;
        has_avatar?: boolean;
        avatar_version?: number;
      }[];
    }>("/v1/contacts", token),
  putAvatar: async (token: string, file: Blob) => {
    const res = await fetch(`${apiBase()}/v1/profile/avatar`, {
      method: "PUT",
      headers: { Authorization: `Bearer ${token}` },
      body: file,
    });
    if (!res.ok) {
      throw new ApiError(await res.text(), res.status);
    }
    return (await res.json()) as { avatar_version: number };
  },
  deleteAvatar: (token: string) => request<{ ok: boolean }>("/v1/profile/avatar", token, { method: "DELETE" }),
  getPrivacy: (token: string) => request<PrivacySettings>("/v1/privacy", token),
  putPrivacy: (token: string, body: Partial<PrivacySettings> & { hides?: PrivacyHide[] }) =>
    request<PrivacySettings>("/v1/privacy", token, { method: "PUT", body: JSON.stringify(body) }),
  fetchAvatarBlob: async (token: string, userId: string, version?: number) => {
    const q = version != null ? `?v=${version}` : "";
    const res = await fetch(`${apiBase()}/v1/users/${userId}/avatar${q}`, {
      headers: { Authorization: `Bearer ${token}` },
    });
    if (!res.ok) {
      return null;
    }
    return res.blob();
  },
  patchChatState: (
    token: string,
    threadId: string,
    body: { pinned?: boolean; muted?: boolean; archived?: boolean; hidden?: boolean; clear_history?: boolean },
  ) =>
    request<{ pinned: boolean; muted: boolean; archived: boolean; hidden: boolean }>(
      `/v1/chat/threads/${threadId}/state`,
      token,
      { method: "PATCH", body: JSON.stringify(body) },
    ),
  openChat: (token: string, threadId: string) =>
    request<{ ok: boolean }>(`/v1/chat/threads/${threadId}/open`, token, { method: "POST", body: "{}" }),
  removeContact: (token: string, partnerUserId: string) =>
    request<{ ok: boolean }>(`/v1/contacts/${partnerUserId}`, token, { method: "DELETE" }),
  joinQueue: (token: string, queueSessionId: string, preferSoftMatch?: boolean) =>
    request<{ entry_id: string }>("/v1/queue/join", token, {
      method: "POST",
      body: JSON.stringify({
        queue_session_id: queueSessionId,
        ...(preferSoftMatch ? { prefer_soft_match: true } : {}),
      }),
    }),
  leaveQueue: (token: string) =>
    request<{ ok: boolean }>("/v1/queue/leave", token, { method: "POST", body: "{}" }),
  widenQueueSearch: (token: string) =>
    request<{ widen_this_search: boolean; search_stage?: SearchStage }>("/v1/queue/widen", token, {
      method: "POST",
      body: "{}",
    }),
  queueStatus: (token: string) => request<QueueStatus>("/v1/queue/status", token),
  queueHeartbeat: (token: string) =>
    request<void>("/v1/queue/heartbeat", token, { method: "POST", body: "{}" }),
  acceptProposal: (token: string, proposalId: string, idempotencyKey: string) =>
    request<{ queue_state: string }>("/v1/queue/accept", token, {
      method: "POST",
      body: JSON.stringify({ proposal_id: proposalId, idempotency_key: idempotencyKey }),
    }),
  declineProposal: (token: string, proposalId: string, idempotencyKey: string) =>
    request<{ decline_cooldown_until?: string }>("/v1/queue/decline", token, {
      method: "POST",
      body: JSON.stringify({ proposal_id: proposalId, idempotency_key: idempotencyKey }),
    }),
  startCall: (token: string, partnerUserId: string, proposalId: string, callLevel?: Preset) =>
    request<StartCallResult>("/v1/calls/start", token, {
      method: "POST",
      body: JSON.stringify({
        partner_user_id: partnerUserId,
        proposal_id: proposalId,
        idempotency_key: `proposal:${proposalId}`,
        ...(callLevel ? { call_level: callLevel } : {}),
      }),
    }),
  getCallState: (token: string, callId: string) =>
    request<CallStateResponse>(`/v1/calls/${callId}/state`, token),
  setEarlyLike: (token: string, callId: string, liked: boolean) =>
    request<{ early_like: boolean }>(`/v1/calls/${callId}/early-like`, token, {
      method: "POST",
      body: JSON.stringify({ liked }),
    }),
  getCallMediaState: (token: string, callId: string) =>
    request<CallMediaState>(`/v1/calls/${callId}/media-state`, token),
  reportConnected: (token: string, callId: string) =>
    request<{ state: string }>(`/v1/calls/${callId}/connected`, token, {
      method: "POST",
      body: "{}",
    }),
  endCall: (token: string, callId: string) =>
    request<{ like_window_ends_at?: string }>(`/v1/calls/${callId}/end`, token, {
      method: "POST",
      body: "{}",
    }),
  submitDecision: (token: string, callId: string, decision: "like" | "pass", key: string) =>
    request<{ recorded: boolean; state?: string }>(`/v1/calls/${callId}/decision`, token, {
      method: "POST",
      body: JSON.stringify({ decision, idempotency_key: key }),
    }),
  mintResumeToken: (token: string, callId: string) =>
    request<{ token: string }>(`/v1/calls/${callId}/resume-token`, token, {
      method: "POST",
      body: "{}",
    }),
  mintTelemetryToken: (token: string) =>
    request<{ token: string; expires_at: string }>("/v1/telemetry/token", token, {
      method: "POST",
      body: "{}",
    }),
  reportCallQuality: (
    token: string,
    callId: string,
    body: {
      interruption_count: number;
      packet_loss_bucket: string;
      ice_path: string;
      setup_time_bucket: string;
    },
  ) =>
    request<void>(`/v1/calls/${callId}/quality`, token, {
      method: "POST",
      body: JSON.stringify(body),
    }),
  listChatThreads: (token: string) =>
    request<{ threads: ChatThread[] }>("/v1/chat/threads", token),
  listChatMessages: (token: string, threadId: string) =>
    request<{ messages: ChatMessage[] }>(`/v1/chat/threads/${threadId}/messages`, token),
  sendChatMessage: (token: string, threadId: string, body: string, idempotencyKey: string) =>
    request<{ message_id: string }>(`/v1/chat/threads/${threadId}/messages`, token, {
      method: "POST",
      body: JSON.stringify({ body, idempotency_key: idempotencyKey }),
    }),
  ackChatReceipts: (token: string, threadId: string, body: { delivered?: boolean; read?: boolean }) =>
    request<{ delivered_ids: string[]; read_ids: string[] }>(`/v1/chat/threads/${threadId}/receipts`, token, {
      method: "POST",
      body: JSON.stringify(body),
    }),
  blockUser: (token: string, blockedUserId: string) =>
    request<{ ok: boolean }>("/v1/safety/block", token, {
      method: "POST",
      body: JSON.stringify({ blocked_user_id: blockedUserId }),
    }),
  reportUser: (token: string, reportedUserId: string, category: string) =>
    request<{ safety_state: string }>("/v1/safety/report", token, {
      method: "POST",
      body: JSON.stringify({ reported_user_id: reportedUserId, category }),
    }),
  previewInvite: (inviteToken: string) =>
    publicGet<{ message: string; inviter_display_name?: string }>(
      `/v1/invites/${encodeURIComponent(inviteToken)}`,
    ),
  createInviteLink: (token: string, displayNameOverride?: string) =>
    request<{ token: string; share_url: string; share_path: string; expires_at?: string }>(
      "/v1/invites",
      token,
      {
        method: "POST",
        body: JSON.stringify(
          displayNameOverride ? { display_name_override: displayNameOverride } : {},
        ),
      },
    ),
  getPreferencesCatalog: (token: string) =>
    request<{ catalog: PreferencesCatalog }>("/v1/preferences/catalog", token),
  getMePreferences: (token: string) =>
    request<{ preferences: UserMatchPreferences }>("/v1/me/preferences", token),
  updateMePreferences: (token: string, body: Partial<UserMatchPreferences>) =>
    request<{ preferences: UserMatchPreferences }>("/v1/me/preferences", token, {
      method: "PUT",
      body: JSON.stringify(body),
    }),
  redeemInvite: (accessToken: string, inviteToken: string) =>
    request<{
      ok: boolean;
      partner_username: string;
      thread_id: string;
      contact_id: string;
    }>(`/v1/invites/${encodeURIComponent(inviteToken)}/redeem`, accessToken, {
      method: "POST",
      body: "{}",
    }),
};
