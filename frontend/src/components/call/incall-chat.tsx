import { useEffect, useRef, type FormEvent } from "react";
import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { EmptyState } from "../parity";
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

  const submit = (e: FormEvent) => {
    e.preventDefault();
    const body = draft.trim();
    if (!body || !connected) {
      return;
    }
    onSend(body);
  };

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <div className="flex min-h-0 flex-1 flex-col gap-2 overflow-y-auto px-1 py-2">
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
          <div
            key={m.id}
            className={cn(
              "max-w-[85%] px-4 py-2.5 text-base text-foreground",
              m.mine
                ? "ml-auto rounded-[18px] rounded-br-[6px] bg-you-tint"
                : "mr-auto rounded-[18px] rounded-bl-[6px] bg-them-tint",
            )}
          >
            {m.body}
          </div>
        ))}
        {partnerTyping ? <TypingIndicator /> : null}
        <div ref={bottomRef} />
      </div>
      <form
        onSubmit={submit}
        className="flex shrink-0 gap-2 border-t border-border bg-background px-1 pt-2 pb-1"
      >
        <Input
          value={draft}
          onChange={(e) => onDraftChange(e.target.value)}
          placeholder={connected ? "Message" : "Connecting…"}
          autoComplete="off"
          disabled={!connected}
          maxLength={2000}
          className="rounded-[var(--radius-control)]"
          aria-label="In-call message"
        />
        <Button type="submit" disabled={!connected || !draft.trim()}>
          Send
        </Button>
      </form>
    </div>
  );
}
