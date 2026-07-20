# V2-012 Narrow Refund Execution Implementation Plan

> **For agentic workers:** Use `using-git-worktrees`, `executing-plans`, `test-driven-development`, `ponytail:ponytail`, `codebase-design`, `golang-database`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, and `verification-before-completion`.

**Goal:** Execute exactly the four committed Phase 1 refund obligations with locked balance reservations, persist-before-submit attempts, ambiguity preservation, and verified outcome facts.

**Bounded scope:** No refund policy, caller-supplied reason/amount, public refund route, order mutation, broad returns, settlements, transfer reversals, or generic provider abstraction.

**Architecture:** V2-038 decides eligibility/amount as a pure function and V2-068 persists an immutable `refund_obligation` plus its owned `payment_refundable_balance` in the sole order transaction. V2-012 gets a committed execution view, persists the numbered `prepared` provider attempt, invokes merged idempotent `orderroot.refund_execution.reserve`, commits `submitted`, calls Razorpay outside every transaction, and sends verified pending/success/failure outcomes through the outbox to `orderroot.refund_execution.apply_outcome`. Deterministic execution identity recovers every boundary. V2-012 never locks or mutates the balance row directly.

**Foundation evidence:** V2-038 currently has only an untracked draft and V2-068 has no implementation; both are hard blockers. Their worktree types and fixtures are forbidden until merged. The active reason set is exact and closed.

**Owning files:**

- Create `services/core/migrations/202607210069_v2_012_refund_execution.sql`
- Create `services/core/internal/storepayments/refund_model.go`
- Create `services/core/internal/storepayments/refund_service.go`
- Create `services/core/internal/storepayments/refund_store.go`
- Create `services/core/internal/storepayments/refund_store_postgres.go`
- Create `services/core/internal/storepayments/refund_reconcile.go`
- Create `services/core/internal/storepayments/refund_event.go`
- Create `services/core/internal/storepayments/refund_service_test.go`
- Create `services/core/internal/storepayments/refund_reconcile_test.go`
- Create `services/core/internal/storepayments/refund_event_test.go`
- Create `services/core/internal/storepayments/refund_postgres_integration_test.go`

## Published Refund Contract

Private command:

```text
storepayments.refund.execute(obligation_id, request_id)
```

The command contains no tenant, store, reason, line, amount, currency, payment ID, merchant account, or refunded total. Server-owned lookup supplies all authority.

Exact accepted obligation reasons:

- `customer_cancel_before_first_picked`
- `picker_line_unavailable`
- `all_lines_unavailable`
- `late_capture_after_closed_order`

Refund attempt states are the canonical `prepared`, `submitted`, `unknown`, `succeeded`, `verified_failed`, and `manual_review`. Attempt number starts at 1 and increases only after the previous attempt is `verified_failed`.

## Task 1: Add The Refund Attempt Migration

- [ ] Confirm `202607210069` has no owner collision and sorts after the single canonical merged V2-068 obligation/balance migration; stop if the observed `202607200068`/`202607210068` draft reservation conflict is unresolved.
- [ ] Create `razorpay_refund_attempt` with tenant/store/order, obligation FK, account-scoped payment/refund refs, attempt number, exact amount/currency, provider idempotency key, state, safe outcome code, timestamps, and version.
- [ ] Enforce unique `(tenant_id, obligation_id, attempt_number)`, unique provider refund ref per account, one unresolved attempt per obligation, integer paise, and `INR`.
- [ ] Add `reconcile_available_at`, bounded attempts, lease owner/expiry, last safe error code, and reconcile version; implement conditional claim/finalize/release methods with expired-lease recovery.
- [ ] Add forced RLS and least-privilege grants; no raw provider body, secret, or customer PII columns.
- [ ] Do not create or alter refund policy fields in `refund_obligation`.
- [ ] Make Goose `Down` refuse while any refund-attempt row exists; it must never drop durable money evidence.

## Task 2: Lock Balance And Prepare Once

- [ ] Write failing tests for each exact reason and rejection of every other reason.
- [ ] Have the worker call merged `orderroot.refund_execution.claim_due` for a bounded batch of 50 outstanding obligations. The committed claim carries a stable execution ID and expiring lease but does not reserve money; crash/restart reclaims the same obligation safely.
- [ ] Call merged `orderroot.refund_execution.describe` to obtain a committed versioned view of the obligation and trusted tenant/store/order/account/payment/amount facts without reserving.
- [ ] In a V2-012 tenant transaction insert/reuse attempt 1 as `prepared`, keyed by obligation + attempt number and the deterministic execution ID; commit before requesting a reservation.
- [ ] Call merged `orderroot.refund_execution.reserve` with that execution ID; it locks obligation/balance, revalidates the version/outstanding/non-overlap invariant, commits the reservation, and returns the reservation version. A crash after `prepared` but before reservation replays the same command.
- [ ] Replays reuse the unresolved/processed attempt. A pending/unknown/manual-review attempt blocks every new attempt.
- [ ] Commit before calling Razorpay.

## Task 3: Submit, Finalize, And Reconcile

- [ ] In a short transaction conditionally move `prepared -> submitted` after reservation proof; commit, then submit the identical amount/body/idempotency key outside all transactions. A crash/replay from `submitted` reuses the same request.
- [ ] Submit only the reserved amount to the captured payment using the stable attempt idempotency key, outside all transactions.
- [ ] On verified provider `pending`, persist `submitted -> unknown`, emit one merged `refund_pending` fact, and retain the reservation. On ambiguous transport also persist `submitted -> unknown` and schedule reconciliation, but emit no provider-outcome fact.
- [ ] On processed proof persist `succeeded`, emit one `refund_succeeded` fact, and let V2-068's idempotent outcome command move reserved to completed-refunded and mark the obligation satisfied.
- [ ] On provider pending or ambiguous transport keep the full reservation and same attempt; reconciliation may fetch or replay the same idempotent request.
- [ ] On verified failed proof persist `verified_failed`, emit one `refund_failed` fact, and let V2-068 release only the execution reservation while keeping the obligation outstanding; only the committed orderroot result permits attempt N+1.
- [ ] On mismatch/over-refund/impossible state enter manual review and keep reservation until an operator-reconciled verified outcome.
- [ ] Parse allowlisted refund webhook safe facts in `refund_event.go` and converge them with query reconciliation on the same attempt transition. Unsupported/mismatched events enter no money transition.
- [ ] Test refund webhook/query convergence, two workers, crash before submit, crash after provider success/before finalization, and late duplicate success.

Run:

```powershell
corepack pnpm db:migration:check --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Push-Location services/core
go test ./internal/storepayments -run 'Test.*Refund' -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
go test ./internal/storepayments -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Required real Postgres:

```powershell
if (-not $env:ZAPNA_TEST_DATABASE_URL) { throw 'ZAPNA_TEST_DATABASE_URL is required for V2-012 refund verification' }
Push-Location services/core
go test ./internal/storepayments -run 'Test.*(RefundPostgres|ConcurrentRefund|RefundCrash|RefundRLS)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

## Task 4: Independent Review

- [ ] Ask three independent `gpt-5.6 Luna` reviewers with `xhigh` reasoning: money/non-overlap, obligation/orderroot ownership, and provider ambiguity/idempotency/privacy.
- [ ] Fix all valid P0–P2 findings; repeat tests/reviews to `REVIEW_CLEAN`.
- [ ] Store exact balance timelines, commands, exit codes, provider fixtures, and review outcomes under `docs/release/production-readiness/v2-012/evidence/05-refunds/`.

**Acceptance criteria:** Only committed obligations execute; total allocated/completed/reserved never exceeds capture; unknown retains reservation; verified fail alone permits a new attempt; processed outcome emits one fact; no public refund endpoint exists.

**Dependencies and concurrency:** Blocked until Plans 01–02, Plan 04's shared fact/outbox store, and independently reviewed/merged V2-003 `PaymentFact`, V2-038 policy, and V2-068 `claim_due`/`describe`/`reserve`/`apply_outcome` contracts plus canonical migration merge. V2-012 alone owns provider refund execution/reconciliation worker behavior; V2-038 runtime work may consume E2E evidence but must not register a second worker. It cannot copy the V2-038 draft fixture.
