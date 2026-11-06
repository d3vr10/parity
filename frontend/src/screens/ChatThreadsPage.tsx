import { Link } from "react-router-dom";
import { cn } from "../lib/utils";
import { useEffect, useState } from "react";
import { api, type ChatThread } from "../api/client";
import { useAuth } from "../AuthContext";
import { AppNav, APP_SHELL_NAV_PADDING, AppPageHeader } from "../components/app-nav";
import { Shell } from "../components/shell";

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
    <Shell className={cn("gap-8", APP_SHELL_NAV_PADDING)}>
      <AppPageHeader />
      <h2 className="font-display text-xl font-semibold">Messages</h2>
      <p className="mt-1 text-sm text-muted-foreground">Threads open after you both like each other.</p>
      {loading ? (
        <ul className="mt-6 flex flex-col gap-3" aria-busy="true">
          {[0, 1].map((i) => (
            <li key={i} className="h-16 animate-pulse rounded-[var(--radius-panel)] border border-line bg-muted/40" />
          ))}
        </ul>
      ) : null}
      {error ? <p className="mt-6 text-sm text-destructive">{error}</p> : null}
      {!loading && !error && threads.length === 0 ? (
        <p className="mt-6 text-sm text-muted-foreground">No threads yet. Finish a call and mutual like first.</p>
      ) : null}
      <ul className="mt-6 flex flex-col gap-3">
        {threads.map((t) => (
          <li key={t.thread_id}>
            <Link
              to={`/chat/${t.thread_id}`}
              state={{ partnerUserId: t.partner_user_id }}
              className="block rounded-[var(--radius-panel)] border-[1.5px] border-line bg-card px-4 py-3 transition-colors hover:bg-muted/30"
            >
              <span className="text-sm font-medium">{t.partner_label ?? "Someone"}</span>
            </Link>
          </li>
        ))}
      </ul>
      <AppNav />
    </Shell>
  );
}
