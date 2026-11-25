export type CallRoutePayload = {
  roomId: string;
  peerId: string;
  partnerUserId: string;
  proposalId?: string;
  partnerLabel?: string;
};

const storageKey = (callId: string) => `parity.call.route.${callId}`;

export function cacheCallRoute(callId: string, payload: CallRoutePayload) {
  try {
    sessionStorage.setItem(storageKey(callId), JSON.stringify(payload));
  } catch {
    /* ignore quota */
  }
}

export function readCallRoute(callId: string): CallRoutePayload | null {
  try {
    const raw = sessionStorage.getItem(storageKey(callId));
    if (!raw) {
      return null;
    }
    const parsed = JSON.parse(raw) as CallRoutePayload;
    if (!parsed.roomId || !parsed.peerId || !parsed.partnerUserId) {
      return null;
    }
    return parsed;
  } catch {
    return null;
  }
}