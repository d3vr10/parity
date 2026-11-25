import { MicOffIcon } from "lucide-react";
import { cn } from "../../lib/utils";
import { LevelPips } from "../vesper/pips";
import { levelDataAttr } from "../../lib/call-level-data";
import { healthCopy, levelLabel, type Level, type ConnectionHealth } from "./stage";

export function CallTopChip({
  youLevel,
  themLevel,
  themHealth,
  youMuted,
  themMuted,
  partnerName = "Match",
  elapsed,
  className,
}: {
  youLevel: Level;
  themLevel: Level;
  themHealth: ConnectionHealth;
  youMuted?: boolean;
  themMuted?: boolean;
  partnerName?: string;
  elapsed?: string;
  className?: string;
}) {
  const connWeak = themHealth === "weak" || themHealth === "reconnecting" || themHealth === "offline";
  const chipLabel = `Channel with ${partnerName}. You send ${levelLabel[youLevel]}, receive ${levelLabel[themLevel]}.${youMuted ? " Your microphone is muted (use the bottom bar to unmute)." : ""}`;

  return (
    <div className={cn("hud", className)}>
      <div className="chip" role="group" aria-label={chipLabel}>
        <span
          className="dot"
          aria-hidden
          style={
            connWeak
              ? { background: "var(--you)", boxShadow: "0 0 10px var(--you)" }
              : undefined
          }
        />
        <span className="nm">{partnerName}</span>
        {elapsed ? <span className="tm tabular-nums">{elapsed}</span> : null}
        <span className="sep" aria-hidden />
        <span className="lv" title="What you receive from them">
          Them <LevelPips level={themLevel} />
          <span className="sr-only">{levelLabel[themLevel]}</span>
        </span>
        <span className="lv" title="What you send">
          You <LevelPips level={youLevel} />
          <span className="sr-only">{levelLabel[youLevel]}</span>
        </span>
        <span className="sr-only">{healthCopy[themHealth]}</span>
      </div>
      {connWeak ? (
        <div className="pill weak" role="status">
          <span className="bar" aria-hidden />
          Signal is weak. Reconnecting. The channel stays open.
        </div>
      ) : null}
      {themMuted ? (
        <div className="pill peer-muted" role="status">
          <MicOffIcon className="ico" aria-hidden />
          They are muted
        </div>
      ) : null}
    </div>
  );
}

export { levelDataAttr };