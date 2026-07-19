spec_id: V2-012
title: Phase 1 Supermarket-Direct Razorpay Payments And Narrow Refunds
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review before live money movement
updated_for: single-supermarket Phase 1 pilot
updated_at: 2026-07-19

# V2-012: Phase 1 Supermarket-Direct Razorpay Payments And Narrow Refunds

## Status And Commercial Boundary

The supermarket supplies and owns its Razorpay key ID, key secret, webhook
secret, Razorpay account, settlements, disputes, and refund liability. The
supermarket is the direct merchant and seller.

Zapna uses those store-scoped credentials to create and verify order payments
for that supermarket. Zapna never collects, holds, splits, transfers, settles,
or pays out customer money.

Razorpay is the only prepaid provider in the pilot. Live mode remains blocked
until store credentials, webhook verification, smoke evidence, operational
ownership, rollback, and independent review exist.

Official provider contracts checked 2026-07-19:

- https://razorpay.com/docs/api/orders/create/
- https://razorpay.com/docs/webhooks/validate-test/
- https://razorpay.com/docs/api/refunds/create-normal/

## Phase 1 Scope

- Create one Razorpay Order after one admitted V2-003 `awaiting_payment` order.
- Use only integer paise, `INR`, a unique deterministic receipt, and safe opaque
  notes.
- Verify Checkout signatures and signed webhook raw bodies on the backend.
- Deduplicate callbacks/webhooks and reconcile ambiguous provider calls.
- Mark the Zapna order confirmed only from verified paid evidence.
- Expire unpaid admitted orders after the V2-003 10-minute deadline.
- Execute original-payment refunds only for:
  - accepted customer cancellation before the first `Picked` line;
  - picker-confirmed unavailable line amounts; and
  - all-lines-unavailable remaining balance including delivery fee; and
  - a verified late capture after the order already expired/cancelled.
- Expose safe payment/refund state to customer and operator.
- Ignore COD and pay-at-pickup orders with `payment_not_required`.

## Out Of Scope

- Razorpay Route/linked accounts, split settlement, transfers, payouts,
  settlement accounting, marketplace collection, support purchases, membership,
  subscriptions, tips, wallet, loyalty, stored instruments, PhonePe,
  multi-provider abstraction, customer-selected refund methods, broad returns,
  chargeback automation, or finance close.

## Deep Module Boundary

The `storepayments` module exposes one interface for provider-order creation,
callback/webhook verification, payment reconciliation, and execution of an
allowlisted persisted refund intent.

Only this module reads store-scoped secret references or calls Razorpay. Orders,
apps, operators, and HTTP handlers cannot provide trusted amount, merchant,
credential, paid, or refunded state.

## Dependencies

- ADR-0001: supermarket direct-merchant boundary.
- V2-003: admitted order, frozen amount, expiry, cancellation eligibility, and
  legal payment/refund state.
- V2-004: raw webhook verification, `api_webhook_receipt`, tenant resolution,
  transactions, idempotency, service identity, jobs, request IDs, and error
  envelope.
- V2-026: credential and safe-diagnostics capabilities.
- V2-038: persisted narrow refund intents and amount/reason authority.
- V2-050: `/v1` OpenAPI/generated clients.

## Secrets And Merchant Isolation

- Secret storage is keyed by environment plus persisted supermarket/store ID.
- The backend derives the credential scope from the order; a request cannot
  select a merchant or secret reference.
- Key secret and webhook secret never leave the server.
- Key IDs may reach the owning customer checkout response only when needed by
  Razorpay Checkout.
- Secrets and raw provider payloads are forbidden in logs, audit notes,
  metrics, analytics, fixtures, screenshots, and errors.
- Provider order/payment/refund references are unique within the store's
  Razorpay account scope.

## Data Model

| Record | Purpose |
|---|---|
| `store_payment_provider_config` | Store, provider, encrypted secret references, mode, webhook binding, state, version, and audit facts. |
| `razorpay_payment_attempt` | Store/order, amount paise, currency, deterministic receipt, provider refs, state, verification source, expiry, and version. |
| `refund_obligation` | V2-068-persisted immutable obligation whose reason/line revision and non-overlapping amount are validated by V2-038 policy and remain due independently of provider execution. |
| `razorpay_refund_attempt` | Obligation id, attempt number, amount paise, provider ref, state, outcome fact, and version. |
| `payment_refundable_balance` | Captured, total allocated obligation, completed-refunded, and in-flight-reserved paise under one locked version. |
| `api_webhook_receipt` | Existing V2-004 receipt ledger extended by Razorpay tenant/account mapping; it remains the only webhook receipt, replay, and dead-letter authority. |
| `store_payment_fact_outbox` | Store-scoped committed payment/refund fact awaiting at-least-once application to the V2-068 `orderroot`. |

Payment states:

```text
provider_order_submitted
-> provider_order_created
-> checkout_pending
-> verified_paid

provider_order_submitted
-> provider_order_unknown
-> provider_order_created|verified_failed|manual_review

checkout_pending -> expired
```

Refund states:

```text
obligation: outstanding -> satisfied

attempt:
prepared -> submitted -> succeeded
prepared -> verified_failed
submitted -> unknown -> succeeded|verified_failed|manual_review
```

## API And Webhook Contract

| Method | Route | Purpose |
|---|---|---|
| `POST` | `/v1/customer/orders/{order_id}/payments/razorpay-order` | Create/replay provider order for customer's eligible admitted order. |
| `POST` | `/v1/customer/orders/{order_id}/payments/razorpay-callback` | Verify Checkout proof and record current state. |
| `POST` | `/v1/webhooks/razorpay/{store_webhook_binding}` | Resolve store binding, verify exact raw body, and apply allowlisted event. |
| `GET` | `/v1/customer/orders/{order_id}/payment` | Own safe payment/refund state. |
| `GET` | `/v1/operator/orders/{order_id}/payment` | Outlet-scoped safe diagnostics. |

The private refund command accepts only a trusted immutable V2-038 refund
intent. There is no generic public refund endpoint.

## Existing Webhook And Durable Fact Delivery

- Do not create `razorpay_webhook_event` or another webhook receipt ledger.
  Razorpay ingress verifies the exact raw body and persists its hash, provider
  event ID, safe provider references, signature result, resolved tenant, state,
  and safe error in V2-004 `api_webhook_receipt`.
- Tenant resolution uses only the route's persisted store webhook binding or a
  previously persisted store-scoped payment/refund reference. Body fields,
  headers, bearer tokens, and client-supplied store IDs are not tenant
  authority.
- Raw webhook bodies, customer details, addresses, phone numbers, credentials,
  and full provider payloads are not persisted in the receipt, fact payload,
  logs, errors, traces, metrics, or replay evidence.
- Applying one verified receipt locks its store-scoped payment attempt,
  validates amount/currency/provider references, records the provider outcome,
  and inserts at most one `store_payment_fact_outbox` row in the same Postgres
  transaction.
- The outbox row contains only tenant/store ID, fact type, order/payment/refund
  reference, aggregate version, integer-paise fields required by that fact,
  deterministic idempotency key, availability/attempt timestamps, and a safe
  error code. A unique fact identity prevents two rows for the same aggregate
  outcome.
- Dispatch is at least once. A short claim transaction leases one available
  fact with `FOR UPDATE SKIP LOCKED`, records bounded attempt metadata, and
  commits without changing an order or acknowledging delivery.
- The worker then calls the V2-068 `orderroot` interface. That owner locks the
  V2-004 durable idempotency record `(tenant_id, scope, key)` before the order
  root and commits the order mutation, audit, and successful idempotency result
  together. A replay returns the stored result; a different fingerprint for the
  same key fails.
- Only after the `orderroot` call commits does a separate conditional
  acknowledgement transaction mark the fact delivered. A crash or timeout
  before acknowledgement retries the same fact; stored idempotency makes the
  repeated `orderroot` call return the original result. A failed order
  transaction leaves the fact unacknowledged for bounded retry.
- Provider HTTP calls never run inside the order, payment-attempt, refund
  balance, or fact-application transaction. Ambiguous provider outcomes remain
  persisted as unknown and are reconciled before another provider attempt.
- V2-004 signed receipt ingest and unresolved/dead-letter monitoring stay
  enabled when Razorpay fact application is disabled, so rollback preserves
  evidence and recoverable work.

## Provider Execution Rules

- Provider-order creation requires an existing, unexpired
  `awaiting_payment` order with Razorpay mode.
- Amount comes only from the immutable order total in integer paise; currency is
  `INR`.
- The attempt and unique receipt commit before the provider call.
- A timeout after submission becomes `provider_order_unknown`. It never creates
  a second logical Razorpay Order.
- Callback and webhook may arrive in either order and replay safely.
- Only verified store-scoped signature, order/payment references, amount,
  currency, and Razorpay `captured` payment status (or provider-equivalent
  proof of capture) can commit the captured outcome and enqueue `paid`.
  Authorization alone is insufficient.
- Payment fact application locks the V2-068 `orderroot` and serializes with
  expiry, cancellation, and first-Picked.
- A verified capture arriving after local expiry/cancellation cannot fulfil a
  released order. Applying that capture atomically records captured balance and
  the unique `late_capture_after_closed_order` remaining-balance refund
  obligation.
- Refund amount/reason comes only from the persisted V2-038 intent.
- V2-038 creates non-overlapping obligations under the locked
  `payment_refundable_balance`; total allocated obligation cannot exceed
  captured paise.
- Before refund submission, lock the balance and reserve the obligation amount.
  Completed plus in-flight attempts cannot exceed captured paise.
- Unknown refund keeps its reservation until webhook/query reconciliation proves
  success or failure.
- A verified-failed attempt releases only its execution reservation; the
  immutable obligation remains outstanding. A new numbered attempt for that
  same obligation is allowed only after verified failure and uses the same
  amount. An unknown/manual-review attempt blocks any new attempt.
- Partial unavailable refund equals the frozen unavailable line total.
- Pre-pick cancellation after capture and all-lines-unavailable allocate only
  `captured_paise - total_allocated_obligation_paise`; prior line obligations
  count regardless of execution state, and the remainder includes the frozen
  delivery fee.
- Pre-pick cancellation before capture creates no refund obligation. A later
  verified capture creates only the late-capture obligation for then-unallocated
  captured liability.

Provider outcome resolution in this spec is limited to an already-submitted
Razorpay payment/refund attempt. It is required to prevent duplicate or lost
money movement and is not the forbidden inventory/POS automatic reconciliation
platform.

## Guards

| Guard | Default | Effect |
|---|---|---|
| `payments.razorpay.phase1.enabled` | off | Enables the store-scoped Razorpay surface. |
| `payments.razorpay.order_create.enabled` | off | Enables new provider Orders. |
| `payments.razorpay.callback_verify.enabled` | off | Enables Checkout proof verification. |
| `payments.razorpay.webhook_ingest.enabled` | off | Enables signed webhook storage. |
| `payments.razorpay.webhook_apply.enabled` | off | Enables verified payment/refund facts. |
| `payments.razorpay.narrow_refunds.enabled` | off | Enables allowlisted original-payment refunds. |
| `payments.razorpay.live_mode.enabled` | off | Enables live store credentials after evidence. |

Rollback stops new provider Orders/refunds but preserves signed webhook ingest,
reads, unknown-attempt reconciliation, reserved balances, verified fact
dispatch, and operator recovery.

## Failure Behavior

| Scenario | Required behavior |
|---|---|
| Provider create succeeds but response times out. | Keep one unknown attempt and reconcile by receipt/webhook; do not create another Order. |
| Webhook arrives before callback. | Verify/apply once; callback replays current result. |
| Amount or store/account scope differs. | Move to manual review; emit no paid/refunded fact. |
| Customer cancels before first Picked after one unavailable-line obligation. | Allocate only the remaining unallocated captured liability; the line amount belongs only to its original obligation. |
| Customer cancels before capture. | Close/release with no refund obligation; a later verified capture creates one late-capture obligation. |
| Picker marks one paid line unavailable. | Persist and execute exact line refund; order continues. |
| Every line is unavailable. | Cancel order and refund the remaining captured balance after prior line refunds, including delivery fee. |
| Every line becomes unavailable after earlier line refunds. | Reserve/refund only the remaining captured balance, including delivery fee; never overlap prior line intents. |
| Capture verifies after expiry/cancellation. | Keep order closed, persist the late-capture refund obligation, and refund the remaining captured balance. |
| Refund request times out. | Keep reserved balance and reconcile the same attempt before any retry. |
| Refund attempt is definitively rejected. | Release its execution reservation, keep the obligation outstanding, and permit a new numbered attempt for the same immutable amount. |
| COD/pay-at-pickup order calls Razorpay route. | Return `payment_not_required`. |

## Verification Evidence Required

- Store credential isolation, wrong-store denial, secret redaction, and webhook
  binding tests.
- Integer-paise, INR, unique receipt, amount/currency/account validation tests.
- Callback/webhook signature, duplicate, and out-of-order tests.
- Existing `api_webhook_receipt` reuse tests proving no parallel Razorpay
  ledger, server-owned tenant mapping, raw-payload exclusion, and safe replay.
- Transactional fact insertion, unique fact identity, concurrent dispatch,
  crash-before-ack replay, hash-mismatch rejection, and exact-once order fact
  application tests against Postgres.
- Persisted-before-submit, timeout/unknown, deterministic reconciliation, and
  no-second-Order tests.
- Ten-minute expiry/late-payment race tests.
- Concurrent cross-reason obligation-partition, provider-attempt reservation,
  verified-failure retry, and exact narrow-reason amount tests.
- Pre-pick cancellation, partial unavailable, all unavailable plus delivery fee,
  COD, and pay-at-pickup integration tests.
- Test-mode smoke evidence before any live-mode request.

## Definition Of Done

- Each order uses only its supermarket's Razorpay account and credentials.
- Verified provider facts use at-least-once dispatch and move
  order/payment/refund state exactly once through durable consumer idempotency.
- The four approved refund cases execute against the original payment without
  exceeding captured paise.
- COD/pay-at-pickup bypass Razorpay.
- No Zapna money custody, Route, split settlement, payout, support charge,
  membership, broad returns, or second payment provider is introduced.

## Parallel Worktree Contract

- V2-068/order-root owns cross-domain order transactions, V2-012 owns provider
  execution and verified payment/refund facts, and V2-038 owns refund
  eligibility and obligation policy.
- Their implementation worktrees use disjoint owned files and integrate only
  through committed published facts and shared fixtures.
- No slice imports source, generated output, or fixtures from an unmerged
  worktree. A shared contract change merges independently before consumers use
  it.

## Foundation Usage Evidence

- Owning product/spec slice: V2-012 supermarket-direct Razorpay.
- Foundation owners: V2-004 runtime/idempotency/webhook receipt and jobs,
  V2-026 credential capabilities, V2-050 OpenAPI/generated clients, and V2-001
  release evidence.
- Existing V2-003/V2-038 seams are extended.
- Forbidden/deferred: V2-048, PhonePe, Route, settlement/payout, marketplace
  custody, support payments, wallet, subscriptions, and broad returns.
- New foundation introduced: No.
