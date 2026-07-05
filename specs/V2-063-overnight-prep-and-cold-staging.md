---
spec_id: V2-063
title: Overnight Prep and Cold Staging
contract_status: blocked_dependency_gated_not_production_ready
production_enablement_status: disabled_by_default_ops_and_cold_chain_gated
source_v2_spec: specs_v2/V2-063-overnight-prep-and-cold-staging.md
worker_source: blocked_unblock_work/V2-063
generated_at: 2026-06-13
readiness_note: Ambient Phase A is a deterministic contract candidate only. Engineering and production remain gated until the blocked decisions and dependency acceptance evidence below are closed.
autonomous_decisions:
  - Keep overnight prep out of first launch by default.
  - Define only an ambient-only Phase A prep and dry-staging contract.
  - Keep cold-chain, frozen, fresh-loose, temperature-sensitive staging, COD, and customer-facing cold claims disabled.
  - Delegate reservations to V2-003, scheduled slots to V2-028, catalog/inventory authority to V2-024, picker app behavior to V2-016, rider behavior to V2-015, substitution/cold-chain policy to V2-059, and audit retention to V2-052.
official_sources_used: []
remaining_human_gates:
  - Product reclassification if V2-063 is ever made pilot-essential.
  - Store operations staffing, support coverage, staging capacity, and rollback owner approval.
  - Cold-chain legal/operations/evidence approval before chilled, frozen, fresh-loose, or other temperature-sensitive production use.
  - COD wastage/refusal policy before COD overnight prep.
feature_flags:
  overnight_prep.enabled: default false; blocks new checkout eligibility and dispatch when false.
  overnight_prep.operator_ui.enabled: default false; enables internal operator views only after permission and audit tests.
  overnight_prep.customer_status.enabled: default false; enables customer-safe status copy only after support runbook.
  overnight_prep.cold_staging.enforce: default false; must remain false until cold-chain production gates.
  overnight_prep.frozen.enabled: default false; must remain false until frozen gates.
  overnight_prep.cod.enabled: default false; must remain false until COD policy gates.
implementation_order:
  - V2-001/V2-004 platform baseline, V2-048 flags, V2-050 route compatibility, V2-051 events.
  - V2-003, V2-024, and V2-028 accepted contracts for order/reservation/catalog/scheduled slot authority.
  - Ambient-only V2-063 schema, APIs, jobs, events, permissions, audit, and tests behind disabled flags.
  - V2-016 and V2-015 picker/rider integration.
  - Internal single-outlet ambient dry run.
  - Production enablement only after remaining gates; cold-chain later as separate gated phase.
---

## Summary

V2-063 defines a conservative overnight preparation workflow for scheduled morning delivery orders. The only eligible slice in this unblock is ambient-only dry staging for prepaid storefront scheduled orders, behind disabled feature flags and dependent on upstream contracts.

The contract deliberately does not enable production overnight prep, cold-chain staging, frozen staging, fresh-loose staging, temperature-sensitive customer claims, COD handling, or food-safety/legal assertions. Those remain explicit production gates.

V2-063 starts after V2-028 has a confirmed scheduled slot and V2-003 has an order and reservation state. It ends when V2-015 accepts rider custody. It never replaces V2-003 reservation authority, V2-024 inventory authority, V2-028 slot authority, V2-059 substitution/cold-chain policy, or V2-052 audit/retention policy.

## MVP / Phase classification

V2-063 remains deferred growth scope and is not a pilot or first-launch requirement. First launch has no overnight prep by default.

Phase A, the only safe autonomous contract in this package, is ambient-only internal implementation behind disabled flags. It supports:

- Single tenant, single outlet unless V2-062 is accepted.
- Prepaid storefront scheduled orders only.
- Ambient packaged items only.
- Dry staging in ambient shelf locations.
- Stock reservation revalidation and expiry handling through V2-003.
- Cancellation, restock, refund-required adjustment, audit, observability, rollback, and ops runbooks.

Phase B is production enablement for ambient-only prep after all production operations gates pass.

Phase C covers chilled, frozen, fresh-loose, or any temperature-sensitive staging. It is not implementation-ready from this package.

## Goals

- Provide a deterministic ambient-only prep and dry-staging workflow without requiring founder questions.
- Keep all V2-063 behavior disabled by default.
- Preserve V2-003 stock reservation, re-reservation, and order adjustment invariants.
- Preserve V2-028 scheduled slot, cutoff, hold, and dispatch ownership.
- Preserve V2-024 catalog/listing/inventory checkout authority.
- Preserve V2-016 picker and V2-015 rider app ownership while defining V2-063 API expectations.
- Produce safe audit, metrics, traces, reconciliation, and runbook requirements.
- Make cold-chain and production enablement gates explicit rather than implied.

## Non-goals

- No first-launch or pilot dependency.
- No express, ASAP, pickup, ONDC, 3PL, subscription, multi-outlet, or COD overnight prep.
- No cold, chilled, frozen, hot-food, fresh-loose, or temperature-sensitive staging in the ambient slice.
- No temperature thresholds, food-safety/legal claims, calibrated hardware claims, or customer-facing cold-chain promises.
- No substitution policy invention; V2-059 remains authoritative.
- No generic CRUD surface; state transitions are domain-specific.
- No bypass of V2-052 safe audit, V2-048 flags, V2-050 route compatibility, or V2-051 event registration.

## Dependencies

Hard dependencies before ambient branch implementation:

| Spec | Required contract |
|---|---|
| V2-003 | Commerce order exists, active reservation attempt lineage, scheduled or extendable hold semantics, re-reservation after expiry, unknown stock fail-closed behavior, cancellation release/restock, and `order_adjustment_event`. |
| V2-024 | Active listing snapshot, MRP, UOM, quantity precision, barcode/GTIN/PLU validation, inventory balance authority, and unknown inventory unavailable semantics. |
| V2-028 | Scheduled slot templates, slot holds, cutoff, confirmed scheduled order binding, slot dispatch timing, and first-party delivery model. |
| V2-016 | Picker auth/device posture, scanner validation, offline queue, pack/stage/handoff screens, and live-server confirmation for handoff. |
| V2-015 | First-party rider assignment, arrival, handoff acceptance, route start, and no-COD default. |
| V2-048 | Server-side flags and safe-disable behavior. |
| V2-050 | Route namespace compatibility and generated client policy. |
| V2-051 | Event schema registry and replay-safe outbox behavior. |
| V2-052 | Safe audit, retention table bindings, denial audits, and no raw PII in audit/logs/metrics/traces. |

Conditional dependencies:

- V2-059 is required for any substitution beyond remove/refund and for all cold-chain behavior.
- V2-062 is required for multi-outlet tenants or outlet-specific stock/staging authorization beyond primary outlet.
- V2-038/V2-012/V2-040 are required for production refund, post-delivery/RTO, and invoice/credit-note closure where those flows are customer-facing.

## Source of truth and ownership

| Domain | Source of truth | V2-063 responsibility | Forbidden fallback |
|---|---|---|---|
| Scheduled slot, cutoff, slot binding | V2-028 | Store `delivery_slot_id`, derive prep times from accepted slot records, and fail closed if slot state is unavailable. | Client clock, operator text, or cached slot labels. |
| Order lifecycle, reservation lineage, cancellation, adjustment | V2-003 | Read exact order state, active reservation attempt, and `order_adjustment_event`; request owning mutations through V2-003 paths. | Local refund state, local order status, or direct inventory decrement. |
| Catalog/listing/inventory/barcode facts | V2-024 | Validate active listing snapshot, UOM, quantity precision, barcode/GTIN/PLU, MRP, and inventory authority before pick/stage/handoff. | Search results, ERP display, staff notes, or cached customer cart data. |
| Prep slot, prep batch, prep line, staged bag, handoff session, exception | V2-063 | Own the ambient prep/staging state machine, optimistic versions, idempotency keys, recovery visibility, and reconciliation outcomes. | Mutating V2-003/V2-024 facts directly or treating UI state as truth. |
| Picker session, device posture, scanner and offline behavior | V2-016 | Require registered picker device/session and reject stale/offline writes that no longer match server state. | Client-only scanner acceptance or offline queue authority. |
| Rider assignment and route custody after handoff | V2-015 | Validate assigned rider for handoff and stop owning custody once V2-015 accepts route start. | Manual rider name entry or unassigned token scan. |
| Feature flags | V2-048 | Read server-side flags for eligibility, UI exposure, cold-chain disabled routes, and recovery-only behavior after disable. | Client flags or stale local config. |
| API namespace and generated clients | V2-050 | Register `/v1` routes and stable error codes before any client release. | Undocumented routes or client-only contracts. |
| Event/outbox delivery | V2-051 | Produce replay-safe outbox events with registered schemas and idempotent event ids. | Ad hoc analytics logs as event truth. |
| Audit, retention, and privacy | V2-052 | Emit safe audit rows for every business-significant mutation and bind all V2-063 tables/events to retention. | Free-form notes, raw PII, tokens, or provider payloads. |
| Customer messaging | V2-063 notification intent plus approved customer copy key | Emit only safe notification intents with `customer_message_template_ref`, reason code, and order-safe status; notification delivery remains with the owning notification flow. | Free-form operator-written customer copy. |
| Rollback owner and production evidence | V2-063 production evidence bundle signed by launch governance | Require named owner refs and signed approval before enabling any production window. | Comments in code, chat approval, or unverified runbook links. |

## BLOCKED DECISIONS

- BD-063-001: Hard dependency acceptance evidence
  - Owner: Launch governance plus owners of V2-003, V2-024, V2-028, V2-016, V2-015, V2-048, V2-050, V2-051, and V2-052.
  - Required decision: Publish accepted dependency versions or registry records proving the V2-063 touched surfaces are accepted.
  - Engineering gate: No V2-063 implementation or production enablement may start until those records are linked in the production evidence bundle.
- BD-063-002: V2-003 fulfillment state compatibility
  - Owner: V2-003 order lifecycle owner.
  - Required decision: Confirm that `confirmed_for_fulfillment` is the accepted V2-003 enum for prep-dispatch eligibility, or publish an explicit compatibility table with the canonical enum name and transition guard.
  - Engineering gate: V2-063 dispatch, force-dispatch, and replay must fail closed unless the exact accepted state or compatibility table is available to the service.
- BD-063-003: Cold-chain production policy
  - Owner: Product, legal/food-safety operations, and V2-059 owner.
  - Required decision: Define temperature-sensitive item eligibility, evidence policy, hardware/process controls, customer claims, breach handling, retention, refund/RTO/invoice implications, and support runbook.
  - Engineering gate: `overnight_prep.cold_staging.enforce`, `overnight_prep.frozen.enabled`, all temperature-reading writes, and all cold-chain customer copy remain disabled until this decision is closed.

## Users / actors

| Actor | Role in ambient Phase A |
|---|---|
| Customer | Selects a scheduled slot and may see customer-safe prep status only after `overnight_prep.customer_status.enabled`. |
| Picker | Claims ambient prep batches, scans lines, packs/seals bags, assigns ambient shelf location, and confirms handoff. |
| Rider | Arrives at outlet, scans handoff token, accepts bag count, and starts route through V2-015. |
| Store operator | Configures disabled windows and ambient staging locations, monitors progress, resolves exceptions, and executes runbook actions. |
| Store owner/manager | Approves outlet enablement, staffing plan, staging capacity, rollback owner, and support coverage. |
| Support/platform staff | Case-scoped recovery, refund/reconciliation coordination, and job replay where capability allows. |
| System worker | Dispatches prep, revalidates stock, reconciles stuck states, emits events, and fails closed on missing authority. |

## User/system journeys

### Ambient scheduled order confirmation

1. Customer selects a V2-028 scheduled slot.
2. Checkout confirms only if `overnight_prep.enabled` is true for the tenant/outlet/slot and the cart contains ambient-eligible lines.
3. V2-003 creates the commerce order and active reservation attempt from authoritative V2-024 checkout snapshots.
4. Order stores `fulfillment_mode=scheduled` and `prep_mode=ambient_overnight` only after V2-028 confirms slot binding.
5. Customer copy remains normal scheduled delivery copy unless `overnight_prep.customer_status.enabled` is enabled.

### Prep dispatch

1. `overnight_prep_dispatcher` selects confirmed scheduled orders whose prep window opened.
2. Worker locks the V2-028 slot and V2-063 slot-prep row.
3. Worker revalidates order state, slot binding, active reservation attempt, listing snapshot, inventory target, MRP, UOM, quantity precision, and ambient eligibility.
4. Valid lines become prep lines. Unknown or unavailable stock creates a stock exception and blocks pick.
5. Worker creates idempotent ambient prep batches and emits `overnight_prep.prep_started` and `overnight_prep.batch_created`.

### Picker prep and dry staging

1. Picker fetches active batches through V2-016-owned app surfaces.
2. Picker claims one batch with idempotency key and expected version.
3. Picker scans line evidence; server accepts or rejects with stable result codes.
4. Picked ambient lines move to `picked_pending_stage`.
5. Picker creates sealed bags and assigns each bag to an active `ambient_shelf` staging location with locked capacity.
6. Bag enters `staged` only after all included lines have terminal prep outcomes.

### Rider handoff

1. V2-063 creates a handoff session for the assigned V2-015 rider.
2. Rider arrives and scans a short-lived server-minted token.
3. Server validates assignment, outlet, slot, bag state, expected version, token hash, and bag count.
4. Picker and rider both confirm bag count.
5. Custody changes to rider and V2-015 route start becomes the delivery authority.

### Exception recovery

1. Stock unknown, stock unavailable, staging capacity full, cancellation during prep, rider no-show, bag count mismatch, picker shortage, stale app version, or flag disable creates an exception row.
2. Operator resolves only with capability, object predicate, expected version, reason, case id where required, and audit.
3. Money, inventory, invoice, and delivery adjustments are emitted through the owning specs. V2-063 does not create independent refund truth.

## Functional requirements

### Scope and eligibility

- FR-063-A001: V2-063 is disabled unless `overnight_prep.enabled=true` for tenant, outlet, and slot template.
- FR-063-A002: First launch and pilot readiness must not require V2-063.
- FR-063-A003: Ambient Phase A supports only prepaid storefront scheduled delivery orders from V2-028.
- FR-063-A004: Express, ASAP, pickup, ONDC, 3PL, subscription-specific, COD, unassigned-slot, and multi-outlet-routed orders are ineligible.
- FR-063-A005: Every order must have the accepted V2-003 state `confirmed_for_fulfillment` before prep dispatch. No alias, inferred status, or client label is accepted unless BD-063-002 is closed with a published compatibility table.
- FR-063-A006: Every line must be `ambient` and must not be restricted, prescription, hot/prepared, cold-chain, frozen, fresh-loose, weighted-loose requiring final pick weight, high-fragility, or `do_not_prep_overnight`.
- FR-063-A007: Unknown listing, inactive listing, stale checkout snapshot, missing MRP for packaged goods, invalid UOM, invalid quantity precision, or unknown inventory blocks eligibility.
- FR-063-A008: If any line is ineligible, the order cannot enter ambient overnight prep unless the line is removed through V2-003/V2-059 adjustment behavior before confirmation.

### Prep windows and expiry

- FR-063-A020: Prep windows are tenant/outlet/slot-template scoped and disabled by default.
- FR-063-A021: A prep window stores order cutoff, pick start, target pick complete, handoff open, and handoff close as local minutes relative to V2-028 slot start.
- FR-063-A022: Window writes require `overnight_prep.window.write`, expected version, reason, and audit.
- FR-063-A023: A window cannot be enabled without at least one active ambient shelf location, `capacity_bags`, staffing plan reference, support coverage reference, and rollback owner reference.
- FR-063-A024: No default production window is created. Internal seed data may create disabled templates only.
- FR-063-A025: Dispatcher must not start before `prep_starts_at` and must not start after `handoff_close_at` without operator force-dispatch.
- FR-063-A026: Reservation validity must cover prep dispatch through `prep_starts_at + prep_reservation_grace_minutes`; otherwise the worker requests a new V2-003 attempt.
- FR-063-A027: Reusing an expired reservation attempt identity is forbidden; V2-063 must request a fresh V2-003 attempt instead of treating any body key as replay authority.
- FR-063-A028: Force-dispatch requires `overnight_prep.slot.force_dispatch`, support case id, reason code, expected slot version, the V2-004 `Idempotency-Key` header, and all normal order, slot, reservation, inventory, ambient eligibility, capacity, flag, and audit guards. It is denied for terminal, cancelled, handed-off, cold-chain, unknown-stock, or dependency-unaccepted slots.
- FR-063-A029: Pause requires `overnight_prep.slot.pause`, reason code, expected slot version, the V2-004 `Idempotency-Key` header, and a recovery action of `resume`, `cancel`, or `reconcile`. Pause blocks new batch assignment and new handoff token issuance but keeps support/operator recovery, cancellation, audit, and reconciliation paths visible.

### Stock reservation and pick authority

- FR-063-A040: No line can be picked without active V2-003 reservation evidence or a successful fresh reservation attempt for exact tenant, outlet, listing, UOM, and quantity.
- FR-063-A041: V2-024 `inventory_balance` and V2-003 reservation state are stock authority. Search, ERP display, customer cache, and operator text are not stock authority.
- FR-063-A042: `stock_validation_unknown` is not available stock and blocks pick, staging, and handoff.
- FR-063-A043: Pick confirmation moves the line to `picked_pending_stage` only after server scan validation accepts listing, barcode/GTIN/PLU, UOM, MRP, quantity, order line, reservation attempt, and expected version.
- FR-063-A044: Every inventory movement writes through V2-003/V2-024 owned functions or adjustment paths and must be reconciled to one terminal line outcome.

### Ambient staging and bags

- FR-063-A060: Phase A staging locations support only `ambient_shelf` and `exception_hold`.
- FR-063-A061: `ambient_shelf` must have positive `capacity_bags` and active status; `capacity_volume_liters` is optional.
- FR-063-A062: Capacity is decremented or reserved in a locked transaction before a bag enters `staged`.
- FR-063-A063: A bag requires server-generated id, label, order id, batch id, location id, bag index, expected version, and optional seal id.
- FR-063-A064: Bag labels must not contain customer name, phone, address, or raw order contents beyond a safe bag index and opaque order reference.
- FR-063-A065: Moving a bag requires `overnight_prep.staging_location.write` or `overnight_prep.pick.write` according to actor, expected version, reason, and audit.
- FR-063-A066: Temperature fields, readings, breach detection, and cold holds are inactive in Phase A and must return `feature_disabled` if called.
- FR-063-A067: Create/seal/stage bag requires `overnight_prep.bag.stage`, assigned picker session, registered device, batch assignment, expected batch and line versions, idempotency key, locked location capacity, ambient-only line set, seal evidence when supplied, and audit event `overnight_prep.bag_staged`. It is denied for wrong outlet, unassigned picker, stale version, capacity full, non-ambient line, unresolved line exception, duplicate bag index, or missing audit.

### Cancellation, refunds, and restock guards

- FR-063-A080: V2-028 cutoff policy remains authoritative for self-serve cancellation.
- FR-063-A081: Before prep starts, cancellation releases reservation through V2-003 and follows normal scheduled-order refund behavior.
- FR-063-A082: During picking, cancellation stops unpicked lines and requires picked ambient lines to be returned to shelf, discarded, or held for operator review before terminal reconciliation.
- FR-063-A083: After staging, customer self-serve cancellation is allowed only when V2-028 cutoff permits it, all lines are ambient restock-safe under the signed `restock_policy_ref` on the enabled prep window, and V2-003/V2-038 refund/release paths accept the adjustment.
- FR-063-A084: Store-caused cancellation, rider no-show, stockout, stale reservation, or staging capacity failure must not silently retain customer money. It must create or link to a V2-003 `order_adjustment_event` and downstream refund/reconciliation path.
- FR-063-A085: Removals that put the order below minimum order value require customer full-cancel choice when reachable; otherwise operator resolution must follow a signed runbook and adjustment event.
- FR-063-A086: Every picked line must end as handed off, returned to shelf, removed/refunded, cancelled/refunded, discarded, or reconciliation hold.
- FR-063-A087: `restock_policy_ref` must enumerate deterministic allowed outcomes for each ambient item class: `returned_to_shelf`, `discarded`, `removed_refund_pending`, `cancelled_refund_pending`, or `reconciliation_hold`. Free-form policy text is not executable.

### Cold-chain and temperature disablement

- FR-063-A100: `overnight_prep.cold_staging.enforce=false` blocks all non-ambient prep class eligibility.
- FR-063-A101: `overnight_prep.frozen.enabled=false` blocks frozen staging regardless of any catalog or operator setting.
- FR-063-A102: Temperature-reading routes, capabilities, metrics, and events are reserved and disabled in Phase A.
- FR-063-A103: The system must not generate customer-facing cold-chain claims, raw temperature displays, or cold-chain acceptance prompts from V2-063 Phase A.
- FR-063-A104: If an order contains a cold/frozen/fresh-loose/temperature-sensitive line, checkout must exclude overnight prep or require line removal before confirmation.

### Cold-chain SLA

- FR-063-A110: Phase A has no cold-chain SLA, no temperature custody promise, and no customer-facing food-safety claim. The only SLA is fail-closed exclusion of all non-ambient lines before checkout, dispatch, pick, stage, handoff, replay, and customer messaging.
- FR-063-A111: If a cold/frozen/fresh-loose/temperature-sensitive line is discovered after dispatch, the line and any containing bag move to `reconciliation_hold`; handoff and rider assignment are blocked until the owning order adjustment path removes/refunds/cancels the affected line or the order.
- FR-063-A112: Phase C cold-chain enablement must define temperature threshold, maximum out-of-range duration, evidence source, breach owner, customer copy, refund/RTO/invoice behavior, retention, and deterministic tests before any cold-chain flag may be true.

### Runbooks

- FR-063-A120: Each enabled outlet must have runbooks for dispatch lag, stock unknown, staging capacity full, picker shortage, rider no-show, bag count mismatch, customer cancellation during prep, refund-required adjustment, feature disable, and reconciliation mismatch.
- FR-063-A121: Runbooks must name owner, escalation contact, support hours, refund authority, rollback owner, and expected customer message source.
- FR-063-A122: Runbook acceptance is a production gate and cannot be satisfied by comments inside code.
- FR-063-A123: Customer message source must be an approved `customer_message_template_ref` and reason-code mapping in the signed runbook. V2-063 may emit notification intents only for those keys and must fail closed to internal-only status if the template ref is missing or disabled.

## Data model

All tenant-scoped tables require RLS, `tenant_id`, `outlet_id`, `created_at`, `updated_at`, optimistic `version`, audit fields, and retention binding before production.

### `overnight_prep_window`

Fields: `id`, `tenant_id`, `outlet_id`, `delivery_slot_template_id`, `enabled`, `phase`, `order_cutoff_minutes`, `pick_start_minutes`, `target_pick_complete_minutes`, `handoff_open_minutes`, `handoff_close_minutes`, `prep_reservation_grace_minutes`, `staffing_plan_ref`, `support_runbook_ref`, `rollback_owner_ref`, `restock_policy_ref`, `customer_message_template_ref`, `production_evidence_bundle_ref`, `version`.

Constraints:

- Unique `(tenant_id, outlet_id, delivery_slot_template_id)`.
- `phase='ambient_only'` for Phase A.
- `enabled=false` by default.
- Window ordering check: cutoff before pick start, pick start before target complete, target complete before handoff open, handoff open before handoff close.
- `restock_policy_ref`, `customer_message_template_ref`, and `production_evidence_bundle_ref` are required before `enabled=true` in production.

### `staging_location`

Fields: `id`, `tenant_id`, `outlet_id`, `code`, `location_kind`, `allowed_prep_classes`, `capacity_bags`, `capacity_volume_liters`, `status`, `version`.

Phase A constraints:

- `location_kind IN ('ambient_shelf','exception_hold')`.
- `allowed_prep_classes` subset of `['ambient']` for active shelf locations.
- `capacity_bags > 0`.
- Temperature min/max, calibration, and sensor metadata are not used in Phase A.

### `overnight_prep_slot`

Fields: `id`, `tenant_id`, `outlet_id`, `delivery_slot_id`, `window_id`, `status`, `prep_starts_at`, `target_pick_complete_at`, `handoff_open_at`, `handoff_close_at`, `dispatch_idempotency_record_scope`, `dispatch_idempotency_record_ref_hash`, `version`. The idempotency record fields are non-authoritative V2-004 references for support/audit only.

Unique: `(tenant_id, delivery_slot_id)`.

### `prep_batch`

Fields: `id`, `tenant_id`, `outlet_id`, `overnight_prep_slot_id`, `batch_kind`, `status`, `assigned_picker_id`, `total_lines`, `picked_lines`, `blocked_lines`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `version`.

Phase A `batch_kind='ambient'`.

### `prep_line`

Fields: `id`, `tenant_id`, `outlet_id`, `prep_batch_id`, `order_id`, `order_line_id`, `reservation_attempt_id`, `store_listing_id`, `inventory_balance_id`, `listing_version`, `prep_class`, `quantity_milliunits`, `quantity_decimal`, `uom`, `mrp_paise`, `selling_price_paise`, `status`, `picked_at`, `staged_at`, `terminal_outcome`, `version`.

Constraints:

- `prep_class='ambient'` in Phase A.
- Quantity uses string/decimal or integer milliunits according to V2-024; no floats.
- Unique `(tenant_id, order_line_id, prep_batch_id)`.

### `staged_bag`

Fields: `id`, `tenant_id`, `outlet_id`, `overnight_prep_slot_id`, `prep_batch_id`, `order_id`, `staging_location_id`, `bag_label`, `seal_id`, `bag_index`, `expected_bag_count`, `status`, `bag_staged_at`, `handoff_completed_at`, `version`.

### `handoff_session`

Fields: `id`, `tenant_id`, `outlet_id`, `overnight_prep_slot_id`, `delivery_slot_id`, `rider_id`, `status`, `handoff_token_hash`, `token_expires_at`, `expected_bag_count`, `picker_confirmed_bag_count`, `rider_confirmed_bag_count`, `started_at`, `completed_at`, `version`.

### `overnight_prep_exception`

Fields: `id`, `tenant_id`, `outlet_id`, `order_id`, `prep_batch_id`, `prep_line_id`, `staged_bag_id`, `handoff_session_id`, `exception_type`, `severity`, `status`, `required_resolution`, `resolved_by_actor_id`, `resolved_at`, `audit_reason_code`, `support_case_id`, `customer_visible`, `version`.

Phase A exception types: `stock_unavailable`, `stock_validation_unknown`, `staging_capacity_full`, `picker_understaffed`, `handoff_overdue`, `bag_count_mismatch`, `operator_cancelled`, `customer_cancelled`, `feature_disabled_inflight`, `reconciliation_mismatch`, `stale_reservation`.

## API contract

All paths are under `/v1`, use the platform problem envelope, include `request_id`, and require the V2-004 `Idempotency-Key` header plus shared `idempotency_record (tenant_id, scope, key)` for mutating HTTP replay. All mutations reload tenant/outlet/order relationships from server-owned rows.

API ownership:

- Producer: V2-063 fulfillment platform service.
- Consumers: customer order surface, operator dashboard, picker app, rider app, support/SRE tools, V2-051 outbox consumers, and V2-052 audit pipeline.
- Schema: OpenAPI under V2-050 route compatibility, with request/response fixtures for every route before client release.
- Error behavior: mutations return no partial success; they either commit state, audit, and outbox event in one transaction or return a stable error code with no state change.
- Privacy: request, response, audit, logs, metrics, and traces must exclude raw customer PII, raw tokens, exact GPS, raw provider payloads, sensitive barcode values, and free-form staff notes.

Every state-changing path requires the V2-004 `Idempotency-Key` header; body fields must not carry `idempotency_key` or any alternate replay authority. Mutation request bodies include `expected_version` where a row already exists, `reason_code` for operator/support actions, and `support_case_id` when the actor is support or the action is customer-impacting. Mutation response envelope includes `result`, `resource_id`, `version`, `audit_event_id`, `outbox_event_ids`, and `retry_after_seconds` when retryable.

### Customer APIs

| Method | Path | Purpose | Phase A behavior |
|---|---|---|---|
| GET | `/v1/customer/orders/{order_id}/prep-status` | Customer-safe prep status. | Returns normal scheduled status unless `overnight_prep.customer_status.enabled=true`; never exposes staging code, staff identity, raw bag ids, or internal exceptions. |
| POST | `/v1/customer/orders/{order_id}/prep-cancel` | Request cancellation. | Delegates cutoff and refund/release behavior to V2-028/V2-003; returns stable blocked reason after cutoff. |

### Operator APIs

| Method | Path | Purpose |
|---|---|---|
| GET | `/v1/operator/overnight-prep/windows` | List prep windows. |
| PUT | `/v1/operator/overnight-prep/windows/{window_id}` | Update disabled or enabled ambient-only window config. |
| GET | `/v1/operator/overnight-prep/slots` | View slot progress, blockers, and stale state. |
| POST | `/v1/operator/overnight-prep/slots/{slot_id}/force-dispatch` | Dispatch manually when window missed and all guards pass. |
| POST | `/v1/operator/overnight-prep/slots/{slot_id}/pause` | Stop new assignment while keeping recovery visible. |
| POST | `/v1/operator/overnight-prep/exceptions/{exception_id}/resolve` | Resolve exception with reason and audit. |
| POST | `/v1/operator/overnight-prep/jobs/{job_name}/replay` | Case-scoped replay of an idempotent V2-063 job target. |
| GET | `/v1/operator/staging-locations` | List ambient staging locations and capacity. |
| POST | `/v1/operator/staging-locations` | Create ambient shelf or exception hold. |
| PATCH | `/v1/operator/staging-locations/{location_id}` | Update ambient capacity/status with expected version. |

### Picker APIs

| Method | Path | Purpose |
|---|---|---|
| GET | `/v1/picker/prep-batches/active` | Claimable and assigned ambient batches. |
| POST | `/v1/picker/prep-batches/{batch_id}/claim` | Claim batch. |
| POST | `/v1/picker/prep-lines/{line_id}/pick` | Submit scan/quantity evidence and request server acceptance. |
| POST | `/v1/picker/staged-bags` | Create/seal/stage ambient bag with locked capacity. |
| POST | `/v1/picker/staged-bags/{bag_id}/move` | Move ambient bag between active locations. |
| POST | `/v1/picker/handoff-sessions/{handoff_id}/bags/{bag_id}/confirm` | Picker-side bag handoff confirmation. |
| POST | `/v1/picker/staging-locations/{location_id}/temperature-readings` | Reserved. Must return `feature_disabled` in Phase A. |

### Rider APIs

| Method | Path | Purpose |
|---|---|---|
| GET | `/v1/rider/handoffs/current` | Current outlet handoff assignment. |
| POST | `/v1/rider/handoffs/{handoff_id}/arrive` | Mark rider arrived at outlet. |
| POST | `/v1/rider/handoffs/{handoff_id}/scan` | Validate short-lived token. |
| POST | `/v1/rider/handoffs/{handoff_id}/accept-bags` | Confirm bag count and complete custody transfer. |

### State-changing API details

| Path | Required capability | Request schema | Success result | Stable errors | Events/audit | Privacy |
|---|---|---|---|---|---|---|
| `POST /v1/operator/overnight-prep/slots/{slot_id}/force-dispatch` | `overnight_prep.slot.force_dispatch` | `expected_version`, `reason_code`, `support_case_id`, optional `dry_run`; requires V2-004 `Idempotency-Key` header | `force_dispatch_accepted` with slot version, created batch ids, audit id, event ids; V2-004 replay returns original result | `feature_disabled`, `dependency_unaccepted`, `order_state_ineligible`, `stock_unknown`, `reservation_expired`, `capacity_full`, `stale_version`, `audit_required`, `permission_denied` | `overnight_prep.force_dispatch_requested`, `overnight_prep.force_dispatch_completed` or `overnight_prep.force_dispatch_denied`; audit `overnight_prep.force_dispatch_requested` | No customer PII or raw line names; opaque order ids only. |
| `POST /v1/operator/overnight-prep/slots/{slot_id}/pause` | `overnight_prep.slot.pause` | `expected_version`, `reason_code`, `recovery_action`, optional `support_case_id`; requires V2-004 `Idempotency-Key` header | `slot_paused` with recovery action and slot version | `terminal_state`, `stale_version`, `missing_recovery_action`, `permission_denied`, `audit_required` | `overnight_prep.slot_pause_requested`, `overnight_prep.slot_paused` or `overnight_prep.slot_pause_denied`; audit `overnight_prep.slot_paused` | Reason code only; no free-form customer detail. |
| `POST /v1/picker/staged-bags` | `overnight_prep.bag.stage` | `batch_id`, `order_id`, `line_ids`, `location_id`, `expected_batch_version`, `expected_line_versions`, `bag_index`, optional `seal_id`; requires V2-004 `Idempotency-Key` header | `bag_staged` with bag id, location id, capacity version, audit id, event id | `wrong_outlet`, `unassigned_picker`, `stale_version`, `capacity_full`, `line_not_picked`, `non_ambient_line`, `duplicate_bag_index`, `audit_required`, `permission_denied` | `overnight_prep.bag_staged`; audit `overnight_prep.bag_staged` | Bag label uses opaque order ref and bag index only. |
| `POST /v1/picker/staged-bags/{bag_id}/move` | `overnight_prep.bag.move` | `expected_version`, `to_location_id`, `reason_code`; requires V2-004 `Idempotency-Key` header | `bag_moved` with bag version and capacity versions | `capacity_full`, `wrong_outlet`, `stale_version`, `handoff_in_progress`, `permission_denied` | `overnight_prep.bag_moved`; audit `overnight_prep.bag_moved` | No customer PII in reason or label. |
| `POST /v1/operator/overnight-prep/jobs/{job_name}/replay` | `overnight_prep.job.replay` | `job_name` enum, `target_type` enum, `target_id`, `reason_code`, `support_case_id`, optional `dry_run`; requires V2-004 `Idempotency-Key` header | `replay_accepted` or `dry_run_passed` with replay attempt id and event ids; V2-004 replay returns original result | `unsupported_job`, `invalid_target`, `missing_case`, `missing_reason`, `dependency_unaccepted`, `feature_disabled`, `permission_denied`, `replay_conflict` | `overnight_prep.job_replay_requested`, `overnight_prep.job_replay_completed` or `overnight_prep.job_replay_failed`; audit `overnight_prep.job_replayed` | Target rows are resolved server-side; logs use `idempotency_record_ref_hash` and opaque target id. |

Replay is allowed only for `overnight_prep_dispatcher`, `overnight_prep_stock_revalidator`, `overnight_prep_assignment_reconciler`, `handoff_overdue_monitor`, `overnight_prep_notification_fanout`, and `overnight_prep_reconciliation`. Replaying a job must call the same idempotent business logic as the scheduled job, never a privileged alternate mutation path.

Stable error codes include `overnight_prep.feature_disabled`, `overnight_prep.dependency_unaccepted`, `overnight_prep.item_ineligible`, `overnight_prep.order_state_ineligible`, `overnight_prep.window_disabled`, `overnight_prep.stock_unknown`, `overnight_prep.reservation_expired`, `overnight_prep.stale_version`, `overnight_prep.capacity_full`, `overnight_prep.audit_required`, `overnight_prep.permission_denied`, `overnight_prep.handoff_token_expired`, `overnight_prep.bag_count_mismatch`, `overnight_prep.replay_conflict`, and `overnight_prep.cold_chain_disabled`.

## State machines

### Slot prep state

`not_scheduled -> scheduled -> prep_dispatching -> picking -> picked -> handoff_ready -> handoff_in_progress -> handed_off -> dispatched_by_v2_015`

Exception branches: `blocked`, `paused`, `cancelled`, `reconciliation_hold`.

Controlled transitions:

| Transition | Allowed trigger | Required guard |
|---|---|---|
| `scheduled -> prep_dispatching` | Dispatcher or force-dispatch | Exact V2-003 state `confirmed_for_fulfillment`, active or refreshed reservation, ambient eligibility, capacity precheck, flag enabled, expected version, audit. |
| `scheduled|blocked -> paused` | Operator pause | `overnight_prep.slot.pause`, reason code, recovery action, expected version, no terminal state. |
| `paused -> scheduled` | Operator resume through exception resolution | Recovery action `resume`, all eligibility guards revalidated, expected version, audit. |
| `paused -> cancelled|reconciliation_hold` | Operator/support recovery | Case id where customer-impacting, V2-003 adjustment/release path accepted, audit. |
| `picked|handoff_ready -> handoff_in_progress` | Rider scan and picker confirmation | Assigned rider, valid token hash, matching bag ids/count, no unresolved exception. |

Forbidden:

- `stock_validation_unknown -> picking`
- `blocked -> handed_off`
- `handoff_ready -> dispatched_by_v2_015` without rider custody
- any transition while `overnight_prep.enabled=false` except recovery, cancellation, and reconciliation
- any transition without expected version and audit where mutation is business-significant
- `paused -> picking|handoff_in_progress` without an explicit resume or recovery transition
- force-dispatch when BD-063-001 or BD-063-002 is open for the target tenant/outlet

### Prep line state

`pending -> stock_validated -> assigned -> picked_pending_stage -> staged -> handed_off`

Exception branches: `stock_exception`, `removed_refund_pending`, `cancelled`, `returned_to_shelf`, `discarded`, `reconciliation_hold`.

### Staged bag state

`created -> staged -> handoff_pending -> handed_off`

Exception branches: `moved`, `returned_to_shelf`, `cancelled`, `reconciliation_hold`.

`created -> staged` is valid only through `POST /v1/picker/staged-bags` with `overnight_prep.bag.stage`, locked capacity, all included lines in `picked_pending_stage`, and no unresolved exception. A duplicate idempotency key returns the original bag result; a duplicate bag index with a different idempotency key is rejected.

### Handoff session state

`planned -> token_issued -> arrived -> transfer_confirming -> completed`

Exception branches: `token_expired`, `bag_count_mismatch`, `overdue`, `cancelled`.

## Background jobs

| Job | Trigger | Idempotency | Phase A behavior |
|---|---|---|---|
| `overnight_prep_dispatcher` | Every minute. | `tenant_id:slot_id:ambient_prep_dispatch`. | Locks eligible slots, revalidates reservations/listings, creates ambient batches. |
| `overnight_prep_stock_revalidator` | Dispatch and retry queue. | `reservation_attempt_id:line_id`. | Converts active reservation evidence to prep-valid or creates stock exception. |
| `overnight_prep_assignment_reconciler` | Every 2 minutes. | `prep_batch_id:assignment`. | Reassigns stale/unclaimed batches only when picker contract permits. |
| `handoff_overdue_monitor` | Every minute during handoff windows. | `handoff_session_id:overdue`. | Marks overdue, alerts operator, blocks silent dispatch. |
| `overnight_prep_notification_fanout` | Outbox event. | Event id. | Emits `overnight_prep.notification_intent_created`, then records `overnight_prep.notification_delivered` or `overnight_prep.notification_failed` from the owning notification flow. |
| `overnight_prep_reconciliation` | Every 15 minutes and terminal order state. | `slot_id:ambient_reconcile:period`. | Compares orders, reservations, prep lines, bags, handoff, refunds, and inventory outcomes. |

No temperature monitor runs in Phase A.

Every job supports case-scoped replay only through `POST /v1/operator/overnight-prep/jobs/{job_name}/replay`; direct queue mutation, database row edits, or undocumented replay scripts are not accepted recovery paths.
The job idempotency values above are worker command identities only. They are not HTTP request body keys; the replay API still uses the V2-004 `Idempotency-Key` header and `idempotency_record`.

## Permissions matrix

| Action | Required capability | Allowed actor | Denied cases | Object predicate | Audit event |
|---|---|---|---|---|---|
| View own prep status | `order.own.read` | Customer | Other customer, staff on customer route | `order.customer_id=actor.customer_id` | `overnight_prep.status_viewed` |
| Cancel own prep order | `order.own.cancel` | Customer | After cutoff, other customer, unresolved payment state | order owner and V2-028 cutoff allows | `overnight_prep.customer_cancel_requested` |
| Read prep slots | `overnight_prep.slot.read` | Operator/owner/support with case | Cross-outlet staff, customer, rider | tenant/outlet membership or support case | `overnight_prep.slot_viewed` |
| Write prep window | `overnight_prep.window.write` | Owner/operator manager | Picker, rider, support read-only | tenant/outlet admin scope | `overnight_prep.window_updated` |
| Write staging location | `overnight_prep.staging_location.write` | Owner/operator manager | Customer, rider, picker without move authority | tenant/outlet admin scope | `overnight_prep.staging_location_changed` |
| Force-dispatch slot | `overnight_prep.slot.force_dispatch` | Operator manager/platform support with case | Customer, picker, rider, tenant operator without capability, terminal slot, dependency-unaccepted slot, missing reason/case | tenant/outlet slot scope, exact order state, all guards pass | `overnight_prep.force_dispatch_requested` |
| Pause slot | `overnight_prep.slot.pause` | Operator manager/platform support with case | Customer, picker, rider, terminal slot, missing recovery action, stale version | tenant/outlet slot scope and non-terminal state | `overnight_prep.slot_paused` |
| Claim batch | `overnight_prep.batch.claim` | Picker | Wrong outlet, unpaired device, inactive shift | assigned outlet and active picker session | `overnight_prep.batch_claimed` |
| Pick line | `overnight_prep.pick.write` | Picker | Wrong batch, stale version, stock unknown | picker assigned to batch | `overnight_prep.line_picked` |
| Create/seal/stage bag | `overnight_prep.bag.stage` | Assigned picker | Wrong outlet, unpaired device, unassigned batch, stale version, capacity full, non-ambient or unresolved line | picker assigned to batch and all included lines picked_pending_stage | `overnight_prep.bag_staged` |
| Move staged bag | `overnight_prep.bag.move` | Assigned picker/operator manager | Wrong outlet, handoff in progress, capacity full, stale version | actor has bag scope and destination location active | `overnight_prep.bag_moved` |
| Resolve exception | `overnight_prep.exception.resolve` | Operator manager/support with case | Picker direct resolution, rider, customer | tenant/outlet/order scope | `overnight_prep.exception_resolved` |
| Start handoff | `overnight_prep.handoff.start` | Assigned rider | Wrong rider, expired token, wrong outlet | rider assigned to session | `overnight_prep.handoff_started` |
| Confirm handoff | `overnight_prep.handoff.confirm` | Assigned picker and rider | Count mismatch, stale token, wrong session | assigned session and bag scope | `overnight_prep.bag_handoff_confirmed` |
| Replay job | `overnight_prep.job.replay` | Platform support/SRE | Tenant operator, no reason, missing case, unsupported job, invalid target, dependency-unaccepted target | replay target tenant/outlet scoped and job idempotent | `overnight_prep.job_replayed` |
| Record temperature | `overnight_prep.temperature.write` | None in Phase A | Everyone | Feature disabled | `overnight_prep.temperature_record_denied` |

Every row requires allow, same-tenant deny, cross-tenant deny, missing capability deny, revoked membership deny, stale token/device deny, and spoofed object id tests.

## Audit log contract

Every business-significant mutation is source-blocked if its V2-052 audit write fails. Audit producer is the V2-063 service; consumer is the V2-052 audit/retention pipeline plus support/admin views. Audit rows use stable event names, actor type, actor id hash, tenant id, outlet id, resource type/id, state from/to, capability, reason code, support case id when required, idempotency key hash, request id, correlation id, result, and denial code. Audit rows must not include customer name, phone, address, exact GPS, raw token, raw barcode where classified sensitive, staff free text, photo OCR, or provider payload.

Audit events required in Phase A: `overnight_prep.window_updated`, `overnight_prep.force_dispatch_requested`, `overnight_prep.slot_paused`, `overnight_prep.batch_claimed`, `overnight_prep.line_picked`, `overnight_prep.bag_staged`, `overnight_prep.bag_moved`, `overnight_prep.exception_resolved`, `overnight_prep.handoff_started`, `overnight_prep.bag_handoff_confirmed`, `overnight_prep.job_replayed`, `overnight_prep.temperature_record_denied`, `overnight_prep.rollback_started`, and `overnight_prep.rollback_completed`.

## Security/privacy

- Server derives tenant/outlet from trusted order, slot, batch, location, bag, and handoff rows.
- Client-supplied tenant/outlet ids are hints only and never authorization proof.
- Handoff tokens are random, single-use, short-lived, and persisted only as hashes.
- Picker and rider writes require registered device/session and current assignment relationship.
- General audit rows use V2-052 safe fields only.
- No raw customer name, phone, address, exact GPS, OTP, token, raw barcode when classified sensitive, free-form notes, photo OCR, or provider payload is stored in V2-063 audit/log/metric/trace fields.
- Bag labels and staging metadata must not expose customer PII.
- Support reads require support case id when customer-impacting detail is visible.
- Feature flags cannot hide in-flight orders from support/operator recovery or disable required audit.

## Failure modes

| Failure | Expected behavior | Recovery |
|---|---|---|
| Dispatcher runs twice | Existing slot prep and batches are returned. | Idempotent replay audit. |
| Force-dispatch without accepted dependency evidence | Mutation returns `dependency_unaccepted`; no batch is created. | Close BD-063-001/BD-063-002, then retry with new idempotency key or replay dry run. |
| Pause during active pick | New assignment and handoff token issuance stop; existing picked lines remain visible. | Resume, cancel, or reconcile through required recovery action. |
| Reservation expired before prep | Request fresh V2-003 attempt; block on failure or unknown. | Stock exception, retry, remove/refund, or cancel. |
| Stock validation unknown | Line cannot be picked or handed off. | Retry then operator exception. |
| Listing snapshot stale | Block line with stable error. | Customer/order adjustment path if needed. |
| Picker shortage | Do not assign new batches. | Operator delay, cancel, or reassign with reason. |
| Staging capacity full | Block bag staging. | Move capacity, reduce batch, or cancel/refund affected lines. |
| Customer cancels during prep | Stop unpicked lines; reconcile picked/staged ambient lines. | Release/restock/refund through owning specs. |
| Rider no-show | Mark handoff overdue and alert. | Reassign through V2-015 or cancel/refund. |
| Bag count mismatch | Handoff enters mismatch state. | Operator reconciles bag ids before completion. |
| Job replay target invalid | Replay returns `invalid_target` or `replay_conflict`; no direct state edit occurs. | Support/SRE fixes target selection or uses documented recovery path. |
| Notification template missing | Fanout creates no customer notification and records failed outcome. | Attach approved `customer_message_template_ref` or keep status internal-only. |
| Feature disabled mid-flow | New eligibility/dispatch stops; recovery views remain. | Finish, cancel, or reconcile in-flight batches. |
| Audit write rejected | Source mutation fails when audit is mandatory. | Fix safe field mapping and replay idempotently. |

## Rollback and compensation contract

Rollback is a controlled safe-disable, not data removal. The source of truth for rollback state is V2-048 flag state plus V2-063 in-flight prep rows; compensation truth remains in V2-003/V2-024/V2-038/V2-012/V2-040 as applicable.

Rollback steps:

1. Release manager or rollback owner sets `overnight_prep.enabled=false` for the tenant/outlet/slot scope.
2. V2-063 stops checkout eligibility, dispatcher starts, force-dispatch, new picker assignments, new bag staging, new handoff tokens, and customer prep-status exposure unless recovery requires visibility.
3. Operator/support recovery views remain available for in-flight rows with `slot.pause`, exception resolution, cancellation, job replay, and reconciliation permissions.
4. Every in-flight line reaches exactly one terminal outcome: handed off, returned to shelf, removed/refunded, cancelled/refunded, discarded, or reconciliation hold.
5. Any customer-impacting shortage, cancellation, no-show, stale reservation, capacity failure, or cold-chain exclusion links to a V2-003 `order_adjustment_event` and downstream refund/invoice/credit-note owner before support may close the case.
6. Rollback emits audit, outbox events, metrics, alert annotations, and a runbook closure record with rollback owner approval.

Compensation is forbidden inside V2-063 unless the owning commerce/refund/invoice contract accepts the adjustment. V2-063 may only create exception rows, link owning adjustment ids, and block further handoff while compensation is unresolved.

## Edge cases

- Slot crosses midnight in outlet local time.
- Daylight saving changes for future non-India tenants.
- Customer changes address after prep window opens.
- Slot start/cutoff changes after prep has dispatched.
- Reservation expires during picker claim.
- Operator disables window while dispatcher is queued.
- Customer cancellation races with bag staging.
- Two pickers claim the same batch.
- Rider assignment changes while handoff screen is open.
- Offline picker submits queued pick after operator cancelled slot.
- Bag label is damaged or duplicated.
- Feature flag disabled while jobs are queued.
- V2-062 not accepted for a multi-outlet tenant.

## UI/UX contract if applicable

### Operator dashboard

Route: `/operator/fulfillment/overnight-prep`.

Required views: date/outlet filter, slot list, batch progress, ambient staging capacity, exception queue, handoff status, replay controls, disabled-flag state, and runbook links.

Replay controls render only for actors with `overnight_prep.job.replay`; require support case id, reason code, replay target, dry-run option, confirmation, and idempotency key; and show the last replay result, audit id, event ids, and retryability without exposing customer PII.

Required states: loading, empty, filtered empty, stale polling, permission denied, feature disabled, capacity full, stock unknown, picker shortage, handoff overdue, job DLQ, reconciliation mismatch, and conflict on save.

Dashboard contract: producer is V2-063 read APIs, consumer is the operator dashboard, schema contains slot id, slot window, prep status, batch counts, safe capacity totals, exception counts, handoff status, replay eligibility, alert state, and runbook refs. Error behavior uses stale-state banners rather than hiding in-flight rows. Privacy excludes customer name, phone, address, raw bag label, exact staff identity unless needed for assigned operational action, and free-form support notes.

### Picker app

Routes: `/prep/batches`, `/prep/batches/[batchId]`, `/prep/staging/[bagId]`, `/prep/handoff/[handoffId]`.

Required states: no active shift, no batches, claim conflict, scanner unavailable, offline queued action, stale batch, pick rejected, quantity mismatch, staging location disabled, capacity full, handoff mismatch, and feature disabled.

### Rider app

Routes: `/handoffs/current`, `/handoffs/[handoffId]/scan`, `/handoffs/[handoffId]/bags`.

Required states: no assignment, arrival too early, token expired, wrong outlet, bag count mismatch, assignment reassigned, handoff completed, and feature disabled.

### Customer surface

Order details may show scheduled morning delivery, cancellation availability, and customer-safe exception prompts only after `overnight_prep.customer_status.enabled`. It must not show internal staging codes, staff identities, raw bag ids, temperature readings, or staffing details.

## Support/admin workflows

Support/admin source of truth is the operator dashboard plus V2-052 audit view over V2-063 rows. Support must always start from a case id when customer-impacting data or mutation is involved.

| Workflow | Required actor/capability | Steps | Completion evidence |
|---|---|---|---|
| Stock unknown or stale reservation | Operator manager or support with `overnight_prep.exception.resolve` | Review exception, retry revalidator or request V2-003 fresh reservation, then remove/refund/cancel through owning order path if unresolved. | Exception terminal state, linked reservation/adjustment id, audit event, customer-safe message if needed. |
| Staging capacity full | Operator manager with staging/location capability | Add capacity only through staging location mutation or move bags with `overnight_prep.bag.move`; otherwise cancel/refund affected lines. | Capacity versions, bag ids, audit, reconciliation outcome. |
| Pause and recovery | Operator manager/support with `overnight_prep.slot.pause` | Pause slot with recovery action, stop new assignment/handoff tokens, resolve in-flight lines, then resume/cancel/reconcile. | `slot_paused` event, recovery action, terminal line outcomes. |
| Job replay | Platform support/SRE with `overnight_prep.job.replay` | Select documented job and target, dry-run when customer-impacting, replay idempotently, inspect result codes and audit id. | Replay attempt id, audit, metric, event ids, DLQ cleared or documented. |
| Customer-impacting cancellation/refund | Support with case and owning order/refund authority | Confirm cutoff and restock policy, link V2-003 adjustment, coordinate refund/invoice owner, send approved template if enabled. | Adjustment id, refund/reconciliation status, customer template key, audit. |
| Rollback drill or live rollback | Release manager/rollback owner | Disable flag, preserve recovery views, reconcile all in-flight rows, verify alerts clear, sign closure. | Rollback events, evidence bundle update, in-flight count zero or documented holds. |

## Observability

Observability ownership:

- Producer: V2-063 service and V2-051 outbox.
- Consumers: operator dashboard, support console, alerting, analytics warehouse, notification owner, and V2-052 audit pipeline.
- Event schema: every event carries `event_id`, `event_name`, `occurred_at`, `tenant_id`, `outlet_id`, `slot_id` when applicable, `resource_type`, `resource_id`, `actor_type`, `actor_id_hash` when applicable, `idempotency_record_scope` and `idempotency_record_ref_hash` when a source HTTP mutation exists, `result`, `reason_code`, `correlation_id`, and schema version. Event IDs and worker command identities are not HTTP replay authority.
- Error behavior: outbox publish failure fails the source transaction for mandatory state events; analytics-only delivery failure enters DLQ with retry and alert.
- Privacy: no event payload may include customer name, phone, address, exact GPS, raw token, sensitive barcode, raw SKU name, provider payload, or free-form staff note.

### Events

Phase A produces:

- `overnight_prep.prep_scheduled`
- `overnight_prep.prep_started`
- `overnight_prep.batch_created`
- `overnight_prep.force_dispatch_requested`
- `overnight_prep.force_dispatch_completed`
- `overnight_prep.force_dispatch_denied`
- `overnight_prep.slot_pause_requested`
- `overnight_prep.slot_paused`
- `overnight_prep.slot_pause_denied`
- `overnight_prep.stock_exception_created`
- `overnight_prep.line_picked`
- `overnight_prep.bag_staged`
- `overnight_prep.bag_moved`
- `overnight_prep.exception_resolved`
- `overnight_prep.handoff_started`
- `overnight_prep.bag_handoff_confirmed`
- `overnight_prep.handoff_completed`
- `overnight_prep.handoff_overdue`
- `overnight_prep.cancelled`
- `overnight_prep.reconciliation_mismatch`
- `overnight_prep.job_replay_requested`
- `overnight_prep.job_replay_completed`
- `overnight_prep.job_replay_failed`
- `overnight_prep.notification_intent_created`
- `overnight_prep.notification_delivered`
- `overnight_prep.notification_failed`

Reserved until cold gates:

- `overnight_prep.temperature_recorded`
- `overnight_prep.temperature_breach_detected`
- `overnight_prep.evidence_gap_detected`
- `overnight_prep.cold_chain_hold_created`

### Metrics

Phase A metrics:

- `overnight_prep_dispatch_total{result}`
- `overnight_prep_dispatch_lag_seconds`
- `overnight_prep_force_dispatch_total{result,reason_code}`
- `overnight_prep_slot_pause_total{result,reason_code}`
- `overnight_prep_batch_lines_total{prep_class,status}`
- `overnight_prep_bag_stage_total{result}`
- `overnight_prep_stock_exception_total{reason}`
- `overnight_prep_handoff_overdue_total`
- `overnight_prep_cancel_during_prep_total{pick_state}`
- `overnight_prep_reconciliation_mismatch_total{mismatch_type}`
- `overnight_prep_feature_disabled_inflight_total`
- `overnight_prep_job_replay_total{job_name,result}`
- `overnight_prep_notification_outcome_total{channel,result,template_key}`

Reserved until cold gates:

- `overnight_prep_temperature_reading_total`
- `overnight_prep_temperature_breach_total`
- `overnight_prep_evidence_gap_total`

Metric labels must exclude order id, customer id, bag id, picker id, rider id, phone, address, raw SKU names, and free text.

### Logs and traces

Structured logs include request id, correlation id, tenant id, outlet id, slot id, batch id, opaque order id or hash where allowed, bag id hash, handoff session id, actor type, actor id hash, idempotency key hash, state from/to, result, and reason code.

Required spans: `overnight_prep.dispatch`, `overnight_prep.stock_revalidate`, `overnight_prep.pick_line`, `overnight_prep.stage_bag`, `overnight_prep.handoff`, `overnight_prep.exception_resolve`, and `overnight_prep.reconcile`.

### Alerts

- P1: reconciliation mismatch older than 15 minutes.
- P1: handoff overdue for active morning slot.
- P2: dispatcher lag p95 greater than 5 minutes for 10 minutes.
- P2: stock validation unknown rate greater than outlet threshold for 10 minutes.
- P2: notification fanout DLQ greater than zero for customer-impacting events.
- P2: job replay failure rate greater than zero for customer-impacting targets in 10 minutes.
- P2: force-dispatch denied due dependency gate greater than zero after an enablement request.
- P2: feature disabled with in-flight batches not reconciled after 30 minutes.

## Testing plan

### Unit

- Prep window time derivation and cutoff checks.
- Ambient eligibility and cold-chain exclusion.
- Exact V2-003 `confirmed_for_fulfillment` eligibility and dependency-unaccepted fail-closed behavior.
- Reservation expiry and fresh attempt requirement.
- State-machine allow/deny checks.
- Force-dispatch, pause, create/seal/stage bag, bag move, and job replay request validation.
- Cancellation policy by line/bag state.
- Restock policy deterministic outcome mapping.
- Safe audit field mapping.

### Integration

- V2-028 scheduled slot to V2-063 dispatch.
- V2-003 active reservation, expired reservation, replacement attempt, release, and adjustment event.
- V2-024 listing snapshot, MRP, UOM, quantity precision, barcode, and inventory unknown failures.
- V2-016 picker claim, scan, offline replay, and stale version conflict.
- V2-015 rider arrival, token scan, bag count, and custody transfer.
- V2-052 audit write, unsafe field rejection, and retention binding.
- Force-dispatch and pause transactionality across slot, batch, audit, outbox, metrics, and recovery visibility.
- Job replay API dry run, accepted replay, duplicate idempotency return, invalid target denial, and replay conflict.
- Notification fanout intent, delivered, failed, DLQ, and customer-message-template missing paths.

### E2E

- Ambient happy path: scheduled order, prep dispatch, pick, dry stage, rider handoff, V2-015 route start.
- Stock unknown path blocks pick and creates operator exception.
- Reservation expired path creates fresh attempt or blocks.
- Customer cancellation before prep releases reservation.
- Customer/operator cancellation after staging creates adjustment and reconciliation outcome.
- Rider no-show path triggers overdue alert and recovery.
- Rollback path disables new prep while in-flight recovery remains visible.

### Permission and abuse

- Every permissions matrix row has positive and negative tests.
- Cross-tenant, cross-outlet, stale token, revoked device, missing capability, and spoofed object id attempts deny without data leak.
- Force-dispatch denies tenant operator without `overnight_prep.slot.force_dispatch`, missing case/reason, terminal slot, dependency-unaccepted slot, and stale version.
- Pause denies missing recovery action, terminal slot, stale version, picker/rider/customer actors, and keeps recovery visible after success.
- Create/seal/stage bag denies wrong outlet, unassigned picker, unpaired device, capacity full, non-ambient line, unresolved exception, duplicate bag index, and stale versions.
- Job replay denies tenant operator, unsupported job, invalid target, missing case/reason, cross-tenant target, and dependency-unaccepted target.
- Handoff token replay fails and is audited.
- Temperature route returns `feature_disabled` in Phase A.

### Concurrency

- Dispatcher double-run for same slot.
- Force-dispatch races with scheduled dispatcher and returns one batch set.
- Pause races with picker claim, bag stage, rider accept, and job replay.
- Two pickers claim same batch.
- Customer cancellation races with pick/stage.
- Bag capacity race on last shelf slot.
- Rider accept races with operator pause.
- Feature flag disables while jobs are queued.

### Migration and rollout

- Expand-only migrations.
- Tenant/outlet-scoped partial backfill resume.
- Disabled seed windows and staging locations.
- Rollback/safe-disable drill.
- Production smoke evidence bundle schema validation, signature verification, verifier approval, dependency evidence links, runbook refs, rollback owner ref, and retention binding proof.

## Rollout plan

1. Keep all V2-063 flags disabled.
2. Add schema, OpenAPI, event fixtures, permissions, audit mappings, and jobs for ambient Phase A only.
3. Run contract tests against accepted V2-003, V2-024, and V2-028 surfaces.
4. Add operator UI read-only disabled state and internal config screens behind `overnight_prep.operator_ui.enabled=false`.
5. Seed one internal single-outlet ambient shelf and disabled prep window.
6. Run synthetic dispatcher, picker, rider, cancellation, permission, audit, observability, and rollback tests in staging.
7. Enable internal ambient dry run only after ops runbook and support coverage are signed.
8. Keep production disabled until all production enablement gates pass.
9. Treat cold-chain/frozen/fresh-loose as separate future rollout after V2-059 and human gates.

Rollback: set `overnight_prep.enabled=false` to stop new eligibility and dispatch; keep operator/support recovery routes available; reconcile, cancel, or complete every in-flight batch; emit `overnight_prep.rollback_started`, `overnight_prep.rollback_completed`, audit rows, and `overnight_prep_feature_disabled_inflight_total`. Rollback does not delete prep rows, reservation evidence, audit rows, outbox rows, or evidence bundles.

### Production smoke evidence bundle

Before any production flag enablement, V2-063 requires a signed JSON evidence bundle attached to the V2-023 launch governance record, or the accepted equivalent launch-governance record named by the release manager. The bundle location must be recorded in `overnight_prep_window.production_evidence_bundle_ref`.

Required bundle fields:

- `spec_id`, `tenant_id`, `outlet_id`, `slot_template_ids`, `phase`, `created_at`, `created_by`, and `schema_version`.
- Accepted dependency evidence links for V2-003, V2-024, V2-028, V2-016, V2-015, V2-048, V2-050, V2-051, and V2-052.
- OpenAPI, generated client, event registry, audit mapping, retention binding, migration manifest, and feature flag evidence.
- Test run ids for staging smoke, permission deny, idempotent replay, failure injection, dashboard/alert proof, notification outcome, and rollback drill.
- `staffing_plan_ref`, `support_runbook_ref`, `rollback_owner_ref`, `restock_policy_ref`, `customer_message_template_ref`, refund authority, support hours, and escalation contact.
- Verifier approvals from release manager, operations owner, support owner, and privacy/security reviewer.

The verifier is the release manager for schema completeness, the operations owner for runbook/staffing/rollback owner, the support owner for support coverage/customer-message readiness, and privacy/security for audit/retention/no-PII evidence. Missing verifier approval keeps production disabled.

## Production enablement gates

Ambient-only production enablement requires:

- Product confirms V2-063 should be enabled for the target tenant/outlet despite deferred default.
- BD-063-001 and BD-063-002 are closed, and all hard dependencies listed above are accepted for the touched surface.
- Feature flags, routes, events, OpenAPI, generated clients, migration manifest, and audit mappings are accepted.
- Named operations owner signs staffing, staging capacity, handoff, support, refund authority, restock policy, customer message templates, and rollback runbooks.
- One outlet passes staging smoke, permission deny tests, idempotent replay, job replay, notification outcome, failure injection, dashboard/alert proof, and rollback drill.
- V2-052 retention binding exists for all V2-063 tables and audit events.
- V2-023 or equivalent launch governance accepts the evidence bundle.

Cold-chain/frozen/temperature production enablement additionally requires:

- V2-059 cold-chain production acceptance.
- Legal/operations approval for evidence policy and customer-facing claims.
- Approved hardware/process evidence and retention policy.
- Rider insulated-bag capability and operator breach-resolution runbook.
- Refund, RTO, invoice, credit-note, discard, and restock flows proven through owning specs.

## Acceptance criteria

- AC-063-001: With default flags, no checkout, dispatch, picker, rider, or customer path enables overnight prep.
- AC-063-002: Ambient-only internal branch rejects cold, frozen, fresh-loose, restricted, hot/prepared, COD, express, ASAP, 3PL, ONDC, and unknown-stock orders.
- AC-063-003: Prep dispatch creates exactly one batch set per slot under duplicate delivery.
- AC-063-004: No line can be picked without active reservation evidence or a successful fresh reservation attempt.
- AC-063-005: Stock unknown blocks pick, staging, handoff, and rider assignment.
- AC-063-006: Every picked line has one terminal reconciliation outcome.
- AC-063-007: Cancellation after prep creates required restock/refund/adjustment evidence and cannot silently keep customer funds.
- AC-063-008: Handoff requires assigned rider, valid token, matching bag count, and no unresolved exception.
- AC-063-009: Temperature and cold-chain routes return `feature_disabled` in Phase A.
- AC-063-010: All permissions matrix deny cases pass.
- AC-063-011: Rollback blocks new prep while preserving in-flight recovery.
- AC-063-012: Dashboard, alerts, audit, runbooks, smoke tests, and migration evidence exist before production enablement.
- AC-063-013: Force-dispatch requires `overnight_prep.slot.force_dispatch`, reason, case where required, expected version, idempotency, accepted dependency evidence, normal eligibility guards, audit, outbox, metric, and deterministic denial tests.
- AC-063-014: Pause requires `overnight_prep.slot.pause`, recovery action, expected version, idempotency, audit, outbox, metric, and tests proving new assignment/handoff token issuance stop while recovery stays visible.
- AC-063-015: Create/seal/stage bag requires `overnight_prep.bag.stage`, assigned picker/device, picked ambient lines, locked capacity, expected versions, idempotency, audit, outbox, metric, and negative tests for stale/cross-tenant/capacity/non-ambient cases.
- AC-063-016: Job replay API exists only at the documented route, requires `overnight_prep.job.replay`, reason, support case, target scope, idempotency, audit, metric, dry-run support, duplicate replay behavior, stable errors, and UI tests.
- AC-063-017: Notification fanout emits named intent/delivered/failed outcomes, blocks free-form customer copy, and alerts on customer-impacting DLQ.
- AC-063-018: Post-staging cancellation uses a signed `restock_policy_ref` with deterministic terminal outcomes and never treats free-form text as executable policy.
- AC-063-019: Production enablement is denied without a signed smoke evidence bundle, verifier approvals, dependency evidence links, rollback owner ref, support runbook ref, customer message template ref, and V2-052 retention proof.

## Definition of done

- Target implementation artifacts named by this spec are present and internally consistent: OpenAPI fixtures, event schemas, permission mappings, audit mappings, migrations, tests, runbooks, and production evidence bundle when production enablement is requested.
- Ambient-only contract includes data model, API, state machines, jobs, permissions, security/privacy, failure modes, edge cases, UI/UX, observability, tests, rollout, production gates, and acceptance criteria.
- Cold-chain, frozen, temperature-sensitive, COD, staffing, food-safety/legal, and hardware assumptions remain gates rather than invented requirements.
- Production evidence bundle schema validates before production enablement, with all required verifier approvals.
- This spec must not be represented as production-ready while any BLOCKED DECISION remains open or while production evidence bundle verification is missing.
