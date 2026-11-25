import { useEffect, useRef, useState, type CSSProperties, type FormEvent } from "react";
import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { EmptyState } from "../parity";
import { Drawer, DrawerContent, DrawerHeader, DrawerTitle } from "../ui/drawer";
import { cn } from "../../lib/utils";
import { TypingIndicator } from "../typing-indicator";

export type InCallChatMessage = {
  id: string;
  body: string;
  mine: boolean;
};

export type InCallChatProps = {
  messages: InCallChatMessage[];
  partnerTyping: boolean;
  draft: string;
  onDraftChange: (value: string) => void;
  onSend: (body: string) => void;
  connected: boolean;
};

export function ChatBubble({
  body,
  mine,
  className,
  style,
  vesper,
}: {
  body: string;
  mine: boolean;
  className?: string;
  style?: CSSProperties;
  vesper?: boolean;
}) {
  if (vesper) {
    return (
      <div className={cn("msg", mine ? "mine" : "them", className)} style={style}>
        {body}
      </div>
    );
  }
  return (
    <div
      className={cn(
        "max-w-[85%] px-3.5 py-2 text-base text-foreground backdrop-blur-sm",
        mine
          ? "ml-auto rounded-[18px] rounded-br-[6px] bg-you-tint/90"
          : "mr-auto rounded-[18px] rounded-bl-[6px] bg-them-tint/90",
        className,
      )}
      style={style}
    >
      {body}
    </div>
  );
}

export function InCallComposer({
  draft,
  connected,
  onDraftChange,
  onSend,
  onFocus,
  onBlur,
  className,
}: {
  draft: string;
  connected: boolean;
  onDraftChange: (value: string) => void;
  onSend: (body: string) => void;
  onFocus?: () => void;
  onBlur?: () => void;
  className?: string;
}) {
  const submit = (e: FormEvent) => {
    e.preventDefault();
    const body = draft.trim();
    if (!body || !connected) {
      return;
    }
    onSend(body);
  };

  return (
    <form
      onSubmit={submit}
      className={cn(
        "pointer-events-auto flex shrink-0 items-center gap-2 rounded-[var(--radius-control)] border border-border/80 bg-card/90 p-1.5 shadow-lift backdrop-blur-md",
        className,
      )}
    >
      <Input
        value={draft}
        onChange={(e) => onDraftChange(e.target.value)}
        onFocus={onFocus}
        onBlur={onBlur}
        placeholder={connected ? "Message" : "Connecting…"}
        autoComplete="off"
        disabled={!connected}
        maxLength={2000}
        className="min-h-10 flex-1 border-0 bg-transparent shadow-none focus-visible:ring-0"
        aria-label="In-call message"
      />
      <Button
        type="submit"
        size="icon"
        className="size-10 shrink-0 rounded-full"
        disabled={!connected || !draft.trim()}
        aria-label="Send message"
      >
        ↑
      </Button>
    </form>
  );
}

export function InCallChat({
  messages,
  partnerTyping,
  draft,
  onDraftChange,
  onSend,
  connected,
}: InCallChatProps) {
  const bottomRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ block: "end" });
  }, [messages.length, partnerTyping]);

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div
        className="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto px-1 py-2"
        role="log"
        aria-live="polite"
        aria-relevant="additions"
      >
        {messages.length === 0 && !partnerTyping ? (
          <EmptyState
            title="Say hello"
            body="Messages stay in this call only."
            illustration="quiet"
            size="compact"
            className="my-auto"
          />
        ) : null}
        {messages.map((m) => (
          <ChatBubble key={m.id} body={m.body} mine={m.mine} />
        ))}
        {partnerTyping ? <TypingIndicator /> : null}
        <div ref={bottomRef} />
      </div>
      <InCallComposer
        draft={draft}
        connected={connected}
        onDraftChange={onDraftChange}
        onSend={onSend}
        className="mx-1 mt-2 mb-1 border-t border-border/60 bg-transparent pt-2 shadow-none"
      />
    </div>
  );
}

function HistoryDrawer({
  open,
  onOpenChange,
  messages,
  partnerTyping,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  messages: InCallChatMessage[];
  partnerTyping: boolean;
}) {
  return (
    <Drawer open={open} onOpenChange={onOpenChange}>
      <DrawerContent className="max-h-[85vh] pb-[env(safe-area-inset-bottom)]">
        <DrawerHeader>
          <DrawerTitle>Messages</DrawerTitle>
        </DrawerHeader>
        <div className="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto px-4 pb-6" role="log" aria-live="polite">
          {messages.map((m) => (
            <ChatBubble key={m.id} body={m.body} mine={m.mine} />
          ))}
          {partnerTyping ? <TypingIndicator /> : null}
        </div>
      </DrawerContent>
    </Drawer>
  );
}

export function InCallOverlayChat({
  chat,
  overlayHidden,
  keyboardOpen,
  showHistoryHandle,
  onComposerFocus,
  onComposerBlur,
  className,
}: {
  chat: InCallChatProps;
  overlayHidden: boolean;
  keyboardOpen: boolean;
  showHistoryHandle: boolean;
  onComposerFocus?: () => void;
  onComposerBlur?: () => void;
  className?: string;
}) {
  const { messages, partnerTyping, draft, connected, onDraftChange, onSend } = chat;
  const [historyOpen, setHistoryOpen] = useState(false);
  const [readCount, setReadCount] = useState(messages.length);
  const [fadeStale, setFadeStale] = useState(false);
  const reducedMotion =
    typeof window !== "undefined" && window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  useEffect(() => {
    if (historyOpen) {
      setReadCount(messages.length);
    }
  }, [historyOpen, messages.length]);

  useEffect(() => {
    setFadeStale(false);
    if (reducedMotion || keyboardOpen) {
      return;
    }
    const id = window.setTimeout(() => setFadeStale(true), 6000);
    return () => window.clearTimeout(id);
  }, [messages.length, keyboardOpen, reducedMotion]);

  const unread = !overlayHidden && !historyOpen ? Math.max(0, messages.length - readCount) : 0;
  const visible = messages.slice(-4);
  const showOverlayBubbles = !overlayHidden && !keyboardOpen;

  const bubbleOpacity = (index: number, total: number) => {
    if (keyboardOpen || reducedMotion || !fadeStale) {
      return 1;
    }
    return total > 2 && index < total - 2 ? 0.35 : 1;
  };

  return (
    <>
      <div className={cn("sr-only", className)} role="log" aria-live="polite" aria-relevant="additions">
        {messages.map((m) => (
          <span key={m.id}>
            {m.mine ? "You" : "Them"}: {m.body}.{" "}
          </span>
        ))}
      </div>

      {!overlayHidden && keyboardOpen ? (
        <div
          className="pointer-events-auto absolute inset-x-2 top-24 bottom-[calc(env(safe-area-inset-bottom)+4rem)] z-20 flex flex-col gap-2 overflow-y-auto pr-1"
          role="log"
          aria-live="polite"
        >
          {messages.map((m) => (
            <ChatBubble key={m.id} body={m.body} mine={m.mine} />
          ))}
          {partnerTyping ? <TypingIndicator /> : null}
        </div>
      ) : null}

      {showOverlayBubbles ? (
        <div
          className="pointer-events-none absolute inset-x-2 bottom-[calc(env(safe-area-inset-bottom)+4.25rem)] z-20 flex flex-col justify-end gap-1.5 pr-12"
          onPointerDown={() => setFadeStale(false)}
        >
          {visible.map((m, i) => (
            <ChatBubble
              key={m.id}
              body={m.body}
              mine={m.mine}
              className="pointer-events-auto transition-opacity duration-500 motion-reduce:transition-none"
              style={{ opacity: bubbleOpacity(i, visible.length) }}
            />
          ))}
          {partnerTyping ? (
            <div className="pointer-events-auto mr-auto">
              <TypingIndicator />
            </div>
          ) : null}
        </div>
      ) : null}

      {!overlayHidden && showHistoryHandle ? (
        <button
          type="button"
          className="pointer-events-auto absolute bottom-[calc(env(safe-area-inset-bottom)+3.6rem)] left-1/2 z-[25] flex -translate-x-1/2 items-center gap-1.5 rounded-full px-3 py-1"
          onClick={() => setHistoryOpen(true)}
          aria-label="Open message history"
        >
          <span className="h-1 w-8 rounded-full bg-muted-foreground/70" />
          {unread > 0 ? <span className="size-2 rounded-full bg-you" aria-hidden /> : null}
        </button>
      ) : null}

      {!overlayHidden ? (
        <InCallComposer
          draft={draft}
          connected={connected}
          onDraftChange={onDraftChange}
          onSend={onSend}
          onFocus={onComposerFocus}
          onBlur={onComposerBlur}
          className="pointer-events-auto absolute inset-x-2 bottom-[calc(env(safe-area-inset-bottom)+0.5rem)] z-30"
        />
      ) : null}

      <HistoryDrawer open={historyOpen} onOpenChange={setHistoryOpen} messages={messages} partnerTyping={partnerTyping} />
    </>
  );
}
