import { useEffect, useState } from "react";
import { Button } from "./ui/button";
import { RadarScanner } from "./vesper/radar";

export type SearchTrackProps = {
  waitSeconds: number;
  joinedAt?: string;
  widening: boolean;
  searchStage?: "exact" | "related" | "anyone" | "";
  secondsUntilNextStage?: number;
  strictSearch?: boolean;
  relaxationEnabled: boolean;
  noMatchSuggestWiden?: boolean;
  preferSoftMatch?: boolean;
  onWiden?: () => void;
  onEnableSoftMatch?: () => void;
};

const STAGE_COPY: Record<string, string> = {
  exact: "Looking for the closest fit: your call level, intent, and interests.",
  related: "Including nearby intent, shared interest groups, or one step on call level.",
  anyone: "Everyone eligible — shared language and safety still apply.",
};

const STAGE_LABELS = ["Exact", "Related", "Anyone"] as const;

function stageReachText(stage: string, strict: boolean, preferSoft: boolean) {
  if (strict && !preferSoft) {
    return "Staying narrow. Only the closest fits, and nothing widens in strict mode unless you widen this search.";
  }
  return STAGE_COPY[stage] ?? "Scanning with your saved preferences";
}

function formatElapsed(seconds: number) {
  const minutes = Math.floor(seconds / 60);
  const remainingSeconds = Math.max(0, seconds % 60);
  return `${minutes}:${remainingSeconds.toString().padStart(2, "0")}`;
}

function useElapsedSeconds(waitSeconds: number, joinedAt?: string) {
  const [elapsed, setElapsed] = useState(waitSeconds);
  useEffect(() => {
    if (!joinedAt) {
      setElapsed(waitSeconds);
      return;
    }
    const joinedMs = Date.parse(joinedAt);
    if (Number.isNaN(joinedMs)) {
      setElapsed(waitSeconds);
      return;
    }
    const tick = () => setElapsed(Math.max(waitSeconds, Math.floor((Date.now() - joinedMs) / 1000)));
    tick();
    const id = window.setInterval(tick, 1000);
    return () => window.clearInterval(id);
  }, [waitSeconds, joinedAt]);
  return elapsed;
}

function stepClass(
  step: "exact" | "related" | "anyone",
  current: string,
  strict: boolean,
  preferSoft: boolean,
): string {
  const order = ["exact", "related", "anyone"] as const;
  const cur = preferSoft ? "anyone" : current || "exact";
  const ci = order.indexOf(cur as (typeof order)[number]);
  const si = order.indexOf(step);
  if (strict && !preferSoft && step !== "exact") return "step skip";
  if (si < ci) return "step past";
  if (si === ci) return "step now";
  return "step";
}

export function SearchTrack({
  waitSeconds,
  joinedAt,
  searchStage,
  secondsUntilNextStage,
  strictSearch,
  relaxationEnabled,
  noMatchSuggestWiden,
  preferSoftMatch,
  onWiden,
  onEnableSoftMatch,
}: SearchTrackProps) {
  const elapsed = useElapsedSeconds(waitSeconds, joinedAt);
  const stage = searchStage || "exact";
  const preferSoft = Boolean(preferSoftMatch);
  const showQuiet = elapsed >= 60;
  const widen = onWiden ?? onEnableSoftMatch;

  return (
    <>
      <RadarScanner scanning />
      <div className="when-scan" style={{ display: "grid", gap: 8, justifyItems: "center" }}>
        <h1 className="headline">Scanning for a signal</h1>
        <p className="lede">Looking for a match. You can stop at any time.</p>
      </div>
      <div className="readout when-scan">
        <div className="timer" aria-label="Elapsed">
          {formatElapsed(elapsed)}
        </div>
      </div>
      <div className="track when-scan">
        <div className="steps" role="tablist" aria-label="Search stages">
          {(["exact", "related", "anyone"] as const).map((s, i) => (
            <div
              key={s}
              className={stepClass(s, stage, !!strictSearch, preferSoft)}
              role="tab"
              aria-selected={stage === s}
              id={`search-step-${s}`}
            >
              {STAGE_LABELS[i]}
            </div>
          ))}
        </div>
        <p className="reach" role="status" aria-live="polite">
          {stageReachText(stage, !!strictSearch, preferSoft)}
        </p>
        {secondsUntilNextStage && secondsUntilNextStage > 0 && !preferSoft && !strictSearch ? (
          <p className="next">Next step in {secondsUntilNextStage}s</p>
        ) : null}
        {showQuiet ? (
          <p className="quiet" role="status">
            Quiet queue right now. Few people fit exactly — try widening this search or checking interests.
          </p>
        ) : null}
        <div className="widen-row">
          {strictSearch && !preferSoft && widen ? (
            <Button variant="ghost" onClick={widen}>
              Widen this search
            </Button>
          ) : null}
          {noMatchSuggestWiden && !preferSoft && widen ? (
            <Button variant="ghost" onClick={widen}>
              Widen this search
            </Button>
          ) : null}
        </div>
      </div>
      {!relaxationEnabled && strictSearch && !preferSoft && noMatchSuggestWiden ? (
        <p className="lede">Turn on relax-over-time in preferences, or widen this search once.</p>
      ) : null}
    </>
  );
}