# Implementation plan: Vesper UI (for Composer)

Companion to `docs/tasks/vesper-ui-implementation.md` (the spec). This file is the order of work. Do the phases in order, finish each one fully, and stop at every checkpoint so the result can be reviewed before the next phase starts.

Rules for every phase:

- Presentation only. No changes to hooks, API clients, WebRTC, signaling, props contracts or the backend.
- One atomic commit per phase (or per sub-step where noted). Run `npm run build`, `npm test` and lint before each commit.
- Compare against the demo at 1280 px and 390 px wide before calling a phase done.
- Never commit `docs/design/sfx-local/` or `frontend/public/sfx-local/`.
- Reference demos are served with `cd docs/design && python3 -m http.server 8765`.

## Phase 0: baseline and cleanup

Scope
- Record the baseline: `npm run build` size and, on a production preview (`npm run build && npm run preview`), the time to switch Meet, Crew and You.
- Remove the Material port: delete `frontend/src/m3/`, drop `@material/web` and `@lit/react`, remove the `register` import in `main.tsx` and the Material Symbols link in `index.html`. Restore logic in `InvitePage.tsx`, `DeviceLinkPage.tsx`, `QueuePage.tsx`, `app-layout.tsx`, `route-pending.tsx`, `shell.tsx` (use `git diff`; keep anything that predates M3).

Done when
- Build, tests and lint pass; the app runs with its old look; no `@material` or `@lit` references remain.

Commit: `chore(frontend): remove Material Web port`

Checkpoint: report the baseline numbers.

## Phase 1: tokens, fonts, themes

Scope
- Port the token block from `docs/design/station.css` into `frontend/src/index.css` (Tailwind v4 `@theme` plus CSS variables). Keep variable names.
- Self-host fonts with `@fontsource/rajdhani` and `@fontsource/barlow-semi-condensed`.
- Replace `lib/theme.tsx` with the three token sets `vesper`, `ember`, `discreet` (`data-theme` on `<html>`, `localStorage` key `parity-theme`, old `light` and `dark` map to `vesper`). Apply it before first paint with an inline script in `index.html`.
- Add reduced-motion handling as a global rule.

Done when
- Switching the theme in code changes colours only. No flash on reload. Existing screens still work (they will look half-styled; that is expected).

Commit: `feat(frontend): vesper tokens, fonts and theme sets`

## Phase 2: shared components

Build once, in `components/ui/` or a new `components/vesper/`, using the demo CSS:

- HUD panel (corner brackets) and panel title
- Buttons: primary, ghost, danger, small, block (cut corners)
- Tab, sub-tab, keyhint, count badge
- Pips (level meter 1 to 3) with `aria-label`
- Switch, field and input, notice, chip, segmented control
- Dialog and sheet (restyle the existing Radix dialog and `vaul` drawer), toast (restyle `sonner`)
- Themed scrollbars
- Interest slot, person row with avatar
- Skeleton block with the scan shimmer (`docs/design/station-loading.html`)
- Icon set: map the sprite icons in `station.js` to `lucide-react`

Done when
- A temporary dev route (for example `/__dev/vesper`) shows every component in all three themes. Remove or keep it behind the existing `__dev` guard.

Commit: `feat(frontend): vesper component kit`

Checkpoint: review the dev route in all themes.

## Phase 3: app shell and navigation

Scope
- `app-layout.tsx` and `shell.tsx`: header (brand, Meet / Crew / You tabs, readouts), mobile bottom nav, background grid.
- Readouts: `Link` from the existing realtime connection state, `Status` (presence shown or hidden, links to `/settings`), `Interests n/8` where the data already exists. Omit any readout that has no real source.
- The shell stays mounted across Meet, Crew and You (see Phase 8 for loading behaviour).
- Remove the Board tab if present. Do not add Groups.

Done when
- Navigating between sections keeps the header in place; mobile shows the bottom nav; unread count on Crew is real.

Commit: `feat(frontend): vesper app shell and navigation`

## Phase 4: sign-in and invite screens

Demo: `station-signin.html`
Files: `InvitePage.tsx`, `InviteLinkPage.tsx`, `DeviceLinkPage.tsx`, plus `UsernameSetupPage.tsx` and `OnboardingPage.tsx` restyled with tokens only (no redesign).

Done when
- Create account and sign-in tabs, invite code, passkey, Google, email link, and the device code field all work as before. Error and notice states match the demo.

Commit: `feat(frontend): vesper sign-in and invite screens`

## Phase 5: Meet (queue)

Demo: `station-home.html`
Files: `QueuePage.tsx`, `search-track.tsx`, `accept-card.tsx`, `QueueLayoutPreview` dev routes.

Scope: channel list with pips, Wider search switch, radar scanner while searching, the "Signal found" proposal modal (Accept / Decline, keys A and D), Interests and Crew panels, keyboard hints.

Done when
- Idle, searching and proposal states all render. Existing deadline, reminder and reconnect logic is untouched. Dev preview routes still work.

Commit: `feat(frontend): vesper meet screen`

## Phase 6: Crew

Demo: `station-crew.html`
Files: `ChatThreadsPage.tsx`, `ChatThreadPage.tsx`, `chat-thread-list.tsx`, `new-chat-picker.tsx`, `ContactsPage.tsx`, `ChatArchivesPage.tsx`, `safety-menu.tsx`.

Scope: thread list with search and filters, conversation, crew file panel on desktop, mobile list then conversation with a back button. Keep receipts, typing, archive, pin, mute and block behaviour. Do not build the Groups sub-tab.

Contacts (new in the design, backend already supports it): Crew has two sub-tabs, Conversations and Contacts. Contacts is the existing `/contacts` route (`ContactsPage.tsx`, `api.listContacts`) restyled as in the demo (open `station-crew.html#contacts`): search, "Invite someone" (existing `openInviteShare`), a row per contact with Message and Remove, empty state, and a note under the list. Removal uses the existing `api.removeContact(token, partnerUserId)` and the dialog copy from `ChatThreadPage.tsx`. Add "Remove contact" in three places: the Contacts row, the conversation menu and the crew file panel, all behind the same confirm dialog (focus starts on "Keep contact", `Esc` cancels, focus returns to the control that opened it). After removing: drop the thread and the contact from both lists, close the conversation if it was open, show a toast. Keep the existing "Crew contacts" link in `/settings` as a second way in.

Done when also: contacts list shows every active contact (archived threads included), and removing one updates Crew and Contacts without a reload.

Done when
- Open a thread, send and receive messages, archive and unarchive, and use the safety menu, on desktop and phone width.

Commit: `feat(frontend): vesper crew screens`

## Phase 7: You (settings)

Demo: `station-you.html`
File: `SettingsPage.tsx`

Scope: profile card, privacy, matching defaults, interests slots, security and passkeys, device-link code, appearance (theme picker and sound switch), invite link, sign out, delete account.

Done when
- Every existing setting still saves. The theme picker changes the theme live, and the sound switch works.

Commit: `feat(frontend): vesper you screen`

## Phase 8: loading states and navigation speed

Demo: `station-loading.html`
Files: `route-pending.tsx`, `components/parity/*` skeletons, data loading in the section screens and contexts.

Scope
- Restyle the skeletons (meet, list, detail, profile, call) to match the demo. The skeleton shows only on the first visit to a section.
- Keep the last loaded data per section and show it instantly on return, then refresh in the background with the thin refresh line under the header.
- Prefetch a section on tab hover, focus and touch start.
- Lazy-load the call and settings routes and preload them on hover.
- Compare against the Phase 0 baseline and report the numbers.

Done when
- Switching sections shows no blank screen. Return visits are instant. Numbers are better than baseline or the reason is explained.

Commit: `feat(frontend): vesper skeletons, cached sections and prefetch`

## Phase 9: call screen

Demo: `station-call.html` (use the scene picker to see every state)
Files: `components/call/*`, `CallPage.tsx`, `LikeWindowDialog.tsx`

Sub-steps, one commit each:
1. Stage, extras and controls for Video, Voice and Text, including self-view placement. Commit: `feat(frontend): vesper call stage and controls`
2. Chat drawer, unread dot, message preview, `C` and `Esc` keys. Commit: `feat(frontend): call chat drawer`
3. Phone keyboard typing mode (`interactive-widget=resizes-content`, `visualViewport` fallback for iOS, rules in `docs/design/IMPLEMENTATION-NOTES.md`). Commit: `feat(frontend): call chat keyboard handling`
4. All states and sheets: connecting, weak signal, peer muted, peer camera off, media error, permission denied, level sheet, level request card, safety report, end confirmation. Commit: `feat(frontend): vesper call states and sheets`
5. After-call flow: like decision with the 30-second window, waiting, mutual like, peer left, window ended. Commit: `feat(frontend): vesper like decision flow`

Done when
- Every scene in the demo has a matching state in the app. The existing draggable self-view, quality telemetry and escalation logic are untouched.

Checkpoint: test the chat with the keyboard on a real iPhone and a real Android phone.

## Phase 10: sound

Scope
- Add `playPack(name, fallback)` to `lib/sound.ts` (respects the sound-enabled setting, about 0.7 volume, falls back if the file is missing or playback is blocked, reuses `unlockAudio()`).
- Wire: proposal shown plays `matched.ogg`; declining a proposal or "Not this time" plays `declined.ogg`; mutual like plays `mutual.ogg`. Fallbacks are the existing synthesized cues, plus a new short falling two-tone for the decline.
- Files are read from `frontend/public/sfx-local/` and stay out of git.

Done when
- With the folder present the three cues use the files; with the folder removed the synthesized cues play and nothing errors. Sound stays off by default.

Commit: `feat(frontend): optional local sound pack with synthesized fallback`

## Phase 11: polish and verification

- Accessibility pass: focus order and visible focus, contrast on every theme (including text over the translucent chat drawer on bright video), touch targets of at least 44 px, dialogs and sheets trap focus and restore it.
- Reduced-motion pass on radar, scanline, shimmer, drawer and dots.
- Walk the full flow: sign in, set interests, open a channel, accept a proposal, change level in the call, end, decide, mutual, open the chat from Crew.
- Check the three themes on Meet and the call screen.
- Update `frontend/README` or the design notes if setup changed (fonts, sound pack folder).

Commit: `chore(frontend): vesper accessibility and verification fixes`

## If something is unclear

The demos win over the written spec for how things look. The existing app wins for how things behave. If a demo shows something the backend does not support, build the screen without it and note it in the commit message; do not invent data.
