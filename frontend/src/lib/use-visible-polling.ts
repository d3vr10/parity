import { useEffect, useRef } from "react";

/** Runs fn immediately, then on an interval; faster while the tab is visible, with refresh on focus. */
export function useVisiblePolling(
  fn: () => void,
  visibleMs: number,
  hiddenMs: number,
  deps: readonly unknown[],
) {
  const fnRef = useRef(fn);
  fnRef.current = fn;

  useEffect(() => {
    const run = () => fnRef.current();

    run();
    let timer = window.setInterval(run, visibleMs);

    const reschedule = () => {
      window.clearInterval(timer);
      const ms = document.visibilityState === "visible" ? visibleMs : hiddenMs;
      timer = window.setInterval(run, ms);
    };

    const onVisibility = () => {
      run();
      reschedule();
    };

    window.addEventListener("focus", run);
    document.addEventListener("visibilitychange", onVisibility);

    return () => {
      window.clearInterval(timer);
      window.removeEventListener("focus", run);
      document.removeEventListener("visibilitychange", onVisibility);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- caller controls when to reset the schedule
  }, deps);
}
