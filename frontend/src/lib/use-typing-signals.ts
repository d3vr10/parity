import { useEffect, useRef } from "react";
import { loadDesignPreferences } from "./design-preferences";
import { useChatRealtime } from "../ChatRealtimeContext";

const TYPING_IDLE_MS = 2200;
const TYPING_THROTTLE_MS = 900;

/** Emits typing start/stop over the chat WebSocket while the user edits the composer. */
export function useTypingSignals(threadId: string | undefined, draft: string, enabled: boolean) {
  const chatRt = useChatRealtime();
  const idleTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const lastSent = useRef(0);
  const typingActive = useRef(false);

  useEffect(() => {
    if (!threadId || !enabled || !loadDesignPreferences().shareTypingStatus) {
      return;
    }

    const clearIdle = () => {
      if (idleTimer.current) {
        clearTimeout(idleTimer.current);
        idleTimer.current = null;
      }
    };

    const stopTyping = () => {
      if (!typingActive.current) {
        return;
      }
      typingActive.current = false;
      chatRt.sendTyping(threadId, false);
    };

    const startTyping = () => {
      const now = Date.now();
      if (!typingActive.current || now-lastSent.current >= TYPING_THROTTLE_MS) {
        typingActive.current = true;
        lastSent.current = now;
        chatRt.sendTyping(threadId, true);
      }
      clearIdle();
      idleTimer.current = setTimeout(stopTyping, TYPING_IDLE_MS);
    };

    if (draft.trim().length === 0) {
      stopTyping();
      clearIdle();
      return () => {
        stopTyping();
        clearIdle();
      };
    }

    startTyping();

    return () => {
      stopTyping();
      clearIdle();
    };
  }, [threadId, draft, enabled, chatRt]);
}
