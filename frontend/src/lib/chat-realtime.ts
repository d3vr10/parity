import type { ChatMessage } from "../api/client";

export type ChatMessageEvent = {
  type: "chat_message";
  thread_id: string;
  message: ChatMessage;
};

export type ChatTypingEvent = {
  type: "typing";
  thread_id: string;
  user_id: string;
  typing: boolean;
};

export type ChatReceiptEvent = {
  type: "chat_receipt";
  thread_id: string;
  delivered_ids?: string[];
  read_ids?: string[];
};

type MessageListener = (evt: ChatMessageEvent) => void;
type TypingListener = (evt: ChatTypingEvent) => void;
type ReceiptListener = (evt: ChatReceiptEvent) => void;
type AnyMessageListener = (evt: ChatMessageEvent) => void;

const RECONNECT_MS = 1500;

class ChatRealtimeClient {
  private ws: WebSocket | null = null;
  private ticketFn: (() => Promise<string>) | null = null;
  private messageListeners = new Map<string, Set<MessageListener>>();
  private typingListeners = new Map<string, Set<TypingListener>>();
  private receiptListeners = new Map<string, Set<ReceiptListener>>();
  private globalMessageListeners = new Set<AnyMessageListener>();
  private connected = false;
  private stopped = true;
  private reconnectTimer: ReturnType<typeof setTimeout> | null = null;

  isConnected() {
    return this.connected;
  }

  start(ticketFn: () => Promise<string>) {
    this.ticketFn = ticketFn;
    this.stopped = false;
    void this.connect();
  }

  stop() {
    this.stopped = true;
    this.connected = false;
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer);
      this.reconnectTimer = null;
    }
    this.ws?.close();
    this.ws = null;
  }

  subscribe(threadId: string, listener: MessageListener) {
    return this.addListener(this.messageListeners, threadId, listener);
  }

  subscribeTyping(threadId: string, listener: TypingListener) {
    return this.addListener(this.typingListeners, threadId, listener);
  }

  subscribeReceipts(threadId: string, listener: ReceiptListener) {
    return this.addListener(this.receiptListeners, threadId, listener);
  }

  subscribeAllMessages(listener: AnyMessageListener) {
    this.globalMessageListeners.add(listener);
    return () => {
      this.globalMessageListeners.delete(listener);
    };
  }

  sendTyping(threadId: string, typing: boolean) {
    if (!this.ws || this.ws.readyState !== WebSocket.OPEN) {
      return;
    }
    this.ws.send(JSON.stringify({ type: "typing", thread_id: threadId, typing }));
  }

  private addListener<T>(map: Map<string, Set<T>>, threadId: string, listener: T) {
    let set = map.get(threadId);
    if (!set) {
      set = new Set();
      map.set(threadId, set);
    }
    set.add(listener);
    return () => {
      set?.delete(listener);
      if (set && set.size === 0) {
        map.delete(threadId);
      }
    };
  }

  private scheduleReconnect() {
    if (this.stopped || this.reconnectTimer) {
      return;
    }
    this.reconnectTimer = setTimeout(() => {
      this.reconnectTimer = null;
      void this.connect();
    }, RECONNECT_MS);
  }

  private async connect() {
    if (this.stopped || !this.ticketFn) {
      return;
    }
    try {
      const ticket = await this.ticketFn();
      const url = gatewayChatWSURL(ticket);
      const ws = new WebSocket(url);
      this.ws = ws;
      ws.onopen = () => {
        this.connected = true;
      };
      ws.onclose = () => {
        this.connected = false;
        this.ws = null;
        this.scheduleReconnect();
      };
      ws.onerror = () => {
        ws.close();
      };
      ws.onmessage = (ev) => {
        try {
          const data = JSON.parse(String(ev.data)) as { type?: string; thread_id?: string };
          if (data.type === "chat_message") {
            const evt = data as ChatMessageEvent;
            this.messageListeners.get(evt.thread_id)?.forEach((fn) => fn(evt));
            this.globalMessageListeners.forEach((fn) => fn(evt));
          } else if (data.type === "typing" && data.thread_id) {
            const evt = data as ChatTypingEvent;
            this.typingListeners.get(evt.thread_id)?.forEach((fn) => fn(evt));
          } else if (data.type === "chat_receipt" && data.thread_id) {
            const evt = data as ChatReceiptEvent;
            this.receiptListeners.get(evt.thread_id)?.forEach((fn) => fn(evt));
          }
        } catch {
          // ignore malformed frames
        }
      };
    } catch {
      this.scheduleReconnect();
    }
  }
}

function gatewayChatWSURL(ticket: string): string {
  const base = import.meta.env.VITE_GATEWAY_CHAT_WS ?? "";
  if (base) {
    const url = new URL(base);
    url.searchParams.set("ticket", ticket);
    return url.toString();
  }
  const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
  const host = window.location.host;
  return `${proto}//${host}/ws/chat?ticket=${encodeURIComponent(ticket)}`;
}

export const chatRealtime = new ChatRealtimeClient();
