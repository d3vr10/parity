import { CheckIcon, TypeIcon, VideoIcon, Volume2Icon } from "lucide-react";
import { Button } from "../ui/button";
import type { CanPropose } from "./control-bar";
import type { Level } from "./stage";
import { cn } from "../../lib/utils";
import { ResponsiveSheet } from "./responsive-sheet";

const rows: { level: Level; value: 1 | 2 | 3; Icon: typeof TypeIcon; label: string }[] = [
  { level: "text", value: 1, Icon: TypeIcon, label: "Text" },
  { level: "voice", value: 2, Icon: Volume2Icon, label: "Voice" },
  { level: "full", value: 3, Icon: VideoIcon, label: "Full" },
];

const proposeReasonCopy: Record<string, string> = {
  not_available: "Wait until you're both connected",
  busy: "A request is already open",
  cap_reached: "No more level requests this call",
  blocked: "They'd rather not go here this call",
  cooldown: "Give it a moment after a decline",
  invalid_level: "You're already sharing this much",
  not_participant: "Not available",
  invalid: "Not available",
};

export type LevelSheetProps = {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  modeMe: Level;
  reconnecting: boolean;
  canPropose: CanPropose;
  outgoingLevel: 2 | 3 | null;
  onPropose: (level: 2 | 3) => void;
  onCancelProposal: () => void;
  /** Lower your send level immediately (1 = text, 2 = voice). */
  onLower: (level: 1 | 2) => void;
};

function SheetBody(props: LevelSheetProps) {
  const { modeMe, reconnecting, canPropose, outgoingLevel, onPropose, onCancelProposal, onLower } = props;
  const levelRank = (l: Level) => (l === "full" ? 3 : l === "voice" ? 2 : 1);
  const myRank = levelRank(modeMe);

  return (
    <ul className="flex flex-col gap-1 pb-2">
      {rows.map(({ level, value, Icon, label }) => {
        const isCurrent = level === modeMe;
        const isHigher = value > myRank;
        const isLower = value < myRank;
        const proposeRule = value === 2 ? canPropose[2] : value === 3 ? canPropose[3] : null;
        const waiting = outgoingLevel === value;
        const raiseBlocked = isHigher && (reconnecting || !proposeRule?.allowed);
        const rowDisabled = isCurrent || raiseBlocked;

        return (
          <li key={level} className="list-none">
            <div
              className={cn(
                "flex w-full items-center gap-3 rounded-panel border px-3 py-3 text-left",
                isCurrent ? "border-you/50 bg-you-tint/40" : "border-border bg-card",
                rowDisabled && "opacity-60",
                !rowDisabled && "press cursor-pointer",
              )}
            >
              <button
                type="button"
                className="flex min-w-0 flex-1 items-center gap-3 text-left disabled:cursor-not-allowed"
                disabled={rowDisabled}
                onClick={() => {
                  if (isCurrent) {
                    return;
                  }
                  if (isLower) {
                    onLower(value as 1 | 2);
                    return;
                  }
                  if (isHigher) {
                    if (reconnecting || !proposeRule?.allowed) {
                      return;
                    }
                    onPropose(value as 2 | 3);
                  }
                }}
              >
                <Icon className="size-5 shrink-0 text-muted-foreground" aria-hidden />
                <div className="min-w-0 flex-1">
                  <p className="font-medium">{label}</p>
                  {isCurrent ? (
                    <p className="text-caption text-muted-foreground">
                      <CheckIcon className="mr-1 inline size-3.5" aria-hidden />
                      Current
                    </p>
                  ) : waiting ? (
                    <p className="text-caption text-muted-foreground">Asked. Waiting for them.</p>
                  ) : isHigher && reconnecting ? (
                    <p className="text-caption text-muted-foreground">Waiting for the connection to recover</p>
                  ) : isHigher && proposeRule && !proposeRule.allowed ? (
                    <p className="text-caption text-muted-foreground">
                      {proposeReasonCopy[proposeRule.reasonCode ?? ""] ?? "Not available right now"}
                    </p>
                  ) : isLower && value === 1 ? (
                    <p className="text-caption text-muted-foreground">Step back to text chat</p>
                  ) : isLower ? (
                    <p className="text-caption text-muted-foreground">Step back immediately</p>
                  ) : (
                    <p className="text-caption text-muted-foreground">Ask to share {label.toLowerCase()}</p>
                  )}
                </div>
              </button>
              {waiting ? (
                <Button
                  size="sm"
                  variant="ghost"
                  onClick={() => onCancelProposal()}
                >
                  Cancel
                </Button>
              ) : null}
            </div>
          </li>
        );
      })}
    </ul>
  );
}

export function LevelSheet(props: LevelSheetProps) {
  const { open, onOpenChange } = props;

  return (
    <ResponsiveSheet
      open={open}
      onOpenChange={onOpenChange}
      title="Sharing level"
      description="What you send during this call."
      dialogClassName="max-w-sm"
      drawerClassName="rounded-t-sheet"
    >
      <div className="px-4 pb-[calc(env(safe-area-inset-bottom)+0.5rem)] md:px-0 md:pb-0">
        <SheetBody {...props} />
      </div>
    </ResponsiveSheet>
  );
}
