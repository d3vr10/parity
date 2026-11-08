import { Link } from "react-router-dom";
import type { ReactNode } from "react";
import { cn } from "../lib/utils";
import { ParityWordmark } from "./parity/parity-logo";

/** Scrollable page content inside AppShell main (max width + safe padding). */
export function Shell({
  children,
  className,
  grain,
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
        "flex min-h-0 flex-1 flex-col text-foreground motion-safe:animate-in motion-safe:fade-in motion-safe:duration-200",
        grain && "paper-grain",
        stage && "bg-background",
        !fullBleed && "mx-auto w-full max-w-2xl px-4 py-6 md:px-8 md:py-10",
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
