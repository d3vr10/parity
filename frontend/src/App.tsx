import { useCallback, useRef, useState } from "react";
import { create } from "@bufbuild/protobuf";
import {
  JoinSchema,
  SessionDescriptionSchema,
  IceCandidateSchema,
  SignalingPayloadSchema,
  type TurnCredentials,
} from "./gen/parity/gateway/v1/signaling_pb";
import { envelopeSignaling, gatewayURL, parseEnvelope } from "./signaling";

function randomPeerId(): string {
  return crypto.randomUUID().slice(0, 8);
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

export default function App() {
  const [roomId, setRoomId] = useState("demo-room");
  const [peerId, setPeerId] = useState(randomPeerId);
  const [forceRelay, setForceRelay] = useState(false);
  const [initiator, setInitiator] = useState(true);
  const [log, setLog] = useState<string[]>([]);
  const localVideo = useRef<HTMLVideoElement>(null);
  const remoteVideo = useRef<HTMLVideoElement>(null);
  const pcRef = useRef<RTCPeerConnection | null>(null);
  const wsRef = useRef<WebSocket | null>(null);

  const append = useCallback((line: string) => {
    setLog((prev) => [...prev.slice(-40), line]);
  }, []);

  const sendPayload = useCallback((init: Parameters<typeof create<typeof SignalingPayloadSchema>>[1]) => {
    const ws = wsRef.current;
    if (!ws || ws.readyState !== WebSocket.OPEN) {
      return;
    }
    ws.send(envelopeSignaling(create(SignalingPayloadSchema, init)));
  }, []);

  const startCall = async () => {
    append(`connecting to ${gatewayURL()}`);
    const ws = new WebSocket(gatewayURL());
    wsRef.current = ws;

    ws.onopen = () => {
      ws.send(
        envelopeSignaling(
          create(SignalingPayloadSchema, {
            msg: {
              case: "join",
              value: create(JoinSchema, {
                roomId,
                peerId,
                forceRelay,
              }),
            },
          }),
        ),
      );
      append("sent join");
    };

    ws.onmessage = async (ev) => {
      const payload = parseEnvelope(String(ev.data));
      if (!payload?.msg) {
        return;
      }
      switch (payload.msg.case) {
        case "turnCredentials": {
          await setupPeer(payload.msg.value);
          break;
        }
        case "sessionDescription": {
          const pc = pcRef.current;
          if (!pc) {
            return;
          }
          const desc = payload.msg.value;
          await pc.setRemoteDescription({ type: desc.type as RTCSdpType, sdp: desc.sdp });
          if (desc.type === "offer") {
            const answer = await pc.createAnswer();
            await pc.setLocalDescription(answer);
            sendPayload({
              msg: {
                case: "sessionDescription",
                value: create(SessionDescriptionSchema, {
                  type: answer.type,
                  sdp: answer.sdp ?? "",
                }),
              },
            });
            append("sent answer");
          }
          break;
        }
        case "iceCandidate": {
          const pc = pcRef.current;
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

    ws.onerror = () => append("websocket error");
    ws.onclose = () => append("websocket closed");
  };

  const setupPeer = async (turn: TurnCredentials) => {
    append(`TURN urls: ${turn.urls.join(", ")}`);
    const pc = new RTCPeerConnection({
      iceServers: [
        {
          urls: turn.urls,
          username: turn.username,
          credential: turn.credential,
        },
      ],
      iceTransportPolicy: forceRelay ? "relay" : "all",
    });
    pcRef.current = pc;

    const stream = await navigator.mediaDevices.getUserMedia({ video: true, audio: true });
    if (localVideo.current) {
      localVideo.current.srcObject = stream;
    }
    stream.getTracks().forEach((t) => pc.addTrack(t, stream));

    pc.ontrack = (ev) => {
      if (remoteVideo.current) {
        remoteVideo.current.srcObject = ev.streams[0] ?? null;
      }
    };

    pc.onicecandidate = (ev) => {
      if (!ev.candidate) {
        return;
      }
      sendPayload({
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
      append(`connection: ${pc.connectionState}`);
      if (pc.connectionState === "connected") {
        const path = await detectPath(pc);
        append(`media path: ${path}`);
      }
    };

    if (initiator) {
      const offer = await pc.createOffer();
      await pc.setLocalDescription(offer);
      sendPayload({
        msg: {
          case: "sessionDescription",
          value: create(SessionDescriptionSchema, {
            type: offer.type,
            sdp: offer.sdp ?? "",
          }),
        },
      });
      append("sent offer");
    }
  };

  const hangup = () => {
    pcRef.current?.close();
    pcRef.current = null;
    wsRef.current?.close();
    wsRef.current = null;
    append("hangup");
  };

  return (
    <main>
      <h1>Parity — Week 2 WebRTC slice</h1>
      <p>Open two tabs with the same room. One tab as initiator, one not.</p>
      <label>
        Room ID
        <input value={roomId} onChange={(e) => setRoomId(e.target.value)} />
      </label>
      <label>
        Peer ID
        <input value={peerId} onChange={(e) => setPeerId(e.target.value)} />
      </label>
      <label>
        <input
          type="checkbox"
          checked={forceRelay}
          onChange={(e) => setForceRelay(e.target.checked)}
        />
        Force relay (TURN only)
      </label>
      <label>
        <input
          type="checkbox"
          checked={initiator}
          onChange={(e) => setInitiator(e.target.checked)}
        />
        Initiator (sends offer)
      </label>
      <div>
        <button type="button" onClick={startCall}>
          Connect
        </button>
        <button type="button" onClick={hangup}>
          Hang up
        </button>
      </div>
      <video ref={localVideo} autoPlay playsInline muted />
      <video ref={remoteVideo} autoPlay playsInline />
      <div className="log">{log.join("\n")}</div>
    </main>
  );
}
