# Vesper UI: implementation notes

For whoever builds `station-*.html` into the React app. The HTML files are the visual reference. Tokens and components are in `station.css`. Theme switching is in `station.js`.

## Rules

- Use the invented fiction only (Vesper Station, Ostrander Combine). No third-party names, logos, fonts or audio in the repo.
- Themes are token sets: `[data-theme="vesper|ember|discreet"]` swap CSS variables only. Never branch layout or components on theme.
- Groups and Board are not designed and not built. The backend has no groups, so there is no Groups sub-tab. Crew sub-tabs are Conversations and Contacts.
- Header status readouts must be real: Link (gateway connection: Online / Reconnecting / Offline), Status (presence shown or hidden, links to You), Interests n/8 (real slot usage). No decorative percentages.

## Call screen on phones: keyboard handling

The call screen has a chat drawer over the video (`station-call.html`). Opening the keyboard must not leave a floating panel covering the screen.

1. Viewport meta: `<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover, interactive-widget=resizes-content">`. On Chromium/Android the layout viewport then shrinks with the keyboard, so `100dvh` is correct.
2. iOS Safari ignores `interactive-widget`. Use `window.visualViewport` (`height`, `offsetTop`, `resize` and `scroll` events) and write `--vv-h` and `--vv-top` onto the call root. The demo does this in `syncKbd()`. Size the typing-mode chat from those variables, not from `100dvh`.
3. Typing mode applies when: phone width, chat open, and the message input focused. It lays out as: name chip at top, chat filling the rest down to the keyboard, composer docked at the bottom. Hide controls, self-view, level-request card and message preview while it is on.
4. Blur the input when the drawer closes. Closing the drawer must also dismiss the keyboard.
5. Do not auto-focus the input when the drawer opens on a phone. Auto-focus would pop the keyboard unasked. On desktop, focus it.
6. Scroll the message list to the bottom whenever the visual viewport resizes.
7. Pad bottom UI with `env(safe-area-inset-bottom)` (home indicator) and top UI with `env(safe-area-inset-top)`.
8. Full-screen sheets that have inputs (safety report if a free-text note is added) need the same `--vv-h` sizing, or the submit button hides behind the keyboard.
9. Test on a real iPhone and a real Android phone. DevTools cannot open a real keyboard. The demo's "Phone keyboard open" scene fakes it with a 300px block.

## Chat drawer behaviour

- Only when the peer's level is Voice or Video. At Text level the chat is the full page.
- Closed by default. Chat button in the controls (`aria-expanded`, `aria-controls`), key `C`, and `Esc` closes.
- Handle: click hides it, drag down more than 60px hides it.
- Unread: gold dot on the Chat button, receive sound if sound is on, and a 5-second message preview over the video. Tapping the preview opens the chat.
- Translucent surface (about 60% opacity plus backdrop blur) so the peer's video stays visible. Check text contrast on bright video. Raise the opacity if it fails.
- Respect `prefers-reduced-motion`: no slide, and the preview and unread dot appear without animation.

## Audio

- Default sound effects are synthesized (WebAudio) and off by default. Keep that.
- Do not commit game audio. Recordings of game sound effects are copyrighted. Personal local use is a different matter from shipping them in a repo or app. If you want your own pack locally, load it from a gitignored folder through an optional override and keep synthesized sounds as the fallback.

## Not covered

Onboarding, device-link as its own route, Home empty and error states.
