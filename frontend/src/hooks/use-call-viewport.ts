import { useEffect, useState, type RefObject } from "react";

/** Inset (px) from layout viewport bottom when the OS keyboard is likely open. */
const KEYBOARD_INSET_PX = 72;

function keyboardLikelyFromViewport(): boolean {
  const vv = window.visualViewport;
  if (!vv) {
    return false;
  }
  const inset = Math.max(0, window.innerHeight - vv.height - vv.offsetTop);
  return inset > KEYBOARD_INSET_PX;
}

/** Sync visualViewport height/offset onto the call root for mobile keyboard layout (see IMPLEMENTATION-NOTES). */
export function useCallViewportVars(rootRef: RefObject<HTMLElement | null>) {
  const [keyboardUp, setKeyboardUp] = useState(false);

  useEffect(() => {
    const apply = () => {
      const el = rootRef.current;
      const vv = window.visualViewport;
      if (!el || !vv) {
        rootRef.current?.style.removeProperty("--vv-h");
        rootRef.current?.style.removeProperty("--vv-top");
        setKeyboardUp(false);
        return;
      }
      el.style.setProperty("--vv-h", `${vv.height}px`);
      el.style.setProperty("--vv-top", `${vv.offsetTop}px`);
      const up = keyboardLikelyFromViewport();
      setKeyboardUp(up);
      el.dataset.keyboard = up ? "on" : "off";
    };
    apply();
    window.visualViewport?.addEventListener("resize", apply);
    window.visualViewport?.addEventListener("scroll", apply);
    window.addEventListener("resize", apply);
    return () => {
      window.visualViewport?.removeEventListener("resize", apply);
      window.visualViewport?.removeEventListener("scroll", apply);
      window.removeEventListener("resize", apply);
      const el = rootRef.current;
      el?.style.removeProperty("--vv-h");
      el?.style.removeProperty("--vv-top");
      delete el?.dataset.keyboard;
      setKeyboardUp(false);
    };
  }, [rootRef]);

  return keyboardUp;
}