import { useEffect, useRef, useState } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { CallConnection } from "../lib/webrtc-call";
import { Shell } from "../components/shell";
import { SafetyMenu } from "../components/safety-menu";
import { Button } from "../components/ui/button";
import { Heart } from "lucide-react";

type CallLocationState = {
  roomId: string;
  peerId: string;
  partnerUserId: string;
  proposalId?: string;
};

export function CallPage() {
  const { callId } = useParams<{ callId: string }>();
  const location = useLocation();
  const state = location.state as CallLocationState | null;
  const auth = useAuth();
  const session = useSession();
  const navigate = useNavigate();
  const localVideo = useRef<HTMLVideoElement>(null);
  const remoteVideo = useRef<HTMLVideoElement>(null);
  const connRef = useRef<CallConnection | null>(null);
  const [connected, setConnected] = useState(false);
  const [pathLabel, setPathLabel] = useState<string | null>(null);
  const [liked, setLiked] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [reconnecting, setReconnecting] = useState(false);

  const profile = session.profile;
  const video =
    profile?.want_preset === "full" ||
    profile?.offer_preset === "full";

  useEffect(() => {
    if (!callId || !auth.accessToken || !state?.roomId || !profile?.user_id) {
      return;
    }
    const conn = new CallConnection({
      accessToken: auth.accessToken,
      wsTicket: auth.wsTicket,
      roomId: state.roomId,
      peerId: state.peerId,
      userId: profile.user_id,
      partnerUserId: state.partnerUserId,
      video,
      onConnected: () => {
        setConnected(true);
        api.reportConnected(auth.accessToken!, callId).catch(() => {});
      },
      onPath: (p) => setPathLabel(p === "relay" ? "Relay" : p === "direct" ? "Direct" : null),
      onError: (m) => setError(m),
    });
    connRef.current = conn;
    conn.start(localVideo.current, remoteVideo.current).catch((e) => {
      setError(e instanceof Error ? e.message : String(e));
    });
    return () => {
      conn.hangup();
      connRef.current = null;
    };
  }, [callId, auth.accessToken, auth.wsTicket, state, profile?.user_id, video]);

  const exitToQueue = async (opts: { endCall?: boolean; pass?: boolean }) => {
    if (!auth.accessToken || !callId) {
      return;
    }
    connRef.current?.hangup();
    try {
      if (opts.endCall) {
        const res = await api.endCall(auth.accessToken, callId);
        session.setLikeWindowCallId(callId);
        if (res.like_window_ends_at) {
          sessionStorage.setItem("parity.like_ends", res.like_window_ends_at);
        }
      }
      if (opts.pass) {
        await api.submitDecision(auth.accessToken, callId, "pass", `pass-in-call:${callId}`);
      }
      await api.leaveQueue(auth.accessToken);
      await session.refreshQueue();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      return;
    }
    navigate("/queue", { replace: true });
  };

  const endCall = () => exitToQueue({ endCall: true });

  const like = async () => {
    if (!auth.accessToken || !callId || liked) {
      return;
    }
    await api.submitDecision(auth.accessToken, callId, "like", `like-in-call:${callId}`);
    setLiked(true);
  };

  const pass = () => exitToQueue({ pass: true });

  const reconnect = async () => {
    if (!auth.accessToken || !callId || reconnecting) {
      return;
    }
    setReconnecting(true);
    try {
      const { token } = await api.mintResumeToken(auth.accessToken, callId);
      connRef.current?.hangup();
      const conn = new CallConnection({
        accessToken: auth.accessToken,
        wsTicket: auth.wsTicket,
        roomId: state!.roomId,
        peerId: state!.peerId,
        userId: profile!.user_id,
        partnerUserId: state!.partnerUserId,
        video,
        resumeToken: token,
        onConnected: () => setConnected(true),
        onPath: (p) => setPathLabel(p === "relay" ? "Relay" : p === "direct" ? "Direct" : null),
        onError: (m) => setError(m),
      });
      connRef.current = conn;
      await conn.start(localVideo.current, remoteVideo.current);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setReconnecting(false);
    }
  };

  if (!state?.roomId) {
    return (
      <Shell>
        <p className="text-muted">Missing call session. Return to the queue.</p>
        <Button onClick={() => navigate("/queue")}>Back</Button>
      </Shell>
    );
  }

  return (
    <Shell dark className="relative">
      {!video ? (
        <div className="flex flex-1 flex-col items-center justify-center gap-6 px-8 text-center">
          <p className="font-display text-3xl tracking-tight">On a call</p>
          <p className="text-sm text-muted">
            {profile?.want_preset === "text" ? "Text mode — speak when you’re ready." : "Voice"}
          </p>
          <div
            className={`h-28 w-28 rounded-full border-2 border-primary/40 ${connected ? "animate-pulse motion-reduce:animate-none" : "opacity-60"}`}
          />
          {!connected ? (
            <Button variant="outline" size="sm" disabled={reconnecting} onClick={reconnect}>
              {reconnecting ? "Reconnecting…" : "Reconnect"}
            </Button>
          ) : null}
        </div>
      ) : (
        <>
          <video
            ref={remoteVideo}
            autoPlay
            playsInline
            className="fixed inset-0 h-full w-full object-cover"
          />
          <video
            ref={localVideo}
            autoPlay
            playsInline
            muted
            className="fixed bottom-24 left-4 z-10 h-32 w-24 rotate-y-180 rounded-xl object-cover mirror"
          />
        </>
      )}
      {pathLabel ? (
        <p className="fixed left-4 top-4 z-20 text-xs text-muted">{pathLabel}</p>
      ) : null}
      <div className="fixed right-4 top-4 z-20">
        <SafetyMenu partnerUserId={state.partnerUserId} onDone={() => exitToQueue({ pass: true })} />
      </div>
      <div className="fixed inset-x-0 bottom-8 z-20 flex items-center justify-center gap-6 px-6">
        <Button variant="ghost" size="icon" disabled={!connected || liked} onClick={like} aria-label="Like">
          <Heart className={liked ? "fill-primary text-primary" : ""} />
        </Button>
        <Button variant="destructive" size="icon" onClick={endCall} aria-label="End call">
          ✕
        </Button>
        <Button variant="ghost" onClick={pass}>
          Pass
        </Button>
      </div>
      {error ? <p className="fixed bottom-2 left-0 right-0 text-center text-xs text-destructive">{error}</p> : null}
    </Shell>
  );
}
