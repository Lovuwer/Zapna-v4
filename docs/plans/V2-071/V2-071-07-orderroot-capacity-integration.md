# V2-071 Order-Root Capacity Integration Implementation Plan

> **For agentic workers:** Execute this plan only in the canonical V2-068 order-root worktree after all merge gates below pass. Use `ponytail:ponytail` at `full` intensity and `executing-plans` or `subagent-driven-development`.

**Goal:** Make fulfilment-window booking and exact-once release part of the V2-068 order-root transaction, with the mandated lock order and no transaction-bound public V2-071 API.

**Bounded scope:** This slice owns only V2-068-reserved `services/core/internal/orderroot/**`. It consumes merged V2-071 policy/schema/fixture contracts. It does not edit `fulfilmentwindows`, migrations, lifecycle, stock, central routing, OpenAPI, SQLC-generated output, or runtime wiring.

**Architecture:** Order root is the sole transaction authority. Its private adapter locks and updates V2-071 rows using the existing pgx transaction after idempotency and quote/order locks and before stock/children. Admission is re-evaluated using server time after the slot lock. Booking and release are child writes in the same commit as order/stock state.

**Tech Stack:** Go 1.26.4, pgx v5/Postgres 16.8 row locks, merged V2-068 transaction service, Go race and real-Postgres concurrency tests.

---

## Hard Merge Gates

- Merged Plan 01 policy/fixture and Plan 03 schema.
- Merged V2-068 canonical order transaction and table contract.
- Merged V2-003 data-only legality/release-reason contract.
- Merged V2-014 trusted quote/serviceability/version facts.
- If any exists only in a worktree, this plan is **blocked**; do not copy it.

Owning foundation specs: V2-068 transaction/order, V2-071 rules/schema, V2-003 lifecycle legality, V2-014 serviceability, V2-004 idempotency/tenant transaction. Forbidden: V2-048, holds, provider calls under locks, a public `fulfilmentwindows` transaction method, and a second order/counter authority.

Required skills: `using-git-worktrees`, `ponytail:ponytail`, `codebase-design`, `test-driven-development`, `golang-database`, `golang-concurrency`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `systematic-debugging`, `verification-before-completion`, `requesting-code-review`.

## Exact Files

Create/modify only these V2-068-reserved paths:

- Create `services/core/internal/orderroot/window_capacity.go`
- Create `services/core/internal/orderroot/window_capacity_test.go`
- Create `services/core/internal/orderroot/window_capacity_integration_test.go`
- Modify `services/core/internal/orderroot/create_order.go`
- Modify `services/core/internal/orderroot/create_order_test.go`
- Modify `services/core/internal/orderroot/release_order.go`
- Modify `services/core/internal/orderroot/release_order_test.go`

V2-068 is currently unimplemented. Its owning plan must publish these canonical create/release files or merge a reviewed amendment to this manifest before Plan 07 executes. Until then Plan 07 is blocked; never guess/copy differently named worktree files.

## Private Contract And Lock Order

The order command carries trusted, server-derived facts: tenant/outlet, quote/order id and version, selected slot id/version/mode, V2-014 serviceability result/version, and the merged V2-003 legal transition/release reason. Customer request values are only selectors and expected versions.

One transaction must prove this order:

```text
V2-004 idempotency row
-> quote row (create) or order root (release)
-> fulfilment_window_slot FOR UPDATE
-> stock accounts FOR UPDATE ordered by listing_id ASC
-> order, fulfilment_window_booking, stock commitments, outbox/audit children
```

No provider/network call occurs while locks are held. A transaction retry re-runs trusted reads and final admission.

Use guarded SQL equivalent to:

```sql
SELECT slot_id, template_id, template_version, local_service_date,
       starts_at, ends_at, mode, capacity, booked_count, cutoff_at,
       picking_release_at, state, version
  FROM fulfilment_window_slot
 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND slot_id=$4
 FOR UPDATE;

UPDATE fulfilment_window_slot
 SET booked_count = booked_count + 1
 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND slot_id=$4
   AND version=$5 AND state='open' AND booked_count < capacity
 RETURNING booked_count, capacity, version;

UPDATE fulfilment_window_booking
 SET state='released', version=version+1, released_at=statement_timestamp(), release_reason=$5
 WHERE tenant_id=$1 AND store_id=$2 AND outlet_id=$3 AND order_id=$4 AND state='active'
 RETURNING slot_id;
```

Only when the release update returns one row may the same transaction decrement with `booked_count > 0`. Counter updates never change the structural slot version.

## Tasks

### Task 1: Add a lock-order harness RED

- [ ] Extend V2-068 fake/spy transaction tests so out-of-order locks fail.
- [ ] Cover order creation in `awaiting_payment`, payment-expiry release, pre-pick customer cancellation, and all-lines-unavailable release. Payment confirmation changes the existing order through merged lifecycle behavior and must never consume capacity again.
- [ ] Run the targeted tests and record RED because the slot/booking seam is absent.

### Task 2: Final admission and booking

- [ ] After locking the quote then slot, read database/server `now`, frozen slot facts, mode guard, and counter. Call merged `fulfilmentwindows.DecideAdmission`.
- [ ] Reject exact stable codes with Plan 00 precedence. Re-check quote/cart/address version, selected slot/mode/version, V2-014 delivery serviceability/version, today/tomorrow horizon, state, structural slot version, cutoff equality, and `booked_count < capacity`. For quote-stale/unserviceable, return Plan 01's safe `Problem.meta.current_facts`.
- [ ] Atomically increment with a guarded update (`booked_count < capacity` and expected structural version), require exactly one returned row, but do not increment structural version for the counter-only change. Then insert one active booking containing the immutable snapshot and append the safe booking event.
- [ ] Continue stock locks in ascending `listing_id`; create order and child commitments. Any later failure rolls back slot increment and booking.
- [ ] Replayed V2-004 request returns stored order response without a second increment/booking.

### Task 3: Exact-once releases

- [ ] Use the merged V2-003 decision; do not duplicate lifecycle legality.
- [ ] Lock idempotency/order then slot. Change booking `active -> released` with reason/time, append the safe release/recovery event, and decrement only when that booking update returns one row. An already released booking is a successful no-op with no duplicate event.
- [ ] Support exactly `payment_expired`, `customer_cancelled_pre_pick`, and `all_lines_unavailable`. No post-pick or unknown reason decrements.
- [ ] Keep release working when admission/configuration guards are disabled.

### Task 4: Concurrency and rollback integration tests

- [ ] Last-capacity race: N concurrent distinct orders for one remaining unit produces one success, N-1 `fulfilment_window.full`, `booked_count=capacity`, and one booking.
- [ ] Prove the first counter-only booking preserves structural version, so every later contender with that quoted version reaches `full` rather than `version_conflict`.
- [ ] Same-idempotency race: one stored response, one order, one booking, one increment.
- [ ] Different tenants with identical UUIDs never contend or observe each other.
- [ ] Delivery and pickup slots never share counters.
- [ ] Cutoff/close/version changes while waiting on the lock are observed after acquisition.
- [ ] Stock/order/audit/outbox failure after increment leaves no order/booking/counter change.
- [ ] Concurrent duplicate release decrements exactly once; release rollback preserves active booking/counter.
- [ ] Deadlock/retry test proves stable lock order and bounded existing transaction retry policy.

### Task 5: Cross-module fixture contract

- [ ] Load `internal/fulfilmentwindows/testdata/v2_071_policy_cases.json` in orderroot tests; prove the selected-slot DTO and problem mapping match it.
- [ ] Locally JSON round-trip `picking_release_at` and the immutable snapshot through data-only consumer fixture structs. Actual V2-016/V2-028 compile/integration tests belong to their future merged worktrees and remain a final production gate; do not claim them here.
- [ ] Return a safe `CapacityObservation` value from the committed orderroot command (`admitted|released|replay`, mode, safe reason). Invoke the existing observer only after successful commit; a metrics exporter failure is best-effort/observable and never changes an already committed order. No observation is emitted for rollback.

### Task 6: Verification, scoped commit, and review

```powershell
Push-Location services/core
go test ./internal/orderroot ./internal/fulfilmentwindows -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
if ([string]::IsNullOrWhiteSpace($env:ZAPNA_TEST_DATABASE_URL)) { throw 'ZAPNA_TEST_DATABASE_URL is required' }
go test -v -tags=integration ./internal/orderroot ./internal/fulfilmentwindows ./internal/db -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
go test -race ./internal/orderroot ./internal/fulfilmentwindows -count=1
$code=$LASTEXITCODE
Pop-Location
exit $code
```

- [ ] Record exit codes, race/concurrency counts, Postgres identity, and rollback assertions. No skipped transaction tests.
- [ ] Stage only `internal/orderroot/**`; commit `feat(v2-068): integrate fulfilment capacity`.
- [ ] Request Plan 08 independent review before contract/runtime integration.

## Acceptance Criteria

- [ ] V2-068 is the only booking/counter writer and transaction owner.
- [ ] Final checks happen after the slot lock with server time and exact problems.
- [ ] Booking/release/stock/order/idempotency are atomic; retries and replay cannot double-consume/release.
- [ ] No unmerged dependency, public transaction seam, hold, provider-under-lock, shared/generated edit, or second authority exists.
