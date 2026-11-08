import { useId } from "react";
import { cn } from "../../lib/utils";

type ParityLogoProps = {
  size?: number;
  className?: string;
  lensClassName?: string;
  title?: string;
};

/** The two-circle mark: saffron (you) meets lagoon (them); the overlap is the conversation. */
export function ParityLogo({ size = 28, className, lensClassName = "fill-foreground", title }: ParityLogoProps) {
  const clipId = useId();
  return (
    <svg
      viewBox="0 0 36 24"
      width={(size * 36) / 24}
      height={size}
      role={title ? "img" : undefined}
      aria-label={title}
      aria-hidden={title ? undefined : true}
      className={cn("shrink-0", className)}
    >
      <defs>
        <clipPath id={clipId}>
          <circle cx="12" cy="12" r="10" />
        </clipPath>
      </defs>
      <circle cx="12" cy="12" r="10" className="fill-you" />
      <circle cx="24" cy="12" r="10" className="fill-them" />
      <circle cx="24" cy="12" r="10" clipPath={`url(#${clipId})`} className={lensClassName} />
    </svg>
  );
}

const WORDMARK_SIZES = {
  sm: { mark: 18, text: "text-[1.125rem]" },
  md: { mark: 22, text: "text-[1.375rem]" },
  lg: { mark: 34, text: "text-display-lg" },
} as const;

export function ParityWordmark({
  size = "md",
  className,
}: {
  size?: keyof typeof WORDMARK_SIZES;
  className?: string;
}) {
  const s = WORDMARK_SIZES[size];
  return (
    <span className={cn("inline-flex items-center gap-2 text-foreground", className)}>
      <ParityLogo size={s.mark} />
      <span className={cn("font-display font-semibold leading-none tracking-[-0.03em] lowercase", s.text)}>parity</span>
    </span>
  );
}
