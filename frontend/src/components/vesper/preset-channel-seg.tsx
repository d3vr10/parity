import type { Preset } from "../../types/preset";
import { presetLabel } from "../../types/preset";
import { LevelPips } from "./pips";

const CHANNELS: { id: Preset; level: number }[] = [
  { id: "text", level: 1 },
  { id: "voice", level: 2 },
  { id: "full", level: 3 },
];

export function PresetChannelSeg({
  label,
  value,
  onChange,
  disabled,
}: {
  label: string;
  value: Preset | "";
  onChange: (p: Preset) => void;
  disabled?: boolean;
}) {
  return (
    <>
      <b style={{ fontWeight: 500 }}>{label}</b>
      <div className="seg" role="radiogroup" aria-label={label}>
        {CHANNELS.map((ch) => (
          <button
            key={ch.id}
            type="button"
            role="radio"
            aria-checked={value === ch.id}
            disabled={disabled}
            onClick={() => onChange(ch.id)}
          >
            <span className="pips" aria-hidden>
              <LevelPips level={ch.level} />
            </span>
            {presetLabel(ch.id)}
          </button>
        ))}
      </div>
    </>
  );
}