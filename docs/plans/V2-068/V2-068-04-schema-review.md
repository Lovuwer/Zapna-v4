# V2-068 Schema And RLS Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use `ponytail:ponytail` full and follow Plan 00's exact review schema/verdict contract. This plan is read-only.

**Goal:** Prove the reserved migration is tenant-safe, collision-free, minimal, and sufficient for later transactions.

**Architecture:** Read-only independent review of Plan 03's sole migration/RLS ownership and live PostgreSQL behavior; it owns evidence only.

**Tech Stack:** PostgreSQL 16.8, Goose v3, pgx v5 integration tests, Git/worktree collision scans.

**Required skills:** `golang-database`, `golang-security`, `golang-testing`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, `review-failure-invariants`; independent GPT-5.6 Luna `xhigh`.

**Owned artifacts:** `docs/release/production-readiness/v2-068/reviews/03-schema/review.md`, `finding-resolution.json`, and `verification-commands.json`.

`finding-resolution.json` must use the exact paired-review schema in Plan 00, bind implementation Plan 03 as `plan_path`, bind this file as `review_plan_path`, and record the reviewed slice SHA; Plan 16 later requires the independent final-candidate refresh defined in Plan 00.

## Review Tasks

- [ ] Re-scan all worktrees and refs for duplicate Goose versions and overlapping edits; verify only `202607200068` is owned here.
- [ ] Review every table/constraint/index/FK/RLS policy against the spec, lock order, exact-once keys, immutable snapshot rules, query access paths, and deletion/retention requirements. Include customer-correlated cart→quote→order FKs, one-current-quote semantics, deferred replacement FK, guarded cart/quote/order/line/fact/timeline/commercial/outbox mutations, commitment terminal pairs, and the outbox claim state machine.
- [ ] Prove no customer/address/window/payment/catalog authority was duplicated and the down section cannot erase live orders.
- [ ] Run all Plan 03 commands against live Postgres and inspect the actual applied catalog with `pg_catalog`, not migration text alone.
- [ ] Return P0–P3 findings and both verdicts. Approval requires `APPROVE_SLICE_SCOPE`; production remains `BLOCK_NOT_PRODUCTION_READY`.
- [ ] Persist the signed verdict, resolution ledger, reviewed SHAs/hashes, and fresh command evidence in the owned directory.

**Acceptance:** no P0–P2 remains; forced RLS/security-invoker projection, composite tenant/customer isolation, uniqueness, paise/quantity checks, full V2-003 fact round-trip, immutable revisions/snapshots/history, valid state machines, and rollback are demonstrated by fresh exit-0 evidence.
