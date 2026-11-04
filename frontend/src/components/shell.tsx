import { Link } from "react-router-dom";
import type { ReactNode } from "react";
import { cn } from "../lib/utils";

export function Shell({
  children,
  className,
  dark,
}: {
  children: ReactNode;
  className?: string;
  dark?: boolean;
}) {
  return (
    <div
      className={cn(
        "min-h-dvh",
        dark ? "bg-call text-[#f6f1e8]" : "bg-background text-foreground",
        className,
      )}
    >
      <div className={cn("mx-auto flex min-h-dvh w-full max-w-md flex-col px-6 py-8", dark && "max-w-none px-0 py-0")}>
        {children}
      </div>
    </div>
  );
}

export function Wordmark() {
  return (
    <h1 className="font-display text-3xl font-semibold tracking-tight text-foreground">Parity</h1>
  );
}

export function SettingsLink() {
  return (
    <Link to="/settings" className="text-sm text-muted hover:text-foreground">
      Settings
    </Link>
  );
}
