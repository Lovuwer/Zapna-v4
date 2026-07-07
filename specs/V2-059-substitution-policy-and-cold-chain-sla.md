spec_id: V2-059
title: Substitution Policy and Cold-Chain Exclusion Hooks
contract_status: Phase 1 implementation contract ready after dependency acceptance; cold-chain SLA production enablement blocked by explicit decisions below
production_enablement_status: Disabled by Default - Phase 1 equal-or-lower-price customer-consented substitutions require disabled flags, dependency acceptance evidence, rollout gates, support readiness, monitoring, and rollback tests; cold-chain SKU fulfillment and SLA claims remain disabled until separate cold-chain gates and blocked decisions are closed.
source_v2_spec: specs_v2/V2-059-substitution-policy-and-cold-chain-sla.md
worker_source: specs_v2_readiness_review/repair_packets/numbered/V2-059.repair.json
autonomous_decisions:
  - AD-059-001 split readiness into contract_status and production_enablement_status.
  - AD-059-002 Phase 1 substitutions are customer-consented equal-or-lower-payable only.
  - AD-059-003 no post-confirmation payable increase without future explicit consent and payment handling.
  - AD-059-004 auto-substitution disabled for Phase 1.
  - AD-059-005 picker-decides substitution disabled for Phase 1.
  - AD-059-006 restricted SKUs excluded fail-closed.
  - AD-059-007 cold-chain and temperature-sensitive SKUs excluded from Phase 1 substitution.
  - AD-059-008 temperature-sensitive fulfillment disabled by default.
  - AD-059-009 lower-price and removal outcomes emit downstream adjustment events.
  - AD-059-010 V2-003 remains reservation authority.
  - AD-059-011 candidate eligibility is server-authoritative.
  - AD-059-012 customer substitution decisions are online-only.
  - AD-059-013 cold-chain production gates are explicit and not satisfied by this Phase 1 substitution contract.
  - AD-059-014 future cold-chain SLA, evidence, breach, customer-claim, refund/RTO, and reversal policy decisions are blocked decisions in this spec.
  - AD-059-015 proposal expiry defaults to 600 seconds, with platform bounds of 300 to 900 seconds.
official_sources_used: []
remaining_human_gates:
  - Integrator acceptance of V2-003 reservation replacement and adjustment-event paths.
  - Integrator acceptance of V2-010 customer app screens and online-only decisions.
  - Integrator acceptance of V2-013 operator review and failure handling.
  - Integrator acceptance of V2-016 picker proposal flow.
  - Integrator acceptance of V2-024 catalog markers for substitution, restriction, and temperature sensitivity.
  - Integrator acceptance of V2-038 refund/RTO/restock/discard paths.
  - Integrator acceptance of V2-039 quote comparison and payable-delta contract.
  - Integrator acceptance of V2-040 invoice and credit-note acknowledgement path.
  - Integrator acceptance of V2-048 flags, V2-051 event schemas, and V2-052 retention.
  - Operations, support, delivery, and finance/legal approval before cold-chain production enablement.
feature_flags:
  v2_059_substitution_policy_enabled: default false; may enable only after dependency evidence exists; does not permit auto-substitution, payable increase, restricted substitution, or cold-chain substitution.
  v2_059_customer_preferences_enabled: default false; may enable after V2-010 screens and API states pass.
  v2_059_picker_proposals_enabled: default false; may enable after V2-016 picker proposal states pass.
  v2_059_auto_substitution_enabled: false for Phase 1.
  v2_059_price_protection_enabled: false for Phase 1.
  v2_059_cold_chain_sla_enabled: false; cannot be enabled by Phase 1 rollout and must fail deployment unless all cold-chain blocked decisions and gates are closed.
  v2_059_manual_temperature_required: dormant until cold-chain production gates pass.
  v2_059_cold_chain_dispatch_block_enabled: dormant while cold-chain fulfillment is disabled; exclusion controls must still reject temperature-sensitive lines from Phase 1 flows.
  v2_059_cold_chain_delivery_decision_enabled: false.
  v2_059_operator_breach_override_enabled: false.
implementation_order:
  - 1. Add dormant schema and enums for substitution policy, preference snapshots, proposals, decisions, events, and cold-chain exclusion fields.
  - 2. Implement server-side candidate filtering for price, stock, restriction, and temperature-sensitive exclusions.
  - 3. Implement customer preference APIs and order-item preference snapshots behind flags.
  - 4. Implement picker proposal creation using server-returned candidates only.
  - 5. Implement customer accept/reject APIs with online fresh-state checks.
  - 6. Integrate accepted replacement with V2-003 reservation replacement.
  - 7. Emit downstream adjustment events for lower-price substitutions and removals.
  - 8. Add operator review surfaces and failure handling.
  - 9. Add metrics, alerts, event schemas, retention, and audit controls.
  - 10. Run shadow mode, dependency contract tests, and rollback tests before any production Phase 1 flag enablement.

# V2-059 Resolved Spec

## Summary

V2-059 owns substitution policy, customer substitution preferences, picker substitution proposals, customer acceptance/rejection, substitution audit history, substitution events, and the cold-chain exclusion controls needed to prevent temperature-sensitive items from entering unsupported flows. It does not own a production cold-chain SLA in Phase 1.

This resolved contract intentionally separates implementation readiness from production enablement:

- The substitution contract is ready to implement for Phase 1 only after the dependency evidence checklist in this spec passes.
- Phase 1 production traffic remains gated until dependency contracts, support workflows, monitoring, rollout thresholds, and rollback tests pass.
- Cold-chain fulfillment is not production-ready.
- Cold-chain SKU substitution, temperature-sensitive fulfillment, breach adjudication, customer cold-chain claims, and cold-chain SLA promises remain disabled by default.

Phase 1 allows only customer-consented substitutions where the accepted candidate does not increase the customer payable amount. V2-059 must not infer consent from silence, push delivery, picker choice, operator action, or tenant policy alone.

V2-059 does not own pricing, promotion calculation, GST calculation, invoice issuance, credit-note issuance, payment collection, refund execution, reservation authority, restock, discard, delivery execution, or restricted SKU legal readiness. It integrates with the owning specs through explicit APIs, events, acknowledgement states, audit records, and support-visible recovery states.

## MVP / Phase classification

### Phase 1: implementation-ready, production-gated substitution workflow

Included:

- Customer substitution preferences.
- Per-order-line preference snapshot.
- Tenant substitution policy with Phase 1-safe settings.
- Server-authoritative candidate eligibility.
- Picker proposal creation for eligible candidates.
- Customer accept/reject workflow.
- Equal-or-lower customer payable replacements only.
- Reservation replacement through V2-003.
- Lower-price or removed-line adjustment events for V2-038, V2-039, and V2-040.
- Operator visibility and failure handling.
- Restricted SKU exclusion controls.
- Cold-chain and temperature-sensitive SKU exclusion controls.

Excluded from Phase 1:

- Auto-substitution.
- Picker-decides substitution.
- Customer payable increases.
- Restricted SKU substitution.
- Cold-chain substitution.
- Temperature-sensitive fulfillment.
- Cold-chain dispatch, delivery customer decisions, restock, discard automation, and SLA claims.

### Phase 2: Future substitution expansion

Potential future capabilities require new approval:

- Auto-substitution within explicit caps.
- Tenant-funded price protection for higher-priced candidates where customer payable does not increase.
- Explicit customer re-authorization and payment handling for payable increases.
- Restricted SKU substitution after V2-046 and compliance gates.

### Phase 3: future cold-chain fulfillment and SLA

Cold-chain production enablement and SLA claims are not included in this Phase 1 contract. Future enablement requires accepted catalog classification, hardware or evidence capture, operations SOP, picker and rider training, delivery capability, refund/RTO handling, invoice/credit-note handling, breach adjudication, customer claim language, observability, support, and rollback evidence. Until those decisions are closed, V2-059 only measures the cold-chain exclusion SLA: 100% of non-ambient, temperature-sensitive, unknown, stale, or conflicting classifications must be rejected before proposal creation and logged as exclusion audit.

## Goals

- Provide a single server-authoritative substitution policy contract.
- Prevent ad hoc substitution behavior in customer, picker, operator, pricing, or delivery systems.
- Allow safe implementation of a bounded Phase 1 substitution flow.
- Ensure every accepted substitution has explicit customer consent and auditable state.
- Prevent post-confirmation customer payable increases in Phase 1.
- Ensure lower-price substitutions and removals flow through downstream adjustment contracts.
- Exclude restricted SKUs from substitution until their owning gates pass.
- Exclude cold-chain and temperature-sensitive SKUs from Phase 1 substitution and fulfillment.
- Add dormant cold-chain evidence and alerting primitives without claiming production readiness.
- Make all production gates concrete and testable.

## Non-goals

- V2-059 does not compute item price, promotion, tax, fee, invoice, credit note, refund, or settlement values.
- V2-059 does not collect additional payment or authorize additional payment after order confirmation.
- V2-059 does not make legal, GST, food-safety, or cold-chain regulatory conclusions.
- V2-059 does not decide whether a restricted SKU may be sold.
- V2-059 does not own inventory counts, stock reservation, stock release, or order lifecycle authority.
- V2-059 does not own rider assignment, dispatch, delivery completion, RTO, return, restock, or discard authority.
- V2-059 does not allow customer silence to count as consent.
- V2-059 does not launch temperature-sensitive fulfillment, cold-chain delivery decisions, or cold-chain SLA claims.

## Dependencies

### Required before Phase 1 production traffic

- V2-003: order, reservation, checkout saga, atomic line replacement, adjustment outbox, order state recovery.
- V2-010: customer app screens, online-only substitution decisions, proposal stale/expired/error states.
- V2-013: operator substitution review, adjustment failure triage, and read-only cold-chain visibility.
- V2-016: picker unavailable-item and proposal workflow using server policy.
- V2-024: catalog and inventory source for candidate relationships, active listings, MRP, stock freshness, restricted markers, and temperature-sensitive markers.
- V2-038: refund, RTO, restock, discard, and operator review for downstream financial or inventory consequences.
- V2-039: quote comparison and payable-delta evaluation.
- V2-040: invoice and credit-note acknowledgement for adjustment events.
- V2-048: feature flag governance and audit.
- V2-051: event schema registry acceptance.
- V2-052: retention, deletion, and audit policy.

### Required before future cold-chain production

- V2-015: rider capability and equipment evidence if riders handle temperature-sensitive orders.
- V2-028: delivery dispatch validation and delivery execution behavior.
- V2-038: breach, refund, RTO, restock, discard, and support review.
- V2-040: invoice and credit-note handling for cold-chain substitutions, removals, refunds, and customer decisions.
- V2-024: complete temperature-sensitive catalog classification.
- Operations and support: SOPs, training, evidence capture, runbooks, and rollback.

### Dependency acceptance evidence required

Each dependency must provide an immutable acceptance artifact before the related Phase 1 flag can receive production traffic. The artifact must name owner, accepted contract version, environment, date, test command or dashboard link, failure policy, and rollback contact.

| Dependency | Required artifact before Phase 1 production traffic |
| --- | --- |
| V2-003 | Passing contract fixture for `reservation_replace_request_id`, atomic replacement, order-state lock behavior, duplicate request idempotency, and rollback from `commit_pending`. |
| V2-010 | Customer app evidence for online-only accept/reject, stale deep-link refetch, expired proposal state, offline disabled controls, and customer-visible reversal/adjustment states. |
| V2-013 | Operator console evidence for filtering, audit trail visibility, adjustment retry, escalation, support handoff, and disabled restricted/cold-chain override controls. |
| V2-016 | Picker app evidence for server-only candidate list, no manual candidate entry, pending proposal pack/handoff block, offline mutation denial, and no cold-chain/restricted candidate display. |
| V2-024 | Catalog/inventory fixture proving active listing, stock freshness, substitution family, MRP/price input, restricted markers, cold-chain class, and unknown-marker fail-closed behavior. |
| V2-038 | Refund/RTO/restock/discard fixture proving V2-059 adjustment events can be acknowledged, failed, retried, and shown to support without V2-059 directly issuing refunds. |
| V2-039 | Quote comparison fixture proving equal, lower, higher, stale, unavailable, and promotion/bundle cases without V2-059 recomputing pricing or tax. |
| V2-040 | Invoice/credit-note acknowledgement fixture for lower-price substitution and removed-line adjustment outcomes. |
| V2-048 | Flag evidence showing default-off state, scoped enablement, audited changes, and emergency disable behavior. |
| V2-051 | Registered schema versions for every event in this spec, including dedupe keys, ordering keys, privacy class, and retention. |
| V2-052 | Retention/deletion/export approval for preference, proposal, audit, notification, and evidence-reference data. |

## Users / actors

- Customer: configures substitution preference, reviews proposed replacements, accepts or rejects proposals.
- Picker: marks item unavailable, views server-eligible candidates, proposes one candidate, and waits for server state.
- Store operator: monitors pending proposals, expired proposals, adjustment failures, and exclusion counts.
- Tenant admin: configures tenant-level substitution policy within allowed platform constraints.
- Support agent: reviews failed, pending, disputed, or customer-contact cases.
- Pricing service: provides quote comparison and payable-delta authority.
- Order and reservation service: owns order item state and stock replacement.
- Refund/RTO service: owns refund, restock, discard, and exception outcomes.
- GST invoicing service: owns invoice and credit-note outcomes.
- Catalog/inventory service: owns product, listing, stock, restricted, and temperature-sensitive source facts.
- Delivery service: owns dispatch and delivery execution for future cold-chain flows.
- Platform operator: controls feature flags, rollout, rollback, schema acceptance, retention, and launch approvals.

## Source of truth and write lifecycle

### Canonical owners

| Data or decision | Source of truth | V2-059 behavior |
| --- | --- | --- |
| Customer substitution preference | V2-059 `customer_substitution_preferences` | Owns current value, versions, updates, audit, and preference events. |
| Per-order-line substitution snapshot | V2-059 `order_item_substitution_snapshots` | Owns immutable snapshot once written; order release to picking is blocked until every line has exactly one snapshot or an explicit ineligible state. |
| Tenant substitution policy | V2-059 `tenant_substitution_policies` | Owns Phase 1-safe policy values and rejects unsupported modes. |
| Candidate eligibility decision | V2-059, using V2-024/V2-039/V2-003 facts | Owns eligibility result and audit; does not own catalog, stock, reservation, or price facts. |
| Catalog/listing/restriction/cold-chain facts | V2-024 | Consumed read-only; missing, stale, unknown, or conflicting values fail closed. |
| Active stock reservation and order lifecycle | V2-003 | V2-059 requests replacement/removal but never mutates stock or order lifecycle directly. |
| Pricing/payable delta | V2-039 frozen quote comparison | V2-059 stores quote IDs and payable delta returned by V2-039; it never recomputes price, promotion, fee, tax, or payable. |
| Refund/RTO/restock/discard | V2-038 | V2-059 emits adjustment intent and exposes acknowledgement status only. |
| GST invoice/credit note | V2-040 | V2-059 emits adjustment intent and exposes acknowledgement status only. |
| Feature flags | V2-048 | V2-059 checks flags server-side before every read that exposes actions and every mutation. |
| Event schema registry | V2-051 | V2-059 publishes only registered event versions. |
| Retention/deletion/export | V2-052 | V2-059 stores retention class and deletion eligibility on every row. |

### Snapshot capture lifecycle

- Trigger: the order service calls `POST /v1/system/orders/{order_id}/substitution-snapshots` immediately after checkout has accepted the frozen pricing/promotion/tax snapshot and before the order is released to picking.
- Writer: V2-059 is the only writer of `order_item_substitution_snapshots`; the order service is the only caller for the snapshot creation system API.
- Idempotency: the snapshot API uses the V2-004 `Idempotency-Key` header and shared `idempotency_record` replay authority. Per-line duplicate protection comes from the immutable `(tenant_id, order_item_id)` row, not from a domain idempotency key.
- Uniqueness: one immutable snapshot per `(tenant_id, order_item_id)`. Snapshot rows must not be updated except for retention metadata; replacement/split lines created by V2-003 must create a new snapshot linked by `parent_snapshot_id`.
- Failure behavior: if any line snapshot write fails, V2-059 returns `snapshot_write_failed`; the order service must keep the order out of picking and retry through its outbox. Picker proposal APIs return `snapshot_missing` until the snapshot exists.
- Conflict behavior: if the customer preference changed after checkout confirmation, the existing snapshot remains authoritative for that order item. New customer preference values affect future orders only.
- Locking: snapshot creation, proposal creation, accept/reject, expiry, adjustment acknowledgement, and rollback transitions use compare-and-swap on `version` plus a row lock on `(tenant_id, order_item_id)`.

### Proposal and audit lifecycle

- V2-059 owns `substitution_proposals`, `substitution_candidate_evaluations`, `substitution_adjustment_links`, and cold-chain exclusion audit rows.
- Only one active proposal may exist per `(tenant_id, order_item_id)`. Active states are `draft`, `pending_customer`, `accepted`, `commit_pending`, `adjustment_pending`, and `operator_review`.
- Mutating calls must include only the `Idempotency-Key` header for idempotent replay. Actor identity comes from the authenticated user or service credential; tenant scope comes from server/object context or the permitted V2-004 `X-Zapna-Tenant-ID` path when no object context exists. `X-Request-ID` is optional correlation input; the server generates one when absent and returns it.
- Every state transition appends `from_state`, `to_state`, `reason_code`, `actor_type`, `actor_id`, `request_id`, optional `idempotency_record_scope`, optional `idempotency_record_ref_hash`, `order_version`, `proposal_version`, and `audit_id`.
- Audit rows are append-only. Corrections use compensating state transitions, not audit mutation.
- Customer consent is valid only when the authenticated customer submits an online `accept` decision against the current proposal version before server expiry and after a fresh proposal refetch.

## User/system journeys

### Journey 1: Customer sets default substitution preference

1. Customer opens substitution preferences in the customer app.
2. App fetches current server policy and customer preference.
3. Customer chooses allowed preference values such as `ask_each_time` or `do_not_substitute`.
4. Server validates tenant policy, feature flag state, and customer identity.
5. Server persists preference and emits `customer_substitution_preference.updated`.
6. Future cart/order lines snapshot the preference at the correct lifecycle point.

### Journey 2: Picker proposes an eligible Phase 1 replacement

1. Picker marks an order line unavailable.
2. Picker app requests candidates from V2-059.
3. Server loads order state, reservation state, catalog markers, stock, restricted markers, temperature-sensitive markers, and V2-039 quote comparison.
4. Server returns only candidates that are active, in stock, equal-or-lower customer payable, unrestricted, ambient/non-temperature-sensitive, and policy-eligible.
5. Picker selects one candidate and submits a proposal.
6. Server creates `substitution_proposal` in `pending_customer` state.
7. Customer is notified by the normal notification path, but notification delivery is not consent.
8. Picking and packing remain blocked for that line until the proposal resolves.

### Journey 3: Customer accepts replacement

1. Customer opens the proposal while online.
2. Customer app fetches fresh proposal state.
3. Customer accepts before expiry.
4. Server revalidates proposal state, stock, restriction, temperature-sensitive exclusion, quote comparison, and order state.
5. Server asks V2-003 to atomically replace the reserved original line with the candidate line.
6. If the candidate is lower customer payable, V2-059 emits an adjustment event and waits for downstream acknowledgement.
7. If reservation replacement and required acknowledgement succeed or move to accepted pending states, the item transitions to `substituted_committed` or `adjustment_pending`.
8. Customer, picker, and operator apps show the server state.

### Journey 4: Customer rejects or proposal expires

1. Customer rejects, or proposal expires without acceptance.
2. Server records rejection or expiry.
3. Original unavailable line moves to removal or operator review according to tenant policy and downstream availability.
4. V2-059 emits adjustment request for removed or lower-payable item when required.
5. V2-038 and V2-040 own refund and tax document effects.
6. Order cannot close cleanly while required downstream acknowledgement is missing.

### Journey 5: Restricted item encountered

1. Original or candidate has restricted, age-gated, controlled, proof-required, unknown, or conflicting markers.
2. V2-059 excludes the line or candidate from substitution.
3. Picker sees no eligible candidate and must use unavailable/removal flow.
4. Server emits exclusion metrics with reason `restricted`.
5. Operator cannot override the exclusion in Phase 1.

### Journey 6: Cold-chain or temperature-sensitive item encountered

1. Original or candidate has cold-chain, chilled, frozen, hot-food, temperature-sensitive, unknown, or conflicting classification.
2. V2-059 excludes the line or candidate from Phase 1 substitution.
3. If the order contains a temperature-sensitive line, production fulfillment remains blocked unless future cold-chain gates pass.
4. Server emits exclusion metrics with reason `cold_chain` or `classification_unknown`.
5. No cold-chain SLA, dispatch decision, delivery customer decision, restock, discard, or breach workflow is enabled by default.

## Functional requirements

### Policy authority

- FR-059-001: V2-059 is the only service that resolves substitution policy for customer, picker, operator, and system flows.
- FR-059-002: Clients must treat V2-059 policy and candidate responses as authoritative.
- FR-059-003: Local cached catalog, price, or search data must not create substitution eligibility.
- FR-059-004: Policy resolution must include tenant policy, customer preference, order-line snapshot, catalog facts, stock state, restriction markers, temperature-sensitive markers, quote comparison, feature flags, and order state.

### Phase 1 eligibility

- FR-059-010: A candidate is eligible in Phase 1 only if the customer payable amount is equal to or lower than the original line payable amount.
- FR-059-011: A candidate that increases customer payable must be rejected with `substitute_payable_increase_requires_new_consent`.
- FR-059-012: The future presence of price protection data must not permit customer payable increase in Phase 1.
- FR-059-013: Auto-substitution must be disabled in Phase 1.
- FR-059-014: Picker-decides substitution must be disabled in Phase 1.
- FR-059-015: Customer silence, timeout, notification delivery, or chat acknowledgement must not be accepted as consent.

### Customer preferences

- FR-059-020: Customer preference default is `ask_each_time` unless the customer explicitly selects a stricter option.
- FR-059-021: Allowed Phase 1 preferences are `ask_each_time` and `do_not_substitute`.
- FR-059-022: Preference snapshot must be captured per order line so later preference edits do not mutate already-confirmed order-line consent rules.
- FR-059-023: A customer may tighten future preferences at any time.
- FR-059-024: A customer may not use preference settings to permit restricted, cold-chain, temperature-sensitive, payable-increase, or auto-substitution behavior in Phase 1.

### Tenant policy

- FR-059-030: Tenant policy may define whether substitution proposals are allowed for ambient eligible SKUs.
- FR-059-031: Tenant policy may define proposal expiry duration within platform bounds: minimum 300 seconds, default 600 seconds, maximum 900 seconds.
- FR-059-032: Tenant policy may define whether unavailable items move to removal or operator review after rejection/expiry.
- FR-059-033: Tenant policy cannot override customer consent, payable-increase prohibition, restricted SKU exclusion, or cold-chain exclusion.
- FR-059-034: Tenant policy changes must be audited and emitted as `substitution_policy.updated`.

### Candidate filtering

- FR-059-040: Candidate filtering must require active listing, available inventory, fresh stock state, valid MRP/price input, and V2-039 quote comparison.
- FR-059-041: Candidate filtering must exclude restricted or uncertain restricted-status items.
- FR-059-042: Candidate filtering must exclude cold-chain, temperature-sensitive, chilled, frozen, hot-food, or uncertain temperature-status items.
- FR-059-043: Candidate filtering must exclude items that change brand, pack, HSN, GST category, or other sensitive attributes when downstream contracts mark those differences as not eligible.
- FR-059-044: Candidate filtering must return exclusion reasons for audit and observability, but client copy must not expose sensitive internal policy details.

### Proposal workflow

- FR-059-050: Picker may create a proposal only from a server-returned candidate.
- FR-059-051: Only one active proposal may exist per order line unless the earlier proposal is terminal or explicitly superseded by the server.
- FR-059-052: Proposal creation must be idempotent by picker action ID.
- FR-059-053: Proposal expiry must be server-timestamp based.
- FR-059-054: Pack, handoff, and order completion must be blocked while proposal state is non-terminal.
- FR-059-055: Proposal accept/reject must require online fresh server state.
- FR-059-056: Proposal creation must fail with `active_proposal_exists` when another active proposal exists for the same order line.
- FR-059-057: Proposal creation must store `candidate_evaluation_id`, `policy_snapshot_version`, `quote_id`, `proposal_expires_at`, and `proposal_version` before sending customer notification.

### Acceptance and commit

- FR-059-060: On customer acceptance, server must revalidate all eligibility conditions before committing.
- FR-059-061: Accepted substitution must call V2-003 reservation replacement rather than directly mutating order or stock.
- FR-059-062: If stock becomes unavailable during acceptance, server must move proposal to `candidate_unavailable` and require a new proposal, removal, or operator review.
- FR-059-063: If quote comparison changes from equal-or-lower to payable increase, server must reject acceptance with `substitute_payable_increase_requires_new_consent`.
- FR-059-064: If restricted or cold-chain classification changes to ineligible before commit, server must reject acceptance and emit exclusion audit.

### Rejection, timeout, and removal

- FR-059-070: Customer rejection is terminal for that proposal.
- FR-059-071: Customer timeout is not consent.
- FR-059-072: Rejection or timeout may remove the unavailable line only through the downstream adjustment path.
- FR-059-073: V2-059 must not directly issue refunds or credit notes.
- FR-059-074: Failed downstream acknowledgement keeps the order in `adjustment_pending` or `operator_review`.

### Restricted SKU exclusion

- FR-059-080: Restricted originals are not eligible for substitution in Phase 1.
- FR-059-081: Restricted candidates are not eligible for substitution in Phase 1.
- FR-059-082: Unknown or conflicting restricted classification must fail closed.
- FR-059-083: Operator override cannot bypass restricted exclusion in Phase 1.
- FR-059-084: API errors must use stable denied reason `restriction.substitution_denied` where relevant.

### Cold-chain exclusion

- FR-059-090: Cold-chain and temperature-sensitive originals are not eligible for Phase 1 substitution.
- FR-059-091: Cold-chain and temperature-sensitive candidates are not eligible for Phase 1 substitution.
- FR-059-092: Unknown or conflicting temperature-sensitive classification must fail closed.
- FR-059-093: Customer, picker, tenant, and operator controls cannot bypass cold-chain exclusion.
- FR-059-094: V2-059 must expose exclusion counts and audit rows for cold-chain and classification-unknown outcomes.
- FR-059-095: Temperature-sensitive fulfillment must remain disabled until cold-chain production gates pass.

### Future cold-chain evidence hooks

- FR-059-100: Dormant cold-chain schema may be implemented for future evidence capture, breach state, and alert history.
- FR-059-101: Dormant cold-chain APIs must return `feature_disabled` or equivalent until production gates pass.
- FR-059-102: Future cold-chain policy thresholds must be configuration-driven and approved through operations gates.
- FR-059-103: Future cold-chain evidence must be immutable or append-only once used for a dispatch, delivery, refund, RTO, restock, discard, or customer decision.

### Cold-chain SLA measurement

- FR-059-104: Phase 1 has only an exclusion SLA, not a fulfillment SLA. The measured target is 100% server-side denial before proposal creation for any original or candidate with cold-chain, chilled, frozen, hot-food, temperature-sensitive, unknown, stale, missing, or conflicting classification.
- FR-059-105: Phase 1 exclusion SLA denominator is all candidate evaluations and direct proposal attempts where V2-024 source facts mark original or candidate as non-ambient, temperature-sensitive, unknown, stale, missing, or conflicting.
- FR-059-106: Phase 1 exclusion SLA numerator is the subset of denominator attempts that return `cold_chain.substitution_denied` or `classification_unknown`, create no active proposal, expose no picker/customer candidate action, and emit `cold_chain.item_excluded`.
- FR-059-107: Any denominator attempt that reaches `pending_customer`, picker candidate display, dispatch, breach workflow, or customer-facing cold-chain claim is a severity-page incident and triggers cohort rollback.
- FR-059-108: Future cold-chain fulfillment SLA measurement is blocked until BD-059-001 and BD-059-002 close; no future measurement value may be inferred from Phase 1 exclusion metrics.

### Financial and tax boundaries

- FR-059-110: V2-059 must call V2-039 for quote comparison.
- FR-059-111: V2-059 must not compute tax, promotion, invoice, credit-note, refund, or settlement values.
- FR-059-112: Lower-price substitution and removal must emit canonical adjustment events.
- FR-059-113: V2-059 must wait for downstream acknowledgement where order closure depends on refund or tax document state.
- FR-059-114: V2-059 must never issue, approve, or reverse a refund directly; reversal, refund, RTO, restock, discard, invoice, and credit-note effects must occur through V2-038 and V2-040 acknowledgement contracts.

### Notification and consent

- FR-059-120: Proposal notification must be attempted within 10 seconds of `substitution.proposal_created` for the customer's configured order-notification channel and must create a notification audit row with `notification_id`, `proposal_id`, `channel`, `send_state`, and `sent_at`.
- FR-059-121: Notification delivery, read receipt, chat acknowledgement, or push tap is never consent.
- FR-059-122: Proposal deep links must refetch current server state before showing accept/reject controls.
- FR-059-123: If the proposal has less than 120 seconds until expiry when opened, the customer app must show the exact expiry time and keep controls disabled after server expiry.
- FR-059-124: If notification send fails, the proposal remains `pending_customer`; picker and operator views must show `notification_failed`, and the escalation job must move the case to `operator_review` when pending age exceeds `proposal_timeout_seconds + 60`.

## Data model

### Enums

`substitution_preference`

- `ask_each_time`
- `do_not_substitute`

`substitution_policy_mode`

- `proposals_disabled`
- `ask_customer`

Disabled in Phase 1:

- `auto_within_caps`
- `picker_decides_within_caps`

`substitution_proposal_state`

- `draft`
- `pending_customer`
- `accepted`
- `rejected`
- `expired`
- `candidate_unavailable`
- `commit_pending`
- `substituted_committed`
- `adjustment_pending`
- `operator_review`
- `failed`
- `cancelled`

`candidate_exclusion_reason`

- `price_increase`
- `restricted`
- `cold_chain`
- `classification_unknown`
- `stock_unavailable`
- `listing_inactive`
- `policy_denied`
- `quote_unavailable`
- `order_state_invalid`
- `reservation_state_invalid`

`cold_chain_class`

- `ambient`
- `chilled`
- `frozen`
- `hot_food`
- `unknown`

Only `ambient` with no temperature-sensitive marker is eligible in Phase 1.

### Tables

`customer_substitution_preferences`

- `id`
- `tenant_id`
- `customer_id`
- `default_preference`
- `version`
- `audit_id`
- `retention_class`
- `deleted_at`
- `created_at`
- `updated_at`
- `updated_by_actor_type`
- `updated_by_actor_id`

`order_item_substitution_snapshots`

- `id`
- `tenant_id`
- `order_id`
- `order_item_id`
- `customer_id`
- `customer_preference`
- `tenant_policy_version`
- `policy_snapshot_version`
- `order_version`
- `idempotency_record_scope` nullable
- `idempotency_record_ref_hash` nullable
- `parent_snapshot_id` nullable
- `retention_class`
- `captured_at`
- `phase1_equal_or_lower_only`
- `auto_substitution_allowed` default false
- `picker_decides_allowed` default false
- `restricted_exclusion_required` default true
- `cold_chain_exclusion_required` default true

`tenant_substitution_policies`

- `id`
- `tenant_id`
- `mode`
- `proposal_timeout_seconds`
- `unavailable_after_timeout_action`
- `phase1_equal_or_lower_only` default true
- `restricted_exclusion_required` default true
- `cold_chain_exclusion_required` default true
- `created_at`
- `updated_at`
- `updated_by_actor_id`
- `audit_id`
- `retention_class`
- `version`

`substitution_proposals`

- `id`
- `tenant_id`
- `order_id`
- `order_item_id`
- `original_sku_id`
- `candidate_sku_id`
- `state`
- `picker_id`
- `customer_id`
- `proposal_expires_at`
- `customer_decision_at`
- `customer_decision_actor_id`
- `original_payable_paise`
- `candidate_payable_paise`
- `payable_delta_paise`
- `quote_id`
- `reservation_replace_request_id`
- `adjustment_event_id`
- `failure_code`
- `notification_id`
- `notification_state`
- `rollback_reason`
- `audit_id`
- `version`
- `retention_class`
- `created_at`
- `updated_at`

`substitution_candidate_evaluations`

- `id`
- `tenant_id`
- `order_id`
- `order_item_id`
- `candidate_sku_id`
- `eligible`
- `exclusion_reason`
- `catalog_version`
- `inventory_snapshot_id`
- `price_quote_id`
- `restricted_marker`
- `cold_chain_class`
- `temperature_sensitive`
- `policy_snapshot_version`
- `eligible_response_hash`
- `request_id`
- `retention_class`
- `evaluated_at`

`substitution_adjustment_links`

- `id`
- `tenant_id`
- `order_id`
- `order_item_id`
- `proposal_id`
- `adjustment_event_id`
- `downstream_owner`
- `ack_state`
- `ack_at`
- `failure_code`
- `retry_count`
- `last_retry_at`
- `support_case_id`
- `retention_class`
- `created_at`
- `updated_at`

`cold_chain_exclusion_audit`

- `id`
- `tenant_id`
- `order_id`
- `order_item_id`
- `sku_id`
- `actor_type`
- `source_flow`
- `cold_chain_class`
- `temperature_sensitive`
- `classification_state`
- `exclusion_reason`
- `source_fact_version`
- `audit_id`
- `retention_class`
- `created_at`

### Catalog fields consumed from V2-024 and related specs

V2-059 consumes, but does not own, these source facts:

- `substitution_family_id`
- `restricted_category_code`
- `restricted_substitution_eligible`
- `cold_chain_class`
- `temperature_sensitive`
- `cold_chain_fulfillment_enabled`
- `cold_chain_substitution_eligible`
- `listing_state`
- `mrp`
- `price_input_id`
- `inventory_snapshot_id`
- `stock_freshness_state`

Unknown, missing, stale, or conflicting values fail closed.

### Database constraints, indexes, and retention

| Table | Required constraints and indexes | Retention and privacy behavior |
| --- | --- | --- |
| `customer_substitution_preferences` | Unique `(tenant_id, customer_id)`; optimistic lock on `version`; `default_preference` enum check; audit row required for every update. | Current row retained until account deletion or tenant deletion. Update audit retained for 400 days, then anonymized to tenant-level counts unless V2-052 requires legal hold. |
| `order_item_substitution_snapshots` | Unique `(tenant_id, order_item_id)`; immutable after insert except retention fields; indexed by `(tenant_id, order_id)`; optional support lookup index over `idempotency_record_scope` and `idempotency_record_ref_hash` is non-authoritative. | Retained for 400 days after order closure. Export/delete follows order-data rules; deletion masks customer ID and keeps non-personal state counts. |
| `tenant_substitution_policies` | Unique `(tenant_id, version)`; one active version per tenant; `proposal_timeout_seconds between 300 and 900`; unsupported modes rejected by check constraint while Phase 1. | Active policy retained while tenant active. Superseded policy versions retained for 400 days for audit. |
| `substitution_proposals` | Unique active proposal partial index on `(tenant_id, order_item_id)` where state in active states; optimistic lock on `version`; `candidate_payable_paise <= original_payable_paise` check for Phase 1 committed proposals; optional support lookup index over `idempotency_record_scope` and `idempotency_record_ref_hash` is non-authoritative. | Proposal and customer-decision personal data retained for 400 days after order closure, then customer ID is masked unless linked to an open dispute or financial document. |
| `substitution_candidate_evaluations` | Unique `(tenant_id, order_item_id, candidate_sku_id, policy_snapshot_version, quote_id)`; response hash stored for contract replay; ineligible rows may store reason but not sensitive restricted-category detail. | Raw rows retained for 180 days; aggregate counts retained for 400 days. |
| `substitution_adjustment_links` | Unique `(tenant_id, adjustment_event_id)`; unique `(tenant_id, proposal_id, downstream_owner)`; retry count capped at 3; state enum check. | Retained for 400 days, or aligned to V2-040/V2-038 financial record retention when downstream acknowledgement references a tax/refund artifact. |
| `cold_chain_exclusion_audit` | Indexed by `(tenant_id, order_id)`, `(tenant_id, sku_id)`, and `(tenant_id, created_at)`; no customer-visible cold-chain claims stored. | Raw rows retained 180 days; aggregate exclusion metrics retained 400 days. Evidence IDs for future cold-chain are not collected in Phase 1. |

## API contract

All APIs are JSON over existing `/v1/*` namespaces. V2-059 owns the schemas below and must publish OpenAPI fixtures for every endpoint before implementation starts. Unknown fields are rejected with `validation_failed`.

### Common request and response rules

| Rule | Requirement |
| --- | --- |
| Auth | Customer APIs require authenticated customer session. Picker APIs require assigned picker identity. Operator APIs require tenant/store operator role. Tenant admin APIs require tenant admin role. Support APIs require active support case assignment. System APIs require service-to-service identity. |
| Tenant scope | Every request uses server-derived `tenant_id` from the addressed object, authenticated session, service context, or permitted V2-004 `X-Zapna-Tenant-ID`; clients may not choose another tenant through body or query. Cross-tenant object IDs return `not_found`. |
| Idempotency | Mutating APIs require the `Idempotency-Key` header only. Replay, canonical `request_hash`, response storage, TTL, and conflict handling are authoritative in the shared V2-004 `idempotency_record`. Duplicate successful keys return the original status code and response body. Duplicate keys with different canonical `request_hash` return 409 `idempotency.key_reuse`. |
| Audit | Actor type and actor ID are derived from trusted auth or service identity, not `X-Actor-Type` or `X-Actor-Id`. `X-Request-ID` is optional correlation input; if absent, the server generates `meta.request_id`. Response `meta.audit_id` is required for every mutation and for read APIs that expose support/operator audit trails. |
| Optimistic lock | Mutations that change a proposal require `proposal_version`; stale versions return `proposal_version_stale`. Policy updates require `policy_version`; stale versions return `policy_version_stale`. |
| Privacy | API responses may include stable exclusion reason codes but must not include restricted-category internals, legal rationale, staff personal data, or cold-chain evidence bodies. |

Success envelope:

```json
{
  "data": {},
  "meta": {
    "schema_version": "v2_059.api.v1",
    "request_id": "req_123",
    "audit_id": "aud_123",
    "server_time": "2026-06-15T10:00:00Z"
  }
}
```

Error envelope:

```json
{
  "error": {
    "code": "proposal_expired",
    "message": "Proposal is no longer actionable.",
    "safe_user_message_key": "substitution.proposal_expired",
    "field_errors": [],
    "retryable": false,
    "request_id": "req_123",
    "audit_id": "aud_123"
  }
}
```

Common error codes: `unauthorized`, `forbidden`, `not_found`, `validation_failed`, `idempotency_required`, `idempotency.key_reuse`, `feature_disabled`, `snapshot_missing`, `snapshot_write_failed`, `policy_denied`, `order_state_invalid`, `reservation_state_invalid`, `stock_stale`, `candidate_unavailable`, `quote_unavailable`, `proposal_not_pending`, `proposal_expired`, `proposal_version_stale`, `policy_version_stale`, `active_proposal_exists`, `substitute_payable_increase_requires_new_consent`, `restriction.substitution_denied`, `cold_chain.substitution_denied`, `classification_unknown`, `downstream_ack_failed`, `retry_limit_exceeded`, `support_case_required`, `rate_limited`.

### Shared schemas

`Preference`: `preference_id`, `tenant_id`, `customer_id`, `default_preference`, `version`, `allowed_values`, `updated_at`, `audit_id`.

`Policy`: `policy_id`, `tenant_id`, `mode`, `proposal_timeout_seconds`, `proposal_timeout_min_seconds`, `proposal_timeout_max_seconds`, `unavailable_after_timeout_action`, `phase1_equal_or_lower_only`, `restricted_exclusion_required`, `cold_chain_exclusion_required`, `version`, `updated_at`, `audit_id`.

`Snapshot`: `snapshot_id`, `tenant_id`, `order_id`, `order_item_id`, `customer_id`, `customer_preference`, `tenant_policy_version`, `policy_snapshot_version`, `order_version`, `captured_at`, `phase1_equal_or_lower_only`, `restricted_exclusion_required`, `cold_chain_exclusion_required`, `audit_id`.

`Candidate`: `candidate_evaluation_id`, `candidate_sku_id`, `candidate_name`, `candidate_pack`, `candidate_payable_paise`, `original_payable_paise`, `payable_delta_paise`, `quote_id`, `inventory_snapshot_id`, `stock_freshness_state`, `eligible`, `exclusion_reason`, `evaluation_expires_at`.

`Proposal`: `proposal_id`, `tenant_id`, `order_id`, `order_item_id`, `original_sku_id`, `candidate_sku_id`, `state`, `proposal_version`, `proposal_expires_at`, `customer_decision_at`, `original_payable_paise`, `candidate_payable_paise`, `payable_delta_paise`, `quote_id`, `reservation_replace_request_id`, `adjustment_event_id`, `notification_state`, `failure_code`, `allowed_actions`, `audit_id`.

`AdjustmentAck`: `adjustment_event_id`, `proposal_id`, `downstream_owner`, `ack_state`, `ack_at`, `failure_code`, `retry_count`, `support_case_id`.

`SupportCase`: `support_case_id`, `proposal_id`, `order_id`, `customer_id_masked`, `state`, `reason_code`, `allowed_actions`, `customer_contact_required`, `latest_customer_message_key`, `audit_ids`, `sla_due_at`.

### Customer APIs

| Endpoint | Auth and idempotency | Request schema | Success response `data` | Error behavior and audit |
| --- | --- | --- | --- | --- |
| `GET /v1/customer/substitution-preferences` | Customer session; no idempotency. | No body. | `Preference` plus `Policy` summary and `feature_state`. | `feature_disabled` returns read-only default `ask_each_time`; audit not required. |
| `PUT /v1/customer/substitution-preferences` | Customer session; idempotency required. | `default_preference` enum. | Updated `Preference`. Emits `customer_substitution_preference.updated`. | Reject unsupported values with `validation_failed`; duplicate returns same `Preference`; audit required. |
| `PUT /v1/cart/items/{cart_item_id}/substitution-preference` | Customer session; idempotency required. | `preference` enum, `cart_version`. | Item-level pending preference and effective `Policy` summary. | If cart is checked out return `order_state_invalid`; this does not mutate confirmed order snapshots; audit required. |
| `GET /v1/orders/{order_id}/substitution-proposals` | Customer session; no idempotency. | Query: optional `state`, `include_history` boolean. | Array of customer-visible `Proposal` objects with safe item names, payable delta, expiry, allowed actions, and no internal restricted/cold-chain rationale. | Cross-customer order returns `not_found`; stale deep links must call this before showing actions. |
| `POST /v1/orders/{order_id}/substitution-proposals/{proposal_id}/respond` | Customer session; idempotency required. | `decision` enum `accept`/`reject`, `proposal_version`. | Updated `Proposal`; on accept may include `AdjustmentAck` summary when lower-price adjustment is required. | On accept, V2-059 revalidates stock, restriction, cold-chain, quote, and order state. Errors above are terminal only when response includes terminal state. Emits accepted/rejected/commit events; audit required. |

### Picker APIs

| Endpoint | Auth and idempotency | Request schema | Success response `data` | Error behavior and audit |
| --- | --- | --- | --- | --- |
| `GET /v1/picker/orders/{order_id}/items/{order_item_id}/substitution-policy` | Assigned picker; no idempotency. | No body. | Resolved `Policy`, `Snapshot`, allowed picker actions, blocking reasons, `proposal_timeout_seconds`, active proposal summary. | `snapshot_missing`, `order_state_invalid`, and `feature_disabled` return no mutating actions. |
| `GET /v1/picker/orders/{order_id}/items/{order_item_id}/substitution-candidates` | Assigned picker; no idempotency. | Query: optional `limit` 1-20. | Array of eligible `Candidate` objects and aggregate `excluded_counts_by_reason`. Restricted/cold-chain candidates are never selectable. | If all candidates excluded, return empty array with reasons; no sensitive internal details. Emits `substitution.policy_resolved` and candidate exclusion events. |
| `POST /v1/picker/orders/{order_id}/items/{order_item_id}/substitution-proposals` | Assigned picker; idempotency required. | `candidate_sku_id`, `candidate_evaluation_id`. | Created `Proposal` in `pending_customer` with `proposal_expires_at` and `notification_state`. | Reject manual or stale candidates with `validation_failed` or `candidate_unavailable`; reject duplicate active proposal with `active_proposal_exists`; audit required. |
| `POST /v1/picker/orders/{order_id}/items/{order_item_id}/mark-unavailable` | Assigned picker; idempotency required. | `reason_code`, `picker_action_id`, optional non-sensitive note. | Current order-item substitution state, active proposal if created separately, allowed next actions. | Must not trigger refund, credit note, auto-substitution, or cold-chain behavior directly; audit required. |

### Operator APIs

| Endpoint | Auth and idempotency | Request schema | Success response `data` | Error behavior and audit |
| --- | --- | --- | --- | --- |
| `GET /v1/operator/substitution-proposals` | Store operator; no idempotency. | Query: `store_id`, optional `state`, `age_gte_seconds`, `failure_code`, `pending_ack`, `exclusion_reason`, pagination. | Paginated proposal summaries, SLA age, adjustment status, and allowed actions. | Results scoped to tenant/store; audit read event when exporting or viewing customer-linked detail. |
| `GET /v1/operator/substitution-proposals/{proposal_id}` | Store operator; no idempotency. | No body. | Full `Proposal`, audit transition list, `AdjustmentAck`, notification state, support case link, and allowed actions. | Restricted/cold-chain override actions absent in Phase 1. |
| `POST /v1/operator/substitution-proposals/{proposal_id}/retry-adjustment` | Store operator; idempotency required. | `proposal_version`, `reason_code`. | Updated `AdjustmentAck` and `Proposal` state. | Retry limit is 3 total attempts per downstream owner; after limit returns `retry_limit_exceeded` and opens support/operator escalation. |
| `GET /v1/operator/cold-chain/exclusions` | Store operator; no idempotency. | Query: `store_id`, `from`, `to`, optional `classification_state`, pagination. | Aggregate counts and masked examples of `cold_chain_exclusion_audit`. | Does not expose dispatch, delivery, breach, evidence, or customer claim controls. |

### Support APIs

| Endpoint | Auth and idempotency | Request schema | Success response `data` | Error behavior and audit |
| --- | --- | --- | --- | --- |
| `GET /v1/support/substitution-cases` | Support agent with assigned case queue; no idempotency. | Query: `case_state`, `reason_code`, `sla_due_before`, pagination. | Paginated `SupportCase` summaries with masked customer identifiers and no restricted-category internals. | Requires support case predicate; otherwise `support_case_required`; audit read required. |
| `GET /v1/support/substitution-cases/{support_case_id}` | Assigned support agent; no idempotency. | No body. | `SupportCase`, proposal state, notification history, adjustment acknowledgement, allowed runbook steps, and customer-contact template keys. | Cross-case access returns `not_found`; audit read required. |
| `POST /v1/support/substitution-cases/{support_case_id}/retry-adjustment` | Assigned support agent; idempotency required. | `proposal_version`, `reason_code`. | Updated `AdjustmentAck`, retry count, and case state. | Same retry cap as operator; support cannot accept/reject on behalf of customer. |
| `POST /v1/support/substitution-cases/{support_case_id}/contact-customer` | Assigned support agent; idempotency required. | `template_key`, `channel`, `proposal_version`. | Notification audit record with `send_state`. | Contact message must be informational only; it cannot collect consent outside customer app accept/reject API. |

### Tenant admin APIs

| Endpoint | Auth and idempotency | Request schema | Success response `data` | Error behavior and audit |
| --- | --- | --- | --- | --- |
| `GET /v1/operator/substitution-policy` | Tenant admin; no idempotency. | No body. | Active `Policy`, platform bounds, disabled future modes and reasons. | Read audit required when policy history is included. |
| `PUT /v1/operator/substitution-policy` | Tenant admin; idempotency required. | `mode`, `proposal_timeout_seconds`, `unavailable_after_timeout_action`, `policy_version`. | Updated `Policy`. Emits `substitution_policy.updated`. | Reject timeout outside 300-900 seconds, payable increases, auto-substitution, picker-decides, restricted substitution, or cold-chain substitution with `policy_denied`; audit required. |

### System APIs

| Endpoint | Auth and idempotency | Request schema | Success response `data` | Error behavior and audit |
| --- | --- | --- | --- | --- |
| `POST /v1/system/orders/{order_id}/substitution-snapshots` | Order service identity; idempotency required. | `order_version`, `customer_id`, `items[]` with `order_item_id`, `sku_id`, `quantity`, `checkout_snapshot_id`. | Array of `Snapshot` objects and per-line write status. | Any failed line returns `snapshot_write_failed`; order must not release to picking until all lines succeed; audit required. |
| `POST /v1/system/substitution-proposals/{proposal_id}/expire` | System job identity; idempotency required. | `proposal_version`, `server_time`, `job_run_id`. | Updated `Proposal` in `expired` or existing terminal state. | If proposal already accepted/rejected, returns current state without changing it. Emits expiry event when transition occurs. |
| `POST /v1/system/substitution-proposals/{proposal_id}/rollback` | Platform operator or rollback job identity; idempotency required. | `proposal_version`, `rollback_reason`, `target_state`, `notify_customer` boolean, `job_run_id`. | Updated `Proposal`, rollback audit, and notification audit when applicable. | Target state must match rollback matrix below; invalid target returns `validation_failed`; audit required. |
| `POST /v1/system/substitution-adjustments/{adjustment_event_id}/ack` | V2-038/V2-039/V2-040 service identity; idempotency required. | `downstream_owner`, `ack_state` enum `acknowledged`/`failed`, `failure_code`, `downstream_artifact_id`, `occurred_at`. | Updated `AdjustmentAck` and affected `Proposal` state. | Failed acknowledgement moves to `adjustment_pending` or `operator_review`; audit required. |
| `POST /v1/system/cold-chain/evaluate-breach` | System identity; idempotency required. | Phase 1 request body must be empty. | Always returns `feature_disabled` while `v2_059_cold_chain_sla_enabled` is false. | Any non-disabled production response is a launch blocker and page-worthy incident. |

## State machines

### Order item substitution state

Initial states:

- `not_evaluated`
- `eligible_for_phase1`
- `ineligible_restricted`
- `ineligible_cold_chain`
- `ineligible_price_increase`
- `ineligible_policy`
- `ineligible_stock`

Active states:

- `unavailable_reported`
- `proposal_pending_customer`
- `proposal_accepted_commit_pending`
- `adjustment_pending`
- `operator_review`

Terminal states:

- `substituted_committed`
- `removed_pending_downstream`
- `removed_acknowledged`
- `original_fulfilled`
- `cancelled`
- `failed_terminal`

Rules:

- `proposal_pending_customer` blocks pack and handoff.
- `proposal_accepted_commit_pending` must resolve through V2-003.
- `adjustment_pending` must not close until required downstream acknowledgement exists.
- `ineligible_restricted` and `ineligible_cold_chain` cannot transition to proposal creation in Phase 1.

### Substitution proposal state

Allowed transitions:

- `draft` to `pending_customer`
- `pending_customer` to `accepted`
- `pending_customer` to `rejected`
- `pending_customer` to `expired`
- `pending_customer` to `candidate_unavailable`
- `accepted` to `commit_pending`
- `commit_pending` to `substituted_committed`
- `commit_pending` to `adjustment_pending`
- `commit_pending` to `operator_review`
- Any non-terminal state to `failed` only with failure code and audit trail

Disallowed transitions:

- `expired` to `accepted`
- `rejected` to `accepted`
- `candidate_unavailable` to `accepted`
- `failed` to `accepted`
- Any state to auto-substituted in Phase 1

### Cold-chain state

Phase 1 allowed states:

- `not_applicable_ambient`
- `excluded_temperature_sensitive`
- `excluded_classification_unknown`
- `feature_disabled`

Future gated states, dormant in Phase 1:

- `evidence_required`
- `picked_with_evidence`
- `packed_with_evidence`
- `dispatch_blocked`
- `in_transit_with_evidence`
- `breach_suspected`
- `breach_confirmed`
- `customer_decision_pending`
- `discard_required`
- `resolved`

No future gated state may be production-reachable until cold-chain gates pass.

### Rollback, recovery, and reversal matrix

Rollback is a state transition recorded by V2-059, not a direct stock, refund, invoice, or tax mutation. Any stock/order reversal must go through V2-003; any refund/RTO/restock/discard through V2-038; any invoice or credit-note effect through V2-040.

| Current state | Safe rollback or recovery target | Required action | Customer notification | Support/admin visibility | Deterministic test assertion |
| --- | --- | --- | --- | --- | --- |
| `pending_customer` | `expired` or `operator_review` | Disable accept/reject, keep original line unresolved, preserve proposal audit. | Send informational cancellation/expiry notice when notification channel is available; no consent inferred. | Operator/support see `rollback_reason` and `notification_state`. | New accept returns `proposal_not_pending`; pack/handoff remains blocked until removal/review resolves. |
| `accepted` before V2-003 call | `operator_review` | Do not mutate order; mark consent recorded but commit not started; require operator/support review. | Notify that accepted replacement is under review and payable is not increased. | Support case opens if state age exceeds 300 seconds. | No `reservation_replace_request_id`; no adjustment event published. |
| `commit_pending` | `operator_review` or `candidate_unavailable` | Ask V2-003 for current replacement status; if no commit exists, cancel proposal; if commit exists, continue reconciliation. | Notify only after V2-003 status is known. | Operator sees V2-003 status, request ID, and next allowed action. | Duplicate rollback cannot create two replacement requests. |
| `substituted_committed` | No local rollback; compensating adjustment only | If downstream reversal is needed, emit adjustment intent to V2-038/V2-040 and wait for acknowledgement. | Notify customer of final item state and any lower-payable/refund/credit-note pending state. | Support sees downstream owner and artifact IDs. | V2-059 never writes stock/order/refund tables directly. |
| `adjustment_pending` | `operator_review` after stale threshold | Retry outbox/ack reconciliation up to 3 total attempts per downstream owner; then escalate. | Notify only if customer-visible refund/credit-note or item state is delayed beyond 10 minutes. | Case reason `adjustment_ack_stale`; retry history visible. | After 3 failed retries, API returns `retry_limit_exceeded` and opens/links support case. |
| `operator_review` | Existing terminal state or downstream-owned recovery | Human may retry allowed backend action or contact customer from templates; cannot override restricted/cold-chain exclusions. | Informational templates only; support cannot accept/reject for customer. | Full audit timeline and runbook state required. | Restricted/cold-chain override controls are absent and API returns `forbidden`. |
| `failed` | `operator_review` or `failed_terminal` | Classify failure as retryable/non-retryable; attach support case for customer-impacting failures. | Notify when item removal, substitution failure, or refund/credit-note delay affects customer-visible order. | Failure code, owner, and next action visible. | Non-retryable failure blocks order closure until downstream owner acknowledges required outcome. |
| Feature disabled mid-flow | New proposals rejected; existing active proposals go to `expired` or `operator_review` | Rollback job processes active proposals within 5 minutes of flag disable; no new candidate exposure. | Notify customers with pending proposals that substitution is unavailable for that line. | Rollback dashboard shows count by state and tenant/store. | `POST create proposal` returns `feature_disabled`; pending states are drained within 5 minutes in test fixture. |

### Refund, credit-note, and reversal boundary

- V2-059 records substitution state and emits adjustment intent; it does not calculate, approve, execute, reverse, or settle refunds, credit notes, tax changes, restock, discard, or RTO.
- Lower-price substitution and removed-line outcomes must include `adjustment_event_id`, `order_id`, `order_item_id`, `proposal_id`, `original_payable_paise`, `candidate_payable_paise`, `payable_delta_paise`, `quote_id`, and `reason_code`.
- If downstream systems reject an adjustment, V2-059 keeps the proposal/order item in `adjustment_pending` or `operator_review` and exposes the downstream failure code.
- Customer-visible copy must say that refund/credit-note handling is pending with the responsible downstream process; it must not promise a final amount unless V2-038/V2-040 acknowledgement exists.

## Background jobs

- `substitution_proposal_expirer`: expires proposals by server timestamp and emits expiry events.
- `substitution_adjustment_outbox_publisher`: publishes canonical adjustment events for lower-price substitution and removals.
- `substitution_adjustment_ack_reconciler`: reconciles downstream acknowledgement from refund/RTO, pricing, and invoice/credit-note paths.
- `substitution_candidate_shadow_evaluator`: runs candidate filtering in shadow mode before production enablement.
- `substitution_exclusion_audit_rollup`: aggregates restricted, cold-chain, classification-unknown, stock, and price-increase exclusions.
- `substitution_operator_escalation_job`: moves stuck pending proposals and failed adjustment acknowledgements to operator review.
- `cold_chain_classification_audit_job`: verifies that temperature-sensitive classification is present before any future cold-chain enablement.
- `cold_chain_breach_evaluator`: dormant until future cold-chain gates pass.
- `cold_chain_dispatch_block_reconciler`: dormant until future cold-chain gates pass.
- `retention_enforcement_job`: applies V2-052 retention rules for proposals, decisions, evidence IDs, audit rows, and downstream acknowledgement records.

## Permissions matrix

| Actor | Read preference | Update preference | Create proposal | Accept/reject proposal | Retry adjustment | Change tenant policy | View exclusion audit | Override exclusion |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Customer | Own only | Own only | No | Own active proposal only | No | No | No | No |
| Picker | Order assigned | No | Assigned order only | No | No | No | Limited assigned order reason | No |
| Store operator | Tenant/store scoped | No | No | No | Allowed when backend permits | No | Tenant/store scoped | No |
| Tenant admin | Tenant scoped | No | No | No | No | Allowed within platform bounds | Tenant scoped | No |
| Support agent | Case scoped | No | No | No | Allowed by support policy | No | Case scoped | No |
| System job | Service scoped | No | No | No | Service scoped | No | Service scoped | No |
| Platform operator | Audit scoped | No | No | No | Emergency tooling only | Platform bounded | Platform scoped | No for Phase 1 restricted/cold-chain exclusions |

All actor actions require tenant scoping, authorization checks, audit logs, and idempotency for mutating operations.

## Support and admin operations contract

### Case-scoped access predicates

- A support agent may read a proposal only when an active support case is linked to the same `tenant_id`, `order_id`, and `customer_id`, or when the escalation job created a case for `adjustment_ack_stale`, `notification_failed`, `commit_failed`, `rollback_required`, or `customer_dispute`.
- Support responses must mask customer ID except the minimum account/order identifiers already visible in the case tool.
- Support may retry adjustment acknowledgement through the support API only when `allowed_actions` includes `retry_adjustment` and retry count is below 3.
- Support may contact the customer only through approved informational templates; support cannot accept, reject, silently substitute, override restricted/cold-chain exclusion, change tenant policy, or issue refunds.
- Platform operators may run emergency rollback jobs only through audited system APIs with a rollback reason and affected flag version.

### Support surfaces

Support and operator views must expose:

- Current proposal state, proposal version, order-item state, and whether pack/handoff is blocked.
- Customer decision state and timestamp, without exposing sensitive communication bodies.
- Notification audit state: `not_sent`, `sent`, `failed`, `opened`, `stale_deeplink_refetched`.
- V2-003 reservation replacement request ID and status when present.
- V2-038/V2-040 adjustment acknowledgement state, retry count, downstream owner, and downstream artifact ID when present.
- Exclusion reason code, source fact version, and fail-closed classification for restricted/cold-chain outcomes.
- Runbook step, allowed actions, next escalation owner, and SLA due time.

### Escalation rules and runbooks

| Trigger | Escalation owner | Time bound | Required runbook outcome |
| --- | --- | --- | --- |
| `pending_customer` exceeds `proposal_timeout_seconds + 60` | Store operator | 60 seconds after expiry | Expire proposal or move to removal/operator review; notify customer if notification was previously sent. |
| `notification_failed` | Store operator, then support if customer impact persists | 300 seconds | Keep proposal pending until expiry; no silent consent; support may send informational template. |
| `commit_pending` older than 300 seconds | Operator plus V2-003 owner | 300 seconds | Reconcile V2-003 status; move to committed, candidate unavailable, or operator review. |
| `adjustment_pending` older than 600 seconds | Support plus downstream owner | 600 seconds | Retry up to 3 times; then hold order closure and open customer-impacting support case. |
| Any restricted/cold-chain override attempt | Platform operator security review | Immediate | Block action, emit alert, preserve audit, and verify no proposal was created. |
| Rollback after flag disable | Platform operator | Drain within 5 minutes | Reject new proposals and route active proposals per rollback matrix. |

### Customer-contact requirements

- Customer contact is required when an accepted proposal cannot be committed within 5 minutes, when a lower-price or removed-line adjustment remains pending beyond 10 minutes, when a feature rollback cancels a pending proposal, or when support changes the customer-visible order-item state.
- Customer contact must use safe template keys tied to state: `substitution.pending_expired`, `substitution.accepted_under_review`, `substitution.adjustment_pending`, `substitution.rollback_cancelled`, or `substitution.removed_pending_adjustment`.
- Customer contact must include current item state, whether any payable decrease/refund/credit-note is pending, and that no extra payment will be collected in Phase 1.
- Customer contact must not expose restricted-category rationale, internal cold-chain details, staff names, or unsupported SLA claims.

## Security/privacy

- Customer preference and proposal data are tenant-scoped and customer-scoped.
- Customer decisions are personal data and must follow the retention values in this spec unless V2-052 requires stricter deletion, export, or legal-hold behavior.
- Proposal and audit logs must avoid storing unnecessary sensitive customer communications.
- API responses must not leak internal restricted-category rationale beyond stable denied reasons.
- Cold-chain evidence IDs may point to operational evidence but must not expose private staff or customer data unnecessarily.
- Mutations require actor identity, role authorization, tenant isolation, idempotency, and replay protection.
- Operator and support access must be auditable.
- Feature flag checks must run server-side.
- Cached client state must not authorize accept/reject, proposal creation, or policy changes.
- Preference, proposal, snapshot, notification, and support-case exports must mask internal policy rationale and include only customer-visible state, timestamps, item names, payable delta, and audit IDs.
- Deletion requests mask customer identifiers in proposal and candidate rows after order/account deletion unless an open dispute, financial artifact, or legal hold requires retention by the downstream owner.
- Object-level authorization must be tested for customer/order/proposal/support-case IDs; cross-tenant or cross-customer guesses return `not_found`, not `forbidden`.

## Fraud and abuse controls

- Customer preference updates are limited to 10 successful updates per customer per hour and 30 per day; excess returns `rate_limited` without changing preference.
- Picker proposal creation is limited to 3 proposal attempts per order item and 30 attempts per picker per hour; excess moves the line to operator review.
- Tenant policy updates are limited to 20 per tenant per day and require admin audit export for any production flag-enabled tenant.
- Adjustment retry is capped at 3 total attempts per proposal per downstream owner across operator, support, and job paths.
- Duplicate or conflicting idempotency keys, repeated stale-version accepts, repeated cold-chain/restricted candidate attempts, and abnormal rejection/expiry spikes must feed the abuse dashboard.
- Investigation workflow: abuse dashboard links to masked actor, tenant, store, order, proposal, failure reason, and audit IDs; investigators cannot override customer consent or cold-chain/restricted exclusions from the dashboard.

## Failure modes

### Candidate stock race

If a candidate becomes unavailable after proposal creation, acceptance fails with `candidate_unavailable`. The order line returns to proposal/removal/operator-review flow.

### Price changes

If quote comparison changes and candidate is no longer equal-or-lower customer payable, acceptance fails with `substitute_payable_increase_requires_new_consent`. Phase 1 cannot collect extra payment.

### Restricted classification changes

If original or candidate becomes restricted or uncertain before commit, acceptance fails with `restriction.substitution_denied`. Operator cannot override in Phase 1.

### Cold-chain classification changes

If original or candidate becomes cold-chain, temperature-sensitive, or uncertain before commit, acceptance fails with `cold_chain.substitution_denied` or `classification_unknown`. Fulfillment remains disabled.

### Customer app offline

Accept/reject cannot be queued offline. The customer app must refetch proposal state when online.

### Picker app offline

Picker may not submit proposal creation, refund-triggering removal, auto-substitution, pack finalization, or handoff completion offline when substitution state is unresolved.

### Downstream adjustment failure

If adjustment publication or acknowledgement fails, V2-059 records failure, alerts, and moves order/proposal to `adjustment_pending` or `operator_review`.

### V2-003 reservation replacement failure

If reservation replacement fails, V2-059 does not mutate order locally. It records failure and moves the proposal to operator review or candidate unavailable according to failure code.

### Duplicate requests

All mutating endpoints are idempotent. Duplicate accept/reject/propose requests return the existing resulting state.

### Feature flag disabled mid-flow

Existing pending proposals may be expired, rejected, or moved to operator review according to rollback policy. New proposals are rejected with `feature_disabled`.

## Edge cases

- Customer accepts after expiry: reject with `proposal_expired`.
- Customer accepts stale version: reject with `proposal_version_stale`.
- Customer rejects after picker picked candidate: original line remains unresolved; pack cannot proceed until server resolves removal or operator review.
- Candidate is same SKU but different pack size: require V2-039 quote comparison and catalog eligibility; payable increase still rejected.
- Candidate lowers payable to zero: allowed only if downstream adjustment path accepts the outcome.
- Original unavailable line is part of a bundle or promotion: require V2-039 quote comparison and downstream adjustment support.
- Original line has partial quantity available: server must either split line through V2-003-supported behavior or move to operator review; clients cannot split locally.
- Multiple pickers act on same order line: first valid server transition wins; later requests return current state.
- Customer preference changed after order confirmation: existing order line uses captured snapshot.
- Tenant policy changed after proposal creation: active proposal uses captured policy unless platform rollback cancels it.
- Unknown restricted classification: fail closed.
- Unknown cold-chain classification: fail closed.
- Mixed ambient and temperature-sensitive order: ambient lines may follow Phase 1 only if order and dispatch systems can prevent temperature-sensitive fulfillment from proceeding; otherwise order enters operator review.
- Customer asks for higher-priced candidate in support: not supported by Phase 1; requires future explicit consent and payment-handling contract.

## UI/UX contract if applicable

### Customer app

- Preference screen shows only available Phase 1 preferences.
- Proposal screen shows original item, proposed candidate, payable impact, expiry, accept, and reject.
- Higher-price proposals must not be shown in Phase 1.
- Restricted or cold-chain proposal choices must not be shown in Phase 1.
- Expired, accepted, rejected, unavailable, adjustment-pending, and operator-review states must be visible.
- Accept/reject controls must be disabled when offline, stale, expired, or denied.
- Push/deep-link flows must refetch fresh proposal state before showing actions.

### Picker app

- Unavailable item flow requests server policy.
- Candidate list shows only server-eligible candidates.
- Pack and handoff controls are disabled while proposal is pending.
- If no eligible candidates exist, picker sees removal/operator-review path, not manual candidate entry.
- Offline UI may capture non-mutating notes, but cannot queue proposal, removal, substitution, pack finalization, or handoff side effects.

### Operator console

- Operator can filter pending, expired, failed, adjustment-pending, restricted-excluded, cold-chain-excluded, and classification-unknown cases.
- Operator can retry backend-supported adjustment publication or acknowledgement reconciliation.
- Operator cannot override restricted or cold-chain exclusion in Phase 1.
- Cold-chain breach and delivery decision controls are hidden or disabled until future gates pass.

### Tenant admin

- Tenant policy UI exposes only Phase 1-safe settings.
- Attempts to enable auto-substitution, picker-decides substitution, payable increases, restricted substitution, or cold-chain substitution are blocked with clear disabled-state reason.

## Observability, events, and analytics

### Event envelope

Every event is produced by V2-059 unless the row says otherwise, published through the V2-051 registry, and written through an outbox with at-least-once delivery. Consumers must dedupe by `event_id` and business dedupe key. V2-059 retries publish for 24 hours with exponential backoff, then opens `event_publish_failed` operator review.

Required envelope:

```json
{
  "event_id": "evt_123",
  "event_name": "substitution.proposal_created",
  "event_version": "v2_059.event.v1",
  "occurred_at": "2026-06-15T10:00:00Z",
  "producer": "V2-059",
  "tenant_id": "tenant_123",
  "correlation_id": "corr_123",
  "causation_id": "req_123",
  "dedupe_key": "tenant_123:proposal_123:created",
  "ordering_key": "tenant_123:order_123:item_123",
  "privacy_class": "customer_order_operational",
  "retention_class": "v2_059_400d",
  "payload": {}
}
```

### Event schema registry

| Event | Producer | Required consumers | Payload fields beyond envelope | Dedupe and ordering | Privacy and retention |
| --- | --- | --- | --- | --- | --- |
| `customer_substitution_preference.updated` | V2-059 | Customer app, analytics, audit | `customer_id`, `old_preference`, `new_preference`, `preference_version`, `audit_id` | Dedupe `tenant:customer:preference_version`; order by customer. | Personal preference; 400-day audit then anonymize. |
| `substitution_policy.updated` | V2-059 | Tenant admin, picker, customer app, analytics, audit | `policy_id`, `old_policy_version`, `new_policy_version`, `mode`, `proposal_timeout_seconds`, `updated_by_actor_id`, `audit_id` | Dedupe `tenant:policy_version`; order by tenant. | Admin operational; 400 days. |
| `substitution.policy_resolved` | V2-059 | Picker, analytics, audit | `order_id`, `order_item_id`, `snapshot_id`, `policy_version`, `customer_preference`, `allowed_actions`, `blocking_reasons` | Dedupe `tenant:order_item:policy_version:request_id`; order by order item. | Customer order operational; 180 days raw. |
| `substitution.proposal_created` | V2-059 | Customer app, picker, operator, notification service, analytics | `proposal_id`, `order_id`, `order_item_id`, `original_sku_id`, `candidate_sku_id`, `proposal_version`, `proposal_expires_at`, `original_payable_paise`, `candidate_payable_paise`, `payable_delta_paise`, `quote_id`, `notification_id` | Dedupe `tenant:proposal:created`; order by order item. | Customer order operational; 400 days. |
| `substitution.proposal_accepted` | V2-059 | Picker, operator, V2-003, analytics, audit | `proposal_id`, `proposal_version`, `customer_id`, `decision_at`, `quote_id`, `payable_delta_paise`, `audit_id` | Dedupe `tenant:proposal:accepted:proposal_version`; order by proposal. | Customer consent record; 400 days or dispute hold. |
| `substitution.proposal_rejected` | V2-059 | Picker, operator, adjustment outbox, analytics | `proposal_id`, `proposal_version`, `customer_id`, `decision_at`, `reason_code`, `audit_id` | Dedupe `tenant:proposal:rejected:proposal_version`; order by proposal. | Customer order operational; 400 days. |
| `substitution.proposal_expired` | V2-059 expirer job | Picker, operator, adjustment outbox, analytics | `proposal_id`, `proposal_version`, `expired_at`, `server_time_source`, `audit_id` | Dedupe `tenant:proposal:expired:proposal_version`; order by proposal. | Operational; 400 days. |
| `substitution.candidate_unavailable` | V2-059 | Picker, operator, analytics | `proposal_id`, `candidate_sku_id`, `inventory_snapshot_id`, `failure_code`, `audit_id` | Dedupe `tenant:proposal:candidate_unavailable:version`; order by proposal. | Operational; 180 days raw. |
| `substitution.commit_requested` | V2-059 | V2-003, operator, analytics | `proposal_id`, `reservation_replace_request_id`, `order_id`, `order_item_id`, `original_sku_id`, `candidate_sku_id`, `quote_id`, `proposal_version` | Dedupe `tenant:proposal:commit_request`; order by order item. | Customer order operational; 400 days. |
| `substitution.commit_succeeded` | V2-059 after V2-003 ack | Picker, operator, customer app, analytics | `proposal_id`, `reservation_replace_request_id`, `committed_at`, `adjustment_required`, `adjustment_event_id` | Dedupe `tenant:proposal:commit_succeeded`; order by proposal. | Customer order operational; 400 days. |
| `substitution.commit_failed` | V2-059 | Operator, support, V2-003 owner, analytics | `proposal_id`, `reservation_replace_request_id`, `failure_code`, `retryable`, `operator_review_required`, `support_case_id` | Dedupe `tenant:proposal:commit_failed:failure_code:version`; order by proposal. | Operational/support; 400 days. |
| `order_adjustment_event.requested` | V2-059 | V2-038, V2-040, operator, support, analytics | `adjustment_event_id`, `proposal_id`, `order_id`, `order_item_id`, `reason_code`, `original_payable_paise`, `candidate_payable_paise`, `payable_delta_paise`, `quote_id` | Dedupe `tenant:adjustment_event_id`; order by order item. | Financial reference; retain per V2-038/V2-040 or 400 days minimum. |
| `substitution.adjustment_ack_received` | V2-059 after downstream ack | Customer app, operator, support, analytics | `adjustment_event_id`, `proposal_id`, `downstream_owner`, `downstream_artifact_id`, `ack_at`, `ack_state` | Dedupe `tenant:adjustment_event_id:ack`; order by adjustment. | Financial reference; downstream retention applies. |
| `substitution.adjustment_ack_failed` | V2-059 after downstream nack/timeout | Operator, support, downstream owner, analytics | `adjustment_event_id`, `proposal_id`, `downstream_owner`, `failure_code`, `retry_count`, `support_case_id` | Dedupe `tenant:adjustment_event_id:ack_failed:retry_count`; order by adjustment. | Support operational; 400 days. |
| `substitution.candidate_excluded` | V2-059 | Analytics, operator aggregate dashboard | `order_id`, `order_item_id`, `candidate_sku_id`, `exclusion_reason`, `source_fact_version`, `policy_version` | Dedupe `tenant:order_item:candidate:policy_version`; order by order item. | Raw 180 days; aggregate 400 days; no sensitive rationale. |
| `cold_chain.item_excluded` | V2-059 | Analytics, operator aggregate dashboard, platform alerting | `order_id`, `order_item_id`, `sku_id`, `cold_chain_class`, `temperature_sensitive`, `classification_state`, `source_fact_version`, `exclusion_reason` | Dedupe `tenant:order_item:sku:classification_version`; order by order item. | Raw 180 days; aggregate 400 days; no SLA claim. |

Dormant future cold-chain events must remain blocked by `v2_059_cold_chain_sla_enabled=false`: `cold_chain.item_picked`, `cold_chain.item_packed`, `cold_chain.temperature_recorded`, `cold_chain.dispatch_blocked`, `cold_chain.breach_detected`, `cold_chain.customer_decision_recorded`, and `cold_chain.rto_discard_required`. Their schemas may be registered only as disabled draft schemas and must include `evidence_id`, `temperature_reading`, `device_id`, `chain_of_custody_actor`, `sla_threshold_version`, `breach_reason`, `customer_decision`, and downstream refund/RTO/credit-note artifact IDs. No production event with these names may be emitted until blocked decisions are closed.

### Metrics

| Metric | Labels | Owner | Threshold use |
| --- | --- | --- | --- |
| `substitution_policy_resolved_total` | `tenant_id`, `store_id`, `result` | V2-059 | Shadow and rollout volume. |
| `substitution_candidates_returned_total` | `tenant_id`, `store_id` | V2-059 | Candidate availability dashboard. |
| `substitution_candidate_excluded_total` | `tenant_id`, `store_id`, `reason` | V2-059 | Exclusion spike alert. |
| `substitution_proposal_created_total` | `tenant_id`, `store_id` | V2-059 | Rollout denominator. |
| `substitution_proposal_accepted_total` | `tenant_id`, `store_id` | V2-059 | Acceptance rate dashboard. |
| `substitution_proposal_rejected_total` | `tenant_id`, `store_id` | V2-059 | Rejection rate dashboard. |
| `substitution_proposal_expired_total` | `tenant_id`, `store_id` | V2-059 | Expiry rate dashboard and alert. |
| `substitution_commit_failed_total` | `tenant_id`, `store_id`, `reason` | V2-059 | Commit failure alert. |
| `substitution_adjustment_events_requested_total` | `tenant_id`, `store_id`, `reason` | V2-059 | Adjustment load. |
| `v2_059_adjustment_events_failed_total` | `tenant_id`, `store_id`, `downstream_owner`, `failure_code` | V2-059 | Downstream ack alert. |
| `substitution_adjustment_ack_latency_seconds` | `tenant_id`, `store_id`, `downstream_owner` | V2-059 | Ack latency SLO. |
| `substitution_pending_customer_age_seconds` | `tenant_id`, `store_id` | V2-059 | Expiry/escalation alert. |
| `substitution_operator_review_total` | `tenant_id`, `store_id`, `reason` | V2-059 | Support load dashboard. |
| `restricted_substitution_denied_total` | `tenant_id`, `store_id` | V2-059 | Restricted fail-closed audit. |
| `cold_chain_substitution_denied_total` | `tenant_id`, `store_id`, `classification_state` | V2-059 | Cold-chain exclusion SLA. |
| `cold_chain_classification_unknown_total` | `tenant_id`, `store_id` | V2-059 | Catalog quality alert. |
| `cold_chain_dispatch_blocked_total` | `tenant_id`, `store_id` | Future cold-chain owner | Dormant; any Phase 1 increment is incident. |
| `substitution_support_case_opened_total` | `tenant_id`, `store_id`, `reason` | Support ops | Support load threshold. |
| `substitution_abuse_signal_total` | `tenant_id`, `actor_type`, `signal` | Trust/safety ops | Abuse investigation. |

### Dashboards

| Dashboard | Producer | Consumers | Required widgets and filters | Privacy constraints |
| --- | --- | --- | --- | --- |
| Phase 1 substitution health | V2-059 metrics/events | Platform operator, tenant operator | Proposal created/accepted/rejected/expired rates, commit failure rate, adjustment ack p50/p95, operator-review count, filters by tenant/store/SKU cohort/time. | Aggregate by tenant/store; no customer identifiers. |
| Customer outcome | V2-059 plus V2-038/V2-040 ack events | Product, support leads | Accepted committed, rejected removed, expired removed, adjustment pending over 10 minutes, refund/credit-note pending, customer contact required. | Mask customer; drill-down only through case-scoped support. |
| Exclusion and safety | V2-059 exclusion events | Trust/safety, catalog ops | Restricted denied, cold-chain denied, unknown classification, source fact version, spike detection, zero-tolerance override attempts. | No restricted rationale; aggregate unless case-scoped. |
| Support workload | V2-059 support cases | Support leads | Open cases by reason, SLA due, retry count, customer contact sent, unresolved > 30 minutes. | Case drill-down requires support assignment. |
| Rollout gate | V2-059 plus dependency evidence | Release owner | Stage cohort, proposal volume, error budget, rollback drill result, alert readiness, dependency artifact presence. | No customer identifiers. |
| Abuse investigation | V2-059 abuse signals | Trust/safety ops | Rate-limit hits, duplicate proposals, policy churn, adjustment retry abuse, repeated stale accepts, actor/store distribution. | Actor identifiers masked by default; full IDs only for authorized investigation. |

### Alerts and SLOs

| Alert | Trigger | Severity | Owner | Required response |
| --- | --- | --- | --- | --- |
| Adjustment publish failure | `v2_059_adjustment_events_failed_total >= 1` in 5 minutes | Page | V2-059 on-call | Pause rollout cohort if unresolved after 10 minutes. |
| Adjustment ack stale | p95 `substitution_adjustment_ack_latency_seconds > 300` for 10 minutes or any single ack > 600 seconds | Page | Downstream owner plus support | Open support cases and hold order closure. |
| Pending proposal stale | Any `substitution_pending_customer_age_seconds > proposal_timeout_seconds + 60` | Ticket if isolated, page if >5 in 15 minutes | V2-059 on-call | Expire or move to operator review. |
| Commit failure spike | `substitution_commit_failed_total / substitution_proposal_accepted_total > 0.01` over 15 minutes or at least 5 failures | Page | V2-059 plus V2-003 owner | Disable picker proposal flag for affected cohort. |
| Restricted override attempt | Any API attempt to override restricted exclusion | Page | Trust/safety | Confirm no proposal created; audit actor. |
| Cold-chain exclusion violation | Any cold-chain/unknown item reaches proposal creation or any Phase 1 `cold_chain_dispatch_blocked_total` increment | Page | Trust/safety plus release owner | Disable substitution flags for affected tenant/store and run data repair. |
| Classification unknown spike | `cold_chain_classification_unknown_total` exceeds 2% of evaluated items for 30 minutes | Ticket | Catalog ops | Block wider rollout for affected cohort. |
| Support load | Support cases >2% of proposals or any unresolved customer-impacting case >30 minutes | Ticket/Page by severity | Support lead | Freeze cohort expansion. |
| Abuse signal spike | Any actor exceeds rate limits or abuse signals >10 in 15 minutes for a store | Ticket | Trust/safety ops | Investigate actor/store; do not auto-ban from V2-059. |
| Disabled future mode enabled | Any production attempt to enable auto-substitution, picker-decides, payable-increase, restricted substitution, or cold-chain SLA flags | Page | Platform operator | Deployment fails closed and flag audit reviewed. |

## Testing plan

### Unit tests

- Policy resolver combines tenant policy, customer preference snapshot, flags, catalog facts, stock state, restriction markers, temperature markers, quote comparison, and order state; each missing required fact returns the expected fail-closed reason.
- Default preference fixture returns `ask_each_time`, version `1`, and allowed values `ask_each_time`/`do_not_substitute`.
- `do_not_substitute` prevents proposal creation and returns `policy_denied`.
- Equal-payable candidate returns eligible with `payable_delta_paise=0`.
- Lower-payable candidate returns eligible with negative `payable_delta_paise` and `adjustment_required=true`.
- Higher-payable candidate returns `substitute_payable_increase_requires_new_consent`.
- Restricted original and restricted candidate each return `restriction.substitution_denied`.
- Cold-chain, chilled, frozen, hot-food, temperature-sensitive, unknown, stale, and conflicting classification each return `cold_chain.substitution_denied` or `classification_unknown`.
- Auto-substitution and picker-decides modes are rejected while Phase 1 flags are active.
- Proposal timeout validation accepts 300, 600, and 900 seconds and rejects 299 and 901 seconds.

### API contract tests

- Every endpoint validates success envelope fields `schema_version`, `request_id`, `audit_id` where required, and `server_time`.
- Every error fixture validates the common error envelope with `code`, `message`, `safe_user_message_key`, `retryable`, `request_id`, and `audit_id`.
- Every mutating endpoint rejects missing `Idempotency-Key` with `idempotency_required`.
- Mutating endpoints do not require `X-Actor-Type`, `X-Actor-Id`, `X-Tenant-Id`, or `X-Request-ID`; actor and tenant are derived server-side, and `X-Request-ID` is optional correlation only.
- Duplicate successful idempotency keys return byte-identical response body; same key with different canonical V2-004 `request_hash` returns 409 `idempotency.key_reuse`.
- `POST /v1/system/orders/{order_id}/substitution-snapshots` creates exactly one snapshot per order item and duplicate calls return the existing snapshot.
- Snapshot write failure keeps order out of picking and causes picker policy API to return `snapshot_missing`.
- Picker candidate response contains no restricted or cold-chain selectable candidates and includes only aggregate excluded counts.
- Proposal creation requires a current `candidate_evaluation_id` and rejects manual candidates.
- Customer accept rejects stale version, expired proposal, changed price increase, changed restricted classification, changed cold-chain classification, changed stock, and invalid order state with the exact codes in this spec.
- Support APIs require active case scope and return `support_case_required` when case predicate is absent.
- Operator/support retry returns `retry_limit_exceeded` on the fourth total attempt.
- Cold-chain future APIs and future events return or remain `feature_disabled` while the cold-chain SLA flag is false.

### Event schema tests

- Fixture tests validate every event in the event schema table against V2-051 with required envelope fields, payload fields, privacy class, retention class, dedupe key, and ordering key.
- Duplicate event delivery is accepted by consumers when `event_id` or dedupe key repeats.
- Outbox publish failure retries and opens `event_publish_failed` operator review after 24 hours.
- `substitution.proposal_created` publishes before customer notification send and contains `notification_id`.
- `order_adjustment_event.requested` contains payable delta and quote ID and does not contain computed tax, invoice, credit-note, or refund amounts.
- `cold_chain.item_excluded` emits for cold-chain, temperature-sensitive, unknown, stale, and conflicting classification fixtures.

### Integration tests

- Accepted substitution calls V2-003 reservation replacement with `reservation_replace_request_id` and does not mutate local order/stock state directly.
- V2-003 reservation replacement failure leaves no committed substitution in V2-059 and moves to `operator_review` or `candidate_unavailable` by failure code.
- Lower-price substitution emits `order_adjustment_event.requested`; V2-040 acknowledgement clears `adjustment_pending` where required.
- Removal after rejection or expiry emits adjustment intent when required and waits for downstream acknowledgement.
- V2-038 failure moves case to operator review and support case when customer-impacting.
- V2-039 quote fixture prevents local price calculation and blocks payable increase.
- V2-024 stale, missing, unknown, or conflicting markers fail closed.
- V2-048 flag disable rejects new proposals and triggers rollback drain within 5 minutes.

### Rollback and reversal tests

- `pending_customer` rollback drains to `expired` or `operator_review`, disables accept/reject, and sends cancellation notification when previously notified.
- `accepted` before V2-003 call rollback creates no reservation request and opens operator review.
- `commit_pending` rollback reconciles V2-003 before notifying customer and remains idempotent on duplicate rollback requests.
- `substituted_committed` cannot be locally reversed; compensating adjustment goes through V2-038/V2-040 only.
- `adjustment_pending` retries exactly 3 times, then opens/links a support case and blocks order closure.
- Feature-disabled rollback rejects new proposals and drains active proposals within 5 minutes in the fixture.

### Notification and deep-link tests

- Proposal notification is attempted within 10 seconds of proposal creation and writes `notification_state`.
- Notification failure does not accept, reject, cancel, or auto-substitute; pending proposal expires by server time.
- Push/deep-link opens refetch current proposal state before showing actions.
- Proposal opened with less than 120 seconds remaining shows expiry and disables controls after server expiry.
- Customer offline accept/reject cannot be queued and must refetch when online.

### Support and admin tests

- Support read requires assigned case scope and masks customer identifiers.
- Support contact uses only allowed template keys and cannot collect consent.
- Operator and support retry share one retry counter and cap at 3.
- Operator cannot override restricted or cold-chain exclusions in UI or API.
- Support dashboard shows proposal state, notification state, adjustment ack, retry count, and next escalation owner.

### Fraud and abuse tests

- Customer preference update rate limit triggers after 10 updates per hour and emits `substitution_abuse_signal_total`.
- Picker proposal rate limit triggers after 3 attempts per order item and moves line to operator review.
- Tenant policy churn limit triggers after 20 changes per day.
- Repeated stale-version accept attempts and duplicate proposal attempts are counted on the abuse dashboard.
- Investigation dashboard grants no override or customer-consent mutation capability.

### End-to-end tests

- Picker marks ambient item unavailable, proposes eligible lower-price candidate, customer accepts online, V2-003 commits replacement, adjustment event is emitted, acknowledgement arrives, picker can continue, and customer sees final state.
- Customer rejects proposal, unavailable item moves to removal/adjustment path, picker cannot pack until state resolves, and notification/support state is visible.
- Customer does nothing, proposal expires by server time, silence is not consent, and removed/operator-review path follows tenant policy.
- Restricted candidate is never shown to picker and any direct proposal attempt fails.
- Cold-chain candidate is never shown to picker and any direct proposal attempt fails before proposal creation.
- Offline picker cannot queue proposal, removal, substitution, pack finalization, or handoff side effects for unresolved item.

### Concurrency tests

- Two pickers propose candidates for the same line; first valid compare-and-swap wins and second receives current active proposal or `active_proposal_exists`.
- Customer accepts while proposal expiry job runs; exactly one terminal transition wins.
- Customer accepts while candidate stock changes; changed stock returns `candidate_unavailable`.
- Customer accepts while catalog classification changes; changed restricted/cold-chain state returns fail-closed error.
- Duplicate accept requests return one committed result.
- Adjustment acknowledgement arrives before local poller retries and remains idempotent.

### Migration and backfill tests

- Existing customers receive default `ask_each_time` with preference version `1`.
- Existing tenant policies default to `proposals_disabled`, timeout 600 seconds, and Phase 1 exclusions required until flag enablement.
- Existing catalog rows with unknown temperature markers are ineligible for Phase 1 substitution.
- Audit rows, retention classes, and deletion/export metadata are created for new preferences, snapshots, proposals, decisions, notification records, and support cases.

### Cold-chain negative and measurement tests

- Attempt to create proposal for chilled, frozen, hot-food, temperature-sensitive, stale, conflicting, or unknown-classification item is denied before proposal creation and emits `cold_chain.item_excluded`.
- Phase 1 cold-chain exclusion SLA test asserts 100% denial for non-ambient/unknown classifications across API, picker UI, operator retry, and system rollback fixtures.
- Attempt to enable cold-chain SLA flag without closed blocked decisions and gate evidence fails deployment check.
- Attempt to dispatch temperature-sensitive order in Phase 1 is blocked by delivery integration contract.
- No customer-facing cold-chain SLA, breach, refund, RTO, discard, or claim event is emitted in Phase 1.

## Rollout plan

### Stage 0: Schema and dormant code

- Add schema, enums, audit tables, and events.
- Keep all user-visible flags off.
- Add server-side guards for restricted and cold-chain exclusion.
- Add metrics and logs in non-customer-impacting paths.

### Stage 1: Shadow evaluation

- Run candidate evaluation in shadow mode for ambient items.
- Record exclusion reasons and quote comparison outcomes.
- Validate V2-024 markers, V2-039 quote behavior, and V2-003 reservation readiness.
- Do not show candidates to picker or customer.
- Exit criteria: at least 7 consecutive days, at least 1,000 evaluated ambient order lines, zero restricted/cold-chain selectable candidates, unknown temperature classification below 2%, and zero local price recomputation findings.

### Stage 2: Internal dogfood

- Enable customer preference and picker proposal flows for internal test tenants only.
- Use ambient, unrestricted, equal-or-lower candidates only.
- Keep auto-substitution, picker-decides, price protection, restricted substitution, and cold-chain disabled.
- Exit criteria: at least 50 completed proposal flows, zero payable-increase proposals, zero offline mutation acceptance, p95 adjustment acknowledgement below 300 seconds, and rollback drill passing within 5 minutes.

### Stage 3: Limited production pilot

- Enable Phase 1 substitution for approved tenant/store/SKU cohorts.
- Require dashboard, alert, support, and rollback coverage.
- Monitor acceptance, rejection, expiry, adjustment failure, exclusion, and operator-review metrics.
- Keep cold-chain and restricted substitution disabled.
- Entry criteria: every dependency artifact table row is accepted, support staffing is scheduled, dashboards are live, alerts are paging the named owners, and rollback job has passed in production-like environment.
- Cohort limit: one tenant, up to two stores, ambient unrestricted SKUs only, and no more than 10% of eligible order lines for the first 7 days.
- Exit criteria: at least 14 consecutive days and 100 proposal-created events; commit failure rate below 1%; adjustment ack p95 below 300 seconds; no single ack older than 600 seconds; support cases at or below 2% of proposals; unresolved customer-impacting cases older than 30 minutes equals zero; cold-chain/restricted proposal violations equals zero; rollback drill passes within 5 minutes.

### Stage 4: Wider Phase 1 rollout

- Expand only after error rates, adjustment acknowledgements, operator load, and customer outcomes stay within accepted thresholds.
- Continue to block payable increases, auto-substitution, picker-decides substitution, restricted substitution, and cold-chain substitution.
- Expansion threshold: increase traffic by no more than 25 percentage points per tenant/store cohort per week while all Stage 3 exit thresholds remain true.
- Rollback threshold: immediately disable `v2_059_picker_proposals_enabled` for affected cohort when commit failure rate is above 1% for 15 minutes, any cold-chain/restricted proposal violation occurs, adjustment ack p95 exceeds 300 seconds for 10 minutes, or support cases exceed 2% of proposals for 24 hours.

### Stage 5: Future cold-chain readiness review

- Separate approval only.
- Requires all cold-chain production gates.
- Requires no reliance on this Phase 1 contract as proof of cold-chain readiness.
- Requires closure of every `BLOCKED DECISION` below and a new production readiness review before any customer-facing cold-chain SLA or breach workflow exists.

## Production enablement gates

### Phase 1 substitution gates

- V2-003 reservation replacement and order adjustment path accepted with artifact ID and passing fixture.
- V2-010 customer UI and online-only decision flow accepted with offline/stale/deep-link fixture.
- V2-013 operator review flow accepted with retry and disabled override fixture.
- V2-016 picker proposal flow accepted with no manual candidate and pending pack/handoff block fixture.
- V2-024 catalog/inventory markers accepted with unknown/stale fail-closed fixture.
- V2-038 refund/RTO/restock/discard integration accepted with ack/failure/retry fixture.
- V2-039 quote comparison accepted with equal/lower/higher/stale fixture.
- V2-040 invoice/credit-note acknowledgement accepted with success/failure fixture.
- V2-048 flags accepted with default-off, scoped enable, emergency disable, and audit fixture.
- V2-051 event schemas accepted with fixtures for every event in this spec.
- V2-052 retention accepted with the retention values and masking rules in this spec.
- Dashboard, alert, runbook, support, abuse, notification, and rollback evidence accepted.
- Stage 0, 1, and 2 exit criteria satisfied before Stage 3 pilot.

### Cold-chain production gates

- Complete catalog classification for temperature-sensitive items.
- Controlled handling SOP accepted by operations.
- Evidence capture method, device calibration, source-of-truth system, and chain-of-custody fields accepted by operations.
- Store, picker, rider, operator, and support training evidence complete.
- Rider/delivery capability accepted by V2-015 and V2-028.
- Refund/RTO/restock/discard path accepted by V2-038.
- Invoice/credit-note handling accepted by V2-040.
- Observability and alerts accepted.
- Runbooks and support escalation accepted.
- Rollback tested.
- Customer-facing claims approved through the correct legal/operations process.
- Numeric SLA thresholds, allowed evidence windows, breach adjudication rules, customer claim language, refund/reversal/RTO/discard policy, and customer notification templates approved and registered.

### Cold-chain future evidence template

Future cold-chain evidence artifacts must include: `sla_threshold_version`, `cold_chain_class`, `allowed_temperature_range`, `allowed_time_window_seconds`, `evidence_capture_device_type`, `device_calibration_state`, `store_actor_id`, `picker_actor_id`, `rider_actor_id`, `handoff_at`, `packed_at`, `dispatch_at`, `delivered_at`, `temperature_readings[]`, `breach_reason`, `customer_decision`, `refund_or_rto_artifact_id`, `invoice_or_credit_note_artifact_id`, `support_case_id`, `rollback_test_id`, and approving owners. This template is a gate artifact only; Phase 1 must not collect or expose these fields in production customer flows.

## Acceptance criteria

- AC-059-001: The spec title and status identify Phase 1 substitution plus cold-chain exclusion hooks; it does not claim cold-chain fulfillment or cold-chain SLA production readiness.
- AC-059-002: Phase 1 allows only explicit online customer acceptance for equal-or-lower payable substitutions; higher payable candidates return `substitute_payable_increase_requires_new_consent`.
- AC-059-003: Customer silence, timeout, notification delivery, push tap, chat acknowledgement, support contact, picker choice, operator action, and tenant policy do not create consent.
- AC-059-004: Auto-substitution and picker-decides substitution APIs, UI controls, flags, and policy modes are disabled or rejected in Phase 1.
- AC-059-005: Restricted original and candidate items are excluded, unknown/conflicting restricted classification fails closed, and operator/support override returns `forbidden`.
- AC-059-006: Cold-chain, chilled, frozen, hot-food, temperature-sensitive, unknown, stale, or conflicting classifications are excluded before proposal creation and emit `cold_chain.item_excluded`.
- AC-059-007: Phase 1 cold-chain exclusion SLA is machine-checkable: 100% of non-ambient/unknown classifications are denied across API contract, picker UI, operator retry, and rollback tests.
- AC-059-008: Order-item substitution snapshot is written by V2-059 only through the system snapshot API after frozen checkout acceptance and before picking release; the `(tenant_id, order_item_id)` one-row constraint and shared V2-004 `idempotency_record` replay behavior are tested.
- AC-059-009: Preference changes after order confirmation do not mutate existing order-line snapshots.
- AC-059-010: Proposal expiry accepts only 300-900 seconds, defaults to 600 seconds, and uses server time.
- AC-059-011: Only one active proposal exists per order line, enforced by database partial unique index and API test.
- AC-059-012: Every mutating API requires only the `Idempotency-Key` header for idempotency, derives actor identity and tenant scope server-side, treats `X-Request-ID` as optional correlation, returns audit metadata, and has deterministic duplicate behavior through the shared V2-004 `idempotency_record`.
- AC-059-013: Every API endpoint has success and error envelope fixtures, auth expectations, request schema, response schema, and expected stable error codes.
- AC-059-014: Every listed event validates against V2-051 with producer, consumers, payload, version, dedupe key, ordering key, privacy class, and retention class.
- AC-059-015: Accepted substitution commits through V2-003 reservation replacement; V2-059 never mutates order, stock, payment, refund, invoice, credit-note, settlement, restock, discard, RTO, or tax tables directly.
- AC-059-016: Lower-price substitution and removed-line outcomes emit `order_adjustment_event.requested` and remain `adjustment_pending` or `operator_review` until V2-038/V2-040 acknowledgement arrives.
- AC-059-017: Rollback/recovery tests pass for `pending_customer`, `accepted`, `commit_pending`, `substituted_committed`, `adjustment_pending`, `operator_review`, `failed`, and feature-disabled mid-flow states.
- AC-059-018: Customer notification is attempted within 10 seconds of proposal creation; notification failure does not create consent and escalates by `proposal_timeout_seconds + 60`.
- AC-059-019: Push/deep-link accept/reject flows refetch current proposal state and reject stale, expired, offline, or denied states.
- AC-059-020: Support APIs require case-scoped access, mask customer identifiers, expose runbook state, enforce shared retry limits, and cannot accept/reject on behalf of the customer.
- AC-059-021: Fraud/abuse controls enforce the specified rate limits and feed the abuse dashboard without granting override capability.
- AC-059-022: Metrics, dashboards, alerts, SLOs, support load thresholds, and rollout/rollback thresholds exist with the numeric values in this spec.
- AC-059-023: Stage 3 pilot cannot start until every dependency acceptance artifact is present, dashboards and alerts are live, support staffing exists, and rollback drill passes.
- AC-059-024: Wider rollout cannot expand unless Stage 3 exit thresholds remain true; rollback triggers immediately disable affected cohort flags.
- AC-059-025: Cold-chain future APIs return `feature_disabled`; dormant cold-chain fulfillment/breach/customer-decision events are not emitted in Phase 1.

## BLOCKED DECISIONS

### BD-059-001: Future cold-chain SLA thresholds and measurement source

- Owner: Product, Operations, Delivery, Catalog, and Trust/Safety.
- Required decision: define SKU classes covered by any cold-chain SLA, allowed temperature ranges, allowed time windows, measurement devices, calibration requirements, evidence capture actor, chain-of-custody fields, source-of-truth system, and whether customer-visible SLA timers can be shown.
- Engineering gate: `v2_059_cold_chain_sla_enabled`, dormant cold-chain evidence APIs, future cold-chain events, dispatch decisions, and customer-facing SLA claims must remain disabled until this decision is approved and fixture-tested.

### BD-059-002: Future cold-chain breach, refund/RTO, and reversal policy

- Owner: Product, Finance, Tax, Operations, Support, and Legal/Compliance.
- Required decision: define breach adjudication, customer claim language, refund eligibility, RTO/restock/discard policy, credit-note/invoice handling, support authority, reversal timing, and customer notification templates for cold-chain failures.
- Engineering gate: no cold-chain breach workflow, refund/RTO/discard automation, invoice/credit-note adjustment, or support/customer claim action may be implemented or exposed until this decision is approved and accepted by V2-038 and V2-040 owners.

### BD-059-003: Future restricted SKU substitution expansion

- Owner: Product, Trust/Safety, Legal/Compliance, Catalog, and Store Operations.
- Required decision: define whether any restricted SKU can ever be substituted, what proof/age/compliance checks apply, which restricted classes are excluded permanently, and which downstream audit/notification language is required.
- Engineering gate: restricted SKU substitution remains fail-closed and non-overridable in Phase 1; future expansion requires a separate approved spec and cannot be enabled by V2-059 tenant policy alone.

## Definition of done

- The implementation contract is explicit enough for engineering to build Phase 1 behind disabled flags after dependency acceptance.
- The spec does not claim production readiness for Phase 1 traffic until gates, rollout thresholds, monitoring, support, and rollback evidence pass.
- The spec does not claim cold-chain fulfillment, cold-chain breach adjudication, or cold-chain SLA production readiness while blocked decisions remain open.
- The spec does not make independent legal, GST, refund, RTO, discard, invoice, credit-note, restricted SKU, or cold-chain regulatory conclusions.
- Tests cover API envelopes, event schemas, source-of-truth constraints, equal/lower substitution, higher-price rejection, restricted exclusion, cold-chain exclusion, stale state, offline denial, notification/deep-link behavior, downstream adjustment handling, support escalation, fraud controls, rollout thresholds, and rollback.
- Contract acceptance and dependency evidence are required before production traffic.
