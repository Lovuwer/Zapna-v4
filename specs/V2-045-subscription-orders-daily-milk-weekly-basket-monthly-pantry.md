spec_id: V2-045
title: Subscription Orders - Daily Milk, Weekly Basket, Monthly Pantry
contract_status: Ready for Deferred/Post-Pilot Implementation Only
production_enablement_status: Blocked
source_v2_spec: specs_v2/V2-045-subscription-orders-daily-milk-weekly-basket-monthly-pantry.md
worker_source: blocked_unblock_work/V2-045
generated_at: 2026-06-13

# V2-045 Resolved Spec: Subscription Orders - Daily Milk, Weekly Basket, Monthly Pantry

## Status

contract_status: Ready for Deferred/Post-Pilot Implementation

production_enablement_status: Blocked - production recurring payments and tenant rollout require payment/legal, support/ops, inventory capacity, upstream spec, and staging evidence gates.

MVP status remains deferred. Subscriptions are disabled by default in every environment and are not a pilot launch dependency unless founder/product explicitly promotes V2-045.

This spec is safe only for disabled, non-production implementation, contract tests, and staging drills that use fake dependencies. It is not production-ready while the `BLOCKED DECISION` gates remain open.

## Owner

Commerce platform owner, with required payment sign-off from finance/legal and operational sign-off from store operations before any production tenant enablement.

Named gate owners:

- Product/founder owner: promotion decision, plan-kind launch order, customer communication approval, and tenant enablement approval.
- Commerce platform owner: subscription domain model, APIs, state machines, jobs, and rollback evidence.
- Finance/legal/payment owner: recurring mandate legality, customer copy, threshold configuration, refund policy, provider certification, and RBI compliance data.
- Store operations owner: slot capacity allocation, pick-pack feasibility, normal checkout capacity protection, and support staffing.
- Support operations owner: case workflows, captured-money approvals, manual reconciliation, customer-contact scripts, and incident response.
- Data/analytics owner: product event taxonomy, dashboards, privacy review, and monitoring acceptance.

## Scope

V2-045 defines customer-facing recurring grocery order templates for:

- `daily_milk`
- `weekly_basket`
- `monthly_pantry`
- `custom_fixed_schedule`

A subscription is not an order. It is a recurring order-intent template that generates scheduled order cycles. Each generated cycle must enter the normal V2-003/V2-012/V2-028 order path: reserve slot capacity first, snapshot price/tax, reserve inventory at lock, charge only the final reserved payable amount, and reconcile through the canonical order/payment/refund/tax flow.

## Non-Goals

- Pilot MVP launch dependency.
- COD subscriptions.
- Live recurring payment provider implementation inside V2-045.
- Wallet-funded cycles, wallet debt recovery, loyalty credits, free trials, or subscription perks.
- Prompt/auto substitution before V2-059 readiness.
- ONDC recurring orders, 3PL recurring dispatch guarantees, gift subscriptions, B2B restocking, AI replenishment, or customer web.

## Implementation Boundary

Allowed behind disabled flags:

- Expand-only data model and RLS tests.
- Schedule grammar and deterministic `Asia/Kolkata` cycle computation.
- Pause, skip, edit, resume, cancel, and re-consent state machines.
- Cycle generation and idempotent jobs.
- Slot-capacity allocation contract calls against V2-028 fakes.
- Inventory reservation timing and failure handling against V2-003 fakes.
- Pricing/tax snapshot contract tests against V2-039/V2-040/V2-056 fakes.
- Failed-payment handling, past-due, and auto-pause state logic.
- Fake mandate setup and fake recurring charge adapters in local/CI/staging only.
- Operator/customer mocked UI contract tests after the owning UI shell exists.

Forbidden until production gates pass:

- Live customer subscription creation.
- Live mandate setup or recurring charge.
- COD.
- Wallet settlement.
- Prompt/auto-substitution.
- Live tenant generator.
- Production customer/operator rollout.

## Feature Flags

All flags default false.

| Flag | Purpose | Production rule |
|---|---|---|
| `subscriptions.enabled` | Master read/domain flag. | Off until product promotes and platform gates pass. |
| `subscriptions.customer_create_enabled` | Allows customer creation. | Off until payment/legal/support gates pass. |
| `subscriptions.generator_enabled` | Allows cycle generation. | Off for live tenants until capacity and rollback evidence pass. |
| `subscriptions.operator_manage_enabled` | Allows operator management surfaces. | Off until UI, capability, audit, and support gates pass. |
| `subscriptions.auto_substitution_enabled` | Allows substitution modes beyond remove-and-refund. | Off until V2-059 is accepted and category/legal gates pass. |
| `subscriptions.wallet_settlement_enabled` | Allows wallet settlement/perks/debt recovery. | Off until V2-044 is accepted and finance/legal approves. |
| `subscriptions.fake_payment_adapter_enabled` | Allows fake mandate and fake charge adapter for local/CI/staging. | Must fail closed in production. |
| `subscriptions.live_recurring_payments_enabled` | Allows live recurring mandate setup/charge through V2-012. | Off until RBI/provider/legal/payment gates pass. |

V2-048 owns flag evaluation, kill switches, audit, and rollout mechanics. V2-045 owns subscription-domain semantics for these flags.

## Source Of Truth And Data Model

V2-045 is the source of truth only for recurring order-intent templates, subscription cycle planning state, customer subscription consent artifacts, subscription notification proof, subscription job lineage, and subscription-domain reconciliation cases.

Canonical ownership remains outside V2-045 for these facts:

- V2-026 owns identity, sessions, device binding, OTP, and step-up tokens.
- V2-003 owns standard order saga state, active stock reservation behavior, replacement-reservation lineage, and fulfillment handoff.
- V2-004 owns the shared `idempotency_record` table and replay/dedupe semantics for HTTP mutations, jobs, event consumers, and saga starts. V2-045 may store only safe audit references to those records.
- V2-012 owns live mandate setup, recurring payment intents, provider webhook ledger, charge status, mandate cancellation, provider reconciliation, and payment refunds.
- V2-024 owns catalog, listing, inventory facts, and item eligibility facts consumed by V2-045.
- V2-028 owns delivery slot templates, delivery calendar, edit cutoffs, pick-start cutoffs, route/capacity allocation, and normal checkout capacity protection.
- V2-039/V2-040/V2-056 own pricing, promotion, tax, invoice, MRP, and frozen checkout snapshot policy.
- V2-038 owns in-flight cancellation and refund execution rules after an order/payment exists.
- V2-048 owns feature flag evaluation, kill-switch enforcement, and rollout audit.

Authoritative V2-045 tables:

| Table | Source-of-truth fields | Required constraints and indexes | Retention and privacy |
|---|---|---|---|
| `subscription_templates` | `subscription_id`, `tenant_id`, `customer_id`, `state`, `plan_kind`, `schedule_json`, `anchor_timezone`, `delivery_address_id`, `delivery_slot_template_id`, `partial_fulfillment_allowed`, `mandate_reference_id`, `accepted_max_amount_paise`, `consecutive_failed_cycles`, `version`, timestamps | Primary key `subscription_id`; indexed by `(tenant_id, customer_id, state)`, `(tenant_id, plan_kind, state)`; optimistic concurrency on `version`; state changes must append `subscription_audit_log` | Keep while account/order retention requires it; no raw payment credentials; address is referenced by ID, not duplicated |
| `subscription_items` | `subscription_item_id`, `subscription_id`, `listing_id`, `variant_id`, `quantity_milliunits`, `uom`, `allow_substitution`, `item_version`, timestamps | Unique active `(subscription_id, listing_id, variant_id)`; quantity integer greater than zero; listing eligibility checked through V2-024 at create/edit and per-cycle lock | No product search text copied except versioned display snapshot on generated cycle |
| `subscription_cycles` | `cycle_id`, `subscription_id`, `tenant_id`, `service_date`, `slot_template_id`, `state`, `schedule_version`, `generation_key`, `notice_id`, `capacity_reservation_id`, `inventory_reservation_id`, `payment_intent_id`, `order_id`, `refund_id`, `skip_reason`, `manual_reconciliation_case_id`, `retry_count`, `version`, timestamps | Unique `(subscription_id, service_date, slot_template_id)`; indexed by `(tenant_id, state, service_date)`, `(tenant_id, order_id)`, `(tenant_id, payment_intent_id)`; every transition requires expected current state and audit row | No address or card data; join keys only |
| `subscription_cycle_snapshots` | `cycle_snapshot_id`, `cycle_id`, `line_snapshot_json`, `pricing_snapshot_id`, `tax_snapshot_id`, `total_payable_paise`, `mrp_total_paise`, `discount_total_paise`, `fees_total_paise`, `snapshot_hash`, timestamps | Exactly one active final snapshot per locked cycle; paise integers only; fixed base-unit quantities only; payments consume this snapshot without recomputing totals | Contains item and money facts needed for tax/order audit; no raw PII |
| `subscription_consents` | `consent_id`, `subscription_id`, `cycle_id` nullable, `customer_id`, `consent_type`, `copy_version`, `copy_hash`, `accepted_amount_paise`, `accepted_schedule_hash`, `accepted_items_hash`, `channel`, `device_binding_id`, `step_up_proof_id`, `mandate_reference_id`, `accepted_at`, `expires_at`, `revoked_at` | Consent cannot activate a template unless copy version, hashes, actor, and proof are present; target-bound single-use step-up proof required where V2-026 classifies the action as protected | Retain proof and hashes; do not store OTP, card, UPI handle, or full device fingerprint |
| `subscription_notices` | `notice_id`, `subscription_id`, `cycle_id`, `notice_type`, `copy_version`, `copy_hash`, `channel`, `recipient_ref`, `due_at`, `sent_at`, `delivered_at`, `provider_message_id`, `delivery_status`, `fallback_status`, `failure_reason` | Pre-debit notice must be delivered or explicitly exempted by configured compliance rule before charge; missed proof skips the cycle without charge | Recipient references are tokenized; message body is copy-versioned, not stored as free text |
| `subscription_audit_log` | `audit_id`, `tenant_id`, `subscription_id`, `cycle_id`, `actor_type`, `actor_id`, `capability`, `action`, `from_state`, `to_state`, `expected_version`, `idempotency_record_ref_hash`, `request_hash`, `before_hash`, `after_hash`, `reason_code`, `support_case_id`, `created_at` | Append-only; every API mutation, job transition, replay, admin config write, support contact, approval, and rollback action writes one row before response/event publish; replay authority remains V2-004 `idempotency_record`, not this safe reference | No secrets or raw PII; access restricted to support/admin roles |
| `subscription_job_lineage` | `job_lineage_id`, `job_name`, `run_id`, `tenant_id`, `subscription_id`, `cycle_id`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `input_hash`, `lease_token`, `attempt`, `parent_job_lineage_id`, `started_at`, `finished_at`, `result_state`, `error_code`, `dlq_message_id` | Append-only attempt evidence only; replay/dedupe decisions depend on V2-004 `idempotency_record`, not this table; workers must load tenant/customer from DB rows, never from queue payload alone; `idempotency_record_ref_hash` is a non-authoritative safe reference | Operational retention follows platform job/audit policy |
| `subscription_reconciliation_cases` | `case_id`, `tenant_id`, `subscription_id`, `cycle_id`, `order_id`, `payment_intent_id`, `refund_id`, `reason_code`, `severity`, `status`, `owner_team`, `required_action`, `opened_at`, `closed_at`, `closure_evidence_ref` | Required for payment captured without committed order/refund, duplicate cycle, missing notice proof, reservation mismatch, or provider unknown outcome | Case notes may reference support ticket ID but must not include raw payment credentials |
| `subscription_config_versions` | `config_id`, `tenant_id`, `enabled_plan_kinds`, `plan_limits_json`, `capacity_bucket_refs`, `retry_policy_json`, `compliance_config_version`, `effective_from`, `effective_to`, `version`, `created_by`, `approved_by` | Admin writes require expected version, step-up, reason, rollback instructions, and dual approval when enabling live payments or increasing limits | Historical configs retained for replay and audit |

RLS and authorization rules:

- Every V2-045 row includes `tenant_id`; RLS denies all access when tenant context is missing or mismatched.
- Customer routes may read/write only rows where `customer_id` is the authenticated customer and tenant matches the session.
- Operator routes require tenant-scoped capabilities; responses must return the same 404 envelope for missing, unauthorized, and cross-tenant IDs to prevent existence leaks.
- Worker jobs derive `tenant_id`, `customer_id`, and current state by loading the authoritative DB row under a lease. Queue payload IDs are hints only.
- Admin/config routes require V2-026 step-up where available, capability checks, immutable audit, expected version, and rollback instructions.
- Analytics payloads may carry tenant, plan kind, state, reason code, amount bucket, and hashed stable IDs. They must not carry address text, phone, payment credentials, notice recipient, or raw support notes.

## Payment Policy

- V2-045 does not implement a payment provider.
- V2-012 owns live mandate setup, recurring charge intents, webhook ledger, mandate cancellation, refunds, provider reconciliation, and tenant mapping.
- COD is unsupported. Subscription APIs reject COD or cash collection requests.
- Fake payment adapters may be used only in non-production implementation and staging drills behind `subscriptions.fake_payment_adapter_enabled`.
- Live recurring payments require `subscriptions.live_recurring_payments_enabled` plus V2-012 acceptance, provider capability verification, finance/legal sign-off, and RBI-compliant customer copy.
- Current RBI rules must be treated as configurable compliance data, not hard-coded product constants.
- Grocery cycles are not assumed to qualify for the INR 1,00,000 AFA-free categories reserved for insurance premiums, mutual funds, and credit card bill payments.

Payment compliance configuration:

- Finance/legal/payment owns `payment_compliance_config` consumed by V2-045 through a versioned read-only contract. V2-045 stores only `compliance_config_version` and evaluated outcomes on cycles.
- Required fields are `effective_from`, `effective_to`, `provider_id`, `mandate_max_amount_paise`, `pre_debit_notice_min_hours`, `afa_threshold_paise`, `allowed_category_codes`, `copy_version`, `copy_hash`, `requires_additional_factor`, and `updated_by`.
- Config changes that increase allowable charge amount, shorten notice timing, or change copy require dual approval, step-up, audit row, rollback instructions, and staging test evidence.
- If no effective compliance config exists for tenant, provider, and service date, creation, re-consent, and payment charge fail closed with `COMPLIANCE_CONFIG_UNAVAILABLE`; generated cycles skip without charge.
- Tests must cover effective-date rollover, stale config rejection, grocery category non-exemption, config rollback, and audit proof.

## Subscription Template Rules

Every plan kind is disabled until a tenant `subscription_config_versions` row explicitly enables it. Missing config, expired config, unknown slot template, suspended listing, unavailable address, or unsupported payment method fails closed.

| Plan kind | Allowed schedule | Item eligibility | Required limits | Customer-visible failure outcome |
|---|---|---|---|---|
| `daily_milk` | `type=daily`, one or more `days_of_week` values, or tenant-defined daily delivery calendar | V2-024 listing has active subscription eligibility for `daily_milk`, fixed UOM, and no age-restricted/category-blocked flag | Tenant config defines max active templates per customer, max lines, max quantity per line, max cycle payable, and capacity bucket | 422 `PLAN_ITEM_NOT_ELIGIBLE`, 409 `SUBSCRIPTION_LIMIT_EXCEEDED`, or cycle skip reason `slot_or_stock_unavailable`; no charge |
| `weekly_basket` | `type=weekly`, exactly one `day_of_week` | V2-024 listing eligibility includes `weekly_basket`; perishable and fragile constraints come from catalog metadata | Same limit fields plus weekly slot capacity bucket | 422/409 for create/edit; generated cycle can skip for serviceability, capacity, stock, notice, or payment reason |
| `monthly_pantry` | `type=monthly`, `day_of_month` 1 through 28 only | V2-024 listing eligibility includes `monthly_pantry`; bulk-pack and weight limits come from catalog metadata | Same limit fields plus max total pack weight/volume if V2-028 exposes it | 422 `MONTHLY_DAY_UNSUPPORTED` for days 29-31; skipped cycle has no payment |
| `custom_fixed_schedule` | `type=custom_fixed`, explicit recurring rule allowed by tenant config | Every listing must be eligible for the configured plan alias and all dates must map to a serviceable V2-028 slot template | Tenant config must define allowed cadence, horizon days, max occurrences per month, and capacity bucket | 422 `CUSTOM_SCHEDULE_UNSUPPORTED` or `CUSTOM_SCHEDULE_OUT_OF_HORIZON`; no partial creation |

Common template rules:

- `items` must contain at least one active line and no more than tenant config `max_lines_per_template`.
- `quantity_milliunits` must be a positive integer and within V2-024/catalog min/max increments. Floating quantities are invalid.
- `accepted_max_amount_paise` must be greater than zero and not exceed the effective mandate/config maximum.
- Each create/edit validates current address serviceability, active slot template, item eligibility, quantity limits, payment readiness, and customer velocity controls before any state changes.
- Edits that change schedule, slot, address, items, quantity, accepted amount, partial-fulfillment preference, or payment method increment `version`, append audit, recompute next service date, and may require fresh consent or mandate update.
- If an edit cannot apply before the affected cycle cutoff, the API returns 409 `CUTOFF_PASSED` with the next editable service date. It must not silently apply to an in-flight cycle.
- Customer-facing errors use stable reason codes and a safe message: unavailable stock, unavailable slot, serviceability changed, payment action needed, notice not delivered, or support review required.

## Schedule Model

- Server computes schedules from `schedule_json`, `anchor_timezone`, `delivery_slot_template_id`, and tenant delivery calendar.
- `anchor_timezone` defaults to `Asia/Kolkata`.
- Clients cannot submit authoritative future cycle timestamps.
- Daily schedules use `days_of_week`, integers 0 through 6.
- Weekly schedules use one `day_of_week`.
- Monthly schedules use `day_of_month` 1 through 28. Days 29 through 31 are rejected.
- Every schedule binds to one active V2-028 slot template.
- The unique cycle guard is `(subscription_id, service_date, slot_template_id)`.
- Schedule recomputation records `computed_next_service_date`, `computed_at`, and `schedule_version`.

Schedule JSON schema:

| Schedule type | Required payload | Validation |
|---|---|---|
| `daily` | `{ "type": "daily", "days_of_week": [0..6] }` | Array length 1-7, sorted and de-duplicated by server, values 0-6 only |
| `weekly` | `{ "type": "weekly", "day_of_week": 0..6 }` | Exactly one day; service date must align to tenant delivery calendar |
| `monthly` | `{ "type": "monthly", "day_of_month": 1..28 }` | Days 29-31 rejected even in months that contain them |
| `custom_fixed` | `{ "type": "custom_fixed", "rrule": "...", "max_horizon_days": n }` | Allowed only when tenant config names the exact cadence; expanded occurrences must be deterministic and within configured horizon |

The server stores normalized `schedule_json`, `schedule_hash`, `schedule_version`, and `computed_next_service_date`. If tenant delivery calendar, slot template, or serviceability changes make the next service date invalid, the next cycle is not generated and the customer sees `schedule_needs_attention`.


## Cutoffs

- `generation_at` defaults to `slot_start_at - 48 hours`.
- `pre_transaction_notice_due_at` must be at least 24 hours before `debit_after_at`.
- `edit_cutoff_at` is the earlier of the V2-028 edit cutoff and `debit_after_at - 2 hours`.
- `lock_at` is after edit cutoff and early enough for inventory, payment, retry, and pick-start deadlines.
- `payment_retry_deadline_at` must be before the V2-028 pick-start cutoff.
- Skip, pause, item edits, quantity edits, address edits, slot edits, and schedule edits apply only before the affected cycle cutoff.
- Subscription cancellation is always accepted for future cycles. In-flight cycles follow V2-028/V2-038 cancellation rules.

## Cycle Flow

1. Active subscription reaches the generation window.
2. `subscription-cycle-generator` claims the deterministic V2-004 `idempotency_record` scope/key before creating one planned cycle.
3. Required pre-transaction notice is sent or verified.
4. Slot capacity is reserved from the subscription allocation bucket.
5. Cycle remains editable until cutoff.
6. Locker computes final line, price, MRP, fee, discount, tax, and quantity snapshot.
7. Re-consent or provider auth is requested when thresholds or mandate caps require it.
8. V2-003 creates/uses the standard order saga with `source_type=subscription_cycle`.
9. Inventory reservation is attempted only at lock, after final snapshot and before payment.
10. V2-012 charges the recurring mandate only after active capacity and inventory reservations exist.
11. Cycle stores the standard `order_id` and closes through normal fulfillment/reconciliation.

## Serviceability, Capacity, Inventory, And Routing

Serviceability:

- Create/edit validates `delivery_address_id` through the canonical address/geocode and serviceability contract. Cached projections are never source of truth.
- Every generated cycle rechecks serviceability at generation and again at lock using published zone version, route/ETA freshness, provider projection rules, and deterministic overlap/tie-break behavior from the canonical serviceability owner.
- If an address becomes unserviceable before lock, the cycle moves to `skipped_serviceability` without payment, releases any capacity hold, emits `cycle_skipped`, notifies the customer, and leaves the subscription active with `attention_required=true`.
- If the tenant delivery calendar or slot template is disabled for the service date, the cycle moves to `skipped_slot_unavailable` without payment and exposes the next valid service date if one exists.

Capacity and routing:

- V2-028 owns capacity and route feasibility. V2-045 can request only the subscription allocation bucket configured for the tenant and plan kind.
- Normal checkout capacity must not be starved. If subscription allocation is exhausted, V2-045 skips or delays the cycle according to tenant config; it must not borrow from normal checkout capacity unless V2-028 explicitly returns an approved overflow token.
- A cycle cannot enter payment flow until `capacity_reservation_id`, `capacity_expires_at`, and the V2-028 reservation proof are stored.
- Fulfillment outlet, route, picker workload, and dispatch handoff are not chosen by V2-045. They are populated only by the canonical order/slot lifecycle after the V2-003 order saga accepts the cycle.

Inventory:

- Cycle generation may emit demand forecast only; it must not decrement inventory or create a customer-visible stock promise.
- Inventory is checked at lock after final item and price snapshots, then reserved through V2-003 before payment.
- Unknown stock, stale stock, ERP timeout, missing reservation evidence, malformed response, or listing suspension is unavailable stock.
- If all lines fail reservation, the cycle moves to `skipped_inventory_unavailable`, no payment is attempted, capacity is released, and the customer receives a no-charge notice.
- Partial reservation can proceed only when the customer explicitly allowed partial fulfillment and the active substitution policy permits remove-and-refund or V2-059-approved substitution. Otherwise the cycle skips without charge.
- Reservation TTL must cover payment capture and order commit. Expiry after capture moves the cycle to `manual_reconciliation` and requires V2-003 replacement-reservation lineage or V2-038/V2-012 refund proof before closure.

## Inventory Rules

- Cycle generation may emit demand forecast only; it must not decrement inventory.
- Unknown stock, stale stock, ERP timeout, missing reservation evidence, or malformed stock response is unavailable stock.
- If all lines fail reservation, no payment is attempted.
- Partial reservation can proceed only if customer explicitly allowed partial fulfillment or V2-059 substitution policy allows it.
- Reservation TTL must cover payment capture and order commit. Expiry after capture requires V2-003 replacement-reservation lineage before fulfillment.

## Pricing, Tax, And Re-Consent

- Prices default to live price each cycle unless V2-039 approves a locked-price policy with expiry.
- Persisted money uses integer paise.
- Quantities use fixed base units such as `quantity_milliunits`; floats are forbidden.
- Final snapshot stores listing version, price version, promotion version, tax version, MRP source, pack size, UOM, quantity, fees, discounts, and total payable.
- Re-consent/auth is required when final payable exceeds mandate maximum, applicable AFA-free threshold, accepted amount, or configured increase thresholds.
- Default test thresholds remain 10 percent total-cycle increase and 5 percent per-line increase, but production thresholds require finance/legal approval.
- If re-consent/auth is not completed before the retry deadline, the cycle is skipped without charge.

## Consent, Notices, Re-Consent, And Customer Recovery

Consent artifacts:

- Creation consent records the customer, tenant, plan kind, normalized schedule hash, item hash, accepted maximum amount, payment mandate reference, cancellation policy copy version, and timestamp.
- Re-consent records the cycle, changed amount or item/schedule reason, prior accepted hash, new accepted hash, copy version, step-up proof when required, and expiry time.
- Consent copy is referenced by immutable `copy_version` and `copy_hash`. The request must include the version shown to the customer, and the server must reject stale copy with 409 `CONSENT_COPY_STALE`.
- Consent is invalid if actor, copy hash, target subscription/cycle, schedule hash, amount, and proof cannot be verified from DB rows and provider/audit proof.

Notification rules:

| Notice | Producer | Required timing | Success proof | Failure behavior |
|---|---|---|---|---|
| `mandate_consent_started/completed/failed` | Customer API and V2-012 handoff | During creation or payment method update | Consent row and provider mandate reference or failure code | Template stays `pending_mandate`; no cycle generation |
| `pre_debit_notice_sent/delivered/missed` | `subscription-predebit-notifier` | At least `pre_debit_notice_min_hours` before `debit_after_at` | `subscription_notices.delivered_at` or accepted provider proof | Cycle moves to `skipped_notice_failed`; no charge |
| `reconsent_required/viewed/completed/expired` | Locker and customer re-consent API | Before `payment_retry_deadline_at` | Consent row bound to cycle and new amount/hash | Cycle moves to `skipped_reconsent_expired`; no charge |
| `subscription_changed` | Mutating customer/admin API | Immediately after accepted edit, pause, resume, skip, or cancel | Audit row and notification enqueue proof | If enqueue fails, mutation still stands but support alert opens after retry exhaustion |
| `payment_failed_retry_scheduled` | V2-012 event consumer and payment retry job | After retryable payment failure | Provider failure code, next retry time, and notice enqueue proof | Retry before deadline or skip without charge |
| `refund_or_reconciliation_opened` | Reconciler/support workflow | Within incident SLA after captured-money mismatch | Case row, customer contact requirement, and owner | Cycle stays `manual_reconciliation` until refund/order proof exists |

Notification channels are tenant-configured but must include at least one customer-reachable channel before live creation. Provider message IDs, tokenized recipient references, delivery status, retry attempts, and fallback attempts are stored in `subscription_notices`.

Customer recovery UX contract:

- A skipped cycle must show the customer the reason, no-charge status, affected service date, next scheduled service date if known, and available action: edit, retry payment, change address/slot, resume, pause, or cancel.
- `past_due`, `mandate_cancelled`, and `attention_required` states must not hide cancellation or history access.
- Support-contact messages for captured-money cases must include case ID and expected next update time, not internal provider diagnostics.

## Failed Payment Handling

- Retry ladder defaults to initial attempt plus two 24-hour retries, bounded by `payment_retry_deadline_at`.
- Tenant config may reduce retries but cannot retry after picking would become operationally unsafe.
- Failed payment releases reservations unless V2-003 explicitly extends an active reservation for a safe retry window.
- One failed cycle does not cancel the subscription.
- Three consecutive failed cycles move the subscription to `past_due`.
- Seven days in `past_due` auto-pauses the subscription.
- Resume from `past_due` requires restored mandate/payment method and provider-supported verification.
- No wallet debt recovery is performed.

Provider failure mapping and refund rules:

| Condition | Cycle state | Customer charge | Required action |
|---|---|---|---|
| Provider returns `auth_required` or amount exceeds accepted mandate | `reconsent_required` or `payment_auth_required` | No charge until proof is complete | Send re-consent/auth notice; skip if deadline expires |
| Provider returns retryable insufficient funds or network failure before known capture | `payment_failed_retryable` | No confirmed charge | Retry within ladder; release/extend reservations only through V2-003 proof |
| Provider outcome is unknown after charge request timeout | `manual_reconciliation` | Treat as potentially charged | Stop duplicate attempts; open case; reconcile V2-012 ledger/webhooks before retry/refund |
| Provider confirms capture but V2-003 order commit fails | `refund_required` then `manual_reconciliation` until proof | Captured | Open refund through V2-038/V2-012, notify customer, close only with refund or fulfilled-order proof |
| Capture succeeds and later line cannot be fulfilled | Standard order adjustment/refund path | Captured for original total | Use canonical order adjustment, invoice/tax, and refund events; V2-045 stores references only |
| Mandate revoked/cancelled by provider or customer | `mandate_cancelled` for template; affected cycles skip before charge | No future charge | Stop generator/payment for template; allow reactivation only through fresh mandate |
| Duplicate webhook or duplicate charge event | No state regression | No duplicate order/refund | Idempotently link to existing `payment_intent_id`; audit duplicate and alert if amount differs |

Every payment handoff must include `tenant_id`, `subscription_id`, `cycle_id`, `order_source_type=subscription_cycle`, `cycle_snapshot_id`, `total_payable_paise`, `currency`, `mandate_reference_id`, `compliance_config_version`, `idempotency_record_ref_hash`, and `audit_id`. Payments consume the stored cycle snapshot and must not recompute amount, tax, discount, or fees. Any payment-provider idempotency value generated downstream by V2-012 is provider metadata for that provider call, not V2-045 HTTP replay authority.

Refund/reconciliation join keys are `tenant_id`, `cycle_id`, `order_id`, `payment_intent_id`, `refund_id`, `provider_reference_id`, and `audit_id`. If any required join key is missing after capture, the cycle must enter `manual_reconciliation` and cannot close as reconciled.

## State Machines

Subscription states:

- `draft`
- `pending_mandate`
- `active`
- `paused`
- `past_due`
- `mandate_cancelled`
- `cancelled`
- `expired`

Cycle states:

- `planned`
- `notice_pending`
- `editable`
- `locked`
- `reconsent_required`
- `capacity_reserved`
- `stock_review`
- `inventory_reserved`
- `payment_pending`
- `payment_auth_required`
- `payment_failed_retryable`
- `payment_captured`
- `order_committed`
- `in_fulfillment`
- `refund_required`
- `manual_reconciliation`
- `closed_reconciled`
- skipped terminal states for customer, slot, inventory, payment, re-consent, and cancellation reasons.

Forbidden transitions:

- `pending_mandate -> active` without V2-012 mandate confirmation or fake non-production mandate confirmation.
- `capacity_reserved -> payment_pending` without inventory reservation.
- `stock_review -> payment_pending`.
- Any skipped state -> `payment_captured`.
- `payment_captured -> closed_reconciled` without order or refund reconciliation.

Allowed subscription transitions:

| From | To | Actor/producer | Required proof |
|---|---|---|---|
| `draft` | `pending_mandate` | Customer create API | Valid template, consent copy, idempotency key, audit row |
| `pending_mandate` | `active` | V2-012 mandate confirmation or fake non-production adapter | Mandate reference, compliance config version, consent row |
| `pending_mandate` | `cancelled` | Customer or support | Audit reason; no generated active cycles |
| `active` | `paused` | Customer, operator, auto-pause sweeper | Reason, expected version, future-cycle cutoff handling |
| `active` | `past_due` | Payment failure policy | Consecutive failed cycle count and payment failure proof |
| `active` | `mandate_cancelled` | V2-012 mandate event | Provider mandate status and audit row |
| `active` | `cancelled` | Customer or approved support workflow | Future cycles canceled; in-flight cycles follow V2-028/V2-038 |
| `paused` | `active` | Customer/operator resume | Serviceability, slot, payment readiness, consent freshness |
| `past_due` | `active` | Customer resume after payment restoration | Mandate/payment verification and audit row |
| `past_due` | `paused` | Auto-pause sweeper | Seven-day past-due evidence |
| `mandate_cancelled` | `pending_mandate` | Customer payment update | Fresh mandate consent |
| Any non-terminal | `expired` | Expiry sweeper | End-date or tenant config expiry evidence |

Allowed cycle transitions:

| From | To | Producer | Required proof |
|---|---|---|---|
| none | `planned` | `subscription-cycle-generator` | Unique generation key and schedule version |
| `planned` | `notice_pending` | Generator/notifier | Notice due time and copy version |
| `notice_pending` | `capacity_reserved` | Capacity reserver | Delivered/exempt notice proof and V2-028 capacity reservation |
| `notice_pending` | `skipped_notice_failed` | Notifier | Missed or failed notice proof |
| `capacity_reserved` | `editable` | Capacity reserver | Capacity reservation still active |
| `editable` | `locked` | Locker | Cutoff reached and final snapshot hash |
| `locked` | `reconsent_required` | Locker | Threshold/cap rule requiring customer action |
| `reconsent_required` | `locked` | Customer re-consent API | Fresh consent row before deadline |
| `locked` | `stock_review` | Inventory reserver | Final snapshot and serviceability proof |
| `stock_review` | `inventory_reserved` | V2-003 reservation response | Active reservation ID and TTL |
| `stock_review` | `skipped_inventory_unavailable` | Inventory reserver | Unavailable stock reason; no payment attempt |
| `inventory_reserved` | `payment_pending` | Payment charger | Payment handoff payload and audit row |
| `payment_pending` | `payment_auth_required` | V2-012 response | Auth-required/re-consent code |
| `payment_pending` | `payment_failed_retryable` | V2-012 response | Retryable failure and next retry time |
| `payment_pending` | `payment_captured` | V2-012 ledger/webhook | Capture proof and amount matches snapshot |
| `payment_captured` | `order_committed` | V2-003 order saga | `order_id` and source type proof |
| `order_committed` | `in_fulfillment` | V2-003/V2-028 order flow | Fulfillment state proof |
| `payment_captured` or `order_committed` | `refund_required` | Reconciler/order flow | No fulfillable order or adjustment/refund requirement |
| Any non-terminal with mismatch | `manual_reconciliation` | Reconciler/support | Case row and owner assignment |
| `in_fulfillment`, `refund_required`, or `manual_reconciliation` | `closed_reconciled` | Reconciler | Order completion, refund completion, or approved no-action evidence |

Skip, pause, resume, cancel, and edit rules:

- Skip applies to one service date or the next generated cycle before cutoff. It creates an audit row, emits `cycle_skipped`, releases capacity if held, and never cancels the template.
- Pause suppresses future cycle generation after the effective date. Already locked or paid cycles follow cycle/order cancellation rules.
- Resume recomputes next service date from the resume timestamp and tenant delivery calendar; it must not backfill missed cycles unless an explicit admin replay workflow creates a reviewed cycle.
- Customer cancellation is always allowed for future cycles and must preserve read-only history, refund status, and notices. It cannot delete rows.
- Operator cancellation with captured money creates `cancel_request_pending_approval`; a second approver must approve or reject before refund/order action. Self-approval is forbidden.
- Address, slot, schedule, item, quantity, partial-fulfillment, and payment edits require expected version and cutoff validation. Failed edits leave state unchanged and emit no state-change event.

## API Contract

Common API rules:

- All routes use V2-004 error envelopes and tenant-scoped auth context.
- Mutating routes require `Idempotency-Key` header and create/load the shared V2-004 `idempotency_record` `(tenant_id, scope, key)`. Reusing the same key with the same request hash returns the original response. Reusing it with a different request hash returns 409 `IDEMPOTENCY_CONFLICT`.
- `X-Request-ID` is optional/generated for correlation only. It is never accepted as an idempotency key and does not participate in replay/dedupe.
- Mutating routes against existing resources require `If-Match: W/"<version>"` or `expected_version` in the body. Version mismatch returns 409 `EXPECTED_VERSION_CONFLICT` with current safe state and no mutation.
- Disabled flags return 403 `FEATURE_DISABLED` for authenticated users and do not leak whether a subscription ID exists.
- Customer routes cannot accept `tenant_id`, `customer_id`, cycle timestamps, price totals, tax totals, inventory reservation IDs, payment status, or order IDs from the client.
- Responses include `subscription_id`, `state`, `plan_kind`, normalized schedule, next service date, safe item display fields, payment action status, attention flags, `version`, and links for allowed actions.

Customer route contract:

| Route | Request schema | Response and status | Errors |
|---|---|---|---|
| `POST /v1/customer/subscriptions` | `plan_kind`, `schedule_json`, `delivery_address_id`, `delivery_slot_template_id`, `items[] { listing_id, variant_id, quantity_milliunits, allow_substitution }`, `partial_fulfillment_allowed`, `payment_method_ref`, `accepted_max_amount_paise`, `consent_copy_version` | 201 `SubscriptionResponse`; initial state `pending_mandate` unless fake/non-production mandate confirms synchronously | 400 malformed, 401/403 auth, 409 idempotency/limit, 422 invalid plan/item/schedule/address/slot/payment/consent |
| `GET /v1/customer/subscriptions` | Query `state`, `plan_kind`, `attention_required`, `page_size` max 50, `page_token` | 200 `SubscriptionListResponse { data[], next_page_token }` sorted by `updated_at desc, subscription_id desc` | 400 invalid filter/token |
| `GET /v1/customer/subscriptions/{subscription_id}` | Path ID only | 200 `SubscriptionResponse` with current cycles limited to safe customer fields | 404 for missing/unauthorized/cross-tenant |
| `PATCH /v1/customer/subscriptions/{subscription_id}` | Optional `schedule_json`, `delivery_address_id`, `delivery_slot_template_id`, `partial_fulfillment_allowed`, `accepted_max_amount_paise`, `consent_copy_version`, `expected_version`, `apply_from_service_date` | 200 updated `SubscriptionResponse`; may return `reconsent_required=true` | 409 cutoff/version; 422 invalid config/serviceability/consent |
| `PUT /v1/customer/subscriptions/{subscription_id}/items` | `items[]`, `consent_copy_version`, `expected_version`, `apply_from_service_date` | 200 updated `SubscriptionResponse` and item hash | 409 cutoff/version; 422 ineligible item/quantity |
| `POST /v1/customer/subscriptions/{subscription_id}/skip-next` | `service_date` optional, `reason_code`, `expected_version` | 200 with skipped cycle or pending skip marker | 409 cutoff/version/no eligible future cycle |
| `POST /v1/customer/subscriptions/{subscription_id}/pause` | `effective_from_service_date`, `reason_code`, `expected_version` | 200 state `paused` or scheduled pause marker | 409 cutoff/version |
| `POST /v1/customer/subscriptions/{subscription_id}/resume` | `expected_version`, optional `consent_copy_version` when needed | 200 state `active` or `pending_mandate` | 409 version; 422 serviceability/payment/consent |
| `POST /v1/customer/subscriptions/{subscription_id}/cancel` | `reason_code`, `expected_version`, optional `cancel_future_only=true` | 200 state `cancelled` for future cycles; in-flight cycle action summary included | 409 version; in-flight errors surface V2-028/V2-038 reason |
| `POST /v1/customer/subscription-cycles/{cycle_id}/reconsent` | `accepted_amount_paise`, `consent_copy_version`, `expected_cycle_version`, `step_up_token` when required | 200 updated cycle state or 202 if provider auth is pending | 409 deadline/version; 422 stale copy/amount mismatch |

Operator/admin route contract:

| Route | Capability | Request schema | Response and status |
|---|---|---|---|
| `GET /v1/operator/subscriptions` | `subscription.read` | Filters `state`, `plan_kind`, `customer_ref`, `attention_required`, `from_service_date`, `to_service_date`, `page_size`, `page_token` | 200 paged safe operator view; no raw payment/address details |
| `GET /v1/operator/subscriptions/{subscription_id}` | `subscription.read` | Path ID | 200 operator view with audit, cycles, notices, cases, and reconciliation refs |
| `POST /v1/operator/subscriptions/{subscription_id}/pause` | `subscription.manage` | `reason_code`, `support_case_id`, `expected_version` | 200 paused; audit required |
| `POST /v1/operator/subscriptions/{subscription_id}/resume` | `subscription.manage` | `reason_code`, `support_case_id`, `expected_version` | 200 active/pending; validation summary |
| `POST /v1/operator/subscriptions/{subscription_id}/cancel-request` | `subscription.manage` | `reason_code`, `support_case_id`, `captured_money_policy`, `expected_version` | 202 `cancel_request_id`; state `cancel_request_pending_approval` when captured money exists |
| `POST /v1/operator/subscription-cancel-requests/{cancel_request_id}/approve` | `subscription.refund.approve` | `approval_decision`, `refund_policy`, `support_case_id`, `expected_request_version` | 200 approved/rejected; self-approval forbidden |
| `GET /v1/operator/subscription-cycles/review` | `subscription.read` | Filters `state`, `reason_code`, `case_status`, `service_date`, `page_size`, `page_token` | 200 paged review queue |
| `POST /v1/operator/subscription-cycles/{cycle_id}/reconcile` | `subscription.reconcile` | `decision`, `evidence_ref`, `support_case_id`, `expected_cycle_version` | 200 closed/requeued; captured-money decisions require approver |
| `GET /v1/admin/subscription-config` | `subscription.config.read` | `tenant_id` from auth, optional `effective_at` | 200 current/effective config version |
| `PATCH /v1/admin/subscription-config` | `subscription.config.write` plus step-up | Config patch, `expected_version`, `reason_code`, `rollback_plan`, `approval_ref` when required | 200 new config version or 202 pending approval |
| `POST /v1/admin/subscription-jobs/replay` | `subscription.job.replay` | `job_name`, `subscription_id` or `cycle_id`, `source_lineage_id`, `support_case_id`, `reason_code`, `dry_run` | 202 replay lineage row; dry-run returns planned transitions only |

Error matrix:

| Code | HTTP | Meaning | Mutation behavior |
|---|---:|---|---|
| `FEATURE_DISABLED` | 403 | Required subscription flag is off | No mutation, audit denied action for admin/operator only |
| `IDEMPOTENCY_CONFLICT` | 409 | Same key, different request hash | No mutation |
| `EXPECTED_VERSION_CONFLICT` | 409 | Resource version changed | No mutation |
| `CUTOFF_PASSED` | 409 | Requested change cannot affect in-flight cycle | No mutation unless request explicitly applies to future date |
| `PLAN_ITEM_NOT_ELIGIBLE` | 422 | Catalog/listing not allowed for plan kind | No mutation |
| `SERVICEABILITY_UNAVAILABLE` | 422/409 | Address/slot no longer serviceable | No mutation for edit; generated cycle skips |
| `COMPLIANCE_CONFIG_UNAVAILABLE` | 422/503 | No effective payment compliance config | No charge; cycle skips or API fails closed |
| `NOTICE_PROOF_MISSING` | 409 | Pre-debit notice not delivered/exempted | No payment handoff |
| `PAYMENT_OUTCOME_UNKNOWN` | 202/409 | Provider outcome requires reconciliation | No duplicate charge; case opened |
| `APPROVAL_REQUIRED` | 202 | Captured-money action needs second approver | Request pending, no refund/order mutation |

`SubscriptionResponse` fields: `subscription_id`, `state`, `plan_kind`, `schedule_json`, `schedule_version`, `delivery_address_ref`, `delivery_slot_template_id`, `items[]`, `partial_fulfillment_allowed`, `accepted_max_amount_paise`, `payment_action_status`, `attention_required`, `next_service_date`, `active_cycle_summary`, `allowed_actions[]`, `version`, `created_at`, `updated_at`.

`CycleResponse` fields: `cycle_id`, `subscription_id`, `service_date`, `slot_template_id`, `state`, `skip_reason`, `notice_status`, `capacity_status`, `inventory_status`, `payment_status`, `order_id`, `refund_id`, `manual_reconciliation_case_id`, `total_payable_paise`, `currency`, `version`.

## Jobs

| Job | Purpose |
|---|---|
| `subscription-cycle-generator` | Creates planned cycles inside generation window. |
| `subscription-predebit-notifier` | Sends/verifies required notice before debit. |
| `subscription-cycle-locker` | Computes final snapshot and checks re-consent/auth requirement. |
| `subscription-capacity-reserver` | Reserves subscription slot allocation through V2-028. |
| `subscription-inventory-reserver` | Reserves inventory through V2-003 after lock. |
| `subscription-payment-charger` | Calls V2-012 live or fake adapter depending on environment and flags. |
| `subscription-payment-retry` | Retries before deadline and skips after exhaustion. |
| `subscription-auto-pause-sweeper` | Auto-pauses stale past-due subscriptions. |
| `subscription-reconciler` | Compares cycles, orders, payments, holds, reservations, audit events, and terminal states. |
| `subscription-mandate-sync` | Applies V2-012 mandate events. |

Job execution requirements:

- Every job claims/loads a shared V2-004 `idempotency_record` using `(tenant_id, scope, key)` before mutation. `subscription_job_lineage` records `job_name`, `run_id`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `lease_token`, attempt count, input hash, result state, and error code as append-only attempt evidence.
- Jobs must acquire a DB lease before mutation and re-read current state under tenant RLS. Queue payloads cannot authorize work.
- Job retries and replays are deduplicated by V2-004 `idempotency_record`, not by `subscription_job_lineage`, and must not duplicate cycles, notices, reservations, payments, orders, refunds, or analytics events.
- Lineage rows may be appended per attempt/replay and may link to `parent_job_lineage_id`; they are not authoritative replay guards.
- DLQ entries require `dlq_message_id`, owning team, support runbook link/ref, replay eligibility, and alert severity.

Domain event base schema:

`event_id`, `event_name`, `event_version`, `occurred_at`, `producer`, `tenant_id`, `subscription_id`, `cycle_id` nullable, `aggregate_version`, `idempotency_record_ref_hash`, `actor_type`, `reason_code`, `payload`, `privacy_class`, `audit_id`.

Events are emitted only after the database transaction commits. Consumers must de-duplicate by `event_id` and reject stale aggregate versions; any idempotency record reference in the event is safe audit correlation only. Failed publishes retry through the platform event outbox; events that cannot publish open a support case if they affect payment, notice, refund, or reconciliation.

| Event | Producer | Consumers | Required payload | Error and privacy behavior |
|---|---|---|---|---|
| `subscription.created` | Customer API | Analytics, notification, operator view | `plan_kind`, `state`, `schedule_hash`, `item_count`, `accepted_amount_bucket`, `consent_id` | No address/payment PII; publish failure leaves audit and outbox retry |
| `subscription.updated` | Customer/operator/admin API | Analytics, notification, scheduler | Changed field names, `old_state`, `new_state`, `requires_reconsent` | No raw item names beyond safe catalog refs |
| `subscription.paused` / `subscription.resumed` / `subscription.cancelled` | Mutating API or sweeper | Analytics, scheduler, support | Effective date, reason code, actor type, affected future cycles count | Cancellation notification retry opens support alert after exhaustion |
| `cycle.generated` | Generator | Analytics, capacity reserver, operator view | Service date, slot template, schedule version, generation key | Duplicate generation is P0 |
| `cycle.skipped` | Any cycle worker/API | Analytics, notification, scheduler | Skip reason, service date, no-charge boolean, next service date | Must not expose internal provider diagnostics |
| `capacity.reserved` / `capacity.failed` | Capacity reserver | Analytics, locker, operator view | Reservation ID/status, slot template, expires at or failure reason | Capacity IDs are internal refs only |
| `inventory.reserved` / `inventory.failed` | Inventory reserver | Analytics, payment charger, notification | Reservation ID/status, line failure reason counts, expires at | No raw supplier/ERP details to customer events |
| `payment.attempted` / `payment.failed` / `payment.captured` | Payment charger/V2-012 consumer | Analytics, reconciler, support | Payment intent ID, amount, currency, provider status class, retry deadline | No card/UPI/payment credentials; unknown outcome opens case |
| `reconsent.required` / `reconsent.completed` / `reconsent.expired` | Locker/re-consent API | Analytics, notification, payment charger | Cycle ID, old/new amount bucket, copy version, deadline | No payment attempt after expiry |
| `order.committed` | V2-003 consumer | Analytics, reconciler, operator view | Order ID, source type, cycle snapshot ID | Must match cycle total or open reconciliation |
| `refund.required` | Reconciler/order flow | Support, analytics, V2-038/V2-012 | Refund reason, order/payment refs, amount | Captured-money cases require customer-contact workflow |
| `manual_reconciliation.opened` / `manual_reconciliation.closed` | Reconciler/support | Support, analytics, dashboards | Case ID, reason, severity, closure evidence ref | Case notes stay out of analytics payload |

## Permissions

- Customer can create, view, edit, skip, pause, resume, cancel, and re-consent only for own subscriptions.
- Operator with `subscription.read` can view tenant subscriptions.
- Operator with `subscription.manage` can pause/resume with reason.
- Operator cancel/refund requires initiator plus approver when captured money is involved.
- Admin/config writes require `subscription.config.write`, expected version, step-up, audit reason, and rollback instructions.
- Platform replay requires `subscription.job.replay`, support case, reason, V2-004 `idempotency_record` scope/key, and immutable audit.
- Workers derive tenant from trusted rows, never queue payload alone.

Protected actions requiring target-bound step-up where V2-026 supports it: creating or changing live mandate, raising `accepted_max_amount_paise`, changing payment method, enabling live recurring payments, increasing tenant plan/capacity limits, approving captured-money cancellation/refund, replaying payment-related jobs, and exporting support/audit data.

## Audit Logs

Audit is append-only and required for:

- Every customer mutation: create, edit, item update, skip, pause, resume, cancel, re-consent, payment method update.
- Every operator/admin mutation: pause, resume, cancel request, approval/rejection, config write, replay, reconciliation decision, customer-contact marker.
- Every job state transition and every failed transition attempt that would have changed subscription, cycle, capacity, inventory, payment, order, refund, notice, or reconciliation state.
- Every payment handoff, provider callback consumption, unknown outcome, refund-required decision, and closure of captured-money cases.
- Every kill-switch change, rollout gate approval, rollback action, and production enablement evidence attachment.

Audit rows must include actor type, actor ID or job run ID, capability, request hash, idempotency key, expected version, before/after hashes, reason code, support case ID when applicable, and linked event ID. Audit logs must not contain raw payment credentials, OTPs, notification body free text, full address text, or customer-contact notes beyond ticket references.

## Support And Admin Workflows

Required operator surfaces:

- Subscription detail view: template state, plan kind, next service date, items, version, attention flags, recent notices, cycles, payment/action status, audit timeline, and allowed actions.
- Cycle review queue: filters for `manual_reconciliation`, `refund_required`, `skipped_notice_failed`, `skipped_inventory_unavailable`, `payment_failed_retryable`, `payment_outcome_unknown`, and stale DLQ lineage.
- Reconciliation case view: join keys, reason code, current owner, required action, customer-contact requirement, related order/payment/refund refs, replay eligibility, and closure evidence.
- Config version view: effective plan kinds, capacity buckets, retry policy, compliance config version, approvals, rollback plan, and audit history.

Support runbooks:

| Workflow | Required steps | Closure evidence |
|---|---|---|
| Captured money, no order | Open `subscription_reconciliation_cases`; verify V2-012 ledger and V2-003 order state; choose fulfill, refund, or hold pending provider proof; contact customer if SLA breached | Order committed, refund ID, or approved no-action evidence plus customer-contact marker |
| Unknown provider outcome | Stop duplicate charge attempts; wait for or fetch provider/V2-012 status; reconcile by payment intent and provider ref | Ledger proof and final cycle state |
| Cancel with captured money | Operator creates cancel request; second approver chooses refund/order adjustment policy; customer is notified | Approval row, refund/order action ref, audit row |
| Job replay | Dry-run first unless P0 incident owner waives; replay uses new lineage linked to original; replay cannot bypass state transition guards | Replay lineage, before/after state diff, emitted events |
| DLQ handling | Assign owner; classify retryable/permanent; dry-run replay or close with reason | DLQ ID, decision, and linked incident/case |
| Rollback | Disable creation/generation/payment flags as needed; keep management/history/refund access; run reconciler; attach report to incident | Flag audit, reconciliation report, open customer/refund cases list |

Support must never mutate DB rows directly. All support actions use the approved APIs, expected versions, idempotency keys, support case IDs, and immutable audit.

## Fraud And Abuse Controls

Fraud controls are required before live customer creation:

- Creation velocity: per customer, device binding, payment method ref, address ref, and tenant. Exceeding limits returns 429/409 with no partial template.
- Active template caps: tenant config controls active templates per customer and plan kind. Missing cap means creation disabled.
- Capacity hoarding: generated cycles reserve only from subscription allocation; repeated skip/cancel after capacity hold can trigger `subscription_abuse_review` and temporary creation/pause restrictions.
- Inventory hoarding: generation never reserves stock; lock-time reservation TTL is bounded and released on failed payment, skip, cancellation, or expired retry.
- Payment retry abuse: retry ladder is capped; unknown outcome blocks duplicate charges; repeated failures move to `past_due` and then auto-pause.
- Pause/resume churn: excessive changes inside a configured window require cooldown or support review before affecting near-term cycles.
- Mandate misuse: changed amount, schedule, items, payment method, or compliance config can require re-consent/auth. Mandate revocation stops future charges.
- Operator misuse: captured-money actions require initiator plus approver, self-approval is forbidden, and high-risk admin actions require step-up and audit review.
- Bot/fake account controls consume V2-026 identity/device risk signals when available and fail closed for protected payment actions when proof is unavailable.

Fraud events and review queues must use reason codes and safe refs only; they must not expose raw payment credentials or address text.

## Product Analytics

Analytics events use the domain event base schema plus event-specific properties. Data/analytics owns schema review, dashboard definitions, PII checks, and event QA.

Customer funnel events:

| Event | Producer | Required properties | Privacy |
|---|---|---|---|
| `subscription_create_started` | Customer UI/API boundary | `tenant_id`, `plan_kind`, `source_surface`, `item_count_bucket` | No item names or address |
| `subscription_created` | Customer API | `plan_kind`, `state`, `schedule_type`, `item_count`, `accepted_amount_bucket` | Hash IDs only |
| `subscription_create_failed` | Customer API | `plan_kind`, `failure_code`, `stage` | No raw validation payload |
| `subscription_edited` | Customer API | Changed field categories, `requires_reconsent`, `apply_from_service_date` | No raw address/item text |
| `subscription_paused` / `subscription_resumed` / `subscription_skipped` / `subscription_cancelled` | Customer/operator API or sweeper | Reason code, actor type, effective service date bucket | No support notes |

Consent and notice events:

- `mandate_consent_started`, `mandate_consent_completed`, `mandate_consent_failed`.
- `pre_debit_notice_sent`, `pre_debit_notice_delivered`, `pre_debit_notice_missed`.
- `reconsent_required`, `reconsent_viewed`, `reconsent_completed`, `reconsent_expired`.

Cycle and payment events:

- `cycle_generated`, `cycle_skipped`, `capacity_reserved`, `capacity_failed`, `inventory_reserved`, `inventory_failed`, `payment_attempted`, `payment_failed`, `payment_captured`, `auto_paused`, `order_committed`, `refund_required`, `manual_reconciliation_opened`, `manual_reconciliation_closed`.

Dashboard acceptance:

- Subscription funnel dashboard: create started -> created -> active -> first cycle generated -> first payment captured -> first order committed, segmented by plan kind and tenant.
- Consent/notice dashboard: mandate completion rate, pre-debit delivery/miss rate, re-consent completion/expiry, stale copy rejections.
- Cycle operations dashboard: generated/skipped counts, skip reasons, capacity failure, inventory failure, serviceability failure, payment failure, manual reconciliation age.
- Fraud/support dashboard: velocity blocks, abuse review count, operator captured-money approvals, replay count, DLQ age.
- Privacy rule: dashboard cells with fewer than 10 customers must be suppressed or aggregated; dashboards expose aggregate metrics, not customer-level PII.

Dashboard contracts:

| Dashboard | Producer | Consumer | Schema/source | Error behavior | Owner and privacy |
|---|---|---|---|---|---|
| Subscription funnel | Product analytics event pipeline | Product, commerce platform, tenant launch owner | Customer funnel events keyed by event name, tenant, plan kind, state, aggregate date | Missing or duplicate events block production gate; dashboard shows data freshness warning | Data/analytics owner; suppress cells under 10 customers |
| Consent/notice | Consent/notice event pipeline and `subscription_notices` aggregates | Finance/legal/payment, support | Consent and notice events, copy version, delivery status, miss reason, aggregate date | Notice miss rate over threshold opens P1 and blocks rollout expansion | Finance/legal and data/analytics owners; no recipient refs |
| Cycle operations | Domain events, job lineage, V2-028/V2-003/V2-012 refs | Store ops, support, commerce platform | Cycle state, skip reason, capacity/inventory/payment status, reconciliation case age | Stale data over 15 minutes or unreconciled captured-money case opens alert | Commerce platform owner; no raw address/payment data |
| Fraud/support | Fraud review events, support workflow audit, DLQ lineage | Support ops, risk, platform | Velocity block reason, abuse review status, approval counts, replay/DLQ age | Failed audit join or missing support case blocks captured-money closure | Support ops owner; no support notes in analytics |

## Observability

Required metrics include cycle generated/skipped counts, state transitions, generation lag, pre-debit notice lag, capacity hold share, capacity exhaustion, inventory reservation failure, payment attempts, past-due count, re-consent pending count, reconciliation mismatches, and job DLQ count.

P0 alerts:

- Duplicate active cycle for the same subscription/service date.
- Payment captured but no order or refund path after five minutes.
- Cross-tenant RLS denial spike.

P1 alerts:

- Generator lag over 15 minutes.
- Pre-transaction notice miss rate over one percent.
- Subscription capacity exhausted for more than 20 percent of cycles in a slot template over one business day.
- Reconciliation mismatch after two consecutive runs.

## Testing

Minimum deterministic test fixtures:

- `fixture_ist_daily_milk`: tenant enabled only for `daily_milk`, `Asia/Kolkata`, Monday/Tuesday schedule, one milk listing, slot template active, fake payment adapter enabled in staging only.
- `fixture_weekly_basket_capacity_full`: weekly Sunday schedule where subscription capacity bucket is exhausted and normal checkout capacity still has availability.
- `fixture_monthly_pantry_day_28`: monthly day 28 succeeds; day 29/30/31 requests fail with 422.
- `fixture_custom_fixed_out_of_horizon`: custom rule expands beyond configured horizon and is rejected.
- `fixture_serviceability_revoked`: address serviceable at create but revoked before lock.
- `fixture_notice_delivery_failed`: pre-debit notice cannot produce delivery/exemption proof.
- `fixture_unknown_payment_outcome`: provider timeout after charge request.
- `fixture_captured_no_order`: capture proof exists but V2-003 order commit fails.
- `fixture_operator_captured_cancel`: operator cancellation after captured money requires second approver.
- `fixture_production_fake_adapter`: production environment with fake adapter flag accidentally enabled must fail closed.

Required test groups:

| Test group | Required assertions |
|---|---|
| API contracts | Request/response schemas, status codes, V2-004 error envelope, idempotency replay, idempotency conflict, expected-version conflict, pagination/filtering, no client-supplied authoritative timestamps/totals/statuses, disabled-flag behavior |
| Authorization and RLS | Customer cannot access another customer's subscription; operator cannot cross tenant; missing capability returns safe 404/403 behavior; workers cannot trust tenant from queue payload; protected admin actions require step-up |
| Template and schedule | Plan-kind eligibility, item quantity integer math, tenant config missing fails closed, daily/weekly/monthly/custom grammar, monthly day rejection, holiday/delivery-calendar skip, deterministic `computed_next_service_date` |
| State machines | Full allow/deny transition tables for subscription and cycle states; forbidden transitions cannot write state or publish event; optimistic concurrency prevents lost updates |
| Cancellation/skip/pause | Skip before cutoff releases holds; skip after cutoff fails; pause suppresses future generation only; resume does not backfill; cancellation preserves history and handles in-flight cycles through V2-028/V2-038 |
| Serviceability/capacity/routing | Per-cycle serviceability recheck, revoked address skip, disabled slot skip, capacity bucket exhaustion skip, normal checkout capacity protection, route/outlet populated only through order lifecycle |
| Inventory | No hard reservation at generation; lock-time reservation only; unknown/stale/malformed/unavailable stock; partial fulfillment only with explicit customer permission and policy; reservation expiry after capture opens reconciliation |
| Pricing/tax/re-consent | Frozen snapshot consumes V2-039/V2-040/V2-056 fakes; paise/base-unit math; stale price policy; threshold re-consent; stale consent copy; re-consent deadline expiry skips without charge |
| Consent and notices | Consent artifact fields, copy version/hash, step-up proof binding, pre-debit notice timing, channel failure, fallback retry, delivery proof, missed notice skip, retention/privacy redaction |
| Payment/refund/reconciliation | Fake mandate setup, fake charge success, auth-required, retryable failure ladder, duplicate webhook, mandate cancellation, unknown provider outcome, captured-no-order refund-required, refund closure proof |
| Fraud controls | Velocity limits, active template cap, capacity hoarding cooldown, payment retry abuse, pause/resume churn, mandate misuse, operator self-approval denial |
| Support/admin | Cancel-request approval/rejection, manual reconciliation decisions, dry-run replay, DLQ handling, customer-contact evidence, support case required, audit row for every action |
| Analytics | Every required event emitted once with expected payload, dedupe key, aggregate version, and PII redaction; suppressed small dashboard cells; no raw address/payment/support note data |
| Rollout and kill switches | Production gate datasets, dashboard evidence, kill switch disables creation/generation/payment while preserving management/cancel/history/refund/reconciliation access, rollback report attached |
| Production guards | Fake adapter cannot run in production; live recurring payments fail closed without V2-012/provider/legal/compliance config; live tenant generator blocked until gates pass |

No test may depend on wall-clock time. Tests must freeze time, use deterministic `Asia/Kolkata` conversions, seed tenant delivery calendars explicitly, and assert exact states, event names, audit rows, and no-charge outcomes.

## Rollout

Production rollout is blocked until every gate below has a signed artifact. Disabled implementation and staging drills can proceed behind default-off flags.

Gate artifacts:

| Gate | Owner | Required artifact format | Pass criteria |
|---|---|---|---|
| Product promotion | Product/founder owner | `subscription_promotion_decision.md` attached to rollout ticket | V2-045 explicitly promoted; plan-kind order, tenant list, customer messaging, and success metrics approved |
| Payment/legal/provider | Finance/legal/payment owner | `recurring_payment_gate.json` plus signed customer copy refs | V2-012 accepted; provider supports mandate/charge/refund/reconciliation; compliance config effective; copy versions approved; fake adapter production guard passes |
| Support/ops | Support operations owner | `subscription_support_readiness.md` | Staffed case queues, captured-money approver roster, customer-contact scripts, replay runbook, DLQ runbook, rollback owner and SLA |
| Inventory/capacity/routing | Store operations owner | `subscription_capacity_plan.json` | V2-028 subscription bucket configured; normal checkout capacity protected; serviceability and route checks pass; pick-pack feasibility signed |
| Upstream spec acceptance | Commerce platform owner | `subscription_dependency_acceptance.json` | V2-003, V2-012, V2-028, V2-039, V2-040, V2-056, and V2-038 fake/contract tests accepted for required paths |
| Staging evidence | Commerce platform owner with QA | `subscription_staging_evidence.zip` or linked test run | Successful, skipped, failed-payment auto-pause, re-consent skip, denied permission, idempotent replay, captured-money approval, rollback, dashboard, and alert drills pass |
| Analytics/privacy | Data/analytics owner | `subscription_analytics_acceptance.md` | Required events, dashboards, PII redaction, small-cell suppression, and event QA pass |

Rollout sequence:

1. Keep all flags off and seed tenant config with zero subscription slot capacity and no enabled plan kinds.
2. Ship expand-only schema, RLS, audit, job lineage, and deterministic tests.
3. Enable fake adapter only in local/CI/staging; prove fake adapter fails closed in production.
4. Enable read-only operator pages against empty data for an internal tenant.
5. Run schedule/cycle generation tests with no live payment.
6. Run complete staging cycles through fake mandate, fake charge, fake order, fake invoice/refund no-op, support approval, replay, and reconciliation.
7. Verify kill switches: creation off stops new templates; generator off stops future cycles; payment off prevents charge attempts; management/cancel/history/refund/reconciliation remain accessible.
8. Do not enable live tenant creation, live mandate, live recurring charge, or live tenant generator until all gate artifacts pass.
9. If promoted, enable `daily_milk` first for one tenant with explicit capacity bucket and support coverage.
10. Weekly basket and monthly pantry remain disabled until daily milk has seven consecutive business days with zero P0/P1 subscription alerts, no open captured-money cases older than SLA, pre-debit notice miss rate below one percent, and dashboard/event QA passing.
11. Enable substitutions only after V2-059 is ready and tenant/category/legal policy allows it.

Per-tenant enablement checklist:

- Tenant ID, enabled plan kinds, capacity bucket refs, plan limits, support queue, customer messaging, compliance config version, fake/live payment mode, rollout owner, rollback owner, and approval refs are recorded.
- Customer communication includes recurring schedule, payment timing, pre-debit notice expectation, skip/pause/cancel controls, refund/support path, and no-COD/no-wallet constraints.
- Support readiness includes case queues, approver roster, scripts, DLQ and replay runbooks, dashboard links, and escalation SLA.

Rollback:

- Disable customer creation to stop new subscriptions.
- Disable generator to stop future cycles.
- Disable live recurring payment charging if payment risk is present.
- Keep read/manage UI and APIs available for cancellation, pause, history, refund, and reconciliation.
- Do not delete subscription, cycle, audit, notice, payment, order, refund, or reconciliation rows.
- Drain or DLQ in-flight jobs by current state. Payment-related DLQ requires support case owner.
- Refund captured cycles through V2-038/V2-012 if no order can be fulfilled.
- Run reconciler and attach report, open case list, refund list, and customer-contact status to rollback incident.
- Rollback is complete only when no cycle is in `payment_pending`, `payment_outcome_unknown`, `refund_required`, or unowned `manual_reconciliation` without an assigned case.

## BLOCKED DECISIONS

| Owner | Required decision | Engineering gate |
|---|---|---|
| Product/founder owner | Whether V2-045 is promoted from deferred/post-pilot and which tenant/plan kind/customer messaging/success metrics are approved | Keep `subscriptions.customer_create_enabled`, `subscriptions.generator_enabled`, and live rollout off until promotion artifact exists |
| Finance/legal/payment owner | Final live recurring payment provider contract, RBI/customer copy, effective compliance config, AFA/re-consent thresholds, refund customer copy, and category eligibility | Keep `subscriptions.live_recurring_payments_enabled` off and reject live mandate/charge paths until signed gate exists |
| Commerce platform owner | Acceptance of upstream order/payment/capacity/pricing/tax/refund contracts for production paths, including V2-003 saga consistency and V2-012 reconciliation behavior | Keep live generator/payment handoff blocked until dependency acceptance artifact exists |
| Store operations owner | Per-tenant subscription capacity bucket, serviceability/routing operating model, and normal checkout protection threshold | Keep production tenant config at zero capacity/no enabled plan kinds until signed capacity plan exists |
| Support operations owner | Captured-money approver roster, support staffing, customer-contact SLA, replay/DLQ runbooks, rollback owner and SLA | Keep operator live management and captured-money workflows disabled except staging drills until readiness artifact exists |

## Acceptance Criteria

- [ ] V2-045 remains deferred from MVP unless product/founder promotes it.
- [ ] Front matter and Status both say deferred/post-pilot implementation only and production enablement blocked.
- [ ] All flags default off.
- [ ] COD is rejected.
- [ ] Fake payment adapter fails closed in production.
- [ ] No live recurring mandate setup or charge without V2-012, RBI/provider/legal, and support gates.
- [ ] Authoritative data model includes subscription templates, items, cycles, snapshots, consent, notices, audit, job lineage, reconciliation cases, config versions, indexes, constraints, RLS, and retention/privacy rules.
- [ ] Source-of-truth ownership is explicit for subscription state, order saga, payment ledger, inventory, pricing, tax, slot capacity, serviceability, feature flags, refunds, and analytics.
- [ ] API contract tests pass for schemas, status codes, error envelopes, idempotency conflict, expected-version conflict, pagination/filtering, admin approval, support replay, and no cross-tenant existence leak.
- [ ] Plan-kind rules validate daily milk, weekly basket, monthly pantry, and custom fixed schedules, including item eligibility, quantity limits, tenant config, custom grammar, serviceability, and customer-visible failure outcomes.
- [ ] Consent and notice tests prove copy version/hash, delivery proof, fallback behavior, pre-debit notice miss handling, re-consent expiry, and retention/privacy redaction.
- [ ] Per-cycle serviceability, capacity, inventory, routing, and normal checkout protection tests pass.
- [ ] Payment/refund/reconciliation tests cover auth-required, retryable failure, provider unknown outcome, duplicate webhook, mandate cancellation, captured-no-order refund, and refund/order closure proof.
- [ ] Support/admin workflows require support case IDs, approvals for captured-money actions, dry-run replay, DLQ handling, customer-contact evidence, audit rows, and rollback artifacts.
- [ ] Fraud controls cover creation velocity, active template caps, capacity/inventory hoarding, payment retry abuse, pause/resume churn, mandate misuse, and operator self-approval denial.
- [ ] Product analytics emits required customer funnel, consent/notice, cycle/payment, support/reconciliation, fraud, and rollback events with PII-safe payloads and dashboard tests.
- [ ] Schedule, cycle, pause/skip/edit, inventory timing, pricing/tax snapshot, failed payment, and reconciliation tests pass.
- [ ] Normal checkout capacity cannot be starved.
- [ ] Inventory is not hard-reserved at generation.
- [ ] Payment is not captured before capacity and inventory gates pass.
- [ ] Post-payment changes use canonical order adjustment/refund/tax events.
- [ ] Production enablement evidence includes successful, skipped, failed-payment auto-pause, re-consent skip, denied permission, idempotent replay, rollback, and dashboard/alert drills.
- [ ] Rollout gate artifacts name owner, artifact format, pass criteria, rollback owner/SLA, per-tenant enablement checklist, customer communication plan, support readiness checklist, and kill-switch verification.
- [ ] Weekly basket and monthly pantry remain disabled until daily milk has seven consecutive business days with zero P0/P1 subscription alerts and accepted dashboards.
- [ ] All `BLOCKED DECISION` rows remain unresolved gates and prevent production enablement until signed by the named owner.
