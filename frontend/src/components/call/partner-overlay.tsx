import { useEffect, useState } from "react";
import { HeartIcon, LogOutIcon } from "lucide-react";
import { Button } from "../ui/button";
import { WaitingLikeScreen } from "./call-screens";

export type PartnerState =
  | { status: "connected" }
  | { status: "reconnecting"; graceEndsAt: Date | null }
  | { status: "ended"; likeWindowEndsAt: Date | null };

const LIKE_WINDOW_MS = 120_000;

function drainProgress(endsAt: Date | null, now: number): number {
  if (!endsAt) {
    return 100;
  }
  const left = Math.max(0, endsAt.getTime() - now);
  return (left / LIKE_WINDOW_MS) * 100;
}

export function PartnerOverlay({
  partner,
  onBackToLobby,
  onLeave: _onLeave,
  liked,
  earlyPreLike,
  crewResolution,
  partnerName = "them",
  onLike,
  vesper,
}: {
  partner: PartnerState;
  onBackToLobby: () => void;
  onLeave: () => void;
  /** Post-call final like submitted (not in-call early flag). */
  liked?: boolean;
  /** In-call early like — hints default at window close only. */
  earlyPreLike?: boolean;
  crewResolution?: "pending" | "mutual" | "no_mutual" | "";
  partnerName?: string;
  onLike?: () => void;
  vesper?: boolean;
}) {
  const [now, setNow] = useState(() => Date.now());

  const likeOpen =
    partner.status === "ended" &&
    partner.likeWindowEndsAt != null &&
    partner.likeWindowEndsAt.getTime() > now;

  useEffect(() => {
    if (partner.status !== "ended" && partner.status !== "reconnecting") {
      return;
    }
    const id = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(id);
  }, [partner.status]);

  if (partner.status === "connected") {
    return null;
  }

  if (partner.status === "reconnecting") {
    return null;
  }

  const drain = drainProgress(partner.likeWindowEndsAt, now);
  const secondsLeft = partner.likeWindowEndsAt
    ? Math.max(0, Math.ceil((partner.likeWindowEndsAt.getTime() - now) / 1000))
    : 0;
  const mm = Math.floor(secondsLeft / 60);
  const ss = String(secondsLeft % 60).padStart(2, "0");

  if (vesper && likeOpen && liked && crewResolution === "pending") {
    return <WaitingLikeScreen visible partnerName={partnerName} />;
  }

  if (vesper && likeOpen) {
    return (
      <section className="screen on" aria-labelledby="like-title">
        <div className="box">
          <h2 id="like-title">Keep them in your crew?</h2>
          <p>
            You talked for <b style={{ color: "var(--text)" }}>{mm}:{ss}</b>. Only a match from both sides keeps the
            chat.
          </p>
          <div className="drain" aria-hidden>
            <i style={{ width: `${100 - drain}%` }} />
          </div>
          <span style={{ color: "var(--muted)" }}>{secondsLeft} seconds to decide</span>
          {earlyPreLike && !liked ? (
            <p style={{ margin: 0, color: "var(--muted)", fontSize: 16 }}>
              You liked during the call — confirm below or choose Not this time.
            </p>
          ) : null}
          <div className="acts">
            <Button size="block" disabled={liked} onClick={() => onLike?.()}>
              {liked ? "Liked" : "Keep as crew"}
            </Button>
            <Button variant="ghost" size="block" onClick={onBackToLobby}>
              Not this time
            </Button>
          </div>
        </div>
      </section>
    );
  }

  if (vesper) {
    return (
      <section className="screen on" aria-labelledby="left-title">
        <div className="box">
          <h2 id="left-title">They left the channel</h2>
          <p>The channel ended before there was time to decide. You can open another one.</p>
          <div className="acts">
            <Button size="block" onClick={onBackToLobby}>
              Back to Meet
            </Button>
          </div>
        </div>
      </section>
    );
  }

  return (
    <div className="absolute inset-0 z-30 flex items-center justify-center bg-background/90 p-6">
      <div className="w-full max-w-sm rounded-stage border border-border bg-card p-6 text-center shadow-lift">
        <div className="mx-auto mb-4 flex size-12 items-center justify-center rounded-full bg-muted">
          {likeOpen ? <HeartIcon className="size-5 text-you" aria-hidden /> : <LogOutIcon className="size-5" aria-hidden />}
        </div>
        <h2 className="font-display text-display-md">The call ended.</h2>
        {likeOpen ? (
          <>
            <p className="mt-2 text-muted-foreground">
              {liked ? "You liked them. Pass to return to the queue." : "Want to stay in touch?"}
            </p>
            <p className="mt-1 text-caption tabular-nums text-muted-foreground">
              {mm}:{ss}
            </p>
            <div className="relative mt-4 h-1 w-full overflow-hidden rounded-full bg-muted">
              <div
                className="absolute inset-y-0 right-0 bg-you transition-[width] duration-1000 linear"
                style={{ width: `${100 - drain}%` }}
              />
            </div>
            <div className="mt-5 flex flex-col gap-2">
              <Button className="h-12 w-full" disabled={liked} onClick={() => onLike?.()}>
                {liked ? "Liked" : "Like"}
              </Button>
              <Button variant="outline" className="h-12 w-full" onClick={onBackToLobby}>
                Pass
              </Button>
            </div>
          </>
        ) : (
          <div className="mt-5">
            <Button onClick={onBackToLobby}>Back to lobby</Button>
          </div>
        )}
      </div>
    </div>
  );
}
