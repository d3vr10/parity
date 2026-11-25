import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
  type CSSProperties,
  type RefObject,
} from "react";
import { MicOffIcon, TypeIcon, VideoIcon, Volume2Icon } from "lucide-react";
import { useViewportAspect } from "../../hooks/useViewportAspect";
import { useIsLgUp } from "../../lib/use-media";
import { cn } from "../../lib/utils";
import {
  CameraOffFallback,
  HealthIcon,
  VoiceBlob,
  healthCopy,
  levelLabel,
  type Level,
  type StageProps,
} from "./stage";
import { BoundVideo } from "./bound-video";
import { PeerFeedLoading } from "./peer-feed-loading";

const POS_KEY = "parity.selfview.pos";
const CORNER_KEY = "parity.selfview.corner";
/** Pixels from a stage edge to snap PiP into that corner. */
const SNAP_REACH_PX = 26;

type NormPos = { nx: number; ny: number };

function loadPos(): NormPos {
  try {
    const raw = sessionStorage.getItem(POS_KEY);
    if (raw) {
      const p = JSON.parse(raw) as NormPos;
      if (typeof p.nx === "number" && typeof p.ny === "number") {
        return { nx: clamp01(p.nx), ny: clamp01(p.ny) };
      }
    }
    const corner = sessionStorage.getItem(CORNER_KEY);
    if (corner === "tl") {
      return { nx: 0, ny: 0 };
    }
    if (corner === "tr") {
      return { nx: 1, ny: 0 };
    }
    if (corner === "bl") {
      return { nx: 0, ny: 1 };
    }
  } catch {
    /* ignore */
  }
  return { nx: 1, ny: 1 };
}

function savePos(p: NormPos) {
  try {
    sessionStorage.setItem(POS_KEY, JSON.stringify(p));
  } catch {
    /* ignore */
  }
}

function clamp01(n: number) {
  return Math.min(1, Math.max(0, n));
}

function levelIcon(level: Level) {
  if (level === "text") {
    return TypeIcon;
  }
  if (level === "voice") {
    return Volume2Icon;
  }
  return VideoIcon;
}

function tileAspect(viewportAspect: number, isTablet: boolean): number {
  if (viewportAspect > 1) {
    return 16 / 9;
  }
  if (isTablet) {
    return 3 / 4;
  }
  const min = 9 / 19.5;
  const max = 3 / 4;
  return Math.min(max, Math.max(min, viewportAspect));
}

function tileWidthCss(viewportAspect: number, isTablet: boolean): string {
  if (viewportAspect > 1) {
    return "clamp(120px, 22vw, 200px)";
  }
  if (isTablet) {
    return "clamp(140px, 22vw, 180px)";
  }
  return "clamp(96px, 28vw, 120px)";
}

function clampRect(
  bounds: DOMRect,
  tileW: number,
  tileH: number,
  barH: number,
) {
  const pad = 8;
  const top = Math.max(pad, bounds.top + pad);
  const bottom = Math.min(window.innerHeight - barH - pad, bounds.bottom - pad);
  const left = Math.max(pad, bounds.left + pad);
  const right = Math.min(window.innerWidth - pad, bounds.right - pad);
  const minX = left;
  const maxX = Math.max(minX, right - tileW);
  const minY = top;
  const maxY = Math.max(minY, bottom - tileH);
  return { minX, maxX, minY, maxY };
}

function pxFromNorm(norm: NormPos, box: ReturnType<typeof clampRect>) {
  return {
    x: box.minX + norm.nx * (box.maxX - box.minX),
    y: box.minY + norm.ny * (box.maxY - box.minY),
  };
}

function normFromPx(x: number, y: number, box: ReturnType<typeof clampRect>): NormPos {
  const dx = box.maxX - box.minX;
  const dy = box.maxY - box.minY;
  return {
    nx: dx <= 0 ? 1 : clamp01((x - box.minX) / dx),
    ny: dy <= 0 ? 1 : clamp01((y - box.minY) / dy),
  };
}

function snapToCorners(x: number, y: number, box: ReturnType<typeof clampRect>) {
  let sx = x;
  let sy = y;
  if (x - box.minX <= SNAP_REACH_PX) {
    sx = box.minX;
  } else if (box.maxX - x <= SNAP_REACH_PX) {
    sx = box.maxX;
  }
  if (y - box.minY <= SNAP_REACH_PX) {
    sy = box.minY;
  } else if (box.maxY - y <= SNAP_REACH_PX) {
    sy = box.maxY;
  }
  return { x: sx, y: sy };
}

export type YouSelfViewProps = StageProps & {
  boundsRef: RefObject<HTMLElement | null>;
  controlBarRef: RefObject<HTMLElement | null>;
  onSwap?: () => void;
  /** Keep picture-in-picture on large breakpoints (overlay layout). */
  forceFloat?: boolean;
  className?: string;
};

export function YouSelfView({
  who = "you",
  level,
  health,
  videoRef,
  stream,
  muted,
  cameraOff,
  audioLevel = 0,
  seed,
  boundsRef,
  controlBarRef,
  mirrored,
  onSwap,
  forceFloat,
  className,
}: YouSelfViewProps) {
  const isLgUp = useIsLgUp(1024);
  const isLg = isLgUp && !forceFloat;
  const viewportAspect = useViewportAspect();
  const isTablet =
    !isLg && typeof window !== "undefined" && window.innerWidth >= 768 && viewportAspect <= 1;
  const tileRef = useRef<HTMLDivElement>(null);
  const [norm, setNorm] = useState<NormPos>(loadPos);
  const [pos, setPos] = useState<{ x: number; y: number } | null>(null);
  const [tilePx, setTilePx] = useState({ w: 112, h: 150 });
  const [dragging, setDragging] = useState(false);
  const [videoLive, setVideoLive] = useState(false);
  const dragRef = useRef<{
    pointerId: number;
    startX: number;
    startY: number;
    originX: number;
    originY: number;
    moved: boolean;
  } | null>(null);
  const posRef = useRef(pos);

  const visibleVideo = level === "full" && !cameraOff;
  const pipHidden = !isLg && level === "text";
  const LevelIcon = levelIcon(level);
  const isYou = who === "you";
  const mirror = mirrored ?? isYou;
  const canSwap = Boolean(onSwap) && !isLg && !pipHidden;
  /** PiP / docked self preview: no mute or connection overlays (controls + HUD cover that). */
  const hideOwnStatusChrome = isYou;
  const showHealth = !hideOwnStatusChrome && health !== "good";
  const ariaLabel = canSwap
    ? isYou
      ? "Your preview. Drag to move, tap to show large."
      : "Their preview. Drag to move, tap to show large."
    : isYou
      ? level === "voice"
        ? "Your audio"
        : "Your camera preview"
      : "Your match";

  useEffect(() => {
    posRef.current = pos;
  }, [pos]);

  const barHeight = () => controlBarRef.current?.getBoundingClientRect().height ?? 88;

  const layoutBox = useCallback(() => {
    const bounds = boundsRef.current?.getBoundingClientRect();
    if (!bounds) {
      return null;
    }
    return clampRect(bounds, tilePx.w, tilePx.h, barHeight());
  }, [boundsRef, tilePx.h, tilePx.w]);

  const applyNorm = useCallback(
    (next: NormPos) => {
      const box = layoutBox();
      if (!box) {
        return;
      }
      const px = pxFromNorm(next, box);
      setPos(px);
    },
    [layoutBox],
  );

  const measureTile = useCallback(() => {
    const el = tileRef.current;
    if (!el) {
      return;
    }
    const r = el.getBoundingClientRect();
    if (r.width > 0 && r.height > 0) {
      setTilePx({ w: r.width, h: r.height });
    }
  }, []);

  useLayoutEffect(() => {
    measureTile();
  }, [measureTile, isLg, viewportAspect, level, isTablet]);

  useLayoutEffect(() => {
    if (isLg || pipHidden) {
      return;
    }
    applyNorm(norm);
  }, [applyNorm, isLg, norm, pipHidden, tilePx, viewportAspect]);

  useEffect(() => {
    if (isLg) {
      return;
    }
    const onResize = () => {
      measureTile();
      applyNorm(norm);
    };
    window.addEventListener("resize", onResize);
    window.addEventListener("orientationchange", onResize);
    return () => {
      window.removeEventListener("resize", onResize);
      window.removeEventListener("orientationchange", onResize);
    };
  }, [applyNorm, isLg, measureTile, norm]);

  const onPointerDown = (e: React.PointerEvent) => {
    if (isLg || pipHidden || e.button === 1 || e.button === 2) {
      return;
    }
    const box = layoutBox();
    const current = posRef.current ?? (box ? pxFromNorm(norm, box) : null);
    if (!current) {
      return;
    }
    dragRef.current = {
      pointerId: e.pointerId,
      startX: e.clientX,
      startY: e.clientY,
      originX: current.x,
      originY: current.y,
      moved: false,
    };
    (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
  };

  const onPointerMove = (e: React.PointerEvent) => {
    const d = dragRef.current;
    if (!d || d.pointerId !== e.pointerId || isLg) {
      return;
    }
    const dx = e.clientX - d.startX;
    const dy = e.clientY - d.startY;
    if (!d.moved && Math.hypot(dx, dy) < 8) {
      return;
    }
    d.moved = true;
    if (!dragging) {
      setDragging(true);
    }
    const box = layoutBox();
    if (!box) {
      return;
    }
    const x = Math.min(box.maxX, Math.max(box.minX, d.originX + dx));
    const y = Math.min(box.maxY, Math.max(box.minY, d.originY + dy));
    setPos({ x, y });
  };

  const endDrag = (e: React.PointerEvent) => {
    const d = dragRef.current;
    if (!d || d.pointerId !== e.pointerId) {
      return;
    }
    dragRef.current = null;
    setDragging(false);
    try {
      (e.currentTarget as HTMLElement).releasePointerCapture(e.pointerId);
    } catch {
      /* not captured */
    }
    if (isLg) {
      return;
    }
    if (!d.moved) {
      if (canSwap) {
        onSwap?.();
      }
      return;
    }
    const box = layoutBox();
    const p = posRef.current;
    if (!box || !p) {
      return;
    }
    const snapped = snapToCorners(p.x, p.y, box);
    setPos(snapped);
    const next = normFromPx(snapped.x, snapped.y, box);
    setNorm(next);
    savePos(next);
  };

  const onKeyDown = (e: React.KeyboardEvent) => {
    if (isLg || pipHidden) {
      return;
    }
    const step = e.shiftKey ? 48 : 16;
    let dx = 0;
    let dy = 0;
    if (e.key === "ArrowLeft") {
      dx = -step;
    } else if (e.key === "ArrowRight") {
      dx = step;
    } else if (e.key === "ArrowUp") {
      dy = -step;
    } else if (e.key === "ArrowDown") {
      dy = step;
    } else {
      return;
    }
    e.preventDefault();
    const box = layoutBox();
    if (!box) {
      return;
    }
    const current = posRef.current ?? pxFromNorm(norm, box);
    const x = Math.min(box.maxX, Math.max(box.minX, current.x + dx));
    const y = Math.min(box.maxY, Math.max(box.minY, current.y + dy));
    setPos({ x, y });
    const next = normFromPx(x, y, box);
    setNorm(next);
    savePos(next);
  };

  const dim =
    !hideOwnStatusChrome && (health === "reconnecting" || health === "offline");
  const width = tileWidthCss(viewportAspect, isTablet);
  const aspect = tileAspect(viewportAspect, isTablet);
  const floatStyle = (): CSSProperties | undefined => {
    if (isLg) {
      return undefined;
    }
    return {
      position: "fixed",
      zIndex: 10,
      width,
      aspectRatio: String(aspect),
      touchAction: "none",
      left: pos?.x ?? undefined,
      top: pos?.y ?? undefined,
      right: pos ? undefined : 12,
      bottom: pos ? undefined : barHeight() + 12,
      cursor: dragging ? "grabbing" : "grab",
    };
  };

  return (
    <div
      ref={tileRef}
      role="group"
      tabIndex={isLg || pipHidden ? undefined : 0}
      aria-label={ariaLabel}
      aria-roledescription="draggable picture-in-picture"
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={endDrag}
      onPointerCancel={endDrag}
      onKeyDown={onKeyDown}
      style={floatStyle()}
      className={cn(
        "overflow-hidden bg-card shadow-lift",
        isLg
          ? "relative flex min-h-0 w-full flex-1 rounded-stage border"
          : "rounded-panel border-0",
        isLg && pipHidden && "pointer-events-none h-0 min-h-0 w-0 flex-none overflow-hidden border-0 opacity-0 shadow-none",
        !isLg && pipHidden && "pointer-events-none invisible scale-95 opacity-0",
        dim && "opacity-80",
        className,
      )}
    >
      {visibleVideo ? (
        <BoundVideo
          sourceRef={videoRef}
          stream={stream}
          muted
          mirrored={mirror}
          label={isYou ? "Your video" : "Their video"}
          onLiveChange={setVideoLive}
          className={cn(
            "pointer-events-none absolute inset-0 size-full object-cover",
            pipHidden && !isLg && "invisible",
          )}
        />
      ) : null}
      {visibleVideo && !videoLive && health !== "offline" ? <PeerFeedLoading who={who} /> : null}
      <div
        className={cn(
          "pointer-events-none absolute inset-0 bg-linear-to-b from-primary/10 via-transparent to-primary/20",
          visibleVideo && "hidden",
        )}
        aria-hidden
      />
      <div
        className={cn(
          "pointer-events-none relative flex h-full flex-col items-center justify-center",
          visibleVideo && "opacity-0",
        )}
      >
        {level === "text" ? (
          isLg ? (
            <>
              <div
                className={cn(
                  "flex size-9 items-center justify-center rounded-full border-2",
                  isYou ? "border-you bg-you-tint" : "border-them bg-them-tint",
                )}
                aria-hidden
              />
              <span className="text-[11px] text-muted-foreground">Text chat coming soon</span>
            </>
          ) : null
        ) : cameraOff && level === "full" ? (
          <CameraOffFallback who={who} compact />
        ) : (
          <div className={cn(!isLg && "w-[55%] max-w-none [&>div]:size-full [&>div]:max-h-none")}>
            <VoiceBlob who={who} audioLevel={audioLevel} muted={muted} seed={seed} />
          </div>
        )}
      </div>
      {isLg ? (
        <div className="absolute inset-x-2 bottom-2 flex items-center justify-center">
          <div
            className={cn(
              "flex min-h-9 items-center gap-2 rounded-full border bg-card/90 px-3 text-small font-bold shadow-soft backdrop-blur-sm",
              isYou ? "border-you/50 text-you-ink" : "border-them/50 text-them-ink",
            )}
          >
            <LevelIcon className="size-3.5 shrink-0" aria-hidden />
            <span>{levelLabel[level]}</span>
            {!hideOwnStatusChrome ? (
              <>
                <span title={healthCopy[health]}>
                  <HealthIcon health={health} />
                  <span className="sr-only">{healthCopy[health]}</span>
                </span>
                {health === "reconnecting" ? (
                  <span className="text-caption font-normal text-muted-foreground">Reconnecting…</span>
                ) : null}
              </>
            ) : null}
          </div>
        </div>
      ) : showHealth ? (
        <span
          className="pointer-events-none absolute right-1.5 top-1.5 rounded-full bg-card/80 p-1 text-muted-foreground shadow-soft"
          title={healthCopy[health]}
        >
          <HealthIcon health={health} />
          <span className="sr-only">{healthCopy[health]}</span>
        </span>
      ) : (
        <span className="sr-only">{healthCopy[health]}</span>
      )}
      {muted && !hideOwnStatusChrome ? (
        <span
          className="pointer-events-none absolute bottom-1.5 left-1.5 rounded-full border border-card bg-card/90 p-1 text-muted-foreground shadow-soft"
          title="Microphone muted"
        >
          <MicOffIcon className="size-3.5" aria-hidden />
          <span className="sr-only">Microphone muted</span>
        </span>
      ) : hideOwnStatusChrome && muted ? (
        <span className="sr-only">Microphone muted</span>
      ) : null}
    </div>
  );
}
