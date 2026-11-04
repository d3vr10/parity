import { Link } from "react-router-dom";
import { useEffect, useState } from "react";
import { api, type ChatThread } from "../api/client";
import { useAuth } from "../AuthContext";
import { AppNav } from "../components/app-nav";
import { Shell, Wordmark } from "../components/shell";

export function ChatThreadsPage() {
  const auth = useAuth();
  const [threads, setThreads] = useState<ChatThread[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!auth.accessToken) {
      return;
    }
    api
      .listChatThreads(auth.accessToken)
      .then((r) => setThreads(r.threads))
      .catch((e) => setError(e instanceof Error ? e.message : "Failed to load"))
      .finally(() => setLoading(false));
  }, [auth.accessToken]);

  return (
    <Shell className="pb-24">
      <Wordmark />
      <h2 className="mt-8 font-display text-xl font-semibold">Messages</h2>
      <p className="mt-1 text-sm text-muted">Threads open after you both like each other.</p>
      {loading ? <p className="mt-6 text-muted">Loading…</p> : null}
      {error ? <p className="mt-6 text-sm text-destructive">{error}</p> : null}
      {!loading && !error && threads.length === 0 ? (
        <p className="mt-6 text-sm text-muted">No threads yet. Finish a call and mutual like first.</p>
      ) : null}
      <ul className="mt-6 flex flex-col gap-3">
        {threads.map((t) => (
          <li key={t.thread_id}>
            <Link
              to={`/chat/${t.thread_id}`}
              state={{ partnerUserId: t.partner_user_id }}
              className="block rounded-xl border border-border bg-card px-4 py-3 hover:border-foreground/20"
            >
              <span className="text-sm font-medium">Match</span>
              <span className="mt-1 block truncate text-xs text-muted">{t.partner_user_id}</span>
            </Link>
          </li>
        ))}
      </ul>
      <AppNav />
    </Shell>
  );
}
