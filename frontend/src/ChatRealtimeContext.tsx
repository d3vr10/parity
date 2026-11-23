import { createContext, useContext, useEffect, type ReactNode } from "react";
import { useAuth } from "./AuthContext";
import { useSession } from "./SessionContext";
import { api } from "./api/client";
import { chatRealtime } from "./lib/chat-realtime";
import { getVisibleChatThread } from "./lib/chat-visible-thread";

const ChatRealtimeContext = createContext(chatRealtime);

export function ChatRealtimeProvider({ children }: { children: ReactNode }) {
  const auth = useAuth();
  const session = useSession();

  useEffect(() => {
    if (!auth.accessToken) {
      chatRealtime.stop();
      return;
    }
    chatRealtime.start(() => auth.wsTicket());
    return () => chatRealtime.stop();
  }, [auth.accessToken, auth.wsTicket]);

  useEffect(() => {
    if (!auth.accessToken) {
      return;
    }
    const token = auth.accessToken;
    const me = session.profile?.user_id;
    return chatRealtime.subscribeAllMessages((evt) => {
      if (me && evt.message.sender_user_id === me) {
        return;
      }
      const read = getVisibleChatThread() === evt.thread_id && document.visibilityState === "visible";
      void api.ackChatReceipts(token, evt.thread_id, { delivered: true, read }).catch(() => {});
    });
  }, [auth.accessToken, session.profile?.user_id]);

  return <ChatRealtimeContext.Provider value={chatRealtime}>{children}</ChatRealtimeContext.Provider>;
}

export function useChatRealtime() {
  return useContext(ChatRealtimeContext);
}
