# V2-068 Cart And Quote Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use `ponytail:ponytail` full and follow Plan 00's exact review schema/verdict contract. This plan is read-only.

**Goal:** Validate commerce math, explicit reconciliation, idempotency, privacy, and missing-dependency fail-closed behavior without broadening scope.

**Architecture:** Read-only independent review of the disjoint Plan 05 cart/quote slice and its V2-004/V2-024 seams; it owns evidence only.

**Tech Stack:** Go, pgx v5, PostgreSQL integration tests, paise/whole-pack fixtures, security gates.

**Required skills:** `codebase-design`, `golang-database`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`; Luna `xhigh`.

**Owned artifacts:** `docs/release/production-readiness/v2-068/reviews/05-commerce/review.md`, `finding-resolution.json`, and `verification-commands.json`.

`finding-resolution.json` must use the exact paired-review schema in Plan 00, bind implementation Plan 05 as `plan_path`, bind this file as `review_plan_path`, and record the reviewed slice SHA; Plan 16 later requires the independent final-candidate refresh defined in Plan 00.

## Review Tasks

- [ ] Trace each mutation from public command to transaction commit and prove idempotency success is atomic and published only afterward.
- [ ] Verify cart reads do not mutate, revision losers are deterministic, quote math is overflow-safe, snapshots are immutable, expiry boundaries use server time, and eligibility performs no provider/network call.
- [ ] Reject any copied address/serviceability/window/payment rule or hardcoded commercial default. Confirm blocked integrations remain default-off.
- [ ] Run Plan 05 unit/live-Postgres commands and require verbose output for exact `TestPostgresQuoteCommercialActivationVersusPreview`; inspect reconciliation-digest drift, race/concurrency assertions, and safe logs/errors.
- [ ] Return P0–P3 findings, `slice_scope_verdict`, and `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`; rerun after every valid P0–P2 repair.
- [ ] Persist the signed verdict, resolutions, reviewed SHAs/hashes, and command evidence in the owned directory.

**Acceptance:** fresh exit-0 evidence and `APPROVE_SLICE_SCOPE` with no material defect; no statement that delivery, Razorpay, or production is enabled.
