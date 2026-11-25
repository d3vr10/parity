import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useLocation, useNavigate, useParams } from "react-router-dom";
import { api, type CallStateResponse } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { CallConnection, remoteCameraOff, remoteMicMuted } from "../lib/webrtc-call";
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
import { stationToast } from "../lib/station-toast";
import { create } from "@bufbuild/protobuf";
import { TimestampSchema } from "@bufbuild/protobuf/wkt";
import {
  cachePartnerLabel,
  parseMediaPermissionDenied,
  readCachedPartnerLabel,
  type MediaPermissionKind,
} from "../lib/call-partner-label";
import { protobufTimestampToDate } from "../lib/protobuf-time";
import { readCallRoute } from "../lib/call-route-cache";

type CallLocationState = {
  roomId: string;
  peerId: string;
  partnerUserId: string;
  proposalId?: string;
  partnerLabel?: string;
};

function intToLevel(n: number): Level {
  return n >= 3 ? "full" : n >= 2 ? "voice" : "text";
}

function snapshotRemoteStream(stream: MediaStream | null): MediaStream | null {
  if (!stream) {
    return null;
  }
  return new MediaStream(stream.getTracks());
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

async function pollPostCallResolution(
  token: string,
  callId: string,
  maxTries = 30,
): Promise<CallStateResponse | null> {
  for (let i = 0; i < maxTries; i++) {
    const st = await api.getCallState(token, callId);
    if (st.resolution === "mutual" || st.resolution === "no_mutual" || st.state === "closed") {
      return st;
    }
    await new Promise((r) => setTimeout(r, 400));
  }
  return null;
}

export function CallPage() {
  const { callId } = useParams<{ callId: string }>();
  const location = useLocation();
  const locationState = location.state as CallLocationState | null;
  const callRoute = useMemo((): CallLocationState | null => {
    if (locationState?.roomId && locationState.peerId && locationState.partnerUserId) {
      return locationState;
    }
    if (callId) {
      return readCallRoute(callId);
    }
    return null;
  }, [callId, locationState]);
  const auth = useAuth();
  const session = useSession();
  const navigate = useNavigate();
  const localVideo = useRef<HTMLVideoElement>(null);
  const remoteVideo = useRef<HTMLVideoElement>(null);
  const [remoteStream, setRemoteStream] = useState<MediaStream | null>(null);
  const [localStream, setLocalStream] = useState<MediaStream | null>(null);
  const [mediaLinkReady, setMediaLinkReady] = useState(false);
  const connRef = useRef<CallConnection | null>(null);
  const initialLevelsRef = useRef<{ out: number; in: number } | null>(null);
  const lastProposalLevelRef = useRef<2 | 3>(2);
  const mutualNavStarted = useRef(false);

  const [mediaBootstrapReady, setMediaBootstrapReady] = useState(false);
  const [mediaBootstrapFailed, setMediaBootstrapFailed] = useState(false);
  const [connected, setConnected] = useState(false);
  const [earlyLiked, setEarlyLiked] = useState(false);
  const [postCallLiked, setPostCallLiked] = useState(false);
  const [micMuted, setMicMuted] = useState(false);
  const [cameraOff, setCameraOff] = useState(false);
  const [themCameraOff, setThemCameraOff] = useState(false);
  const [themMuted, setThemMuted] = useState(false);
  const [mutualLike, setMutualLike] = useState(false);
  const [crewResolution, setCrewResolution] = useState<CallStateResponse["resolution"]>("");
  const [partnerLabel, setPartnerLabel] = useState("Match");
  const [mediaPermissionDenied, setMediaPermissionDenied] = useState<MediaPermissionKind | null>(null);
  const [callLifecycle, setCallLifecycle] = useState<CallStateResponse["state"]>("pending");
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
  const callExitedRef = useRef(false);

  const likeWindowActive = useCallback((payload: ServerCallEnded) => {
    const ends = protobufTimestampToDate(payload.likeWindowEndsAt);
    return ends != null && ends.getTime() > Date.now();
  }, []);

  const hangupAndRefreshQueue = useCallback(async () => {
    connRef.current?.hangup();
    if (auth.accessToken) {
      void api.leaveQueue(auth.accessToken).catch(() => {});
    }
    await session.refreshQueue().catch(() => {});
  }, [auth.accessToken, session]);

  const navigateToQueueAfterCall = useCallback(async () => {
    if (callExitedRef.current) {
      navigate("/queue", { replace: true });
      return;
    }
    callExitedRef.current = true;
    session.setLikeWindowCallId(null);
    await hangupAndRefreshQueue();
    navigate("/queue", { replace: true });
  }, [hangupAndRefreshQueue, navigate, session]);

  const applyCallStateFromServer = useCallback((st: CallStateResponse) => {
    setCallLifecycle(st.state);
    const yours = (st.your_decision as "" | "like" | "pass") || "";
    setEarlyLiked(Boolean(st.early_like));
    setPostCallLiked(yours === "like");
    setCrewResolution(st.resolution ?? "");
    const channelOpen = st.state === "active" || st.state === "pending";
    if (st.resolution === "mutual" && !channelOpen) {
      setMutualLike(true);
    } else if (channelOpen || st.resolution !== "mutual") {
      if (st.resolution !== "mutual") {
        setMutualLike(false);
      }
    }
  }, []);

  const beginPostCallLikeWindow = useCallback(async () => {
    if (callExitedRef.current) {
      return;
    }
    callExitedRef.current = true;
    session.setLikeWindowCallId(null);
    setConnected(false);
    await hangupAndRefreshQueue();
  }, [hangupAndRefreshQueue, session]);

  const finishCallAfterEnd = useCallback(
    (payload?: ServerCallEnded) => {
      if (callExitedRef.current) {
        return;
      }
      if (payload && likeWindowActive(payload)) {
        void beginPostCallLikeWindow();
        return;
      }
      void navigateToQueueAfterCall();
    },
    [beginPostCallLikeWindow, likeWindowActive, navigateToQueueAfterCall],
  );

  const goToMutualChat = useCallback(async () => {
    if (!auth.accessToken || !callId) {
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
  }, [auth.accessToken, callId, navigate]);
  const { state: mediaState, error: mediaFetchError, applyServerMediaState } = useCallMediaState(
    auth.accessToken ?? undefined,
    callId,
  );

  const sendLevelRef = useRef<Level>("text");
  sendLevelRef.current = intToLevel(mediaState?.effective_out ?? 1);

  const applyConnError = useCallback((raw: unknown) => {
    const message =
      raw instanceof DOMException
        ? `${raw.name}: ${raw.message}`
        : raw instanceof Error
          ? raw.message
          : String(raw);
    const denied = parseMediaPermissionDenied(message, sendLevelRef.current);
    if (denied) {
      setMediaPermissionDenied(denied);
      setError(null);
      return;
    }
    setMediaPermissionDenied(null);
    setError(message);
  }, []);

  const escalation = useCallEscalation(connRef, mediaState);
  const partnerStatus = useCallPartnerStatus();

  const handleCallEnded = useCallback(
    (payload: ServerCallEnded) => {
      partnerStatus.onCallEnded(payload);
      setConnected(false);
      finishCallAfterEnd(payload);
    },
    [finishCallAfterEnd, partnerStatus.onCallEnded],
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
    setConnected(false);
    setLocalStream(null);
    setMediaLinkReady(false);
    setEarlyLiked(false);
    setPostCallLiked(false);
    setMicMuted(false);
    setCameraOff(false);
    setMutualLike(false);
    setCrewResolution("");
    setCallLifecycle("pending");
    setMediaBootstrapReady(false);
    setMediaBootstrapFailed(false);
    setMediaPermissionDenied(null);
    mutualNavStarted.current = false;
    callExitedRef.current = false;
  }, [callId]);

  const applyPartnerLabel = useCallback(
    (label?: string) => {
      const trimmed = label?.trim();
      if (!trimmed || trimmed === "Someone") {
        return;
      }
      setPartnerLabel(trimmed);
      if (callId) {
        cachePartnerLabel(callId, trimmed);
      }
    },
    [callId],
  );

  useEffect(() => {
    if (callRoute?.partnerLabel) {
      applyPartnerLabel(callRoute.partnerLabel);
      return;
    }
    if (callId) {
      const cached = readCachedPartnerLabel(callId);
      if (cached) {
        setPartnerLabel(cached);
      }
    }
  }, [applyPartnerLabel, callId, callRoute?.partnerLabel]);

  useEffect(() => {
    if (!callId || !auth.accessToken) {
      return;
    }
    initialLevelsRef.current = null;
    setMediaBootstrapReady(false);
    setMediaBootstrapFailed(false);
    void (async () => {
      try {
        const [snap, callSt] = await Promise.all([
          api.getCallMediaState(auth.accessToken!, callId),
          api.getCallState(auth.accessToken!, callId),
        ]);
        applyServerMediaState(snap);
        applyCallStateFromServer(callSt);
        initialLevelsRef.current = { out: snap.effective_out, in: snap.effective_in };
        setMediaBootstrapReady(true);
      } catch {
        setMediaBootstrapFailed(true);
        setError("Could not load call media state");
      }
    })();
  }, [callId, auth.accessToken, applyServerMediaState, applyCallStateFromServer]);

  useEffect(() => {
    if (!callId || !auth.accessToken || !callRoute?.roomId || !profile?.user_id || !mediaBootstrapReady || !initialLevelsRef.current) {
      return;
    }
    const lv = initialLevelsRef.current;
    const conn = new CallConnection({
      accessToken: auth.accessToken,
      callId,
      wsTicket: () => connHandlers.current.wsTicket(),
      roomId: callRoute.roomId,
      peerId: callRoute.peerId,
      userId: profile.user_id,
      partnerUserId: callRoute.partnerUserId,
      initialEffectiveOut: lv.out,
      initialEffectiveIn: lv.in,
      onConnected: () => {
        setConnected(true);
        setReconnecting(false);
        api.reportConnected(auth.accessToken!, callId).catch(() => {});
      },
      onPath: () => {},
      onError: (m) => applyConnError(m),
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
        onRemoteStream: (s) => setRemoteStream(snapshotRemoteStream(s)),
        onRemoteMedia: ({ cameraOff: remoteCam, muted: remoteMic }) => {
          setThemCameraOff(remoteCam);
          setThemMuted(remoteMic);
        },
        onMediaLinkReady: () => setMediaLinkReady(true),
        onLocalStream: setLocalStream,
      });
    connRef.current = conn;
    conn
      .start(localVideo.current, remoteVideo.current)
      .then(() => {
        conn.setMicMuted(micMuted);
        conn.setCameraOff(cameraOff);
      })
      .catch((e) => applyConnError(e));
    const bind = () => conn.bindElements(localVideo.current, remoteVideo.current);
    const id = window.setTimeout(bind, 0);
    return () => {
      window.clearTimeout(id);
      conn.hangup();
      connRef.current = null;
      setRemoteStream(null);
      setThemCameraOff(false);
      setThemMuted(false);
    };
  }, [
    applyConnError,
    callId,
    auth.accessToken,
    callRoute?.roomId,
    callRoute?.peerId,
    callRoute?.partnerUserId,
    profile?.user_id,
    mediaBootstrapReady,
  ]);

  useEffect(() => {
    connRef.current?.setMicMuted(micMuted);
    connRef.current?.setCameraOff(cameraOff);
  }, [micMuted, cameraOff]);

  useEffect(() => {
    if (!remoteStream) {
      return;
    }
    const sync = () => {
      setThemCameraOff(remoteCameraOff(remoteStream));
      setThemMuted(remoteMicMuted(remoteStream));
    };
    sync();
    const tracks = remoteStream.getTracks();
    for (const t of tracks) {
      t.addEventListener("mute", sync);
      t.addEventListener("unmute", sync);
      t.addEventListener("ended", sync);
    }
    remoteStream.addEventListener("addtrack", sync);
    remoteStream.addEventListener("removetrack", sync);
    return () => {
      for (const t of tracks) {
        t.removeEventListener("mute", sync);
        t.removeEventListener("unmute", sync);
        t.removeEventListener("ended", sync);
      }
      remoteStream.removeEventListener("addtrack", sync);
      remoteStream.removeEventListener("removetrack", sync);
    };
  }, [remoteStream]);

  useEffect(() => {
    if (!callId || !auth.accessToken) {
      return;
    }
    const tick = () => {
      api
        .getCallState(auth.accessToken!, callId)
        .then((st) => {
          applyCallStateFromServer(st);
          const ended = st.state === "ended" || st.state === "closed";
          if (ended && !callExitedRef.current) {
            setConnected(false);
            const payload = callEndedFromLikeWindowIso(st.like_window_ends_at);
            if (partnerStatus.state.status !== "ended") {
              partnerStatus.onCallEnded(payload);
            }
            finishCallAfterEnd(payload);
          } else if (
            callExitedRef.current &&
            !mutualNavStarted.current &&
            (st.state === "closed" || st.resolution === "no_mutual")
          ) {
            void navigateToQueueAfterCall();
          }
        })
        .catch(() => {});
    };
    tick();
    const id = setInterval(tick, 2000);
    return () => clearInterval(id);
  }, [
    callId,
    auth.accessToken,
    partnerStatus.state.status,
    partnerStatus.onCallEnded,
    applyCallStateFromServer,
    finishCallAfterEnd,
    navigateToQueueAfterCall,
  ]);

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
    if (
      partnerStatus.state.status === "ended" ||
      callLifecycle === "ended" ||
      callLifecycle === "closed"
    ) {
      return "offline";
    }
    if (partnerStatus.state.status === "reconnecting") {
      return "reconnecting";
    }
    return themLinkHealth;
  }, [partnerStatus.state.status, callLifecycle, themLinkHealth]);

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

  const showMutualLikeScreen = useMemo(() => {
    if (!mutualLike) {
      return false;
    }
    // Full-screen mutual-like is only after the channel ends (station-call.html), not while still connected.
    if (partnerStatus.state.status === "ended") {
      return true;
    }
    return callLifecycle === "ended" || callLifecycle === "closed";
  }, [mutualLike, partnerStatus.state.status, callLifecycle]);

  const partner = useMemo((): PartnerState => {
    const channelOver =
      partnerStatus.state.status === "ended" ||
      callLifecycle === "ended" ||
      callLifecycle === "closed";
    if (channelOver) {
      return {
        status: "ended",
        likeWindowEndsAt: partnerStatus.state.likeWindowEndsAt,
      };
    }
    if (partnerStatus.state.status === "reconnecting") {
      return {
        status: "reconnecting",
        graceEndsAt: partnerStatus.state.graceEndsAt,
      };
    }
    return { status: "connected" };
  }, [partnerStatus.state, callLifecycle]);

  useEffect(() => {
    if (!auth.accessToken || !callRoute?.partnerUserId) {
      return;
    }
    let cancelled = false;
    void (async () => {
      try {
        const { threads } = await api.listChatThreads(auth.accessToken!);
        const fromThread = threads.find((t) => t.partner_user_id === callRoute.partnerUserId)?.partner_label;
        if (cancelled) {
          return;
        }
        if (fromThread) {
          applyPartnerLabel(fromThread);
          return;
        }
        const { contacts } = await api.listContacts(auth.accessToken!);
        const fromContact = contacts.find((c) => c.partner_user_id === callRoute.partnerUserId)?.partner_label;
        if (!cancelled && fromContact) {
          applyPartnerLabel(fromContact);
        }
      } catch {
        /* keep default label */
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [applyPartnerLabel, auth.accessToken, callRoute?.partnerUserId]);

  const leaveToQueue = async (opts: { pass?: boolean } = {}) => {
    if (!auth.accessToken || !callId) {
      navigate("/queue", { replace: true });
      return;
    }
    connRef.current?.hangup();
    try {
      if (opts.pass) {
        await api.submitDecision(auth.accessToken, callId, "pass", `pass-post-call:${callId}`).catch(() => {});
      }
      session.setLikeWindowCallId(null);
      await api.leaveQueue(auth.accessToken).catch(() => {});
      await session.refreshQueue().catch(() => {});
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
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
      setConnected(false);
      const payload = callEndedFromLikeWindowIso(res.like_window_ends_at);
      partnerStatus.onCallEnded(payload);
      finishCallAfterEnd(payload);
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
    if (!auth.accessToken || !callId || reconnecting || !callRoute) {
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
        roomId: callRoute.roomId,
        peerId: callRoute.peerId,
        userId: profile!.user_id,
        partnerUserId: callRoute.partnerUserId,
        initialEffectiveOut: snap.effective_out,
        initialEffectiveIn: snap.effective_in,
        resumeToken: token,
        onConnected: () => {
          setConnected(true);
          setReconnecting(false);
        },
        onPath: () => {},
        onError: (m) => applyConnError(m),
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
        onRemoteStream: (s) => setRemoteStream(snapshotRemoteStream(s)),
        onRemoteMedia: ({ cameraOff: remoteCam, muted: remoteMic }) => {
          setThemCameraOff(remoteCam);
          setThemMuted(remoteMic);
        },
        onMediaLinkReady: () => setMediaLinkReady(true),
        onLocalStream: setLocalStream,
      });
      connRef.current = conn;
      await conn.start(localVideo.current, remoteVideo.current);
      conn.setMicMuted(micMuted);
      conn.setCameraOff(cameraOff);
    } catch (e) {
      applyConnError(e);
      setReconnecting(false);
    }
  };

  const inCallChannel =
    callLifecycle !== "ended" &&
    callLifecycle !== "closed" &&
    (callLifecycle === "active" || callLifecycle === "pending" || callLifecycle === "unspecified");

  const linkUiReady = connected || mediaLinkReady;

  const like = async () => {
    if (!auth.accessToken || !callId) {
      return;
    }
    if (!inCallChannel && postCallLiked) {
      return;
    }
    try {
      if (inCallChannel) {
        const next = !earlyLiked;
        const resp = await api.setEarlyLike(auth.accessToken, callId, next);
        setEarlyLiked(resp.early_like);
        return;
      }
      const resp = await api.submitDecision(auth.accessToken, callId, "like", `like-post-call:${callId}`);
      setPostCallLiked(true);
      if (!resp.recorded) {
        return;
      }
      const resolved = await pollPostCallResolution(auth.accessToken, callId);
      applyCallStateFromServer(resolved ?? (await api.getCallState(auth.accessToken, callId)));
      if (resolved?.resolution === "no_mutual" || resolved?.state === "closed") {
        void navigateToQueueAfterCall();
      }
    } catch (e) {
      let msg = e instanceof Error ? e.message : String(e);
      if (/SetEarlyLike during the call/i.test(msg)) {
        msg = "Use the heart control during the call.";
      }
      setError(msg);
      stationToast.error(msg || "Could not save like");
    }
  };

  const mediaError = mediaFetchError ?? (mediaBootstrapFailed ? "Could not load call media state" : null);

  if (!callRoute?.roomId) {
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
    <div className="relative min-h-0 flex-1 overflow-visible" style={{ background: "var(--abyss)" }}>
      <MeetingRoom
        partnerLabel={partnerLabel}
        showConnecting={
          mediaBootstrapReady &&
          !linkUiReady &&
          callLifecycle !== "ended" &&
          callLifecycle !== "closed" &&
          (callLifecycle === "active" ||
            callLifecycle === "pending" ||
            callLifecycle === "unspecified") &&
          partner.status === "connected"
        }
        mutualLike={showMutualLikeScreen}
        onOpenMutualChat={() => {
          mutualNavStarted.current = true;
          void goToMutualChat();
        }}
        onBackFromMutual={() => void leaveToQueue()}
        crewResolution={crewResolution}
        postCallLiked={postCallLiked}
        earlyPreLike={earlyLiked}
        mediaPermissionDenied={mediaPermissionDenied}
        onRetryMediaPermission={() => {
          setMediaPermissionDenied(null);
          void reconnect();
        }}
        onContinueInText={() => {
          setMediaPermissionDenied(null);
          escalation.lower(LowerDirection.SEND, 1);
          stationToast.info("Continuing in Text");
        }}
        stageThem={{
          who: "them",
          level: modeThem,
          health: themHealth,
          videoRef: remoteVideo,
          stream: remoteStream,
          seed: callId ? `${callId}-them` : "them",
          cameraOff: Boolean(remoteStream) && themCameraOff,
          muted: themMuted,
        }}
        stageYou={{
          who: "you",
          level: modeMe,
          health: youHealth,
          videoRef: localVideo,
          stream: modeMe === "full" && !cameraOff ? localStream : null,
          seed: callId ? `${callId}-you` : "you",
          muted: micMuted,
          cameraOff,
        }}
        controls={{
          connected,
          reconnecting,
          liked: earlyLiked,
          modeMe,
          modeThem,
          canPropose,
          escalation: escalationUi,
          micMuted,
          cameraOff,
          onToggleMic: () => {
            const next = !micMuted;
            setMicMuted(next);
            connRef.current?.setMicMuted(next);
          },
          onToggleCamera: () => {
            const next = !cameraOff;
            setCameraOff(next);
            connRef.current?.setCameraOff(next);
          },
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
        mediaError={mediaPermissionDenied ? null : error ?? mediaError}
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
          partnerUserId: callRoute.partnerUserId,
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
