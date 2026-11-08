import { useEffect, useState } from "react";
import { HeartIcon, LogOutIcon, WifiOffIcon } from "lucide-react";
import { Button } from "../ui/button";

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

function formatGraceDeadline(endsAt: Date | null): string {
  if (!endsAt) {
    return "soon";
  }
  return endsAt.toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });
}

export function PartnerOverlay({
  partner,
  onBackToLobby,
  onLeave,
  liked,
  onLike,
}: {
  partner: PartnerState;
  onBackToLobby: () => void;
  onLeave: () => void;
  liked?: boolean;
  onLike?: () => void;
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
    return (
      <div className="absolute inset-0 z-30 flex items-center justify-center bg-background/70 p-6">
        <div className="w-full max-w-sm rounded-stage border border-border bg-card p-6 text-center shadow-lift">
          <div className="mx-auto mb-4 flex size-12 items-center justify-center rounded-full bg-muted">
            <WifiOffIcon className="size-5" aria-hidden />
          </div>
          <h2 className="font-display text-display-md">Connection lost, waiting for them…</h2>
          <p className="mt-2 text-muted-foreground">
            If they don't return by {formatGraceDeadline(partner.graceEndsAt)}, the call will end.
          </p>
          <div className="mt-5">
            <Button variant="outline" className="h-12" onClick={onLeave}>
              End call
            </Button>
          </div>
        </div>
      </div>
    );
  }

  const drain = drainProgress(partner.likeWindowEndsAt, now);
  const secondsLeft = partner.likeWindowEndsAt
    ? Math.max(0, Math.ceil((partner.likeWindowEndsAt.getTime() - now) / 1000))
    : 0;
  const mm = Math.floor(secondsLeft / 60);
  const ss = String(secondsLeft % 60).padStart(2, "0");

  return (
    <div className="absolute inset-0 z-30 flex items-center justify-center bg-background/90 p-6">
      <div className="w-full max-w-sm rounded-stage border border-border bg-card p-6 text-center shadow-lift">
        <div className="mx-auto mb-4 flex size-12 items-center justify-center rounded-full bg-muted">
          {likeOpen ? <HeartIcon className="size-5 text-you" aria-hidden /> : <LogOutIcon className="size-5" aria-hidden />}
        </div>
        <h2 className="font-display text-display-md">The call ended.</h2>
        {likeOpen ? (
          <>
            <p className="mt-2 text-muted-foreground">Want to stay in touch?</p>
            <p className="mt-1 text-caption tabular-nums text-muted-foreground">
              {mm}:{ss}
            </p>
            <div className="relative mt-4 h-1 w-full overflow-hidden rounded-full bg-muted">
              <div
                className="absolute inset-y-0 right-0 bg-you transition-[width] duration-1000 linear"
                style={{ width: `${100 - drain}%` }}
              />
            </div>
            <div className="mt-5 grid grid-cols-2 gap-3">
              <Button className="h-12" disabled={liked} onClick={() => onLike?.()}>
                {liked ? "Liked" : "Like"}
              </Button>
              <Button variant="outline" className="h-12" onClick={onBackToLobby}>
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
