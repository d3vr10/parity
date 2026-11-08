# v0 Revision 1: Meeting room, phone-first declutter

Revise the existing meeting room preview (`components/call/*` and the preview page). Keep the prop contract, tokens and all states from `docs/v0/meeting-room.md`. **UI only; props and fake data; no logic.** This revision changes layout, hierarchy and control structure only.

## Problem

On a phone (390x844) the room is cluttered and scrolls: a branding header, two equal-size stage cards and a four-row stacked control panel push End below the fold. The current level is shown greyed in the segmented control so it reads as disabled, and the level chip and the "Audio is on" caption say the same thing. A call screen must never scroll.

## 1. Fit one screen

- The room is exactly `100dvh`, `overflow-hidden`, no page scroll at any state, 320px width and up.
- Respect safe-area insets top and bottom.
- Remove the "PARITY MEETING / A private space for two" header entirely from the room.

## 2. Stage hierarchy (Them dominant)

- Mobile: Them takes the remaining space (about 70% of the height). You is a compact tile (picture-in-picture over the corner of Them at Full level, or a slim strip at Voice/Text level), not an equal-size card.
- Desktop (>= lg): keep side by side, but still no scroll.
- At Voice level, shrink the avatar and the pulse rings so they never exceed about 40% of the stage height.
- **Audio-reactive avatar (speaking indicator).** At Voice level (and Full level when the camera is off), the avatar circle reacts to how loud that person is. Driven by a new prop `audioLevel: number` (0 = silent, 1 = loud), smoothed by the component. Design intent:
  - Calm and organic, not a flashy equalizer. The rings around the avatar swell and ripple softly with the voice, like water, in the person's own color (saffron for You, lagoon for Them).
  - Silence: rings are still, with a very gentle idle breathing (slow, tiny scale change) so the circle never looks frozen.
  - Speaking: 2 to 3 concentric rings scale and fade outward with the level, with soft easing (about 120 to 200ms attack, slower release). Avoid jitter: the motion must feel smooth even if `audioLevel` updates 20 to 60 times a second.
  - Subtle wave edge is welcome (the outer ring's edge gently deforming like a waveform) if it stays tasteful; a plain pulsing ring is an acceptable fallback.
  - Works in light and dark; rings never overflow the stage or overlap the chip.
  - **Muted** (You only, `muted` prop): rings are static and a small mic-off icon appears on the avatar, so "silent because muted" is distinguishable from "silent because quiet".
  - **Reduced motion:** no scaling or rippling; instead the ring's opacity or thickness changes with level.
  - Not color-only: the level is conveyed by movement and size too, and `aria-hidden` on the decorative rings (speaking state is announced separately, see below).
  - Optional, tasteful: while the other person is speaking, their chip shows a small "Speaking" dot, but never announce speech changes to screen readers (too chatty).
- Remove the caption under the avatar ("Audio is on"). The chip carries the level instead. Keep the health indicator on the chip (see section 5.6a of the main spec).
- Safety is an icon-only button over the top-right of the Them stage (shield, 44px target, `border-alert text-alert`). It opens the existing Drawer/Dialog.

## 3. One bottom bar

Replace the stacked button panel with a single compact bar pinned to the bottom (above the safe area): three icon buttons with a short label under each, evenly spaced.

| Button | Icon | Behavior |
|--------|------|----------|
| **Level** | current level icon (text / voice / full) | Opens the level sheet (section 4). Shows a small dot when a request is incoming or pending |
| **Like** | heart | Toggles to a filled "Liked" state, not reversible |
| **Leave** | phone-off, destructive tint | Single exit action (replaces separate Pass and End) |

- No other buttons in the bar. No full-width stacked buttons.
- There is **no Reconnect button** in normal use: reconnecting is automatic (see section 10). A manual "Try again" appears only in the failure state described there.
- Bar height at most about 72px plus the safe area. Every target 44px or larger.

## 4. Level sheet (replaces the segmented control and "Step back to text")

- A bottom sheet (Drawer on mobile, Dialog or popover on desktop) with three rows: **Text, Voice, Full**.
- The current level is shown as selected (check mark and "Current"), never greyed out.
- Tapping a higher level sends a request; the row switches to "Asked. Waiting for them." with a Cancel action. Tapping a lower level applies immediately ("Step back").
- Levels that are not allowed show a plain reason line under the row (for example "Waiting for the connection to recover"), not a disabled-looking row with no explanation.
- Closing the sheet never cancels a pending request.

## 5. Incoming request as a banner

- Show the incoming request as a compact banner at the top over the Them stage (not a card that pushes the layout): "They'd like to share voice" with **Accept** and **Not now** (equal weight, 44px).
- It does not block the stage, never auto-hides while pending, and is announced via `aria-live="polite"`.
- Resolved results ("Voice is on for both of you", "They'd rather stay at text for now") appear as a short toast in the same place.

## 6. Leave flow

- **Leave** ends the call and goes straight to the existing "Want to stay in touch?" window (Like or Pass). No confirmation dialog.
- Remove the standalone Pass button.

## 7. Preview page

- The current preview shows its state selectors above the room, so the room itself is below the fold. Change it so the room renders in a phone-sized frame (390x844) that fits the viewport, and the state selectors live in a collapsed floating panel (or a side panel on wide screens) that doesn't push the room down.
- Keep every toggle: Them level, You level, Them health, Your health, Incoming request, Partner reconnecting, Ended, Reset, theme.
- Add audio controls for each side: a **simulated talking** toggle (generates a smooth fake `audioLevel` waveform in the preview, with randomized bursts and pauses like real speech), a manual `audioLevel` slider (0 to 1), and a **muted** toggle for You. The preview must generate this fake signal itself; no microphone or real audio access.

## 8. Follow-up fixes (from review of the first revision)

**Preview controls must be clearly separate from the product UI**
- The simulator panel is dev-only. Title it "Preview controls (dev only)", style it as obviously not part of the app (neutral dev look, dashed border or monospace label), and keep it **outside the phone frame**: a side panel on wide screens, and on narrow screens a floating button at the **bottom-left, away from the room's controls**.
- The floating button must never overlap any room control. Today it covers the Safety shield in the top-right corner of the Them stage. The theme toggle also moves out of the stage into the preview panel.
- Group the panel into labelled sections instead of one flat list: **Levels** (Them, You), **Connection** (Them health, Your health), **Audio** (talking, level, muted), **Scenarios** (Incoming request, Partner reconnecting, Ended), then **Reset**.
- The scenario buttons must show their effect in the room itself (for example "Partner reconnecting" shows the chip indicator, then the overlay). Make them toggles that show an active state, so it is clear which scenarios are on.

**Real states must never depend on a menu**
- In the product, partner-reconnecting is always shown directly on Them's chip, and by the overlay when it gets serious. Nothing about connection state, incoming requests or the level is ever hidden behind a menu.

**You tile**
- Give the You tile enough height that the avatar is never clipped and the chip never overlaps it (minimum about 96px content height at Voice/Text level). The chip sits beside or below the avatar in this tile, not on top of it.

## 9. Follow-up fixes (second review, phone screenshot)

**Incoming request banner**
- Stack it in two rows: the sentence on its own full-width line ("They'd like to share voice."), then two equal-width buttons beneath it: **Not now** (outline) and **Accept** (primary).
- **Fix the Accept button contrast.** Its label is currently invisible (dark text on dark navy). Use `text-primary-foreground` on `bg-primary` and verify AA contrast in light and dark. Do not rely on an icon alone; the label must be readable.
- The sentence must never wrap into a narrow column. If space is tight, shorten the copy ("They'd like to share voice") but keep the buttons full height (44px).

**You tile must not collapse**
- Give the You tile a fixed minimum width (full stage width on mobile) and minimum height (about 96px). No other element, including the banner or a sheet, may shrink it, and the avatar must never be clipped.
- Chip position: beside the avatar, never over it.

**Liked state**
- After liking, show a filled heart in the primary or "you" color with the label "Liked". It must not look disabled (no flat grey fill). Keep it non-interactive.

**Preview-controls button**
- It must never cover any part of the room. On a phone-width window, make it **draggable**, small (about 32px), semi-transparent until hovered/focused, and default it to the empty space at the **very top-left over the status bar area** or the left edge, not over a stage or the bottom bar.
- Add a `?clean` URL option that hides the button and panel entirely so the room can be screenshotted exactly as users see it.

## 10. Text-only layout, automatic reconnect, and labels

### 10.1 Text level: no big frame, chat-first layout

- A side at **Text** level does not get a large media frame (nothing to show). It collapses to a **compact presence row**: the person's color mark (small, about 28 to 32px), a level badge with icon, the connection indicator, and a **"typing…"** indicator (animated dots) when they are typing. Each row is about 48px tall.
- The space freed goes to a **message area** (placeholder for now: calm "Text chat is coming soon", no fake messages; leave `// TODO: wire in-call text`) with a **composer** above the bottom bar.
- Rules per side, independent:
  - Them at text, me at voice/full: Them is a presence row; my own tile stays.
  - Me at text: no self-view at all, only my presence row (I'm not sending media).
  - Both at text: layout is chat-first: two presence rows on top, messages in the middle, composer, bottom bar.
  - Raising a level expands that side's presence row into its stage with a short (about 200ms) transition (opacity and size only; reduced-motion safe).
- The bottom bar (Level, Like, Leave) is unchanged at text level.
- Add `text` combinations to the preview page (both text, one text one voice, one text one full).

### 10.2 Reconnecting is automatic: no Reconnect button

- The client reconnects by itself. The UI only reports status; the user never has to press anything in the normal case.
- Own connection states (shown on the "You" presence chip plus a slim top banner):
  1. `reconnecting` (automatic retries in progress): banner "Reconnecting. Your call continues". No buttons. Soft animated signal icon.
  2. `offline` after retries are exhausted (add an `autoReconnectFailed` boolean to the controls): banner turns into a clear but calm message "Couldn't reconnect" with two buttons: **Try again** and **Leave**. This is the only place a retry button exists.
- Their connection states: unchanged (chip indicator, then the "waiting for them" overlay with the deadline). The user cannot and should not retry for them.
- Controls prop change: keep `onReconnect` but it is only used by the "Try again" button in the failure state; remove `reconnecting`/`connected` driven visibility of a reconnect button in the bar.
- Preview page: add a scenario toggle "Reconnect failed" to show the failure state.

### 10.3 Labels: no "Them" / "You" words on the frames

- **Remove "Them" and "You" as visible labels.** Identity is hidden before a mutual like (the app never shows the partner's name in the call), so there is no name to show; "You" on your own video is redundant.
- Identity comes from **color and position**: saffron for me, lagoon for them, me always in the same place (bottom or picture-in-picture).
- The **chip** shows what matters instead: a small icon plus the level ("Voice" with a mic icon, "Full" with a camera icon, "Text" with a message icon) and the connection indicator. Nothing else.
- **Exception:** on avatar-only tiles (Voice or Text level), a very small, quiet "You" tag is allowed on **my** tile only, because two similar circles can be ambiguous. Their tile gets no word label.
- **Accessibility:** every stage keeps an accessible name ("You" / "Your match") via `aria-label`, and speaking/health changes keep their polite announcements. Do not rely on color alone for screen-reader users.
- Update `StageProps.label` to optional (`label?: string`); when omitted, render no visible name.

## 11. Avatar-only tiles: generated, non-identifying "voice blob" (no photos, no initials)

Applies wherever a person has no video (Voice level, or Full level with camera off). This **replaces** the plain concentric-circle avatar from section 2.

**Hard rule: never show a profile photo, name, or initials in the call.** Identity is hidden until a mutual like (profiles are redacted for strangers; there is no avatar field). A face or initials would reveal more than the Voice level promises. Do not add any image or letter fallback.

**What to design instead**
- A single **organic blob** (soft, rounded, slightly irregular shape) with a gentle two-tone gradient in the person's color (saffron family for me, lagoon family for them). No eyes, no face, no letters.
- It must look unique per person without being identifying. Accept a `seed: string` prop and derive the shape and gradient angle from it (deterministic: same seed, same blob). The seed is **per call** (call id plus role), never the user id, so the same person is not recognizable across calls. In the preview use a fixed fake seed and a "randomize seed" button.
- **Audio-reactive morph (replaces the ring pulse):** the blob's outline deforms softly with `audioLevel` (organic wobble, a few control points easing toward the level), plus one soft outer glow that swells slightly. Silence: very slow idle "breathing" so it never looks frozen. Speaking: noticeably livelier shape change, still calm and smooth (same smoothing rules as section 2). Muted (me): static shape with a small mic-off badge.
- Reduced motion: no shape morphing; instead vary glow opacity and a thin outer ring thickness with the level.
- Implement as a pure SVG or CSS shape (no canvas, no new dependencies, no image assets). Keep it light enough to render two at once smoothly on a mid-range phone.
- Size: the blob scales to the tile but stays at most about 40% of the stage height, centered; the chip stays beside or below it.
- At Text level there is no blob; use the small presence row from section 10.1 (a small static blob thumbnail of about 28px is fine as its color mark).

**Prop changes**
- `StageProps.seed?: string` (per-call, non-identifying). Omitted means use a neutral default blob.
- No `avatarUrl`, `initials`, or `displayName` props. Do not add them.

## Acceptance

- [ ] At 390x844 and 320x640 the room fits with zero scroll in every state
- [ ] No branding header; Safety is an icon over the Them stage
- [ ] Them is clearly dominant; You is compact
- [ ] Bottom bar has exactly three actions: Level, Like, Leave
- [ ] Level sheet marks the current level as selected, not greyed
- [ ] Incoming request is a top banner that does not shift layout
- [ ] No redundant caption under the avatar
- [ ] Preview shows the room in a phone frame with a collapsible controls panel
- [ ] Avatar rings react smoothly to `audioLevel`; idle breathing at silence; static plus mic-off icon when muted
- [ ] Reduced-motion variant uses opacity/thickness, not movement
- [ ] Preview can simulate talking and set levels independently for each side
- [ ] Preview panel is labelled dev-only, sits outside the phone frame, and covers no room control
- [ ] Preview panel is grouped (Levels, Connection, Audio, Scenarios) and scenario buttons show on/off state
- [ ] You tile never clips the avatar or overlaps it with the chip
- [ ] Incoming request: sentence on its own line, two equal buttons beneath, Accept label clearly readable
- [ ] You tile keeps full width and minimum height while a banner or sheet is open
- [ ] Liked state looks complete (filled heart in color), not disabled
- [ ] Preview button is draggable, never covers the room, and `?clean` hides it
- [ ] Text-level side collapses to a compact presence row with typing indicator; chat-first layout when both are text; no self-view when I am at text
- [ ] No Reconnect button in the bar; automatic reconnecting banner is informational; "Try again" and "Leave" only in the failure state
- [ ] No visible "Them" word label; no "You" label on video; chip shows level icon plus connection indicator
- [ ] Small "You" tag only on my avatar-only tile; screen readers still get accessible names
- [ ] Avatar-only tiles use a generated per-call blob (seeded), no photo, no initials, no name
- [ ] Blob outline morphs smoothly with `audioLevel`, idle-breathes at silence, static plus mic-off when muted
- [ ] Reduced-motion variant uses glow/ring opacity and thickness, not shape movement
- [ ] Preview has a "randomize seed" button; no `avatarUrl`/`initials` props exist

## New prop (add to `StageProps`)

```ts
audioLevel?: number; // 0..1, already normalized; undefined means "no audio data" (render calm idle state)
```
- [ ] Light and dark both checked; reduced motion respected
