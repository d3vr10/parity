import { useEffect, useState } from "react";
import { useChatRealtime } from "../ChatRealtimeContext";

export type GatewayLinkState = "online" | "reconnecting" | "offline";

export function useGatewayLink(): GatewayLinkState {
  const rt = useChatRealtime();
  const [live, setLive] = useState(() => rt.isConnected());

  useEffect(() => {
    setLive(rt.isConnected());
    const id = window.setInterval(() => setLive(rt.isConnected()), 500);
    return () => window.clearInterval(id);
  }, [rt]);

  return live ? "online" : "reconnecting";
}