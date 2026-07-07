spec_id: V2-028
title: Express Delivery and Scheduled Delivery
contract_status: Implementation-ready for local/fake/sandbox contracts only
production_enablement_status: Gated - live production dispatch, customer express enablement, and SLA refunds disabled until support, operations, rider, payment, and launch evidence gates pass
readiness_model: contract_status plus production_enablement_status
mvp_classification: MVP
source_spec: specs_v2/V2-028-express-delivery-and-scheduled-delivery.md
source_hardening_dir: spec_hardening_work/V2-028
resolved_at: 2026-06-13
last_repaired_at: 2026-06-15
pilot_defaults:
  delivery_model: first_party
  third_party_logistics: disabled
  cod: disabled
  tenant_outlet_scope: single_pilot_outlet
  multi_outlet: out_of_scope
  surge_subscription_slot_sharing: out_of_scope
---

# V2-028: Express Delivery and Scheduled Delivery

## Status

Contract status: Implementation-ready for local/fake/sandbox contracts only.

Production enablement status: Gated - live production dispatch, customer express enablement, and SLA refunds remain disabled until support, operations, rider, payment, and launch evidence gates pass.

Implementation may start for delivery quotes, scheduled slot templates, slot generation, slot holds, hold reaping, scheduled dispatcher state machines, dispatch-time stock validation, express eligibility, express SLA action records, local refund-intent handoff, operator recovery API contracts, observability, and tests. Implementation uses local interfaces and fakes for order, stock, pricing, serviceability, rider, payment, notification, audit, and event dependencies.

Production traffic is not enabled by this status. Live rider assignment, live customer express promises, production scheduled dispatch, live PhonePe PG refunds, and operator recovery mutations stay disabled until the gate evidence and blocked decisions in this spec pass. This spec must not be treated as production-ready while any blocked decision remains open.

## Owner

Fulfillment Platform owns delivery quote, slot, hold, dispatcher, delivery selection, SLA, and recovery contracts. Commerce Platform owns checkout/order and adjustment boundaries. Store Operations owns slot templates, operating windows, pilot outlet readiness, and operator recovery procedures. Rider Operations owns first-party rider staffing and live assignment enablement. Support Operations owns customer recovery, refund escalation, and stuck-order runbooks. Payments/Finance owns live refund execution approval. V2-023 launch readiness owns tenant enablement approval.

## Summary

V2-028 defines server-owned express and scheduled delivery behavior for the pilot MVP. It decides when express or scheduled delivery can be offered, how scheduled slot capacity is held and confirmed, when scheduled dispatch starts, how dispatch validates stock and store state, when first-party rider assignment may be requested, and how express SLA breaches produce durable refund intents.

The implementation is unblocked by using explicit local interfaces for upstream dependencies. The production rollout remains gated. Pilot defaults are first-party riders only, 3PL disabled, COD disabled, one tenant/outlet, stock unknown fail-closed, and no multi-outlet, surge, subscription, or 3PL capacity logic.

## Problem

The previous readiness state treated missing production dependencies as blockers for all implementation. That prevented useful deterministic work such as schema design, state machines, concurrency tests, fake adapters, and operator route contracts.

The real unresolved risk is production enablement: live rider dispatch, payment refunds, support staffing, and upstream tenant readiness. Those should gate traffic, not block implementation.

## Goals

- Implement delivery option quotes for express and scheduled delivery against local interfaces.
- Implement scheduled slot templates, generated slots, cutoff rules, dispatch lead time, row-locked capacity, and timed holds.
- Prevent slot oversubscription under concurrency.
- Implement scheduled dispatcher state and fail-closed dispatch-time stock validation.
- Treat stock `unknown`, stale, timed out, malformed, missing, or partial as unavailable for assignment.
- Implement first-party-only rider capacity checks and assignment requests through V2-015 interfaces.
- Implement express SLA deadlines, breach detection, durable `express_sla_action`, and stable refund-intent handoff.
- Keep live production dispatch and live SLA refund execution disabled until support, operations, rider, payment, and launch gates pass.
- Preserve single-outlet pilot scope and explicit future compatibility with V2-062.

## Non-Goals

- 3PL, hybrid delivery, or provider fallback.
- COD cash collection or COD-specific delivery states.
- Multi-outlet routing, outlet balancing, inter-outlet transfers, or multi-outlet slot capacity.
- Surge pricing, subscription slot sharing, wallet, tips, ONDC logistics, BYO-ERP delivery behavior, overnight prep, or cold-chain production promises.
- Payment capture, provider refund execution, settlement, invoice, and credit-note authority.
- Picker UI, rider UI, operator dashboard shell, or customer app implementation.
- Search index or ERP dashboard state as stock authority.

## Users and Personas

- Customer: selects express or scheduled delivery, holds a slot, sees unavailable states, and receives safe delay or refund messages.
- Store operator: configures slot templates, monitors slots, resolves stock review cases, closes slots, and escalates force-cancel paths.
- Rider dispatcher: monitors first-party rider availability and assignment blockers.
- Picker lead: receives only orders that passed delivery and stock validation.
- Rider: receives assignments only after V2-028 dispatch validation and V2-003 fulfillment eligibility.
- Support agent: handles stuck delivery, refund, and cancellation cases with case-bound permissions.
- System worker: generates slots, reaps holds, dispatches due slots, retries stock validation, monitors SLA breaches, and reconciles stuck states.

## Assumptions

- First-party riders are the only pilot delivery model.
- 3PL and hybrid fallback are disabled.
- COD is disabled.
- Pilot topology is one tenant and one outlet unless V2-062 is accepted later.
- The platform order and checkout intent exist before payment capture per V2-003.
- V2-003/V2-024 or local fakes provide stock confidence, reservation, and inventory facts.
- V2-014 or local fakes provide `zone_id`, `zone_version_id`, ETA, and `osrm_graph_id`.
- V2-039 or local fakes freeze delivery fee and express premium into integer paise snapshots.
- Server time is authoritative for quote expiry, hold TTL, cutoff, dispatch, and SLA deadlines.
- Apps treat push, websocket, and deep links as refetch hints only.

## Dependencies

| Spec | Relationship | Required For Implementation | Required For Production |
|---|---|---|---|
| V2-003 | Checkout intent, order, fulfillment eligibility, adjustment event. | Local ports/fakes allowed. | Accepted tenant-ready order saga. |
| V2-012 | Refund intents and payment facts. | Fake/sandbox `RefundIntentPortV1`. | Live refund execution and reconciliation approval. |
| V2-013 | Operator route shell and disabled action states. | Mock/sandbox route integration. | Production route mount or V2-023 manual runbook. |
| V2-014 | Serviceability, zone version, ETA, graph ID. | Fixture-backed serviceability/ETA port. | Provider/OSRM/zone production evidence. |
| V2-015 | First-party rider eligibility and assignment. | Fake/sandbox capacity and assignment ports. | Live rider staffing, device, assignment, and support gates. |
| V2-016 | Picker eligibility and handoff. | Contract fakes allowed. | Live picking handoff gates. |
| V2-024 | Listing, stock, MRP, UOM, freshness, confidence. | Local stock snapshot and validation ports. | Accepted inventory/catalog tenant readiness. |
| V2-039 | Pricing and fee snapshot. | Local pricing snapshot port. | Accepted live pricing/tax snapshot evidence. |
| V2-038 | Cancellation and failed delivery exceptions. | Interface for force-cancel outcomes. | Production refund/RTO/restock evidence. |
| V2-040 | Invoice and credit-note effects. | Adjustment event linkage only. | Finance/tax production approval. |
| V2-048 | Feature flags and kill switches. | Local flag fixtures allowed. | Tenant/outlet rollout evidence. |
| V2-050 | API versioning and generated clients. | Route metadata fixtures. | Public client compatibility evidence. |
| V2-051 | Event schema registry. | Event fixtures allowed. | Accepted delivery event schemas. |
| V2-052 | Audit and retention. | Retention classes as fixtures. | Accepted retention/redaction evidence. |
| V2-023 | Launch readiness. | Not required for local implementation. | Required for tenant enablement. |

### Release-Cut Build-Start Patch - 2026-06-16

For the first stable release slice, BYO delivery integration is limited to canonical ports. V2-028 delivery quotes, slot eligibility, dispatch validation, stock review, and recovery decisions may consume only V2-003 canonical order/checkout facts and V2-024 canonical listing, inventory, stock-confidence, and stock-validation facts, plus the approved pricing, serviceability, rider, payment, audit, and event ports already listed in this spec. Delivery logic must not read ERP rows, ERP dashboard state, BYO import files, or BYO reconciliation records directly.

QR campaign suggestions are advisory inputs owned outside V2-028. A QR suggestion must not override serviceability, slot eligibility, delivery promise, pricing, tax, cart contents, checkout ownership, stock confidence, payment readiness, or checkout confirmation. If a QR or BYO-originated order reaches delivery, V2-028 treats it only as canonical checkout/order/listing/inventory/serviceability facts produced by the owning backend contracts.

## Source of Truth and Write Paths

V2-028 owns only delivery-option state. It does not own cart contents, payment capture, provider refunds, invoice values, catalog inventory, rider identity, customer addresses, or serviceability maps.

| State | Source of Truth | V2-028 Reads | V2-028 Writes | Audit and Rollback |
|---|---|---|---|---|
| Delivery quote and availability reason | `delivery_quote` | Checkout/cart/address/serviceability/stock/pricing/rider ports. | Immutable quote result and expiry. | `delivery_quote.created`; rollback disables new quote entry points. |
| Scheduled slot template | `delivery_slot_template` | Outlet calendar and zone filter. | Template create/update/deactivate by authorized operator manager. | Immutable template version audit; rollback deactivates future generation only. |
| Generated scheduled slot capacity | `delivery_slot` | Template version and outlet timezone. | Capacity counters, status, cutoff, dispatch timestamps. | Row-level audit; rollback stops new holds and keeps reaper active. |
| Slot hold | `delivery_slot_hold` | Quote, slot, checkout ownership. | Hold active/released/expired/confirmed state. | Terminal transition audit; rollback releases expired holds only through reaper. |
| Delivery selection | `delivery_order_selection` plus V2-003 order state | Quote, hold, pricing snapshot, payment readiness. | Selection reference and promise deadline through checkout service only. | `delivery.selection.confirmed`; rollback blocks new confirm while preserving existing selections. |
| Scheduled dispatch validation | `delivery_dispatch_run` and `delivery_dispatch_order` | Order/payment/outlet/address/stock/rider ports. | Dispatch validation state and blocker reason. | Dispatch run audit; duplicate scheduler claims observe persisted state. |
| Stock review case | `delivery_stock_review_case` | Canonical V2-024 stock validation port. | Case state, retry attempts, operator resolution evidence refs. | Recovery action audit; rollback keeps paid-order recovery enabled. |
| Express SLA action | `express_sla_action` plus V2-012 refund intent | Order selection, payment facts, rider assignment, message state. | At-risk/breach/refund-intent action keyed by order and action type. | Business-unique action audit; rollback blocks provider refund execution but keeps intent reconciliation active. |
| Customer/support notification | Notification outbox owned by the notification service | V2-028 state change and recipient eligibility. | Outbox enqueue request only; no direct provider send. | `delivery.notification.enqueued`; rollback suppresses new non-critical messages, not required recovery alerts. |

State-changing writes must derive tenant and outlet from persisted rows, not request payloads. All V2-028 mutations must emit an audit event with actor, object, previous state, next state, reason code, `Idempotency-Key` when the mutation entered through HTTP, correlation ID, and redaction class.

## User Journeys

1. Customer requests delivery options. The server loads checkout, address, outlet, serviceability, pricing, stock confidence, and rider capacity through local interfaces or production adapters, then returns available express/scheduled options.
2. Customer chooses scheduled. The server creates a slot hold by row-locking the slot, checking cutoff and capacity, inserting a hold, and incrementing `hold_count` in one transaction.
3. Checkout confirms scheduled selection. The server consumes one active hold, decrements `hold_count`, increments `confirmed_count`, and writes delivery selection through V2-003.
4. Scheduled dispatcher reaches `dispatch_at`. It locks the slot, loads confirmed orders, revalidates order/payment/outlet/address/slot state, then validates stock. Unknown stock creates a review case and blocks picker/rider assignment.
5. Customer chooses express. Confirm revalidates quote, cart, pricing, store open state, stock confidence, and first-party rider capacity before payment capture. If rider capacity is missing before capture, no express premium is charged.
6. Express SLA monitor detects at-risk or breached orders. It records one durable SLA action and creates or replays one refund intent through V2-012 when premium refund is eligible and the refund gate is enabled.
7. Operator views delivery blockers. Recovery actions are available in mock/staging; production actions remain disabled until support and domain gates pass.

## Functional Requirements

### Delivery Option Quotes

- FR-001: Supported V2-028 modes are `express` and `scheduled`; standard delivery is a fallback outside this spec.
- FR-002: A delivery quote is required before checkout confirm can select express or scheduled.
- FR-003: Quote fields include tenant, outlet, checkout intent, cart snapshot, address, address version, zone, zone version, OSRM graph, mode, expiry, and quote version.
- FR-004: Quote confirmation rejects stale cart, address, zone, outlet, store state, stock, pricing, or flag state.
- FR-005: Quote responses expose safe generic unavailability reasons only.

#### Scheduled Offerability Matrix

The quote response and slot-list response must use the same offerability decision. `GET /v1/customer/delivery/slots` must reject or return an empty result with the same reason code that `POST /v1/customer/delivery/options/quote` would return for the same input versions.

| Condition Before Slot Display | Scheduled Result | Customer-Safe Reason | Required Side Effect |
|---|---|---|---|
| `delivery.scheduled.enabled` disabled for tenant/outlet | Not offered | `delivery.scheduled_unavailable` | Analytics event only. |
| Checkout, address, outlet, zone, or cart snapshot version differs from quote | Reject slot list | `delivery.quote_stale` | Client must refetch quote. |
| Address is outside serviceability zone or zone version is stale | Not offered | `delivery.address_unserviceable` | Emit unavailable reason event. |
| No active template covers requested date/window/zone | Not offered | `delivery.no_scheduled_slots` | No hold may be created. |
| Current server time is at/after slot cutoff | Slot hidden or returned as unavailable when referenced directly | `delivery.slot_cutoff_passed` | No count change. |
| `confirmed_count + hold_count >= capacity` under row lock | Slot unavailable | `delivery.slot_full` | No count change. |
| Outlet suspended or closed for entire slot window | Not offered | `delivery.outlet_unavailable` | Operator alert only if previously offered slot becomes invalid. |
| Stock validation port returns all lines confirmed or fresh partial confidence acceptable to checkout policy | Offered | none | Quote records stock confidence version. |
| Stock validation port returns timeout, stale, malformed, missing, partial without policy approval, or `unknown` | Not offered for new selection | `delivery.stock_check_unavailable` | Emit stock-unavailable reason event; do not disclose quantities. |
| Standard delivery fallback exists outside V2-028 | Express/scheduled response includes fallback handoff hint only | `delivery.use_standard_delivery` | V2-028 does not create standard delivery state. |

`fallback_handoff` is a response object with `available` boolean, `handoff_owner`, `safe_reason_code`, and `refetch_required` boolean. It must not contain standard delivery prices, promises, or state owned outside V2-028.

Client refetch/version rule: push, websocket, and deep links are hints. The client must include the latest `quote_version`, `slot_version`, `checkout_version`, and `address_version` in mutations; the server rejects stale versions with HTTP 409 and a refetch-safe problem code.

### Scheduled Slots and Holds

- FR-006: Slot templates are tenant/outlet scoped and define weekday, local start/end, timezone, capacity, cutoff minutes, dispatch lead minutes, active status, and zone filter.
- FR-007: Generated slots store UTC `starts_at`, `ends_at`, `cutoff_at`, and `dispatch_at`.
- FR-008: `dispatch_at = starts_at - dispatch_lead_minutes`.
- FR-009: Holds are forbidden when slot is not open, current time is at/after cutoff, or `confirmed_count + hold_count >= capacity`.
- FR-010: Hold create, confirm, release, and expiry must row-lock `delivery_slot`.
- FR-011: Hold TTL defaults to 300 seconds and cannot exceed the stock reservation TTL unless V2-003 explicitly supports it.
- FR-012: Duplicate hold release or expiry decrements `hold_count` at most once.

### Scheduled Dispatch and Stock Validation

- FR-013: The scheduled dispatcher runs at least once per minute and claims due slots using per-slot advisory lock plus row lock.
- FR-014: Dispatch order is deterministic by zone priority, route cluster, slot start, order creation time, and order ID.
- FR-015: Dispatch revalidates order state, prepaid payment acceptance, outlet state, address serviceability, and slot binding before stock validation.
- FR-016: Dispatch stock validation returns `confirmed`, `unavailable`, or `unknown` for every required line.
- FR-017: `unknown` includes timeout, stale source version, missing reservation evidence, connector unreachable, partial response, malformed response, and freshness older than threshold.
- FR-018: `unknown` is unavailable. Orders with any required line in `unknown` cannot move to picker or rider assignment.
- FR-019: Stock unknown creates or updates one stock review case, emits a stock-unknown event, and notifies operator immediately.
- FR-020: Customer stock-check-delayed messaging starts only after 5 minutes or when the promise is at risk, and must not claim availability.

### Express Eligibility and SLA

- FR-021: Express is offered only when tenant/outlet express flag and outlet express config are enabled.
- FR-022: Express validates outlet open state, express zone/serviceability, ETA, cart weight, line count, stock confidence, pricing snapshot, and rider capacity.
- FR-023: Express tiers are `express_30` and `express_60`.
- FR-024: Local/test defaults are 5000 paise for `express_30`, 3000 paise for `express_60`, platform share 15 percent, store share 85 percent. Production commercial approval is a gate.
- FR-025: Express rider capacity before payment capture uses first-party rider eligibility only.
- FR-026: If rider capacity is unavailable before capture, confirm rejects express and does not charge the premium.
- FR-027: Express SLA starts at `confirmed_for_fulfillment_at`.
- FR-028: SLA breach creates or replays exactly one durable `express_sla_action` and one `refund_intent` keyed by order and action type.
- FR-029: Live refund execution remains disabled until V2-012, finance, support, and operations gates pass.

#### Express SLA and Premium Refund Decision Table

The express promise is measured from server-side `confirmed_for_fulfillment_at`, not quote time, cart creation time, payment authorization time, push notification time, or rider assignment time. All timestamps are UTC in storage and rendered in the customer locale only at the edge.

| Tier | SLA Deadline | At-Risk Time | Breach Time | Promise Deadline for Rider Port |
|---|---|---|---|---|
| `express_30` | `confirmed_for_fulfillment_at + 30 minutes` | `confirmed_for_fulfillment_at + 20 minutes` | First monitor tick at or after deadline while not delivered. | Same as SLA deadline. |
| `express_60` | `confirmed_for_fulfillment_at + 60 minutes` | `confirmed_for_fulfillment_at + 45 minutes` | First monitor tick at or after deadline while not delivered. | Same as SLA deadline. |

| Situation | Required State | Refund Eligibility | Customer Message | Audit/Event Output | Duplicate Worker Behavior |
|---|---|---|---|---|---|
| Before capture, rider capacity unavailable | Express confirm rejected; no express selection written. | Not applicable because no premium is charged. | Express unavailable; choose scheduled or standard fallback. | `delivery.express_rejected` with reason `no_rider_capacity_pre_capture`. | Shared V2-004 record replays the rejection for matching `request_hash`. |
| After capture, latest ETA can still meet deadline | Continue monitoring. | Not eligible. | No delay message unless customer opens order detail. | Optional `delivery.express_sla_evaluated`. | No new action if an action exists for same state. |
| At-risk threshold reached and order not out for delivery with feasible ETA | `express_sla_action=at_risk`. | Not yet eligible. | Delay warning without refund promise. | `delivery.express_sla_at_risk.v1`; notification enqueue. | Unique key `order_id:express_sla_at_risk` replays existing action. |
| Deadline reached and order not delivered | `express_sla_action=breached`. | Eligible only if premium was charged, payment is accepted/captured, breach is not customer-caused, and no full order cancellation/refund already covers the premium. | Premium refund pending or support reviewing, depending on refund gate. | `delivery.express_sla_breached.v1`; refund-intent event when eligible. | Unique key `order_id:express_premium_refund` returns existing refund intent/action. |
| Customer changed address, missed handoff, requested hold, or consented to later delivery after capture | `express_sla_action=not_eligible_customer_caused`. | Not eligible. | Explain delivery is delayed due to customer-requested change without exposing internal details. | `delivery.express_sla_breached.v1` with `refund_eligibility=not_eligible_customer_caused`. | Replay existing not-eligible action. |
| Store closed or stock unavailable after payment makes express impossible | `dispatch_blocked_store_closed` or `dispatch_blocked_stock_unavailable`; express action may be `downgraded_with_refund` or `cancelled_with_refund`. | Premium refund eligible; item/order refund follows V2-003/V2-012/V2-038/V2-040 boundaries. | Downgrade/cancel options and premium refund pending. | Recovery action plus refund-intent event. | One premium refund intent per order. |
| Refund gate disabled | `refund_intent_state=pending_gate`; provider refund not executed. | Eligibility still recorded. | Refund pending review; no provider timing promise. | `delivery.express_refund_intent_created.v1` with `execution_gate=disabled`. | Replays pending intent. |
| Waiver requested | `operator_waived_only_when_policy_allows`. | Not eligible only after approved waiver. | Support-approved exception message. | Immutable waiver audit with approver and policy version. | Duplicate waiver request conflicts unless same approval ID. |

Waiver policy: a waiver requires support supervisor approval, a current step-up token, a support case, a policy version, customer-visible reason text, and immutable audit. Waivers cannot be used for system capacity failures, store closure after payment, stock unknown, or missing rider capacity unless the BLOCKED DECISION on commercial liability explicitly permits that class in production.

Premium refund amount is the charged express premium in integer paise only. V2-028 must not refund base delivery fees, item totals, taxes, tips, wallet balances, or provider settlement lines.

### Rider Assignment and Recovery

- FR-030: Rider assignment is first-party only.
- FR-031: Assignment can be requested only after V2-003 says fulfillment eligible and V2-028 says dispatch validated.
- FR-032: Scheduled assignment uses slot `ends_at` as promise deadline.
- FR-033: Express assignment uses `express_sla_deadline` as promise deadline.
- FR-034: No rider at scheduled dispatch blocks assignment and notifies operator; it does not auto-cancel.
- FR-035: No rider for paid express creates assignment blocked state and may create premium refund intent when SLA cannot be met.

### Store Closed, Cancellation, and Adjustment Boundaries

- FR-036: Outlet operational state is checked at preview, confirm, dispatch, pick start, and rider assignment.
- FR-037: Outlet closed before payment capture rejects checkout without delivery fee or premium charge.
- FR-038: Outlet closed after payment blocks fulfillment and rider assignment.
- FR-039: Paid slot moves require customer consent. Without consent, use cancel/refund or approved support recovery.
- FR-040: Every post-payment item, fee, delivery downgrade, cancellation, substitution, or partial fulfillment must link to `order_adjustment_event` or `refund_intent`.

## Non-Functional Requirements

- Quote API p95 <= 800 ms excluding upstream provider calls.
- Hold create p95 <= 250 ms under pilot slot capacity load.
- Scheduled dispatcher claims due slots within 120 seconds p95 under normal scheduler health.
- Duplicate dispatcher and duplicate SLA monitor runs are idempotent.
- Slot oversubscription is a P0 defect.
- Stock unknown older than 20 minutes after dispatch is a P0 incident.
- All persisted money is integer paise; JSON money values are stringified integers.
- Exact addresses, coordinates, raw rider GPS, payment tokens, and raw provider payloads are excluded from general logs.

## Domain Invariants

- Stock unknown is unavailable.
- Search, ERP UI, mobile cache, and provider dashboard state are not stock authority.
- A scheduled slot cannot have `confirmed_count + hold_count > capacity`.
- A hold can decrement `hold_count` only once.
- A paid order cannot move to picker/rider assignment while delivery validation is stock unknown, store closed, payment not accepted, or dispatch blocked.
- A delivery change after payment must link to adjustment or refund facts before invoice, settlement, or inventory close.
- Feature flags may disable new entry points but must not disable recovery, audit, hold reaping, or refund reconciliation for in-flight paid orders.

## Data Model

| Entity | Required Fields | Key Constraints |
|---|---|---|
| `delivery_quote` | tenant, outlet, checkout intent, cart snapshot, address, address version, zone, zone version, graph ID, mode, tier, expires_at, quote_version, result | Immutable after confirm; stale inputs reject confirm. |
| `delivery_slot_template` | tenant, outlet, local weekday, start/end, timezone, capacity, cutoff minutes, dispatch lead minutes, zone filter, active, version | Future generation only; generated slot changes require adjustment audit. |
| `delivery_slot` | tenant, outlet, template, starts_at, ends_at, cutoff_at, dispatch_at, capacity, hold_count, confirmed_count, status, version | Row-locked capacity updates; no oversubscription. |
| `delivery_slot_hold` | tenant, outlet, slot, checkout intent, quote, state, expires_at, hold_version | Terminal release/expiry decrements once. |
| `delivery_order_selection` | order, checkout intent, mode, quote, slot, tier, promise deadline, selection_version | Written by checkout service, not direct client mutation. |
| `delivery_dispatch_run` | slot/order, mode, state, started_at, completed_at | Duplicate scheduler claims observe persisted statuses. |
| `delivery_dispatch_order` | dispatch run, order, validation status, rider assignment status, blocker reason, expected version | Assignment allowed only from `dispatch_validated`. |
| `delivery_stock_review_case` | order, slot, line summaries, reason, age, state, operator action, audit refs | One active case per order/reason; no stock override without domain authority. |
| `express_sla_action` | order, tier, action type, SLA deadline, breach status, refund intent ref, message ref | Unique by `order_id + action_type`. |

### Migration-Level Constraints, Indexes, and Retention

All capacity-changing transactions use Postgres row locks on `delivery_slot` in a single database transaction. The required isolation level is `READ COMMITTED` plus `SELECT ... FOR UPDATE` on the affected slot row; tests must prove no oversubscription under concurrent writers. Advisory locks may reduce duplicate dispatcher work but cannot be the only correctness control.

| Table | Required Constraints and Indexes | Retention Class |
|---|---|---|
| `delivery_quote` | PK `quote_id`; index `(tenant_id, checkout_intent_id, expires_at)`; check `expires_at > created_at`; immutable after `confirmed_at` is set. | `delivery_quote_90d_redacted` |
| `delivery_slot_template` | PK `template_id`; unique `(tenant_id, outlet_id, weekday, local_start_time, local_end_time, timezone, version)`; check `capacity >= 0`, `cutoff_minutes >= 0`, `dispatch_lead_minutes >= 0`. | `delivery_operational_400d` |
| `delivery_slot` | PK `slot_id`; unique `(tenant_id, outlet_id, template_id, starts_at, ends_at)`; check `starts_at < ends_at`, `dispatch_at <= starts_at`, `cutoff_at <= starts_at`, `capacity >= 0`, `hold_count >= 0`, `confirmed_count >= 0`, `confirmed_count + hold_count <= capacity`; index `(tenant_id, outlet_id, starts_at, status)`. | `delivery_operational_400d` |
| `delivery_slot_hold` | PK `hold_id`; partial unique `(tenant_id, checkout_intent_id)` where `state = active`; index `(slot_id, state, expires_at)`; check terminal states are written once. | `delivery_operational_400d` |
| `delivery_order_selection` | PK `selection_id`; unique `(tenant_id, order_id)`; unique `(tenant_id, checkout_intent_id)` while checkout is open; check express selections have `tier` and scheduled selections have `slot_id`. | `delivery_order_lifecycle_7y_minimal` |
| `delivery_dispatch_run` | PK `dispatch_run_id`; unique `(tenant_id, slot_id, dispatch_at, run_type)` for scheduled; unique `(tenant_id, order_id, selection_version, run_type)` for express; index `(state, started_at)`. | `delivery_operational_400d` |
| `delivery_dispatch_order` | PK `dispatch_order_id`; unique `(tenant_id, order_id, selection_version)`; index `(tenant_id, outlet_id, blocker_reason, updated_at)`. | `delivery_order_lifecycle_7y_minimal` |
| `delivery_stock_review_case` | PK `case_id`; partial unique `(tenant_id, order_id, reason)` where state in `open`, `retrying`, `awaiting_operator`; index `(tenant_id, outlet_id, state, updated_at)`. | `delivery_support_case_3y_redacted` |
| `express_sla_action` | PK `sla_action_id`; unique `(tenant_id, order_id, action_type)`; unique nullable `(tenant_id, refund_intent_id)`; check money fields are stringified integer paise. | `delivery_finance_linked_7y_minimal` |
| `delivery_event_outbox` | PK `event_id`; index `(tenant_id, event_name, created_at)`; index `(state, next_attempt_at)`; payload uses V2-051 schema version. | `delivery_event_400d_redacted` |

Retention classes must be implemented through V2-052. Redaction removes exact address text, full coordinates, raw rider GPS, payment provider payloads, OTPs, tokens, and free-text support notes from all non-audit operational records.

## API Contract

All routes are versioned under `/v1` and must have generated OpenAPI schemas. All state-changing requests require the `Idempotency-Key` header, authenticated actor context, expected object version when mutating existing state, and a structured audit record. `X-Request-ID` is optional caller correlation: ingress generates it when absent and every response returns it as the response `X-Request-ID` header and problem/detail `correlation_id`. Operator/owner/admin routes may use `X-Zapna-Tenant-ID` only under the V2-004 membership-selection rules; customer and system routes derive tenant context from authenticated membership or persisted objects. Responses use UTC timestamps and stringified integer paise for money. Errors use problem details with fields `type`, `title`, `status`, `code`, `detail`, `correlation_id`, `retriable`, and optional `field_errors`.

Mutating HTTP idempotency uses only the shared V2-004 `idempotency_record` table with primary key `(tenant_id, scope, key)`. The `Idempotency-Key` header supplies `key`; the server computes canonical `request_hash`, stores successful response bodies and resource refs in the shared record, replays matching hashes from that record, and fails conflicting canonical `request_hash` reuse with V2-004 `409 idempotency.key_reuse`. Delivery-owned tables do not store idempotency keys, request hashes, replay markers, or response state. V2-028 registers these HTTP scopes: `delivery.quote.create`, `delivery.slot_hold.create`, `delivery.slot_hold.release`, `delivery.selection.confirm`, `delivery.dispatch_ready.mark`, `delivery.slot.close`, `delivery.stock_review.retry`, `delivery.stock_review.resolve`, `delivery.cancellation_preview.create`, and `delivery.force_cancel.commit`.

Common problem codes: `delivery.auth_required`, `delivery.forbidden`, `delivery.rate_limited`, `delivery.validation_failed`, `idempotency.key_reuse`, `delivery.version_conflict`, `delivery.quote_stale`, `delivery.outlet_unavailable`, `delivery.address_unserviceable`, `delivery.stock_check_unavailable`, `delivery.rider_capacity_unavailable`, `delivery.slot_full`, `delivery.slot_cutoff_passed`, `delivery.slot_hold_expired`, `delivery.slot_hold_not_active`, `delivery.dispatch_blocked`, `delivery.recovery_gate_disabled`, `delivery.step_up_required`, `delivery.approval_required`, `delivery.provider_unavailable`, and `delivery.internal_error`.

### Schema Fragments

`DeliveryOptionV1` fields: `mode` enum `express|scheduled`, optional `tier` enum `express_30|express_60`, `available` boolean, `unavailable_reason` nullable safe code, `quote_id`, `quote_version`, `expires_at`, `fee_paise`, `premium_paise`, `promise_deadline`, `required_versions` object with `checkout_version`, `cart_snapshot_id`, `address_version`, `zone_version_id`, `pricing_snapshot_id`, `stock_snapshot_id`, and `rider_capacity_snapshot_id`.

`DeliverySlotSummaryV1` fields: `slot_id`, `slot_version`, `starts_at`, `ends_at`, `cutoff_at`, `dispatch_at`, `available_capacity_bucket` enum `available|limited|full`, `status` enum `open|full|cutoff_passed|closed|disabled`, and safe `unavailable_reason`.

`RecoveryEffectV1` fields: `order_id`, `previous_state`, `next_state`, `adjustment_event_id`, `refund_intent_id`, `customer_consent_required`, `customer_message_template_id`, `audit_id`, and `event_id`.

### Endpoint Contracts

| Endpoint | Actor and Permission | Request Schema | Success Response | Status and Problem Codes | Idempotency, Pagination, Locking, Versioning |
|---|---|---|---|---|---|
| `POST /v1/customer/delivery/options/quote` | Customer with checkout write access. | `DeliveryQuoteRequestV1`: `checkout_intent_id`, `cart_snapshot_id`, `address_id`, `address_version`, optional `requested_modes`, `client_timezone`, `client_seen_quote_version`. | `200 DeliveryQuoteResponseV1`: `quote_id`, `quote_version`, `expires_at`, `options[] DeliveryOptionV1`, `fallback_handoff`, `safe_unavailable_reasons[]`. | `200`, `400`, `401`, `403`, `409 delivery.quote_stale`, `422 delivery.address_unserviceable`, `429`. | Requires `Idempotency-Key`; scope `delivery.quote.create`; shared record stores response and `quote_id`. No pagination. Server reloads canonical checkout/cart/address and records immutable quote versions. |
| `GET /v1/customer/delivery/slots` | Customer with checkout read/write access. | Query `quote_id`, `quote_version`, `start_date`, `end_date`, optional `cursor`, `page_size` max 50. | `200 DeliverySlotListResponseV1`: `slots[] DeliverySlotSummaryV1`, `next_cursor`, `quote_version`, `server_time`. | `200`, `400`, `401`, `403`, `404 delivery.quote_stale`, `409 delivery.version_conflict`, `422 delivery.scheduled_unavailable`. | Cursor is opaque and scoped to quote/address/version. No locks; availability is advisory until hold create row-locks the slot. |
| `POST /v1/customer/delivery/slot-holds` | Customer with checkout write access. | `SlotHoldCreateRequestV1`: `quote_id`, `quote_version`, `slot_id`, `slot_version`, `checkout_intent_id`. | `201 SlotHoldResponseV1`: `hold_id`, `hold_version`, `slot_id`, `slot_version`, `expires_at`, `state=active`, `server_time`. | `201`, `400`, `401`, `403`, `404`, `409 delivery.slot_full|delivery.slot_cutoff_passed|delivery.quote_stale|delivery.version_conflict`, `422 delivery.stock_check_unavailable`, `429`. | Requires `Idempotency-Key`; scope `delivery.slot_hold.create`; shared record stores response and `hold_id`. Locks `delivery_slot FOR UPDATE`; increments `hold_count` only in the same transaction as hold insert. |
| `DELETE /v1/customer/delivery/slot-holds/{hold_id}` | Customer who owns the hold checkout. | `SlotHoldReleaseRequestV1`: `hold_version`, optional `reason=customer_released`. | `200 SlotHoldResponseV1` with terminal `state=released` or existing terminal state. | `200`, `401`, `403`, `404`, `409 delivery.version_conflict`. | Requires `Idempotency-Key`; scope `delivery.slot_hold.release`; shared record stores response and `hold_id`. Locks hold and slot; decrements `hold_count` at most once. |
| `POST /v1/system/delivery/confirm-selection` | Checkout service only. | `ConfirmSelectionRequestV1`: `checkout_intent_id`, `order_id`, `order_version`, `quote_id`, `quote_version`, `selection` object with `mode`, optional `tier`, optional `slot_id`, optional `hold_id`, `pricing_snapshot_id`, `cart_snapshot_id`, `address_version`, `expected_selection_version`. | `200 ConfirmSelectionResponseV1`: `selection_id`, `selection_version`, `mode`, `tier`, `slot_id`, `promise_deadline`, `dispatch_at`, `fee_paise`, `premium_paise`. | `200`, `400`, `401`, `403`, `404`, `409 delivery.quote_stale|delivery.slot_hold_expired|delivery.slot_hold_not_active|delivery.version_conflict`, `422 delivery.rider_capacity_unavailable|delivery.stock_check_unavailable|delivery.outlet_unavailable`. | Requires `Idempotency-Key`; scope `delivery.selection.confirm`; checkout confirm attempt ID may be used as the header value; shared record stores response and `selection_id`. Scheduled confirm locks hold and slot, consumes exactly one active hold, decrements hold count, increments confirmed count, and writes selection once. |
| `POST /v1/system/delivery/orders/{order_id}/dispatch-ready` | System worker with job scope. | `DispatchReadyRequestV1`: `selection_version`, `dispatch_order_version`, `assignment_request_id`, `promise_deadline`, `validation_state=dispatch_validated`. | `202 DispatchReadyResponseV1`: `dispatch_order_id`, `state=rider_assignment_pending`, `assignment_request_id`. | `202`, `401`, `403`, `404`, `409 delivery.version_conflict`, `422 delivery.dispatch_blocked`, `503 delivery.provider_unavailable`. | Requires `Idempotency-Key`; scope `delivery.dispatch_ready.mark`; shared record stores response and `dispatch_order_id`. Requires `delivery.live_dispatch.enabled` for live assignment. Must not advance blocked states. |
| `GET /v1/operator/delivery/slots` | Operator with `delivery.dispatch.read`. | Query `outlet_id`, `from`, `to`, optional `state`, `blocker_reason`, `cursor`, `page_size` max 100. | `200 OperatorSlotListResponseV1`: redacted slots, counts, blockers, `next_cursor`, `dashboard_version`. | `200`, `400`, `401`, `403`, `429`. | Read-only. Cursor scoped to tenant/outlet and filters. No customer PII beyond redacted order references. |
| `POST /v1/operator/delivery/slots/{slot_id}/close` | Operator supervisor with `delivery.slot_capacity.write`. | `CloseSlotRequestV1`: `slot_version`, `reason_code`, `release_active_holds` boolean, `confirmed_order_policy` enum `deny_if_confirmed|require_customer_consent|force_cancel_with_approval`, optional `approval_id`, optional `step_up_token`. | `200 CloseSlotResponseV1`: `slot_id`, `previous_state`, `next_state`, `released_hold_count`, `affected_order_count`, `effects[] RecoveryEffectV1`. | `200`, `401`, `403`, `409 delivery.version_conflict`, `422 delivery.approval_required|delivery.step_up_required|delivery.recovery_gate_disabled`. | Requires `Idempotency-Key`; scope `delivery.slot.close`; shared record stores response and `slot_id`. Locks slot. Releasing active holds decrements once. Confirmed order effects require approval and recovery gates. |
| `POST /v1/operator/delivery/stock-review/{case_id}/retry` | Operator with `delivery.dispatch.recover`. | `StockReviewRetryRequestV1`: `case_version`, `reason_code`, optional `backoff_override_seconds`. | `202 StockReviewRetryResponseV1`: `case_id`, `case_version`, `state=retrying`, `attempt_id`, `next_attempt_at`. | `202`, `401`, `403`, `404`, `409 delivery.version_conflict`, `422 delivery.recovery_gate_disabled`. | Requires `Idempotency-Key`; scope `delivery.stock_review.retry`; shared record stores response and `case_id`. Does not override stock; enqueues canonical validation. |
| `POST /v1/operator/delivery/stock-review/{case_id}/resolve` | Operator supervisor plus required domain capability. | `StockReviewResolveRequestV1`: `case_version`, `resolution_type` enum `canonical_stock_confirmed|stock_unavailable|substitution_consented|partial_refund_approved|cancel_refund_approved`, `evidence_ref`, optional `customer_consent_ref`, optional `adjustment_event_id`, optional `refund_intent_id`, `approval_id`, `step_up_token`. | `200 StockReviewResolveResponseV1`: `case_id`, `previous_state`, `next_state`, `effects[] RecoveryEffectV1`. | `200`, `401`, `403`, `404`, `409 delivery.version_conflict`, `422 delivery.step_up_required|delivery.approval_required|delivery.recovery_gate_disabled|delivery.invalid_resolution`. | Requires `Idempotency-Key`; scope `delivery.stock_review.resolve`; shared record stores response and `case_id`. Requires fresh step-up and approval for customer-impacting outcomes. Cannot transition to dispatch validated without fresh canonical stock confirmation. |
| `POST /v1/operator/delivery/orders/{order_id}/cancellation-preview` | Operator/support with case-bound recovery permission. | `CancellationPreviewRequestV1`: `order_version`, `case_id`, `reason_code`, `line_policy`, `delivery_fee_policy`, `premium_policy`. | `200 CancellationPreviewResponseV1`: `preview_id`, `expires_at`, `estimated_refund_intents[]`, `adjustment_events[]`, `inventory_effects[]`, `customer_message_template_id`, `requires_approval`, `requires_step_up`. | `200`, `401`, `403`, `404`, `409 delivery.version_conflict`, `422 delivery.recovery_gate_disabled`. | Requires `Idempotency-Key`; scope `delivery.cancellation_preview.create`; shared record stores response and `preview_id`. No order mutation; preview audit is recorded. |
| `POST /v1/operator/delivery/orders/{order_id}/force-cancel` | Support supervisor or operator supervisor with `delivery.force_cancel`, case, approval, and step-up. | `ForceCancelRequestV1`: `order_version`, `preview_id`, `case_id`, `reason_code`, `approval_id`, `step_up_token`, `customer_message_template_id`. | `200 ForceCancelResponseV1`: `order_id`, `previous_state`, `next_state`, `refund_intents[]`, `adjustment_event_id`, `audit_id`, `events[]`. | `200`, `401`, `403`, `404`, `409 delivery.version_conflict|idempotency.key_reuse`, `422 delivery.step_up_required|delivery.approval_required|delivery.recovery_gate_disabled|delivery.preview_expired`. | Requires `Idempotency-Key`; scope `delivery.force_cancel.commit`; shared record stores response and `order_id`/handoff refs. Requires preview match, fresh step-up, and dual-control when refund exposure exceeds the configured pilot threshold. Writes immutable audit and V2-003/V2-012 handoff refs only. |

## State Machines

### Slot Hold

`active -> confirmed`

`active -> released`

`active -> expired`

Duplicate confirm/release/expire observes the existing terminal state. Mutating HTTP replay/conflict decisions come only from V2-004 `idempotency_record`.

### Scheduled Dispatch Order

`scheduled_waiting_for_dispatch -> dispatch_stock_validation_pending -> dispatch_validated -> rider_assignment_pending`

Blocked states:

- `dispatch_blocked_stock_unknown`
- `dispatch_blocked_stock_unavailable`
- `dispatch_blocked_store_closed`
- `dispatch_blocked_payment`
- `dispatch_blocked_no_rider`

Forbidden:

- `dispatch_blocked_stock_unknown -> rider_assignment_pending`
- `dispatch_blocked_store_closed -> rider_assignment_pending`
- `scheduled_waiting_for_dispatch -> rider_assigned`

### Express SLA Action

`monitoring -> at_risk -> breached -> refund_intent_created -> refund_reconciled`

Alternates: `not_eligible`, `downgraded_with_refund`, `cancelled_with_refund`, `operator_waived_only_when_policy_allows`.

## Background Jobs and Async Work

| Job | Trigger | Idempotency | Production Gate |
|---|---|---|---|
| `delivery-slot-generator` | daily per outlet | tenant + outlet + template + service date | slot flags |
| `delivery-slot-hold-reaper` | every minute | hold + expires_at | always on for created holds |
| `scheduled-slot-dispatcher` | every minute | slot + dispatch_at | `delivery.scheduled_dispatch.enabled` and `delivery.live_dispatch.enabled` for live assignment |
| `scheduled-stock-validation-retry` | case backoff | case + attempt | recovery stays on for paid orders |
| `express-dispatch-orchestrator` | express ready | order + tier + selection version | live dispatch gate |
| `express-sla-monitor` | every 30 seconds | order + action type | monitor can run; live refund execution gated |
| `delivery-reconciliation-sweep` | every 15 minutes | tenant + cursor | always on for in-flight recovery |

## Operator and Support Recovery Mutations

Recovery APIs are part of the V2-028 backend contract, but production mutation enablement is gated. Mock/staging may exercise the full contract with fake payment, stock, notification, and audit adapters. Production requires the gate evidence in this spec.

| Mutation | Preconditions | Permission and Approval | State Transition and Side Effects | Idempotency and Rollback | Denied Cases |
|---|---|---|---|---|---|
| Retry stock review | Active `delivery_stock_review_case`; order still paid or fulfillment eligible; case outlet matches actor scope. | `delivery.dispatch.recover`; no step-up if retry does not affect customer promise. | Case `open -> retrying`; enqueue stock validation; emit `delivery.stock_review_retried.v1`; no customer message unless aged threshold is crossed. | HTTP idempotency uses scope `delivery.stock_review.retry`; rollback cancels queued retry only if not started. | Closed case, wrong outlet, no canonical stock port, recovery gate disabled. |
| Resolve stock review as confirmed | Fresh canonical V2-024 stock confirmation for all required lines; no stale reservation evidence. | Supervisor plus domain stock capability; step-up max age 5 minutes; approval evidence required. | Case `awaiting_operator -> resolved_confirmed`; dispatch order `dispatch_blocked_stock_unknown -> dispatch_validated`; emit recovery action and audit. | HTTP idempotency uses scope `delivery.stock_review.resolve`; rollback reopens case only before rider assignment request. | Manual assertion without canonical stock evidence, stale step-up, conflicting stock version, wrong tenant/outlet. |
| Resolve stock review as unavailable/substituted/partial | Canonical unavailable result or customer consent/approved adjustment path. | Supervisor plus support or commerce capability; step-up max age 5 minutes; approval evidence required for refunds/adjustments. | Case moves to `resolved_unavailable`, `resolved_substituted`, or `resolved_partial_refund`; writes `order_adjustment_event` or `refund_intent` refs; customer notification required. | HTTP idempotency uses scope `delivery.stock_review.resolve`; rollback uses compensating adjustment/refund intent, never deletes audit. | Missing customer consent when required, missing adjustment/refund ref, closed invoice boundary without V2-040 approval. |
| Close slot before cutoff | Slot open; expected slot version matches. | `delivery.slot_capacity.write`; supervisor required if holds exist. | Slot `open -> closed`; active holds released; customers with holds receive slot unavailable/refetch message. | HTTP idempotency uses scope `delivery.slot.close`; rollback may reopen only before cutoff and only if no affected confirmed orders were changed. | Cutoff passed without recovery approval, confirmed orders affected with `deny_if_confirmed`, wrong outlet. |
| Close slot with confirmed orders | Slot has confirmed orders and cannot be fulfilled as promised. | Supervisor, support case, current step-up, approval ID, and dual-control for customer-impacting changes. | Slot `open/full -> closed_for_recovery`; each affected order moves to consented move, downgrade/refund, or cancel/refund path; emits recovery action and notifications. | One recovery batch ID per slot close. Rollback requires compensating move/refund actions; cannot silently restore promise. | No support case, missing customer consent for paid move, refund gate disabled without pending intent handling. |
| Cancellation preview | Order exists; actor has case-bound access. | Operator/support recovery read permission. | No order mutation; writes preview audit and returns expected adjustment/refund/customer-message effects. | Preview ID expires after 15 minutes. Rollback not needed because read-only. | Wrong tenant/outlet, no support case, order already terminal. |
| Force cancel | Fresh preview, order version unchanged, case open, cancellation reason allowed. | Support supervisor or operator supervisor with `delivery.force_cancel`; step-up max age 5 minutes; dual-control above pilot refund exposure threshold. | Order handoff to V2-003 cancellation path; writes refund-intent refs through V2-012, adjustment refs through commerce, notification enqueue, immutable audit. | HTTP idempotency uses scope `delivery.force_cancel.commit`; rollback uses V2-003/V2-012 compensating flows only. | Preview expired, no approval, no step-up, payment/refund provider outage without pending-intent path, invoice boundary lacks V2-040 approval. |
| Express waiver | Breach candidate exists and policy allows waiver reason. | Support supervisor, support case, step-up max age 5 minutes, waiver policy version, immutable approval. | `express_sla_action -> operator_waived_only_when_policy_allows`; customer receives policy message; no refund intent created. | Business-unique waiver by order and approval; rollback creates refund intent if waiver is revoked. | Capacity failure class not allowed by policy, missing customer-visible reason, no approval, duplicate conflicting waiver. |

Dual-control means the approver must be a different authenticated user from the requester, with both actor IDs and permission snapshots recorded in audit. Pilot refund exposure threshold defaults to 50000 paise per order for local/staging tests; production threshold is a BLOCKED DECISION owned by Payments/Finance and Support Operations.

## Permissions Matrix

| Action | Allowed Actor | Object Predicate | Controls | Denied Tests |
|---|---|---|---|---|
| Quote delivery options | customer with checkout write | checkout belongs to user and tenant | rate limit, no exact rider/stock details | anonymous, other user, wrong tenant |
| Create slot hold | customer with checkout write | slot/outlet matches checkout | idempotency, row lock | full slot, cutoff passed, stale quote |
| Release own hold | customer owner | hold belongs to checkout/user | terminal replay | other user, operator without recovery |
| Confirm selection | checkout service | checkout/order/quote/hold reload under tenant | idempotency, audit | direct customer/operator |
| Read operator delivery queue | operator with `delivery.dispatch.read` | tenant/outlet scope | redacted PII | customer, rider, wrong outlet |
| Manage slot template | operator manager with `delivery.slot_template.write` | tenant/outlet scope | expected version, audit | read-only, wrong outlet |
| Close slot | operator supervisor with `delivery.slot_capacity.write` | slot outlet scope | reason, step-up if confirmed orders affected | non-supervisor |
| Retry stock validation | operator with `delivery.dispatch.recover` | active case outlet scope | audit, no stock override | customer, rider |
| Resolve stock review | supervisor plus domain capability | case order outlet scope | adjustment/refund links when needed | missing domain capability |
| Force cancel | supervisor/support with `delivery.force_cancel` | order outlet or support case | preview, fresh step-up, audit | stale step-up, no case |
| Replay job | SRE with `delivery.job.replay` | limited tenant/case scope | reason, immutable audit | tenant operator |

Step-up tokens for `Close slot with confirmed orders`, `Resolve stock review`, `Force cancel`, and `Express waiver` must be single-use, target-bound to the action and object ID, and no older than 5 minutes at commit time. If step-up, approval, audit write, or permission proof is unavailable, the mutation fails closed with `delivery.step_up_required`, `delivery.approval_required`, or `delivery.audit_unavailable`.

## Security and Privacy

- All tenant-scoped tables require RLS.
- Tenant is derived from persisted checkout, order, slot, hold, or case rows.
- Clients cannot provide authoritative tenant, outlet, zone, stock, rider, or price facts.
- Logs and metrics exclude exact address text, full coordinates, raw rider GPS, raw payment provider payloads, OTPs, tokens, and support notes.
- Customer responses do not expose exact stock quantities, exact rider location, or internal provider errors.
- Operator rider data uses V2-015 privacy-filtered projection.
- Support access requires a case or object relationship.

## Failure Modes

| Failure | Required Behavior | Recovery | Required Test |
|---|---|---|---|
| Slot fills between quote and hold | Return `delivery.slot_full`; no count change. | Customer chooses another slot. | last-capacity concurrency |
| Hold expires before confirm | Reject with `delivery.slot_hold_expired`; decrement once. | Requote. | reaper/confirm race |
| Dispatcher crash mid-slot | Replay resumes from persisted statuses. | Re-run dispatcher. | crash/retry |
| Stock validation timeout | Set stock unknown; block assignment. | Retry, approved stock confirmation, substitution, consented partial, or refund. | Agent 6 P0 regression |
| Store closes after payment | Block fulfillment and rider assignment. | Reopen/retry, consented move, downgrade/refund, cancel/refund. | store-closed state |
| No rider before express capture | Reject express without premium charge. | Requote standard/scheduled. | rider capacity race |
| No rider after express capture | Block assignment; premium refund intent when SLA impossible. | Retry, downgrade, cancel. | refund dedupe |
| SLA monitor runs twice | Reuse existing SLA action and refund intent. | Reconciliation sweep. | duplicate worker |
| SLA refund gate disabled | Record action and pending refund intent state; do not execute live provider refund. | Support/payment approval. | flag-off refund |
| Feature flag disabled mid-flow | Block new entry points; keep recovery workers active. | Drain or resolve in-flight orders. | rollback drill |

## Edge Cases

- Slot crosses midnight.
- Outlet timezone changes before future slot generation.
- Address changes after slot hold.
- Cart changes after quote.
- Quote expires during confirm.
- Slot cutoff passes while confirm is in flight.
- Rider battery drops below threshold after precheck.
- OSRM graph changes after quote.
- Tenant or outlet suspended while holds exist.
- Operator force-cancel races dispatcher.
- Duplicate webhook or retry creates duplicate refund request.

Expected results:

| Edge Case | Expected Outcome | Required Test Oracle |
|---|---|---|
| Slot crosses midnight | Store local `starts_at` and `ends_at` convert to UTC with `starts_at < ends_at`; service date remains the local start date; cutoff and dispatch are computed from local start then stored UTC. | Fixed timezone fixture with slot `23:30-00:30` and expected UTC timestamps. |
| Outlet timezone changes before future slot generation | Existing generated slots keep stored UTC timestamps and template timezone version; new generation uses the new template version only after operator audit. | Fixture proving old slots unchanged and new slots use updated timezone. |
| Address changes after slot hold | Confirm rejects with `delivery.quote_stale`; hold remains active until released/expired; no confirmed count change. | Hold plus address version mismatch. |
| Cart changes after quote | Confirm rejects with `delivery.quote_stale`; customer must re-quote; no premium or delivery fee charged by V2-028. | Cart snapshot mismatch. |
| Quote expires during confirm | Confirm reloads server time and rejects if expired before commit; no hold count drift. | Race fixture with quote expiry at transaction boundary. |
| Slot cutoff passes while confirm is in flight | If transaction locks before cutoff and all versions match, confirm may commit; if lock is acquired at/after cutoff, reject with `delivery.slot_cutoff_passed`. | Boundary test with server-time freeze. |
| Rider battery drops below threshold after precheck | Assignment blocks with `delivery.rider_assignment_blocked`; if express SLA becomes impossible, premium refund intent path applies. | Rider capacity stale snapshot fixture. |
| OSRM graph changes after quote | Confirm rejects with `delivery.quote_stale`; client must refetch quote. | Zone/graph version mismatch. |
| Tenant or outlet suspended while holds exist | New quote/hold disabled; active holds remain until release/expiry; confirmed paid orders enter recovery path. | Suspension fixture with active hold and paid order. |
| Operator force-cancel races dispatcher | Row/version lock allows only one terminal transition; loser gets `delivery.version_conflict` and refetches. | Concurrent force-cancel/dispatch test. |
| Duplicate webhook or retry creates duplicate refund request | Unique refund-intent key returns existing intent and does not create provider duplicate. | Duplicate worker/webhook fixture. |

## UI State Contract

V2-028 does not implement customer app screens, operator dashboard shells, picker UI, rider UI, or visual components. It owns backend state contracts, problem codes, redacted view models, and test fixtures that downstream UI owners consume.

Customer view models must expose delivery options, quote expiry, scheduled slot countdown, slot full, slot expired, cutoff passed, outlet closed, express unavailable, stock-check delayed, express downgraded, express premium refund pending, cancellation/support escalation, and stale-refetch states through explicit response fields and problem codes.

Operator view models must expose slot list, slot detail, stock review cases, express in-flight and SLA risk, rider assignment blockers, messages sent, refund intent status, disabled production action reasons, recovery preview effects, and permission-denied reasons through redacted API responses.

Contract fixtures must cover first load, empty, filtered empty, stale, websocket disconnected/refetch-required, permission denied, rate limited, idempotent replay, conflict, success, failure, aged stock review, refund provider unavailable, and flag-disabled states. V2-028 acceptance requires backend fixture tests only; downstream UI implementation tests belong to the owning customer/operator app specs.

## APIs, Events, Analytics, and Notifications

### Event Schema Contracts

All events are published through the V2-051 event outbox. Payloads must exclude exact address text, full coordinates, raw rider GPS, payment tokens, raw provider payloads, OTPs, and free-text support notes. Event consumers must treat events as notifications and refetch authoritative state from owning APIs.

| Event | Producer | Consumers | Idempotency Key | Retention | Required Payload Fields |
|---|---|---|---|---|---|
| `delivery.slot_hold_created.v1` | Slot hold API | Checkout, analytics, support timeline | `hold_id:state_version` | `delivery_event_400d_redacted` | `event_id`, `occurred_at`, `tenant_id`, `outlet_id`, `checkout_intent_id`, `slot_id`, `hold_id`, `hold_version`, `expires_at`, `quote_id`, `correlation_id`. |
| `delivery.slot_hold_terminal.v1` | Hold release/reaper/confirm | Checkout, analytics, support timeline | `hold_id:terminal_state` | `delivery_event_400d_redacted` | `hold_id`, `slot_id`, `previous_state`, `next_state`, `terminal_reason`, `count_delta`, `actor_type`, `correlation_id`. |
| `delivery.dispatch_validation_completed.v1` | Scheduled dispatcher or express orchestrator | Picker handoff, rider assignment, support, analytics | `order_id:selection_version:validation_state` | `delivery_order_lifecycle_7y_minimal` | `order_id`, `selection_id`, `mode`, `slot_id`, `validation_state`, `blocker_reason`, `promise_deadline`, `dispatch_run_id`, `correlation_id`. |
| `delivery.stock_unknown.v1` | Stock validation worker | Operator recovery, support, analytics, alerting | `order_id:stock_snapshot_id:unknown_reason` | `delivery_support_case_3y_redacted` | `order_id`, `slot_id`, `case_id`, `line_count`, `unknown_reason`, `source_age_seconds`, `attempt`, `next_retry_at`, `safe_customer_state`, `correlation_id`. |
| `delivery.rider_assignment_blocked.v1` | Rider assignment handoff | Rider ops, support, SLA monitor, analytics | `order_id:selection_version:blocker_reason` | `delivery_order_lifecycle_7y_minimal` | `order_id`, `mode`, `tier`, `promise_deadline`, `blocker_reason`, `capacity_snapshot_id`, `customer_message_allowed`, `correlation_id`. |
| `delivery.express_sla_at_risk.v1` | Express SLA monitor | Notification service, support, analytics, alerting | `order_id:express_sla_at_risk` | `delivery_finance_linked_7y_minimal` | `order_id`, `tier`, `confirmed_for_fulfillment_at`, `sla_deadline`, `at_risk_at`, `latest_status`, `message_template_id`, `correlation_id`. |
| `delivery.express_sla_breached.v1` | Express SLA monitor | Refund intent adapter, notification service, support, analytics | `order_id:express_sla_breached` | `delivery_finance_linked_7y_minimal` | `order_id`, `tier`, `sla_deadline`, `breach_detected_at`, `refund_eligibility`, `waiver_policy_version`, `action_id`, `correlation_id`. |
| `delivery.express_refund_intent_created.v1` | V2-028 refund-intent handoff | Payments, finance, support, analytics | `order_id:express_premium_refund` | `delivery_finance_linked_7y_minimal` | `order_id`, `action_id`, `refund_intent_id`, `premium_paise`, `execution_gate`, `payment_fact_ref`, `correlation_id`. |
| `delivery.recovery_action_recorded.v1` | Recovery API | Support timeline, audit, analytics, alerting | `object_id:action_type:approval_id_or_request_key` | `delivery_support_case_3y_redacted` | `actor_id`, `actor_role`, `object_type`, `object_id`, `previous_state`, `next_state`, `reason_code`, `approval_id`, `step_up_id`, `audit_id`, `effects[]`, `correlation_id`. |
| `delivery.notification_enqueued.v1` | V2-028 notification adapter | Notification service, support timeline, analytics | `recipient_ref:template_id:object_id:state_version` | `delivery_event_400d_redacted` | `recipient_type`, `recipient_ref`, `template_id`, `channel`, `object_type`, `object_id`, `dedupe_key`, `not_before`, `expires_at`, `correlation_id`. |

Event publish failure is a write failure for state-changing mutations that require customer/support visibility. The mutation must fail closed unless the event outbox write succeeds in the same transaction as the state change.

### Notification Contract

V2-028 enqueues notification intents only; provider send, channel preference, and delivery receipts are owned by the notification service. Customer messages must never expose exact stock quantities, internal rider location, raw provider errors, or payment provider payloads.

| Trigger | Recipient | Channel | Template ID | Dedupe Key | Retry and Escalation | Audit |
|---|---|---|---|---|---|---|
| Stock unknown at dispatch | Operator group | Ops inbox plus optional push | `delivery_stock_unknown_operator_v1` | `case_id:stock_unknown` | Retry enqueue for 10 minutes; alert if case age exceeds 20 minutes. | `delivery.notification_enqueued.v1` |
| Stock check delayed after 5 minutes or promise at risk | Customer | In-app plus push if opted in | `delivery_stock_check_delayed_customer_v1` | `order_id:stock_delay:case_version` | Retry provider send per notification service; support task if no visible message after 10 minutes. | Customer-visible message ref required. |
| Rider assignment blocked | Operator/rider dispatcher | Ops inbox | `delivery_rider_assignment_blocked_v1` | `order_id:rider_blocked:selection_version` | Retry enqueue for 10 minutes; escalate to Rider Ops if promise deadline within 15 minutes. | Audit with blocker reason. |
| Express at risk | Customer and support timeline | In-app plus push if opted in | `delivery_express_at_risk_customer_v1` | `order_id:express_at_risk` | One customer message per at-risk action; support sees timeline immediately. | SLA action ID required. |
| Express premium refund pending | Customer and support timeline | In-app plus push if opted in | `delivery_express_refund_pending_customer_v1` | `order_id:premium_refund:refund_intent_id` | Repeat only on refund state change; support task if refund gate disabled over 24 hours. | Refund intent ID required. |
| Force cancel or consented downgrade | Customer and support timeline | In-app plus push if opted in | `delivery_recovery_outcome_customer_v1` | `order_id:recovery:effect_version` | Retry provider send per notification service; support call task if high-value order and no delivery receipt. | Adjustment/refund refs required. |

### Product Analytics Events

Analytics events are privacy-safe and cannot be used as operational source of truth. Required dimensions are limited to `tenant_id`, `outlet_id`, `mode`, `tier`, `safe_reason_code`, `slot_status`, `case_state`, `flag_state`, `app_surface`, and coarse `time_bucket`. Do not include exact address, coordinates, cart line names, rider IDs, payment IDs, support notes, or raw provider payloads.

| Event | When Emitted | Required Properties |
|---|---|---|
| `delivery_options_quote_viewed` | Quote response returned. | `quote_id`, `available_modes`, `safe_unavailable_reasons`, `duration_bucket`, `flag_state`. |
| `delivery_slots_displayed` | Slot list response returned. | `quote_id`, `visible_slot_count_bucket`, `first_slot_time_bucket`, `unavailable_reason`. |
| `delivery_slot_hold_created` | Hold created. | `hold_id`, `slot_id`, `ttl_bucket`, `capacity_bucket`. |
| `delivery_slot_hold_failed` | Hold rejected. | `slot_id`, `safe_reason_code`, `count_changed=false`. |
| `delivery_selection_confirmed` | Checkout confirms express or scheduled. | `selection_id`, `mode`, `tier`, `promise_bucket`, `premium_bucket`. |
| `delivery_express_rejected` | Express confirm rejected before capture. | `safe_reason_code`, `premium_charged=false`. |
| `delivery_delay_message_enqueued` | Delay/customer recovery message queued. | `template_id`, `mode`, `safe_reason_code`, `message_stage`. |
| `delivery_refund_pending_shown` | Premium refund pending state becomes customer-visible. | `refund_intent_state`, `premium_bucket`, `execution_gate`. |
| `delivery_support_escalation_created` | Support task/case created from delivery blocker. | `case_state`, `safe_reason_code`, `age_bucket`. |

## Observability

Metrics:

- `delivery_options_quote_total`
- `delivery_options_quote_duration_seconds`
- `delivery_slot_hold_total`
- `delivery_slot_hold_conflict_total`
- `delivery_slot_hold_expired_total`
- `delivery_slot_capacity_available`
- `scheduled_dispatch_lag_seconds`
- `scheduled_stock_validation_total`
- `scheduled_stock_validation_unknown_total`
- `scheduled_stock_validation_unknown_age_seconds`
- `delivery_dispatch_blocked_orders`
- `delivery_rider_assignment_fail_total`
- `express_sla_at_risk_total`
- `express_sla_breach_total`
- `express_sla_refund_intent_total`
- `delivery_store_closed_after_payment_total`

Allowed metric labels are `tenant_id`, `outlet_id`, `mode`, `tier`, `safe_reason_code`, `state`, `job_name`, `gate_state`, and `dependency_name`. `order_id`, `checkout_intent_id`, `hold_id`, `case_id`, address, coordinates, rider ID, customer ID, payment ID, and raw provider codes are forbidden metric labels. Any new label requires SRE approval and a cardinality review.

| Dashboard | Owner | Required Panels | SLO or Threshold |
|---|---|---|---|
| Delivery Quote Health | Fulfillment Platform | Quote rate, p95 duration, unavailable reasons, dependency failures. | Quote API p95 <= 800 ms excluding upstream provider time. |
| Scheduled Capacity and Holds | Fulfillment Platform plus Store Operations | Slot capacity, hold conflicts, expired holds, cutoff denials, oversubscription count. | Oversubscription = 0 always; hold p95 <= 250 ms. |
| Scheduled Dispatch and Stock | Fulfillment Platform plus Store Operations | Dispatch lag, stock unknown ratio, aged stock review cases, replay count. | Dispatch lag p95 <= 120 seconds; stock unknown aged >20 minutes = P0. |
| Express SLA and Rider Capacity | Fulfillment Platform plus Rider Operations | Rider capacity failures, at-risk count, breach count, refund-intent creation lag. | First-day pilot breach count >0 = P1; refund intent missing after 5 minutes = P1. |
| Recovery and Support | Support Operations plus Payments/Finance | Force-cancel previews, force-cancel commits, pending refund gates, waiver count, approval failures. | Pending refund gate over 24 hours requires support/payment escalation. |

Traces:

- `delivery.quote_options`
- `delivery.slot_hold.create`
- `delivery.selection.confirm`
- `delivery.slot.dispatch`
- `delivery.stock.validate`
- `delivery.rider.capacity_check`
- `delivery.rider.assign_request`
- `delivery.sla.evaluate`
- `delivery.refund_intent.create`
- `delivery.message.enqueue`

Alerts:

- P0: any order remains `dispatch_blocked_stock_unknown` more than 20 minutes after `dispatch_at`.
- P1: scheduled stock unknown ratio exceeds 2 percent for 10 minutes for a tenant/outlet.
- P1: scheduled dispatch lag p95 exceeds 120 seconds for 10 minutes.
- P1: express SLA breach count is greater than 0 during first-day pilot rollout.
- P1: premium refund action has no refund intent after 5 minutes when refund gate is enabled.
- P1: slot hold conflict rate exceeds 10 percent for 5 minutes.

Alert routing: P0 pages Fulfillment Platform primary and SRE immediately, then Store Operations if stock or slot state is involved. P1 routes to the owning dashboard team within 15 minutes and opens a support incident if any paid order is customer-impacting. Payment/refund alerts always notify Payments/Finance and Support Operations. Every alert must link to a runbook entry, dashboard, affected tenant/outlet, safe reason codes, and rollback decision owner.

## Testing Plan

Unit tests:

- Quote eligibility, slot generation, cutoff math, hold state machine, slot state, dispatch state, SLA deadline, paise serialization, reason-code mapping.

Integration tests:

- Postgres row locks, last-capacity holds, hold reaper, confirm consumes hold, dispatcher lock/replay, stock unknown fail-closed, express SLA action/refund-intent dedupe.

Contract tests:

- OpenAPI schemas, problem codes, generated clients, V2-012 refund fixture, V2-014 serviceability fixture, V2-015 rider capacity fixture, V2-024 stock fixture, V2-051 event fixture.

E2E tests:

- Scheduled quote/hold/confirm/dispatch, scheduled stock unknown, scheduled cancellation before cutoff, post-cutoff denial, express happy path in staging fake mode, express no rider before charge, express SLA breach refund intent.

Permission and abuse tests:

- Allow and deny cases for every permissions row, cross-tenant denial, same-tenant wrong-outlet denial, stale step-up denial, spoofed tenant payload denial, audit emission, rate limits for quote/hold churn.

Rollback tests:

- Disable quote/hold/dispatch/express flags, keep reaper and recovery active, verify no stale holds, no due slot without dispatch status, no stock unknown over threshold, no SLA breach without action.

Required deterministic fixtures:

| Fixture | Must Prove |
|---|---|
| `delivery_openapi_contract_v1` | Every endpoint request/response/problem schema validates, generated clients compile, required idempotency/version headers are enforced, and undocumented fields fail contract tests. |
| `delivery_event_contract_v1` | Every event in this spec validates against V2-051 schema fixtures, has producer/consumer/idempotency/retention metadata, and rejects PII-forbidden fields. |
| `express_sla_refund_oracle_v1` | `express_30` and `express_60` deadline, at-risk, breach, eligible, not-eligible, waiver, gate-disabled, downgrade, cancel, and duplicate-worker cases match the SLA decision table exactly. |
| `recovery_mutation_oracle_v1` | Retry, resolve confirmed, resolve unavailable, close slot, cancellation preview, force cancel, and waiver cases produce the exact states, adjustment/refund refs, audit records, events, and denied errors in the recovery table. |
| `notification_contract_v1` | Template IDs, channel, dedupe keys, retry/escalation behavior, customer/support visibility, and audit refs match the notification contract. |
| `scheduled_offerability_oracle_v1` | Quote and slot-list decisions match the scheduled offerability matrix for flag off, stale quote, unserviceable address, full slot, cutoff, outlet unavailable, stock unknown, and fallback handoff. |
| `timezone_slot_oracle_v1` | Midnight-crossing slots and outlet timezone changes produce the expected UTC timestamps and unchanged existing generated slots. |
| `rollback_recovery_oracle_v1` | Disabling quote/hold/dispatch/express flags blocks new entry points while hold reaper, recovery, audit, SLA action reconciliation, and refund-intent reconciliation stay active for in-flight paid orders. |

## Acceptance Criteria

- [ ] Delivery quote returns express/scheduled only when all local dependency interfaces pass.
- [ ] Quote and slot-list responses produce identical scheduled offerability decisions and safe unavailable reason codes for the same input versions.
- [ ] Scheduled slot hold cannot oversubscribe under concurrent requests.
- [ ] Confirm consumes exactly one active hold or rejects without count drift.
- [ ] Scheduled dispatcher blocks picker and rider assignment for stock unknown.
- [ ] ERP/stock timeout regression proves unknown does not proceed as available.
- [ ] Express pre-capture rider capacity failure does not charge express premium.
- [ ] Express SLA deadline, at-risk threshold, breach threshold, refund eligibility, waiver behavior, duplicate-worker handling, audit outputs, event outputs, and customer messages match the SLA decision table for `express_30` and `express_60`.
- [ ] Express SLA breach creates one durable action and one premium-only refund intent under duplicate workers when the refund gate and eligibility allow it.
- [ ] Store closed after payment creates blocked state and deterministic recovery choices.
- [ ] Every API endpoint has generated OpenAPI fixtures for request schema, response schema, status codes, problem codes, idempotency, permissions, pagination where applicable, and version conflict behavior.
- [ ] Every event in the event schema table has producer, consumer, payload, idempotency key, retention class, privacy validation, and contract tests.
- [ ] Recovery mutations for retry, resolve, close slot, cancellation preview, force cancel, and waiver produce the exact precondition checks, state transitions, adjustment/refund/audit side effects, denied cases, and rollback behavior in this spec.
- [ ] Notification tests prove template ID, channel, dedupe, retry, escalation, customer/support visibility, and audit refs for every notification trigger.
- [ ] Backend UI state fixtures cover customer/operator view-model states; customer app implementation, operator dashboard shell implementation, and dashboard visual tests are not owned by V2-028.
- [ ] Metrics enforce allowed labels, cardinality guardrails, dashboard ownership, alert routing, and SLO thresholds.
- [ ] Timezone tests prove midnight-crossing slots and outlet timezone changes match the expected-result table.
- [ ] COD and 3PL flows are disabled.
- [ ] Multi-outlet and surge/subscription slot sharing are absent from implementation.
- [ ] Permissions, step-up, dual-control, observability, alert, runbook, rollout, and rollback tests pass.
- [ ] Production flags cannot be enabled without current gate evidence, named approvers, canary thresholds, abort criteria, rollback owner, support runbooks, and resolved BLOCKED DECISIONS.

## Rollout Plan

### Implementation Rollout

1. Ship schemas, DDL constraints, RLS, OpenAPI fixtures, local ports, fakes, event schemas, metrics, dashboards, and flags disabled.
2. Implement slot templates, slot generation, holds, hold reaper, migration tests, and concurrency tests.
3. Implement delivery quote, scheduled offerability, slot listing, and confirm selection against fakes.
4. Implement scheduled dispatcher with fake stock, fake order, fake serviceability, fake payment, and fake rider ports.
5. Run stock unknown P0 regression, recovery mutation oracle, notification oracle, and rollback recovery oracle.
6. Implement express eligibility, rider capacity precheck, SLA monitor, SLA/refund oracle, and refund-intent fake.
7. Enable staging scheduled quote/hold only for one internal tenant/outlet with production flags still disabled.
8. Enable staging scheduled dispatch with fake rider/stock adapters.
9. Enable staging express with fake rider and sandbox/fake refund-intent behavior.

### Production Gate Evidence Package

Production pilot remains disabled until every row has current evidence, named approver, evidence timestamp, expiry timestamp, rollback owner, and linked runbook.

| Gate | Required Evidence | Approver | Expiry |
|---|---|---|---|
| Launch readiness | V2-023 tenant/outlet go/no-go record, release version, rollback drill result, support staffing confirmation. | Launch readiness owner plus SRE. | 14 days. |
| Support operations | Runbooks for stock unknown, scheduled dispatch lag, no rider, force cancel, refund gate disabled, payment provider outage; support queue routing; escalation rota. | Support Operations. | 30 days. |
| Store operations | Pilot outlet hours, slot templates, staffing, store-closed recovery path, operator training evidence. | Store Operations. | 30 days. |
| Rider operations | First-party rider staffing, device/runtime readiness, capacity dashboard, no-rider escalation path. | Rider Operations. | 14 days. |
| Payments/Finance | Refund-intent handoff approval, provider refund execution evidence, premium liability policy, invoice/credit-note boundary approval. | Payments/Finance. | 30 days or until provider config changes. |
| Commerce/pricing | Production express premium, platform/store allocation, customer disclosure, tax snapshot approval. | Commerce and Finance. | 30 days or until commercial terms change. |
| Security/privacy | RLS tests, PII redaction tests, audit write tests, step-up/dual-control tests, retention class mapping. | Security/privacy owner. | 30 days. |
| Event/analytics | V2-051 accepted event schemas, dashboard owners, alert routing, privacy-safe analytics validation. | Fulfillment Platform plus SRE. | 30 days. |

### Canary Controls and Abort Criteria

| Stage | Duration | Traffic Cap | Enablement | Abort Criteria |
|---|---|---|---|---|
| Staging internal | Minimum 2 business days | Internal users only | Quote, hold, dispatch, express fake/sandbox. | Any P0, schema drift, event outbox loss, oversubscription, or unresolved stock unknown over 20 minutes. |
| Production shadow | Minimum 1 business day | 0 customer-visible offers | Read-only quote calculation and dashboard validation. | Quote mismatch over 1 percent, PII in logs/events, alert routing failure, dependency evidence expired. |
| Scheduled pilot | Minimum 3 business days | One tenant/outlet, max 10 percent eligible sessions, max 50 scheduled orders/day | Scheduled quote/slot/hold/confirm; live dispatch only after operations approval. | Oversubscription, dispatch lag p95 >120 seconds for 10 minutes, stock unknown ratio >2 percent for 10 minutes, support queue unstaffed, any paid order without recovery path. |
| Express pilot | Minimum 3 business days after scheduled pilot passes | One tenant/outlet, max 5 percent eligible sessions, max 25 express orders/day | Express offer, rider precheck, SLA monitor, premium refund intent. | Any first-day SLA breach, rider assignment fail >2 percent for 10 minutes, refund intent missing after 5 minutes when gate enabled, customer message failure, payment/refund outage. |
| Expansion | Requires prior stage postmortem-free exit | Cap approved per tenant/outlet | Scheduled before express unless operations approves otherwise. | Any unresolved P0/P1, expired gate evidence, rollback drill failure, or blocked decision reopened. |

Rollback owner is Fulfillment Platform incident commander with SRE as executor for flags. Rollback disables new quote, slot hold, scheduled dispatch, express offer, and live refund execution entry points, but keeps hold reaper, recovery APIs for in-flight paid orders, audit outbox, SLA action reconciliation, refund-intent reconciliation, and support visibility active.

### Required Runbooks

| Runbook | Must Include |
|---|---|
| Stock unknown over threshold | Detection query, customer-safe message, retry policy, operator action, escalation to inventory owner, rollback flag, incident severity. |
| Scheduled dispatch lag | Scheduler health checks, queue drain steps, manual replay limits, customer/support messaging, abort thresholds. |
| No rider | Rider capacity dashboard, dispatcher escalation, express downgrade/cancel decision, premium refund-intent path. |
| Force cancel | Preconditions, preview validation, step-up, dual-control, customer messaging, adjustment/refund refs, audit verification. |
| Refund gate disabled | Pending-intent queue, support message, Payments/Finance escalation, reconciliation checks, provider execution enablement checklist. |
| Payment provider outage | Capture/refund facts to trust, actions V2-028 may not take, customer messaging, retry/reconciliation owner. |

## Implementation Notes

- Use database row locks for slot capacity. Redis may only throttle or cache.
- Use integer paise for all money.
- Use server time only.
- Keep all provider and dependency behavior behind local interfaces.
- Do not call PhonePe PG directly from V2-028.
- Do not call map providers directly from V2-028.
- Do not let picker/rider assignment bypass V2-028 delivery validation.
- Do not hardcode customer silence as substitution consent.

## BLOCKED DECISIONS

The following decisions do not block local/fake/sandbox implementation, but they block production enablement. Production flags must remain disabled while any item is open.

| Owner | Required Decision | Engineering Gate |
|---|---|---|
| Commerce plus Payments/Finance | Production express premium amounts, platform/store allocation, tax treatment, customer disclosure, premium refund liability, waiver-eligible breach classes, and pilot dual-control refund exposure threshold. | Blocks `delivery.express.enabled`, live premium charging, waiver execution, and provider refund execution. |
| Payments/Finance plus V2-012 owner | Approval for live premium refund execution, reconciliation cadence, provider outage handling, and refund-intent-to-provider mapping. | Blocks live PhonePe PG/provider refunds; fake/sandbox refund intents may run. |
| Support Operations | Staffing model, support authority, recovery escalation matrix, force-cancel authority, customer contact policy, and support queue SLAs. | Blocks production operator/support recovery mutations and customer-impacting recovery actions. |
| Rider Operations | First-party rider staffing, capacity thresholds, device/runtime readiness, and no-rider escalation owner for the pilot outlet. | Blocks live rider assignment and customer-visible express promises. |
| Store Operations | Pilot outlet operating windows, slot templates, store-closed recovery policy, operator training, and manual runbook acceptance if operator route shell is not mounted. | Blocks production scheduled dispatch and slot recovery. |
| Launch Readiness / V2-023 owner | Tenant/outlet launch go/no-go, rollback drill acceptance, release evidence, and support coverage confirmation. | Blocks any production customer traffic for scheduled or express. |
| Security/Privacy plus V2-052 owner | Retention class acceptance, audit availability SLO, PII redaction evidence, RLS proof, and step-up/dual-control production configuration. | Blocks privileged recovery mutations and production event/analytics emission. |
| Catalog/Inventory, Pricing, Serviceability, and Order owners | Tenant-ready production evidence for V2-024 stock, V2-039 pricing, V2-014 serviceability, and V2-003 order saga handoff. | Blocks production quote/confirm/dispatch that depends on live upstream facts. |

## Definition of Done

Implementation done means V2-028 quote, slot, hold, dispatcher, stock unknown, rider handoff, express SLA, refund-intent handoff, operator recovery contracts, observability, and tests pass against local/fake/sandbox dependencies with production traffic flags disabled.

Production done means every BLOCKED DECISION is resolved with current evidence, live dispatch and refund flags are approved per tenant/outlet, support and rider operations are staffed, V2-023 launch readiness accepts the rollout, and rollback evidence proves in-flight recovery remains active.
