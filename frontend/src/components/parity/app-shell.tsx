import * as React from "react";
import { Link, NavLink } from "react-router-dom";
import { Volume2Icon, VolumeXIcon } from "lucide-react";
import { Skeleton } from "../ui/skeleton";
import { ParityMark } from "../vesper/mark";
import { RefreshBar } from "../vesper/refresh-bar";
import { prefetchSectionChunk, prefetchSectionData } from "../../lib/prefetch-section";
import { useAuth } from "../../AuthContext";
import { useSession } from "../../SessionContext";
import { cn } from "../../lib/utils";
import { loadDesignPreferences, saveDesignPreferences } from "../../lib/design-preferences";
import type { GatewayLinkState } from "../../hooks/use-gateway-link";

export type NavDestination = "meet" | "chats" | "you";
export type MeetStatus = "idle" | "searching" | "live";

type AppShellProps = {
  children: React.ReactNode;
  active?: NavDestination;
  paths?: Partial<Record<NavDestination, string>>;
  crewUnread?: number;
  meetStatus?: MeetStatus;
  aside?: React.ReactNode;
  hideNav?: boolean;
  hideMobileHeader?: boolean;
  navPending?: boolean;
  subBar?: React.ReactNode;
  linkState?: GatewayLinkState;
  presenceShown?: boolean;
  interestCount?: number;
  interestMax?: number;
  /** Thin line under the header while a section refreshes cached data. */
  backgroundRefreshing?: boolean;
};

const DEFAULT_PATHS: Record<NavDestination, string> = {
  meet: "/queue",
  chats: "/chat",
  you: "/settings",
};

const NAV: { id: NavDestination; label: string }[] = [
  { id: "meet", label: "Meet" },
  { id: "chats", label: "Crew" },
  { id: "you", label: "You" },
];

function StationTab({
  to,
  label,
  active,
  count,
  className,
  onWarm,
}: {
  to: string;
  label: string;
  active: boolean;
  count?: number;
  className?: string;
  onWarm: () => void;
}) {
  return (
    <NavLink
      to={to}
      className={cn("tab", className)}
      role="tab"
      aria-selected={active}
      onMouseEnter={onWarm}
      onFocus={onWarm}
      onTouchStart={onWarm}
    >
      {label}
      {count != null && count > 0 ? <span className="count">{count > 9 ? "9+" : count}</span> : null}
    </NavLink>
  );
}

function Brand({ pending }: { pending?: boolean }) {
  if (pending) {
    return <Skeleton className="h-6 w-28" />;
  }
  return (
    <div className="brand">
      <ParityMark />
      PARITY
    </div>
  );
}

function Meters({
  pending,
  linkState,
  presenceShown,
  interestCount,
  interestMax,
  soundOn,
  onToggleSound,
}: {
  pending?: boolean;
  linkState?: GatewayLinkState;
  presenceShown?: boolean;
  interestCount?: number;
  interestMax: number;
  soundOn: boolean;
  onToggleSound: () => void;
}) {
  if (pending) {
    return (
      <div className="meters">
        <Skeleton className="h-4 w-24" />
      </div>
    );
  }
  const linkLabel =
    linkState === "online" ? "Online" : linkState === "reconnecting" ? "Reconnecting" : "Offline";
  const pct =
    interestCount != null && interestMax > 0
      ? Math.min(100, Math.round((interestCount / interestMax) * 100))
      : null;

  return (
    <div className="meters" aria-label="Status">
      {linkState ? (
        <div
          className="stat"
          role="status"
          aria-label={`Connection: ${linkLabel.toLowerCase()}`}
          data-state={linkState}
        >
          <span className="dot" aria-hidden />
          <span className="k">Link</span>
          <b>{linkLabel}</b>
        </div>
      ) : null}
      {presenceShown != null ? (
        <Link
          className="stat vis"
          to="/settings"
          aria-label={`Status ${presenceShown ? "shown" : "hidden"} to others. Change in You`}
        >
          <span className="k">Status</span>
          <b>{presenceShown ? "Shown" : "Hidden"}</b>
        </Link>
      ) : null}
      {interestCount != null ? (
        <div className="meter" style={{ ["--c" as string]: "var(--you)" }}>
          <div className="row">
            <span>Interests</span>
            <b>
              {interestCount}/{interestMax}
            </b>
          </div>
          <div className="bar">
            <i style={{ width: `${pct ?? 0}%` }} />
          </div>
        </div>
      ) : null}
      <button
        type="button"
        className="icon-btn"
        aria-pressed={soundOn}
        aria-label={soundOn ? "Sound effects on" : "Sound effects off"}
        onClick={onToggleSound}
      >
        {soundOn ? (
          <Volume2Icon strokeWidth={1.6} className="size-5" />
        ) : (
          <VolumeXIcon strokeWidth={1.6} className="size-5" />
        )}
      </button>
    </div>
  );
}

function VesperFrame({
  children,
  pending,
  ...props
}: AppShellProps & { pending?: boolean }) {
  const {
    active,
    paths,
    crewUnread,
    hideNav,
    navPending,
    subBar,
    linkState,
    presenceShown,
    interestCount,
    interestMax = 8,
    backgroundRefreshing,
  } = props;
  const p = { ...DEFAULT_PATHS, ...paths };
  const [soundOn, setSoundOn] = React.useState(() => loadDesignPreferences().soundEnabled);
  const shellPending = navPending || pending;

  React.useEffect(() => {
    const onPrefs = () => setSoundOn(loadDesignPreferences().soundEnabled);
    window.addEventListener("parity-design-prefs", onPrefs);
    return () => window.removeEventListener("parity-design-prefs", onPrefs);
  }, []);

  const auth = useAuth();
  const session = useSession();
  const toggleSound = () => {
    saveDesignPreferences({ soundEnabled: !soundOn });
    setSoundOn(!soundOn);
  };

  const warmTab = (id: NavDestination) => {
    prefetchSectionChunk(id);
    if (auth.accessToken && session.profile?.user_id) {
      prefetchSectionData(id, auth.accessToken, session.profile.user_id);
    }
  };

  const isActive = (id: NavDestination) => active === id;

  return (
    <>
      <div className="bg" aria-hidden />
      <div className="frame">
        <a href="#main-content" className="sr">
          Skip to content
        </a>

        {!hideNav ? (
          <header className="top">
            <Brand pending={shellPending} />
            <nav className="tabs" role="tablist" aria-label="Sections">
              {shellPending ? (
                <Skeleton className="h-8 w-48" />
              ) : (
                <>
                  <span className="keyhint" aria-hidden>
                    Q
                  </span>
                  {NAV.map((item) => (
                    <StationTab
                      key={item.id}
                      to={p[item.id]}
                      label={item.label}
                      active={isActive(item.id)}
                      count={item.id === "chats" ? crewUnread : undefined}
                      onWarm={() => warmTab(item.id)}
                    />
                  ))}
                  <span className="keyhint" aria-hidden>
                    E
                  </span>
                </>
              )}
            </nav>
            <Meters
              pending={shellPending}
              linkState={linkState}
              presenceShown={presenceShown}
              interestCount={interestCount}
              interestMax={interestMax}
              soundOn={soundOn}
              onToggleSound={toggleSound}
            />
          </header>
        ) : null}

        {!hideNav ? <RefreshBar active={backgroundRefreshing} /> : null}

        {subBar && !hideNav ? <div className="sub">{subBar}</div> : null}

        <main
          id="main-content"
          tabIndex={-1}
          className="outline-none"
        >
          {children}
        </main>

        {!hideNav ? (
          <nav className="bottom tabs" role="tablist" aria-label="Sections (mobile)">
            {shellPending ? (
              <Skeleton className="mx-auto h-12 w-full max-w-sm" />
            ) : (
              NAV.map((item) => (
                <StationTab
                  key={item.id}
                  to={p[item.id]}
                  label={item.label}
                  active={isActive(item.id)}
                  count={item.id === "chats" ? crewUnread : undefined}
                  onWarm={() => warmTab(item.id)}
                />
              ))
            )}
          </nav>
        ) : null}
      </div>
    </>
  );
}

export function AppNavSkeleton({ children }: { children?: React.ReactNode }) {
  return (
    <VesperFrame pending navPending>
      {children}
    </VesperFrame>
  );
}

export function AppShell(props: AppShellProps) {
  const { children, aside: _aside, meetStatus: _ms, hideMobileHeader: _hm, ...rest } = props;
  return <VesperFrame {...rest}>{children}</VesperFrame>;
}