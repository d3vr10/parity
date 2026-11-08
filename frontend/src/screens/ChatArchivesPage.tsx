import { Link } from "react-router-dom";
import { useEffect, useMemo, useState } from "react";
import { Archive } from "lucide-react";
import { api, type ChatThread } from "../api/client";
import { useAuth } from "../AuthContext";
import { ChatThreadList } from "../components/chat-thread-list";
import { Shell } from "../components/shell";
import { SectionHeader, EmptyState, PageSkeleton } from "../components/parity";
import { Button } from "../components/ui/button";
import { usePendingVisual } from "../lib/use-pending-visual";

export function ChatArchivesPage() {
  const auth = useAuth();
  const [threads, setThreads] = useState<ChatThread[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const showSkeleton = usePendingVisual(loading);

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

  const archived = useMemo(() => threads.filter((t) => t.archived), [threads]);

  return (
    <Shell className="gap-6">
      <SectionHeader
        size="page"
        title="Archives"
        description="Conversations you've archived. You can move them back to Chats anytime."
        action={
          <Button asChild variant="outline" size="sm">
            <Link to="/chat">Back to Chats</Link>
          </Button>
        }
      />
      {showSkeleton ? <PageSkeleton variant="list" rows={4} includeHeader={false} className="mt-2" /> : null}
      {error ? (
        <p className="text-sm text-destructive" role="alert">
          {error}
        </p>
      ) : null}
      {!loading && !error && archived.length === 0 ? (
        <EmptyState
          className="max-w-lg py-8"
          title="No archived chats"
          body="Archive a thread from the chat menu, or by touching and holding it in the list."
          illustration="quiet"
          action={
            <Button asChild variant="outline">
              <Link to="/chat">Back to Chats</Link>
            </Button>
          }
        />
      ) : null}
      {!loading && !error && archived.length > 0 ? (
        <ChatThreadList threads={threads} onThreadsChange={setThreads} variant="archives" />
      ) : null}
      {!loading && !error && archived.length > 0 ? (
        <p className="flex items-center gap-2 text-xs text-muted-foreground">
          <Archive className="size-3.5" aria-hidden />
          Archived chats stay on your device only until you restore them.
        </p>
      ) : null}
    </Shell>
  );
}
