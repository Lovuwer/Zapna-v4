# V2-068 Admission, Idempotency, And Lifecycle Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use `review-failure-invariants` and `ponytail:ponytail` full, and follow Plan 00's exact review schema/verdict contract. This plan is read-only.

**Goal:** Establish that V2-068 has one safe transaction authority and cannot emit success, oversell, overbook, double-release, or apply an illegal lifecycle transition.

**Architecture:** Read-only independent review of the combined Plan 09 atomic orderroot transaction and the subsequently integrated sole-owner V2-038 refund-obligation extension on the non-deployable `codex/v2-068-integration` branch; it owns evidence only.

**Tech Stack:** Go, pgx v5, PostgreSQL 16.8 forced RLS/concurrency tests, Linux race detector, V2-003/V2-004 contracts.

**Required skills:** `codebase-design`, `golang-database`, `golang-concurrency`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`; independent GPT-5.6 Luna `xhigh`.

**Owned artifacts:** `docs/release/production-readiness/v2-068/reviews/09-admission/review.md`, `finding-resolution.json`, and `verification-commands.json`.

`finding-resolution.json` must use the exact paired-review schema in Plan 00, bind implementation Plan 09 as `plan_path`, bind this file as `review_plan_path`, and record the reviewed combined-slice SHA; Plan 16 later requires the independent final-candidate refresh defined in Plan 00.

**Combined candidate paths:** Plan 09's named files plus `services/core/internal/orderroot/refunds.go`, `refunds_postgres.go`, `refunds_test.go`, `refunds_postgres_integration_test.go`, `testdata/refunds.json`, and `services/core/migrations/202607210068_v2_068_refund_obligations.sql`. Record both full SHAs in the exact sorted `components` array as `{name:"plan09",sha}` and `{name:"v2-038-refund",sha}`; review neither commit in isolation. This combined review remains a non-deployable checkpoint until Plan 15 contains every V2-068/V2-038 migration together.

## Review Tasks

- [ ] Trace every SQL statement and lock against the Plan 09 sequence; draw a wait-for ordering for admission, import trigger, fact application, cancellation, and expiry. Any inversion is P1 or higher.
- [ ] Verify upstream rules are called only through merged data-only contracts and no unmerged branch file, second transaction, provider/internal HTTP call, or duplicated lifecycle/window/serviceability/address/payment logic exists.
- [ ] Inspect idempotency begin/lock/hash/complete/commit/publication and byte identity. Prove all injected failures suppress success and all replays are exact.
- [ ] Reconcile every V2-003 effect with persisted applied-fact fingerprint/order/timeline/outbox behavior; independently verify synthetic admission fact ordinals, mismatch rejection, `ProjectCustomer` adaptation, exact-once release, fulfilled-consumption observation semantics, and stock-version increments.
- [ ] Review the canonical `(tenant,producer,source_fact_id)` lookup/constraint and its concurrent cross-order conflict test; one producer fact identity must never mutate two orders.
- [ ] Verify the orderroot telemetry seam owns lock/abort/decision observations and bounded backlog/lag facts without exposing SQL or identifiers to runtime.
- [ ] Prove one-current-quote preview/replacement and conditional cart close prevent two different quote IDs for one cart from admitting two orders. Verify deferred replacement FK statement order and rollback.
- [ ] Prove `DispatchOutbox` alone claims/publishes/acks/retries rows, publishes outside transactions, redelivers the same event ID after crash, and exposes no repository/provider authority to jobs or consumers.
- [ ] Run Plan 09 unit/live-Postgres/Linux-race commands, then `go test ./internal/orderroot -run 'TestRefundObligation(RLS|Identity|OrderReasons|Money|BusinessFields)' -count=1 -v`, `go test ./internal/orderroot -run 'Test(PreCaptureAdmission|VerifiedCapture|LateCapture|ApplyFact|AllUnavailableBeforeCapture|Concurrent|TerminalReason|FinalUnavailable)' -count=1`, and `go test ./internal/orderroot -run 'TestRefundE2E_(CapturedCancellation|LateCaptureAfterClose|OneUnavailableLine|AllUnavailableAfterLine|CODAndPayAtPickup|CancelVersusFirstPicked|FailedDeliveryExcluded)' -count=1 -v`. Examine concurrent tests for genuine overlap, bounded timeouts, deterministic error precedence, and no reliance on sleeps.
- [ ] Return findings first with P0–P3, file/line, evidence, failure class, invariant, then both verdicts. `APPROVE_SLICE_SCOPE` is allowed only with no P0–P2; production remains blocked.
- [ ] Persist the signed verdict, resolutions, reviewed SHAs/hashes, and command evidence in the owned directory.

**Acceptance:** fresh evidence proves atomicity, legal transitions, bounded retry, tenant/PII safety, and exact-once release; every dependency is merged or its path remains disabled.
