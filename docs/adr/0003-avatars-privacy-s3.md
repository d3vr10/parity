# ADR-0003: Avatars, per-contact privacy, and rustfs S3

Status: accepted  
Date: 2026-11-23

## Context

The product needs optional profile photos and the ability to hide avatar / online / last-seen globally or per contact. Bytes must not live in Postgres. Object storage should stay local-dev friendly (no AWS account required).

## Decision

**Profiles** owns avatar bytes and privacy settings. **Presence** still has its own online/last-seen flags for the presence engine; gateway/settings also store **viewer privacy** (show/hide) in profiles so the UI has one place to edit hides.

### Storage

Compose **rustfs** (`:9000`) is S3-compatible. Profiles uses the AWS SDK (path-style, optional SSL). Credentials `PARITY_PROFILES_S3_*` are **scoped to this service**; do not reuse on others. Bucket default `parity-avatars`. Keys `avatars/{userID}/{version}.jpg`. JPEG only. Rate limits: `PARITY_AVATAR_DAY_LIMIT` (3) / `PARITY_AVATAR_WEEK_LIMIT` (10) via `avatar_change_events`.

If S3 credentials are missing, avatars are disabled; Postgres still runs. If credentials are set, readiness includes `HeadBucket` (see ADR-0002).

### HTTP (gateway)

Authenticated `/v1/` routes: put/delete own avatar, get a user’s avatar (viewer + target so profiles can enforce privacy), get/put privacy (`show_avatar`, `show_last_seen`, `show_online`, per-target `hides`). Frontend `PartnerMark` uses versioned image URLs; settings upload/privacy/hide-from.

### Privacy

`privacy_settings` defaults show-all true. `privacy_hides` is per (owner, target) with hide_avatar / hide_last_seen / hide_online. GetAvatar applies these so a hidden photo is not served even if the client knows a URL.

## Consequences

- rustfs (or another S3) is required for a fully ready profiles+gateway stack when S3 env is set (default in `.env.example`).
- Presence “everyone offline” on Valkey failure is independent of avatar privacy.

## Deferred

CDN, virus scanning, non-JPEG formats, public unauthenticated avatar URLs.
