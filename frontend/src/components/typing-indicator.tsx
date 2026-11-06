import type { RefObject } from "react";
import { cn } from "../lib/utils";

export function TypingIndicator({ bubbleRef }: { bubbleRef?: RefObject<HTMLDivElement | null> }) {
  return (
    <div
      ref={bubbleRef}
      className={cn(
        "mr-auto flex items-center gap-1.5 rounded-[18px] rounded-bl-[6px] bg-them-tint px-4 py-3",
      )}
      role="status"
      aria-live="polite"
    >
      <span className="sr-only">Typing</span>
      {[0, 1, 2].map((i) => (
        <span
          key={i}
          data-dot
          className="h-1.5 w-1.5 rounded-full bg-[var(--lagoon-deep)]/70"
          style={{ transform: "translateY(0)", opacity: 0.5 }}
        />
      ))}
    </div>
  );
}
