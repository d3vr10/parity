import { Link, useLocation, useParams } from "react-router-dom";
import { FormEvent, useCallback, useEffect, useRef, useState } from "react";
import { api, type ChatMessage } from "../api/client";
import { useAuth } from "../AuthContext";
import { useChatRealtime } from "../ChatRealtimeContext";
import { useSession } from "../SessionContext";
import { useVisiblePolling } from "../lib/use-visible-polling";
import { useTypingSignals } from "../lib/use-typing-signals";
import { AppNav } from "../components/app-nav";
import { SafetyMenu } from "../components/safety-menu";
import { TypingIndicator } from "../components/typing-indicator";
import { Shell } from "../components/shell";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";

type ThreadLocationState = { partnerUserId?: string };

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
  const state = location.state as ThreadLocationState | null;
  const auth = useAuth();
  const session = useSession();
  const chatRt = useChatRealtime();
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [pending, setPending] = useState<ChatMessage[]>([]);
  const [partnerUserId, setPartnerUserId] = useState(state?.partnerUserId ?? "");
  const [body, setBody] = useState("");
  const [sending, setSending] = useState(false);
  const [blocked, setBlocked] = useState(false);
  const [partnerTyping, setPartnerTyping] = useState(false);
  const [wsLive, setWsLive] = useState(() => chatRt.isConnected());
  const typingHideRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  const bottomRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const id = setInterval(() => setWsLive(chatRt.isConnected()), 400);
    return () => clearInterval(id);
  }, [chatRt]);

  useEffect(() => {
    if (!threadId) {
      return;
    }
    return chatRt.subscribe(threadId, (evt) => {
      const msg = evt.message;
      setMessages((prev) => upsertMessage(prev, msg));
      setPending((p) => p.filter((m) => messageKey(m) !== messageKey(msg)));
      setPartnerTyping(false);
    });
  }, [threadId, chatRt]);

  useEffect(() => {
    if (!threadId) {
      return;
    }
    const me = session.profile?.user_id;
    return chatRt.subscribeTyping(threadId, (evt) => {
      if (me && evt.user_id === me) {
        return;
      }
      if (evt.typing) {
        setPartnerTyping(true);
        if (typingHideRef.current) {
          clearTimeout(typingHideRef.current);
        }
        typingHideRef.current = setTimeout(() => setPartnerTyping(false), 3500);
      } else {
        setPartnerTyping(false);
        if (typingHideRef.current) {
          clearTimeout(typingHideRef.current);
          typingHideRef.current = null;
        }
      }
    });
  }, [threadId, chatRt, session.profile?.user_id]);

  useTypingSignals(threadId, body, !blocked && !sending);

  useEffect(() => {
    if (partnerUserId || !auth.accessToken || !threadId) {
      return;
    }
    api.listChatThreads(auth.accessToken).then(({ threads }) => {
      const t = threads.find((x) => x.thread_id === threadId);
      if (t) {
        setPartnerUserId(t.partner_user_id);
      }
    });
  }, [auth.accessToken, threadId, partnerUserId]);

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
      });
  }, [auth.accessToken, threadId]);

  const pollVisible = wsLive ? POLL_LIVE_VISIBLE_MS : POLL_FALLBACK_VISIBLE_MS;
  useVisiblePolling(load, pollVisible, POLL_HIDDEN_MS, [auth.accessToken, threadId, wsLive]);

  const displayed = [...messages, ...pending];

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [displayed.length, partnerTyping]);

  const onSend = async (e: FormEvent) => {
    e.preventDefault();
    if (!auth.accessToken || !threadId || !body.trim() || sending || blocked) {
      return;
    }
    const text = body.trim();
    const me = session.profile?.user_id;
    if (!me) {
      return;
    }
    const tempId = `pending:${Date.now()}`;
    const optimistic: ChatMessage = { id: tempId, sender_user_id: me, body: text };
    setPending((p) => [...p, optimistic]);
    setBody("");
    setSending(true);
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

  const me = session.profile?.user_id;

  return (
    <Shell className="flex min-h-dvh flex-col pb-24">
      <header className="mb-4 flex items-center justify-between border-b border-border pb-3">
        <Link to="/chat" className="text-sm text-muted hover:text-foreground">
          ← Messages
        </Link>
        {partnerUserId ? (
          <SafetyMenu partnerUserId={partnerUserId} onDone={() => setBlocked(true)} />
        ) : null}
      </header>
      {blocked ? (
        <p className="text-sm text-muted">This conversation is no longer available.</p>
      ) : (
        <>
          <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto pb-4">
            {displayed.map((m) => {
              const mine = m.sender_user_id === me;
              return (
                <div
                  key={m.id}
                  className={`max-w-[85%] rounded-2xl px-4 py-2 text-sm ${
                    mine ? "ml-auto bg-primary text-primary-foreground" : "mr-auto bg-muted text-foreground"
                  } ${m.id.startsWith("pending:") ? "opacity-80" : ""}`}
                >
                  {m.body}
                </div>
              );
            })}
            {partnerTyping ? <TypingIndicator /> : null}
            <div ref={bottomRef} />
          </div>
          <form onSubmit={onSend} className="flex gap-2 border-t border-border pt-4">
            <Input
              value={body}
              onChange={(e) => setBody(e.target.value)}
              placeholder="Say hello…"
              autoComplete="off"
              disabled={blocked}
            />
            <Button type="submit" disabled={sending || !body.trim() || blocked}>
              Send
            </Button>
          </form>
        </>
      )}
      <AppNav />
    </Shell>
  );
}
