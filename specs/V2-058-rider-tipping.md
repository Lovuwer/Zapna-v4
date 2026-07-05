spec_id: V2-058
title: Rider Tipping
contract_status: implementation-gated to disabled internal/sandbox scaffold only
production_enablement_status: Blocked/Gated - no live customer tip collection, payout, tax treatment, or rider compensation claim without finance/legal/payment/provider approval
ready: false
source_v2_spec: specs_v2/V2-058-rider-tipping.md
worker_source: blocked_unblock_work/V2-058 derived from spec_hardening_work/V2-058
autonomous_decisions:
  - Post-Pilot by default; not a pilot blocker.
  - Scaffold implementation may proceed only behind disabled sandbox/internal flags.
  - Production remains disabled until finance/legal/tax, labor, payment/provider, support, and dependency gates close.
  - Post-delivery digital tips only for first-party delivered orders with one completed rider.
  - No COD, cash tips, 3PL tips, pre-checkout tips, in-flight tips, unassigned-rider tips, or multi-rider split tips.
  - No GST, TCS/TDS, invoice, credit-note, provider-fee, accounting, payout, clawback, or compensation treatment is asserted by engineering.
official_sources_used:
  - RBI Payment and Settlement Systems Act FAQ: https://www.rbi.org.in/commonperson/english/scripts/FAQs.aspx?Id=420
  - RBI PA/PG clarification circular: https://www.rbi.org.in/Scripts/NotificationUser.aspx?Id=12050&Mode=0
  - RBI electronic payment intermediaries directions: https://www.rbi.org.in/Scripts/NotificationUser.aspx?Id=5379&Mode=0
  - CGST Act Section 15: https://taxinformation.cbic.gov.in/content/html/tax_repository/gst/acts/2017_CGST_act/active/chapter4/section15_v1.00.html
  - CGST Act Section 34: https://taxinformation.cbic.gov.in/content/html/tax_repository/gst/acts/2017_CGST_act/active/chapter7/section34_v1.00.html
  - CGST Act Section 36: https://taxinformation.cbic.gov.in/content/html/tax_repository/gst/acts/2017_CGST_act/active/chapter8/section36_v1.00.html
  - CBIC GST rates page: https://cbic-gst.gov.in/gst-goods-services-rates.html
provider_baseline_notes:
  - Superseded historical reference: Razorpay Route API material from the legacy source spec is not a Phase 1 provider assumption.
  - Phase 1 provider baseline: PhonePe PG checkout through V2-012 does not implement rider tipping, split transfers, or route-style fund flows.
  - Deferred research: any future split/route-style rider tipping requires provider-specific finance/legal/payment approval and a later accepted spec update.
remaining_human_gates:
  - Finance/legal/CA tax and accounting memo.
  - Rider labor/social-security policy.
  - Payment/provider live-mode approval.
  - V2-012 provider ledger/refund/transfer acceptance.
  - Rider payout/KYC state machine acceptance.
  - V2-039/V2-040 pricing/GST boundary acceptance.
  - V2-052 retention class approval.
  - Production copy approval, support staffing/runbook approval, fraud rule owner approval, and settlement-cycle evidence.
feature_flags:
  - rider_tipping.enabled: false
  - rider_tipping_sandbox_scaffold_enabled: false
  - rider_tipping_customer_expo_enabled: false
  - rider_tipping_rider_expo_summary_enabled: false
  - rider_tipping_operator_console_enabled: false
  - rider_tipping_operator_refund_enabled: false
  - rider_tipping_transfer_worker_enabled: false
implementation_order:
  - Accept foundational specs V2-001, V2-004, V2-048, V2-050, V2-051 before exposing routes/events.
  - Add schema, RLS, audit, outbox, OpenAPI, and generated clients with all flags disabled.
  - Add eligibility/quote/read APIs that return disabled states by default.
  - Add customer/rider/operator UI states against seeded data under internal flags.
  - Add V2-012 sandbox payment/refund/transfer projections after V2-012 acceptance.
  - Add reconciliation, fraud, observability, and rollback drills in staging/internal cohorts.
  - Consider production staff cohort only after all human gates close.

# V2-058: Rider Tipping

## Summary

Rider Tipping lets a customer voluntarily add a digital post-delivery tip to the first-party rider who completed an accepted delivery proof for that customer's order. The safe v1 contract is scaffold-only until production gates close: engineering may build ledgers, APIs, UI states, event schemas, audit hooks, observability, sandbox provider fixtures, and tests behind disabled flags, but Zapna must not collect live tips or transfer money to riders.

Tips are separate from cart subtotal, delivery fees, promotions, checkout pricing, GST invoice totals, GMV, tenant revenue, platform revenue, rider assignment, base pay, and incentives unless a later finance/legal-approved contract changes this. The spec does not classify tips for GST, TCS/TDS, labor, payout, or accounting purposes.

## MVP / Phase classification

- Phase: Post-Pilot / deferred growth.
- Pilot impact: Not a pilot blocker.
- Contract status: implementation-gated to disabled internal/sandbox scaffold only.
- Production enablement status: Blocked/Gated.
- `ready` boolean for readiness matrix: false until production gates close.

## Readiness and blocked decisions

This spec is not production-ready. Engineering may build disabled internal/sandbox scaffolding only when live provider side effects are impossible, every flag defaults false, and support/audit/reconciliation visibility remains available. No implementer may use the status metadata, route table, UI contract, or acceptance criteria to infer permission for live customer tip collection, live rider transfers, rider compensation claims, tax treatment, GST treatment, TCS/TDS treatment, accounting exports, or payout settlement before the blocked decisions below are closed with evidence.

### BLOCKED DECISION BD-001: Named release and approval owners

- Owner: Product leadership and Engineering leadership.
- Required decision: Name the release DRI and named approvers for finance/legal/tax, labor, payment/provider, support operations, SRE/on-call, fraud/risk, and retention before any production staff cohort.
- Engineering gate: `production_staff_candidate` and `production_enabled` cannot be entered, and `rider_tipping.enabled` must remain false in production, until the named owner evidence is attached to `production_gate_version`.

### BLOCKED DECISION BD-002: Live money, tax, labor, and refund outcome treatment

- Owner: Finance, Legal, Tax/CA, Labor/People, and Payments.
- Required decision: Approve GST/invoice/receipt/credit-note treatment, provider-fee treatment, TCS/TDS/withholding obligations, rider reporting/statement language, labor classification, post-settlement reversal policy, payout clawback policy, and platform-goodwill funding authority.
- Engineering gate: No production create, refund, transfer, reversal, chargeback close, finance export, rider statement, or customer copy may represent a live money outcome until this decision is recorded.

### BLOCKED DECISION BD-003: Production disclosure and consent copy

- Owner: Product, Legal, Support, and Rider Operations.
- Required decision: Approve exact customer tipping copy, rider-facing statement copy, support macros, no-tip/dismiss copy, payment disclosure, refund disclosure, and copy-version retention period.
- Engineering gate: Production eligibility must return `eligible=false` with `reason=copy_approval_missing`; create must reject with `rider_tip.copy_ack_required` unless the approved `copy_version` was explicitly acknowledged by the customer.

## Goals

- Define an implementable, tenant-scoped rider tip ledger in integer paise.
- Define post-delivery eligibility/quote, create-intent, read, refund, correction, and reconciliation contracts.
- Keep every entry point disabled by default.
- Use V2-012 for provider events, payment capture, refunds, settlement, and reconciliation. Split-transfer or route-style tipping remains deferred provider-specific research.
- Prevent tips from affecting checkout pricing, tax snapshots, invoices, assignment, base pay, incentives, and service promises.
- Give customer, rider, operator, support, finance, audit, and SRE surfaces enough state to test safely in sandbox/internal environments.
- Preserve production gates for tax/accounting, labor, payout, provider, support, copy, fraud, and retention approvals.

## Non-goals

- Live customer tip collection before approvals.
- Live rider transfer or payout before approvals.
- Pre-checkout, in-flight, unassigned-rider, 3PL, relay, multi-rider, POS, pickup, or cash tip support.
- COD cash collection or COD tip tracking.
- Tax, GST, TCS/TDS, credit-note, withholding, provider-fee, rider-income, or labor classification.
- Changing checkout pricing, invoices, order totals, promotions, wallet, loyalty, GMV, or rider pay.
- Customer free-text tip notes.
- Customer-web tipping by default.

## Dependencies

| Spec | Dependency |
|---|---|
| V2-003 | Delivered terminal order state, order owner, assignment history, accepted delivery proof, order reconciliation. |
| V2-004 | API envelope, tenant resolution, RLS, idempotency, cursor pagination, error taxonomy. |
| V2-010 | Customer Expo order detail surface and payment handoff shell. |
| V2-012 | PhonePe PG provider event ledger, payment/refund intents, reconciliation, and settlement blockers for Phase 1 checkout. Rider tipping, split transfers, reversals, and linked-account fund flows are deferred provider-specific research. |
| V2-013 | Operator dashboard list/detail/modals and accessibility patterns. |
| V2-015 | Rider identity, first-party rider app shell, delivery proof, push/deep links, COD disabled default. |
| V2-026 | Fresh step-up for refund, correction, reconcile, flag, and finance actions. |
| V2-028 | First-party delivery execution, delivery-mode constraints, no 3PL/COD default. |
| V2-038 | Post-delivery refund/return/RTO/support-case linkage. |
| V2-039 | Pricing boundary excluding tips from checkout, promotions, fee caps, wallet/loyalty, and tax snapshots. |
| V2-040 | GST invoice, receipt, credit-note, accounting, and statutory reporting decision. |
| V2-043 | Fraud and abuse signals. |
| V2-048 | Feature flags and kill switches. |
| V2-051 | Event schemas and PII classification. |
| V2-052 | Audit retention, safe fields, legal holds, and financial audit classes. |

## Source of truth, write paths, and money boundary

| Domain | Source of Truth | Allowed Writers | Consumers | Contract |
|---|---|---|---|---|
| Order ownership, delivered state, and accepted proof | V2-003/V2-028 order lifecycle and delivery proof | Order/delivery services only | V2-058 eligibility, support, finance | V2-058 reads these facts and never mutates assignment, proof, order state, checkout totals, or settlement state. |
| Tip intent state | V2-058 `rider_tip` row | V2-058 API transaction and V2-058 provider projection worker | Customer, rider, operator, finance, analytics, support | Status changes require tenant-scoped row lock, transition validation, audit append, and outbox append in one transaction. |
| Tip money ledger | V2-058 `rider_tip_ledger_entry` immutable rows plus V2-012 provider event ledger for external proof | V2-058 ledger writer after verified V2-012 provider projection or approved support/finance action | Finance export, reconciliation, support timeline, audit | Ledger rows are append-only, integer paise, `currency=INR`, and must balance per `tip_id` before settlement close. |
| Provider payment/refund/transfer/reversal facts | V2-012 provider event ledger and reconciliation projection | V2-012 only | V2-058 projection worker, finance, support | Synchronous provider responses are hints. V2-058 cannot mark captured, refunded, transferred, reversed, or settled without verified V2-012 event or reconciliation proof. |
| Rider payout/KYC and linked-account status | V2-012/V2-015 rider payout profile state | Rider ops/payment provider integrations | V2-058 transfer dispatcher and rider/operator surfaces | Unknown, inactive, under-review, suspended, or blocked payout state stops transfer dispatch and exposes `pending_rider_payout_profile`. |
| Tax, invoice, accounting, statutory reporting | V2-040 plus BD-002 evidence | Finance/accounting systems only after approval | Finance exports, customer/rider copy, support | Until BD-002 closes, V2-058 exports are reconciliation-only and must not be treated as GST invoice, credit note, rider income certificate, TCS/TDS statement, or compensation proof. |
| Audit | V2-052 append-only audit store | V2-058 mutation paths, admin gate path, reconciliation worker | Support, finance, SRE, compliance | Audit write failure fails the business mutation before provider side effects. Unsafe fields are rejected. |
| Analytics | V2-051 analytics/event pipeline | V2-058 outbox and approved client analytics emitters | Product, ops, fraud, SRE | Analytics are not source of truth for money, eligibility, refund, payout, support, or audit decisions. |

### Money ledger and tax implications

- Tip principal, provider fee test expense, refund, transfer, reversal, chargeback, platform goodwill, and manual adjustment are separate ledger entry types. They cannot be collapsed into checkout line items.
- `tip_principal_captured` may be recorded only after verified V2-012 capture. `rider_payable_created` may be recorded only after capture and all transfer gates pass. `provider_fee_test_expense` is allowed only in sandbox/internal accounting projections until BD-002 closes.
- A ledger row must include `entry_type`, `direction`, `amount_paise`, `currency`, `counterparty_type`, `source_event_id`, and `source_hash`. Negative amounts are forbidden; direction carries debit/credit semantics.
- Settlement close for a `tip_id` requires: all provider references reconciled, ledger entries balanced, no open refund/chargeback/correction, audit chain complete, and finance outcome recorded.
- Until BD-002 closes, customer receipts and rider views must describe sandbox/internal values as non-production test data or hide them; they must not make tax, income, payout, compensation, or legal entitlement claims.

### Read/write transaction rules

- Create intent writes `rider_tip(status=payment_pending)`, provider handoff request record, consent/copy acknowledgement, audit event, and outbox event in one local transaction before any provider handoff is returned.
- Provider projection writes state, provider link, ledger rows, audit event, and outbox event in one local transaction after V2-012 verifies the provider event.
- Refund/correction/reconcile actions require case ID, capability, fresh step-up, idempotency key, reason code, audit event, and outbox event in the same transaction as the state change.
- Reads must be tenant-scoped and role-scoped. Customer reads are by order owner, rider reads are by rider owner, operator reads require capability, and finance/admin reads require case or approved operational purpose.

## Users / actors

- Customer: can see disabled/ineligible state or, after approvals, voluntarily create a post-delivery tip for their own delivered order.
- Rider: can see tip summary/list only after flags and policy gates allow it, with no customer PII.
- Operator/support: can inspect status and request approved refunds/corrections with case, reason, step-up, and audit.
- Finance: reconciles tip ledger, provider references, refunds, chargebacks, adjustments, and exports.
- Platform admin: controls flags and production cohort gates after approvals.
- System worker: projects provider events from V2-012, dispatches sandbox/internal transfers only when allowed, reconciles, and emits events.

## User/system journeys

### Disabled Default

1. Customer opens delivered order detail.
2. API evaluates flags before eligibility.
3. With global or surface flag disabled, response is `eligible=false` with reason `rider_tipping_disabled`.
4. Customer UI hides the tip selector or shows no CTA according to owning customer app patterns.
5. Operator/reconciliation read surfaces remain available for seeded/internal data where permitted.

### Internal Sandbox Tip

1. Internal customer/test actor opens an eligible first-party delivered order in a sandbox tenant.
2. API returns tip eligibility with presets, cap, window, recipient display alias, and internal copy version.
3. Customer actively starts a tip intent with an idempotency key.
4. V2-058 creates a local `rider_tip` intent and asks V2-012 sandbox adapter for payment order/handoff.
5. V2-012 verified sandbox provider event marks payment captured and projects the event.
6. Transfer worker runs only if sandbox/internal transfer flag is enabled and linked-account state is active in sandbox.
7. Rider and operator surfaces show captured/transfer states with no production claim.

### Production Attempt Before Gates

1. A production customer calls eligibility or create.
2. Server rejects before provider side effect with `rider_tip.production_gated`.
3. Audit records safe denial fields.
4. No provider order, transfer, invoice, payout, or rider statement is created.

### Refund/Correction

1. Support/finance opens a tip detail with a support case.
2. Actor requests refund or assignment correction with reason and idempotency key.
3. Step-up and capability checks run.
4. If production gates are not closed, only sandbox/internal flows are allowed.
5. Refund/reversal attempts go through V2-012 stable intents and audit.

## Functional requirements

### Scope and Flags

- FR-001: `rider_tipping.enabled` is the global kill switch and defaults false in every environment.
- FR-002: `rider_tipping_sandbox_scaffold_enabled` may enable seeded/sandbox-only contract tests; it must not permit live provider side effects.
- FR-003: Customer, rider, operator, refund, and transfer worker surfaces each require their own disabled-by-default flag.
- FR-004: Production eligibility/create returns fail-closed until all production enablement gates are recorded.
- FR-005: Existing support, audit, refund repair, and reconciliation visibility cannot be hidden by disabling new tip creation.

### Eligibility

- FR-006: v1 eligibility is post-delivery only.
- FR-007: Order must belong to the requesting customer, be first-party delivery, have terminal delivered state, have accepted proof, and have exactly one completed rider.
- FR-008: Ineligible: pickup, POS, COD, 3PL, cancelled, failed, RTO before delivery, relay, multi-rider, unassigned, staff-test outside internal cohort, fraud-blocked, cross-tenant, or payout-profile-blocked orders.
- FR-009: Tip window default is 48 hours from server `delivered_at`; production value remains product/legal configurable.
- FR-010: Amounts are integer paise in INR. UI-entered rupee amounts must be multiples of 100 paise.
- FR-011: Scaffold cap defaults to 50000 paise per order for internal tests; production cap requires finance/legal approval.
- FR-012: Default UI state is no tip. No non-zero amount may be preselected.

### Payment and Ledger

- FR-013: A tip is a separate post-delivery money intent and never mutates checkout/order pricing snapshots.
- FR-014: Customer must actively complete each tip payment; no automatic saved-method charge for tips.
- FR-015: HTTP idempotency uses the V2-004 `Idempotency-Key` header plus the shared `idempotency_record` for request-hash replay protection; tip business uniqueness is enforced separately on server-owned tip intent and attempt identity.
- FR-016: Provider idempotency keys are stable logical keys derived from `tip_id`, never attempt numbers.
- FR-017: V2-012 verified provider event or reconciliation confirmation is required before `payment_captured`.
- FR-018: Synchronous provider responses are hints only.
- FR-019: Payment failure creates no rider payable entry.
- FR-020: Provider fee treatment is not production-approved. Sandbox ledgers may record provider fees as platform test expense only.

### Transfer and Payout

- FR-021: No production transfer is allowed until payment/provider, labor, payout/KYC, and finance/legal gates close.
- FR-022: Sandbox/internal transfer is allowed only to the rider on accepted delivery proof.
- FR-023: Transfer remains disabled unless a later approved provider-specific tipping model defines rider payout profile and split/route-style fund-flow capability states; Phase 1 PhonePe PG checkout does not satisfy this gate.
- FR-024: Transfer attempts are immutable child rows and reconcile through V2-012 provider transfer projections.
- FR-025: Rider-facing statements must label sandbox/internal data as non-production and must not call tips compensation until labor/legal approves copy.

### Refunds, Reversals, Chargebacks

- FR-026: Order refunds do not automatically refund post-delivery tips.
- FR-027: Tip refunds require support/finance case, reason, capability, step-up, idempotency, and audit.
- FR-028: Refund reasons are duplicate payment, accidental amount, wrong completed rider, fraud/abuse, chargeback handling, legal requirement, or support-approved goodwill.
- FR-029: Refund intents use stable provider idempotency through V2-012.
- FR-030: Transfer reversal after settlement or payout cannot be automatic. Finance/legal/labor policy must decide whether reversal, rider adjustment, or platform-funded goodwill applies.
- FR-031: Chargebacks block settlement close until finance outcome is recorded.

### Assignment and Abuse

- FR-032: Tip recipient is the rider on accepted delivery proof at completion time.
- FR-033: If assignment is corrected after capture but before transfer, transfer pauses for support decision.
- FR-034: If assignment is corrected after transfer, no automatic cross-rider clawback is allowed.
- FR-035: Self-tip and related-account risk signals block or hold creation according to V2-043.
- FR-036: Tip amount must never feed assignment, routing, ETA, queue priority, base pay, incentives, or service quality promises.

### Consent, Fraud, Audit, and Support Controls

- FR-037: Create requires explicit customer action on a zero-default amount selector and a matching `copy_version_ack`; server-side create without consent is forbidden.
- FR-038: Consent acknowledgement is scoped to `(tenant_id, order_id, customer_id, rider_id, amount_paise, copy_version)` and must be audit-linked.
- FR-039: Self-tip is blocked when customer and rider resolve to the same user/person, verified phone hash, verified payment instrument hash, or device/account link hash.
- FR-040: Scaffold fraud thresholds are deterministic: block tips over cap, block more than one successful tip per order, hold a customer after 3 successful tips in 24 hours, hold a rider after 10 tips or 500000 paise in 24 hours, and hold any single tip greater than 50 percent of the order paid total. Production thresholds require fraud-owner approval in `production_gate_version`.
- FR-041: Fraud holds prevent provider handoff before capture and prevent transfer after capture; existing support/read/reconciliation views remain visible.
- FR-042: Audit append failure, unsafe audit field rejection, or missing audit event ID fails every create, refund, correction, reconcile, transfer-dispatch, gate-change, and admin action before provider side effects.
- FR-043: Support and finance actions require `case_id`, reason code, actor capability, fresh step-up token, idempotency key, and audit event. Free-text support notes are not copied into V2-058 tables, events, logs, metrics, or analytics.
- FR-044: Customer refund commitments after transfer, payout settlement, chargeback, or provider reversal failure require a recorded finance outcome: `provider_reversal`, `rider_adjustment`, `platform_goodwill`, `no_refund_policy_denied`, or `manual_legal_review`.

## Data model

All tables include `tenant_id`, created/updated timestamps where mutable state exists, RLS policies, audit emission, and deterministic cursor indexes.

### `rider_tip`

| Field | Type | Notes |
|---|---|---|
| `tip_id` | UUID PK | Stable logical tip identity. |
| `tenant_id` | UUID | Required. |
| `order_id` | UUID | Delivered order. |
| `customer_id` | UUID | Order owner. |
| `rider_id` | UUID | Completed rider from accepted proof. |
| `delivery_proof_id` | UUID | Accepted proof source. |
| `amount_paise` | BIGINT | Positive integer INR paise. |
| `currency` | text | `INR` only. |
| `status` | enum | Tip state machine. |
| `eligibility_snapshot_hash` | text | Inputs used for decision. |
| `copy_version_ack` | text nullable | Required before production create. |
| `production_gate_version` | text nullable | Evidence bundle id when live enabled. |

Unique: `(tenant_id, tip_id)`. Index: `(tenant_id, order_id)`, `(tenant_id, rider_id, created_at DESC)`.

### `rider_tip_ledger_entry`

Immutable double-entry-style facts for tip principal, provider fee test entry, refund, reversal, chargeback, goodwill, and adjustment. Fields: `entry_id`, `tenant_id`, `tip_id`, `entry_type`, `direction`, `amount_paise`, `currency`, `counterparty_type`, `source_event_id`, `source_hash`, `created_at`.

### `rider_tip_provider_link`

Maps tip to V2-012 provider references: `payment_intent_id`, `provider_order_id_hash`, `provider_payment_id_hash`, `provider_transfer_id_hash`, `provider_refund_id_hash`, `provider_event_id`, `reconciliation_status`.

### `rider_tip_transfer_attempt`

Immutable transfer attempts: `attempt_id`, `tip_id`, `destination_rider_id`, `destination_account_ref`, `provider_idempotency_key`, `attempt_status`, `provider_status`, `error_class`, `request_hash`, `response_hash`, `created_at`.

### `rider_tip_refund_intent`

Logical refund/correction intent: `refund_intent_id`, `tip_id`, `reason_code`, `amount_paise`, `case_id`, `requested_by`, `approval_state`, `provider_idempotency_key`, `body_hash`, `finance_outcome`, `created_at`.

### `rider_tip_audit_projection`

Read model for support/finance timeline built from V2-052 safe audit events. It stores IDs, statuses, hashes, reason codes, actor types, case references, and amounts only; no raw provider payload, payment method, phone, address, GPS, or free text.

### `rider_tip_production_gate_evidence`

Append-only evidence bundle for gate transitions. Fields: `production_gate_version` text PK, `tenant_id`, `gate_state` enum, `release_owner_user_id`, `finance_approver_user_id`, `legal_approver_user_id`, `tax_approver_user_id`, `labor_approver_user_id`, `payment_provider_approver_user_id`, `support_owner_user_id`, `sre_owner_user_id`, `fraud_owner_user_id`, `retention_owner_user_id`, `approval_doc_uri_hashes` JSON array, `rollback_runbook_uri_hash`, `support_runbook_uri_hash`, `dashboard_uri_hash`, `staff_cohort_id`, `approved_at`, `expires_at`, `revoked_at`, `revocation_reason_code`, `created_audit_event_id`.

Rules:

- Missing approver, expired evidence, revoked evidence, or missing audit linkage makes the gate invalid.
- Revocation is append-only: create a new evidence row with `gate_state=disabled`, `revoked_at`, and `revocation_reason_code`; do not update or delete prior evidence.
- Production create requires `gate_state in (production_staff_candidate, production_enabled)`, no `revoked_at`, and matching `production_gate_version` persisted on the `rider_tip` row.

### `rider_tip_consent_ack`

Customer consent/copy acknowledgement record. Fields: `consent_ack_id`, `tenant_id`, `tip_id`, `order_id`, `customer_id`, `copy_version`, `surface`, `amount_paise`, `currency`, `acknowledged_at`, `client_app_version`, `idempotency_key_hash`, `audit_event_id`.

Rules:

- Consent is per tip attempt and cannot be reused across orders, riders, amounts, or copy versions.
- `No tip`/dismiss is a non-money user choice and may be stored only as analytics or preference-neutral UI state, never as a negative ledger row.
- If `copy_version` changes between eligibility and create, create returns `rider_tip.copy_ack_required`.

### `rider_tip_fraud_hold`

Fraud/abuse decision record. Fields: `fraud_hold_id`, `tenant_id`, `tip_id`, `decision` enum `allow|hold|block`, `reason_code`, `signal_hashes`, `amount_paise`, `rule_version`, `expires_at`, `review_case_id`, `created_at`, `audit_event_id`.

Rules:

- Self-tip and direct related-account matches are blocking rules for scaffold and production.
- Holds block provider handoff or transfer depending on when detected; they do not delete the tip row.
- Fraud rationale and raw signals are not exposed to customer or rider surfaces.

### `rider_tip_finance_export_row`

Deterministic finance export projection for reconciliation only until BD-002 closes. Fields: `export_row_id`, `tenant_id`, `tip_id`, `order_id`, `rider_id`, `amount_paise`, `currency`, `status`, `ledger_balance_paise`, `provider_payment_id_hash`, `provider_transfer_id_hash`, `provider_refund_id_hash`, `chargeback_state`, `finance_outcome`, `production_gate_version`, `settlement_cycle_id`, `exported_at`.

Rules:

- Export contains no customer phone/email/address, payment method, provider raw payload, proof media, or support free text.
- `finance_outcome` is required before export marks a refund, reversal, chargeback, post-settlement adjustment, or platform goodwill as closed.

## API contract

All routes use V2-004/V2-050 envelopes, auth, tenant resolution, RLS, cursor pagination, correlation IDs, and stable problem codes. All IDs are UUID strings, timestamps are ISO-8601 UTC strings, `amount_paise` fields are signed 64-bit integer-compatible non-negative numbers, and `currency` is `INR`.

### Common request and response rules

- All responses use `{ "data": object|null, "error": problem|null, "meta": { "correlation_id": string, "api_version": "2026-06-15", "idempotency_replayed": boolean } }`.
- POST routes require `Idempotency-Key` header. Missing key returns 400 `rider_tip.idempotency_key_required`.
- The server derives the V2-004 idempotency scope from tenant, actor, route template, and resource identity, then binds it to the `Idempotency-Key` header in the shared `idempotency_record`. Tip business uniqueness, provider logical keys, and audit `idempotency_key_hash` metadata are separate from replay/response authority.
- Same key and same canonical request hash returns the stored response with `meta.idempotency_replayed=true` and response header `Idempotency-Replayed: true`.
- Same key and different canonical V2-004 `request_hash` returns 409 `idempotency.key_reuse`; no mutation and no provider side effect.
- All POST routes run flag, gate, permission, fraud, step-up, audit, and idempotency checks before provider side effects.
- 403/404 responses for cross-tenant or unauthorized object references must not reveal whether the object exists.
- Problem payload shape: `{ "code": string, "message": string, "retryable": boolean, "safe_detail": object, "docs_key": string }`. `safe_detail` may contain IDs, hashes, states, reason codes, and limits only.

### Field-level route schemas

| Method and route | Actor | Request schema and example values | 2xx response schema and example values | Error behavior |
|---|---|---|---|---|
| `GET /v1/customer/orders/{order_id}/tip-eligibility` | Customer order owner | Path: `order_id="7f3b..."`. Query: none. Body: none. | `data={ "order_id":"7f3b...", "eligible":false, "reason":"rider_tipping_disabled", "tip_window_closes_at":null, "currency":"INR", "min_amount_paise":100, "max_amount_paise":50000, "preset_amounts_paise":[5000,10000,20000], "rider_alias":null, "delivery_proof_id":null, "copy_version":"tip-copy-2026-06-15-internal", "production_gate_state":"disabled", "fraud_hold":false }`. | Phase 1 PhonePe PG checkout does not implement tipping. Disabled or gated returns 200 with `eligible=false`; unauthorized returns 403/404; stale order returns 409 `rider_tip.ineligible_order_state`. |
| `POST /v1/customer/orders/{order_id}/rider-tip-intents` | Customer order owner | Headers: `Idempotency-Key`. Path: `order_id`. Body: `{ "amount_paise":10000, "currency":"INR", "copy_version_ack":"tip-copy-2026-06-15-internal", "payment_return_url":"zapna://orders/7f3b/tip-return", "payment_cancel_url":"zapna://orders/7f3b/tip-cancel", "client_context":{ "app_surface":"customer_order_detail", "app_version":"4.8.0" } }`. | Disabled Phase 1 response returns 403 `rider_tip.production_gated` before provider call; no live or sandbox PhonePe PG tip handoff is implemented by this spec. | Amount/cap/copy errors return 422 only after a later approved tipping provider model exists; idempotency conflict returns 409. |
| `GET /v1/customer/orders/{order_id}/rider-tips` | Customer order owner | Path: `order_id`. Query: `status`, `cursor`, `limit<=50`. Body: none. | `data={ "items":[{ "tip_id":"0d2e...", "status":"payment_captured", "amount_paise":10000, "currency":"INR", "created_at":"2026-06-15T10:00:00Z", "updated_at":"2026-06-15T10:03:00Z", "support_case_id":null, "refund_status":null }], "next_cursor":null }`. | Empty list is 200. Cross-order access returns 403/404. |
| `GET /v1/rider/tips/summary` | Rider | Query: `window=last_7d|last_30d|settlement_cycle`, `status`. Body: none. | `data={ "window":"last_7d", "currency":"INR", "captured_amount_paise":0, "transferred_amount_paise":0, "refunded_amount_paise":0, "pending_count":0, "support_review_count":0, "policy_label":"sandbox_internal_not_compensation" }`. | Disabled rider surface returns 403 `rider_tip.disabled`; no customer PII in any response. |
| `GET /v1/rider/tips` | Rider | Query: `cursor`, `limit<=50`, `status`, `from`, `to`. Body: none. | `data={ "items":[{ "tip_id":"0d2e...", "order_safe_id":"ORD-7F3B", "delivered_at":"2026-06-15T09:45:00Z", "amount_paise":10000, "currency":"INR", "status":"transferred", "support_review":false }], "next_cursor":"opaque" }`. | Disabled or policy-gated rider view returns 403. |
| `GET /v1/rider/tips/{tip_id}` | Rider | Path: `tip_id`. Body: none. | `data={ "tip_id":"0d2e...", "order_safe_id":"ORD-7F3B", "amount_paise":10000, "currency":"INR", "status":"transferred", "timeline":[{ "status":"payment_captured", "at":"2026-06-15T10:03:00Z" }], "policy_label":"sandbox_internal_not_compensation" }`. | Tip owned by another rider returns 403/404 without existence leak. |
| `GET /v1/operator/rider-tips` | Operator/support/finance | Query: `cursor`, `limit<=100`, `from`, `to`, `rider_id`, `order_id`, `status`, `amount_min_paise`, `amount_max_paise`, `provider_status`, `reconciliation_status`, `case_id`. | `data={ "items":[{ "tip_id":"0d2e...", "order_id":"7f3b...", "rider_id":"9c1a...", "customer_id_hash":"sha256:...", "amount_paise":10000, "status":"payment_captured", "reconciliation_status":"matched", "has_open_case":false }], "next_cursor":"opaque" }`. | Missing `rider_tip.read` returns 403; unsafe filters are rejected with 422. |
| `GET /v1/operator/rider-tips/{tip_id}` | Operator/support/finance | Path: `tip_id`. Query: `include=ledger,provider,timeline,audit,case`. Body: none. | `data={ "tip_id":"0d2e...", "order_id":"7f3b...", "rider_id":"9c1a...", "customer_id_hash":"sha256:...", "amount_paise":10000, "status":"payment_captured", "ledger":[{ "entry_type":"tip_principal_captured", "direction":"credit", "amount_paise":10000 }], "provider_links":{ "provider_order_id_hash":"sha256:...", "provider_payment_id_hash":"sha256:..." }, "timeline":[{ "event":"rider_tip.payment_captured.v1", "at":"2026-06-15T10:03:00Z" }] }`. | Missing capability or operational purpose returns 403; raw provider payload and payment method are never returned. |
| `POST /v1/operator/rider-tips/{tip_id}/refund-intents` | Support/finance | Headers: `Idempotency-Key`, step-up proof. Body: `{ "amount_paise":10000, "reason_code":"accidental_amount", "case_id":"CASE-123", "customer_visible_note_code":"refund_requested", "requested_outcome":"refund_tip", "approval_id":null }`. | 202 `data={ "refund_intent_id":"ri_...", "tip_id":"0d2e...", "status":"refund_pending", "amount_paise":10000, "reason_code":"accidental_amount", "case_id":"CASE-123", "requires_finance_outcome":true }`. | Missing case/step-up returns 403; post-settlement policy gap returns 409 `rider_tip.refund_policy_gated`; provider not called until approval and gates pass. |
| `POST /v1/operator/rider-tips/{tip_id}/assignment-corrections` | Support supervisor | Headers: `Idempotency-Key`, step-up proof. Body: `{ "case_id":"CASE-124", "reason_code":"wrong_completed_rider", "correct_rider_id":"2a8b...", "evidence_delivery_proof_id":"dp_...", "requested_action":"pause_transfer|refund|manual_finance_review" }`. | 202 `data={ "correction_id":"tc_...", "tip_id":"0d2e...", "status":"correction_review", "transfer_paused":true, "finance_outcome_required":true }`. | Missing supervisor capability returns 403; after-transfer correction cannot auto-clawback and returns `finance_outcome_required=true`. |
| `POST /v1/admin/rider-tips/{tip_id}/reconcile` | Platform finance/SRE | Headers: `Idempotency-Key`, step-up proof. Body: `{ "case_id":"INC-456", "provider_event_id":"evt_...", "replay_from":"2026-06-15T00:00:00Z", "dry_run":true, "reason_code":"provider_webhook_gap" }`. | 202 `data={ "reconcile_job_id":"rj_...", "tip_id":"0d2e...", "dry_run":true, "status":"queued", "expected_events":["payment.captured"], "no_live_money_side_effect":true }`. | Missing incident/case returns 403; live money changes require gates and `dry_run=false` with finance/SRE capability. |

Problem codes include `rider_tip.disabled`, `rider_tip.production_gated`, `rider_tip.ineligible_order_state`, `rider_tip.not_first_party`, `rider_tip.cod_not_supported`, `rider_tip.no_single_completed_rider`, `rider_tip.payout_profile_blocked`, `rider_tip.window_closed`, `rider_tip.amount_invalid`, `rider_tip.cap_exceeded`, `rider_tip.copy_ack_required`, `rider_tip.provider_mapping_missing`, `rider_tip.refund_policy_gated`, `rider_tip.transfer_policy_gated`, `rider_tip.idempotency_key_required`, `idempotency.key_reuse`, `rider_tip.audit_write_failed`, `rider_tip.unsafe_field_rejected`, and `rider_tip.production_gate_revoked`.

## V2-051 event contract

All events are produced by the V2-058 outbox after the database transaction commits. Delivery is at-least-once with deterministic `event_id`, `event_version=1`, retry for 24 hours with exponential backoff, and DLQ after final failure. Consumers must deduplicate on `event_id`. Events must not contain raw phone, email, address, payment method, UPI/card data, proof photos, GPS, raw provider payload, support free text, or fraud rationale.

Common payload fields for every event: `event_id`, `event_name`, `event_version`, `occurred_at`, `tenant_id_hash`, `tip_id`, `order_id`, `actor_type`, `actor_id_hash`, `correlation_id`, `production_gate_version`, `privacy_class="tenant_internal_safe"`.

| Event | Producer | Consumers | Additional payload fields | Error behavior and ownership | Privacy |
|---|---|---|---|---|---|
| `rider_tip.eligibility_quoted.v1` | Eligibility API | Analytics, fraud, audit projection | `eligible`, `reason`, `order_state`, `tip_window_closes_at`, `max_amount_paise`, `copy_version` | Outbox failure fails response only if audit/outbox append fails before commit; owned by Payments API | No PII; order/rider IDs tenant-internal only. |
| `rider_tip.intent_created.v1` | Create intent API | V2-012 handoff worker, support, analytics | `amount_paise`, `currency`, `status`, `copy_version_ack`, `idempotency_key_hash` | Provider handoff must not proceed if event append fails; owned by Payments API | No payment method or provider raw payload. |
| `rider_tip.payment_captured.v1` | Provider projection worker | Transfer dispatcher, rider view, operator console, finance, analytics | `provider_event_id`, `amount_paise`, `currency`, `captured_at`, `provider_payment_id_hash` | Duplicate provider event is idempotent; mismatched amount emits mismatch event and blocks transfer; owned by Payments Platform | Provider IDs hashed. |
| `rider_tip.payment_failed.v1` | Provider projection worker | Customer app, support, analytics | `failure_class`, `retryable`, `provider_event_id`, `status` | Retryable failures keep payment intent readable; nonretryable closes intent; owned by Payments Platform | Failure class only, no issuer/payment detail. |
| `rider_tip.transfer_pending.v1` | Transfer dispatcher | Rider view, finance, support | `destination_rider_id`, `attempt_id`, `amount_paise`, `payout_profile_state` | Missing/inactive payout profile blocks dispatch and emits pending profile state; owned by Rider Payments | Rider ID only; no linked account raw ref. |
| `rider_tip.transferred.v1` | Provider projection worker | Rider view, finance, support, analytics | `attempt_id`, `provider_transfer_id_hash`, `amount_paise`, `transferred_at` | Settlement remains pending until reconciliation match; owned by Payments Platform | Provider transfer ID hashed. |
| `rider_tip.refund_requested.v1` | Refund API | Finance, support, audit, analytics | `refund_intent_id`, `amount_paise`, `reason_code`, `case_id`, `approval_state`, `requested_outcome` | Missing case/step-up prevents event; owned by Support Payments | Case ID safe; no support free text. |
| `rider_tip.refunded.v1` | Provider projection worker | Customer app, rider view, finance, support | `refund_intent_id`, `amount_paise`, `provider_refund_id_hash`, `finance_outcome` | Refund mismatch blocks settlement and emits mismatch; owned by Payments Platform | Provider refund ID hashed. |
| `rider_tip.chargeback_opened.v1` | V2-012 projection worker | Finance, support, fraud, SRE | `amount_paise`, `provider_dispute_id_hash`, `settlement_blocked=true` | Any open chargeback blocks settlement close; owned by Finance Ops | Dispute ID hashed; no issuer data. |
| `rider_tip.assignment_correction_requested.v1` | Assignment correction API | Support, finance, transfer dispatcher | `correction_id`, `case_id`, `reason_code`, `correct_rider_id`, `transfer_paused` | If transfer already sent, event requires finance outcome and cannot claw back automatically; owned by Support Ops | Rider IDs only, no proof media. |
| `rider_tip.reconciliation_mismatch_detected.v1` | Reconcile worker | SRE, finance, support | `mismatch_type`, `expected_amount_paise`, `actual_amount_paise`, `provider_event_id`, `settlement_blocked=true` | P1 alert and settlement block until resolved; owned by SRE/Finance | Provider event ID hashed where externally visible. |
| `rider_tip.production_gate_changed.v1` | Admin gate API | SRE, support, finance, audit, analytics | `previous_gate_state`, `new_gate_state`, `production_gate_version`, `approver_roles`, `revoked_at`, `rollback_authorized_by_hash` | Gate revocation disables create before returning success; owned by Release DRI | Approver user IDs hashed in events; full IDs stay in audit. |

## State machines

### Tip Intent

| State | Allowed Next States |
|---|---|
| `draft_disabled` | `eligibility_quoted` only in sandbox/internal flag state |
| `eligibility_quoted` | `payment_pending`, `expired`, `gated_before_payment` |
| `payment_pending` | `payment_captured`, `payment_failed`, `voided`, `failed_reconcile` |
| `payment_captured` | `transfer_pending`, `pending_rider_payout_profile`, `refund_pending`, `chargeback_open`, `failed_reconcile` |
| `transfer_pending` | `transferred`, `transfer_failed_retryable`, `pending_rider_payout_profile`, `refund_pending`, `failed_reconcile` |
| `transferred` | `payout_settlement_pending`, `refund_pending`, `chargeback_open`, `correction_review` |
| `payout_settlement_pending` | `payout_settled`, `chargeback_open`, `correction_review` |
| `payout_settled` | `chargeback_open`, `refund_pending`, `correction_review` |
| `refund_pending` | `refunded`, `refund_failed_retryable`, `platform_goodwill_recorded`, `failed_reconcile` |
| `chargeback_open` | `chargeback_won`, `chargeback_lost_platform_funded`, `correction_review` |

Forbidden: any transition that transfers before verified capture, crosses tenants, changes recipient without audit, or creates production provider side effects while production is gated.

### Production Gate

`disabled -> scaffold_internal -> sandbox_provider -> production_staff_candidate -> production_enabled`

Only the first three states may be reached autonomously, and only after owning dependency contracts are accepted. The last two require written human approvals and release evidence.

## Background jobs

| Job | Trigger | Idempotency Key | Disabled Default | Notes |
|---|---|---|---|---|
| `rider_tip_window_close` | Every 5 minutes | tenant + window bucket | Yes | Expires eligible quotes/intents. |
| `rider_tip_provider_projection` | V2-012 provider event | provider event id | Yes | Projects verified events into tip state. |
| `rider_tip_transfer_dispatch` | Captured tip | tip id + transfer version | Yes | Sandbox/internal only until gates pass. |
| `rider_tip_refund_dispatch` | Approved refund intent | refund intent id | Yes | Uses V2-012 stable refund/reversal intents. |
| `rider_tip_reconcile` | Scheduled/support request | tenant + cursor + date | Yes | Blocks settlement on mismatches. |
| `rider_tip_anomaly_scan` | Hourly | tenant + hour | Yes | Sends signals to V2-043. |
| `rider_tip_outbox_dispatch` | Committed event | event id | Yes | Publishes V2-051-registered events only. |

## Permissions matrix

| Action | Allowed Actors | Explicit Denials | Controls |
|---|---|---|---|
| Read own eligibility | Customer order owner | Other customers, riders, anonymous, cross-tenant | Order owner predicate, rate limit, audit. |
| Create tip intent | Customer order owner | Staff acting as customer, rider, cross-tenant, production before gates | Idempotency, fraud check, copy ack, flag check. |
| Read rider tip list | Rider owner | Other riders, customer, tenant staff without capability | Redacted response, no customer PII. |
| Search tip console | Operator/support/finance with `rider_tip.read` | Customer, rider, missing capability, cross-tenant | Cursor filters, support case where needed. |
| Request refund | Support/finance with `rider_tip.refund.request` | Customer self-service, rider, missing case | Step-up, reason, idempotency, audit. |
| Approve refund | Finance approver with `rider_tip.refund.approve` | Same actor as requester, missing policy | Two-person approval where threshold/policy requires. |
| Assignment correction | Support supervisor | Customer, rider, non-supervisor | Case, proof mismatch, step-up. |
| Replay reconcile | Platform finance/SRE | Tenant operator, support without case | Incident/case, step-up, audit. |
| Enable flags | Platform admin/release owner | Tenant staff, support | Approval evidence, audit, rollback plan. |

## Security/privacy

- Authentication is required for all endpoints.
- Tenant ID is server-resolved from order, rider, tip, or provider mapping, never body-only fields.
- Customer and rider surfaces must not expose each other's phone, address, payment method, device ID, fraud rationale, support notes, or precise GPS.
- General audit logs store safe fields only: IDs, hashes, amount paise, states, reason codes, actor type, case id, idempotency hash, and copy version.
- Raw provider payloads, payment tokens, card/UPI details, customer address, raw phone/email, proof photos, free-text notes, and precise GPS are forbidden in general logs/metrics/audit.
- Audit write failure fails the business mutation before provider side effects.
- Feature flags cannot disable audit, RLS, legal hold, reconciliation, or existing support visibility.

## Failure modes

| Failure | Expected Behavior | Recovery |
|---|---|---|
| Production customer attempts create before gates | Reject `rider_tip.production_gated`; no provider side effect. | Keep flags disabled. |
| Duplicate create tap | Same key/hash returns stored response; different hash returns conflict. | Customer resumes existing state. |
| Payment captured but webhook delayed | Reconciliation imports verified provider state through V2-012. | Replay provider event. |
| Provider transfer fails | State becomes `transfer_failed_retryable`; settlement close blocked. | Retry/DLQ/manual finance review. |
| Rider payout profile inactive | State becomes `pending_rider_payout_profile`; no transfer. | Rider ops remediation or refund/goodwill decision. |
| Assignment corrected after capture | Transfer pauses if not sent; support chooses correction/refund/review. | Case-bound decision. |
| Chargeback after transfer | `chargeback_open`; settlement blocked. | Finance outcome and approved adjustment/goodwill. |
| Cross-tenant ID spoof | Return 403/404 without existence leak; denial audit. | Security/risk alert on repetition. |
| Audit unsafe field | Reject audit event; mandatory mutation fails. | Fix producer mapping. |
| Flag disabled mid-payment | New creates denied; existing reconciliation/refund/support remains visible. | Drain/reconcile existing captured tips. |

## Edge cases

- Delivery just before midnight; server UTC controls the tip window.
- Payment capture arrives after window close for an intent started before close.
- Rider deactivated after delivery but before transfer.
- Customer and rider share phone/device/payment instrument risk signals.
- Provider events arrive out of order.
- Tenant suspended after capture.
- Copy version changes between eligibility and create.
- Old clients call create without copy acknowledgement.
- Refund requested after rider payout settlement.
- Provider reversal has insufficient linked-account balance.
- Order later refunded through V2-038; tip remains separate unless explicit tip refund is approved.

## UI/UX contract if applicable

### Customer Expo

- Entry point appears only when API returns `eligible=true` and production/internal flags allow it.
- States: disabled, ineligible, window closed, no prior tip, amount selection, payment starting, payment pending, payment failed, captured, transfer pending, transferred, refunded, support review, stale app, offline.
- `No tip`/dismiss must be equal prominence to tip presets.
- No non-zero default.
- Production copy is blocked until legal/product approval.

### Rider Expo

- Tips route is under completed work area and is disabled by default.
- Rows show order-safe ID, delivery time, amount, status, and support-review marker.
- No customer PII, address, phone, payment method, or support notes.
- No language that tips are guaranteed earnings or alter base pay until labor/legal approves.

### Operator/Finance

- Route: `/operator/rider-tips`.
- List filters: date, rider, order, status, amount range, provider status, reconciliation status.
- Detail shows ledger, provider projections, transfer/refund attempts, assignment proof, support case links, audit timeline, and disabled-state reasons.
- Refund/correction modals require reason, case, step-up, and policy gate state.

## Notification and deep-link matrix

Notifications are not a source of truth. They are emitted only after V2-058 commits the state/event, and stale/offline clients must fetch current state from the relevant API before rendering money status.

| State or trigger | Customer notification/deep link | Rider notification/deep link | Operator/support/finance notification | Stale/offline behavior |
|---|---|---|---|---|
| Disabled, gated, or ineligible eligibility | No push. Customer order detail may show no CTA or safe disabled reason from API. Deep link: none. | None. | None unless repeated production-gated attempts exceed fraud threshold. | Client hides CTA after API response. Cached eligible state expires after 5 minutes. |
| Eligible quote shown | No push. In-app only on order detail. Deep link: `zapna://orders/{order_id}?surface=rider_tip`. | None. | None. | Offline client shows no create control and retries eligibility when online. |
| Amount selected/no-tip dismissed | No push. Client analytics only. | None. | None. | Dismiss state is local/client analytics only and cannot block future eligibility. |
| Payment handoff started | In-app pending state on order detail. Deep link: `zapna://orders/{order_id}?surface=rider_tip&tip_id={tip_id}`. | None. | Operator detail shows pending intent. | Client polls status; if app version lacks tip surface, link opens order detail with generic payment pending state. |
| Payment failed | Customer push allowed only if payment provider returned user-actionable failure; deep link to order tip status. | None. | Support timeline shows failure class if case opened. | Stale client fetches tip list and shows failed/retryable state; no duplicate create without new idempotency key. |
| Payment captured | Customer in-app confirmation; push optional under approved copy. | Rider push is disabled until rider surface and labor copy gates pass; after approval deep links to `zapna://rider/completed-work/tips/{tip_id}`. | Finance/operator event visible. | Offline clients render captured only after API refresh. |
| Transfer pending/profile blocked | Customer sees captured/support review, not rider payout internals. | Rider sees pending only after rider policy gate; no customer PII. | Finance/support alert when profile blocked over 24 hours. | Client must not infer payout from captured state. |
| Transferred | Customer may see tip completed after approved copy. | Rider sees transferred status after policy gate. | Finance export includes transfer hash. | Stale app fetches detail before display. |
| Refund requested/pending | Customer notified only by support-approved macro; deep link to order support case. | Rider sees support-review marker only after rider policy gate. | Support queue and finance queue receive case-linked task. | Offline state remains captured/support review until refresh. |
| Refunded | Customer notified by approved refund macro; deep link to order/support case. | Rider sees refunded/adjusted only after labor copy gate. | Finance export row requires `finance_outcome`. | Stale app refresh must replace prior captured/transferred status. |
| Chargeback opened | No customer push from V2-058; support handles through case. | No rider push. | Finance P1/P2 queue task depending on amount and settlement state. | UI shows support review if fetched. |
| Assignment correction | Customer notified only if refund/review affects them. | Original/corrected rider notification disabled until labor/support copy approved. | Support supervisor and finance receive correction task. | Transfer dispatcher reads server state and remains paused. |
| Production gate revoked/rollback | Customer create hidden; existing tip details remain read-only. | Rider read remains if policy allows; no new claims. | SRE/support/finance incident broadcast. | Client cache invalidated by flag/config refresh; create rejects server-side regardless of cache. |

## Support, admin, refund, and finance workflows

### Support dispute runbook

1. Support opens `/operator/rider-tips/{tip_id}` from an existing support case; direct lookup without `case_id` is denied for refund/correction actions.
2. Support verifies order owner, delivered state, completed rider, amount, current status, provider projection status, and open refund/chargeback/correction flags.
3. Support selects a reason code from the approved enum: `duplicate_payment`, `accidental_amount`, `wrong_completed_rider`, `fraud_abuse`, `chargeback_handling`, `legal_requirement`, `support_goodwill`, `manual_legal_review`.
4. Refund/correction request requires fresh step-up and `Idempotency-Key`; missing audit or unsafe field rejection fails the request.
5. Support may promise only the state returned by API. For post-transfer, post-settlement, chargeback, or reversal-failed cases, support must say finance review is required until `finance_outcome` is recorded.
6. Finance records outcome and export readiness. Support closes the case only after the terminal event (`refunded`, `platform_goodwill_recorded`, `chargeback_won`, `chargeback_lost_platform_funded`, or `no_refund_policy_denied`) is visible.

### SLAs, staffing, and escalation

| Queue | Owner role | SLA | Escalation |
|---|---|---|---|
| Production-gated create denial questions | Support payments queue | First response within 4 business hours | Product/legal if copy or policy confusion repeats more than 5 times per day. |
| Refund before transfer | Support payments queue + finance approver | Decision within 1 business day | Finance lead after 1 business day. |
| Refund/reversal after transfer or settlement | Finance operations | Decision within 2 business days | Legal/tax/labor after 2 business days or any statutory concern. |
| Wrong completed rider correction | Support supervisor + rider ops | Transfer pause within 15 minutes of case creation; decision within 1 business day | Incident commander if transfer already dispatched and amount exceeds 50000 paise. |
| Chargeback/open dispute | Finance operations | Settlement block immediately; outcome within provider dispute SLA | SRE incident if provider event/projection missing. |
| Reconciliation mismatch | SRE + finance | P1 acknowledgement within 15 minutes | Payments engineering DRI and incident commander. |

### Refund, reversal, payout, and chargeback outcome policy

| Current state | Default outcome before BD-002 | Required live-mode decision after BD-002 |
|---|---|---|
| Payment pending or failed | Void/expire local intent; no refund ledger row. | Same unless provider captured money. |
| Captured, no transfer attempted | Approved refund may create `refund_pending`; transfer remains blocked. | Refund via V2-012; ledger balances principal/refund. |
| Transfer pending, not provider-sent | Pause transfer and create refund/correction outcome after support/finance approval. | Same. |
| Provider transfer sent, payout not settled | No automatic clawback. Finance outcome required before customer commitment. | Decide provider reversal, rider adjustment, or platform goodwill. |
| Payout settled | No automatic reversal or rider clawback. Finance/legal/labor outcome required. | Decide rider adjustment, future offset, platform goodwill, or denial with approved copy. |
| Provider reversal insufficient balance | Block settlement close and require finance outcome. | Decide platform goodwill, legal recovery, or manual adjustment. |
| Chargeback opened | Settlement blocked and support copy case-bound. | Finance outcome required before ledger close. |

### Finance export schema

Finance export is a CSV/warehouse projection with columns in this exact order: `export_row_id`, `tenant_id`, `tip_id`, `order_id`, `rider_id`, `amount_paise`, `currency`, `status`, `ledger_balance_paise`, `provider_payment_id_hash`, `provider_transfer_id_hash`, `provider_refund_id_hash`, `chargeback_state`, `finance_outcome`, `production_gate_version`, `settlement_cycle_id`, `exported_at`.

Rows with `finance_outcome=null` are reconciliation-open and cannot be used for statutory reporting, rider compensation statements, GST invoices, credit notes, or payout settlement.

## Analytics and observability

### Product analytics

Client analytics are allowed only for product funnel measurement. They must use hashed tenant/order/tip identifiers, coarse app/version labels, no customer/rider PII, no payment instrument data, no support free text, and no raw fraud rationale.

| Analytics event | Producer | Required fields | Allowed labels | PII class |
|---|---|---|---|---|
| `rider_tip_eligibility_viewed` | Customer app after eligibility API | `tenant_id_hash`, `order_id_hash`, `eligible`, `reason`, `surface`, `app_version`, `copy_version` | `surface=customer_order_detail`, `reason` enum from API | Privacy-safe aggregate. |
| `rider_tip_cta_displayed` | Customer app | `tenant_id_hash`, `order_id_hash`, `copy_version`, `max_amount_bucket`, `surface` | Amount bucket only: `0-50`, `51-100`, `101-250`, `251-500` INR | Privacy-safe aggregate. |
| `rider_tip_no_tip_selected` | Customer app | `tenant_id_hash`, `order_id_hash`, `surface`, `copy_version` | `dismiss_type=no_tip|close|back` | Privacy-safe aggregate. |
| `rider_tip_amount_selected` | Customer app | `tenant_id_hash`, `order_id_hash`, `amount_bucket`, `preset_selected`, `copy_version` | Amount bucket only; never exact amount in client analytics | Privacy-safe aggregate. |
| `rider_tip_copy_acknowledged` | Customer app/server confirmation | `tenant_id_hash`, `order_id_hash`, `tip_id_hash`, `copy_version`, `surface` | `copy_version` approved enum | Tenant-internal safe. |
| `rider_tip_payment_handoff_started` | Server create response/client handoff | `tenant_id_hash`, `order_id_hash`, `tip_id_hash`, `provider`, `status` | Phase 1 PhonePe PG checkout does not emit tip handoff events; future provider labels require approved provider-specific research. | Tenant-internal safe. |
| `rider_tip_payment_returned` | Customer app return handler | `tenant_id_hash`, `order_id_hash`, `tip_id_hash`, `return_status`, `app_version` | `return_status=success|cancelled|failed|unknown` | Tenant-internal safe. |
| `rider_tip_support_dispute_opened` | Support console | `tenant_id_hash`, `tip_id_hash`, `reason_code`, `status` | Approved reason enum only | Tenant-internal safe. |
| `rider_tip_rider_viewed` | Rider app | `tenant_id_hash`, `tip_id_hash`, `status`, `surface` | Status enum only | Tenant-internal safe; no customer PII. |
| `rider_tip_operator_detail_viewed` | Operator console | `tenant_id_hash`, `tip_id_hash`, `actor_role`, `case_present` | Actor role enum only | Tenant-internal safe. |

### Metrics

- `rider_tip_eligibility_requests_total{tenant_id_hash,result,reason}`
- `rider_tip_intents_total{tenant_id_hash,status,gate_state}`
- `rider_tip_payment_events_total{tenant_id_hash,event_type,result}`
- `rider_tip_transfer_attempts_total{tenant_id_hash,result,provider}`
- `rider_tip_transfer_lag_seconds{tenant_id_hash,provider}`
- `rider_tip_refund_intents_total{tenant_id_hash,reason,status}`
- `rider_tip_reconciliation_mismatches_total{tenant_id_hash,mismatch_type}`
- `rider_tip_dlq_total{tenant_id_hash,job}`
- `rider_tip_fraud_blocks_total{tenant_id_hash,reason}`
- `rider_tip_fraud_holds_total{tenant_id_hash,reason}`
- `rider_tip_flag_disabled_requests_total{tenant_id_hash,entry_point}`
- `rider_tip_gate_revocations_total{tenant_id_hash,gate_state}`
- `rider_tip_support_cases_open_total{tenant_id_hash,reason_code}`

Required spans: `rider_tip.eligibility.read`, `rider_tip.intent.create`, `rider_tip.provider_event.project`, `rider_tip.transfer.dispatch`, `rider_tip.refund.dispatch`, `rider_tip.reconcile`, `rider_tip.operator.action`, `rider_tip.gate.change`, `rider_tip.fraud.evaluate`.

### Dashboards

| Dashboard | Owner | Panels | Staff cohort exit threshold |
|---|---|---|---|
| `Rider Tips - Safety Gate` | Release DRI + SRE | Gate state, flag state, production-gated denies, audit failures, unsafe-field rejections, gate revocations | 0 audit failures, 0 unsafe-field rejections, 0 unexpected live-provider calls. |
| `Rider Tips - Money Reconciliation` | Finance + Payments SRE | Captured principal, transfer attempts, refunds, reversals, chargebacks, ledger imbalance, provider mismatches | 0 unresolved mismatches after reconciliation job, 0 ledger imbalance rows. |
| `Rider Tips - Support Queue` | Support payments owner | Open cases by reason/SLA, refund pending age, correction pending age, escalation count | 100 percent of internal staff cases within SLA for one settlement cycle. |
| `Rider Tips - Fraud and Abuse` | Fraud/risk owner | Self-tip blocks, related-account holds, amount holds, velocity holds, manual reviews | No unresolved high-risk hold older than 1 business day. |
| `Rider Tips - Product Funnel` | Product owner | Eligibility viewed, CTA displayed, no-tip dismissed, amount selected, copy acknowledged, handoff started, payment returned | Funnel data must reconcile server create counts within 1 percent for internal cohort. |

### Alert thresholds

| Alert | Severity | Threshold | Owner | Required action |
|---|---|---|---|---|
| Reconciliation mismatch | P1 | Any money-moving mismatch count greater than 0 for 5 minutes | SRE + Finance | Block settlement, page on-call, open incident/case. |
| DLQ for provider/refund/transfer/reconcile/outbox | P1 | Any DLQ count greater than 0 for 5 minutes | SRE | Disable create/transfer worker if money state could diverge. |
| Unexpected live provider side effect while gated | P1 | Any live provider call when `production_gate_state` is not production enabled | Payments SRE | Kill switch, incident, provider reconciliation. |
| Captured-to-transfer lag | P1 | Active payout profile and no transfer attempt within 60 minutes in production staff cohort or 15 minutes in sandbox dry run | Rider Payments + SRE | Pause settlement close, inspect transfer dispatcher. |
| Refund terminal failure | P2 | Any refund failed terminal event | Finance + Payments | Open finance case and customer support review. |
| Fraud block/hold spike | P2 | Block or hold rate greater than 2x trailing 7-day internal baseline and at least 5 events/hour | Fraud/risk | Review rule version, hold new creates if false positive suspected. |
| Eligibility API error rate | P3 | 5xx rate greater than 2 percent for 15 minutes after internal flag rollout | Payments API | Roll back surface flag and inspect logs. |
| Support SLA breach | P3 | Any queue item past SLA | Support owner | Escalate per SLA table. |

### Dry-run pass/fail criteria

Before any production staff cohort, staging/internal dry run must show for 7 consecutive days or one full settlement cycle, whichever is longer: 0 live-provider calls, 0 audit failures, 0 unsafe-field emissions, 0 unresolved reconciliation mismatches, 0 DLQ items after replay, 100 percent idempotency replay/conflict tests passing, 100 percent notification/deep-link matrix tests passing, and all dashboard panels populated from approved metrics/events.

## Testing plan

### Unit tests

- UT-001: Eligibility denies disabled flag, production gate, non-owner order, pickup, POS, COD, 3PL, cancelled, failed, RTO before delivery, relay, multi-rider, unassigned, missing proof, payout-profile blocked, fraud blocked, and window closed.
- UT-002: Amount validation accepts integer paise only, rejects zero/negative/non-INR/non-multiple UI rupee inputs, enforces cap, and keeps no-tip/dismiss out of ledger.
- UT-003: Tip state machine rejects transfer before verified capture, cross-tenant mutation, recipient change without correction event, production provider side effect while gated, and illegal refund/chargeback transitions.
- UT-004: Ledger math balances principal, provider fee test expense, refund, transfer, reversal, chargeback, goodwill, and adjustment entries per `tip_id`.
- UT-005: Idempotency same key/hash replays stored response; same key/different hash returns 409; provider idempotency key is stable by logical ID, not attempt number.
- UT-006: Consent ack rejects missing copy version, changed copy version, mismatched amount/order/rider/customer, and reused ack across orders.
- UT-007: Fraud thresholds block self-tip/shared phone/shared payment/shared device, hold velocity and amount anomalies, and hide raw fraud rationale.

### API and contract tests

- CT-001: OpenAPI schemas include every route, header, path/query/body field, response field, problem code, enum, and example from the API contract table.
- CT-002: Generated TypeScript/mobile clients compile against schemas and reject removed/renamed fields.
- CT-003: POST route contract tests verify `Idempotency-Key`, replay header, conflict response, and no mutation/provider call on validation failure.
- CT-004: Error envelope tests verify stable problem shape and no existence leak for cross-tenant object references.
- CT-005: Cursor pagination tests verify deterministic order and `limit` caps for customer, rider, and operator lists.

### Event and analytics tests

- EV-001: Each V2-051 event validates required common fields, event-specific payload, `event_version=1`, producer ownership, consumer registry, and privacy class.
- EV-002: Event PII tests fail if payload includes raw phone, email, address, payment method, provider payload, support free text, proof media, GPS, or fraud rationale.
- EV-003: Outbox retry tests prove at-least-once delivery, dedupe by `event_id`, 24-hour retry, and DLQ alert.
- EV-004: Product analytics tests verify allowed labels only, exact amount excluded from client amount-selected event, and funnel server create counts reconcile within 1 percent in seeded data.

### Integration and E2E tests

- IT-001: API + DB transaction + audit + outbox atomicity: forced audit failure and outbox failure roll back create/refund/correction/reconcile before provider side effect.
- IT-002: V2-012 sandbox fixtures project captured, failed, duplicate, out-of-order, refund, reversal, chargeback, and mismatch events.
- IT-003: Transfer worker retries retryable errors, blocks inactive/unknown payout profiles, and never dispatches production transfer without valid gate evidence.
- IT-004: Refund/reversal flow records case, reason, step-up, idempotency, approval state, finance outcome, provider references, ledger rows, and audit.
- IT-005: Settlement blocker prevents close when refund, chargeback, correction, DLQ, mismatch, or ledger imbalance is open.
- E2E-001: Disabled production create returns `rider_tip.production_gated` before provider call.
- E2E-002: Internal sandbox happy path covers eligibility, copy ack, create, provider capture, transfer, rider view, operator detail, analytics, and dashboards.
- E2E-003: Payment failure shows customer failed state, emits payment failed event, creates no rider payable entry, and allows no duplicate create without idempotency semantics.
- E2E-004: Flag rollback disables new entry points while preserving customer/rider/operator read, refund repair, audit, and reconciliation.

### Permission, notification, and support tests

- PERM-001: Customer, rider, operator, support, finance, platform admin, and system worker allow/deny matrix passes for every action.
- PERM-002: Missing capability, revoked membership, stale step-up, missing case, support self-approval, and tenant spoofing deny before mutation.
- NOTIF-001: Notification/deep-link matrix has deterministic assertions for disabled, eligible, payment pending, payment failed, captured, transfer pending, transferred, refund pending, refunded, chargeback, correction, stale app, offline app, and rollback states.
- SUP-001: Support runbook tests verify SLA queue creation, reason enum, finance escalation, approved customer macro code, and terminal case closure criteria.
- SUP-002: Finance export schema test validates exact column order, safe hashes, required `finance_outcome`, and no statutory-use flag before BD-002.

### Rollout, gate, fraud, and observability tests

- GATE-001: `production_gate_version` evidence rejects missing owner, missing approval doc hash, expired evidence, revoked evidence, missing rollback runbook, missing support runbook, missing dashboard, and missing audit event.
- GATE-002: Gate revocation immediately blocks create, emits `rider_tip.production_gate_changed.v1`, preserves support/reconciliation/refund visibility, and records audit.
- FRAUD-001: Self-tip and related-account rules block before provider handoff; velocity/amount rules create holds and block transfer after capture.
- OBS-001: Alert dry runs fire for mismatch, DLQ, unexpected live provider call, transfer lag, refund terminal failure, fraud spike, eligibility error rate, and support SLA breach.
- OBS-002: Dashboards populate required panels from metrics/events and fail if any panel source is missing.
- MIG-001: Migration tests are expand-only, create RLS policies and indexes, require no historical backfill, and can safe-disable without dropping tables.
- CONC-001: Concurrency tests cover duplicate creates, cap race, provider duplicate event, assignment correction racing transfer, refund racing settlement close, and rollback racing create.

## Rollout plan

1. Keep every V2-058 flag disabled.
2. Land schemas, RLS, audit, OpenAPI, generated clients, and event schemas after foundational specs are accepted.
3. Implement eligibility/read APIs returning disabled/gated states by default.
4. Implement customer/rider/operator UI states against seeded data under internal flags.
5. Run V2-012 sandbox provider fixtures after V2-012 is accepted.
6. Complete fraud, observability, runbook, and rollback drills in staging.
7. Create `rider_tip_production_gate_evidence` for `scaffold_internal` and `sandbox_provider`; these states must use sandbox provider credentials only.
8. Close BD-001, BD-002, and BD-003 with written evidence before `production_staff_candidate`.
9. Enable one internal staff cohort only after finance/legal/tax/labor/payment/support/SRE/fraud/retention approvals.
10. Monitor one full settlement cycle before any external production cohort.
11. Rollback disables new entry points while preserving audit, reconciliation, refund repair, support visibility, and finance exports for existing rows.

### Internal staff cohort criteria

- Cohort size: maximum 25 staff customers, 10 first-party riders, 1 production tenant, and 1 city/service area.
- Order scope: first-party delivered orders only, no COD, no 3PL, no pickup, no relay, no multi-rider, no customer web by default.
- Duration: 7 consecutive days and at least one full settlement cycle.
- Amount cap: 50000 paise per order unless BD-002 approves a lower production cap.
- Required preconditions: valid `production_gate_version`, named owners, approved support staffing, provider live-mode approval, V2-012 accepted, V2-052 retention class accepted, dashboards green, and rollback drill passed in the last 7 days.
- Exit criteria: 0 unresolved reconciliation mismatches, 0 DLQ items after replay, 0 audit/unsafe-field failures, 0 unexpected live-provider calls, 100 percent support cases within SLA, 100 percent finance exports with valid outcome, and all alert dry runs passing.
- Abort criteria: any P1 alert, any provider side effect outside gate, any ledger imbalance, any unsafe PII emission, any support SLA breach over 1 business day, any missing owner/approval, or fraud hold rate greater than 2x trailing internal baseline and at least 5 events/hour.

### Rollback runbook

1. Release DRI or SRE incident commander sets `rider_tipping.enabled=false`, customer/rider/operator create flags false, and transfer/refund dispatch flags false; support/read/reconciliation flags remain true.
2. Admin gate API appends `rider_tip_production_gate_evidence(gate_state=disabled, revoked_at, revocation_reason_code, rollback_authorized_by)` and emits `rider_tip.production_gate_changed.v1`.
3. Payments SRE confirms create returns `rider_tip.production_gate_revoked` or `rider_tip.production_gated` before provider call for production traffic.
4. Transfer/refund workers drain in-flight idempotent jobs only when no new provider side effect is created; otherwise move jobs to paused state with finance/SRE case.
5. Finance runs reconciliation for all captured/transferred/refund/chargeback rows and blocks settlement for mismatches.
6. Support receives incident macro and case list for affected customers/riders; no customer/rider copy may promise refund or payout without recorded finance outcome.
7. SRE validates dashboards: 0 new creates after rollback timestamp, no hidden support rows, no audit gaps, no outbox DLQ growth, and no live-provider calls after gate revocation.
8. Re-enable requires new `production_gate_version`; revoked evidence cannot be reused.

## Production enablement gates

Each gate must be represented by a `rider_tip_production_gate_evidence` row, linked V2-052 audit event, and hashed approval artifact. Production create must fail closed if any required gate is missing, expired, revoked, or not linked to the `production_gate_version` on the tip.

| Gate | Required approver owner | Evidence required | Revocation behavior |
|---|---|---|---|
| Finance/legal/tax/CA | Named finance, legal, tax/CA approvers from BD-001 | GST, TCS/TDS, invoice/receipt, credit-note, provider-fee, refund, chargeback, accounting export, rider reporting memo hash | Revocation disables create/refund/transfer settlement use and blocks finance export statutory use. |
| Labor/rider policy | Named labor/people and rider ops approvers | Optionality, base-pay separation, incentive exclusion, statement language, social-security/labor memo, clawback/adjustment policy hash | Revocation hides rider-facing production claims and blocks transfer dispatch. |
| Payment/provider | Named payments owner and provider approval | Future split/route-style rider tipping provider approval, credentials, webhook/reconciliation signoff, and finance/legal fund-flow approval. Phase 1 PhonePe PG checkout does not implement tipping. | Revocation disables provider handoff and transfer/refund dispatch. |
| Dependency contracts | Engineering owners for V2-012, V2-015, V2-028, V2-039, V2-040, V2-052 | Accepted dependency versions and compatibility test evidence | Revocation returns production-gated responses and pauses workers. |
| Support and finance operations | Named support owner and finance ops owner | Runbook hash, staffing roster, SLA acceptance, queue routing, finance export validation | Revocation disables customer create and requires case review for open rows. |
| Fraud/risk | Named fraud/risk owner | Rule version, thresholds, baseline, manual review process, dashboard hash | Revocation places new eligible creates into gated/disabled state. |
| SRE/release | Named SRE owner and release DRI | Rollback drill evidence, alert dry runs, dashboard links, on-call coverage, incident plan | Revocation triggers rollback runbook and incident audit. |
| Product/legal copy | Named product and legal copy approvers | Customer copy, rider copy, support macros, app-store/payment disclosure review, copy version ID | Revocation returns `rider_tip.copy_ack_required` or `copy_approval_missing`. |

## Acceptance criteria

- AC-001: Contract has one canonical scaffold-only `contract_status`, one blocked/gated `production_enablement_status`, and no duplicate ambiguous readiness metadata.
- AC-002: `ready=false` remains until production gates close.
- AC-003: All flags default false.
- AC-004: Production create attempts before gates fail before provider side effects.
- AC-005: v1 eligibility is post-delivery, first-party, one completed rider, accepted proof only.
- AC-006: COD, cash, 3PL, pre-checkout, in-flight, unassigned, relay, and multi-rider tips are denied.
- AC-007: Tip ledger uses integer paise and tenant-scoped immutable entries.
- AC-008: Tips do not alter checkout pricing, tax snapshots, invoices, promotions, GMV, rider assignment, base pay, incentives, or service promises.
- AC-009: Provider actions use V2-012 primitives and stable logical idempotency.
- AC-010: Refunds/corrections require case, reason, capability, step-up, idempotency, and audit.
- AC-011: UI surfaces show disabled/gated states and expose no customer/rider PII.
- AC-012: Observability, runbooks, tests, and rollback drills exist before any internal production staff cohort.
- AC-013: No production tip collection, payout, tax treatment, or compensation claim occurs without written approvals.
- AC-014: Source-of-truth table names the owner for tip state, provider money facts, tax/accounting facts, audit, analytics, and write paths.
- AC-015: Every route has field-level request/response schemas, examples, problem behavior, idempotency replay behavior, and idempotency conflict behavior.
- AC-016: Every V2-051 event has producer, consumer, payload, version, privacy class, delivery/retry semantics, and owner.
- AC-017: Notification/deep-link matrix covers customer, rider, operator/support, finance, stale app, offline app, failed payment, refund, transfer, chargeback, correction, gate revocation, and rollback states.
- AC-018: Production gate evidence defines owner fields, approval hashes, expiry, revocation, rollback authorization, and audit linkage; revoked evidence cannot be reused.
- AC-019: Support dispute runbook defines reason codes, SLAs, staffing queues, escalation, finance outcome requirements, and safe customer/rider copy boundaries.
- AC-020: Refund/reversal/chargeback policy defines outcomes before transfer, after transfer, after payout settlement, provider reversal failure, chargeback, and platform goodwill.
- AC-021: Fraud/abuse controls define self-tip blocks, related-account blocks, velocity/amount hold thresholds, fraud hold behavior, and hidden fraud rationale.
- AC-022: Analytics defines product funnel events, schemas, allowed labels, and PII classification for eligibility shown, CTA displayed, no-tip/dismiss, amount selected, copy acknowledged, payment handoff started, payment return, support dispute opened, rider view, and operator detail.
- AC-023: Monitoring defines dashboard panels, alert owners, threshold values, dry-run pass/fail criteria, and staff cohort exit/abort thresholds.
- AC-024: Deterministic tests cover API schemas, event schemas/PII, notification/deep-link matrix, gate evidence/revocation/rollback, support/finance exports, fraud thresholds, idempotency, and audit fail-closed behavior.
- AC-025: Any unresolved human decision is listed as a `BLOCKED DECISION` with owner, required decision, and engineering gate.

## Definition of done

- The spec preserves Post-Pilot classification, disabled-by-default flags, scaffold-only implementation status, and `ready=false`.
- API, event, analytics, audit, support, finance, rollout, rollback, monitoring, and deterministic test sections are self-contained enough for implementation agents to build the disabled scaffold.
- `BLOCKED DECISION` sections remain present until the named human approvals are actually recorded.
- Future implementation agents can build scaffold work without resolving tax/labor/payment approvals themselves.
- Production remains gated until all human approval and dependency gates are closed with evidence.
