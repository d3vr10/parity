import { cn } from "../lib/utils";

export function ParityMark({
  matched = false,
  className,
}: {
  matched?: boolean;
  className?: string;
}) {
  const youY = matched ? 16 : 19;
  const themY = matched ? 16 : 11;
  return (
    <svg
      viewBox="0 0 32 32"
      className={cn("h-8 w-8 shrink-0", className)}
      aria-hidden
    >
      <title>parity</title>
      <circle cx="11" cy={youY} r="9" fill="var(--saffron)" />
      <circle cx="21" cy={themY} r="9" fill="var(--lagoon)" />
    </svg>
  );
}
