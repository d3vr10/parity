import { useEffect, useState } from "react";

/**
 * Show a skeleton only if pending lasts past `delayMs`.
 * Fast local fetches never flash a pulse; slower ones (or cold networks) get a placeholder.
 */
export function usePendingVisual(pending: boolean, delayMs = 120): boolean {
  const [show, setShow] = useState(false);

  useEffect(() => {
    if (!pending) {
      setShow(false);
      return;
    }
    const id = window.setTimeout(() => setShow(true), delayMs);
    return () => window.clearTimeout(id);
  }, [pending, delayMs]);

  return show;
}
