import { Shield } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { CallConnection } from "../lib/webrtc-call";
import { SafetyMenu } from "../components/safety-menu";
import { Shell } from "../components/shell";
import { Button } from "../components/ui/button";
import { cn } from "../lib/utils";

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
  const [liked, setLiked] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [reconnecting, setReconnecting] = useState(false);
  const [safetyOpen, setSafetyOpen] = useState(false);

  const profile = session.profile;
  const mode = profile?.want_preset === "full" || profile?.offer_preset === "full" ? "full" : profile?.want_preset === "voice" ? "voice" : "text";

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
      video: mode === "full",
      onConnected: () => {
        setConnected(true);
        setReconnecting(false);
        api.reportConnected(auth.accessToken!, callId).catch(() => {});
      },
      onPath: () => {},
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
  }, [callId, auth.accessToken, auth.wsTicket, state, profile?.user_id, mode]);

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

  useEffect(() => {
    if (!callId || !auth.accessToken || connected) {
      return;
    }
    const id = setInterval(() => {
      api
        .getCallState(auth.accessToken!, callId)
        .then((st) => {
          if (st.state === "ended" || st.state === "closed") {
            connRef.current?.hangup();
            void api.leaveQueue(auth.accessToken!).finally(() => {
              navigate("/queue", { replace: true });
            });
          }
        })
        .catch(() => {});
    }, 2000);
    return () => clearInterval(id);
  }, [callId, auth.accessToken, connected, navigate]);

  const reconnect = async () => {
    if (!auth.accessToken || !callId || reconnecting || !state) {
      return;
    }
    setReconnecting(true);
    try {
      const { token } = await api.mintResumeToken(auth.accessToken, callId);
      connRef.current?.hangup();
      const conn = new CallConnection({
        accessToken: auth.accessToken,
        wsTicket: auth.wsTicket,
        roomId: state.roomId,
        peerId: state.peerId,
        userId: profile!.user_id,
        partnerUserId: state.partnerUserId,
        video: mode === "full",
        resumeToken: token,
        onConnected: () => {
          setConnected(true);
          setReconnecting(false);
        },
        onPath: () => {},
        onError: (m) => setError(m),
      });
      connRef.current = conn;
      await conn.start(localVideo.current, remoteVideo.current);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setReconnecting(false);
    }
  };

  const like = async () => {
    if (!auth.accessToken || !callId || liked) {
      return;
    }
    await api.submitDecision(auth.accessToken, callId, "like", `like-in-call:${callId}`);
    setLiked(true);
  };

  if (!state?.roomId) {
    return (
      <Shell>
        <p className="text-muted-foreground">Return to the queue to start a call.</p>
        <Button onClick={() => navigate("/queue")}>Back</Button>
      </Shell>
    );
  }

  return (
    <Shell stage className="relative min-h-dvh bg-[var(--mist)] text-ink">
      {reconnecting ? (
        <div className="absolute inset-x-0 top-0 z-30 border-b border-line bg-card/90 px-4 py-2 text-center text-sm">
          Reconnecting. Your call continues
        </div>
      ) : null}

      <div className="flex min-h-dvh flex-col lg:flex-row">
        <div className="relative flex flex-1 flex-col lg:flex-row">
          <div
            className={cn(
              "relative flex flex-1 items-center justify-center bg-[var(--mist)]",
              mode === "full" && "min-h-[40dvh] lg:min-h-0",
            )}
            aria-label="Them"
          >
            {mode === "full" ? (
              <video ref={remoteVideo} autoPlay playsInline className="h-full w-full object-cover" />
            ) : mode === "voice" ? (
              <div className="h-32 w-32 rounded-full border-[1.5px] border-them bg-them-tint" />
            ) : (
              <p className="px-6 text-center text-sm text-muted-foreground">Text mode — voice when you are ready</p>
            )}
          </div>
          <div className="seam-h lg:seam-h-0 lg:seam-v lg:w-[2px]" />
          <div
            className="relative flex flex-1 items-center justify-center bg-[var(--mist)]"
            aria-label="You"
          >
            {mode === "full" ? (
              <video
                ref={localVideo}
                autoPlay
                playsInline
                muted
                className="mirror h-full max-h-[40dvh] w-full object-cover lg:max-h-none shadow-lift lg:rounded-[var(--radius-stage)]"
              />
            ) : (
              <div className="h-28 w-28 rounded-full border-[1.5px] border-you bg-you-tint" />
            )}
          </div>
        </div>
      </div>

      <div className="fixed right-4 top-[max(1rem,env(safe-area-inset-top))] z-40">
        <Button
          variant="outline"
          size="icon"
          className="border-alert text-alert"
          aria-label="Report or block"
          onClick={() => setSafetyOpen(true)}
        >
          <Shield className="h-5 w-5" />
        </Button>
      </div>
      {safetyOpen ? (
        <div className="fixed inset-0 z-50 flex items-end justify-center bg-ink/20 p-4 lg:items-center">
          <div className="w-full max-w-md rounded-[var(--radius-panel)] border-[1.5px] border-line bg-card p-6 shadow-lift">
            <SafetyMenu
              partnerUserId={state.partnerUserId}
              onDone={() => {
                setSafetyOpen(false);
                void exitToQueue({ pass: true });
              }}
            />
            <Button variant="ghost" className="mt-4 w-full" onClick={() => setSafetyOpen(false)}>
              Close
            </Button>
          </div>
        </div>
      ) : null}

      <div className="fixed inset-x-0 bottom-0 z-30 flex flex-wrap items-center justify-center gap-3 border-t border-line bg-card/95 px-4 py-4 pb-[max(1rem,env(safe-area-inset-bottom))]">
        <Button variant="outline" size="sm" disabled={!connected || liked} onClick={() => void like()}>
          Like
        </Button>
        <Button variant="outline" size="sm" disabled={!connected} onClick={() => void exitToQueue({ pass: true })}>
          Pass
        </Button>
        {!connected ? (
          <Button variant="ghost" size="sm" disabled={reconnecting} onClick={reconnect}>
            Reconnect
          </Button>
        ) : null}
        <Button variant="destructive" size="sm" onClick={() => void exitToQueue({ endCall: true })}>
          End
        </Button>
      </div>
      {error ? <p className="fixed bottom-24 left-0 right-0 text-center text-xs text-destructive">{error}</p> : null}
    </Shell>
  );
}
