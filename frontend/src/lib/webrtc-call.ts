import { create } from "@bufbuild/protobuf";
import {
  IceCandidateSchema,
  JoinSchema,
  SessionDescriptionSchema,
  SignalingPayloadSchema,
  type TurnCredentials,
} from "../gen/parity/gateway/v1/signaling_pb";
import { gatewayWSURL } from "../auth";
import { envelopeSignaling, parseEnvelope } from "../signaling";

export type CallConnectionOptions = {
  accessToken: string;
  wsTicket: () => Promise<string>;
  roomId: string;
  peerId: string;
  userId: string;
  partnerUserId: string;
  video: boolean;
  resumeToken?: string;
  onConnected: () => void;
  onPath: (path: "direct" | "relay" | "unknown") => void;
  onError: (message: string) => void;
};

export class CallConnection {
  private pc: RTCPeerConnection | null = null;
  private ws: WebSocket | null = null;
  private localStream: MediaStream | null = null;

  constructor(private opts: CallConnectionOptions) {}

  async start(localVideo: HTMLVideoElement | null, remoteVideo: HTMLVideoElement | null) {
    const ticket = await this.opts.wsTicket();
    const wsURL = gatewayWSURL(ticket, this.opts.resumeToken);
    const ws = new WebSocket(wsURL);
    this.ws = ws;
    const initiator = this.opts.userId.localeCompare(this.opts.partnerUserId) < 0;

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

    ws.onmessage = async (ev) => {
      const payload = parseEnvelope(String(ev.data));
      if (!payload?.msg) {
        return;
      }
      switch (payload.msg.case) {
        case "turnCredentials":
          await this.setupPeer(payload.msg.value, localVideo, remoteVideo, initiator);
          break;
        case "sessionDescription": {
          const pc = this.pc;
          if (!pc) {
            return;
          }
          const desc = payload.msg.value;
          await pc.setRemoteDescription({ type: desc.type as RTCSdpType, sdp: desc.sdp });
          if (desc.type === "offer") {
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
          }
          break;
        }
        case "iceCandidate": {
          const pc = this.pc;
          const c = payload.msg.value;
          if (!pc || !c.candidate) {
            return;
          }
          await pc.addIceCandidate({
            candidate: c.candidate,
            sdpMid: c.sdpMid || undefined,
            sdpMLineIndex: c.sdpMlineIndex ?? undefined,
          });
          break;
        }
        default:
          break;
      }
    };
  }

  private sendPayload(init: Parameters<typeof create<typeof SignalingPayloadSchema>>[1]) {
    const ws = this.ws;
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      return;
    }
    ws.send(envelopeSignaling(create(SignalingPayloadSchema, init)));
  }

  private async setupPeer(
    turn: TurnCredentials,
    localVideo: HTMLVideoElement | null,
    remoteVideo: HTMLVideoElement | null,
    initiator: boolean,
  ) {
    const pc = new RTCPeerConnection({
      iceServers: [{ urls: turn.urls, username: turn.username, credential: turn.credential }],
    });
    this.pc = pc;
    const constraints = this.opts.video
      ? { video: true, audio: true }
      : { video: false, audio: true };
    const stream = await navigator.mediaDevices.getUserMedia(constraints);
    this.localStream = stream;
    if (localVideo && this.opts.video) {
      localVideo.srcObject = stream;
    }
    stream.getTracks().forEach((t) => pc.addTrack(t, stream));

    pc.ontrack = (ev) => {
      if (remoteVideo && this.opts.video) {
        remoteVideo.srcObject = ev.streams[0] ?? null;
      }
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

    pc.onconnectionstatechange = async () => {
      if (pc.connectionState === "connected") {
        this.opts.onConnected();
        const path = await detectPath(pc);
        this.opts.onPath(path);
      }
    };

    if (initiator) {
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
    }
  }

  hangup() {
    this.pc?.close();
    this.pc = null;
    this.ws?.close();
    this.ws = null;
    this.localStream?.getTracks().forEach((t) => t.stop());
    this.localStream = null;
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
