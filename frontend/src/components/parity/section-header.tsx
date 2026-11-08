import type * as React from "react";
import { cn } from "../../lib/utils";

type SectionHeaderProps = {
  title: React.ReactNode;
  eyebrow?: React.ReactNode;
  description?: React.ReactNode;
  action?: React.ReactNode;
  size?: "page" | "section";
  /** `start` = full-width stacked, left-aligned (e.g. Meet queue). Default = title row + optional action. */
  align?: "between" | "start";
  as?: "h1" | "h2" | "h3";
  id?: string;
  className?: string;
};

export function SectionHeader({
  title,
  eyebrow,
  description,
  action,
  size = "section",
  align = "between",
  as,
  id,
  className,
}: SectionHeaderProps) {
  const Heading = as ?? (size === "page" ? "h1" : "h2");
  return (
    <header
      className={cn(
        "gap-4",
        align === "start" ? "flex w-full flex-col items-start" : "flex items-end justify-between",
        className,
      )}
    >
      <div className={cn("flex min-w-0 flex-col gap-1.5", align === "start" && "w-full text-left")}>
        {eyebrow && (
          <p className="text-caption font-bold uppercase tracking-[0.08em] text-muted-foreground">{eyebrow}</p>
        )}
        <Heading
          id={id}
          className={cn(
            "font-semibold text-foreground",
            size === "page" ? "text-display-lg md:text-display-xl" : "text-display-md",
          )}
        >
          {title}
        </Heading>
        {description && (
          <p
            className={cn(
              "max-w-prose text-pretty text-muted-foreground",
              size === "page" ? "text-body-lg" : "text-body",
            )}
          >
            {description}
          </p>
        )}
      </div>
      {action && <div className={cn("shrink-0", align === "start" && "w-full")}>{action}</div>}
    </header>
  );
}
