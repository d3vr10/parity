import { PaletteIcon } from "lucide-react";
import type { Theme } from "../../lib/theme";
import { useLegacyThemeToggle } from "../../lib/theme";
import { cn } from "../../lib/utils";

type ThemeToggleProps = {
  theme?: Theme;
  onToggle?: () => void;
  className?: string;
};

/** Cycles vesper → ember → discreet (legacy shell affordance). */
export function ThemeToggle({ className }: ThemeToggleProps) {
  const { theme, toggleTheme } = useLegacyThemeToggle();
  return (
    <button
      type="button"
      className={cn("icon-btn", className)}
      aria-label={`Theme: ${theme}. Activate to change.`}
      onClick={toggleTheme}
    >
      <PaletteIcon className="size-5" strokeWidth={1.6} aria-hidden />
    </button>
  );
}