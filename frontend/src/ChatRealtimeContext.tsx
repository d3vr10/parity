import { createContext, useContext, useEffect, type ReactNode } from "react";
import { useAuth } from "./AuthContext";
import { chatRealtime } from "./lib/chat-realtime";

const ChatRealtimeContext = createContext(chatRealtime);

export function ChatRealtimeProvider({ children }: { children: ReactNode }) {
  const auth = useAuth();

  useEffect(() => {
    if (!auth.accessToken) {
      chatRealtime.stop();
      return;
    }
    chatRealtime.start(() => auth.wsTicket());
    return () => chatRealtime.stop();
  }, [auth.accessToken, auth.wsTicket]);

  return <ChatRealtimeContext.Provider value={chatRealtime}>{children}</ChatRealtimeContext.Provider>;
}

export function useChatRealtime() {
  return useContext(ChatRealtimeContext);
}
