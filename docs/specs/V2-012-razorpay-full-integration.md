spec_id: V2-012
title: Phase 1 Razorpay Prepaid Payment Slice
status: Phase 1 reset contract
production_readiness: Not self-approved; requires independent review before live money movement
updated_for: single-supermarket Phase 1 reset
updated_at: 2026-07-04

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
  accounting, automated refunds, reversals, wallets, loyalty, stored
  instruments, multi-provider abstractions, PhonePe, provider dashboards, GST
  invoice automation, and finance close workflows.
- Creating or pricing an order. V2-003 owns order state; catalog/checkout specs
  own price and stock snapshots.
- Trusting client callback data without server verification.

## Dependencies And Foundation

- V2-003: existing order, amount, payment mode, and legal paid transition.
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
| `razorpay_webhook_event` | Provider event id or deterministic event key, raw-body hash, signature status, mapped attempt, processing state, and safe error. |
| `payment_fact_outbox` | Verified fact sent to V2-003 exactly once per terminal provider payment state. |

Allowed attempt states:

```text
not_required
provider_order_pending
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

Provider order create request uses:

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
| `payments.razorpay.live_mode.enabled` | off | Allows live credentials only after pilot evidence. |

Rollback disables new provider orders and callback application but keeps payment
reads, webhook ingest where safe, and operator recovery visibility available.

## State Machine

```text
not_required
provider_order_pending
-> provider_order_created
-> checkout_pending
-> verified_paid
```

Failure states:

```text
failed
expired
manual_review
```

Rules:

- Provider order creation requires an existing V2-003 order with Razorpay
  prepaid mode and matching amount.
- Duplicate create calls return the existing provider order when request
  fingerprint matches.
- Client callback and webhook can arrive in any order; both are idempotent.
- Only a verified backend result can create a `paid` fact for V2-003.
- Amount/currency mismatch moves the attempt to `manual_review`.

## Thought Experiments

| Scenario | Required answer |
|---|---|
| Webhook arrives before client callback. | Webhook verification records the paid fact; later callback is a duplicate replay. |
| Client callback arrives but webhook is delayed. | Callback signature verification can mark paid if amount/order references match; webhook later dedupes. |
| Duplicate callback or webhook. | Existing attempt/fact is returned; no second order paid transition occurs. |
| Manual/cash payment mode is used. | Razorpay routes return `payment_not_required`; V2-003 handles manual state. |
| Razorpay amount differs from Zapna amount. | Attempt becomes `manual_review`; no paid fact is emitted. |
| Payment provider is disabled during incident. | New provider order creation stops; existing attempts remain readable and recoverable. |
| Picker cannot find paid item. | No automated refund is performed by V2-012; operator handles recovery and any refund is future/manual scope. |

## Verification Evidence Required

- OpenAPI contract tests for all routes and webhook status codes.
- Unit tests for receipt generation, amount/currency checks, notes allowlist, and
  state transitions.
- Signature verification tests for Checkout callback and webhook raw body.
- Idempotency tests for provider order create, callback duplicate, webhook
  duplicate, and out-of-order event handling.
- Permission tests for customer/order ownership and operator safe diagnostics.
- Secret redaction tests for logs, audit, metrics, fixtures, and error payloads.
- Staging smoke with Razorpay test mode before any live-mode request.
- Rollback test that disables new provider order creation while preserving reads
  and recovery state.

## Definition Of Done

- Razorpay-only prepaid payment attempts are implemented behind default-off
  payment guards.
- Verified payment facts move V2-003 orders to `paid` exactly once.
- Manual payment orders bypass Razorpay cleanly.
- No Route, settlement, refund automation, wallet, loyalty, multi-provider
  abstraction, or PhonePe active path is introduced.
- Live money movement remains blocked until the pilot has independent approval,
  secret evidence, webhook evidence, smoke evidence, support owner, and rollback
  owner.
