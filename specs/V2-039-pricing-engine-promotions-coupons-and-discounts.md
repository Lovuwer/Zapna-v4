spec_id: V2-039
title: Pricing Engine, Promotions, Coupons, and Discounts
contract_status: Blocked - local contract repaired, global gates still required
production_enablement_status: Gated
source_v2_spec: specs_v2/V2-039-pricing-engine-promotions-coupons-and-discounts.md
worker_source: blocked_unblock_work/V2-039
generated_at: 2026-06-13

# V2-039: Pricing Engine, Promotions, Coupons, and Discounts

## Status

contract_status: Blocked - local contract repaired, global gates still required

production_enablement_status: Gated - finance/legal tax approval, campaign budget owner approval, adjacent integration evidence, and production smoke required

This repaired spec is the canonical V2-039 target file, not an overlay. It addresses the local pricing, promotion, coupon, data, API, event, abuse, test, and runbook gaps identified for V2-039, but implementation and production rollout remain blocked until the explicit dependency evidence and approval gates in this file are accepted.

## Owner

Commerce platform owner.

Required production approvers: finance/legal tax owner, campaign budget owner, catalog owner, checkout/order owner, payments/settlement owner, fraud/risk owner, and SRE/release owner.

## Summary

V2-039 owns the server-side pricing pipeline that turns authoritative cart/listing snapshots into customer payable totals and settlement-facing discount facts. It evaluates tenant-funded MVP promotions, validates coupons without enumeration leaks, locks promotion budgets atomically, allocates discounts to lines at paise precision, enforces MRP caps, keeps MRP display as projection only, calls V2-040/V2-056 tax snapshot interfaces after discount allocation, and freezes immutable pricing snapshots for checkout, payment, invoicing, refunds, substitutions, and reporting.

The local contract below is detailed enough for engineering estimation and review. Engineering start and production enablement remain gated by the blocked decisions, dependency evidence, approvals, and smoke evidence listed later in this spec.

## Problem

Checkout pricing combines catalog authority, MRP compliance, promotion budget exhaustion, coupon abuse, weighted quantity rounding, tax snapshot ordering, payment totals, refunds, and settlement. If any part is recomputed by clients, search, payment, invoice, or settlement code, orders can undercharge, overcharge, leak coupon existence, exceed campaign budgets, or produce unreconcilable finance facts.

V2-039 provides one deterministic server authority for pricing and promotion facts while leaving tax law, payment execution, restricted sale eligibility, and cold-chain rollout to their owning specs.

## Goals

- Produce authoritative preview and frozen checkout pricing for storefront orders.
- Persist all money as integer paise.
- Enforce packaged-goods MRP cap and keep MRP projection separate from promotion savings.
- Support tenant-funded flat/percent cart, flat/percent item, category, and free-delivery promotions.
- Support coupon apply/remove/freeze with idempotency, usage caps, rate limits, and generic ineligible responses.
- Reserve, commit, release, clean up, and reconcile promotion budgets atomically.
- Allocate discounts exactly to line items using deterministic paise math.
- Create net-of-discount tax snapshot inputs and consume V2-040/V2-056 tax quote or pin identifiers.
- Preserve listing version, MRP, pack, UOM, quantity, tax input, promotion, coupon, and funding snapshots.
- Emit settlement facts that distinguish MRP projection, tenant-funded discount, platform-funded discount fields kept disabled until approval, delivery discount, and line allocation.
- Define APIs, states, jobs, permissions, tests, metrics, alerts, and rollout gates specific to pricing.

## Non-Goals

- GST invoice numbering, IRP submission, B2C QR, credit-note issuance, or legal tax interpretation. V2-040/V2-056 own those.
- Payment provider order/capture/refund/transfer/reversal execution. V2-012 owns those.
- ONDC quote, order, promotion, or settlement behavior.
- Wallet, loyalty points, cashback, gift cards, PPI, or refund-to-wallet.
- Subscription recurring pricing.
- Surge pricing or tipping.
- Restricted SKU sale eligibility and state-wise legal sale rules.
- Cold-chain SLA activation or rider/operator readiness decisions.
- Client-side promotion math or search-authorized pricing.
- Platform-funded or platform-global production enablement before finance/legal and campaign budget owner approval.

## Users And Personas

- Customer: views item price, MRP projection, coupon outcome, promotional savings, payable total, and price-change prompts.
- Anonymous customer/session: may preview and apply coupons with stricter limits; private customer-segment promotions require re-quote after login.
- Store operator or manager: creates tenant promotions, pauses campaigns, views usage, and cannot mutate frozen snapshots.
- Store owner or finance operator: reviews promotion spend, funding split, and reconciliation.
- Platform commerce admin: manages platform/global definitions behind disabled flags and high-risk approvals.
- Support operator: explains coupon rejection, price changes, refunds, and adjustments without editing pricing rows.
- Fraud/risk system: consumes coupon and promotion abuse signals; V2-043 owns risk decisions.
- Checkout/order system: calls preview, freeze, release, commit, and adjustment-price APIs.
- Payment/settlement system: consumes frozen payable totals and funding allocations without recomputation.
- Tax/invoice system: consumes net-of-discount line inputs and tax snapshot references.

## Assumptions

- INR is the only currency for V2-039.
- Money columns use integer paise in `BIGINT`.
- Quantity API payloads use strings or fixed base-unit integers; JSON floats are rejected.
- V2-024 supplies authoritative listing snapshots for price, MRP, pack, UOM, listing version, outlet, quantity precision, HSN/GST hints, restricted markers, and cold-chain class.
- V2-039 never trusts search, client cache, ERP mirror, or payment provider dashboard as pricing authority.
- V2-003 owns checkout intent, order state, reservation, order adjustment events, and stock release.
- V2-012 consumes V2-039 frozen totals and funding allocations without recomputation.
- V2-040/V2-056 own tax quote, tax rate pinning, rate drift, invoice, credit-note, and legal production gates.
- V2-048 flags default off for rollout paths and cannot bypass MRP cap, budget locking, tenant isolation, audit, or recovery.
- V2-050, V2-051, and V2-052 provide API compatibility, event schemas, and audit retention.

## Dependencies

### Implementation Interfaces

| Spec | Required Interface |
|---|---|
| V2-003 | Checkout intent/order IDs, reservation state, stock release on pricing failure, order adjustment events. |
| V2-004 | Tenant context, RLS, shared idempotency, API envelope, migration conventions, service principals. |
| V2-012 | Frozen total consumption, payment failure callbacks, refund and settlement ledgers. |
| V2-024 | Listing snapshot, MRP, pack/UOM, quantity precision, HSN/GST hints, restriction/cold-chain markers. |
| V2-026 | Capabilities, step-up, two-person approvals, service principal model. |
| V2-040 | Tax quote/invoice consumption of V2-039 net-of-discount tax inputs. |
| V2-043 | Coupon and promotion abuse signals and risk holds. |
| V2-048 | Pricing flags and kill switches. |
| V2-050 | Problem envelope, route namespace, generated client compatibility. |
| V2-051 | Event schema registry for pricing, promotion, coupon, and budget events. |
| V2-052 | Audit retention and redaction classes. |
| V2-056 | GST rate pinning and rate-change reconsent interface. |
| V2-059 | Substitution and partial-fulfillment adjustment semantics. |

### Production Gates

The same dependencies remain production gates until their implementation evidence passes. Finance/legal approval, campaign budget owner approval, adjacent integration evidence, and production smoke evidence are implementation and production gates for any money-bearing rollout. Tenant-funded or platform-funded production campaigns cannot be enabled from this spec alone.

## Source Of Truth, Write Paths, And Recovery Boundaries

### Source Of Truth

- Authoritative current sale price, verified MRP, pack, UOM, outlet, listing version, quantity precision, HSN/GST hints, restriction marker, and cold-chain class come only from V2-024 listing snapshots loaded server-side at preview and freeze.
- Authoritative promotion and coupon eligibility, reward calculation, budget reservation, discount allocation, coupon attempt state, and promotion application state are V2-039 database rows and immutable snapshot revisions.
- Authoritative checkout payable total is the frozen `pricing_snapshot` plus tax snapshot references created during freeze. V2-012, V2-040, V2-056, settlement, support, and reporting consume these frozen facts and must not recompute discounts from current promotions.
- Authoritative tax law, invoice, credit note, and tax-rate drift decisions stay with V2-040/V2-056. V2-039 stores their returned identifiers and failure codes only.
- HSN/GST values received from listing snapshots, ERP imports, stock lists, GST software exports, or support notes are tax hints only inside V2-039. They remain raw evidence snapshots for reconciliation and cannot overwrite V2-056 normalized HSN, rate profile, official source reference, or approval state.
- Short HSN values, merchant GST rates, ERP tax codes, and GST software export values are preserved as raw hints with `hsn_precision_digits` and `source_hsn_kind`. They may seed V2-056 review/backfill queues, but they cannot make a line sellable, change the taxable base, or replace official-source-backed tax refs without an approved V2-056 product tax profile.
- Redis, search, storefront clients, ERP mirrors, payment provider dashboards, analytics stores, and support notes are never pricing authority.

### Release-Cut Build-Start Patch - 2026-06-16

QR attribution and preferred-store suggestions are commerce-routing hints only. They cannot alter pricing, promotion eligibility, coupon eligibility, cart totals, tax inputs, checkout rules, budget reservations, or settlement-facing discount facts. Any QR-entered flow must still run the same V2-039 preview and freeze pipeline against canonical V2-024 listing snapshots, V2-003 checkout/reservation state, and V2-040/V2-056 tax interfaces before a frozen money-bearing snapshot can exist.

BYO ERP prices, MRP, GST, HSN, stock-list exports, and support notes are hints only. They may be retained as raw evidence or review inputs, but V2-039, V2-040, and V2-056 canonical sources own every money-bearing freeze, taxable input, tax reference, invoice/credit-note dependency, and checkout total. BYO ERP data cannot overwrite canonical pricing rows, promotion rows, cart totals, tax facts, or checkout rules.

### State-Changing Write Paths

| Write Path | Actor | Source Transaction | Audit Event | Rollback/Recovery |
|---|---|---|---|---|
| Preview quote | Customer/session through storefront API | `pricing_quote` and `pricing_quote_line` insert/update by idempotency key | `pricing.quote.previewed` plus coupon attempt when code provided | Expire quote; no money state to roll back. |
| Coupon apply/remove | Customer/session through storefront API | `coupon_attempt` append plus `coupon_intent` upsert by idempotency scope | `coupon.intent_changed` and `coupon.apply_attempted` | Reapply same idempotency result or remove intent; no raw code exposure. |
| Freeze pricing | Checkout service principal | Single freeze transaction that validates listing versions, evaluates promotions, reserves budgets, obtains tax snapshot refs, then inserts immutable snapshot rows | `pricing.snapshot_frozen`, `promotion.budget_reserved`, `promotion.applied` | Fail closed before payment order; release budget and request V2-003 stock compensation on failure. |
| Commit budget | Order/payment service principal after captured payment/order success | Conditional transition from `reserved` to `committed` | `promotion.budget_committed` | Terminal; correction requires append-only finance adjustment, never row mutation. |
| Release budget | Checkout/payment service principal after checkout cancel/payment failure | Conditional transition from `reserved` to `released` | `promotion.budget_released` | Idempotent retry; if payment captured, create finance case and do not release. |
| Promotion create/schedule/pause | Tenant operator/owner or platform admin with capability and step-up where required | Versioned `promotion_definition` insert/update by lifecycle state | `promotion.definition_changed` | Pause/end future eligibility; active versions are cloned, not edited. |
| Reconcile/correct ledger | Finance worker or approved finance operator | Append-only `promotion_budget_ledger` and `settlement_promotion_ledger` correction rows | `promotion.reconciliation_case_opened` or `promotion.reconciliation_corrected` | Two-person approval for corrections that change tenant/platform payable facts. |

All money-bearing writes require a V2-052 audit row in the same transaction or transactional outbox unit. If the audit row cannot be persisted, the write fails closed. Rollback flags may stop new preview, coupon, and promotion application, but must keep commit, release, reconcile, read-only usage, support explanation, and audit replay paths live.

## User Journeys

1. Customer opens checkout preview. Server loads V2-024 listing snapshots, validates MRP/quantity/pack constraints, evaluates eligible tenant-funded promotions and coupons, calls tax snapshot interface as needed, and returns a quote with MRP projection separated from promotion savings.
2. Customer applies a coupon. Server normalizes the code, records a coupon attempt, applies rate limits, returns a generic ineligible response for invalid/private/ineligible cases, and records an idempotent coupon intent for the checkout.
3. Customer confirms checkout. V2-003 creates or reuses checkout intent and reservation, V2-039 recomputes pricing, locks budget rows atomically, freezes pricing snapshot rows, calls tax snapshot interface, and V2-012 creates the payment order from the frozen total.
4. Payment fails or checkout cancels. V2-003/V2-012 call V2-039 release. Budget reservations and applications are released idempotently.
5. Payment/order succeeds. V2-039 commits promotion applications to spent, emits events, and exposes settlement promotion ledger rows.
6. Store-caused removal, lower actual weight, or substitution occurs. V2-003/V2-059 emits an order adjustment event. V2-039 prices the delta against frozen original facts and produces refund/tax/discount deltas without mutating original snapshots.
7. Operator creates a tenant promotion. Server validates grammar, schedule, budget, funding source, eligible listings/categories, restriction/cold-chain exclusions, approval needs, and owner capabilities before scheduling.

## Functional Requirements

### Pricing Authority

- FR-001: V2-039 is the only module that computes storefront promotion discounts, coupon effects, discount allocation, promotion budget usage, and final discount-bearing pricing snapshots.
- FR-002: Preview creates a non-binding `pricing_quote` with `pricing_quote_id`, `quote_hash`, `quote_version`, `expires_at`, and line source versions.
- FR-003: Freeze creates immutable `pricing_snapshot` rows per checkout intent/order revision. Later changes create new revisions.
- FR-004: Payment, invoice, refund, settlement, substitution, and reporting flows reference `pricing_snapshot_id` and snapshot line IDs instead of recomputing from current data.
- FR-005: Mutating pricing APIs use V2-004 `idempotency_record (tenant_id, scope, key)` with server canonical `request_hash`: same `Idempotency-Key` plus same `request_hash` replays the stored response; same key plus different `request_hash` returns HTTP 409 `idempotency.key_reuse`.

### Money, MRP, Quantity, And Pack Rules

- FR-006: All persisted money uses integer paise; negative line totals are forbidden.
- FR-007: Packaged items requiring MRP fail closed when MRP is missing, unverified, non-positive, or lower than selling price.
- FR-008: MRP strike-through is `mrp_projection`; it is not `discount_paise`, not a reward, not budget usage, not coupon savings, and not a settlement discount.
- FR-009: Weighted and loose quantities must preserve decimal string, scale, UOM, and base-unit integer where available. JSON numeric floats are rejected.
- FR-010: Weighted line money is rounded deterministically at line level using integer paise and declared base unit.
- FR-011: Higher picked weight cannot increase payable automatically. Lower picked weight creates an adjustment/refund delta.

### Promotion Scope

- FR-012: MVP reward types are `flat_off_cart`, `percentage_off_cart` with max cap, `flat_off_item`, `percentage_off_item`, `category_discount`, and `free_delivery`.
- FR-013: BOGO and same-SKU multi-buy remain disabled until a later reward schema activation and tests.
- FR-014: `wallet_credit`, `cashback`, `loyalty_points`, `subscription_discount`, `surge_discount`, `tip_discount`, `mrp_display`, and ONDC rewards are invalid V2-039 reward types.
- FR-015: Tenant promotions apply only to their tenant, allowed outlets, channel, and eligible listing/category scope.
- FR-016: Platform/global promotion definitions may be represented but are checkout-ineligible unless `pricing.platform_funded_promos_enabled` and `pricing.global_promos_enabled` are enabled after approvals.
- FR-017: Restricted and cold-chain lines are excluded from promotion eligibility and coupon allocation unless V2-046/V2-059 gates explicitly mark the line eligible.
- FR-018: Active promotions cannot be edited in place. Operators clone/version, schedule the new version, or pause/end future eligibility.

### Promotion Grammar

Each `promotion_definition` version stores a validated JSON document with this logical schema. Unknown fields fail validation unless added through a versioned schema migration.

| Field | Type | Required | Rules |
|---|---|---|---|
| `schema_version` | string | Yes | `promotion_rule.v1` for MVP. |
| `promotion_version_id` | UUID | Yes | Immutable ID for this version. |
| `owner_scope` | enum | Yes | `tenant`, `platform`, or `global`; platform/global checkout eligibility stays flag-gated. |
| `funding_source` | enum | Yes | `tenant`, `platform`; `platform` is disabled until approvals. |
| `priority_rank` | integer | Yes | 1 is highest priority; unique per tenant/outlet/effective window after schedule. |
| `channel_scope` | array enum | Yes | MVP allows `storefront`; empty arrays are invalid. |
| `outlet_ids` | array UUID | Yes | Tenant outlet IDs only; no cross-tenant IDs. |
| `starts_at`, `ends_at` | timestamp | Yes | DB time; `ends_at` must be after `starts_at`; timezone stored for budget period only. |
| `eligibility` | object | Yes | May include `min_subtotal_paise`, `listing_ids`, `category_ids`, `customer_segment_ref`, `first_order_only`, and `excluded_listing_ids`. |
| `reward` | object | Yes | One MVP reward type plus `value_paise` or `percent_bps`, optional `max_discount_paise`. |
| `caps` | object | Yes | `per_order_paise`, `per_customer_count`, `campaign_budget_paise`, and `budget_period`. |
| `stacking` | object | Yes | `exclusion_group`, `coupon_stack_mode`, and `free_delivery_stack_mode`. |
| `approval` | object | Yes | Required approver roles, approval IDs, expiry, and step-up proof for schedule. |

Reward validation:

- `flat_off_cart`: requires `value_paise > 0` and optional `max_discount_paise` must be absent.
- `percentage_off_cart`: requires `percent_bps` from 1 to 10000 and `max_discount_paise > 0`.
- `flat_off_item`: requires eligible listings/categories and `value_paise > 0`.
- `percentage_off_item` and `category_discount`: require eligible listing/category scope, `percent_bps` from 1 to 10000, and optional `max_discount_paise`.
- `free_delivery`: requires delivery fee line eligibility and `max_discount_paise > 0`; it cannot discount product lines.

### Coupons And Redemption

- FR-019: Coupon lookup normalizes to uppercase ASCII `[A-Z0-9][A-Z0-9_-]{3,31}`. Other input returns the generic ineligible envelope.
- FR-020: Apply, remove, and confirm redemption require an opaque `Idempotency-Key`; V2-004 stores the tenant/operation scope, key, and server canonical `request_hash`.
- FR-021: Every attempt writes `coupon_attempt`, including malformed, invalid, private, ineligible, rate-limited, disabled, and successful outcomes.
- FR-022: Customer-visible coupon failure for invalid/private/ineligible/rate-limited cases uses generic copy and stable problem classes without exposing existence.
- FR-023: Redemption at freeze writes or reuses `coupon_intent` and `promotion_application` rows exactly once for the logical checkout.

### Deterministic Promotion And Coupon Evaluation

Evaluation must use this exact sequence for preview and freeze. Preview may show tentative eligibility, but freeze recomputes from authoritative snapshots and is the only budget-reserving path.

1. Load V2-024 listing snapshots and reject MRP, quantity, pack, tenant, restriction, and cold-chain failures before promotion evaluation.
2. Compute line gross paise from unit price and quantity. Compute `mrp_projection_paise` separately and exclude it from every discount field.
3. Build candidate automatic promotions for the tenant/outlet/channel and filter by schedule, lifecycle, flags, segment, listing/category scope, exclusions, min subtotal, and capability gates.
4. Build coupon candidate only from the current `coupon_intent`; invalid, private, ineligible, disabled, or rate-limited coupon states return generic customer copy and do not enter candidate math.
5. Evaluate eligible line-scope automatic rewards (`flat_off_item`, `percentage_off_item`, `category_discount`) per line. A line may receive at most one line-scope reward; choose the candidate by the tie-breaker below.
6. Evaluate cart-scope automatic rewards (`flat_off_cart`, `percentage_off_cart`) against subtotal after line-scope discounts. A cart may receive at most one cart-scope automatic reward.
7. Evaluate coupon reward after automatic product discounts and before delivery discount. One checkout may have only one applied coupon. MVP coupons may stack after automatic promotions only when both coupon and automatic promotion have `coupon_stack_mode = after_automatic` and no matching `exclusion_group`; otherwise the coupon competes with the cart-scope automatic reward and the best customer saving wins.
8. Evaluate `free_delivery` last against the delivery fee line only. Free delivery stacks with product discounts but cannot reduce product taxable input.
9. Allocate every selected discount to immutable line/application rows using the allocation rules below.
10. Reserve budgets for selected applications during freeze; if any required reservation fails, reject freeze and do not create a payment order.

Stacking matrix:

| Earlier Reward | Later Reward | MVP Behavior |
|---|---|---|
| `percentage_off_item` or `flat_off_item` | `category_discount` on same line | Not stackable; choose one line-scope reward by tie-breaker. |
| Any line-scope reward | Cart-scope automatic reward | Stackable; cart reward base is subtotal after line-scope discounts. |
| Cart-scope automatic reward | Coupon reward | Stackable only when both sides declare `coupon_stack_mode = after_automatic` and no shared `exclusion_group`; otherwise best single reward wins. |
| Product discount | `free_delivery` | Stackable; delivery discount is capped to delivery fee and separate from product discounts. |
| Coupon reward | Another coupon reward | Not stackable; latest applied valid coupon intent replaces the previous unfrozen intent. |
| Tenant-funded reward | Platform-funded/global reward | Not eligible until platform/global flags and approvals are enabled; before then platform/global candidates are ignored. |

Tie-breaker for candidates in the same selection bucket:

1. Higher customer-visible savings in paise.
2. Lower `priority_rank`.
3. Tenant-funded before platform-funded while platform funding is disabled; after platform funding is enabled, lower `funding_precedence_rank` from approved campaign config.
4. Earlier `starts_at`.
5. Lexicographically smaller `promotion_version_id`.

Cap order:

1. Reward formula cap: line/cart/delivery discount cannot exceed eligible remaining gross, and percentage rewards apply `floor(base_paise * percent_bps / 10000)`.
2. Reward `max_discount_paise` cap.
3. Per-order cap.
4. Per-customer or first-order cap.
5. Budget-period available amount at freeze.
6. Final no-negative line guard.

Allocation sequence:

- Line-scope rewards allocate directly to the affected line.
- Cart and coupon rewards allocate across eligible remaining product lines by proportional largest-remainder method: compute floor shares by remaining eligible line gross, then distribute leftover paise one-by-one by largest fractional remainder, then lower `pricing_snapshot_line_id`.
- Delivery rewards allocate only to the delivery fee line.
- Allocation rows must sum exactly to the selected discount. If exact allocation cannot be represented with integer paise, the request fails closed with `pricing.allocation_failed`.

Integer-paise examples:

| Case | Inputs | Expected Result |
|---|---|---|
| Line plus cart plus coupon | Line A gross 10000, line B gross 5000; item promo 10 percent on A capped at 700; cart promo 10 percent capped at 1000; coupon flat 500 and stackable | Item discount A 700. Cart discount base 14300 allocates A 650, B 350. Coupon base 13300 allocates A 325, B 175. Final discounts: A 1675, B 525, total 2200. |
| Equal savings tie | Two cart promos each save 750; promo X priority 20 and promo Y priority 10 | Promo Y wins because savings tie and lower priority rank wins. |
| Free delivery | Product subtotal 20000, delivery fee 3500, free-delivery cap 3000 | Product discounts unchanged; delivery discount 3000; payable delivery fee remains 500. |
| Coupon competes with cart promo | Cart promo saves 900 and coupon saves 1000 but `coupon_stack_mode = exclusive` | Coupon wins; cart promo is not applied or budget reserved. |

### Budget Locking And Settlement

- FR-024: Budget enforcement uses lockable `promotion_budget_period` rows or atomic conditional updates. Aggregate live sums cannot be the enforcement primitive.
- FR-025: Multiple budget rows are locked in deterministic order to avoid deadlocks.
- FR-026: Commit, release, cleanup, and reconciliation are idempotent and cannot both release and commit the same reservation.
- FR-027: Settlement ledger rows distinguish MRP projection, tenant-funded discount, platform-funded discount fields kept disabled until approval, delivery discount, coupon hash, promotion version, budget period, and line allocation.
- FR-028: Settlement close blocks on unresolved promotion budget or funding ledger mismatch.

### Tax Snapshot Interface

- FR-029: V2-039 allocates all discounts before creating taxable line input snapshots.
- FR-030: V2-039 calls V2-040/V2-056 tax quote or rate-pin interface and stores returned `tax_snapshot_id`, `tax_snapshot_hash`, rate source version, official source reference, product tax profile version, and failure problem code.
- FR-031: If tax snapshot creation fails during freeze, freeze fails closed and any stock reservation/budget reservation is released through compensation.
- FR-032: Tax rate drift after payment or before invoice is handled by V2-056/V2-040. V2-039 snapshots remain immutable.
- FR-033: Ambiguous, missing, low-precision, unsupported, or conflicting HSN/GST hints cause tax snapshot creation to return a typed failure such as `hsn_review_required`, `gst_rate_source_missing`, or `tax_profile_not_approved`; pricing may still be previewed only if V2-056 returns a non-money-bearing shadow quote, but freeze/payment capture for the affected item fails closed until approval.

## Non-Functional Requirements

- Preview p95 target: <= 250 ms for carts up to 50 lines excluding tax provider latency.
- Freeze p95 target: <= 500 ms for carts up to 50 lines excluding payment provider calls.
- Budget lock wait p99 target: <= 300 ms during active campaigns.
- All correctness-critical writes use Postgres transactions; Redis is advisory only.
- Metrics must avoid high-cardinality tenant/customer/code labels.
- Logs redact raw coupon codes, raw IPs, payment tokens, bearer tokens, and unnecessary customer PII.
- Failure modes fail closed for MRP cap, tax snapshot, budget lock, tenant isolation, idempotency conflict, and audit write failures.

## Domain Invariants

- MRP projection is not a promotion.
- Selling price for packaged MRP-required goods may not exceed verified MRP.
- Discount allocation must sum exactly to total discount paise.
- A frozen pricing snapshot is immutable.
- Payment and settlement never recompute discounts from current promotions.
- Promotion budgets are enforced atomically at freeze.
- Coupon existence is not leaked through customer-visible responses.
- Restricted/cold-chain lines are non-promotable unless owning gates pass.
- Platform-funded/global promotion flags are off until production approval.
- Rollback cannot disable release, commit, reconcile, or audit recovery paths.
- Raw HSN/GST hints never grant sellability or tax authority. Only V2-040/V2-056 returned tax refs and approved product tax profiles can authorize tax-bearing freeze.

## Data Model

| Entity | Purpose | Key Requirements |
|---|---|---|
| `pricing_quote` | Non-binding preview. | Tenant, checkout/session, quote hash, source versions, expiry, totals, generic coupon states. |
| `pricing_quote_line` | Preview line facts. | Listing snapshot refs, quantity, gross paise, MRP projection, eligible discount base. |
| `pricing_freeze_attempt` | Freeze attempt audit and compensation trigger. | Idempotency, failure problem code, abandoned tax refs, compensation requested, no payable authority. |
| `pricing_snapshot` | Immutable frozen pricing revision. | Checkout intent, order revision, `request_hash`, tax snapshot refs, totals, state. |
| `pricing_snapshot_line` | Immutable frozen line. | Listing version, pack/UOM, quantity, unit price, MRP projection, gross, discount, taxable input. |
| `promotion_definition` | Versioned promotion grammar. | Owner scope, funding source, lifecycle, predicates, rewards, priority, schedule, approvals. |
| `promotion_tenant_binding` | Tenant/outlet eligibility for platform/global definitions. | Tenant scoped, flag-gated, no cross-tenant visibility. |
| `coupon_code` | Coupon metadata. | Normalized code hash, campaign, visibility, validity, caps, private/public class. |
| `coupon_attempt` | Attempt audit and abuse signal. | Written for every attempt, raw code never logged, reason codes safe. |
| `coupon_intent` | Current checkout coupon state. | Idempotent apply/remove/freeze actions by logical scope. |
| `promotion_budget_period` | Lockable spend period. | Available/reserved/spent/released paise, timezone, schedule, funding source. |
| `promotion_budget_ledger` | Append-only budget movement. | Reserve/commit/release/adjust/reconcile entries with idempotency key. |
| `promotion_application` | Promotion applied to quote/snapshot/order. | State, amount, line allocation, budget period, coupon intent, funding source. |
| `settlement_promotion_ledger` | Settlement-facing funding facts. | Tenant/platform funding split, line allocation, delivery discount, reconciliation state. |
| `pricing_adjustment` | Post-freeze delta pricing. | Original snapshot refs, adjustment event, refund/tax/discount deltas, no original mutation. |

Every tenant-scoped table must enforce RLS and carry tenant ID, source version or immutable revision where applicable, idempotency scope/key hash, actor/service identity, created/updated timestamps, and audit-safe reason/result fields.

### Migration-Level Data Dictionary

All IDs are UUID unless stated otherwise. Money is `BIGINT` paise. Quantity values are `TEXT` decimal strings plus optional `BIGINT base_quantity` and `INTEGER quantity_scale`. Timestamps are `TIMESTAMPTZ` generated by database time. JSON payload columns are `JSONB` and must have schema-version fields.

| Table | Required Columns | Required Constraints And Indexes |
|---|---|---|
| `pricing_freeze_attempt` | `tenant_id`, `freeze_attempt_id`, `checkout_intent_id`, `reservation_id`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `pricing_input_fingerprint_hash`, `state`, `failure_problem_code NULL`, `abandoned_tax_snapshot_id NULL`, `compensation_requested BOOLEAN`, `created_at` | PK; no domain idempotency uniqueness; index `(tenant_id, checkout_intent_id, created_at DESC)`; CHECK `state IN ('requested','failed','converted_to_snapshot')`; no payable total consumed from this table. |
| `pricing_quote` | `tenant_id`, `pricing_quote_id`, `checkout_intent_id NULL`, `session_id_hash NULL`, `customer_id NULL`, `quote_hash`, `quote_version INT`, `state`, `subtotal_paise`, `mrp_projection_paise`, `discount_paise`, `tax_input_hash`, `payable_before_tax_paise`, `expires_at`, `created_by_actor_type` | PK `pricing_quote_id`; unique `(tenant_id, quote_hash, quote_version)`; index `(tenant_id, checkout_intent_id, created_at DESC)`; CHECK non-negative money; CHECK `state IN ('active','expired','superseded')`; RLS `tenant_id = current_setting('app.tenant_id')`. |
| `pricing_quote_line` | `tenant_id`, `pricing_quote_line_id`, `pricing_quote_id`, `listing_id`, `listing_version`, `outlet_id`, `sku_name_snapshot`, `quantity_text`, `quantity_scale`, `unit_price_paise`, `mrp_paise NULL`, `mrp_projection_paise`, `gross_paise`, `eligible_discount_base_paise`, `restriction_class`, `cold_chain_class` | FK quote; unique `(tenant_id, pricing_quote_id, listing_id, listing_version)`; index `(tenant_id, pricing_quote_id)`; CHECK gross and discount base non-negative; RLS by quote tenant. |
| `pricing_snapshot` | `tenant_id`, `pricing_snapshot_id`, `checkout_intent_id`, `order_id NULL`, `order_revision INT`, `pricing_input_fingerprint_hash`, `quote_hash NULL`, `state`, `tax_snapshot_id`, `tax_snapshot_hash`, `tax_rate_source_version`, `subtotal_paise`, `mrp_projection_paise`, `discount_paise`, `taxable_input_paise`, `payable_total_paise`, `frozen_at`, `committed_at NULL`, `released_at NULL` | PK; unique `(tenant_id, checkout_intent_id, order_revision)` as business versioning only; CHECK `state IN ('frozen','payment_pending','committed','released','reconciled')`; CHECK tax refs are non-null; CHECK non-negative totals; immutable trigger forbids UPDATE to money, tax refs, line refs, pricing input fingerprint, and frozen facts after insert except state timestamps through approved transition function. |
| `pricing_snapshot_line` | `tenant_id`, `pricing_snapshot_line_id`, `pricing_snapshot_id`, `quote_line_id NULL`, `listing_id`, `listing_version`, `outlet_id`, `quantity_text`, `quantity_scale`, `base_quantity NULL`, `unit_price_paise`, `mrp_paise NULL`, `mrp_projection_paise`, `gross_paise`, `discount_allocated_paise`, `taxable_input_paise`, `raw_hsn_snapshot`, `normalized_hsn_snapshot NULL`, `hsn_precision_digits NULL`, `source_hsn_kind`, `gst_hint_snapshot`, `tax_profile_snapshot_ref NULL`, `official_source_ref NULL`, `hsn_review_state` | FK snapshot; unique `(tenant_id, pricing_snapshot_id, listing_id, listing_version)`; index `(tenant_id, pricing_snapshot_id)`; CHECK `gross_paise - discount_allocated_paise = taxable_input_paise`; CHECK `hsn_review_state IN ('not_required','review_required','approved_ref_attached','quarantined')`; immutable trigger after insert; raw/imported HSN or GST hints are preserved for audit but V2-040/V2-056 returned tax refs remain authority. |
| `promotion_definition` | `tenant_id NULL`, `promotion_id`, `promotion_version_id`, `owner_scope`, `funding_source`, `state`, `priority_rank`, `rule_schema_version`, `rule_json`, `starts_at`, `ends_at`, `created_by_actor_id`, `approved_by_actor_id NULL`, `approval_ref NULL` | PK version; unique `(tenant_id, promotion_id, promotion_version_id)`; unique active priority `(tenant_id, priority_rank, starts_at, ends_at)` where tenant owner scope; CHECK owner/funding/state enums; CHECK active versions cannot be updated except state through lifecycle function; GIN index on validated eligibility fields needed by checkout candidate query. |
| `promotion_tenant_binding` | `tenant_id`, `promotion_version_id`, `outlet_id NULL`, `state`, `flag_snapshot`, `approved_binding_ref NULL` | FK promotion version; unique `(tenant_id, promotion_version_id, outlet_id)`; index `(tenant_id, state)`; RLS hides platform/global definitions without binding. |
| `coupon_code` | `tenant_id`, `coupon_id`, `promotion_version_id`, `normalized_code_hash`, `safe_suffix`, `visibility`, `state`, `valid_from`, `valid_to`, `per_customer_limit`, `global_limit` | unique `(tenant_id, normalized_code_hash)`; FK promotion version; CHECK visibility/state enums; raw code prohibited; index `(tenant_id, state, valid_from, valid_to)`. |
| `coupon_attempt` | `tenant_id`, `coupon_attempt_id`, `checkout_intent_id NULL`, `session_id_hash`, `customer_id NULL`, `normalized_code_hash NULL`, `input_class`, `outcome`, `reason_code`, `risk_bucket`, `ip_prefix_hash NULL`, `device_hash NULL`, `created_at` | Append-only; index `(tenant_id, session_id_hash, created_at)`; index `(tenant_id, customer_id, created_at)`; no raw code or full IP; RLS by tenant. |
| `coupon_intent` | `tenant_id`, `coupon_intent_id`, `checkout_intent_id`, `session_id_hash`, `customer_id NULL`, `normalized_code_hash`, `state`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `coupon_input_fingerprint_hash`, `last_attempt_id`, `frozen_snapshot_id NULL` | Business key `(tenant_id, checkout_intent_id)` for active/frozen intent only; no domain idempotency uniqueness; CHECK state enum; transition trigger enforces matrix below. |
| `promotion_budget_period` | `tenant_id`, `budget_period_id`, `promotion_version_id`, `period_start`, `period_end`, `currency`, `budget_limit_paise`, `reserved_paise`, `spent_paise`, `released_paise`, `reconciled_paise`, `lock_version BIGINT` | unique `(tenant_id, promotion_version_id, period_start)`; CHECK non-negative; CHECK `reserved_paise + spent_paise <= budget_limit_paise`; index `(tenant_id, promotion_version_id, period_start)`; locked in deterministic key order. |
| `promotion_budget_ledger` | `tenant_id`, `budget_ledger_id`, `budget_period_id`, `promotion_application_id`, `movement_type`, `amount_paise`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `reason_code`, `created_by_actor_type` | Append-only; no domain idempotency uniqueness; CHECK movement enum; CHECK amount positive; ledger invariant: sum reserve/commit/release/adjust matches budget period fields after every transition. |
| `promotion_application` | `tenant_id`, `promotion_application_id`, `pricing_quote_id NULL`, `pricing_snapshot_id NULL`, `promotion_version_id`, `coupon_intent_id NULL`, `budget_period_id NULL`, `state`, `funding_source`, `reward_type`, `discount_paise`, `allocation_json`, `selection_rank_json` | unique `(tenant_id, pricing_snapshot_id, promotion_version_id, coupon_intent_id)`; CHECK state enum; CHECK discount non-negative; allocation sum CHECK through trigger; transition trigger forbids terminal reversal. |
| `settlement_promotion_ledger` | `tenant_id`, `settlement_promotion_ledger_id`, `order_id`, `pricing_snapshot_id`, `promotion_application_id`, `funding_source`, `tenant_funded_paise`, `platform_funded_paise`, `delivery_discount_paise`, `mrp_projection_paise`, `coupon_code_hash NULL`, `reconciliation_state` | unique `(tenant_id, order_id, promotion_application_id)`; CHECK funding split sums to application discount excluding MRP projection; index `(tenant_id, reconciliation_state, created_at)`; no raw coupon code. |
| `pricing_adjustment` | `tenant_id`, `pricing_adjustment_id`, `order_id`, `original_pricing_snapshot_id`, `adjustment_event_id`, `adjustment_type`, `refund_delta_paise`, `discount_delta_paise`, `tax_delta_ref`, `state` | unique `(tenant_id, adjustment_event_id)`; FK original snapshot; CHECK original snapshot immutable; index `(tenant_id, order_id, created_at)`. |

RLS predicates:

- Storefront customer/session reads are limited to rows bound to the current checkout/session/customer in the current tenant.
- Tenant operator reads are limited to tenant-owned promotion, usage, and redacted settlement views; no raw coupon hashes except safe suffix and internal reason class.
- Service principals may write only through named routes and must set `app.actor_type`, `app.tenant_id`, and request correlation context.
- Platform admins may view platform/global definitions but cannot see tenant usage except through approved aggregate dashboards or support cases.

Immutable and append-only enforcement:

- `pricing_snapshot`, `pricing_snapshot_line`, `promotion_budget_ledger`, `coupon_attempt`, and settlement correction rows are append-only for money facts. Corrections create new rows linked by reason and case ID.
- State changes use stored transition functions so API handlers cannot update terminal money states directly.
- HTTP replay, server canonical `request_hash` comparison, and stored responses live only in V2-004 `idempotency_record (tenant_id, scope, key)`. Pricing tables may keep `idempotency_record_scope` and `idempotency_record_ref_hash` for audit/support lookup, but business uniqueness and version constraints are separate and are not substitutes for idempotency.

## API Contract

| Method | Route | Actor | Purpose | Key Problems |
|---|---|---|---|---|
| POST | `/v1/pricing/preview` | Customer/session via storefront | Create or refresh pricing quote. | `pricing.quote_stale`, `pricing.mrp_missing`, `pricing.mrp_exceeded`, `pricing.quantity_precision_invalid`, `pricing.tax_snapshot_failed` |
| POST | `/v1/pricing/coupons/apply` | Customer/session | Apply coupon intent idempotently. | `coupon.ineligible`, `coupon.disabled`, `coupon.rate_limited`, `idempotency.key_reuse` |
| POST | `/v1/pricing/coupons/remove` | Customer/session | Remove coupon intent idempotently. | `coupon.not_applied`, `idempotency.key_reuse` |
| POST | `/v1/internal/pricing/freeze` | Checkout service | Freeze snapshot and reserve budgets. | `promo.budget_exhausted`, `pricing.quote_stale`, `pricing.tax_snapshot_failed`, `pricing.mrp_exceeded` |
| POST | `/v1/internal/pricing/{snapshot_id}/commit` | Order/payment service | Commit budget applications after payment/order success. | `pricing.snapshot_not_found`, `promotion.application_state_conflict` |
| POST | `/v1/internal/pricing/{snapshot_id}/release` | Checkout/payment service | Release budget applications after failure/cancel. | `promotion.application_state_conflict` |
| POST | `/v1/internal/pricing/adjustment-quote` | Order/substitution service | Price post-freeze adjustment delta. | `pricing.adjustment_disabled`, `pricing.snapshot_not_found`, `pricing.tax_snapshot_failed` |
| GET | `/v1/operator/promotions` | Tenant operator/owner | List tenant promotions. | `forbidden`, `promotion.not_found` |
| POST | `/v1/operator/promotions` | Tenant operator/owner | Create draft tenant promotion. | `promotion.schema_invalid`, `promotion.budget_invalid`, `step_up_required` |
| POST | `/v1/operator/promotions/{id}/schedule` | Tenant owner/approved operator | Schedule promotion. | `approval_required`, `promotion.state_invalid` |
| POST | `/v1/operator/promotions/{id}/pause` | Tenant owner/approved operator | Pause future eligibility. | `promotion.state_invalid` |
| GET | `/v1/operator/promotions/{id}/usage` | Tenant operator/owner | Read usage and budget state. | `forbidden` |
| POST | `/v1/internal/promotions/reconcile` | Finance worker | Reconcile budget and settlement ledgers. | `promotion.reconcile_mismatch` |
| POST | `/v1/admin/promotions` | Platform commerce admin | Create platform/global definitions behind flags. | `promotion.platform_disabled`, `step_up_required`, `approval_required` |

Routes follow V2-050 envelopes, cursor rules, and generated-client compatibility. The following OpenAPI components are mandatory in the V2-039 contract and must be generated into server validators, TypeScript client states, and contract-test fixtures before implementation is accepted.

### API Envelope, Headers, And Types

- Required POST headers: `Authorization` and `Idempotency-Key`. `X-Correlation-Id` is optional client correlation metadata; the server generates and returns a correlation id when absent, and it is excluded from idempotency scope and server canonical `request_hash`. Service routes also require the service-principal credential defined by V2-026. Tenant context is derived server-side and must not be trusted from request body.
- Idempotency authority: V2-004 `idempotency_record (tenant_id, scope, key)` uses the tenant/route/actor/resource/action scope and the opaque header key. The server computes canonical `request_hash`; same key plus same `request_hash` returns the stored result, while same key plus different `request_hash` returns HTTP 409 `idempotency.key_reuse`.
- Money fields: `*_paise` are signed OpenAPI `int64` but all customer/payable/discount fields must validate `>= 0`.
- Quantity fields: `quantity_text` is a decimal string matching `^[0-9]+(\\.[0-9]{1,6})?$`; JSON numeric quantities are invalid.
- Problem envelope fields: `code`, `http_status`, `safe_message_key`, `retryable`, `correlation_id`, `state`, and `details`. `details` must not include raw coupon code, full IP, payment tokens, or private segment membership.
- Typed enums generated for clients: `PricingQuoteState`, `PricingSnapshotState`, `CouponIntentState`, `PromotionDefinitionState`, `BudgetApplicationState`, `PromotionRewardType`, `PromotionFundingSource`, `PricingProblemCode`, and `CouponProblemCode`.

### API Schema Table

| Route | Request Schema | Success Response Schema | Required Idempotency | Error Behavior And Privacy |
|---|---|---|---|---|
| `POST /v1/pricing/preview` | `PricingPreviewRequest`: `checkout_intent_id?`, `session_id`, `customer_id?`, `channel`, `lines[] {listing_id, listing_version?, quantity_text, base_quantity?, quantity_scale?}`, `coupon_intent_id?`, `delivery_context?` | `PricingPreviewResponse`: `pricing_quote_id`, `quote_hash`, `expires_at`, `lines[]`, `totals`, `coupon_state`, `customer_explanations[]`, `problem_state?` | Required; scope includes session/customer and cart hash | Re-read listing snapshots; stale/missing MRP/quantity/tax failures return typed problem. Raw coupon input is never echoed. |
| `POST /v1/pricing/coupons/apply` | `CouponApplyRequest`: `checkout_intent_id?`, `session_id`, `customer_id?`, `coupon_code`, `cart_hash` | `CouponIntentResponse`: `coupon_intent_id`, `state`, `safe_display_suffix?`, `safe_message_key`, `quote_refresh_required` | Required; scope includes normalized code hash and action | Invalid/private/ineligible/rate-limited cases all return generic safe message with stable code; attempt is logged. |
| `POST /v1/pricing/coupons/remove` | `CouponRemoveRequest`: `checkout_intent_id?`, `session_id`, `coupon_intent_id?`, `cart_hash` | `CouponIntentResponse` with state `removed` or stored replay | Required; scope includes action and intent | Unknown or already removed intent returns idempotent safe state, not object existence details. |
| `POST /v1/internal/pricing/freeze` | `PricingFreezeRequest`: `checkout_intent_id`, `reservation_id`, `pricing_quote_id?`, `quote_hash?`, `customer_id?`, `session_id`, `lines[]`, `delivery_context`, `payment_currency='INR'` | `PricingFreezeResponse`: `pricing_snapshot_id`, `state='frozen'`, `tax_snapshot_id`, `tax_snapshot_hash`, `payable_total_paise`, `promotion_applications[]`, `budget_reservations[]`, `customer_explanations[]` | Required; scope includes checkout intent and reservation | On MRP, budget, tax, or stale listing failure, no payment order may be created; response includes compensation action for V2-003. |
| `POST /v1/internal/pricing/{snapshot_id}/commit` | `PricingCommitRequest`: `order_id`, `payment_capture_id`, `captured_at`, `payable_total_paise`, `settlement_ref?` | `PricingCommitResponse`: `pricing_snapshot_id`, `state`, `committed_applications[]`, `settlement_ledger_refs[]` | Required; scope includes snapshot and capture ID | If release already won, return 409 `promotion.application_state_conflict` and open finance case when capture evidence exists. |
| `POST /v1/internal/pricing/{snapshot_id}/release` | `PricingReleaseRequest`: `reason_code`, `checkout_state`, `payment_state`, `order_id?`, `captured_payment_present` | `PricingReleaseResponse`: `pricing_snapshot_id`, `state`, `released_applications[]` | Required; scope includes snapshot and reason | If commit already won or captured payment exists, do not release; create finance case and return conflict. |
| `POST /v1/internal/pricing/adjustment-quote` | `PricingAdjustmentQuoteRequest`: `order_id`, `original_pricing_snapshot_id`, `adjustment_event_id`, `adjustment_type`, `line_deltas[]`, `reason_code` | `PricingAdjustmentQuoteResponse`: `pricing_adjustment_id`, `refund_delta_paise`, `discount_delta_paise`, `tax_delta_ref`, `state` | Required; scope includes adjustment event ID | Original snapshot remains immutable; tax failure routes to manual refund/tax queue. |
| `GET /v1/operator/promotions` | Query: `state?`, `outlet_id?`, `cursor?`, `limit?` | `PromotionListResponse`: redacted promotion rows and page cursor | Not applicable | Tenant-scoped only; no platform pool spend or private coupon raw codes. |
| `POST /v1/operator/promotions` | `PromotionCreateRequest`: full `PromotionRuleV1`, budget config, reason | `PromotionDraftResponse`: `promotion_id`, `promotion_version_id`, `state='draft'`, validation warnings | Required; scope includes operator and draft hash | Schema errors return field-safe validation details; unsupported reward types fail closed. |
| `POST /v1/operator/promotions/{id}/schedule` | `PromotionScheduleRequest`: `promotion_version_id`, `starts_at`, `ends_at`, `approval_refs[]`, `step_up_token`, `reason` | `PromotionScheduleResponse`: state `scheduled` or `pending_approval`, approval status | Required; scope includes version and schedule window | Missing approval or stale step-up returns `approval_required` or `step_up_required`; same actor self-approval denied. |
| `POST /v1/operator/promotions/{id}/pause` | `PromotionPauseRequest`: `promotion_version_id`, `effective_at`, `reason_code` | `PromotionPauseResponse`: state `paused` or stored replay | Required; scope includes version and effective time | In-flight frozen applications continue through commit/release; future eligibility stops. |
| `GET /v1/operator/promotions/{id}/usage` | Query: `promotion_version_id?`, `period_start?`, `period_end?`, `cursor?` | `PromotionUsageResponse`: reserved/spent/released/reconciled totals, aging buckets, redacted coupon counts | Not applicable | Tenant usage only; values sourced from ledger, not analytics approximation. |
| `POST /v1/internal/promotions/reconcile` | `PromotionReconcileRequest`: `business_date`, `tenant_id_scope?`, `dry_run`, `case_id?` | `PromotionReconcileResponse`: mismatches, close_blocked flag, correction refs, dashboard link | Required; scope includes business date and dry-run flag | Corrections require append-only rows and approval; unresolved mismatch blocks settlement close. |
| `POST /v1/admin/promotions` | `PlatformPromotionCreateRequest`: `PromotionRuleV1`, funding approval refs, global binding plan, reason, step-up token | `PromotionDraftResponse` with state blocked until flags/approvals | Required; scope includes admin and rule hash | Always returns `promotion.platform_disabled` unless required finance/legal, budget, and flags are present. |

### Required Contract Fixtures

| Fixture | Route | Expected Result |
|---|---|---|
| `pricing_preview.no_promotion.200.json` | preview | Backward-compatible totals with empty `promotion_applications` and separated MRP projection. |
| `pricing_preview.mrp_exceeded.422.json` | preview | `pricing.mrp_exceeded`, no quote usable for freeze. |
| `coupon_apply.invalid_generic.200.json` | coupon apply | Generic ineligible safe message, attempt logged, no existence leak. |
| `coupon_apply.valid_refresh_required.200.json` | coupon apply | Applied intent and `quote_refresh_required=true`. |
| `coupon_remove.idempotent.200.json` | coupon remove | Removed state replay with same idempotency key. |
| `pricing_freeze.success.201.json` | freeze | Frozen snapshot, tax refs, budget reservations, line allocations. |
| `pricing_freeze.budget_exhausted.409.json` | freeze | No snapshot committed to frozen, release/stock compensation requested. |
| `pricing_commit.success.200.json` | commit | Reserved applications transition to committed and settlement refs emitted. |
| `pricing_commit.after_release_conflict.409.json` | commit | Conflict plus finance case when capture evidence exists. |
| `pricing_release.success.200.json` | release | Reserved applications released idempotently. |
| `adjustment_quote.partial_refund.200.json` | adjustment quote | Delta rows only; original snapshot unchanged. |
| `operator_promotions.create_invalid_reward.422.json` | operator create | Field-safe schema validation for unsupported reward. |
| `operator_promotions.schedule_stepup.403.json` | schedule | `step_up_required` with no state change. |
| `operator_promotions.pause.200.json` | pause | Future eligibility stopped, existing frozen applications unaffected. |
| `operator_promotions.usage.200.json` | usage | Ledger-backed totals with aging buckets. |
| `promotions_reconcile.mismatch.200.json` | reconcile | Close-blocking mismatch and case ID. |
| `admin_promotions.platform_disabled.403.json` | admin create | Platform/global disabled problem until approvals and flags exist. |

## State Machines

### Pricing Snapshot

`quote_created -> freeze_requested -> frozen -> payment_pending -> committed|released -> reconciled`

`freeze_requested` is a route attempt state, not a customer-authoritative frozen snapshot. A `pricing_snapshot` that can be consumed by payment, invoice, settlement, or support must be in `frozen` or later and must already contain `tax_snapshot_id` and `tax_snapshot_hash`.

Forbidden transitions:

- `released` to `committed`.
- `committed` to `released`.
- Any state to mutable line edits.
- Any cross-tenant transition.

### Promotion Definition

`draft -> pending_approval -> scheduled -> active -> paused|ended -> archived`

Active definitions cannot be edited in place. Clone/version is required.

### Coupon Intent

`none -> applied -> removed|frozen -> redeemed|released|expired`

Duplicate actions with same idempotency scope return the stored result.

Coupon intent transition matrix:

| Current | Allowed Next | Forbidden Next | Notes |
|---|---|---|---|
| `none` | `applied` | `frozen`, `redeemed`, `released` | Invalid/private/ineligible coupon leaves state `none` and writes attempt only. |
| `applied` | `removed`, `frozen`, `expired` | `redeemed`, `released` | Freeze recomputes eligibility before `frozen`. |
| `removed` | `applied` with new idempotency scope | `frozen`, `redeemed`, `released` | Removed intent cannot redeem. |
| `frozen` | `redeemed`, `released`, `expired` | `applied`, `removed` | Frozen intent is bound to `pricing_snapshot_id`. |
| `redeemed` | none | `removed`, `released`, `applied`, `expired` | Terminal; correction is finance adjustment only. |
| `released` | none | `redeemed`, `removed`, `applied` | Terminal; idempotent replay allowed. |
| `expired` | none | `redeemed`, `released`, `removed` | Terminal for that checkout intent. |

### Budget Application

`candidate -> reserved -> committed|released -> reconciled`

Cleanup may release stale reserved rows only when no captured payment/order success exists.

Budget application transition matrix:

| Current | Allowed Next | Conflict Outcome |
|---|---|---|
| `candidate` | `reserved` | If budget unavailable, return `promo.budget_exhausted`; no payment order. |
| `reserved` | `committed` | If release already committed first, return 409 and create finance case when capture evidence exists. |
| `reserved` | `released` | If commit already committed first or captured payment exists, return 409 and create finance case. |
| `committed` | `reconciled` | Any release request replays conflict with no money mutation. |
| `released` | `reconciled` | Any commit request with capture evidence opens finance case; no state reversal. |
| `reconciled` | none | Corrections are append-only settlement/budget adjustment rows. |

### Freeze, Tax, And Budget Transaction Protocol

Freeze must follow this exact order:

1. Receive `PricingFreezeRequest`, load current V2-024 listing snapshots, recompute discounts with the deterministic algorithm, and create net-of-discount taxable input in memory.
2. Call V2-040/V2-056 tax quote or rate-pin interface before budget reservation and before inserting any customer-authoritative `pricing_snapshot`. If tax fails or times out, write audit/outbox failure, return `pricing.tax_snapshot_failed`, request V2-003 stock compensation when a reservation exists, and persist no frozen snapshot and no budget reservation.
3. Start a Postgres transaction at `READ COMMITTED` with explicit row locks. Use database time for all timestamps.
4. Re-read listing version fingerprints and quote hash. If any source changed after tax quote, abort with `pricing.quote_stale`; do not reserve budget. The unused tax quote is abandoned and referenced only in audit.
5. Lock `promotion_budget_period` rows with `SELECT ... FOR UPDATE` sorted by `(tenant_id, funding_source, promotion_version_id, period_start, budget_period_id)`.
6. For each selected application, run `UPDATE promotion_budget_period SET reserved_paise = reserved_paise + :amount, lock_version = lock_version + 1 WHERE budget_period_id = :id AND budget_limit_paise - spent_paise - reserved_paise >= :amount AND period_start <= now() AND period_end > now()`. A zero-row update aborts the transaction with `promo.budget_exhausted`.
7. Insert `pricing_snapshot` directly in state `frozen` with tax refs, immutable totals, and `request_hash`. Insert snapshot lines, promotion applications in `reserved`, budget ledger reserve movements, settlement draft facts, audit rows, and outbox events in the same transaction.
8. Commit. Only after commit may checkout/payment create a payment order from `payable_total_paise`.

Retry policy:

- Deadlock or lock timeout during budget row locking retries up to 3 times with jittered backoff `50ms`, `150ms`, and `300ms`, then returns `promo.budget_lock_timeout`.
- Idempotency replay returns the stored frozen snapshot when the V2-004 `request_hash` matches the stored record.
- Same `Idempotency-Key` with a different server canonical `request_hash` returns HTTP 409 `idempotency.key_reuse` before budget locks.

Reservation TTL and cleanup:

- Reserved applications expire after 30 minutes unless checkout/order/payment has moved to captured, payment pending, or committed evidence.
- `promotion.reservation_cleanup` may release only rows where `state='reserved'`, `reserved_at < now() - interval '30 minutes'`, no captured payment exists in V2-012 callback evidence, and V2-003 order state is not success.
- Cleanup writes `release` ledger rows and `promotion.budget_released` events. Ambiguous payment/order evidence opens a finance case and leaves the reservation untouched.

Tax failure persisted states:

| Stage | Persisted V2-039 State | Budget State | Stock/Checkout Recovery |
|---|---|---|---|
| Tax fails before DB transaction | `pricing_freeze_attempt` audit/outbox failure only; no `pricing_snapshot` | None | Return `pricing.tax_snapshot_failed`; ask V2-003 to release reservation when present. |
| Tax succeeds but listing drift detected before budget lock | Audit failure with abandoned `tax_snapshot_id`; no `pricing_snapshot` | None | Return `pricing.quote_stale`; customer refreshes quote. |
| Tax succeeds and budget lock fails | Audit failure with abandoned `tax_snapshot_id`; no `pricing_snapshot` | No committed reserve because transaction aborts | Return `promo.budget_exhausted`; customer refreshes quote. |
| Tax succeeds and transaction commits | `pricing_snapshot.state='frozen'` with tax refs | Applications `reserved` | Payment may consume frozen total. |

### Coupon Fraud And Abuse Controls

All thresholds are enforced before coupon existence or eligibility is revealed. Customer-visible copy remains generic: `coupon.not_available_for_this_order`.

| Bucket | Threshold | Window | Action | Risk Signal |
|---|---|---|---|---|
| Session malformed inputs | 5 | 5 minutes | Generic ineligible; after threshold, `coupon.rate_limited` for 15 minutes | `coupon_malformed_burst` |
| Session distinct invalid codes | 10 | 10 minutes | Generic rate limit, no coupon lookup past hash normalization | `coupon_spraying_session` |
| Device distinct invalid codes | 20 | 60 minutes | Rate limit coupon apply for device/session; preview still works without coupon | `coupon_spraying_device` |
| IP prefix invalid attempts | 50 | 60 minutes | Soft throttle and V2-043 signal; do not label metrics with raw IP | `coupon_spraying_network` |
| Account invalid attempts after login | 8 | 30 minutes | Account coupon apply hold for 30 minutes | `coupon_spraying_account` |
| First-order coupon freeze races | 1 committed redemption per customer and promotion | Lifetime | DB unique conflict returns generic ineligible and opens abuse signal when repeated | `first_order_race` |
| Private coupon misuse | 3 private-code attempts not assigned to actor | 24 hours | Generic ineligible; V2-043 risk review signal | `private_coupon_probe` |

Anonymous-to-login correlation:

- When a customer logs in, V2-039 carries forward session and device coupon attempt counters into the customer bucket for that checkout.
- Login does not clear rate limits. A valid private/customer-segment coupon must be re-quoted after login and can only apply if V2-043 has not placed a risk hold.
- Metrics expose only `bucket_type`, `outcome`, and `reason_code`; raw code, customer ID, session ID, device hash, and IP prefix are excluded from metric labels.
## Background Jobs And Async Work

| Job | Trigger | Idempotency Key | Recovery |
|---|---|---|---|
| `pricing.quote_expire` | Scheduled quote expiry | `tenant_id:quote_id:expires_at` | Mark expired; no budget mutation. |
| `promotion.lifecycle_tick` | Schedule and operator actions | `promotion_id:version:effective_time` | Activate/end based on DB time. |
| `promotion.budget_period_rollover` | Tenant timezone period boundary | `promotion_id:period_start` | Create next period rows idempotently. |
| `promotion.reservation_cleanup` | Stale reserved applications | `tenant_id:budget_period:minute` | Release only if order/payment not captured; otherwise create finance case. |
| `promotion.usage_reconcile` | Scheduled and settlement close | `tenant_id:business_date` | Compare applications, ledgers, and settlement rows; block close on mismatch. |
| `coupon.abuse_signal_export` | Coupon attempts and thresholds | `tenant_id:time_bucket` | Emit safe signals to V2-043 without raw codes. |
| `pricing.adjustment_reconcile` | Adjustment events | `tenant_id:order_id:adjustment_event_id` | Retry or route to manual refund/tax queue. |
| `pricing.outbox_publish` | Transactional outbox | outbox event id | Replay safe through V2-051. |

## Event Contracts

All events are emitted through the transactional outbox and registered with V2-051 before production. Event payloads include `event_id`, `event_name`, `event_version`, `occurred_at`, `tenant_id`, `correlation_id`, `producer`, `source_table`, `source_id`, and `schema_hash`. Consumers must dedupe by `event_id` and source-specific idempotency key.

| Event | Version | Producer | Consumers | Required Payload Fields | Redaction Class | Ordering And Replay |
|---|---|---|---|---|---|---|
| `pricing.quote_created` | 1 | Pricing API | Storefront, analytics | `pricing_quote_id`, `quote_hash`, `expires_at`, `subtotal_paise`, `discount_paise`, `mrp_projection_paise`, `problem_state?` | Internal commerce, no PII | Ordered per checkout/session; replay updates non-authoritative views only. |
| `coupon.apply_attempted` | 1 | Coupon API | V2-043 risk, analytics, support case view | `coupon_attempt_id`, `checkout_intent_id?`, `session_bucket`, `customer_present`, `input_class`, `outcome`, `reason_code`, `risk_bucket` | Restricted; no raw code/IP | Ordered per session/customer bucket; replay must not reapply coupon. |
| `coupon.intent_changed` | 1 | Coupon API | Storefront, checkout, support | `coupon_intent_id`, `checkout_intent_id`, `state`, `safe_suffix?`, `safe_message_key`, `quote_refresh_required` | Customer-safe except internal IDs | Ordered per checkout intent; replay replaces read model state. |
| `pricing.snapshot_frozen` | 1 | Freeze API | V2-012 payment, V2-040/V2-056 invoice flow, settlement, support, analytics | `pricing_snapshot_id`, `checkout_intent_id`, `tax_snapshot_id`, `tax_snapshot_hash`, `payable_total_paise`, `discount_paise`, `promotion_application_ids[]`, `line_count` | Money-bearing internal | Strict order before payment order creation; replay is idempotent and cannot mutate snapshot. |
| `pricing.snapshot_freeze_failed` | 1 | Freeze API | Checkout, support, analytics, SRE | `freeze_attempt_id`, `checkout_intent_id`, `problem_code`, `compensation_requested`, `abandoned_tax_snapshot_id?` | Internal, no raw coupon | Ordered per checkout intent; replay may retrigger support/read-model only, not stock release if already acknowledged. |
| `promotion.applied` | 1 | Freeze API | Settlement, analytics, support | `promotion_application_id`, `pricing_snapshot_id`, `promotion_version_id`, `reward_type`, `funding_source`, `discount_paise`, `allocation[]`, `coupon_intent_id?` | Money-bearing internal | Ordered after `pricing.snapshot_frozen`; replay rebuilds ledger views. |
| `promotion.budget_reserved` | 1 | Freeze API | Finance, settlement, monitoring | `budget_period_id`, `promotion_application_id`, `reserved_paise`, `lock_version`, `expires_at` | Finance internal | Ordered per budget period; replay must not change budget counters. |
| `promotion.budget_committed` | 1 | Commit API | Finance, settlement, analytics | `budget_period_id`, `promotion_application_id`, `order_id`, `committed_paise`, `payment_capture_id` | Finance internal | Ordered per application; terminal replay no-op. |
| `promotion.budget_released` | 1 | Release API/cleanup | Finance, settlement, analytics | `budget_period_id`, `promotion_application_id`, `released_paise`, `reason_code` | Finance internal | Ordered per application; terminal replay no-op. |
| `promotion.budget_exhausted` | 1 | Freeze API | Storefront, operator usage, monitoring, analytics | `promotion_version_id`, `budget_period_id`, `attempted_paise`, `available_paise_bucket`, `customer_safe_state` | Aggregate-safe; no exact remaining to customer | Ordered per budget period; replay may update dashboards. |
| `promotion.definition_changed` | 1 | Operator/admin API | Checkout cache, operator UI, audit, analytics | `promotion_version_id`, `state`, `owner_scope`, `funding_source`, `effective_at`, `actor_type`, `approval_refs[]` | Internal admin | Ordered per promotion version; replay invalidates candidate cache. |
| `promotion.reconciliation_case_opened` | 1 | Reconcile job/API | Finance, support, SRE | `case_id`, `business_date`, `severity`, `mismatch_type`, `amount_bucket`, `close_blocked`, `owner_queue` | Finance restricted | Ordered per tenant/business date; replay must not duplicate case because `case_id` is idempotent. |
| `pricing.adjustment_quoted` | 1 | Adjustment API | V2-012 refunds, V2-040/V2-056 tax, support, settlement | `pricing_adjustment_id`, `order_id`, `original_pricing_snapshot_id`, `adjustment_event_id`, `refund_delta_paise`, `discount_delta_paise`, `tax_delta_ref`, `state` | Money-bearing internal | Ordered per order adjustment event; replay is idempotent by `adjustment_event_id`. |

Event error behavior:

- Outbox insert failure fails the source transaction for money-bearing events.
- Publish failure leaves outbox rows retryable with exponential backoff and P1 alert after 300 seconds of lag for money/tax events.
- Consumers must tolerate replay, out-of-order cross-entity delivery, and duplicate events; only per-source ordering above is guaranteed.

## Permissions Matrix

| Action | Allowed Actor | Explicitly Denied | Controls |
|---|---|---|---|
| Preview own checkout | Customer/session for tenant storefront | Cross-tenant, operator direct DB, stale session | Tenant derived server-side; rate limits. |
| Apply/remove own coupon | Customer/session | Support/operator on behalf unless separate support flow exists | Idempotency, generic responses, abuse signals. |
| Freeze/commit/release | Service principal only | Customer/operator direct call | Tenant/order mapping, idempotency, state guard. |
| Create tenant promotion | Tenant operator/owner with `promotion.write` | Customer, support, other tenant | Capability, reason, schema validation, budget owner where required. |
| Schedule/high-risk approve | Tenant owner or authorized approver with `promotion.approve` | Same actor self-approval where two-person required | Fresh step-up, two-person approval, audit. |
| Platform-funded/global write | Platform commerce admin with `promotion.platform_fund.write` or `promotion.global.write` | Tenant operator, support, unapproved admin | Disabled flags by default, finance/legal and budget approval. |
| Read usage/budget | Tenant operator/owner with read capability | Cross-tenant actor, customer | Tenant-scoped RLS and no platform pool leakage. |
| Reconcile budget | Finance/system worker | Customer/operator arbitrary mutation | Append-only corrections, reason, audit, settlement close guard. |
| Support read explanation | Case-bound support | Support mutation, no-case access | Redacted view, no raw private coupon code, audit. |

## Audit Logs, Support Visibility, And Admin Recovery

### Audit Requirements

Every money-bearing or eligibility-changing write must persist a V2-052 audit record with:

- `audit_id`, `tenant_id`, `actor_type`, `actor_id` or service principal ID, `capability`, `step_up_proof_id?`, `two_person_approval_ref?`, `route`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `source_table`, `source_id`, `before_state`, `after_state`, `reason_code`, `correlation_id`, `created_at`, and redaction class.
- Audit records for coupon attempts store normalized hash and safe suffix only when allowed; they never store raw coupon code, raw IP, full device fingerprint, payment token, or private segment membership.
- Audit record failure fails closed for preview only when the preview includes coupon or customer-segment evaluation; all freeze, commit, release, promotion write, and finance correction paths fail closed on audit failure.

### Support Read Model

Support has read-only, case-bound access to a redacted explanation view. The view is generated from `pricing_snapshot`, `promotion_application`, `coupon_intent`, `coupon_attempt`, `settlement_promotion_ledger`, and outbox read models.

| Support Reason | Visible Fields | Hidden Fields | Allowed Action |
|---|---|---|---|
| Coupon rejected | `safe_message_key`, `reason_class`, `attempt_at`, `rate_limit_until?`, safe suffix if public | Raw code, private coupon existence, segment membership, exact risk score | Explain generic reason; escalate to fraud queue if repeated abuse. |
| Price changed before checkout | Old quote hash, new quote hash, affected listing IDs, source version drift class | Supplier cost, unrelated tenant prices | Ask customer to refresh quote; no manual price override. |
| Budget exhausted | Customer-safe state, promotion public name, retry guidance | Exact remaining budget, other customer usage | Explain promotion no longer available; no manual apply. |
| Refund/adjustment | Original snapshot totals, adjustment deltas, tax delta ref, settlement state | Internal approval notes except case owner | Escalate to finance when refund/tax delta is stuck. |
| Settlement mismatch | Case ID, amount bucket, owner queue, close-blocked status | Full cross-tenant funding pools | Route to finance; support cannot correct ledgers. |

### Finance Case Schema And SLA

Manual finance cases are created for terminal-state conflicts, reconciliation mismatches, ambiguous captured-payment cleanup, tax/adjustment queue failures, and settlement close blockers.

Required fields: `case_id`, `tenant_id`, `business_date`, `source_event_id`, `source_table`, `source_id`, `mismatch_type`, `severity`, `amount_paise`, `amount_bucket`, `currency`, `order_id?`, `pricing_snapshot_id?`, `promotion_application_id?`, `payment_capture_id?`, `tax_snapshot_id?`, `owner_queue`, `sla_due_at`, `close_blocked`, `proposed_correction_json`, `approval_refs[]`, `status`, and `resolution_reason`.

SLA and approvals:

- P0: customer overcharge, captured payment with released budget, or settlement close blocked over 500000 paise; finance owner response within 2 business hours, SRE notified.
- P1: any ledger mismatch affecting close, platform funding, or tax refs; finance owner response within 1 business day.
- P2: reporting-only mismatch under threshold; response within 3 business days.
- Corrections that change payable, tenant-funded, platform-funded, refund, or tax-facing facts require two-person finance approval and append-only correction rows. Original snapshots and ledger rows are never edited.

## Security And Privacy

- RLS is required on tenant-scoped pricing, coupon, promotion application, budget, and settlement rows.
- Platform/global definitions are not visible to tenant checkout except through tenant binding rows.
- Raw private coupon codes are never logged; store normalized code hash and safe display suffix only where approved.
- Coupon errors must not leak whether a private or unknown code exists.
- Budget remaining and platform spend are not customer-visible.
- All denied cross-tenant reads/writes produce audit events without object existence leaks.
- Audit write failure fails closed for money-bearing mutations.

## Failure Modes

| Failure | Expected Behavior | Recovery | Required Test |
|---|---|---|---|
| MRP missing or exceeded | Preview/freeze fails closed. | Catalog correction through V2-024. | MRP cap tests. |
| Budget exhausted between preview and freeze | Freeze rejects before payment order. | Customer refreshes quote. | Budget race E2E. |
| Tax snapshot interface unavailable | Freeze fails closed; preview may return retryable unavailable. | Retry after service recovers; no payment order. | Tax outage integration. |
| Payment fails after reserve | Release API idempotently releases reservations. | Customer payment failure flow. | Compensation E2E. |
| Commit races release | One terminal state wins; mismatch creates finance case. | Reconciliation job and manual review. | Concurrency test. |
| Coupon spraying | Generic rejections, rate limits, V2-043 signal. | Risk rules/holds by V2-043. | Abuse tests. |
| Restricted/cold-chain line in campaign | Promotion eligibility excludes the line. | Enable only after owning gates pass. | Eligibility negative tests. |
| Search stale price reaches checkout | Re-read V2-024 snapshot and reject stale quote. | Customer refreshes quote. | Search stale test. |
| Settlement mismatch | Settlement close blocked. | Finance reconcile and append correction. | Reconciliation test. |

## Edge Cases

- Coupon code differs only by case or Unicode-like characters.
- Customer previews anonymously and logs in before freeze.
- First-order coupon races across two checkout attempts.
- Tenant is suspended after preview.
- Feature flag disables coupons after preview but before freeze.
- Multiple eligible promotions produce identical savings.
- Cart-level discount exceeds one line gross after item discount.
- Tax rate changes after payment order creation but before invoice.
- Store-caused removal drops subtotal below coupon threshold after payment.
- Platform budget pool is exhausted by another tenant while global flags are disabled by default.
- Scale label scanned at pick has lower price than snapshot.

## UI/UX Requirements

V2-039 owns API states and minimum rendering obligations; V2-010 and V2-013 own screens.

- Customer UI must display MRP projection separately from promotion/coupon savings.
- Customer coupon rejection for invalid/private/ineligible/rate-limited outcomes must use generic copy.
- Price changed, coupon expired, budget exhausted, MRP issue, quantity issue, tax snapshot failure, and tax reconsent states must be distinct typed states.
- Operator UI must validate schedule, code format, predicates, rewards, budgets, funding source, tenant/outlet scope, restriction/cold-chain exclusions, and approval requirement before scheduling.
- Usage UI must distinguish reserved, committed, released, reconciled, tenant-funded, and platform-funded amounts.

### Customer-Visible Explanation Contract

Every preview and freeze response includes `customer_explanations[]` with stable `message_key`, `state`, and optional line references. Clients render copy from localization files; server never sends raw private reason text.

| State | When Returned | Customer-Safe Meaning | Hidden Facts |
|---|---|---|---|
| `mrp_projection_shown` | MRP exceeds selling price and verified MRP is present | Item has a listed MRP and current selling price | Supplier cost, margin. |
| `promotion_applied` | Automatic promotion selected | Promotion savings applied | Budget remaining, other eligible promotions that lost tie-breaker. |
| `coupon_applied` | Coupon intent eligible and selected | Coupon savings applied | Segment criteria, coupon inventory, risk signals. |
| `coupon_not_available_for_this_order` | Invalid, private, ineligible, expired, disabled, or rate-limited coupon | Coupon cannot be used on this order | Whether the code exists, private assignment, exact threshold. |
| `price_changed_refresh_required` | Listing version, MRP, quantity, tax, or promotion changed after quote | Refresh checkout to continue | Internal version diffs except affected line IDs. |
| `promotion_budget_exhausted` | Freeze cannot reserve budget | Offer is no longer available | Exact remaining budget or other customer usage. |
| `tax_snapshot_unavailable` | V2-040/V2-056 tax quote fails | Checkout cannot continue right now | Provider internals and tax rule details. |
| `manual_review_required` | Risk hold or finance conflict blocks coupon/promotion | Order needs review or coupon unavailable | Risk score, fraud rule, private coupon existence. |

## Observability

### Metrics

- `pricing_quote_requests_total{channel,result,problem_code}`
- `pricing_quote_latency_seconds{channel,result}`
- `pricing_freeze_requests_total{result,problem_code}`
- `pricing_freeze_latency_seconds{result}`
- `pricing_snapshot_stale_total{source_type}`
- `pricing_mrp_validation_failures_total{reason}`
- `pricing_quantity_validation_failures_total{reason}`
- `promotion_coupon_attempt_total{outcome,reason_code}`
- `promotion_coupon_rate_limited_total{bucket_type}`
- `promotion_budget_reservations_total{funding_source,result}`
- `promotion_budget_lock_wait_seconds{funding_source,result}`
- `promotion_budget_releases_total{reason}`
- `promotion_budget_reconciliation_mismatch_total{funding_source,severity}`
- `promotion_discount_paise_total{funding_source,promotion_type}`
- `pricing_tax_snapshot_failures_total{reason}`
- `pricing_adjustment_requests_total{adjustment_type,result}`
- `pricing_outbox_lag_seconds{event_type}`

### Analytics Event Taxonomy

Analytics events are not source of truth and must be derived from API responses or outbox events. Product analytics owner owns dashboards; commerce platform owner owns payload correctness; privacy owner approves redaction classes. No analytics event may contain raw coupon code, raw IP, full customer identifier, payment token, or exact private segment membership.

| Analytics Event | Producer | Consumers | Payload Fields | Privacy/Retention |
|---|---|---|---|---|
| `pricing_quote_viewed` | Storefront from `PricingPreviewResponse` | Product analytics, commerce | `tenant_id`, `channel`, `quote_state`, `line_count_bucket`, `subtotal_bucket`, `discount_bucket`, `mrp_projection_present`, `coupon_state`, `problem_state?` | Pseudonymous session/customer key; 180 days. |
| `coupon_apply_attempted` | Coupon API/outbox | Product analytics, fraud | `tenant_id`, `actor_bucket`, `input_class`, `risk_bucket`, `cart_subtotal_bucket`, `anonymous_to_login`, `correlation_id` | No raw code; 180 days; fraud copy follows V2-043 retention. |
| `coupon_apply_result` | Coupon API/outbox | Product analytics, support trends | `tenant_id`, `result_class`, `safe_message_key`, `rate_limit_bucket`, `quote_refresh_required`, `coupon_visibility_class` | No existence leak in dashboards; private/public counts aggregate only. |
| `promotion_applied` | Freeze API/outbox | Product analytics, finance | `tenant_id`, `promotion_version_id`, `reward_type`, `funding_source`, `discount_bucket`, `line_count_bucket`, `coupon_attached`, `budget_period_id` | Money bucketed for product dashboards; finance can access exact ledger. |
| `price_change_prompt_shown` | Storefront from typed problem state | Product analytics, support | `tenant_id`, `reason_class`, `affected_line_count`, `quote_age_bucket`, `recovered_after_refresh` | No SKU names in product dashboard unless aggregate threshold met. |
| `budget_exhausted_shown` | Storefront from freeze problem | Product analytics, operator usage | `tenant_id`, `promotion_version_id`, `budget_period_id`, `attempted_discount_bucket`, `customer_retried` | Exact remaining budget hidden from customer analytics. |
| `promotion_usage_viewed` | Operator UI | Product analytics, operator analytics | `tenant_id`, `actor_role`, `promotion_version_id`, `period_bucket`, `viewed_reserved`, `viewed_spent`, `viewed_reconciled` | Tenant operator sees own tenant only; platform aggregate requires thresholding. |

### Finance And Operations Dashboards

Dashboard data must come from `promotion_budget_ledger`, `promotion_application`, `settlement_promotion_ledger`, `pricing_snapshot`, and reconciliation cases, not from sampled analytics.

| Dashboard | Owner | Required Dimensions | Acceptance |
|---|---|---|---|
| Promotion budget health | Commerce finance | `tenant_id`, `promotion_version_id`, `budget_period_id`, `funding_source`, `state`, `reserved_age_bucket`, `spent_paise`, `released_paise`, `available_paise` | Values reconcile to ledger sums within 0 paise; stale reserved over 30 minutes highlighted. |
| Settlement close blockers | Finance operations | `business_date`, `tenant_id`, `mismatch_type`, `severity`, `amount_bucket`, `case_status`, `owner_queue`, `sla_due_at` | Close-blocking cases are visible before settlement close; unresolved P0/P1 prevents close. |
| Coupon abuse monitor | Fraud/risk | `tenant_id`, `bucket_type`, `risk_signal`, `outcome`, `window` | No high-cardinality labels; threshold fixtures trigger expected buckets. |
| Tax/pricing freeze failures | SRE/commerce | `problem_code`, `dependency`, `retryable`, `tenant_tier`, `release_flag_state` | Alert links to traces and recent deploy/flag changes. |

### Logs And Traces

Logs include request/correlation IDs, tenant ID, actor ID where present, checkout/order IDs, quote/snapshot IDs, promotion ID/version, coupon code hash, idempotency key hash, state transitions, result, and problem code. Logs exclude raw coupon codes, raw IPs, payment tokens, bearer tokens, and unnecessary PII.

Required spans: `pricing.preview`, `pricing.load_listing_snapshots`, `pricing.evaluate_promotions`, `pricing.allocate_discounts`, `pricing.tax_snapshot`, `pricing.freeze`, `promotion.budget_lock`, `promotion.budget_reserve`, `promotion.budget_commit`, `promotion.budget_release`, `pricing.adjustment_quote`, and `pricing.outbox_publish`.

### Alerts

- P0: any production `pricing.mrp_exceeded` freeze.
- P0: platform-funded reconciliation mismatch after platform funding is enabled.
- P1: budget exhausted errors exceed 5 percent of freeze requests for 10 minutes.
- P1: budget lock p99 exceeds 300 ms for 10 minutes.
- P1: tax snapshot failures exceed 1 percent for 5 minutes.
- P1: money/tax outbox lag exceeds 300 seconds.
- P2: coupon invalid attempts exceed tenant baseline by 5x for 15 minutes.

## Testing Plan

- Unit tests: promotion grammar, reward caps, coupon normalization, generic rejection mapping, allocation math, MRP projection separation, MRP cap, weighted quantities, stacking rules, taxable input ordering, and state transitions.
- Integration tests: Postgres RLS, shared idempotency, atomic budget reservation, deterministic lock ordering, lifecycle tick, cleanup safety, V2-040/V2-056 tax fixtures, V2-012 payment fixture, and V2-003 checkout compensation fixture.
- E2E tests: valid coupon to payment success, generic invalid coupon response, budget exhausted before payment, MRP block, weighted partial fulfillment refund, store-caused removal preserving confirmed discount, feature flag rollback.
- Contract tests: OpenAPI schemas, problem codes, generated TypeScript states, event fixtures, backward-compatible no-promotion pricing.
- Permission tests: every matrix row, cross-tenant denials, same-actor approval denial, support read-only behavior.
- Concurrency tests: last-paise budget race, duplicate coupon actions, two budget rows without deadlock, pause during freeze, payment failure racing commit.
- Migration/rollback tests: expand-only migrations, idempotent flag seeds, zero-discount compatibility snapshots, rollback preserving release/reconcile.
- Observability tests: metrics, redaction, traces, alert fixtures, reconciliation case creation.

### Required Test Fixtures

| Test Suite | Required Fixtures And Assertions |
|---|---|
| Promotion golden math | The integer-paise examples in "Deterministic Promotion And Coupon Evaluation" must be executable fixtures asserting selected promotions, allocation rows, customer explanations, and exact totals. Include equal-savings tie-break, cart-plus-coupon exclusive conflict, and free-delivery cap cases. |
| OpenAPI contract | Every fixture in "Required Contract Fixtures" must validate against OpenAPI request, success, and problem schemas. Generated TypeScript clients must compile typed state enums and reject JSON numeric quantities. |
| Budget isolation and races | Last-paise race with 20 parallel freezes reserves exactly budget limit; two-budget-row carts lock in deterministic order without deadlock; commit racing release results in one terminal state and a finance case when captured payment evidence conflicts. |
| Coupon abuse | Malformed Unicode-like input, case-only differences, anonymous spraying, anonymous-to-login carryover, first-order coupon double-freeze, private coupon probing, and rate-limit expiry must assert generic customer responses and V2-043 signals. |
| Tax/freeze boundary | Tax failure before DB transaction creates only `pricing_freeze_attempt` failure; tax success plus listing drift creates no snapshot or budget reserve; tax success plus budget exhaustion creates no frozen snapshot; committed freeze includes non-null tax refs. |
| Support and finance recovery | Terminal conflict, stale reservation with captured payment, reconciliation mismatch, and adjustment tax failure create cases with required fields, SLA class, owner queue, and append-only correction behavior. |
| Production smoke and rollback | Staging smoke must run preview, coupon apply, successful freeze, idempotent replay, denied promotion write, budget exhaustion, release, settlement usage, dashboard update, alert fixture, and rollback flag drill with pass/fail evidence. |

## Acceptance Criteria

- [ ] Data model migrations implement every table, column, index, FK, CHECK, unique constraint, RLS predicate, immutable trigger, append-only ledger rule, and reconciliation invariant in the migration-level data dictionary.
- [ ] OpenAPI includes all routes, request schemas, response schemas, problem schemas, idempotency headers, typed enums, money and quantity formats, tax refs, snapshot refs, and generated client fixtures listed in this spec.
- [ ] Preview and freeze use V2-024 authoritative listing snapshots and reject stale versions.
- [ ] MRP cap and MRP projection separation tests pass.
- [ ] Weighted quantity, pack size, no-float, and paise math tests pass.
- [ ] Deterministic promotion/coupon evaluation passes golden tests for stacking matrix, priority order, equal-savings tie-breakers, cap order, coupon interaction, free-delivery behavior, and integer-paise allocation.
- [ ] Coupon apply/remove/freeze redemption is idempotent, enumeration-resistant, and enforces abuse thresholds, anonymous-to-login carryover, first-order race controls, and generic customer responses.
- [ ] Promotion budget reservation, commit, release, cleanup, and reconciliation use the exact transaction protocol, isolation behavior, lock ordering, conditional predicates, reservation TTL, retry policy, and terminal conflict outcomes in this spec.
- [ ] Discount allocation sums exactly to discount paise.
- [ ] Tax snapshot ordering proves discount allocation before V2-040/V2-056 tax snapshot call and proves no frozen snapshot or budget reservation exists after tax failure, listing drift after tax, or budget exhaustion.
- [ ] Pricing snapshots preserve raw HSN/GST hints with precision metadata, but tests prove merchant/ERP/stock-list/GST-export values cannot overwrite V2-056 normalized profiles or create money-bearing freeze without approved official-source-backed tax refs.
- [ ] V2-012 fixture consumes frozen totals only.
- [ ] V2-003 fixture releases stock on pricing freeze failure.
- [ ] V2-059 adjustment fixture produces refund/tax/discount deltas without mutating original snapshots.
- [ ] Restricted/cold-chain lines are excluded from promotion eligibility unless gates pass.
- [ ] Event contracts are registered with V2-051, emitted from transactional outbox, and covered by consumer contract tests for ordering, replay, dedupe, redaction, and failure behavior.
- [ ] Analytics events and finance dashboards use the payloads, owners, dimensions, privacy rules, and exact ledger-backed acceptance checks in this spec.
- [ ] Permission, audit, support read-only, finance case, observability, rollback, and settlement report tests pass in staging.
- [ ] Production approval artifacts, adjacent integration evidence, production smoke results, and rollback drill evidence are recorded before any production money-bearing flag is enabled.

## Rollout Plan

1. Ship schema, RLS, indexes, OpenAPI, and read-only reporting views with all optional flags disabled.
2. Enable shadow preview for internal tenants with no promotion application; record parity and latency.
3. Enable `pricing.v2_engine_enabled` internally with MRP, quantity, listing, and tax snapshot validation.
4. Enable tenant-funded flat/percent/category/free-delivery promotions and coupons for one internal tenant.
5. Run concurrency drills: last-paise budget, duplicate coupon requests, pause during freeze, payment failure release.
6. Enable operator promotion CRUD for pilot tenant with high-risk approvals active and platform/global flags disabled.
7. Enable tenant-funded pilot promotions by tenant/outlet after campaign budget owner approval.
8. Enable platform-funded/global promotions only after finance/legal tax approval, settlement subsidy path evidence, and campaign budget approval.
9. Rollback by disabling new promotion/coupon application while keeping commit, release, reconcile, usage read, and audit paths live.

### Production Gate Artifacts

No production money-bearing flag may be enabled until these records exist in the release evidence packet:

| Artifact | Required Fields | Owner |
|---|---|---|
| Finance/legal tax approval | `approval_id`, approver name/role, approval timestamp, expiry, tenant/outlet scope, funding source scope, tax snapshot/rate-pin scope, positive-charge permission, linked V2-040/V2-056 evidence, rollback approver | Finance/legal tax owner |
| Campaign budget owner approval | `approval_id`, budget owner identity, promotion IDs/versions, budget_period IDs, amount_paise, funding source, tenant/outlet scope, schedule, cap rules, expiry, emergency pause approver | Campaign budget owner |
| Adjacent integration evidence | Spec ID, service owner, environment, commit/version, fixture name, pass timestamp, problem codes covered, rollback behavior, open exceptions | Adjacent owner plus SRE/release owner |
| Production smoke result | Smoke run ID, release version, flags, tenant/outlet, ordered cases, expected/actual result, dashboard links, alerts checked, approvers, pass/fail | SRE/release owner |
| Rollback drill evidence | Drill ID, pre-state flags, flag-change timestamps, preserved paths verified, reconciliation status, customer/support impact, approver | SRE/release owner |

Required adjacent evidence covers V2-003 checkout/stock compensation, V2-004 tenant/RLS/idempotency, V2-012 payment consumption of frozen totals, V2-024 listing snapshots, V2-026 capability/step-up, V2-040/V2-056 tax refs, V2-043 abuse signals, V2-048 flags, V2-050 OpenAPI/problem envelopes, V2-051 events, V2-052 audit retention, and V2-059 adjustments.

Each release evidence packet row must be structured evidence with `owner_role`, `named_owner`, `decision_required`, `acceptable_evidence`, `artifact_path_or_link`, `approval_scope`, `expiry_or_review_date`, and `verification_command`. The row must bind to the exact tenant/outlet, release version, flags, funding source, and approval scope being enabled. Missing fields, unresolved links, expired approvals, or verification commands without recorded output keep the corresponding gate blocked.

Customer-visible money-bearing pricing, promotion, coupon, tax, invoice, settlement, or capture behavior remains disabled until the structured evidence above is populated and verified for the exact scope. Shared cluster evidence may be reused only when each row names the V2-039 spec ID, event type or dependency, environment, commit/version, fixture name, pass timestamp, rollback behavior, open exceptions, owner acceptance, and gate-specific scope. Repo-default policy text, role labels, test intent, or inferred readiness cannot replace owner-recorded artifacts.

### Production Smoke Checklist

Run in staging and again against the production pilot tenant before enabling customer-visible money-bearing flags. Any failed case blocks rollout.

| Order | Smoke Case | Expected Result | Pass Threshold |
|---|---|---|---|
| 1 | No-promotion preview | Backward-compatible quote, empty applications, MRP projection separated | 100 percent pass; p95 <= 250 ms excluding tax latency. |
| 2 | Valid coupon apply and refresh | Applied intent, generic-safe response, quote refresh required | 100 percent pass. |
| 3 | Invalid/private coupon attempt | Generic customer response, attempt logged, no existence leak | 100 percent pass; redaction verified. |
| 4 | Successful freeze | Frozen snapshot with tax refs, budget reserve, allocation rows, outbox events | 100 percent pass; no payment order before freeze commit. |
| 5 | Idempotent freeze replay | Same `Idempotency-Key` and V2-004 `request_hash` replays same snapshot; changed `request_hash` returns 409 `idempotency.key_reuse` | 100 percent pass. |
| 6 | Budget exhausted | No frozen snapshot, no payment order, customer-safe state, operator dashboard update | 100 percent pass. |
| 7 | Release after payment failure | Reserved application transitions to released and ledger balances match | 0 paise mismatch. |
| 8 | Commit after captured payment | Reserved application transitions to committed and settlement row exists | 0 paise mismatch. |
| 9 | Denied promotion write | Missing step-up/approval denied and audited | 100 percent pass. |
| 10 | Support explanation view | Case-bound support sees redacted reason and cannot mutate | 100 percent pass. |
| 11 | Finance reconcile | Dry run and close-block report match ledger exactly | 0 paise mismatch. |
| 12 | Rollback flag drill | New applications stop; commit/release/reconcile/audit/read paths remain live | 100 percent pass; outbox lag < 300 seconds. |

### Rollback Runbook

Abort criteria: P0 alert, any production `pricing.mrp_exceeded` freeze, tax snapshot failures over threshold, budget mismatch over 0 paise that affects close, coupon abuse spike causing customer harm, payment order created without frozen snapshot, or SRE/release owner decision.

Rollback flag sequence:

1. Set `pricing.platform_funded_promos_enabled=false` and `pricing.global_promos_enabled=false`.
2. Set `pricing.operator_promotion_write_enabled=false` for new campaign creation/scheduling.
3. Set `pricing.coupon_apply_enabled=false` for new coupon intents while preserving `pricing.coupon_remove_enabled=true`.
4. Set `pricing.tenant_promos_apply_enabled=false` for new automatic promotion selection.
5. Keep `pricing.freeze_existing_quote_enabled` only if no pricing correctness incident exists; otherwise set it false and require quote refresh through no-promotion path.
6. Keep `pricing.commit_release_reconcile_enabled=true`, `pricing.support_explanation_enabled=true`, `pricing.operator_usage_read_enabled=true`, `pricing.outbox_publish_enabled=true`, and audit logging enabled.
7. Run `promotion.usage_reconcile` for affected business date and open finance cases for any mismatch.
8. Verify dashboards: outbox lag < 300 seconds, budget mismatch 0 paise or case opened, no payment without frozen snapshot, support view available, and customer errors returning safe messages.
9. SRE/release owner records rollback drill/result artifact and decides whether to re-enable shadow preview only.

## Implementation Notes

- Use V2-004 server canonical `request_hash` for HTTP idempotency; use deterministic snapshot hashing for immutable pricing snapshots.
- Use database time for schedules, budget periods, and quote expiry.
- Use tenant binding rows to find platform/global candidates; never scan all global definitions during checkout.
- Keep Redis strictly advisory.
- Keep active promotion edits forbidden.
- Keep MRP projection out of every discount, tax discount, budget, and settlement discount field.
- Use conservative audit retention until V2-052 final classes are accepted.

## BLOCKED DECISIONS AND ENGINEERING GATES

These decisions are outside this worker's hard scope and cannot be inferred from V2-039 alone. Until the applicable gate is closed, this spec must not be treated as production-ready.

Decision-resolution boundary: V2-039-BD-001 through V2-039-BD-007 require external evidence or human approval records, not additional inferred spec text. A repair or readiness worker may not close these gates from local contract completeness, test intent, or adjacent-spec assumptions. The missing evidence is the approved artifact or decision record named in the table below, recorded by the listed owner role; until then V2-039 remains blocked for money-bearing engineering rollout and production enablement.

| ID | Owner | Required Decision | Engineering Gate |
|---|---|---|---|
| V2-039-BD-001 | SRE/release owner with catalog, checkout/order, payments, tax, fraud, flags, events, audit, and adjustment owners | Accept adjacent integration evidence for V2-003, V2-004, V2-012, V2-024, V2-026, V2-040, V2-043, V2-048, V2-050, V2-051, V2-052, V2-056, and V2-059. | No V2-039 money-bearing engineering rollout or production flag until the evidence artifact table above is complete and approved. |
| V2-039-BD-002 | Finance/legal tax owner with V2-040/V2-056 owners | Approve tax snapshot/rate-pin behavior for live capture and positive customer charges, including rate-change and invoice handoff. | Production freeze/payment capture remains disabled for customer money until approval is recorded. |
| V2-039-BD-003 | Campaign budget owner and finance owner | Approve tenant campaign budgets, funding source, schedule, caps, emergency pause owner, and settlement funding treatment. | Tenant-funded pilot promotions remain disabled until the campaign approval artifact exists. |
| V2-039-BD-004 | Finance/legal tax owner, platform commerce admin, and campaign budget owner | Decide whether platform-funded/global promotions may be enabled and under which subsidy, tax, and settlement controls. | `pricing.platform_funded_promos_enabled` and `pricing.global_promos_enabled` remain false. |
| V2-039-BD-005 | Commerce product owner with QA owner | Decide and test BOGO or same-SKU multi-buy grammar, stacking, allocation, returns, and settlement behavior. | BOGO and same-SKU multi-buy reward types remain invalid. |
| V2-039-BD-006 | Commerce product owner with legal/finance owner | Decide whether higher picked weight can ever increase payable automatically. | Default remains no automatic higher charge; overfill cannot increase payable. |
| V2-039-BD-007 | ONDC/commercial owner | Decide ONDC quote, promotion, settlement, and compliance behavior. | ONDC remains out of V2-039 scope and cannot consume this promotion engine for production. |

Default-disabled scope remains non-closing and evidence-gated:

- Platform-funded and global promotions remain outside enabled production scope unless finance/legal tax, platform commerce admin, and campaign budget owner decision records explicitly permit subsidy, tax, settlement, and flag scope.
- BOGO and same-SKU multi-buy rewards remain invalid unless commerce product and QA owner records approve reward schema, stacking, allocation, returns, settlement behavior, and fixture coverage.
- Picked-weight overfill cannot increase payable automatically unless commerce product, legal, and finance owner records approve the behavior, legal/finance constraints, customer consent treatment, approval scope, and review date.
- ONDC quote, promotion, settlement, and compliance behavior remains outside V2-039 production scope unless an ONDC/commercial owner decision and integration evidence link are recorded.

These disabled defaults do not resolve V2-039-BD-004 through V2-039-BD-007. They only preserve safe behavior until named owner decisions, evidence links, approval scope, expiry or review dates, and verification commands exist.

## Open Questions

Open questions below are defaults for disabled or gated scope. They do not override the blocked decisions above.

| ID | Status | Default |
|---|---|---|
| V2-039-OQ-001 | Blocks platform-funded/global production flags. | Keep platform-funded/global promotions disabled until finance/legal approval. |
| V2-039-OQ-002 | Blocks BOGO/multi-buy activation. | Keep BOGO and same-SKU multi-buy disabled. |
| V2-039-OQ-003 | Blocks automatic higher charge for weighted overfill. | Do not auto-charge more. |
| V2-039-OQ-004 | Non-blocking marketing prefix choice. | Allow configured prefixes and reject reserved platform prefixes. |
| V2-039-OQ-005 | Blocks ONDC integration. | ONDC remains out of scope. |

## Definition Of Done

- V2-039 schema, APIs, state machines, permissions, workers, events, metrics, tests, flags, and rollback behavior are implemented against this contract.
- All listed automated tests pass in CI and staging.
- V2-003, V2-012, V2-024, V2-040, V2-056, and V2-059 fixtures prove checkout, payment, catalog, tax, and adjustment boundaries.
- V2-026, V2-048, V2-050, V2-051, and V2-052 foundation gates are accepted before production.
- Finance/legal tax approval and campaign budget owner approval are recorded before production campaigns.
- Staging smoke covers preview, coupon apply, successful freeze, idempotent replay, denied promotion write, budget-exhausted rejection, release path, settlement report, and rollback flag drill.
