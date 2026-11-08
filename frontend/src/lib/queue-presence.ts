import { useEffect } from "react";

const apiBase = () => import.meta.env.VITE_API_BASE ?? "";

/** Best-effort leave when the tab goes away so the server does not keep matching a closed window. */
export function useQueueTabPresence(accessToken: string | null, active: boolean) {
  useEffect(() => {
    if (!accessToken || !active) {
      return;
    }
    const leave = () => {
      void fetch(`${apiBase()}/v1/queue/leave`, {
        method: "POST",
        headers: {
          Authorization: `Bearer ${accessToken}`,
          "Content-Type": "application/json",
        },
        body: "{}",
        keepalive: true,
      });
    };
    const onHide = (e: PageTransitionEvent) => {
      if (e.persisted) {
        return;
      }
      leave();
    };
    window.addEventListener("pagehide", onHide);
    return () => window.removeEventListener("pagehide", onHide);
  }, [accessToken, active]);
}

export function leaveQueueKeepalive(accessToken: string) {
  void fetch(`${apiBase()}/v1/queue/leave`, {
    method: "POST",
    headers: {
      Authorization: `Bearer ${accessToken}`,
      "Content-Type": "application/json",
    },
    body: "{}",
    keepalive: true,
  });
}
