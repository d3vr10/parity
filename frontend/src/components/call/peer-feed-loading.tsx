import { VideoIcon } from "lucide-react";
import { cn } from "../../lib/utils";

export function PeerFeedLoading({ who }: { who: "you" | "them" }) {
  return (
    <div
      className="pointer-events-none absolute inset-0 z-10 overflow-hidden"
      role="status"
      aria-live="polite"
    >
      <span className="sr-only">
        {who === "you" ? "Your camera is starting" : "Waiting for their video"}
      </span>
      <div className="absolute top-1/2 left-1/2 size-12 -translate-x-1/2 -translate-y-1/2">
        <span
          className={cn(
            "absolute inset-0 rounded-full opacity-80",
            who === "you" ? "bg-you/25" : "bg-them/25",
          )}
        />
        <VideoIcon
          className={cn(
            "absolute top-1/2 left-1/2 size-5 -translate-x-1/2 -translate-y-1/2",
            who === "you" ? "text-you" : "text-them",
          )}
          aria-hidden
        />
        {[0, 1, 2].map((i) => (
          <span
            key={i}
            className={cn(
              "peer-pulse-ring absolute top-1/2 left-1/2 size-12 rounded-full border-2",
              who === "you" ? "border-you" : "border-them",
            )}
            style={{ animationDelay: `${i}s` }}
            aria-hidden
          />
        ))}
      </div>
    </div>
  );
}
