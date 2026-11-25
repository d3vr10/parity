import { Link, matchPath, useLocation, useNavigate, useParams } from "react-router-dom";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { api, type ChatThread } from "../api/client";
import { useAuth } from "../AuthContext";
import { useChatRealtime } from "../ChatRealtimeContext";
import { useSession } from "../SessionContext";
import { getVisibleChatThread } from "../lib/chat-visible-thread";
import { CrewThreadList, type CrewThreadFilter } from "../components/crew/crew-thread-list";
import { CrewConversation } from "../components/crew/crew-conversation";
import { CrewFilePanel } from "../components/crew/crew-file-panel";
import { CrewContactsView, type CrewContact } from "../components/crew/crew-contacts-view";
import { RemoveContactDialog } from "../components/crew/remove-contact-dialog";
import { NewChatPicker } from "../components/new-chat-picker";
import { ShareInvitePanel } from "../components/share-invite-panel";
import { PageSkeleton } from "../components/parity";
import { useSectionRefresh } from "../SectionRefreshContext";
import { getCachedCrewThreads, setCachedCrewThreads } from "../lib/crew-threads-cache";
import { useSectionSkeleton } from "../hooks/use-section-skeleton";
import { setCrewContactCount } from "../lib/crew-meta";
import { notifyInviteReady, openInviteShare } from "../lib/invite-share";
import { cn } from "../lib/utils";
import { stationToast } from "../lib/station-toast";

type RemoveTarget = {
  partnerUserId: string;
  partnerLabel: string;
  threadId?: string;
};

function crewThreadId(pathname: string, paramId?: string): string | undefined {
  if (paramId && paramId !== "archives" && paramId !== "contacts") {
    return paramId;
  }
  const match = pathname.match(/^\/chat\/([^/]+)\/?$/);
  const id = match?.[1];
  if (!id || id === "archives" || id === "contacts") {
    return undefined;
  }
  return id;
}

export function CrewLayout() {
  const { threadId: threadIdParam } = useParams<{ threadId?: string; "*"?: string }>();
  const location = useLocation();
  const threadId = useMemo(
    () => crewThreadId(location.pathname, threadIdParam),
    [location.pathname, threadIdParam],
  );
  const navigate = useNavigate();
  const auth = useAuth();
  const session = useSession();
  const chatRt = useChatRealtime();
  const searchRef = useRef<HTMLInputElement>(null);
  const contactsSearchRef = useRef<HTMLInputElement>(null);

  const initialThreads = getCachedCrewThreads();
  const [threads, setThreads] = useState<ChatThread[]>(initialThreads ?? []);
  const [contacts, setContacts] = useState<CrewContact[]>([]);
  const [contactsQuery, setContactsQuery] = useState("");
  const [loading, setLoading] = useState(!initialThreads);
  const { setRefreshing } = useSectionRefresh();
  const [error, setError] = useState<string | null>(null);
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState<CrewThreadFilter>("all");
  const [pickerOpen, setPickerOpen] = useState(false);
  const [fileBusy, setFileBusy] = useState(false);
  const [unreadByThread, setUnreadByThread] = useState<Record<string, number>>({});
  const showSkeleton = useSectionSkeleton("crew", loading);

  const isArchives = location.pathname.endsWith("/archives");
  const isContactsView = Boolean(matchPath({ path: "/chat/contacts", end: true }, location.pathname));
  const [shareOpen, setShareOpen] = useState(false);
  const [shareUrl, setShareUrl] = useState("");
  const [removeOpen, setRemoveOpen] = useState(false);
  const [removeTarget, setRemoveTarget] = useState<RemoveTarget | null>(null);
  const [removeBusy, setRemoveBusy] = useState(false);
  const removeFocusRef = useRef<HTMLElement | null>(null);

  useEffect(() => {
    if (isArchives) {
      setFilter("archived");
    }
  }, [isArchives]);

  const hadThreadsRef = useRef(initialThreads != null && initialThreads.length > 0);

  const reloadThreads = useCallback(() => {
    if (!auth.accessToken) {
      return;
    }
    if (hadThreadsRef.current) {
      setRefreshing(true);
    }
    api
      .listChatThreads(auth.accessToken)
      .then((r) => {
        setCachedCrewThreads(r.threads);
        setThreads(r.threads);
        hadThreadsRef.current = r.threads.length > 0;
      })
      .catch((e) => setError(e instanceof Error ? e.message : "Failed to load"))
      .finally(() => {
        setLoading(false);
        setRefreshing(false);
      });
  }, [auth.accessToken, setRefreshing]);

  useEffect(() => {
    reloadThreads();
  }, [reloadThreads]);

  const reloadContacts = useCallback(() => {
    if (!auth.accessToken) {
      return;
    }
    api
      .listContacts(auth.accessToken)
      .then((r) => {
        setContacts(r.contacts);
        setCrewContactCount(r.contacts.length);
      })
      .catch(() => {});
  }, [auth.accessToken]);

  useEffect(() => {
    reloadContacts();
  }, [reloadContacts]);

  const askRemoveContact = useCallback((target: RemoveTarget, trigger: HTMLElement) => {
    removeFocusRef.current = trigger;
    setRemoveTarget(target);
    setRemoveOpen(true);
  }, []);

  const closeRemoveContact = useCallback(() => {
    setRemoveOpen(false);
    setRemoveTarget(null);
    const el = removeFocusRef.current;
    removeFocusRef.current = null;
    requestAnimationFrame(() => el?.focus());
  }, []);

  const confirmRemoveContact = useCallback(async () => {
    if (!auth.accessToken || !removeTarget || removeBusy) {
      return;
    }
    setRemoveBusy(true);
    try {
      await api.removeContact(auth.accessToken, removeTarget.partnerUserId);
      const removedId = removeTarget.partnerUserId;
      const removedThreadId = removeTarget.threadId;
      setContacts((prev) => {
        const next = prev.filter((c) => c.partner_user_id !== removedId);
        setCrewContactCount(next.length);
        return next;
      });
      setThreads((prev) => prev.filter((t) => t.partner_user_id !== removedId));
      setCachedCrewThreads(
        getCachedCrewThreads()?.filter((t) => t.partner_user_id !== removedId) ?? [],
      );
      if (threadId) {
        const openThreadPartner = threads.find((t) => t.thread_id === threadId)?.partner_user_id;
        if (threadId === removedThreadId || openThreadPartner === removedId) {
          navigate(isContactsView ? "/chat/contacts" : "/chat", { replace: true });
        }
      }
      stationToast.success(`${removeTarget.partnerLabel} removed`);
      setRemoveOpen(false);
      removeFocusRef.current = null;
      setRemoveTarget(null);
    } catch (e) {
      stationToast.error("Could not remove contact", {
        description:
          e instanceof Error && e.message ? e.message : "Check your connection and try again.",
      });
    } finally {
      setRemoveBusy(false);
    }
  }, [
    auth.accessToken,
    removeTarget,
    removeBusy,
    threadId,
    threads,
    isContactsView,
    navigate,
  ]);

  const openShare = useCallback(async () => {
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
  }, [auth.accessToken]);

  useEffect(() => {
    const me = session.profile?.user_id;
    return chatRt.subscribeAllMessages((evt) => {
      if (me && evt.message.sender_user_id === me) {
        return;
      }
      const onThread =
        getVisibleChatThread() === evt.thread_id &&
        document.visibilityState === "visible" &&
        location.pathname.includes(evt.thread_id);
      if (!onThread) {
        setUnreadByThread((prev) => ({
          ...prev,
          [evt.thread_id]: (prev[evt.thread_id] ?? 0) + 1,
        }));
      }
    });
  }, [chatRt, session.profile?.user_id, location.pathname]);

  useEffect(() => {
    if (threadId) {
      setUnreadByThread((prev) => {
        if (!prev[threadId]) {
          return prev;
        }
        const next = { ...prev };
        delete next[threadId];
        return next;
      });
    }
  }, [threadId]);

  const activeThread = useMemo(
    () => threads.find((t) => t.thread_id === threadId) ?? null,
    [threads, threadId],
  );

  const isOpen = Boolean(threadId);

  const patchThread = useCallback((id: string, patch: Partial<ChatThread>) => {
    setThreads((prev) => prev.map((t) => (t.thread_id === id ? { ...t, ...patch } : t)));
  }, []);

  const runFileAction = async (patch: Parameters<typeof api.patchChatState>[2], ok: string) => {
    if (!auth.accessToken || !threadId || fileBusy) {
      return;
    }
    setFileBusy(true);
    try {
      const next = await api.patchChatState(auth.accessToken, threadId, patch);
      patchThread(threadId, { pinned: next.pinned, muted: next.muted, archived: next.archived });
      stationToast.info(ok);
      if (patch.archived) {
        navigate("/chat/archives", { replace: true });
      }
    } finally {
      setFileBusy(false);
    }
  };

  const onBack = () => {
    if (filter === "archived" || isArchives) {
      navigate("/chat/archives", { replace: true });
      return;
    }
    navigate("/chat", { replace: true });
  };

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "/" && !(e.target as HTMLElement).closest("input, textarea")) {
        e.preventDefault();
        (isContactsView ? contactsSearchRef : searchRef).current?.focus();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [isContactsView]);

  if (showSkeleton) {
    return <PageSkeleton variant="list" label="Loading Crew" />;
  }

  return (
    <>
      {error ? (
        <p className="px-6 text-sm text-destructive" role="alert">
          {error}
        </p>
      ) : null}
      {isContactsView ? (
        <CrewContactsView
          contacts={contacts}
          query={contactsQuery}
          onQueryChange={setContactsQuery}
          onInvite={() => void openShare()}
          searchRef={contactsSearchRef}
          onMessage={(c) => {
            if (auth.accessToken) {
              void api.openChat(auth.accessToken, c.thread_id);
            }
            navigate(`/chat/${c.thread_id}`);
          }}
          onRemove={(c, trigger) =>
            askRemoveContact(
              {
                partnerUserId: c.partner_user_id,
                partnerLabel: c.partner_label ?? "Someone",
                threadId: c.thread_id,
              },
              trigger,
            )
          }
        />
      ) : null}

      <main
        className={cn("crew-grid", isOpen && "is-open")}
        id="grid"
        hidden={isContactsView}
      >
        <CrewThreadList
          threads={threads}
          filter={filter}
          query={query}
          activeThreadId={threadId}
          onFilterChange={(f) => {
            setFilter(f);
            if (f === "archived") {
              navigate("/chat/archives");
            } else if (location.pathname.includes("/archives")) {
              navigate("/chat");
            }
          }}
          onQueryChange={setQuery}
          onNewChat={() => setPickerOpen(true)}
          unreadByThread={unreadByThread}
          searchRef={searchRef}
        />

        <section className="panel convo-panel" aria-label="Conversation" id="convo">
          <div className="convo-empty">
            <div>
              <div
                style={{
                  font: "700 28px/1.1 var(--font-display)",
                  color: "var(--text)",
                  marginBottom: 6,
                }}
              >
                Pick a channel
              </div>
              Or open{" "}
              <Link to="/queue" className="text-[var(--blue)] underline-offset-2 hover:underline">
                Meet
              </Link>{" "}
              to find someone new.
            </div>
          </div>
          {threadId ? (
            <CrewConversation
              threadId={threadId}
              thread={activeThread}
              onBack={onBack}
              onThreadPatch={patchThread}
              onRemoveContact={(trigger) => {
                if (!activeThread?.partner_user_id) {
                  return;
                }
                askRemoveContact(
                  {
                    partnerUserId: activeThread.partner_user_id,
                    partnerLabel: activeThread.partner_label ?? "Someone",
                    threadId: activeThread.thread_id,
                  },
                  trigger,
                );
              }}
              onRemoved={() => {
                reloadThreads();
                reloadContacts();
                navigate("/chat", { replace: true });
              }}
            />
          ) : null}
        </section>

        <CrewFilePanel
          thread={activeThread}
          busy={fileBusy}
          onPin={() =>
            void runFileAction({ pinned: !activeThread?.pinned }, activeThread?.pinned ? "Unpinned" : "Pinned")
          }
          onMute={() => void runFileAction({ muted: !activeThread?.muted }, activeThread?.muted ? "Unmuted" : "Muted")}
          onArchive={() =>
            void runFileAction(
              { archived: !activeThread?.archived, pinned: activeThread?.archived ? activeThread.pinned : false },
              activeThread?.archived ? "Moved to inbox" : "Archived",
            )
          }
          onBlock={() => {
            reloadThreads();
            reloadContacts();
          }}
          onRemoveContact={(trigger) => {
            if (!activeThread?.partner_user_id) {
              return;
            }
            askRemoveContact(
              {
                partnerUserId: activeThread.partner_user_id,
                partnerLabel: activeThread.partner_label ?? "Someone",
                threadId: activeThread.thread_id,
              },
              trigger,
            );
          }}
        />
      </main>

      <footer className="hints crew-hints" aria-hidden>
        <span>
          <span className="keyhint">/</span> Search
        </span>
        <span>
          <span className="keyhint">Enter</span> Send
        </span>
        <span>
          <span className="keyhint">Esc</span> Back
        </span>
      </footer>

      <NewChatPicker open={pickerOpen} onOpenChange={setPickerOpen} threads={threads} />
      <ShareInvitePanel open={shareOpen} onOpenChange={setShareOpen} shareUrl={shareUrl} />
      <RemoveContactDialog
        open={removeOpen}
        partnerName={removeTarget?.partnerLabel ?? "contact"}
        busy={removeBusy}
        onKeep={closeRemoveContact}
        onRemove={() => void confirmRemoveContact()}
      />
    </>
  );
}