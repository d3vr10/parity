import { CheckIcon, XIcon } from "lucide-react";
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
      <div className="esc on">
        <b>Asked.</b>
        <p>Waiting for them to respond.</p>
        <div className="acts">
          <Button size="sm" variant="ghost" onClick={onCancel}>
            Cancel
          </Button>
        </div>
      </div>
    );
  }
  if (state.kind === "incoming") {
    return (
      <div className="esc on" role="alertdialog" aria-live="polite">
        <b>Level request</b>
        <p>They&apos;d like to share {levelNames[state.level]}.</p>
        <div className="acts">
          <Button size="sm" variant="ghost" onClick={() => onRespond(state.proposalId, false)}>
            Not now
          </Button>
          <Button size="sm" onClick={() => onRespond(state.proposalId, true)}>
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
