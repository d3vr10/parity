import type { QueueStatus } from "../api/client";

export type QueueStatusEvent = {
  type: "queue.status";
  status: Partial<QueueStatus> & { state?: QueueStatus["state"] | "left" };
};

type Listener = (patch: Partial<QueueStatus> & { state?: string }) => void;

const RECONNECT_MS = 1500;
const HEARTBEAT_MS = 15_000;

function normalizeState(state: string | undefined): QueueStatus["state"] {
  if (state === "waiting" || state === "proposed" || state === "committed") {
    return state;
  }
  return "idle";
}

function cooldownUntilMs(iso: string | undefined): number {
  if (!iso) {
    return 0;
  }
  const t = Date.parse(iso);
  return Number.isNaN(t) ? 0 : t;
}

export function mergeQueuePatch(
  prev: QueueStatus,
  patch: Partial<QueueStatus> & { state?: string },
): QueueStatus {
  const state = normalizeState(patch.state ?? prev.state);
  const next: QueueStatus = { ...prev, ...patch, state };
  if (state !== "proposed") {
    delete next.accept_card;
  }
  const prevUntil = cooldownUntilMs(prev.decline_cooldown_until);
  const patchHasUntil = Object.prototype.hasOwnProperty.call(patch, "decline_cooldown_until");
  if (!patchHasUntil && prevUntil > Date.now()) {
    next.decline_cooldown_until = prev.decline_cooldown_until;
    if ((patch.decline_cooldown_retry_after_ms ?? 0) <= 0) {
      next.decline_cooldown_retry_after_ms = Math.max(0, prevUntil - Date.now());
    }
  }
  return next;
}

class QueueRealtimeClient {
  private ws: WebSocket | null = null;
  private ticketFn: (() => Promise<string>) | null = null;
  private heartbeatFn: (() => Promise<void>) | null = null;
  private listener: Listener | null = null;
  private stopped = true;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  private heartbeatTimer: ReturnType<typeof setInterval> | null = null;

  start(ticketFn: () => Promise<string>, heartbeatFn: () => Promise<void>, onPatch: Listener) {
    this.ticketFn = ticketFn;
    this.heartbeatFn = heartbeatFn;
    this.listener = onPatch;
    this.stopped = false;
    void this.connect();
  }

  stop() {
    this.stopped = true;
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    if (this.heartbeatTimer) {
      clearInterval(this.heartbeatTimer);
      this.heartbeatTimer = null;
    }
    this.ws?.close();
    this.ws = null;
  }

  private scheduleReconnect() {
    if (this.stopped || this.reconnectTimer) {
      return;
    }
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      void this.connect();
    }, RECONNECT_MS);
  }

  private startHeartbeat() {
    if (this.heartbeatTimer || !this.heartbeatFn) {
      return;
    }
    const tick = () => {
      void this.heartbeatFn?.().catch(() => {});
    };
    tick();
    this.heartbeatTimer = setInterval(tick, HEARTBEAT_MS);
  }

  private async connect() {
    if (this.stopped || !this.ticketFn) {
      return;
    }
    try {
      const ticket = await this.ticketFn();
      const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
      const host = import.meta.env.VITE_WS_HOST ?? window.location.host;
      const base = import.meta.env.VITE_API_BASE ?? "";
      const apiUrl = base ? new URL(base, window.location.origin) : null;
      const wsHost = apiUrl?.host ?? host;
      const url = `${proto}//${wsHost}/ws/queue?ticket=${encodeURIComponent(ticket)}`;
      const ws = new WebSocket(url);
      this.ws = ws;
      ws.onopen = () => {
        this.startHeartbeat();
      };
      ws.onclose = () => {
        if (this.heartbeatTimer) {
          clearInterval(this.heartbeatTimer);
          this.heartbeatTimer = null;
        }
        this.scheduleReconnect();
      };
      ws.onmessage = (ev) => {
        try {
          const data = JSON.parse(String(ev.data)) as QueueStatusEvent | { type: string };
          if (data.type !== "queue.status" || !("status" in data) || !this.listener) {
            return;
          }
          const patch = data.status;
          this.listener(patch);
        } catch {
          /* ignore */
        }
      };
    } catch {
      this.scheduleReconnect();
    }
  }
}

export const queueRealtime = new QueueRealtimeClient();
