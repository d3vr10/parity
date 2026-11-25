import type { ComponentProps } from "react";
import { cn } from "../../lib/utils";

function Sk({ className, ...props }: ComponentProps<"span">) {
  return <span className={cn("sk", className)} aria-hidden {...props} />;
}

export function MeetLoadingSkeleton({ className }: { className?: string }) {
  return (
    <div className={cn("sk-meet", className)} role="status" aria-label="Loading Meet">
      <section className="panel">
        <div className="ptitle-sk">
          <Sk className="line sk-w30" />
          <Sk className="line sk-w30" />
        </div>
        {[0, 1, 2].map((i) => (
          <div className="skrow" key={i}>
            <div className="sk-stack">
              <Sk className="h sk-w30" />
              <Sk className="line sk-w50" />
            </div>
            <Sk style={{ width: 46, height: 18 }} />
          </div>
        ))}
        <div className="skrow">
          <div className="sk-stack">
            <Sk className="line sk-w40" />
            <Sk className="line sk-w60" />
          </div>
          <Sk style={{ width: 48, height: 22 }} />
        </div>
      </section>
      <section className="sk-center">
        <div className="sk-ring">
          <Sk className="round" />
        </div>
        <div className="sk-stack" style={{ width: "min(320px, 80%)", justifyItems: "center" }}>
          <Sk className="h sk-w70" />
          <Sk className="line sk-w100" />
          <Sk className="line sk-w80" />
        </div>
        <Sk className="cut" style={{ width: 220, height: 46 }} />
      </section>
      <div className="sk-aside">
        <section className="panel">
          <div className="ptitle-sk">
            <Sk className="line sk-w30" />
            <Sk className="line sk-w20" />
          </div>
          {[0, 1, 2, 3].map((i) => (
            <div className="skrow" key={i}>
              <Sk className="round" style={{ width: 20, height: 20 }} />
              <div className="sk-stack">
                <Sk className="line sk-w60" />
              </div>
            </div>
          ))}
        </section>
        <section className="panel">
          <div className="ptitle-sk">
            <Sk className="line sk-w20" />
            <Sk className="line sk-w20" />
          </div>
          {[0, 1, 2].map((i) => (
            <div className="skrow" key={i}>
              <Sk className="round av" />
              <div className="sk-stack">
                <Sk className="line sk-w40" />
                <Sk className="line sk-w70" />
              </div>
            </div>
          ))}
        </section>
      </div>
    </div>
  );
}

export function CrewLoadingSkeleton({ className }: { className?: string }) {
  return (
    <main className={cn("crew-grid sk-crew", className)} role="status" aria-label="Loading Crew">
      <section className="panel list-panel">
        <div className="sk-pad sk-stack">
          <Sk className="h sk-w100" />
          <div style={{ display: "flex", gap: 8 }}>
            <Sk style={{ width: 48, height: 26 }} />
            <Sk style={{ width: 64, height: 26 }} />
            <Sk style={{ width: 64, height: 26 }} />
          </div>
        </div>
        {Array.from({ length: 6 }, (_, i) => (
          <div className="skrow" key={i}>
            <Sk className="round av" />
            <div className="sk-stack">
              <Sk className="line sk-w40" />
              <Sk className="line sk-w80" />
            </div>
          </div>
        ))}
      </section>
      <section className="panel convo-panel">
        <div className="skrow" style={{ borderTop: 0, borderBottom: "1px solid var(--line-soft)" }}>
          <Sk className="round av" />
          <div className="sk-stack">
            <Sk className="line sk-w30" />
            <Sk className="line sk-w20" />
          </div>
        </div>
        <div className="sk-bubbles">
          <Sk className="sk-w50" />
          <Sk className="sk-w40 me" />
          <Sk className="sk-w60" />
          <Sk className="sk-w30 me" />
          <Sk className="sk-w40" />
        </div>
        <div className="skrow">
          <Sk className="h sk-w100" />
          <Sk style={{ width: 52, height: 44 }} />
        </div>
      </section>
      <section className="panel file">
        <div className="sk-pad sk-stack" style={{ justifyItems: "center" }}>
          <Sk className="round" style={{ width: 72, height: 72 }} />
          <Sk className="h sk-w50" />
          <Sk className="line sk-w30" />
        </div>
        <div className="skrow">
          <div className="sk-stack">
            <Sk className="line sk-w30" />
            <Sk className="line sk-w70" />
          </div>
        </div>
        <div className="skrow">
          <div className="sk-stack">
            <Sk className="line sk-w40" />
            <Sk className="line sk-w60" />
          </div>
        </div>
      </section>
    </main>
  );
}

export function YouLoadingSkeleton({ className }: { className?: string }) {
  return (
    <div className={cn("sk-you", className)} role="status" aria-label="Loading You">
      <section className="panel">
        <div className="skrow" style={{ borderTop: 0, padding: 22 }}>
          <Sk className="round" style={{ width: 72, height: 72 }} />
          <div className="sk-stack">
            <Sk className="h sk-w40" />
            <Sk className="line sk-w30" />
          </div>
        </div>
      </section>
      {[0, 1, 2].map((block) => (
        <section className="panel" key={block}>
          <div className="ptitle-sk">
            <Sk className="line sk-w20" />
            {block === 2 ? <Sk className="line sk-w20" /> : null}
          </div>
          {[0, 1].map((row) => (
            <div className="skrow" key={row}>
              {block === 1 ? (
                <Sk className="round" style={{ width: 20, height: 20 }} />
              ) : null}
              <div className="sk-stack">
                <Sk className="line sk-w40" />
                <Sk className="line sk-w60" />
              </div>
              <Sk style={{ width: block === 0 ? 46 : 80, height: block === 0 ? 22 : 30 }} />
            </div>
          ))}
        </section>
      ))}
    </div>
  );
}

export function CallLoadingSkeleton({ className }: { className?: string }) {
  return (
    <div className={cn("sk-call", className)} role="status" aria-label="Opening channel">
      <div className="hudsk">
        <Sk className="round" style={{ width: 10, height: 10 }} />
        <Sk className="line sk-w30" />
        <Sk className="line sk-w30" />
      </div>
      <Sk className="round" style={{ width: "min(220px, 40vw)", aspectRatio: "1" }} />
      <div className="msg">Opening channel</div>
      <div className="ctls">
        <Sk />
        <Sk />
        <Sk className="wide" />
        <Sk />
        <Sk className="wide" />
      </div>
    </div>
  );
}

export function ListLoadingSkeleton({ className }: { className?: string }) {
  return (
    <main className={cn("crew-grid sk-crew", className)} role="status" aria-label="Loading">
      <section className="panel list-panel">
        <div className="sk-pad sk-stack">
          <Sk className="h sk-w100" />
          <div style={{ display: "flex", gap: 8 }}>
            <Sk style={{ width: 48, height: 26 }} />
            <Sk style={{ width: 64, height: 26 }} />
            <Sk style={{ width: 64, height: 26 }} />
          </div>
        </div>
        {Array.from({ length: 8 }, (_, i) => (
          <div className="skrow" key={i}>
            <Sk className="round av" />
            <div className="sk-stack">
              <Sk className="line sk-w40" />
              <Sk className="line sk-w80" />
            </div>
          </div>
        ))}
      </section>
    </main>
  );
}