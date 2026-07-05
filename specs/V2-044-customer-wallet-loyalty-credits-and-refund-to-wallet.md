spec_id: V2-044
title: Customer Wallet, Loyalty Credits, and Refund-to-Wallet
contract_status: sandbox/internal implementation ready only; production blocked
production_enablement_status: Production blocked - legal, finance, product, payment, tax, support, monitoring, and rollback gates unresolved
source_v2_spec: specs_v2/V2-044-customer-wallet-loyalty-credits-and-refund-to-wallet.md
worker_source: blocked_unblock_work/V2-044
generated_at: 2026-06-13

# V2-044 Resolved Spec: Customer Wallet, Loyalty Credits, and Refund-to-Wallet

## Status

contract_status: sandbox/internal implementation ready only; production blocked

production_enablement_status: Production blocked - legal, finance, product, payment, tax, support, monitoring, and rollback gates unresolved.

V2-044 may be implemented only as disabled internal/sandbox wallet core: schema, RLS, immutable ledger, credit buckets, hold state machines, idempotency, reconciliation, fake checkout/refund adapters, contract tests, and internal smoke. No customer-facing wallet, loyalty, checkout redemption, refund-to-wallet, promotional credit, COD wallet refund, migration import, or manual wallet tool may be enabled in production until the gates in this file pass.

Legacy readiness remains false. This spec is not pilot-blocking while OQ-009 keeps wallet and loyalty deferred.

## Owner

Payments owner. Required production sign-off: finance/legal owner, tax/GST owner, product owner, support operations owner, security owner, payments provider owner, and release owner.

## Summary

V2-044 defines a tenant-scoped, closed-loop customer wallet for storefront orders. It covers wallet accounts, immutable double-entry journal transactions, credit buckets with expiry, checkout holds, refund-to-wallet routing, loyalty/promotional credit boundaries, support and finance adjustments, accounting/tax handoff, events, jobs, observability, tests, and rollout gates.

The wallet is intentionally constrained: one tenant, one customer, INR only, no cash-out, no UPI/bank/card withdrawal, no inter-customer transfer, no inter-tenant redemption, no ONDC, no third-party merchant payment, no rider tips, and no gift cards. These constraints are design controls, not legal approval.

## Problem

Wallets combine customer refund obligations, promotional liabilities, tax treatment, checkout races, fraud incentives, support adjustments, and retention obligations. A single balance column or generic CRUD resource can cause double refunds, incorrect GST invoices, double-spend races, unbounded manual credits, stale expiry behavior, and possible RBI/PPI misclassification.

V2-044 must define how value is created, held, redeemed, expired, reversed, audited, reported, and blocked while refusing to fake legal, finance, tax, or payment approval.

## Goals

- Define a tenant-scoped immutable ledger where posted transactions are balanced, idempotent, and auditable.
- Separate customer-origin refund value from promotional, goodwill, loyalty, and migration value.
- Define credit types, expiry rules, redemption ordering, and customer disclosure requirements.
- Define checkout holds, capture, release, expiry, and reversal under concurrency and retry.
- Define refund-to-wallet as an explicit routing method that cannot duplicate provider refunds.
- Define support adjustments with fresh step-up, two-person approval, no self-approval, reason capture, and immutable reversal.
- Define accounting, GST, DPDP/export, fraud, observability, testing, rollout, and rollback gates.
- Keep wallet and loyalty disabled by default.

## Non-Goals

- Open-loop, semi-closed, interoperable, bank-transferable, or cash-withdrawable stored value.
- Inter-customer transfer, inter-tenant transfer, gifts, shareable stored-value codes, or stored-value sale.
- ONDC wallet redemption or ONDC refund behavior.
- Provider refund execution, PhonePe PG capture, settlement, or webhook ownership; V2-012 owns those.
- Return/RTO/refund eligibility; V2-038 owns that.
- Promotion eligibility, coupon budgets, discount allocation, final pricing snapshot, or wallet-eligible amount; V2-039 owns those.
- GST invoice, credit-note issuance, GST return filing, or IRP/e-invoice integration; V2-040 owns those.
- Support ticket lifecycle; V2-042 owns that.
- Feature flag engine, event registry, audit retention, API versioning, or DPDP export execution; V2-048, V2-051, V2-052, V2-050, and V2-053 own those.

## Users And Personas

- Customer: views wallet only after customer-facing gates pass; owns refund preference only when allowed.
- Support operator: case-scoped view, request manual credit, freeze/unfreeze, reversal, and support recovery after gates pass.
- Finance operator: reconciliation, accounting export, high-value approvals, mismatch review, and tax-policy configuration after gates pass.
- Tenant owner/manager: aggregate liability and campaign liability views, without unrestricted customer detail.
- Platform admin: protected flag and policy metadata management, not direct ledger edits.
- Risk system: supplies fraud and abuse decisions for promotional grants and high-risk checkout.
- Checkout/order system: creates, captures, releases, and reverses wallet holds through service APIs when enabled.
- Refund system: creates wallet credits only after V2-012/V2-038 select wallet as refund method.
- Background worker: expires buckets, releases stale holds, reconciles invariants, emits events, and computes loyalty snapshots.

## Assumptions

- INR integer paise only.
- Every wallet table includes `tenant_id`.
- Storefront API and Postgres are wallet truth; clients, caches, provider dashboards, ERP mirrors, search, exports, and analytics are not wallet truth.
- V2-004 tenant context, RLS, idempotency, transactions, and error envelope are available before real schema/API work.
- V2-048 flags are default-off before any route is visible.
- V2-039 supplies wallet-eligible amount and tax-treatment handoff before a hold is created.
- V2-040 consumes wallet tender/discount facts and owns GST output.
- Official RBI/payment/GST sources must be rechecked at release time.

## Source Of Truth And Mutation Ownership

The wallet source of truth is the tenant-scoped Postgres wallet ledger inside the Storefront API boundary. `wallet_transaction`, `wallet_journal_leg`, `wallet_credit_bucket`, `wallet_hold`, `wallet_hold_allocation`, `wallet_bucket_consumption`, `wallet_preference`, and `wallet_approval_request` are authoritative for wallet state. `wallet_account` balances are projections from those rows and must be recomputable. Clients, caches, provider dashboards, ERP exports, analytics, support notes, and notifications are never source of truth.

| Fact | Source Of Truth | Writer | Readers/Consumers | Fail-Closed Rule |
|---|---|---|---|---|
| Wallet balance and bucket availability | Wallet ledger and bucket rows | V2-044 wallet service only | Customer wallet UI, checkout, support, finance, reconciliation | No balance decision may use cache, analytics, or exported data. |
| Checkout wallet eligibility amount | Frozen pricing snapshot from V2-039 | V2-039 | V2-044 hold create, V2-012 payment orchestration, V2-040 tax | Hold create fails if snapshot, eligible amount, or tax treatment is missing. |
| Order/payment/refund lifecycle | V2-003 order state and V2-012 refund/payment intent state | V2-003/V2-012 | V2-044 refund credit, hold capture/release, reconciliation | Wallet cannot infer order/refund state from UI or provider dashboard. |
| Refund eligibility and reason | V2-038 refund decision | V2-038 | V2-044 refund credit, support, finance | Wallet credit is rejected if refund decision is absent, stale, or already settled. |
| GST/tax representation | V2-040 tax contract | V2-040 | V2-044 tax-treatment validation, finance export | Any `blocked_until_policy_approved` treatment blocks production grant/redemption. |
| Fraud/risk decision | V2-043 risk state | V2-043 | V2-044 promo grants, checkout cap, freeze workflows | Risk uncertainty blocks promotional earning and high-risk redemption, but not approved refund-original obligations. |
| Auth, step-up, approval identity | V2-026 identity/capability service | V2-026 | All protected wallet mutations | Mutation fails if actor, capability, step-up token, approval proof, or no-self-approval proof is unavailable. |
| Audit and retention policy | V2-052/V2-053 policy, wallet audit rows | V2-044 plus platform audit service | Security, support, finance, DPDP export | Wallet writes fail if audit row cannot be created in the same transaction. |

All state-changing wallet paths use one database transaction that locks the `wallet_account`, validates tenant/auth/flags/policy/idempotency, writes immutable ledger/bucket/hold/preference rows, writes audit, writes outbox, updates projections, and commits. If any step fails, the mutation rolls back and no event or notification is emitted.

## Ledger, Audit, Fraud, And Reconciliation Controls

### Ledger Invariants

- The immutable journal plus bucket rows are the auditable source; projections are repairable caches.
- Every posted `wallet_transaction` has at least two `wallet_journal_leg` rows and must balance to zero in paise.
- Every journal leg has `tenant_id`, `wallet_account_id`, `currency`, `amount_paise`, `ledger_account`, `side`, `accounting_dimension`, and source reference.
- Posted transaction, journal leg, bucket consumption, hold allocation, approval decision, and audit rows are append-only.
- Reversals are new transactions linked to the original transaction; no correction edits prior rows.
- Idempotency keys are unique per V2-004 `(tenant_id, scope, key)`; replay with the same server canonical `request_hash` returns the original result.
- Reconciliation recomputes account projections from journal and bucket facts and treats any non-zero drift as P0 until explained or reversed.

### Audit Log Contract

Every wallet mutation must create a durable audit record in the same transaction. The audit record contains `audit_event_id`, `tenant_id`, `wallet_account_id`, hashed `customer_ref`, actor type, actor ID, capability, step-up token ID when required, requester ID, approver ID when required, case/finance reference, source IP/device hash, request ID, idempotency key hash, before/after projection snapshot, affected transaction/hold/refund IDs, reason code, free-text reason pointer, result, and timestamp. Audit records must not contain raw payment tokens, OTPs, provider secrets, raw provider payloads, full phone numbers, or unnecessary PII.

### Fraud Controls

- Promotional, loyalty, referral, cashback, signup, migration, and manual goodwill grants require a V2-043 risk decision before posting outside internal tests.
- Fraud blocks can stop new promotional earning, new wallet redemption, or manual grants, but they cannot erase existing balance or suppress approved `refund_original` obligations.
- Repeated V2-004 `idempotency.key_reuse` conflicts, cross-tenant wallet lookups, provider/wallet double-settlement findings, and manual credit threshold attempts emit risk events and security audit records.
- Support operators cannot bypass fraud holds; emergency override requires finance or security approval, two-person approval, fresh step-up, and immutable reversal/compensation plan.

### Reconciliation Contract

| Reconciliation | Inputs | Output | Owner | Required Action |
|---|---|---|---|---|
| Ledger projection | Journal legs, bucket rows, holds, account projections | Per-account mismatch count and paise delta | Payments owner | P0 if any non-zero mismatch; block new writes for affected account. |
| Refund settlement | V2-012 provider refund facts, V2-038 refund decision, wallet refund credits | Provider plus wallet settlement amount per refund intent | Finance owner | P0 if wallet credit plus provider refund exceeds approved amount. |
| Hold aging | Open holds, order state, TTL | Stale hold list and amount | Payments owner | P1 at threshold; release or mark reconciliation-required through service API. |
| Expiry | Expirable buckets, held allocations, policy | Expired amount and skipped bucket list | Finance/support owner | Expire only positive unheld eligible buckets; skipped held buckets remain visible. |
| Accounting export | Immutable journal legs, tax treatment, source refs | Export file with row count and total by ledger account | Finance owner | Export must tie to journal totals exactly before finance handoff. |

### Accounting Export Contract

Production accounting export remains blocked until finance/tax approve chart-of-accounts mapping and source-specific tax treatment. The export schema is still required for internal implementation:

| Column | Required Rule |
|---|---|
| `export_id`, `exported_at`, `tenant_id`, `currency` | Present on every row; currency must be `INR`. |
| `wallet_transaction_id`, `wallet_journal_leg_id`, `wallet_account_id` | Stable IDs; no customer PII. |
| `ledger_account`, `accounting_dimension`, `side`, `amount_paise` | Must reproduce balanced journal totals exactly. |
| `source_type`, `source_id`, `order_id`, `refund_intent_id`, `pricing_snapshot_id` | Include when applicable; no raw provider payload. |
| `credit_source`, `tax_treatment`, `expires_at_snapshot` | Source-specific facts used by finance/tax review. |
| `actor_type`, `case_id`, `approval_request_id`, `reversal_of_transaction_id` | Required for manual, support, and reversal rows. |

Any chart-of-accounts code that is not mapped by finance must be exported as `blocked_unmapped` in internal/sandbox only and must block production export.

## Dependencies

### Limited Internal Implementation Dependencies

| Spec/System | Required For Limited Scope |
|---|---|
| V2-004 | Tenant context, RLS, shared idempotency, migration conventions, transactions, service identity, error envelope. |
| V2-026 | Capability, step-up, two-person approval, and no self-approval fixtures for protected action tests. |
| V2-048 | Default-off flags and recovery-safe rollback semantics. |
| V2-050 | `/v1` route conventions, OpenAPI, problem codes, generated clients. |
| V2-051 | Event schema fixtures for wallet and loyalty events. |
| V2-052 | Conservative audit/financial/support/tax retention placeholders. |
| V2-003/V2-012/V2-038/V2-039/V2-040/V2-043 | Fake or sandbox adapters for order, payment/refund, refund eligibility, pricing, tax, and risk tests. |

### Production Enablement Dependencies

| Spec/System | Required For Production |
|---|---|
| V2-003 | Durable order IDs, order states, payment-failure recovery hooks, adjustment/refund entry points. |
| V2-012 | Payment/refund intent states, provider refund idempotency, captured-payment facts, and no double settlement. |
| V2-038 | Refund eligibility, return/RTO reason taxonomy, and non-wallet fallback. |
| V2-039 | Wallet-eligible amount, immutable pricing snapshot, promotion budget facts, and source tax-treatment handoff. |
| V2-040 | GST invoice/CN contract and wallet tender vs discount representation. |
| V2-043 | Fraud/risk decisions that block promotional earning while allowing valid refund-original credits. |
| V2-052/V2-053 | Retention and export mapping for wallet ledger, preference, accounting, and support facts. |
| External approvals | RBI/payment classification, GST/tax/accounting treatment, support authority, provider account behavior, production smoke, rollback. |

## User Journeys

### Internal Ledger Invariant Test

1. Test harness creates a tenant, customer, wallet account, and fake credit grant under default-off flags.
2. Service posts balanced transaction and bucket rows in one database transaction.
3. Reconciliation recomputes projections from journal and buckets.
4. Test fails on imbalance, negative balance, cross-tenant access, or idempotency mismatch.

### Customer Checkout With Wallet

This journey is disabled in production by default.

1. Checkout requests wallet use after `wallet.enabled` and `wallet.checkout_redemption_enabled` pass.
2. Server reads V2-039 wallet-eligible amount, risk status, tenant limits, tax treatment, and wallet buckets.
3. Server creates one open hold per order with tenant-scoped idempotency.
4. V2-012 creates a provider order only for remaining payable amount.
5. Order acceptance captures the hold and posts bucket consumption.
6. Payment/order failure releases or expires the hold idempotently.

### Refund To Wallet

This journey is disabled in production by default.

1. V2-012/V2-038 determines a refund is due and selects wallet only if legal policy, flags, customer choice, support policy, and fallback conditions allow it.
2. V2-012 does not call the provider for the same wallet-routed amount.
3. V2-044 posts `refund_original` with no expiry and links to refund intent and refund reason.
4. Reconciliation proves provider refund plus wallet credit does not exceed approved refund amount.

### Support Adjustment

This journey is disabled in production by default.

1. Operator opens a case-scoped wallet account view.
2. Operator requests credit, freeze, unfreeze, or reversal with reason and evidence.
3. V2-026 validates capability, fresh step-up, two-person threshold, and no self-approval.
4. V2-044 posts only immutable transactions/status changes.
5. Finance/audit views show actor, approver, reason, case, before/after projections, and reversal links.

## Functional Requirements

### Status And Flags

- FR-001: All wallet and loyalty flags default false.
- FR-002: `wallet.legal_tax_policy_approved` defaults false and is protected from ordinary tenant toggles.
- FR-003: Production wallet enablement is blocked until OQ-001 and OQ-009 are resolved.
- FR-004: Safe-disable must block new holds, grants, refund-to-wallet routing, migration imports, loyalty earning, and manual credits while preserving reads, hold release, refund recovery, reconciliation, audit, export, and support recovery.

### Legal Boundary

- FR-005: Wallet account is unique per `(tenant_id, customer_id, currency)`.
- FR-006: Currency is INR only.
- FR-007: Wallet value is redeemable only for same-tenant storefront orders after gates pass.
- FR-008: Wallet value cannot be transferred between customers, tenants, merchants, provider accounts, or channels.
- FR-009: Wallet value cannot be withdrawn to bank, UPI, cash, card, payout, or any external payment rail.
- FR-010: Wallet cannot be used for ONDC, third-party marketplaces, rider tips, gift cards, charitable donations, or third-party merchant services.

### Ledger

- FR-011: Every wallet account has projected `posted_balance_paise`, `available_balance_paise`, `held_balance_paise`, `refund_original_balance_paise`, `promotional_balance_paise`, and `expiring_soon_balance_paise`.
- FR-012: Projections are cacheable; journal and buckets are the auditable source.
- FR-013: Every posted transaction creates one `wallet_transaction` and balanced `wallet_journal_leg` rows.
- FR-014: No posted journal leg may be updated or deleted.
- FR-015: Corrections post reversal transactions referencing original transaction, reason, actor, and approval metadata.
- FR-016: Every mutation uses V2-004 shared idempotency semantics. Same `Idempotency-Key` and same server canonical `request_hash` replays the stored response; same key and different `request_hash` returns HTTP 409 `idempotency.key_reuse`.

### Credit Types And Expiry

| Credit Source | Production Default | Expiry | Tax Treatment Default | Approval |
|---|---|---:|---|---|
| `refund_original` | Disabled until refund-to-wallet approved | Never | `tender_no_tax_reduction` | System only from V2-012/V2-038 |
| `wallet_redemption_reversal` | Recovery-only after wallet redemption exists | Restores source policy | Same as consumed bucket | System only |
| `manual_goodwill` | Disabled | Policy, internal default 180 days | `blocked_until_policy_approved` | Two-person above threshold |
| `apology_credit` | Disabled | Policy, internal default 180 days | `blocked_until_policy_approved` | Two-person above threshold |
| `cashback_promotion` | Disabled | Campaign, internal default 90 days | `blocked_until_policy_approved` | V2-039 approval |
| `referral_reward` | Disabled | Policy, internal default 365 days | `blocked_until_policy_approved` | Fraud-gated |
| `signup_bonus` | Disabled | Policy, internal default 90 days | `blocked_until_policy_approved` | Fraud-gated |
| `subscription_perk` | Disabled | Subscription policy | `blocked_until_policy_approved` | V2-045 conditional |
| `migration_import` | Disabled | Imported source policy | Requires finance mapping | Two-person batch approval |

- FR-017: `refund_original` and non-expiring customer-origin imported value must have `expires_at=null`.
- FR-018: Expiry uses server time only.
- FR-019: Expiry sweeper may expire only positive, unheld, expirable buckets.
- FR-020: Customer must see expiry before and after every expirable grant when customer surfaces are enabled.
- FR-021: Credits with unapproved tax treatment may not be redeemed in production.

### Redemption Ordering And Holds

- FR-022: Checkout redemption uses holds, not immediate final debit.
- FR-023: Hold create reduces available amount and increases held amount; final spend journal posts only on capture.
- FR-024: Hold idempotency scope is `wallet_hold` and includes tenant plus `commerce_order_id`.
- FR-025: At most one open hold per commerce order.
- FR-026: Default hold TTL is 15 minutes unless order state explicitly requires longer.
- FR-027: Allocation order is earliest expiring promotional/goodwill, non-expiring promotional/goodwill, then `refund_original` oldest first.
- FR-028: Hold amount cannot exceed V2-039 wallet-eligible amount, order payable, tenant cap, risk cap, or available balance.
- FR-029: Capture records exact bucket consumption snapshots.
- FR-030: Capture, release, and expiry are idempotent legal state transitions.

### Refund Routing

- FR-031: Refund preference enum is `original`, `wallet`, or `ask`.
- FR-032: Default for prepaid orders is `original`.
- FR-033: Preference changes are versioned, audited, and affect future refund decisions only.
- FR-034: Refund-to-wallet for prepaid orders requires approved legal policy plus customer preference, one-time explicit choice, or support override allowed by policy.
- FR-035: COD refund-to-wallet is disabled until approved; V2-038 must use manual fallback when disabled.
- FR-036: Mixed-tender refunds reverse wallet redemption first up to wallet amount used, then route remaining refundable amount by original non-wallet tender and approved policy.
- FR-037: Same refund amount must not be both provider-refunded and wallet-credited.
- FR-038: Wallet refund credits are `refund_original`, `expires_at=null`, and `tender_no_tax_reduction` by default.

### Loyalty

- FR-039: Loyalty tier calculation is deferred behind `wallet.loyalty_tiers_enabled=false`.
- FR-040: Tier snapshots do not mutate wallet balance.
- FR-041: Campaigns may use tier only as eligibility input after product/finance approval.
- FR-042: Fraud review can suspend promotional earning but not valid refund-original posting.

### Support And Finance Adjustments

- FR-043: Manual credits require flag, capability, fresh step-up, case or finance reason, idempotency, and audit.
- FR-044: Manual credits above internal default threshold 50000 paise require two-person approval; production threshold requires support/finance approval.
- FR-045: Requester and approver must be distinct.
- FR-046: Freeze/unfreeze require capability, fresh step-up, reason, duration/status, and audit.
- FR-047: Freeze blocks new holds and promotional grants but permits valid refund-original and reversal credits unless legal/security approve narrower handling.
- FR-048: Account closure requires zero posted, available, and held balances and no unresolved refund references.
- FR-049: Direct edits to expiry, bucket amount, balances, ledger descriptions, source references, or journal legs are forbidden.

### Accounting And Tax

- FR-050: Journal legs include configurable accounting dimensions for wallet liability, refund payable, promotion expense, contra revenue, breakage, customer receivable, and correction accounts.
- FR-051: V2-044 stores tax-treatment facts but does not compute GST totals.
- FR-052: `refund_original` is tender with no tax-value reduction by default.
- FR-053: `discount_before_tax` is blocked until OQ-001 and V2-040 approve source-specific treatment.
- FR-054: Accounting export is read-only over immutable journal legs.

## Non-Functional Requirements

- Wallet read p95 <= 250 ms excluding cold starts and downstream calls.
- Hold/capture/release p95 <= 700 ms under normal database load.
- Reconciliation detects non-zero invariant drift within 15 minutes.
- API errors use stable machine-readable codes and correlation IDs.
- All wallet writes are atomic with audit and outbox creation.
- Writes fail closed on tenant, auth, idempotency, tax-policy, amount, fraud-policy, or ledger-invariant errors.
- Logs, metrics, traces, events, and exports must not include payment tokens, OTPs, raw provider payloads, full phone numbers, or unnecessary PII.

## Domain Invariants

- A wallet account belongs to exactly one tenant and one customer.
- Posted transactions are immutable.
- Sum of debit journal legs equals sum of credit journal legs for every posted transaction.
- Account balance can never be negative.
- Held amount can never exceed posted balance.
- A bucket cannot be held, spent, expired, or reversed for more than granted amount.
- `refund_original.expires_at` is always null.
- A hold can be captured once, released once, or expired once.
- A captured hold cannot be released.
- A released or expired hold cannot be captured.
- A refund amount can settle by wallet or provider, not both.
- Every support adjustment has actor, capability, reason, approval metadata when required, and audit event.
- Feature flags may disable new entry points but must not hide existing ledger, recovery, reconciliation, audit, or export access.

## Data Model

| Entity | Required Fields | Core Constraints |
|---|---|---|
| `wallet_account` | `id`, `tenant_id`, `customer_id`, `currency`, `status`, `posted_balance_paise`, `available_balance_paise`, `held_balance_paise`, `version`, timestamps | Unique `(tenant_id, customer_id, currency)`, INR, non-negative balances, RLS. |
| `wallet_credit_bucket` | `id`, `tenant_id`, `wallet_account_id`, `grant_transaction_id`, `source`, `tax_treatment`, `granted_paise`, `remaining_paise`, `held_paise`, `expires_at`, source refs | Non-negative amounts, no over-consumption, `refund_original` expiry null, RLS. |
| `wallet_hold` | `id`, `tenant_id`, `wallet_account_id`, `commerce_order_id`, `pricing_snapshot_id`, `requested_paise`, `held_paise`, `status`, `expires_at`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `version` | One open hold per `(tenant_id, commerce_order_id)` is a business constraint only; legal state transitions, RLS. |
| `wallet_hold_allocation` | `id`, `tenant_id`, `wallet_hold_id`, `bucket_id`, `amount_paise`, `source`, `tax_treatment`, `expires_at_snapshot` | Positive amount, immutable after terminal hold state. |
| `wallet_transaction` | `id`, `tenant_id`, `wallet_account_id`, `type`, `status`, `amount_paise`, `currency`, `source`, source refs, `idempotency_record_scope`, `idempotency_record_ref_hash`, actor, reason, timestamps | Positive amount, no domain idempotency uniqueness, posted rows immutable. |
| `wallet_journal_leg` | `id`, `tenant_id`, `wallet_transaction_id`, `ledger_account`, `side`, `amount_paise`, `accounting_dimension` | Positive amount, side debit/credit, balanced per transaction, immutable. |
| `wallet_bucket_consumption` | `id`, `tenant_id`, `wallet_transaction_id`, `bucket_id`, `amount_paise`, `source`, `tax_treatment`, `expires_at_snapshot` | Immutable source snapshot for reversal. |
| `wallet_preference` | `tenant_id`, `customer_id`, `wallet_account_id`, `refund_to_wallet_preference`, `version`, `updated_by`, `updated_at` | Preference in `original`, `wallet`, `ask`; unique `(tenant_id, customer_id)`. |
| `wallet_approval_request` | `id`, `tenant_id`, `wallet_account_id`, `action_type`, payload hash, `status`, requester, approver/rejecter, reason, expiry, timestamps | Requester and approver distinct; immutable decision. |
| `wallet_reconciliation_run` | `id`, `tenant_id`, `scope`, `status`, timestamps, mismatch count/paise, cursor, actor | One active run per tenant/scope. |
| `wallet_audit_event` | `id`, `tenant_id`, `wallet_account_id`, actor, capability, step-up token ID, request ID, `idempotency_record_ref_hash`, before/after projection, reason, result, timestamps | Written in same transaction as mutation; append-only; no raw payment secrets or full phone numbers. |
| `wallet_outbox_event` | `id`, `tenant_id`, aggregate type/id, sequence, event name, schema version, payload, status, retry count, timestamps | Written after mutation in same transaction; published after commit; DLQ raises alert. |
| `wallet_accounting_export_run` | `id`, `tenant_id`, scope, status, row count, total debit/credit paise, export URI, actor, timestamps | Read-only over journal legs; totals must tie exactly; disabled for production until finance approval. |
| `loyalty_tier_snapshot` | `id`, `tenant_id`, `customer_id`, `tier_code`, window, completed spend, order count, computed_at | No balance mutation. |

## API Contract

All routes use `/v1`, V2-004 error envelope, request IDs, tenant context, OpenAPI 3.1 schemas, generated clients, and idempotency for mutations. Customer, service, operator, and finance routes remain hidden or disabled in production until the production gates in this file pass.

### Common API Requirements

- Required headers for all routes: `Authorization` and tenant context header from V2-004. `X-Request-Id` is optional client correlation metadata; the server generates and returns a request id when absent.
- Required headers for every `POST` and `PATCH`: `Idempotency-Key` and `Content-Type: application/json`.
- V2-004 `idempotency_record (tenant_id, scope, key)` is the only authority for replay, server canonical `request_hash` comparison, and stored responses. Domain ledger tables may store only `idempotency_record_scope` and `idempotency_record_ref_hash` audit refs.
- Missing idempotency key returns V2-004 `400 idempotency.key_missing`; same `Idempotency-Key` with different server canonical `request_hash` returns V2-004 `409 idempotency.key_reuse`; same key and same `request_hash` returns the original status and response from the shared record.
- All responses include `request_id`, `correlation_id`, and the wallet object `version` when a wallet account, hold, preference, or transaction changes.
- Request and correlation ids are excluded from idempotency scope and server canonical `request_hash`. Wallet business uniqueness, including one open hold per order and immutable posted ledger rows, is not a substitute for idempotency.
- Amounts are integer paise only. Decimal, negative, zero for positive-only fields, or non-INR requests return `422 WALLET_INVALID_AMOUNT`.
- Route implementations must emit audit and outbox rows for mutations before returning success.
- Privacy: request and response schemas must not include raw payment instrument data, OTPs, provider secrets, raw provider webhooks, full phone numbers, or unmasked support notes.

### Common Schemas

```yaml
WalletMoney:
  type: object
  required: [amount_paise, currency]
  properties:
    amount_paise: { type: integer, minimum: 0 }
    currency: { type: string, enum: [INR] }
WalletBalance:
  type: object
  required: [posted_balance_paise, available_balance_paise, held_balance_paise, refund_original_balance_paise, promotional_balance_paise, expiring_soon_balance_paise, currency]
  properties:
    posted_balance_paise: { type: integer, minimum: 0 }
    available_balance_paise: { type: integer, minimum: 0 }
    held_balance_paise: { type: integer, minimum: 0 }
    refund_original_balance_paise: { type: integer, minimum: 0 }
    promotional_balance_paise: { type: integer, minimum: 0 }
    expiring_soon_balance_paise: { type: integer, minimum: 0 }
    currency: { type: string, enum: [INR] }
WalletSource:
  type: string
  enum: [refund_original, wallet_redemption_reversal, manual_goodwill, apology_credit, cashback_promotion, referral_reward, signup_bonus, subscription_perk, migration_import]
TaxTreatment:
  type: string
  enum: [tender_no_tax_reduction, discount_before_tax, blocked_until_policy_approved]
WalletError:
  type: object
  required: [code, message, request_id, correlation_id]
  properties:
    code: { type: string }
    message: { type: string }
    field: { type: string }
    request_id: { type: string }
    correlation_id: { type: string }
```

### Endpoint Contract Matrix

| Route | Auth Scope | Request Schema | Success Response Schema | Idempotency | Primary Errors |
|---|---|---|---|---|---|
| `GET /v1/me/wallet` | `wallet.customer.read:self` | Query: none | `WalletAccountView` with account status, `WalletBalance`, next expiring bucket, preference version, and `ledger_cursor` | Not used | `WALLET_DISABLED`, `WALLET_ACCOUNT_NOT_FOUND`, `WALLET_LEGAL_BLOCKED` |
| `GET /v1/me/wallet/ledger?cursor&limit` | `wallet.customer.ledger:self` | Query: `cursor` optional, `limit` 1 to 100 default 25 | `WalletLedgerPage` with sanitized entries, pagination cursor, no internal reason text | Not used | `WALLET_DISABLED`, `WALLET_ACCOUNT_NOT_FOUND` |
| `PATCH /v1/me/wallet/preferences` | `wallet.customer.preference:update` plus step-up when policy requires | `WalletPreferencePatchRequest` | `WalletPreferenceResponse` with new version and effective-from timestamp | Required, scope `wallet_preference_update` | `WALLET_DISABLED`, `WALLET_LEGAL_BLOCKED`, `VERSION_CONFLICT`, `WALLET_REFUND_TO_WALLET_DISABLED` |
| `POST /v1/wallet/holds` | `wallet.service.hold:create` | `WalletHoldCreateRequest` | `WalletHoldResponse` with hold allocations and expiry | Required, scope `wallet_hold` | `WALLET_DISABLED`, `WALLET_ACCOUNT_FROZEN`, `WALLET_INSUFFICIENT_AVAILABLE_BALANCE`, `WALLET_TAX_TREATMENT_UNAPPROVED`, `WALLET_RISK_BLOCKED` |
| `POST /v1/wallet/holds/{hold_id}/capture` | `wallet.service.hold:capture` | `WalletHoldCaptureRequest` | `WalletHoldResponse` plus `wallet_transaction_id` | Required, scope `wallet_hold_capture` | `WALLET_HOLD_NOT_FOUND`, `WALLET_HOLD_INVALID_STATE`, `VERSION_CONFLICT`, `WALLET_LEDGER_INVARIANT_FAILED` |
| `POST /v1/wallet/holds/{hold_id}/release` | `wallet.service.hold:release` | `WalletHoldReleaseRequest` | `WalletHoldResponse` terminal state `released` | Required, scope `wallet_hold_release` | `WALLET_HOLD_NOT_FOUND`, `WALLET_HOLD_INVALID_STATE`, `VERSION_CONFLICT` |
| `POST /v1/wallet/refund-credits` | `wallet.service.refund_credit:create` | `WalletRefundCreditCreateRequest` | `WalletRefundCreditResponse` with `wallet_transaction_id` and no-expiry bucket | Required, scope `wallet_refund_credit` | `WALLET_REFUND_TO_WALLET_DISABLED`, `WALLET_REFUND_INTENT_ALREADY_SETTLED`, `WALLET_LEGAL_BLOCKED`, `WALLET_DOUBLE_SETTLEMENT_RISK` |
| `POST /v1/wallet/credit-grants` | `wallet.service.credit_grant:create` | `WalletCreditGrantRequest` | `WalletCreditGrantResponse` with approval or posted state | Required, scope `wallet_credit_grant` | `WALLET_DISABLED`, `WALLET_TAX_TREATMENT_UNAPPROVED`, `WALLET_RISK_BLOCKED`, `WALLET_TWO_PERSON_REQUIRED` |
| `GET /v1/operator/wallet/accounts/{wallet_account_id}` | `wallet.operator.read:case` or `wallet.finance.read` | Path ID and required `case_id` or `finance_purpose` query | `OperatorWalletAccountView` masked for role | Not used | `CASE_SCOPE_REQUIRED`, `SEARCH_SCOPE_REQUIRED`, `WALLET_ACCOUNT_NOT_FOUND` |
| `GET /v1/operator/wallet/search` | `wallet.operator.search:case` or `wallet.finance.search` | Query exactly one normalized lookup key plus `case_id` or `finance_purpose` | `OperatorWalletSearchPage` with masked identity and wallet status | Not used | `CASE_SCOPE_REQUIRED`, `SEARCH_SCOPE_REQUIRED`, `RATE_LIMITED` |
| `POST /v1/operator/wallet/accounts/{wallet_account_id}/manual-credits` | `wallet.operator.manual_credit:request` and step-up | `ManualCreditRequest` | `ManualCreditResponse` with `approval_pending` or `posted` | Required, scope `wallet_manual_credit` | `WALLET_DISABLED`, `WALLET_TWO_PERSON_REQUIRED`, `WALLET_TAX_TREATMENT_UNAPPROVED`, `CASE_SCOPE_REQUIRED` |
| `POST /v1/operator/wallet/accounts/{wallet_account_id}/freeze` | `wallet.operator.freeze:update` or `wallet.security.freeze:update` plus step-up | `WalletFreezeRequest` | `WalletAccountStatusResponse` | Required, scope `wallet_freeze` | `WALLET_ACCOUNT_NOT_FOUND`, `CASE_SCOPE_REQUIRED`, `VERSION_CONFLICT` |
| `POST /v1/operator/wallet/accounts/{wallet_account_id}/unfreeze` | `wallet.operator.freeze:update` or `wallet.security.freeze:update` plus step-up | `WalletUnfreezeRequest` | `WalletAccountStatusResponse` | Required, scope `wallet_unfreeze` | `WALLET_ACCOUNT_NOT_FOUND`, `CASE_SCOPE_REQUIRED`, `VERSION_CONFLICT` |
| `POST /v1/operator/wallet/transactions/{transaction_id}/reverse` | `wallet.operator.reversal:request` plus finance approval when required | `WalletTransactionReverseRequest` | `WalletTransactionReverseResponse` with reversal transaction ID | Required, scope `wallet_reversal` | `WALLET_TRANSACTION_NOT_FOUND`, `WALLET_REVERSAL_NOT_ALLOWED`, `WALLET_TWO_PERSON_REQUIRED`, `WALLET_LEDGER_INVARIANT_FAILED` |
| `GET /v1/finance/wallet/reconciliation` | `wallet.finance.reconciliation:read` | Query `tenant_id`, `scope`, `status`, `cursor`, `limit` | `WalletReconciliationPage` | Not used | `SEARCH_SCOPE_REQUIRED`, `WALLET_RECONCILIATION_NOT_FOUND` |
| `POST /v1/finance/wallet/reconciliation/run` | `wallet.finance.reconciliation:run` plus step-up for production | `WalletReconciliationRunRequest` | `WalletReconciliationRunResponse` | Required, scope `wallet_reconciliation` | `WALLET_RECONCILIATION_ALREADY_RUNNING`, `WALLET_DISABLED`, `VERSION_CONFLICT` |

### Request And Response Schema Requirements

`WalletPreferencePatchRequest` requires `refund_to_wallet_preference` (`original`, `wallet`, `ask`), `current_version`, `explicit_customer_confirmation`, and optional `effective_after_refund_intent_id`. A preference change must not alter any refund intent that already selected a method.

`WalletHoldCreateRequest` requires `wallet_account_id`, `commerce_order_id`, `pricing_snapshot_id`, `requested_amount_paise`, `wallet_eligible_amount_paise`, `currency`, `risk_decision_id`, and `order_payable_amount_paise`. `WalletHoldResponse` returns `hold_id`, `status`, `held_paise`, `expires_at`, `allocations[]` with bucket IDs/source/tax/amount/expiry snapshot, `version`, and balance projection.

`WalletHoldCaptureRequest` requires `commerce_order_id`, `order_state_version`, `capture_amount_paise`, `pricing_snapshot_id`, and `source_event_id`. Capture amount must equal the held amount unless the release/capture split is explicitly supported by a future approved change.

`WalletHoldReleaseRequest` requires `commerce_order_id`, `reason_code`, `order_state_version`, and `source_event_id`.

`WalletRefundCreditCreateRequest` requires `refund_intent_id`, `refund_decision_id`, `commerce_order_id`, `customer_id`, `amount_paise`, `currency`, `refund_reason_code`, `original_payment_reference`, `settlement_exclusivity_token`, and `customer_choice_source` (`preference`, `one_time_choice`, `support_override`). Response returns `wallet_transaction_id`, `bucket_id`, `expires_at=null`, `source=refund_original`, and `provider_refund_blocked=true`.

`WalletCreditGrantRequest` requires `wallet_account_id`, `source`, `amount_paise`, `currency`, `tax_treatment`, `expires_at`, `reason_code`, `source_reference`, `risk_decision_id`, and approval evidence when required. Response returns `posted`, `approval_pending`, or `rejected` and the relevant transaction or approval request ID.

`ManualCreditRequest` requires `case_id`, `amount_paise`, `currency`, `source`, `tax_treatment`, `expires_at`, `reason_code`, `evidence_refs[]`, `requester_step_up_token_id`, and `current_version`. Above the approved threshold it returns `approval_pending`; it must not post balance before distinct approval.

`WalletFreezeRequest` and `WalletUnfreezeRequest` require `case_id` or `security_case_id`, `reason_code`, `duration` or `unfreeze_reason`, `step_up_token_id`, and `current_version`.

`WalletTransactionReverseRequest` requires `reason_code`, `case_id` or `finance_purpose`, `approval_request_id` when required, `source_event_id`, and `current_version`. It must return the immutable reversal transaction and the original transaction reference.

`WalletReconciliationRunRequest` requires `tenant_id`, `scope` (`ledger_projection`, `refund_settlement`, `hold_aging`, `expiry`, `accounting_export`), optional cursor, and `reason_code`. Response includes `run_id`, `status`, `started_at`, `cursor`, and expected dashboard link.

### API Examples

```json
{
  "route": "POST /v1/wallet/holds",
  "headers": {
    "Idempotency-Key": "wallet_hold_ord_123_001",
    "X-Request-Id": "req_001"
  },
  "request": {
    "wallet_account_id": "wa_123",
    "commerce_order_id": "ord_123",
    "pricing_snapshot_id": "price_snap_123",
    "requested_amount_paise": 12500,
    "wallet_eligible_amount_paise": 12500,
    "order_payable_amount_paise": 45000,
    "currency": "INR",
    "risk_decision_id": "risk_ok_123"
  },
  "response": {
    "hold_id": "wh_123",
    "status": "held",
    "held_paise": 12500,
    "expires_at": "2026-06-15T09:15:00Z",
    "allocations": [
      {
        "bucket_id": "wcb_1",
        "source": "refund_original",
        "tax_treatment": "tender_no_tax_reduction",
        "amount_paise": 12500,
        "expires_at_snapshot": null
      }
    ],
    "version": 8,
    "request_id": "req_001"
  }
}
```

```json
{
  "route": "POST /v1/wallet/refund-credits",
  "request": {
    "refund_intent_id": "rfi_123",
    "refund_decision_id": "rfd_123",
    "commerce_order_id": "ord_123",
    "customer_id": "cus_123",
    "amount_paise": 25000,
    "currency": "INR",
    "refund_reason_code": "store_cancelled",
    "original_payment_reference": "pay_123",
    "settlement_exclusivity_token": "refund_wallet_only_rfi_123",
    "customer_choice_source": "one_time_choice"
  },
  "response": {
    "wallet_transaction_id": "wtxn_123",
    "bucket_id": "wcb_123",
    "source": "refund_original",
    "expires_at": null,
    "provider_refund_blocked": true,
    "request_id": "req_002"
  }
}
```

### Error Mapping

Stable wallet-domain error codes include `WALLET_DISABLED`, `WALLET_LEGAL_BLOCKED`, `WALLET_ACCOUNT_NOT_FOUND`, `WALLET_ACCOUNT_FROZEN`, `WALLET_INVALID_AMOUNT`, `WALLET_INSUFFICIENT_AVAILABLE_BALANCE`, `WALLET_HOLD_NOT_FOUND`, `WALLET_HOLD_INVALID_STATE`, `WALLET_REFUND_TO_WALLET_DISABLED`, `WALLET_REFUND_INTENT_ALREADY_SETTLED`, `WALLET_DOUBLE_SETTLEMENT_RISK`, `WALLET_TAX_TREATMENT_UNAPPROVED`, `WALLET_RISK_BLOCKED`, `WALLET_TWO_PERSON_REQUIRED`, `WALLET_LEDGER_INVARIANT_FAILED`, `WALLET_REVERSAL_NOT_ALLOWED`, `WALLET_RECONCILIATION_ALREADY_RUNNING`, `VERSION_CONFLICT`, `CASE_SCOPE_REQUIRED`, `SEARCH_SCOPE_REQUIRED`, and `RATE_LIMITED`. HTTP idempotency failures use V2-004 `idempotency.key_missing` and `idempotency.key_reuse`.

## State Machines

### Wallet Account

| State | Allowed Transitions | Rules |
|---|---|---|
| `active` | `frozen`, `closed` | `closed` only with zero balances and no open holds/refund references. |
| `frozen` | `active`, `closed` | Blocks new holds and promotional grants; allows valid refund-original and reversals. |
| `closed` | none | Terminal; reopening requires new account and migration correction plan. |

### Wallet Hold

| State | Allowed Transitions | Side Effects |
|---|---|---|
| `held` | `captured`, `released`, `expired` | Holds bucket amount and updates projections. |
| `captured` | none | Posts redemption transaction and bucket consumption. |
| `released` | none | Restores available amount subject to expiry policy. |
| `expired` | none | Restores or expires held amount by approved policy. |

### Wallet Transaction

| State | Allowed Transitions | Rules |
|---|---|---|
| `approval_pending` | `posted`, `rejected` | No balance effect until posted. |
| `posted` | `reversed` | Original legs stay immutable; reversal posts new transaction. |
| `rejected` | none | No balance effect. |
| `reversed` | none | Terminal marker with reversal link. |

## Background Jobs And Async Work

| Job | Default | Purpose |
|---|---|---|
| `wallet_hold_expiry_release` | Internal/sandbox only until wallet holds approved | Release or expire stale holds idempotently. |
| `wallet_expiry_sweeper` | Disabled outside internal/sandbox | Expire approved expirable buckets only. |
| `wallet_reconciliation` | Internal/sandbox; production recovery path after gates | Recompute projections from ledger and buckets; alert on mismatch. |
| `wallet_outbox_dispatch` | Internal/sandbox until V2-051 approval | Publish wallet events after commit. |
| `wallet_refund_intent_reconcile` | Internal/sandbox until refund-to-wallet approval | Detect wallet/provider double settlement. |
| `loyalty_tier_recompute` | Disabled | Compute tier snapshots without balance mutation. |
| `wallet_accounting_export` | Disabled for production | Generate finance reports over immutable journal legs after approval. |

Workers process one tenant per job unit and set tenant context before queries.

## Event Contract

Wallet events are produced from the wallet outbox after the wallet database transaction commits. Events are integration facts for consumers; they are not wallet source of truth. Consumers must be idempotent on `event_id` and, when present, `wallet_transaction_id`, `wallet_hold_id`, or `wallet_account_id` plus `aggregate_sequence`.

### Common Event Envelope

```yaml
WalletEventEnvelope:
  type: object
  required:
    - event_id
    - event_name
    - schema_version
    - occurred_at
    - tenant_id
    - aggregate_type
    - aggregate_id
    - aggregate_sequence
    - producer
    - correlation_id
    - payload
  properties:
    event_id: { type: string }
    event_name: { type: string }
    schema_version: { type: integer, enum: [1] }
    occurred_at: { type: string, format: date-time }
    tenant_id: { type: string }
    aggregate_type: { type: string, enum: [wallet_account, wallet_hold, wallet_transaction, wallet_reconciliation, loyalty_tier] }
    aggregate_id: { type: string }
    aggregate_sequence: { type: integer, minimum: 1 }
    producer: { type: string, enum: [v2_044_wallet_service] }
    correlation_id: { type: string }
    causation_id: { type: string }
    idempotency_record_ref_hash: { type: string }
    payload: { type: object }
```

Ordering is guaranteed only per `(tenant_id, aggregate_type, aggregate_id)` by `aggregate_sequence`. Cross-account or cross-tenant ordering must not be assumed. Outbox dispatch retries with backoff; after retry exhaustion, the event moves to DLQ and raises P1 for non-money events or P0 for ledger, refund, or reconciliation events. No consumer may trigger a second money movement without calling the idempotent wallet API.

### Domain Event Matrix

| Event | Producer | Payload Required Fields | Consumers | Error/Retry Behavior | Privacy |
|---|---|---|---|---|---|
| `wallet.account.created.v1` | V2-044 wallet service | `wallet_account_id`, hashed `customer_ref`, `currency`, `status` | Support, finance, analytics | DLQ P1 after retry exhaustion | No phone/email; hashed customer only. |
| `wallet.preference.changed.v1` | V2-044 wallet service | `wallet_account_id`, hashed `customer_ref`, old/new preference, old/new version, actor type, effective timestamp | Refund decision service, support, analytics | Consumer must ignore events older than local preference version | No refund details. |
| `wallet.hold.created.v1` | V2-044 wallet service | `wallet_hold_id`, `commerce_order_id`, `pricing_snapshot_id`, `held_paise`, `expires_at`, allocation summary | Checkout/order, finance, analytics | P0 if checkout consumer cannot receive after commit | No bucket IDs in analytics copy. |
| `wallet.hold.captured.v1` | V2-044 wallet service | `wallet_hold_id`, `wallet_transaction_id`, `commerce_order_id`, `captured_paise`, consumption summary | Order, tax, finance, analytics | P0 DLQ because money state changed | No internal reason text. |
| `wallet.hold.released.v1` | V2-044 wallet service | `wallet_hold_id`, `commerce_order_id`, `released_paise`, reason code | Order, support, analytics | P1 unless release fixes active payment failure | No customer PII. |
| `wallet.hold.expired.v1` | Wallet worker | `wallet_hold_id`, `commerce_order_id`, `expired_paise`, release_or_expire decision | Order, support, analytics | P1 stale-hold dashboard | No customer PII. |
| `wallet.credit.granted.v1` | V2-044 wallet service | `wallet_transaction_id`, `wallet_account_id`, source, amount, tax treatment, expiry, approval request ID when applicable | Finance, support, analytics, notifications only after allowed | P0 for finance consumer failure on posted money | No unmasked support note. |
| `wallet.refund.credited.v1` | V2-044 wallet service | `wallet_transaction_id`, `refund_intent_id`, `refund_decision_id`, `commerce_order_id`, amount, `expires_at=null`, `provider_refund_blocked=true` | Refund system, finance, support, analytics | P0 if refund consumer/DLQ; no provider refund may be auto-triggered by event retry | No raw provider data. |
| `wallet.transaction.reversed.v1` | V2-044 wallet service | original transaction ID, reversal transaction ID, amount, reason code, approval request ID | Finance, support, analytics | P0 for reversal event DLQ | Reason text pointer only. |
| `wallet.account.freeze_changed.v1` | V2-044 wallet service | wallet account ID, old/new status, reason code, actor type, case/security ref | Checkout, support, risk, analytics | P1 if checkout/risk consumer lag exceeds 5 minutes | No internal notes. |
| `wallet.bucket.expired.v1` | Wallet worker | transaction ID, bucket source, expired amount, expiry policy ID | Finance, support, analytics | P1 on DLQ with non-zero amount | No customer PII. |
| `wallet.expiry_notice_due.v1` | Wallet worker | wallet account ID, expiring amount band, expiry date, notice channel eligibility | Notification service, analytics | P1 if customer notices are enabled and consumer lags | Amount may be bucketed for analytics. |
| `wallet.reconciliation.mismatch.v1` | Wallet worker | run ID, scope, mismatch count, mismatch paise, affected account count, severity | Finance, SRE, support | P0 for non-zero money mismatch | No customer-level list in broad event. |
| `loyalty.tier.snapshot_changed.v1` | Loyalty worker | customer hash, old/new tier, window, computed_at | Campaign eligibility, analytics | P1; must not mutate wallet balance | Hashed customer only. |

### Event Acceptance Criteria

- Each event has an OpenAPI/AsyncAPI schema fixture, example payload, owner, and consumer contract test before internal implementation is marked done.
- Event payloads include enough source IDs for support and finance reconciliation without exposing raw payment instruments or direct customer identifiers.
- Consumers must prove idempotent handling, stale-version rejection, and DLQ behavior.
- Analytics consumes privacy-safe event copies; finance/support consume role-scoped operational events.

## Permissions Matrix

| Action | Customer | Support | Finance | Tenant Owner/Manager | Platform Admin | System |
|---|---|---|---|---|---|---|
| View own wallet | Own only after gates | Case masked | Finance masked | Aggregate only | Denied by default | Service read |
| Update refund preference | Own only after gates | Denied except approved support-on-behalf flow | Denied | Denied | Denied | Denied |
| Create/capture/release hold | Through checkout only | Denied | Denied | Denied | Denied | Service only |
| Create refund-original credit | Denied | Request through refund workflow | Override only with approval | Denied | Denied | V2-012/V2-038 only |
| Manual credit | Denied | Low-value case-scoped after gates | Approve/request after gates | Denied | Denied | Approved campaigns only |
| High-value manual credit | Denied | Request only | Approve/request, no self-approval | Denied | Denied | Post after approval |
| Freeze/unfreeze | Denied | Capability plus step-up | Capability plus step-up | Denied | Denied except protected process | Fraud/security action |
| Reverse transaction | Denied | Request with case | Approve/execute | Denied | Denied | System reversal |
| Run reconciliation | Denied | Case mismatch only | Allowed after gates | Aggregate read | Denied except platform finance | Scheduled run |
| Cross-tenant access | Denied | Denied | Denied | Denied | Denied by default | Tenant-isolated batches |

## Security And Privacy

- Customer lookup by phone requires normalized input, case scope, rate limiting, masked output, and audit.
- Search must not reveal customer existence outside authorized tenant/case.
- Support views show only active-case or finance-purpose data.
- Customer ledger descriptions are sanitized and localized outside ledger rows.
- Internal reason text is support/finance visible only and governed by V2-053 export policy.
- Manual actions capture actor, tenant, case, device/session, IP/device hash, capability, step-up, idempotency key, reason, approval, and result.
- Fraud freeze cannot erase or hide existing balance.
- Promotional grants consult V2-043 risk state; valid refund-original credits still post for approved obligations.
- Wallet tables must not store raw card, UPI, bank account, payment token, OTP, provider secret, or full provider webhook payload.

### Privacy And Retention Rules

- Financial ledger, journal, refund, accounting, audit, and tax evidence is retained under the financial/tax retention policy and cannot be hard-deleted by ordinary customer erasure workflows while retention obligations apply.
- DPDP erasure or deletion requests must produce a privacy case outcome: direct identifiers are removed or tokenized where allowed, but ledger rows, journal legs, refund settlement evidence, tax facts, and audit proofs remain retained with hashed customer references until lawful retention expires.
- Customer export must separate customer-facing wallet history from internal audit/support notes. Internal notes are excluded unless a lawful export policy explicitly allows them.
- Analytics events use hashed customer references and amount bands unless the dashboard is finance-owned and access-controlled.
- Support search by phone, email, or order reference requires an active case or finance purpose and must rate-limit unsuccessful searches to prevent customer existence probing.
- Tenant owner/manager views are aggregate only and must not reveal named customer wallet balances, refund preferences, support reasons, or fraud markers.

### Admin And Support Workflows

| Workflow | Entry Conditions | Required Controls | Output |
|---|---|---|---|
| Case-scoped lookup | Active support case or approved finance purpose | Capability, masked search result, rate limit, audit | Wallet status, masked customer ref, allowed actions only. |
| Manual credit request | Customer harm or finance-approved correction | Step-up, reason code, evidence refs, idempotency, tax treatment, risk state | `approval_pending`, `posted`, or `rejected`; no balance effect before approval. |
| High-value manual credit approval | Request exceeds approved threshold or source requires approval | Distinct approver, no self-approval, fresh approval action, immutable decision | Posted credit or rejection with audit. |
| Freeze | Fraud/security/support reason | Step-up, case/security ref, reason, duration/status, audit | Blocks new holds and promotional grants; preserves reads and valid refund-original obligations. |
| Unfreeze | Resolved case or finance/security approval | Step-up, reason, current version, audit | Restores allowed actions according to flags and policy. |
| Reversal | Incorrect credit, duplicate, or approved correction | Original transaction link, reason, approval when required, balanced reversal journal | New reversal transaction; original remains immutable. |
| Refund recovery | Failed or ambiguous refund settlement | Finance case, V2-012/V2-038 evidence, reconciliation report | Provider refund blocked or wallet reversal/credit posted through approved API. |

Support and admin tools must never expose direct ledger edit forms. Any workflow that cannot be expressed as a wallet service API mutation is forbidden until this spec is revised and approved.

## Failure Modes

| Failure | Expected Behavior | Required Test |
|---|---|---|
| Same hold retried | Same V2-004 `request_hash` returns original; changed `request_hash` returns `idempotency.key_reuse`. | Idempotency replay/key-reuse conflict. |
| Two checkouts spend same balance | Account and bucket locks allow only one hold. | Concurrent hold race. |
| Worker crashes mid-mutation | Transaction rolls back or retry replays committed result. | Crash injection. |
| Provider payment fails after hold | Hold releases idempotently. | Payment failure fixture. |
| Capture fails after order acceptance | Order enters reconciliation required; retry continues; alert after 15 minutes. | Capture retry. |
| Refund intent sent twice | Same wallet credit returned for same refund intent/key. | Duplicate refund intent. |
| Provider refund and wallet credit both exist | P0 finance case; no automatic money movement. | Double refund detection. |
| Expiry sweeper repeats | Idempotency prevents double expiry. | Expiry replay. |
| Support grants excessive credit | Approval required; no balance effect before approval. | Threshold tests. |
| Tax treatment missing | Grant/redemption fails closed when treatment is required. | Tax fail-closed. |
| Cross-tenant access attempted | 404/403 without leakage; abuse alert on repeated attempts. | RLS/API isolation. |

## Edge Cases

- Partial wallet use with zero provider amount.
- Provider amount below minimum after wallet application.
- Refund preference changes while refund pending.
- Phone change or recycled-phone guard affects wallet lookup.
- Promotional bucket expires while hold is open.
- Store-caused cancellation after promotional expiry.
- Multiple refund reasons against one mixed-tender order.
- Manual credit approved after requested expiry.
- Account frozen while hold is open.
- Tenant wallet flag disabled while holds are open.
- Tenant suspended while refund-original credits are pending.
- DPDP erasure request with financial/tax retention obligations.
- Migration import missing source expiry.
- Loyalty downgrade during active campaign.
- Idempotency key reuse after retention expiry.
- Clock skew between API, worker, database, and app.

## UI/UX Requirements

Customer and operator UI remains disabled until gates pass. When enabled:

- Wallet summary shows posted, available, held, status, and next expiring credit.
- Wallet history is newest-first and excludes internal reason text.
- Checkout shows wallet only when wallet redemption is enabled, account active, app compatible, available balance positive, and V2-039 eligible amount positive.
- Refund preference shows `original`, `wallet`, and `ask` only when policy allows; otherwise original-method behavior is shown.
- Expiry banner shows amount and date for expiring credits.
- Frozen wallet state disables checkout application and routes to support-safe copy.
- Operator search requires case or finance purpose.
- Operator forms validate source, amount, expiry, reason, evidence, and approval before submit.
- UI disables actions when actor lacks write permission but still shows authorized context.

## Observability

### Logs

Structured logs include request ID, trace ID, tenant ID, wallet account ID, customer hash, order ID, refund intent ID, transaction ID, hold ID, idempotency key hash, actor type, action, states, amount, and result. Logs exclude raw payment details, full phone numbers, OTPs, provider secrets, and unmasked support notes.

### Analytics Event Taxonomy

Analytics events are product telemetry, not ledger events and not source of truth. They are emitted only after the source wallet transaction, preference, hold, notification, or support action commits. Payloads use hashed customer references, tenant IDs only where allowed, coarse amount bands when detailed amounts are not needed, and no support note text.

| Analytics Event | Trigger | Required Payload | Owner | Privacy Constraint |
|---|---|---|---|---|
| `wallet_exposed` | Customer wallet surface or checkout wallet option rendered | `tenant_id`, hashed `customer_ref`, `surface`, `wallet_status`, `available_amount_band`, `eligible_amount_band`, `flags_snapshot_id` | Product analytics | No exact balance unless finance-approved dashboard. |
| `wallet_opt_in` | Customer explicitly chooses wallet refund preference or one-time wallet refund | `tenant_id`, hashed `customer_ref`, `choice_type`, `old_preference`, `new_preference`, `policy_version`, `confirmation_id` | Product analytics | No refund amount unless amount band is required. |
| `wallet_refund_preference_changed` | Preference version changes | `tenant_id`, hashed `customer_ref`, old/new preference, version, actor type, support-on-behalf flag | Product/support analytics | No pending refund details. |
| `wallet_redemption_attempted` | Checkout requests wallet hold | `tenant_id`, hashed `customer_ref`, `commerce_order_id_hash`, requested amount band, eligible amount band, result | Checkout analytics | Hash order ID for analytics copy. |
| `wallet_redemption_succeeded` | Hold captured | `tenant_id`, hashed `customer_ref`, `commerce_order_id_hash`, captured amount band, source mix, provider remainder band | Product/finance analytics | No bucket IDs. |
| `wallet_redemption_failed` | Hold create/capture fails | `tenant_id`, hashed `customer_ref`, failure code, requested amount band, surface | Product/SRE analytics | No raw error stack. |
| `refund_to_wallet_offered` | Refund flow can show wallet option after policy allows | `tenant_id`, hashed `customer_ref`, refund reason, amount band, policy version | Product analytics | No provider payload. |
| `refund_to_wallet_selected` | Customer/support selects wallet route | `tenant_id`, hashed `customer_ref`, choice source, refund reason, policy version | Product/support analytics | No full case text. |
| `refund_to_wallet_posted` | Wallet refund credit posts | `tenant_id`, hashed `customer_ref`, refund reason, amount band, `expires=false` | Finance/product analytics | Exact amount only in finance dashboard. |
| `wallet_expiry_notice_shown` | Customer sees expiry notice | `tenant_id`, hashed `customer_ref`, expiry date, amount band, channel, notice_version | Product analytics | No exact bucket ID. |
| `wallet_freeze_changed` | Account freeze/unfreeze commits | `tenant_id`, hashed `customer_ref`, old/new status, actor type, reason code | Support/risk analytics | No support note text. |
| `wallet_manual_credit_requested` | Manual credit request created | `tenant_id`, hashed `customer_ref`, source, amount band, approval_required, reason code | Support/finance analytics | No evidence contents. |
| `wallet_manual_credit_posted` | Manual credit posts | `tenant_id`, hashed `customer_ref`, source, amount band, approval_required, approval SLA band | Support/finance analytics | No approver free text. |
| `wallet_support_reversal_posted` | Support/finance reversal posts | `tenant_id`, hashed `customer_ref`, source transaction type, amount band, reason code | Support/finance analytics | No internal notes. |

Analytics funnels must be defined before production enablement for: wallet exposure to redemption, refund-to-wallet offer to posted refund, manual credit request to posted/rejected, expiry notice to support contact, and freeze to resolution. Funnel dashboards must state that analytics may lag and are not financial records.

### Metric Definitions

Metrics must not use customer IDs, order IDs, refund IDs, idempotency keys, phone numbers, email addresses, or case IDs as labels. Allowed low-cardinality labels are `env`, `tenant_tier`, `operation`, `source`, `status`, `error_code`, `scope`, `severity`, and `worker`.

| Metric | Type | Labels | SLO/Threshold | Owner |
|---|---|---|---|---|
| `wallet_api_latency_ms` | Histogram | `operation`, `status`, `env` | Read p95 <= 250 ms; mutation p95 <= 700 ms | Payments owner |
| `wallet_mutation_total` | Counter | `operation`, `status`, `error_code` | Error-rate P1 if 5xx > 1% for 5 minutes in enabled cohort | Payments owner |
| `wallet_hold_created_total` | Counter | `status`, `source` | Alert through stale-hold rules | Payments owner |
| `wallet_hold_capture_total` | Counter | `status` | Any ledger invariant failure is P0 | Payments owner |
| `wallet_hold_release_total` | Counter | `reason_code`, `status` | Release failure > 0 for payment-failure recovery is P1 | Payments owner |
| `wallet_hold_expired_total` | Counter | `status` | Expiry worker DLQ with non-zero amount is P1 | Payments owner |
| `wallet_credit_grant_total` | Counter | `source`, `status` | Production promotional source must remain zero until approved | Product/finance owner |
| `wallet_refund_credit_total` | Counter | `status`, `refund_reason` | Any double-settlement block is P0 | Finance owner |
| `wallet_redemption_total` | Counter | `status` | Capture/release mismatch is P0 | Payments owner |
| `wallet_expiry_swept_total` | Counter | `status` | Failed sweep with amount > 0 is P1 | Finance/support owner |
| `wallet_idempotency_replay_total` | Counter | `operation` | Spike > 3x baseline for 15 minutes is P2 risk review | Payments/risk owner |
| `wallet_idempotency_conflict_total` | Counter | `operation` | Any production conflict burst > 10 in 5 minutes is P1 | Security owner |
| `wallet_tax_treatment_block_total` | Counter | `source` | Any production blocked treatment attempt is P1 until policy approved | Tax/finance owner |
| `wallet_promotional_grant_block_total` | Counter | `reason_code` | Used to monitor fraud/policy blocks | Risk owner |
| `wallet_manual_credit_requested_total` | Counter | `status`, `approval_required` | Approval SLA breach P1 when oldest pending > approved SLA | Support/finance owner |
| `wallet_reconciliation_mismatch_total` | Counter | `scope`, `severity` | Any non-zero money mismatch is P0 | Finance/SRE owner |
| `wallet_reconciliation_mismatch_paise` | Gauge | `scope`, `severity` | Any value > 0 is P0 | Finance/SRE owner |
| `wallet_double_refund_risk_total` | Counter | `source` | Any increment is P0 and blocks affected refund workflow | Finance owner |
| `wallet_ledger_invariant_failure_total` | Counter | `operation` | Any increment is P0 and blocks wallet writes for affected tenant | Payments/SRE owner |
| `wallet_outbox_dlq_total` | Counter | `event_name`, `severity` | P0 for money events; P1 for non-money events | SRE owner |
| `loyalty_tier_recomputed_total` | Counter | `status` | Must not correlate with balance mutation | Product owner |
| `loyalty_tier_changed_total` | Counter | `old_tier`, `new_tier` | Disabled until loyalty approved | Product owner |

### Dashboards

- `Wallet Ledger Health`: ledger invariant failures, reconciliation mismatch count/paise, outbox DLQ, blocked writes, and affected tenant count.
- `Wallet Refund Safety`: refund credit totals, provider refund overlap, double-settlement blocks, refund reconciliation lag, and affected refund intents.
- `Wallet Checkout Holds`: hold create/capture/release/expiry counts, stale holds, order recovery age, and capture failures.
- `Wallet Support Finance`: manual credit requests, approval SLA, freeze/unfreeze counts, reversals, and export status.
- `Wallet Analytics Funnel`: exposure, opt-in, redemption, refund-to-wallet, expiry notice, freeze, manual credit, and support reversal funnels with privacy-safe dimensions.

### Alerts And Runbook Hooks

| Severity | Condition | Threshold | Owner | Required Runbook Action |
|---|---|---|---|---|
| P0 | Ledger invariant failure | Any increment or failed invariant assertion | Payments/SRE | Safe-disable new wallet writes for affected tenant, snapshot rows, run ledger reconciliation, page finance. |
| P0 | Non-zero money reconciliation mismatch | `wallet_reconciliation_mismatch_paise > 0` | Finance/SRE | Open finance incident, block affected account writes, produce mismatch report, require reversal/compensation decision. |
| P0 | Double refund risk | Any provider plus wallet settlement above approved refund amount | Finance/payments | Freeze affected refund intent, block provider retry, create finance case, no automatic money movement. |
| P0 | Money event outbox DLQ | Any DLQ for captured, refund credited, reversal, or mismatch event | SRE/payments | Pause dependent workflow, replay after root cause, verify consumer idempotency. |
| P1 | Stale holds | Holds older than 30 minutes exceed 10 holds or 50000 paise in an enabled tenant | Payments/support | Run hold aging reconciliation and release only through wallet API. |
| P1 | Refund reconciliation lag | Oldest unreconciled refund intent > 15 minutes | Finance/payments | Run refund settlement reconciliation and block new wallet-routed refunds if lag continues. |
| P1 | Expiry sweeper DLQ | Any failed expiry job with non-zero amount | Finance/support | Stop expiry sweeper, verify skipped held buckets, rerun idempotently. |
| P1 | Manual credit approval SLA | Oldest pending approval exceeds approved production SLA; internal default 4 business hours | Support/finance | Escalate approver, block new high-value requests if queue cannot be staffed. |

## Testing Plan

### Unit Tests

- Reject zero, negative, non-integer, non-INR, and decimal money values.
- Enforce `refund_original` no-expiry.
- Allocate buckets in required redemption order.
- Reject invalid hold and transaction transitions.
- Reject unbalanced journal legs.
- Block unapproved `discount_before_tax`.
- Require two-person approval above threshold.
- Prove loyalty tier calculation does not mutate balance.

### Integration Tests

- RLS denies cross-tenant wallet rows.
- Account row lock prevents concurrent double spend.
- Hold create/capture/release/expiry is atomic.
- Idempotency replay and V2-004 `idempotency.key_reuse` conflict behavior are covered.
- Wallet refund credit cannot duplicate provider refund for same amount.
- Manual credit posts only after distinct approver when required.
- Freeze blocks holds but permits refund-original credit.
- Reconciliation recomputes projections.
- Refund preference changed while a refund intent is pending does not alter the pending intent; it applies only to future refund decisions.
- DPDP erasure case tokenizes direct identifiers while retaining ledger, tax, refund, and audit evidence required by retention policy.
- Safe-disable with open holds blocks new wallet entry points while preserving hold release, reconciliation, audit, export, and support recovery.
- Tenant suspension with pending `refund_original` credits blocks promotional/manual credits but still allows approved refund obligations or approved non-wallet fallback.

### Contract Tests

- OpenAPI includes every route in the endpoint matrix, request schema, response schema, examples, error codes, auth scopes, idempotency requirements, enums, pagination, and response states.
- Generated clients compile.
- V2-039 fixture includes wallet-eligible amount and tax-treatment handoff.
- V2-012 fixture supports wallet-routed refund intent without provider refund.
- V2-040 fixture consumes wallet tender and wallet discount facts separately.
- AsyncAPI/event fixtures include each domain event, schema version, envelope, payload example, producer, consumer, ordering rule, DLQ behavior, and privacy classification.
- Analytics schema tests verify required payload keys for wallet exposure, opt-in, refund preference change, redemption, refund-to-wallet, expiry notice, freeze, manual credit, and support reversal events.
- Metric tests reject forbidden labels such as customer ID, order ID, refund ID, phone number, email, case ID, and idempotency key.

### E2E Tests

Internal/sandbox only until gates pass:

- Wallet plus provider remainder.
- Wallet full payable with no provider order.
- Checkout fails after hold and hold releases.
- Store-caused cancellation restores wallet source facts.
- Refund-to-wallet posts non-expiring `refund_original`.
- COD refund-to-wallet remains disabled.
- Manual credit below threshold and high-value approval flow.
- Fraud-flagged customer cannot earn promo credit but can receive valid refund-original credit.

### Migration And Rollback Tests

- Forward migration creates tables, constraints, RLS, indexes, enums, and outbox registrations.
- Safe-disable blocks new entry points but preserves reads, release, refund recovery, reconciliation, export, and audit.
- Migration import dry run validates source evidence and remains disabled.
- Large-tenant reconciliation completes in agreed batch window.
- Rollback drill flips all wallet entry flags off, verifies new holds/grants/refund-to-wallet/manual credits are blocked, releases a fixture open hold through the service API, completes reconciliation with zero mismatch, and proves audit/export access remains available.
- Alert drill injects ledger mismatch, double-refund risk, stale hold, expiry DLQ, and manual-credit SLA breach fixtures and verifies P0/P1 routing, dashboard visibility, owner acknowledgement, and runbook completion evidence.
- Compensation drill posts an incorrect internal test credit, reverses it through immutable reversal, verifies balanced journal legs, and verifies analytics/finance events do not duplicate money movement.

### Edge Case Test Matrix

| Edge Case | Deterministic Test |
|---|---|
| Partial wallet use with zero provider amount | Capture full payable from wallet and assert no provider order is created. |
| Provider amount below minimum after wallet application | Hold create fails or caps wallet use according to pricing/payment handoff; no partial hidden charge. |
| Refund preference changes while refund pending | Pending refund method remains fixed; new preference version applies only to future refund decision. |
| Phone change or recycled-phone guard affects wallet lookup | Lookup by old phone fails without existence leak; account remains bound to customer ID. |
| Promotional bucket expires while hold is open | Expiry sweeper skips held amount; capture/release follows hold terminal state. |
| Store-caused cancellation after promotional expiry | Release/reversal restores source facts or posts approved expiry outcome without over-credit. |
| Multiple refund reasons against one mixed-tender order | Wallet reversal and provider refund totals cannot exceed approved refund amount. |
| Manual credit approved after requested expiry | Approval rejects expired request or posts with approved future expiry only. |
| Account frozen while hold is open | Existing hold can capture/release according to order recovery; new holds and promo grants are blocked. |
| Tenant wallet flag disabled while holds are open | New entry points fail; existing hold release/reconciliation/recovery remains allowed. |
| Tenant suspended while refund-original credits are pending | Promotional/manual credits blocked; approved refund-original posting or fallback remains controlled and audited. |
| DPDP erasure request with financial/tax retention obligations | Direct identifiers are tokenized while retained ledger/tax/audit rows stay queryable by authorized finance role. |
| Migration import missing source expiry | Import dry run fails and writes no wallet value. |
| Loyalty downgrade during active campaign | Tier snapshot changes do not mutate wallet balance; campaign eligibility uses snapshot version. |
| Idempotency key reuse after retention expiry | Request fails closed or requires new key according to retained idempotency policy; no duplicate posting. |
| Clock skew between API, worker, database, and app | Server/database time controls expiry and hold TTL; client time is ignored. |

## Acceptance Criteria

- The status line says `sandbox/internal implementation ready only; production blocked`, and no section claims production readiness while blocked decisions remain unresolved.
- OQ-001, OQ-009, V2-044-OQ-001, V2-044-OQ-003, V2-044-OQ-004, and V2-044-OQ-005 remain production gates unless formally resolved with owner approval and linked evidence.
- Official RBI/payment/GST/CBIC/PhonePe PG sources are rechecked at release time.
- Every wallet table has tenant RLS and negative tests.
- Every mutation has idempotency replay and V2-004 `idempotency.key_reuse` tests.
- Journal, bucket, hold, and projection invariants pass under concurrency.
- `refund_original` cannot expire in schema, service validation, and sweeper tests.
- Tax policy fails closed when not approved.
- Refund-to-wallet cannot double-settle against provider refund.
- Manual support actions require capabilities, step-up, reason, audit, and two-person approval above threshold.
- Every endpoint in the API matrix has OpenAPI request and response schemas, auth scopes, idempotency header behavior, examples, stable errors, and generated-client contract tests.
- Every event in the event matrix has schema version, producer, consumer, payload example, ordering/idempotency behavior, DLQ behavior, ownership, and privacy classification.
- Analytics taxonomy covers wallet exposure, opt-in, refund preference change, wallet redemption, refund-to-wallet, expiry notice, freeze, manual credit, and support reversal events.
- Metrics have owners, allowed labels, forbidden label tests, SLOs, alert thresholds, and dashboard links.
- Production approval artifacts identify approver role, named approver, approval timestamp, artifact URI, policy/version reviewed, and explicit go/no-go result for legal/tax, finance/accounting, product, support, security, payments provider, SRE, and release.
- Rollback drill evidence includes flag-disable proof, open-hold recovery, refund recovery, reconciliation with zero unexplained mismatch, event DLQ handling, support script execution, finance sign-off, and post-drill defect list.
- No production cohort can be enabled until cohort size/caps, monitoring window, abort thresholds, support staffing hours, and compensation authority are approved and linked in the release gate.

## Rollout Plan

1. Keep all wallet flags disabled globally and per tenant.
2. Implement schema, constraints, RLS, enum registry, OpenAPI, generated clients, event fixtures, and invariant tests.
3. Run ledger, RLS, idempotency, concurrency, reconciliation, and fake adapter tests in CI.
4. Run official source review for RBI PPI, GST/CBIC, DPDP, and PhonePe PG docs before release.
5. Enable internal/sandbox fake checkout and refund tests only.
6. Enable internal read-only staff accounts with zero balances only after audit and export placeholders pass.
7. Enable internal low-value manual goodwill only after approval workflow is proven.
8. Do not enable checkout redemption, refund-to-wallet, loyalty, promotional credits, migration import, or production manual tools until gates pass.
9. Production cohort rollout requires legal/finance/product/support approval, upstream integration evidence, smoke, dashboards, alerts, and rollback proof.

### Feature Flags

All flags default false globally and per tenant:

- `wallet.enabled`
- `wallet.customer_surface_enabled`
- `wallet.checkout_redemption_enabled`
- `wallet.refund_to_wallet_enabled`
- `wallet.cod_refund_to_wallet_enabled`
- `wallet.promotional_credits_enabled`
- `wallet.manual_credit_enabled`
- `wallet.loyalty_tiers_enabled`
- `wallet.migration_import_enabled`
- `wallet.accounting_export_enabled`
- `wallet.legal_tax_policy_approved`

Safe-disable sets every entry flag false while preserving wallet reads for authorized roles, hold release, refund recovery, reconciliation, audit, accounting export, and support recovery.

### Production Gate Checklist

Each production gate must be recorded in a release checklist row with `gate_id`, `owner_role`, named approver, approval timestamp, artifact URI, reviewed policy/version, explicit go/no-go, and expiry/review date.

| Gate | Owner | Required Artifact | Exit Criteria |
|---|---|---|---|
| Legal/payment classification | Finance/legal owner | Signed RBI/payment classification memo and release-time source review | Closed-loop constraints approved or production remains blocked. |
| Tax/GST/accounting | Tax/GST and finance owners | GST/CBIC treatment memo, chart-of-accounts mapping, export sample, credit-note handling | Every credit source maps to tender/discount/accounting treatment or is disabled. |
| Product policy | Product owner | Approved refund preference copy, expiry notices, loyalty deferral/enabled decision, cohort plan | Customer choices and disclosures approved; unresolved OQ defaults documented. |
| Support operations | Support owner | Staffing schedule, thresholds, escalation matrix, support scripts, manual authority policy | Case workflow and approval SLA staffed for full monitoring window. |
| Security/privacy | Security owner | Threat model, DPDP retention/export mapping, audit review, fraud control review | Protected actions fail closed; privacy constraints verified. |
| Payments/refunds | Payments provider owner | V2-012/V2-038 integration evidence, provider refund blocking proof, mixed-tender refund tests | No double-settlement path remains. |
| Observability/SRE | SRE owner | Dashboard links, alert routing proof, alert drill output, DLQ replay proof | P0/P1 alerts route to owners and runbooks within SLA. |
| Rollback/finance recovery | Release and finance owners | Rollback drill report, reconciliation report, compensation drill output | Safe-disable and recovery finish with zero unexplained mismatch. |
| Release approval | Release owner | Production readiness checklist linking all prior gates | Explicit go for named tenant/cohort only. |

### Production Cohort And Monitoring Requirements

Production cohort sizing and caps are a blocked decision until product, finance, support, and release owners approve exact values. The release checklist must include tenant IDs, maximum customer count, maximum wallet liability exposure, maximum manual credit amount, maximum refund-to-wallet amount, rollout start/end time, monitoring window, staffed support hours, and abort owner. Without those values, production flags remain false.

Minimum abort thresholds, regardless of cohort size:

- Abort immediately on any P0 wallet alert.
- Abort immediately on any non-zero unexplained reconciliation mismatch.
- Abort immediately on any provider plus wallet double-settlement risk.
- Abort if alert routing, dashboard ingestion, audit logging, or outbox dispatch is degraded during the cohort.
- Abort if support/finance staffing is unavailable during approved coverage hours.
- Abort if refund reconciliation lag exceeds 15 minutes twice in the monitoring window.
- Abort if stale holds exceed the P1 threshold and cannot be cleared through the service API.

The post-launch monitoring window must be at least 72 hours after any production wallet money movement unless the release owner signs a stricter gate. Dashboards must be reviewed at launch, hourly for the first 8 hours, then at least every 4 hours through the monitoring window.

### Rollback And Compensation Runbook

Rollback is a safe-disable and recovery procedure, not a ledger deletion.

1. Release owner declares wallet rollback and records incident ID, affected tenant IDs, start time, and reason.
2. SRE disables `wallet.checkout_redemption_enabled`, `wallet.refund_to_wallet_enabled`, `wallet.promotional_credits_enabled`, `wallet.manual_credit_enabled`, `wallet.migration_import_enabled`, and customer/operator write surfaces for affected tenants.
3. Wallet reads, audit, reconciliation, hold release, refund recovery, and finance export remain available.
4. Payments owner snapshots open holds, pending refund credits, pending manual approvals, outbox DLQ, and reconciliation cursors.
5. Payments owner releases or captures open holds only through idempotent wallet APIs according to authoritative V2-003/V2-012 order state.
6. Finance owner runs ledger projection, refund settlement, hold aging, expiry, and accounting reconciliation.
7. Any incorrect credit/debit is corrected only through immutable reversal or compensating transaction with reason, approval, and audit.
8. Any provider/wallet double settlement remains a finance incident; no automatic debit from wallet or provider retry is allowed without finance/legal approval.
9. Support owner publishes approved customer/support script for visible customer impact and opens cases for affected accounts.
10. SRE replays or quarantines outbox DLQ after consumer idempotency is verified.
11. Finance and release owners sign the rollback completion record only after zero unexplained mismatch remains and all affected accounts have a recovery state.

Rollback drill success criteria: all write flags disabled within 10 minutes in test, new entry requests return stable disabled errors, existing holds can be released idempotently, refund recovery path remains usable, reconciliation reports zero unexplained mismatch, P0/P1 alerts fire and route to owners, and audit/export evidence is available to support and finance.

## Implementation Notes

- Use one database transaction for account lock, bucket changes, transaction insert, journal legs, projection update, idempotency record, audit row, and outbox row.
- Lock `wallet_account` before allocating, capturing, releasing, expiring, or reversing bucket value.
- Do not use Redis/cache reads for balance decisions.
- Do not let UI compute wallet-eligible amount, tax treatment, expiry, or refund method.
- Do not emit customer notifications before source transaction commit.
- Use source-specific idempotency scopes: `wallet_hold`, `wallet_hold_capture`, `wallet_hold_release`, `wallet_refund_credit`, `wallet_credit_grant`, `wallet_manual_credit`, `wallet_reversal`, `wallet_expiry`, and `wallet_reconciliation`.
- Existing ADRs and old specs are evidence only. This file is the V2-044 resolved output for the unblock pass.

## BLOCKED DECISIONS

Production readiness is blocked until these decisions are resolved with named owner approval, artifact URI, and engineering gate evidence. Defaults below are fail-closed implementation defaults only; they are not production approval.

| ID | Owner | Required Decision | Engineering Gate |
|---|---|---|---|
| BD-001 / OQ-001 | Finance/legal/tax | Confirm legal/payment classification and tax/accounting treatment for wallet credits, refund-original balances, promotional credits, refunds, GST invoices, credit notes, and accounting in India. | Keep production wallet, refund-to-wallet, promotional redemption, and accounting export disabled until memo, tax mapping, GL mapping, and release-time source review are linked. |
| BD-002 / OQ-009 | Founder/product | Confirm whether wallet and loyalty are pilot-essential or deferred. | Wallet and loyalty remain non-pilot-blocking and production flags stay false until product signs the pilot/rollout decision. |
| BD-003 / V2-044-OQ-001 | Legal/product/finance | Decide whether refund-original wallet credits can remain non-cash-out forever after explicit opt-in, or whether reverse-to-original must remain available. | Prepaid refunds default to original method; refund-to-wallet production remains disabled until customer control, disclosure, and fallback rules are approved. |
| BD-004 / V2-044-OQ-003 | Finance/legal/tax | Decide which credit sources reduce taxable value versus act as payment tender only. | `discount_before_tax` and all promotional redemption remain blocked until source-specific treatment is approved by V2-040 and finance/tax. |
| BD-005 / V2-044-OQ-004 | Product/legal/support | Approve expiry defaults, reversal grace, reinstatement rules, and customer notice content/timing. | Expirable customer-facing credits and expiry notices remain internal/sandbox only until approval and notification tests pass. |
| BD-006 / V2-044-OQ-005 | Support/finance | Approve manual credit thresholds, roles, staffing hours, approval SLA, emergency authority, and compensation authority. | Production manual credit, support reversal, and emergency override tools remain disabled until staffed workflow and alert drill pass. |
| BD-007 | Product/finance/support/release | Approve production cohort tenant IDs, customer count, liability caps, max refund-to-wallet amount, max manual credit amount, monitoring window, and abort owner. | No production cohort can start until the release checklist contains exact caps and owners. |
| BD-008 | Finance/release/SRE | Approve rollback drill evidence and financial compensation runbook for real production money movement. | Production money movement remains blocked until safe-disable, open-hold recovery, refund recovery, reconciliation, DLQ replay, and compensation drills pass. |

## Open Questions

| ID | Question | Owner | Default If Unanswered |
|---|---|---|---|
| OQ-001 | Confirm legal/tax treatment for wallet credits, refund-original balances, promotional credits, refunds, GST invoices, credit notes, and accounting in India. | Finance/legal/tax | Keep production wallet, refund-to-wallet, promotional redemption, and accounting export disabled. |
| OQ-009 | Confirm whether wallet and loyalty are pilot-essential or deferred. | Founder/product | Keep wallet and loyalty deferred and non-pilot-blocking. |
| V2-044-OQ-001 | Can refund-original credits remain non-cash-out forever after opt-in, or is reverse-to-original required? | Legal/product/finance | No cash-out API; prepaid refunds default original method. |
| V2-044-OQ-002 | What is the approved COD refund path when wallet is disabled/unapproved? | Product/operations/legal | V2-038 manual fallback; no forced wallet refund. |
| V2-044-OQ-003 | Which credit sources reduce taxable value vs payment tender only? | Finance/legal/tax | `refund_original` tender only; promotional reduction blocked. |
| V2-044-OQ-004 | What expiry defaults, reversal grace, and customer notices are approved? | Product/legal/support | Internal non-production defaults only. |
| V2-044-OQ-005 | What manual thresholds, roles, staffing hours, and emergency authority are approved? | Support/finance | Internal threshold 50000 paise; production disabled. |
| V2-044-OQ-006 | Are delivery, handling, packaging, or 3PL pass-through charges wallet-eligible? | Finance/legal/product | Exclude third-party pass-throughs and rider tips. |
| V2-044-OQ-007 | What tier labels, thresholds, grace, and cashback formulas are approved? | Product/finance | Loyalty disabled. |
| V2-044-OQ-008 | Can support reinstate expired promotional credits? | Support/finance/legal | Reinstatement requires immutable reversal and two-person approval. |
| V2-044-OQ-009 | Is migration import required and what evidence proves balances? | Finance/operations | No import path enabled. |

## Definition Of Done

- Limited internal implementation has passing ledger, RLS, idempotency, concurrency, tax fail-closed, no double refund, and reconciliation tests.
- All wallet flags remain disabled by default.
- No production wallet action can bypass tenant isolation, idempotency, ledger balancing, tax-policy validation, capability checks, or audit.
- OpenAPI, AsyncAPI/event, analytics, metrics, audit, rollback, support, finance export, and privacy contracts have fixtures and deterministic tests for internal/sandbox implementation.
- Official source references are rechecked at release time and linked in implementation review.
- Production readiness can be claimed only after every `BLOCKED DECISION` is resolved, legal/finance/product/support/security/payments/SRE/release approvals are linked, upstream dependency readiness is proven, production smoke passes, dashboards and alerts are live, support runbooks are staffed, and rollback/compensation evidence is signed.
