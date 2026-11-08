import type * as React from "react";
import { cn } from "../../lib/utils";

export type EmptyStateIllustration = "waiting" | "connected" | "quiet";

function TwoCircleIllustration({ variant }: { variant: EmptyStateIllustration }) {
  return (
    <svg viewBox="0 0 160 112" className="h-28 w-40" aria-hidden>
      <ellipse cx="80" cy="96" rx="58" ry="7" className="fill-muted" />
      {variant === "waiting" && (
        <>
          <circle cx="56" cy="52" r="30" className="fill-you-tint stroke-you" strokeWidth={2} />
          <circle cx="56" cy="52" r="6" className="fill-you" />
          <circle
            cx="110"
            cy="52"
            r="26"
            fill="none"
            className="stroke-muted-foreground"
            strokeWidth={1.75}
            strokeDasharray="5 4"
            strokeLinecap="round"
          />
          <path d="M86 52h4m4 0h2" className="stroke-muted-foreground" strokeWidth={2} strokeLinecap="round" />
        </>
      )}
      {variant === "connected" && (
        <>
          <circle cx="62" cy="52" r="30" className="fill-you-tint stroke-you" strokeWidth={2} />
          <circle cx="98" cy="52" r="30" className="fill-them-tint stroke-them" strokeWidth={2} />
          <path d="M80 28a30 30 0 0 1 0 48a30 30 0 0 1 0-48Z" className="fill-foreground/85" />
        </>
      )}
      {variant === "quiet" && (
        <>
          <circle
            cx="62"
            cy="52"
            r="28"
            fill="none"
            className="stroke-muted-foreground/70"
            strokeWidth={1.75}
            strokeDasharray="5 4"
            strokeLinecap="round"
          />
          <circle
            cx="98"
            cy="52"
            r="28"
            fill="none"
            className="stroke-muted-foreground/70"
            strokeWidth={1.75}
            strokeDasharray="5 4"
            strokeLinecap="round"
          />
        </>
      )}
    </svg>
  );
}

type EmptyStateProps = {
  title: React.ReactNode;
  body?: React.ReactNode;
  illustration?: EmptyStateIllustration;
  action?: React.ReactNode;
  secondaryAction?: React.ReactNode;
  size?: "default" | "compact";
  className?: string;
  headingLevel?: "h2" | "h3";
};

export function EmptyState({
  title,
  body,
  illustration = "waiting",
  action,
  secondaryAction,
  size = "default",
  className,
  headingLevel = "h2",
}: EmptyStateProps) {
  const Heading = headingLevel;
  return (
    <div
      className={cn(
        "mx-auto flex max-w-sm flex-col items-center text-center",
        size === "default" ? "gap-5 px-6 py-12" : "gap-4 px-4 py-8",
        className,
      )}
    >
      <TwoCircleIllustration variant={illustration} />
      <div className="flex flex-col gap-2">
        <Heading className={cn("font-semibold text-foreground", size === "default" ? "text-display-md" : "text-title")}>
          {title}
        </Heading>
        {body && <p className="text-pretty text-body text-muted-foreground">{body}</p>}
      </div>
      {(action || secondaryAction) && (
        <div className="flex w-full flex-col items-center gap-2 sm:w-auto sm:flex-row">
          {action}
          {secondaryAction}
        </div>
      )}
    </div>
  );
}
