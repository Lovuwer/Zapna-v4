# V2-068 HTTP Security And Privacy Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use `ponytail:ponytail` full and follow Plan 00's exact review schema/verdict contract. This plan is read-only.

**Goal:** Validate the complete unregistered HTTP surface, trusted-scope derivation, object authorization, idempotency binding, and privacy boundaries.

**Architecture:** Read-only independent review of Plan 11's thin, unregistered adapters over the deep interface; it owns evidence only and cannot edit runtime wiring.

**Tech Stack:** Go HTTP/Huma/chi tests, V2-026 authorization, V2-004 idempotency/problems, privacy/security gates.

**Required skills:** `codebase-design`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`; Luna `xhigh`.

**Owned artifacts:** `docs/release/production-readiness/v2-068/reviews/11-http/review.md`, `finding-resolution.json`, and `verification-commands.json`.

`finding-resolution.json` must use the exact paired-review schema in Plan 00, bind implementation Plan 11 as `plan_path`, bind this file as `review_plan_path`, and record the reviewed slice SHA; Plan 16 later requires the independent final-candidate refresh defined in Plan 00.

## Review Tasks

- [ ] Match all fourteen adapters to Plan 00 and the V2-068/V2-003 contract; reject added routes, hold semantics, missing versions, or unstable operation IDs.
- [ ] Trace tenant/store/outlet/customer/workload identity and order ownership from trusted context; verify request bodies cannot override authority.
- [ ] Verify exact idempotency fingerprint inputs and byte-identical replay. Prove all mutable external actor/object/generic/producer authorization runs before idempotency on first execution and completed replay; handler scope/producer helpers consume only the immutable authorized context and never call the authorizer after `Store.Begin`. For both internal fact routes, prove strict body-derived producer classification restores identical raw bytes; revoke every producer capability with generic capability retained and require denial before `Store.Begin` or stored-byte return, exactly one protected existing `authorization.route.denied` audit with the foundation-required trusted ActorID, and no domain/mutation-success audit. Confirm ActorID never enters response/log/`SafeDiff`; inspect every denial surface for request/source facts, raw idempotency keys, and provider content.
- [ ] Confirm handlers are thin and unregistered and no central/shared/generated file changed.
- [ ] Run Plan 11 verification fresh and return P0–P3 findings plus `APPROVE_SLICE_SCOPE|BLOCK_SLICE_SCOPE` and `BLOCK_NOT_PRODUCTION_READY`.
- [ ] Persist the signed verdict, resolutions, reviewed SHAs/hashes, and command evidence in the owned directory.

**Acceptance:** no P0–P2, all route/security/privacy tests exit `0`, and shared integration remains explicitly deferred.
