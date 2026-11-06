import { cn } from "../lib/utils";
import { presetLabel, type Preset } from "../types/preset";
import { ToggleGroup, ToggleGroupItem } from "./ui/toggle-group";

const ORDER: Preset[] = ["text", "voice", "full"];

export function PresetNest({
  value,
  onChange,
  label,
}: {
  value: Preset | "";
  onChange: (p: Preset) => void;
  label: string;
}) {
  return (
    <div className="space-y-3 text-left">
      <p className="text-base font-medium text-foreground">{label}</p>
      <ToggleGroup
        type="single"
        value={value || undefined}
        onValueChange={(v) => {
          if (v) {
            onChange(v as Preset);
          }
        }}
        className="relative inline-flex rounded-[var(--radius-panel)] border-[1.5px] border-line p-1"
        aria-label={label}
      >
        {ORDER.map((p, i) => {
          const pad = i === 0 ? "p-1" : i === 1 ? "p-2" : "p-3";
          return (
            <ToggleGroupItem
              key={p}
              value={p}
              className={cn("relative border-transparent bg-transparent data-[state=on]:border-ink", pad)}
            >
              <span className="px-2 py-1">{presetLabel(p)}</span>
            </ToggleGroupItem>
          );
        })}
      </ToggleGroup>
    </div>
  );
}
