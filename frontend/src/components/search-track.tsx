export function SearchTrack({
  waitSeconds,
  widening,
  relaxationEnabled,
  onWiden,
}: {
  waitSeconds: number;
  widening: boolean;
  relaxationEnabled: boolean;
  onWiden?: () => void;
}) {
  const max = 60;
  const pct = Math.min(100, (waitSeconds / max) * 100);
  const tick15 = (15 / max) * 100;
  const tick35 = (35 / max) * 100;

  return (
    <div className="w-full space-y-4 text-left">
      <h2 className="font-display text-[28px] font-semibold tracking-tight text-foreground">
        Looking for someone
      </h2>
      <div className="relative h-2 w-full overflow-hidden rounded-full bg-line">
        <div
          className="absolute inset-y-0 left-0 rounded-full bg-ink transition-[width] duration-1000 ease-linear"
          style={{ width: `${pct}%` }}
        />
        <div className="absolute top-0 h-full w-px bg-ink/30" style={{ left: `${tick15}%` }} />
        <div className="absolute top-0 h-full w-px bg-ink/30" style={{ left: `${tick35}%` }} />
        {widening ? (
          <div
            className="absolute inset-y-0 rounded-full bg-ink/10 transition-opacity duration-300"
            style={{ left: `${tick15}%`, right: 0 }}
          />
        ) : null}
      </div>
      <div className="min-h-[1.25rem] space-y-2">
        {widening ? (
          <p className="text-sm text-muted-foreground transition-opacity duration-300">Widening the search</p>
        ) : waitSeconds >= 15 && !relaxationEnabled ? (
          <p className="text-sm text-muted-foreground">Search stays narrow.</p>
        ) : null}
        {waitSeconds >= 15 && !relaxationEnabled && onWiden ? (
          <button
            type="button"
            className="text-sm font-medium text-ink underline-offset-2 hover:underline"
            onClick={onWiden}
          >
            Widen it
          </button>
        ) : null}
      </div>
    </div>
  );
}
