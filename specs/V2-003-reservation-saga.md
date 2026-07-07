spec_id: V2-003
title: Reservation, Checkout, and Order Saga
contract_status: Local/CI/staging implementation contract repaired; production blocked by named gates
production_enablement_status: Blocked pending inline production gate checklist
source_v2_spec: specs_v2/V2-003-reservation-saga.md
worker_source: blocked_unblock_work/V2-003
generated_at: 2026-06-13

# V2-003: Reservation, Checkout, and Order Saga Resolved Contract

## Contract Metadata

| Field | Value |
|---|---|
| `spec_id` | `V2-003` |
| `title` | Reservation, Checkout, and Order Saga |
| `contract_status` | Local/CI/staging implementation contract repaired; production blocked by named gates |
| `production_enablement_status` | Blocked pending inline production gate checklist |
| `mvp_boundary` | MVP commerce core |
| `implementation_mode` | Local/CI/staging sandbox and production deploy with customer-paid flags disabled |
| `production_mode` | Per-tenant paid traffic only after support, payment, finance/tax, observability, smoke, and rollback gates |
| `owner` | Commerce platform owner |
| `source_of_truth` | Zapna canonical backend Postgres commerce state |
| `payment_default` | Prepaid Razorpay through V2-012 payment port |
| `cod_default` | Disabled |
| `money_unit` | Signed integer paise |
| `quantity_unit` | Integer milliunits for reservation |
| `generated_on` | 2026-06-13 |

## Status

V2-003 is repaired for local, CI, and staging-sandbox implementation behind disabled customer-paid flags. It is not production-ready and must not be used for customer-paid production checkout until every inline production gate and blocked decision in this spec is closed.

Current V2 scope note: V2 current direction is strictly BYO ERP. ERPNext/Frappe/POSNext native connector, ERPNext migrations, Frappe app, and POSNext cashier flows are paused future scope unless a later accepted spec/ADR reopens them. V2-003 remains active for Zapna-canonical checkout and reservation; current order commit uses `native_platform` only.

Implementation may create schemas, services, workers, route handlers, generated-client contracts, fake adapters, and sandbox adapters while all customer-paid production flags remain disabled.

Razorpay test/sandbox credentials are sufficient to start the V2-012 sandbox implementation path for V2-003 payment handoff integration, state-machine tests, checkout signature verification tests, and fake-or-sandbox webhook/refund/reconciliation smoke where configured. Paid checkout remains fake, test, or sandbox only until the validated V2-012 `razorpay_production_evidence_manifest` exists. All live Razorpay money-moving flags remain default-off.

Production paid checkout must not be enabled until the production gate checklist in this spec passes for the target tenant/outlet.

## Owner

Primary owner: Commerce platform owner.

Required reviewers:

- Payments owner for payment handoff, captured-payment facts, refund intent handoff, and Razorpay production gates.
- Inventory/catalog owner for checkout snapshot and reservation target semantics.
- Pricing/tax owner for immutable pricing/tax snapshots.
- Security owner for authorization, RLS, service principals, step-up, and support access.
- SRE owner for worker recovery, alert thresholds, rollback, and runbooks.
- Finance/legal owner for production invoice, credit-note, settlement, and tax gates.

## Summary

V2-003 owns the platform reservation, checkout intent, order creation, order saga, reservation lineage, and captured-payment recovery contract.

The platform must create a durable `checkout_intent`, `commerce_order`, and active reservation evidence before any provider payment order, capture, refund, transfer, or reversal is allowed. Stock reservation is an all-or-nothing atomic conditional decrement against authoritative inventory. Payment is prepaid Razorpay by default through V2-012; COD is rejected. If payment is captured but native platform commit, platform finalization, or outbox publication fails, the system must recover deterministically or enter audited manual reconciliation.

Zapna canonical backend state is the online commerce source of truth. ERP, POS, search, provider dashboard state, and client cache are downstream or external projections.

## Problem

The previous V2-003 readiness state treated same-wave dependencies and OQ-013 as implementation blockers. That prevented implementation even though the saga can be built safely behind disabled flags using local contracts.

The real risks are:

- Charging a customer before a durable platform order exists.
- Reusing reservation worker command keys or shared idempotency-record references after expiry.
- Overselling because stock reservation is not atomic.
- Treating unknown stock as available.
- Treating Razorpay, ERP, search, or mobile state as checkout authority.
- Leaving captured payments without deterministic recovery when platform finalization fails.
- Enabling live paid traffic before support, payment, finance, and smoke gates are ready.

## Goals

- Create checkout intent, commerce order, order lines, saga run, and idempotency record before payment provider work.
- Support prepaid Razorpay handoff through V2-012 only.
- Reject COD and all unsupported payment methods.
- Freeze line, price, tax, MRP, outlet, warehouse, UOM, quantity, and payable snapshots before payment.
- Reserve stock atomically across the whole order.
- Persist reservation attempt lineage with attempt number, replacement reason, source payment attempt, and shared idempotency-record reference hash.
- Re-reserve after post-capture expiry using a new attempt key.
- Recover captured payments with missing native platform commit, platform finalization, or outbox event.
- Define local ports for catalog, inventory, pricing, payment, tax, and a native commit boundary so implementation can start; ERP/POSNext adapters remain future-disabled.
- Keep production enablement gated by explicit operational evidence.

## Non-Goals

- Razorpay provider ledgers, refunds, webhooks, settlements, and provider reconciliation. V2-012 owns those. Split-transfer or route-style fund flows are not part of Phase 1 checkout.
- Catalog master data, listing moderation, and inventory source ingestion. V2-024 owns those.
- Promotion grammar, coupon budgets, platform-funded discounts, and tax computation. V2-039 owns those.
- Legal invoice numbering, invoice PDFs, IRP submission, and GST credit notes. V2-040 owns those.
- Picker, rider, customer, operator, or support UI screens. Consuming specs render V2-003 states.
- COD, wallet, subscriptions, tipping, ONDC, BYO-ERP source-of-record mode, surge, or multi-outlet split orders.
- Treating ERP/POS/search/provider dashboards/client cache as checkout authority.

## Users And Personas

- Customer: creates checkout intents, confirms prepaid checkout, retries safely after network loss, and views deterministic order state.
- Commerce saga worker: advances order steps with tenant-scoped service identity.
- Inventory reservation worker: reserves, releases, expires, replaces, commits, and reconciles holds.
- Payment fact consumer: receives verified facts from V2-012 and advances local payment state.
- Tenant operator: views tenant/outlet saga diagnostics and may request recovery actions.
- Support agent: handles paid-but-stuck orders with support case, capability, step-up, and audited reason.
- SRE: pauses/replays workers and inspects operational metadata without blanket PII or cross-tenant access.

## Assumptions

- `tenant_id` is server-derived from session, order row, trusted connector mapping, or V2-012 server-owned provider mapping. Request body tenant IDs are ignored.
- Postgres owns checkout/order/reservation/saga/idempotency/audit/outbox state.
- All tenant-scoped tables have RLS.
- All money is stored as `BIGINT` paise and serialized as decimal-free strings in JSON.
- Reservation quantities use `qty_milliunits BIGINT`.
- Reservation TTL defaults to 300 seconds unless tenant policy shortens it.
- Unknown, stale, timed-out, blocked, reconciling, search-only, ERP-timeout, or POS-stale stock is unavailable.
- Native pilot mode can commit an internal `native_platform_commit_id`; ERP/POSNext mirrors are future-disabled and downstream only if later reopened.
- OQ-013 blocks production paid traffic, not implementation.

## Source Of Truth And Write Boundaries

Zapna canonical backend Postgres is the source of truth for V2-003 checkout intent, order, reservation, saga, idempotency, audit, manual reconciliation, and outbox state. V2-024 remains the source of truth for catalog/listing/inventory facts outside an active V2-003 reservation, V2-039 remains the source of truth for frozen pricing/tax totals, and V2-012 remains the source of truth for provider payment verification, refunds, and Razorpay provider operations.

Write paths:

- Customer HTTP writes may create checkout intents and confirm owned intents only through V2-003 APIs.
- `order_saga_worker` may write order transitions, reservation attempts, payment-handoff requests, commit attempts, recovery state, audit, and outbox rows through guarded transition functions.
- `reservation_expiry_reaper` may expire active holds and request payment-order cancellation when expiry happens before capture.
- `order_saga_recovery_scan` may replay idempotent saga steps, open manual reconciliation cases, or create refund intents.
- Operators and support may enqueue recovery requests only; they cannot directly mutate payment, stock, provider, ERP, invoice, or outbox state.
- SRE may pause workers or replay DLQ through audited service controls only.

Read paths:

- Customers can read only their own current-tenant checkout intents and order-safe projections.
- Tenant operators can read assigned-outlet diagnostics without raw payment, provider, ERP, or private customer payloads.
- Support can read expanded diagnostics only with a support case, scoped capability, and fresh step-up where PII is exposed.
- SRE can read operational metadata, hashes, state, lag, and error codes without broad PII access.

Every state-changing write must produce a `commerce_order_event` when it changes aggregate state and a `commerce_audit_event` for allow, deny, system, recovery, and support actions. If audit persistence fails, the business transaction fails closed.

## AI Usage

V2-003 has no AI, LLM, RAG, embedding, or model-tool behavior. No AI component may infer checkout authority, stock availability, payment state, recovery eligibility, or support action eligibility for this spec.

## Dependencies And Local Interfaces

Dependencies are contract dependencies, not implementation blockers. Implementation can use the ports below with fakes and later bind them to owning specs.

| Dependency | Local V2-003 interface | Implementation default | Production gate |
|---|---|---|---|
| V2-004 API base | `IdempotencyStoreV1`, error envelope, RLS context, request IDs | Use shared-shape fixture or accepted module | V2-004 accepted before production HTTP exposure |
| V2-024 catalog/inventory | `CatalogCheckoutSnapshotV1`, `InventoryReservationPortV1` | Fake Postgres tables/functions in tests | Canonical listing/inventory evidence per tenant |
| V2-039 pricing | `PricingSnapshotV1`, `PricingFreezePortV1` | Zero-promo or tenant-funded fake | Accepted pricing/tax snapshot and release/commit behavior |
| V2-012 payments | `PaymentHandoffV1`, `PaymentFactV1`, `RefundIntentV1` | Fake or Razorpay test/sandbox mode with sandbox credentials for parity | Validated V2-012 `razorpay_production_evidence_manifest` with live credential refs, live webhook secret refs, settlement/refund evidence, finance approval, support runbook, rollback owner, and smoke IDs |
| V2-002 ERP/bridge | `ErpCommitPortV1` | Native platform commit record | Native adapter path is future-disabled unless reopened by a later accepted spec/ADR |
| V2-040 invoice/tax | `TaxSnapshotReadPortV1`, `OrderAdjustmentEventV1` | Store tax IDs and emit events only | Finance/legal invoice/CN gate where required |
| V2-048 flags | Feature gates listed in this spec | Local static flag provider | Registry and audit before production |
| V2-051 events | Local event schemas listed below | Fixtures in contract tests | Registered schemas before production publish |
| V2-052 retention | Conservative retention defaults | No destructive deletion of money/order evidence | Accepted retention policy before production pruning |

### `CatalogCheckoutSnapshotV1`

Required fields:

- `tenant_id`
- `customer_id`
- `outlet_id`
- `delivery_quote_id`
- `catalog_snapshot_version`
- `snapshot_hash`
- `lines[]`

Each line includes:

- `client_line_id`
- `store_listing_id`
- `inventory_balance_id`
- `warehouse_id`
- `listing_version`
- `store_listing_status`
- `visibility`
- `qty_milliunits`
- `uom_code`
- `quantity_mode`
- `mrp_required`
- `mrp_paise`
- `hsn_code`
- `gst_rate_hint_bps`
- `inventory_state`
- `fresh_until`

Snapshot rejects with stable codes for inactive listing, hidden listing, MRP missing, MRP exceeded, invalid quantity, invalid UOM, unknown stock, stale stock, stale version, and wrong outlet.

### `InventoryReservationPortV1`

Operations:

- `reserve(order_id, reservation_group_id, attempt_no, lines, worker_command_key)`
- `release(reservation_attempt_id, reason, worker_command_key)`
- `expire(reservation_attempt_id, worker_command_key)`
- `replace_after_payment(order_id, replaces_attempt_id, attempt_no, payment_attempt_id, worker_command_key)`
- `commit_to_order(reservation_attempt_id, commit_ref, worker_command_key)`

These reservation port command keys are internal worker/event execution identities. They are not HTTP request fields and do not replace V2-004 `Idempotency-Key` handling through the shared `idempotency_record`.

Reservation must be all-or-nothing. It must use a single transaction or equivalent serializable behavior and must reject unknown stock as unavailable.

### `PricingSnapshotV1`

Required fields:

- `pricing_snapshot_id`
- `tax_snapshot_id`
- `quote_hash`
- `currency = INR`
- `payable_total_paise`
- `line_total_paise`
- `taxable_paise`
- `tax_paise`
- `discount_paise`
- `mrp_projection_paise`
- `promotion_application_ids`
- `snapshot_expires_at`

V2-003 persists identifiers and totals. It does not recompute price, tax, discounts, or promotion effects.

### `PaymentHandoffV1`

Required request:

- `commerce_order_id`
- `payment_intent_id`
- `amount_paise`
- `currency = INR`
- `receipt`
- `notes`
- `environment`

Rules:

- The request may be sent only after order creation and active reservation.
- `receipt` must be deterministic and short enough for provider order constraints.
- `notes` contain opaque Zapna identifiers only and no PII.

Required response:

- `payment_intent_id`
- `provider_order_id`
- `key_id`
- `amount_paise`
- `currency`
- `expires_at`

### `PaymentOrderCancelRequestV1`

Only V2-003 may produce this request, and only V2-012 may execute provider cancellation or expiry verification.

Required fields:

- `commerce_order_id`
- `payment_attempt_id`
- `provider_order_id`
- `amount_paise`
- `currency`
- `reason_code = reservation_expired_before_capture`
- `source_state`
- `worker_command_key = order_saga:<saga_id>:payment_order_cancel:<payment_attempt_id>`
- `requested_at`

Rules:

- V2-003 creates this request when the active reservation expires after provider order creation but before verified capture.
- The customer API must stop returning payment instructions as soon as the order enters `payment_order_cancel_pending`.
- V2-003 does not directly call Razorpay. V2-012 must return a verified failed/expired/cancelled fact, a verified captured fact, or an unavailable-provider result.
- A verified captured fact after cancellation is requested moves the order to the captured-payment recovery path; it is never ignored.

### `PaymentFactV1`

Only V2-012 may produce this fact after server-side provider verification.

Fields:

- `commerce_order_id`
- `payment_attempt_id`
- `provider_order_id`
- `provider_payment_id`
- `amount_paise`
- `currency`
- `payment_state`: `authorized`, `captured`, `failed`, `refunded`
- `verified_source`: `checkout_signature`, `webhook`, `provider_fetch`, `reconciliation`
- `provider_event_id`
- `captured_at`

Client callback data alone is not accepted by V2-003.

### `RefundIntentV1`

Required for stock lost after captured payment:

- `refund_intent_key = order:<order_id>:stock_lost_after_payment:refund`
- `commerce_order_id`
- `payment_attempt_id`
- `amount_paise`
- `currency`
- `reason_code = stock_lost_after_payment`
- `source_state = refund_required_stock_lost_after_payment`

V2-012 executes and reconciles the refund.

### `ErpCommitPortV1`

Fields:

- `commerce_order_id`
- `reservation_attempt_id`
- `worker_command_key = order_saga:<saga_id>:erp_commit:attempt:<attempt_no>`
- `commit_mode`: current allowed value is `native_platform`; legacy/future-disabled values `erpnext`, `posnext`, and `adapter` may appear only in old fixtures/migration evidence and must reject for new current traffic unless a later accepted spec/ADR reopens them.

Native mode writes `native_platform_commit_id` and may emit downstream mirror events. ERPNext/POSNext/adapter commit modes are legacy/future-disabled in the current BYO ERP direction. If a future accepted spec/ADR reopens them, ERP unknown state maps to retry/manual reconciliation, not fulfillment.

## User Journeys

### Customer Prepaid Checkout

1. Customer creates checkout intent with cart, outlet, delivery quote, and the `Idempotency-Key` header.
2. Server loads catalog snapshot, pricing snapshot, tax snapshot, and stock eligibility.
3. Server stores `checkout_intent` in `intent_priced`.
4. Customer confirms with same expected snapshot and `payment_method.type = razorpay_prepaid`.
5. Confirm transaction creates `commerce_order`, `commerce_order_line`, `order_saga_run`, and `idempotency_record`.
6. Saga reserves stock atomically.
7. Saga enters `payment_order_pending`, creates payment order through `PaymentHandoffV1`, then moves to `payment_pending`.
8. V2-012 verifies payment and emits `PaymentFactV1`.
9. Saga commits native platform order state, finalizes platform state, and emits `order.confirmed_for_fulfillment.v1`.

### Network Loss After Confirm

1. Confirm transaction commits local order and saga.
2. Client connection drops.
3. Client retries with same `Idempotency-Key`.
4. API returns stored final response or `202 ORDER_CONFIRM_IN_PROGRESS`.
5. No duplicate order, reservation, provider order, or payment attempt is created.

### Captured Payment With Missing Platform Finalization

1. V2-012 records captured payment.
2. Worker crashes before `confirmed_for_fulfillment` or confirmation outbox insertion.
3. `order_saga_recovery_scan` reloads by trusted payment/order mapping.
4. If native platform commit exists, recovery finalizes platform/outbox idempotently.
5. If commit is absent, recovery resumes commit or creates refund intent according to guards.
6. If no order maps to provider payment, `payment_orphan_case` opens and fulfillment is blocked.

## Functional Requirements

### Checkout Intent And Order Creation

- FR-001: `POST /v1/customer/checkout/intents` creates or refreshes `checkout_intent`; it never calls Razorpay.
- FR-002: Checkout intent pins catalog, pricing, tax, delivery, outlet, MRP, UOM, and quantity snapshots.
- FR-003: Confirm creates `commerce_order`, lines, saga run, and idempotency record in one transaction.
- FR-004: No provider order, authorization, charge, capture, transfer, or refund begins until `commerce_order.id` exists.
- FR-005: Confirm rejects expired, converted, tenant-mismatched, customer-mismatched, stale, invalid, ineligible, inactive, MRP-invalid, or store-closed intents.
- FR-006: Confirm rejects `payment_method.type` other than `razorpay_prepaid`.
- FR-007: Confirm returns `202` after durable local state if async work continues.

### Atomic Stock Reservation

- FR-008: Reservation executes in one transaction across all required lines.
- FR-009: Lines lock in deterministic order: tenant, outlet, warehouse, listing, UOM, order line.
- FR-010: Conditional update must prove available quantity before decrementing.
- FR-011: Any failed line rolls back the whole reservation.
- FR-012: Unknown/stale/timed-out stock returns unavailable, not available.
- FR-013: Reservation inserts attempt, lines, stock movement ledger, order event, and audit before commit.
- FR-014: Search, ERP stock snapshot, POS cache, provider dashboard, and client cache cannot authorize reservation.

Required conditional shape:

```sql
UPDATE inventory_balance
SET available_qty_milliunits = available_qty_milliunits - :qty_milliunits,
    reserved_qty_milliunits = reserved_qty_milliunits + :qty_milliunits,
    version = version + 1,
    updated_at = clock_timestamp()
WHERE tenant_id = :tenant_id
  AND outlet_id = :outlet_id
  AND warehouse_id = :warehouse_id
  AND store_listing_id = :store_listing_id
  AND uom_code = :uom_code
  AND inventory_state = 'available'
  AND available_qty_milliunits >= :qty_milliunits
RETURNING version, available_qty_milliunits, reserved_qty_milliunits;
```

### Reservation Attempt Lineage

- FR-015: Every order has one `reservation_group_id`.
- FR-016: Attempt numbers start at 1 and never repeat.
- FR-017: Current active attempt is the highest active, non-superseded attempt.
- FR-018: Replacement attempt links `replaces_attempt_id`, `superseded_by_attempt_id`, `replacement_reason`, and `source_payment_attempt_id` when payment has been captured.
- FR-019: Expired/released attempts remain immutable except supersession and reconciliation annotations.
- FR-020: Replaying an attempt key returns the original attempt result.

### Re-Reserve After Expiry

- FR-021: Pre-payment expiry before provider order creation moves order to `reservation_expired_before_payment`; no charge may start.
- FR-022: Post-capture expiry creates a new attempt key: `order_saga:<saga_id>:reserve_stock:attempt:<attempt_no>`.
- FR-023: Re-reserve uses original order line snapshots; it does not reprice, substitute, resize, or drop lines.
- FR-024: Re-reserve success proceeds to commit with new attempt.
- FR-025: Re-reserve insufficient stock moves to `refund_required_stock_lost_after_payment` and creates `RefundIntentV1`.
- FR-026: Re-reserve unknown moves to `stock_validation_unknown_after_payment`, retries boundedly, blocks fulfillment, and pages if unresolved after 5 minutes.
- FR-026A: If a provider payment order exists and the active reservation expires before verified capture, V2-003 moves to `payment_order_cancel_pending`, emits `PaymentOrderCancelRequestV1`, releases stock, stops returning payment instructions, and waits for V2-012 cancellation/expiry/capture proof.
- FR-026B: A late verified captured fact after `payment_order_cancel_pending` moves to `payment_captured` and immediately runs re-reserve/refund recovery; a verified failed/expired/cancelled fact moves to `reservation_expired_before_payment`; unavailable provider proof escalates to manual reconciliation after 2 minutes.

### Payment Handoff And Capture Facts

- FR-027: V2-003 calls only `PaymentHandoffV1`; V2-012 owns provider APIs.
- FR-028: Payment handoff amount equals frozen `payable_total_paise`.
- FR-029: V2-003 consumes only `PaymentFactV1` from V2-012.
- FR-030: Client-provided provider fields cannot directly advance order state.
- FR-031: A captured fact whose amount/currency/order mapping does not match local frozen state opens P0 reconciliation and blocks fulfillment.
- FR-032: Payment captured after local order rejection creates refund-required state through V2-012.
- FR-032A: Payment handoff may be invoked only from `payment_order_pending`, after `stock_reserved` and active reservation proof are persisted.

### Native Commit And Platform Finalization

- FR-033: Commit begins only after payment captured and active reservation selected.
- FR-034: Commit worker command key includes reservation attempt number and is internal to saga/adapter execution.
- FR-035: Native pilot mode records `native_platform_commit_id`; ERPNext/POSNext/adapter references are legacy/future-disabled unless reopened by a later accepted spec/ADR.
- FR-036: Platform finalization is an update to existing `commerce_order`, never first order insertion.
- FR-037: Finalization atomically updates order, inserts aggregate event, inserts outbox, and updates saga run.
- FR-038: Confirmation outbox `event_id` is deterministic: `order:<order_id>:confirmed_for_fulfillment:v1`.
- FR-039: If finalization fails after commit, recovery reruns finalization idempotently and does not refund unless finalization remains impossible after review.
- FR-039A: `commit_retryable` is a bounded recovery state, not a terminal or fulfillment-eligible state. It retries at most 5 times or 10 minutes, whichever comes first, then opens manual reconciliation unless a verified idempotent commit reference is found.

### Post-Payment Mutation Boundary

- FR-040: Post-payment item, quantity, price, tax, refund, inventory, invoice, delivery, substitution, return, or RTO change enters through `order_adjustment_event`.
- FR-041: V2-003 owns envelope and ordering key; downstream specs own policies.
- FR-042: Terminal closure requires all adjustment events processed or reconciled.
- FR-043: Downstream specs may add their own tables only if they also write `order_adjustment_event`.

## Non-Functional Requirements

- Checkout intent create p95 <= 700 ms excluding dependent provider calls.
- Confirm returns `202` within 900 ms after local order/saga commit.
- Reservation p95 <= 250 ms for carts up to 80 lines under seeded pilot inventory.
- Prevent oversell under 100 concurrent confirmations for final unit and final 0.250 kg.
- Saga resumes after worker crash within 75 seconds under scheduler health.
- Captured payment without platform finalization detected within 60 seconds and P0 if unresolved after 2 minutes.
- All mutation responses include request ID, V2-004 idempotency replay metadata, order ID when available, and stable error code; response bodies do not echo raw idempotency keys.
- Cross-tenant existence must not leak.

## Domain Invariants

- Customer cannot be charged unless durable order exists and active reservation covers required lines.
- Unknown stock is unavailable.
- Reservation is all-or-nothing before payment.
- Money is integer paise; quantities are integer milliunits.
- Packaged SKU checkout fails if selling price exceeds MRP or required MRP is missing.
- Order line snapshots are immutable except through `order_adjustment_event`.
- Fulfillment cannot start from `stock_validation_unknown_after_payment`, `refund_required_stock_lost_after_payment`, `platform_finalization_pending`, or `manual_reconciliation_required`.
- Terminal close reconciles payment, reservation/stock, native platform commit, invoice/CN state where applicable, adjustment events, and outbox.

## Data Model

### `checkout_intent`

Fields: `id`, `tenant_id`, `customer_id`, `outlet_id`, `delivery_quote_id`, `state`, `cart_hash`, `pricing_snapshot_id`, `tax_snapshot_id`, `catalog_snapshot_version`, `payable_total_paise`, `expires_at`, `converted_order_id`, `created_at`, `updated_at`.

Constraints: non-negative payable, one active intent per customer/cart hash, RLS by tenant, converted order immutable.

### `checkout_intent_line`

Fields: `id`, `checkout_intent_id`, `tenant_id`, `line_no`, `store_listing_id`, `inventory_balance_id`, `warehouse_id`, `sku_snapshot`, `qty_milliunits`, `uom_code`, `unit_selling_price_paise`, `mrp_paise`, `taxable_paise`, `tax_paise`, `discount_paise`, `line_total_paise`.

Constraints: positive quantity, non-negative money, MRP cap, unique line number.

### `commerce_order`

Fields: `id`, `tenant_id`, `customer_id`, `outlet_id`, `checkout_intent_id`, `state`, `state_version`, `reservation_group_id`, `payment_attempt_id`, `payment_state`, `payment_intent_id`, `native_platform_commit_id`, `erp_sales_order_id`, `payable_total_paise`, `captured_total_paise`, `refunded_total_paise`, `currency`, `confirmed_for_fulfillment_at`, `manual_reconciliation_reason`, `created_at`, `updated_at`.

Constraints: unique checkout intent, valid state transition function, non-negative money, RLS.

### `commerce_order_line`

Fields mirror frozen intent line plus `order_id`, `line_state`, `reservation_required`, `inventory_balance_id`, `line_snapshot_hash`.

Line states: `awaiting_reservation`, `reserved`, `committed`, `released_before_payment`, `refund_required`, `adjusted`, `closed`.

### `stock_reservation_group`

Fields: `id`, `tenant_id`, `order_id`, `state`, `current_attempt_no`, `created_at`, `updated_at`.

States: `group_open`, `group_committed`, `group_released`, `group_failed_reconcile`.

### `stock_reservation_attempt`

Fields: `id`, `tenant_id`, `reservation_group_id`, `order_id`, `attempt_no`, `state`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `replaces_attempt_id`, `superseded_by_attempt_id`, `replacement_reason`, `created_after_payment`, `source_payment_attempt_id`, `expires_at`, `activated_at`, `committed_at`, `released_at`, `expired_at`, `failure_code`, `shortfall`, `created_at`, `updated_at`.

Constraints: unique attempt number per group, source payment required when `created_after_payment = true`. `idempotency_record_scope` and `idempotency_record_ref_hash` are non-authoritative lineage to the shared V2-004 `idempotency_record`; HTTP replay, request hash, and stored response ownership stay in V2-004.

### `stock_reservation_line`

Fields: `id`, `tenant_id`, `reservation_attempt_id`, `order_line_id`, `inventory_balance_id`, `outlet_id`, `warehouse_id`, `store_listing_id`, `uom_code`, `qty_milliunits`, `balance_version_before`, `balance_version_after`.

### `stock_movement_ledger`

Append-only fields: `id`, `tenant_id`, `order_id`, `reservation_attempt_id`, `inventory_balance_id`, `movement_type`, `qty_delta_milliunits`, `worker_event_key_hash`, `created_at`.

Movement types: `reserve`, `release`, `expire_release`, `commit_to_order`, `recovery_correction`.

### `order_saga_run`

Fields: `id`, `tenant_id`, `order_id`, `state`, `status`, `context_schema_version`, `context`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `retry_count`, `next_attempt_at`, `claimed_by`, `claimed_at`, `claim_expires_at`, `created_at`, `updated_at`, `completed_at`.

Saga starts deduplicate through the shared V2-004 `idempotency_record`. The saga run stores only scope plus a hash reference for support lineage and must not own HTTP replay response storage.

### `order_saga_step_log`

Append-only fields: `id`, `tenant_id`, `saga_run_id`, `order_id`, `step_name`, `direction`, `attempt_no`, `status`, `worker_command_key_hash`, `payload_hash`, `error_code`, `error_message_safe`, `started_at`, `completed_at`, `worker_id`.

`worker_command_key_hash` is a non-HTTP worker/event identity for retry-safe saga execution. It is not a substitute for V2-004 HTTP idempotency authority.

### `commerce_order_event`

Append-only fields: `id`, `tenant_id`, `order_id`, `event_type`, `schema_version`, `state_from`, `state_to`, `actor_kind`, `actor_id`, `idempotency_key_hash`, `payload`, `occurred_at`.

Allowed `event_type` values are defined inline in the V2-003 Event Registry below. Rows are append-only; correction requires a new event with `correction_of_event_id` in payload.

### `commerce_outbox`

Fields: `id`, `tenant_id`, `aggregate_type`, `aggregate_id`, `event_id`, `event_type`, `schema_version`, `payload`, `status`, `attempt_count`, `next_attempt_at`, `published_at`, `created_at`.

Unique key: `(tenant_id, event_id)`.

### `commerce_audit_event`

Append-only fields: `id`, `tenant_id`, `actor_kind`, `actor_id_hash`, `actor_capability`, `subject_type`, `subject_id`, `order_id`, `checkout_intent_id`, `reservation_attempt_id`, `action`, `decision`, `deny_code`, `reason_code`, `support_case_id`, `step_up_token_id_hash`, `request_id`, `trace_id`, `idempotency_key_hash`, `payload_schema_version`, `payload`, `occurred_at`, `retention_until`.

Allowed `decision` values: `allow`, `deny`, `system`, `recovery`, `support_note`.

Payload for allow events contains safe identifiers, state before/after, capability, and reason code. Payload for deny events contains safe identifiers, requested action, denied capability, deny code, and whether cross-tenant existence was masked. It must not contain raw cart names, address text, phone numbers, raw provider payloads, raw ERP payloads, bearer tokens, OTPs, payment instruments, or support-note free text.

Append-only guarantee:

- No update or delete is allowed before `retention_until`.
- Corrections are new audit rows with `correction_of_audit_event_id`.
- Audit insert participates in the same transaction as the business mutation where possible.
- If audit insert fails, the state-changing transaction aborts and idempotency replay returns the stored failure envelope.

Retention:

- Money, order, reservation, refund, manual reconciliation, and permission-deny audit rows retain at least 7 years or the accepted V2-052 legal/tax retention, whichever is longer.
- Non-money sampled customer view audit rows retain at least 180 days.
- No destructive audit pruning may run until V2-052 production retention evidence is accepted.

### `payment_order_lifecycle`

Fields: `id`, `tenant_id`, `order_id`, `payment_attempt_id`, `provider_order_id`, `state`, `amount_paise`, `currency`, `expires_at`, `cancel_requested_at`, `cancel_request_idempotency_key_hash`, `cancel_verified_at`, `late_fact_received_at`, `created_at`, `updated_at`.

States: `provider_order_requested`, `provider_order_active`, `cancel_requested`, `cancel_verified_no_capture`, `late_captured_fact_received`, `manual_reconciliation_required`.

### `manual_reconciliation_case`

Fields: `id`, `tenant_id`, `order_id`, `case_type`, `severity`, `status`, `opened_reason_code`, `owner_team`, `support_case_id`, `evidence_refs`, `customer_safe_summary`, `internal_notes_hash`, `required_next_action`, `refund_amount_paise`, `second_approver_user_id`, `resolution_code`, `resolved_by_user_id`, `resolved_at`, `created_at`, `updated_at`.

Statuses: `open`, `investigating`, `awaiting_second_approval`, `awaiting_provider_evidence`, `awaiting_inventory_evidence`, `ready_to_close`, `closed_confirmed`, `closed_refunded`, `closed_no_customer_risk`.

Close criteria: a case may close only when payment state, reservation/stock ledger, order state, outbox state, refund or invoice/CN obligation, and customer notification obligation are reconciled and linked in `evidence_refs`.

### Shared V2-004 `idempotency_record`

Fields: `tenant_id`, `scope`, `key`, `request_hash`, `response_status`, `response_body`, `state`, `resource_type`, `resource_id`, `locked_until`, `expires_at`, `created_at`, `updated_at`.

Primary key: `(tenant_id, scope, key)`. Hash mismatch returns `409 IDEMPOTENCY_KEY_REUSE`. This is the shared V2-004 table, not a V2-003-specific replay table.

### `payment_orphan_case`

Fields: `id`, `tenant_id`, `provider`, `provider_account_id`, `provider_order_id`, `provider_payment_id`, `amount_paise`, `currency`, `raw_event_hash`, `status`, `opened_at`, `resolved_at`, `resolution`.

Insert opens P0.

### `order_adjustment_event`

Fields: `id`, `tenant_id`, `order_id`, `source_spec_id`, `source_event_type`, `idempotency_key_hash`, `adjustment_kind`, `line_deltas`, `money_delta_paise`, `tax_delta_paise`, `refund_intent_id`, `inventory_movement_ids`, `invoice_action`, `customer_notification_required`, `audit_reason`, `state`, `created_at`, `applied_at`.

Kinds: `substitution`, `line_removed`, `partial_fulfillment`, `customer_cancel`, `operator_cancel`, `return`, `rto`, `price_correction`, `tax_correction`.

## V2-003 Event Registry

All V2-003 events use `schema_version = 1`, `tenant_id`, `event_id`, `occurred_at`, `producer = v2-003-commerce-saga`, and a payload containing only safe IDs, hashes, enum codes, paise, milliunits, and timestamps. Payloads never include raw provider payloads, raw ERP payloads, payment instruments, address text, phone numbers, bearer tokens, OTPs, or support-note free text.

| Event type | Producer | Required consumers | Payload fields | Error/retry behavior |
|---|---|---|---|---|
| `checkout.intent_priced.v1` | checkout intent API | analytics, support diagnostics | `checkout_intent_id`, `customer_id_hash`, `outlet_id`, `cart_hash`, `pricing_snapshot_id`, `tax_snapshot_id`, `payable_total_paise`, `expires_at` | Outbox retry; failure does not start payment |
| `order.created_before_payment.v1` | confirm transaction | saga runner, analytics, support diagnostics | `order_id`, `checkout_intent_id`, `reservation_group_id`, `state_to`, `payable_total_paise`, `idempotency_key_hash` | Transaction aborts if aggregate event insert fails |
| `reservation.attempt_created.v1` | reservation step | inventory reconciliation, support diagnostics | `order_id`, `reservation_group_id`, `reservation_attempt_id`, `attempt_no`, `attempt_kind`, `expires_at` | Reservation transaction aborts if insert fails |
| `reservation.attempt_active.v1` | reservation step | inventory reconciliation, analytics | `order_id`, `reservation_attempt_id`, `attempt_no`, `line_count`, `total_qty_milliunits`, `ttl_remaining_seconds` | Reservation transaction aborts if insert fails |
| `reservation.attempt_failed.v1` | reservation step | analytics, support diagnostics | `order_id`, `reservation_attempt_id`, `attempt_no`, `reason_code`, `shortfall` | No payment handoff allowed |
| `reservation.attempt_released.v1` | reaper or recovery | inventory reconciliation | `order_id`, `reservation_attempt_id`, `release_reason`, `movement_ledger_ids` | Retry until release ledger and event align |
| `reservation.attempt_expired.v1` | reaper | saga runner, support diagnostics | `order_id`, `reservation_attempt_id`, `expired_at`, `payment_attempt_id`, `provider_order_id` | Enqueue cancel or re-reserve according to payment state |
| `payment.order_requested.v1` | saga runner | V2-012 adapter, analytics | `order_id`, `payment_attempt_id`, `provider_order_id`, `amount_paise`, `expires_at`, `reservation_attempt_id` | Retry idempotently; no duplicate provider order |
| `payment.order_cancel_requested.v1` | reaper or saga runner | V2-012 adapter, support diagnostics | `order_id`, `payment_attempt_id`, `provider_order_id`, `reason_code`, `idempotency_key_hash` | P0 if no V2-012 proof after 2 minutes |
| `payment.fact_observed.v1` | payment fact consumer | saga runner, support diagnostics | `order_id`, `payment_attempt_id`, `provider_order_id`, `payment_state`, `verified_source`, `amount_paise`, `captured_at` | Reject mismatched fact and open P0 reconciliation |
| `order.commit_requested.v1` | saga runner | native commit adapter, support diagnostics | `order_id`, `reservation_attempt_id`, `commit_mode`, `attempt_no`, `idempotency_key_hash` | Retry boundedly; never fulfillment-eligible |
| `order.commit_retryable.v1` | saga runner | SRE dashboard, support diagnostics | `order_id`, `saga_run_id`, `retry_count`, `next_attempt_at`, `error_code` | Alert if retry window exceeds thresholds |
| `order.committed.v1` | commit step | fulfillment, invoice/tax bridge, analytics | `order_id`, `reservation_attempt_id`, `commit_mode`, `commit_ref`, `committed_at` | Finalization must run idempotently after insert |
| `order.finalization_pending.v1` | finalization step | recovery scan, support diagnostics | `order_id`, `state_from`, `outbox_event_id`, `reason_code` | Recovery scan replays within 60 seconds |
| `order.confirmed_for_fulfillment.v1` | finalization step | fulfillment, notification, invoice/tax bridge, analytics | `order_id`, `reservation_attempt_id`, `payment_attempt_id`, `payable_total_paise`, `confirmed_for_fulfillment_at` | Deterministic `event_id = order:<order_id>:confirmed_for_fulfillment:v1`; DLQ pages |
| `order.refund_required.v1` | recovery step | V2-012 refund adapter, support diagnostics | `order_id`, `payment_attempt_id`, `amount_paise`, `reason_code`, `source_state` | Refund intent creation retried; fulfillment blocked |
| `order.manual_reconciliation_required.v1` | saga runner or recovery scan | support, SRE, finance/legal where money | `order_id`, `case_id`, `case_type`, `severity`, `reason_code`, `required_next_action` | P0/P1 according to case type until closed |
| `payment.orphan_case_opened.v1` | payment fact consumer | support, SRE, V2-012 reconciliation | `case_id`, `provider_order_id_hash`, `provider_payment_id_hash`, `amount_paise`, `currency` | P0; no fulfillment path |
| `order.adjustment_event_recorded.v1` | adjustment API/consumer | downstream specs, support diagnostics | `order_id`, `adjustment_event_id`, `adjustment_kind`, `money_delta_paise`, `state` | Ordered by `order_id`; retry through outbox |
| `order.recovery_requested.v1` | operator/support API | saga runner, support diagnostics | `order_id`, `requested_action`, `support_case_id`, `actor_kind`, `reason_code` | Queued only; direct mutation forbidden |

## API Contract

All endpoints use the V2-004 error envelope and require tenant-scoped authorization. Mutations require `Idempotency-Key`.

Generated clients must be produced from an OpenAPI document that includes the fragments below. Unknown enum values must decode to a typed `unknown` branch and preserve the raw string for forward compatibility; generated clients must not silently coerce money or quantity strings to floating point.

### OpenAPI Component Fragment

```yaml
components:
  schemas:
    V2003MoneyPaise:
      type: string
      pattern: "^-?[0-9]+$"
      description: Signed integer paise encoded as a decimal-free string.
    V2003QtyMilliunits:
      type: string
      pattern: "^[1-9][0-9]*$"
      description: Positive integer milliunits encoded as a decimal-free string.
    V2003CheckoutIntentState:
      type: string
      enum: [intent_priced, confirming, converted_to_order, intent_expired, intent_cancelled, intent_failed]
    V2003OrderState:
      type: string
      enum:
        - order_created_before_payment
        - stock_reservation_pending
        - stock_reserved
        - payment_order_pending
        - payment_pending
        - payment_order_cancel_pending
        - reservation_expired_before_payment
        - payment_captured
        - payment_failed
        - payment_setup_failed
        - reservation_release_pending
        - commit_pending
        - commit_retryable
        - order_committed
        - platform_finalization_pending
        - confirmed_for_fulfillment
        - stock_insufficient_before_payment
        - stock_validation_unknown_before_payment
        - refund_required_stock_lost_after_payment
        - stock_validation_unknown_after_payment
        - refund_pending
        - refunded_after_failed_checkout
        - manual_reconciliation_required
        - closed_reconciled
        - cancelled_before_payment
    V2003PaymentState:
      type: string
      enum: [not_started, provider_order_requested, provider_order_active, cancel_requested, authorized, captured, failed, refunded, reconciliation_required]
    V2003ErrorCode:
      type: string
      enum:
        - CHECKOUT_CART_EMPTY
        - CHECKOUT_QUANTITY_INVALID
        - CHECKOUT_PRICE_CHANGED
        - CHECKOUT_MRP_INVALID
        - CHECKOUT_LISTING_INACTIVE
        - CHECKOUT_STORE_CLOSED
        - CHECKOUT_DELIVERY_INELIGIBLE
        - CHECKOUT_RATE_LIMITED
        - STOCK_HOLD_LIMIT_EXCEEDED
        - CHECKOUT_INTENT_EXPIRED
        - CHECKOUT_SNAPSHOT_STALE
        - IDEMPOTENCY_KEY_REUSE
        - ORDER_CONFIRM_IN_PROGRESS
        - STOCK_INSUFFICIENT
        - STOCK_VALIDATION_UNKNOWN
        - PAYMENT_METHOD_NOT_SUPPORTED
        - PAYMENT_ORDER_CANCEL_PENDING
        - CHECKOUT_FEATURE_DISABLED
        - FORBIDDEN
        - NOT_FOUND
        - STEP_UP_REQUIRED
    V2003CartLine:
      type: object
      required: [client_line_id, store_listing_id, warehouse_id, qty_milliunits, uom_code]
      additionalProperties: false
      properties:
        client_line_id: { type: string, minLength: 1, maxLength: 80 }
        store_listing_id: { type: string, format: uuid }
        warehouse_id: { type: string, format: uuid }
        qty_milliunits: { $ref: "#/components/schemas/V2003QtyMilliunits" }
        uom_code: { type: string, minLength: 1, maxLength: 24 }
    V2003IntentCreateRequest:
      type: object
      required: [outlet_id, delivery_quote_id, cart, client_cart_hash]
      additionalProperties: false
      properties:
        outlet_id: { type: string, format: uuid }
        delivery_quote_id: { type: string, format: uuid }
        cart: { type: array, minItems: 1, maxItems: 80, items: { $ref: "#/components/schemas/V2003CartLine" } }
        client_cart_hash: { type: string, minLength: 32, maxLength: 128 }
    V2003IntentCreateResponse:
      type: object
      required: [checkout_intent_id, state, expires_at, pricing_snapshot_id, tax_snapshot_id, payable_total_paise, lines]
      additionalProperties: false
      properties:
        checkout_intent_id: { type: string, format: uuid }
        state: { $ref: "#/components/schemas/V2003CheckoutIntentState" }
        expires_at: { type: string, format: date-time }
        pricing_snapshot_id: { type: string }
        tax_snapshot_id: { type: string }
        payable_total_paise: { $ref: "#/components/schemas/V2003MoneyPaise" }
        lines: { type: array, items: { type: object } }
    V2003ConfirmRequest:
      type: object
      required: [expected_intent_state, expected_pricing_snapshot_id, expected_payable_total_paise, payment_method]
      additionalProperties: false
      properties:
        expected_intent_state: { const: intent_priced }
        expected_pricing_snapshot_id: { type: string }
        expected_payable_total_paise: { $ref: "#/components/schemas/V2003MoneyPaise" }
        payment_method:
          type: object
          required: [type]
          additionalProperties: false
          properties:
            type: { const: razorpay_prepaid }
    V2003ConfirmAcceptedResponse:
      type: object
      required: [order_id, order_state, saga_run_id, poll_after_seconds]
      additionalProperties: false
      properties:
        order_id: { type: string, format: uuid }
        order_state: { $ref: "#/components/schemas/V2003OrderState" }
        saga_run_id: { type: string, format: uuid }
        poll_after_seconds: { type: integer, minimum: 1, maximum: 30 }
    V2003ConfirmReplayResponse:
      type: object
      required: [order_id, order_state, payment_state, reservation_attempt_no, idempotency_replay]
      additionalProperties: false
      properties:
        order_id: { type: string, format: uuid }
        order_state: { $ref: "#/components/schemas/V2003OrderState" }
        payment_state: { $ref: "#/components/schemas/V2003PaymentState" }
        reservation_attempt_no: { type: integer, minimum: 1 }
        idempotency_replay: { const: true }
    V2003OrderSafeProjection:
      type: object
      required: [order_id, order_state, payment_state, reservation_status, current_reservation_attempt_no, recovery_status, lines]
      additionalProperties: false
      properties:
        order_id: { type: string, format: uuid }
        order_state: { $ref: "#/components/schemas/V2003OrderState" }
        payment_state: { $ref: "#/components/schemas/V2003PaymentState" }
        reservation_status: { type: string }
        current_reservation_attempt_no: { type: integer, nullable: true }
        recovery_status: { type: string }
        lines: { type: array, items: { type: object } }
    V2003RecoveryActionRequest:
      type: object
      required: [action, reason_code]
      additionalProperties: false
      properties:
        action: { type: string, enum: [request_replay, request_refund_review, mark_manual_reconciliation_note] }
        reason_code: { type: string }
        support_case_id: { type: string, nullable: true }
        note_hash: { type: string, nullable: true }
```

Idempotency replay behavior:

- Same V2-004 `Idempotency-Key` header and same server `request_hash` returns the original response status and typed body, including `202`, `200`, `4xx`, or `5xx` where persisted.
- Same V2-004 `Idempotency-Key` header with different server `request_hash` returns `409 IDEMPOTENCY_KEY_REUSE` and masks cross-tenant existence.
- Replay authorization is checked before returning stored bodies. Unauthorized replay returns the V2-004 error envelope and emits deny audit.

### API Operation Registry

| Operation | Producer/owner | Consumer | Request schema | Response schema | Error behavior and privacy |
|---|---|---|---|---|---|
| `POST /v1/customer/checkout/intents` | V2-003 checkout API, Commerce owner | Customer app generated client | `V2003IntentCreateRequest` | `V2003IntentCreateResponse` | V2-004 error envelope; masks cross-tenant outlet/listing existence; no provider/ERP fields |
| `GET /v1/customer/checkout/intents/{checkout_intent_id}` | V2-003 checkout API, Commerce owner | Customer app generated client | path UUID | `V2003IntentCreateResponse` or expired envelope | Owner-only; expired returns `410 CHECKOUT_INTENT_EXPIRED`; no raw support/provider data |
| `POST /v1/customer/checkout/intents/{checkout_intent_id}/confirm` | V2-003 checkout API, Commerce owner | Customer app generated client, saga runner | `V2003ConfirmRequest` | `V2003ConfirmAcceptedResponse` or `V2003ConfirmReplayResponse` | Idempotent; no payment handoff before active reservation; masks cross-tenant existence |
| `GET /v1/customer/orders/{order_id}` | V2-003 order API, Commerce owner | Customer app generated client | path UUID | `V2003OrderSafeProjection` | Owner-only; excludes raw provider payloads, ERP internals, worker IDs, support notes |
| `GET /v1/operator/orders/{order_id}/saga` | V2-003 operator API, Commerce/Support owners | Operator/support console | path UUID plus scoped case context | saga diagnostic projection | Requires capability/outlet assignment; support PII requires case and step-up |
| `POST /v1/operator/orders/{order_id}/recovery-actions` | V2-003 operator API, Commerce/Support owners | Operator/support console, saga runner | `V2003RecoveryActionRequest` | queued command projection | Queues only; no direct payment/stock/provider/ERP/invoice/outbox mutation |
| Internal worker commands | V2-003 saga worker, Commerce/SRE owners | V2-003 workers and fake/sandbox adapters | command payload with `order_id`, `saga_run_id`, `expected_state`, `worker_command_key` | step result envelope | Tenant reloaded from DB; retries idempotent; non-HTTP worker identity only; no raw PII/provider payloads |

### `POST /v1/customer/checkout/intents`

Auth: customer.

Request includes `outlet_id`, `delivery_quote_id`, `cart[]`, `client_cart_hash`.

Cart line fields: `client_line_id`, `store_listing_id`, `warehouse_id`, `qty_milliunits` as string, `uom_code`.

Response `201`: `checkout_intent_id`, `state`, `expires_at`, `pricing_snapshot_id`, `tax_snapshot_id`, `payable_total_paise`, line snapshots.

Errors: `CHECKOUT_CART_EMPTY`, `CHECKOUT_QUANTITY_INVALID`, `CHECKOUT_PRICE_CHANGED`, `CHECKOUT_MRP_INVALID`, `CHECKOUT_LISTING_INACTIVE`, `CHECKOUT_STORE_CLOSED`, `CHECKOUT_DELIVERY_INELIGIBLE`, `CHECKOUT_RATE_LIMITED`, `STOCK_HOLD_LIMIT_EXCEEDED`.

### `GET /v1/customer/checkout/intents/{checkout_intent_id}`

Returns only the customer's own current-tenant intent. Expired intents return `410 CHECKOUT_INTENT_EXPIRED`.

### `POST /v1/customer/checkout/intents/{checkout_intent_id}/confirm`

Auth: customer.

Request includes `expected_intent_state`, `expected_pricing_snapshot_id`, `expected_payable_total_paise`, and `payment_method.type = razorpay_prepaid`.

Response `202`: `order_id`, `order_state`, `saga_run_id`, `poll_after_seconds`.

Completed replay response `200`: `order_id`, `order_state`, `payment_state`, `reservation_attempt_no`.

Errors: `CHECKOUT_INTENT_EXPIRED`, `CHECKOUT_SNAPSHOT_STALE`, `IDEMPOTENCY_KEY_REUSE`, `ORDER_CONFIRM_IN_PROGRESS`, `STOCK_INSUFFICIENT`, `STOCK_VALIDATION_UNKNOWN`, `PAYMENT_METHOD_NOT_SUPPORTED`, `PAYMENT_ORDER_CANCEL_PENDING`, `CHECKOUT_RATE_LIMITED`, `STOCK_HOLD_LIMIT_EXCEEDED`, `CHECKOUT_FEATURE_DISABLED`.

### `GET /v1/customer/orders/{order_id}`

Returns customer-safe order state, payment state, reservation status/current attempt, recovery status, and line snapshots. It never exposes raw provider payloads, ERP internals, worker IDs, or support notes.

### `GET /v1/operator/orders/{order_id}/saga`

Requires `order.saga.read` or `support.order.saga.read`. Tenant operator must be assigned to outlet or have tenant-wide capability. Support PII requires case ID and fresh step-up.

### `POST /v1/operator/orders/{order_id}/recovery-actions`

Allowed actions:

- `request_replay`
- `request_refund_review`
- `mark_manual_reconciliation_note`

The endpoint queues commands only. It does not directly mutate payment, stock, provider, ERP, invoice, or outbox state.

### Internal Worker Commands

Commands:

- `order_saga.reserve_stock`
- `order_saga.enter_payment_order_pending`
- `order_saga.create_payment_order`
- `order_saga.observe_payment_fact`
- `order_saga.cancel_payment_order_after_expiry`
- `order_saga.commit_order`
- `order_saga.finalize_platform`
- `order_saga.compensate_or_refund`
- `order_saga.reconcile`

Payload includes `order_id`, `saga_run_id`, `expected_state`, and `worker_command_key`. Workers reload tenant from trusted database state. The key is internal to saga retries and is not accepted from HTTP request bodies.

## State Machines

### Checkout Intent State

| State | Allowed transitions | Guard |
|---|---|---|
| `intent_priced` | `confirming`, `intent_expired`, `intent_cancelled` | Snapshots valid and not expired |
| `confirming` | `converted_to_order`, `intent_failed` | Confirm transaction outcome |
| `converted_to_order` | terminal | `converted_order_id` set |
| `intent_expired` | terminal | No payment can start |
| `intent_cancelled` | terminal | Customer/system cancellation |
| `intent_failed` | terminal | Validation failure |

Forbidden: expired to order, converted to confirming, non-owner transition.

### Commerce Order State

| State | Allowed transitions |
|---|---|
| `order_created_before_payment` | `stock_reservation_pending`, `cancelled_before_payment` |
| `stock_reservation_pending` | `stock_reserved`, `stock_insufficient_before_payment`, `stock_validation_unknown_before_payment` |
| `stock_reserved` | `payment_order_pending`, `reservation_expired_before_payment`, `cancelled_before_payment` |
| `payment_order_pending` | `payment_pending`, `payment_setup_failed`, `payment_order_cancel_pending` |
| `payment_pending` | `payment_captured`, `payment_failed`, `payment_order_cancel_pending` |
| `payment_order_cancel_pending` | `reservation_expired_before_payment`, `payment_captured`, `manual_reconciliation_required` |
| `payment_captured` | `commit_pending`, `refund_required_stock_lost_after_payment`, `stock_validation_unknown_after_payment` |
| `commit_pending` | `order_committed`, `commit_retryable`, `manual_reconciliation_required` |
| `commit_retryable` | `commit_pending`, `order_committed`, `manual_reconciliation_required` |
| `order_committed` | `platform_finalization_pending` |
| `platform_finalization_pending` | `confirmed_for_fulfillment`, `manual_reconciliation_required` |
| `confirmed_for_fulfillment` | downstream fulfillment states |
| `stock_insufficient_before_payment` | terminal |
| `stock_validation_unknown_before_payment` | `stock_reservation_pending`, `cancelled_before_payment` |
| `reservation_expired_before_payment` | terminal |
| `payment_failed` | `reservation_release_pending`, `cancelled_before_payment` |
| `payment_setup_failed` | `reservation_release_pending`, `cancelled_before_payment` |
| `reservation_release_pending` | `cancelled_before_payment`, `manual_reconciliation_required` |
| `refund_required_stock_lost_after_payment` | `refund_pending`, `manual_reconciliation_required` |
| `stock_validation_unknown_after_payment` | `commit_pending`, `refund_required_stock_lost_after_payment`, `manual_reconciliation_required` |
| `refund_pending` | `refunded_after_failed_checkout`, `manual_reconciliation_required` |
| `refunded_after_failed_checkout` | `closed_reconciled` |
| `manual_reconciliation_required` | `closed_reconciled` |

Forbidden:

- Payment captured directly to confirmed without commit/finalization.
- Any fulfillment from payment captured, stock unknown, refund required, or platform finalization pending.
- Expired before payment to payment pending.
- Cancelled before payment to payment captured.
- Payment order cancellation directly to terminal without V2-012 failed/expired/cancelled proof.
- `commit_retryable` to fulfillment, refund, or closed state without returning through commit or manual reconciliation.
- Any transition without aggregate event and audit.

`commit_retryable` guard:

- Entry requires a captured payment, active or replacement reservation, retryable commit error code, retry count <= 5, and `next_attempt_at`.
- Retry schedule is 15 seconds, 30 seconds, 60 seconds, 120 seconds, and 300 seconds with jitter capped at 10 percent.
- The state may return to `commit_pending` only when the runner lease is healthy and the next retry is due.
- It must move to `manual_reconciliation_required` when retry count exceeds 5, elapsed time exceeds 10 minutes, the error is non-retryable, the native commit adapter reports unknown committed state, or evidence is inconsistent.
- It may move directly to `order_committed` only when a verified idempotent commit reference is found for the same order, reservation attempt, amount, and worker command key hash.

### Reservation Attempt State

| State | Allowed transitions |
|---|---|
| `attempt_created` | `hold_active`, `attempt_failed_insufficient_stock`, `attempt_failed_unknown` |
| `hold_active` | `hold_extended`, `hold_committed`, `hold_released`, `hold_expired`, `hold_replaced` |
| `hold_extended` | `hold_committed`, `hold_released`, `hold_expired`, `hold_replaced` |
| `hold_committed` | terminal |
| `hold_released` | terminal |
| `hold_expired` | `hold_replaced` |
| `hold_replaced` | terminal |
| `attempt_failed_insufficient_stock` | terminal |
| `attempt_failed_unknown` | terminal or manual correction |

Forbidden: expired/released to active, second active attempt without superseding prior attempt, reused worker command key or shared idempotency-record reference across attempts.

### Saga Step Graph

| Step | Entry | Success | Failure | Key |
|---|---|---|---|---|
| `create_order_from_intent` | `confirming` | `order_created_before_payment` | `intent_failed` | client key |
| `reserve_stock` | `stock_reservation_pending` | `stock_reserved` | stock failure state | `order_saga:<saga_id>:reserve_stock:attempt:1` |
| `enter_payment_order_pending` | `stock_reserved` | `payment_order_pending` | `reservation_expired_before_payment` | `order_saga:<saga_id>:enter_payment_order_pending` |
| `create_payment_order` | `payment_order_pending` | `payment_pending` | `payment_setup_failed` or `payment_order_cancel_pending` | `order_saga:<saga_id>:payment_order` |
| `observe_payment_fact` | `payment_pending` | `payment_captured` | `payment_failed` | V2-012 fact id |
| `cancel_payment_order_after_expiry` | `payment_order_cancel_pending` | `reservation_expired_before_payment` or `payment_captured` | manual | cancel request key |
| `rereserve_if_needed` | `payment_captured` | `commit_pending` | refund/unknown state | attempt key |
| `commit_order` | `commit_pending` or `commit_retryable` | `order_committed` | `commit_retryable` or manual | commit key |
| `finalize_platform` | `order_committed` | `confirmed_for_fulfillment` | manual | `order:<order_id>:finalize_platform` |
| `refund_after_failed_checkout` | refund required | `refund_pending` | manual | refund intent key |

## Background Jobs And Async Work

### `order_saga_runner`

Polls ready saga rows, claims with `FOR UPDATE SKIP LOCKED` or equivalent, heartbeats lease, executes idempotent steps, and retries with backoff. Money-risking steps enter manual reconciliation only after state is safe.

### `reservation_expiry_reaper`

Runs every minute. Expires active holds past TTL. Pre-provider-order expiry releases stock and moves to `reservation_expired_before_payment`. If a provider order exists without verified capture, it moves to `payment_order_cancel_pending`, emits `payment.order_cancel_requested.v1`, creates `PaymentOrderCancelRequestV1`, releases stock, and stops returning payment instructions. Post-capture expiry enqueues re-reserve.

### `payment_order_expiry_reconciler`

Runs every minute. For `payment_order_cancel_pending` rows, it asks V2-012 for cancellation/expiry/capture proof using the cancel request key. Verified no-capture proof moves the order to `reservation_expired_before_payment`. Verified captured proof moves to `payment_captured` and enqueues re-reserve/refund recovery. Missing or unavailable proof after 2 minutes opens `manual_reconciliation_case` with severity P0 and blocks fulfillment.

### `order_saga_recovery_scan`

Runs every minute and on worker startup. Finds captured payments without finalization, committed orders without outbox, expired worker leases, and platform finalization pending older than 30 seconds.

### `stock_reservation_reconcile`

Runs every 5 minutes. Compares reservation lines, stock movement ledger, and inventory balances. Opens manual reconciliation for affected orders only.

### `commerce_outbox_dispatch`

Publishes registered events with retry and DLQ. Confirmation outbox DLQ pages.

### `idempotency_record_cleanup`

Daily cleanup deletes only expired non-money records. Checkout/order/payment-affecting records retain at least 30 days and longer when retention policy requires.

## Manual Reconciliation Runbook

Manual reconciliation is a controlled state, not an operator escape hatch.

Entry criteria:

- payment fact mismatch, orphan payment, or provider cancellation proof missing after 2 minutes;
- commit unknown, retry limit exceeded, or native commit evidence inconsistent;
- stock ledger and reservation lines disagree;
- confirmation outbox cannot be inserted or published after retry/DLQ thresholds;
- support-approved refund review is required for stock lost after capture.

Required case data:

- `manual_reconciliation_case` row with case type, severity, owner team, support case ID when customer-facing, required next action, evidence refs, safe customer summary, and audit event ID;
- linked order, payment attempt, reservation attempt, stock ledger rows, outbox rows, refund intent where applicable, and trace/request IDs;
- explicit customer-impact flag and notification obligation.

Allowed operator actions:

- request saga replay;
- request refund review;
- add hashed/manual reconciliation notes through support tooling;
- close only with required evidence and capability.

Forbidden operator actions:

- direct payment capture/refund/provider mutation;
- direct stock balance mutation;
- direct ERP/invoice/outbox mutation;
- closing money/stock cases without evidence refs and audit.

Close criteria:

- `closed_confirmed`: payment, active/committed reservation, native platform commit, platform finalization, and confirmation outbox are reconciled;
- `closed_refunded`: refund intent has completed or entered V2-012 reconciled terminal state and inventory/order/invoice obligations are reconciled;
- `closed_no_customer_risk`: finance/legal and SRE approve evidence that no customer charge or stock hold remains.

Alerts remain active until the case reaches a closed status.

## Rate Limits And Stock-Hold Abuse Controls

Rate-limit decisions are tenant-scoped and evaluated before expensive catalog, pricing, or reservation work. Denials use V2-004 error envelopes, emit deny audit, and must not reveal cross-tenant existence.

Default limits until a stricter tenant policy is configured:

- Customer checkout intent create: 20 attempts per customer per 15 minutes and 60 per device hash per 15 minutes.
- Customer confirm: 5 attempts per customer per minute and 10 per device hash per minute.
- Active priced intents: at most 3 active intents per customer per outlet.
- Active reservation holds: at most 2 active holds per customer per outlet and 10 active holds per device hash across tenant.
- Cart breadth: max 80 lines and max 20 final-unit or high-contention lines per cart.
- Repeated insufficient-stock confirms: 5 failures per customer per hour triggers 30-minute `CHECKOUT_RATE_LIMITED`.

Abuse response:

- Before reservation, reject with `CHECKOUT_RATE_LIMITED` or `STOCK_HOLD_LIMIT_EXCEEDED`.
- After reservation, do not cancel paid or held orders solely because a later rate-limit signal changes; recovery and expiry rules decide.
- Suspicious patterns are visible on the support/SRE dashboard only as aggregate counts and hashed actor/device IDs.

## Permissions Matrix

| Action | Actor/capability | Denials | Step-up | Audit |
|---|---|---|---|---|
| Create checkout intent | Customer `customer.checkout.write` | anonymous, staff-as-customer, cross-tenant | no | `checkout.intent_priced` |
| Confirm checkout | Customer `customer.checkout.confirm` | non-owner, staff, support, wrong tenant | risk-based only | `order.created_before_payment` |
| Run saga step | `order_saga_worker` service principal | customer/operator/support/generic service | no | `order.saga_step_completed` |
| Reserve stock | `order_saga_worker` and DB function role | direct HTTP/operator/support | no | `reservation.attempt_active/failed` |
| Release reservation | worker or reaper | customer/operator direct mutation | no | `reservation.attempt_released` |
| View own order | Customer `customer.order.read` | other customer/cross-tenant | no | sampled `order.viewed_customer` |
| View saga diagnostics | Operator `order.saga.read` or support `support.order.saga.read` | picker/rider/customer/unassigned operator | support PII yes | `order.saga_diagnostics_viewed` |
| Request recovery | Support `order.saga.replay.request` or approved operator request | customer/picker/rider/no case | yes for support | `order.recovery_requested` |
| Approve refund review | Support lead `payment.refund.approve` plus finance/support second approver when required | tenant operator alone, single approver when threshold config requires two, no case | yes | `payment.refund_approved_for_stock_loss` |
| Close manual reconciliation | Support lead, SRE, or finance/legal according to case type | missing evidence refs, wrong owner team, open refund/outbox/stock obligation | yes for money/PII | `order.manual_reconciliation_closed` |
| Pause workers | SRE `order_saga.worker.pause` | tenant admin/support/customer | yes | `order_saga.worker_paused` |

Interactive admin DB connections must not use blanket `BYPASSRLS`.

Until the refund approval threshold blocked decision is closed, every stock-loss refund review requires two approvers: one support lead and one finance/legal or support lead from a different reporting chain.

## Security And Privacy

- Authentication required for all non-health endpoints.
- Authorization occurs before idempotency replay leaks state.
- RLS enabled on tenant-scoped tables.
- Service workers set tenant context only after loading trusted order row.
- Queue tenant IDs, request tenant IDs, provider metadata, ERP callbacks, and client payload tenant hints are not trusted.
- Logs exclude full cart names, address text, phone numbers, raw provider payloads, raw ERP payloads, payment instruments, bearer tokens, refresh tokens, OTPs, and support notes.
- Saga context stores IDs, hashes, codes, paise, milliunits, and timestamps only.
- V2-012 verifies provider events and maps tenant before V2-003 consumes payment facts.
- Failed authorization emits deny audit with safe identifiers.
- Audit, event, and outbox payloads must use schema allowlists. Unknown keys fail contract tests.
- Support note free text is stored in support tooling; V2-003 stores only note hashes and safe reason codes.
- Manual reconciliation dashboards must link to scoped support cases and order diagnostics; they must not export raw PII or provider payloads.
- Payment provider IDs in analytics are hashed unless an authorized support case view requires the raw ID.

## Failure Modes

| Failure | Required behavior | Recovery |
|---|---|---|
| Duplicate confirm same key/hash | Return stored response or `202` | No duplicate order/reservation/payment |
| Same key different hash | `409 IDEMPOTENCY_KEY_REUSE` | Caller must use new key after user action |
| Concurrent final unit | Exactly one reservation succeeds | Failed order no payment |
| Concurrent final 0.250 kg | Exactly one reservation succeeds | No rounding drift |
| Reservation expires after provider order before capture | Move to `payment_order_cancel_pending`, release stock, request V2-012 cancellation/expiry proof, stop returning payment instructions | Verified no-capture closes to expired; captured fact enters recovery |
| Late captured fact after cancel requested | Move to `payment_captured` | Re-reserve with new attempt or create refund intent |
| Payment captured after reservation expired | New linked attempt or refund path | Recovery scan continues |
| Re-reserve insufficient after capture | `refund_required_stock_lost_after_payment` | V2-012 refund |
| Re-reserve unknown after capture | `stock_validation_unknown_after_payment` | Retry, then manual/refund |
| Crash after payment capture before commit | Resume re-reserve/commit | No duplicate payment |
| Commit retryable error | `commit_retryable` with bounded retries | Commit idempotently or open manual reconciliation |
| Crash after commit before finalization | Idempotent finalization/outbox | No duplicate commit |
| Captured provider payment cannot map order | Open `payment_orphan_case` | Reconstruct or refund |
| Worker lease expires | Another worker reclaims | Idempotent step |
| Feature flag disabled mid-order | Block new confirms only | Continue recovery |
| Audit insert fails | Abort business transaction | Retry with same key |
| Manual reconciliation close requested without evidence | Deny with audit | Case remains open and alert remains active |

## Edge Cases

- Client clock differs from server clock.
- Intent expires during confirm request.
- Payment fact arrives before saga observes payment pending.
- Provider webhook arrives out of order.
- Commit returns success but response is lost.
- Inventory row is corrected while reservation is active.
- Tenant/store is suspended after payment capture.
- Customer changes address after intent pricing.
- Outbox publish succeeds but consumer ack is lost.
- Refund succeeds but invoice/CN gate is pending.

## UI/UX Requirements

V2-003 owns states, not screens. Consuming UIs must distinguish:

- `intent_priced`
- `order_created_before_payment`
- `stock_reservation_pending`
- `stock_reserved`
- `payment_order_pending`
- `payment_pending`
- `payment_order_cancel_pending`
- `reservation_expired_before_payment`
- `stock_insufficient_before_payment`
- `payment_captured`
- `commit_pending`
- `commit_retryable`
- `platform_finalization_pending`
- `refund_required_stock_lost_after_payment`
- `refund_pending`
- `stock_validation_unknown_after_payment`
- `manual_reconciliation_required`
- `confirmed_for_fulfillment`

Operator/support surfaces must show attempt lineage, blocking reason, allowed recovery actions, disabled-action reasons, audit case requirement, and idempotency replay state. They must not expose direct mutation buttons for payment, stock, provider, ERP, invoice, or outbox state.

## Observability

### Metrics

- `checkout_intent_requests_total{outcome,reason_code}`
- `checkout_confirm_requests_total{outcome,reason_code}`
- `commerce_order_state_transitions_total{state_from,state_to,outcome}`
- `stock_reservation_attempts_total{attempt_kind,outcome,reason_code}`
- `stock_reservation_atomic_conflicts_total{reason_code}`
- `stock_reservation_ttl_remaining_seconds_bucket{step,outcome}`
- `order_saga_step_duration_seconds_bucket{step,outcome}`
- `order_saga_lease_expired_total{step}`
- `order_saga_recovery_actions_total{recovery_path,outcome}`
- `payment_captured_without_platform_finalization_total{reason_code}`
- `payment_orphan_cases_total{outcome}`
- `commerce_outbox_lag_seconds{event_type}`
- `commerce_outbox_dlq_total{event_type}`
- `order_manual_reconciliation_open_total{reason_code}`
- `stock_validation_unknown_total{phase}`

Metric label registry:

- `outcome`: `success`, `accepted_async`, `rejected`, `retry_scheduled`, `manual_reconciliation`, `failed`, `denied`, `dlq`.
- `reason_code`: `none`, `expired_intent`, `expired_reservation`, `insufficient_stock`, `unknown_stock`, `stale_snapshot`, `price_changed`, `mrp_invalid`, `listing_inactive`, `store_closed`, `delivery_ineligible`, `rate_limited`, `stock_hold_limit_exceeded`, `payment_setup_failed`, `payment_cancel_pending`, `late_captured_fact`, `payment_fact_mismatch`, `commit_retryable`, `commit_unknown`, `outbox_dlq`, `audit_insert_failed`, `permission_denied`, `cross_tenant_masked`, `provider_unavailable`.
- `state_from` and `state_to`: values from `V2003OrderState`.
- `attempt_kind`: `initial`, `replacement_after_capture`, `manual_reconciliation_correction`.
- `recovery_path`: `replay_saga`, `cancel_payment_order`, `rereserve_after_expiry`, `refund_stock_lost_after_payment`, `finalize_outbox`, `manual_reconciliation`, `orphan_payment`.
- `event_type`: values from the V2-003 Event Registry.
- `phase`: `before_payment`, `after_payment`, `commit`, `finalization`, `outbox`, `reconciliation`.
- `step`: values from the Saga Step Graph.

### Logs

Required fields: timestamp, level, service, environment, request ID, trace ID, tenant hash, actor kind/hash, order ID, checkout intent ID, saga run ID, reservation attempt ID, idempotency scope/key hash, state transition, step, reason code, outcome.

### Traces

Required spans: `checkout.intent.create`, `checkout.intent.confirm`, `order.create_before_payment`, `stock.reserve.atomic`, `payment.order.create`, `payment.capture.observe`, `stock.rereserve_after_expiry`, `order.commit`, `order.platform_finalize`, `order.outbox.insert`, `order.recovery.scan`, `reservation.reaper.expire`.

### Dashboards

Required: checkout funnel, reservation attempts/conflicts/TTL, saga duration/retries/leases/manual states, captured payment without finalization, orphan payments, outbox lag/DLQ, recovery actions.

Ownership and drilldowns:

- Dashboard owner: SRE owner. Business co-owners: Commerce platform owner and Support lead for manual reconciliation widgets.
- On-call mapping: P0 and P1 alerts page commerce-oncall first, payments-oncall for payment fact/cancel/refund paths, inventory-oncall for stock ledger mismatches, and SRE-oncall for worker/outbox infrastructure.
- Required drilldowns: order ID to scoped saga diagnostics, manual reconciliation case ID, support case ID, payment attempt ID, reservation attempt ID, outbox event ID, trace ID, and audit event ID.
- Privacy: default dashboard views aggregate by tenant, outlet, state, reason code, and hashed actor/device ID. Raw customer/provider identifiers require scoped support case view.

### Alerts

- P0 captured payment without platform finalization unresolved for 2 minutes.
- P0 orphan payment case opened.
- P0 payment order cancel pending without V2-012 proof for 2 minutes.
- P0 negative stock detected.
- P1 manual reconciliation open for money/stock reason for 10 minutes.
- P1 stock unknown after payment for 5 minutes.
- P1 commit retryable for one order for more than 10 minutes or more than 5 attempts.
- P1 confirmation outbox DLQ.
- P2 saga p95 step SLO breach for 15 minutes.

## Testing Plan

### Unit Tests

- Legal/forbidden order transitions.
- `stock_reserved -> payment_order_pending -> payment_pending` is the only successful payment-order sequence.
- `commit_retryable` can only retry to `commit_pending`, resolve to `order_committed` with verified idempotent commit evidence, or escalate to `manual_reconciliation_required`.
- Idempotency replay/hash mismatch.
- Attempt key builder distinct attempt numbers.
- Money parser rejects JSON numbers.
- Quantity parser rejects floats and accepts stringified milliunits.
- MRP validation.
- COD rejection.
- Metric label enum validation rejects labels outside the registry.
- Audit payload allowlist rejects PII/raw provider/raw ERP fields.

### Integration Tests

- Confirm creates order before payment handoff.
- Confirm cannot invoke `PaymentHandoffV1` until active reservation and `payment_order_pending` are persisted.
- Reservation all-or-nothing inserts attempt, lines, ledger, aggregate event, and audit in one transaction.
- Last-unit and 0.250 kg concurrency.
- Multi-line rollback on one insufficient line.
- Payment captured after expired attempt creates attempt 2.
- Attempt 2 replay does not create attempt 3.
- Provider order created then reservation expiry emits cancel request, releases stock, suppresses payment instructions, and reaches `reservation_expired_before_payment` after V2-012 no-capture proof.
- Late captured fact after cancel request enters `payment_captured`, then re-reserve or refund recovery.
- Commit retry returns same reference and respects 5-attempt/10-minute bounds.
- Finalization inserts one confirmation outbox row.
- Rate-limit and active-stock-hold abuse tests return `CHECKOUT_RATE_LIMITED` or `STOCK_HOLD_LIMIT_EXCEEDED` before reservation.

### Contract Tests

- OpenAPI schemas and generated client errors.
- Idempotency replay bodies match `V2003ConfirmAcceptedResponse` and `V2003ConfirmReplayResponse`.
- Local ports with fake adapters for V2-012/V2-024/V2-039/V2-040 and native commit; V2-002 native ERP adapter remains future-disabled.
- V2-003 Event Registry fixtures validate every event type, payload allowlist, producer, consumer, and privacy constraint.
- `PaymentOrderCancelRequestV1` fake V2-012 adapter returns no-capture, captured, and unavailable-provider cases.
- Payment fact input rejected if tenant/order mapping absent.

### Recovery And Crash Tests

- Crash after order creation before reservation.
- Crash after reservation before payment handoff.
- Crash after entering `payment_order_pending` before provider order creation.
- Reaper expiry during `payment_order_pending` creates cancel-pending behavior without a duplicate provider order.
- Crash after capture before commit.
- Crash after commit before finalization.
- Orphan provider payment case.
- Lease expiry recovery.
- Reaper expiry during payment pending.
- Manual reconciliation case cannot close until evidence refs cover payment, stock, order, outbox, and customer obligation.

### Permission And Security Tests

- Customer A cannot access customer B intent/order.
- Tenant A operator cannot view tenant B diagnostics.
- Outlet assignment guard.
- Support no-case PII redaction.
- Recovery action step-up required.
- Refund review requires two approvers while threshold decision is blocked.
- Queue tenant spoof ignored and audited.
- Allow and deny audit rows persist with required schema, retention, and safe payload.
- Audit insert failure aborts business mutation and replays failure idempotently.
- Interactive admin cannot bypass RLS.
- Logs/traces redaction.

### Observability Tests

- Required spans and metrics emitted.
- Metrics use only registered labels and event types.
- Captured-without-finalization alert fixture.
- Payment-order-cancel-pending alert fixture.
- Commit-retryable alert fixture.
- Outbox DLQ alert fixture.
- Stock unknown after payment blocks fulfillment.
- Dashboard drilldowns link to order diagnostics, support/manual reconciliation case, audit event, trace, and outbox event with privacy-scoped access.
- Manual reconciliation runbook smoke artifacts.

### Migration And Rollback Tests

- Expand-only migration creates all V2-003 tables, constraints, indexes, RLS, transition functions.
- RLS verification for all tenant tables.
- Rollback disables new confirms and payment handoff while recovery continues.
- Feature flag disable returns `423 CHECKOUT_FEATURE_DISABLED` for new confirms.

## Acceptance Criteria

- AC-001: Confirm creates local order/saga/idempotency and active reservation before payment handoff.
- AC-002: Atomic reservation concurrency tests pass.
- AC-003: Attempt lineage persists replacement attempts with distinct keys.
- AC-004: Expired pre-payment reservation cannot charge.
- AC-005: Expired post-payment reservation re-reserves with new key or creates refund intent.
- AC-006: Captured payment missing finalization recovers or enters refund/manual state within alert thresholds.
- AC-007: Unknown stock after payment blocks fulfillment.
- AC-008: Every forbidden transition returns stable error and deny audit.
- AC-009: Every permission row has allow/deny tests.
- AC-010: Dashboards and alert rules exist before production enablement.
- AC-011: Rollback drill blocks new checkout but preserves recovery.
- AC-012: COD is rejected by generated client/API contract.
- AC-013: State-machine tests prove successful payment setup uses `stock_reserved -> payment_order_pending -> payment_pending` and no saga step skips `payment_order_pending`.
- AC-014: `commit_retryable` has tests for retry schedule, retry limit, alerting, idempotent commit-reference recovery, and manual reconciliation escalation.
- AC-015: Provider order expiry after reservation release emits `PaymentOrderCancelRequestV1`; no-capture proof expires the order, late capture enters recovery, and missing proof opens P0 manual reconciliation.
- AC-016: `commerce_audit_event` schema, append-only behavior, retention, allow/deny payloads, and audit-failure abort behavior are tested.
- AC-017: Every V2-003 event type has a fixture validating producer, consumer, payload schema, privacy allowlist, deterministic IDs where required, and outbox retry behavior.
- AC-018: Generated-client OpenAPI tests cover request/response schemas, required/optional fields, enum domains, error envelopes, idempotency replay bodies, and money/quantity string handling.
- AC-019: Rate-limit and stock-hold abuse tests prove denials happen before reservation and emit privacy-safe deny audit.
- AC-020: Production rollout tests prove feature flag defaults, low-value smoke limit, tenant expansion thresholds, rollback triggers, support drilldowns, and blocked decision gates.

## Rollout Plan

### Feature Flag Registry

| Flag | Default | Owner | Scope | Effect |
|---|---|---|---|---|
| `checkout.reservation_saga_v2.enabled` | off | Commerce platform owner | tenant/outlet | Allows new V2-003 checkout confirms |
| `checkout.reservation_saga_v2.shadow_reserve_enabled` | off | Inventory/catalog owner | tenant/outlet | Runs reservation simulation without customer payment handoff |
| `checkout.reservation_saga_v2.payment_order_enabled` | off | Payments owner | tenant/outlet | Allows V2-003 to call `PaymentHandoffV1` |
| `checkout.reservation_saga_v2.capture_enabled` | off | Payments owner | tenant/outlet | Allows customer-paid capture path through V2-012 |
| `checkout.reservation_saga_v2.recovery_enabled` | off before first rollout, on during rollback until terminal | Commerce/SRE owners | tenant/outlet | Allows recovery scans, replays, refunds, and manual reconciliation |
| `checkout.reservation_saga_v2.operator_recovery_actions_enabled` | off | Support/SRE owners | tenant/outlet | Allows support/operator recovery request API |
| `checkout.reservation_saga_v2.internal_live_smoke_enabled` | off | Commerce, payments, finance/legal | tenant/outlet | Allows internal live-money smoke only |
| `checkout.reservation_saga_v2.tenant_paid_checkout_enabled` | off | Launch owner | tenant/outlet | Allows external customer-paid checkout after all gates pass |

Every flag change requires actor, reason code, ticket/support case where applicable, previous/new value, scope, timestamp, and `commerce_audit_event`.

### Rollout Sequence

1. Ship schema, RLS, transition functions, local ports, workers, audit, event registry fixtures, dashboards, and flags with all customer-paid flags off.
2. Run local/CI fake adapter contract tests, OpenAPI generated-client tests, event fixtures, audit tests, rate-limit tests, and migration/rollback tests.
3. Enable `shadow_reserve_enabled` in staging with seeded inventory and no payment handoff.
4. Enable `payment_order_enabled` in staging with Razorpay test/sandbox mode only; sandbox credentials are enough for sandbox implementation, but not for live customer money movement.
5. Run crash/recovery, provider-order-cancel, late-capture, commit-retryable, manual-reconciliation, dashboard, and alert fixtures.
6. Enable `internal_live_smoke_enabled` only after the production gate checklist below passes for the target internal tenant/outlet.
7. Enable one pilot tenant/outlet only after V2-023 launch smoke and support signoff evidence are linked in the rollout ticket.
8. Expand tenant by tenant only after expansion criteria pass for the previous tenant/outlet.

### Production Gate Checklist

Production paid checkout remains blocked until all evidence below is attached to the rollout ticket for the exact tenant/outlet:

- OQ-013 support/recovery staffing is scheduled, named, on-call tested, and has refund authority coverage.
- Refund approval blocked decision is closed or the all-refunds-two-approver fallback is explicitly accepted for the tenant.
- Razorpay is the selected prepaid provider path through V2-012. Sandbox credentials are accepted only as sandbox parity evidence and do not enable live paid checkout. The validated V2-012 `razorpay_production_evidence_manifest` must provide live environment or secret-manager credential references, provider account or safe account reference, live webhook secret references, webhook URL and allowed events, capture mode, refund idempotency evidence, settlement report access, test/live separation proof, smoke run IDs, finance approval, support runbook, rollback owner, review/expiry date, artifact file paths, SHA-256 hashes, and approval record IDs.
- Finance/legal accepts tax, invoice, credit-note, settlement, and refund evidence for the target tenant/outlet.
- Catalog/inventory readiness evidence proves authoritative listing, inventory balance, serviceability, stale-stock rejection, and reconciliation jobs for the tenant/outlet.
- Pricing/tax readiness evidence proves frozen pricing/tax snapshots and no payment recomputation.
- V2-023 launch smoke and support signoff are complete.
- SRE accepts dashboards, alerts, runbooks, rollback drill, and on-call routing.
- Security owner accepts RLS, step-up, audit retention, payload privacy, and cross-tenant deny tests.
- External dependency compatibility blocked decision is closed for V2-012, V2-024, V2-039, V2-002, V2-040, V2-048, V2-051, and V2-052 production interfaces.

### Internal Live Low-Value Smoke

Limit: `payable_total_paise <= 10000` (INR 100) per order, one internal employee account, one pilot tenant/outlet, no external customer traffic, no high-demand stock.

Pass criteria:

- one successful paid order reaches `confirmed_for_fulfillment` with confirmation outbox published;
- one reservation expiry before capture reaches `reservation_expired_before_payment` with V2-012 no-capture proof;
- one refund-review test path reaches an approved fake or live low-value refund according to payments/finance acceptance;
- no P0/P1 alerts remain open, no negative stock, no orphan payment, no unclosed manual reconciliation, no PII in logs/events.

Fail criteria: any P0 alert, negative stock, captured payment without terminal recovery, outbox DLQ, audit insert failure, raw PII/provider payload leakage, or customer-visible incorrect state. On fail, rollback immediately.

### Tenant Expansion Criteria

Observation window: at least 48 hours after pilot enablement or 100 successful paid orders, whichever takes longer.

Expansion requires:

- checkout confirm success rate >= 99 percent excluding user-correctable validation failures;
- zero P0 alerts;
- zero negative-stock incidents;
- zero unresolved captured-payment-without-finalization cases older than 2 minutes;
- zero unresolved payment-order-cancel-pending cases older than 2 minutes;
- manual reconciliation open count for money/stock reasons <= 1 and none older than 10 minutes;
- confirmation outbox p95 lag <= 30 seconds and no DLQ;
- support confirms case drilldowns and customer-safe explanations for all non-happy paths seen in the window.

Rollback triggers:

- any P0 alert or negative stock;
- provider-order cancellation proof missing for more than 2 minutes;
- captured payment without platform finalization for more than 2 minutes;
- confirmation outbox DLQ;
- audit insert failures in production;
- manual reconciliation money/stock cases older than 10 minutes;
- p95 confirm latency > 900 ms for 15 minutes after excluding dependent provider latency;
- security/privacy incident or cross-tenant leakage.

Rollback:

- Disable `checkout.reservation_saga_v2.capture_enabled`.
- Disable `checkout.reservation_saga_v2.payment_order_enabled`.
- Disable `checkout.reservation_saga_v2.tenant_paid_checkout_enabled`.
- Disable `checkout.reservation_saga_v2.enabled` for new confirms.
- Keep `checkout.reservation_saga_v2.recovery_enabled` on until paid/held orders are terminal.
- Do not drop tables or delete idempotency/audit/outbox during rollback.
- Announce support status, keep dashboards/alerts on, and review every in-flight paid/held order before closing rollback.

## Implementation Notes

- Use Postgres transactions for order creation, reservation, release, and platform finalization.
- Use database time for leases, expiry, and retries.
- Use deterministic lock ordering.
- Use `SELECT ... FOR UPDATE SKIP LOCKED` or equivalent for saga claims.
- Keep saga context additive and versioned.
- Store raw provider payload hashes/references only through V2-012, not in V2-003 saga context.
- Do not create compatibility paths that make ERP/search/client/provider state authoritative.

## BLOCKED DECISION

The decisions below do not block local/CI/staging fake-adapter implementation, but they block production customer-paid enablement. Production rollout must not treat this spec as production-ready until each decision has owner signoff and evidence in the rollout ticket.

| ID | Owner | Required decision | Engineering gate |
|---|---|---|---|
| BD-001 | Payments, inventory/catalog, pricing/tax, ERP/bridge, invoice/tax, flags, events, retention owners | Confirm production compatibility of V2-003 local interfaces with V2-012, V2-024, V2-039, V2-002, V2-040, V2-048, V2-051, and V2-052 accepted contracts for the target tenant/outlet. | Keep all customer-paid flags off; only fake, CI, staging sandbox, or Razorpay test/sandbox mode may run until signoff exists. |
| BD-002 | Finance/legal owner and Support lead | Set the production refund approval threshold and workflow for stock-loss-after-payment and late-capture-after-expiry cases. | Until closed, every stock-loss refund review requires two approvers and production paid checkout remains blocked unless this fallback is explicitly accepted for the tenant. |
| BD-003 | Support lead and Commerce platform owner | Confirm OQ-013 staffing, escalation path, refund authority coverage, customer messaging ownership, and support-case SLA for paid-but-stuck orders. | No internal live smoke or external paid checkout until named staffing and escalation evidence are attached. |
| BD-004 | Launch owner and SRE owner | Confirm V2-023 pilot launch smoke ownership, observation window owner, rollback commander, and support signoff artifact location for each tenant/outlet. | No pilot tenant expansion until launch smoke and rollback drill evidence are attached. |

V2-012 BD-001 through BD-006 also remain blocked for this checkout path until the actual Razorpay production evidence manifest artifact, file path, SHA-256 hash, approval records, and smoke verification exist. Once that artifact exists, V2-003 work is artifact validation and live smoke verification through V2-012, not payment-provider selection.

COD remains out of scope. If COD is required later, create a separate additive COD order/payment state extension.

## Definition Of Done

- V2-003-owned schema, constraints, RLS, transition guards, workers, APIs, idempotency, events, metrics, and tests are implemented.
- Fake adapter tests prove local ports work without upstream production implementations.
- Razorpay test/sandbox adapter can run in staging without live money, using sandbox credentials for parity only.
- No payment handoff occurs before local order and reservation.
- Reservation attempt lineage is queryable.
- Captured-payment recovery reaches confirmed, refund, or manual reconciliation with audit evidence.
- Observability dashboards, alerts, and runbooks are accepted by SRE.
- Production rollout remains gated by the inline production gate checklist and blocked decisions in this spec.

