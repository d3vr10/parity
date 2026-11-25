import { type ReactNode, useEffect, useMemo, useState } from "react";
import { Link, matchPath, useLocation } from "react-router-dom";
import { AppShell, type MeetStatus, type NavDestination } from "./parity";
import { useSession } from "../SessionContext";
import { useChatRealtime } from "../ChatRealtimeContext";
import { useGatewayLink } from "../hooks/use-gateway-link";
import { api } from "../api/client";
import { useAuth } from "../AuthContext";
import { getVisibleChatThread } from "../lib/chat-visible-thread";
import { SectionRefreshProvider, useSectionRefresh } from "../SectionRefreshContext";
import { getCachedSettingsBootstrap, patchCachedPrivacy } from "../lib/settings-data-cache";
import { getCrewContactCount, subscribeCrewContactCount } from "../lib/crew-meta";

function AppLayoutBody({ children }: { children: ReactNode }) {
  const { refreshing } = useSectionRefresh();
  const { pathname } = useLocation();
  const session = useSession();
  const auth = useAuth();
  const linkState = useGatewayLink();
  const chatRt = useChatRealtime();
  const [crewUnread, setCrewUnread] = useState(0);
  const [crewContactCount, setCrewContactCountState] = useState(() => getCrewContactCount());
  const [presenceShown, setPresenceShown] = useState<boolean | undefined>(
    () => getCachedSettingsBootstrap()?.privacy?.show_online,
  );

  const immersive = pathname.startsWith("/call/");
  const active: NavDestination | undefined = useMemo(() => {
    if (matchPath("/queue", pathname)) return "meet";
    if (pathname.startsWith("/chat")) return "chats";
    if (matchPath("/settings", pathname)) return "you";
    return undefined;
  }, [pathname]);

  const meetStatus: MeetStatus = useMemo(() => {
    if (immersive) return "live";
    const q = session.queue.state;
    if (q === "waiting" || q === "proposed") return "searching";
    return "idle";
  }, [immersive, session.queue.state]);

  const interestCount = useMemo(() => {
    const prefs = session.profile?.preferences;
    if (!prefs) return undefined;
    if (prefs.interests != null) return prefs.interests.length;
    return (prefs.topics ?? []).length;
  }, [session.profile?.preferences]);

  useEffect(() => {
    if (!auth.accessToken) return;
    const cached = getCachedSettingsBootstrap()?.privacy;
    if (cached) {
      setPresenceShown(cached.show_online);
    }
    void api
      .getPrivacy(auth.accessToken)
      .then((p) => {
        patchCachedPrivacy(p);
        setPresenceShown(p.show_online);
      })
      .catch(() => setPresenceShown(undefined));
  }, [auth.accessToken]);

  useEffect(() => {
    if (pathname.startsWith("/chat")) {
      setCrewUnread(0);
    }
  }, [pathname]);

  useEffect(() => subscribeCrewContactCount(() => setCrewContactCountState(getCrewContactCount())), []);

  useEffect(() => {
    const me = session.profile?.user_id;
    return chatRt.subscribeAllMessages((evt) => {
      if (me && evt.message.sender_user_id === me) return;
      const onThread =
        getVisibleChatThread() === evt.thread_id &&
        document.visibilityState === "visible" &&
        pathname.startsWith("/chat");
      if (!onThread) {
        setCrewUnread((c) => c + 1);
      }
    });
  }, [chatRt, session.profile?.user_id, pathname]);

  const subBar = useMemo(() => {
    if (active === "meet") {
      return (
        <>
          <button type="button" className="subtab" role="tab" aria-selected>
            Open channel
          </button>
          <div className="shift">
            Vesper Station, <b>night shift</b>.
          </div>
        </>
      );
    }
    if (active === "chats") {
      const onContacts = Boolean(matchPath({ path: "/chat/contacts", end: true }, pathname));
      return (
        <>
          <Link to="/chat" className="subtab" role="tab" aria-selected={!onContacts}>
            Conversations
          </Link>
          <Link
            to="/chat/contacts"
            className="subtab"
            role="tab"
            aria-selected={onContacts}
          >
            Contacts
            {crewContactCount > 0 ? (
              <span className="count" style={{ marginLeft: 6 }}>
                {crewContactCount}
              </span>
            ) : null}
          </Link>
          <div className="shift">Crew you keep after a channel.</div>
        </>
      );
    }
    if (active === "you") {
      return (
        <>
          <button type="button" className="subtab" role="tab" aria-selected>
            Profile and settings
          </button>
          <div className="shift">Crew dossier and station preferences.</div>
        </>
      );
    }
    return undefined;
  }, [active, pathname, crewContactCount]);

  return (
    <AppShell
      active={active}
      meetStatus={meetStatus}
      hideNav={immersive}
      hideMobileHeader={immersive}
      navPending={session.profileLoading}
      subBar={subBar}
      linkState={linkState}
      presenceShown={presenceShown}
      interestCount={interestCount}
      crewUnread={crewUnread}
      backgroundRefreshing={refreshing}
    >
      <div className="flex min-h-0 flex-1 flex-col">{children}</div>
    </AppShell>
  );
}

export function AuthenticatedAppLayout({ children }: { children: ReactNode }) {
  return (
    <SectionRefreshProvider>
      <AppLayoutBody>{children}</AppLayoutBody>
    </SectionRefreshProvider>
  );
}