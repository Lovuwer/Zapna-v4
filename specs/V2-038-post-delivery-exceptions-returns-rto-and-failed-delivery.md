spec_id: V2-038
title: Post-Delivery Exceptions - Returns, RTO, Failed Delivery, and Refund Compensation
contract_status: Repaired - implementation gated by executable schemas and blocked production decisions
production_enablement_status: Blocked
source_v2_spec: specs_v2/V2-038-post-delivery-exceptions-returns-rto-and-failed-delivery.md
worker_source: blocked_unblock_work/V2-038
generated_at: 2026-06-13
repaired_at: 2026-06-15

# V2-038: Post-Delivery Exceptions Repaired Contract

generated_at: 2026-06-13
repaired_at: 2026-06-15

## Status

Contract status: Repaired for implementation planning, but not production-ready. Engineering may build only default-off schema, RLS, generated clients, state machines, UI, fake payment/tax handoffs, jobs, observability, and tests after the V2-038 OpenAPI 3.1 and V2-051 event artifacts defined below are published and pass schema CI.

Production enablement status: Blocked.

The `source_v2_spec` metadata path is legacy provenance only. Active executable artifacts for this repaired contract live under `specs/contracts/V2-038/**`.

Production customer-visible money movement, GST credit-note issuance, manual-bank refunds, wallet refunds, auto-approval, cold-chain self-serve, and tenant rollout must remain disabled until the production gate evidence checklist in this spec is complete. Legacy gate notes may exist at `blocked_unblock_work/V2-038/remaining_gates.md`; production launch approval must use the gate checklist embedded in this spec, not an unversioned side file.

## Owner

Commerce platform owner is accountable. Operations, support, finance/tax, rider operations, inventory/QC, privacy, and SRE approve production gates for their areas.

## Summary

V2-038 defines the storefront post-delivery exception contract for customer returns, support-assisted exceptions, first-party rider failed delivery, RTO, refund intent handoff, credit-note dependency, item disposition, support workflow, operator review, and reconciliation.

The implementation default is conservative: first-party delivery, prepaid PhonePe PG, COD disabled, operator review, packaged-item customer self-serve first, and production money/tax side effects off until approved. The contract is buildable only behind flags because production launch still depends on executable schema artifacts, gate evidence, privacy retention decisions, and owner approvals.

## Problem

Returns, RTO, failed delivery, cold-chain disputes, substitution disputes, damaged items, short weight, and refund recovery are daily grocery operations. The hardened draft defined the right surface but treated upstream dependencies and business approvals as all-or-nothing blockers. That prevented implementation even though most behavior can be built safely with fakes, review states, disabled live actions, and production gates.

## Goals

- Provide one authoritative exception aggregate for customer returns, support-created exceptions, first-party failed delivery, and RTO.
- Define canonical state machines for return/support exceptions, rider failed delivery/RTO, refund handoff, credit-note dependency, inventory disposition, and reconciliation.
- Preserve stable refund intent handoff to V2-012 with child attempts and no direct provider calls.
- Preserve GST credit-note dependency on V2-040 and block reconciliation while tax document state is unresolved.
- Support partial and weighted quantities using fixed decimal/base-unit precision.
- Default sensitive categories to operator/support review and prevent unsafe restock.
- Provide APIs, jobs, UI states, permissions, observability, rollout, and tests sufficient for implementation.
- Keep production enablement gated by staffing, finance/tax approval, refund authority, cold-chain evidence, and smoke/rollback evidence.

## Non-Goals

- ONDC returns, IGM, RSF, or marketplace-specific flows.
- 3PL failed-delivery/RTO webhook ingestion.
- COD checkout or COD refund launch. COD is disabled by default and needs a separate cash reconciliation contract.
- Wallet ledger implementation.
- Direct PhonePe PG calls from V2-038.
- GST invoice or credit-note issuance inside V2-038.
- Supplier debit note authoring beyond supplier-debit intent events.
- Legal policy for restricted categories beyond fail-closed routing.

## Users and Personas

- Customer: checks eligibility, submits a return, attaches evidence, responds to more-info requests, and tracks refund/credit-note status.
- Rider: records first-party failed-delivery proof, customer unavailable attempts, RTO proof, and return-pickup handoff.
- Operator: reviews queues, approves/rejects, requests more information, assigns pickup, records QC/disposition, and starts reconciliation.
- Supervisor/finance: co-signs high-value, manual-bank, late-window, policy-override, and reconciliation repair actions.
- Support agent: creates exceptions on behalf of verified customers, links cases, sends customer-safe messages, and escalates.
- Inventory/QC: receives returned goods, quarantines, restocks, discards, and records attribution.
- System worker: runs SLA, RTO retry, refund handoff, credit-note sync, inventory disposition, notification, retention, and reconciliation jobs.

## Assumptions

- V2-003 provides immutable order and item snapshots, delivered quantities, payment/tax snapshots, order state, and `order_adjustment_event`.
- V2-012 owns refunds, provider attempts, provider idempotency, provider webhooks, and payment/refund reconciliation.
- V2-040 owns invoice, credit-note, IRP, PDF, tax document state, and tax reconciliation.
- V2-059 owns substitution policy and cold-chain SLA; V2-038 consumes its events and evidence.
- V2-029 owns evidence uploads. V2-038 stores upload references only.
- V2-048 owns feature flag evaluation and kill switches.
- V2-051 owns event schemas; V2-052 owns audit and retention.
- All money is integer paise. All fractional quantities use `NUMERIC(14,3)` plus UOM or equivalent base units.

## Dependencies

### Implementation Required Or Fakeable

| Dependency | Implementation use |
|---|---|
| V2-003 | Order state, delivered quantities, snapshots, adjustment events. Fakes allowed for CI until final implementation. |
| V2-012 | Refund intent contract and refund state fakes/staging adapters. Live provider calls gated. |
| V2-013 | Operator shell, auth, generated client, visual test harness. |
| V2-015 | First-party rider assignment, proof capture, offline queue, app build metadata. |
| V2-029 | Clean upload references and evidence ownership. |
| V2-040 | Credit-note intent contract and state fakes/staging adapters. Production issuance gated. |
| V2-048 | Disabled-by-default flags and rollback behavior. |
| V2-051 | Event schemas for exception, refund handoff, credit-note handoff, disposition, support, and reconciliation. |
| V2-052 | Audit and retention classes. |

### Conditional Production Gates

| Dependency | Condition |
|---|---|
| V2-016 | Required for production cold-chain/substitution evidence that depends on picker pack/handoff proof. |
| V2-042 | Required for Freshdesk or external support sync; local support case linking can ship first. |
| V2-057 | Required before automated settlement close relies on inventory reconciliation outcomes. |
| V2-059 | Required before substitution and cold-chain customer self-serve or automated cold-chain decisions. |
| V2-043 | Required before automated fraud/risk holds or return abuse automation. |
| V2-044 | Required before wallet refund targets. |
| V2-019 | Required before any 3PL failed-delivery/RTO ingestion. |

## User Journeys

1. Customer requests return from order detail. Server returns item eligibility, proof requirements, return window, refundable quantity, and refund estimate. Submission creates an exception and routes to review by default unless packaged low-risk auto rules are later enabled.
2. Rider submits failed-delivery proof. Server validates assignment, order state, GPS quality, reason, attempt number, and offline freshness. Customer unavailable may schedule one retry; terminal outcomes route to RTO review, disposition, refund handoff, and reconciliation.
3. Support creates an exception on behalf of a verified customer. Support records case id, verification method, reason, evidence links, and customer-safe notes. High-risk actions require co-sign.
4. Inventory/QC receives returned or RTO goods. Unopened packaged items may restock only after QC. Fresh, chilled, frozen, loose, opened, damaged, expired, contaminated, or cold-chain-breached items are quarantined then discarded or supplier-attributed.
5. Approved money adjustments create `order_adjustment_event`, request a V2-012 refund intent when money is due, request/link a V2-040 credit-note intent when taxable supply decreases after invoice numbering, and close only after refund, credit note, inventory, proof, support, and audit reconcile.

## Functional Requirements

### Scope and Defaults

- FR-038-001: V2-038 applies only to Zapna storefront post-delivery exceptions.
- FR-038-002: First-party rider failed delivery and RTO are in scope.
- FR-038-003: COD is disabled by default. COD refund or cash reconciliation must not be exposed without a separate contract.
- FR-038-004: Production money actions are disabled until V2-012 and finance/support gates pass.
- FR-038-005: Production GST credit-note issuance is disabled until V2-040 and finance/tax gates pass.
- FR-038-006: Auto-approval is disabled until support staffing, refund authority, category policy, and rollout evidence pass.
- FR-038-007: Customer self-serve starts with packaged returns. Fresh/chilled/frozen/loose/restricted/cold-chain-sensitive paths default to support/operator review or disabled entry.

### Creation and Eligibility

- FR-038-010: Every exception is tenant-scoped, outlet-scoped, order-scoped, versioned, append-audited, and linked to immutable order/item snapshots.
- FR-038-011: Every mutation uses the shared V2-004 `idempotency_record (tenant_id, scope, key)`: `key` is the `Idempotency-Key`, and `scope` is a server-derived action/resource string such as `post_delivery_exception:<action>:<logical_resource_id>`.
- FR-038-012: The shared record stores the server-computed canonical `request_hash`; a matching replay uses the V2-004 replay result, while a different canonical `request_hash` returns V2-004 `409 idempotency.key_reuse`.
- FR-038-013: Return eligibility is computed per item from delivery timestamp, category, restrictions, delivered quantity, already returned/refunded quantity, substitution lineage, cold-chain evidence, and policy snapshot.
- FR-038-014: Eligibility response includes window end, remaining quantity, UOM, proof requirements, pickup/drop-off requirement, restricted reason, and refund estimate.
- FR-038-015: Quantity cannot exceed delivered minus active returned/refunded quantity for the same order item and substitution lineage.
- FR-038-016: Weighted and loose item claims preserve decimal quantity and use billed snapshot price, not current shelf price.

### Return Windows and Category Defaults

| Category | Default customer self-serve | Window | Disposition default |
|---|---:|---:|---|
| `packaged_unopened` | enabled only after flag and rollout evidence | 7 days | QC then restock if sellable |
| `packaged_opened_or_damaged` | review only | 7 days | quarantine then discard |
| `fresh` | review only | 24 hours | discard or supplier-debit intent |
| `loose_weighted` | review only | 24 hours | discard or supplier-debit intent |
| `chilled` | disabled until cold-chain gates | 24 hours | quarantine then discard unless V2-059 restock conditions pass |
| `frozen` | disabled until cold-chain gates | 24 hours | quarantine then discard unless V2-059 restock conditions pass |
| `restricted` | disabled | none | compliance/support review only |
| `substitution_replacement` | review by default | inherited category | category-specific, with V2-059 consent evidence |

### Refund Intent Handoff

- FR-038-030: Approved money adjustments create or link exactly one V2-012 `refund_intent` per logical refund target and amount revision.
- FR-038-031: Provider idempotency key is owned by V2-012 and must be stable per `refund_intent_id`; retry attempts never change the logical key.
- FR-038-032: V2-038 passes source exception id, order id, refund amount, reason enum, item lines, tax/credit-note requirements, approval state, and support case reference to V2-012.
- FR-038-033: If amount, target, payment source, tax effect, or approval basis changes after approval, V2-038 creates a new revision event and asks V2-012 for a new logical refund intent only after the prior intent is terminal, superseded, or cancelled by an allowed transition.
- FR-038-034: Customer-visible `refund initiated` requires V2-012 to accept the intent. `refund completed` requires provider/manual reconciliation success from V2-012 or finance-approved alternate closure.
- FR-038-035: Manual-bank refunds require finance/support verification, masked bank detail handling, co-sign above threshold, and reconciliation evidence. Customer self-serve manual-bank collection is disabled.

### Prepaid Full RTO Delivery-Fee Policy

- FR-038-036: For a prepaid order that becomes full RTO before any item is accepted by the customer, the default V2-038 refund amount is the full captured customer amount for the order, including item value, delivery fee, packing/handling fee, small-cart fee, and taxes actually charged, less any amount already refunded for the same captured payment.
- FR-038-037: V2-038 must not retain a delivery attempt fee, restocking fee, cancellation fee, or convenience fee for full prepaid RTO unless a future signed policy change updates this spec and passes finance/tax/support approval.
- FR-038-038: Full RTO delivery-fee refund allocation must use the V2-003 frozen payment/tax snapshot. V2-038 cannot recompute fees, discounts, or taxes from current pricing.
- FR-038-039: If any refunded fee or item line decreased taxable supply after invoice numbering, V2-038 must request/link a V2-040 credit-note intent for the same allocation. Customer-visible refund completion and `closed_reconciled` remain blocked until V2-012 and V2-040 terminal states agree.
- FR-038-039A: Customer copy for full prepaid RTO says: "Your order could not be delivered and is being returned. We will refund the paid order amount to the original payment method after review. If a tax credit note is required, it may appear separately in your order timeline." The copy must not blame the rider, expose exact GPS, or promise a completion date before V2-012 accepts the refund intent.

### Credit Note Dependency Gate

- FR-038-040: Any taxable supply decrease after invoice numbering creates or links a V2-040 `credit_note_intent`.
- FR-038-041: V2-038 cannot enter `closed_reconciled` while credit-note state is `required`, `pending`, `failed`, `rejected`, `mismatched`, or unknown.
- FR-038-042: Allowed credit-note terminal states for close are `not_required`, `issued`, or `finance_accepted_not_applicable` with audited reason.
- FR-038-043: Credit-note line quantities, taxable value, GST split, discount allocation, and source snapshot ids must match the refund adjustment and original invoice references.
- FR-038-044: If V2-040 is unavailable, implementation can record exceptions and local pending states, but production settlement close and taxable refund closure stay blocked.

### Restock, Quarantine, and Discard

- FR-038-050: Every approved physical exception item receives a disposition state, including no-collection cases.
- FR-038-051: Restock is allowed only for unopened packaged items that pass QC, scan against original or approved alternate identity, are not expired or near-expiry under policy, have no contamination/cold-chain risk, and remain within returned quantity.
- FR-038-052: Fresh, loose, damaged, expired, opened, contaminated, customer-handled chilled/frozen, and cold-chain-breached items cannot increase sellable inventory through V2-038.
- FR-038-053: Quarantined items are excluded from available-to-promise, search availability, picking, and customer-visible stock.
- FR-038-054: Discard records wastage/shrinkage movement and attribution: `customer`, `rider`, `picker`, `supplier`, `store`, or `unknown`.
- FR-038-055: Supplier-attributed damage emits `supplier_debit_intent.created`; supplier debit note posting is outside this spec.

### No-Collection Refund Policy

- FR-038-056: Auto no-collection refund is disabled. V2-038 must not automatically refund without physical collection, QC, or explicit operator review.
- FR-038-057: No-collection refund is allowed only for review-only categories where collection is impractical or unsafe, the item cannot be restocked as sellable inventory, evidence is attached or support verification is recorded, and the action is co-signed when any money movement is enabled.
- FR-038-058: Packaged unopened items eligible for restock are not eligible for no-collection refund unless collection failed twice or the operator records a contamination/safety reason. The disposition remains `discarded` or `manual_reconciliation`; never `restocked`.
- FR-038-059: Before production refund gates pass, no-collection approval may create only fake/staging refund intent and customer-safe pending timeline entries. Production refund handoff amount cap is `0` paise until GATE-PROD-002 and GATE-PROD-005 are approved.

| Category | No-collection default | Required controls | Disposition |
|---|---|---|---|
| `fresh`, `loose_weighted` | Review only | Evidence/support verification, operator approval, supervisor co-sign for money movement | `discarded` or supplier-debit intent |
| `chilled`, `frozen` | Disabled until cold-chain gates | V2-059 evidence, operations approval, supervisor co-sign | `discarded` unless V2-059 permits alternate handling |
| `packaged_opened_or_damaged` | Review only | Photo proof or support verification, QC not required when no collection | `discarded` |
| `packaged_unopened` | Collection required | Two failed collection attempts or audited safety reason for no-collection | `manual_reconciliation` or `discarded` |
| `restricted` | Disabled | Compliance/support review only | No refund automation |

### Cold-Chain and Substitution Inputs

- FR-038-060: V2-059 remains the authority for cold-chain class, timer, breach, customer decision, and substitution policy.
- FR-038-061: V2-038 consumes V2-059 breach, customer decision, substitution dispute, removed item, and refund-due adjustment events.
- FR-038-062: Missing cold-chain evidence does not auto-approve a customer claim, auto-extend a window, or auto-create supplier debit. It routes to operator review.
- FR-038-063: Cold-chain self-serve entry is disabled until V2-059, picker/rider proof, rider insulated-bag, support, and operations gates pass.

### Support Workflow

- FR-038-070: Support can create an exception on behalf of a customer only with support case id, verification method, reason, and customer consent or lawful basis.
- FR-038-071: Support cannot approve its own high-value, manual-bank, late-window, or policy-override action without supervisor/finance co-sign.
- FR-038-072: Local support case linking is in scope before V2-042. External Freshdesk/in-app sync is disabled until V2-042 production gates pass.
- FR-038-073: Support messages are customer-safe timeline entries and must not expose raw bank details, exact rider GPS, internal attribution, or unrelated tenant evidence.
- FR-038-074: Customer more-info requests pause operator SLA while awaiting customer response and record a response deadline.

### Fraud, Abuse, Caps, and Overrides

- FR-038-080: Before V2-043 is enabled, fraud and abuse signals are advisory only and may route to `supervisor_review`; they cannot auto-deny returns, auto-hold funds, or silently suppress customer eligibility.
- FR-038-081: Auto-approval production cap is `0` paise and zero orders until GATE-PROD-005 approves category policy and GATE-PROD-007 approves abuse monitoring.
- FR-038-082: Operator production money-approval cap is `0` paise until GATE-PROD-002 approves refund authority. After approval, the cap must come from signed flag configuration; absent, expired, or malformed cap config resolves to `0`.
- FR-038-083: Manual-bank refunds, late-window exceptions, restricted-category exceptions, and policy overrides always require step-up, different-actor co-sign, reason code, and customer-safe message.
- FR-038-084: Every override emits `post_delivery_exception.state_changed.v1`, writes an audit record, records risk signals used, and appears on the abuse monitoring dashboard.

| Signal | Default threshold | Route | Production behavior before V2-043 |
|---|---:|---|---|
| Open post-delivery exceptions for customer in 30 days | >= 3 | `supervisor_review` | Review only; no auto-denial. |
| Approved refund exceptions for customer in 30 days | >= 2 | `supervisor_review` | Review only; no auto-denial. |
| Requested refund amount in 30 days | >= 50000 paise | `supervisor_review` | Review only; no auto-denial. |
| Same order item claimed more than once | >= 1 duplicate active claim | `manual_reconciliation` | Block duplicate approval until prior claim terminal. |
| Rider failed-delivery proof rejected for same rider in 7 days | >= 3 | Ops review | Continue assignment policy outside V2-038; no customer blame. |
| Operator override count in 1 day | >= 10 or cap config exceeded | Supervisor audit | Further overrides require supervisor/finance action. |
| No-collection approvals by operator in 1 day | >= 5 | Supervisor audit | No automatic approval; queue remains review-only. |

`operator_daily_return_cap_exceeded`, `risk_review_required`, and `no_collection_not_allowed` are stable errors. Risk signals must use bucketed counts and amount bands in analytics; no raw payment handle, exact GPS, or unrelated order details may be emitted.

## Non-Functional Requirements

- Customer eligibility/detail p95 <= 300 ms excluding signed URL generation.
- Mutating API p95 <= 700 ms excluding provider/tax/background work.
- Queue and timeline freshness <= 5 seconds p95 after commit.
- Provider, tax, inventory, support, and notification side effects occur after source transaction commit through outbox/jobs.
- Money, tax, inventory, proof, tenant isolation, and privacy failures fail closed into review or reconciliation states.
- No PII, raw upload bytes, exact GPS for broad views, raw bank details, payment handles, OTPs, auth tokens, or provider secrets in logs, metrics, traces, analytics, or events.

## Domain Invariants

- Server state is authoritative.
- One logical refund has one V2-012 refund intent and stable provider idempotency identity.
- Every post-payment money or taxable supply decrease creates a canonical adjustment event.
- Terminal close requires refund, credit note, inventory, delivery proof, support, audit, and reconciliation agreement.
- Quantity/UOM snapshots are immutable after payment.
- Unknown proof, unknown stock, missing credit note, missing refund confirmation, and missing tenant context are blocking states.
- Restocked quantity cannot exceed QC-passed returned quantity.
- Feature flags can stop new entries and risky actions, but they cannot hide open exceptions or stop recovery obligations.

## Source of Truth and Freshness

V2-038 owns the exception aggregate and workflow obligations. It does not become the source of truth for order, payment, tax, inventory, upload, support, or fraud systems that are owned elsewhere.

| Fact | Source of truth | V2-038 stored copy | Freshness rule | Failure behavior |
|---|---|---|---|---|
| Order state, delivered quantities, payment snapshot, tax snapshot, item UOM, substitution lineage | V2-003 immutable order/order-item snapshot | Snapshot ids, line ids, delivered quantity, price/tax references | Re-read before every approval, refund revision, RTO refund, and reconciliation close. Version mismatch blocks mutation. | `stale_version` or `manual_reconciliation_required`; no close. |
| Refund state, provider attempts, provider idempotency, refund reconciliation | V2-012 | `refund_intent_id`, last observed refund state, `observed_at`, state version | Close requires terminal V2-012 state observed within 5 minutes or same transaction callback from fake/staging adapter. | Keep `refund_pending` or `refund_manual_reconciliation`; never infer success. |
| Invoice, credit note, IRP/PDF, taxable value, GST split, tax reconciliation | V2-040 | `credit_note_intent_id`, last observed credit-note state, `observed_at`, state version | Close requires `not_required`, `issued`, or finance-approved `not_applicable` observed within 5 minutes. | Keep `credit_note_pending`; taxable refund closure blocked. |
| Upload cleanliness, ownership, malware scan, signed URL status | V2-029 | `upload_id`, evidence type, verification status, retention class | Mutations require clean owned upload status observed at request time. Signed URLs are never source of truth. | Reject with `upload_not_clean` or `evidence_not_owned`; route to review if proof is missing. |
| Sellable inventory and stock movement | Inventory service owned by the catalog/inventory contract | Disposition obligation, QC state, inventory movement reference | V2-038 may request movements only after commit; sellable stock changes are accepted only from movement confirmation. | Keep item unsellable/quarantined; open repair task. |
| Support ticket state and external support sync | V2-038 local link until V2-042 is enabled; V2-042/external system after gate | Ticket id, linked system, primary flag, customer-safe timeline copy | External ticket state older than 15 minutes is informational only. | Support link mismatch blocks `closed_reconciled` when unresolved. |
| Fraud/risk decisions and automated holds | V2-043 after production gate; V2-038 manual review rules before that | Risk signals, review route, override reason | Before V2-043, signals may only route to review; they cannot auto-deny, auto-approve, or auto-hold funds. | Fail closed to `supervisor_review` or `manual_reconciliation`. |

Every mirrored external state stored by V2-038 must include `source_system`, `source_reference_id`, `source_version` when available, `observed_at`, `observed_by_job`, and `stale_after_at`. Unknown, stale, or contradictory external state is a blocking state, not a default success.

## Data Model

All tables are tenant-scoped, RLS-enabled, versioned, and append-audited.

| Entity | Required fields |
|---|---|
| `post_delivery_exception` | `id`, `tenant_id`, `outlet_id`, `order_id`, `customer_id`, `source`, `type`, `status`, `routing_decision`, `priority`, `sla_deadline_at`, `refund_intent_id`, `credit_note_intent_id`, `order_adjustment_event_id`, `support_case_id`, `reconciliation_status`, `closed_at`, `version` |
| `post_delivery_exception_item` | `id`, `tenant_id`, `exception_id`, `order_item_id`, `substitution_event_id`, `reason`, `quantity NUMERIC(14,3)`, `uom`, `quantity_base_units`, `return_category_snapshot`, `return_window_ends_at`, `refund_amount_paise`, `tax_adjustment_paise`, `evidence_status`, `disposition_state`, `qc_status`, `damage_attribution` |
| `post_delivery_evidence` | `id`, `tenant_id`, `exception_id`, `exception_item_id`, `upload_id`, `evidence_type`, `captured_by_actor_type`, `captured_at`, `retention_class`, `verification_status` |
| `failed_delivery_attempt` | `id`, `tenant_id`, `exception_id`, `order_id`, `assignment_id`, `rider_id`, `attempt_number`, `reason`, `geom`, `accuracy_meters`, `distance_to_address_meters`, `proof_status`, `next_action`, `app_build`, `captured_at` |
| `exception_inventory_disposition` | `id`, `tenant_id`, `exception_item_id`, `state`, `decision`, `quantity`, `uom`, `inventory_movement_id`, `qc_actor_id`, `qc_completed_at`, `supplier_debit_intent_id`, `reason` |
| `exception_support_link` | `id`, `tenant_id`, `exception_id`, `support_ticket_id`, `system`, `primary`, `linked_by_actor_id`, `linked_at` |
| `exception_reconciliation_snapshot` | `id`, `tenant_id`, `exception_id`, `refund_state`, `credit_note_state`, `inventory_state`, `delivery_proof_state`, `support_state`, `audit_state`, `mismatch_codes`, `generated_at` |
| Shared V2-004 `idempotency_record` | No spec-local idempotency table; use `(tenant_id, scope, key)` with server-computed `request_hash`, response metadata/hash, state, and `expires_at`. Domain rows may store only a non-authoritative `idempotency_record_ref_hash` for audit/correlation. |
| `exception_external_state_observation` | `id`, `tenant_id`, `exception_id`, `source_system`, `source_reference_id`, `source_version`, `state`, `observed_at`, `observed_by_job`, `stale_after_at`, `payload_hash` |
| `exception_compensation_action` | `id`, `tenant_id`, `exception_id`, `source_action_id`, `source_action_type`, `compensation_type`, `state`, `requested_by_actor_id`, `approved_by_actor_id`, `order_adjustment_event_id`, `refund_intent_id`, `credit_note_intent_id`, `inventory_movement_id`, `customer_message_id`, `reason`, `created_at` |
| `exception_risk_signal` | `id`, `tenant_id`, `exception_id`, `customer_id`, `signal_type`, `signal_value`, `threshold_value`, `route`, `source`, `created_at` |
| `exception_customer_message` | `id`, `tenant_id`, `exception_id`, `message_type`, `customer_safe_status`, `locale`, `template_version`, `sent_at`, `channel`, `correction_of_message_id` |
| `exception_gate_evidence` | `id`, `tenant_id`, `gate_id`, `owner_role`, `evidence_uri`, `evidence_hash`, `approved_by_actor_id`, `approved_at`, `expires_at`, `status` |

## API Contract

All routes are under `/v1`, use the V2-004 error envelope, return current `version` for mutable resources, and require idempotency keys for mutations.

### Required Executable Artifacts

Implementation must publish these artifacts before code beyond stubs can merge:

| Artifact | Required path | Owner | Gate |
|---|---|---|---|
| OpenAPI 3.1 contract | `specs/contracts/V2-038/openapi.yaml` | Commerce platform | CI validates schema, examples, error envelope, auth scopes, idempotency, rate limits, and generated clients. |
| JSON Schema bundle | `specs/contracts/V2-038/schemas/*.schema.json` | Commerce platform | Every request, response, and shared enum has a named schema and example. |
| Generated clients | `packages/generated/v2-038/{customer,rider,operator,support}` | API platform | Customer, rider, operator, and support surfaces import generated clients only. |
| V2-051 event schemas | `specs/contracts/V2-038/events/*.schema.json` | Events platform | Event schema CI validates producer, consumer, payload, ordering key, dedupe key, retention class, and privacy classification. |

The artifact paths above are normative. If the paths change, the replacement path must be updated in this spec before implementation review. Missing artifacts keep the spec blocked for implementation merge and production enablement.

### Release-Cut Build-Start Patch - 2026-06-16

Build-start merge requires the OpenAPI 3.1 contract, JSON Schema bundle, generated clients, and V2-051 event schemas listed above to exist at the normative paths and pass schema CI before non-stub implementation merges. Returns, refund handoff, manual-bank refunds, credit-note handoff, RTO, failed-delivery, restock, discard, compensation, and customer-visible disposition flows remain default-off until their flags and gate evidence explicitly enable the exact scope.

QR and BYO ERP inputs are not post-delivery exception authority. QR attribution, preferred-store suggestions, BYO ERP rows, stock-list exports, ERP refund notes, and support notes cannot create a refund, credit note, RTO, restock, discard, supplier attribution, customer-visible disposition, or customer timeline message without canonical V2-003 order/adjustment facts, V2-040 tax/credit-note facts, and V2-057 inventory/disposition events accepted through V2-051-compatible event schemas. Missing or stale canonical events keep the exception in review or manual reconciliation and must not emit customer-visible success.

### Common API Rules

- `Idempotency-Key` is required for every POST mutation and must be 16 to 128 printable ASCII characters.
- `If-Match: <version>` is required for mutations against an existing exception. Missing or stale versions return `409 stale_version`.
- All responses include `X-Zapna-Request-Id`, `X-Zapna-Resource-Version` for mutable resources, and V2-004 error envelopes.
- Pagination uses `cursor` and `limit`; `limit` defaults to 50 and cannot exceed 100.
- Time fields are RFC 3339 UTC timestamps. Money fields are integer paise. Quantities use decimal strings with max 3 fractional places.
- Rate-limit responses use `429 rate_limited` with `Retry-After` seconds and do not mutate idempotency state.

### Rate Limits

| Actor/scope | Limit | Applies to | Error behavior |
|---|---:|---|---|
| Customer per tenant/order | 30 reads/minute, 5 create/cancel mutations/hour | Eligibility, create return, cancel, evidence attach | `429 rate_limited`; support can still create on behalf after verification. |
| Rider per assignment | 20 reads/minute, 10 failed-delivery or handoff mutations/hour | Rider failed-delivery and pickup proof | `429 rate_limited`; offline queue must retry with original idempotency key. |
| Operator per tenant/outlet | 120 reads/minute, 60 review mutations/hour | Queue, detail, approve, reject, info request, QC, reconcile | `429 rate_limited`; high-risk actions still require co-sign. |
| Support per linked case | 60 reads/minute, 30 mutations/hour | Create on behalf, link ticket, message | `429 rate_limited`; emergency break-glass is audited separately. |
| System worker per tenant | 600 job actions/minute | SLA, refund, credit-note, disposition, notification, reconciliation jobs | Backoff to DLQ with audit row; no customer-visible success is emitted. |

### Customer APIs

| Method | Path | Purpose |
|---|---|---|
| GET | `/orders/{orderId}/post-delivery-eligibility` | Item-level eligibility, windows, reasons, proof requirements, refund estimates. |
| POST | `/orders/{orderId}/returns` | Create customer return/substitution/damage/quality exception. |
| GET | `/returns/{exceptionId}` | Customer-safe status timeline and next actions. |
| POST | `/returns/{exceptionId}/cancel` | Cancel before approval/refund/collection side effects. |
| POST | `/returns/{exceptionId}/evidence` | Attach clean upload evidence before review cutoff. |

### Rider APIs

| Method | Path | Purpose |
|---|---|---|
| GET | `/rider/orders/{orderId}/failed-delivery-policy` | Allowed reasons, attempt count, and proof requirements. |
| POST | `/rider/orders/{orderId}/failed-delivery` | Submit first-party failed-delivery/RTO/customer-unavailable proof. |
| POST | `/rider/return-pickups/{exceptionId}/handoff` | Record pickup/drop-off handoff proof. |

### Operator and Finance APIs

| Method | Path | Purpose |
|---|---|---|
| GET | `/operator/post-delivery/exceptions` | Queue with status, SLA, reason, amount, refund, credit-note, disposition, rider, support, date filters. |
| GET | `/operator/post-delivery/exceptions/{id}` | Full detail, evidence, order snapshot, support timeline, refund, credit-note, disposition, audit. |
| POST | `/operator/post-delivery/exceptions/{id}/approve` | Approve with refund/disposition/customer message. |
| POST | `/operator/post-delivery/exceptions/{id}/reject` | Reject with reason and customer-safe explanation. |
| POST | `/operator/post-delivery/exceptions/{id}/request-info` | Request more evidence and pause operator SLA timer. |
| POST | `/operator/post-delivery/exceptions/{id}/co-sign` | Co-sign high-value/manual-bank/policy override. |
| POST | `/operator/post-delivery/exceptions/{id}/qc` | Record QC, restock/quarantine/discard, and attribution. |
| POST | `/operator/post-delivery/exceptions/{id}/retry-refund` | Retry or route failed refund intent after V2-012 reports retryable failure. |
| POST | `/operator/post-delivery/exceptions/{id}/reconcile` | Generate/review reconciliation snapshot and close eligible exception. |

### Support APIs

| Method | Path | Purpose |
|---|---|---|
| POST | `/support/orders/{orderId}/post-delivery-exceptions` | Create support-assisted exception after verification. |
| POST | `/support/post-delivery/exceptions/{id}/link-ticket` | Link or update support ticket relationship. |
| POST | `/support/post-delivery/exceptions/{id}/message` | Add customer-safe support timeline entry. |

### Route Schema Matrix

The OpenAPI artifact must define these schema names exactly or provide an explicit compatibility alias.

| Route | Request schema | Response schema | Idempotency | Auth scope | Producer/owner |
|---|---|---|---|---|---|
| `GET /orders/{orderId}/post-delivery-eligibility` | `PostDeliveryEligibilityQuery` | `PostDeliveryEligibilityResponse` | Not required | `customer:orders:read:self` | Commerce platform |
| `POST /orders/{orderId}/returns` | `CreateCustomerReturnRequest` | `PostDeliveryExceptionResponse` | Required | `customer:returns:create:self` | Commerce platform |
| `GET /returns/{exceptionId}` | `ReturnDetailQuery` | `CustomerReturnDetailResponse` | Not required | `customer:returns:read:self` | Commerce platform |
| `POST /returns/{exceptionId}/cancel` | `CancelReturnRequest` | `PostDeliveryExceptionResponse` | Required | `customer:returns:cancel:self` | Commerce platform |
| `POST /returns/{exceptionId}/evidence` | `AttachReturnEvidenceRequest` | `EvidenceAttachmentResponse` | Required | `customer:returns:evidence:self` | Commerce platform |
| `GET /rider/orders/{orderId}/failed-delivery-policy` | `FailedDeliveryPolicyQuery` | `FailedDeliveryPolicyResponse` | Not required | `rider:orders:read:assigned` | Rider operations |
| `POST /rider/orders/{orderId}/failed-delivery` | `SubmitFailedDeliveryRequest` | `FailedDeliveryAttemptResponse` | Required | `rider:failed_delivery:create:assigned` | Rider operations |
| `POST /rider/return-pickups/{exceptionId}/handoff` | `ReturnPickupHandoffRequest` | `ReturnPickupHandoffResponse` | Required | `rider:return_pickup:update:assigned` | Rider operations |
| `GET /operator/post-delivery/exceptions` | `OperatorExceptionQueueQuery` | `OperatorExceptionQueueResponse` | Not required | `operator:post_delivery:read` | Operations |
| `GET /operator/post-delivery/exceptions/{id}` | `OperatorExceptionDetailQuery` | `OperatorExceptionDetailResponse` | Not required | `operator:post_delivery:read` | Operations |
| `POST /operator/post-delivery/exceptions/{id}/approve` | `ApproveExceptionRequest` | `PostDeliveryExceptionResponse` | Required | `operator:post_delivery:approve` | Operations |
| `POST /operator/post-delivery/exceptions/{id}/reject` | `RejectExceptionRequest` | `PostDeliveryExceptionResponse` | Required | `operator:post_delivery:reject` | Operations |
| `POST /operator/post-delivery/exceptions/{id}/request-info` | `RequestMoreInfoRequest` | `PostDeliveryExceptionResponse` | Required | `operator:post_delivery:message` | Operations |
| `POST /operator/post-delivery/exceptions/{id}/co-sign` | `CoSignExceptionRequest` | `PostDeliveryExceptionResponse` | Required | `finance:post_delivery:cosign` | Finance/support supervisor |
| `POST /operator/post-delivery/exceptions/{id}/qc` | `RecordQcDispositionRequest` | `InventoryDispositionResponse` | Required | `inventory:post_delivery:qc` | Inventory/QC |
| `POST /operator/post-delivery/exceptions/{id}/retry-refund` | `RetryRefundRequest` | `RefundRetryResponse` | Required | `finance:post_delivery:refund_retry` | Finance |
| `POST /operator/post-delivery/exceptions/{id}/reconcile` | `ReconcileExceptionRequest` | `ReconciliationSnapshotResponse` | Required | `finance:post_delivery:reconcile` | Finance |
| `GET /operator/post-delivery/exceptions/{id}/debug` | `DebugExceptionQuery` | `ExceptionDebugResponse` | Not required | `support:post_delivery:debug` | Support operations |
| `POST /operator/post-delivery/exceptions/{id}/repair` | `ManualRepairRequest` | `ManualRepairResponse` | Required | `finance:post_delivery:manual_repair` | Finance/support supervisor |
| `POST /support/orders/{orderId}/post-delivery-exceptions` | `CreateSupportExceptionRequest` | `PostDeliveryExceptionResponse` | Required | `support:post_delivery:create_on_behalf` | Support |
| `POST /support/post-delivery/exceptions/{id}/link-ticket` | `LinkSupportTicketRequest` | `SupportLinkResponse` | Required | `support:post_delivery:link_ticket` | Support |
| `POST /support/post-delivery/exceptions/{id}/message` | `SupportTimelineMessageRequest` | `CustomerMessageResponse` | Required | `support:post_delivery:message` | Support |

### Required Schema Fields

- `CreateCustomerReturnRequest`: `reason`, `items[]`, `requested_resolution`, `customer_message`, `evidence_upload_ids[]`, `client_submitted_at`, `policy_snapshot_id`. Each item includes `order_item_id`, optional `substitution_event_id`, `quantity`, `uom`, and `reason`.
- `SubmitFailedDeliveryRequest`: `assignment_id`, `attempt_number`, `reason`, `captured_at`, `gps_accuracy_meters`, `distance_to_address_meters`, optional `photo_upload_id`, optional `customer_contact_attempted`, `app_build`, and `offline_recorded_at` when applicable.
- `ApproveExceptionRequest`: `expected_version`, `approved_items[]`, `refund_amount_paise`, `delivery_fee_refund_paise`, `tax_adjustment_paise`, `disposition_plan`, `customer_message_type`, `risk_acknowledgement`, and `co_sign_required`.
- `ManualRepairRequest`: `expected_version`, `repair_type`, `source_action_id`, `reason`, `customer_message_type`, `compensation_plan`, and `approval_actor_id`. It never accepts raw bank details, provider ids, or direct stock increments.
- `ExceptionDebugResponse`: source-of-truth observations, stale flags, idempotency rows, outbox ids, DLQ ids, audit event ids, missing close dimensions, and customer-safe suggested next action. It must redact exact GPS, raw bank details, upload bytes, and unrelated tenant references.
- All response schemas include `exception_id`, `status`, `version`, `timeline[]`, `next_actions[]`, `privacy_redactions[]`, and `audit_correlation_id` when the actor is authorized to see them.

### Stable Error Codes

`permission_denied`, `order_not_found`, `order_state_not_eligible`, `return_window_expired`, `return_category_restricted`, `quantity_exceeds_returnable`, `fractional_quantity_not_allowed`, `photo_proof_required`, `upload_not_clean`, `evidence_not_owned`, `substitution_consent_missing`, `cold_chain_evidence_required`, `gps_accuracy_too_low`, `gps_distance_too_far`, `rto_attempt_conflict`, `proof_review_required`, `refund_intent_exists`, `refund_amount_exceeds_balance`, `credit_note_required`, `credit_note_pending`, `co_signer_required`, `same_actor_cosign_denied`, `operator_daily_return_cap_exceeded`, `risk_review_required`, `no_collection_not_allowed`, `disposition_invalid_for_category`, `inventory_disposition_pending`, `retention_class_missing`, `repair_not_allowed`, `rate_limited`, `stale_version`, `idempotency.key_reuse`, `feature_disabled`, `manual_reconciliation_required`.

### Event Contract

All V2-038 events are emitted through the V2-051 outbox after the source transaction commits. Events use `tenant_id` as the partition key and `exception_id:version` as the ordering key unless stated otherwise. Consumers must dedupe on `event_id` and ignore stale `aggregate_version` values.

| Event | Producer | Consumers | Required payload | Privacy class | Error/retry behavior |
|---|---|---|---|---|---|
| `post_delivery_exception.created.v1` | V2-038 API | Support, analytics, notifications, ops dashboard | `exception_id`, `tenant_id`, `outlet_id`, `order_id`, `source`, `type`, `status`, `created_by_actor_type`, `policy_snapshot_id` | No raw PII | Retry outbox; DLQ blocks dashboard freshness alert. |
| `post_delivery_exception.state_changed.v1` | V2-038 API/jobs | Customer app, support, ops dashboard, analytics | `exception_id`, `previous_status`, `new_status`, `reason`, `actor_type`, `aggregate_version`, `customer_visible` | Customer-safe status only | Consumers must fetch detail if authorized; no raw evidence in event. |
| `post_delivery_refund_intent.requested.v1` | Refund orchestrator | V2-012, finance dashboard, analytics | `exception_id`, `refund_intent_reference`, `amount_paise`, `delivery_fee_refund_paise`, `reason`, `item_lines[]`, `tax_effect`, `idempotency_record_ref_hash` | Payment metadata restricted | If V2-012 rejects, keep `refund_pending` and emit state change to retry/manual. |
| `post_delivery_credit_note_intent.requested.v1` | Credit-note sync | V2-040, finance dashboard | `exception_id`, `credit_note_reference`, `invoice_reference`, `taxable_value_paise`, `gst_split`, `item_lines[]`, `reason`, `idempotency_record_ref_hash` | Tax restricted | If V2-040 unavailable, keep `credit_note_pending`; no close. |
| `post_delivery_inventory_disposition.decided.v1` | QC/disposition API | Inventory service, ops dashboard, analytics | `exception_id`, `exception_item_id`, `decision`, `quantity`, `uom`, `attribution`, `qc_actor_id`, `movement_reference` | Internal | Inventory failures keep item quarantined and open repair task. |
| `post_delivery_failed_delivery_attempt.submitted.v1` | Rider API | Ops dashboard, customer timeline, analytics | `exception_id`, `order_id`, `assignment_id`, `attempt_number`, `reason`, `proof_status`, `next_action`, `gps_quality_bucket` | GPS bucket only | Exact GPS remains evidence-only; rejected proof routes to review. |
| `post_delivery_support_timeline.added.v1` | Support API | Customer app, support, notifications | `exception_id`, `message_id`, `message_type`, `customer_safe_status`, `locale`, `template_version` | Customer-safe | Failed notification retries; timeline remains source of truth. |
| `post_delivery_reconciliation.snapshot_created.v1` | Reconciliation job | Finance, support, ops dashboard, analytics | `exception_id`, `snapshot_id`, `refund_state`, `credit_note_state`, `inventory_state`, `delivery_proof_state`, `support_state`, `mismatch_codes[]` | Internal | Any mismatch prevents `closed_reconciled`. |
| `post_delivery_compensation.created.v1` | Manual repair API | Finance, support, analytics, audit | `exception_id`, `compensation_action_id`, `source_action_id`, `compensation_type`, `state`, `customer_message_id` | Internal/customer-safe split | Requires co-sign for money, tax, inventory, or customer-impacting corrections. |
| `supplier_debit_intent.created.v1` | QC/disposition API | Supplier finance, inventory/QC | `exception_id`, `exception_item_id`, `supplier_id`, `quantity`, `uom`, `reason`, `evidence_refs[]` | Supplier restricted | Posting remains outside V2-038; correction emits compensation event. |

## State Machines

### Customer Return and Support Exception

| State | Allowed transitions |
|---|---|
| `submitted` | `auto_rejected`, `pending_review`, `approved`, `needs_more_info` |
| `needs_more_info` | `pending_review`, `cancelled`, `rejected` |
| `pending_review` | `approved`, `rejected`, `needs_more_info`, `supervisor_review` |
| `supervisor_review` | `approved`, `rejected`, `needs_more_info` |
| `approved` | `collection_required`, `qc_pending`, `refund_pending`, `credit_note_pending`, `inventory_disposition_pending` |
| `collection_required` | `collected`, `collection_failed`, `cancelled` |
| `collected` | `qc_pending` |
| `qc_pending` | `inventory_disposition_pending`, `rejected_after_qc`, `manual_reconciliation` |
| `refund_pending` | `refund_requested`, `refund_failed_retryable`, `refund_manual_reconciliation` |
| `refund_requested` | `refund_succeeded`, `refund_failed_retryable`, `refund_failed_terminal` |
| `credit_note_pending` | `inventory_disposition_pending`, `manual_reconciliation` |
| `inventory_disposition_pending` | `reconciliation_pending`, `manual_reconciliation` |
| `reconciliation_pending` | `closed_reconciled`, `manual_reconciliation` |
| `manual_reconciliation` | `reconciliation_pending`, `closed_reconciled` |
| `closed_reconciled`, `rejected`, `auto_rejected`, `cancelled` | terminal |

Forbidden: direct close from intake, terminal mutation, approval without expected version, close without refund/credit-note/inventory/proof checks, and same-actor co-sign.

### Rider Failed Delivery and RTO

| State | Allowed transitions |
|---|---|
| `attempt_submitted` | `proof_accepted`, `proof_review_required`, `proof_rejected` |
| `proof_accepted` | `retry_scheduled`, `rto_review`, `rto_refund_pending`, `inventory_disposition_pending` |
| `retry_scheduled` | `redispatched`, `rto_review`, `cancelled_by_operator` |
| `redispatched` | terminal for that attempt |
| `rto_review` | `rto_refund_pending`, `inventory_disposition_pending`, `manual_reconciliation` |
| `rto_refund_pending` | `refund_requested`, `refund_succeeded`, `refund_failed_retryable`, `refund_manual_reconciliation` |
| `inventory_disposition_pending` | `reconciliation_pending`, `manual_reconciliation` |
| `reconciliation_pending` | `closed_reconciled`, `manual_reconciliation` |

### Inventory Disposition

`not_required -> awaiting_collection -> collected -> quarantine_pending_qc -> restock_pending -> restocked`

`quarantine_pending_qc -> discard_pending -> discarded`

`quarantine_pending_qc -> supplier_debit_pending -> discarded`

`awaiting_collection -> collection_failed -> manual_reconciliation`

`restock_pending|discard_pending|supplier_debit_pending -> disposition_failed -> manual_reconciliation`

### Reconciliation Close

`reconciliation_pending -> closed_reconciled` is allowed only when all required dimensions are terminal and consistent:

- V2-012 refund state: `not_required`, `provider_processed`, `reconciled`, or finance-approved alternate closure.
- V2-040 credit-note state: `not_required`, `issued`, or finance-approved `not_applicable`.
- inventory disposition: `not_required`, `restocked`, `discarded`, or finance/inventory-approved manual closure.
- delivery proof/RTO proof: accepted or operator-reviewed.
- support state: no unresolved customer more-info or escalation blocker.
- audit state: all required transition and denial events present.

### Compensation and Reversal

V2-038 never deletes or edits an already-audited money, tax, order adjustment, inventory, supplier, support, or customer-message action. Corrections are append-only compensation actions linked to the source action.

| Source error | Allowed compensation | Required owner/co-sign | Customer communication | Close gate |
|---|---|---|---|---|
| Erroneous approval before refund, credit-note, or inventory side effect | Transition to `manual_reconciliation`, append `approval_superseded`, then reject or re-approve with new version. | Operator plus supervisor for customer-impacting action. | Send correction if customer saw approval. | Source action and compensation audit rows present. |
| Wrong refund amount before V2-012 acceptance | Cancel/supersede local refund request, create revised `refund_intent` request with new logical revision. | Finance if amount changes. | Timeline shows "refund amount corrected" with reason category. | V2-012 old intent terminal/superseded and new intent terminal. |
| Wrong refund amount after provider/manual processing | Create compensating order adjustment and new refund intent for under-refund; over-refund routes to finance manual recovery outside V2-038. V2-038 must not debit a customer. | Finance co-sign. | Customer-safe correction; no provider internals. | Finance reconciliation records accepted closure. |
| Wrong or missing credit-note intent | Create corrected `credit_note_intent` revision linked to original invoice and refund adjustment. | Finance/tax owner. | If visible, show "tax document correction pending/issued". | V2-040 corrected terminal state. |
| Wrong `order_adjustment_event` | Emit a reversing `order_adjustment_event` with original event id, then emit replacement adjustment if needed. | Commerce platform plus finance. | Send correction when amount/status changed. | V2-003 accepts reversal/replacement references. |
| Erroneous restock | Create inventory reversal movement to quarantine or shrinkage. If stock may have been picked/sold, route to `manual_reconciliation`. | Inventory/QC plus supervisor. | Customer communication only if refund/status affected. | Inventory movement confirmed; no sellable overstatement remains. |
| Erroneous discard | Append discard correction and attribution correction; do not recreate sellable stock. | Inventory/QC. | Usually internal unless refund/status affected. | Wastage/shrinkage and audit agree. |
| Wrong supplier attribution | Emit supplier-debit correction/supersede event; preserve original attribution audit. | Inventory/QC plus supplier finance if externalized. | Internal only. | Supplier intent terminal/superseded. |
| Wrong support timeline or customer message | Append corrected message with `correction_of_message_id`; never delete original except privacy redaction path. | Support supervisor if customer-impacting. | Corrected message sent on same channel where possible. | Customer-safe timeline references correction. |
| Missing audit, outbox, or observation row | Enter `manual_reconciliation`, backfill only with signed repair tool and source evidence hash. | Platform admin plus owning domain. | No customer copy unless status changed. | Repair audit and source evidence hash present. |

Allowed compensation states are `compensation_requested`, `compensation_approved`, `compensation_in_progress`, `compensation_waiting_external`, `compensation_failed`, `compensation_rejected`, and `compensation_completed`. `closed_reconciled` is forbidden while any required compensation action is non-terminal.

### Manual Repair and Support Debug

Manual repair is for stuck or contradictory states only. It must not be used to bypass source-of-truth owners, create direct provider refunds, issue tax documents, or increment sellable inventory.

| Repair type | Allowed when | Required payload | Forbidden behavior |
|---|---|---|---|
| `refund_state_resync` | V2-012 observation stale, missing, or mismatched | V2-012 reference, observed state, evidence hash, reason | Marking refund complete without V2-012/finance terminal evidence. |
| `credit_note_state_resync` | V2-040 observation stale, missing, or mismatched | V2-040 reference, observed state, evidence hash, reason | Closing taxable refund without V2-040 terminal state. |
| `inventory_disposition_repair` | Movement failed, duplicated, or wrong disposition | Exception item id, movement reference, corrected state, QC evidence | Increasing sellable stock without inventory confirmation. |
| `support_link_repair` | Ticket linked to wrong case or external sync stale | Ticket id, system, primary flag, support verification | Exposing unrelated tenant/customer notes. |
| `audit_backfill` | Required audit/outbox row missing after incident | Source evidence hash, actor, incident id, owning approver | Editing or deleting original audit rows. |
| `customer_message_correction` | Prior customer copy was wrong, stale, or unsafe | Template version, correction target, customer-safe message type | Sending raw GPS, bank, internal attribution, or blame copy. |

`GET /operator/post-delivery/exceptions/{id}/debug` must show missing dimensions, stale external observations, idempotency status, outbox/DLQ ids, and allowed repair actions for the current actor. It must not expose raw PII, exact GPS, upload bytes, raw bank details, provider secrets, or unrelated tenant data.

## Background Jobs and Async Work

| Job | Trigger | Idempotency key |
|---|---|---|
| `post_delivery_sla_monitor` | Periodic scan of open exceptions | `exception_id:sla:{deadline}` |
| `failed_delivery_retry_dispatcher` | Customer unavailable retry delay | `order_id:rto_retry:{attempt}` |
| `exception_refund_orchestrator` | Approved refund-producing adjustment | `refund_intent_id` |
| `credit_note_sync` | Credit-note intent created | `credit_note_intent_id` |
| `inventory_disposition_worker` | QC/disposition decision | `exception_item_id:disposition:{revision}` |
| `exception_notification_dispatch` | Outbox event | `event_id` |
| `post_delivery_reconciliation` | Terminal candidate or scheduled sweep | `exception_id:reconcile:{version}` |
| `exception_retention_marker` | Refund/dispute/tax/safety evidence link | `tenant_id:retention:{date}` |
| `post_delivery_risk_monitor` | Exception created, approval requested, no-collection requested, operator override | `exception_id:risk:{version}` |
| `exception_compensation_worker` | Compensation action approved | `compensation_action_id:{state}` |
| `exception_privacy_deletion_worker` | Retention expiry, DSAR deletion approval, or legal-hold release | `tenant_id:privacy_delete:{date}` |

Every worker processes one tenant per transaction scope and writes audit rows for replay, skip, conflict, DLQ, and manual repair.

## Permissions Matrix

| Action | Customer | Rider | Operator | Supervisor/Finance | Support | Owner | Platform Admin | System |
|---|---|---|---|---|---|---|---|---|
| View exception | Own order | Assigned task | Tenant/outlet scope | Tenant/outlet scope | Linked case scope | Tenant aggregate | Break-glass case | Tenant service scope |
| Create return | Own delivered order | Denied | On behalf with capability | On behalf with capability | On behalf after verification | Denied | Denied | Policy automation |
| Submit failed delivery | Denied | Assigned order only | Denied | Denied | Denied | Denied | Denied | Denied |
| Attach evidence | Own exception | Assigned proof | Review evidence | Review evidence | Linked case | Denied | Break-glass case | Upload status only |
| Approve/reject | Denied | Denied | Within cap | High-value/manual-bank/override | Denied | Denied | Break-glass case | Auto-policy only |
| Co-sign | Denied | Denied | Separate eligible actor only | Allowed, different actor | Denied | Denied | Break-glass case | Denied |
| QC/disposition | Denied | Pickup proof only | Inventory capability | Override only | Denied | Read-only | Break-glass case | Worker movement only |
| Retry refund | Denied | Denied | Denied | Finance capability | Denied | Read-only | Break-glass case | Idempotent worker only |
| View debug payload | Denied | Denied | Limited missing dimensions | Finance/support supervisor | Linked case redacted | Aggregate redacted | Break-glass case | Service diagnostics only |
| Manual repair/compensation | Denied | Denied | Request repair only | Approve/execute within domain | Request customer-message correction | Denied | Break-glass with owner approval | Idempotent worker only |
| Link support case | Visible if own | Denied | View link | View link | Link capability | Read-only | Break-glass case | Sync only |
| Retention/legal hold action | DSAR request path only | Denied | Denied | Finance/tax hold request | Support request path | Denied | Privacy break-glass only | Retention worker only |
| Cross-tenant access | Denied | Denied | Denied | Denied | Denied | Denied | Audited break-glass only | Denied except tenant-loop service isolation |

## Security and Privacy

- Authorization uses tenant, outlet, object ownership, assignment, support case link, capability, state, and requested action.
- Exact rider GPS is proof evidence only and is hidden from customers and broad owner analytics.
- Bank details are collected only through approved support/finance flow and are tokenized or masked.
- Upload evidence is purpose-bound to the exception unless support creates an explicit audited link.
- High-value, manual-bank, late-window, restricted-category, and policy-override actions require fresh step-up and co-sign.
- Provider webhooks are not accepted by V2-038.
- Feature flag disablement cannot stop refund retries, credit-note resolution, support visibility, audit access, or reconciliation for existing exceptions.

### Retention, Deletion, Legal Hold, and DSAR

Every V2-038 record that can contain personal data, financial metadata, GPS, evidence, support notes, or tax-linked information must carry `retention_class`, `retention_started_at`, `delete_after_at` when legally deletable, `legal_hold_id` when held, and `purpose`.

| Data category | Examples | Default handling | Deletion/DSAR behavior |
|---|---|---|---|
| Customer-safe exception timeline | Status, reason category, refund status, credit-note status, customer messages | Retain with order support history under V2-052 class. | Export in DSAR/customer support package. Delete/anonymize only when V2-052 says order support data is deletable. |
| Upload evidence references | `upload_id`, evidence type, verification status, purpose | Store references only; raw bytes remain in V2-029. | DSAR includes metadata and customer-provided files when allowed. Deletion requests call V2-029 and keep tombstone hash if audit/tax hold remains. |
| Exact rider GPS/proof | `geom`, accuracy, distance, proof status | Evidence-only, restricted to authorized proof views; analytics use buckets only. | DSAR exports only customer-relevant proof summary, not exact rider GPS unless legal/privacy approves. Delete or generalize after retention expiry if no hold. |
| Support notes and verification | Case id, verification method, customer-safe/internal notes | Separate customer-safe timeline from internal notes. | DSAR excludes internal fraud/risk notes unless privacy/legal marks them releasable; customer-safe notes are exportable. |
| Bank-related manual refund metadata | Tokenized/masked bank detail reference, verification actor, co-sign | No raw bank details in V2-038. Token owner handles deletion. | DSAR exports masked references and status only; raw bank details are never exported from V2-038. |
| Tax/refund/reconciliation records | Refund intent id, credit-note intent id, order adjustment ids, GST allocation references | Retain according to tax/finance retention class from V2-052/V2-040. | Deletion is blocked while statutory/tax/legal hold applies; export provides customer-safe tax document references. |
| Risk and abuse signals | Count buckets, amount bands, override reason, review route | Store only bucketed or policy-derived signals. | DSAR provides review outcome and customer-safe reason category, not internal thresholds that enable abuse. |

Deletion workflow:

1. `exception_retention_marker` classifies every open and closed exception daily.
2. Records with missing `retention_class` raise P1 alert and cannot be purged.
3. Deletion first removes or anonymizes optional evidence/support/GPS data, then keeps minimum audit, tax, refund, and reconciliation tombstones required by V2-052.
4. Legal hold freezes deletion for the held fields and records `legal_hold_id`, owner, reason category, and expiry/review date.
5. Break-glass access and legal-hold changes require audit events and privacy owner review.

BLOCKED DECISION - Privacy retention classes:

- Owner: Privacy/legal owner with V2-052 audit-retention owner and finance/tax owner.
- Required decision: exact retention class names and durations for evidence references, exact GPS, support notes, manual-bank metadata, risk signals, and tax-linked refund/credit-note records.
- Engineering gate: production schema migration and retention job rollout cannot run on real tenant data until every V2-038 personal-data table has a non-null V2-052 retention class, deletion behavior, and DSAR/export rule approved. Until then, production enablement remains blocked and retention tests must use fake classes only.

## Failure Modes

| Failure | Expected behavior | Required test |
|---|---|---|
| Duplicate customer submit | Same canonical `request_hash` uses the V2-004 replay result; different canonical `request_hash` returns `409 idempotency.key_reuse`. | Idempotency replay/key-reuse integration test. |
| Timeout after refund intent commit | Retry returns committed refund intent and status. | API timeout replay test. |
| Provider refund webhook late | Refund remains pending until V2-012 confirms or reconciles. | Out-of-order webhook/reconciliation test with fake. |
| Credit-note service unavailable | Exception stays `credit_note_pending`; close blocked. | Credit-note outage test. |
| Inventory worker fails | Item remains unsellable; recovery task opens. | Worker crash/replay test. |
| Same actor co-signs | 422 `same_actor_cosign_denied`. | Co-sign permission test. |
| GPS inaccurate | Reject or route to review by reason. | GPS validation test. |
| Upload unclean | Return creation rejects. | Upload status contract test. |
| Fresh item restock attempted | Reject `disposition_invalid_for_category`. | Disposition rule test. |
| Refund/CN mismatch | Reconciliation snapshot blocks close. | Reconciliation mismatch test. |
| Feature flag disabled mid-flow | New entries blocked; open recovery continues. | Flag rollback test. |
| Full prepaid RTO refund allocation mismatch | Exception enters `manual_reconciliation`; no customer-visible completion. | Full RTO fee/tax allocation test. |
| Erroneous approval or wrong refund amount | Append compensation action; close blocked until compensation terminal. | Compensation/reversal integration test. |
| No-collection requested for packaged restockable item | Reject or require collection/manual reconciliation with reason. | No-collection policy test. |
| Fraud/risk threshold crossed before V2-043 | Route to `supervisor_review`; no auto-denial or silent hold. | Risk advisory-only test. |
| Operator override cap exceeded | Reject risky action with `operator_daily_return_cap_exceeded` or require supervisor/finance actor. | Override cap test. |
| External state observation stale | Mutation or close fails closed with `manual_reconciliation_required` or `stale_version`. | Source-of-truth freshness test. |
| Retention class missing | P1 alert, purge blocked, production enablement blocked. | Retention class test. |
| DSAR export requested | Export customer-safe timeline and allowed evidence metadata; redact exact GPS/internal risk/bank/provider fields. | DSAR redaction test. |

## Edge Cases

- Partial return of 0.350 kg from a 1.000 kg weighted line.
- Substitution dispute after customer did not consent under V2-059.
- Full RTO for prepaid order with full paid-amount refund allocation and credit-note gate.
- Failed delivery where no payment was collected because COD is disabled.
- Tax rate changed after invoice and before return.
- Multiple return events against one invoice.
- Customer phone changed after order but before support case.
- Cold-chain breach accepted at delivery but later quality claim submitted.
- Day-end settlement attempted with pending refund, credit note, or inventory disposition.

## UI/UX Requirements

### Customer App

- Order detail help entry, item eligibility, reason selection, quantity entry, evidence upload, review/submit, and status timeline.
- States for loading, no eligible items, expired window, restricted item, proof required, upload scanning, upload rejected, offline, duplicate submission replay, permission denied, refund pending, credit-note pending, and closed.
- Decimal quantity entry for weighted items and stepper entry for counted items.
- Customer text hides internal attribution and exact GPS.

### Rider App

- Failed-delivery sheet with reason, GPS accuracy, optional photo, safety note, retry/submit, and offline pending queue.
- Submit blocked while GPS is unavailable unless reason routes to review mode.
- Server-confirmed next action: retry scheduled, operator review, RTO started, or recapture proof.

### Operator Dashboard

- Routes: `/operations/post-delivery/exceptions`, `/operations/post-delivery/exceptions/[exceptionId]`, `/operations/post-delivery/rto`, `/operations/post-delivery/reconciliation`.
- Queue filters for status, SLA, outlet, reason, amount band, refund state, credit-note state, disposition, rider, support link, and date range.
- Detail page shows order snapshot, item snapshots, evidence viewer, proof map summary, support timeline, refund panel, credit-note panel, inventory disposition, audit timeline, and allowed actions.
- Co-sign, QC, retry refund, credit-note pending, reconciliation mismatch, permission denied, and rollback states require visual coverage.

### Support Console

- Order support view shows active exception status, create-on-behalf, linked ticket, verification method, customer-safe messages, refund/credit-note status, and escalation owner.
- Support cannot see raw bank details, exact rider GPS, or unrelated tenant evidence.

### Customer Message Catalog and Notification Timing

All customer-visible copy must use approved templates keyed by `message_type` and `template_version`. Templates may describe status, next action, evidence needed, refund estimate, and support contact path. They must not expose internal attribution, exact rider GPS, fraud thresholds, raw bank details, provider internals, or tax implementation details.

| Trigger | Message type | Timing | Required content | Forbidden content |
|---|---|---|---|---|
| Return submitted | `return_submitted_review_pending` | Immediately after commit/outbox | Items submitted, review status, expected next action | Guaranteed approval or refund completion date. |
| Evidence rejected | `evidence_more_info_required` | Within 5 minutes of review decision | What evidence category is needed, deadline, upload path | Malware/internal scan details. |
| Return rejected | `return_rejected_customer_safe` | Immediately after decision commit | Reason category, escalation/support path, eligible next actions | Staff blame, fraud label, exact policy thresholds. |
| Return approved | `return_approved_collection_or_refund_pending` | Immediately after approval commit | Approved items, collection/QC need, refund estimate disclaimer | Provider success promise before V2-012 acceptance. |
| Refund intent accepted | `refund_initiated` | After V2-012 accepts intent | Amount, destination category, expected provider SLA if available | Provider id, raw payment handle. |
| Refund terminal success | `refund_completed` | After V2-012 terminal success or finance alternate closure | Amount completed, date, support path | Tax document guarantee unless V2-040 terminal. |
| Credit note pending | `tax_document_pending` | After V2-040 intent required/created | Tax document pending and will appear separately if applicable | GST/legal advice beyond approved wording. |
| Full prepaid RTO | `full_rto_refund_review_pending` | After terminal RTO review route | Full paid amount refund review, original payment method, tax note | Rider blame or exact proof location. |
| Correction/compensation | `exception_correction_sent` | Within 5 minutes of compensation approval | What changed, current status, support path | Original operator error details or internal audit ids. |

Refund estimates must be labeled as estimates until V2-012 accepts the refund intent and V2-040 confirms any required tax document path. Rejection and correction messages must be visible in customer order timeline and support console with the same `message_id`.

## Observability

### Product Analytics

Product analytics are separate from operational metrics and must use privacy-safe fields only. No raw PII, exact GPS, upload ids, raw bank details, provider ids, ticket free text, or unrelated order details may be sent. Amounts use bands, quantities use bands, locations use tenant/outlet ids only for authorized internal dashboards, and customer identifiers are hashed per tenant.

| Event | Trigger | Required dimensions | Owner | Retention/privacy |
|---|---|---|---|---|
| `return_eligibility_viewed` | Customer opens eligibility | `tenant_id`, `outlet_id`, `order_age_band`, `eligible_item_count_band`, `restricted_reason_count`, `surface` | Product analytics | No item names or SKU text. |
| `return_submission_started` | Customer starts return form | `category_group`, `reason_group`, `quantity_type`, `surface` | Product analytics | Session-scoped anonymous id. |
| `return_submitted` | Customer/support creates exception | `source`, `category_group`, `reason_group`, `refund_amount_band`, `evidence_count_band`, `risk_route` | Product analytics | Hash customer id per tenant; no upload ids. |
| `evidence_attached` | Evidence accepted for review | `evidence_type`, `captured_by_actor_type`, `scan_status`, `surface` | Product analytics | No signed URL or raw media metadata. |
| `idempotency_replayed` | Duplicate request used the V2-004 replay result | `actor_type`, `action`, `same_hash`, `surface` | API platform | No request body. |
| `support_exception_created` | Support creates on behalf | `verification_method_group`, `reason_group`, `case_linked`, `surface` | Support operations | No ticket free text. |
| `failed_delivery_submitted` | Rider submits proof | `reason_group`, `attempt_number`, `gps_quality_bucket`, `offline_age_band`, `next_action` | Rider operations | No exact GPS. |
| `operator_decision_recorded` | Approve/reject/request-info/co-sign | `decision`, `category_group`, `amount_band`, `risk_route`, `co_sign_required`, `override_used` | Operations | Actor id only in restricted admin analytics. |
| `refund_status_viewed` | Customer/support views refund panel | `refund_state`, `amount_band`, `source`, `surface` | Product analytics | No provider id/payment handle. |
| `credit_note_pending_viewed` | Customer/support sees tax doc pending | `credit_note_state`, `tax_required`, `surface` | Finance/tax | No GSTIN unless separately authorized. |
| `disposition_recorded` | QC records disposition | `category_group`, `decision`, `attribution_group`, `quantity_band` | Inventory/QC | Supplier id only in restricted supplier finance dashboard. |
| `reconciliation_closed` | Exception reaches `closed_reconciled` | `source`, `category_group`, `refund_terminal_state`, `credit_note_terminal_state`, `disposition_terminal_state`, `age_band` | Finance/ops | No raw customer id. |
| `compensation_created` | Manual repair/compensation opened | `compensation_type`, `source_action_type`, `customer_visible`, `amount_band` | Finance/support | Restricted internal event. |

Analytics funnels:

- Customer return funnel: `return_eligibility_viewed -> return_submission_started -> return_submitted -> operator_decision_recorded -> refund_status_viewed -> reconciliation_closed`.
- Rider RTO funnel: `failed_delivery_submitted -> operator_decision_recorded -> refund_status_viewed -> disposition_recorded -> reconciliation_closed`.
- Support create-on-behalf funnel: `support_exception_created -> evidence_attached -> operator_decision_recorded -> customer_message_sent -> reconciliation_closed`.
- Repair funnel: `compensation_created -> operator_decision_recorded -> refund_status_viewed/disposition_recorded -> reconciliation_closed`.

### Metrics

- `post_delivery_exception_created_total`
- `post_delivery_exception_state_total`
- `post_delivery_exception_approval_latency_seconds`
- `post_delivery_exception_sla_breach_total`
- `post_delivery_exception_idempotency_replay_total`
- `post_delivery_exception_conflict_total`
- `post_delivery_refund_intent_created_total`
- `post_delivery_refund_retry_total`
- `post_delivery_refund_manual_reconciliation_total`
- `post_delivery_refund_pending_age_seconds`
- `post_delivery_credit_note_pending_total`
- `post_delivery_credit_note_pending_age_seconds`
- `post_delivery_inventory_quarantine_total`
- `post_delivery_inventory_restock_total`
- `post_delivery_inventory_discard_total`
- `failed_delivery_attempt_total`
- `failed_delivery_gps_rejected_total`
- `rto_retry_scheduled_total`
- `rto_refund_latency_seconds`
- `cold_chain_claim_total`
- `substitution_dispute_total`
- `post_delivery_reconciliation_mismatch_total`
- `post_delivery_dlq_total`
- `post_delivery_risk_review_total`
- `post_delivery_operator_override_total`
- `post_delivery_no_collection_review_total`
- `post_delivery_compensation_created_total`
- `post_delivery_compensation_open_total`
- `post_delivery_retention_class_missing_total`
- `post_delivery_privacy_redaction_total`

Required metric labels:

- Low-cardinality labels only: `tenant_id`, `outlet_id`, `environment`, `source`, `status`, `reason_group`, `category_group`, `actor_type`, `route`, `job`, `error_code`, `risk_route`, and `privacy_class`.
- Forbidden labels: customer id, order id, exception id, upload id, refund intent id, credit-note intent id, ticket id, phone, email, exact GPS, bank token, provider id, free text, SKU name, or raw item name.
- Every counter that records an error must include `error_code`; every job metric must include `job` and `result`; every DLQ metric must include `job` and `reason_group`.

### Dashboards and Alert Queries

| Dashboard panel | Query definition | Owner | Gate |
|---|---|---|---|
| Exception intake rate | `sum(rate(post_delivery_exception_created_total{environment="prod"}[5m])) by (tenant_id, source, category_group)` | Operations | Required for staging and production. |
| SLA breach rate | `sum(rate(post_delivery_exception_sla_breach_total[30m])) / sum(rate(post_delivery_exception_created_total[30m]))` | Support operations | P1 if > 0.05 for 30 minutes. |
| Refund pending age | `max(post_delivery_refund_pending_age_seconds) by (tenant_id, outlet_id)` | Finance | P1 if above V2-012 provider SLA; P0 if manual money/tax reconciliation > 24h. |
| Credit-note pending age | `max(post_delivery_credit_note_pending_age_seconds) by (tenant_id, outlet_id)` | Finance/tax | P1 if > 24h for production tenant. |
| Inventory disposition backlog | `sum(post_delivery_inventory_disposition_pending_total) by (tenant_id, outlet_id, category_group)` | Inventory/QC | P1 if any item pending > 1 business day. |
| Risk and override monitor | `sum(rate(post_delivery_operator_override_total[1d])) by (tenant_id, actor_type)` and `sum(rate(post_delivery_risk_review_total[1h])) by (tenant_id, risk_route)` | Operations/security | Required before any production money approval cap above 0. |
| No-collection review monitor | `sum(rate(post_delivery_no_collection_review_total[1d])) by (tenant_id, category_group, actor_type)` | Operations | Required before no-collection production refunds. |
| Compensation backlog | `sum(post_delivery_compensation_open_total) by (tenant_id, compensation_type)` | Finance/support | P1 if customer-visible compensation open > 24h. |
| Privacy retention defects | `sum(rate(post_delivery_retention_class_missing_total[5m])) by (tenant_id, table)` | Privacy/SRE | P1 on any production occurrence. |
| DLQ and outbox health | `sum(post_delivery_dlq_total) by (tenant_id, job, reason_group)` | SRE | P1 on any critical job DLQ > 0. |

### Alerts

- P0: duplicate refund detected, refund amount exceeds balance, cross-tenant denial spike, audit write failure, or manual money/tax reconciliation older than 24 hours.
- P1: SLA breach rate above 5 percent for 30 minutes, refund pending beyond provider SLA, credit note pending older than 24 hours, disposition pending older than 1 business day, failed-delivery proof rejection spike, or DLQ > 0 for critical jobs.
- P2: cold-chain claims above threshold, substitution dispute spike, manual-bank backlog above threshold, or more-info timeout spike.

## Testing Plan

- Unit tests: eligibility, windows, reason routing, quantity precision, refund allocation, stable refund intent, disposition rules, failed-delivery policy, and state transitions.
- Contract tests: generate request/response tests from `specs/contracts/V2-038/openapi.yaml`; generate producer/consumer tests from `specs/contracts/V2-038/events/*.schema.json`; fail CI if examples, idempotency headers, rate-limit responses, error envelopes, generated clients, or event privacy fields are missing.
- Integration tests: transaction creates exception/items/audit/outbox/idempotency/refund-intent/credit-note/disposition; RLS; upload validation; payment fake duplicate-prevention; invoice fake close block; inventory fake quarantine exclusion; support linking; source-of-truth stale-state blocking.
- E2E tests: packaged return with QC restock; fresh quality discard; weighted short-weight claim; substitution dispute; first-party customer unavailable retry then RTO; prepaid full RTO refund including delivery/handling fee allocation and credit-note path; manual-bank support/finance path in disabled production mode.
- Compensation/reversal tests: corrected refund amount, cancelled/superseded refund intent, credit-note correction, reversing order adjustment, restock reversal to quarantine, discard correction, supplier attribution correction, support message correction, customer-visible compensation timeline, and close blocked while compensation is non-terminal.
- Fraud/abuse tests: customer velocity thresholds, duplicate active item claim, operator override cap, no-collection cap, production auto-approval cap `0`, V2-043 disabled advisory-only behavior, dashboard/alert emission, and co-sign/step-up for manual-bank/late-window/restricted/override paths.
- Privacy tests: retention class required on all personal-data tables, deletion/anonymization workflow, legal-hold freeze, DSAR export/redaction boundaries for evidence/GPS/support/bank-related data, forbidden analytics labels, and break-glass audit.
- Concurrency/failure tests: double approval, resubmit while info requested, worker crash after refund handoff, worker crash after disposition movement, provider webhook before response replay, flag rollback, credit-note outage, rider offline stale proof, stale V2-012/V2-040 observation, and manual repair replay.
- UI tests: customer, rider, operator, and support states at desktop/tablet/mobile widths, high text scale, light/dark, empty queues, SLA breach, provider down, credit-note pending, co-signer unavailable, duplicate action, and permission denied.
- Observability tests: product analytics taxonomy, metric labels, dashboard query panels, alerts, DLQ, stale queue, privacy redactions, compensation backlog, risk/override monitors, and rollback drill.
- Rollout tests: feature flag defaults, per-tenant enablement dependencies, kill-switch behavior, production gate evidence validation, exact production smoke checklist, and rollback drill evidence capture.

## Acceptance Criteria

- Every route is in OpenAPI 3.1 with named request/response schemas, examples, stable error codes, `Idempotency-Key`, `If-Match`, rate-limit responses, auth scopes, and generated customer/rider/operator/support client coverage.
- Every V2-051 event has schema artifact coverage for producer, consumer, payload, privacy class, ordering key, dedupe key, retry behavior, and consumer contract tests.
- Every state-machine transition has allow/deny tests, stale-version tests, and forbidden terminal transition tests.
- Refund retry uses V2-012 stable refund intent identity; no retry or timeout can create duplicate provider refunds in tests.
- Compensation/reversal tests prove erroneous approval, refund, credit-note, order adjustment, restock, discard, supplier attribution, support message, and customer communication corrections are append-only and block close until terminal.
- Prepaid full RTO tests prove delivery/handling/small-cart fee refund allocation, tax/credit-note handoff, customer copy, and no fee retention unless this spec is changed.
- Fractional quantities work through refund, credit-note intent, and disposition.
- Unsafe categories cannot be restocked as sellable inventory.
- No-collection refund tests prove auto no-collection is disabled, packaged restockable items require collection by default, and production refund amount cap is `0` until gates pass.
- Fraud/abuse tests prove velocity thresholds, operator caps, override monitoring, advisory-only behavior before V2-043, and privacy-safe analytics.
- Privacy tests prove retention/deletion/legal-hold/DSAR behavior for evidence, exact GPS, support notes, manual-bank metadata, tax/refund records, and risk signals.
- First-party failed delivery/RTO records rider proof and converges to retry, review, refund handoff, disposition, or reconciliation.
- Operator and support UI cover queue, detail, evidence, action, co-sign, QC, retry, credit-note pending, reconciliation, and permission denied.
- `closed_reconciled` is impossible while refund, credit-note, inventory, proof, support, or audit state is unresolved.
- Cross-tenant access is denied in application and database tests.
- Dashboards, alert query definitions, product analytics events, runbooks, exact smoke results, rollback drill evidence, and GATE-PROD-001 through GATE-PROD-009 approvals exist before production enablement.

## Rollout Plan

### Feature Flag Registry

All flags are owned in V2-048, default disabled in every environment unless explicitly noted, evaluated server-side, and included in audit context for every mutation. Missing flag config, expired config, dependency failure, or evaluation error resolves to disabled.

| Flag | Owner | Default | Enables | Dependencies | Kill-switch behavior |
|---|---|---|---|---|---|
| `v2_038_operator_review_enabled` | Operations | Disabled | Operator queue/detail/review for seeded staging data | OpenAPI clients, RLS, audit, support runbook | Stops new review actions; preserves read/debug/repair. |
| `v2_038_customer_returns_enabled` | Commerce platform | Disabled | Customer eligibility and return entry | Operator review, support visibility, upload validation | Blocks new customer entries with `feature_disabled`; existing cases readable. |
| `v2_038_packaged_self_serve_enabled` | Commerce platform/operations | Disabled | Packaged unopened customer self-serve submission | Category policy, support staffing, smoke evidence | Routes new entries to support/operator or disables entry. |
| `v2_038_rider_failed_delivery_enabled` | Rider operations | Disabled | First-party failed-delivery/RTO proof | Rider assignment proof, offline tests, ops runbook | Stops new rider failed-delivery submissions; existing RTO recovery continues. |
| `v2_038_live_refund_handoff_enabled` | Finance/V2-012 owner | Disabled | Production V2-012 refund intent handoff | GATE-PROD-002, generated contracts, refund dashboard | Stops new live refund intents; existing retry/reconcile continues. |
| `v2_038_live_credit_note_handoff_enabled` | Finance/tax/V2-040 owner | Disabled | Production V2-040 credit-note intent handoff | GATE-PROD-003, tax dashboard, finance runbook | Stops new live credit-note intents; existing sync/reconcile continues. |
| `v2_038_manual_bank_refunds_enabled` | Finance/support | Disabled | Support/finance manual-bank flow | GATE-PROD-004, privacy retention, co-sign | Blocks manual-bank creation; existing verification/reconcile remains visible. |
| `v2_038_auto_approval_enabled` | Operations/security | Disabled | Any automated approval | V2-043 gate, abuse monitors, category policy | Forces all decisions to review. |
| `v2_038_no_collection_refunds_enabled` | Operations/finance | Disabled | Reviewed no-collection production refund handoff | GATE-PROD-005, GATE-PROD-007, amount cap config | Routes all no-collection to review without refund handoff. |
| `v2_038_cold_chain_self_serve_enabled` | Operations/V2-059 owner | Disabled | Cold-chain customer self-serve | V2-059, V2-016 evidence, support staffing | Routes cold-chain to support/operator review. |
| `v2_038_wallet_refund_target_enabled` | Finance/V2-044 owner | Disabled | Wallet refund target | V2-044 production approval | Wallet target hidden; original payment/manual paths only. |
| `v2_038_external_support_sync_enabled` | Support/V2-042 owner | Disabled | Freshdesk/external sync | V2-042 production gate | Local support link remains source of truth. |
| `v2_038_3pl_rto_ingestion_enabled` | Delivery platform/V2-019 owner | Disabled | 3PL RTO ingestion | V2-019 production gate | Rejects 3PL events; first-party only. |

1. Register/confirm V2-038 flags disabled by default.
2. Ship additive schema, RLS, event schemas, OpenAPI routes, generated clients, workers, and UI behind flags.
3. Run CI with V2-003/V2-012/V2-040/V2-059 fakes and no live provider/tax calls.
4. Enable staging seeded orders for packaged returns, first-party failed delivery, operator review, support create-on-behalf, QC, fake refund, fake credit note, and reconciliation.
5. Enable internal operator queue with support and finance observers.
6. Enable customer packaged returns for one internal tenant/outlet.
7. Enable first-party rider failed-delivery flow after device/offline proof tests pass.
8. Enable production money/tax paths only after the embedded GATE-PROD-001 through GATE-PROD-009 checklist passes and evidence is linked.
9. Roll out tenant by tenant with smoke evidence for return, RTO, refund handoff, credit-note state, disposition, denied permission, idempotency replay, dashboard, and rollback.
10. Rollback disables new customer/rider/operator creation and risky action flags while preserving reads, support, refund retry, credit-note resolution, disposition repair, audit, and reconciliation.

### Production Gate Evidence Checklist

Production enablement is blocked until every gate below has approved evidence in `exception_gate_evidence` or the release evidence store, linked from this spec's launch review. Evidence must include owner, timestamp, environment, tenant/outlet scope, artifact URI, artifact hash, and expiry/review date when applicable.

| Gate | Owner | Required evidence | Engineering gate |
|---|---|---|---|
| GATE-PROD-001 Support staffing and runbooks | Support operations | Staffing rota, escalation path, create-on-behalf procedure, customer message catalog approval, more-info SLA handling | Customer/support entry flags remain disabled without approval. |
| GATE-PROD-002 Live refund authority | Finance and V2-012 owner | V2-012 production contract tests, refund dashboard, duplicate-refund alert, provider/manual reconciliation runbook, cap config | `v2_038_live_refund_handoff_enabled` and any production money cap stay disabled. |
| GATE-PROD-003 Credit-note/tax readiness | Finance/tax and V2-040 owner | V2-040 production contract tests, credit-note allocation tests, tax document copy approval, tax reconciliation runbook | `v2_038_live_credit_note_handoff_enabled` stays disabled; taxable close blocked. |
| GATE-PROD-004 Manual-bank controls | Finance/support/privacy | Bank-token flow, masking proof, co-sign workflow, retention/DSAR approval, manual-bank reconciliation runbook | `v2_038_manual_bank_refunds_enabled` stays disabled. |
| GATE-PROD-005 Category, no-collection, and refund policy | Operations, finance, legal/privacy | Category policy, no-collection policy, restricted category handling, fee/refund copy approval, signed amount-cap config | Auto-approval and no-collection production refund handoff stay disabled. |
| GATE-PROD-006 Cold-chain and substitution readiness | Operations, V2-059 owner, rider ops | Cold-chain proof contract, V2-016/V2-059 evidence, rider insulated-bag proof, support escalation | Cold-chain customer self-serve stays disabled. |
| GATE-PROD-007 Fraud/abuse and override monitoring | Operations/security/V2-043 owner | Risk thresholds, override dashboards, alert queries, V2-043 integration or documented manual-review fallback | Auto-approval and operator cap above 0 stay disabled. |
| GATE-PROD-008 Inventory/QC readiness | Inventory/QC and operations | Quarantine/restock/discard runbook, movement confirmation tests, supplier attribution correction flow, daily backlog dashboard | Restock/discard production actions stay review-only/fake until approved. |
| GATE-PROD-009 Observability, smoke, rollback, and support launch | SRE, operations, support, finance/tax | Dashboard screenshots/links, alert dry-run, production smoke results, rollback drill evidence, DLQ runbook, first tenant go/no-go | No production tenant enablement until all smoke and rollback checks pass. |

### Production Smoke and Rollback Evidence

For each tenant/outlet rollout, the launch record must include exact pass/fail evidence for:

- Packaged return creation, duplicate idempotency replay, evidence attach, operator approval, QC restock/quarantine, fake or live refund handoff per flag, credit-note state, reconciliation close denial until all dimensions terminal, and customer timeline visibility.
- First-party failed delivery, GPS quality bucket, retry/RTO route, full prepaid RTO refund allocation including delivery fee, disposition route, and support visibility.
- Support create-on-behalf, ticket link, customer-safe message, co-sign denial for same actor, manual repair debug redaction, and cross-tenant denial.
- Dashboards and alerts for intake, SLA, refund age, credit-note age, disposition backlog, risk/override, compensation backlog, privacy retention defect, and DLQ.
- Rollback drill that disables new customer/rider/operator creation and risky actions while preserving reads, support, refund retry, credit-note sync, disposition repair, audit, compensation, and reconciliation for open exceptions.

BLOCKED DECISION - Production launch approval:

- Owner: Commerce platform owner with support, finance/tax, rider operations, inventory/QC, privacy, SRE, and operations approvers.
- Required decision: approve whether and when a named production tenant/outlet may enable customer-visible returns, live refund handoff, live credit-note handoff, manual-bank refunds, no-collection refunds, auto-approval, cold-chain self-serve, wallet targets, external support sync, or 3PL ingestion.
- Engineering gate: all GATE-PROD-001 through GATE-PROD-009 evidence must be approved and linked before any production flag moves from disabled. Until then, production enablement remains blocked.

## Implementation Notes

- Implement from OpenAPI and event schemas, not old ADR wording.
- Use source transactions for exception state, audit, idempotency, and outbox inserts.
- Do not perform provider calls, tax issuance, inventory movements, support sync, or notifications before source commit.
- Use generated clients for customer, rider, operator, and support surfaces.
- Store exact GPS only in proof tables and authorized evidence views.
- Do not use volatile cache keys for correctness.

## Blocked Decisions and Gates

No additional open product question is allowed to imply readiness. Unknowns are resolved either by disabled/default-off behavior or by explicit blocked decisions:

- Manual-bank refunds: disabled for self-serve; support/finance-only after GATE-PROD-004.
- Credit-note timing: close blocked until V2-040 allowed terminal state.
- Pilot categories: packaged self-serve only after flags and gate evidence; sensitive categories review/disabled.
- Staffing and refund authority: production entry gates, not implementation assumptions.
- Short-weight tolerance tables: manual review; no auto-reject unless a future policy is approved.
- Delivery model: first-party only; 3PL disabled.
- Collection policy: auto no-collection disabled; reviewed no-collection production refunds remain blocked until GATE-PROD-005 and GATE-PROD-007.
- Privacy retention classes: BLOCKED DECISION in Security and Privacy.
- Production launch approval: BLOCKED DECISION in Rollout Plan.

## Definition of Done

- OpenAPI 3.1, JSON Schema, generated clients, and V2-051 event schema artifacts exist at the normative paths and pass generated contract tests.
- Implementation artifacts pass route, event, state-machine, permission, RLS, idempotency, source-of-truth stale-state, refund fake, credit-note fake, inventory fake, compensation/reversal, fraud/abuse, support, privacy, UI, observability, analytics, rollout, and rollback tests.
- All production gates have owner evidence before live enablement, including GATE-PROD-001 through GATE-PROD-009.
- Blocked decisions for privacy retention classes and production launch approval are resolved before any production tenant/outlet flag enablement.
- Support, finance, rider ops, inventory/QC, operations, and tax runbooks are approved.
- Staging rollback drill covers open exception, pending refund, pending credit note, pending disposition, and support timeline.
- First production tenant smoke passes before broader rollout.

## Source References

No external source was independently used by this worker. Payment and tax behavior is consumed through V2-012 and V2-040 contracts.
