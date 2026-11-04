import type { Preset } from "../types/preset";

const apiBase = () => import.meta.env.VITE_API_BASE ?? "";

async function request<T>(
  path: string,
  accessToken: string,
  init?: RequestInit,
): Promise<T> {
  const headers: Record<string, string> = {
    Authorization: `Bearer ${accessToken}`,
    ...(init?.body ? { "Content-Type": "application/json" } : {}),
  };
  const res = await fetch(`${apiBase()}${path}`, { ...init, headers });
  if (!res.ok) {
    const text = await res.text();
    throw new Error(text || res.statusText);
  }
  if (res.status === 204) {
    return undefined as T;
  }
  return (await res.json()) as T;
}

export type Profile = {
  user_id: string;
  want_preset: Preset;
  offer_preset: Preset;
  coarse_area: string;
  relaxation_enabled: boolean;
};

export type AcceptCard = {
  proposal_id: string;
  seconds_left: number;
  you_accepted: boolean;
  partner_accepted: boolean;
  partner_want_preset: Preset;
  partner_offer_preset: Preset;
};

export type QueueStatus = {
  state: "idle" | "waiting" | "proposed" | "committed";
  wait_seconds?: number;
  widening_search?: boolean;
  partner_user_id?: string;
  proposal_id?: string;
  joined_at?: string;
  decline_cooldown_until?: string;
  accept_card?: AcceptCard;
};

export type StartCallResult = {
  call_id: string;
  room_id: string;
  peer_id: string;
};

export type CallStateResponse = {
  state: "pending" | "active" | "ended" | "closed" | "unspecified";
  your_decision?: "like" | "pass" | "";
  partner_decision?: "like" | "pass" | "";
  like_window_ends_at?: string;
};

export type ChatThread = {
  thread_id: string;
  call_id: string;
  partner_user_id: string;
  created_at?: string;
};

export type ChatMessage = {
  id: string;
  sender_user_id: string;
  body: string;
  created_at?: string;
};

export const api = {
  getProfile: (token: string) => request<Profile>("/v1/profile", token),
  putProfile: (token: string, body: Omit<Profile, "user_id">) =>
    request<Profile>("/v1/profile", token, { method: "PUT", body: JSON.stringify(body) }),
  joinQueue: (token: string, queueSessionId: string) =>
    request<{ entry_id: string }>("/v1/queue/join", token, {
      method: "POST",
      body: JSON.stringify({ queue_session_id: queueSessionId }),
    }),
  leaveQueue: (token: string) =>
    request<{ ok: boolean }>("/v1/queue/leave", token, { method: "POST", body: "{}" }),
  queueStatus: (token: string) => request<QueueStatus>("/v1/queue/status", token),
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
  startCall: (token: string, partnerUserId: string, proposalId: string) =>
    request<StartCallResult>("/v1/calls/start", token, {
      method: "POST",
      body: JSON.stringify({
        partner_user_id: partnerUserId,
        proposal_id: proposalId,
        idempotency_key: `proposal:${proposalId}`,
      }),
    }),
  getCallState: (token: string, callId: string) =>
    request<CallStateResponse>(`/v1/calls/${callId}/state`, token),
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
    request<{ mutual_like: boolean; state?: string }>(`/v1/calls/${callId}/decision`, token, {
      method: "POST",
      body: JSON.stringify({ decision, idempotency_key: key }),
    }),
  mintResumeToken: (token: string, callId: string) =>
    request<{ token: string }>(`/v1/calls/${callId}/resume-token`, token, {
      method: "POST",
      body: "{}",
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
};
