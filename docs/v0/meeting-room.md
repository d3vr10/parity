# v0 Task Spec: Meeting Room ("the call")

Design the screen where two matched people actually interact. This will replace the placeholder UI in `frontend/src/screens/CallPage.tsx`.

**Scope: UI design only.** Presentational React components + styling, driven entirely by props and fake data in a preview page. Do **not** touch WebRTC, hooks, API calls, routing, or any network/measurement logic. Every state (including connection health, incoming requests, reconnecting, ended) is simply a prop value that the preview page can toggle. Wiring real data into these props is a separate, later task.

---

## 1. Product context

Parity pairs two strangers who have both agreed to a **comfort level** of expression. The meeting room is a calm, private, two-person space. Nothing is shared without a mutual yes.

Principles the design must express:

- **Consent first.** Raising what's shared (voice, then camera) is always a request the other person can decline. No pressure, no dark patterns.
- **Symmetry.** Two people, equal weight. "You" = saffron, "Them" = lagoon (see tokens). Never imply one person is the host.
- **Calm and legible.** No gamification, no confetti, no countdown anxiety. The only timed element is the 2-minute post-call like window.
- **Safety is always one tap away**, but not loud.
- Works on mobile (primary) and desktop.

---

## 2. The core concept: three nested levels

Each person's *send* and *receive* is at one of three nested levels:

| Level | Name | What is shared |
|-------|------|----------------|
| 1 | **Text** | Nothing live. Text-only (in-call chat is **not built yet**; design a placeholder, see 5.4) |
| 2 | **Voice** | Microphone audio |
| 3 | **Full** | Microphone + camera |

Server state per call (already exists, read-only for you):

- `effective_out` (what I send) and `effective_in` (what I receive): each `1 | 2 | 3`
- Derived in UI: `modeMe` = my out level, `modeThem` = their out level (my in level), each `"text" | "voice" | "full"`
- Levels can be asymmetric (e.g. I send voice, I receive full).

The room must make the **current level of each side obvious at a glance** and make raising/lowering feel safe and reversible.

---

## 3. Design tokens (use these, do not invent colors)

Already defined in `frontend/src/index.css` (Tailwind v4, light + dark). Use the Tailwind utilities.

- Surfaces: `bg-background`, `bg-card`, `border-border`, `bg-muted`, `text-muted-foreground`
- **You** (saffron): `bg-you`, `bg-you-tint`, `text-you-ink`, `border-you`
- **Them** (lagoon): `bg-them`, `bg-them-tint`, `text-them-ink`, `border-them`
- Danger/safety: `text-alert`, `bg-alert-tint`, `text-alert-ink`, `bg-destructive`
- Shadows: `shadow-soft`, `shadow-lift`
- Radii: `--radius-control` 10px, `--radius-panel` 18px, `--radius-stage` 24px, `--radius-sheet` 28px
- Fonts: `font-display` (Bricolage Grotesque) for headings and names; `font-sans` (Atkinson Hyperlegible) for UI text
- Utilities: `press` (tap feedback + pointer cursor), `focus-ring`, `paper-grain`, `mirror` (flip self-view), `tabular-nums`
- Easing: `--ease-calm`

Both light and dark themes must look intentional. Never hardcode hex.

## 4. Available building blocks

Use what exists; do not add new dependencies.

- `components/ui/*` (shadcn): `Button` (variants `default | outline | ghost | destructive`, sizes), `Dialog`, `Drawer`, `Skeleton`, `toggle-group`
- `components/parity/*`: `StatusChip`, `ContactMark`, `ParityLogo`, `EmptyState`, `SectionHeader`, etc.
- `motion/react` for animation (must honor `useReducedMotion`)
- `lucide-react` for icons
- `sonner` for toasts
- `useIsMobile()` from `lib/use-media` (Drawer on mobile, Dialog on desktop, as in `LikeWindowDialog.tsx`)
- Shell: `components/shell.tsx` with `fullBleed stage` props

---

## 5. Screens and states to design

### 5.1 Layout

**Mobile (default, portrait):** two stacked stages, **Them on top, You below** (or Them full-height with You as a small floating self-view when both are Full; designer's choice, justify it). A bottom control bar sits above the safe area.

**Desktop (>= lg):** two side-by-side stages with a thin seam between them (existing `.seam-v` / `.seam-h`), control bar docked at the bottom center, safety control top-right.

Each stage must handle all three levels (below). The seam should subtly reflect whether the two sides are matched or asymmetric.

### 5.2 Stage content per level

For **Them** and **You** independently:

| Level | Stage shows |
|-------|-------------|
| **Full** | Live video (`<video>`), name/label chip, subtle level badge |
| **Voice** | Calm avatar/mark in the person's color (saffron for You, lagoon for Them) with an **audio presence indicator** (gentle pulse when speaking is nice-to-have; must work without it). Label chip |
| **Text** | Quiet "text only" state: the person's mark, a short line like "Text only for now", no media chrome |

Show **mic muted / camera off** indicators for You if they are available as props (optional props, see section 7). Never imply Them has muted unless provided.

> **Hard technical constraint:** the two `<video>` elements (remote + local) **must stay mounted for the whole call**, even at Voice/Text level. Hide them with CSS (e.g. `hidden` / `opacity-0`, not conditional rendering), because the WebRTC connection attaches streams to the element refs once at start and cannot re-attach on remount. Receive them as `remoteVideoRef` / `localVideoRef` props and render `<video ref={...} autoPlay playsInline />` (local one also `muted` and `mirror`).

### 5.3 Control bar

Primary actions, in priority order:

1. **Level control** (the main interaction): a clear way to ask to go up a level, and to step back down. See 5.5.
2. **Like**: "I'd like to stay in touch." Toggled state after tapping ("Liked"); non-reversible within the call.
3. **Pass**: leaves the call and declines to connect. Mildly de-emphasized, must not look like a punishment.
4. **End**: ends the call for both. Destructive styling but not alarming. Confirmation is **not** needed (like-window follows).
5. ~~**Reconnect**~~ Superseded by revision 1, section 10: reconnecting is automatic; a manual "Try again" shows only after automatic retries fail.

Disabled states must explain why (tooltip/`title`/helper text), e.g. the server returns a `reason_code` per level for why proposing is not allowed right now.

Touch targets >= 44px. Controls must not overlap video faces on small screens.

### 5.4 In-call text channel (placeholder)

The text channel is **not implemented** yet. Design a **non-functional placeholder** at Text level (and optionally as a collapsible bottom sheet): composer + message list shell, clearly marked in code with `// TODO: wire in-call text`. It must not look broken: use a muted "Text chat is coming soon" empty state, no fake messages.

### 5.5 Raising and lowering the level (the signature interaction)

States to design:

1. **Idle, can propose.** Buttons/segmented control: "Raise to voice" and "Raise to full" (only the levels above the current one are offered). Copy should frame it as asking: e.g. "Ask to share voice".
2. **Disabled with reason.** E.g. already at that level, a request is already pending, or server says not allowed. Show reason in plain language (map `reason_code` to friendly copy; fall back to generic).
3. **Outgoing request pending.** After I propose: "Asked. Waiting for them." with a cancel action. Calm, no spinner anxiety (a soft pulse is fine).
4. **Incoming request.** The other person asked to raise. A **clear, non-blocking card** (not a full-screen modal) with the requested level named ("They'd like to share voice") and two equal-weight actions: **Accept** / **Not now**. Declining must feel guilt-free. Must be announced to screen readers (`role="status"` / `aria-live="polite"`).
5. **Resolved.** Brief confirmation when accepted ("Voice is on for both of you") or declined ("They'd rather stay at text for now"), as a quiet inline message or toast, auto-dismissing.
6. **Lowering.** A discreet, always-available "Step back to text" (lower what I send). Should be easy but not accidental (not adjacent to End).

Current behavior to preserve (mapped to props in section 7): propose BOTH to level 2 or 3; respond accept/decline; cancel a pending proposal; lower SEND to level 1.

### 5.6 Connection and lifecycle overlays

Replace the current "v0 design placeholder" overlays:

- **Connecting / loading:** skeleton of the room (use `Skeleton`), "Setting up your call…". No blank flash.
- **I am reconnecting** (my link dropped; banner): slim top banner "Reconnecting. Your call continues". Non-blocking.
- **Partner reconnecting:** overlay card "Connection lost, waiting for them…" with the **grace deadline** ("If they don't return by 3:42 PM, the call will end."). Calm, blocks interaction lightly (scrim) but offers **End call** and **Safety** still reachable.
- **Call ended:** card "The call ended." with **Back to lobby**, and **Like** if a like window is still open (with a visible, gentle **2:00 drain** bar/time remaining; style consistent with `LikeWindowDialog.tsx`).
- **Error:** inline, non-scary text for media errors (permissions denied, device missing). Provide a "Try again" affordance via an `onRetry` prop if given.

### 5.6a Connection health indicator (required)

Each person must always be able to tell, at a glance, **whose connection is having trouble** (mine or theirs) so a frozen picture or silence is never mysterious or mistaken for rudeness.

**Placement:** a small indicator attached to each stage's label chip (the "You" chip and the "Them" chip), so the issue is visibly tied to the right person. Do not use a single global banner for this; the full-width banner/overlay in 5.6 is only for the severe cases.

**Health states (per side):**

| State | Meaning | Visual | Copy (tooltip / sr-only) |
|-------|---------|--------|--------------------------|
| `good` | Normal | Nothing, or a very quiet dot in the person's color. Must not add noise when everything is fine | "Connection is good" |
| `weak` | Degraded: lag, choppy audio/video | Amber/soft-warning signal icon (3-bar, 1 bar dim) on the chip, subtle | "Their connection is unstable" / "Your connection is unstable" |
| `reconnecting` | Link dropped, trying to recover | Pulsing/animated signal icon + short label on the chip ("Reconnecting…"). Stage content is dimmed slightly, last frame kept | "Reconnecting…" |
| `offline` | Lost and not recovering (grace period running) | Struck-through signal icon, stage dimmed, label "Connection lost" | "Connection lost" |

Rules:

- **Tone is reassuring, never blaming.** Say "Their connection is unstable", not "They are lagging". Include a one-line reassurance when shown for the other person: "Hang tight, this usually clears up."
- **Mine vs theirs must read differently.** My own problem: copy addressed to me ("Your connection is unstable. Try moving closer to your router"). Their problem: copy about them.
- **Don't flicker.** Entering `weak` should only show after the state has held for ~3 seconds, and leaving it should linger ~2 seconds (expose this as a documented constant; v0 may implement the debounce inside a small presentational helper, but must not add network logic).
- **Escalation interplay:** while either side is `reconnecting` or `offline`, level-raise buttons are disabled with the reason "Waiting for the connection to recover." Like/Pass/End/Safety stay available.
- **Not color-only:** use an icon shape change plus text, not just amber vs. teal.
- **Accessibility:** transitions into `weak`, `reconnecting`, `offline` are announced politely (`aria-live="polite"`); recovery announces "Connection restored."
- **Recovery moment:** when a side returns to `good`, show a brief (about 2s), calm "Back online" confirmation on that chip, then fade it out.
- Voice-level stage: also show the indicator (the avatar can show a soft "paused" ring while reconnecting). Text-level stage: show it too, since the text channel will eventually depend on the link.

Interaction with existing overlays: `reconnecting`/`offline` on **them** feeds the existing "Connection lost, waiting for them…" overlay in 5.6 after ~8 seconds, or immediately once the server reports the grace period. Before that, only the chip indicator is shown (less intrusive). `reconnecting` on **me** shows the chip indicator plus the slim top banner already described in 5.6.

### 5.7 Safety

- Persistent, low-key **Shield** button (top-right, safe-area aware, `border-alert text-alert`).
- Opens a **Drawer on mobile / Dialog on desktop** (not an inline absolute box) containing the existing `SafetyMenu` component (Block / Report with categories). Reuse `SafetyMenu`; restyle the container only. Keep copy: "Block or report this person. Blocks work both ways for matching and chat."
- After block/report: exits to lobby (handled by parent via `onDone`).

### 5.8 Optional polish

- Elapsed call time (subtle, `tabular-nums`, never prominent).
- Brief "who's speaking" ring in the speaker's color.
- Haptic-style transitions when a level changes (scale/fade <= 200ms, reduced-motion safe).
- Auto-hide controls after inactivity at Full level on mobile; tap to reveal (must never hide an active incoming request).

---

## 6. Accessibility and quality bar

- WCAG AA contrast in light and dark.
- Full keyboard operation; visible `focus-ring`.
- All state changes announced via `aria-live="polite"` regions (incoming request, partner reconnecting, resolved).
- `prefers-reduced-motion`: replace movement with opacity changes only.
- Don't rely on color alone for You/Them: also use labels ("You" / "Them").
- Safe-area insets on notched phones (`env(safe-area-inset-*)`).
- No horizontal scroll; usable from 320px width.
- Never show raw error codes or internal ids to the user.

---

## 7. Component API contract (build exactly these)

Create under `frontend/src/components/call/`. All are **pure/presentational**; no `api` or hook calls inside.

```ts
export type Level = "text" | "voice" | "full";

export type ConnectionHealth = "good" | "weak" | "reconnecting" | "offline";

export type StageProps = {
  who: "you" | "them";
  label: string;                 // "You" | partner display name if available
  level: Level;
  health: ConnectionHealth;      // drives the chip indicator (see 5.6a)
  healthSince?: Date;            // when the current health state began (for debounce/duration copy)
  audioLevel?: number;           // 0..1 normalized loudness; drives the reactive avatar rings (see revision 1)
  videoRef: React.RefObject<HTMLVideoElement>; // always rendered, hidden unless level === "full"
  muted?: boolean;               // you only, optional
  cameraOff?: boolean;           // you only, optional
};

export type EscalationUiState =
  | { kind: "idle" }
  | { kind: "outgoing"; level: 2 | 3 }
  | { kind: "incoming"; proposalId: string; level: 2 | 3 }
  | { kind: "resolved"; accepted: boolean; level: 2 | 3 };

export type CanPropose = Record<2 | 3, { allowed: boolean; reasonCode?: string }>;

export type ControlBarProps = {
  connected: boolean;
  reconnecting: boolean;
  liked: boolean;
  modeMe: Level;
  modeThem: Level;
  canPropose: CanPropose;
  escalation: EscalationUiState;
  onPropose: (level: 2 | 3) => void;
  onCancelProposal: () => void;
  onRespond: (proposalId: string, accept: boolean) => void;
  onLowerToText: () => void;
  onLike: () => void;
  onPass: () => void;
  onEnd: () => void;
  onReconnect: () => void;
};

export type MeetingRoomProps = {
  stageThem: StageProps;
  stageYou: StageProps;
  controls: ControlBarProps;
  partner:
    | { status: "connected" }
    | { status: "reconnecting"; graceEndsAt: Date | null }
    | { status: "ended"; likeWindowEndsAt: Date | null };
  mediaError?: string | null;
  onRetry?: () => void;
  safety: { open: boolean; onOpenChange: (o: boolean) => void; partnerUserId: string; onDone: () => void };
  onBackToLobby: () => void;
};
```

Deliver:

1. `components/call/meeting-room.tsx` (composes everything; this is the screen)
2. `components/call/stage.tsx`
3. `components/call/control-bar.tsx`
4. `components/call/escalation-card.tsx` (outgoing + incoming + resolved UI)
5. `components/call/partner-overlay.tsx` (reconnecting + ended)
6. `components/call/safety-sheet.tsx` (Drawer/Dialog wrapper around existing `SafetyMenu`)
7. `components/call/index.ts` barrel export
8. A dev preview route/component (like `frontend/src/dev/queue-layout-preview.tsx`) that renders every state in section 5 with fake props, so each can be eyeballed without a live call. Include a toggle for light/dark and each Level combination.

`CallPage.tsx` is **not** part of this task. Keep prop names exactly as above so it can be wired later.

---

## 8. Copy guidelines

Tone: warm, brief, plain. Examples:

- "Ask to share voice" / "Ask to share camera"
- "Asked. Waiting for them."
- "They'd like to share voice." + "Accept" / "Not now"
- "Voice is on for both of you."
- "They'd rather stay at text for now." (never "Declined" or "Rejected")
- "Connection lost, waiting for them…"
- "The call ended."
- "Want to stay in touch?" (like window title, reuse)

Avoid: exclamation marks, urgency words, jargon ("WebRTC", "peer", "escalation", "proposal").

---

## 9. Out of scope

- WebRTC, signaling, media state sync, API calls, routing
- Real in-call text chat (placeholder only)
- Screen sharing, reactions, multi-party layouts
- Changing global tokens or `index.css`
- New npm dependencies

## 10. Acceptance checklist

- [ ] Mobile (320, 390) and desktop (1280) layouts for all three levels on both sides
- [ ] Asymmetric levels (e.g. me voice / them full) look intentional
- [ ] Video elements stay mounted at all levels
- [ ] All escalation states (idle, disabled+reason, outgoing, incoming, resolved) designed
- [ ] Partner reconnecting and ended overlays replace the placeholders
- [ ] Connection health indicator on both stage chips for all four states, mine and theirs worded differently
- [ ] `weak` is debounced, recovery shows a brief "Back online", and nothing is shown when `good`
- [ ] Level-raise buttons disable with a reason while either side is reconnecting/offline
- [ ] Preview page can toggle each side's health independently
- [ ] Safety opens as Drawer (mobile) / Dialog (desktop)
- [ ] Light and dark verified
- [ ] Reduced-motion verified
- [ ] Preview route renders every state with fake props
- [ ] No new dependencies, no hardcoded colors, no logic added to components
