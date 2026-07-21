# V2-068 Stock And Concurrency Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use `review-failure-invariants` and `ponytail:ponytail` full, and follow Plan 00's exact review schema/verdict contract. This plan is read-only.

**Goal:** Prove the import/admission seam has one authority, correct arithmetic, stable lock order, and no oversell/deadlock/partial state.

**Architecture:** Read-only independent review of Plan 07's disjoint stock/rebase authority and merged V2-024/V2-025 seam; it owns evidence only.

**Tech Stack:** Go, pgx v5, PostgreSQL 16.8 triggers/concurrency tests, Linux race detector.

**Required skills:** `codebase-design`, `golang-database`, `golang-concurrency`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-paise-discipline`; Luna `xhigh`.

**Owned artifacts:** `docs/release/production-readiness/v2-068/reviews/07-stock/review.md`, `finding-resolution.json`, and `verification-commands.json`.

`finding-resolution.json` must use the exact paired-review schema in Plan 00, bind implementation Plan 07 as `plan_path`, bind this file as `review_plan_path`, and record the reviewed slice SHA; Plan 16 later requires the independent final-candidate refresh defined in Plan 00.

## Review Tasks

- [ ] Trace V2-024 publish through the trigger and V2-068 admission SQL. Verify transaction ownership never crosses the public module boundary and lock order is identical.
- [ ] Recompute fixture results independently for the exact stock formula, observation boundary, clamp, exception deduplication, replay, release, and overflow.
- [ ] Inspect live concurrency tests for real overlapping transactions/barriers and bounded timeout; reject sleep-only or mock-lock tests.
- [ ] Run Plan 07 commands, including `go test -v -tags=integration ./internal/orderroot -run 'Test(FirstImport|DuplicateImport|ObservationBoundary|ImportRollback|ImportVsConsumption|ImportVsAdmission|LastStock|UnavailableSuppression)' -count=1`, migration check, and Linux/cloud `-race`; record any unavailable environment as a blocker. Reject a review packet that substitutes a broader command whose selector does not execute all eight named tests.
- [ ] Return P0–P3 findings plus `slice_scope_verdict` and `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`; require invariant strengthening on a repeated failure class.
- [ ] Persist the signed verdict, resolutions, reviewed SHAs/hashes, and command evidence in the owned directory.

**Acceptance:** no P0–P2, no duplicate stock authority/hold/reconciler, fresh database evidence, and `APPROVE_SLICE_SCOPE`.
