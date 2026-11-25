import { FormEvent, useCallback, useEffect, useRef, useState } from "react";
import {
  ArchiveIcon,
  ArrowLeftIcon,
  BanIcon,
  EllipsisIcon,
  PhoneIcon,
  PinIcon,
  SendIcon,
  Trash2Icon,
  VideoIcon,
  VolumeXIcon,
} from "lucide-react";
import { api, type ChatMessage, type ChatThread } from "../../api/client";
import { useAuth } from "../../AuthContext";
import { useChatRealtime } from "../../ChatRealtimeContext";
import { useSession } from "../../SessionContext";
import { useVisiblePolling } from "../../lib/use-visible-polling";
import { useTypingSignals } from "../../lib/use-typing-signals";
import {
  markChatQuiet,
  playTypingStartCue,
  startTypingDots,
  stopTypingDots,
  typingSoundAllowed,
} from "../../lib/typing-cue";
import { ChatReceiptTicks } from "../chat-receipt-ticks";
import { setVisibleChatThread } from "../../lib/chat-visible-thread";
import { usePendingVisual } from "../../lib/use-pending-visual";
import { PageSkeleton } from "../parity";
import { SafetyMenu } from "../safety-menu";
import { VesperFace } from "../vesper/vesper-face";
import { cn } from "../../lib/utils";
import { stationToast } from "../../lib/station-toast";

const TYPING_HIDE_MS = 3000;
const POLL_LIVE_VISIBLE_MS = 15000;
const POLL_FALLBACK_VISIBLE_MS = 600;
const POLL_HIDDEN_MS = 5000;

function messageKey(m: Pick<ChatMessage, "sender_user_id" | "body">) {
  return `${m.sender_user_id}:${m.body}`;
}

function upsertMessage(list: ChatMessage[], msg: ChatMessage): ChatMessage[] {
  if (list.some((m) => m.id === msg.id)) {
    return list;
  }
  return [...list, msg];
}

function formatClock(iso?: string): string {
  if (!iso) {
    return "";
  }
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) {
    return "";
  }
  return `${d.getHours()}:${String(d.getMinutes()).padStart(2, "0")}`;
}

export function CrewConversation({
  threadId,
  thread,
  onBack,
  onThreadPatch,
  onRemoveContact,
  onRemoved,
}: {
  threadId: string;
  thread: ChatThread | null;
  onBack: () => void;
  onThreadPatch: (threadId: string, patch: Partial<ChatThread>) => void;
  onRemoveContact?: (trigger: HTMLElement) => void;
  onRemoved: () => void;
}) {
  const auth = useAuth();
  const session = useSession();
  const chatRt = useChatRealtime();
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [messagesLoading, setMessagesLoading] = useState(true);
  const showMessageSkeleton = usePendingVisual(messagesLoading);
  const [pending, setPending] = useState<ChatMessage[]>([]);
  const [body, setBody] = useState("");
  const [sending, setSending] = useState(false);
  const [blocked, setBlocked] = useState(false);
  const [partnerTyping, setPartnerTyping] = useState(false);
  const [wsLive, setWsLive] = useState(() => chatRt.isConnected());
  const [actionBusy, setActionBusy] = useState(false);
  const [popOpen, setPopOpen] = useState(false);
  const [safetyOpen, setSafetyOpen] = useState(false);
  const typingHideRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const typingBubbleRef = useRef<HTMLDivElement>(null);
  const wasPartnerTyping = useRef(false);
  const bottomRef = useRef<HTMLDivElement>(null);
  const popRef = useRef<HTMLDivElement>(null);

  const partnerUserId = thread?.partner_user_id ?? "";
  const partnerLabel = thread?.partner_label ?? "Someone";
  const pinned = Boolean(thread?.pinned);
  const muted = Boolean(thread?.muted);
  const archived = Boolean(thread?.archived);

  useEffect(() => {
    const id = setInterval(() => setWsLive(chatRt.isConnected()), 400);
    return () => clearInterval(id);
  }, [chatRt]);

  useEffect(() => {
    setVisibleChatThread(threadId);
    return () => setVisibleChatThread(null);
  }, [threadId]);

  useEffect(() => {
    return chatRt.subscribe(threadId, (evt) => {
      const msg = evt.message;
      setMessages((prev) => upsertMessage(prev, msg));
      setPending((p) => p.filter((m) => messageKey(m) !== messageKey(msg)));
      setPartnerTyping(false);
      markChatQuiet();
      if (typingBubbleRef.current) {
        stopTypingDots(typingBubbleRef.current);
      }
    });
  }, [threadId, chatRt]);

  useEffect(() => {
    return chatRt.subscribeReceipts(threadId, (evt) => {
      const delivered = new Set(evt.delivered_ids ?? []);
      const read = new Set(evt.read_ids ?? []);
      if (delivered.size === 0 && read.size === 0) {
        return;
      }
      const now = new Date().toISOString();
      setMessages((prev) =>
        prev.map((m) => {
          if (read.has(m.id)) {
            return { ...m, delivered_at: m.delivered_at ?? now, read_at: m.read_at ?? now };
          }
          if (delivered.has(m.id)) {
            return { ...m, delivered_at: m.delivered_at ?? now };
          }
          return m;
        }),
      );
    });
  }, [threadId, chatRt]);

  useEffect(() => {
    if (!auth.accessToken) {
      return;
    }
    const ackRead = () => {
      if (document.visibilityState !== "visible") {
        return;
      }
      void api.ackChatReceipts(auth.accessToken!, threadId, { delivered: true, read: true }).catch(() => {});
    };
    ackRead();
    document.addEventListener("visibilitychange", ackRead);
    return () => document.removeEventListener("visibilitychange", ackRead);
  }, [auth.accessToken, threadId, messages.length]);

  useEffect(() => {
    const me = session.profile?.user_id;
    return chatRt.subscribeTyping(threadId, (evt) => {
      if (me && evt.user_id === me) {
        return;
      }
      if (typingHideRef.current) {
        clearTimeout(typingHideRef.current);
      }
      if (evt.typing) {
        setPartnerTyping(true);
        typingHideRef.current = setTimeout(() => {
          setPartnerTyping(false);
          if (typingBubbleRef.current) {
            stopTypingDots(typingBubbleRef.current);
          }
        }, TYPING_HIDE_MS);
      } else {
        setPartnerTyping(false);
        if (typingBubbleRef.current) {
          stopTypingDots(typingBubbleRef.current);
        }
      }
    });
  }, [threadId, chatRt, session.profile?.user_id]);

  useEffect(() => {
    const bubble = typingBubbleRef.current;
    if (!partnerTyping) {
      wasPartnerTyping.current = false;
      if (bubble) {
        stopTypingDots(bubble);
      }
      return;
    }
    if (!bubble) {
      return;
    }
    startTypingDots(bubble);
    const risingEdge = !wasPartnerTyping.current;
    wasPartnerTyping.current = true;
    if (
      risingEdge &&
      typingSoundAllowed({ chatVisible: !document.hidden, composerHasText: body.trim().length > 0 })
    ) {
      playTypingStartCue();
    }
  }, [partnerTyping, body]);

  useTypingSignals(threadId, body, !blocked && !sending);

  useEffect(() => {
    setMessagesLoading(true);
    setMessages([]);
    setPending([]);
    setBlocked(false);
  }, [threadId]);

  useEffect(() => {
    if (!auth.accessToken) {
      return;
    }
    void api.openChat(auth.accessToken, threadId).catch(() => undefined);
  }, [auth.accessToken, threadId]);

  const load = useCallback(() => {
    if (!auth.accessToken) {
      return;
    }
    api
      .listChatMessages(auth.accessToken, threadId)
      .then((r) => {
        setMessages(r.messages);
        setPending((p) => {
          const seen = new Set(r.messages.map(messageKey));
          return p.filter((m) => !seen.has(messageKey(m)));
        });
      })
      .catch((e) => {
        if (String(e).includes("409") || /not allowed/i.test(String(e))) {
          setBlocked(true);
        }
      })
      .finally(() => setMessagesLoading(false));
  }, [auth.accessToken, threadId]);

  const pollVisible = wsLive ? POLL_LIVE_VISIBLE_MS : POLL_FALLBACK_VISIBLE_MS;
  useVisiblePolling(load, pollVisible, POLL_HIDDEN_MS, [auth.accessToken, threadId, wsLive]);

  const displayed = [...messages, ...pending];
  const me = session.profile?.user_id;

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [displayed.length, partnerTyping]);

  const runPatch = async (
    patch: Parameters<typeof api.patchChatState>[2],
    okMessage: string,
    onOk?: () => void,
  ) => {
    if (!auth.accessToken || actionBusy) {
      return;
    }
    setActionBusy(true);
    try {
      const next = await api.patchChatState(auth.accessToken, threadId, patch);
      onThreadPatch(threadId, {
        pinned: next.pinned,
        muted: next.muted,
        archived: next.archived,
      });
      stationToast.info(okMessage);
      onOk?.();
    } finally {
      setActionBusy(false);
      setPopOpen(false);
    }
  };

  const onSend = async (e: FormEvent) => {
    e.preventDefault();
    if (!auth.accessToken || !body.trim() || sending || blocked || !me) {
      return;
    }
    const text = body.trim();
    const tempId = `pending:${Date.now()}`;
    setPending((p) => [...p, { id: tempId, sender_user_id: me, body: text }]);
    markChatQuiet();
    setBody("");
    setSending(true);
    chatRt.sendTyping(threadId, false);
    try {
      const key = `msg:${threadId}:${Date.now()}`;
      await api.sendChatMessage(auth.accessToken, threadId, text, key);
      load();
    } catch (e) {
      setPending((p) => p.filter((m) => m.id !== tempId));
      setBody(text);
      if (/not allowed|409/i.test(String(e))) {
        setBlocked(true);
      }
    } finally {
      setSending(false);
    }
  };

  useEffect(() => {
    if (!popOpen) {
      return;
    }
    const close = (e: MouseEvent) => {
      if (!popRef.current?.contains(e.target as Node)) {
        setPopOpen(false);
      }
    };
    document.addEventListener("click", close);
    return () => document.removeEventListener("click", close);
  }, [popOpen]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        if (popOpen) {
          setPopOpen(false);
          return;
        }
        if (!e.target || !(e.target as HTMLElement).closest("input, textarea")) {
          onBack();
        }
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onBack, popOpen]);

  const subline = archived ? "Archived" : muted ? "Muted" : "Crew";

  return (
    <>
      <div className="convo-body">
        <div className="chead">
          <button type="button" className="icon-btn back" aria-label="Back to crew" onClick={onBack}>
            <ArrowLeftIcon className="ico" aria-hidden />
          </button>
          {partnerUserId ? (
            <VesperFace
              id={partnerUserId}
              name={partnerLabel}
              hasAvatar={thread?.has_avatar}
              avatarVersion={thread?.avatar_version}
              className="chead-face"
            />
          ) : null}
          <div className="who">
            <b>{partnerLabel}</b>
            <span>{subline}</span>
          </div>
          <button
            type="button"
            className="icon-btn"
            aria-label="Voice channel"
            onClick={() => stationToast.info("Open Meet to start a voice channel")}
          >
            <PhoneIcon className="ico" aria-hidden />
          </button>
          <button
            type="button"
            className="icon-btn"
            aria-label="Video channel"
            onClick={() => stationToast.info("Open Meet to start a video channel")}
          >
            <VideoIcon className="ico" aria-hidden />
          </button>
          <div className="menu" ref={popRef}>
            <button
              type="button"
              className="icon-btn"
              aria-label="More options"
              aria-haspopup="menu"
              aria-expanded={popOpen}
              disabled={blocked || !threadId}
              onClick={(e) => {
                e.stopPropagation();
                setPopOpen((v) => !v);
              }}
            >
              <EllipsisIcon className="ico" aria-hidden />
            </button>
            <div className={cn("pop", popOpen && "on")} role="menu">
              <button
                type="button"
                role="menuitem"
                className="pop-item"
                disabled={actionBusy}
                onClick={() => void runPatch({ pinned: !pinned }, pinned ? "Unpinned" : "Pinned")}
              >
                <PinIcon className="ico" aria-hidden />
                {pinned ? "Unpin" : "Pin"}
              </button>
              <button
                type="button"
                role="menuitem"
                className="pop-item"
                disabled={actionBusy}
                onClick={() => void runPatch({ muted: !muted }, muted ? "Unmuted" : "Muted")}
              >
                <VolumeXIcon className="ico" aria-hidden />
                {muted ? "Unmute" : "Mute"}
              </button>
              <button
                type="button"
                role="menuitem"
                className="pop-item"
                disabled={actionBusy}
                onClick={() =>
                  void runPatch({ archived: !archived, pinned: archived ? pinned : false }, archived ? "Moved to inbox" : "Archived", () => {
                    if (!archived) {
                      onBack();
                    }
                  })
                }
              >
                <ArchiveIcon className="ico" aria-hidden />
                {archived ? "Restore" : "Archive"}
              </button>
              <button
                type="button"
                role="menuitem"
                className="pop-item bad"
                disabled={!partnerUserId || !onRemoveContact}
                onClick={(e) => {
                  setPopOpen(false);
                  onRemoveContact?.(e.currentTarget);
                }}
              >
                <Trash2Icon className="ico" aria-hidden />
                Remove contact
              </button>
              <button
                type="button"
                role="menuitem"
                className="pop-item bad"
                disabled={!partnerUserId}
                onClick={() => {
                  setPopOpen(false);
                  setSafetyOpen(true);
                }}
              >
                <BanIcon className="ico" aria-hidden />
                Block and report
              </button>
            </div>
          </div>
        </div>

        {blocked ? (
          <p className="px-6 py-8 text-center text-muted-foreground">This conversation is no longer available.</p>
        ) : (
          <>
            <div className="stream" tabIndex={0} aria-label="Messages">
              {showMessageSkeleton ? <PageSkeleton variant="detail" includeHeader={false} /> : null}
              {!messagesLoading
                ? displayed.map((m) => {
                    const mine = m.sender_user_id === me;
                    return (
                      <div
                        key={m.id}
                        className={cn("msg", mine ? "mine" : "them", m.id.startsWith("pending:") && "opacity-80")}
                      >
                        {m.body}
                        <time>{formatClock(m.created_at)}</time>
                        {mine ? (
                          <span className="sr-only">
                            <ChatReceiptTicks
                              pending={m.id.startsWith("pending:")}
                              deliveredAt={m.delivered_at}
                              readAt={m.read_at}
                            />
                          </span>
                        ) : null}
                      </div>
                    );
                  })
                : null}
              <div ref={bottomRef} />
            </div>
            <div className={cn("typing", partnerTyping && "on")} aria-live="polite" ref={typingBubbleRef}>
              <i />
              <i />
              <i />
              <span style={{ marginLeft: 6 }}>{partnerLabel} is typing</span>
            </div>
            <form className="composer" onSubmit={onSend}>
              <div className="field">
                <div className="box">
                  <input
                    id="crew-draft"
                    value={body}
                    onChange={(e) => setBody(e.target.value)}
                    placeholder="Message"
                    aria-label="Message"
                    autoComplete="off"
                    disabled={blocked}
                  />
                </div>
              </div>
              <button type="submit" className="btn" aria-label="Send" disabled={sending || !body.trim() || blocked}>
                <SendIcon className="ico" aria-hidden />
              </button>
            </form>
          </>
        )}
      </div>
      {partnerUserId ? (
        <SafetyMenu
          partnerUserId={partnerUserId}
          partnerName={partnerLabel}
          showTrigger={false}
          open={safetyOpen}
          onOpenChange={setSafetyOpen}
          onDone={() => {
            setBlocked(true);
            onRemoved();
          }}
        />
      ) : null}
    </>
  );
}