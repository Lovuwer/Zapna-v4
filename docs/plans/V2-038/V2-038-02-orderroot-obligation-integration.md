# V2-038 Order-Root Obligation Integration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make V2-068 persist one immutable V2-038 obligation with the accepted order/line transition and maintain the single captured-liability balance in the same tenant-scoped Postgres transaction.

**Architecture:** The merged `orderroot` module remains the only transaction authority. It locks the V2-004 idempotency record, order root, and V2-068-owned refundable-balance row; calls the pure merged `refundintents.Decide`; then commits the lifecycle effects, obligation, allocation, audit, durable execution source, and successful idempotency result together. It also owns idempotent execution-reserve and provider-outcome commands so V2-012 never updates the shared balance row directly.

**Tech Stack:** Go 1.26.4, pgx v5, PostgreSQL 16.8, forced RLS, existing V2-004 `db.WithTenant` and transaction-aware idempotency, merged V2-003/V2-016/V2-038 data contracts.

---

## Start Gate And Genuine Blockers

This plan is executable only after all checks pass:

`powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
git status --short
git log -1 --format='%H %s'
git log --format='%H %s' -- services/core/internal/refundintents/policy.go
git log --format='%H %s' -- services/core/internal/orderroot
git log --format='%H %s' -- services/core/internal/orderlifecycle
```

Required:

- The worktree is clean and based on the explicitly reconciled accepted Phase 1 base.
- Plan 01's reviewed `refundintents` contract is merged.
- V2-003 lifecycle facts and V2-016 line facts are merged; unmerged donor branches remain forbidden.
- The V2-068 plan has published the `orderroot` interface, order/payment identifiers, global lock order, and its reserved migration.
- `202607210068_v2_068_refund_obligations.sql` is collision-free and assigned
  to this V2-068-owned additive slice. Never edit an applied base migration.
- The accepted V2-012 base payment migration and its immutable composite
  tenant/store/order/internal-payment-attempt key plus verified-capture fact are
  merged. Only the unaccepted V2-012 refund-execution draft remains forbidden.

If any item is absent, stop with `BLOCKED_UPSTREAM_CONTRACT`; do not scaffold a parallel order, payment, idempotency, audit, stock, window, or outbox model.

After the upstream contracts merge, rebaseline this blueprint against the
observed V2-068/V2-012 files before production edits: replace provisional
types/keys/hooks with exact merged declarations, add complete compilable
Go/SQL/JSON bodies for every task, rerun documentation/whitespace gates, and
obtain fresh independent `APPROVE_SLICE_SCOPE`. Until that reviewed rebaseline
lands, `BLOCKED_UPSTREAM_CONTRACT` still applies.

## Foundation Usage And Ownership

- Owning product spec: V2-068 for transaction/persistence; V2-038 only supplies policy.
- Reuse V2-004 `services/core/internal/db/tenant_context.go`, `services/core/internal/idempotency/postgres_store.go`, audit patterns, and forced-RLS gates.
- Reuse merged V2-003/V2-016 fact types; do not copy fixtures from their worktrees.
- Exact owned files:
  - Create: `services/core/internal/orderroot/refunds.go`
  - Create: `services/core/internal/orderroot/refunds_postgres.go`
  - Create: `services/core/internal/orderroot/refunds_test.go`
  - Create: `services/core/internal/orderroot/refunds_postgres_integration_test.go`
  - Create: `services/core/internal/orderroot/testdata/refunds.json`
  - Create: `services/core/migrations/202607210068_v2_068_refund_obligations.sql`
  - Modify in `codex/v2-068-refund-obligations`, created after the V2-068 base
    contract merges:
    `services/core/internal/orderroot/service.go`
  - Modify in that worktree:
    `services/core/internal/orderroot/service_postgres.go`
- Reserved migration: `202607210068_v2_068_refund_obligations.sql`; no V2-038
  migration.

At the start gate, confirm those two merged V2-068 extension files and their
transaction hook exist at exactly those paths. If the accepted V2-068 owner
publishes different paths or no hook, record `BLOCKED_UPSTREAM_CONTRACT` and
revise/re-review this plan; do not invent parallel service files.
- Forbidden: V2-012 attempt tables, Razorpay calls/payloads, `store_payment_fact_outbox`, central jobs/cmd wiring, OpenAPI, generated clients, SQLC configuration/output, and any runtime path reserved by Plan 00.

## Required Skills

- Plan 01 skills
- `golang-database`
- `zapna-with-tenant`
- `zapna-idempotency-pattern`
- `zapna-pii-scrubber-india`

Ponytail rule: extend the existing `orderroot` transaction; do not add a refund repository interface, second transaction coordinator, second balance table, request outbox, trigger framework, or generic money abstraction.

## Published Order-Root Commands

These commands extend the merged `orderroot` interface; they do not expose `db.Tx`, a repository, or a lock:

```go
type ReserveRefundExecutionCommand struct {
	ObligationID  string
	AttemptNumber uint32
	AmountPaise   int64
	Idempotency   IdempotencyCommand
}

type ApplyRefundOutcomeCommand struct {
	ObligationID  string
	AttemptNumber uint32
	Outcome       RefundAttemptOutcome
	AmountPaise   int64
	Idempotency   IdempotencyCommand
}
```

`RefundAttemptOutcome` is exactly:

```text
succeeded
verified_failed
```

Unknown/manual-review attempts produce no order-root outcome command and retain their reservation. V2-012 owns those attempt states.

The read side publishes data only and keeps SQL private:

```go
type RefundWorkSource interface {
	ListOutstandingRefundWork(context.Context, string, int) ([]RefundWorkScope, string, error)
	ResolveRefundWork(context.Context, string) (RefundWorkScope, error)
	LoadOutstandingRefund(context.Context, RefundWorkScope) (OutstandingRefund, error)
}

type RefundWorkScope struct {
	TenantID     string
	ObligationID string
}

type OutstandingRefund struct {
	TenantID, StoreID, OrderID, PaymentID string
	ObligationID string
	Reason refundintents.RefundReason
	AmountPaise int64
	ActiveAttemptNumber *uint32
}
```

`ListOutstandingRefundWork` is a bounded, cursor-ordered platform query over
outstanding obligations and returns only scopes. `ResolveRefundWork` uses a
least-privilege platform-global locator containing
only opaque obligation ID and tenant ID; it returns no money, payment, customer,
or provider data. `LoadOutstandingRefund` runs only after tenant scope is
entered. Duplicate workers do not claim money here; the reserve command's
per-obligation compare-and-set is the concurrency authority.

The start gate also requires the accepted V2-004 database-role provisioning to
create non-login roles `zapna_function_owner` and
`zapna_refund_worker_resolver`; otherwise record
`BLOCKED_UPSTREAM_DB_ROLE`. The additive migration defines exactly two guarded
resolver functions:

```sql
CREATE FUNCTION resolve_refund_work_scope(p_obligation_id uuid)
RETURNS TABLE (tenant_id uuid, obligation_id uuid)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog
AS $$
  SELECT ro.tenant_id, ro.id
  FROM public.refund_obligation AS ro
  WHERE ro.id = p_obligation_id
$$;
ALTER FUNCTION resolve_refund_work_scope(uuid) OWNER TO zapna_function_owner;
REVOKE ALL ON FUNCTION resolve_refund_work_scope(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION resolve_refund_work_scope(uuid)
  TO zapna_refund_worker_resolver;

CREATE FUNCTION list_refund_work_scopes(p_after uuid, p_limit integer)
RETURNS TABLE (tenant_id uuid, obligation_id uuid)
LANGUAGE sql
SECURITY DEFINER
SET search_path = pg_catalog
AS $$
  SELECT ro.tenant_id, ro.id
  FROM public.refund_obligation AS ro
  WHERE ro.satisfied_at IS NULL
    AND (p_after IS NULL OR ro.id > p_after)
  ORDER BY ro.id
  LIMIT LEAST(GREATEST(p_limit, 1), 100)
$$;
ALTER FUNCTION list_refund_work_scopes(uuid, integer)
  OWNER TO zapna_function_owner;
REVOKE ALL ON FUNCTION list_refund_work_scopes(uuid, integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION list_refund_work_scopes(uuid, integer)
  TO zapna_refund_worker_resolver;
```

The function returns only tenant/obligation identity and owns no money state.
The Go resolver is in `refunds_postgres.go`, requires the dedicated resolver
pool/role, rejects claimed-tenant mismatch before tenant access, and writes
bounded V2-026 audit action `refund.work.resolve` after success. Tests prove the
application role cannot select across RLS, PUBLIC cannot execute the function,
the resolver role cannot read money/provider/customer columns, missing IDs
return no scope, list limits `0`, negative, and over-100 inputs, cursor pages
are stable/non-overlapping in UUID order, and spoofed/cross-tenant claims never
enter `db.WithTenant`.

## Reserved Schema Contract

Add the following V2-068-owned records to its reserved migration:

- `payment_refundable_balance`
  - tenant/store/order/payment identity;
  - `captured_paise`, `allocated_obligation_paise`, `in_flight_reserved_paise`, `completed_refunded_paise`, `version`;
  - all paise columns are `bigint NOT NULL DEFAULT 0`;
  - checks enforce every amount nonnegative, allocated not above captured, completed not above allocated, and completed plus in-flight not above allocated or captured;
  - unique `(tenant_id, order_id)` and forced tenant RLS.
- `refund_obligation`
  - immutable identity, tenant/store/order/payment IDs, exact reason, source line sentinel fields, positive `amount_paise`, created timestamp;
  - mutable execution fields are limited to `active_attempt_number`,
    `active_reserved_paise`, `last_released_attempt_number`, `satisfied_at`, and
    `satisfied_attempt_number`;
  - active attempt and amount must be both absent or both present; active
    amount equals immutable obligation amount; a satisfied obligation has no
    active reservation;
  - `last_released_attempt_number` is monotonic; attempt 1 is eligible when it
    is zero, and attempt N+1 is eligible only after N is durably released;
  - unique `(tenant_id, order_id, reason, source_line_id, source_line_revision)`;
  - line reasons require non-empty line ID and positive revision;
  - order reasons require `source_line_id = ''` and `source_line_revision = 0`;
  - forced tenant RLS.

Use composite tenant/store/order/payment foreign keys throughout. Add tests
that wrong-store and wrong-payment associations fail at the database boundary.

Do not persist provider state, provider references, raw payload, retry count, or provider errors in either V2-068 table.

### Task 1: Add RED migration/RLS/immutability tests

- [ ] **Step 1: Add failing integration tests**

In `refunds_postgres_integration_test.go`, follow the existing non-superuser pattern from:

- `services/core/internal/db/rls_integration_test.go`
- `services/core/internal/idempotency/postgres_store_integration_test.go`
- `services/core/internal/catalog/postgres_store_integration_test.go`

Add named tests:

```go
func TestRefundObligationRLSRejectsMissingAndCrossTenantContext(t *testing.T)
func TestRefundObligationIdentitySeparatesLinesWithSameRevision(t *testing.T)
func TestRefundObligationOrderReasonsUseAbsentLineSentinel(t *testing.T)
func TestRefundObligationMoneyConstraintsRejectOverlapAndOverflow(t *testing.T)
func TestRefundObligationBusinessFieldsAreImmutable(t *testing.T)
```

The same-revision test inserts line IDs `line-a` and `line-b`, both revision `1`, and requires both to succeed. Replaying `line-a` revision `1` with the same reason must hit the unique identity.

- [ ] **Step 2: Run RED**

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
if (-not $env:ZAPNA_TEST_DATABASE_URL) { throw "BLOCKED: ZAPNA_TEST_DATABASE_URL is required" }
Push-Location services/core
go test ./internal/orderroot -run 'TestRefundObligation(RLS|Identity|OrderReasons|Money|BusinessFields)' -count=1 -v
$code = $LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw "RED migration tests unexpectedly passed" }
```

Expected: FAIL because the tables/constraints do not exist. A skipped test is not RED and is not evidence.

- [ ] **Step 3: Add only the two records and constraints to the reserved V2-068 migration**

Use the existing migration's tenant/store/order/payment key types and naming exactly. Do not invent parallel identity types. Add `ENABLE ROW LEVEL SECURITY`, `FORCE ROW LEVEL SECURITY`, and the repository's canonical strict tenant policy.

The balance checks must be equivalent to:

```sql
CHECK (
  captured_paise >= 0
  AND allocated_obligation_paise >= 0
  AND in_flight_reserved_paise >= 0
  AND completed_refunded_paise >= 0
  AND allocated_obligation_paise <= captured_paise
  AND completed_refunded_paise <= allocated_obligation_paise
  AND completed_refunded_paise + in_flight_reserved_paise <= allocated_obligation_paise
  AND completed_refunded_paise + in_flight_reserved_paise <= captured_paise
)
```

Prevent addition overflow by checking each operand against its governing cap before application code adds it; never rely on an overflowing SQL sum as the first guard.

- [ ] **Step 4: Run GREEN**

Run GREEN with:

`powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/orderroot -run 'TestRefundObligation(RLS|Identity|OrderReasons|Money|BusinessFields)' -count=1 -v
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Expected: all five integration tests pass using a non-superuser,
non-`BYPASSRLS` role.

### Task 2: Establish liability on verified capture atomically

- [ ] Add RED tests
  `TestPreCaptureAdmissionCreatesNoRefundableBalance`,
  `TestVerifiedCaptureCreatesBalanceExactlyOnce`,
  `TestVerifiedCaptureReplayReturnsCommittedValue`,
  `TestVerifiedCaptureMismatchRollsBack`,
  `TestLateCaptureSetsBalanceAndCreatesObligationInOneTransaction`, and
  `TestLateCaptureObligationFailureRollsBackCapture`.
- [ ] Admission and pre-capture closure create no balance. On a trusted V2-012
  verified-capture fact, lock the order and atomically insert the balance bound
  by composite FK to the immutable internal payment attempt and provider
  account lineage. Exact replay returns the stored row; any different
  payment/account/amount replay fails closed. When the order already closed
  before capture, call
  `refundintents.Decide` and insert the late-capture obligation before the same
  commit. Caller/provider bodies never supply the amount.
- [ ] Inject audit and transaction-aware idempotency completion failures and
  prove capture, transition, obligation, allocation, audit, child facts, and
  idempotency all roll back.
- [ ] Run RED before implementation:

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/orderroot -run 'Test(PreCaptureAdmission|VerifiedCapture|LateCapture)' -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw "RED capture tests unexpectedly passed" }
```

- [ ] Implement the capture behavior above, then run GREEN:

`powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/orderroot -run 'Test(PreCaptureAdmission|VerifiedCapture|LateCapture)' -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

### Task 3: Persist a policy decision atomically with its owning transition

- [ ] **Step 1: Write failing memory and Postgres tests**

Add:

```go
func TestApplyFactPersistsTransitionAndRefundObligationTogether(t *testing.T)
func TestApplyFactRollsBackTransitionWhenRefundObligationInsertFails(t *testing.T)
func TestApplyFactRollsBackObligationWhenTransitionWriteFails(t *testing.T)
func TestApplyFactReplaysOneObligationForSameIdempotencyFingerprint(t *testing.T)
func TestApplyFactRejectsConflictingIdempotencyFingerprint(t *testing.T)
func TestApplyFactCreatesNoObligationForCODOrUncapturedCancellation(t *testing.T)
func TestAllUnavailableBeforeCaptureThenLateCaptureCreatesOnlyLateObligation(t *testing.T)
```

The rollback tests must query both the order/line state and obligation table after the forced error. Both must remain at their pre-command state.

- [ ] **Step 2: Run RED**

`powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/orderroot -run 'TestApplyFact(Persists|RollsBack|Replays|Rejects|CreatesNo)' -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw "RED order-root refund tests unexpectedly passed" }
```

- [ ] **Step 3: Implement the private transaction step**

`refunds.go` defines only the data/result helpers needed inside the existing order-root command. `refunds_postgres.go` adds a private function with this shape:

```go
func persistRefundDecision(
	ctx context.Context,
	tx db.Tx,
	order lockedOrderRoot,
	fact refundintents.OwningFact,
) (refundintents.ObligationDecision, error)
```

Inside the already-open tenant transaction:

1. Derive trusted payment mode/capture status from the locked orderroot.
   For COD, pay-at-pickup, or uncaptured Razorpay, an absent balance is a
   zero-liability snapshot and the lifecycle transition may commit without
   creating a row. For any fact claiming captured liability, absence fails
   closed. A trusted late-capture fact creates the row in Task 2 before this
   decision runs.
2. Read `captured_paise` and the authoritative allocated total.
3. Call `refundintents.Decide`.
4. Return a bounded internal error if validation fails.
5. If `CreateObligation == false`, write nothing.
6. Insert the immutable obligation with `ON CONFLICT DO NOTHING`.
7. If inserted, update the locked balance allocation with `allocated + amount`.
8. If conflict, load the existing obligation and require exact reason, line identity, and amount; mismatch fails closed.

Do not accept captured/allocated/amount values from an HTTP request, V2-012 payload, or caller-calculated DTO.

- [ ] **Step 4: Invoke it inside the existing order-root transaction**

The merged order-root mutation must keep this order:

```text
V2-004 idempotency record
-> existing order root
-> payment_refundable_balance
-> fulfilment window
-> stock accounts in ascending listing_id
-> transition/obligation/audit/outbox child writes
-> transaction-aware idempotency completion
-> commit
```

Complete idempotency using the existing transaction-aware V2-004 method, not an after-commit write.

- [ ] **Step 5: Run GREEN**

Run GREEN without RED inversion:

`powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/orderroot -run 'TestApplyFact|TestAllUnavailableBeforeCapture' -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Expected: all atomicity, replay, conflict, COD, and uncaptured cases pass.

### Task 4: Prove concurrent cross-reason partitioning

- [ ] **Step 1: Add failing real-Postgres concurrency tests**

Add:

```go
func TestConcurrentCrossReasonObligationsNeverExceedCapturedPaise(t *testing.T)
func TestConcurrentDuplicateLineObligationCreatesOneRow(t *testing.T)
func TestTerminalReasonAllocatesOnlyRemainderAfterLineObligations(t *testing.T)
func TestFinalUnavailableLineDoesNotCreateOverlappingLineAndTerminalObligations(t *testing.T)
```

Use two independent connections/transactions and a start barrier, not sleeps. Assert final rows and totals, not which goroutine wins.

- [ ] **Step 2: Run RED**

`powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
if (-not $env:ZAPNA_TEST_DATABASE_URL) { throw "BLOCKED: ZAPNA_TEST_DATABASE_URL is required" }
Push-Location services/core
go test ./internal/orderroot -run 'TestConcurrent|TestTerminalReason|TestFinalUnavailable' -count=20
$code = $LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw "RED concurrency tests unexpectedly passed" }
```

- [ ] **Step 3: Add the minimum locking/duplicate handling**

Use the one refundable-balance row lock and unique obligation identity. Do not add advisory locks, global mutexes, serializable retry frameworks, or per-reason balance rows.

- [ ] **Step 4: Run GREEN**

`powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/orderroot -run 'TestConcurrent|TestTerminalReason|TestFinalUnavailable' -count=20
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Expected: 20 clean runs; allocation never exceeds capture; no paise belongs
to two obligations.

### Task 5: Reserve and apply V2-012 execution state through orderroot

- [ ] **Step 1: Add failing tests**

```go
func TestReserveRefundExecutionMovesOnlyInFlightBalance(t *testing.T)
func TestReserveRefundExecutionIsIdempotentPerObligationAndAttempt(t *testing.T)
func TestReserveRefundExecutionRejectsWrongAmountAndOverCap(t *testing.T)
func TestReserveRefundExecutionRejectsSecondAttemptAndDifferentIdempotencyKey(t *testing.T)
func TestRefundOutcomeRejectsMismatchedAttemptWithoutChangingAggregate(t *testing.T)
func TestConcurrentAttemptsForOneObligationCreateOneReservation(t *testing.T)
func TestOutcomeReplayAfterIdempotencyExpiryUsesDurableReservationState(t *testing.T)
func TestReleasedOutcomeReplayAfterNextAttemptDoesNotTouchNextReservation(t *testing.T)
func TestOutOfOrderOutcomesForDifferentObligationsUseTheirOwnReservation(t *testing.T)
func TestVerifiedFailureReleasesReservationButKeepsObligationOutstanding(t *testing.T)
func TestSucceededOutcomeMovesReservationToCompletedAndSatisfiesObligation(t *testing.T)
func TestUnknownOutcomeHasNoOrderRootCommandAndKeepsReservation(t *testing.T)
```

- [ ] **Step 2: Run RED**

`powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/orderroot -run 'Test(ReserveRefundExecution|VerifiedFailure|SucceededOutcome|UnknownOutcome|RefundOutcome|ConcurrentAttempts|OutcomeReplay|ReleasedOutcome|OutOfOrder)' -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw "RED execution-state tests unexpectedly passed" }
```

- [ ] **Step 3: Implement the two order-root commands**

Both commands:

- enter through the merged `orderroot` interface;
- use a deterministic V2-004 idempotency scope/key derived from persisted obligation and attempt identity;
- lock idempotency, order root, balance, and obligation;
- require exact obligation amount;
- compare-and-set the exact obligation's active attempt and active amount under
  lock, independent of V2-012 attempt uniqueness;
- update only execution counters/satisfaction fields, never reason/identity/amount;
- complete idempotency in the same transaction.
- write bounded audit action `refund.execution.reserve`,
  `refund.execution.release`, or `refund.execution.complete` in the same
  transaction. Injected audit failure rolls back reservation, aggregate
  counters, satisfaction/release marker, and idempotency completion.

The verified-failure path subtracts the exact reserved amount from `in_flight_reserved_paise` and does not change `allocated_obligation_paise` or delete the obligation.

- [ ] **Step 4: Run GREEN**

`powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
Push-Location services/core
go test ./internal/orderroot -run 'Test(ReserveRefundExecution|VerifiedFailure|SucceededOutcome|UnknownOutcome|RefundOutcome|ConcurrentAttempts|OutcomeReplay|ReleasedOutcome|OutOfOrder)' -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Expected: PASS.

### Task 6: Publish work-source fixture and verify failed-delivery exclusion

- [ ] Add `testdata/refunds.json` containing:
  - exact four reason sequences;
  - same-revision/different-line identities;
  - prior line obligation then terminal remainder;
  - COD/pay-at-pickup no-obligation transitions;
  - pre-capture cancellation followed by late capture;
  - verified failure/re-reserve same amount;
  - failed delivery producing no V2-038 fact.
- [ ] Add a fixture-driven test that applies the merged V2-003/V2-016 facts and compares committed rows.
- [ ] In `refunds_postgres_integration_test.go`, publish the exact cross-owner
  selectors `TestRefundE2E_CapturedCancellation`,
  `TestRefundE2E_LateCaptureAfterClose`,
  `TestRefundE2E_OneUnavailableLine`,
  `TestRefundE2E_AllUnavailableAfterLine`,
  `TestRefundE2E_CODAndPayAtPickup`,
  `TestRefundE2E_CancelVersusFirstPicked`, and
  `TestRefundE2E_FailedDeliveryExcluded`.
- [ ] Add platform-global resolver tests for missing IDs, spoofed claimed
  tenant, cross-tenant lookup, then tenant-scoped snapshot loading. The locator
  exposes only tenant and obligation identity.
- [ ] For failed delivery, assert no refund obligation and no automatic stock restoration. Persistence of the operator review item is a prerequisite owned by the merged V2-003/V2-013/V2-028 plan; if absent, record `BLOCKED_UPSTREAM_FAILED_DELIVERY_REVIEW` rather than implementing a review repository here.

### Task 7: Verify, review, and commit

- [ ] Run:

`powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
if (-not $env:ZAPNA_TEST_DATABASE_URL) { throw "BLOCKED: ZAPNA_TEST_DATABASE_URL is required" }
Push-Location services/core
gofmt -w internal/orderroot/refunds.go internal/orderroot/refunds_postgres.go internal/orderroot/refunds_test.go internal/orderroot/refunds_postgres_integration_test.go
go test ./internal/refundintents ./internal/orderroot -count=1
go vet ./internal/orderroot
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json
git diff --check
```

Expected: exit `0`; no skipped Postgres/RLS tests. The migration command is the
repo-wide gate only; the focused Postgres tests assert the exact
`202607210068` schema, constraints, RLS, and path ownership.

- [ ] Dispatch independent GPT-5.6 Luna reviewers at `xhigh`, split into:
  - transaction/idempotency/concurrency/rollback;
  - migration/RLS/money/immutability and authority boundary.
- [ ] Fix all valid P0–P2 findings with RED tests and repeat verification/review until `APPROVE_SLICE_SCOPE`. Production readiness remains blocked on Plans 03–05.
- [ ] Commit only Plan 02 paths:

`powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
git status --short
git add services/core/internal/orderroot/refunds.go `
  services/core/internal/orderroot/refunds_postgres.go `
  services/core/internal/orderroot/refunds_test.go `
  services/core/internal/orderroot/refunds_postgres_integration_test.go `
  services/core/internal/orderroot/testdata/refunds.json `
  services/core/migrations/202607210068_v2_068_refund_obligations.sql
git diff --cached --check
git commit -m "feat(v2-068): persist refund obligations atomically"
```

## Acceptance Criteria

- [ ] One locked V2-068 row owns captured, allocated, in-flight, and completed paise.
- [ ] Transition and obligation cannot commit alone.
- [ ] Duplicate/concurrent cross-reason allocations cannot overlap or exceed captured paise.
- [ ] Unique identity distinguishes different lines with the same revision.
- [ ] One obligation is the durable source for later V2-012 execution; no request outbox exists.
- [ ] Verified failure leaves the immutable obligation outstanding.
- [ ] COD/pay-at-pickup and uncaptured cancellation create no provider obligation.
- [ ] RLS, tenant derivation, idempotency replay/conflict, rollback, and privacy tests pass with fresh evidence.
- [ ] No provider call, provider payload, V2-012 table, HTTP route, generated file, or central worker registration is introduced.
