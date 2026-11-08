import type * as React from "react";
import { MessageCircleIcon, UserRoundIcon } from "lucide-react";
import { motion, useReducedMotion } from "motion/react";
import { NavLink } from "react-router-dom";
import { ParityLogo, ParityWordmark } from "./parity-logo";
import { ThemeToggle } from "./theme-toggle";
import { Skeleton } from "../ui/skeleton";
import type { Theme } from "../../lib/theme";
import { cn } from "../../lib/utils";

export type NavDestination = "meet" | "chats" | "you";
export type MeetStatus = "idle" | "searching" | "live";

type AppShellProps = {
  children: React.ReactNode;
  theme: Theme;
  onThemeToggle: () => void;
  active?: NavDestination;
  paths?: Partial<Record<NavDestination, string>>;
  unread?: { chats?: boolean; you?: boolean };
  meetStatus?: MeetStatus;
  aside?: React.ReactNode;
  hideNav?: boolean;
  hideMobileHeader?: boolean;
  /** Pulse the rail / header / tab bar instead of live destinations. */
  navPending?: boolean;
};

const DEFAULT_PATHS: Record<NavDestination, string> = { meet: "/queue", chats: "/chat", you: "/settings" };
const CALM = [0.2, 0.7, 0.2, 1] as const;

type DotState = { className: string; label: string } | null;

function dotFor(id: NavDestination, unread: AppShellProps["unread"], meetStatus: MeetStatus): DotState {
  if (id === "chats" && unread?.chats) return { className: "bg-them", label: "New messages" };
  if (id === "you" && unread?.you) return { className: "bg-alert", label: "Needs attention" };
  if (id === "meet" && meetStatus === "searching") return { className: "bg-you", label: "Looking for someone" };
  if (id === "meet" && meetStatus === "live") return { className: "bg-them", label: "In a conversation" };
  return null;
}

function NavDot({ dot, className }: { dot: DotState; className?: string }) {
  if (!dot) return null;
  return (
    <>
      <span aria-hidden className={cn("absolute size-2.5 rounded-full ring-2 ring-card", dot.className, className)} />
      <span className="sr-only">{`, ${dot.label}`}</span>
    </>
  );
}

function RailItemSkeleton({ meet }: { meet?: boolean }) {
  return (
    <div className="flex w-[76px] flex-col items-center justify-center gap-1 rounded-panel py-2.5">
      <Skeleton className={meet ? "size-12 rounded-full" : "size-6 rounded-md"} />
      <Skeleton className="h-2.5 w-8 rounded-full" />
    </div>
  );
}

function BarItemSkeleton({ meet }: { meet?: boolean }) {
  return (
    <div className="flex h-16 min-w-16 flex-1 flex-col items-center justify-center gap-1">
      <Skeleton className={meet ? "size-11 rounded-full" : "size-6 rounded-md"} />
      {meet ? null : <Skeleton className="h-2.5 w-8 rounded-full" />}
    </div>
  );
}

export function AppNavSkeleton({ children }: { children?: React.ReactNode }) {
  return (
    <div className="flex min-h-dvh">
      <div
        aria-hidden
        className="sticky top-0 hidden h-dvh w-[100px] shrink-0 flex-col items-center gap-8 border-r border-border bg-card/55 py-6 backdrop-blur-sm md:flex"
      >
        <Skeleton className="h-[22px] w-[33px] rounded-full" />
        <div className="flex flex-col items-center gap-2">
          <RailItemSkeleton meet />
          <RailItemSkeleton />
          <RailItemSkeleton />
        </div>
        <Skeleton className="mt-auto size-12 rounded-full" />
      </div>
      <div className="flex min-w-0 flex-1 flex-col">
        <header
          aria-hidden
          className="sticky top-0 z-30 flex items-center justify-between bg-background/85 px-5 pt-[env(safe-area-inset-top)] backdrop-blur-md md:hidden"
        >
          <div className="flex h-14 items-center">
            <Skeleton className="h-6 w-24 rounded-full" />
          </div>
          <Skeleton className="size-12 rounded-full" />
        </header>
        <div className="flex min-w-0 flex-1 flex-col pb-nav-safe md:pb-0">{children}</div>
      </div>
      <div
        aria-hidden
        className="pointer-events-none fixed inset-x-0 bottom-0 z-40 flex justify-center px-4 pb-[max(env(safe-area-inset-bottom),12px)] md:hidden"
      >
        <div className="flex w-full max-w-[360px] items-center rounded-[28px] border border-border/80 bg-card/92 p-1 shadow-lift backdrop-blur-md">
          <BarItemSkeleton />
          <BarItemSkeleton meet />
          <BarItemSkeleton />
        </div>
      </div>
    </div>
  );
}

function MeetGlyph({ active, size }: { active: boolean; size: "bar" | "rail" }) {
  return (
    <span
      className={cn(
        "relative inline-flex items-center justify-center rounded-full bg-primary shadow-soft transition-shadow duration-200 ease-calm",
        size === "bar" ? "size-11" : "size-12",
        active && "ring-2 ring-you ring-offset-2 ring-offset-card",
      )}
    >
      <ParityLogo size={size === "bar" ? 15 : 16} lensClassName="fill-primary-foreground" />
    </span>
  );
}

type ItemConfig = { id: NavDestination; label: string; icon?: typeof MessageCircleIcon };
const ITEMS: Record<NavDestination, ItemConfig> = {
  meet: { id: "meet", label: "Meet" },
  chats: { id: "chats", label: "Chats", icon: MessageCircleIcon },
  you: { id: "you", label: "You", icon: UserRoundIcon },
};

function NavItem({
  item,
  to,
  forcedActive,
  dot,
  layout,
}: {
  item: ItemConfig;
  to: string;
  forcedActive?: boolean;
  dot: DotState;
  layout: "bar" | "rail";
}) {
  const reduce = useReducedMotion();
  const Icon = item.icon;
  return (
    <NavLink
      to={to}
      className={cn(
        "press focus-ring relative flex cursor-pointer flex-col items-center justify-center gap-1 text-muted-foreground hover:text-foreground",
        layout === "bar" ? "h-16 min-w-16 flex-1 rounded-[22px]" : "w-[76px] rounded-panel py-2.5",
      )}
    >
      {({ isActive: routeActive }) => {
        const isActive = forcedActive ?? routeActive;
        return (
          <>
            {isActive && item.id !== "meet" && (
              <motion.span
                layoutId={`nav-pill-${layout}`}
                className={cn("absolute bg-muted", layout === "bar" ? "inset-1 rounded-[18px]" : "inset-0 rounded-panel")}
                transition={{ duration: reduce ? 0 : 0.22, ease: CALM }}
                aria-hidden
              />
            )}
            <span className="relative inline-flex">
              {item.id === "meet" ? (
                <MeetGlyph active={isActive} size={layout} />
              ) : (
                Icon && (
                  <Icon className={cn("size-6", isActive && "text-foreground")} strokeWidth={isActive ? 2.25 : 1.75} aria-hidden />
                )
              )}
              <NavDot dot={dot} className={item.id === "meet" ? "-right-0.5 -top-0.5" : "-right-1 -top-0.5"} />
            </span>
            <span
              className={cn(
                "relative text-caption leading-none",
                isActive ? "font-bold text-foreground" : "font-normal",
                item.id === "meet" && layout === "bar" && "sr-only",
              )}
            >
              {item.label}
            </span>
          </>
        );
      }}
    </NavLink>
  );
}

export function AppShell({
  children,
  theme,
  onThemeToggle,
  active,
  paths,
  unread,
  meetStatus = "idle",
  aside,
  hideNav,
  hideMobileHeader,
  navPending,
}: AppShellProps) {
  const p = { ...DEFAULT_PATHS, ...paths };
  const itemProps = (id: NavDestination) => ({
    item: ITEMS[id],
    to: p[id],
    forcedActive: active ? active === id : undefined,
    dot: dotFor(id, unread, meetStatus),
  });

  return (
    <div className="flex min-h-dvh">
      <a
        href="#main-content"
        className="focus-ring sr-only z-[60] rounded-control bg-card px-4 py-3 font-bold shadow-lift focus:not-sr-only focus:fixed focus:left-4 focus:top-4"
      >
        Skip to content
      </a>

      {!hideNav && (
        <nav
          aria-label="Primary"
          className="sticky top-0 hidden h-dvh w-[100px] shrink-0 flex-col items-center gap-8 border-r border-border bg-card/55 py-6 backdrop-blur-sm md:flex"
        >
          {navPending ? (
            <>
              <Skeleton className="h-[22px] w-[33px] rounded-full" />
              <div className="flex flex-col items-center gap-2">
                <RailItemSkeleton meet />
                <RailItemSkeleton />
                <RailItemSkeleton />
              </div>
              <Skeleton className="mt-auto size-12 rounded-full" />
            </>
          ) : (
            <>
              <ParityLogo size={22} title="Parity" />
              <div className="flex flex-col items-center gap-2">
                <NavItem layout="rail" {...itemProps("meet")} />
                <NavItem layout="rail" {...itemProps("chats")} />
                <NavItem layout="rail" {...itemProps("you")} />
              </div>
              <div className="mt-auto">
                <ThemeToggle theme={theme} onToggle={onThemeToggle} />
              </div>
            </>
          )}
        </nav>
      )}

      <div className="flex min-w-0 flex-1 flex-col">
        {!hideMobileHeader && (
          <header className="sticky top-0 z-30 flex items-center justify-between bg-background/85 px-5 pt-[env(safe-area-inset-top)] backdrop-blur-md md:hidden">
            {navPending ? (
              <>
                <div className="flex h-14 items-center">
                  <Skeleton className="h-6 w-24 rounded-full" />
                </div>
                <Skeleton className="size-12 rounded-full" />
              </>
            ) : (
              <>
                <div className="flex h-14 items-center">
                  <ParityWordmark size="sm" />
                </div>
                <ThemeToggle theme={theme} onToggle={onThemeToggle} className="-mr-3" />
              </>
            )}
          </header>
        )}
        <main
          id="main-content"
          tabIndex={-1}
          className={cn("flex min-w-0 flex-1 flex-col outline-none", !hideNav && "pb-nav-safe md:pb-0")}
        >
          {children}
        </main>
      </div>

      {aside && (
        <aside className="sticky top-0 hidden h-dvh w-[340px] shrink-0 overflow-y-auto border-l border-border bg-card/40 xl:block">
          {aside}
        </aside>
      )}

      {!hideNav && (
        <nav
          aria-label="Primary"
          className="pointer-events-none fixed inset-x-0 bottom-0 z-40 flex justify-center px-4 pb-[max(env(safe-area-inset-bottom),12px)] md:hidden"
        >
          <div className="pointer-events-auto flex w-full max-w-[360px] items-center rounded-[28px] border border-border/80 bg-card/92 p-1 shadow-lift backdrop-blur-md">
            {navPending ? (
              <>
                <BarItemSkeleton />
                <BarItemSkeleton meet />
                <BarItemSkeleton />
              </>
            ) : (
              <>
                <NavItem layout="bar" {...itemProps("chats")} />
                <NavItem layout="bar" {...itemProps("meet")} />
                <NavItem layout="bar" {...itemProps("you")} />
              </>
            )}
          </div>
        </nav>
      )}
    </div>
  );
}
