# V2-071 Order-Root Capacity Independent Review Plan

> **Reviewer mode:** Read-only independent GPT-5.6 Luna, reasoning `xhigh`. Use `zapna-slice-review-verdict`.

**Goal:** Review the merged-contract V2-068 integration for atomicity, last-capacity correctness, deadlock safety, exact-once release, and authority boundaries.

## Skills And Evidence

Use `code-review`, `codebase-design`, `golang-database`, `golang-concurrency`, `golang-security`, `golang-testing`, `zapna-with-tenant`, `zapna-idempotency-pattern`, and `review-failure-invariants` on repetition. Read V2-003/V2-014/V2-068/V2-071 specs, Plans 00/07, merge-base diff, lock-order code, fixture, and fresh unit/integration/race results.

Review only V2-068-reserved `internal/orderroot/**`; no V2-071 migration/product, shared/generated, runtime, or SQLC file may appear. All four dependency contracts must be merged. Write evidence only to `docs/release/production-readiness/v2-071/reviews/07-orderroot/{review.md,finding-resolution.json,verification-commands.json}`.

Set `BASE_SHA` to the merged V2-068 base immediately before Plan 07 and `HEAD_SHA` to the candidate. Require/verify both SHAs, inspect `git log BASE..HEAD`, and fail on an empty or out-of-scope diff.

```powershell
if ([string]::IsNullOrWhiteSpace($env:BASE_SHA) -or [string]::IsNullOrWhiteSpace($env:HEAD_SHA)) { throw 'BASE_SHA and HEAD_SHA are required' }
git rev-parse --verify "$env:BASE_SHA^{commit}"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git rev-parse --verify "$env:HEAD_SHA^{commit}"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git log --oneline "$env:BASE_SHA..$env:HEAD_SHA"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --quiet "$env:BASE_SHA...$env:HEAD_SHA"
if ($LASTEXITCODE -eq 0) { throw 'review diff is empty' }
if ($LASTEXITCODE -gt 1) { exit $LASTEXITCODE }
$allowed=@(
  'services/core/internal/orderroot/window_capacity.go',
  'services/core/internal/orderroot/window_capacity_test.go',
  'services/core/internal/orderroot/window_capacity_integration_test.go',
  'services/core/internal/orderroot/create_order.go',
  'services/core/internal/orderroot/create_order_test.go',
  'services/core/internal/orderroot/release_order.go',
  'services/core/internal/orderroot/release_order_test.go'
)
$unexpected=@(git diff --name-only "$env:BASE_SHA...$env:HEAD_SHA" | Where-Object { $_ -notin $allowed })
if ($unexpected.Count -gt 0) { throw "Out-of-scope paths: $($unexpected -join ', ')" }
```

## Review Checklist

- [ ] All consumed dependencies are merged commits, not copied worktree code.
- [ ] Order root alone begins/commits/rolls back and writes bookings/counters; V2-071 exports no caller transaction.
- [ ] Lock order is idempotency, quote/order, slot, stock ascending, children on every path.
- [ ] Final server time/serviceability/version/horizon/state/cutoff/capacity checks occur after slot lock.
- [ ] Guarded increment plus unique booking makes last capacity linearizable.
- [ ] Counter-only booking/release leaves structural slot version unchanged, so last-capacity losers return `full`; close/config structural changes increment it.
- [ ] Stale cart/address/quote/slot/mode/serviceability versions return safe current facts and create nothing.
- [ ] V2-004 replay/conflict/tenant separation is preserved.
- [ ] Only V2-003-approved reasons release, and active-to-released row count controls one decrement.
- [ ] Disabling admission does not block required release or reads.
- [ ] Failures after increment and during release roll back all related state.
- [ ] No network/provider under lock, missing retry boundary, counter underflow/overflow, tenant leak, or delivery/pickup alias.
- [ ] Safe admission/release observation occurs only after commit; rollback emits none and exporter failure cannot corrupt business state.
- [ ] Last-capacity, duplicate idempotency/release, lock wait, rollback, cross-tenant, and race tests are fresh/unskipped.

## Verdict Loop

- [ ] Report P0-P3 findings first with exact file/line, evidence, failure class, required invariant, and owner.
- [ ] Emit `slice_scope_verdict: APPROVE_SLICE_SCOPE|BLOCK_SLICE_SCOPE`.
- [ ] Emit `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`.
- [ ] Valid P0-P2 requires a failing regression/concurrency test, smallest repair in V2-068 ownership, full affected verification, and a new independent xhigh review.
- [ ] Conditional approval blocks; repeated class invokes `review-failure-invariants`.

## Fresh Verification

```powershell
Push-Location services/core
go test ./internal/orderroot ./internal/fulfilmentwindows -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
if ([string]::IsNullOrWhiteSpace($env:ZAPNA_TEST_DATABASE_URL)) { Pop-Location; throw 'ZAPNA_TEST_DATABASE_URL is required' }
go test -v -tags=integration ./internal/orderroot ./internal/fulfilmentwindows ./internal/db -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
go test -race ./internal/orderroot ./internal/fulfilmentwindows -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check $env:BASE_SHA...$env:HEAD_SHA
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

Expected: all commands exit `0`; last-capacity, rollback, lock-order, tenant, idempotency, and release tests are unskipped; artifacts bind exact SHAs and database identity.

**Pass condition:** no valid P0-P2 and explicit `APPROVE_SLICE_SCOPE`. This does not approve runtime exposure.
