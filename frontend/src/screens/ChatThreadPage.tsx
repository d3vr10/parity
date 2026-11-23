import { Link, useLocation, useNavigate, useParams } from "react-router-dom";
import { FormEvent, useCallback, useEffect, useRef, useState } from "react";
import { ChevronLeft, MoreHorizontal } from "lucide-react";
import { api, type ChatMessage } from "../api/client";
import { useAuth } from "../AuthContext";
import { useChatRealtime } from "../ChatRealtimeContext";
import { useSession } from "../SessionContext";
import { useVisiblePolling } from "../lib/use-visible-polling";
import { useTypingSignals } from "../lib/use-typing-signals";
import {
  markChatQuiet,
  playTypingStartCue,
  startTypingDots,
  stopTypingDots,
  typingSoundAllowed,
} from "../lib/typing-cue";
import { PartnerMark, PageSkeleton } from "../components/parity";
import { ChatReceiptTicks } from "../components/chat-receipt-ticks";
import { setVisibleChatThread } from "../lib/chat-visible-thread";
import { usePendingVisual } from "../lib/use-pending-visual";
import { TypingIndicator } from "../components/typing-indicator";
import { SafetyMenu } from "../components/safety-menu";
import { Shell } from "../components/shell";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "../components/ui/dialog";
import {
  Drawer,
  DrawerContent,
  DrawerDescription,
  DrawerHeader,
  DrawerTitle,
} from "../components/ui/drawer";
import { cn } from "../lib/utils";

type ThreadLocationState = { partnerUserId?: string };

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

export function ChatThreadPage() {
  const { threadId } = useParams<{ threadId: string }>();
  const location = useLocation();
  const navigate = useNavigate();
  const state = location.state as ThreadLocationState | null;
  const auth = useAuth();
  const session = useSession();
  const chatRt = useChatRealtime();
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [messagesLoading, setMessagesLoading] = useState(true);
  const showMessageSkeleton = usePendingVisual(messagesLoading);
  const [pending, setPending] = useState<ChatMessage[]>([]);
  const [partnerUserId, setPartnerUserId] = useState(state?.partnerUserId ?? "");
  const [partnerLabel, setPartnerLabel] = useState("Someone");
  const [partnerHasAvatar, setPartnerHasAvatar] = useState(false);
  const [partnerAvatarVersion, setPartnerAvatarVersion] = useState<number | undefined>();
  const [pinned, setPinned] = useState(false);
  const [muted, setMuted] = useState(false);
  const [archived, setArchived] = useState(false);
  const [actionsOpen, setActionsOpen] = useState(false);
  const [removeOpen, setRemoveOpen] = useState(false);
  const [actionBusy, setActionBusy] = useState(false);
  const [liveMessage, setLiveMessage] = useState("");
  const [body, setBody] = useState("");
  const [sending, setSending] = useState(false);
  const [blocked, setBlocked] = useState(false);
  const [partnerTyping, setPartnerTyping] = useState(false);
  const [wsLive, setWsLive] = useState(() => chatRt.isConnected());
  const typingHideRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const typingBubbleRef = useRef<HTMLDivElement>(null);
  const wasPartnerTyping = useRef(false);
  const bottomRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const id = setInterval(() => setWsLive(chatRt.isConnected()), 400);
    return () => clearInterval(id);
  }, [chatRt]);

  useEffect(() => {
    if (!threadId) {
      return;
    }
    setVisibleChatThread(threadId);
    return () => setVisibleChatThread(null);
  }, [threadId]);

  useEffect(() => {
    if (!threadId) {
      return;
    }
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
    if (!threadId) {
      return;
    }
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
    if (!auth.accessToken || !threadId) {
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
    if (!threadId) {
      return;
    }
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
    if (!auth.accessToken || !threadId) {
      return;
    }
    api.listChatThreads(auth.accessToken).then(({ threads }) => {
      const t = threads.find((x) => x.thread_id === threadId);
      if (!t) {
        return;
      }
      setPartnerUserId(t.partner_user_id);
      setPartnerLabel(t.partner_label ?? "Someone");
      setPartnerHasAvatar(Boolean(t.has_avatar));
      setPartnerAvatarVersion(t.avatar_version);
      setPinned(Boolean(t.pinned));
      setMuted(Boolean(t.muted));
      setArchived(Boolean(t.archived));
    });
  }, [auth.accessToken, threadId]);

  useEffect(() => {
    setMessagesLoading(true);
    setMessages([]);
    setPending([]);
  }, [threadId]);

  useEffect(() => {
    if (!auth.accessToken || !threadId) {
      return;
    }
    void api.openChat(auth.accessToken, threadId).catch(() => undefined);
  }, [auth.accessToken, threadId]);

  const announce = (msg: string) => {
    setLiveMessage("");
    window.requestAnimationFrame(() => setLiveMessage(msg));
  };

  const runPatch = async (
    patch: Parameters<typeof api.patchChatState>[2],
    okMessage: string,
    onOk?: () => void,
  ) => {
    if (!auth.accessToken || !threadId || actionBusy) {
      return;
    }
    setActionBusy(true);
    try {
      const next = await api.patchChatState(auth.accessToken, threadId, patch);
      setPinned(next.pinned);
      setMuted(next.muted);
      setArchived(next.archived);
      announce(okMessage);
      onOk?.();
    } finally {
      setActionBusy(false);
      setActionsOpen(false);
    }
  };

  const onRemoveContact = async () => {
    if (!auth.accessToken || !partnerUserId || actionBusy) {
      return;
    }
    setActionBusy(true);
    try {
      await api.removeContact(auth.accessToken, partnerUserId);
      announce("Contact removed");
      setRemoveOpen(false);
      navigate("/chat", { replace: true });
    } finally {
      setActionBusy(false);
    }
  };

  const load = useCallback(() => {
    if (!auth.accessToken || !threadId) {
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

  const onSend = async (e: FormEvent) => {
    e.preventDefault();
    if (!auth.accessToken || !threadId || !body.trim() || sending || blocked) {
      return;
    }
    const text = body.trim();
    if (!me) {
      return;
    }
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

  return (
    <Shell className="flex min-h-0 flex-1 flex-col">
      <div aria-live="polite" className="sr-only">
        {liveMessage}
      </div>
      <header className="mb-4 flex flex-wrap items-center justify-between gap-3 border-b border-border pb-3">
        <Link
          to="/chat"
          className="press focus-ring inline-flex items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
        >
          <ChevronLeft className="size-4" aria-hidden />
          Chats
        </Link>
        <div className="flex min-w-0 flex-1 items-center justify-center gap-2 px-2 text-center">
          {partnerUserId ? (
            <PartnerMark
              id={partnerUserId}
              name={partnerLabel}
              hasAvatar={partnerHasAvatar}
              avatarVersion={partnerAvatarVersion}
              size="sm"
            />
          ) : null}
          <div className="flex min-w-0 flex-col items-start text-left sm:items-center sm:text-center">
            <span className="truncate font-display text-base font-semibold">{partnerLabel}</span>
            {archived ? <span className="text-xs text-muted-foreground">Archived</span> : null}
          </div>
        </div>
        <div className="flex items-center gap-1">
          <Button
            type="button"
            variant="ghost"
            size="icon"
            className="shrink-0"
            aria-label="Conversation actions"
            disabled={blocked || !threadId}
            onClick={() => setActionsOpen(true)}
          >
            <MoreHorizontal className="size-5" aria-hidden />
          </Button>
          {partnerUserId ? (
            <SafetyMenu partnerUserId={partnerUserId} onDone={() => setBlocked(true)} />
          ) : null}
        </div>
      </header>
      {blocked ? (
        <p className="text-sm text-muted-foreground">This conversation is no longer available.</p>
      ) : (
        <>
          <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto pb-4">
            {showMessageSkeleton ? <PageSkeleton variant="detail" includeHeader={false} /> : null}
            {!messagesLoading
              ? displayed.map((m) => {
                  const mine = m.sender_user_id === me;
                  return (
                    <div
                      key={m.id}
                      className={cn(
                        "flex max-w-[85%] items-end gap-1 px-4 py-2.5 text-base text-foreground",
                        mine
                          ? "ml-auto rounded-[18px] rounded-br-[6px] bg-you-tint"
                          : "mr-auto rounded-[18px] rounded-bl-[6px] bg-them-tint",
                        m.id.startsWith("pending:") && "opacity-80",
                      )}
                    >
                      <span>{m.body}</span>
                      {mine ? (
                        <ChatReceiptTicks
                          pending={m.id.startsWith("pending:")}
                          deliveredAt={m.delivered_at}
                          readAt={m.read_at}
                        />
                      ) : null}
                    </div>
                  );
                })
              : null}
            {partnerTyping ? <TypingIndicator bubbleRef={typingBubbleRef} /> : null}
            <div ref={bottomRef} />
          </div>
          <form
            onSubmit={onSend}
            className="flex gap-2 border-t border-border pt-4 pb-[env(safe-area-inset-bottom)]"
          >
            <Input
              value={body}
              onChange={(e) => setBody(e.target.value)}
              placeholder="Message"
              autoComplete="off"
              disabled={blocked}
              className="rounded-[var(--radius-control)] border border-border"
            />
            <Button type="submit" disabled={sending || !body.trim() || blocked}>
              Send
            </Button>
          </form>
        </>
      )}
      <Drawer open={actionsOpen} onOpenChange={setActionsOpen}>
        <DrawerContent className="rounded-t-[var(--radius-panel)] border-t border-border pb-[env(safe-area-inset-bottom)]">
          <DrawerHeader>
            <DrawerTitle>{partnerLabel}</DrawerTitle>
            <DrawerDescription>Pin, mute, archive, hide, or clear this conversation for you only.</DrawerDescription>
          </DrawerHeader>
          <div className="flex flex-col gap-2 px-4 pb-6">
            <Button
              type="button"
              variant="outline"
              disabled={actionBusy}
              onClick={() => void runPatch({ pinned: !pinned }, pinned ? "Unpinned" : "Pinned")}
            >
              {pinned ? "Unpin" : "Pin"}
            </Button>
            <Button
              type="button"
              variant="outline"
              disabled={actionBusy}
              onClick={() => void runPatch({ muted: !muted }, muted ? "Unmuted" : "Muted")}
            >
              {muted ? "Unmute" : "Mute"}
            </Button>
            <Button
              type="button"
              variant="outline"
              disabled={actionBusy}
              onClick={() => void runPatch({ archived: !archived }, archived ? "Moved to inbox" : "Archived")}
            >
              {archived ? "Move to inbox" : "Archive"}
            </Button>
            <Button
              type="button"
              variant="outline"
              disabled={actionBusy}
              onClick={() =>
                void runPatch({ clear_history: true }, "History cleared for you", () => {
                  setMessages([]);
                  setPending([]);
                })
              }
            >
              Clear history
            </Button>
            <Button
              type="button"
              variant="outline"
              disabled={actionBusy}
              onClick={() =>
                void runPatch(
                  { hidden: true },
                  "Conversation hidden. Reopen it from New chat or Contacts.",
                  () => navigate("/chat", { replace: true }),
                )
              }
            >
              Hide conversation
            </Button>
            <Button
              type="button"
              variant="destructive"
              disabled={actionBusy || !partnerUserId}
              onClick={() => {
                setActionsOpen(false);
                setRemoveOpen(true);
              }}
            >
              Remove contact
            </Button>
          </div>
        </DrawerContent>
      </Drawer>
      <Dialog open={removeOpen} onOpenChange={setRemoveOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>Remove contact?</DialogTitle>
            <DialogDescription>
              They will not be told you removed this contact. You can match again later, but this chat will end for
              both of you.
            </DialogDescription>
          </DialogHeader>
          <div className="mt-4 flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
            <Button type="button" variant="outline" disabled={actionBusy} onClick={() => setRemoveOpen(false)}>
              Cancel
            </Button>
            <Button type="button" variant="destructive" disabled={actionBusy} onClick={() => void onRemoveContact()}>
              Remove
            </Button>
          </div>
        </DialogContent>
      </Dialog>
    </Shell>
  );
}
