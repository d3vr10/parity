import {
  useEffect,
  useRef,
  useState,
  type FormEvent,
  type PointerEvent as ReactPointerEvent,
  type TransitionEvent,
} from "react";
import { SendIcon } from "lucide-react";
import { Button } from "../ui/button";
import type { InCallChatProps } from "./incall-chat";
import { ChatBubble } from "./incall-chat";
import { cn } from "../../lib/utils";

const GRAB_CLOSE_PX = 60;

export function VesperChatPanel({
  chat,
  variant,
  open = true,
  onClose,
  onComposerFocus,
  onComposerBlur,
  mediaError,
  onRetry,
  typingMode,
  id = "chatp",
}: {
  chat: InCallChatProps;
  variant: "docked" | "drawer";
  open?: boolean;
  onClose?: () => void;
  onComposerFocus?: () => void;
  onComposerBlur?: () => void;
  mediaError?: string | null;
  onRetry?: () => void;
  typingMode?: boolean;
  id?: string;
}) {
  const { messages, partnerTyping, draft, connected, onDraftChange, onSend } = chat;
  const bottomRef = useRef<HTMLDivElement>(null);
  const grabStart = useRef<number | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ block: "end" });
  }, [messages.length, partnerTyping, typingMode]);

  useEffect(() => {
    if (!open && inputRef.current) {
      inputRef.current.blur();
    }
  }, [open]);

  const submit = (e: FormEvent) => {
    e.preventDefault();
    const body = draft.trim();
    if (!body || !connected) {
      return;
    }
    onSend(body);
  };

  const onGrabDown = (e: ReactPointerEvent) => {
    grabStart.current = e.clientY;
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  };

  const onGrabUp = (e: ReactPointerEvent) => {
    const start = grabStart.current;
    grabStart.current = null;
    if (start == null) {
      onClose?.();
      return;
    }
    const dy = e.clientY - start;
    if (dy > GRAB_CLOSE_PX || dy < 4) {
      onClose?.();
    }
  };

  return (
    <aside className="panel chatp" id={id} aria-label="Chat" aria-hidden={variant === "drawer" && !open}>
      {variant === "drawer" ? (
        <button
          type="button"
          className="grab"
          aria-label="Hide chat"
          title="Drag down or click to hide"
          onClick={() => onClose?.()}
          onPointerDown={onGrabDown}
          onPointerUp={onGrabUp}
          onPointerCancel={onGrabUp}
        />
      ) : null}
      <h2 className="ptitle">
        Chat <small>In this channel</small>
      </h2>
      <div className="stream" tabIndex={0} role="log" aria-live="polite" aria-relevant="additions">
        {messages.map((m) => (
          <ChatBubble key={m.id} body={m.body} mine={m.mine} vesper />
        ))}
        <div ref={bottomRef} />
      </div>
      <div className="typing" aria-live="polite">
        {partnerTyping ? (
          <>
            <i />
            <i />
            <i />
            <span style={{ marginLeft: 6 }}>Typing…</span>
          </>
        ) : null}
      </div>
      {mediaError ? (
        <div className="errpill" role="alert">
          <span>{mediaError}</span>
          {onRetry ? (
            <Button size="sm" variant="ghost" className="sm" onClick={onRetry}>
              Try again
            </Button>
          ) : null}
        </div>
      ) : null}
      <form className="composer" onSubmit={submit}>
        <div className="field">
          <div className="box">
            <input
              ref={inputRef}
              value={draft}
              onChange={(e) => onDraftChange(e.target.value)}
              onFocus={onComposerFocus}
              onBlur={onComposerBlur}
              placeholder={connected ? "Message" : "Connecting…"}
              autoComplete="off"
              disabled={!connected}
              maxLength={2000}
              aria-label="Message"
            />
          </div>
        </div>
        <Button type="submit" className="sm" disabled={!connected || !draft.trim()} aria-label="Send">
          <SendIcon className="ico" strokeWidth={1.6} />
        </Button>
      </form>
    </aside>
  );
}

export function MessagePeek({
  label,
  body,
  onOpen,
  visible,
}: {
  label: string;
  body: string;
  onOpen: () => void;
  visible: boolean;
}) {
  const [mounted, setMounted] = useState(visible);
  const [show, setShow] = useState(visible);
  const content = useRef({ label: "", body: "" });

  useEffect(() => {
    if (visible && (label || body)) {
      content.current = { label, body };
    }
  }, [visible, label, body]);

  useEffect(() => {
    if (visible) {
      setMounted(true);
      const id = requestAnimationFrame(() => setShow(true));
      return () => cancelAnimationFrame(id);
    }
    setShow(false);
  }, [visible]);

  const onTransitionEnd = (e: TransitionEvent<HTMLButtonElement>) => {
    if (e.propertyName !== "opacity" || show) {
      return;
    }
    setMounted(false);
  };

  if (!mounted) {
    return null;
  }

  const { label: peekLabel, body: peekBody } = content.current;

  return (
    <button
      type="button"
      className={cn("peek", show && "on")}
      onClick={onOpen}
      onTransitionEnd={onTransitionEnd}
      aria-live="polite"
    >
      <b>{peekLabel}</b>
      {peekBody}
    </button>
  );
}