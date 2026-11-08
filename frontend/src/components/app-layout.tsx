import { type ReactNode, useMemo } from "react";
import { matchPath, useLocation } from "react-router-dom";
import { AppShell, type MeetStatus, type NavDestination } from "./parity";
import { useTheme } from "../lib/theme";
import { useSession } from "../SessionContext";

export function AuthenticatedAppLayout({ children }: { children: ReactNode }) {
  const { theme, toggleTheme } = useTheme();
  const { pathname } = useLocation();
  const session = useSession();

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

  return (
    <AppShell
      theme={theme}
      onThemeToggle={toggleTheme}
      active={active}
      meetStatus={meetStatus}
      hideNav={immersive}
      hideMobileHeader={immersive}
      navPending={session.profileLoading}
    >
      <div className="paper-grain flex min-h-0 flex-1 flex-col">{children}</div>
    </AppShell>
  );
}
