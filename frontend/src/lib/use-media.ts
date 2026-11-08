import { useEffect, useState } from "react";

export function useIsMobile(breakpointPx = 640) {
  const [mobile, setMobile] = useState(() =>
    typeof window !== "undefined" ? window.matchMedia(`(max-width: ${breakpointPx - 1}px)`).matches : true,
  );
  useEffect(() => {
    const mq = window.matchMedia(`(max-width: ${breakpointPx - 1}px)`);
    const fn = () => setMobile(mq.matches);
    fn();
    mq.addEventListener("change", fn);
    return () => mq.removeEventListener("change", fn);
  }, [breakpointPx]);
  return mobile;
}

export function useIsLgUp(breakpointPx = 1024) {
  const [lg, setLg] = useState(() =>
    typeof window !== "undefined" ? window.matchMedia(`(min-width: ${breakpointPx}px)`).matches : false,
  );
  useEffect(() => {
    const mq = window.matchMedia(`(min-width: ${breakpointPx}px)`);
    const fn = () => setLg(mq.matches);
    fn();
    mq.addEventListener("change", fn);
    return () => mq.removeEventListener("change", fn);
  }, [breakpointPx]);
  return lg;
}
