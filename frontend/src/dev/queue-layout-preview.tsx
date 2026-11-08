import { PresetNest } from "../components/preset-nest";
import { SearchTrack } from "../components/search-track";
import { AppShell } from "../components/parity";
import { Shell } from "../components/shell";
import { Button } from "../components/ui/button";
import { useTheme } from "../lib/theme";

/** Static layout preview for visual QA (dev server only). */
export function QueueLayoutPreview({ mode }: { mode: "idle" | "search" }) {
  const { theme, toggleTheme } = useTheme();
  const meetStatus = mode === "search" ? "searching" : "idle";
  return (
    <AppShell theme={theme} onThemeToggle={toggleTheme} active="meet" meetStatus={meetStatus}>
      <Shell grain className="gap-10">
        {mode === "idle" ? (
          <div className="flex flex-col items-start gap-10 pt-2">
            <h2 className="max-w-[68ch] text-left font-display text-[28px] font-semibold tracking-tight">
              Pick how you want to meet
            </h2>
            <PresetNest label="What you want" value="voice" onChange={() => {}} />
            <PresetNest label="What you offer" value="text" onChange={() => {}} />
            <Button className="w-full max-w-sm">Find someone</Button>
          </div>
        ) : (
          <div className="flex flex-col items-start gap-8 pt-10">
            <SearchTrack waitSeconds={22} widening={false} relaxationEnabled onWiden={() => {}} />
            <Button variant="outline" className="w-full max-w-xs">
              Leave queue
            </Button>
          </div>
        )}
      </Shell>
    </AppShell>
  );
}
