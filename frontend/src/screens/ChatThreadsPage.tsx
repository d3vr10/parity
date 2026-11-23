import { Link } from "react-router-dom";
import { useEffect, useMemo, useState } from "react";
import { Archive, ChevronRight, SquarePen } from "lucide-react";
import { api, type ChatThread } from "../api/client";
import { useAuth } from "../AuthContext";
import { ShareInvitePanel } from "../components/share-invite-panel";
import { ChatThreadList } from "../components/chat-thread-list";
import { NewChatPicker } from "../components/new-chat-picker";
import { Shell } from "../components/shell";
import { SectionHeader, ListRow, EmptyState, PageSkeleton } from "../components/parity";
import { Button } from "../components/ui/button";
import { notifyInviteReady, openInviteShare } from "../lib/invite-share";
import { usePendingVisual } from "../lib/use-pending-visual";

export function ChatThreadsPage() {
  const auth = useAuth();
  const [threads, setThreads] = useState<ChatThread[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [shareOpen, setShareOpen] = useState(false);
  const [shareUrl, setShareUrl] = useState("");
  const [pickerOpen, setPickerOpen] = useState(false);
  const showSkeleton = usePendingVisual(loading);

  const { active, archivedCount } = useMemo(() => {
    const archived = threads.filter((t) => t.archived);
    return {
      active: threads.filter((t) => !t.archived),
      archivedCount: archived.length,
    };
  }, [threads]);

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

  const openShare = async () => {
    if (!auth.accessToken) {
      return;
    }
    const url = await openInviteShare(auth.accessToken);
    if (!url) {
      return;
    }
    setShareUrl(url);
    notifyInviteReady();
    setShareOpen(true);
  };

  return (
    <Shell className="gap-6 pb-24">
      <SectionHeader
        size="page"
        title="Chats"
        description="People you've chosen to keep talking with after a mutual like."
        action={
          <Button type="button" size="sm" onClick={() => void openShare()}>
            Invite
          </Button>
        }
      />
      {showSkeleton ? (
        <PageSkeleton variant="list" rows={6} includeHeader={false} className="mt-2" />
      ) : null}
      {error ? (
        <p className="text-sm text-destructive" role="alert">
          {error}
        </p>
      ) : null}
      {!loading && !error && active.length === 0 ? (
        <EmptyState
          className="max-w-lg py-8"
          title="No conversations yet"
          body="Finish a call and like each other, or start a chat with a contact."
          illustration="waiting"
          action={
            <div className="flex flex-col items-center gap-2 sm:flex-row">
              <Button asChild>
                <Link to="/queue">Go to Meet</Link>
              </Button>
              <Button type="button" variant="outline" onClick={() => void openShare()}>
                Invite someone
              </Button>
            </div>
          }
        />
      ) : null}
      {!loading && !error && active.length > 0 ? (
        <ChatThreadList threads={threads} onThreadsChange={setThreads} variant="inbox" />
      ) : null}
      {!loading && !error ? (
        <div className="flex flex-col gap-1 border-t border-border pt-4">
          <ListRow
            to="/chat/archives"
            title="Archives"
            subtitle={
              archivedCount > 0
                ? `${archivedCount} conversation${archivedCount === 1 ? "" : "s"}`
                : "Archived conversations"
            }
            leading={
              <span className="flex size-10 items-center justify-center rounded-full bg-muted text-muted-foreground">
                <Archive className="size-5" aria-hidden />
              </span>
            }
            trailing={<ChevronRight className="size-5" aria-hidden />}
          />
        </div>
      ) : null}
      <ShareInvitePanel open={shareOpen} onOpenChange={setShareOpen} shareUrl={shareUrl} />
      <NewChatPicker open={pickerOpen} onOpenChange={setPickerOpen} threads={threads} />
      <Button
        type="button"
        size="icon"
        className="fixed right-4 bottom-[calc(5.25rem+env(safe-area-inset-bottom))] z-40 size-14 rounded-full shadow-lift md:right-8 md:bottom-8"
        onClick={() => setPickerOpen(true)}
        aria-label="New chat"
        title="New chat"
      >
        <SquarePen className="size-6" aria-hidden />
      </Button>
    </Shell>
  );
}
