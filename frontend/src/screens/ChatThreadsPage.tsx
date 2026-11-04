import { Link } from "react-router-dom";
import { useEffect, useState } from "react";
import { api, type ChatThread } from "../api/client";
import { useAuth } from "../AuthContext";
import { Shell, SettingsLink, Wordmark } from "../components/shell";
import { Button } from "../components/ui/button";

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
    <Shell>
      <header className="mb-8 flex items-start justify-between">
        <Wordmark />
        <div className="flex flex-col items-end gap-2">
          <SettingsLink />
          <Link to="/queue" className="text-sm text-muted hover:text-foreground">
            Queue
          </Link>
        </div>
      </header>
      <h2 className="font-display text-xl font-semibold">Messages</h2>
      <p className="mt-1 text-sm text-muted">Threads open after you both like each other.</p>
      {loading ? <p className="mt-6 text-muted">Loading…</p> : null}
      {error ? <p className="mt-6 text-sm text-destructive">{error}</p> : null}
      {!loading && !error && threads.length === 0 ? (
        <p className="mt-6 text-sm text-muted">No threads yet.</p>
      ) : null}
      <ul className="mt-6 flex flex-col gap-3">
        {threads.map((t) => (
          <li key={t.thread_id}>
            <Link
              to={`/chat/${t.thread_id}`}
              className="block rounded-xl border border-border bg-card px-4 py-3 hover:border-foreground/20"
            >
              <span className="text-sm font-medium">Match</span>
              <span className="mt-1 block text-xs text-muted truncate">{t.partner_user_id}</span>
            </Link>
          </li>
        ))}
      </ul>
      <div className="mt-auto pt-8">
        <Button variant="outline" className="w-full" asChild>
          <Link to="/queue">Back to queue</Link>
        </Button>
      </div>
    </Shell>
  );
}
