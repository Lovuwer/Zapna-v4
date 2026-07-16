spec_id: V2-012
title: Phase 1 Razorpay Prepaid Payment Slice
status: Phase 1 reset contract
delivery_status: PLANNED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_readiness: Not self-approved; requires independent review before live money movement
updated_for: single-supermarket Phase 1 reset
updated_at: 2026-07-13

# V2-012: Phase 1 Razorpay Prepaid Payment Slice

## Status

Razorpay is the only active prepaid provider name for the Phase 1 pilot. This
spec defines a small prepaid path plus compatibility with manual payment mode.

This is not the old full payment-platform contract. Live money movement remains
default-off until credentials, webhook secret, smoke evidence, support owner,
rollback owner, and independent review exist for the pilot store.

Official docs checked on 2026-07-04:

- Razorpay Orders API: https://razorpay.com/docs/api/orders/create/
- Razorpay Orders overview: https://razorpay.com/docs/api/orders/
- Razorpay webhooks: https://razorpay.com/docs/webhooks/
- Razorpay webhook validation/testing: https://razorpay.com/docs/webhooks/validate-test/

## Purpose

Allow a customer to pay a Zapna order through a server-created Razorpay Order,
let the backend verify the payment callback or webhook, and then mark the Zapna
order paid for fulfillment.

## Phase 1 Scope

- Create one Razorpay Order for one Zapna order/payment attempt.
- Send only amount in paise, currency, receipt, and safe opaque notes to
  Razorpay.
- Return checkout details needed by the customer app.
- Verify Razorpay Checkout signature and/or signed webhook on the backend.
- Deduplicate callbacks, webhooks, and retries by provider references and
  idempotency keys.
- Persist payment attempt state and safe Razorpay references.
- Emit a verified payment fact to V2-003 so fulfillment can proceed.
- Support manual payment compatibility by doing nothing when the order is in
  manual/cash mode.

## Out Of Scope

- Route, linked accounts, transfers, split settlement, settlement close, payout
  accounting, refund eligibility/policy, reversals, wallets, loyalty, stored
  instruments, multi-provider abstractions, PhonePe, provider dashboards, GST
  invoice automation, and finance close workflows.
- Creating or pricing an order. V2-003 owns order state; catalog/checkout specs
  own price and stock snapshots.
- Trusting client callback data without server verification.

## Dependencies And Foundation

- V2-003: existing order, amount, payment mode, and legal paid transition.
- V2-038/V2-059: optional accepted grocery refund intents for returns or
  downward substitution adjustments.
- V2-073: optional separately consented Support Zapna charge/refund intent.
- V2-004: webhook raw-body handling, RLS, idempotency, request IDs, error
  envelope, service identities.
- V2-026: operator/support capabilities and secret-access controls.
- V2-050: `/v1` routes and generated clients.
- Payment-owned provider gates and emergency pause controls.
- Secret store: Razorpay key id/key secret and webhook secret by environment.

## Core Data Model

| Record | Purpose |
|---|---|
| `razorpay_payment_attempt` | Zapna order id, amount paise, currency, payment mode, state, receipt, provider order id, provider payment id, verification source, error code, and version. |
| `razorpay_execution_attempt` | Purpose-bound follow-on charge/refund intent id/version, direction, amount paise, currency, provider idempotency/reference, state, last reconciliation fact, and version. |
| `payment_refundable_balance` | Captured payment, captured paise, completed-refunded paise, in-flight reserved refund paise, and locked version shared by all refund purposes for that payment. |
| `razorpay_webhook_event` | Provider event id or deterministic event key, raw-body hash, signature status, mapped attempt, processing state, and safe error. |
| `payment_fact_outbox` | Verified fact sent to V2-003 exactly once per terminal provider payment state. |
| `execution_fact_outbox` | Verified purpose-bound follow-on result returned to V2-038, V2-059, or V2-073 exactly once. |

Allowed attempt states:

```text
not_required
provider_order_pending
provider_order_submitted
provider_order_unknown
provider_order_created
checkout_pending
verified_paid
failed
expired
manual_review
```

All amounts are integer paise. Raw secrets and full raw provider payloads are
never stored in specs, fixtures, logs, analytics, or support notes.

## API And Webhook Contract

| Method | Route | Purpose |
|---|---|---|
| `POST` | `/v1/orders/{order_id}/payments/razorpay-order` | Create or replay a Razorpay Order for an eligible Zapna order. Requires `Idempotency-Key`. |
| `POST` | `/v1/orders/{order_id}/payments/razorpay-callback` | Verify Checkout callback signature and record payment result. |
| `POST` | `/v1/webhooks/razorpay` | Verify Razorpay webhook signature over the exact raw body, store event, and apply legal payment fact. |
| `GET` | `/v1/orders/{order_id}/payments` | Return customer-safe payment state. |
| `GET` | `/v1/operator/orders/{order_id}/payment` | Return operator-safe payment diagnostics. |

## Rich-Commerce Follow-On Execution Boundary

V2-038 may submit an accepted original-method return refund, V2-059 may submit
an accepted downward-substitution adjustment refund, and V2-073 may submit a
separately consented Support Zapna purchase or support-purchase refund. These
are additive, default-off execution purposes, not a generic provider
abstraction:

- V2-038 owns refund eligibility and amount. V2-012 owns the Razorpay refund
  request, provider idempotency/event reconciliation, and verified execution
  fact. Completed plus in-flight refunds are transactionally capped at the
  original captured amount in integer paise.
- V2-059 owns an explicitly accepted substitution and its frozen downward
  adjustment. V2-012 executes only the persisted original-method adjustment
  refund and applies the same captured-minus-refunded balance cap.
- V2-073 owns support product, consent, entitlement, and refund policy. V2-012
  creates a purpose-bound Razorpay order or executes its accepted refund using
  the persisted support purchase, never a grocery order/cart total.
- Separate attempt records, receipts, idempotency scopes, refundable balances,
  and domain guards prevent either purpose from mutating the other or a grocery
  payment.
- Support purchases are one-time or fixed-term purchases only. This contract
  does not add Razorpay mandates, auto-renewal, stored instruments, PhonePe, or
  charitable/tax-deductible representations.

Internal execution contracts are `POST /v1/internal/payments/razorpay/refunds`
and `POST /v1/internal/payments/razorpay/support-purchases`. Both require trusted
service identity, V2-004 idempotency, an immutable owning-domain intent, and
paise/currency validation. The existing signed Razorpay webhook remains the
only provider ingress and dispatches by allowlisted persisted purpose.

Allowed follow-on purposes and amount authorities are:

| Purpose | Direction | Sole amount source |
|---|---|---|
| `return_refund` | refund | Accepted V2-038 refund intent. |
| `substitution_adjustment_refund` | refund | Frozen V2-059 downward-adjustment intent. |
| `support_charge` | charge | Explicitly consented V2-073 support purchase. |
| `support_refund` | refund | Accepted V2-073 support refund intent. |

For every refund, V2-012 locks `payment_refundable_balance` and reserves the
in-flight amount before provider submission. Completed plus in-flight refunds
across every purpose cannot exceed captured paise. An `unknown` attempt keeps
its reservation; only a verified failure releases it.

The Phase 1 grocery-order provider order create request uses:

- `amount`: integer paise from V2-003 order snapshot.
- `currency`: `INR`.
- `receipt`: deterministic Zapna receipt reference.
- `notes`: safe opaque Zapna ids only; no PII, item names, address, phone,
  email, or support notes.

## Roles And Capabilities

| Role | Capabilities |
|---|---|
| Customer | Start prepaid checkout for own eligible order and submit callback proof. |
| Operator | View safe payment status and choose manual recovery path when allowed. |
| Payments service | Create provider order, verify callback/webhook, emit payment facts. |
| Support/owner | Read safe diagnostics only when V2-013/V2-026 grants scope. |
| SRE/security | Manage payment provider gates and secret references; cannot change payment state manually. |

## Payment Guards

| Guard | Default | Effect |
|---|---|---|
| `payments.razorpay.phase1.enabled` | off | Enables Razorpay prepaid route surface. |
| `payments.razorpay.order_create.enabled` | off | Allows provider order creation. |
| `payments.razorpay.callback_verify.enabled` | off | Allows Checkout callback verification. |
| `payments.razorpay.webhook_ingest.enabled` | off | Allows webhook route to persist verified events. |
| `payments.razorpay.webhook_apply.enabled` | off | Allows webhook facts to update attempts/V2-003. |
| `payments.razorpay.follow_on_charges.enabled` | off | Allows accepted purpose-bound V2-073 support charges. |
| `payments.razorpay.refunds.enabled` | off | Allows accepted V2-038/V2-059/V2-073 original-payment refunds. |
| `payments.razorpay.live_mode.enabled` | off | Allows live credentials only after pilot evidence. |

Rollback disables new provider orders and callback application but keeps payment
reads, webhook ingest where safe, operator recovery visibility, unknown-attempt
reconciliation for grocery and follow-on attempts, refund reservations, and
verified-fact dispatch available.

## State Machine

```text
not_required
provider_order_pending
-> provider_order_submitted
-> provider_order_created
-> checkout_pending
-> verified_paid
```

Ambiguous grocery provider-order creation is:

```text
provider_order_submitted
-> provider_order_unknown
-> provider_order_created|failed|manual_review
```

Failure states:

```text
failed
expired
manual_review
```

Purpose-bound follow-on execution states are:

```text
prepared -> submitted -> succeeded
prepared -> verified_failed
submitted -> unknown -> succeeded|verified_failed|manual_review
```

`submitted` means the provider call may have crossed the boundary. A timeout or
ambiguous response becomes `unknown`, never a retryable failure. Provider
reference is unique by provider account, operation, and reference; owning
intent/purpose/version is unique before submission. The reconciliation worker
queries the same attempt and consumes signed webhook facts until it reaches a
verified terminal result. It remains active during rollback. No second logical
execution is created while the first is submitted or unknown.

Rules:

- Provider order creation requires an existing V2-003 order with Razorpay
  prepaid mode and matching amount.
- Before the provider call, the attempt, deterministic receipt, request hash,
  and one-attempt-per-Zapna-order uniqueness commit as
  `provider_order_submitted`. A timeout or ambiguous response moves to
  `provider_order_unknown`; it never authorizes a second provider Order.
- Duplicate create calls return the existing provider order when known, or the
  same safe unknown/reconciliation state when the request fingerprint matches.
- The reconciliation worker uses the deterministic receipt and approved
  provider lookup/webhook evidence to bind the provider Order. If uniqueness
  cannot be proved, the attempt stays blocked/manual-review rather than
  creating another Order. The worker remains active during rollback.
- Client callback and webhook can arrive in any order; both are idempotent.
- Only a verified backend result can create a `paid` fact for V2-003.
- Grocery attempt `failed` is terminal only after verified provider evidence;
  a timeout or absence of evidence remains `provider_order_unknown`.
- Amount/currency mismatch moves the attempt to `manual_review`.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| Webhook arrives before client callback. | Webhook verification records the paid fact; later callback is a duplicate replay. |
| Client callback arrives but webhook is delayed. | Callback signature verification can mark paid if amount/order references match; webhook later dedupes. |
| Duplicate callback or webhook. | Existing attempt/fact is returned; no second order paid transition occurs. |
| Manual/cash payment mode is used. | Razorpay routes return `payment_not_required`; V2-003 handles manual state. |
| Razorpay amount differs from Zapna amount. | Attempt becomes `manual_review`; no paid fact is emitted. |
| Grocery provider Order is accepted but the create response times out. | One attempt becomes `provider_order_unknown`; deterministic-receipt reconciliation resolves or blocks it, and no second provider Order is created. |
| Payment provider is disabled during incident. | New provider order creation stops; existing attempts remain readable and recoverable. |
| Refund request times out after provider acceptance. | Attempt remains `unknown` with refundable balance reserved; webhook/query reconciliation resolves the same provider/idempotency reference before any retry. |
| Support charge times out. | The V2-073 purchase remains payment-pending/unknown; no entitlement or second charge is created until reconciliation verifies a fact. |
| Picker cannot find paid item. | Phase 1 performs no automatic refund. An enabled V2-059 flow may submit only its durable accepted downward-adjustment intent. |

## Verification Evidence Required

- OpenAPI contract tests for all routes and webhook status codes.
- Unit tests for receipt generation, amount/currency checks, notes allowlist, and
  state transitions.
- Signature verification tests for Checkout callback and webhook raw body.
- Idempotency tests for provider order create, callback duplicate, webhook
  duplicate, and out-of-order event handling.
- Grocery provider-order tests for persisted-before-submit, timeout after
  provider acceptance, concurrent different-key create requests,
  deterministic-receipt lookup, unknown-to-terminal reconciliation, and
  rollback worker continuity.
- Follow-on tests for every purpose/amount source, provider-reference and
  owning-intent uniqueness, submitted timeout/unknown reconciliation, webhook
  before/after query, conflicting replay, refundable-balance concurrency, and
  exact-once fact dispatch.
- Permission tests for customer/order ownership and operator safe diagnostics.
- Secret redaction tests for logs, audit, metrics, fixtures, and error payloads.
- Staging smoke with Razorpay test mode before any live-mode request.
- Rollback test that disables new provider order creation while preserving reads
  and recovery state, plus a rollback test proving webhook ingestion,
  unknown-attempt reconciliation, and reserved-refund protection continue.

## Definition Of Done

- Razorpay-only prepaid payment attempts are implemented behind default-off
  payment guards.
- Verified payment facts move V2-003 orders to `paid` exactly once.
- Manual payment orders bypass Razorpay cleanly.
- Enabled follow-on charges/refunds use durable purpose-bound attempts,
  provider reconciliation, and a shared captured-minus-refunded lock without
  changing refund eligibility ownership.
- No Route, settlement, refund-policy ownership, wallet, loyalty, multi-provider
  abstraction, or PhonePe active path is introduced.
- Live money movement remains blocked until the pilot has independent approval,
  secret evidence, webhook evidence, smoke evidence, support owner, and rollback
  owner.
