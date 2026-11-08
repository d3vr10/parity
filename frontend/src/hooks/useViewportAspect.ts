import { useEffect, useState } from "react";

function readAspect() {
  if (typeof window === "undefined") {
    return 9 / 16;
  }
  const { innerWidth, innerHeight } = window;
  return innerHeight > 0 ? innerWidth / innerHeight : 9 / 16;
}

/** Viewport width/height; updates on resize and orientationchange (throttled). */
export function useViewportAspect() {
  const [aspect, setAspect] = useState(readAspect);

  useEffect(() => {
    let timer: ReturnType<typeof setTimeout> | null = null;
    const sync = () => {
      setAspect(readAspect());
    };
    const onResize = () => {
      if (timer) {
        return;
      }
      timer = setTimeout(() => {
        timer = null;
        sync();
      }, 100);
    };
    sync();
    window.addEventListener("resize", onResize);
    window.addEventListener("orientationchange", onResize);
    return () => {
      if (timer) {
        clearTimeout(timer);
      }
      window.removeEventListener("resize", onResize);
      window.removeEventListener("orientationchange", onResize);
    };
  }, []);

  return aspect;
}
