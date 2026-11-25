# Task: Rework the in-call screen (overlay layout) — for v0

> **Visuals superseded** by `docs/tasks/vesper-ui-implementation.md` (Vesper Station design, tokens, chat drawer and phone-keyboard handling). The Stage × Extras × State model below still applies. Where this file names saffron/lagoon tokens or Tailwind-only styling, follow the Vesper task instead.

## Goal

Rework the meeting-room UI so the media stage fills the screen and everything
else is layered on top. The current layout stacks five bands (presence strip,
video, chat, composer, control bar) and runs out of room on a 360×640 phone,
especially with the keyboard open.

This is a **UI/layout rework only**. Do not change props contracts, hooks,
WebRTC, signaling, or backend. Keep `MeetingRoomProps` (and the sub-component
props) unchanged unless a change is listed under "Allowed prop additions".

## Stack and conventions (match the repo)

- React 19, Vite, TypeScript, Tailwind v4, Radix primitives, `vaul` (drawer),
  `lucide-react`, `motion`, `sonner`. Existing `components/ui/*` (shadcn-style).
- Use existing design tokens from `frontend/src/index.css`:
  `--you` / `--you-tint` / `--you-ink` (saffron = you),
  `--them` / `--them-tint` / `--them-ink` (lagoon = them),
  `--alert` (report/shield), `--scrim`, `bg-card`, `rounded-panel`, `shadow-lift`.
- Fonts already loaded: Bricolage Grotesque, Atkinson Hyperlegible.
- Dark and light themes must both work (see `lib/theme.tsx`). Never hardcode colors.

## Files in scope

`frontend/src/components/call/`:
`meeting-room.tsx` (main rewrite), `stage.tsx`, `control-bar.tsx`,
`incall-chat.tsx`, `presence-row.tsx`, `self-view.tsx`, `partner-overlay.tsx`,
`escalation-card.tsx`. New files allowed in the same folder (see below).
Screen wiring is in `screens/CallPage.tsx` — should not need changes.

## Core model: Stage × Extras × State

Do not build nine separate screens. Build one composition driven by two inputs.

`Level = "text" | "voice" | "full"`. `stageThem.level` = what you RECEIVE,
`stageYou.level` = what you SEND.

### 1. Stage (from what you receive: `stageThem.level`)

| Receive | Stage |
|---|---|
| `full` | Peer video, full-bleed, edge to edge (respect safe areas). Chat overlays its lower part. |
| `voice` | Waveform/`VoiceBlob` in a ring centered in the upper area replaces video. Chat overlays the lower part. |
| `text` | No media. Chat is the screen: a full-height scrolling list ("chat-first"). |

### 2. Extras (from what you send: `stageYou.level`)

| Send | Extras |
|---|---|
| `text` | Composer only. No mic button, no camera button, no self-view. |
| `voice` | + mic toggle button. |
| `full` | + mic toggle, camera toggle, and a small **draggable** self-view thumbnail (existing `YouSelfView` drag logic; keep it, restyle only). |

Self-view is shown only when sending `full`. The existing swap-on-tap behavior
may stay on mobile when both sides are `full`.

### 3. Controls placement

- Receive `full` or `voice`: **vertical icon rail on the right**, 44px (`size-11`)
  round buttons, thumb-reachable, vertically stacked above the composer.
  Order top→bottom: Level, (mic), (camera), Like, Leave. Labels appear on long
  press (tooltip/aria-label always present). Connection-health icon sits at the
  top of the rail.
- Receive `text`: controls become a **horizontal row** directly above the
  composer (same buttons, same order, left→right).
- Report stays top-right as the existing shield button (`border-alert`,
  44px). An **eye toggle** sits under it and hides the overlay (see below).
- Level button keeps the pending-request dot (`escalation` incoming/outgoing).
  The `EscalationCard` stays pinned under the top chip row.

### 4. Top chip

Replace the separate presence strips with **one compact chip, top-left**:
`[you-dot] You: Text | [them-dot] Them: Full` with health icon for them.
Saffron dot = you, lagoon dot = them. Reuse `levelLabel`, `HealthIcon`,
`healthCopy*`. `PresenceRow` can be refactored into this chip. Keep
`typing` state available (see Peer typing).

### 5. Chat overlay (receive `full` / `voice`)

- Last 3–4 messages as translucent bubbles in the lower part of the screen,
  above the composer, left of the rail (don't run under it).
- Theirs: `--them-tint` background; yours: `--you-tint`. ~80–90% opacity with
  backdrop blur; ensure text contrast (AA) over any video.
- Older messages fade out after ~6s (opacity transition). New message or
  scroll/tap restores. Cap visible bubbles at 4.
- `prefers-reduced-motion`: no fade, cut instantly (remove from view without
  transition).
- The complete message list must remain in the DOM as an accessible
  `role="log"` `aria-live="polite"` region (visually hidden version is fine
  while the overlay shows the last few).
- Overlay container is `pointer-events-none`; only bubbles/handle/composer
  are interactive.

### 6. Composer

A pill at the bottom: `[ Message ........ ] [send]`. Respects
`env(safe-area-inset-bottom)`. Uses existing `draft`, `onDraftChange`,
`onSend`, `connected` props. Disabled state when `!connected`.

## States to implement

1. **History sheet**: a grab handle just above the composer (and swipe up on it)
   opens a bottom sheet (`vaul`/existing `drawer.tsx`) with the full
   conversation. Video dims behind it. This is the only place chat gets full
   height while video is visible. Show an **unread dot** on the handle if new
   messages arrive while the overlay is hidden or the sheet is closed.
2. **Keyboard open** (composer focused): video shrinks to a ~96px strip at the
   top (or draggable mini thumbnail), the rail hides, the overlay becomes a
   normal scrolling list filling the space above the composer. Restore video
   when the keyboard closes. Implement with `window.visualViewport` resize
   (set a `--vvh` CSS var) with `dvh` fallback, and `interactive-widget=resizes-content`
   on the viewport meta in `index.html`. No layout jump; no page scroll.
3. **Overlay hidden** (eye toggle): hides bubbles, handle, composer. Controls
   rail and top chip/shield stay. Eye icon toggles to eye-off.
4. **Reconnecting**: a quiet banner under the top chip (e.g. "Reconnecting…
   the call continues"). Does not block interaction. Driven by existing
   `controls.reconnecting` / `partner.status`.
5. **Peer typing**: a three-dot bubble in the overlay (reuse `TypingIndicator`).
   Any sound cue is out of scope here.
6. **Like decision / partner ended**: keep `PartnerOverlay` behavior and logic.
   Restyle only: Like and Pass equal visual weight, thin progress bar draining
   over 2 minutes. Both are full-width buttons of the same size.
7. **Media error**: keep the alert pill (`mediaError`, `onRetry`), reposition
   above the composer (above the bubbles, not over them).
8. **Keyboard open, per stage** (skeleton section 2):
   - Receive `full`: video strip (~96px) on top.
   - Receive `voice`: waveform shrinks to a small ring inside the same strip.
   - Receive `text`: no media to shrink; the controls row hides and the list
     takes the freed space.
   - Sending `full`: the self-view docks at the top, beside the shield, so it
     never overlaps the strip or the list.
9. **Peer camera off**: avatar ring + "camera off" badge replaces the video.
   Chat and controls unchanged. Driven by `stageThem.cameraOff`.
10. **Peer muted**: small "muted" badge under the top chip. Driven by
    `stageThem.muted`. Waveform stays flat.
11. **Level request pending**: `EscalationCard` under the top chip, dot on the
    Level button (existing behavior, restyled to fit the overlay).
12. **Partner ended**, three variants inside `PartnerOverlay`:
    - with like window: Like / Pass equal weight + draining bar (see 6);
    - no like window: one action, back to lobby;
    - mutual like: confirmation with a link to the chat thread.
    Keep existing `PartnerState` logic; only restyle. If "mutual like" is not
    currently representable in `PartnerState`, render nothing new for it and
    leave a TODO instead of changing the contract.
13. **Before the call and errors** (replace the stage entirely, hide chat,
    controls, composer and eye):
    - Connecting / waiting: neutral ring + short status line.
    - Permission denied (mic/camera): explanation, "Try again", and
      "Continue in Text". Reuse `mediaError` / `onRetry`; if "Continue in Text"
      has no existing callback, render the button disabled with a TODO rather
      than adding props.
14. **Report flow**: the shield opens the existing `SafetySheet` (reason list,
    confirm, cancel) as a bottom sheet. After sending, show a `sonner` toast;
    the call layout stays unchanged. Sheet content/logic is out of scope;
    only make sure it fits the new layering (z-order above the overlay).
15. **Text-receive history**: no sheet and no handle. The list already is the
    history.

## Responsive behavior

- **Mobile portrait (default, design for 360×640 first)**: as above.
- **Landscape phone** (`orientation: landscape` and height < 500px): video left,
  chat panel right (~40% width, normal scrolling list, not overlay), controls
  row under the chat, composer at the bottom of the chat panel.
- **Desktop (`useIsLgUp`)**: two columns: video (left, large) and chat panel
  (right, ~360px) with controls in a row under the video. Chat is a normal
  panel here, not an overlay. Self-view stays a draggable thumbnail over the
  video.
- Touch targets ≥ 44px. No horizontal scroll at 320px width.

## Allowed prop additions

Only if needed, keep them optional with safe defaults:
- `MeetingRoomProps.chat.unreadCount?: number` is NOT required (compute unread
  locally from `messages.length` and sheet/overlay visibility instead).
- Local UI state (overlay hidden, sheet open, keyboard open) stays inside the
  component. No new global state.

## Accessibility

- Every icon button has an `aria-label`; labels are visible on long press and
  on keyboard focus (tooltip).
- Visible focus rings (`--ring`).
- Chat log is `role="log"`; peer typing uses `aria-live="polite"`.
- Respect `prefers-reduced-motion` for fades, sheet transitions, and drain bar.
- Contrast: bubbles ≥ 4.5:1 against text in both themes.

## Out of scope

WebRTC/signaling, call-quality logic, `useCall*` hooks, level negotiation
logic (`LevelSheet` content), safety sheet content, routing, backend/proto.

## Acceptance criteria

1. At 360×640, no band overlaps another; all nine receive×send combinations
   render correctly from the same component, no per-combination forks beyond
   Stage/Extras/Controls placement.
2. With the keyboard open, composer is visible, video shrinks to a strip, and
   it restores on blur. Verified on a real phone (iOS Safari + Android Chrome)
   or device emulation with `visualViewport`.
3. Messages beyond the last 4 fade and the full log stays reachable via the
   sheet and the accessible log.
4. Controls are right-rail (receive full/voice) or a row (receive text).
5. Report shield and eye toggle are top-right; the top chip is top-left.
6. Landscape and desktop layouts match the descriptions above.
6a. Every screen in `docs/design/call-screen-skeletons.html` is reachable by
   state/props and matches its structure (not its fidelity).
7. Dark and light themes both pass a visual check; reduced-motion cuts instead
   of fading.
8. `npm run build` (type-check + vite build) and `npm test` pass.

## Reference material

- **Skeleton sheet (visual source of truth for structure):**
  `docs/design/call-screen-skeletons.html` (open in a browser; screenshot it
  and attach to v0 as the second reference). Sections map to this task:

  | Skeleton section | Task section |
  |---|---|
  | 1. Main states (9) | Core model: Stage × Extras, Controls placement, Chat overlay |
  | 2. Keyboard open | States 2 and 8 |
  | 3. History sheet and unread | States 1 and 15 |
  | 4. Overlay hidden and peer typing | States 3 and 5 |
  | 5. Peer and connection conditions | States 4, 9, 10, 11 |
  | 6. Call end and decision | States 6 and 12 |
  | 7. Before the call and errors | States 7 and 13 |
  | 8. Report flow | State 14 |
  | 9. Landscape and desktop | Responsive behavior |

  The skeletons are low fidelity: grey/tinted blocks are placeholders,
  icons are labelled with text (`lvl`, `mic`, `cam`, `eye`, `!`) and must be
  replaced with `lucide-react` icons. Saffron = you, lagoon = them. If the
  skeleton and this document disagree, ask rather than guess.
- Not covered by the skeletons (design them using existing components, keep
  the new layout's rules): the Level picker sheet content, poor-connection
  styling on the top chip, and the swap-self-view-and-peer state.
- Current implementation: `components/call/meeting-room.tsx` (read this first
  to see how `chatFirst`, swap, and bounds refs currently work).
