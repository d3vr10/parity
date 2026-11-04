import { Link, useLocation, useParams } from "react-router-dom";
import { FormEvent, useEffect, useRef, useState } from "react";
import { api, type ChatMessage } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { AppNav } from "../components/app-nav";
import { SafetyMenu } from "../components/safety-menu";
import { Shell } from "../components/shell";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";

type ThreadLocationState = { partnerUserId?: string };

export function ChatThreadPage() {
  const { threadId } = useParams<{ threadId: string }>();
  const location = useLocation();
  const state = location.state as ThreadLocationState | null;
  const auth = useAuth();
  const session = useSession();
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [partnerUserId, setPartnerUserId] = useState(state?.partnerUserId ?? "");
  const [body, setBody] = useState("");
  const [sending, setSending] = useState(false);
  const [blocked, setBlocked] = useState(false);
  const bottomRef = useRef<HTMLDivElement>(null);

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

  const load = () => {
    if (!auth.accessToken || !threadId) {
      return;
    }
    api
      .listChatMessages(auth.accessToken, threadId)
      .then((r) => setMessages(r.messages))
      .catch((e) => {
        if (String(e).includes("409") || /not allowed/i.test(String(e))) {
          setBlocked(true);
        }
      });
  };

  useEffect(() => {
    load();
    const id = setInterval(load, 3000);
    return () => clearInterval(id);
  }, [auth.accessToken, threadId]);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages]);

  const onSend = async (e: FormEvent) => {
    e.preventDefault();
    if (!auth.accessToken || !threadId || !body.trim() || sending || blocked) {
      return;
    }
    setSending(true);
    try {
      const key = `msg:${threadId}:${Date.now()}`;
      await api.sendChatMessage(auth.accessToken, threadId, body.trim(), key);
      setBody("");
      load();
    } catch (e) {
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
            {messages.map((m) => {
              const mine = m.sender_user_id === me;
              return (
                <div
                  key={m.id}
                  className={`max-w-[85%] rounded-2xl px-4 py-2 text-sm ${
                    mine ? "ml-auto bg-primary text-primary-foreground" : "mr-auto bg-muted text-foreground"
                  }`}
                >
                  {m.body}
                </div>
              );
            })}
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
