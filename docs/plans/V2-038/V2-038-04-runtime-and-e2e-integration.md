# V2-038 Cross-Owner Runtime Evidence Plan

> **For agentic workers:** Use `executing-plans`,
> `dispatching-parallel-agents`, `ponytail:ponytail`, `codebase-design`,
> `golang-testing`, `golang-security`, `zapna-with-tenant`,
> `zapna-idempotency-pattern`, `zapna-paise-discipline`,
> `zapna-pii-scrubber-india`, `systematic-debugging`,
> `verification-before-completion`, and `zapna-slice-review-verdict`.

**Goal:** Prove the already merged V2-038 policy, V2-068 orderroot integration,
and V2-012-owned execution/reconciliation worker satisfy the narrow-refund
workflow together.

**Bounded scope:** Evidence and independent review only. V2-012 alone owns
provider execution, reconciliation, polling/worker registration, webhook
mapping, telemetry, and rollback wiring. This plan creates no runtime code,
test fixture, migration, API contract, generated client, scheduler, queue,
outbox, or second worker.

**Owned paths:**

- `docs/release/production-readiness/v2-038/runtime/commands.json`
- `docs/release/production-readiness/v2-038/runtime/e2e-results.md`
- `docs/release/production-readiness/v2-038/runtime/rollback-drill.md`
- `docs/release/production-readiness/v2-038/runtime/review-verdict.md`

## Start Gate

Do not begin until:

- Plan 01 and the V2-068 Plan 02 implementation are merged and independently
  `APPROVE_SLICE_SCOPE`;
- the corrected canonical V2-012 narrow-refund plan is accepted, implemented,
  merged, and independently `APPROVE_SLICE_SCOPE`;
- V2-012 production wiring owns both new submission and same-attempt unknown
  reconciliation. Its `ExecuteOutstandingRefund` must dispatch reconciliation
  when the V2-068 snapshot has `ActiveAttemptNumber`, or its sole poller must
  call `ReconcileUnknownRefund` explicitly;
- V2-003/V2-016 facts and the failed-delivery operator-review owner are merged;
- one canonical V2-068 migration and one canonical V2-012 additive migration
  are recorded without collision.

If any entry is absent, record the exact dependency and stop. Do not implement
the missing behavior here.

## Exact Evidence Matrix

The merged owning tests must expose and pass one named test for each row:

| Required test selector | Required committed result |
| --- | --- |
| `TestRefundE2E_CapturedCancellation` | closed/released order; one remaining-balance obligation; one provider attempt |
| `TestRefundE2E_LateCaptureAfterClose` | pre-capture close has no balance; verified capture atomically creates balance and late-capture obligation; one attempt reaches a verified outcome |
| `TestRefundE2E_OneUnavailableLine` | exact frozen-line obligation; order continues; fee unchanged; one attempt reaches a verified outcome |
| `TestRefundE2E_AllUnavailableAfterLine` | prior line obligation plus terminal remainder including fee; no overlap; each obligation has exactly one verified attempt/outcome |
| `TestRefundE2E_CODAndPayAtPickup` | lifecycle/amount-due effects only; no balance, obligation, attempt, or provider call |
| `TestRefundE2E_CancelVersusFirstPicked` | one legal lifecycle winner; refund only if cancellation wins after capture |
| `TestRefundE2E_TimeoutWithoutWebhook` | same attempt becomes unknown then reconciles; reservation retained until verified outcome |
| `TestRefundE2E_VerifiedFailureRetry` | exact reservation released; next sequential attempt uses identical amount |
| `TestRefundE2E_DuplicateOutcomeAndCrash` | one monotonic outcome fact; replay after idempotency expiry is state-based |
| `TestRefundE2E_FailedDeliveryExcluded` | operator review only; no V2-038 fact/refund/stock restoration |
| `TestRefundE2E_RollbackGuard` | new submission off; signed webhook, fact dispatch, and same-attempt reconciliation remain active |

The V2-068 owner keeps money/transaction assertions in `internal/orderroot`.
The V2-012 owner keeps provider/reconciliation/worker assertions in
`internal/storepayments`. This evidence plan invokes them; it does not add
cross-owner test files.

## Task 1: Freeze reviewed inputs

Record:

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
git rev-parse HEAD
Get-FileHash -Algorithm SHA256 docs/specs/V2-038-post-delivery-returns-and-refunds.md
git status --short
```

Expected: one clean reconciled implementation worktree. Store the exact SHA,
spec hash, migration filenames, and reviewed slice verdict paths in
`commands.json`.

## Task 2: Run fresh end-to-end evidence

```powershell
$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true
if (-not $env:ZAPNA_TEST_DATABASE_URL) {
  throw 'BLOCKED: ZAPNA_TEST_DATABASE_URL is required'
}
Push-Location services/core
go test ./internal/orderroot ./internal/storepayments -run 'TestRefundE2E_' -count=1 -v
go test ./internal/refundintents ./internal/orderroot ./internal/storepayments -count=1
go vet ./internal/refundintents ./internal/orderroot ./internal/storepayments
Pop-Location
corepack pnpm db:migration:check --report json
corepack pnpm api:check-drift --report json --spec V2-038
corepack pnpm repo:spec
corepack pnpm repo:docs
git diff --check
```

Expected: all eleven exact selectors appear and pass; no skipped Postgres test;
repo-wide migration gate, API drift gate, spec/docs gates, and diff check exit
zero. `db:migration:check` is not spec-aware, so the owning Postgres tests must
assert exact refund schema/RLS/FK/immutability details. Record every command,
exit code, pass count, and artifact path in `commands.json`.

Obtain separate fresh Linux/CGO
`go test -race ./internal/orderroot ./internal/storepayments -count=1`
evidence; Windows `CGO_ENABLED=0` is not a substitute.

## Task 3: Run rollback and recovery drill

Run the accepted V2-012 test-mode drill with new submission disabled. Record
only:

- exact command and exit code;
- stable attempt number and bounded outcome (no provider/payment ID);
- proof signed webhook ingest, outcome-fact dispatch, and same-attempt unknown
  reconciliation remain enabled;
- proof no second worker/queue/outbox exists;
- rollback owner and restore command.

Write the scrubbed result to `rollback-drill.md`. Absence of an accepted
V2-012 drill command is `BLOCK_RUNTIME_EVIDENCE`; do not invent one here.

## Task 4: Independent cross-owner review

Dispatch GPT-5.6 Luna at `xhigh` across:

- V2-038 fact/amount/forbidden-scope behavior;
- V2-068 transaction, capture, allocation, reservation, RLS, replay;
- V2-012 provider ambiguity, signed evidence, reconciliation, privacy;
- rollback/observability/operability evidence.

Fix findings only in their owning slice, rerun that slice's verification, merge,
then repeat this plan. Write the final scope verdict to `review-verdict.md`.

## Acceptance Criteria

- [ ] Every matrix selector exists and passes with fresh evidence.
- [ ] No evidence plan file changes product behavior.
- [ ] V2-012 is the only provider worker/reconciler owner.
- [ ] Unknown-without-webhook recovery runs in production wiring.
- [ ] No public refund route, generated client, V2-048 dependency, second
  balance, receipt ledger, request outbox, or automatic failed-delivery refund
  exists.
- [ ] Required verdict is `APPROVE_SLICE_SCOPE`; production readiness remains
  reserved for Plan 05.
