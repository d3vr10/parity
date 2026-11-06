import { Link, useLocation } from "react-router-dom";
import { cn } from "../lib/utils";
import { Wordmark } from "./shell";

const tabs = [
  { to: "/queue", label: "Queue" },
  { to: "/chat", label: "Messages" },
  { to: "/settings", label: "Settings" },
] as const;

/** Page padding when the mobile bottom tab bar is shown (md+ uses shell default). */
export const APP_SHELL_NAV_PADDING =
  "pb-[calc(3.25rem+env(safe-area-inset-bottom))] md:pb-[max(2rem,env(safe-area-inset-bottom))]";

const linkClass = (active: boolean) =>
  cn(
    "block rounded-full px-4 py-2 text-sm font-medium transition-colors min-h-12 flex items-center",
    active ? "bg-primary/10 text-primary" : "text-muted-foreground hover:text-foreground",
  );

export function AppPageHeader({ className }: { className?: string }) {
  return (
    <header className={cn("flex items-center justify-between gap-6", className)}>
      <Wordmark />
      <AppHeaderNav className="hidden shrink-0 md:flex" />
    </header>
  );
}

export function AppHeaderNav({ className }: { className?: string }) {
  const { pathname } = useLocation();
  return (
    <nav className={cn("items-center gap-1", className)} aria-label="Primary">
      <ul className="flex flex-wrap items-center gap-1">
        {tabs.map(({ to, label }) => {
          const active = pathname === to || (to === "/chat" && pathname.startsWith("/chat/"));
          return (
            <li key={to}>
              <Link to={to} className={linkClass(active)}>
                {label}
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}

export function AppNav() {
  const { pathname } = useLocation();
  return (
    <nav
      className="fixed inset-x-0 bottom-0 z-30 border-t border-line bg-card/95 backdrop-blur-sm md:hidden"
      style={{ paddingBottom: "env(safe-area-inset-bottom, 0px)" }}
      aria-label="Primary"
    >
      <ul className="mx-auto flex max-w-md items-stretch justify-around px-4 py-2">
        {tabs.map(({ to, label }) => {
          const active = pathname === to || (to === "/chat" && pathname.startsWith("/chat/"));
          return (
            <li key={to}>
              <Link to={to} className={linkClass(active)}>
                {label}
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
