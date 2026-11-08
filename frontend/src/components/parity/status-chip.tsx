import type * as React from "react";
import { cva, type VariantProps } from "class-variance-authority";
import { cn } from "../../lib/utils";

const statusChipVariants = cva(
  "inline-flex h-7 shrink-0 items-center gap-1.5 whitespace-nowrap rounded-full px-2.5 text-caption font-bold [&_svg]:size-3.5 [&_svg]:shrink-0",
  {
    variants: {
      tone: {
        neutral: "bg-muted text-muted-foreground",
        you: "bg-you-tint text-you-ink",
        them: "bg-them-tint text-them-ink",
        alert: "bg-alert-tint text-alert-ink",
        outline: "border border-border bg-card text-foreground",
      },
    },
    defaultVariants: { tone: "neutral" },
  },
);

const DOT_TONE = {
  neutral: "bg-muted-foreground",
  you: "bg-you",
  them: "bg-them",
  alert: "bg-alert",
  outline: "bg-foreground",
} as const;

type StatusChipProps = React.ComponentProps<"span"> &
  VariantProps<typeof statusChipVariants> & {
    icon?: React.ReactNode;
    dot?: boolean;
  };

export function StatusChip({ tone = "neutral", icon, dot, className, children, ...props }: StatusChipProps) {
  return (
    <span className={cn(statusChipVariants({ tone }), className)} {...props}>
      {dot && <span aria-hidden className={cn("size-1.5 rounded-full", DOT_TONE[tone ?? "neutral"])} />}
      {icon}
      {children}
    </span>
  );
}

export { statusChipVariants };
