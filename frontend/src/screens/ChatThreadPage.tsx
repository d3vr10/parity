import { Link, useParams } from "react-router-dom";
import { FormEvent, useEffect, useRef, useState } from "react";
import { api, type ChatMessage } from "../api/client";
import { useAuth } from "../AuthContext";
import { useSession } from "../SessionContext";
import { Shell } from "../components/shell";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";

export function ChatThreadPage() {
  const { threadId } = useParams<{ threadId: string }>();
  const auth = useAuth();
  const session = useSession();
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [body, setBody] = useState("");
  const [sending, setSending] = useState(false);
  const bottomRef = useRef<HTMLDivElement>(null);

  const load = () => {
    if (!auth.accessToken || !threadId) {
      return;
    }
    api.listChatMessages(auth.accessToken, threadId).then((r) => setMessages(r.messages));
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
    if (!auth.accessToken || !threadId || !body.trim() || sending) {
      return;
    }
    setSending(true);
    try {
      const key = `msg:${threadId}:${Date.now()}`;
      await api.sendChatMessage(auth.accessToken, threadId, body.trim(), key);
      setBody("");
      load();
    } finally {
      setSending(false);
    }
  };

  const me = session.profile?.user_id;

  return (
    <Shell className="flex flex-col">
      <header className="mb-4 flex items-center justify-between border-b border-border pb-3">
        <Link to="/chat" className="text-sm text-muted hover:text-foreground">
          ← Messages
        </Link>
      </header>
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
        />
        <Button type="submit" disabled={sending || !body.trim()}>
          Send
        </Button>
      </form>
    </Shell>
  );
}
