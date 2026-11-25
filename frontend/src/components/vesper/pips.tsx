import type { Preset } from "../../types/preset";

const PRESET_LEVEL: Record<Preset, number> = {
  text: 1,
  voice: 2,
  full: 3,
};

export function LevelPips({ level, className }: { level: Preset | number; className?: string }) {
  const n = typeof level === "number" ? level : PRESET_LEVEL[level];
  return (
    <span className={["pips", className].filter(Boolean).join(" ")} aria-hidden>
      <i className={n >= 1 ? "on" : undefined} />
      <i className={n >= 2 ? "on" : undefined} />
      <i className={n >= 3 ? "on" : undefined} />
    </span>
  );
}