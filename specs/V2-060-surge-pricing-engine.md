# V2-060: Surge Pricing Engine

spec_id: V2-060
title: Surge Pricing Engine
contract_status: Ready for Limited Implementation - dry-run simulation and explicit fee-line infrastructure only
production_enablement_status: Blocked - positive customer surge charges disabled until legal, finance, tax, customer-disclosure, product, support, and upstream production evidence gates pass
readiness_scope: Not production-ready for positive customer surge charges; limited implementation may only build no-charge simulation, schemas, validation, observability, support evidence, and rollback drills.
source_v2_spec: specs_v2/V2-060-surge-pricing-engine.md
worker_source: blocked_unblock_work/V2-060 autonomous unblock overlay generated from spec_hardening_work/V2-060 and dependency specs
autonomous_decisions:
  - Surge remains post-pilot and not pilot-blocking by default.
  - Buildable scope is limited to quote-time dry-run/simulation and explicit fee-line infrastructure.
  - Positive customer charges remain disabled.
  - Dry-run values must be marked simulation_only and excluded from payable totals, payment capture, invoice, receipt, refund, transfer, and settlement.
  - No legal, GST, tax, customer-disclosure, platform-revenue, or payment approval is asserted.
  - No hidden fee, no retroactive quote mutation, and no checkout price increase without explicit acceptance.
  - V2-039 owns item pricing, discounts, MRP, post-discount subtotal, fee cap basis, and pricing snapshots.
  - V2-012 owns payment capture, transfers, refunds, reversals, settlement, and provider reconciliation.
  - V2-040 owns GST/SAC/tax classification, invoice display, and credit-note behavior.
official_sources_used:
  - None directly in this V2-060 unblock pass; no new legal, GST, tax, or payment-provider conclusion was made.
  - Existing V2-040 and V2-052 dependency specs were read as internal gates that cite official sources for their own domains.
remaining_human_gates:
  - Product/founder reclassification from post-pilot before any production rollout.
  - Finance/legal/product disclosure approval.
  - Finance/accounting/legal GST/SAC/tax, invoice, refund, and credit-note approval through V2-040.
  - Founder/finance/legal approval of platform-side revenue treatment.
  - Commerce/finance approval of positive caps.
  - Support/operations approval of dispute and recovery runbooks.
feature_flags:
  - commerce.surge_pricing.enabled: default false; internal/staging dry-run only; cannot enable positive customer charge.
  - commerce.surge_pricing.operator_editor_enabled: default false; preview/draft editor only; cannot enable positive customer charge.
  - commerce.surge_pricing.checkout_evaluate: default false; simulation-only checkout evaluation; cannot enable positive customer charge.
  - commerce.surge_pricing.enforce_disclosure_ack: default true; invariant for any future positive charge.
  - commerce.surge_pricing.global_kill_switch: default false; safe-off forces future evaluations to zero and keeps recovery visible.
implementation_order:
  - 1. Seed default-off flags and disabled capability checks.
  - 2. Implement schema and RLS for curves and quote components.
  - 3. Implement dry-run evaluator with simulation_only output and zero payable effect.
  - 4. Implement operator preview, safety scans, and permission tests.
  - 5. Implement event, metric, audit, and reconciliation fixtures.
  - 6. Run staging no-charge drills with payment, invoice, and refund fakes.
  - 7. Leave positive customer charge path disabled until a later approved spec revision defines positive charging and every production gate passes.

## Summary

V2-060 defines a future surge pricing engine for one surcharge type: `demand_surge_fee`. The only implementation now allowed is non-charging infrastructure: static curve configuration, dry-run quote-time evaluation, explicit fee-line plumbing with no payable increase, operator preview, audit-safe observability, and reconciliation scaffolding behind disabled flags.

Production positive surge is not approved. The system must not charge customers, alter payable totals, invoice surge, settle surge, or refund surge as money until product, legal, finance, tax, disclosure, support, and upstream commerce gates pass.

The core customer-money invariant is strict: no hidden fee, no retroactive quote mutation, and no checkout price increase without explicit customer acceptance of a new quote.

## MVP / Phase classification

V2-060 is Post-Pilot / Wave 6 deferred growth scope.

It does not block pilot readiness. For current build planning, it is ready only as a limited engineering contract for dry-run simulation and explicit fee-line infrastructure. Positive customer charging remains production-blocked.

Allowed now:

- Schemas, RLS, indexes, migrations, and test fixtures for `surge_curve` and `surge_quote_component`.
- Default-off flags and kill-switch behavior.
- Dry-run evaluator returning `simulation_only=true`.
- Operator preview and safety-scan APIs.
- Non-charging fee-line extension points where upstream specs expose them.
- Audit-safe events, metrics, dashboards, and reconciliation scaffolding.

Not allowed now:

- Positive customer payable surge.
- Customer receipt, invoice, credit note, refund, transfer, or settlement effects for positive surge.
- External production tenant rollout.
- Pilot gate dependency on surge.

## Goals

- Define an implementable non-charging surge contract without pretending production approval exists.
- Keep `demand_surge_fee` as the only V2-060 surcharge type.
- Support static tenant/outlet/zone/day/time curves for dry-run evaluation.
- Make any future positive surge an explicit fee line, never hidden inside another money component.
- Consume V2-039 post-discount subtotal and V2-028 express premium only through accepted interfaces.
- Preserve quote-lock and lower-of preview/confirm behavior for any future positive rollout.
- Keep all money as integer paise and all computation deterministic.
- Give operators preview-only tooling and admins safe-off controls before any customer charge path exists.
- Produce audit-safe events, metrics, tests, and runbook evidence for no-charge simulation.

## Non-goals

- Pilot launch scope.
- Legal, GST, SAC, tax, invoice, credit-note, payment, transfer, settlement, or platform revenue approval.
- ML, real-time demand prediction, per-customer pricing, willingness-to-pay pricing, risk-score pricing, loyalty-tier pricing, or device-based pricing.
- Weather, rain, festival, late-night, packaging, handling, COD, payment-method, rider, picker, cold-chain, cancellation, convenience, or small-cart fees.
- Discounts, coupons, wallet, loyalty, subscriptions, tips, delivery fees, express premiums, platform fees, tax computation, invoice issuance, refunds, RTO, or credit notes.
- Scheduled delivery, ONDC, POSNext walk-in, operator manual order, subscription order, or post-delivery adjustment charging.
- Any path that raises checkout payable total without explicit quote acceptance.

## Dependencies

| Spec | V2-060 dependency |
|---|---|
| V2-003 | Checkout quote/order lifecycle, quote lock, input-change invalidation, order fee-line storage, order adjustment events. |
| V2-004 | Storefront API base, tenancy, RLS, idempotency, migrations, OpenAPI, stable errors. |
| V2-010 | Customer checkout UI disclosure and acknowledgement if positive charge is ever approved. |
| V2-012 | Payment capture, transfer split, refunds, reversals, provider reconciliation, settlement, money-moving support recovery. |
| V2-013/V2-030 | Operator/admin route shell, approvals, hot pause, audit history, permission tests. |
| V2-014 | Delivery-zone lookup and serviceability facts. |
| V2-028 | Delivery mode, express premium, scheduled-delivery exclusion, delivery quote invalidation. |
| V2-038 | Cancellation, return, RTO, support refund reason, and exception handling. |
| V2-039 | Item pricing, discounts, coupons, MRP validation, post-discount subtotal, fee-cap basis, pricing snapshot, fee-line extension slots. |
| V2-040 | GST/SAC/tax classification, invoice display, credit note, tax document retention and reconciliation. |
| V2-048 | Feature flags, kill switches, safe-off propagation, stale-flag audit, approval controls. |
| V2-050 | Route namespace, generated clients, error envelope, compatibility policy. |
| V2-051 | Event schema registry and PII classification before production emission. |
| V2-052 | Audit/retention classes, safe-field audit, legal holds, sealed evidence, retention decisions. |

## Source of truth and precedence

V2-060 owns only surge curve configuration, no-charge surge simulation records, and future explicit `demand_surge_fee` extension points. It does not own item price, discount, tax, payment, refund, delivery-mode, serviceability, invoice, settlement, or customer identity truth.

Authoritative records:

- Pricing inputs: V2-039 frozen checkout pricing/promotion/tax snapshot is the source of truth for `post_discount_goods_subtotal_paise`, platform fee, cap basis, quote lock, and pricing snapshot version. V2-060 must reject or return zero when those fields are missing; it must never recompute them.
- Delivery inputs: V2-028 is authoritative for delivery mode and express premium. V2-014 is authoritative for delivery zone and serviceability. Client-provided mode, address, or coordinate values are never trusted by V2-060.
- Curve configuration: `surge_curve` is the V2-060 source of truth for static tenant/outlet/zone/day/time curve configuration. Active/scheduled overlap is invalid data and evaluation must fail closed to zero when more than one eligible curve is found.
- Quote simulation: `surge_quote_component` is the V2-060 source of truth for the no-charge quote-time simulation attached to a checkout quote. It is evidence, not a payable amount, while `simulation_only=true`.
- Future order charge: if a later approved revision enables positive charges, the frozen V2-003/V2-039 order fee line is the money source of truth after finalization. Payments, invoices, refunds, credit notes, transfers, and settlement consume the frozen order totals without recomputing surge.
- Production charge gate: for this limited implementation, the only authoritative gate value is the V2-060 code/config constant `v2_060_positive_charge_gate=false`. No table row, feature flag, operator action, migration seed, or admin API can set chargeable surge true in this phase.
- Flags and safe-off: V2-048 flags and kill switches control whether dry-run evaluation and operator preview run. Flags can reduce behavior to zero; they cannot enable positive charging, bypass RLS, bypass audit, bypass disclosure, or override the hardcoded false charge gate.
- Events and analytics: V2-051 is the production event schema authority. Until those schemas are registered there, V2-060 events are validate-only, internal, or staging. Metrics and dashboards are operational evidence only and are not a money source of truth.
- Audit and retention: V2-052 owns audit retention class, sealed evidence handling, legal hold, and deletion restrictions. V2-060 mutating APIs must fail closed when audit write is unavailable.

Pricing precedence is deterministic:

1. Tenant/object authorization, feature flag state, and the global kill switch are checked first.
2. V2-039/V2-028/V2-014 authoritative inputs are loaded from server-side snapshots.
3. Eligibility exclusions are applied.
4. Curve matching is performed against `tenant_id`, `outlet_id`, `delivery_zone_id`, outlet local day/time, `status in (active_dry_run)`, and effective timestamps.
5. The current phase forces `chargeable=false`, `simulation_only=true`, and `customer_payable_delta_paise=0` regardless of the computed simulated amount.
6. Any future approved positive path must use the lower of accepted preview and confirm recompute, then freeze the fee line into the order snapshot before payment handoff.

## BLOCKED DECISIONS

### BD-001: Future positive-charge gate source of truth

- Owner: Product founder, finance/legal/tax owner, commerce platform owner, and V2-048/V2-051/V2-052 owners.
- Required decision: define the production gate data model or approval artifact that can ever change `v2_060_positive_charge_gate` from false, including approvers, lifecycle, expiry/staleness, audit retention, read API, rollback API, and enforcement query.
- Engineering gate: no implementation may set `production_charge_enabled=true`, create a positive `order_fee_line`, emit production charge events, or expose customer-positive surge until this spec is revised with that source of truth and a separate go/no-go record.

### BD-002: Future goodwill compensation policy

- Owner: Finance, legal, support operations, and product.
- Required decision: define whether customers receive goodwill credit in addition to refund/credit-note reversal if accidental positive surge is charged before approval.
- Engineering gate: until decided, automated recovery may refund/reverse only the erroneous surge amount and associated tax/fees approved by V2-012 and V2-040; any goodwill compensation requires manual finance/legal approval.

### BD-003: Future merchant incentive and settlement treatment

- Owner: Finance, merchant operations, legal, commerce pricing, and V2-012 settlement owner.
- Required decision: define whether approved surge affects merchant payout, incentive, subsidy, commission, allocation, or performance metrics; define customer/merchant disclosure, settlement source of truth, refund reversal, and dispute handling.
- Engineering gate: until decided, V2-060 simulated or future fee-line data must not change merchant incentives, payouts, subsidies, settlement priority, ranking, or merchant-visible performance scoring.

## Users / actors

- Customer: sees no positive surge in production until every gate passes. In future approved rollout, sees explicit fee line and must acknowledge it before payment.
- Store operator pricing manager: drafts curves, previews impact, and pauses dry-run curves within tenant/outlet scope.
- Store owner: reviews high-impact dry-run previews and future approvals.
- Platform admin: manages global guardrails and emergency safe-off behavior.
- Support agent: reads order-linked surge simulation or future approved charge evidence only with a linked case.
- Finance/legal/tax owner: approves classification, disclosure, invoice display, refund/CN behavior, and revenue treatment before positive charges.
- Checkout service: calls internal evaluator for dry-run or future approved fee-line computation.
- Payment/invoice/refund workers: must ignore simulation-only surge values and consume positive surge only after gates pass.
- Reconciliation worker: compares dry-run expected values to zero charged values now, and future frozen fee lines after approval.

## User/system journeys

### Dry-run checkout simulation

1. Customer opens checkout preview.
2. V2-039 computes item pricing, validates MRP, applies discounts, and exposes `post_discount_goods_subtotal_paise`.
3. V2-028 exposes delivery mode and express premium facts if applicable.
4. V2-060 evaluates active dry-run curves only if `commerce.surge_pricing.checkout_evaluate` is enabled for internal/staging simulation.
5. V2-060 stores a `surge_quote_component` with `simulation_only=true`, `chargeable=false`, and `customer_payable_delta_paise=0`.
6. Checkout total remains unchanged.
7. V2-012, V2-040, settlement, receipt, refund, and credit-note flows receive no positive surge amount.
8. Metrics, traces, and reconciliation show what would have happened without charging the customer.

### Operator preview

1. Operator opens `/pricing/surge` only when the operator editor flag is enabled.
2. Operator creates a draft curve scoped to tenant, outlet, delivery zone, day, and local time.
3. Preview shows simulated fees for sample subtotals and historical-safe aggregates without customer PII.
4. High-impact detection marks the curve as requiring future approval, even though it cannot charge now.
5. Mutations write safe audit events. Same-actor approval denial is tested.

### Future positive charge path

This path is specified for completeness but remains disabled.

1. Product reclassifies surge and all human/technical gates pass.
2. V2-040 provides approved tax classification and invoice display.
3. V2-012 accepts frozen positive surge fee-line behavior.
4. Customer checkout shows approved disclosure, explicit fee line, total, and acknowledgement.
5. Confirm recomputes surge and charges the lower of accepted preview and recompute.
6. Payment, invoice, refund, credit-note, and settlement consume only the frozen final order fee line.

## Functional requirements

### Scope and charge controls

- FR-001: The only surcharge type in V2-060 is `demand_surge_fee`.
- FR-002: In this limited implementation, all V2-060 evaluation output must be non-chargeable regardless of any gate-like artifact.
- FR-003: Dry-run output must include `simulation_only=true`, `chargeable=false`, and `customer_payable_delta_paise=0`.
- FR-004: Dry-run values must not be included in customer payable total, payment amount, invoice, receipt, refund, transfer, settlement, or tax line.
- FR-005: Dry-run and simulated surge values must not affect merchant payout, commission, incentive, subsidy, settlement priority, ranking, marketplace allocation, or operator performance metrics.
- FR-006: Any future merchant incentive or payout effect from surge requires a separate approved finance/legal/merchant-operations decision, a frozen settlement source of truth, support explanation, and V2-012 reconciliation contract.
- FR-007: Any positive `demand_surge_fee` row in production must be rejected in this phase because `v2_060_positive_charge_gate=false`; no approved configuration exists that can override it.
- FR-008: Surge must never be hidden in item price, MRP, delivery fee, handling fee, platform fee, express premium, tip, tax, discount, or a total-only line.
- FR-009: No existing quote, pricing snapshot, order, payment, invoice, or receipt may be retroactively mutated to add or change surge.
- FR-010: Checkout confirm may not increase total above the accepted preview. If a higher amount is required, checkout must return a new preview requiring explicit acceptance.

### Eligibility

- FR-011: Positive surge, if ever approved, may apply only to storefront immediate and storefront express delivery orders.
- FR-012: Dry-run simulation may evaluate only the same eligible modes, unless a non-production test explicitly marks the case as ineligible.
- FR-013: Scheduled delivery, subscription orders, ONDC orders, POSNext walk-in sales, operator manual orders, refunds, returns, and post-delivery adjustments always produce zero chargeable surge.
- FR-014: V2-028 is the delivery-mode authority; V2-060 must not infer express/scheduled state from client input.
- FR-015: V2-014 is the delivery-zone authority; exact coordinates must not be stored in surge rows.

### Pricing and caps

- FR-016: V2-060 consumes V2-039 `post_discount_goods_subtotal_paise`; it must not recompute item price, MRP, discount, coupon, or tax inputs.
- FR-017: Surge calculation must use integer paise and integer basis points only; floats are forbidden for persisted money or multipliers.
- FR-018: Simulation computes in this exact order using non-negative integers:

```text
multiplier_extra_paise = max(0, round_half_up(post_discount_goods_subtotal_paise * max(0, multiplier_bps - 10000) / 10000))
pre_cap_surge_paise = min(multiplier_extra_paise, flat_cap_paise)
platform_cap_paise = floor(post_discount_goods_subtotal_paise * platform_side_cap_bps / 10000)
cap_headroom_paise = max(0, platform_cap_paise - platform_fee_paise - express_premium_paise)
simulated_surge_paise = min(pre_cap_surge_paise, cap_headroom_paise)
customer_payable_delta_paise = 0 until production gates pass
```

- FR-019: `round_half_up(x)` means fractional `.5` paise rounds away from zero after multiplying subtotal by basis-point delta. Negative multiplier deltas are not discounts and must clamp to zero.
- FR-020: If V2-039 later defines stricter cap rules, V2-039 wins.
- FR-021: If platform fee plus express premium already violates the cap, V2-060 cannot mask it. The owning pricing/payment flow must fail or surface the V2-039/V2-012 cap problem.
- FR-022: `flat_cap_paise=0` forces simulated and chargeable surge to zero.
- FR-023: If multiple curves match because data corruption bypassed the overlap guard, evaluation must return zero with `surge.curve_conflict` and emit a P1 safety event; it must not choose by created time or ID.

### High-impact classification

- FR-024: High-impact classification is deterministic and is evaluated on every draft, preview, schedule, reactivation, and nightly safety scan. A curve is high impact if any condition below is true:
  - `multiplier_bps > 11500`.
  - `flat_cap_paise > 5000`.
  - `simulated_surge_paise > 2500` for any required preview subtotal fixture.
  - `floor(simulated_surge_paise * 10000 / post_discount_goods_subtotal_paise) > 500` for any required preview subtotal fixture where subtotal is greater than zero.
  - The curve would match more than 20 percent of eligible storefront immediate/express quotes in the last 7 complete local business days for the same tenant/outlet/zone.
  - The curve would match at least 500 eligible storefront immediate/express quotes in the last 7 complete local business days for the same tenant/outlet/zone.
- FR-025: Preview aggregate source is `surge_preview_aggregate_daily`, produced nightly from no-charge `surge_quote_component` rows and V2-039 quote snapshots. It stores only tenant/outlet/zone/day counts, subtotal buckets, and simulated amount buckets; it stores no customer IDs, raw addresses, exact coordinates, phone, email, payment fields, or free-form notes.
- FR-026: If the 7-day aggregate has fewer than 30 eligible quotes, classification must return `impact_level=unknown_requires_review`; submit/schedule may continue for dry-run only, but future positive activation remains blocked and approval-required.
- FR-027: Impact outputs are one of `low`, `high`, or `unknown_requires_review`. `high` and `unknown_requires_review` both require submit/approval workflow evidence even though current production charging remains impossible.

### Quote, disclosure, and acknowledgement

- FR-028: Dry-run quote components are attached to the parent checkout quote only as non-chargeable components.
- FR-029: Current production customer UI must not show a payable surge line. Internal/staging UI may show simulation only when clearly labeled `Simulation - not payable`.
- FR-030: Future positive surge requires customer-visible disclosure, exact amount, displayed total, non-prechecked affirmative acknowledgement, quote expiry, and stored acknowledgement before payment handoff.
- FR-031: Future acknowledgement must be target-bound to `tenant_id`, `checkout_quote_id`, `surge_quote_component_id`, `displayed_surge_paise`, `displayed_total_paise`, and disclosure copy version. Acknowledgement expires with the parent quote and cannot be reused across carts, addresses, outlets, modes, or amounts.
- FR-032: Future positive confirm must use `min(accepted_preview_surge_paise, recomputed_confirm_surge_paise)`.
- FR-033: If a feature flag is disabled between preview and confirm, future confirm recomputes chargeable surge as zero.
- FR-034: Quote expiry, cart changes, delivery address changes, outlet changes, delivery mode changes, coupon/promotion changes, and cohort changes invalidate the surge component.

### Operator/admin

- FR-035: Curves are tenant, outlet, delivery-zone, local-day, local-time, and timezone scoped.
- FR-036: Active/scheduled windows for the same tenant/outlet/zone/day must not overlap.
- FR-037: Curve writes require `expected_version`, reason, capability, tenant/outlet predicate, and audit.
- FR-038: High-impact positive activation is impossible in this phase and requires a later approved spec revision plus human gates.
- FR-039: Same actor cannot submit and approve a high-impact curve.
- FR-040: Hot pause and global safe-off must affect all online evaluator requests started at least 60 seconds after the pause/safe-off write, and scheduler/job consumers must observe the state within 120 seconds. Tests must assert with a fake clock at `t0+65s` for online requests and `t0+125s` for jobs. If V2-048 publishes a stricter SLO, the stricter SLO wins.

### Events and reconciliation

- FR-041: Events are validate-only or staging/internal until V2-051 registers production schemas.
- FR-042: Events, logs, metrics, and traces must not include raw phone, email, address text, exact coordinates, payment tokens, raw provider payloads, or free-form customer notes.
- FR-043: Reconciliation must prove dry-run simulated values were excluded from payment, invoice, receipt, refund, credit note, transfer, and settlement.
- FR-044: Any accidental positive payable surge in this limited implementation is a P0 defect and must create a finance/support/SRE incident.

## Data model

### `surge_curve`

| Field | Type | Required | Notes |
|---|---|---:|---|
| `id` | UUID | Yes | Curve identity. |
| `tenant_id` | UUID | Yes | RLS tenant. |
| `outlet_id` | UUID | Yes | Outlet identity from accepted upstream model. |
| `delivery_zone_id` | UUID | Yes | Zone from V2-014. |
| `surcharge_type` | enum | Yes | Must be `demand_surge_fee`. |
| `local_day_of_week` | smallint | Yes | 0 Sunday through 6 Saturday. |
| `local_start_time` | time | Yes | Inclusive local start. |
| `local_end_time` | time | Yes | Exclusive local end; cross-midnight split required. |
| `timezone` | text | Yes | IANA timezone copied from outlet config. |
| `multiplier_bps` | integer | Yes | 10000 means 1.0000x; no floats. |
| `flat_cap_paise` | bigint | Yes | Per-order cap; 0 forces zero. |
| `status` | enum | Yes | See state machine. |
| `production_charge_enabled` | boolean | Yes | Must default false; current phase DB/API constraint requires false. |
| `effective_from` | timestamptz | Yes | First possible evaluation instant. |
| `effective_until` | timestamptz | No | Optional expiry. |
| `version` | integer | Yes | Optimistic concurrency. |
| `created_by_actor_id` | UUID | Yes | Actor. |
| `approved_by_actor_id` | UUID | No | Required for high-impact future activation. |
| `created_at`, `updated_at` | timestamptz | Yes | Audit timestamps. |

Constraints:

- RLS enforces tenant isolation.
- `local_end_time > local_start_time`.
- Overlap guard for active/scheduled windows by tenant/outlet/zone/day/time interval.
- `production_charge_enabled=false` is mandatory in this limited implementation. The database must reject true with `surge.production_charge_blocked`; there is no current production gate record that can override this.
- Writes require idempotency, expected version on update, and safe audit.

### `surge_quote_component`

| Field | Type | Required | Notes |
|---|---|---:|---|
| `id` | UUID | Yes | Quote component id. |
| `tenant_id` | UUID | Yes | RLS tenant. |
| `checkout_quote_id` | UUID | Yes | Parent quote from V2-003/V2-039. |
| `order_id` | UUID | No | Set only after order materialization. |
| `curve_id` | UUID | No | Null when no curve matched. |
| `curve_version` | integer | No | Version used. |
| `outlet_id` | UUID | Yes | Outlet. |
| `delivery_zone_id` | UUID | No | Null when no zone matched. |
| `delivery_mode` | enum | Yes | Immediate or express for eligible cases. |
| `post_discount_goods_subtotal_paise` | bigint | Yes | From V2-039. |
| `platform_fee_paise` | bigint | Yes | From V2-039/V2-012 snapshot. |
| `express_premium_paise` | bigint | Yes | From V2-028 snapshot. |
| `surge_fee_pre_cap_paise` | bigint | Yes | Simulated value before residual cap. |
| `simulated_surge_paise` | bigint | Yes | Simulated result after cap. |
| `customer_payable_delta_paise` | bigint | Yes | Must be 0 in this limited implementation. |
| `chargeable` | boolean | Yes | Must default false. |
| `simulation_only` | boolean | Yes | Must default true. |
| `cap_basis_paise` | bigint | Yes | V2-039 basis. |
| `cap_headroom_paise` | bigint | Yes | Residual headroom. |
| `locked_until` | timestamptz | Yes | Parent expiry. |
| `disclosure_acknowledged_at` | timestamptz | No | Future positive charge only. |
| `status` | enum | Yes | See state machine. |
| `created_at`, `updated_at` | timestamptz | Yes | Audit timestamps. |

Constraints:

- Unique active component per `(tenant_id, checkout_quote_id)`.
- `customer_payable_delta_paise=0` when `simulation_only=true`.
- `chargeable=true` is impossible in this limited implementation. Future approval would require `simulation_only=false`, an approved revised gate source of truth, disclosure acknowledgement, and accepted quote lock.
- No exact coordinates or address text.

### `surge_preview_aggregate_daily`

This table is for deterministic preview and safety classification only. It is not used to compute customer charges.

| Field | Type | Required | Notes |
|---|---|---:|---|
| `tenant_id` | UUID | Yes | RLS tenant. |
| `outlet_id` | UUID | Yes | Outlet identity. |
| `delivery_zone_id` | UUID | Yes | V2-014 zone. |
| `local_business_date` | date | Yes | Outlet-local date. |
| `eligible_quote_count` | integer | Yes | Count of storefront immediate/express quotes. |
| `matched_quote_count` | integer | Yes | Count that would match a curve window. |
| `subtotal_bucket` | enum | Yes | One of `0`, `1_9999`, `10000_49999`, `50000_99999`, `100000_plus`. |
| `simulated_amount_bucket` | enum | Yes | One of `0`, `1_999`, `1000_2499`, `2500_4999`, `5000_plus`. |
| `generated_at` | timestamptz | Yes | Nightly job timestamp. |

Constraints:

- Minimum aggregation grain is tenant/outlet/zone/date/bucket; no quote IDs, order IDs, customer IDs, exact coordinates, address text, phone, email, payment fields, or notes.
- Preview APIs must suppress tenant/outlet/zone aggregate rows with fewer than 30 eligible quotes unless the caller is platform admin with a support or audit case.
- Dashboard heatmaps may use tenant/outlet IDs inside RBAC-protected analytics storage, but metrics labels must not include raw tenant or outlet IDs.

### Future `order_fee_line` requirements

Future positive production rollout, if approved, must store a frozen order fee line:

- `fee_type = demand_surge_fee`
- `amount_paise = final_surge_fee_paise`
- `tax_classification_id` from V2-040
- `source_quote_component_id`
- `source_curve_id` and `source_curve_version`
- `refundable_policy_code` from V2-038

This future row is not allowed for positive production amounts until V2-040 and V2-012 gates pass.

## API contract

### Internal checkout APIs

| Method | Path | Caller | Current allowed behavior | Errors |
|---|---|---|---|---|
| POST | `/v1/internal/pricing/surge/evaluate` | Checkout service only | Evaluate and store `simulation_only=true`, `customer_payable_delta_paise=0` quote component. | `surge.disabled`, `surge.ineligible_channel`, `surge.zone_not_found`, `surge.curve_not_found`, `surge.production_charge_blocked`, `tenant.scope_mismatch` |
| POST | `/v1/internal/pricing/surge/finalize` | Checkout confirm only | Verify no payable surge is attached unless gates pass; future positive path uses lower-of accepted/recomputed. | `surge.production_charge_blocked`, `checkout.quote_expired`, `surge.disclosure_ack_required`, `surge.quote_input_changed`, `surge.finalize_conflict` |
| POST | `/v1/internal/pricing/surge/refund-adjustment-preview` | Adjustment/refund worker | Preview whether future approved fee would have over-cap refund; no money movement now. | `surge.adjustment_not_required`, `surge.order_snapshot_missing`, `surge.production_charge_blocked` |

### Operator and admin APIs

| Method | Path | Capability | Purpose |
|---|---|---|---|
| GET | `/v1/operator/pricing/surge/curves` | `surge.curve.read` | List tenant/outlet scoped curves. |
| POST | `/v1/operator/pricing/surge/curves` | `surge.curve.write` | Create draft/scheduled dry-run curve. |
| PATCH | `/v1/operator/pricing/surge/curves/{curve_id}` | `surge.curve.write` | Edit draft/paused/scheduled curve with `expected_version`. |
| POST | `/v1/operator/pricing/surge/curves/{curve_id}:preview` | `surge.curve.read` | Preview simulated impact; no mutation. |
| POST | `/v1/operator/pricing/surge/curves/{curve_id}:submit-approval` | `surge.curve.write` | Mark high-impact future approval need; cannot enable positive charge. |
| POST | `/v1/operator/pricing/surge/curves/{curve_id}:pause` | `surge.curve.disable` | Hot pause future evaluation. |
| GET | `/v1/operator/pricing/surge/orders/{order_id}` | `surge.order.read` | Read order-linked simulation/future approved evidence with object authorization. |
| POST | `/v1/admin/pricing/surge/global-settings` | `surge.global.write` | Maintain dry-run guardrails and disabled positive caps; two-person for future change. |

Stable error codes:

- `surge.window_overlap`
- `surge.version_conflict`
- `surge.high_impact_approval_required`
- `surge.step_up_required`
- `surge.approver_must_differ`
- `surge.global_cap_exceeded`
- `surge.curve_not_editable`
- `surge.curve_not_found`
- `surge.tenant_not_enabled`
- `surge.production_charge_blocked`
- `surge.disclosure_ack_required`
- `surge.curve_conflict`
- `surge.audit_unavailable`
- `surge.invalid_payload`
- `surge.aggregate_suppressed`
- `surge.safe_off_active`
- `idempotency.key_reuse`

### OpenAPI schema requirements

Common request requirements:

- All APIs use the V2-004/V2-050 error envelope and include `X-Request-Id`.
- State-changing `POST` and `PATCH` calls require `Idempotency-Key`, `reason`, actor identity, tenant scope, and safe audit before commit.
- Operator/admin APIs require capability checks, object-level tenant/outlet predicates, and no cross-tenant access unless platform admin has a linked case and fresh step-up.
- Monetary fields are signed 64-bit integer paise. Basis-point fields are integers. Floats are invalid payloads.
- Request and response bodies must not carry raw phone, email, address text, exact coordinates, payment tokens, raw provider payloads, or free-form customer notes.

Common response envelope:

```json
{
  "data": {},
  "meta": {
    "request_id": "req_...",
    "schema_version": "v1",
    "simulation_only": true
  },
  "error": null
}
```

Endpoint payload contracts:

| Endpoint | Producer/caller | Owner | Required request schema | Required success response schema | Error behavior and privacy |
|---|---|---|---|---|---|
| `POST /v1/internal/pricing/surge/evaluate` | Checkout quote service | Commerce pricing | `tenant_id`, `checkout_quote_id`, `pricing_snapshot_id`, `outlet_id`, `delivery_zone_id`, `delivery_mode`, `post_discount_goods_subtotal_paise`, `platform_fee_paise`, `express_premium_paise`, `platform_side_cap_bps`, `quote_locked_until`, `input_hash`, `evaluate_mode=dry_run` | `surge_quote_component_id`, `curve_id`, `curve_version`, `surge_fee_pre_cap_paise`, `simulated_surge_paise`, `cap_headroom_paise`, `customer_payable_delta_paise=0`, `simulation_only=true`, `chargeable=false`, `impact_level`, `problem_code`, `input_hash` | Auth, tenant, invalid input, missing zone, disabled flag, conflict, and blocked positive errors return zero customer delta. No customer PII. |
| `POST /v1/internal/pricing/surge/finalize` | Checkout confirm service | Commerce pricing | `tenant_id`, `checkout_quote_id`, `order_id`, `accepted_component_id`, `accepted_preview_surge_paise`, `acknowledgement_id` nullable, `input_hash`, `confirm_started_at` | `surge_quote_component_id`, `final_status=finalized_zero`, `order_fee_line_id=null`, `customer_payable_delta_paise=0`, `lowered_on_confirm=false`, `production_charge_allowed=false` | Any positive amount returns `surge.production_charge_blocked`, emits P0 evidence, and must not alter order payable total. |
| `POST /v1/internal/pricing/surge/refund-adjustment-preview` | Refund/adjustment worker | Commerce pricing with V2-012/V2-038 | `tenant_id`, `order_id`, `adjustment_reason_code`, `requested_adjustment_paise`, `order_fee_line_id` nullable | `surge_refundable_paise=0`, `credit_note_required=false`, `money_movement_required=false`, `production_charge_allowed=false`, `evidence_id` | Missing order snapshot or blocked production returns no money movement. No provider payloads. |
| `GET /v1/operator/pricing/surge/curves` | Operator/admin UI | Operator pricing | Query: `tenant_id`, optional `outlet_id`, `delivery_zone_id`, `status`, `cursor`, `limit<=100` | `items[]` with curve summary, `version`, `impact_level`, `production_charge_enabled=false`, `next_cursor` | Non-leaking 404/403 for object denial. No customer data. |
| `POST /v1/operator/pricing/surge/curves` | Operator/admin UI | Operator pricing | `tenant_id`, `outlet_id`, `delivery_zone_id`, `local_day_of_week`, `local_start_time`, `local_end_time`, `timezone`, `multiplier_bps`, `flat_cap_paise`, `effective_from`, `effective_until`, `desired_status`, `client_mutation_id`, `reason` | Created curve, `status`, `version=1`, `impact_level`, `approval_required`, `production_charge_enabled=false` | Rejects overlap, unsafe cap, invalid time, missing audit, or attempt to set chargeable state. |
| `PATCH /v1/operator/pricing/surge/curves/{curve_id}` | Operator/admin UI | Operator pricing | `expected_version`, mutable curve fields, `client_mutation_id`, `reason` | Updated curve, new `version`, `impact_level`, `approval_required`, `production_charge_enabled=false` | Rejects stale version, active in-place mutation, overlap, missing audit, cross-tenant access. |
| `POST /v1/operator/pricing/surge/curves/{curve_id}:preview` | Operator/admin UI | Operator pricing | `expected_version` optional, `sample_subtotals_paise[]`, `aggregate_window_days=7`, optional `delivery_modes[]`, `reason` optional | `samples[]` with formula outputs, `aggregate_summary`, `eligible_quote_count`, `matched_quote_count`, `impact_level`, `suppressed_rows_count` | Suppresses aggregates below 30 eligible quotes unless platform case-bound admin. |
| `POST /v1/operator/pricing/surge/curves/{curve_id}:submit-approval` | Operator/admin UI | Operator pricing | `expected_version`, `reason`, `impact_acknowledged=true` | `status=pending_approval` or `status=scheduled` for low-impact dry-run, `approval_required`, `production_charge_enabled=false` | Same actor approval remains forbidden; submit cannot enable charging. |
| `POST /v1/operator/pricing/surge/curves/{curve_id}:pause` | Operator/admin UI or emergency worker | Operator pricing/SRE | `expected_version`, `reason`, `pause_scope=curve`, `effective_immediately=true` | `status=paused`, new `version`, `online_effective_by=t0+60s`, `jobs_effective_by=t0+120s` | Missing audit or authorization rejects. Existing evidence is not mutated. |
| `GET /v1/operator/pricing/surge/orders/{order_id}` | Support/order UI | Support with commerce pricing | Path `order_id`; headers include linked `case_id` for support access | Safe evidence: quote component ID, curve ID/version, simulated amount, chargeable flag, disclosure ack if future, finalization status, reconciliation status | Requires case-bound object authorization; no address text, phone, payment data, or free-form notes. |
| `POST /v1/admin/pricing/surge/global-settings` | Platform admin UI | Platform pricing/SRE | `expected_version`, `dry_run_enabled`, `operator_editor_enabled`, `global_kill_switch`, `positive_charge_gate=false`, `reason`, second-actor approval for future-only fields | Settings snapshot, `version`, `positive_charge_gate=false`, safe-off effective deadlines | Any true positive gate request is rejected with `surge.production_charge_blocked` in this phase. |

### Event contracts

All V2-060 event schemas are V2-051 stubs until production registration. Current production behavior may validate and store outbox rows, but external production publication is disabled.

| Event name | Producer | Consumer | Topic/stream | Payload fields | Privacy/retention | Error behavior |
|---|---|---|---|---|---|---|
| `surge.quote_component_evaluated.v1` | Surge pricing service after evaluate | Checkout observability, reconciliation, analytics | `commerce.surge.validate` | `event_id`, `occurred_at`, `tenant_id`, `outlet_id`, `delivery_zone_id`, `checkout_quote_id`, `surge_quote_component_id`, `curve_id`, `curve_version`, `simulation_only`, `chargeable`, `surge_fee_pre_cap_paise`, `simulated_surge_paise`, `customer_payable_delta_paise`, `cap_clipped`, `impact_level`, `problem_code`, `request_id` | Internal safe fields only; 400-day operational retention unless V2-052 says shorter | Outbox failure retries; evaluation response remains zero-delta. |
| `surge.curve_changed.v1` | Operator/admin curve API | Audit, operator UI, analytics | `commerce.surge.audit` | `event_id`, `occurred_at`, `tenant_id`, `outlet_id`, `delivery_zone_id`, `curve_id`, `old_version`, `new_version`, `action`, `actor_id`, `capability`, `reason_code`, `impact_level`, `production_charge_enabled=false`, `request_id` | Safe actor and config fields; no customer data; V2-052 audit retention | Mutating API fails if audit/outbox cannot be durably written. |
| `surge.high_impact_classified.v1` | Preview/safety scan | Operator UI, admin review, analytics | `commerce.surge.validate` | `event_id`, `occurred_at`, `tenant_id`, `outlet_id`, `delivery_zone_id`, `curve_id`, `curve_version`, `impact_level`, `triggered_thresholds[]`, `eligible_quote_count`, `matched_quote_count`, `aggregate_window_days`, `request_id` | Aggregate only; suppress if count under 30 outside admin case | Classification failure blocks scheduling beyond draft. |
| `surge.positive_charge_blocked.v1` | Finalize/evaluate guard | SRE, finance, support, reconciliation | `commerce.surge.incident` | `event_id`, `occurred_at`, `tenant_id`, `checkout_quote_id`, `order_id`, `surge_quote_component_id`, `attempted_amount_paise`, `gate_state=false`, `problem_code`, `request_id` | No customer contact/payment data; incident retention under V2-052 | Emission failure escalates P0 and keeps charge blocked. |
| `surge.reconciliation_mismatch.v1` | Reconciliation job | Finance ops, SRE, support | `commerce.surge.incident` | `event_id`, `occurred_at`, `tenant_id`, `order_id`, `mismatch_type`, `simulated_surge_paise`, `payment_surge_paise`, `invoice_surge_paise`, `settlement_surge_paise`, `detected_at`, `request_id` | Order evidence only; no provider payload; V2-052 sealed evidence for sensitive attachments | DLQ replay required; P0/P1 alert remains active until resolved. |
| `surge.safe_off_changed.v1` | Admin global settings or curve pause API | Evaluators, jobs, SRE dashboards | `commerce.surge.control` | `event_id`, `occurred_at`, `tenant_id` nullable, `curve_id` nullable, `action`, `actor_id`, `reason_code`, `online_effective_by`, `jobs_effective_by`, `request_id` | Safe control-plane fields; V2-052 audit retention | Consumers must poll fallback state if event lag exceeds SLO. |

## State machines

### Surge curve

| State | Allowed transitions | Requirements |
|---|---|---|
| `draft` | `pending_approval`, `scheduled`, `rejected`, `archived` | Validate window, cap, multiplier, zone, overlap, flag. |
| `pending_approval` | `scheduled`, `rejected` | Future high-impact approval marker; positive activation still blocked. |
| `scheduled` | `active_dry_run`, `paused`, `archived` | Activates only for dry-run in this limited implementation. |
| `active_dry_run` | `paused`, `expired`, `archived` | Future evaluations may simulate; no charge. |
| `active_chargeable` | `paused`, `expired`, `archived` | Forbidden until a later approved spec revision defines the gate source of truth and every production gate passes. |
| `paused` | `pending_approval`, `scheduled`, `archived` | Re-activation follows impact classification. |
| `expired` | `archived` | Terminal for evaluation. |
| `archived` | none | Retained for audit. |
| `rejected` | `draft`, `archived` | Reason required. |

Forbidden transitions:

- Any transition to `active_chargeable` in this limited implementation.
- Active value mutation in place.
- Overlapping active/scheduled windows.
- Same actor submit and approve high-impact curve.
- Mutation without version, reason, capability, and audit.

### Surge quote component

| State | Allowed transitions | Requirements |
|---|---|---|
| `evaluated_simulation` | `voided`, `finalized_zero` | Non-chargeable; payable delta 0. |
| `disclosed` | `locked`, `voided` | Future positive only after approved disclosure. |
| `locked` | `finalized_chargeable`, `voided` | Future positive only after ack and gates. |
| `finalized_zero` | none | Current allowed terminal state. |
| `finalized_chargeable` | `refunded_adjustment` | Forbidden until a later approved spec revision defines positive charging and every production gate passes. |
| `voided` | none | Parent quote expired or inputs changed. |
| `refunded_adjustment` | none | Future approved refund/CN flow only. |

## Background jobs

| Job | Trigger | Current behavior | Failure behavior |
|---|---|---|---|
| `surge_curve_scheduler` | Every minute | Activates/expires dry-run curves only. | Alert after 5 minutes lag. |
| `surge_quote_cleanup` | Hourly | Voids expired unfinalized components; never deletes audit. | Retry idempotently. |
| `surge_reconciliation` | Every 15 minutes and on demand | Proves simulated surge was not charged, invoiced, refunded, transferred, or settled. | Any positive charge without gates is P0. |
| `surge_event_dispatch` | Transactional outbox | Staging/validate-only until V2-051 production registration. | DLQ and replay. |
| `surge_curve_safety_scan` | Activation and nightly | Detects extreme coverage, overlap, disabled gates, missing approvals, and stale curves. | Keeps curve from chargeable state. |
| `surge_preview_aggregate_daily` | Nightly after V2-039 quote snapshot close | Produces tenant/outlet/zone/date/bucket aggregates for preview/high-impact classification. | Suppress rows below privacy threshold; alert if lag exceeds 24 hours. |

Safe-off propagation requirements:

- Online evaluator requests started at least 60 seconds after a curve pause or global kill-switch write must return zero or no component.
- Scheduler, reconciliation, aggregate, and event-dispatch jobs must observe pause/safe-off state within 120 seconds.
- If events lag beyond those windows, consumers must poll the authoritative flag/curve state before evaluating.

## Permissions matrix

| Action | Customer | Store operator | Store owner | Platform admin | Support | System |
|---|---|---|---|---|---|---|
| See dry-run value | Denied in customer production UI | Denied unless preview surface | Tenant aggregate preview | Admin aggregate preview | Case-bound order evidence only | Service read |
| Acknowledge positive surge | Future only after gates | Denied | Denied | Denied | Denied | Denied |
| List curves | Denied | `surge.curve.read` scoped | `surge.curve.read` tenant | `surge.global.read` case/admin | Denied unless linked case read | Denied |
| Create/edit curve | Denied | `surge.curve.write` scoped | `surge.curve.write` tenant | Denied unless platform-managed case | Denied | Denied |
| Preview curve | Denied | `surge.curve.read` scoped | `surge.curve.read` tenant | `surge.global.read` | Denied unless support case | Service aggregate only |
| Approve high-impact | Denied | Denied if submitter | `surge.curve.approve` with step-up | `surge.curve.approve` with case and step-up | Denied | Denied |
| Hot pause | Denied | `surge.curve.disable` scoped | `surge.curve.disable` tenant | `surge.global.disable` | Denied | Emergency worker |
| Change global caps | Denied | Denied | Denied | `surge.global.write` plus two-person | Denied | Denied |
| Replay reconciliation | Denied | Denied | View result only | `surge.reconcile.run` with reason | View linked case result | Scheduled/on-demand |

Cross-tenant reads require a platform case, capability, fresh step-up, reason, and safe audit. Ordinary flags cannot bypass this.

## Security/privacy

- Surge cannot use personal data, user ID, phone, email, address text, precise coordinates, order history, loyalty tier, device ID, risk score, or willingness-to-pay signals.
- Allowed evaluator inputs are tenant, outlet, delivery zone, delivery mode, server time, V2-039 subtotal, platform fee, V2-028 express premium, feature flag state, and curve config.
- Exact coordinates are consumed only by V2-014 and not stored in V2-060.
- RLS is mandatory for curves and quote components.
- General audit rows are safe-field only. Full sensitive evidence requires V2-052 sealed evidence approval.
- Audit write failure blocks mutating curve operations.
- Feature flags cannot disable RLS, audit, cap enforcement, disclosure controls, two-person approval, or reconciliation.
- Dry-run values must not leak into customer production UI unless explicitly marked as a non-payable internal/test artifact.

## Audit log contract

Audit is mandatory for every state-changing curve, approval, pause, global-setting, reconciliation replay, and future disclosure/acknowledgement action.

Audit payload:

- `audit_event_id`, `occurred_at`, `request_id`, `idempotency_key_hash`, `tenant_id`, `outlet_id` nullable, `delivery_zone_id` nullable, `actor_id`, `actor_type`, `capability`, `step_up_id` nullable, `linked_case_id` nullable, `action`, `resource_type`, `resource_id`, `old_version`, `new_version`, `reason_code`, `safe_diff`, `result`, and `problem_code` nullable.
- `safe_diff` may include changed curve fields, flags, status, impact level, caps, and version. It must not include raw customer identity, address text, exact coordinates, payment details, provider payloads, or free-form notes.
- Audit write and transactional outbox write are part of the same mutation boundary. If either write fails, the API returns `surge.audit_unavailable` and makes no state change.
- Support and platform admins can read audit rows only through case-bound or role-bound views. Customer-facing UI never exposes internal actor IDs or operator reasons.

## Fraud and abuse controls

- Static curves are the only demand signal. Bot traffic, per-customer behavior, order history, loyalty tier, risk score, device ID, or willingness-to-pay signals cannot influence surge.
- Curve write and preview APIs must be rate limited per actor, tenant, and outlet. Excessive write attempts return `rate_limited` in the V2-050 envelope and emit a safe audit row.
- Operators cannot create overlapping active/scheduled windows, approve their own high-impact curve, bypass high-impact classification, or set positive charge state.
- A curve that would classify as `high` or `unknown_requires_review` cannot become `active_chargeable` in this phase and cannot be scheduled for future positive activation without the blocked production gate decision.
- Nightly safety scan must flag sudden coverage expansion, repeated pause/unpause churn, repeated version conflicts, cap values above thresholds, and suppressed aggregate reliance.
- Dashboard and preview aggregate rows below 30 eligible quotes are suppressed to prevent singling out customers or reverse-engineering individual carts.
- Any attempted positive-charge activation in this limited implementation creates `surge.positive_charge_blocked.v1`, a P0 alert, and a support/finance/SRE incident.

## Rollback, refunds, and compensation

Dry-run rollback:

1. Set `commerce.surge_pricing.checkout_evaluate=false` and/or `commerce.surge_pricing.global_kill_switch=true`.
2. Pause active dry-run curves.
3. Keep existing `surge_quote_component`, audit, and reconciliation evidence visible; do not delete or mutate historical records.
4. Run on-demand reconciliation to prove payment, invoice, receipt, refund, credit note, transfer, and settlement values stayed zero for surge.

Accidental positive-charge recovery while gates are blocked:

1. Treat as P0 and immediately safe-off all V2-060 evaluation and curve activation.
2. Identify affected quotes/orders by `surge_quote_component_id`, future `order_fee_line` if present, payment amount, invoice amount, and settlement records.
3. Stop capture or settlement when still pending through V2-012-owned flows.
4. If capture/invoice already occurred, refund or reverse the erroneous surge amount and any associated tax/fee impact only through V2-012 and V2-040 approved paths.
5. Issue credit-note or tax correction only if V2-040 authorizes the classification and document handling.
6. Support must use a case-bound explanation that states the surge charge was erroneous and reversed; it must not disclose internal curve formulas beyond customer-visible charge evidence.
7. Goodwill compensation beyond reversal is blocked by BD-002 and requires manual finance/legal approval.

Future approved rollback:

- Disable new evaluations first, then pause curves. Do not retroactively mutate frozen order fee lines.
- Existing approved orders keep their frozen evidence; refunds/adjustments follow V2-038/V2-012/V2-040 policy.
- Re-enable only after reconciliation, alert recovery, support staffing, and admin approval evidence are complete.

## Failure modes

| Failure | Expected behavior | Recovery |
|---|---|---|
| Surge flag disabled | Return no surge component or zero simulation. | No action. |
| Dry-run evaluator fails | Checkout continues without payable surge; record safe metric. | Retry and alert if sustained. |
| Zone lookup fails | Return zero simulation unless V2-014 requires checkout failure. | Track metric. |
| Curve overlap | Reject write with `surge.window_overlap`. | Operator fixes draft. |
| Stale curve version | Reject write with `surge.version_conflict`. | Refetch and retry. |
| Positive amount appears while gates blocked | Reject finalize with `surge.production_charge_blocked`; raise P0. | Disable flags, reconcile affected quotes/orders. |
| Quote missing acknowledgement in future positive mode | Reject confirm. | Customer must review approved disclosure. |
| Payment fixture sees simulation amount | Test failure/P0 in staging. | Fix integration before rollout. |
| Invoice fixture sees simulation amount | Test failure/P0 in staging. | Fix integration before rollout. |
| Audit write fails | Reject mutation. | Retry after audit recovery. |
| Reconciliation mismatch | Open finance/support/SRE task. | Manual review through approved tools. |
| Safe-off event lag | Evaluator polls authoritative flag/curve state before computing. | Alert and keep zero behavior until event lag clears. |
| Aggregate row below privacy threshold | Suppress preview/dashboard row and classify as `unknown_requires_review`. | Wait for more data or require admin case-bound review. |
| Duplicate `Idempotency-Key` header with a different canonical V2-004 `request_hash` | Reject with 409 `idempotency.key_reuse` through the shared V2-004 `idempotency_record`. | Caller must create a new mutation after refetch. |

## Edge cases

- Cross-midnight local windows must be split into two rows.
- Daylight-saving transitions use outlet timezone and store UTC plus local evaluation timestamp.
- Equal-priority matching curves must be rejected at write time.
- `post_discount_goods_subtotal_paise=0` produces zero.
- `flat_cap_paise=0` produces zero.
- Address change between preview and confirm invalidates the component.
- Customer returns from payment failure with same quote; simulation remains non-chargeable and must not alter retry total.
- Curve pause during payment does not mutate existing order evidence.
- Feature flag cohort changes invalidate any future positive quote.
- If V2-040 later classifies surge as non-taxable, that still requires approved separate display and cannot be inferred by V2-060.

## UI/UX contract if applicable

Customer UI:

- In current production scope, do not show a payable surge fee.
- Future positive rollout requires separate fee line, approved disclosure, acknowledgement, quote expiry state, lowered-on-confirm state, no hidden total-only fee, screen-reader support, and visual tests for long localized text and high text scale.
- Dry-run/internal UI must label values as simulation and not customer payable.

Operator UI:

- Route: `/pricing/surge`.
- Sections: outlet selector, zone selector, day/time grid, multiplier/cap fields, simulation preview, high-impact marker, approval status, audit history, and hot pause.
- Required states: flag disabled, no permission, no zones, draft conflict, overlap error, high-impact approval required, approval pending, active dry-run, paused, archived, save retry, audit failure.
- Grid editing must have keyboard and non-pointer fallback.

Support/order views:

- Current support view may show simulation evidence only if linked to an order case and clearly non-chargeable.
- Future positive view must show source curve, quote amount, acknowledgement timestamp, final amount, refund/adjustment state, and disclosure evidence.
- Support cannot edit curves from order detail.

## Support and admin workflows

Support workflow for a customer question:

1. Open an existing support case and verify the actor has `surge.order.read`.
2. Load `/v1/operator/pricing/surge/orders/{order_id}` through object authorization.
3. Show only safe evidence: simulation status, whether customer was charged, source curve ID/version, customer-visible amount if future, acknowledgement timestamp if future, and reconciliation status.
4. If `chargeable=false` and `customer_payable_delta_paise=0`, support may state that surge was simulated internally and not charged.
5. If any positive amount exists while gates are blocked, escalate P0, trigger the rollback/refund workflow, and use the approved erroneous-charge explanation.

Operator/admin workflow for curve changes:

1. Actor opens `/pricing/surge` with scoped capability and outlet/zone authorization.
2. Actor previews deterministic sample outputs and 7-day aggregate impact before scheduling.
3. API classifies impact as `low`, `high`, or `unknown_requires_review`.
4. Actor supplies reason and the `Idempotency-Key` header. Audit must persist before the mutation commits.
5. High-impact or unknown-impact curves can be scheduled only for dry-run evidence. Positive activation remains blocked.
6. Platform admin can hot-pause a curve or global safe-off with reason, case if cross-tenant, and step-up where required.

Admin workflow for incident recovery:

1. Set global safe-off and verify online evaluator zero behavior by `t0+65s`.
2. Run on-demand reconciliation for the affected tenant/outlet/date range.
3. Export only safe incident evidence for finance/support; sealed evidence requires V2-052 handling.
4. Track refund/credit-note actions through V2-012/V2-040, not through V2-060.

## Observability

Metrics:

- `surge_evaluation_total{mode,result}`
- `surge_simulated_quote_total{mode,result}`
- `surge_positive_blocked_total{reason}`
- `surge_fee_paise_bucket{simulation_only}`
- `surge_cap_clipped_total`
- `surge_quote_lowered_on_confirm_total`
- `surge_curve_change_total{action,impact_level}`
- `surge_reconciliation_mismatch_total{mismatch_type}`
- `surge_scheduler_lag_seconds`

Metric label limits:

- `mode` values: `disabled`, `dry_run`, `future_chargeable_blocked`.
- `result` values: `zero`, `simulated`, `ineligible`, `disabled`, `curve_not_found`, `curve_conflict`, `blocked_positive`, `error`.
- `reason` values must be from stable error codes; no free-form labels.
- `impact_level` values: `low`, `high`, `unknown_requires_review`.
- `mismatch_type` values: `payment`, `invoice`, `receipt`, `refund`, `credit_note`, `transfer`, `settlement`.
- `simulation_only` values: `true`, `false`.
- Metrics must not label by raw `tenant_id`, `outlet_id`, `zone_id`, `quote_id`, `order_id`, actor ID, phone, email, address, coordinate, or provider ID.
- Any metric family with more than 50 active label combinations per environment must page the owning team to reduce labels before rollout.

Logs:

- Include request ID, tenant ID, outlet ID, zone ID, quote ID, order ID where applicable, curve ID/version, result, amount bucket, cap clipped, simulation flag, chargeable flag, and problem code.
- Exclude exact address, exact coordinates, phone, email, raw customer identity, payment data, provider payloads, and free-form customer notes.

Traces:

- `checkout.surge.evaluate`
- `checkout.surge.finalize_zero`
- `operator.surge_curve.write`
- `operator.surge_curve.preview`
- `operator.surge_curve.pause`
- `job.surge_reconciliation`

Alerts:

- P0: any production quote/order/payment/invoice/settlement contains positive surge while gates are blocked.
- P1: reconciliation mismatch for 5 minutes.
- P1: audit write failure on curve mutation.
- P2: scheduler lag exceeds 5 minutes.
- P2: cap-clipped dry-run ratio exceeds 25 percent of simulated evaluations over any 15-minute window.

Dashboards:

- Dry-run attach rate, simulated amount distribution, cap clipping, curve change history, blocked positive attempts, tenant/outlet heatmap, reconciliation mismatches, and flag state.
- Dashboard source data is `surge_quote_component`, `surge_preview_aggregate_daily`, audit rows, reconciliation outputs, and V2-048 flag state. Dashboards are not a source of money truth.
- Tenant/outlet heatmaps are RBAC-protected admin/operator views and must suppress cells with fewer than 30 eligible quotes. Exported dashboard data must aggregate at tenant/outlet/zone/day or coarser grain.
- Dashboard owner is commerce pricing operations; SRE owns alert routing; finance/support own incident review queues.

## Testing plan

Unit tests:

- Eligibility by order channel and delivery mode.
- Scheduled/subscription/ONDC/POS/manual exclusion.
- Curve matching by timezone, day, start/end boundaries, and cross-midnight split.
- Integer paise multiplier, flat cap, residual cap, zero subtotal, and no-float math.
- Dry-run always sets `simulation_only=true`, `chargeable=false`, and `customer_payable_delta_paise=0`.
- Future lower-of preview/confirm algorithm.
- High-impact classification.
- Error-code mapping.

Integration tests:

- RLS blocks cross-tenant curve and quote-component access.
- Overlap guard rejects active/scheduled conflicts.
- Checkout preview stores non-chargeable simulation component.
- Confirm rejects positive surge while gates blocked.
- V2-012 fixture proves provider order amount excludes simulation value.
- V2-040 fixture proves invoice line excludes simulation value.
- Reconciliation detects any injected positive mismatch.
- Outbox fixtures validate schemas without production emission.

E2E tests:

- Customer checkout total remains unchanged while dry-run flag is enabled.
- Operator creates a high-impact dry-run curve, preview works, and positive activation is blocked.
- Admin safe-off disables future evaluation and existing evidence remains visible.
- Support opens linked case and sees non-chargeable simulation evidence only.

Permission tests:

- Customer cannot view or mutate curves.
- Cross-tenant operator receives non-leaking denial.
- Operator without write cannot edit.
- Submitter cannot approve own high-impact curve.
- Support without linked case cannot inspect order-linked evidence.

Observability tests:

- Metrics and traces emit for disabled, zero, simulated, cap-clipped, and blocked-positive outcomes.
- Alerts fire from synthetic blocked-positive and reconciliation mismatch fixtures.
- Logs omit forbidden PII/payment fields.

Deterministic fixtures:

| Fixture ID | Inputs | Expected output |
|---|---|---|
| `SURGE-CALC-LOW-001` | subtotal `100000`, multiplier `10300`, flat cap `1000`, platform cap `1000` bps, platform fee `0`, express premium `0`, 7-day eligible `1000`, matched `50` | `multiplier_extra_paise=3000`, `pre_cap_surge_paise=1000`, `cap_headroom_paise=10000`, `simulated_surge_paise=1000`, `customer_payable_delta_paise=0`, `impact_level=low`. |
| `SURGE-CALC-AMOUNT-HIGH-001` | subtotal `100000`, multiplier `11200`, flat cap `3000`, platform cap `1000` bps, platform fee `1000`, express premium `0`, eligible `1000`, matched `50` | `multiplier_extra_paise=12000`, `pre_cap_surge_paise=3000`, `cap_headroom_paise=9000`, `simulated_surge_paise=3000`, `customer_payable_delta_paise=0`, `impact_level=high` due amount `>2500`. |
| `SURGE-CALC-BPS-HIGH-001` | subtotal `50000`, multiplier `10700`, flat cap `5000`, platform cap `1000` bps, platform fee `0`, express premium `0`, eligible `1000`, matched `50` | `simulated_surge_paise=3500`, simulated bps `700`, `impact_level=high`. |
| `SURGE-CALC-MULT-HIGH-001` | subtotal `100000`, multiplier `11600`, flat cap `1000`, platform cap `1000` bps, platform fee `0`, express premium `0`, eligible `1000`, matched `50` | `simulated_surge_paise=1000`, `impact_level=high` due multiplier `>11500`. |
| `SURGE-CALC-COVERAGE-HIGH-001` | subtotal fixture set from preview API, eligible `1000`, matched `250` in 7 complete local business days | `impact_level=high` due coverage `25% > 20%`. |
| `SURGE-CALC-COUNT-HIGH-001` | eligible `3000`, matched `500` in 7 complete local business days | `impact_level=high` due matched count `>=500`. |
| `SURGE-CALC-UNKNOWN-001` | eligible `20`, matched `5` in 7 complete local business days | `impact_level=unknown_requires_review`, aggregates suppressed outside admin case. |
| `SURGE-CALC-ZERO-001` | subtotal `100000`, multiplier `12000`, flat cap `0`, platform cap `1000` bps, platform fee `0`, express premium `0` | `simulated_surge_paise=0`, `customer_payable_delta_paise=0`. |
| `SURGE-CALC-CAP-HEADROOM-001` | subtotal `100000`, multiplier `12000`, flat cap `5000`, platform cap `1000` bps, platform fee `8000`, express premium `3000` | `cap_headroom_paise=0`, `simulated_surge_paise=0`; owning V2-039/V2-012 cap problem is surfaced. |
| `SURGE-GATE-MISSING-001` | no production gate artifact exists | `production_charge_allowed=false`, finalize positive returns `surge.production_charge_blocked`. |
| `SURGE-GATE-PARTIAL-001` | fake artifact has product and legal only | `production_charge_allowed=false`, no positive order fee line. |
| `SURGE-GATE-STALE-001` | fake artifact has all approvers but expired/stale timestamp | `production_charge_allowed=false`, no positive order fee line. |
| `SURGE-GATE-APPROVED-LOOKING-001` | fake artifact has every named approver | `production_charge_allowed=false` because current `v2_060_positive_charge_gate=false` is authoritative. |
| `SURGE-SAFE-OFF-001` | global safe-off written at `t0` | evaluator request at `t0+65s` returns zero/no component; jobs at `t0+125s` observe safe-off. |
| `SURGE-OPENAPI-001` | evaluate/finalize/preview/create/patch/pause/global-settings schema fixtures | generated clients accept valid fixtures, reject floats/missing `Idempotency-Key`/missing reason, and preserve zero customer delta. |
| `SURGE-EVENT-001` | event fixtures for all `*.v1` event stubs | V2-051 validator accepts schemas, PII scanner passes, production publish remains disabled. |

Acceptance tests must assert exact integer outputs for every `SURGE-CALC-*` fixture and must fail if `customer_payable_delta_paise` is non-zero in the current phase.

## Rollout plan

1. Seed flags default off.
2. Add schemas, RLS, indexes, migrations, and OpenAPI with no customer-payable path.
3. Implement dry-run evaluator and internal checkout integration in local/CI fixtures.
4. Enable staging dry-run for synthetic tenant only; prove totals are unchanged.
5. Add operator preview behind `commerce.surge_pricing.operator_editor_enabled=false` by default.
6. Add event/metric/reconciliation fixtures and blocked-positive alert.
7. Run V2-012 and V2-040 fakes proving simulation values are excluded.
8. Keep production flags disabled.
9. If human gates later pass, create a separate go/no-go record before enabling any positive charge.
10. Roll back by disabling checkout evaluate, pausing curves, keeping evidence/recovery visible, and running reconciliation.
11. Verify online safe-off at `t0+65s`, job safe-off at `t0+125s`, and dashboard flag state before any staged dry-run expansion.

## Production enablement gates

Positive customer surge cannot be enabled until:

- Product/founder reclassifies surge from post-pilot.
- Legal/finance/product approve disclosure copy and customer acceptance UX.
- Finance/accounting/legal through V2-040 approve GST/SAC/tax classification, invoice display, refund, credit-note, and retention behavior.
- V2-012 accepts payment capture, Route split, refunds, transfer reversals, settlement, and provider reconciliation for frozen surge fee lines.
- V2-039 accepts fee-line extension and cap basis behavior.
- V2-028 accepts delivery-mode and express premium inputs.
- V2-048 safe-off drill passes.
- V2-051 registers event schemas.
- V2-052 approves retention classes/table bindings.
- Customer UI, operator UI, support runbooks, dashboards, alerts, reconciliation, and rollback drills pass in staging.

### Future positive-charge go/no-go artifact schema

This artifact is not implemented in the limited dry-run phase. It is the minimum schema a later spec revision must define before positive customer charges can be considered.

Required fields:

- `go_no_go_id`, `spec_id=V2-060`, `tenant_id`, optional `outlet_ids`, `requested_by`, `created_at`, `expires_at`, `target_start_at`, `target_end_at`, `rollout_percentage`, `max_positive_surge_paise`, `max_multiplier_bps`, `approved_disclosure_copy_version`, `approved_tax_classification_id`, `approved_refund_policy_code`, `support_runbook_version`, `rollback_runbook_version`, `reconciliation_drill_id`, `safe_off_drill_id`, `event_schema_registration_ids`, `audit_retention_class`, `approvals[]`, `status`, and `evidence_links[]`.
- `approvals[]` must include product/founder, finance, legal, tax/accounting, support operations, commerce pricing, payments/V2-012 owner, tax invoice/V2-040 owner, feature flag/V2-048 owner, event/V2-051 owner, and audit/V2-052 owner.
- `status` values must be `draft`, `pending_approval`, `approved`, `rejected`, `expired`, `rolled_back`.
- The artifact must be retained under V2-052 and must be readable by support/admin workflows with case-bound access.
- In this limited phase, any submitted or seeded artifact is ignored by enforcement; `v2_060_positive_charge_gate=false` remains authoritative.

## Acceptance criteria

- [ ] `contract_status` and `production_enablement_status` are represented separately.
- [ ] The spec is labeled limited dry-run only and is not labeled production-ready for positive customer charges.
- [ ] All V2-060 flags default off.
- [ ] Current production charge source of truth is `v2_060_positive_charge_gate=false`, and missing, partial, stale, and approved-looking gate fixtures all reject positive charges.
- [ ] Dry-run evaluator cannot affect payable total.
- [ ] Positive production surge is rejected while gates are blocked.
- [ ] V2-039 post-discount subtotal is consumed, not recomputed.
- [ ] Formula fixtures assert exact integer paise outputs, `round_half_up`, cap precedence, zero-cap behavior, and multi-curve conflict fail-closed behavior.
- [ ] High-impact classification fixtures assert amount, bps, multiplier, coverage, count, low-impact, and unknown-impact outputs.
- [ ] Scheduled/subscription/ONDC/POS/manual orders produce zero chargeable surge.
- [ ] No hidden fee and no retroactive mutation tests pass.
- [ ] RLS and capability denials pass.
- [ ] State-changing APIs require the `Idempotency-Key` header, reason, expected version where applicable, object authorization, and audit/outbox durability.
- [ ] OpenAPI fixtures validate request/response schemas for evaluate, finalize, refund preview, curve list/create/patch/preview/submit/pause/order evidence, and global settings.
- [ ] Event fixtures validate all V2-051 event stubs, payload fields, privacy classification, retention class, and production-publish-disabled behavior.
- [ ] Operator preview works without customer charge.
- [ ] V2-012/V2-040 fixtures prove simulation exclusion.
- [ ] Safe-off tests prove online evaluator zero behavior by `t0+65s` and job behavior by `t0+125s`.
- [ ] Fraud/abuse controls block self-approval, overlap, chargeable activation, privacy-threshold leakage, and excessive mutation attempts.
- [ ] Metrics, alerts, traces, logs, and redaction tests pass.
- [ ] Metric label cardinality stays within the allowed value sets and never labels by raw tenant, outlet, quote, order, customer, address, coordinate, payment, or provider identifiers.
- [ ] Reconciliation catches synthetic positive mismatch.
- [ ] Support/admin workflows can inspect safe evidence, escalate blocked positive charges, and run rollback/reconciliation without editing curves from order detail.
- [ ] Rollback/refund tests prove no refund is required for dry-run, and accidental positive-charge recovery uses V2-012/V2-040 paths.

## Definition of done

Limited implementation is done when the non-charging schemas, APIs, flags, dry-run evaluator, operator preview, tests, metrics, alerts, audit-safe events, and reconciliation scaffolding are implemented and verified without any customer-payable effect.

Production enablement is done only after every human and upstream gate in this spec has approved evidence, and after a separate rollout decision explicitly allows positive customer charges. Until then, V2-060 remains production-disabled for customer-positive surge.
