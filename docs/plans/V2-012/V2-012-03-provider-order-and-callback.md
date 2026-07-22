# V2-012 Provider Order And Callback Implementation Plan

> **For agentic workers:** Use `using-git-worktrees`, `executing-plans`, `test-driven-development`, `ponytail:ponytail`, `codebase-design`, `golang-database`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, and `verification-before-completion`.

**Goal:** Implement persist-before-submit provider-order creation and callback verification that converge on one logical payment attempt and emit a verified captured fact without mutating the order directly.

**Bounded scope:** This is handler-independent product behavior. It does not edit shared API/runtime/webhook/generated files, execute refunds, or implement orderroot. It is blocked until the merged V2-068 read/fact contract is available.

**Architecture:** The public service accepts authenticated actor context and order ID only. The merged V2-068 command `orderroot.payment_initiation.authorize` atomically verifies the admitted order, frozen amount, Razorpay mode, and expiry and returns a committed versioned payment-initiation fact. V2-012 then persists intent before provider calls and provider results afterward. It never joins or simulates an orderroot lock. The production orderroot adapter is deferred to Plan 07; this plan uses a deterministic fake as its second adapter.

**Foundation evidence:** V2-003 defines legal payment state/expiry; V2-068 is the only order transaction; V2-004 supplies tenant/idempotency transactions. The V2-003 worktree is currently unmerged and forbidden to import. `catalog.Paise` is not imported as payment authority.

**Owning files:**

- Create `services/core/internal/storepayments/orderroot_port.go`
- Create `services/core/internal/storepayments/payment_service.go`
- Create `services/core/internal/storepayments/payment_order.go`
- Create `services/core/internal/storepayments/payment_callback.go`
- Create `services/core/internal/storepayments/payment_service_test.go`
- Create `services/core/internal/storepayments/payment_order_test.go`
- Create `services/core/internal/storepayments/payment_callback_test.go`
- Create `services/core/internal/storepayments/payment_postgres_integration_test.go`

## Published Service Contract

- `CreateProviderOrder(ctx, actor, orderID, idempotencyKey) -> CheckoutOrderView`
- `VerifyCallback(ctx, actor, orderID, callback, idempotencyKey) -> PaymentView`
- `GetPayment(ctx, actor, orderID) -> PaymentView`

The handler must never supply tenant, store, amount, currency, merchant account, paid amount, refunded amount, eligibility, or order state. `PaymentView` exposes only safe state, amount/currency, expiry, captured/refunded totals, and retry guidance; it omits secrets and raw provider payloads.

`GetPayment` combines the tenant-scoped V2-012 attempt view with merged read-only `orderroot.payment.describe`; V2-068 remains the authority for captured/refundable/refunded totals and order/refund disposition.

## Task 1: Specify The State Machine In Tests

- [ ] Test COD and pay-at-pickup separately; each bypasses Razorpay and returns exact `payment_not_required`.
- [ ] Test only an admitted `awaiting_payment` order inside the V2-003 ten-minute window can create a provider order.
- [ ] Test one logical attempt and one deterministic receipt under concurrent/replayed requests.
- [ ] Test amount, currency, store, provider account, and expiry are copied only from trusted orderroot/config reads.
- [ ] Test authorization does not confirm payment; only verified `captured` does.
- [ ] Test callback replay is stable; conflicting order/signature/amount/account facts enter `manual_review`.
- [ ] Test one Razorpay Order can contain failed, authorized, and later captured payment objects: individual failure/authorization leaves `checkout_pending`, the first exact captured payment binds success, and a second distinct captured payment enters `manual_review`.
- [ ] Test capture after order closure remains one `capture_verified` fact; V2-068 classifies it under lock, creates the exact late-capture obligation, and does not fulfil the closed order.

## Task 2: Persist Before Provider Order Creation

- [ ] Call the merged idempotent `orderroot.payment_initiation.authorize` command outside a V2-012 transaction; require its committed tenant/store/order/version/frozen-amount/Razorpay-mode/expiry result.
- [ ] In transaction A, use `db.WithTenant`, durable idempotency, active provider config, and that committed authorization to insert/reuse `provider_order_submitted`; commit. A crash between authorization and insert is recovered by the deterministic tenant/order command identity.
- [ ] Call `CreateOrder` outside every transaction, then persist `provider_order_created` and `checkout_pending` in transaction B before returning Checkout data.
- [ ] On timeout/reset/429/5xx persist `provider_order_unknown`; never allocate or submit a second logical provider order.
- [ ] Reconcile unknown creation by exact account-scoped receipt lookup. Zero results remain unknown; one exact amount/currency result binds; multiple or mismatched results enter `manual_review`.
- [ ] Complete create-order HTTP idempotency with a resource reference to the payment attempt, not a frozen unknown response. Every replay rehydrates the current safe view, so reconciliation from unknown to created becomes visible without changing the idempotency fingerprint or submitting again.
- [ ] Expiry prevents new creation but never suppresses recovery of a provider outcome that may already exist.

## Task 3: Verify Callback And Capture

- [ ] Verify callback HMAC before trusting callback object IDs.
- [ ] Load the attempt by server-owned order/account scope; call `FetchPayment` outside the transaction.
- [ ] In one tenant transaction lock the attempt; validate provider account, provider order, payment, amount, `INR`, and `captured`.
- [ ] Transition once to `verified_paid` and insert at most one `capture_verified` fact outbox row. Do not update refundable balance or create a late-capture obligation in this transaction.
- [ ] When V2-068 applies the stored fact, require its one orderroot transaction to record its owned captured balance and, if the order is closed, create the unique late-capture obligation atomically instead of fulfilling the order.
- [ ] On ambiguous payment fetch retain canonical `checkout_pending` and schedule reconciliation through the separate lease/error metadata; do not invent an `unknown` payment state. An individual failed payment does not make the provider Order `verified_failed`; permit another payment ID on the same Order. Emit `capture_failed` only under the exact merged V2-003/V2-068 terminal-order contract; mismatches or two captured payment IDs enter manual review.
- [ ] Complete durable HTTP idempotency in the same commit as the final state/outbox result.

Run:

```powershell
Push-Location services/core
go test ./internal/storepayments -run 'Test.*(ProviderOrder|Callback|Capture|LateCapture)' -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
go test ./internal/storepayments -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Required real-database concurrency:

```powershell
if (-not $env:ZAPNA_TEST_DATABASE_URL) { throw 'ZAPNA_TEST_DATABASE_URL is required for V2-012 payment-flow verification' }
Push-Location services/core
go test ./internal/storepayments -run 'Test.*(ConcurrentProviderOrder|CallbackReplay|CaptureCommit)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Expected: provider fake proves each provider call occurs while no DB transaction is open; replay/concurrency creates one order and one captured fact; crash points recover without duplicate provider objects.

## Task 4: Independent Review

- [ ] Ask two independent `gpt-5.6 Luna` reviewers with `xhigh` reasoning: one for orderroot ownership/transaction/idempotency, one for money/callback security/late capture.
- [ ] Fix all valid P0–P2 findings; rerun all verification and reviews to `REVIEW_CLEAN`.
- [ ] Record exact commands, exits, race timelines, and review outcomes under `docs/release/production-readiness/v2-012/evidence/03-payment-flow/`.

**Acceptance criteria:** One provider order per admitted online-payment order; no handler-trusted authority fields; provider HTTP outside transactions; verified capture is the only confirmation; late capture is durably surfaced; idempotency and concurrency evidence pass.

**Dependencies and concurrency:** Requires merged Plans 01–02, the independently reviewed and merged V2-003 `PaymentFact` types/fixtures, and merged V2-068 `orderroot.payment_initiation.authorize` plus fact-application contracts. The current unmerged V2-003 package is forbidden. Plan 04 may begin only its provider-event parsing in parallel; shared facts come from the merged contract.
