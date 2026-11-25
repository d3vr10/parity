import { useMemo } from "react";
import { Button } from "../ui/button";
import type { CanPropose } from "./control-bar";
import type { Level } from "./stage";
import { LevelPips } from "../vesper/pips";
import { VesperVeil } from "./vesper-veil";
import { presetLabel } from "../../types/preset";

const rows: { level: Level; value: 1 | 2 | 3; label: string; hint: string }[] = [
  { level: "text", value: 1, label: "Text", hint: "Words only" },
  { level: "voice", value: 2, label: "Voice", hint: "Audio, no camera" },
  { level: "full", value: 3, label: "Video", hint: "Voice and camera" },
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
  onLower: (level: 1 | 2) => void;
  partnerName?: string;
};

function levelRank(l: Level) {
  return l === "full" ? 3 : l === "voice" ? 2 : 1;
}

function optionDescription(
  value: number,
  myRank: number,
  isCurrent: boolean,
  waiting: boolean,
  isHigher: boolean,
  reconnecting: boolean,
  proposeRule: { allowed: boolean; reasonCode?: string } | null,
  row: (typeof rows)[number],
  partnerName: string,
): string {
  if (isCurrent) {
    return "You are sending this now";
  }
  if (waiting) {
    return "Asked. Waiting for them.";
  }
  if (isHigher) {
    if (reconnecting) {
      return "Waiting for the connection to recover";
    }
    if (proposeRule && !proposeRule.allowed) {
      return proposeReasonCopy[proposeRule.reasonCode ?? ""] ?? "Not available right now";
    }
    return `Needs ${partnerName} to agree`;
  }
  if (value < myRank) {
    return "Happens right away";
  }
  return row.hint;
}

export function LevelSheet(props: LevelSheetProps) {
  const {
    open,
    onOpenChange,
    modeMe,
    reconnecting,
    canPropose,
    outgoingLevel,
    onPropose,
    onCancelProposal,
    onLower,
    partnerName = "them",
  } = props;

  const myRank = levelRank(modeMe);
  const titleId = "lv-t";
  const descId = "lv-d";

  const opts = useMemo(() => {
    return rows.map((row) => {
      const isCurrent = row.level === modeMe;
      const isHigher = row.value > myRank;
      const proposeRule = row.value === 2 ? canPropose[2] : row.value === 3 ? canPropose[3] : null;
      const waiting = outgoingLevel === row.value;
      const raiseBlocked = isHigher && (reconnecting || !proposeRule?.allowed);
      const disabled = isCurrent || (isHigher && raiseBlocked && !waiting);

      return {
        ...row,
        isCurrent,
        isHigher,
        waiting,
        disabled,
        desc: optionDescription(
          row.value,
          myRank,
          isCurrent,
          waiting,
          isHigher,
          reconnecting,
          proposeRule,
          row,
          partnerName,
        ),
      };
    });
  }, [modeMe, myRank, canPropose, outgoingLevel, reconnecting, partnerName]);

  const close = () => onOpenChange(false);

  return (
    <VesperVeil open={open} onClose={close} labelledBy={titleId} describedBy={descId}>
      <div className="sheet">
        <h2 id={titleId}>Change channel</h2>
        <p id={descId}>
          Stepping up needs {partnerName} to agree. Stepping down happens right away.
        </p>
        <div role="radiogroup" aria-label="Channel level">
          {opts.map((row) => (
            <button
              key={row.level}
              type="button"
              className="opt"
              role="radio"
              aria-checked={row.isCurrent}
              disabled={row.disabled && !row.waiting}
              onClick={() => {
                if (row.isCurrent) {
                  return;
                }
                if (row.value < myRank) {
                  onLower(row.value as 1 | 2);
                  close();
                  return;
                }
                if (row.isHigher && !row.disabled) {
                  onPropose(row.value as 2 | 3);
                  close();
                }
              }}
            >
              <span className="n">{row.label}</span>
              <span className="d">{row.desc}</span>
              <LevelPips level={row.level} className="pips" />
            </button>
          ))}
        </div>
        <div className="acts">
          {outgoingLevel != null ? (
            <Button variant="ghost" size="sm" onClick={onCancelProposal}>
              Cancel {presetLabel(outgoingLevel === 3 ? "full" : "voice")} request
            </Button>
          ) : null}
          <Button variant="ghost" size="sm" onClick={close}>
            Close
          </Button>
        </div>
      </div>
    </VesperVeil>
  );
}