import type { Preset } from "../../types/preset";
import { presetLabel } from "../../types/preset";
import { LevelPips } from "./pips";

const CHANNELS: { id: Preset; desc: string; level: number }[] = [
  { id: "text", desc: "Words only", level: 1 },
  { id: "voice", desc: "Audio, no camera", level: 2 },
  { id: "full", desc: "Voice and camera", level: 3 },
];

export function ChannelPicker({
  value,
  onChange,
  label,
  locked,
}: {
  value: Preset | "";
  onChange: (p: Preset) => void;
  label: string;
  locked?: boolean;
}) {
  return (
  <>
    <h2 className="ptitle" id={label.replace(/\s+/g, "-")}>
      {label} <small>How much you share</small>
    </h2>
    <div className="channels" role="radiogroup" aria-label={label}>
      {CHANNELS.map((ch) => (
        <button
          key={ch.id}
          type="button"
          className="channel"
          role="radio"
          aria-checked={value === ch.id}
          disabled={locked}
          onClick={() => onChange(ch.id)}
        >
          <span className="name">{presetLabel(ch.id)}</span>
          <span className="desc">{ch.desc}</span>
          <LevelPips level={ch.level} />
        </button>
      ))}
    </div>
  </>
  );
}