export type ConnectionHealth = "good" | "weak" | "reconnecting" | "offline";

export const HEALTH_ENTER_MS = 3000;
export const HEALTH_LEAVE_MS = 2000;

export type VideoSendTier = "high" | "mid" | "low";

export const VIDEO_SEND: Record<VideoSendTier, { maxBitrate: number; maxFramerate: number; scaleResolutionDownBy: number }> =
  {
    high: { maxBitrate: 1_200_000, maxFramerate: 24, scaleResolutionDownBy: 1 },
    mid: { maxBitrate: 480_000, maxFramerate: 18, scaleResolutionDownBy: 2 },
    low: { maxBitrate: 160_000, maxFramerate: 12, scaleResolutionDownBy: 4 },
  };

export function tierForHealth(h: ConnectionHealth): VideoSendTier {
  if (h === "good") {
    return "high";
  }
  if (h === "weak") {
    return "mid";
  }
  return "low";
}

export function pickSendTier(local: ConnectionHealth, remote: ConnectionHealth): VideoSendTier {
  return tierForHealth(rank(local) >= rank(remote) ? local : remote);
}

export type QualitySnapshot = {
  ice: RTCPeerConnectionState;
  rttMs: number | null;
  availableBps: number | null;
  outboundLoss: number | null;
  inboundLoss: number | null;
  inboundFps: number | null;
};

type Counters = { lost: number; total: number };

export function snapshotFromStats(
  ice: RTCPeerConnectionState,
  stats: RTCStatsReport,
  prev: Map<string, Counters>,
): QualitySnapshot {
  let rttMs: number | null = null;
  let availableBps: number | null = null;
  let outboundLoss: number | null = null;
  let inboundLoss: number | null = null;
  let inboundFps: number | null = null;

  stats.forEach((report) => {
    if (report.type === "candidate-pair" && report.state === "succeeded") {
      const rtt = report.currentRoundTripTime as number | undefined;
      if (typeof rtt === "number") {
        rttMs = rtt * 1000;
      }
      const bps = report.availableOutgoingBitrate as number | undefined;
      if (typeof bps === "number") {
        availableBps = bps;
      }
    }
    if (report.type === "remote-inbound-rtp") {
      const rtt = report.roundTripTime as number | undefined;
      if (typeof rtt === "number") {
        rttMs = rtt * 1000;
      }
      const frac = report.fractionLost as number | undefined;
      if (typeof frac === "number") {
        outboundLoss = frac;
      }
    }
    if (report.type === "inbound-rtp") {
      const lost = (report.packetsLost as number | undefined) ?? 0;
      const received = (report.packetsReceived as number | undefined) ?? 0;
      const key = `in:${report.id}`;
      const last = prev.get(key);
      const total = lost + received;
      if (last && total > last.total) {
        const dLost = Math.max(0, lost - last.lost);
        const dTot = total - last.total;
        if (dTot > 0) {
          inboundLoss = dLost / dTot;
        }
      }
      prev.set(key, { lost, total });
      const fps = report.framesPerSecond as number | undefined;
      if (typeof fps === "number") {
        inboundFps = fps;
      }
    }
    if (report.type === "outbound-rtp" && report.kind === "video") {
      const lost = (report.packetsLost as number | undefined) ?? 0;
      const sent = (report.packetsSent as number | undefined) ?? 0;
      const key = `out:${report.id}`;
      const last = prev.get(key);
      const total = lost + sent;
      if (last && total > last.total) {
        const dLost = Math.max(0, lost - last.lost);
        const dTot = total - last.total;
        if (dTot > 0 && outboundLoss == null) {
          outboundLoss = dLost / dTot;
        }
      }
      prev.set(key, { lost, total });
    }
  });

  return { ice, rttMs, availableBps, outboundLoss, inboundLoss, inboundFps };
}

export function classifyLocal(s: QualitySnapshot): ConnectionHealth {
  if (s.ice === "failed" || s.ice === "closed") {
    return "offline";
  }
  if (s.ice === "disconnected" || s.ice === "connecting") {
    return "reconnecting";
  }
  const loss = s.outboundLoss ?? 0;
  const rtt = s.rttMs ?? 0;
  const bps = s.availableBps;
  if (loss > 0.12 || rtt > 700 || (bps != null && bps < 120_000)) {
    return "weak";
  }
  if (loss > 0.05 || rtt > 350 || (bps != null && bps < 350_000)) {
    return "weak";
  }
  return "good";
}

export function classifyRemote(s: QualitySnapshot): ConnectionHealth {
  if (s.ice === "failed" || s.ice === "closed") {
    return "offline";
  }
  if (s.ice === "disconnected") {
    return "reconnecting";
  }
  const loss = s.inboundLoss ?? 0;
  const fps = s.inboundFps;
  if (loss > 0.12 || (fps != null && fps > 0 && fps < 8)) {
    return "weak";
  }
  if (loss > 0.05 || (fps != null && fps > 0 && fps < 14)) {
    return "weak";
  }
  return "good";
}

export class HealthHold {
  private raw: ConnectionHealth = "good";
  private held: ConnectionHealth = "good";
  private since = 0;

  constructor(
    private enterMs = HEALTH_ENTER_MS,
    private leaveMs = HEALTH_LEAVE_MS,
  ) {}

  update(next: ConnectionHealth, now = Date.now()): ConnectionHealth {
    if (next === this.raw) {
      const wait = rank(next) > rank(this.held) ? this.enterMs : this.leaveMs;
      if (this.held !== next && now - this.since >= wait) {
        this.held = next;
      }
      return this.held;
    }
    this.raw = next;
    this.since = now;
    if (next === "reconnecting" || next === "offline") {
      this.held = next;
    }
    return this.held;
  }

  value() {
    return this.held;
  }
}

function rank(h: ConnectionHealth) {
  return h === "good" ? 0 : h === "weak" ? 1 : h === "reconnecting" ? 2 : 3;
}

export const healthCopyYou: Record<ConnectionHealth, string> = {
  good: "Your connection is good",
  weak: "Your connection is unstable. Try moving closer to your router.",
  reconnecting: "Reconnecting…",
  offline: "Connection lost",
};

export const healthCopyThem: Record<ConnectionHealth, string> = {
  good: "Their connection is good",
  weak: "Their connection is unstable. Hang tight, this usually clears up.",
  reconnecting: "Reconnecting…",
  offline: "Connection lost",
};
