export type Preset = "text" | "voice" | "full";

export const PRESET_LABELS: Record<Preset, string> = {
  text: "Text",
  voice: "Voice",
  full: "Video",
};

export const PRESETS: Preset[] = ["text", "voice", "full"];

export function presetLabel(p: Preset): string {
  return PRESET_LABELS[p];
}
