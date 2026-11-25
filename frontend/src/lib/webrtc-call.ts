import { create } from "@bufbuild/protobuf";
import {
  IceCandidateSchema,
  JoinSchema,
  SessionDescriptionSchema,
  SignalingPayloadSchema,
  type TurnCredentials,
} from "../gen/parity/gateway/v1/signaling_pb";
import {
  type ServerMediaState,
  type ServerProposalReceived,
  type ServerProposalResolved,
  type ServerPeerState,
  type ServerCallEnded,
  CallControlPayloadSchema,
  ClientProposeSchema,
  ClientRespondSchema,
  ClientCancelSchema,
  ClientLowerSchema,
  EscalationKind,
  LowerDirection,
} from "../gen/parity/calls/v1/call_control_pb";
import { gatewayWSURL } from "../auth";
import { envelopeCallControl, envelopeSignaling, parseGatewayEnvelope } from "../signaling";
import {
  HealthHold,
  VIDEO_SEND,
  classifyLocal,
  classifyRemote,
  pickSendTier,
  snapshotFromStats,
  type VideoSendTier,
} from "./call-quality";
import type { ConnectionHealth } from "./call-quality";
import { attach, type WebrtcTelemetry, type QualitySummary } from "otel-webrtc";
import { loadDesignPreferences } from "./design-preferences";
import { api } from "../api/client";

export type CallConnectionOptions = {
  accessToken: string;
  wsTicket: () => Promise<string>;
  roomId: string;
  peerId: string;
  userId: string;
  partnerUserId: string;
  resumeToken?: string;
  /** Levels 1=text, 2=voice, 3=full — from server GetMediaState before connect */
  initialEffectiveOut: number;
  initialEffectiveIn: number;
  onConnected: () => void;
  onPath: (path: "direct" | "relay" | "unknown") => void;
  onError: (message: string) => void;
  /** Server-authoritative media snapshot (including mid-call escalation). */
  onServerMediaState?: (state: ServerMediaState) => void;
  onProposalReceived?: (p: ServerProposalReceived) => void;
  /** Decline/expiry outcomes are neutral for the UI (“Not now”). */
  onProposalResolved?: (p: ServerProposalResolved) => void;
  onPeerState?: (p: ServerPeerState) => void;
  onCallEnded?: (p: ServerCallEnded) => void;
  onChatMessage?: (msg: { id: string; body: string; at: number }) => void;
  onPartnerTyping?: (typing: boolean) => void;
  onLinkHealth?: (local: ConnectionHealth, remote: ConnectionHealth) => void;
  onRemoteStream?: (stream: MediaStream | null) => void;
  onRemoteMedia?: (state: { cameraOff: boolean; muted: boolean }) => void;
  /** Fired when the local preview pipeline is ready (getUserMedia done or text-only). */
  onMediaLinkReady?: () => void;
  onLocalStream?: (stream: MediaStream | null) => void;
  callId?: string;
};

/** Remote camera is off when there is no live unmuted video track (replaceTrack(null) mutes the receiver). */
export function remoteCameraOff(stream: MediaStream | null | undefined): boolean {
  if (!stream) {
    return false;
  }
  const videos = stream.getVideoTracks();
  if (videos.length === 0) {
    return false;
  }
  return videos.every((t) => t.readyState !== "live" || t.muted);
}

export function remoteMicMuted(stream: MediaStream | null | undefined): boolean {
  if (!stream) {
    return false;
  }
  const audios = stream.getAudioTracks();
  if (audios.length === 0) {
    return false;
  }
  return audios.every((t) => t.readyState !== "live" || t.muted || !t.enabled);
}

export class CallConnection {
  private pc: RTCPeerConnection | null = null;
  private ws: WebSocket | null = null;
  private localStream: MediaStream | null = null;
  private effOut = 2;
  private effIn = 2;
  private initiator = false;
  private localVideoEl: HTMLVideoElement | null = null;
  private remoteVideoEl: HTMLVideoElement | null = null;
  private remoteStream = new MediaStream();
  private remoteAudio: HTMLAudioElement | null = null;
  private makingOffer = false;
  private pendingMediaRenegotiate = false;
  private callEnded = false;
  private chatDc: RTCDataChannel | null = null;
  private transceiversReady = false;
  private signalingChain: Promise<void> = Promise.resolve();
  private connectedOnce = false;
  private qualityTimer: number | null = null;
  private qualityPrev = new Map<string, { lost: number; total: number }>();
  private localHold = new HealthHold();
  private remoteHold = new HealthHold();
  private sendTier: VideoSendTier = "high";
  private iceRestartAt = 0;
  private telemetry: WebrtcTelemetry | null = null;
  private micMuted = false;
  private cameraOff = false;
  private remoteTrackSignals = new WeakSet<MediaStreamTrack>();
  private remoteMicMutedHint = false;
  private remoteCamOffHint = false;

  constructor(private opts: CallConnectionOptions) {
    this.effOut = opts.initialEffectiveOut;
    this.effIn = opts.initialEffectiveIn;
  }

  bindElements(localVideo: HTMLVideoElement | null, remoteVideo: HTMLVideoElement | null) {
    this.localVideoEl = localVideo;
    this.remoteVideoEl = remoteVideo;
    this.syncLocalPreview();
    this.syncRemoteVideoEl();
  }

  setMicMuted(muted: boolean) {
    this.micMuted = muted;
    this.applyLocalMuteState();
    this.sendMediaState();
  }

  setCameraOff(off: boolean) {
    this.cameraOff = off;
    this.applyLocalMuteState();
    void this.replaceLocalVideoSender();
    this.syncLocalPreview();
    this.sendMediaState();
  }

  private applyLocalMuteState() {
    for (const t of this.localStream?.getAudioTracks() ?? []) {
      t.enabled = !this.micMuted;
    }
    for (const t of this.localStream?.getVideoTracks() ?? []) {
      t.enabled = !this.cameraOff;
    }
  }

  private async replaceLocalVideoSender() {
    const pc = this.pc;
    if (!pc || this.callEnded) {
      return;
    }
    const videoTrack =
      this.effOut >= 3 && !this.cameraOff ? (this.localStream?.getVideoTracks()[0] ?? null) : null;
    for (const tr of pc.getTransceivers()) {
      const kind = tr.receiver.track?.kind ?? tr.sender.track?.kind;
      if (kind !== "video") {
        continue;
      }
      if (tr.sender.track !== videoTrack) {
        try {
          await tr.sender.replaceTrack(videoTrack);
        } catch {
          /* signaling may be mid-renegotiate */
        }
      }
    }
  }

  private syncLocalPreview() {
    const local = this.effOut >= 3 && !this.cameraOff ? this.localStream : null;
    if (this.localVideoEl && this.localVideoEl.srcObject !== local) {
      this.localVideoEl.srcObject = local;
      void this.localVideoEl.play().catch(() => {});
    }
  }

  async start(localVideo: HTMLVideoElement | null, remoteVideo: HTMLVideoElement | null) {
    this.bindElements(localVideo, remoteVideo);
    this.initiator = this.opts.userId.localeCompare(this.opts.partnerUserId) < 0;

    const ticket = await this.opts.wsTicket();
    const wsURL = gatewayWSURL(ticket, this.opts.resumeToken);
    const ws = new WebSocket(wsURL);
    this.ws = ws;

    await new Promise<void>((resolve, reject) => {
      ws.onopen = () => {
        if (!this.opts.resumeToken) {
          ws.send(
            envelopeSignaling(
              create(SignalingPayloadSchema, {
                msg: {
                  case: "join",
                  value: create(JoinSchema, {
                    roomId: this.opts.roomId,
                    peerId: this.opts.peerId,
                    forceRelay: false,
                  }),
                },
              }),
            ),
          );
        }
        resolve();
      };
      ws.onerror = () => reject(new Error("websocket error"));
    });

    ws.onmessage = (ev) => {
      void this.enqueue(async () => {
        const parsed = parseGatewayEnvelope(String(ev.data));
        if (!parsed) {
          return;
        }
        if (parsed.kind === "call_control" && parsed.payload.msg) {
          switch (parsed.payload.msg.case) {
            case "mediaState":
              await this.applyServerMediaState(parsed.payload.msg.value);
              break;
            case "proposalReceived":
              this.opts.onProposalReceived?.(parsed.payload.msg.value);
              break;
            case "proposalResolved":
              this.opts.onProposalResolved?.(parsed.payload.msg.value);
              break;
            case "peerState":
              this.handlePeerState(parsed.payload.msg.value);
              break;
            case "callEnded":
              this.handleCallEnded(parsed.payload.msg.value);
              break;
            default:
              break;
          }
        }
        if (parsed.kind !== "signaling" || !parsed.payload.msg) {
          return;
        }
        const payload = parsed.payload;
        switch (payload.msg.case) {
          case "turnCredentials":
            await this.setupPeer(payload.msg.value);
            break;
          case "sessionDescription":
            await this.handleRemoteSessionDescription(payload.msg.value);
            break;
          case "iceCandidate": {
            const pc = this.pc;
            const c = payload.msg.value;
            if (!pc || !c.candidate) {
              return;
            }
            try {
              await pc.addIceCandidate({
                candidate: c.candidate,
                sdpMid: c.sdpMid || undefined,
                sdpMLineIndex: c.sdpMlineIndex ?? undefined,
              });
            } catch {
              /* candidate may arrive before remote description */
            }
            break;
          }
          default:
            break;
        }
      });
    };
  }

  private enqueue(task: () => Promise<void>) {
    const next = this.signalingChain.then(task, task);
    this.signalingChain = next.catch(() => {});
    return next;
  }

  private async applyServerMediaState(st: ServerMediaState) {
    const prevOut = this.effOut;
    const prevIn = this.effIn;
    this.effOut = st.effectiveOut;
    this.effIn = st.effectiveIn;
    this.opts.onServerMediaState?.(st);
    if (st.effectiveOut === prevOut && st.effectiveIn === prevIn) {
      return;
    }
    if (st.effectiveIn < prevIn) {
      this.clearRemoteVideo();
    }
    this.updateRemoteVideoElement();
    await this.refreshLocalSendTracks();
  }

  private handlePeerState(p: ServerPeerState) {
    this.opts.onPeerState?.(p);
  }

  private handleCallEnded(p: ServerCallEnded) {
    this.callEnded = true;
    this.teardownPeerConnection();
    this.opts.onCallEnded?.(p);
  }

  clearRemoteVideo() {
    clearRemoteVideoElement(this.remoteVideoEl);
  }

  private teardownPeerConnection() {
    const pc = this.pc;
    if (!pc) {
      return;
    }
    this.stopQualityLoop();
    this.localStream?.getTracks().forEach((t) => t.stop());
    this.localStream = null;
    this.opts.onLocalStream?.(null);
    try {
      this.chatDc?.close();
    } catch {
      /* ignore */
    }
    this.chatDc = null;
    if (this.remoteAudio) {
      this.remoteAudio.pause();
      this.remoteAudio.srcObject = null;
      this.remoteAudio = null;
    }
    this.opts.onRemoteStream?.(null);
    if (this.localVideoEl) {
      this.localVideoEl.srcObject = null;
    }
    pc.close();
    this.pc = null;
    this.transceiversReady = false;
    this.clearRemoteVideo();
  }

  private sendPayload(init: Parameters<typeof create<typeof SignalingPayloadSchema>>[1]) {
    const ws = this.ws;
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      return;
    }
    ws.send(envelopeSignaling(create(SignalingPayloadSchema, init)));
  }

  private dirFor(kind: "audio" | "video"): RTCRtpTransceiverDirection {
    const send = kind === "audio" ? this.effOut >= 2 : this.effOut >= 3;
    const recv = kind === "audio" ? this.effIn >= 2 : this.effIn >= 3;
    if (send && recv) {
      return "sendrecv";
    }
    if (send) {
      return "sendonly";
    }
    if (recv) {
      return "recvonly";
    }
    return "inactive";
  }

  private ensureTransceivers(pc: RTCPeerConnection) {
    if (this.transceiversReady) {
      return;
    }
    const media = pc.getTransceivers().filter((tr) => {
      const kind = tr.receiver.track?.kind ?? tr.sender.track?.kind;
      return kind === "audio" || kind === "video";
    });
    if (media.length > 0) {
      this.transceiversReady = true;
      return;
    }
    pc.addTransceiver("audio", { direction: this.dirFor("audio") });
    pc.addTransceiver("video", { direction: this.dirFor("video") });
    this.transceiversReady = true;
  }

  private markPeerConnected(pc: RTCPeerConnection) {
    if (this.connectedOnce) {
      return;
    }
    this.connectedOnce = true;
    this.startQualityLoop();
    this.opts.onConnected();
    void detectPath(pc).then((path) => this.opts.onPath(path));
  }

  private async setupPeer(turn: TurnCredentials) {
    if (this.pc) {
      return;
    }
    const pc = new RTCPeerConnection({
      iceServers: [{ urls: turn.urls, username: turn.username, credential: turn.credential }],
    });
    this.pc = pc;
    this.attachTelemetry(pc);

    pc.ondatachannel = (ev) => {
      if (ev.channel.label === "parity-chat") {
        this.attachChatChannel(ev.channel);
      }
    };

    if (this.initiator) {
      this.ensureTransceivers(pc);
      this.attachChatChannel(pc.createDataChannel("parity-chat", { ordered: true }));
    }
    await this.acquireLocalStream();
    if (this.initiator) {
      await this.applyLocalTracks();
    }

    pc.ontrack = (ev) => {
      if (this.callEnded) {
        return;
      }
      this.attachRemoteTrack(ev.track, ev.streams[0]);
      ev.track.addEventListener("unmute", () => this.attachRemoteTrack(ev.track, ev.streams[0]), {
        once: true,
      });
    };

    pc.onicecandidate = (ev) => {
      if (!ev.candidate) {
        return;
      }
      this.sendPayload({
        msg: {
          case: "iceCandidate",
          value: create(IceCandidateSchema, {
            candidate: ev.candidate.candidate,
            sdpMid: ev.candidate.sdpMid ?? "",
            sdpMlineIndex: ev.candidate.sdpMLineIndex ?? 0,
          }),
        },
      });
    };

    pc.oniceconnectionstatechange = () => {
      this.telemetry?.observeIce(pc.iceConnectionState);
      if (pc.iceConnectionState === "connected" || pc.iceConnectionState === "completed") {
        this.markPeerConnected(pc);
      }
    };
    pc.onconnectionstatechange = () => {
      this.telemetry?.observeConnection(pc.connectionState);
      if (pc.connectionState === "failed") {
        this.telemetry?.observeIceFailure("failed");
      }
      if (pc.connectionState === "connected") {
        this.markPeerConnected(pc);
      }
      if (pc.connectionState === "disconnected" || pc.connectionState === "failed") {
        this.opts.onLinkHealth?.(this.localHold.update("reconnecting"), this.remoteHold.update("reconnecting"));
        this.scheduleIceRestart();
      }
    };

    if (this.initiator) {
      await this.negotiateOffer();
    }
    this.opts.onLocalStream?.(this.localStream);
    this.opts.onMediaLinkReady?.();
  }

  /** Clone tracks so React sees a new reference when remote media arrives in stages. */
  private notifyRemoteStream() {
    const tracks = this.remoteStream.getTracks();
    if (tracks.length === 0) {
      this.opts.onRemoteStream?.(null);
      return;
    }
    this.opts.onRemoteStream?.(new MediaStream(tracks));
  }

  private attachRemoteTrack(track: MediaStreamTrack, _inbound?: MediaStream) {
    if (this.callEnded || track.readyState === "ended") {
      return;
    }
    if (!this.remoteStream.getTracks().some((t) => t.id === track.id)) {
      this.remoteStream.addTrack(track);
    }
    this.notifyRemoteStream();
    this.bindRemoteTrackSignals(track);
    this.emitRemoteMedia();
    this.syncRemoteVideoEl();
  }

  private harvestRemoteReceivers() {
    const pc = this.pc;
    if (!pc || this.callEnded) {
      return;
    }
    for (const receiver of pc.getReceivers()) {
      const track = receiver.track;
      if (track && track.readyState !== "ended") {
        this.attachRemoteTrack(track);
      }
    }
  }

  private bindRemoteTrackSignals(track: MediaStreamTrack) {
    if (this.remoteTrackSignals.has(track)) {
      return;
    }
    this.remoteTrackSignals.add(track);
    const emit = () => this.emitRemoteMedia();
    track.addEventListener("mute", emit);
    track.addEventListener("unmute", emit);
    track.addEventListener("ended", emit);
  }

  private emitRemoteMedia() {
    this.opts.onRemoteMedia?.({
      cameraOff: this.remoteCamOffHint || remoteCameraOff(this.remoteStream),
      muted: this.remoteMicMutedHint || remoteMicMuted(this.remoteStream),
    });
  }

  private ensureRemoteAudio() {
    if (!this.remoteAudio) {
      this.remoteAudio = new Audio();
      this.remoteAudio.autoplay = true;
    }
    if (this.remoteAudio.srcObject !== this.remoteStream) {
      this.remoteAudio.srcObject = this.remoteStream;
    }
    void this.remoteAudio.play().catch(() => {});
  }

  private syncRemoteVideoEl() {
    const rv = this.remoteVideoEl;
    if (this.effIn < 2) {
      this.clearRemoteVideo();
      this.opts.onRemoteStream?.(null);
      return;
    }
    this.ensureRemoteAudio();
    if (rv && rv.srcObject !== this.remoteStream) {
      rv.srcObject = this.remoteStream;
    }
    void rv?.play().catch(() => {});
    this.notifyRemoteStream();
  }

  private updateRemoteVideoElement() {
    this.syncRemoteVideoEl();
  }

  private async acquireLocalStream() {
    const needAudio = this.effOut >= 2;
    const needVideo = this.effOut >= 3;
    if (!needAudio && !needVideo) {
      return;
    }
    let stream = this.localStream;
    const haveAudio = Boolean(stream?.getAudioTracks().some((t) => t.readyState === "live"));
    const haveVideo = Boolean(stream?.getVideoTracks().some((t) => t.readyState === "live"));
    if ((needAudio && !haveAudio) || (needVideo && !haveVideo)) {
      const acquired = await navigator.mediaDevices.getUserMedia({
        audio: needAudio,
        video: needVideo,
      });
      if (!stream) {
        stream = acquired;
      } else {
        for (const t of acquired.getTracks()) {
          stream.addTrack(t);
        }
      }
      this.localStream = stream;
    }
    this.applyLocalMuteState();
    if (stream && !needVideo) {
      for (const t of stream.getVideoTracks()) {
        t.stop();
        stream.removeTrack(t);
      }
    }
    if (stream && !needAudio) {
      for (const t of stream.getAudioTracks()) {
        t.stop();
        stream.removeTrack(t);
      }
    }
    const next = this.effOut >= 3 ? this.localStream : null;
    if (this.localVideoEl && this.localVideoEl.srcObject !== next) {
      this.localVideoEl.srcObject = next;
      void this.localVideoEl.play().catch(() => {});
    }
    this.opts.onLocalStream?.(this.localStream);
  }

  private async applyLocalTracks() {
    if (this.callEnded) {
      return;
    }
    const pc = this.pc;
    if (!pc) {
      return;
    }
    if (this.initiator || pc.remoteDescription) {
      this.ensureTransceivers(pc);
    }
    await this.acquireLocalStream();
    const needAudio = this.effOut >= 2;
    const needVideo = this.effOut >= 3;
    this.applyLocalMuteState();
    const audioTrack = needAudio ? (this.localStream?.getAudioTracks()[0] ?? null) : null;
    const videoTrack = needVideo && !this.cameraOff ? (this.localStream?.getVideoTracks()[0] ?? null) : null;

    for (const tr of pc.getTransceivers()) {
      const kind = tr.receiver.track?.kind ?? tr.sender.track?.kind;
      if (kind === "audio") {
        if (tr.sender.track !== audioTrack) {
          await tr.sender.replaceTrack(audioTrack);
        }
        const dir = this.dirFor("audio");
        if (tr.direction !== dir) {
          tr.direction = dir;
        }
      } else if (kind === "video") {
        if (tr.sender.track !== videoTrack) {
          await tr.sender.replaceTrack(videoTrack);
        }
        const dir = this.dirFor("video");
        if (tr.direction !== dir) {
          tr.direction = dir;
        }
      }
    }

    this.syncLocalPreview();
    void this.applyVideoSendTier(this.sendTier);
  }

  private startQualityLoop() {
    if (this.qualityTimer != null || this.callEnded) {
      return;
    }
    const tick = () => {
      void this.sampleQuality();
    };
    tick();
    this.qualityTimer = window.setInterval(tick, 1500);
  }

  private stopQualityLoop() {
    if (this.qualityTimer != null) {
      window.clearInterval(this.qualityTimer);
      this.qualityTimer = null;
    }
  }

  private async sampleQuality() {
    const pc = this.pc;
    if (!pc || this.callEnded) {
      return;
    }
    let stats: RTCStatsReport;
    try {
      stats = await pc.getStats();
    } catch {
      return;
    }
    this.telemetry?.observe(stats);
    const snap = snapshotFromStats(pc.connectionState, stats, this.qualityPrev);
    const local = this.localHold.update(classifyLocal(snap));
    const remote = this.remoteHold.update(classifyRemote(snap));
    this.opts.onLinkHealth?.(local, remote);
    const tier = pickSendTier(local, remote);
    if (tier !== this.sendTier) {
      this.sendTier = tier;
      await this.applyVideoSendTier(tier);
    }
  }

  private async applyVideoSendTier(tier: VideoSendTier) {
    const pc = this.pc;
    if (!pc) {
      return;
    }
    const spec = VIDEO_SEND[tier];
    for (const sender of pc.getSenders()) {
      if (sender.track?.kind !== "video") {
        continue;
      }
      const params = sender.getParameters();
      if (!params.encodings.length) {
        params.encodings = [{}];
      }
      const enc = params.encodings[0];
      enc.maxBitrate = spec.maxBitrate;
      enc.maxFramerate = spec.maxFramerate;
      enc.scaleResolutionDownBy = spec.scaleResolutionDownBy;
      try {
        params.degradationPreference = "balanced";
        await sender.setParameters(params);
      } catch {
        /* browser may reject while signaling is unstable */
      }
    }
  }

  private scheduleIceRestart() {
    if (this.callEnded || !this.initiator) {
      return;
    }
    const now = Date.now();
    if (now - this.iceRestartAt < 4000) {
      return;
    }
    this.iceRestartAt = now;
    window.setTimeout(() => {
      const pc = this.pc;
      if (!pc || this.callEnded) {
        return;
      }
      if (pc.connectionState === "connected") {
        return;
      }
      try {
        pc.restartIce();
      } catch {
        return;
      }
      void this.enqueue(() => this.negotiateOffer());
    }, 1200);
  }

  private async refreshLocalSendTracks() {
    if (this.callEnded || !this.pc || this.makingOffer) {
      if (this.makingOffer) {
        this.pendingMediaRenegotiate = true;
      }
      return;
    }
    try {
      await this.applyLocalTracks();
      if (this.initiator) {
        await this.negotiateOffer();
      }
    } catch (e) {
      this.opts.onError(e instanceof Error ? e.message : String(e));
    }
  }

  private get polite() {
    return !this.initiator;
  }

  private async handleRemoteSessionDescription(desc: { type: string; sdp: string }) {
    const pc = this.pc;
    if (!pc || this.callEnded) {
      return;
    }
    const type = desc.type as RTCSdpType;
    const offerCollision =
      type === "offer" && (this.makingOffer || pc.signalingState !== "stable");
    if (offerCollision && !this.polite) {
      return;
    }
    if (offerCollision && this.polite) {
      try {
        await pc.setLocalDescription({ type: "rollback" });
      } catch {
        return;
      }
    }
    try {
      await pc.setRemoteDescription({ type, sdp: desc.sdp });
    } catch (e) {
      this.opts.onError(e instanceof Error ? e.message : String(e));
      return;
    }
    if (type === "offer") {
      try {
        await this.applyLocalTracks();
        const answer = await pc.createAnswer();
        await pc.setLocalDescription(answer);
        this.sendPayload({
          msg: {
            case: "sessionDescription",
            value: create(SessionDescriptionSchema, {
              type: answer.type,
              sdp: answer.sdp ?? "",
            }),
          },
        });
      } catch (e) {
        this.opts.onError(e instanceof Error ? e.message : String(e));
      }
    }
    await this.flushPendingRenegotiate();
    this.harvestRemoteReceivers();
  }

  private async flushPendingRenegotiate() {
    const pc = this.pc;
    if (!this.pendingMediaRenegotiate || !pc || pc.signalingState !== "stable") {
      return;
    }
    this.pendingMediaRenegotiate = false;
    try {
      await this.applyLocalTracks();
      if (this.initiator) {
        await this.negotiateOffer();
      }
    } catch (e) {
      this.opts.onError(e instanceof Error ? e.message : String(e));
    }
  }

  private async negotiateOffer() {
    const pc = this.pc;
    if (!pc || this.callEnded) {
      return;
    }
    const state = pc.signalingState;
    if (state !== "stable") {
      this.pendingMediaRenegotiate = true;
      return;
    }
    try {
      this.makingOffer = true;
      await this.applyLocalTracks();
      if (pc.signalingState !== "stable") {
        this.pendingMediaRenegotiate = true;
        return;
      }
      const offer = await pc.createOffer();
      await pc.setLocalDescription(offer);
      this.sendPayload({
        msg: {
          case: "sessionDescription",
          value: create(SessionDescriptionSchema, {
            type: offer.type,
            sdp: offer.sdp ?? "",
          }),
        },
      });
    } catch (e) {
      this.opts.onError(e instanceof Error ? e.message : String(e));
    } finally {
      this.makingOffer = false;
      await this.flushPendingRenegotiate();
    }
  }

  sendCallControl(body: Parameters<typeof create<typeof CallControlPayloadSchema>>[1]) {
    const ws = this.ws;
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      return;
    }
    ws.send(envelopeCallControl(create(CallControlPayloadSchema, body)));
  }

  proposeEscalation(kind: EscalationKind, level: number) {
    this.sendCallControl({
      msg: { case: "propose", value: create(ClientProposeSchema, { kind, level }) },
    });
  }

  respondToProposal(proposalId: string, accept: boolean) {
    this.sendCallControl({
      msg: { case: "respond", value: create(ClientRespondSchema, { proposalId, accept }) },
    });
  }

  cancelProposal(proposalId: string) {
    this.sendCallControl({
      msg: { case: "cancel", value: create(ClientCancelSchema, { proposalId }) },
    });
  }

  lowerMedia(direction: LowerDirection, level: number) {
    this.sendCallControl({
      msg: { case: "lower", value: create(ClientLowerSchema, { direction, level }) },
    });
  }

  sendChat(body: string): string | null {
    const trimmed = body.trim().slice(0, 2000);
    if (!trimmed) {
      return null;
    }
    const id = crypto.randomUUID();
    if (!this.sendChatPayload({ v: 1, t: "msg", id, body: trimmed, at: Date.now() })) {
      return null;
    }
    return id;
  }

  setTyping(on: boolean) {
    this.sendChatPayload({ v: 1, t: "typing", on });
  }

  private sendMediaState() {
    this.sendChatPayload({
      v: 1,
      t: "media",
      micMuted: this.micMuted,
      cameraOff: this.cameraOff,
    });
  }

  private sendChatPayload(payload: Record<string, unknown>): boolean {
    const dc = this.chatDc;
    if (!dc || dc.readyState !== "open") {
      return false;
    }
    try {
      dc.send(JSON.stringify(payload));
      return true;
    } catch {
      return false;
    }
  }

  private attachChatChannel(dc: RTCDataChannel) {
    this.chatDc = dc;
    dc.onopen = () => this.sendMediaState();
    dc.onmessage = (ev) => {
      if (typeof ev.data !== "string") {
        return;
      }
      let parsed: {
        v?: number;
        t?: string;
        id?: string;
        body?: string;
        at?: number;
        on?: boolean;
        micMuted?: boolean;
        cameraOff?: boolean;
      };
      try {
        parsed = JSON.parse(ev.data) as typeof parsed;
      } catch {
        return;
      }
      if (parsed.t === "typing") {
        this.opts.onPartnerTyping?.(Boolean(parsed.on));
        return;
      }
      if (parsed.t === "media") {
        this.remoteMicMutedHint = Boolean(parsed.micMuted);
        this.remoteCamOffHint = Boolean(parsed.cameraOff);
        this.emitRemoteMedia();
        return;
      }
      if (parsed.t === "msg" && typeof parsed.body === "string" && parsed.body.trim()) {
        this.opts.onChatMessage?.({
          id: typeof parsed.id === "string" ? parsed.id : crypto.randomUUID(),
          body: parsed.body.trim().slice(0, 2000),
          at: typeof parsed.at === "number" ? parsed.at : Date.now(),
        });
      }
    };
  }

  hangup() {
    this.callEnded = true;
    const summary = this.telemetry?.summary();
    this.telemetry?.detach();
    this.telemetry = null;
    this.teardownPeerConnection();
    this.ws?.close();
    this.ws = null;
    this.clearRemoteVideo();
    if (summary && this.opts.callId && this.opts.accessToken && loadDesignPreferences().telemetryEnabled) {
      void api.reportCallQuality(this.opts.accessToken, this.opts.callId, summary).catch(() => undefined);
    }
  }

  private attachTelemetry(pc: RTCPeerConnection) {
    if (this.telemetry || !loadDesignPreferences().telemetryEnabled) {
      return;
    }
    const endpoint = import.meta.env.VITE_OTEL_WEBRTC_ENDPOINT ?? "/otlp";
    try {
      let cached: { token: string; exp: number } | null = null;
      this.telemetry = attach({
        pc,
        callId: this.opts.callId,
        endpoint,
        serviceName: "parity-web",
        enabled: true,
        headers: async () => {
          if (!cached || cached.exp - Date.now() < 30_000) {
            const t = await api.mintTelemetryToken(this.opts.accessToken);
            cached = { token: t.token, exp: Date.parse(t.expires_at) };
          }
          return { Authorization: `Bearer ${cached.token}` };
        },
      });
    } catch {
      this.telemetry = null;
    }
  }
}

export type { QualitySummary };


export function clearRemoteVideoElement(el: HTMLVideoElement | null): void {
  if (!el) {
    return;
  }
  el.srcObject = null;
  const load = (el as HTMLVideoElement & { load?: () => void }).load;
  if (typeof load === "function") {
    load.call(el);
  }
}

async function detectPath(pc: RTCPeerConnection): Promise<"direct" | "relay" | "unknown"> {
  const stats = await pc.getStats();
  let path: "direct" | "relay" | "unknown" = "unknown";
  stats.forEach((report) => {
    if (report.type === "candidate-pair" && report.state === "succeeded") {
      const local = stats.get(report.localCandidateId as string);
      const remote = stats.get(report.remoteCandidateId as string);
      const types = [local?.candidateType, remote?.candidateType];
      if (types.includes("relay")) {
        path = "relay";
      } else if (types.includes("host") || types.includes("srflx")) {
        path = "direct";
      }
    }
  });
  return path;
}
