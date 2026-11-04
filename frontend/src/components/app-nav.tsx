import { Link, useLocation } from "react-router-dom";
import { cn } from "../lib/utils";

const tabs = [
  { to: "/queue", label: "Queue" },
  { to: "/chat", label: "Messages" },
  { to: "/settings", label: "Settings" },
] as const;

export function AppNav() {
  const { pathname } = useLocation();
  return (
    <nav
      className="fixed inset-x-0 bottom-0 z-30 border-t border-border bg-card/95 backdrop-blur-sm"
      aria-label="Primary"
    >
      <ul className="mx-auto flex max-w-md items-stretch justify-around px-4 py-2">
        {tabs.map(({ to, label }) => {
          const active = pathname === to || (to === "/chat" && pathname.startsWith("/chat/"));
          return (
            <li key={to}>
              <Link
                to={to}
                className={cn(
                  "block rounded-full px-4 py-2 text-sm font-medium transition-colors",
                  active ? "bg-primary/10 text-primary" : "text-muted hover:text-foreground",
                )}
              >
                {label}
              </Link>
            </li>
          );
        })}
      </ul>
    </nav>
  );
}
