spec_id: V2-043
title: V2-043: Fraud Detection, Risk Scoring, and Abuse Mitigation
contract_status: Contract repaired but production blocked
production_enablement_status: Blocked by BD-043 rollout gates
source_v2_spec: specs_v2/V2-043-fraud-detection-risk-scoring-and-abuse-mitigation.md
worker_source: not_applicable_existing_ready_spec
generated_at: 2026-06-13

# V2-043: Fraud Detection, Risk Scoring, and Abuse Mitigation

## Status

Contract repaired as a deterministic MVP risk-controls contract; production enforcement remains blocked until gates close.

Production enforcement is not ready until the `BLOCKED DECISION` items and rollout gates in this file are closed with named owner approval. Model-based scoring, third-party fraud SaaS, behavioral biometrics, and cross-tenant signal sharing are deferred.

## Owner

Identity and security owner, with implementation review from payments, checkout, promotions, support, privacy, and platform operations owners.

## Summary

V2-043 defines the fraud and abuse risk engine for storefront-channel actions. It evaluates tenant-scoped signals, writes immutable scoring snapshots, returns an action decision, and drives manual review, false-positive correction, allowlist/denylist operations, and abuse observability.

The MVP is deterministic. Every decision is computed from versioned rules, input context, and signal snapshots stored with the decision. Callers enforce the decision at the named decision points: auth, checkout, payment/refund, cash on delivery, coupon application, and support-sensitive actions.

## Problem

Zapna's pilot risk surface includes OTP abuse, fake-account creation, coupon farming, COD refusal/RTO abuse, refund fraud, chargebacks, payment-instrument reuse, and support-assisted refund/account abuse. These risks cross auth, checkout, payments, promotions, returns, and support, so they cannot be solved by one caller's local checks.

Implementation needs a single risk contract that is explainable, tenant-isolated, auditable, privacy-minimized, and safe to disable or run in shadow mode. The contract must not expose rule names, scores, or signal details to customers.

## Goals

- Provide a deterministic `riskService.evaluate()` contract with immutable rule and signal snapshots.
- Define the exact MVP signal catalogue, weights, predicates, and retention behavior.
- Define per-action decision behavior for auth, checkout, payment/refund, COD, coupon, and support.
- Provide manual review, second approval, false-positive handling, and customer-safe messaging.
- Keep PII out of risk evidence, logs, metrics, events, and support exports.
- Enforce tenant isolation in API, database, events, workers, Redis keys, review queues, and operator tools.
- Ship behind flags with shadow mode, drift monitoring, false-positive rollback, and staged enforcement.

## Non-Goals

- ML model training, batch inference, real-time ML scoring, or model-risk governance in MVP.
- Third-party fraud products such as Sift, Forter, Riskified, Signifyd, or behavioral-biometrics SDKs.
- Cross-tenant consortium fraud lists or shared customer/device fingerprints.
- ONDC fraud, settlement, or buyer-app identity controls.
- A broad advanced fraud workbench with graph exploration, investigator notebooks, case exports, or custom query builders.
- Changing the checkout, payment, refund, coupon, support, auth, or feature-flag source of truth owned by their specs.

## Users and Personas

- Customer: sees only fixed, customer-safe messages and may contact support.
- Store operator or supervisor: views tenant-scoped review cases and resolves cases within assigned tenant/outlet capability.
- Support agent: opens a false-positive or appeal case from an order, refund, account, or ticket context without viewing raw score internals unless granted fraud capability.
- Fraud analyst: reviews signals, decisions, queues, false positives, allowlists, denylists, and rule effectiveness.
- Platform admin: manages platform-default rule sets and emergency rollout flags through approved capabilities.
- System caller: auth, checkout, payment, refund, coupon, and support services call the evaluator and enforce decisions.
- Privacy/compliance owner: audits retention, erasure exceptions, evidence minimization, and access logs.

## Assumptions

- V2-004 provides OpenAPI, auth middleware, RLS, idempotency, error envelope, and request correlation.
- V2-012 owns PhonePe PG provider event ledgers, payment/refund state, chargeback/dispute ingestion, and provider signatures.
- V2-026 owns step-up token issuance, step-up action registry, OTP hardening, and shared rate-limit primitives.
- V2-038 owns returns, RTO, refund workflow state, and post-delivery evidence.
- V2-039 owns promotion/coupon validation, discount budgets, and coupon apply/confirm semantics.
- V2-042 owns support ticketing and Freshdesk synchronization.
- V2-048 owns feature flag evaluation and kill-switch delivery.
- V2-051 owns outbox event registry and schema validation.
- V2-052 owns global audit and retention matrices; this spec defines fraud-specific minimums.
- V2-027 owns erasure execution and erased-user reference semantics consumed by this fraud retention contract.
- Old ADRs and old specs are evidence only; this file is the V2-043 implementation contract.

## Dependencies

### Upstream

- `V2-004` Storefront API base: `/v1` routing, auth, idempotency, error envelopes, RLS, request IDs.
- `V2-011` Notifications: SMS/WhatsApp delivery events consumed as signals.
- `V2-012` PhonePe PG: payment, refund, dispute, and chargeback events consumed as signals.
- `V2-026` Auth step-up: step-up token validation, action registry, OTP/rate-limit primitives.
- `V2-030` Admin/team management: platform fraud capabilities and two-person approval actors.
- `V2-038` Post-delivery exceptions: RTO, failed-delivery, refund-request, and refund-outcome events.
- `V2-039` Pricing/promotions: coupon apply and confirm decision points.
- `V2-042` Support: ticket-linked appeal and support-sensitive action decision points.
- `V2-048` Feature flags: rollout, shadow mode, enforcement, and kill switches.
- `V2-050` API versioning: `/v1` route compatibility and generated client contract.
- `V2-051` Event registry: risk event schemas and consumer compatibility.
- `V2-052` Audit/retention: retention classes, immutable audit storage, erasure exceptions.
- `V2-027` Privacy erasure: erasure execution, erased-user references, and legal-hold exceptions.

### Downstream

- `V2-055` phone-number change must consume `support_sensitive_action` and `account_change` risk decisions.
- `V2-044`, `V2-045`, `V2-058`, and other deferred money features must consume this evaluator before enabling wallet credits, recurring-order trials, tips, or similar abuse-sensitive flows.

## MVP Scope

MVP includes:

- Deterministic rule evaluation only.
- Tenant-specific and platform-default rule sets with versioned snapshots.
- Redis sliding-window counters used only as a counting primitive; durable correctness lives in Postgres rows.
- Immutable risk decisions and manual review cases.
- Durable `risk_decision_override` rows for remediation, caller resume, rollback, and reconciliation.
- Allowlist/denylist entries with expiry, reason, step-up, and second approval.
- Operator/admin routes for queue, list, and rule management.
- False-positive workflow linked to support tickets and review cases.
- Shadow mode and staged enforcement by action family.

MVP excludes:

- Automated model training or inference.
- Rule authoring with arbitrary code or SQL.
- Customer-facing explanation of scores, rule names, or signals.
- Cross-tenant signal joins.
- Bulk case export beyond audited compliance reads.

## Domain Invariants

- Every persisted row includes `tenant_id`, except platform-default rule rows where `tenant_id IS NULL`.
- Every worker processes one tenant at a time. Queue payload tenant IDs are hints only; workers reload the source object and derive tenant server-side before writes.
- Every risk decision is immutable after creation. Corrections create override or false-positive rows; they never mutate the original score snapshot.
- Active rule rows are immutable. Rule changes create a new rule-set version.
- A decision response must include `decision_id`, `rule_set_version`, `score_band`, `decision`, stable error code, and `enforcement_mode`.
- Manual review approval, false-positive remediation, support appeal remediation, and risk override approval write a `risk_decision_override` row. Callers resume only from that row and never infer approval from a review-case status alone.
- Customers never receive risk score, signal names, rule names, subject hashes, or investigator notes.
- Raw phone numbers, emails, names, street addresses, full IPs, PAN/card data, UPI handles, OTPs, bearer tokens, and provider secrets are forbidden in risk evidence.
- Allowlist entries can only bypass the actions and subject scope explicitly listed on the entry.
- Denylist entries short-circuit only inside the same tenant and configured subject/action scope.
- Cross-tenant risk sharing is forbidden in MVP, including shared device, phone, address, payment, or coupon-abuse lists.
- If scoring fails at an enforcing decision point, no irreversible money, coupon, COD, refund, support-sensitive, or auth side effect proceeds.

## Source of Truth and Write Paths

Risk is an advisory/enforcement layer for named decision points. It does not become the source of truth for orders, payments, refunds, coupons, support tickets, auth sessions, or customer preferences.

| Object or behavior | Source of truth | Writers | Readers/consumers | Audit and rollback rule |
|---|---|---|---|---|
| Active rule set and thresholds | `risk_rule_set` plus `risk_rule` in Postgres | Admin rule APIs only | `riskService.evaluate()`, admin UI, audit | Activation writes `risk.rule_set.activated.v1`; rollback activates a new prior-version clone, never edits active rows. |
| Derived risk signal | `risk_signal` in Postgres | `risk_signal_derive`, manual signal API | Evaluator, review UI, metrics | Signal creation writes `risk.signal.recorded.v1`; bad signals are corrected by expiry or negative manual signal, not mutation. |
| Sliding velocity count | Redis counter plus durable source ledger | Auth/rate workers | Signal derivation only | Redis is a cache/counting primitive. Lost Redis state degrades only current velocity signals. |
| Risk decision | `risk_decision` in Postgres | `POST /v1/risk/evaluations` | Owning caller, review UI, support summary, dashboards | Immutable. Rollback changes flags or writes overrides; it does not update decisions. |
| Manual review case | `risk_review_case` in Postgres | Evaluation transaction, review APIs, SLA sweeper | Operator queue, support, caller resume | Status transitions write audit and events. Review approval is not sufficient for caller resume unless an override exists when side effects were paused. |
| Decision override/remediation | `risk_decision_override` in Postgres | Review resolution, false-positive closure, override revoke API | Owning caller resume, support, audit, metrics | Override is the durable source of truth for allow-once, deny-once, remediation, expiry, revoke, and reconciliation. |
| Allowlist/denylist entry | `risk_allowlist` or `risk_denylist` in Postgres | List APIs or approved review resolution | Evaluator, operator list UI, audit | Expiry/revoke changes list state only; historical decisions remain unchanged. |
| False-positive or appeal case | `risk_false_positive_case` in Postgres plus linked V2-042 ticket | Support/fraud APIs | Support, fraud, dashboards | Confirmed false positives write remediation/override/list rows and `risk.false_positive.confirmed.v1`. |
| Audit log | V2-052 audit store plus event outbox references | All state-changing APIs/workers | Security, privacy, support supervisors | Audit is append-only and retained per V2-052. Missing audit write fails the state change closed. |

Every state-changing write path must run in one transaction with the source row, audit row, and outbox event. If the outbox write, audit write, RLS proof, or step-up proof fails, the whole mutation is rejected.

Decision batch 07 capability ownership note, 2026-06-15: V2-043 is the canonical owner of `risk.list.write`. V2-026 consumes that capability in the step-up action registry and enforces fresh proof, but V2-026 must not be listed as a second owner. `risk.list.write` exposure depends on this spec's risk list tables, APIs, permission matrix, audit events, rollout flags, and tests.

## Risk Subjects

| Subject type | Subject id format | PII rule |
|---|---|---|
| `user` | UUID string | User ID only; no name, email, or phone. |
| `order` | UUID string | Order ID only; line-item details stay in checkout/order specs. |
| `checkout_intent` | UUID string | Intent ID only. |
| `refund` | UUID string | Refund intent/request ID only. |
| `coupon_code` | Normalized code hash | Store `coupon_code_hash`, never raw code in evidence snapshots. |
| `phone` | `phone_hash` | SHA-256 over canonical E.164 plus tenant salt and platform pepper, truncated to 16 hex chars. |
| `device` | Device fingerprint hash | Client/server hash only; no raw device advertising ID. |
| `address` | `address_hash` | Hash normalized address key; evidence may include pincode and rounded lat/lng only. |
| `ip` | CIDR bucket | IPv4 `/24` or IPv6 `/48`; never raw IP. |
| `payment_instrument` | Provider fingerprint hash | No card, PAN, UPI handle, account number, or payment token. |
| `support_ticket` | UUID or provider ticket id mapping row | Support content is scrubbed by V2-042 before risk receives a signal. |

## Decision Points

| Caller family | Action type | Invocation timing | Allowed decisions | Required caller behavior |
|---|---|---|---|---|
| Auth | `otp_request` | Before OTP creation and before account-existence response | `allow`, `step_up`, `block` | Rate limits run before existence checks. `step_up` requires fresh proof configured by V2-026; `block` returns fixed cooldown/denial copy. |
| Auth | `auth_login` | After credential proof and before session issuance | `allow`, `step_up`, `block` | `step_up` requires a fresh step-up token for `auth_login`; `block` denies session issuance. |
| Auth | `account_create` | Before user row creation | `allow`, `step_up`, `manual_review`, `block` | `manual_review` creates a review case and does not create the account until approved. |
| Checkout | `checkout_preview` | Before totals are shown | `allow`, `step_up`, `manual_review`, `block` | Preview may display prepaid-only or no-discount fallback; no reservation or payment side effects occur. |
| Checkout | `checkout_confirm` | Before stock reservation, payment order, or COD confirmation | `allow`, `step_up`, `manual_review`, `block` | `manual_review` moves checkout intent to `risk_review_pending`; no payment capture or stock reservation starts. |
| Payment | `payment_authorize` | Before PhonePe PG order/authorization request | `allow`, `step_up`, `manual_review`, `block` | `manual_review` blocks provider call and opens a review case. |
| Payment | `payment_capture` | Before capture when capture is server-controlled | `allow`, `manual_review`, `block` | No capture occurs unless allowed. |
| Refund | `refund_request` | Before provider refund, wallet credit, or manual refund approval | `allow`, `step_up`, `manual_review`, `block` | `manual_review` freezes refund attempt pending review; no provider refund is emitted. |
| Cash on delivery | `cod_eligibility` | Before COD option is shown and again at checkout confirm | `allow`, `step_up`, `manual_review`, `block` | `step_up` requires fresh phone/account proof; `manual_review` and `block` remove COD but may allow prepaid checkout if `checkout_confirm` allows. |
| Coupon | `coupon_apply` | Before discount quote/reservation and again at checkout confirm | `allow`, `step_up`, `manual_review`, `block` | `manual_review` does not reserve budget; customer may continue without coupon. |
| Support | `support_sensitive_action` | Before support-assisted refund, account recovery, phone change escalation, PII disclosure, denylist removal, or risk override | `allow`, `step_up`, `manual_review`, `block` | `step_up` uses support/admin actor proof; `manual_review` requires fraud supervisor review; `block` denies action. |

## Decision Matrix

Rule evaluation sums active signal weights after list checks and applies action-specific thresholds. The stored `score` is the final enforcement score used for the returned decision.

### Short-Circuit Rules

1. Active denylist match for `(tenant_id, subject_type, subject_id, action_type)` returns `block`.
2. Active allowlist match returns `allow` only for the listed action type and subject scope.
3. Expired list entries are ignored and must be removed by `risk_list_expiry_reaper`.
4. A list match still writes a `risk_decision` row with `decision_reason = allowlist` or `decision_reason = denylist`; no separate list short-circuit enum value is valid.

### Score Semantics

| Evaluation path | Stored `score` | Stored `score_band` | Stored `decision_reason` | Notes |
|---|---:|---|---|---|
| Normal score threshold | Sum of triggered active signal weights clamped to `0..100` | Threshold band after action override | `score_threshold` | Negative manual signals may reduce score but never below 0. |
| Active allowlist | `0` | `low` | `allowlist` | `pre_short_circuit_score` is `null` unless shadow comparison is explicitly enabled for reporting. |
| Active denylist | `100` | `block` | `denylist` | Denylist blocks only configured action/subject scope. |
| Rule evaluation error in shadow mode | Last successfully computed partial score or `0` if none | `low` | `rule_error` | Caller proceeds under owning behavior; alert is emitted. |
| Disabled enforcement shadow evaluation | Score as computed | Threshold band | `shadow_only` | Returned `decision` is advisory and caller must not enforce. |

Scores are not probabilities, customer trust scores, or model outputs. They are deterministic rule totals for the active rule set version and must never be recomputed to explain an old decision.

### Default Thresholds

| Score | Decision | Error code | Caller behavior |
|---:|---|---|---|
| `< 30` | `allow` | none | Proceed. |
| `30..59` | `step_up` | `risk_step_up_required` | Require fresh proof for the action. |
| `60..79` | `manual_review` | `risk_under_review` | Stop side effects and create a review case. |
| `>= 80` | `block` | `risk_action_blocked` | Deny the action with fixed customer-safe copy. |

### Action Overrides

| Action type | Override |
|---|---|
| `otp_request` | `score >= 60` returns `block`, not `manual_review`; `30..59` returns `step_up` or cooldown as defined by V2-026. |
| `cod_eligibility` | `score >= 40` returns `manual_review`; `score >= 70` returns `block` for COD only. Prepaid checkout may continue after separate `checkout_confirm` allow. |
| `coupon_apply` | `score >= 40` returns `manual_review`; `score >= 80` returns `block` for the coupon only unless another action also blocks checkout. |
| `refund_request` | `score >= 50` returns `manual_review`; `score >= 85` returns `block`. |
| `support_sensitive_action` | `score >= 30` returns `manual_review` unless a step-up-only rule explicitly sets `step_up`. |

### Stable Error and Customer Message Mapping

The API returns the following `error_code` and `customer_message_key` pairs. Customers see only localized text for the message key; callers, support, and analytics use the code.

| Action type | Decision | Error code | Customer message key | Caller-specific behavior |
|---|---|---|---|---|
| any | `allow` | `null` | `null` | Proceed under owning workflow. |
| `otp_request`, `auth_login`, `account_create` | `step_up` | `risk_step_up_required` | `risk.step_up.security_check` | V2-026 target-bound step-up for the same action type. |
| `checkout_preview`, `checkout_confirm`, `payment_authorize`, `payment_capture` | `step_up` | `risk_step_up_required` | `risk.step_up.security_check` | Pause side effects until fresh proof is supplied. |
| `refund_request`, `support_sensitive_action` | `step_up` | `risk_step_up_required` | `risk.step_up.security_check` | Require fresh user/admin proof before retry. |
| `cod_eligibility` | `step_up` | `risk_cod_step_up_required` | `risk.step_up.security_check` | Hide COD until proof succeeds; prepaid remains available only if checkout allows. |
| `coupon_apply` | `step_up` | `risk_coupon_step_up_required` | `risk.step_up.security_check` | Do not reserve discount budget until proof succeeds. |
| `account_create` | `manual_review` | `risk_account_under_review` | `risk.review.account` | Do not create account until approved override is consumed. |
| `checkout_preview`, `checkout_confirm`, `payment_authorize`, `payment_capture` | `manual_review` | `risk_under_review` | `risk.review.order` | Stop reservation/payment side effects and create review case. |
| `refund_request`, `support_sensitive_action` | `manual_review` | `risk_support_under_review` | `risk.review.support` | Freeze customer-impacting action until review/override outcome. |
| `cod_eligibility` | `manual_review` | `risk_cod_unavailable` | `risk.review.cod` | Remove COD option; prepaid may continue only after separate checkout allow. |
| `coupon_apply` | `manual_review` | `risk_coupon_under_review` | `risk.review.coupon` | Coupon budget is not reserved; customer may continue without coupon. |
| `otp_request`, `auth_login`, `account_create` | `block` | `risk_account_blocked` | `risk.block.account` | Deny account/auth side effect and direct to support. |
| `checkout_preview`, `checkout_confirm`, `payment_authorize`, `payment_capture` | `block` | `risk_action_blocked` | `risk.block.order` | Deny order/payment side effect. |
| `refund_request`, `support_sensitive_action` | `block` | `risk_support_action_blocked` | `risk.block.support` | Deny support/refund side effect. |
| `cod_eligibility` | `block` | `risk_cod_unavailable` | `risk.block.cod` | Hide COD; prepaid may continue only after separate checkout allow. |
| `coupon_apply` | `block` | `risk_coupon_blocked` | `risk.block.coupon` | Coupon is unavailable; no discount budget mutation. |
| any validation failure or V2-004 HTTP idempotency conflict | n/a | `risk_invalid_context`, `risk_raw_pii_rejected`, `risk_unknown_action`, `idempotency.key_reuse`, `risk_second_approval_required`, or `risk_evaluator_unavailable` | caller-owned fallback key | Caller follows failure mode table and performs no irreversible side effect. |

## Signal Catalogue

All signal predicates are deterministic and encoded as data. The predicate DSL supports only `count_gt`, `rate_gt`, `distance_gt_km`, `distinct_count_gte`, `equals`, `exists`, `ratio_gt`, and boolean `and`/`or` composition. It cannot execute SQL, JavaScript, Python, shell commands, regular expressions supplied by users, or tenant-authored code.

| Signal type | Trigger | Weight | Window or TTL | Subject | Source |
|---|---|---:|---|---|---|
| `otp_velocity` | More than 5 OTP requests for the same phone hash or IP bucket in 10 minutes | 30 | 24 hours | phone, ip | Auth/rate counter |
| `auth_failed_velocity` | More than 10 failed OTP or login proofs for the same phone/device/IP in 15 minutes | 30 | 24 hours | phone, device, ip | Auth |
| `velocity_new_account` | More than 5 account-create attempts per device or IP bucket in 24 hours | 30 | 7 days | device, ip | Auth |
| `device_multi_account` | More than 3 active users on the same device fingerprint | 25 | 180 days after last match | device | Auth/session |
| `payment_instrument_multi_account` | More than 3 users use the same provider payment-instrument fingerprint | 25 | 180 days | payment_instrument | Payment |
| `chargeback_history` | PhonePe PG dispute or chargeback linked to the user/order reaches provider-created state | 50 | 400 days | user, payment_instrument | Payment webhook ledger |
| `refund_rate_high` | More than 40 percent refund-request rate over the last 10 delivered orders | 35 | 180 days | user | Returns/refunds |
| `support_refund_escalation_pattern` | More than 3 high-value refund or non-delivery claims through support in 60 days | 20 | 90 days | user, support_ticket | Support |
| `rto_rate_high` | More than 30 percent RTO or refused-delivery rate over last 10 eligible orders | 30 | 180 days | user, address | Delivery/returns |
| `cod_refusal_rate_high` | More than 2 COD refusal-on-arrival outcomes in 60 days or more than 30 percent COD refusal over last 10 COD orders | 35 | 180 days | user, address | Delivery/payment |
| `coupon_stack_pattern` | First-order coupon attempted by at least 3 distinct users at the same address hash or device | 40 | 365 days | address, device, coupon_code | Promotions |
| `geo_ip_delivery_state_mismatch` | IP state differs from delivery address state by more than 2 state boundaries on COD or first order | 15 | 7 days | ip, address | Checkout |
| `address_distance_drift` | Last delivered GPS point is more than 1 km from declared address point | 20 | 180 days | address | Delivery |
| `undelivered_sms` | MSG91/Twilio status reports undelivered for OTP or order-critical SMS | 5 | 30 days | phone | Notifications |
| `manual_operator_signal` | Fraud analyst adds a manually reviewed signal with evidence class and expiry | `-50..80` | Required on creation | configured subject | Operator |

### Predicate Example

```json
{
  "op": "count_gt",
  "metric": "otp_requests",
  "by": ["phone_hash", "ip_cidr"],
  "window_seconds": 600,
  "threshold": 5
}
```

### Signal Source-of-Truth and Aggregation Contracts

All signal derivation uses half-open windows `[window_start, evaluation_time)` in UTC. `evaluation_time` is the server time captured at the beginning of the evaluation transaction unless the source event is being materialized by `risk_signal_derive`, in which case the authoritative source timestamp below is used. Dedupe keys are hashed as `sha256(tenant_id + signal_type + source_event_or_subject_key + window_start + window_end + rule_set_version)` unless an exact source event id is available.

| Signal type | Upstream source of truth | Authoritative timestamp | Dedupe key | Aggregation and boundary rule | Fewer-than-N or data-quality fallback |
|---|---|---|---|---|---|
| `otp_velocity` | V2-026 OTP request attempt ledger after rate-limit normalization | `attempted_at` | source attempt id for event materialization; otherwise phone/IP + 10m window | Count successful and rejected OTP attempts for same `phone_hash` or `ip_cidr` in the previous 600 seconds. Boundary excludes events at exactly `evaluation_time`. | Missing phone and IP buckets means no signal and `risk_signal_data_quality_skipped` audit. |
| `auth_failed_velocity` | V2-026 login/OTP proof failure ledger | `failed_at` | proof failure event id or phone/device/IP + 15m window | Count failed OTP proofs and failed login proofs for same phone/device/IP in previous 900 seconds. | If all subject buckets are absent, no signal. Unknown failure reason is counted if proof failed after provider validation. |
| `velocity_new_account` | V2-026 account-create attempt ledger before user creation | `attempted_at` | device/IP + 24h window | Count account-create attempts by device or IP bucket over previous 24 hours, including attempts blocked before user row creation. | Missing device and IP means no signal and increments `risk_signal_data_quality_skipped_total{signal_type="velocity_new_account"}`. |
| `device_multi_account` | V2-026 active session/device binding table | latest `bound_at` among matching active users | tenant + device hash + active-user set hash | Count distinct active, non-erased user ids bound to same device fingerprint. Disabled/deleted sessions are excluded. | If device hash is missing or device confidence is below owning auth threshold, no signal. |
| `payment_instrument_multi_account` | V2-012 verified payment-instrument fingerprint ledger | latest successful instrument attach/use time | tenant + instrument fingerprint + active-user set hash | Count distinct active users with successful payment attempts using the same provider fingerprint in 180 days. Failed authorization-only records are excluded. | If V2-012 does not provide a provider fingerprint, no signal. Raw card/UPI/token input is rejected. |
| `chargeback_history` | V2-012 dispute/chargeback ledger after provider signature verification | provider `created_at` | provider dispute id + signal type | Emit once when dispute or chargeback reaches provider-created state for the user/order/instrument. Updates to same provider id dedupe. | If tenant mapping or signature proof is missing, fail closed for ingestion: no signal and DLQ. |
| `refund_rate_high` | V2-038 refund request/outcome ledger joined to delivered-order facts | refund request `requested_at` for numerator; delivered order `delivered_at` for denominator | user + last-10-delivered-order ids hash | Over the last 10 delivered, non-cancelled, non-test orders, compute `refund_request_count / delivered_order_count`; trigger only when denominator is 10 and ratio > 0.40. | Fewer than 10 eligible delivered orders means no ratio signal. Refunded orders missing final state are excluded until state is available. |
| `support_refund_escalation_pattern` | V2-042 support ticket mapping plus V2-038 refund/non-delivery classification | support ticket `created_at` | ticket id + escalation class | Count high-value refund or non-delivery claims opened through support in previous 60 days for same user. High-value threshold comes from payments/refund owner config snapshot stored in evidence. | Missing ticket-to-user mapping means no signal. Free-text support content is never ingested. |
| `rto_rate_high` | V2-038 delivery exception/RTO ledger and eligible-order projection | delivery outcome `finalized_at` | user/address + last-10-eligible-order ids hash | Over the last 10 eligible delivered-or-attempted orders excluding customer-cancelled, merchant-cancelled, stockout, and provider-failure-only orders, trigger when RTO/refused ratio > 0.30. | Fewer than 10 eligible orders means no ratio signal. Data-quality gaps on delivery outcome exclude that order and emit skipped audit. |
| `cod_refusal_rate_high` | V2-038 COD refusal/RTO ledger plus payment mode snapshot | refusal outcome `finalized_at` | user/address + COD refusal event ids hash | Trigger if more than 2 COD refusal-on-arrival outcomes in 60 days, or if denominator is 10 COD orders and refusal ratio > 0.30. | The count branch can fire with fewer than 10 COD orders. The ratio branch requires 10 COD orders. Missing payment mode excludes order. |
| `coupon_stack_pattern` | V2-039 coupon apply/confirm ledger and first-order eligibility snapshot | coupon attempt `attempted_at` | coupon hash + address/device + 365d window | Count distinct user ids attempting first-order coupon at same address hash or device over previous 365 days. Confirmed and rejected attempts count; duplicate retries by same user/coupon/address/day dedupe. | Missing address and device means no signal. Raw coupon code is rejected; only normalized hash allowed. |
| `geo_ip_delivery_state_mismatch` | Checkout request context after IP bucketing plus canonical delivery-address state from checkout/order snapshot | checkout evaluation `created_at` | checkout intent + IP CIDR + address state | Normalize GeoIP and delivery address to Indian state codes. Trigger only when configured state-boundary distance is greater than 2 on COD or first-order attempts. | Enforcement use is blocked until BD-043-003 is closed. Unknown/low-confidence GeoIP, VPN/proxy unknown state, or missing address state means no signal. |
| `address_distance_drift` | V2-038 delivery proof ledger with rounded GPS and declared address point | delivery proof `captured_at` | order id + address hash + proof id | Compute haversine distance from declared rounded address point to last delivered GPS point; trigger when > 1 km. | Missing GPS, low-confidence proof, or address point older than the order snapshot means no signal. |
| `undelivered_sms` | V2-011 SMS/WhatsApp delivery receipt ledger after provider signature verification | provider delivery status `occurred_at` | provider message id + channel | Emit when OTP or order-critical message reaches terminal undelivered/failed status. Retries dedupe by provider message id. | Unknown provider status is ignored until terminal. Provider payload is not stored in risk evidence. |
| `manual_operator_signal` | Operator API request linked to review/false-positive/support case | operator submitted `observed_at` or source case event time | source case id + evidence class + subject hash + action scope | Manual signal must provide `evidence_class`, `source_case_id`, `action_types`, `subject_type`, `subject_hash`, `weight`, `observed_at`, `expires_at`, and `reason`. | Missing source case, raw PII, expired `expires_at`, unsupported class, or actor lacking `risk.signal.manual_write` rejects with 422/403. |

Manual operator signal `evidence_class` enum values are `support_verified_identity`, `provider_dispute_review`, `delivery_proof_review`, `refund_abuse_review`, `coupon_abuse_review`, `cod_abuse_review`, `data_quality_correction`, and `security_incident_review`. Evidence stores only `source_case_id`, `source_object_type`, `source_object_id`, `evidence_hash`, `observed_at`, `expires_at`, `reason_code`, and optional `review_note_id`; free-text notes and raw source payloads are forbidden.

## Scoring Snapshots

Each evaluation creates one immutable `risk_decision` row. Replayed idempotent requests return the stored response.

The stored snapshot must include:

- `scoring_strategy = "deterministic_rules_v1"`.
- `rule_set_id` and `rule_set_version`.
- Full rule snapshot for triggered rules: rule stable key, revision, predicate hash, action scope, weight, and active flag.
- Full signal snapshot for contributing signals: signal id, signal type, subject type, subject hash, weight, evidence hash, observed time, expiry, and source.
- `request_context_hash` over the canonicalized request context after PII scrubbing.
- `score`, `score_band`, `decision`, `decision_reason`, `error_code`, `enforcement_mode`.
- `model_snapshot = null` for MVP.

Recomputing a historical decision under a newer rule set is forbidden. Reporting tools may produce comparison reports, but they must write a separate `risk_decision_replay_report` row and never alter the original decision.

## Data Model

### `risk_rule_set`

| Field | Type | Required | Notes |
|---|---|---|---|
| `id` | UUID | yes | Primary key. |
| `tenant_id` | UUID nullable | no | `NULL` is platform default; tenant rows override default by rule key. |
| `version` | integer | yes | Monotonic per `tenant_id` nullness. |
| `status` | enum | yes | `draft`, `pending_approval`, `active`, `retired`. |
| `activated_at` | timestamptz | active only | Set once. |
| `activated_by_actor_id` | UUID | active only | Requires `risk.rules.activate`. |
| `second_approver_actor_id` | UUID nullable | required for platform default activation | Must differ from activator. |
| `activation_reason` | text | active only | 20 to 500 chars. |
| `created_at` | timestamptz | yes | Server time. |

Constraints and indexes:

- PostgreSQL 15+ option: `UNIQUE NULLS NOT DISTINCT (tenant_id, version)`.
- Portable partial indexes:
  - `CREATE UNIQUE INDEX risk_rule_set_tenant_version_uniq ON risk_rule_set (tenant_id, version) WHERE tenant_id IS NOT NULL;`
  - `CREATE UNIQUE INDEX risk_rule_set_platform_version_uniq ON risk_rule_set (version) WHERE tenant_id IS NULL;`
- At most one active rule set per scope:
  - `CREATE UNIQUE INDEX risk_rule_set_active_tenant_uniq ON risk_rule_set (tenant_id) WHERE tenant_id IS NOT NULL AND status = 'active';`
  - `CREATE UNIQUE INDEX risk_rule_set_active_platform_uniq ON risk_rule_set ((true)) WHERE tenant_id IS NULL AND status = 'active';`
- RLS permits tenant-scoped reads for tenant rule sets; platform-default rows are read-only to tenant operators.

### `risk_rule`

| Field | Type | Required | Notes |
|---|---|---|---|
| `id` | UUID | yes | Primary key. |
| `rule_set_id` | UUID | yes | References `risk_rule_set`. |
| `stable_key` | text | yes | Example `otp_velocity.default`. |
| `signal_type` | enum | yes | Must match signal catalogue or approved extension. |
| `action_types` | text array | yes | Non-empty; each value from decision point list. |
| `predicate_json` | jsonb | yes | Validated DSL only. |
| `weight` | smallint | yes | `-50..100`. |
| `active` | boolean | yes | Inactive rules remain snapshotted. |
| `explanation_internal` | text | yes | Internal only; not returned to customers. |

Constraints and indexes:

- Unique `(rule_set_id, stable_key)`.
- Check `weight BETWEEN -50 AND 100`.
- GIN index on `action_types`.

### `risk_signal`

| Field | Type | Required | Notes |
|---|---|---|---|
| `id` | UUID | yes | Primary key. |
| `tenant_id` | UUID | yes | Required. |
| `signal_type` | enum | yes | From signal catalogue. |
| `subject_type` | enum | yes | From risk subject list. |
| `subject_hash` | text | yes | Never raw PII. |
| `linked_object_type` | enum nullable | no | `order`, `payment`, `refund`, `coupon`, `support_ticket`, `auth_attempt`. |
| `linked_object_id` | text nullable | no | Object ID in owning spec. |
| `weight` | smallint | yes | Copied from rule or manual signal. |
| `evidence_json` | jsonb | yes | PII-scrubbed only. |
| `evidence_hash` | text | yes | SHA-256 over canonical evidence. |
| `source_event_id` | text nullable | required for event-derived signals | Owning source event/ledger id, never raw provider payload. |
| `source_event_type` | text nullable | required for event-derived signals | Stable source event/table name from the source-of-truth mapping. |
| `source` | enum | yes | `auth`, `checkout`, `payment`, `refund`, `coupon`, `support`, `notifications`, `operator`, `worker`. |
| `observed_at` | timestamptz | yes | Source event time. |
| `created_at` | timestamptz | yes | Server insert time. |
| `expires_at` | timestamptz | yes except configured permanent signals | Must align to signal catalogue. |
| `created_by_actor_id` | UUID nullable | manual only | Required for `operator` source. |
| `signal_fingerprint` | text | yes | Deterministic dedupe key. |

Constraints and indexes:

- Unique `(tenant_id, signal_fingerprint)`.
- Index `(tenant_id, subject_type, subject_hash, observed_at DESC)`.
- Index `(tenant_id, signal_type, observed_at DESC)`.
- Partial index on `expires_at WHERE expires_at IS NOT NULL`.
- RLS `tenant_id = current tenant`.

### `risk_decision`

| Field | Type | Required | Notes |
|---|---|---|---|
| `id` | UUID | yes | Primary key. |
| `tenant_id` | UUID | yes | Required. |
| `action_type` | enum | yes | From decision point list. |
| `subject_type` | enum | yes | Primary subject. |
| `subject_hash` | text | yes | Primary subject hash or ID. |
| `score` | smallint | yes | Final score after list short-circuit. |
| `pre_short_circuit_score` | smallint nullable | no | Null for normal scoring and list short-circuit unless explicit shadow comparison is enabled. |
| `score_band` | enum | yes | `low`, `step_up`, `review`, `block`. |
| `decision` | enum | yes | `allow`, `step_up`, `manual_review`, `block`. |
| `decision_reason` | enum | yes | `score_threshold`, `allowlist`, `denylist`, `rule_error`, `shadow_only`. |
| `error_code` | text nullable | no | Stable code returned to caller when not allow. |
| `customer_message_key` | text nullable | no | Stable localization key from the error/message mapping. |
| `enforcement_mode` | enum | yes | `shadow`, `enforcing`. |
| `scoring_strategy` | text | yes | `deterministic_rules_v1`. |
| `model_snapshot` | jsonb nullable | yes | Must be `NULL` in MVP; check constraint rejects non-null values while ML is excluded. |
| `rule_set_id` | UUID | yes | Active rule set at evaluation time. |
| `rule_set_version` | integer | yes | Snapshot version. |
| `rule_snapshot_json` | jsonb | yes | Triggered rules and thresholds. |
| `signal_snapshot_json` | jsonb | yes | Contributing signals, scrubbed. |
| `request_context_hash` | text | yes | Canonical request context hash. |
| `idempotency_record_scope` | text | yes | V2-004 scope used for the originating mutation. |
| `idempotency_record_ref_hash` | text | yes | Non-authoritative hash reference to the V2-004 record for audit/support lookup. |
| `caller_service` | text | yes | `auth`, `checkout`, `payments`, `refunds`, `promotions`, `support`. |
| `correlation_id` | text | yes | From request envelope. |
| `decided_at` | timestamptz | yes | Server time. |
| `expires_at` | timestamptz nullable | no | Required for decisions that callers may cache. |

Constraints and indexes:

- Immutable by trigger: no update/delete by application roles.
- No domain idempotency uniqueness; V2-004 `idempotency_record (tenant_id, scope, key)` owns replay, server canonical `request_hash` comparison, and stored responses.
- `request_context_hash` is non-authoritative risk/provider/audit evidence. It is not a HTTP idempotency conflict code source and cannot replace V2-004 `request_hash`.
- Index `(tenant_id, action_type, subject_hash, decided_at DESC)`.
- Index `(tenant_id, decision, decided_at DESC)`.
- Check `score BETWEEN 0 AND 100`.
- Check `model_snapshot IS NULL`.
- Check list decisions match score semantics: `decision_reason = 'allowlist'` requires `score = 0`; `decision_reason = 'denylist'` requires `score = 100`.

### `risk_review_case`

| Field | Type | Required | Notes |
|---|---|---|---|
| `id` | UUID | yes | Primary key. |
| `tenant_id` | UUID | yes | Required. |
| `decision_id` | UUID | yes | References `risk_decision`. |
| `status` | enum | yes | `pending`, `assigned`, `pending_second_approval`, `approved`, `rejected`, `escalated`, `expired`, `cancelled`. |
| `queue_reason` | text | yes | Internal controlled vocabulary. |
| `subject_type` | enum | yes | Copied from decision. |
| `subject_hash` | text | yes | Copied from decision. |
| `linked_ticket_id` | text nullable | no | Support ticket mapping, not raw Freshdesk URL. |
| `assigned_to_actor_id` | UUID nullable | no | Must have `risk.review.resolve`. |
| `resolution_action` | enum nullable | no | `allow_once`, `deny`, `add_allowlist`, `add_denylist`, `no_change`, `escalate`. |
| `resolution_notes` | text nullable | required on resolution | Internal; 20 to 2000 chars. |
| `resolved_by_actor_id` | UUID nullable | no | Required on terminal resolution. |
| `second_approver_actor_id` | UUID nullable | required for list/block removal cases | Must differ from resolver. |
| `false_positive_class` | enum nullable | no | `rule_too_sensitive`, `bad_signal`, `data_quality`, `operator_error`, `customer_verified`, `not_false_positive`. |
| `resume_policy` | enum nullable | no | `none`, `caller_retry_required`, `override_created`, `caller_cancelled`, `expired_fallback`. |
| `resume_override_id` | UUID nullable | no | References `risk_decision_override` when approval creates a durable resume grant. |
| `created_at` | timestamptz | yes | Server time. |
| `due_at` | timestamptz | yes | Default 30 minutes for checkout/COD/coupon, 4 business hours for support/refund. |
| `resolved_at` | timestamptz nullable | no | Terminal only. |

Constraints and indexes:

- Unique open case per `(tenant_id, decision_id)`.
- Index `(tenant_id, status, due_at ASC, created_at ASC)`.
- RLS `tenant_id = current tenant`.

### `risk_allowlist` and `risk_denylist`

Both tables share this shape:

| Field | Type | Required | Notes |
|---|---|---|---|
| `id` | UUID | yes | Primary key. |
| `tenant_id` | UUID | yes | Required; platform-wide entries are forbidden in MVP. |
| `subject_type` | enum | yes | From subject list. |
| `subject_hash` | text | yes | No raw PII. |
| `action_types` | text array | yes | Non-empty. |
| `reason` | text | yes | 20 to 500 chars. |
| `source_case_id` | UUID nullable | recommended | Links to review case or appeal. |
| `status` | enum | yes | `pending_second_approval`, `active`, `expired`, `revoked`. |
| `added_by_actor_id` | UUID | yes | Requires `risk.list.write`. |
| `second_approver_actor_id` | UUID nullable | required for denylist and hard-block allowlist removal | Must differ from writer. |
| `created_at` | timestamptz | yes | Server time. |
| `expires_at` | timestamptz | yes | Required; maximum 180 days unless compliance owner approves shorter retention exception in V2-052. |
| `revoked_at` | timestamptz nullable | no | Set by revoke flow. |

Constraints and indexes:

- Unique active `(tenant_id, subject_type, subject_hash, action_types hash)`.
- GIN index on `action_types`.
- Index `(tenant_id, status, expires_at)`.

### `risk_false_positive_case`

| Field | Type | Required | Notes |
|---|---|---|---|
| `id` | UUID | yes | Primary key. |
| `tenant_id` | UUID | yes | Required. |
| `decision_id` | UUID | yes | Original decision. |
| `review_case_id` | UUID nullable | no | Created if manual review exists. |
| `support_ticket_id` | text nullable | no | Ticket mapping only. |
| `reported_by_actor_type` | enum | yes | `customer`, `support`, `operator`, `fraud_analyst`, `system`. |
| `status` | enum | yes | `open`, `confirmed`, `rejected`, `duplicate`, `closed_no_action`. |
| `root_cause` | enum nullable | required when confirmed | `rule_too_sensitive`, `bad_signal`, `data_quality`, `operator_error`, `provider_event_error`, `unknown`. |
| `customer_remediation` | enum nullable | no | `none`, `coupon_reenabled`, `cod_reenabled`, `refund_released`, `account_unblocked`, `support_callback`. |
| `remediation_override_id` | UUID nullable | no | References `risk_decision_override` when customer-impacting remediation is granted. |
| `created_at` | timestamptz | yes | Server time. |
| `closed_at` | timestamptz nullable | no | Terminal only. |

### `risk_decision_override`

`risk_decision_override` is the durable source of truth for remediation, manual approval resume, allow-once/deny-once outcomes, customer restoration, and emergency revocation. It is created by review resolution, false-positive closure, or the override revoke API; it is never created directly by a caller that originally received a risk decision.

| Field | Type | Required | Notes |
|---|---|---|---|
| `id` | UUID | yes | Primary key. |
| `tenant_id` | UUID | yes | Required and RLS-scoped. |
| `original_decision_id` | UUID | yes | Immutable `risk_decision` being overridden or remediated. |
| `review_case_id` | UUID nullable | no | Required for manual review approval/rejection overrides. |
| `false_positive_case_id` | UUID nullable | no | Required for false-positive remediation overrides. |
| `action_type` | enum | yes | Must match original decision action unless explicitly set to narrower compatible action such as COD-only. |
| `subject_type` | enum | yes | Copied from original decision or narrower scope. |
| `subject_hash` | text | yes | No raw PII. |
| `override_type` | enum | yes | `allow_once`, `deny_once`, `allow_until`, `block_until`, `remediate_customer`, `cancel_pending`, `no_change`. |
| `status` | enum | yes | `pending_second_approval`, `active`, `consumed`, `expired`, `revoked`, `rejected`. |
| `resume_token_hash` | text nullable | required for caller-consumable overrides | Hash of single-use target-bound resume token. |
| `caller_resume_scope` | text nullable | required for caller-consumable overrides | `risk:<action_type>:<caller_object_type>:<caller_object_id>`. |
| `max_use_count` | integer | yes | `1` for `allow_once`/`deny_once`; bounded for remediation; never unbounded. |
| `use_count` | integer | yes | Starts at 0 and increments with compare-and-swap on consumption. |
| `effective_at` | timestamptz | yes | Server time when active. |
| `expires_at` | timestamptz | yes | Required; max 72 hours for `allow_once`/`deny_once`, max 180 days for `allow_until`/`block_until`. |
| `reason_code` | enum | yes | `manual_review_approved`, `manual_review_denied`, `false_positive_confirmed`, `support_appeal_approved`, `emergency_revoke`, `data_quality_correction`. |
| `reason` | text | yes | 20 to 500 chars, internal only. |
| `created_by_actor_id` | UUID | yes | Requires `risk.override.write` through review/false-positive workflow. |
| `second_approver_actor_id` | UUID nullable | required for block removal, denylist removal, refund/payment/support remediation | Must differ from creator. |
| `created_at` | timestamptz | yes | Server time. |
| `consumed_at` | timestamptz nullable | no | Set when caller consumes single-use override. |
| `revoked_at` | timestamptz nullable | no | Set by revoke flow. |
| `idempotency_record_scope` | text | yes | V2-004 scope used for the originating mutation. |
| `idempotency_record_ref_hash` | text | yes | Non-authoritative hash reference to the V2-004 record for audit/support lookup. |

Constraints and indexes:

- No domain idempotency uniqueness; active override business constraints below are separate and are not substitutes for HTTP idempotency.
- At most one active consumable override per `(tenant_id, original_decision_id, action_type, caller_resume_scope)`.
- Check `expires_at > effective_at`.
- Check `use_count <= max_use_count`.
- Check same actor cannot create and second-approve.
- RLS `tenant_id = current tenant`.

## API Contract

All routes use `/v1`, V2-004 error envelopes, correlation IDs, object-level authorization, RLS tenant context, and idempotency for mutations. Mutating routes require an opaque `Idempotency-Key`; V2-004 stores the shared `idempotency_record (tenant_id, scope, key)` and server canonical `request_hash`; same key plus different canonical request returns 409 `idempotency.key_reuse`. Every request and response body is `application/json`, `additionalProperties: false`, and schema-versioned through generated OpenAPI clients. Evaluation request context must not include raw PII. If validation detects raw E.164, email, full IP, street address, OTP, token, PAN/card data, UPI handle, or provider secret, the API returns 422 `risk_raw_pii_rejected` and audits the caller service.

### Route Schema Registry

| Method | Path | Auth | Request schema | Response schema | Errors | Idempotency | Rate |
|---|---|---|---|---|---|---|---|
| POST | `/v1/risk/evaluations` | Service token `risk.evaluate` | `RiskEvaluationRequest` | `RiskEvaluationResponse` | 400 `risk_invalid_context`, 401, 403, 409 `idempotency.key_reuse`, 422 `risk_unknown_action`, 422 `risk_raw_pii_rejected`, 503 `risk_evaluator_unavailable` | Required opaque `Idempotency-Key`; V2-004 scope `risk.evaluate:<action_type>:<caller_object_type>` | 300/min per caller service per tenant |
| GET | `/v1/risk/evaluations/{decision_id}` | Bearer `risk.decision.read` or service token for original caller | `RiskDecisionGetRequest` | `RiskDecisionDetailResponse` | 403, 404 | Read-only | 120/min |
| GET | `/v1/operator/risk/review-cases` | Bearer `risk.review.read` | `RiskReviewCaseListRequest` | `RiskReviewCaseListResponse` | 400, 403 | Read-only | 120/min |
| GET | `/v1/operator/risk/review-cases/{case_id}` | Bearer `risk.review.read` | `RiskReviewCaseGetRequest` | `RiskReviewCaseDetailResponse` | 403, 404 | Read-only | 120/min |
| POST | `/v1/operator/risk/review-cases/{case_id}/assign` | Bearer `risk.review.assign` | `RiskReviewCaseAssignRequest` | `RiskReviewCaseMutationResponse` | 403, 409, 422 | Required: `risk_review_assign:<case_id>` | 30/min |
| POST | `/v1/operator/risk/review-cases/{case_id}/resolve` | Bearer `risk.review.resolve`; step-up for allow/block/list/override outcome | `RiskReviewCaseResolveRequest` | `RiskReviewCaseMutationResponse` | 403, 409, 422 `risk_second_approval_required` | Required: `risk_review_resolve:<case_id>` | 20/min |
| POST | `/v1/operator/risk/review-cases/{case_id}/second-approve` | Bearer `risk.review.second_approve`; fresh step-up | `RiskSecondApproveRequest` | `RiskReviewCaseMutationResponse` | 403, 409, 422 | Required: `risk_review_second_approve:<case_id>` | 20/min |
| GET | `/v1/operator/risk/lists` | Bearer `risk.list.read` | `RiskListQueryRequest` | `RiskListPageResponse` | 400, 403 | Read-only | 60/min |
| POST | `/v1/operator/risk/allowlist` | Bearer `risk.list.write`; step-up | `RiskListEntryCreateRequest` | `RiskListEntryResponse` | 403, 409, 422 | Required: `risk_allowlist:<subject_hash>:<action_types_hash>` | 20/min |
| POST | `/v1/operator/risk/denylist` | Bearer `risk.list.write` and `risk.list.second_approve`; step-up | `RiskListEntryCreateRequest` | `RiskListEntryResponse` | 403, 409, 422 | Required: `risk_denylist:<subject_hash>:<action_types_hash>` | 20/min |
| POST | `/v1/operator/risk/lists/{entry_id}/revoke` | Bearer `risk.list.write`; step-up; second approval for denylist | `RiskListRevokeRequest` | `RiskListEntryResponse` | 403, 409, 422 | Required: `risk_list_revoke:<entry_id>` | 20/min |
| GET | `/v1/operator/risk/decision-overrides` | Bearer `risk.override.read` | `RiskOverrideListRequest` | `RiskOverridePageResponse` | 400, 403 | Read-only | 60/min |
| POST | `/v1/operator/risk/decision-overrides/{override_id}/revoke` | Bearer `risk.override.revoke`; step-up | `RiskOverrideRevokeRequest` | `RiskOverrideResponse` | 403, 409, 422 | Required: `risk_override_revoke:<override_id>` | 20/min |
| GET | `/v1/admin/risk/rule-sets` | Bearer `risk.rules.read` | `RiskRuleSetListRequest` | `RiskRuleSetPageResponse` | 403 | Read-only | 60/min |
| POST | `/v1/admin/risk/rule-sets` | Bearer `risk.rules.write`; step-up | `RiskRuleSetCreateRequest` | `RiskRuleSetResponse` | 403, 409, 422 | Required: `risk_rule_set_create:<scope>:<base_version>` | 10/min |
| POST | `/v1/admin/risk/rule-sets/{rule_set_id}/request-activation` | Bearer `risk.rules.activate`; step-up | `RiskRuleSetActivationRequest` | `RiskRuleSetResponse` | 403, 409, 422 | Required: `risk_rule_set_activate:<rule_set_id>` | 10/min |
| POST | `/v1/admin/risk/rule-sets/{rule_set_id}/second-approve` | Bearer `risk.rules.second_approve`; fresh step-up | `RiskSecondApproveRequest` | `RiskRuleSetResponse` | 403, 409, 422 | Required: `risk_rule_set_second_approve:<rule_set_id>` | 10/min |
| POST | `/v1/operator/risk/false-positive-cases` | Bearer `risk.false_positive.write` or support service token | `RiskFalsePositiveCreateRequest` | `RiskFalsePositiveResponse` | 403, 409, 422 | Required: `risk_false_positive_create:<decision_id>:<ticket_id>` | 30/min |
| POST | `/v1/operator/risk/false-positive-cases/{case_id}/close` | Bearer `risk.false_positive.resolve`; step-up for remediation | `RiskFalsePositiveCloseRequest` | `RiskFalsePositiveResponse` | 403, 409, 422 `risk_second_approval_required` | Required: `risk_false_positive_close:<case_id>` | 20/min |

Platform-default rule-set activation always requires two people. Tenant override activation requires two people when any changed rule affects `refund_request`, `payment_authorize`, `payment_capture`, `support_sensitive_action`, denylist semantics, or block threshold.

### OpenAPI Component Schemas

The following are the canonical OpenAPI components. Enum values not listed here are invalid. All object schemas set `additionalProperties: false`.

| Component | Required fields and exact types | Optional fields and constraints |
|---|---|---|
| `RiskSubjectRef` | `subject_type` enum(`user`,`order`,`checkout_intent`,`refund`,`coupon_code`,`phone`,`device`,`address`,`ip`,`payment_instrument`,`support_ticket`); `subject_hash` string `minLength:8,maxLength:128` | `linked_object_type` enum(`order`,`checkout_intent`,`payment`,`refund`,`coupon`,`support_ticket`,`auth_attempt`); `linked_object_id` string `maxLength:128` |
| `RiskEvaluationRequest` | `tenant_id` uuid; `action_type` enum from Decision Points; `primary_subject` `RiskSubjectRef`; `caller_service` enum(`auth`,`checkout`,`payments`,`refunds`,`promotions`,`support`); `caller_object_type` string; `caller_object_id` string; `request_context` object; `requested_enforcement_mode` enum(`shadow`,`enforcing`); HTTP `Idempotency-Key` header handled by V2-004 shared idempotency layer | `secondary_subjects` array `RiskSubjectRef`, max 10; `resume` object `{review_case_id uuid, override_id uuid, resume_token string}`; `step_up_token` string |
| `RiskEvaluationResponse` | `decision_id` uuid; `decision` enum(`allow`,`step_up`,`manual_review`,`block`); `score_band` enum(`low`,`step_up`,`review`,`block`); `decision_reason` enum(`score_threshold`,`allowlist`,`denylist`,`rule_error`,`shadow_only`); `error_code` nullable string; `customer_message_key` nullable string; `rule_set_version` integer; `enforcement_mode` enum(`shadow`,`enforcing`); `expires_at` nullable datetime; `created_review_case_id` nullable uuid; `created_override_id` nullable uuid | `resume_required` boolean default false; `retry_after_seconds` integer nullable; no score or signal fields |
| `RiskDecisionGetRequest` | path `decision_id` uuid | query `include_sensitive` boolean default false; requires `risk.decision.read_sensitive` when true |
| `RiskDecisionDetailResponse` | `decision_id`, `tenant_id`, `action_type`, `decision`, `score_band`, `decision_reason`, `error_code`, `customer_message_key`, `rule_set_version`, `enforcement_mode`, `decided_at`, `caller_service`, `linked_object_type`, `linked_object_id`, `audit_ref` | `sensitive` object with `score`, `triggered_signal_types`, `rule_stable_keys`, and `evidence_hashes`; present only with `risk.decision.read_sensitive` |
| `RiskReviewCaseListRequest` | query `status`, `action_type`, `subject_type`, `created_from`, `created_to`, `cursor`, `limit` | `signal_type`; limit `1..100`; sorted `due_at ASC, created_at ASC, id ASC` |
| `RiskReviewCaseListResponse` | `items` array of review-case summaries; `next_cursor` nullable string | Summary fields: `case_id`, `decision_id`, `status`, `action_type`, `due_at`, `assigned_to_actor_id`, `customer_message_key`, `audit_ref` |
| `RiskReviewCaseDetailResponse` | Summary fields plus `signal_summaries` array `{signal_type, observed_at, evidence_hash}`; `timeline` array `{event_type, actor_id, created_at, audit_ref}`; `allowed_actions` array | Sensitive fields require `risk.decision.read_sensitive`; no raw evidence |
| `RiskReviewCaseAssignRequest` | `assignee_actor_id` uuid; `reason` string `20..500`; `expected_status` enum(`pending`,`assigned`) | none |
| `RiskReviewCaseResolveRequest` | `resolution_action` enum(`allow_once`,`deny`,`add_allowlist`,`add_denylist`,`no_change`,`escalate`,`cancel`); `resolution_notes` string `20..2000`; `expected_status`; `step_up_token` for customer-impacting outcomes | `expires_at` datetime; `customer_remediation`; `override_type`; `source_case_id`; creates `risk_decision_override` for `allow_once`, `deny`, or remediation outcomes |
| `RiskSecondApproveRequest` | `approve` boolean; `reason` string `20..500`; `step_up_token` string; `expected_status` string | `rejection_code` enum(`insufficient_evidence`,`wrong_scope`,`policy_violation`,`duplicate`) |
| `RiskReviewCaseMutationResponse` | `case_id`; `status`; `resolution_action`; `resume_policy`; `resume_override_id` nullable uuid; `audit_ref`; `events` array of emitted event names | none |
| `RiskListQueryRequest` | query `list_type` enum(`allowlist`,`denylist`); `subject_type`; `action_type`; `status`; `cursor`; `limit` | limit `1..100`; sorted `created_at DESC, id DESC` |
| `RiskListEntryCreateRequest` | `subject_type`; `subject_hash`; `action_types` non-empty string array; `reason` string `20..500`; `expires_at`; `source_case_id`; `step_up_token` | `expected_decision_id`; `second_approver_actor_id` only for two-person synchronous approval |
| `RiskListRevokeRequest` | `reason` string `20..500`; `step_up_token`; `expected_status` enum(`active`,`pending_second_approval`) | `second_approver_actor_id` for synchronous two-person revocation |
| `RiskListEntryResponse` | `entry_id`; `list_type`; `status`; `subject_type`; `subject_hash`; `action_types`; `expires_at`; `audit_ref`; `events` | none |
| `RiskOverrideListRequest` | query `status`, `action_type`, `subject_type`, `original_decision_id`, `cursor`, `limit` | limit `1..100`; no customer/raw PII filters |
| `RiskOverrideRevokeRequest` | `reason` string `20..500`; `step_up_token`; `expected_status` enum(`active`,`pending_second_approval`) | `revoke_customer_remediation` boolean default false |
| `RiskOverrideResponse` | `override_id`; `original_decision_id`; `override_type`; `status`; `action_type`; `expires_at`; `use_count`; `max_use_count`; `audit_ref`; `events` | `resume_token` is returned once only on creation to the owning caller, never on operator reads |
| `RiskRuleSetListRequest` | query `tenant_id` nullable uuid; `status`; `cursor`; `limit` | platform default uses absent `tenant_id`, not string `null` |
| `RiskRuleSetCreateRequest` | `tenant_id` nullable uuid; `base_rule_set_id` uuid; `base_version` integer; `activation_reason` string `20..500`; `rules` array of `{stable_key,signal_type,action_types,predicate_json,weight,active,explanation_internal}`; `step_up_token` | DSL validation rejects unknown operators, SQL/code, missing windows, and unindexed scans |
| `RiskRuleSetActivationRequest` | `reason` string `20..500`; `step_up_token`; `expected_status` enum(`draft`,`pending_approval`) | none |
| `RiskRuleSetResponse` | `rule_set_id`; `tenant_id` nullable uuid; `version`; `status`; `requires_second_approval`; `activated_at` nullable; `audit_ref`; `events` | includes validation errors only when rejected |
| `RiskFalsePositiveCreateRequest` | `decision_id` uuid; `support_ticket_id` string; `reported_by` enum(`customer`,`support`,`operator`,`fraud_analyst`,`system`); `summary_code` enum(`customer_appeal`,`support_verified`,`operator_report`,`metric_review`); `requested_remediation` enum(`none`,`coupon_reenabled`,`cod_reenabled`,`refund_released`,`account_unblocked`,`support_callback`) | no free-text customer statement; support content remains in V2-042 |
| `RiskFalsePositiveCloseRequest` | `status` enum(`confirmed`,`rejected`,`duplicate`,`closed_no_action`); `root_cause`; `customer_remediation`; `notes` string `20..2000`; `step_up_token` for remediation | `duplicate_case_id`; `override_type`; `expires_at`; creates override/list entry when remediation requires caller resume |
| `RiskFalsePositiveResponse` | `case_id`; `status`; `decision_id`; `root_cause` nullable; `customer_remediation`; `remediation_override_id` nullable uuid; `audit_ref`; `events` | none |

### Canonical Route Examples

Examples are intentionally minimal and privacy-safe; they are the fixtures contract tests must use.

| Route | Request example | Success response example |
|---|---|---|
| `POST /v1/risk/evaluations` | `{"tenant_id":"00000000-0000-0000-0000-000000000001","action_type":"coupon_apply","primary_subject":{"subject_type":"user","subject_hash":"user_123"},"secondary_subjects":[{"subject_type":"coupon_code","subject_hash":"coup_a1b2"}],"caller_service":"promotions","caller_object_type":"coupon_attempt","caller_object_id":"ca_123","request_context":{"coupon_code_hash":"coup_a1b2"},"requested_enforcement_mode":"enforcing"}` | `{"decision_id":"10000000-0000-0000-0000-000000000001","decision":"manual_review","score_band":"review","decision_reason":"score_threshold","error_code":"risk_coupon_under_review","customer_message_key":"risk.review.coupon","rule_set_version":3,"enforcement_mode":"enforcing","expires_at":"2026-06-15T08:00:00Z","created_review_case_id":"20000000-0000-0000-0000-000000000001","created_override_id":null,"resume_required":false}` |
| `GET /v1/risk/evaluations/{decision_id}` | `{"path":{"decision_id":"10000000-0000-0000-0000-000000000001"},"query":{"include_sensitive":false}}` | `{"decision_id":"10000000-0000-0000-0000-000000000001","tenant_id":"00000000-0000-0000-0000-000000000001","action_type":"coupon_apply","decision":"manual_review","score_band":"review","decision_reason":"score_threshold","error_code":"risk_coupon_under_review","customer_message_key":"risk.review.coupon","rule_set_version":3,"enforcement_mode":"enforcing","decided_at":"2026-06-15T07:00:00Z","caller_service":"promotions","linked_object_type":"coupon","linked_object_id":"ca_123","audit_ref":"aud_1"}` |
| `GET /v1/operator/risk/review-cases` | `{"query":{"status":"pending","action_type":"coupon_apply","limit":25}}` | `{"items":[{"case_id":"20000000-0000-0000-0000-000000000001","decision_id":"10000000-0000-0000-0000-000000000001","status":"pending","action_type":"coupon_apply","due_at":"2026-06-15T07:30:00Z","assigned_to_actor_id":null,"customer_message_key":"risk.review.coupon","audit_ref":"aud_2"}],"next_cursor":null}` |
| `GET /v1/operator/risk/review-cases/{case_id}` | `{"path":{"case_id":"20000000-0000-0000-0000-000000000001"}}` | `{"case_id":"20000000-0000-0000-0000-000000000001","decision_id":"10000000-0000-0000-0000-000000000001","status":"pending","signal_summaries":[{"signal_type":"coupon_stack_pattern","observed_at":"2026-06-15T06:59:00Z","evidence_hash":"sha256:abc"}],"timeline":[{"event_type":"created","actor_id":null,"created_at":"2026-06-15T07:00:00Z","audit_ref":"aud_2"}],"allowed_actions":["assign","resolve"]}` |
| `POST /v1/operator/risk/review-cases/{case_id}/assign` | `{"assignee_actor_id":"30000000-0000-0000-0000-000000000001","reason":"Assign to fraud analyst for coupon review.","expected_status":"pending"}` | `{"case_id":"20000000-0000-0000-0000-000000000001","status":"assigned","resolution_action":null,"resume_policy":null,"resume_override_id":null,"audit_ref":"aud_3","events":[]}` |
| `POST /v1/operator/risk/review-cases/{case_id}/resolve` | `{"resolution_action":"allow_once","resolution_notes":"Customer identity verified by linked support case.","expected_status":"assigned","expires_at":"2026-06-16T07:00:00Z","step_up_token":"stu_123"}` | `{"case_id":"20000000-0000-0000-0000-000000000001","status":"approved","resolution_action":"allow_once","resume_policy":"override_created","resume_override_id":"40000000-0000-0000-0000-000000000001","audit_ref":"aud_4","events":["risk.review_case.resolved.v1","risk.decision.overridden.v1"]}` |
| `POST /v1/operator/risk/review-cases/{case_id}/second-approve` | `{"approve":true,"reason":"Evidence and scope verified.","step_up_token":"stu_456","expected_status":"pending_second_approval"}` | `{"case_id":"20000000-0000-0000-0000-000000000001","status":"approved","resolution_action":"add_denylist","resume_policy":"override_created","resume_override_id":"40000000-0000-0000-0000-000000000002","audit_ref":"aud_5","events":["risk.review_case.resolved.v1","risk.list_entry.activated.v1"]}` |
| `GET /v1/operator/risk/lists` | `{"query":{"list_type":"allowlist","status":"active","limit":25}}` | `{"items":[{"entry_id":"50000000-0000-0000-0000-000000000001","list_type":"allowlist","status":"active","subject_type":"user","subject_hash":"user_123","action_types":["cod_eligibility"],"expires_at":"2026-06-30T00:00:00Z","audit_ref":"aud_6"}],"next_cursor":null}` |
| `POST /v1/operator/risk/allowlist` | `{"subject_type":"user","subject_hash":"user_123","action_types":["cod_eligibility"],"reason":"False-positive COD review approved.","expires_at":"2026-06-30T00:00:00Z","source_case_id":"20000000-0000-0000-0000-000000000001","step_up_token":"stu_123"}` | `{"entry_id":"50000000-0000-0000-0000-000000000001","list_type":"allowlist","status":"active","subject_type":"user","subject_hash":"user_123","action_types":["cod_eligibility"],"expires_at":"2026-06-30T00:00:00Z","audit_ref":"aud_6","events":["risk.list_entry.activated.v1"]}` |
| `POST /v1/operator/risk/denylist` | `{"subject_type":"payment_instrument","subject_hash":"pi_abc","action_types":["payment_authorize"],"reason":"Confirmed provider dispute abuse.","expires_at":"2026-07-15T00:00:00Z","source_case_id":"20000000-0000-0000-0000-000000000002","step_up_token":"stu_123"}` | `{"entry_id":"50000000-0000-0000-0000-000000000002","list_type":"denylist","status":"pending_second_approval","subject_type":"payment_instrument","subject_hash":"pi_abc","action_types":["payment_authorize"],"expires_at":"2026-07-15T00:00:00Z","audit_ref":"aud_7","events":[]}` |
| `POST /v1/operator/risk/lists/{entry_id}/revoke` | `{"reason":"Entry no longer supported by evidence.","step_up_token":"stu_123","expected_status":"active"}` | `{"entry_id":"50000000-0000-0000-0000-000000000001","list_type":"allowlist","status":"revoked","subject_type":"user","subject_hash":"user_123","action_types":["cod_eligibility"],"expires_at":"2026-06-30T00:00:00Z","audit_ref":"aud_8","events":["risk.list_entry.expired.v1"]}` |
| `GET /v1/operator/risk/decision-overrides` | `{"query":{"status":"active","action_type":"coupon_apply","limit":25}}` | `{"items":[{"override_id":"40000000-0000-0000-0000-000000000001","original_decision_id":"10000000-0000-0000-0000-000000000001","override_type":"allow_once","status":"active","action_type":"coupon_apply","expires_at":"2026-06-16T07:00:00Z","use_count":0,"max_use_count":1,"audit_ref":"aud_4"}],"next_cursor":null}` |
| `POST /v1/operator/risk/decision-overrides/{override_id}/revoke` | `{"reason":"Approved in error after duplicate evidence found.","step_up_token":"stu_123","expected_status":"active","revoke_customer_remediation":false}` | `{"override_id":"40000000-0000-0000-0000-000000000001","original_decision_id":"10000000-0000-0000-0000-000000000001","override_type":"allow_once","status":"revoked","action_type":"coupon_apply","expires_at":"2026-06-16T07:00:00Z","use_count":0,"max_use_count":1,"audit_ref":"aud_9","events":["risk.decision.overridden.v1"]}` |
| `GET /v1/admin/risk/rule-sets` | `{"query":{"status":"active","limit":10}}` | `{"items":[{"rule_set_id":"60000000-0000-0000-0000-000000000001","tenant_id":null,"version":3,"status":"active","requires_second_approval":false,"activated_at":"2026-06-15T06:00:00Z","audit_ref":"aud_10","events":[]}],"next_cursor":null}` |
| `POST /v1/admin/risk/rule-sets` | `{"tenant_id":null,"base_rule_set_id":"60000000-0000-0000-0000-000000000001","base_version":3,"activation_reason":"Tune coupon threshold after shadow review.","rules":[{"stable_key":"coupon_stack.default","signal_type":"coupon_stack_pattern","action_types":["coupon_apply"],"predicate_json":{"op":"distinct_count_gte","metric":"users","threshold":3,"window_seconds":31536000},"weight":40,"active":true,"explanation_internal":"Detect first-order coupon farms."}],"step_up_token":"stu_123"}` | `{"rule_set_id":"60000000-0000-0000-0000-000000000002","tenant_id":null,"version":4,"status":"draft","requires_second_approval":true,"activated_at":null,"audit_ref":"aud_11","events":[]}` |
| `POST /v1/admin/risk/rule-sets/{rule_set_id}/request-activation` | `{"reason":"Shadow metrics below false-positive threshold.","step_up_token":"stu_123","expected_status":"draft"}` | `{"rule_set_id":"60000000-0000-0000-0000-000000000002","tenant_id":null,"version":4,"status":"pending_approval","requires_second_approval":true,"activated_at":null,"audit_ref":"aud_12","events":[]}` |
| `POST /v1/admin/risk/rule-sets/{rule_set_id}/second-approve` | `{"approve":true,"reason":"Rollout gate evidence reviewed.","step_up_token":"stu_456","expected_status":"pending_approval"}` | `{"rule_set_id":"60000000-0000-0000-0000-000000000002","tenant_id":null,"version":4,"status":"active","requires_second_approval":false,"activated_at":"2026-06-15T08:00:00Z","audit_ref":"aud_13","events":["risk.rule_set.activated.v1"]}` |
| `POST /v1/operator/risk/false-positive-cases` | `{"decision_id":"10000000-0000-0000-0000-000000000001","support_ticket_id":"fd_123","reported_by":"support","summary_code":"support_verified","requested_remediation":"coupon_reenabled"}` | `{"case_id":"70000000-0000-0000-0000-000000000001","status":"open","decision_id":"10000000-0000-0000-0000-000000000001","root_cause":null,"customer_remediation":"coupon_reenabled","remediation_override_id":null,"audit_ref":"aud_14","events":[]}` |
| `POST /v1/operator/risk/false-positive-cases/{case_id}/close` | `{"status":"confirmed","root_cause":"bad_signal","customer_remediation":"coupon_reenabled","notes":"Source signal was duplicated in upstream replay.","step_up_token":"stu_123","override_type":"allow_once","expires_at":"2026-06-16T08:00:00Z"}` | `{"case_id":"70000000-0000-0000-0000-000000000001","status":"confirmed","decision_id":"10000000-0000-0000-0000-000000000001","root_cause":"bad_signal","customer_remediation":"coupon_reenabled","remediation_override_id":"40000000-0000-0000-0000-000000000003","audit_ref":"aud_15","events":["risk.false_positive.confirmed.v1","risk.decision.overridden.v1"]}` |

## State Machines

### Rule Set

| State | Allowed transitions | Actor | Guard |
|---|---|---|---|
| `draft` | `pending_approval`, `retired` | fraud analyst/admin | Valid DSL, no raw PII in rules, expected base version matches. |
| `pending_approval` | `active`, `retired` | second approver | Different actor; fresh step-up. |
| `active` | `retired` | system when superseded | New active version committed in same transaction. |
| `retired` | terminal | system/admin | No reactivation; clone to new draft. |

### Review Case

| State | Allowed transitions | Actor | Side effects |
|---|---|---|---|
| `pending` | `assigned`, `approved`, `rejected`, `escalated`, `expired`, `cancelled` | fraud analyst/system | Assignment audit or terminal resolution. |
| `assigned` | `pending_second_approval`, `approved`, `rejected`, `escalated`, `expired`, `cancelled` | assigned fraud analyst | Resolution audit; optional list entry. |
| `pending_second_approval` | `approved`, `rejected`, `escalated` | second approver | Activates list/override or rejects it. |
| `approved` | terminal | system | Emits `risk.review_case.resolved.v1`. |
| `rejected` | terminal | system | Emits `risk.review_case.resolved.v1`. |
| `escalated` | `assigned`, `approved`, `rejected` | supervisor | SLA timer continues. |
| `expired` | terminal | system | Caller-specific fallback remains in owning workflow. |
| `cancelled` | terminal | system/caller | Used when source checkout/refund/ticket is cancelled. |

### List Entry

| State | Allowed transitions | Actor | Guard |
|---|---|---|---|
| `pending_second_approval` | `active`, `revoked` | second approver | Different actor; fresh step-up. |
| `active` | `expired`, `revoked` | system/admin | Expiry or approved revocation. |
| `expired` | terminal | system | Recreate with new reason if needed. |
| `revoked` | terminal | admin/system | Recreate with new reason if needed. |

### False-Positive Case

| State | Allowed transitions | Actor | Guard |
|---|---|---|---|
| `open` | `confirmed`, `rejected`, `duplicate`, `closed_no_action` | support/fraud analyst | Linked decision exists in same tenant. |
| `confirmed` | terminal | fraud analyst | Root cause required; remediation audited. |
| `rejected` | terminal | fraud analyst | Reason required. |
| `duplicate` | terminal | fraud analyst | Duplicate case id required. |
| `closed_no_action` | terminal | fraud analyst | Reason required. |

### Decision Override

| State | Allowed transitions | Actor | Guard and side effect |
|---|---|---|---|
| `pending_second_approval` | `active`, `rejected`, `revoked` | second approver | Different actor, fresh step-up, same tenant; activation emits `risk.decision.overridden.v1`. |
| `active` | `consumed`, `expired`, `revoked` | owning caller/system/operator | Single-use consume uses compare-and-swap on `use_count`; expiry is system-only; revoke requires `risk.override.revoke`. |
| `consumed` | terminal | system | Caller resume has happened exactly once; historical row remains visible. |
| `expired` | terminal | system | Caller retry must create a new evaluation; no side effect may use expired override. |
| `revoked` | terminal | operator/system | Revoke emits `risk.decision.overridden.v1` with `override_status = revoked`. |
| `rejected` | terminal | second approver | No caller-visible resume token is issued. |

### Manual Review Caller Resume Contract

Manual review approval does not directly mutate the owning workflow. The owning caller resumes only by consuming an active `risk_decision_override` whose `caller_resume_scope` matches the paused object and action. Cancellation or expiry must be idempotent and visible to support.

| Action type | Paused caller state | Approval resume behavior | Rejection/block behavior | Cancellation and expiry fallback | Idempotency requirement |
|---|---|---|---|---|---|
| `account_create` | Auth holds account-create intent without user row | Consume `allow_once` override, re-run account creation with same normalized identity proof, then mark override `consumed`. | Do not create account; show `risk.block.account` or support copy. | Auth cancels intent after review expiry; support can open new appeal. | Same account-create intent id is reused; duplicate resume returns created user or terminal denial. |
| `checkout_preview` | Checkout preview has no reservation/payment side effects | Consume override and re-run preview; totals/pricing still come from checkout/pricing owner. | Show fallback preview without blocked option/discount when owning spec permits. | Preview expires and customer must refresh cart. | Same checkout intent and pricing snapshot id required. |
| `checkout_confirm` | Checkout intent is `risk_review_pending`; no stock reservation/payment order/COD confirmation | Consume override, then create reservation/payment/COD through owning checkout saga. | Checkout intent remains blocked or cancelled. | Expiry cancels pending confirm and releases no inventory because none was reserved. | Same checkout intent id and opaque `Idempotency-Key` required; same key with different V2-004 `request_hash` returns 409 `idempotency.key_reuse`. |
| `payment_authorize` | No provider order/authorization call made | Consume override, then call V2-012 provider flow once. | No provider call. | Expiry leaves payment attempt failed with stable customer copy. | Same payment attempt id required. |
| `payment_capture` | Authorized payment is not captured | Consume override, then capture once if authorization is still valid under V2-012. | Capture remains blocked; owning payment flow voids/expires per V2-012. | Expiry triggers payment owner fallback; no capture after authorization expiry. | Same provider authorization id required. |
| `refund_request` | Refund attempt frozen before provider refund/wallet credit | Consume override, then resume refund approval/provider call under V2-038/V2-012. | Refund denied or escalated; no provider refund. | Expiry keeps refund under support review until caller explicitly cancels or reopens. | Same refund request id required. |
| `cod_eligibility` | COD option hidden or pending; checkout may continue prepaid | Consume override to restore COD for scoped checkout/user until override expiry. | COD remains unavailable; prepaid can continue only if checkout risk allows. | Expiry removes COD and requires fresh evaluation. | Same checkout intent or user/action scope required. |
| `coupon_apply` | Coupon budget not reserved | Consume override, then re-run coupon validation/reservation through V2-039. | Coupon stays unavailable; checkout may continue without coupon. | Expiry requires a new coupon apply evaluation. | Same coupon attempt id and coupon hash required. |
| `support_sensitive_action` | Support action pending supervisor/fraud review | Consume override, then perform exactly the approved support action. | Action denied and ticket updated with safe reason code. | Expiry keeps ticket open or closes with support-owned fallback. | Same support action id and ticket id required. |

## Background Jobs and Async Work

| Job | Trigger | Payload | Retry policy | Idempotency key | Timeout | DLQ | Manual recovery |
|---|---|---|---|---|---:|---|---|
| `risk_signal_derive` | Auth/payment/refund/coupon/support/notification event | `tenant_id`, source event id, source object ref | 1m, 5m, 30m, 2h, max 12 | source event id + signal type | 30s | `risk_signal_derive_dlq` | Replay source event with reason. |
| `risk_review_sla_sweeper` | Every minute | `tenant_id`, cursor | Retry until cursor complete | tenant + minute bucket | 60s | alert after 3 failures | Extend or escalate cases with audit. |
| `risk_list_expiry_reaper` | Every 15 minutes | `tenant_id`, before timestamp | 3 retries | tenant + timestamp bucket | 2m | privacy/SRE DLQ | Rerun for tenant and timestamp. |
| `risk_override_expiry_reaper` | Every 5 minutes | `tenant_id`, before timestamp | 3 retries | tenant + timestamp bucket | 2m | risk/SRE DLQ | Expire active overrides and emit audit/outbox events. |
| `risk_override_reconciliation` | Every 15 minutes and after rollback | `tenant_id`, window, dry_run flag | 3 retries | tenant + window + dry_run | 5m | risk/SRE DLQ | Compare active overrides to consumed caller events and revoke stale or orphaned grants with approval. |
| `risk_signal_ttl_cleanup` | Daily | `tenant_id`, before timestamp, dry_run flag | 3 retries | tenant + date + dry_run | 15m | privacy/SRE DLQ | Dry run then apply; report counts. |
| `risk_metrics_rollup` | Every 5 minutes | `tenant_id`, window | 3 retries | tenant + window | 2m | observability DLQ | Recompute rollup from decisions. |
| `risk_decision_archive` | Daily after retention threshold | `tenant_id`, before timestamp, dry_run flag | 3 retries | tenant + date + dry_run | 30m | privacy/SRE DLQ | Compliance-approved rerun. |

Workers must set tenant context per unit of work, reload source rows to confirm tenant, and write audit rows for replay, DLQ, and manual recovery.

## Events

All events use V2-051 envelopes. The envelope includes `event_id`, `event_name`, `schema_version`, `producer`, `tenant_id`, `occurred_at`, `correlation_id`, `event_dedupe_key`, `ordering_key`, and `pii_class`. Event dedupe is for consumer processing only and is not HTTP replay authority. Payloads below are exact minimum schemas; producers may not add raw PII, subject raw values, free-text notes, provider payloads, scores in customer-facing topics, or unregistered fields. Consumers must ignore unknown future optional fields only after schema minor-version registration.

| Event | Producer | Consumers | Ordering key | Event dedupe key | Payload schema | Privacy/error behavior |
|---|---|---|---|---|---|---|
| `risk.signal.recorded.v1` | `risk_signal_derive` or operator signal API | observability, audit, optional caller refresh | `tenant_id:subject_type:subject_hash` | `risk_signal:<signal_id>` | `signal_id` uuid; `signal_type`; `subject_type`; `subject_hash`; `source`; `source_event_type`; `source_event_id_hash`; `observed_at`; `expires_at`; `deduped` boolean; `evidence_hash` | Pseudonymous. If outbox publish fails, signal transaction remains pending and worker retries; no raw evidence in event. |
| `risk.decision.created.v1` | risk evaluation API | checkout/auth/payment/refund/coupon/support, audit, dashboards | `tenant_id:decision_id` | `risk_decision:<decision_id>` | `decision_id`; `action_type`; `primary_subject_type`; `primary_subject_hash`; `decision`; `score_band`; `decision_reason`; `error_code`; `customer_message_key`; `rule_set_version`; `enforcement_mode`; `caller_service`; `caller_object_type`; `caller_object_id`; `created_review_case_id` nullable; `created_override_id` nullable | Pseudonymous. Consumers cannot treat shadow decisions as enforcement. |
| `risk.review_case.created.v1` | risk evaluation API | operator dashboard, support, notifications | `tenant_id:review_case_id` | `risk_review_case_created:<case_id>` | `case_id`; `decision_id`; `action_type`; `status`; `queue_reason`; `due_at`; `linked_ticket_id_hash` nullable; `customer_message_key`; `created_at` | Pseudonymous. Notification consumer receives message key only. |
| `risk.review_case.resolved.v1` | review API/SLA sweeper | caller workflow, support, audit | `tenant_id:review_case_id` | `risk_review_case_resolved:<case_id>:<status>` | `case_id`; `decision_id`; `status`; `resolution_action`; `resume_policy`; `resume_override_id` nullable; `false_positive_class` nullable; `resolved_at`; `resolved_by_actor_id_hash`; `second_approver_actor_id_hash` nullable | Internal/pseudonymous. No resolution notes in event. Caller must fetch/consume override before side effects. |
| `risk.rule_set.activated.v1` | risk admin API | observability, audit, feature flags | `tenant_id_or_platform:rule_set_id` | `risk_rule_set_activated:<rule_set_id>:<version>` | `rule_set_id`; `tenant_id` nullable; `version`; `previous_rule_set_id` nullable; `scope` enum(`platform_default`,`tenant`); `activated_at`; `activated_by_actor_id_hash`; `second_approver_actor_id_hash` nullable; `activation_reason_hash`; `changed_rule_count` | Internal config. Activation reason text stays in audit store, not event. |
| `risk.list_entry.activated.v1` | list API/review API | audit, dashboards, evaluator cache invalidation | `tenant_id:list_type:subject_type:subject_hash` | `risk_list_entry_activated:<entry_id>` | `entry_id`; `list_type` enum(`allowlist`,`denylist`); `subject_type`; `subject_hash`; `action_types`; `status`; `source_case_id` nullable; `expires_at`; `created_by_actor_id_hash`; `second_approver_actor_id_hash` nullable | Pseudonymous. Evaluator reloads from DB; event is cache invalidation only. |
| `risk.list_entry.expired.v1` | expiry/revoke job or list API | audit, dashboards, evaluator cache invalidation | `tenant_id:list_type:subject_type:subject_hash` | `risk_list_entry_expired:<entry_id>:<status>` | `entry_id`; `list_type`; `subject_type`; `subject_hash`; `action_types`; `status` enum(`expired`,`revoked`); `expired_or_revoked_at`; `reason_code` nullable; `actor_id_hash` nullable | Pseudonymous. Historical decisions unchanged. |
| `risk.false_positive.confirmed.v1` | false-positive close API | dashboards, rule-review workflow, support | `tenant_id:decision_id` | `risk_false_positive_confirmed:<case_id>` | `case_id`; `decision_id`; `action_type`; `original_decision`; `root_cause`; `customer_remediation`; `remediation_override_id` nullable; `closed_at`; `closed_by_actor_id_hash` | Pseudonymous. Deduped cases do not emit confirmed event. |
| `risk.decision.overridden.v1` | review API, false-positive API, override revoke API, override expiry job | caller workflow, audit, support, dashboards | `tenant_id:original_decision_id` | `risk_decision_override:<override_id>:<status>` | `override_id`; `original_decision_id`; `action_type`; `override_type`; `override_status`; `subject_type`; `subject_hash`; `resume_scope_hash`; `effective_at`; `expires_at`; `consumed_at` nullable; `revoked_at` nullable; `reason_code`; `created_by_actor_id_hash`; `second_approver_actor_id_hash` nullable | Pseudonymous. `resume_token` is never emitted. Caller must fetch/consume via evaluation resume path. |

## Permissions Matrix

| Action | Required capability | Allowed actors | Explicitly denied | Step-up/two-person | Object predicate | Audit event | Required negative tests |
|---|---|---|---|---|---|---|---|
| Evaluate risk | `risk.evaluate` | system service callers only | customer, operator, support, admin web sessions | service auth; no user step-up | Caller object tenant matches request tenant | `risk.evaluate.requested` | User token rejected; wrong service scope rejected; spoofed tenant rejected. |
| View decision detail | `risk.decision.read` | fraud analyst, support with case, tenant owner with safe summary | customer, picker, rider, cashier | none; support reason required | Same tenant and linked object/case | `risk.decision.viewed` | Cross-tenant id returns 404/403; support without ticket denied. |
| View sensitive decision internals | `risk.decision.read_sensitive` | fraud analyst, platform fraud admin with approved case, privacy auditor with approved audit case | support-only agent, tenant owner without fraud approval, customer, picker, rider, cashier | fresh step-up and reason for platform tenant-detail read | Same tenant or approved platform case; time-limited access | `risk.decision_sensitive.viewed` | Missing capability denied; no reason denied; expired access denied; sensitive response absent when not granted. |
| View review queue | `risk.review.read` | tenant supervisor, fraud analyst, platform fraud admin with case | customer, picker, rider | platform tenant-detail read requires reason | Tenant membership or approved platform case | `risk.review_queue.viewed` | Missing capability denied; platform no-case denied. |
| Assign review case | `risk.review.assign` | tenant supervisor, fraud analyst | customer, support-only agent | none | Same tenant; assignee has resolve capability | `risk.review.assigned` | Assign to actor without capability denied. |
| Resolve review case | `risk.review.resolve` | assigned fraud analyst or supervisor | customer, cashier, support-only agent | step-up for allow/block/list outcomes | Same tenant; expected status matches | `risk.review.resolved` | Stale status 409; resolver without assignment denied. |
| Second approve review/list | `risk.review.second_approve` or `risk.list.second_approve` | distinct supervisor/fraud admin | original resolver, customer, support-only agent | fresh step-up and different actor | Same tenant; pending second approval | `risk.review.second_approved` | Same actor denied; expired step-up denied. |
| Create allowlist | `risk.list.write` | fraud analyst/supervisor | customer, support-only agent | step-up; second approval when overriding hard block | Same tenant; source case linked | `risk.allowlist.created` | Raw PII subject denied; missing expiry denied. |
| Create denylist | `risk.list.write` and `risk.list.second_approve` | fraud analyst + second approver | customer, support-only agent | step-up plus second approval always | Same tenant; source evidence linked | `risk.denylist.created` | Single-person denylist denied. |
| Revoke list entry | `risk.list.write` | fraud supervisor; second approver for denylist | customer, support-only agent | step-up; two-person for denylist revocation | Same tenant; active entry | `risk.list.revoked` | Cross-tenant entry denied. |
| View decision override | `risk.override.read` | fraud analyst, support with linked case, platform fraud admin with case | customer, cashier, picker, rider | support reason required | Same tenant and linked decision/case | `risk.override.viewed` | Cross-tenant denied; resume token never returned on read. |
| Revoke decision override | `risk.override.revoke` | fraud supervisor, platform fraud admin with case | original approver acting alone, support-only agent, customer | fresh step-up; two-person when revoking customer remediation | Same tenant; active or pending override | `risk.override.revoked` | Expired override 409; same actor second approval denied. |
| Write manual signal | `risk.signal.manual_write` | fraud analyst | customer, support-only agent | step-up for weight >= 40 or negative weight | Same tenant; source case required | `risk.signal.manual_created` | No source case denied; raw PII rejected. |
| Create rule set | `risk.rules.write` | platform fraud admin; tenant override admin when permitted | tenant operator without config permission | step-up | Platform default or same tenant | `risk.rule_set.created` | DSL code injection rejected. |
| Activate rule set | `risk.rules.activate` and possible `risk.rules.second_approve` | fraud admin + second approver | same actor, customer, support | step-up; two-person for platform defaults and sensitive changes | Target tenant/default scope | `risk.rule_set.activated` | Active edit denied; same approver denied. |
| Open false-positive case | `risk.false_positive.write` | support agent with ticket, fraud analyst, system | customer direct API | none for support; service auth for system | Same tenant and linked decision/ticket | `risk.false_positive.opened` | Ticket from other tenant denied. |
| Close false-positive case | `risk.false_positive.resolve` | fraud analyst | support-only agent, customer | step-up for remediation | Same tenant; open case | `risk.false_positive.closed` | Remediation without capability denied. |

## Security and Privacy

- Risk evidence is pseudonymous. Raw PII validation runs at API and database write boundaries.
- Hashing uses a tenant salt from tenant config and a platform pepper held in the secret manager. The pepper is identified by `hash_pepper_version`; risk rows store the version, never the pepper. Rotation creates new hashes on new writes and a tenant-cursor rehash migration for active subjects. Old pepper versions remain decrypt-inaccessible to application code and are retained only until the migration and retention windows close. Hash collision checks compare subject type, source object, and evidence hash; suspected collision writes `risk_signal_data_quality_skipped` and requires privacy/security review before linking.
- Logs include `tenant_id`, `action_type`, `decision`, `score_band`, `decision_id`, `signal_count`, `rule_set_version`, `correlation_id`, and result. Logs do not include raw score details for customer-facing logs, raw evidence, raw PII, provider tokens, OTPs, or secrets.
- Metrics use low-cardinality labels. `tenant_id`, `subject_hash`, `user_id`, `order_id`, and `decision_id` are not metric labels.
- Support-visible summaries show decision class and customer-safe remediation status. They do not show score, rule names, signal names, or predicate thresholds unless the actor has `risk.decision.read_sensitive`.
- Platform aggregate dashboards may show cross-tenant counts. Tenant-detail drill-down requires approved platform case, reason, step-up, immutable audit, and time-limited access.
- Redis keys include tenant and action but store only hashes or buckets: `rl:{tenant_id}:{action}:{subject_hash}`. Redis is never the source of truth for decisions.
- Webhook-derived signals are accepted only from source ledgers that already verified provider signature and tenant mapping.
- Rule DSL validation rejects arbitrary code, SQL snippets, unbounded regex, unindexed subject scans, and predicates without windows or subject keys.
- Data retained for fraud prevention after user erasure must replace direct user links with pseudonymous erased-user references as defined by V2-052/V2-027.

## Retention

| Data class | Retention | Cleanup behavior |
|---|---|---|
| Redis sliding-window counters | Window + 24 hours | Automatic Redis expiry. |
| Non-permanent `risk_signal` | Signal TTL from catalogue | Hard delete or archive pseudonymous count only. |
| `risk_decision` | Minimum 400 days | Archive after 400 days with evidence re-scrub; immutable audit retained per V2-052. |
| `risk_review_case` | Minimum 400 days | Archive with pseudonymous subject refs and resolution notes scrubbed for raw PII. |
| `risk_false_positive_case` | Minimum 400 days | Archive with support ticket mapping retained only if V2-042 retention allows. |
| `risk_decision_override` | Active duration plus minimum 400 days | Expire/revoke active grants first; archive with pseudonymous resume scope and no resume token. |
| Allowlist/denylist entries | Active duration plus 400 days | Expire automatically; retain audit trail. |
| Rule sets and rules | 7 years or V2-052 config retention if longer | Required to explain historical decisions. |
| Provider-derived signal evidence | Same as source event or 400 days, whichever is shorter unless legal hold applies | Store only provider event id/hash, not raw payload. |

## Failure Modes

| Failure | Expected behavior | User-visible message | Recovery | Test |
|---|---|---|---|---|
| Duplicate evaluation request | Same opaque `Idempotency-Key` and canonical V2-004 `request_hash` returns stored decision. Same key with different `request_hash` returns 409 `idempotency.key_reuse`. | Same outcome as first request. | No rescore. | Idempotent replay test. |
| Rule changes during evaluation | Evaluation uses rule set loaded at transaction start and stores that version. | No visible difference. | New requests use new active version. | Concurrent activation/evaluation test. |
| Risk engine unavailable in enforcing mode | Caller returns stable fail-closed response and performs no side effects. COD/coupon may be removed if caller can continue safely without them. | Fixed unavailable or fallback copy from caller. | Disable enforcement flag or restore service. | Outage test per caller. |
| Risk engine unavailable in shadow mode | Caller proceeds under owning spec behavior; risk logs `shadow_evaluation_failed`. | None. | Alert and replay only for reporting, not enforcement. | Shadow failure test. |
| Manual review SLA expires | Case becomes `expired`; caller workflow uses its explicit fallback. Checkout/refund remain blocked unless caller has configured safe expiry fallback. | "Your request is still under review." | Supervisor can reopen/escalate with audit. | SLA sweeper test. |
| Manual review approved but override write fails | Review resolution transaction rolls back and case remains in prior status. | No customer-visible approval. | Retry resolution after audit/outbox dependency recovers. | Review approval atomicity test. |
| Caller resumes with expired/revoked override | Resume returns 409 `risk_override_not_active`; caller performs no side effect. | Caller-owned fallback copy. | Re-evaluate or open support appeal. | Resume expired/revoked test for each action family. |
| Caller resumes with wrong object/action token | Resume returns 403/409 without existence leak; override is not consumed. | Caller-owned fallback copy. | Correct caller scope or create new review case. | Resume scope mismatch test. |
| False positive confirmed | Original decision stays immutable; override/list/remediation row is created. | Support gives fixed remediation copy. | Rule review report and optional rule-set change. | False-positive E2E test. |
| Raw PII submitted in evidence | Reject write with 422 and audit caller. | No customer score details exposed. | Caller fixes scrubber. | PII rejection fixtures. |
| Cross-tenant decision read | Return 404/403 without existence leak. | Not found. | Audit denial and rate-limit if repeated. | RLS and object-auth test. |
| Review case resolved twice | Expected-status CAS returns 409 to second resolver. | No duplicate action. | Reload case. | Concurrent resolution test. |
| Denylist removal by same actor | Denied; second actor required. | Not shown to customer. | Assign second approver. | Two-person negative test. |
| Provider duplicate chargeback event | Source event ledger dedupes; risk signal dedupes by fingerprint. | None. | Replay-safe ingestion. | Duplicate provider event test. |
| Redis counter lost | Only velocity signals for current window are affected; durable signals/decisions remain. | Possible temporary lower friction. | Alert on Redis availability; fail closed for OTP if configured. | Redis outage test. |
| Upstream signal source unavailable | Signals owned by that source are skipped as stale for new decisions; enforcing callers still fail closed only if evaluation itself cannot produce a policy-valid decision. | No signal-specific customer copy. | Alert source owner and replay source events after recovery. | Source outage and replay test per source family. |
| Feature flag disabled mid-flow | New evaluations run shadow or disabled behavior; existing decisions/review cases remain visible. | Caller fallback copy. | Re-enable or resolve existing cases. | Flag flip during checkout/refund test. |

## UI/UX Requirements

Customer-facing surfaces must use fixed message keys returned by the API. They must not render score, rule name, signal name, threshold, subject hash, review note, or list status.

| Decision | Message key | Required behavior |
|---|---|---|
| `step_up` | `risk.step_up.security_check` | Ask for fresh proof through V2-026. |
| `manual_review` account | `risk.review.account` | Do not create account until approved override is consumed. |
| `manual_review` checkout/order | `risk.review.order` | State that the request is under review and support will notify the customer. |
| `manual_review` coupon | `risk.review.coupon` | Offer checkout without the coupon. |
| `manual_review` COD | `risk.review.cod` | Hide COD and show prepaid options if checkout allows. |
| `manual_review` refund/support | `risk.review.support` | Show that support is reviewing the request. |
| `block` order/payment | `risk.block.order` | Deny without explaining rules. |
| `block` account/auth | `risk.block.account` | Direct to support without details. |
| `block` coupon | `risk.block.coupon` | State the coupon is unavailable. |
| `block` COD | `risk.block.cod` | Hide COD and show prepaid options only if checkout allows. |
| `block` support/refund | `risk.block.support` | State that the action cannot be completed through support. |

Operator/admin routes:

- `/operator/risk/review-cases`: table, filters, due-time sort, status chips, tenant/outlet scope, denied state, empty state, stale data state, and disabled-by-flag state.
- `/operator/risk/review-cases/[caseId]`: signal summary, linked object, support ticket link, audit timeline, assign/resolve/second-approve actions.
- `/operator/risk/lists`: allowlist/denylist table, expiry warnings, revoke flow, second approval state.
- `/admin/risk/rule-sets`: rule-set versions, diff view, validation errors, activation flow, second approval state.
- `/operator/risk/false-positives`: case list, root-cause close flow, remediation state.

UI analytics must be DPDP-safe and limited to route/action outcomes. Subject IDs, hashes, scores, rule names, and free-text notes are forbidden in analytics.

### UI Analytics Registry

| Analytics event | Route id values | Action id values | Required properties | Forbidden properties |
|---|---|---|---|---|
| `risk_ui.view.v1` | `operator_risk_review_cases`, `operator_risk_review_case_detail`, `operator_risk_lists`, `operator_risk_overrides`, `operator_risk_false_positives`, `admin_risk_rule_sets` | `view` | `route_id`, `status`, `duration_bucket` | subject ids/hashes, score, rule names, notes |
| `risk_ui.filter_changed.v1` | same route ids | `status_filter`, `action_type_filter`, `date_filter`, `signal_type_filter` | `route_id`, `action_id`, `status` | filter values containing identifiers |
| `risk_ui.search_submitted.v1` | `operator_risk_review_cases`, `operator_risk_lists`, `operator_risk_overrides` | `safe_case_search`, `safe_decision_search` | `route_id`, `action_id`, `status` | raw query text |
| `risk_ui.action_started.v1` | all operator/admin route ids | `assign`, `resolve`, `second_approve`, `create_allowlist`, `create_denylist`, `revoke_list`, `revoke_override`, `create_rule_set`, `activate_rule_set`, `close_false_positive` | `route_id`, `action_id`, `decision_class` nullable | subject ids/hashes, notes |
| `risk_ui.action_succeeded.v1` | all operator/admin route ids | same action ids | `route_id`, `action_id`, `status`, `duration_bucket` | actor id, subject hash, score |
| `risk_ui.action_failed.v1` | all operator/admin route ids | same action ids | `route_id`, `action_id`, `error_code`, `duration_bucket` | stack trace, raw validation payload |
| `risk_ui.approval_requested.v1` | `operator_risk_review_case_detail`, `operator_risk_lists`, `admin_risk_rule_sets` | `review_second_approval`, `list_second_approval`, `rule_set_second_approval` | `route_id`, `action_id`, `status` | approver identity |
| `risk_ui.approval_completed.v1` | same as approval requested | same as approval requested | `route_id`, `action_id`, `status`, `duration_bucket` | approver identity |
| `risk_ui.recovery_clicked.v1` | `operator_risk_review_case_detail`, `operator_risk_false_positives` | `open_support_ticket`, `open_audit_timeline`, `retry_reconciliation` | `route_id`, `action_id`, `status` | linked object id |

## Observability

### Metrics

| Metric | Type | Labels | Purpose |
|---|---|---|---|
| `risk_evaluations_total` | counter | `action_type`, `decision`, `enforcement_mode`, `caller_service` | Decision volume. |
| `risk_evaluation_latency_seconds` | histogram | `action_type`, `caller_service` | API latency SLO. |
| `risk_signal_recorded_total` | counter | `signal_type`, `source` | Signal ingestion volume. |
| `risk_signal_dedupe_total` | counter | `signal_type`, `source` | Duplicate source event detection. |
| `risk_review_cases_open` | gauge | `action_type`, `status` | Queue load. |
| `risk_review_case_age_seconds` | histogram | `action_type`, `status` | SLA tracking. |
| `risk_rule_set_activation_total` | counter | `scope`, `result` | Rule change audit. |
| `risk_false_positive_total` | counter | `action_type`, `original_decision`, `root_cause` | False-positive monitoring. |
| `risk_decision_override_total` | counter | `action_type`, `override_type` | Manual override volume. |
| `risk_list_mutations_total` | counter | `list_type`, `action`, `result` | Allow/deny list operations. |
| `risk_rate_limited_total` | counter | `action_type`, `subject_type` | Rate-control pressure. |
| `risk_job_dlq_total` | counter | `job_name` | Worker failure. |
| `risk_raw_pii_rejected_total` | counter | `caller_service` | PII scrubber failures. |
| `risk_signal_data_quality_skipped_total` | counter | `signal_type`, `source`, `reason_code` | Signal skipped due to missing/low-quality upstream data. |
| `risk_override_active` | gauge | `action_type`, `override_type`, `status` | Active override/remediation exposure. |

### SLOs

- `otp_request` evaluation p99 <= 300 ms.
- Other evaluation p99 <= 1000 ms.
- Review queue API p95 <= 700 ms.
- `risk_signal_derive` p95 lag <= 2 minutes from source event.
- Manual review checkout/COD/coupon cases due within 30 minutes.
- False-positive confirmed rate for enforced block/manual-review decisions <= 5 percent over 24 hours after pilot tuning.

### False-Positive Rate Calculation

The production rollout gate and alert use the same formula:

`confirmed_false_positive_rate(action_type, window) = numerator / denominator`

- Numerator: count distinct `risk_decision.id` in the window where the original decision was `manual_review` or `block`, `enforcement_mode = enforcing`, the decision's `action_type` matches the scoped rollout step, and a linked `risk_false_positive_case.status = confirmed` closed within the measurement window or within 7 days of the original decision.
- Denominator: count distinct enforced `risk_decision.id` in the same window and action scope where `decision IN ('manual_review','block')`.
- Duplicate handling: multiple false-positive cases for the same `decision_id` count once; cases marked `duplicate`, `rejected`, or `closed_no_action` do not count in the numerator.
- Shadow handling: shadow-mode decisions are excluded from the production gate and tracked separately as `shadow_confirmed_false_positive_rate` for tuning only.
- Action scope: rates are calculated independently for `coupon_apply`, `cod_eligibility`, `otp_request/auth_login/account_create`, `refund_request/support_sensitive_action`, and `checkout_preview/checkout_confirm/payment_authorize/payment_capture`.
- Minimum sample: if denominator is below 100 decisions in 24 hours, the gate requires manual fraud/support owner review plus 7-business-day shadow evidence; it cannot pass from a zero denominator.

### Alerts

- `risk_evaluation_latency_seconds` p99 above SLO for 10 minutes.
- `risk_job_dlq_total > 0` for any job for 5 minutes.
- `manual_review` or `block` rate exceeds 3x the 7-day same-hour baseline for 15 minutes.
- Confirmed false-positive rate exceeds 5 percent for enforced decisions over 24 hours.
- `risk_raw_pii_rejected_total > 0` in production.
- `risk_signal_data_quality_skipped_total` exceeds 2x 7-day same-hour baseline for any enforced signal source.
- Active consumable overrides older than expected expiry or orphaned by caller cancellation exceed 0 for 10 minutes.
- Open checkout/COD/coupon review cases past due for more than 5 minutes.
- No `risk_signal_recorded_total` for payment/refund/support sources for 60 minutes during business hours while source events exist.
- Rule-set activation occurs outside approved change window without emergency flag.

## Testing Plan

### Unit Tests

- Predicate DSL evaluates each allowed operator and rejects unsupported operators.
- Signal weights and action threshold overrides match this spec.
- Allowlist and denylist short-circuit scope is action-specific.
- Allowlist short-circuit stores `score = 0`, `score_band = low`, and `decision_reason = allowlist`; denylist stores `score = 100`, `score_band = block`, and `decision_reason = denylist`.
- PII scrubber rejects raw phone, email, full IP, OTP, bearer token, card/PAN, UPI handle, and street address examples.
- Rule-set snapshot serialization is stable and hash deterministic.
- Customer message keys never include score, rule key, signal type, or threshold.
- Phone hash tests cover pepper version, rotation rehash, and collision quarantine behavior.
- Manual operator signal schema rejects unsupported `evidence_class`, missing source case, raw notes, and expiry beyond allowed retention.

### Integration Tests

- Postgres RLS denies cross-tenant reads/writes for every risk table.
- Idempotent evaluation replay returns stored decision; same opaque `Idempotency-Key` with a different canonical `request_hash` returns V2-004 409 `idempotency.key_reuse`.
- `risk_signal_derive` consumes normalized PhonePe PG dispute and SMS undelivered events after source signature verification has occurred upstream.
- Redis sliding-window counter increments atomically under concurrent calls and never acts as durable decision storage.
- Rule activation and evaluation race stores one consistent rule-set version.
- Review resolution writes audit, event, optional list entry, and `risk_decision_override` in one transaction.
- False-positive closure creates remediation override/list/audit rows without mutating original decision.
- Override consume, revoke, expiry, and reconciliation are compare-and-swap safe and emit exact events.

### Signal Fixture Tests

| Fixture | Inputs | Expected signal behavior |
|---|---|---|
| `refund_rate_fewer_than_10` | 4 refund requests across 8 delivered eligible orders | No `refund_rate_high`; data-quality counter unchanged because denominator is valid but insufficient. |
| `refund_rate_exact_10` | 5 refund requests across 10 delivered eligible orders | One `refund_rate_high` with denominator 10 and evidence hash over order ids. |
| `rto_excludes_provider_failure` | 10 attempted orders, 3 provider-failure-only outcomes, 3 refused/RTO outcomes | Denominator 7; no ratio signal because fewer than 10 eligible orders after exclusion. |
| `cod_count_branch_fewer_than_10` | 3 COD refusal-on-arrival outcomes in 60 days across 5 COD orders | `cod_refusal_rate_high` fires from count branch. |
| `geoip_unknown_state` | COD checkout with unknown GeoIP state or confidence below approved threshold | No `geo_ip_delivery_state_mismatch`; skipped metric increments. |
| `geoip_boundary_gt_2` | Approved GeoIP source, COD first order, IP state and address state distance 3 | `geo_ip_delivery_state_mismatch` fires only after BD-043-003 closure. |
| `source_event_replay` | Duplicate payment dispute and duplicate SMS delivery events | One signal per source id; duplicate increments dedupe metric. |

### E2E Scenarios

| Fixture | Scenario | Expected result |
|---|---|---|
| `otp_brute` | 7 OTP requests in 8 minutes from same phone | `step_up` or `block` per action override. |
| `coupon_farm` | 4 accounts at same address attempt first-order coupon | `manual_review` for `coupon_apply`. |
| `rto_cod_refusal` | Customer with repeated COD refusal attempts COD again | COD removed or blocked; prepaid allowed only if checkout risk allows. |
| `refund_mill` | Customer with 5 of last 10 orders refunded requests another refund | `manual_review` for `refund_request`. |
| `chargeback_plus_coupon` | Chargeback history plus coupon stack pattern | `block`. |
| `false_positive_cod` | Legit customer blocked for COD, support verifies identity | False-positive confirmed, time-limited allowlist, COD restored. |
| `support_override_abuse` | Support actor attempts high-value refund without fraud capability | 403 and audit denial. |
| `manual_review_resume_account` | Account create enters review, is approved with `allow_once`, caller retries with resume token | Account is created once; duplicate resume returns idempotent result; override is consumed. |
| `manual_review_resume_checkout` | Checkout confirm enters review, customer cancels before approval | Later approval cannot create reservation/payment; resume returns 409 cancelled scope. |
| `manual_review_resume_refund_expired` | Refund review approval override expires before caller retry | Provider refund is not emitted; caller shows support fallback. |
| `override_revoke_rollback` | Active remediation override is revoked during rollback | New resume attempts fail; historical decision and audit remain unchanged. |

### Contract Tests

- OpenAPI schemas for every component named in the Route Schema Registry and canonical examples for every route.
- Stable error codes: `risk_step_up_required`, `risk_cod_step_up_required`, `risk_coupon_step_up_required`, `risk_under_review`, `risk_account_under_review`, `risk_support_under_review`, `risk_action_blocked`, `risk_account_blocked`, `risk_support_action_blocked`, `risk_cod_unavailable`, `risk_coupon_under_review`, `risk_coupon_blocked`, `risk_invalid_context`, `risk_raw_pii_rejected`, `risk_unknown_action`, `idempotency.key_reuse`, `risk_evaluator_unavailable`, `risk_second_approval_required`, `risk_override_not_active`.
- Event schemas for all introduced `risk.*.v1` events with exact payload fields, ordering keys, idempotency keys, privacy class, and consumer compatibility.
- Generated TypeScript clients compile and operator/admin route mocks match API envelopes.

### Permission Tests

Each permissions-matrix row must have:

- Allow test for the named actor and same-tenant object.
- Deny test for missing capability.
- Deny test for wrong tenant.
- Deny test for spoofed object ID.
- Deny test for expired or wrong-action step-up token.
- Deny test for same actor performing second approval.
- Audit assertion for denial and success.
- Dedicated `risk.decision.read_sensitive` tests prove sensitive fields are present only with capability, reason, step-up when required, and approved platform case.
- Dedicated `risk.override.read` and `risk.override.revoke` tests prove resume tokens are never returned on reads and revocation is tenant/object scoped.

### Concurrency Tests

- Duplicate evaluation requests for the same checkout/refund/coupon key.
- Two analysts resolving the same review case.
- Rule activation while 100 evaluations run.
- Denylist expiry during evaluation.
- Source event replay for payment dispute and SMS undelivered.
- Feature flag flips from shadow to enforcing during checkout confirm.
- Override consumption races from two caller retries; exactly one succeeds and the other receives idempotent consumed result or 409 according to idempotency key.

### Migration and Rollback Tests

- Expand-only migration creates tables, enums, indexes, RLS policies, triggers, and seed platform rule set without table locks above approved threshold.
- Backfill of historical chargeback/refund/RTO signals is resumable by tenant and cursor.
- Rollback flag disables enforcement without deleting decisions, review cases, list entries, audit rows, or rule sets.
- Rollback drill revokes or expires active overrides created during the rollback window through `risk_override_reconciliation` without mutating original decisions.
- Cleanup/archive dry run reports counts before deletion/archive.

## Rollout Plan

### Flags

| Flag | Default | Owner | Effect |
|---|---|---|---|
| `risk_engine_enabled` | false | security owner | Enables API and workers. |
| `risk_shadow_mode` | true | security owner | Scores and logs without enforcing caller decisions. |
| `risk_enforce_auth` | false | identity owner | Enforces auth decisions. |
| `risk_enforce_checkout` | false | checkout owner | Enforces checkout preview/confirm decisions. |
| `risk_enforce_payment_refund` | false | payments/support owner | Enforces payment/refund decisions. |
| `risk_enforce_cod` | false | operations owner | Enforces COD eligibility decisions. |
| `risk_enforce_coupon` | false | promotions owner | Enforces coupon decisions. |
| `risk_enforce_support` | false | support owner | Enforces support-sensitive action decisions. |
| `risk_operator_queue_enabled` | false | operations owner | Shows operator review queue. |
| `risk_rule_editor_enabled` | false | security owner | Enables rule draft/activation UI. |

### Release-Cut Build-Start Patch - 2026-06-16

For the first stable release slice, V2-043 build-start scope is deterministic shadow/internal operation only. Engineering may implement schemas, generated clients, `riskService.evaluate()`, immutable decision snapshots, signal derivation contracts, support-safe summaries, dashboards, fixture data, and internal tenant shadow runs, but every `risk_enforce_*` flag must remain false and customer-impacting enforcement must not occur.

QR-specific abuse coverage must be represented as deterministic shadow signals and fixtures for forged, replayed, expired, or suspended campaign scans; bot scans; QR stuffing; merchant gaming of campaign/touch metrics; and competitor replacement of QR materials. QR evidence must use owning-spec normalized campaign, touch, scan, and status references only; raw device IDs, raw attribution payloads, signed URLs, customer-identifying attribution, and merchant-visible per-customer data are forbidden.

BYO-ERP abuse coverage must be represented as deterministic shadow signals and fixtures for forged imports, duplicate uploads, malicious ERP rows, and metric gaming through import/reconciliation flows. BYO evidence must use owning-spec normalized import IDs, reconciliation status, row counts, validation result codes, and content hashes only; raw ERP rows, raw import files, ERP credentials, signed URLs, and customer-identifying merchant data are forbidden.

Any future enforcement for QR or BYO-derived risk requires an explicit support appeal path through V2-042, customer-safe messaging, support-safe summaries, false-positive remediation, and the applicable dependency gates below. This patch does not make production enforcement ready and does not permit enabling any enforcement flag.

### Dependency Gate Checklist

Production enforcement for any `risk_enforce_*` flag requires all applicable dependency gates below to be recorded in the release manifest. If a dependency gate is missing, the API and workers may run in staging/shadow mode only.

| Dependency | Required evidence before enforcement | Blocking scope |
|---|---|---|
| V2-004 API base | OpenAPI generation, auth middleware, RLS tenant context, idempotency, request correlation, and standard error envelope verified for every route in this spec. | All enforcement. |
| V2-011 Notifications | Signed/verified delivery receipt ledger emits normalized terminal status events used by `undelivered_sms`. | `undelivered_sms` signal enforcement. |
| V2-012 PhonePe PG/payments | Verified payment/refund/dispute ledgers expose provider event id, tenant mapping, instrument fingerprint, and provider timestamp without raw payment details. | Payment, refund, chargeback, instrument signals. |
| V2-026 Auth/step-up | Target-bound single-use step-up tokens exist for each protected action and OTP/rate-limit source ledgers expose required normalized fields. | Auth, support, list, rule, override, and review protected actions. |
| V2-030 Admin/team | Capability predicates and two-person approval actors are available for all permissions matrix rows. | Operator/admin enforcement and list/rule/override mutations. |
| V2-038 Post-delivery exceptions | Delivered order, RTO/refusal, refund request/outcome, delivery proof, and eligible-order filters are stable. | Refund, RTO, COD, address-distance signals. |
| V2-039 Promotions/pricing | Coupon apply/confirm ledger exposes coupon hash, first-order eligibility, budget reservation boundary, and no raw coupon code. | Coupon enforcement. |
| V2-042 Support | Ticket mapping, appeal flow, support-sensitive action decision point, and support-safe summaries are live. | False-positive, appeal, support-sensitive enforcement. |
| V2-048 Feature flags | Kill switches can disable each `risk_enforce_*` flag within 60 seconds and flag reads are audited. | All enforcement. |
| V2-050 API versioning | `/v1` route compatibility and generated clients pass contract tests. | All public/operator/admin routes. |
| V2-051 Events | Every `risk.*.v1` schema in this spec is registered with compatibility rules and outbox tests. | Events, dashboards, caller resume events. |
| V2-052 Audit/retention | Retention classes, legal hold, erasure exception, safe audit fields, and immutable audit storage are approved. | Production writes and retention. |
| V2-027 Erasure | Erased-user reference behavior is available for retained fraud prevention rows. | Retention after erasure. |

### Phases

1. Deploy expand-only schema, RLS, immutable triggers, default inactive rule set, and API routes with all enforcement flags false.
2. Enable `risk_engine_enabled` and `risk_shadow_mode` in staging. Run fixture suite, permission tests, event contract tests, PII rejection tests, and dashboards.
3. Enable shadow mode for one internal tenant in production. Compare decisions against support outcomes for at least 7 business days or 1000 evaluations, whichever comes first.
4. Enable enforcement in this order: coupon, COD, auth, refund/support, checkout/payment. Each step requires false-positive rate below 5 percent for 24 hours, denominator/sample gate satisfied, no P0/P1 alert, support/admin workflow staffed, and the relevant `BLOCKED DECISION` entries closed.
5. Keep `risk_rule_editor_enabled` limited to platform fraud admins until two successful rule activations and rollback drills are evidenced.
6. Rollback: turn off the specific `risk_enforce_*` flag within 60 seconds, keep shadow logging enabled, keep queues/lists visible, stop new customer-blocking side effects, run false-positive review for affected decisions, and run `risk_override_reconciliation` for active overrides created during the rollback window.
7. After 30 days of stable enforcement, review rules and remove stale flags only through V2-048 stale-flag process.

## Implementation Notes

- Build `riskService.evaluate()` as a server-side module plus `/v1/risk/evaluations` route. Callers must not reimplement scoring.
- Keep all scoring deterministic and side-effect-free until the decision row and outbox events are committed.
- Use source event ledgers from owning specs; do not parse provider webhooks directly inside this spec unless routed through those ledgers.
- Use one canonical PII scrubber helper for risk evidence and reject unknown evidence keys by schema.
- Never use offset pagination for review queues or list APIs; use cursor pagination with deterministic sort.
- Keep all user-visible strings in localization resources; API returns message keys only.

## BLOCKED DECISION

The deterministic MVP can be implemented from this spec, but production enforcement is blocked until the following decisions are closed. No `risk_enforce_*` flag may be enabled for the affected scope while a related blocked decision remains open.

| ID | Owner | Required decision | Engineering gate |
|---|---|---|---|
| `BD-043-001` COD pilot scope | Operations owner with checkout owner | Name the tenant/outlet cohort, COD customer eligibility policy, prepaid fallback copy, and whether COD review removes only COD or blocks checkout for the pilot. | `risk_enforce_cod` remains false until signoff is attached to rollout evidence and COD E2E tests use the approved cohort/fallback. |
| `BD-043-002` Manual review staffing and escalation | Fraud operations owner with support owner | Approve staffed review hours, after-hours behavior, escalation owner, SLA breach handling, and customer notification ownership for checkout/COD/coupon/refund/support cases. | Any enforcement path that can return `manual_review` remains false until staffing schedule, escalation runbook, and support macros are live. |
| `BD-043-003` GeoIP source and false-positive threshold | Security owner with privacy owner and checkout owner | Approve the GeoIP source, confidence threshold, Indian state-boundary normalization table, VPN/proxy handling, and acceptable false-positive rate for `geo_ip_delivery_state_mismatch`. | `geo_ip_delivery_state_mismatch` weight must be `0` or shadow-only in enforcing rule sets until approval and fixture evidence exist. |
| `BD-043-004` Fraud retention and erasure exception | Privacy/compliance owner with V2-052/V2-027 owners | Approve fraud-specific retention classes, legal-hold behavior, erased-user pseudonymous reference format, and export/erasure exclusions for `risk_decision`, signals, overrides, lists, and cases. | Production writes may run only in shadow/internal tenants until retention approval is in the release manifest; archive/cleanup jobs must run dry-run only. |

## Acceptance Criteria

- [ ] All data tables, indexes, RLS policies, immutable triggers, and seed rule sets are implemented.
- [ ] `risk_decision_override` is implemented with states, constraints, APIs, events, retention, idempotency, caller resume, revoke, expiry, rollback, and reconciliation behavior.
- [ ] All APIs above are implemented with exact OpenAPI component schemas, canonical route examples, generated clients, stable errors, idempotency, and permission tests.
- [ ] All `risk.*.v1` event payload schemas are registered with producer, consumer, ordering key, idempotency key, privacy class, compatibility tests, and payload-level contract tests.
- [ ] All decision points call `riskService.evaluate()` and enforce decisions only when their `risk_enforce_*` flag is enabled.
- [ ] Every decision stores immutable rule and signal snapshots.
- [ ] Every signal type has deterministic source-of-truth mapping, timestamp, dedupe, aggregation, edge-case fallback, and fixture coverage.
- [ ] Deterministic rule fixtures pass with expected decisions.
- [ ] Raw PII rejection tests pass at API and database write boundaries.
- [ ] Manual review, second approval, list mutation, false-positive, and override workflows emit audit and events.
- [ ] `risk.decision.read_sensitive`, `risk.override.read`, and `risk.override.revoke` permissions pass allow/deny, wrong-tenant, missing-step-up, same-actor, and audit tests.
- [ ] False-positive rate dashboards use the numerator/denominator and duplicate/shadow/enforced rules in this spec.
- [ ] Dependency gate checklist and all applicable `BLOCKED DECISION` entries are closed before any production enforcement flag is enabled.
- [ ] Dashboards and alerts exist before enforcement.
- [ ] Shadow-mode comparison and false-positive rollback drill are completed before production enforcement.
- [ ] ML/model scoring remains disabled and `model_snapshot` stays null in MVP.

## Definition of Done

V2-043 implementation is done when deterministic risk scoring, manual review, list controls, decision overrides, false-positive handling, privacy retention, APIs, jobs, events, permissions, observability, tests, and rollout gates are implemented exactly as this contract states. Production enforcement is done only after all `BLOCKED DECISION` rows are closed and the staged rollout gates complete without unresolved P0/P1 alerts.
