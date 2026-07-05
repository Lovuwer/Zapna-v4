# V2 Readiness Review Checklist

> **Current status: merged historical checklist.**
>
> This generated all-spec checklist is not an active MVP gate after the
> 2026-06-23 lean merge. Active work follows `specs/_mvp_merged_spec_set.md`,
> `specs/_mvp_boundary.md`, and the current lean section of
> `specs/_implementation_order.md`.
>
> Keep this file only as historical provenance for how the broad V2 inventory
> was reviewed. Do not use it to require every numbered spec, generated registry,
> route, event, metric, smoke path, or evidence row before the lean MVP can ship.
> Real gates are tenant isolation, secrets, AI Mapping provider/cost controls,
> upload safety, idempotency, audit/PII scrubbing, rollback, and basic launch
> observability.

Generated on 2026-06-13. Updated for active `specs/**` on 2026-06-17.

## Scope Guard

This checklist is a support baseline for readiness-review validation only. It
is not a product implementation spec, production-readiness approval, or blanket
engineering-start authorization. Active numbered V2 specs live in `specs/**`
as `specs/V2-<NNN>-<slug>.md`, currently V2-001 through V2-064.

Implementation readiness remains per spec. Deferred, legal/commercial-gated,
owner-review-gated, default-off, kill-switch, release-gated, and evidence-gated
items stay gated until their named approval or evidence requirements are met.
Legacy `specs_v2/**`, worker directories, `rewritten_spec.md`,
`readiness.json`, and `docs/specs/**` are provenance-only unless a specific
archived migration task says otherwise.

## Checklist

[ ] Target active `specs/V2-<NNN>-<slug>.md` file exists and its id/title match
    the numbered V2 sequence.
[ ] Worker-source findings are treated as provenance evidence only; any
    still-valid blockers and open questions are reflected in active spec text
    and `specs/_open_questions.md`.
[ ] Dependencies are reflected in `specs/_implementation_order.md`; only clear
    dependency/order conflicts are resolved.
[ ] Capabilities, step-up actions, routes, events, flags, and metrics appear in their shared registries.
[ ] MVP, deferred, legal, commercial, default-off, kill-switch, release, and
    owner-review gates are preserved and not silently reclassified.
[ ] Production smoke, migration/backfill, release, test evidence, observability, and env/secrets baselines exist.
[ ] Stale mobile framework/tooling terms are absent from active
    `specs/V2-*.md` files unless explicitly quoted as stale evidence.
[ ] Active readiness support docs parse and counts match the active
    `specs/V2-*.md` inventory.

## Current Counts

These counts are the active 2026-06-17 numbered-spec inventory. They do not
override per-spec readiness, default-off, deferred, release, legal/commercial,
or owner-review gates.

| Metric | Count |
| --- | --- |
| Total numbered V2 specs | 64 |
| Active numbered range | V2-001 through V2-064 |
| Specs with implementation readiness | Determined per spec |
| Deferred/review/default-off/gated specs | Remain gated per spec |
| Deleted/merged tombstones | 1 |
