import { PresetNest } from "../components/preset-nest";
import { SearchTrack } from "../components/search-track";
import { APP_SHELL_NAV_PADDING, AppNav, AppPageHeader } from "../components/app-nav";
import { Shell } from "../components/shell";
import { Button } from "../components/ui/button";
import { cn } from "../lib/utils";

/** Static layout preview for visual QA (dev server only). */
export function QueueLayoutPreview({ mode }: { mode: "idle" | "search" }) {
  return (
    <Shell grain className={cn("gap-10", APP_SHELL_NAV_PADDING)}>
      <AppPageHeader />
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
          <SearchTrack waitSeconds={22} widening relaxationEnabled onWiden={() => {}} />
          <Button variant="outline" className="w-full max-w-xs">
            Leave queue
          </Button>
        </div>
      )}
      <AppNav />
    </Shell>
  );
}
