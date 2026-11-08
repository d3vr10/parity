# Revision 2: Floating, draggable "You" self-view (below `lg`)

Scope: `frontend/src/components/call/*` only (`meeting-room.tsx`, `stage.tsx`, new `self-view.tsx`, small hook). **No changes to `CallPage.tsx` props or WebRTC code.** Production UI, no dev panel, no scenario menu.

## Problem

Below `lg` the "You" stage is a flat 104px strip under Them. It is cramped (blob, chip and health fight for space) and wastes vertical space Them could use. At `lg` and up the side-by-side layout is fine and must not change.

## 1. Layout

| Breakpoint | Behavior |
|---|---|
| `< lg` (phones, tablets) | Them fills the whole stage area. "You" is a floating tile over it. |
| `>= lg` | Unchanged: Them and You side by side, no floating. |

- Remove the `h-[104px]` strip wrapper below `lg`.
- Them stage fills `main` (minus padding) and keeps the safety shield and the escalation banner.
- The control bar, safe-area insets and `h-dvh` / no-scroll rules stay.

## 2. Self-view tile

**Always mounted.** The `<video ref={localVideo}>` must stay in the DOM at every level and at every size. Hide it with opacity or `invisible`, never unmount it (WebRTC refs are attached once).

**Size and aspect ratio (adaptive, portrait):**

Compute `viewportAspect = innerWidth / innerHeight` (hook `useViewportAspect`, updates on `resize` and `orientationchange`, throttled).

| Context | Tile aspect (w:h) | Width |
|---|---|---|
| Portrait phone | viewport ratio, clamped to `[9/19.5, 3/4]` | `clamp(96px, 28vw, 120px)` |
| Portrait tablet (`min-width: 768px`) | `3/4` | `clamp(140px, 22vw, 180px)` |
| Landscape (`viewportAspect > 1`), still `< lg` | `16/9` | `clamp(120px, 22vw, 200px)` |

- Set the height from width and aspect (inline style `aspect-ratio`, or computed `height`). Never let it be flatter than 3:4 in portrait.
- Rounded `rounded-panel`, `border`, `shadow-lift`, `overflow-hidden`, `bg-card`.

**Content by level (my level, `modeMe`):**

| Level | Tile shows |
|---|---|
| `full` | Mirrored self video fills the tile. |
| `voice` | Small voice blob (existing `VoiceBlob`, scaled to about 55% of tile width), saffron. Video hidden but mounted. |
| `text` | **Tile hidden** (no media being sent). Video still mounted, off-screen or `invisible`. When the level rises to voice or full, the tile fades and scales in (about 200ms, opacity and transform only, reduced-motion safe). |

- Chip: a small pill pinned inside the bottom of the tile. It shows the level icon and the health icon only, with no text label below `lg`. Full text ("Voice", "Reconnecting…") goes in an `sr-only` span. It never overlaps the blob (blob is centered in the upper 70%).
- `muted` shows the existing mic-off badge on the blob.
- Health `reconnecting` or `offline`: show the health icon pulsing on the chip and dim the tile (`opacity-80`).

## 3. Drag and snap

- Pointer events (`onPointerDown/Move/Up/Cancel`) with `setPointerCapture`; `touch-action: none` on the tile only. Works for touch and mouse.
- Drag threshold of 6px before it counts as a drag, so a tap is not a drag.
- Clamp inside the room area: left/right 8px margin, top below the top safe-area (leave clear of the safety shield zone), bottom above the control bar (measure its height with a ref or `ResizeObserver`, or use a CSS variable).
- **Snap to the nearest of 4 corners on release** with a short transition (about 180ms, `transform`, cubic-bezier calm). Corners are inset by 12px and respect the safe areas.
- **Default corner:** bottom-right.
- **Avoid collisions:** the top-right corner is the safety shield, which is 44px at `top-2 right-2`. Offset the top corners below the shield (about 64px from the top) so the tile never covers it.
- Persist the corner in `sessionStorage` (`parity.selfview.corner`); restore on mount.
- On resize or orientation change, re-snap to the stored corner.
- Z-order: above the Them stage and its chip, **below** the escalation banner, partner overlay and sheets (`z-10` for the tile; banner `z-20`).
- Keyboard and accessibility: the tile is `role="group"` with `aria-label="Your camera preview"` (voice level: "Your audio"). Provide a visually small but focusable "Move" control: arrow keys move it between corners (`ArrowLeft/Right/Up/Down` while focused). Reduced motion: no snap transition, jump directly.
- Do not capture Them's pointer events outside the tile.

## 4. Them stage changes

- Them fills the freed space. At `voice` level the blob may be larger (`size-32`, `sm:size-40`), but must stay within about 40% of stage height.
- Chip for Them stays top-left. The shield stays top-right. The incoming-request banner stays below them (`top-14`).
- Them at `text` level: unchanged presence behaviour.

## 5. Acceptance checklist

- [ ] 390x844 and 320x640: no scroll, Them fills the area, the self-view tile floats bottom-right.
- [ ] Portrait tile ratio is roughly viewport-adaptive (tall) and never a flat strip.
- [ ] Tablet (768x1024): tile is about 3:4, 140 to 180px wide.
- [ ] Landscape phone (844x390): tile is 16:9, does not cover the control bar.
- [ ] `lg`+ (>=1024px): layout identical to today, no floating tile.
- [ ] Drag works with touch and mouse; releases snap to the nearest corner; a tap does not move it.
- [ ] The tile never covers the safety shield, the control bar, or an open escalation banner.
- [ ] Corner persists across reload within the session; re-snaps after rotation.
- [ ] `text` level: tile hidden, `localVideo` ref still non-null; raising the level shows it.
- [ ] `full` level: local video visible and mirrored inside the tile.
- [ ] Both `<video>` elements stay mounted across all level changes.
- [ ] `prefers-reduced-motion`: no snap or fade animation.
- [ ] `npm run build` and `npm test` pass; no new unused locals.

## 6. Out of scope

Tap to enlarge or swap, pinch resize, picture-in-picture browser API, in-call text composer, real audio levels (keep passing `audioLevel` through if present).

## 7. Implementation notes for the agent

- New: `components/call/self-view.tsx` (the floating tile, drag and snap logic), `hooks/useViewportAspect.ts`, optional `lib/use-media.ts` helper for `lg`.
- `MeetingRoom` keeps its props. Render the `<Stage who="you" />` content inside `SelfView` below `lg`; at `lg+` render the existing side-by-side `Stage`. To keep one video element, render a **single** `You` component and switch its wrapper classes with CSS (`lg:static lg:contents`...), or use the `useIsLarge()` media hook to pick the wrapper. Do **not** mount two `<video ref={localVideo}>` elements.
- Reuse `VoiceBlob` (export it from `stage.tsx`).
- Use existing tokens: `--you`, `--you-tint`, `rounded-panel`, `shadow-lift`.
