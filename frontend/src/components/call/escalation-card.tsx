import { CheckIcon, Clock3Icon, MessageCircleIcon, XIcon } from "lucide-react";
import { Button } from "../ui/button";

export type EscalationUiState =
  | { kind: "idle" }
  | { kind: "outgoing"; level: 2 | 3 }
  | { kind: "incoming"; proposalId: string; level: 2 | 3 }
  | { kind: "resolved"; accepted: boolean; level: 2 | 3 };

const levelNames: Record<2 | 3, string> = { 2: "voice", 3: "camera" };

export function EscalationCard({
  state,
  onCancel,
  onRespond,
}: {
  state: EscalationUiState;
  onCancel: () => void;
  onRespond: (proposalId: string, accept: boolean) => void;
}) {
  if (state.kind === "idle") {
    return null;
  }
  if (state.kind === "outgoing") {
    return (
      <div className="flex items-center gap-2 rounded-panel border border-you/40 bg-you-tint px-3 py-2 text-small shadow-soft">
        <Clock3Icon className="size-4 shrink-0 text-you-ink" aria-hidden />
        <span className="min-w-0 flex-1">
          <strong>Asked.</strong> Waiting for them.
        </span>
        <Button size="sm" variant="ghost" onClick={onCancel}>
          Cancel
        </Button>
      </div>
    );
  }
  if (state.kind === "incoming") {
    return (
      <div
        className="flex flex-col gap-2 rounded-panel border border-them/50 bg-them-tint p-3 shadow-soft sm:flex-row sm:items-center sm:gap-2"
        role="status"
        aria-live="polite"
      >
        <p className="flex min-w-0 flex-1 items-start gap-2 text-small">
          <MessageCircleIcon className="mt-0.5 size-4 shrink-0 text-them-ink" aria-hidden />
          <span>
            <strong>They&apos;d like to share {levelNames[state.level]}.</strong>
          </span>
        </p>
        <div className="grid grid-cols-2 gap-2 sm:flex sm:shrink-0 sm:gap-1.5">
          <Button
            size="sm"
            variant="outline"
            className="min-h-11"
            onClick={() => onRespond(state.proposalId, false)}
          >
            Not now
          </Button>
          <Button
            size="sm"
            className="min-h-11 text-primary-foreground"
            onClick={() => onRespond(state.proposalId, true)}
          >
            Accept
          </Button>
        </div>
      </div>
    );
  }
  return (
    <div className="rounded-panel border bg-card px-3 py-2 text-small shadow-soft" role="status" aria-live="polite">
      {state.accepted ? (
        <CheckIcon className="mr-2 inline size-4 text-them-ink" aria-hidden />
      ) : (
        <XIcon className="mr-2 inline size-4 text-muted-foreground" aria-hidden />
      )}
      {state.accepted
        ? `${levelNames[state.level][0].toUpperCase()}${levelNames[state.level].slice(1)} is on for both of you.`
        : "They'd rather stay at text for now."}
    </div>
  );
}
