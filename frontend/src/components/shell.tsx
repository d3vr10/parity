import { Link } from "react-router-dom";
import type { ReactNode } from "react";
import { cn } from "../lib/utils";
import { ParityMark } from "./parity-mark";

export function Shell({
  children,
  className,
  grain,
  stage,
}: {
  children: ReactNode;
  className?: string;
  grain?: boolean;
  stage?: boolean;
}) {
  return (
    <div
      className={cn(
        "min-h-dvh min-h-[100dvh] bg-background text-foreground",
        grain && "shell-grain",
        stage && "bg-[var(--mist)] dark:bg-[#0f1530]",
        className,
      )}
    >
      <div
        className={cn(
          "mx-auto flex min-h-dvh w-full max-w-md flex-col px-6 py-8 pb-[max(2rem,env(safe-area-inset-bottom))] pt-[max(2rem,env(safe-area-inset-top))]",
          stage && "max-w-none px-0 py-0",
          "lg:max-w-5xl",
        )}
      >
        {children}
      </div>
    </div>
  );
}

export function Wordmark({ className }: { className?: string }) {
  return (
    <div className={cn("flex items-center gap-2", className)}>
      <ParityMark />
      <span className="font-display text-[28px] font-semibold tracking-tight text-foreground lowercase">
        parity
      </span>
    </div>
  );
}

export function SettingsLink() {
  return (
    <Link
      to="/settings"
      className="inline-flex min-h-12 min-w-12 items-center justify-center text-sm text-muted-foreground hover:text-foreground"
      aria-label="Settings"
    >
      Settings
    </Link>
  );
}
