import { useEffect, useState } from "react";
import { motion, useReducedMotion } from "motion/react";
import { Button } from "./ui/button";

export type SearchTrackProps = {
  waitSeconds: number;
  /** When set, elapsed time ticks locally so the UI does not freeze if status polls stall. */
  joinedAt?: string;
  widening: boolean;
  relaxationEnabled: boolean;
  /** Server suggests broadening preference-based matching (no hard pair found ~60s). */
  noMatchSuggestWiden?: boolean;
  preferSoftMatch?: boolean;
  onWiden?: () => void;
  onEnableSoftMatch?: () => void;
};

function formatElapsed(seconds: number) {
  const minutes = Math.floor(seconds / 60);
  const remainingSeconds = Math.max(0, seconds % 60);
  return `${minutes}:${remainingSeconds.toString().padStart(2, "0")}`;
}

function SearchMark({ reducedMotion }: { reducedMotion: boolean }) {
  return (
    <div className="relative flex h-40 w-40 items-center justify-center" aria-hidden="true">
      <motion.div
        className="absolute h-32 w-32 rounded-full border border-primary/15 bg-primary/5"
        animate={
          reducedMotion
            ? { opacity: [0.35, 0.6, 0.35], scale: [0.9, 1, 0.9] }
            : { opacity: [0.2, 0.5, 0.2], scale: [0.82, 1.08, 0.82] }
        }
        transition={{
          duration: reducedMotion ? 4 : 6,
          repeat: Infinity,
          ease: "easeInOut",
        }}
      />
      <motion.svg
        viewBox="0 0 32 32"
        className="relative h-32 w-32 overflow-visible"
        animate={reducedMotion ? { opacity: [0.78, 1, 0.78] } : { rotate: [0, 4, -4, 0] }}
        transition={{
          duration: reducedMotion ? 3.5 : 7,
          repeat: Infinity,
          ease: "easeInOut",
        }}
      >
        <motion.circle
          cx="11"
          cy="19"
          r="9"
          className="fill-you"
          animate={reducedMotion ? undefined : { cx: [11, 13, 10, 11], cy: [19, 16, 18, 19] }}
          transition={{ duration: 7, repeat: Infinity, ease: "easeInOut" }}
        />
        <motion.circle
          cx="21"
          cy="11"
          r="9"
          className="fill-them"
          animate={reducedMotion ? undefined : { cx: [21, 19, 22, 21], cy: [11, 15, 12, 11] }}
          transition={{ duration: 7, repeat: Infinity, ease: "easeInOut" }}
        />
      </motion.svg>
    </div>
  );
}

function useElapsedSeconds(waitSeconds: number, joinedAt?: string) {
  const [elapsed, setElapsed] = useState(waitSeconds);
  useEffect(() => {
    if (!joinedAt) {
      setElapsed(waitSeconds);
      return;
    }
    const joinedMs = Date.parse(joinedAt);
    if (Number.isNaN(joinedMs)) {
      setElapsed(waitSeconds);
      return;
    }
    const tick = () => setElapsed(Math.max(0, Math.floor((Date.now() - joinedMs) / 1000)));
    tick();
    const id = window.setInterval(tick, 1000);
    return () => window.clearInterval(id);
  }, [joinedAt, waitSeconds]);
  return joinedAt ? elapsed : waitSeconds;
}

export function SearchTrack({
  waitSeconds,
  joinedAt,
  widening,
  relaxationEnabled,
  noMatchSuggestWiden = false,
  preferSoftMatch = false,
  onWiden,
  onEnableSoftMatch,
}: SearchTrackProps) {
  const reducedMotion = useReducedMotion() ?? false;
  const elapsed = useElapsedSeconds(waitSeconds, joinedAt);
  const stage = widening
    ? "Widening the search"
    : elapsed >= 15 && !relaxationEnabled
      ? "Search stays narrow."
      : "Finding someone who fits";
  const showSoftMatch = Boolean(
    noMatchSuggestWiden && !preferSoftMatch && onEnableSoftMatch,
  );
  const showWiden =
    elapsed >= 15 && !relaxationEnabled && !widening && Boolean(onWiden);

  return (
    <section className="flex w-full max-w-sm flex-col items-start gap-5" aria-label="Match search">
      <SearchMark reducedMotion={reducedMotion} />
      <div className="flex w-full flex-col gap-1">
        <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
          <h2 className="font-display text-[28px] font-semibold tracking-tight text-foreground">
            Looking for someone
          </h2>
          <time className="tabular-nums text-sm text-muted-foreground" dateTime={`PT${elapsed}S`}>
            {formatElapsed(elapsed)}
          </time>
        </div>
        <div className="min-h-11" role="status" aria-live="polite">
          <motion.p
            key={stage}
            initial={reducedMotion ? { opacity: 0 } : { opacity: 0, y: 5 }}
            animate={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.2 }}
            className="pt-1 text-sm text-muted-foreground"
          >
            {stage}
            {showWiden ? (
              <>
                {" "}
                <Button
                  type="button"
                  variant="link"
                  size="sm"
                  className="h-auto min-h-11 px-1 align-baseline text-primary"
                  onClick={onWiden}
                >
                  Widen it
                </Button>
              </>
            ) : null}
          </motion.p>
        </div>
      </div>
      <div className="flex min-h-36 w-full flex-col gap-4">
        {showSoftMatch ? (
          <motion.div
            layout
            initial={false}
            animate={{ opacity: 1, y: 0 }}
            className="rounded-[var(--radius-panel)] border border-border bg-card p-5"
          >
            <p className="text-sm leading-6 text-muted-foreground">
              No one in the queue matches your preferences yet. Allow softer matches to find someone
              sooner.
            </p>
            <Button
              type="button"
              variant="outline"
              className="mt-4 min-h-11 w-full sm:w-auto"
              onClick={onEnableSoftMatch}
            >
              Allow softer matches
            </Button>
          </motion.div>
        ) : null}
      </div>
    </section>
  );
}
