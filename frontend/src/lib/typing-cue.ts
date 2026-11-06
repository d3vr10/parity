import { loadDesignPreferences, prefersReducedMotion } from "./design-preferences";
import { outputLatencyMs, sfx } from "./sound";

let lastCueAt = 0;
const animations = new WeakMap<HTMLElement, Animation[]>();

export function typingSoundAllowed(opts: {
  chatVisible: boolean;
  composerHasText: boolean;
}): boolean {
  const p = loadDesignPreferences();
  if (!p.soundEnabled || !p.typingSoundEnabled) {
    return false;
  }
  if (!opts.chatVisible || document.hidden || opts.composerHasText) {
    return false;
  }
  return performance.now() - lastCueAt > 8000;
}

export function playTypingStartCue() {
  sfx.typingStart(0.04);
  lastCueAt = performance.now();
}

export function startTypingDots(bubble: HTMLElement) {
  stopTypingDots(bubble);
  const reduced = prefersReducedMotion();
  const lead = 40 + outputLatencyMs();

  const anims: Animation[] = [];
  bubble.querySelectorAll<HTMLElement>("[data-dot]").forEach((dot, i) => {
    if (reduced) {
      anims.push(
        dot.animate([{ opacity: 0.45 }, { opacity: 1 }, { opacity: 0.45 }], {
          duration: 1200,
          delay: lead + i * 150,
          iterations: Infinity,
          easing: "ease-in-out",
        }),
      );
    } else {
      anims.push(
        dot.animate(
          [
            { transform: "translateY(0)", opacity: 0.5 },
            { transform: "translateY(-4px)", opacity: 1, offset: 0.25 },
            { transform: "translateY(0)", opacity: 0.5, offset: 0.5 },
            { transform: "translateY(0)", opacity: 0.5 },
          ],
          {
            duration: 1200,
            delay: lead + i * 150,
            iterations: Infinity,
            easing: "cubic-bezier(0.2, 0.7, 0.2, 1)",
          },
        ),
      );
    }
  });
  animations.set(bubble, anims);
}

export function stopTypingDots(bubble: HTMLElement) {
  const anims = animations.get(bubble);
  if (anims) {
    anims.forEach((a) => a.cancel());
    animations.delete(bubble);
  }
  bubble.animate([{ opacity: 1 }, { opacity: 0 }], { duration: 120, fill: "forwards" }).onfinish = () => {
    bubble.style.opacity = "";
  };
}

export function markChatQuiet() {
  lastCueAt = performance.now();
}
