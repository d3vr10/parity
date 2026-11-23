import { useEffect, useState } from "react";

/** Sets --vvh on documentElement from visualViewport when the keyboard opens. */
export function useVisualViewportHeight() {
  const [keyboardLikely, setKeyboardLikely] = useState(false);

  useEffect(() => {
    const root = document.documentElement;
    const apply = () => {
      const vv = window.visualViewport;
      if (!vv) {
        root.style.removeProperty("--vvh");
        setKeyboardLikely(false);
        return;
      }
      const inset = Math.max(0, window.innerHeight - vv.height - vv.offsetTop);
      root.style.setProperty("--vvh", `${vv.height}px`);
      setKeyboardLikely(inset > 80);
    };
    apply();
    window.visualViewport?.addEventListener("resize", apply);
    window.visualViewport?.addEventListener("scroll", apply);
    window.addEventListener("resize", apply);
    return () => {
      window.visualViewport?.removeEventListener("resize", apply);
      window.visualViewport?.removeEventListener("scroll", apply);
      window.removeEventListener("resize", apply);
      document.documentElement.style.removeProperty("--vvh");
    };
  }, []);

  return keyboardLikely;
}