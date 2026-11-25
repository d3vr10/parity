import { useEffect, useRef, type RefObject } from "react";
import { cn } from "../../lib/utils";

function streamFrom(
  stream: MediaStream | null | undefined,
  source: HTMLVideoElement | null,
): MediaStream | null {
  if (stream) {
    return stream;
  }
  const raw = source?.srcObject ?? null;
  return raw instanceof MediaStream ? raw : null;
}

export function BoundVideo({
  sourceRef,
  stream,
  className,
  mirrored,
  muted = true,
  label,
  onLiveChange,
}: {
  sourceRef?: RefObject<HTMLVideoElement | null>;
  stream?: MediaStream | null;
  className?: string;
  mirrored?: boolean;
  muted?: boolean;
  label?: string;
  onLiveChange?: (live: boolean) => void;
}) {
  const el = useRef<HTMLVideoElement>(null);

  useEffect(() => {
    const dst = el.current;
    if (!dst) {
      return;
    }
    let lastLive: boolean | null = null;
    const report = (live: boolean) => {
      if (lastLive === live) {
        return;
      }
      lastLive = live;
      onLiveChange?.(live);
    };
    const read = () => {
      const media = streamFrom(stream, sourceRef?.current ?? null);
      // Inbound WebRTC video tracks often stay receiver-"muted" until the first frame arrives.
      const liveTrack = media?.getVideoTracks().some((t) => t.readyState === "live");
      const hasPicture = dst.videoWidth > 2 || dst.readyState >= HTMLMediaElement.HAVE_CURRENT_DATA;
      report(Boolean(liveTrack) && (hasPicture || !dst.paused));
    };
    let raf = 0;
    const watchFrames = () => {
      const rv = dst as HTMLVideoElement & {
        requestVideoFrameCallback?: (cb: () => void) => number;
      };
      if (typeof rv.requestVideoFrameCallback === "function") {
        raf = rv.requestVideoFrameCallback(() => read());
      }
    };
    const attach = () => {
      const next = streamFrom(stream, sourceRef?.current ?? null);
      if (dst.srcObject !== next) {
        dst.srcObject = next;
      }
      if (next) {
        void dst.play().then(watchFrames).catch(() => {});
      }
      read();
    };
    attach();
    const id = window.setInterval(attach, 250);
    dst.addEventListener("playing", read);
    dst.addEventListener("loadeddata", read);
    dst.addEventListener("resize", read);
    const media = streamFrom(stream, sourceRef?.current ?? null);
    const tracks = media?.getVideoTracks() ?? [];
    for (const t of tracks) {
      t.addEventListener("mute", read);
      t.addEventListener("unmute", read);
      t.addEventListener("ended", read);
    }
    return () => {
      window.clearInterval(id);
      dst.removeEventListener("playing", read);
      dst.removeEventListener("loadeddata", read);
      dst.removeEventListener("resize", read);
      for (const t of tracks) {
        t.removeEventListener("mute", read);
        t.removeEventListener("unmute", read);
        t.removeEventListener("ended", read);
      }
      if (raf && typeof dst.cancelVideoFrameCallback === "function") {
        dst.cancelVideoFrameCallback(raf);
      }
    };
  }, [sourceRef, stream, onLiveChange]);

  return (
    <video
      ref={el}
      autoPlay
      playsInline
      muted={muted}
      className={cn(mirrored && "mirror", className)}
      aria-label={label}
    />
  );
}
