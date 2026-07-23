# V2-014 Plan 04: PostgreSQL, RLS, Privacy, And Concurrency Review

> **For reviewer:** read-only GPT-5.6 Luna `xhigh`. Use Ponytail full, `golang-database`, `golang-security`, `golang-context`, `golang-testing`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, `zapna-slice-review-verdict`, and `verification-before-completion`.

**Goal:** Independently review Plan 03 for tenant isolation, immutable reproducibility, transaction safety, privacy, and hostile retry/failure behavior.

**Evidence path:** `docs/release/production-readiness/v2-014/reviews/03-persistence/review.md`

- [ ] Confirm the accepted V2-004 remediation commit and review evidence really clear migration-authority scope.
- [ ] Inspect every table/policy/grant/trigger/foreign key as the runtime role and as a different tenant/store/outlet.
- [ ] Try update/delete, policy-version reuse, override ambiguity, raw coordinate/address insertion, missing tenant settings, and forged scope.
- [ ] Reproduce concurrent expected-version writers, audit/idempotency rollback, same-key replay, caller-transaction rollback, timeout, deadlock/serialization classification, and missing configuration.
- [ ] Verify no DB retry can duplicate facts and no transaction is committed/rolled back by the transaction-bound decider.
- [ ] Verify address hashes are domain-separated, non-telemetric, and not presented as anonymization.
- [ ] Record findings P0–P3 with evidence and ownership.
- [ ] Return `APPROVE_SLICE_SCOPE` only with no valid P0–P2; always `BLOCK_NOT_PRODUCTION_READY`.

A valid P0–P2 routes back to Plan 03 for a focused failing test, minimum repair, full affected verification, and fresh independent review.
