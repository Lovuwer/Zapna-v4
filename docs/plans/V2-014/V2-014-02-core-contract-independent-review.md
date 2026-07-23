# V2-014 Plan 02: Core Contract Independent Review

> **For reviewer:** read-only GPT-5.6 Luna `high`. Use `codebase-design`, Ponytail full, `golang-context`, `golang-testing`, `zapna-pii-scrubber-india`, `zapna-slice-review-verdict`, and `verification-before-completion`.

**Goal:** Independently prove that Plan 01 publishes a small deterministic contract without leaking infrastructure or expanding scope.

**Evidence path:** `docs/release/production-readiness/v2-014/reviews/01-core/review.md`

- [ ] Review the Plan 01 merge-base diff, fixture, and fresh worker evidence.
- [ ] Recompute representative distance cases independently and inspect round-once/inclusive-boundary behavior.
- [ ] Verify precedence is deny, allow, radius, deny under every active/expired/conflicting case.
- [ ] Verify address confirmation and mixed-version inputs fail closed.
- [ ] Verify the interface has no database, HTTP, provider, quote/orderroot, or actor coupling.
- [ ] Run only focused reproductions needed for a suspected material finding through the worker.
- [ ] Classify findings P0–P3 with path/line, evidence, failure class, required correction, and ownership.
- [ ] Record `APPROVE_SLICE_SCOPE` only when no valid P0–P2 remains. Always record `BLOCK_NOT_PRODUCTION_READY`.

Any valid P0–P2 finding returns ownership to Plan 01 for RED/GREEN repair and fresh review. Plan 03 cannot begin from a blocked verdict.
