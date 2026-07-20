# V2-012 Webhook, Reconciliation, And Facts Implementation Plan

> **For agentic workers:** Use `using-git-worktrees`, `executing-plans`, `test-driven-development`, `ponytail:ponytail`, `codebase-design`, `golang-database`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, and `verification-before-completion`.

**Goal:** Add deterministic Razorpay event parsing, verified-receipt application decisions, ambiguous payment reconciliation, and crash-safe outbox claim/dispatch/ack behavior.

**Bounded scope:** This plan owns handler-independent `storepayments` behavior. It does not modify V2-004 receipt code, runtime jobs, API routes, OpenAPI, or orderroot. Plan 07 supplies the production receipt and orderroot adapters.

**Architecture:** A Razorpay event decoder consumes only a V2-004-verified exact raw-body envelope. A `ReceiptTransaction` port has a package-local fake here and a V2-004 production adapter later; its production operation must lock receipt + payment attempt, apply one state transition, enqueue at most one fact, and mark the receipt outcome in the same tenant transaction. Fact dispatch uses claim/lease, commits, calls orderroot outside the claim transaction, then conditionally acknowledges.

**Foundation evidence:** `api_webhook_receipt` is the sole V2-004 receipt/replay/dead-letter ledger. Its current store cannot join the payment transaction, so Plan 07 extends that seam rather than creating `razorpay_webhook_event`. `jobs.RunWorkerUnit` executes processors inside a transaction and therefore cannot wrap provider HTTP.

**Owning files:**

- Create `services/core/internal/storepayments/razorpay_event.go`
- Create `services/core/internal/storepayments/receipt_port.go`
- Create `services/core/internal/storepayments/webhook_apply.go`
- Create `services/core/internal/storepayments/reconcile.go`
- Create `services/core/internal/storepayments/facts.go`
- Create `services/core/internal/storepayments/fact_dispatch.go`
- Create `services/core/internal/storepayments/razorpay_event_test.go`
- Create `services/core/internal/storepayments/webhook_apply_test.go`
- Create `services/core/internal/storepayments/reconcile_test.go`
- Create `services/core/internal/storepayments/fact_dispatch_test.go`

## Task 1: Parse Only The Supported Provider Facts

- [ ] Write failing fixtures/tests for payment authorized/captured/failed and duplicate/cross-account events. Refund-specific event convergence belongs to Plan 05.
- [ ] Require V2-004 receipt ID, provider `razorpay`, account scope, server-resolved tenant/store, signature-verified state, raw-body hash, and provider event ID before parsing.
- [ ] Extract only event type, account-scoped object refs, amount paise, currency, order ref, status, capture flag, event time, and safe error class.
- [ ] Reject body/header/store authority, unsupported event types, malformed money, missing account mapping, and event/body object mismatch.
- [ ] Keep raw bytes ephemeral and bounded; never persist or log them in this package.

## Task 2: Converge Callback And Webhook Outcomes

- [ ] Make callback and webhook call one internal `ApplyVerifiedPaymentOutcome` transition function.
- [ ] In a single transaction lock the verified receipt and payment attempt; validate account, order, payment, amount, currency, and state.
- [ ] Insert a stable fact at most once and mark receipt processed; duplicates return the prior outcome without another fact.
- [ ] Preserve provider authorization as non-confirming evidence. Only verified capture produces `capture_verified`.
- [ ] Emit only one `capture_verified` fact. V2-068 alone classifies a closed-order capture and creates the late-capture obligation under its lock.
- [ ] Put mismatches, conflicting duplicate IDs, and impossible regressions into `manual_review`, record a safe code, and emit a bounded alert metric later.

## Task 3: Reconcile Ambiguous Outcomes

- [ ] For unknown order creation, query exact deterministic receipt and bind only one exact account/amount/currency result.
- [ ] For unknown payment, fetch order payments/payment and accept only exact captured proof.
- [ ] Use persisted attempt counters and `available_at`: exponential backoff from 5 seconds capped at 15 minutes, maximum 12 failed reconciliation runs, then `manual_review`.
- [ ] Treat zero-results and authorization/individual-payment-failure states as non-confirming; keep the provider Order available for a later payment ID.
- [ ] Prove provider calls occur after claim commit and before finalization transaction.

## Task 4: Deliver Facts At Least Once

- [ ] Claim due facts with `FOR UPDATE SKIP LOCKED`, a 30-second lease, and a bounded batch of 50; commit immediately.
- [ ] Call `OrderRootPort.ApplyPaymentFact` outside the claim transaction with the stable fact ID as V2-004 durable idempotency key.
- [ ] Acknowledge only if row ID, fact ID, lease owner, and lease version still match.
- [ ] On retryable orderroot failure release with bounded backoff; on stored success replay acknowledge without reapplying the order mutation.
- [ ] Test crash after orderroot commit/before ack, lease expiry, two workers, poison facts, unknown tenants, tenant mismatch, and one fact per provider outcome.

Run:

```powershell
Push-Location services/core
go test ./internal/storepayments -run 'Test.*(Webhook|Reconcile|Fact|Outbox|Lease)' -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
go test ./internal/storepayments -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Real Postgres:

```powershell
if (-not $env:ZAPNA_TEST_DATABASE_URL) { throw 'ZAPNA_TEST_DATABASE_URL is required for V2-012 webhook/outbox verification' }
Push-Location services/core
go test ./internal/storepayments -run 'Test.*(ConcurrentDispatcher|CrashBeforeAck|TenantMismatch)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

## Task 5: Independent Review

- [ ] Ask two independent `gpt-5.6 Luna` reviewers with `xhigh` reasoning: one for signature-to-receipt/tenant authority and one for transaction/idempotency/crash recovery.
- [ ] Fix all valid P0–P2 findings and rerun to `REVIEW_CLEAN`.
- [ ] Save commands, exits, concurrency timelines, duplicate fixtures, and review results under `docs/release/production-readiness/v2-012/evidence/04-webhook-facts/`.

**Acceptance criteria:** Callback and webhook use one outcome decision; the receipt transaction port requires one receipt/payment/fact commit; no raw body or PII persists; all provider calls occur outside transactions; outbox crash replay is harmless; mismatches fail closed. Plan 07 must supply and prove the production atomic V2-004 adapter before runtime merge.

**Dependencies and concurrency:** Razorpay event decoding and provider-order/payment reconciliation require Plans 01–02 and may proceed early. Receipt-to-outbox payloads, fact dispatch, and their fixtures are blocked until the independently reviewed V2-003 `PaymentFact` vocabulary and V2-068 application/idempotency contract merge; they must import that contract rather than recreate it. Plan 05 then builds refund reconciliation on the merged outbox/fact store. Plan 07 supplies shared production adapters and must not duplicate the decisions here.
