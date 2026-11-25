# Task: Implement the Vesper Station UI in the React app

## Goal

Replace the current look of the frontend with the Vesper Station design. The static HTML demos in `docs/design/` are the visual and behavioural reference. Port them to React screen by screen. **Presentation only.** Do not change hooks, API clients, WebRTC, signaling, props contracts, or the backend.

Read first, in this order:

1. `docs/design/IMPLEMENTATION-NOTES.md` (rules, phone keyboard handling, drawer behaviour, audio)
2. `docs/design/station.css` and `docs/design/station.js` (tokens, components, icons, themes, sound)
3. The screen demos listed below

Serve the demos with `cd docs/design && python3 -m http.server 8765` and open `http://127.0.0.1:8765/station-home.html`.

**Order of work and checkpoints: `docs/tasks/vesper-ui-plan.md`. Follow that plan phase by phase.** Loading-state reference: `docs/design/station-loading.html`.

## Step 0: clean up the half-done Material port

An earlier Material Web (M3) attempt is uncommitted in `frontend/`. It is superseded. Remove it:

- Delete `frontend/src/m3/` and the `M3*` usages.
- Remove `@material/web` and `@lit/react` from `package.json` and the lockfile; remove the `register` import in `main.tsx`; remove the Material Symbols link in `index.html`; revert the Vite config change if it only served M3.
- `InvitePage.tsx`, `DeviceLinkPage.tsx`, `QueuePage.tsx`, `app-layout.tsx`, `route-pending.tsx`, `shell.tsx` carry M3 edits: restore their logic (`git diff` shows what changed), then restyle them in Step 2. Do not lose behaviour that predates M3.
- `npm run build` and `npm test` must pass before you continue.

## Stack and conventions

- React 19, Vite, TypeScript, Tailwind v4, Radix primitives, `vaul`, `lucide-react`, `motion`, `sonner` (already installed). Keep using `components/ui/*` (shadcn-style) and restyle them with the new tokens.
- Fonts: Rajdhani (display) and Barlow Semi Condensed (body). Self-host with `@fontsource/rajdhani` and `@fontsource/barlow-semi-condensed` (both OFL). No Google Fonts link at runtime.
- Icons: use `lucide-react` equivalents of the sprite icons in `station.js`. Keep the same meaning; thin square-cap look (`strokeWidth` about 1.6).
- Original fiction only: Vesper Station, Ostrander Combine, invented names. No third-party names, logos, fonts or audio in committed files.
- Never hardcode colours. Everything comes from CSS variables.

## Step 1: tokens and themes

1. Move the token block from `station.css` into `frontend/src/index.css` (Tailwind v4 `@theme` plus plain CSS variables). Keep variable names so the demo and app stay comparable.
2. Replace the light/dark model in `lib/theme.tsx` with three token sets: `vesper` (default), `ember`, `discreet`, applied as `data-theme` on `<html>`. Persist in `localStorage` under `parity-theme` (existing key; map old `light`/`dark` values to `vesper`). Themes change variables only, never layout.
3. Apply the theme before first paint (inline script in `index.html`) so there is no flash.
4. Shared components to build once, from `station.css`: HUD panel (corner brackets), cut-corner button (`primary`, `ghost`, `danger`, `sm`, `block`), tab and sub-tab, keyhint, pips (level meter), switch, field, notice, chip, dialog, sheet, toast (map `sonner` styling), themed scrollbars, radar scanner, interest slot.
5. Honour `prefers-reduced-motion`: disable the radar sweep, scanline, drawer slide and pulsing dots.

## Step 2: screens

Route and file mapping. Each demo shows desktop and mobile behaviour (resize the window).

| Demo | Route | Files |
|---|---|---|
| `station-signin.html` | `/` (InvitePage), `/i/:token`, `/link` | `InvitePage.tsx`, `InviteLinkPage.tsx`, `DeviceLinkPage.tsx` |
| `station-home.html` | `/queue` | `QueuePage.tsx`, `search-track.tsx`, `accept-card.tsx` |
| `station-crew.html` | `/chat`, `/chat/:threadId`, `/chat/archives`, `/contacts` | `ChatThreadsPage.tsx`, `ChatThreadPage.tsx`, `chat-thread-list.tsx`, `ContactsPage.tsx`, `ChatArchivesPage.tsx` |
| `station-you.html` | `/settings` | `SettingsPage.tsx` |
| `station-call.html` | `/call/:callId` | `components/call/*`, `CallPage.tsx`, `LikeWindowDialog.tsx` |

Notes per screen:

- **App shell** (`app-layout.tsx`, `shell.tsx`): header with Meet / Crew / You tabs, header readouts, mobile bottom nav. Unread badge on Crew comes from the existing chat realtime context.
- **Header readouts** (see `IMPLEMENTATION-NOTES.md`): `Link` shows the real realtime connection state (Online / Reconnecting / Offline) from the existing realtime contexts; `Status` shows whether your presence is shown or hidden and links to `/settings`; `Interests n/8` is the real slot count. If a value is not available from existing state, omit that readout. Never show invented numbers.
- **Home / queue**: three channels (Text, Voice, Video) with pips, Wider search switch, radar scanner while searching, "Signal found" proposal modal (Accept / Decline, keys A / D), Interests panel, Crew recent list. Preserve the existing proposal deadline, reminder and reconnect logic.
- **Crew**: thread list with filters, conversation, crew file panel (desktop). Mobile is list then conversation with a back button. Keep existing realtime, receipts, typing, archive, pin, mute and block behaviour.
- **You**: the sections in the demo map to existing settings (profile and avatar, privacy, matching defaults, interests, security and passkeys, device-link code, appearance, invite link, sign out, delete account). The Appearance section hosts the theme picker and the sound switch.
- **Contacts**: Crew has Conversations and Contacts sub-tabs. Contacts lists everyone you keep, with Message and Remove, plus Invite someone. Remove (with confirmation) is also in the conversation menu and the crew file panel. See `station-crew.html#contacts` and the Crew phase in `vesper-ui-plan.md`.
- **Do not build**: Groups, Board, onboarding redesign, device-link as a separate route, Home empty and error states. Those are not designed. Restyle existing onboarding and username pages with the shared tokens only.
- Remove nothing that exists in the app today unless the demo explicitly drops it.

## Step 3: call screen

This **supersedes** `docs/tasks/call-screen-overlay-redesign.md` for visuals. The component model (Stage by Extras by State) in that document still applies; use the Vesper demo for the look.

Behaviour to match `station-call.html`:

- **Stage** from what you receive: Video fills the screen, Voice shows the ring with the peer face, Text has no stage and the chat is the full page.
- **Extras** from what you send: mic only for Voice, mic and camera and self-view for Video. Self-view top right on desktop, above the controls on phones.
- **Chat is a drawer over the stage**, closed by default, translucent so video shows through. Chat button in the controls (`aria-expanded`), key `C`, `Esc` closes, handle click or drag down closes. Unread: dot on the Chat button and a 5-second message preview you can tap. At Text level the chat is the page, not a drawer.
- **Phone keyboard**: follow the numbered rules in `IMPLEMENTATION-NOTES.md` (`interactive-widget=resizes-content`, `visualViewport` fallback for iOS, typing mode that gives the chat the visible area above the keyboard). Test on a real iPhone and a real Android phone.
- **States to cover**: connecting, weak signal and reconnecting, peer muted, peer camera off, media error with Try again, permission denied (Try again, Continue in Text), level change sheet (step up needs peer acceptance, step down immediate), incoming level request card, safety report sheet, end confirmation, like decision (30-second window), waiting for the other side, mutual like, peer left, window ended.
- Keep the existing draggable self-view logic, `bound-video`, quality telemetry and escalation state machine untouched.

## Step 4: sound

Existing `frontend/src/lib/sound.ts` already synthesizes cues. Keep it as the default and the fallback. Add an optional local pack on top:

- Files live in `frontend/public/sfx-local/` (gitignored, never committed): `matched.ogg`, `declined.ogg`, `mutual.ogg`. The demo already uses the same names in `docs/design/sfx-local/`.
- Add `playPack(name, fallback)` in `lib/sound.ts`: respect the existing sound-enabled setting, play the file at about 0.7 volume, and call `fallback()` if the file is missing or the browser blocks playback. Reuse `unlockAudio()`.
- Event mapping:

| Event | Pack file | Fallback |
|---|---|---|
| Signal found, proposal shown | `matched.ogg` | existing `sfx.proposal` |
| You decline a proposal, or choose "Not this time" after the call | `declined.ogg` | new quiet synth (a short falling two-tone) |
| Both sides approved (mutual like) | `mutual.ogg` | existing `sfx.mutualLike` |

- Sound stays off by default and is toggled in You, Appearance.
- The pack files are third-party game audio used for personal testing only. Do not add them to git, do not bundle them in builds that are published, and do not mention them in commit messages. Production needs original or licensed audio under the same filenames.

## Loading and navigation speed

The app is a client-side SPA (Vite, React Router), not server-rendered. Switching Meet, Crew and You remounts the page and refetches its data each time, so the user sees a blank or spinner wait. Fix that while restyling:

- Restyle the existing skeletons (`components/route-pending.tsx`, `components/parity/*`) in the Vesper look: HUD panel outlines with a slow scan shimmer, no spinners. One skeleton per layout: `meet`, `list` (Crew), `detail` (thread), `profile` (You), `call`. Skeleton shapes must match the final layout so nothing jumps. Honour reduced motion (static outlines).
- Show the app shell (header, tabs, bottom nav) immediately and only skeleton the content area. The shell must never unmount between Meet, Crew and You.
- Keep the last loaded data per section in memory and show it instantly on return, then refresh in the background (stale-while-revalidate). Keep it small: a module-level cache or lifting the data into the existing context providers, so adding a data library is not required.
- Prefetch on intent: start loading a section's data on tab hover, focus or touch-start.
- Split routes with `React.lazy` where it helps first load (call screen and settings are the heavy ones) and preload them on hover too.
- Before changing anything, measure: open DevTools Network and Performance, switch tabs on a production build (`npm run build && npm run preview`), and note which requests block the first render. The dev server is slower than production, so do not judge speed from `npm run dev`.

## Accessibility floor

- Visible focus on every control; keyboard reachable in logical order.
- Text contrast at least 4.5:1 on every theme, including text over the translucent chat drawer on bright video (raise opacity if needed).
- Level state is never colour-only: pips plus a text label or `aria-label`.
- Dialogs and sheets trap focus and close on `Esc`. The drawer and sheets restore focus to the control that opened them.
- Touch targets at least 44 by 44 px on phones.

## Verification

- `npm run build`, `npm test`, and lint pass.
- Compare each screen to its demo at 1280 wide and 390 wide. Check all three themes on at least Home and the call screen.
- Walk the flow: sign in, set interests, open a channel, accept a proposal, in-call level change, end, like decision, mutual, open the chat from Crew.
- Real-device check of the call chat with the keyboard (iPhone and Android).

## Commits

Atomic, one per step or screen (for example: remove M3 port; tokens and themes; app shell; home; crew; you; sign-in; call screen; sound pack hook). Do not commit `docs/design/sfx-local/` or `frontend/public/sfx-local/` (already in `.gitignore`).

## Out of scope

Backend changes, groups, board, new routes, new product copy beyond the demos, replacing the realtime or WebRTC layers.
