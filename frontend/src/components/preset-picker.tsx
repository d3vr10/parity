import { Button } from "./ui/button";
import type { Preset } from "../types/preset";
import { PRESETS, presetLabel } from "../types/preset";

export function PresetPicker({
  label,
  value,
  onChange,
}: {
  label: string;
  value: Preset | "";
  onChange: (p: Preset) => void;
}) {
  return (
    <div className="space-y-2">
      <p className="text-sm font-medium">{label}</p>
      <div className="flex flex-wrap gap-2">
        {PRESETS.map((p) => (
          <Button
            key={p}
            type="button"
            variant={value === p ? "default" : "outline"}
            size="sm"
            onClick={() => onChange(p)}
          >
            {presetLabel(p)}
          </Button>
        ))}
      </div>
    </div>
  );
}
