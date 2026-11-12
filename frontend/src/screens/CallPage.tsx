import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { CallConnection } from "../lib/webrtc-call";
import { Shell } from "../components/shell";
import { PageSkeleton } from "../components/parity";
import { Button } from "../components/ui/button";
import {
  EndCallConfirm,
  MeetingRoom,
  type ConnectionHealth,
  type EscalationUiState,
  type InCallChatMessage,
  type Level,
  type PartnerState,
} from "../components/call";
import { useCallMediaState } from "../hooks/useCallMediaState";
import { useCallEscalation } from "../hooks/useCallEscalation";
import { useCallPartnerStatus } from "../hooks/useCallPartnerStatus";
import {
  EscalationKind,
  LowerDirection,
  ProposalOutcome,
  ServerCallEndedSchema,
  type ServerCallEnded,
} from "../gen/parity/calls/v1/call_control_pb";
import { serverMediaToCallState } from "../lib/call-media-map";
import { sfx } from "../lib/sound";
import { toast } from "sonner";
import { create } from "@bufbuild/protobuf";
import { TimestampSchema } from "@bufbuild/protobuf/wkt";

type CallLocationState = {
  roomId: string;
  peerId: string;
  partnerUserId: string;
  proposalId?: string;
};

function intToLevel(n: number): Level {
  return n >= 3 ? "full" : n >= 2 ? "voice" : "text";
}

function callEndedFromLikeWindowIso(iso?: string): ServerCallEnded {
  if (!iso) {
    return create(ServerCallEndedSchema, {});
  }
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) {
    return create(ServerCallEndedSchema, {});
  }
  return create(ServerCallEndedSchema, {
    likeWindowEndsAt: create(TimestampSchema, {
      seconds: BigInt(Math.floor(d.getTime() / 1000)),
      nanos: 0,
    }),
  });
}

export function CallPage() {
  const { callId } = useParams<{ callId: string }>();
  const location = useLocation();
  const state = location.state as CallLocationState | null;
  const auth = useAuth();
  const session = useSession();
  const navigate = useNavigate();
  const localVideo = useRef<HTMLVideoElement>(null);
  const remoteVideo = useRef<HTMLVideoElement>(null);
  const [remoteStream, setRemoteStream] = useState<MediaStream | null>(null);
  const connRef = useRef<CallConnection | null>(null);
  const initialLevelsRef = useRef<{ out: number; in: number } | null>(null);
  const lastProposalLevelRef = useRef<2 | 3>(2);

  const [mediaBootstrapReady, setMediaBootstrapReady] = useState(false);
  const [mediaBootstrapFailed, setMediaBootstrapFailed] = useState(false);
  const [connected, setConnected] = useState(false);
  const [liked, setLiked] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [reconnecting, setReconnecting] = useState(false);
  const [safetyOpen, setSafetyOpen] = useState(false);
  const [endConfirmOpen, setEndConfirmOpen] = useState(false);
  const [levelOpen, setLevelOpen] = useState(false);
  const [resolvedBanner, setResolvedBanner] = useState<EscalationUiState>({ kind: "idle" });
  const [chatMessages, setChatMessages] = useState<InCallChatMessage[]>([]);
  const [chatDraft, setChatDraft] = useState("");
  const [partnerTyping, setPartnerTyping] = useState(false);
  const typingIdleRef = useRef<number | null>(null);
  const [youLinkHealth, setYouLinkHealth] = useState<ConnectionHealth>("good");
  const [themLinkHealth, setThemLinkHealth] = useState<ConnectionHealth>("good");
  const linkBeepAt = useRef(0);
  const prevLink = useRef<{ you: ConnectionHealth; them: ConnectionHealth }>({ you: "good", them: "good" });

  const profile = session.profile;
  const { state: mediaState, error: mediaFetchError, applyServerMediaState } = useCallMediaState(
    auth.accessToken ?? undefined,
    callId,
  );

  const escalation = useCallEscalation(connRef, mediaState);
  const partnerStatus = useCallPartnerStatus();

  const handleCallEnded = useCallback(
    (payload: ServerCallEnded) => {
      partnerStatus.onCallEnded(payload);
      setConnected(false);
      connRef.current?.hangup();
      if (auth.accessToken) {
        void api.leaveQueue(auth.accessToken).catch(() => {});
      }
    },
    [auth.accessToken, partnerStatus.onCallEnded],
  );

  const connHandlers = useRef({
    applyServerMediaState,
    onProposalReceived: escalation.onProposalReceived,
    onProposalResolved: escalation.onProposalResolved,
    onPeerState: partnerStatus.onPeerState,
    onCallEnded: handleCallEnded,
    wsTicket: auth.wsTicket,
  });
  connHandlers.current = {
    applyServerMediaState,
    onProposalReceived: escalation.onProposalReceived,
    onProposalResolved: escalation.onProposalResolved,
    onPeerState: partnerStatus.onPeerState,
    onCallEnded: handleCallEnded,
    wsTicket: auth.wsTicket,
  };

  useEffect(() => {
    setChatMessages([]);
    setChatDraft("");
    setPartnerTyping(false);
  }, [callId]);

  useEffect(() => {
    if (!callId || !auth.accessToken) {
      return;
    }
    initialLevelsRef.current = null;
    setMediaBootstrapReady(false);
    setMediaBootstrapFailed(false);
    void (async () => {
      try {
        const snap = await api.getCallMediaState(auth.accessToken!, callId);
        applyServerMediaState(snap);
        initialLevelsRef.current = { out: snap.effective_out, in: snap.effective_in };
        setMediaBootstrapReady(true);
      } catch {
        setMediaBootstrapFailed(true);
        setError("Could not load call media state");
      }
    })();
  }, [callId, auth.accessToken, applyServerMediaState]);

  useEffect(() => {
    if (!callId || !auth.accessToken || !state?.roomId || !profile?.user_id || !mediaBootstrapReady || !initialLevelsRef.current) {
      return;
    }
    const lv = initialLevelsRef.current;
    const conn = new CallConnection({
      accessToken: auth.accessToken,
      callId,
      wsTicket: () => connHandlers.current.wsTicket(),
      roomId: state.roomId,
      peerId: state.peerId,
      userId: profile.user_id,
      partnerUserId: state.partnerUserId,
      initialEffectiveOut: lv.out,
      initialEffectiveIn: lv.in,
      onConnected: () => {
        setConnected(true);
        setReconnecting(false);
        api.reportConnected(auth.accessToken!, callId).catch(() => {});
      },
      onPath: () => {},
      onError: (m) => setError(m),
      onServerMediaState: (st) => {
        connHandlers.current.applyServerMediaState(serverMediaToCallState(st));
      },
      onProposalReceived: (p) => connHandlers.current.onProposalReceived(p),
      onProposalResolved: (p) => connHandlers.current.onProposalResolved(p),
      onPeerState: (p) => connHandlers.current.onPeerState(p),
      onCallEnded: (p) => connHandlers.current.onCallEnded(p),
      onChatMessage: (m) => {
        setChatMessages((prev) =>
          prev.some((x) => x.id === m.id) ? prev : [...prev, { id: m.id, body: m.body, mine: false }],
        );
        setPartnerTyping(false);
      },
      onPartnerTyping: setPartnerTyping,
      onLinkHealth: (local, remote) => {
        setYouLinkHealth(local);
        setThemLinkHealth(remote);
      },
      onRemoteStream: setRemoteStream,
    });
    connRef.current = conn;
    conn.start(localVideo.current, remoteVideo.current).catch((e) => {
      setError(e instanceof Error ? e.message : String(e));
    });
    const bind = () => conn.bindElements(localVideo.current, remoteVideo.current);
    const id = window.setTimeout(bind, 0);
    return () => {
      window.clearTimeout(id);
      conn.hangup();
      connRef.current = null;
      setRemoteStream(null);
    };
  }, [callId, auth.accessToken, state?.roomId, state?.peerId, state?.partnerUserId, profile?.user_id, mediaBootstrapReady]);

  useEffect(() => {
    if (!callId || !auth.accessToken || partnerStatus.state.status === "ended") {
      return;
    }
    const id = setInterval(() => {
      api
        .getCallState(auth.accessToken!, callId)
        .then((st) => {
          if (st.state === "ended" || st.state === "closed") {
            setConnected(false);
            connRef.current?.hangup();
            partnerStatus.onCallEnded(callEndedFromLikeWindowIso(st.like_window_ends_at));
            void api.leaveQueue(auth.accessToken!).catch(() => {});
          }
        })
        .catch(() => {});
    }, 2000);
    return () => clearInterval(id);
  }, [callId, auth.accessToken, partnerStatus.state.status, partnerStatus.onCallEnded]);

  useEffect(() => {
    if (escalation.pending?.level) {
      lastProposalLevelRef.current = escalation.pending.level >= 3 ? 3 : 2;
    }
  }, [escalation.pending]);

  useEffect(() => {
    const r = escalation.lastResolved;
    if (!r) {
      return;
    }
    if (r.outcome === ProposalOutcome.ACCEPTED) {
      setResolvedBanner({
        kind: "resolved",
        accepted: true,
        level: lastProposalLevelRef.current,
      });
    } else if (r.outcome === ProposalOutcome.DECLINED) {
      setResolvedBanner({
        kind: "resolved",
        accepted: false,
        level: lastProposalLevelRef.current,
      });
    } else {
      return;
    }
    const t = window.setTimeout(() => setResolvedBanner({ kind: "idle" }), 4500);
    return () => window.clearTimeout(t);
  }, [escalation.lastResolved]);

  const effOut = mediaState?.effective_out ?? 1;
  const effIn = mediaState?.effective_in ?? 1;
  const modeMe = intToLevel(effOut);
  const modeThem = intToLevel(effIn);

  const escalationUi = useMemo((): EscalationUiState => {
    if (escalation.pending) {
      const level = (escalation.pending.level >= 3 ? 3 : 2) as 2 | 3;
      const incoming =
        escalation.pending.proposerUserId &&
        profile?.user_id &&
        escalation.pending.proposerUserId !== profile.user_id;
      if (incoming) {
        return { kind: "incoming", proposalId: escalation.pending.proposalId, level };
      }
      return { kind: "outgoing", level };
    }
    if (resolvedBanner.kind === "resolved") {
      return resolvedBanner;
    }
    return { kind: "idle" };
  }, [escalation.pending, profile?.user_id, resolvedBanner]);

  const outgoingLevel = useMemo((): 2 | 3 | null => {
    if (!escalation.pending) {
      return null;
    }
    const incoming =
      escalation.pending.proposerUserId &&
      profile?.user_id &&
      escalation.pending.proposerUserId !== profile.user_id;
    if (incoming) {
      return null;
    }
    return escalation.pending.level >= 3 ? 3 : 2;
  }, [escalation.pending, profile?.user_id]);

  const canPropose = useMemo(
    () => ({
      2: {
        allowed: escalation.canPropose?.["2"]?.allowed ?? false,
        reasonCode: escalation.canPropose?.["2"]?.reason_code,
      },
      3: {
        allowed: escalation.canPropose?.["3"]?.allowed ?? false,
        reasonCode: escalation.canPropose?.["3"]?.reason_code,
      },
    }),
    [escalation.canPropose],
  );

  const youHealth = useMemo((): ConnectionHealth => {
    if (mediaBootstrapFailed) {
      return "offline";
    }
    return youLinkHealth;
  }, [mediaBootstrapFailed, youLinkHealth]);

  const themHealth = useMemo((): ConnectionHealth => {
    if (partnerStatus.state.status === "ended") {
      return "offline";
    }
    if (partnerStatus.state.status === "reconnecting") {
      return "reconnecting";
    }
    return themLinkHealth;
  }, [partnerStatus.state.status, themLinkHealth]);

  useEffect(() => {
    const you = youHealth;
    const them = themHealth;
    const prev = prevLink.current;
    const becameBad =
      (prev.you === "good" && you !== "good") || (prev.them === "good" && them !== "good");
    prevLink.current = { you, them };
    if (!becameBad) {
      return;
    }
    const now = Date.now();
    if (now - linkBeepAt.current < 8000) {
      return;
    }
    linkBeepAt.current = now;
    sfx.connectionDrop();
  }, [youHealth, themHealth]);

  const partner = useMemo((): PartnerState => {
    if (partnerStatus.state.status === "reconnecting") {
      return {
        status: "reconnecting",
        graceEndsAt: partnerStatus.state.graceEndsAt,
      };
    }
    if (partnerStatus.state.status === "ended") {
      return {
        status: "ended",
        likeWindowEndsAt: partnerStatus.state.likeWindowEndsAt,
      };
    }
    return { status: "connected" };
  }, [partnerStatus.state]);

  const leaveToQueue = async (opts: { pass?: boolean } = {}) => {
    if (!auth.accessToken || !callId) {
      return;
    }
    connRef.current?.hangup();
    try {
      if (opts.pass) {
        await api.submitDecision(auth.accessToken, callId, "pass", `pass-in-call:${callId}`);
      }
      session.setLikeWindowCallId(null);
      await api.leaveQueue(auth.accessToken);
      await session.refreshQueue();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      return;
    }
    navigate("/queue", { replace: true });
  };

  const confirmEndCall = async () => {
    if (!auth.accessToken || !callId || partnerStatus.state.status === "ended") {
      setEndConfirmOpen(false);
      return;
    }
    setEndConfirmOpen(false);
    try {
      const res = await api.endCall(auth.accessToken, callId);
      connRef.current?.hangup();
      setConnected(false);
      partnerStatus.onCallEnded(callEndedFromLikeWindowIso(res.like_window_ends_at));
      void api.leaveQueue(auth.accessToken).catch(() => {});
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  };

  const requestEndCall = () => {
    if (partnerStatus.state.status === "ended") {
      return;
    }
    setEndConfirmOpen(true);
  };

  const reconnect = async () => {
    if (!auth.accessToken || !callId || reconnecting || !state) {
      return;
    }
    setReconnecting(true);
    try {
      const snap = await api.getCallMediaState(auth.accessToken, callId);
      applyServerMediaState(snap);
      const { token } = await api.mintResumeToken(auth.accessToken, callId);
      connRef.current?.hangup();
      const conn = new CallConnection({
        accessToken: auth.accessToken,
        callId,
        wsTicket: auth.wsTicket,
        roomId: state.roomId,
        peerId: state.peerId,
        userId: profile!.user_id,
        partnerUserId: state.partnerUserId,
        initialEffectiveOut: snap.effective_out,
        initialEffectiveIn: snap.effective_in,
        resumeToken: token,
        onConnected: () => {
          setConnected(true);
          setReconnecting(false);
        },
        onPath: () => {},
        onError: (m) => setError(m),
        onServerMediaState: (st) => {
          applyServerMediaState(serverMediaToCallState(st));
        },
        onProposalReceived: escalation.onProposalReceived,
        onProposalResolved: escalation.onProposalResolved,
        onPeerState: partnerStatus.onPeerState,
        onCallEnded: handleCallEnded,
        onChatMessage: (m) => {
          setChatMessages((prev) =>
            prev.some((x) => x.id === m.id) ? prev : [...prev, { id: m.id, body: m.body, mine: false }],
          );
          setPartnerTyping(false);
        },
        onPartnerTyping: setPartnerTyping,
        onLinkHealth: (local, remote) => {
          setYouLinkHealth(local);
          setThemLinkHealth(remote);
        },
        onRemoteStream: setRemoteStream,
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
    const resp = await api.submitDecision(auth.accessToken, callId, "like", `like-in-call:${callId}`);
    setLiked(true);
    if (!resp.mutual_like) {
      return;
    }
    sfx.mutualLike();
    toast("You both liked. Chat is open");
    if (partnerStatus.state.status !== "ended") {
      return;
    }
    for (let i = 0; i < 12; i++) {
      const { threads } = await api.listChatThreads(auth.accessToken);
      const t = threads.find((x) => x.call_id === callId);
      if (t) {
        navigate(`/chat/${t.thread_id}`, { replace: true });
        return;
      }
      await new Promise((r) => setTimeout(r, 400));
    }
    navigate("/chat", { replace: true });
  };

  const mediaError = mediaFetchError ?? (mediaBootstrapFailed ? "Could not load call media state" : null);

  if (!state?.roomId) {
    return (
      <Shell>
        <p className="text-muted-foreground">Return to the queue to start a call.</p>
        <Button onClick={() => navigate("/queue")}>Back</Button>
      </Shell>
    );
  }

  if (!mediaBootstrapReady && !mediaFetchError && !mediaBootstrapFailed) {
    return (
      <Shell className="gap-6" fullBleed>
        <PageSkeleton variant="call" label="Loading call" />
      </Shell>
    );
  }

  return (
    <div className="relative min-h-dvh bg-background">
      <MeetingRoom
        stageThem={{
          who: "them",
          level: modeThem,
          health: themHealth,
          videoRef: remoteVideo,
          stream: remoteStream,
          seed: callId ? `${callId}-them` : "them",
        }}
        stageYou={{
          who: "you",
          level: modeMe,
          health: youHealth,
          videoRef: localVideo,
          seed: callId ? `${callId}-you` : "you",
        }}
        controls={{
          connected,
          reconnecting,
          liked,
          modeMe,
          modeThem,
          canPropose,
          escalation: escalationUi,
          onPropose: (level) => escalation.propose(EscalationKind.BOTH, level),
          onCancelProposal: () => {
            if (escalation.pending) {
              escalation.cancel(escalation.pending.proposalId);
            }
          },
          onRespond: escalation.respond,
          onLowerToText: () => escalation.lower(LowerDirection.SEND, 1),
          onLike: () => void like(),
          onLeave: requestEndCall,
          onOpenLevelSheet: () => setLevelOpen(true),
        }}
        partner={partner}
        mediaError={error ?? mediaError}
        onRetry={mediaBootstrapFailed || error ? () => void reconnect() : undefined}
        onBackToLobby={() => {
          if (partnerStatus.state.status === "ended" && partnerStatus.state.likeWindowEndsAt) {
            void leaveToQueue({ pass: true });
            return;
          }
          void leaveToQueue();
        }}
        onLeaveFromOverlay={requestEndCall}
        onLikeFromOverlay={() => void like()}
        safety={{
          open: safetyOpen,
          onOpenChange: setSafetyOpen,
          partnerUserId: state.partnerUserId,
          onDone: () => void leaveToQueue({ pass: true }),
        }}
        levelSheet={{
          open: levelOpen,
          onOpenChange: setLevelOpen,
          modeMe,
          reconnecting,
          canPropose,
          outgoingLevel,
          onPropose: (level) => {
            escalation.propose(EscalationKind.BOTH, level);
          },
          onCancelProposal: () => {
            if (escalation.pending) {
              escalation.cancel(escalation.pending.proposalId);
            }
          },
          onLower: (level: 1 | 2) => escalation.lower(LowerDirection.SEND, level),
        }}
        chat={{
          messages: chatMessages,
          partnerTyping,
          draft: chatDraft,
          connected,
          onDraftChange: (value) => {
            setChatDraft(value);
            connRef.current?.setTyping(value.trim().length > 0);
            if (typingIdleRef.current) {
              window.clearTimeout(typingIdleRef.current);
            }
            typingIdleRef.current = window.setTimeout(() => connRef.current?.setTyping(false), 1800);
          },
          onSend: (body) => {
            const id = connRef.current?.sendChat(body);
            if (!id) {
              return;
            }
            setChatDraft("");
            connRef.current?.setTyping(false);
            setChatMessages((prev) => [...prev, { id, body, mine: true }]);
          },
        }}
      />
      <EndCallConfirm
        open={endConfirmOpen}
        onOpenChange={setEndConfirmOpen}
        onConfirm={() => void confirmEndCall()}
      />
    </div>
  );
}
