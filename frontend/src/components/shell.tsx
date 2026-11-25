import { Link } from "react-router-dom";
import type { ReactNode } from "react";
import { cn } from "../lib/utils";
import { ParityWordmark } from "./parity/parity-logo";

/** Scrollable page content inside AppShell main (max width + safe padding). */
export function Shell({
  children,
  className,
  grain: _grain,
  stage,
  /** When true, drop horizontal padding for full-bleed (e.g. call stage). */
  fullBleed,
}: {
  children: ReactNode;
  className?: string;
  /** Extra paper grain on this block (global grain is already on body). */
  grain?: boolean;
  stage?: boolean;
  fullBleed?: boolean;
}) {
  return (
    <div
      className={cn(
        "page flex min-h-0 flex-1 flex-col",
        stage && "bg-background",
        fullBleed && "!p-0",
        className,
      )}
    >
      {children}
    </div>
  );
}

export function Wordmark({ className }: { className?: string }) {
  return <ParityWordmark size="md" className={className} />;
}

export function SettingsLink() {
  return (
    <Link
      to="/settings"
      className="press focus-ring inline-flex min-h-12 min-w-12 items-center justify-center text-sm text-muted-foreground hover:text-foreground"
      aria-label="Settings"
    >
      Settings
    </Link>
  );
}
