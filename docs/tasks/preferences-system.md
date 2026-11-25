# Task: Preferences system (single call level, multi-intent, interests, languages)

Visual and behavioural reference: `docs/design/station-prefs.html` (open with `#<scene>`; scenes: first, partial, full, limits, strict, s-exact, s-related, s-anyone, s-strict, s-quiet, s-edit, proposal, loading, offline, error, e-levels, e-intent, e-interests, e-langs, e-search). Visual language: Vesper tokens in `frontend/src/vesper/station.css`. No new sounds, no third-party requests.

## Out of scope (do not build)
- Location, location filter, "who I will meet".
- Gender and the Dating intent: leave existing backend gender code untouched, show no UI for it.
- Groups. Asymmetric call levels.

## Rules that must hold
- Preferences are never shown to anyone else: not on the accept card, in a call, in logs or telemetry.
- Empty or Open is a valid, equal choice. Never penalize unset values.
- Safety (age, blocks, exclusions, decline suppression) is system-enforced and not editable.
- Edits apply from the next queue join. Widening in strict mode affects the current search only.

## Phase 1: Data model and profiles service
1. One call level (1 Text, 2 Voice, 3 Video). Keep `want` and `offer` columns, always write both with the same value. Migration: existing rows set both to `min(want, offer)`.
2. Intent: primary plus up to 2 secondary (existing fields). Default `open`. `open` is exclusive (selecting a specific intent clears it; clearing all returns to it). Validate max 3 total, no duplicates.
3. Interests: stable tag IDs, two tiers: `love` (max 3) and `into`; total max 8. Store tier. Catalog in `backend/pkg/matchprefs`: about 8 groups x 6-8 tags, versioned, with display names per language (en, es to start; the frontend must handle long names and other scripts).
4. Languages: one or more from a fixed list, default browser language, at least one required.
5. Search mode: `relaxation_enabled` stays the saved setting.
6. Remove the 24h change locks and the "cannot edit while queued" block in `profiles/internal/store/preferences.go`.
7. Update proto, regenerate Go and TS (`backend/gen`, `frontend/src/gen`), update gateway handlers.
8. Tests: migration min(want, offer), validation limits, open exclusivity.

## Phase 2: Matching
1. Snapshot the new fields at queue join (unchanged mechanism).
2. Hard gates, never relaxed: safety, a shared language, call level feasibility (both at least Text).
3. Call level distance = gap between the two levels; call runs at the lower.
4. Per-person relaxation: each person's own wait sets the distance they accept. Fix `aWide || bWide` so a person who has not relaxed is not pulled into a wider search by the other's patience.
5. Schedule (config, tuned later): 0-15 s exact; 15-35 s related (same interest group, adjacent intent, one level of call distance); after 35 s anyone eligible. Strict mode: nothing relaxes for that person; a per-search widen flag overrides the current search only.
6. Intent: sets overlap = distance 0 (strict still requires overlap); Open ranks equally and is never excluded or penalized.
7. Ranking among eligible candidates: wait time, then intent fit (primary-primary, primary-secondary, secondary-secondary, adjacent, Open, others), then weighted interest overlap (Love 2, Into 1). Remove the penalty for empty interests. Interests never exclude anyone.
8. Intent adjacency table: placeholder, put in config (final list is an open product decision).
9. Update tests in `pkg/expression`, `pkg/matchprefs`, `matching/internal/queue`.

## Phase 3: API for the UI
1. Queue status returns `stage` (exact, related, anyone), `strict` and seconds until the next stage.
2. Accept card carries one resulting `call_level` (min of both). Remove `partner_want` and `partner_offer` from what the client receives; never send the partner's preferences.
3. Per-search widen: a request flag on the current queue entry only.

## Phase 4: Frontend (follow the demo)
1. Meet screen: "Your preferences" summary panel (Call level, Intent, Interests, Languages, Search mode switch) with "Only you see this" line. Each row opens the shared editor: dialog on desktop, 92dvh bottom sheet on phones. Replace the current queue and settings controls.
2. Editors: call level (one control, explains lower-of-two), intent (up to 3 checkboxes, primary marking, Open exclusive, "Make X primary"), interests (Love/Into lanes, counters 3 loved of 8 total, limit note, grouped searchable picker, "Tag names in" language), languages (at least one), search mode.
3. Searching indicator: three steps Exact, Related, Anyone with plain-language reach text and countdown; strict shows "Widen this search"; quiet-queue message after about 60 s; "Next search" chip on rows edited while searching.
4. Accept card: "Call opens at {level}" only.
5. States: first use, partial, full, limits, strict, each stage, quiet, loading, offline (saved locally, syncs later), error.
6. Accessibility: keyboard, visible focus, 44 px targets, 4.5:1 contrast, no colour-only signals, `role=status` for save and limit messages.
7. Remove the raw intent identifier in the interest slots and the duplicate want/offer captions.

## Phase 5: Verify
- `go test` for touched services, frontend build and tests, and a manual pass through each demo scene at 360 px and desktop.
- Confirm no preference appears in any peer-facing payload or log.

## Commits
One per phase: `feat(profiles): ...`, `feat(matching): ...`, `feat(api): ...`, `feat(ui): ...`.

## Open product decisions (use placeholders, keep configurable)
Final intent list and adjacency; interest catalog and languages; relaxation order after location; intent also in onboarding; shared tags in calls; whether primary vs also-fine tiers survive the pilot.
