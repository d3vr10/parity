import { useEffect, useState } from "react";

/** Remaining milliseconds until an absolute deadline. Never negative. */
export function remainingMs(untilMs: number | null | undefined, now = Date.now()): number {
  if (untilMs == null || !Number.isFinite(untilMs)) {
    return 0;
  }
  return Math.max(0, untilMs - now);
}

export function parseDeadlineMs(iso: string | undefined | null): number | null {
  if (!iso) {
    return null;
  }
  const t = Date.parse(iso);
  return Number.isNaN(t) ? null : t;
}

function formatMmSs(ms: number): string {
  const sec = Math.max(0, Math.ceil(ms / 1000));
  const m = Math.floor(sec / 60);
  const s = sec % 60;
  return `${m}:${s.toString().padStart(2, "0")}`;
}

/** Local countdown from a wall-clock deadline. Does not poll the server. */
export function useDeadlineClock(untilMs: number | null, tickMs = 250) {
  const [now, setNow] = useState(() => Date.now());
  const left = remainingMs(untilMs, now);

  useEffect(() => {
    if (untilMs == null || remainingMs(untilMs) <= 0) {
      return;
    }
    const id = window.setInterval(() => {
      const n = Date.now();
      setNow(n);
      if (remainingMs(untilMs, n) <= 0) {
        window.clearInterval(id);
      }
    }, tickMs);
    return () => window.clearInterval(id);
  }, [untilMs, tickMs]);

  return {
    remainingMs: left,
    remainingSec: Math.ceil(left / 1000),
    label: formatMmSs(left),
    active: left > 0,
  };
}
