import { useCallback, useRef, useState } from "react";
import { create } from "@bufbuild/protobuf";
import {
  JoinSchema,
  SessionDescriptionSchema,
  IceCandidateSchema,
  SignalingPayloadSchema,
  type TurnCredentials,
} from "./gen/parity/gateway/v1/signaling_pb";
import { gatewayURLWithTicket } from "./auth";
import { useAuth } from "./AuthContext";
import { envelopeSignaling, parseEnvelope } from "./signaling";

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
  const auth = useAuth();
  const [inviteCode, setInviteCode] = useState("");
  const [authError, setAuthError] = useState<string | null>(null);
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

  const runAuth = async (fn: () => Promise<void>) => {
    setAuthError(null);
    try {
      await fn();
      append("signed in");
    } catch (e) {
      setAuthError(e instanceof Error ? e.message : String(e));
    }
  };

  const startCall = async () => {
    if (!auth.accessToken) {
      append("sign in first");
      return;
    }
    try {
      const ticket = await auth.wsTicket();
      const wsURL = gatewayURLWithTicket(ticket);
      append(`connecting to gateway with ticket`);
      const ws = new WebSocket(wsURL);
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
    } catch (e) {
      append(e instanceof Error ? e.message : String(e));
    }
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
      <h1>Parity</h1>

      <section className="panel">
        <h2>Account</h2>
        {auth.identityUnavailable ? (
          <p className="error">
            Identity API is not reachable (expected on{" "}
            <code>http://localhost:8082</code>). Start it with{" "}
            <code>bash backend/scripts/run-week3.sh identity</code> (postgres + migrations
            first), then reload.
          </p>
        ) : null}
        {auth.loading ? (
          <p>Restoring session…</p>
        ) : auth.accessToken ? (
          <>
            <p>Signed in (access token in memory).</p>
            <button type="button" onClick={() => runAuth(() => auth.logout())}>
              Sign out
            </button>
          </>
        ) : (
          <>
            <label>
              Invite code (register)
              <input
                value={inviteCode}
                onChange={(e) => setInviteCode(e.target.value)}
                autoComplete="off"
              />
            </label>
            <div>
              <button
                type="button"
                disabled={!inviteCode.trim()}
                onClick={() => runAuth(() => auth.register(inviteCode.trim()))}
              >
                Register passkey
              </button>
              <button type="button" onClick={() => runAuth(() => auth.login())}>
                Sign in with passkey
              </button>
            </div>
          </>
        )}
        {authError ? <p className="error">{authError}</p> : null}
      </section>

      <section className="panel">
        <h2>Call test</h2>
        <p>Open two signed-in tabs with the same room. One tab as initiator, one not.</p>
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
          <button type="button" onClick={startCall} disabled={!auth.accessToken}>
            Connect
          </button>
          <button type="button" onClick={hangup}>
            Hang up
          </button>
        </div>
        <video ref={localVideo} autoPlay playsInline muted />
        <video ref={remoteVideo} autoPlay playsInline />
        <div className="log">{log.join("\n")}</div>
      </section>
    </main>
  );
}
