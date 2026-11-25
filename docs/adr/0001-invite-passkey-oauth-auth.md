# ADR-0001: Invite-gated accounts, passkeys, and extra sign-in methods

Status: accepted  
Date: 2026-11-23

## Context

Parity is invite-only. Users must sign in on **multiple devices** without Apple/Google passkey cloud sync as a requirement. A username is a public handle (profiles), not a password. New account creation must still consume an invite (admin code or contact-invite token).

## Decision

Identity HTTP (`:8082`, Vite proxies `/v1/auth`) owns all user authentication. Gateway user JWTs are **unscoped** access tokens from identity.

### Account creation

Signup (WebAuthn register, Google, or email) **requires** `invite_code` or `invite_token`. Google/email without an invite fail (`invite required`). Contact-invite redemption still goes through chat `AuthorizeSignupFromInvite` when a token is used.

### Passkeys (primary)

- Register/login: `/v1/auth/register|login/{begin,finish}` (WebAuthn).
- Add a passkey while logged in: `/v1/auth/passkeys/{begin,finish}` with a full access token.

### Extra device without vendor sync

Logged-in user creates a one-time **device-link code** (`POST /v1/auth/device-link/create`): 8 chars, Crockford-like alphabet, SHA-256 stored, 10 minute TTL, one unused code per user.

The other device redeems (`POST /v1/auth/device-link/redeem`) and receives a JWT with `scope: passkey_enroll` (15 minutes). That token may only call passkey add. After finish, identity issues a normal session. `Identity.ValidateAccessToken` and other identity HTTP routes **reject** scoped tokens (`limited token`). Frontend route `/link`.

No iCloud/Google passkey sync is assumed; each device enrolls its own credential.

### Google and email (optional, still invite-gated)

- Google: `/v1/auth/google/start` → OAuth → `/v1/auth/google/callback`. Needs `PARITY_GOOGLE_CLIENT_ID` / `SECRET` and `PARITY_APP_ORIGIN`.
- Email magic link: `/v1/auth/email/start` then `/v1/auth/email/finish?token=`. SMTP if configured; otherwise identity logs the link and the invite UI shows it in local/dev.

### Cookies vs bearer

Refresh cookie + short-lived access JWT (existing). Enrollment tokens are bearer-only and must not be used as gateway API credentials.

## Consequences

- New users cannot appear from Google/email alone.
- Device link is a shared-secret UX (show code on device A, type on B); codes are hashed at rest.
- Operators must set WebAuthn RP ID/origin to the real frontend host.

## Deferred

Account recovery without any passkey or the original device. Passkey rename/list/revoke UI beyond add.
