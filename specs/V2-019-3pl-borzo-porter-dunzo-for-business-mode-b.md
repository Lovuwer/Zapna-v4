spec_id: V2-019
title: 3PL Provider Integration Contract - Mode B
contract_status: Ready for disabled-foundation implementation only - blocked for production/live provider enablement
production_enablement_status: Gated
source_v2_spec: specs_v2/V2-019-3pl-borzo-porter-dunzo-for-business-mode-b.md
worker_source: blocked_unblock_work/V2-019
generated_at: 2026-06-13

---
spec_id: V2-019
title: 3PL Provider Integration Contract - Mode B
contract_status: Ready for disabled-foundation implementation only - blocked for production/live provider enablement
production_enablement_status: Deferred/Gated - no live 3PL traffic until provider contracts, credentials, city/SLA/commercial terms, privacy/security approvals, and support runbooks pass
pilot_boundary_status: Deferred/not pilot boundary; first-party riders remain default
readiness_model: contract_status plus production_enablement_status
mvp_classification: Deferred/not pilot boundary
source_spec: specs_v2/V2-019-3pl-borzo-porter-dunzo-for-business-mode-b.md
source_hardening_dir: spec_hardening_work/V2-019
resolved_at: 2026-06-13
owners:
  integrations: provider adapters, provider certification, webhooks, credentials
  operations: delivery model, city coverage, support windows, fallback policy
  finance: quote caps, cancellation fees, provider invoice variance, COD prohibition
  security_privacy: webhook proof, PII minimization, tracking URL handling, retention
  support: incident runbooks, provider escalation, customer exception handling
upstream_contracts:
  - V2-003
  - V2-004
  - V2-012
  - V2-014
  - V2-015
  - V2-028
  - V2-038
  - V2-048
  - V2-049
  - V2-050
  - V2-051
  - V2-052
feature_flags:
  - third_party_delivery.global_enabled
  - third_party_delivery.fake_provider.enabled
  - third_party_delivery.shadow_quote.enabled
  - third_party_delivery.live_booking.enabled
  - third_party_delivery.provider.borzo.sandbox_enabled
  - third_party_delivery.provider.borzo.production_enabled
  - third_party_delivery.provider.porter.sandbox_enabled
  - third_party_delivery.provider.porter.production_enabled
  - third_party_delivery.provider.dunzo.retired
---

# V2-019: 3PL Provider Integration Contract - Mode B

## Status

Contract status: Ready for disabled-foundation implementation only. This spec is not production-ready and does not authorize live provider quote, booking, webhook, tracking, support, or customer-visible 3PL behavior.

Production enablement status: Deferred/Gated - no live 3PL traffic until provider contracts, credentials, city/SLA/commercial terms, privacy/security approvals, and support runbooks pass.

Pilot boundary status: Deferred/not pilot boundary. First-party riders remain the default delivery model.

Implementation scope is limited to provider-independent adapters, fake providers, webhook verification stubs, disabled configuration, exact schemas, OpenAPI, state machines, redaction, observability, support/admin tooling, and tests. Implementation must not enable live quote, booking, provider webhooks, tenant rollout, Dunzo, COD, or cancellation-fee refund deductions.

The shared readiness contract remains a broader no-go for production launch. V2-019 can only be treated as a bounded disabled-foundation workstream after the foundation acceptance criteria in this file pass; production enablement requires the separate production gate below.

## Phase Boundary

| Phase | Scope | Status | Exit Gate |
|---|---|---|---|
| F0 disabled foundation | Adapter ports, fake providers, schemas, OpenAPI, state machines, support/admin controls, observability, tests, and default-off flags. No real provider credentials or customer PII. | In scope for this implementation contract. | Foundation acceptance criteria pass with all live flags false in every environment. |
| F1 sandbox certification | Provider sandbox credentials, synthetic-only sandbox fixtures, provider evidence records, webhook proof validation, and certification tests. No customer PII and no customer-visible route. | Gated by provider sandbox evidence. | Integrations, Security/Privacy, and Support approve sandbox artifact; provider remains below `production_certified`. |
| F2 production provider gate | Live quotes, live booking, live provider webhooks, customer tracking, customer disclosure, support staffing, cost budgets, and tenant/outlet enablement. | Out of scope and blocked for this spec version. | All BLOCKED DECISION items are closed, upstream dependencies are accepted, and a `3pl_provider_launch_gate_v1` artifact is approved. |
| F3 expansion | Additional cities, providers, service levels, broader tenant rollout, or customer-facing default delivery selection. | Out of scope. | New rollout artifact and post-launch review evidence. |

Production rollout steps in this document are gate requirements, not implementation authorization. If a phase references live provider behavior, it is a required artifact for a future production gate.

## Source of Truth and State Ownership

| Domain | Source of Truth | Write Path | Read Path | Audit and Rollback |
|---|---|---|---|---|
| Order and delivery attempt lifecycle | V2-003 canonical order/delivery-attempt state. | V2-019 writes only normalized delivery facts through approved V2-003 transitions. | Operator, customer, support, and worker reads consume Zapna canonical state, not provider dashboards. | Every mutation emits immutable audit with actor/service, trace, previous state, next state, reason, and provider evidence hash; rollback disables new 3PL writes while preserving read paths. |
| Provider assignment and provider event ledger | `3pl_assignment`, `3pl_command`, and append-only `3pl_provider_event`. | Command workers persist local command before provider egress; webhook workers append before applying state. | Support/admin surfaces read redacted ledger rows and safe hashes. | Provider events are never deleted during rollback; correction uses replay/reconcile audit. |
| Provider certification | `third_party_delivery_provider` plus certification evidence records. | Integrations admin with step-up and evidence refs. | Eligibility checks and admin dashboards read the canonical provider status enum. | Suspension sets provider unavailable for new quote/book within 2 minutes and preserves in-flight poll/webhook/reconcile. |
| Feature flags | V2-048 flag registry and per-environment release manifest. Runtime caches are not source of truth. | Release owner changes flags through V2-048 with approval and reason. | Workers evaluate registry-backed flags at platform, tenant, outlet, provider, and live-booking levels. | Rollback toggles quote/book flags false and validates no new egress. |
| Cost and invoice facts | V2-049 reservations and reconciliation records; provider invoice is evidence, not truth by itself. | Quote/book requires accepted V2-049 reservation before live egress. | Finance dashboards read reservation, provider quote, actual invoice, and variance facts. | Over-cap or variance failures block new egress and create reconciliation mismatch. |
| Refund and cancellation-fee customer effects | V2-012 and V2-038. | V2-019 records provider fee facts only. | Customer/operator refund views consume owning money/order specs. | V2-019 rollback never mutates customer refund totals. |
| PII, raw payload retention, and support access | V2-052 retention/audit policy plus V2-019 provider allowlists. | Provider egress sends only allowlisted fields after gate checks. | Support access is case-bound, redacted by default, and break-glass for raw payload. | Retention workers delete/anonymize raw refs while preserving safe audit hashes. |
| Analytics and dashboards | V2-051 event schemas plus Integrations-owned metric definitions. | Producers emit versioned events listed in this spec. | Release, support, finance, and operations dashboards consume registered events/metrics only. | Schema rollback follows V2-051 compatibility rules; dashboards must tolerate optional fields. |

## BLOCKED DECISIONS

These decisions block F2 production provider enablement. They do not block F0 disabled-foundation implementation if all F0 acceptance criteria pass.

| ID | Owner | Required Decision | Engineering Gate |
|---|---|---|---|
| V2-019-BD-001 | Integrations, Legal, Finance | Signed provider contract, executable API/auth/webhook docs, production credentials path, city/service coverage, SLA, rate card, cancellation-fee schedule, insurance/liability terms, and account mapping for each live provider. | Provider status cannot become `production_certified`; no live quote/book/webhook egress. |
| V2-019-BD-002 | Operations and Support | Production support owner, staffed support window, provider escalation contacts, incident severity routing, customer support copy, and fallback/RTO operating model. | Tenant/outlet live enablement remains denied. |
| V2-019-BD-003 | Security/Privacy, DPO, Legal | Provider-specific DPA/privacy approval, approved customer disclosure copy, PII allowlist approval, retention class, and tracking URL proxy/direct-exposure decision. | No customer PII egress, no direct provider tracking exposure, and no customer-visible 3PL route. |
| V2-019-BD-004 | Finance and Operations | Production numeric quote caps per city/service/outlet, override authority, invoice variance thresholds if different from defaults, and V2-049 budget/reservation approval. | V2-049 reservation must fail closed and block live provider egress. |
| V2-019-BD-005 | Integrations and Security | Provider-specific webhook proof algorithm, canonicalization, header mapping, timestamp tolerance if stricter than default, nonce/event-id retention, rotation process, and stale signed request behavior. | Provider cannot leave `sandbox_candidate` unless proof is documented and tested. |
| V2-019-BD-006 | Architecture owners for V2-003, V2-004, V2-012, V2-014, V2-015, V2-028, V2-038, V2-048, V2-049, V2-050, V2-051, V2-052 | Acceptance of upstream state, API, money, serviceability, fallback, delivery-promise, failed-delivery, flag, cost, versioning, event, audit, and retention contracts. | No live order mutation, customer promise, refund effect, or production event emission. |

## Owner

Integrations owns provider adapters, provider certification, command dispatch, provider event ledger, and provider credentials. Operations owns delivery model, city/service coverage, support window, and fallback policy. Finance owns quote caps, overrun policy, provider invoice variance, cancellation-fee treatment, and COD prohibition. Security/Privacy owns webhook proof, PII minimization, tracking URL handling, secret storage, and retention. Support owns in-flight incident runbooks and provider escalation.

## Summary

V2-019 defines optional third-party logistics for storefront delivery. It separates a buildable, disabled, provider-independent foundation from live provider production enablement.

The buildable foundation includes one adapter contract for quote, book, cancel, poll status, and verify webhook; fake providers; provider certification state; disabled-by-default flags; command and event ledgers; delivery state mapping; PII minimization; provider secret refs; cost guard hooks; tests; observability; and rollback behavior.

Live provider traffic remains blocked. Borzo is a sandbox candidate only. Porter is contract-doc gated. Dunzo is retired by default.

## Problem

The previous single status made V2-019 look fully deferred even though useful implementation can be done safely with no provider traffic. At the same time, naming providers must not imply production readiness. Live 3PL affects delivery promises, customer PII, provider cost, refunds, support, RTO, cancellation fees, and terminal order state. Those risks need fail-closed contracts and provider-specific gates.

## Goals

- Keep first-party riders as the default delivery path.
- Keep all 3PL flags disabled by default at platform, tenant, outlet, and provider levels.
- Define provider-independent quote, book, cancel, poll, webhook, replay, and reconciliation contracts.
- Support fake providers and webhook verification stubs for deterministic tests without production credentials.
- Require server-owned tenant mapping for webhooks.
- Prevent out-of-order provider events from corrupting canonical delivery state.
- Route refunds, cancellation-fee pass-through, and overrun decisions through owning money/order specs.
- Minimize PII shared with providers and protect tracking URLs as secrets.
- Record provider-specific gates for Borzo, Porter, and Dunzo.
- Define rollout and rollback that preserve in-flight audit and reconciliation.

## Non-Goals

- Enabling live 3PL provider traffic.
- Making 3PL part of pilot readiness.
- Building provider rider apps, provider rider payout, provider gratuity, or provider identity management.
- Implementing Dunzo without a new active commercial/API contract.
- Implementing ONDC logistics; V2-031 owns that if revived.
- Using provider dashboards as Zapna source of truth.
- Enabling 3PL COD.
- Silently absorbing provider over-cap quotes or passing provider cancellation fees to customers.

## Users and Personas

- Customer: sees partner-delivery status only when server state has an active eligible 3PL quote or assignment.
- Store operator/dispatcher: sees eligibility, quote age, provider state, fallback/cancel actions, support link, and exception timelines.
- First-party rider: receives only normal V2-015 fallback assignments and never receives provider assignments.
- Support agent: views redacted provider event history through case-bound access and requests safe replay/reconciliation.
- Platform integrations admin: certifies providers, rotates credentials, controls provider status, and manages global kill switches.
- System worker: sends quotes/bookings/cancels, receives and verifies webhooks, polls status, reconciles state, and emits normalized events.
- 3PL provider: receives minimum required delivery data and sends signed/provable status events.

## Assumptions

- OQ-012 defaults pilot delivery to first-party riders only.
- `third_party_delivery.global_enabled=false` in all environments unless explicit rollout evidence changes it.
- Clients do not call providers directly.
- Provider quotes are advisory until persisted and bound to server checkout/order state.
- Default booking timing is after order acceptance and pack-ready/ready-for-handoff state.
- Provider tracking URLs may contain bearer access or PII.
- Every provider environment has separate sandbox/test and production credentials.
- Every command and event is idempotent and replay-safe.

## Dependencies

| Spec | Relationship | Required Before |
|---|---|---|
| V2-003 | Canonical order and delivery-attempt state. | Any live order mutation. |
| V2-004 | API envelope, idempotency, RLS, webhook receipt baseline, stable errors, OpenAPI. | API implementation. |
| V2-012 | Payment/refund ledgers and provider money facts. | Any refund/cancel-fee customer effect. |
| V2-014 | Serviceability, geocoding, ETA inputs, location privacy. | Quote eligibility and dispatch. |
| V2-015 | First-party rider fallback assignments. | Real fallback assignment creation. |
| V2-028 | Delivery promise, dispatch timing, express/scheduled rules. | Customer-visible 3PL quote/promise. |
| V2-038 | Failed delivery, RTO, refund/restock, support outcomes. | Provider failure production handling. |
| V2-048 | Feature flags and kill switches. | Any rollout. |
| V2-049 | Provider cost reservations and reconciliation. | Any live provider egress. |
| V2-050 | API versioning and generated clients. | Public/operator client stability. |
| V2-051 | Event schema registry. | Production event emission. |
| V2-052 | Audit, retention, PII classes. | Production PII/provider payload storage. |

## User Journeys

1. Generic implementation: engineer builds adapters, fakes, schemas, OpenAPI, redaction, webhook receipt, and tests with all live flags disabled.
2. Provider certification: integrations admin registers a provider, uploads contract evidence, configures sandbox credentials, runs fixtures, verifies webhook proof, and keeps provider out of production until approval.
3. Tenant enablement: owner requests Mode B/hybrid; system denies unless global, tenant, outlet, provider, cost, support, and delivery-model gates pass.
4. Quote preview: checkout asks for a 3PL quote only when flags and eligibility pass. Fake provider can return deterministic fixtures. Live providers require production gates.
5. Pack-ready booking: system persists command before provider call and uses the shared V2-004 idempotency record keyed by the opaque `Idempotency-Key` header.
6. Webhook receipt: global endpoint verifies raw body proof, dedupes, resolves tenant from server-owned mappings, and applies only legal transitions.
7. Provider failure: system blocks double-active assignment and either tries approved first-party fallback or opens operator/support action.
8. Cancellation: provider cancel fee is recorded but customer refund stays owned by V2-012/V2-038.
9. Rollback: kill switches stop new quote/book while preserving webhook receipt, polling, audit, support, and reconciliation for in-flight assignments.

## Functional Requirements

### Provider Eligibility

- FR-001: 3PL is disabled by default at platform, tenant, outlet, provider, and live-booking levels.
- FR-002: Production provider use requires `third_party_delivery_provider.status=production_certified`.
- FR-003: Provider certification requires signed terms, coverage, rate/cancel fee schedule, support SLA, insurance/liability terms, privacy/DPA approval, sandbox credentials, production credential path, webhook/auth docs, and fixtures.
- FR-004: Borzo may be `sandbox_candidate`; production is gated by Zapna account approval and callback secret evidence.
- FR-005: Porter remains `awaiting_contract_docs` until Zapna receives executable API, auth, webhook signature, rate-limit, account mapping, and sandbox/certification docs.
- FR-006: Dunzo remains `retired_provider`; production adapter code is absent or returns `3pl.provider_retired`.
- FR-007: Provider capability flags cover `quote`, `book`, `cancel`, `status_poll`, `webhook`, `pickup_eta`, `tracking_url`, `pod`, `rto`, and `cod`; unsupported capabilities fail closed.
- FR-008: Live calls require V2-049 reserve success before outbound egress.

Canonical provider status enum:

| Status | Meaning | Allowed Next Status |
|---|---|---|
| `draft` | Provider record exists for disabled foundation only. No credentials and no egress. | `commercial_review`, `retired_provider` |
| `commercial_review` | Business/legal/finance review started; executable docs or terms are not complete. | `awaiting_contract_docs`, `sandbox_candidate`, `retired_provider` |
| `awaiting_contract_docs` | Zapna lacks executable API/auth/webhook/rate-limit/account-mapping docs. | `sandbox_candidate`, `retired_provider` |
| `sandbox_candidate` | Sandbox is commercially plausible but not proven. Synthetic-only fixtures allowed after credentials are stored as secret refs. | `sandbox_enabled`, `suspended`, `retired_provider` |
| `sandbox_enabled` | Sandbox credentials and synthetic fixtures are available. No customer PII. | `certification_testing`, `suspended`, `retired_provider` |
| `certification_testing` | Certification suite is running against sandbox or approved pre-production endpoint. | `production_certified`, `suspended`, `retired_provider` |
| `production_certified` | All production evidence, approvals, support, privacy, security, cost, and upstream gates are current. | `suspended`, `retired_provider` |
| `suspended` | Provider is blocked for new quote/book because evidence expired, incident occurred, contract changed, webhook proof changed, cost changed, or support/privacy gate failed. | `certification_testing`, `retired_provider` |
| `retired_provider` | Provider cannot be used. Code may return a stable retired error only. | none |

Provider status transition rules:

- Only platform integrations admins with `3pl.provider.certify` and fresh step-up can change provider status.
- Every status change requires `reason_code`, `evidence_ids`, `previous_status`, `new_status`, `approved_by`, `approved_at`, and immutable audit.
- `production_certified` expires at the earliest `expires_at` across contract, rate card, cancel-fee schedule, support SLA, webhook proof, DPA/privacy approval, security review, and certification report. If an artifact omits expiry, the maximum validity is 90 days.
- Any provider webhook signature/header/canonicalization change, cancellation-fee schedule change, rate-card change, DPA change, credential compromise, P1/P0 incident, or invoice variance threshold breach sets the provider to `suspended` until recertified.
- Borzo can be no higher than `sandbox_candidate` until V2-019-BD-001, V2-019-BD-003, V2-019-BD-004, and V2-019-BD-005 close for Borzo production.
- Porter can be no higher than `awaiting_contract_docs` until Zapna-specific executable docs and webhook proof evidence exist.
- Dunzo must remain `retired_provider` unless a new active commercial/API successor contract is approved in a future spec.

Certification evidence model:

`3pl_provider_certification_evidence_v1` contains `evidence_id`, `provider_key`, `environment`, `artifact_type`, `artifact_uri`, `artifact_sha256`, `owner_team`, `approved_by_user_id`, `approved_at`, `expires_at`, `status_bound`, `privacy_class`, `secret_ref_only`, and `notes`. `artifact_type` is one of `signed_terms`, `api_docs`, `auth_docs`, `webhook_docs`, `rate_card`, `cancel_fee_schedule`, `support_sla`, `escalation_matrix`, `insurance_liability`, `dpa_privacy_approval`, `security_review`, `credential_path`, `city_coverage`, `fixture_pack`, `certification_report`, `v2_049_budget`, `rollout_drill`.

### Cost Guard and Fallback

- FR-008A: Live quote/book egress requires a V2-049 reservation with `reservation_status=accepted`, `currency=INR`, `max_quote_amount_paise` present, and `reservation_expires_at` after the provider quote expiry.
- FR-008B: Default live `max_quote_amount_paise` is `0`; therefore live provider egress is denied until Finance supplies an approved numeric cap in the production gate artifact.
- FR-008C: Sandbox/fake fixtures use deterministic caps of `10000` paise for accepted fixture quotes and `10001` paise for over-cap fixture quotes so cost guard tests can prove denial before egress.
- FR-008D: Production invoice variance defaults are warning at greater than `2500` paise or `200` basis points over reserved quote, and blocking reconciliation at greater than `10000` paise or `500` basis points over reserved quote, unless Finance approves stricter values in V2-019-BD-004.
- FR-008E: Cost override requires Finance approver, Operations approver, fresh step-up, reason code, single assignment scope, expiry within 24 hours, and immutable audit. Override cannot mutate customer delivery fee, refund, or cancellation-fee treatment.
- FR-008F: Quote timeout is 5 seconds with one retry for fake/sandbox; live timeout must be provider-specific in the gate artifact and cannot exceed 10 seconds without Operations approval.
- FR-008G: Booking response loss retries with the same opaque `Idempotency-Key` header and identical server `request_hash` twice, then status poll/reconcile. No second active assignment may be created until the first command is isolated as terminal, failed, or explicitly support-resolved.
- FR-008H: Provider `no_rider`, capacity shortage, outage, or over-cap quote first attempts V2-015 first-party fallback only if capacity check succeeds; otherwise it creates `requires_operator_action` within 5 minutes and a support case if unresolved after 15 minutes.
- FR-008I: Stale active assignment beyond provider SLA plus 10 minutes creates P1 support escalation, blocks new provider work for the assignment, and requires poll, provider escalation, or first-party fallback after provider isolation.

### Adapter Contract

- FR-009: `ThirdPartyDeliveryProviderAdapter.quote(request)` returns a normalized quote or stable provider error.
- FR-010: `book(request)` returns normalized assignment refs and provider state or stable provider error.
- FR-011: `cancel(request)` records provider cancellation result and fee facts without refund mutation.
- FR-012: `pollStatus(request)` returns normalized status evidence and raw provider status.
- FR-013: `verifyWebhook(raw_body, headers, provider_account_ref)` returns verified event metadata or fail-closed rejection.
- FR-014: Fake adapters implement success, timeout, no-rider, duplicate, invalid signature, out-of-order, malformed payload, cancel fee, and outage fixtures.

Adapter DTOs are versioned and exact. Unknown fields from providers are stored only in raw payload refs and are not forwarded to clients.

`3pl_quote_request_v1`:

| Field | Type | Required | Notes |
|---|---|---|---|
| `request_id` | string UUID | yes | Traceable Zapna request id. |
| `tenant_id` | string UUID | yes | Resolved server-side. |
| `outlet_id` | string UUID | yes | Resolved server-side. |
| `checkout_intent_id` | string UUID or null | conditional | Required for preview quote before order. |
| `order_id` | string UUID or null | conditional | Required for post-order requote. |
| `delivery_attempt_id` | string UUID or null | conditional | Required after order creation. |
| `provider_key` | enum | yes | `fake`, `borzo`, `porter`, or `dunzo`. |
| `service_level` | enum | yes | `standard`, `express`, or `scheduled`; production use blocked until V2-028 accepts service-level rules. |
| `pickup` | object | yes | `geocode_ref`, `lat_e6`, `lng_e6`, `address_token`; no raw address unless provider requires it for quote and privacy gate approves. |
| `dropoff` | object | yes | `geocode_ref`, `lat_e6`, `lng_e6`, `address_token`; no phone in quote. |
| `package` | object | yes | `piece_count`, `weight_grams`, `dimensions_cm`, `declared_value_paise`, `restricted_item_flag`. |
| `delivery_window` | object | yes | `starts_at`, `ends_at`, timezone UTC. |
| `pricing_revision` | string | yes | Included in the server `request_hash`; not used to derive the opaque header key. |
| `cost_context` | object | yes | `reservation_intent_id`, `max_quote_amount_paise`, `currency`. |

`3pl_quote_response_v1` contains `quote_id`, `provider_key`, `provider_quote_ref_hash`, `amount_paise`, `currency`, `expires_at`, `pickup_eta_seconds`, `dropoff_eta_seconds`, `service_level`, `payload_sha256`, `cost_guard_result`, `provider_state`, and optional `stable_error`.

`3pl_book_request_v1` contains `request_id`, `tenant_id`, `outlet_id`, `order_id`, `delivery_attempt_id`, `quote_id`, `provider_key`, `pickup_address_token`, `dropoff_address_token`, `contact_relay_ref`, `otp_ref`, `package`, `instructions_token`, `cost_reservation_ref`, and `expected_assignment_version`. Raw phone, full address, and instructions are dereferenced only inside the provider egress boundary after privacy checks. Booking idempotency is the shared V2-004 record keyed by the HTTP `Idempotency-Key` header, not a body field.

`3pl_book_response_v1` contains `assignment_id`, `provider_assignment_ref_hash`, `provider_order_ref_hash`, `canonical_state`, `provider_state`, `tracking_url_secret_ref`, `pickup_eta_seconds`, `dropoff_eta_seconds`, `payload_sha256`, and optional `stable_error`.

`3pl_cancel_request_v1` contains `request_id`, `tenant_id`, `assignment_id`, `order_id`, `delivery_attempt_id`, `provider_key`, `cancel_reason_code`, `requested_by_actor_type`, and `expected_assignment_version`. Cancel idempotency is the shared V2-004 record keyed by the HTTP `Idempotency-Key` header, not a body field.

`3pl_cancel_response_v1` contains `assignment_id`, `provider_cancel_ref_hash`, `canonical_state`, `provider_state`, `cancel_fee_amount_paise`, `currency`, `fee_evidence_hash`, `payload_sha256`, and optional `stable_error`. It never contains customer refund amounts.

`3pl_poll_status_request_v1` contains `request_id`, `tenant_id`, `assignment_id`, `provider_key`, `provider_assignment_ref_hash`, `poll_reason`, and `expected_assignment_version`.

`3pl_poll_status_response_v1` contains `assignment_id`, `provider_state`, `canonical_state`, `state_evidence_hash`, `pod_ref_hash`, `occurred_at`, `payload_sha256`, and optional `stable_error`.

`3pl_stable_error_v1` contains `code`, `message_key`, `retryable`, `retry_after_seconds`, `provider_http_status`, `provider_error_ref_hash`, `safe_detail`, `trace_id`, and `privacy_class`. Valid codes are `3pl.disabled`, `3pl.provider_not_certified`, `3pl.provider_retired`, `3pl.capability_unsupported`, `3pl.cost_cap_blocked`, `3pl.quote_expired`, `3pl.assignment_not_ready`, `3pl.provider_timeout`, `3pl.provider_unavailable`, `3pl.webhook_invalid_signature`, `3pl.webhook_stale_signature`, `3pl.webhook_replay`, `3pl.webhook_duplicate_conflict`, `3pl.illegal_state_transition`, `3pl.cancel_pending`, and `idempotency.key_reuse`.

### Quote

- FR-015: Quote can be requested only after serviceability, delivery window, package, and address checks pass.
- FR-016: Quote creation requires an opaque HTTP `Idempotency-Key` header and uses shared V2-004 scope `3pl.quote.create`; the server `request_hash` covers checkout/order refs, provider, delivery attempt, pricing revision, cost context, package, pickup/dropoff refs, and schema version. The header key must not be derived from checkout, order, provider, or pricing identities.
- FR-017: Quote egress sends the minimum provider-required fields. Exact address and phone are excluded when the provider can quote without them.
- FR-018: Stored quotes include provider, provider quote ref, amount paise, currency, expiry, service level, pickup/dropoff estimate, payload hash, status, and cost-guard result.
- FR-019: Over-cap quotes default to `reject_over_cap_and_try_first_party`.
- FR-020: Checkout confirm rejects stale quote with `3pl.quote_expired`.

### Assignment and Booking

- FR-021: Booking requires an order with a valid delivery attempt, accepted fulfillment state, and `packed` or `ready_for_handoff`, unless V2-028 accepts a pre-book exception.
- FR-022: Assignment booking requires an opaque HTTP `Idempotency-Key` header and uses shared V2-004 scope `3pl.assignment.book`; provider command rows store only `idempotency_record_scope` and `idempotency_record_ref_hash`.
- FR-023: Booking command persists before provider call and transitions through `pending_dispatch`, `provider_call_started`, `provider_call_succeeded`, `provider_call_failed_retryable`, or `provider_call_failed_terminal`.
- FR-024: Provider booking discloses only minimum package, pickup, dropoff, contact, OTP, and instructions data required by contract.
- FR-025: Booking success creates `3pl_assignment` linked to canonical delivery attempt and order.
- FR-026: Booking failure triggers approved fallback, operator action, or V2-038 path. It does not roll back payment locally.

### Cancellation

- FR-027: Cancel is allowed only from non-terminal provider states.
- FR-028: Assignment cancel requires an opaque HTTP `Idempotency-Key` header and uses shared V2-004 scope `3pl.assignment.cancel`; cancel reason participates in server `request_hash`, not header-key derivation.
- FR-029: Customer/order cancellation calls provider cancel when active assignment exists, but refund amount is owned by V2-012/V2-038.
- FR-030: Provider cancellation fee is recorded with source, fee ref, proof payload hash, and no customer refund deduction unless later approved.
- FR-031: Retryable cancel failure creates `provider_cancel_pending` and blocks new assignment until reconciled or support approves a new attempt.

### Webhooks and Polling

- FR-032: Provider webhooks use `POST /v1/webhooks/3pl/{provider}`.
- FR-033: Webhook receipt verifies raw body proof before JSON parsing or business-field trust.
- FR-034: Tenant context is resolved only from server-owned account, quote, assignment, order, or delivery-attempt mappings.
- FR-035: Webhook dedupe key is `(provider, provider_account_ref, provider_event_id)` or `(provider, provider_account_ref, raw_body_sha256)` when no event id exists.
- FR-036: Duplicate verified webhooks return 200 and do not re-run side effects.
- FR-037: Invalid signatures return 401 and do not parse business fields.
- FR-038: Status polling is required for providers without reliable webhooks and as reconciliation fallback.
- FR-039: State apply locks the assignment row and prevents out-of-order regression.
- FR-040: Fake/sandbox webhooks use HMAC-SHA256 with key id over the canonical string `v1:{unix_timestamp_seconds}:{nonce}:{lowercase_hex_sha256(raw_body_bytes)}`.
- FR-041: Live provider webhook proof must map provider-specific headers to `3pl_webhook_proof_v1`; if the provider cannot supply equivalent proof, provider status cannot exceed `sandbox_candidate`.
- FR-042: `3pl_webhook_proof_v1` contains `provider_key`, `provider_account_ref_hash`, `algorithm`, `key_id`, `signature`, `timestamp_seconds`, `nonce`, `provider_event_id_hash`, `raw_body_sha256`, and `received_at`.
- FR-043: Default timestamp tolerance is +/- 300 seconds. Stale signed requests return 401 with `3pl.webhook_stale_signature`, do not parse JSON, and record only safe audit hashes.
- FR-044: Nonce replay cache stores `(provider_key, provider_account_ref_hash, key_id, nonce)` for 24 hours. Provider event-id/raw-body dedupe stores safe hashes for 400 days or the V2-052 retention class, whichever is stricter.
- FR-045: Same provider event id with identical raw hash returns 200 duplicate/no-op. Same provider event id with different raw hash records `processing_result=duplicate_hash_mismatch`, emits `3pl.webhook.duplicate_conflict.v1`, enters DLQ, returns 202, and applies no side effects.
- FR-046: Secret rotation supports current and previous key ids for at most 24 hours. A webhook signed by an unknown or retired key id returns 401 and emits a security metric.

## Non-Functional Requirements

- Live provider egress must be globally disableable within 2 minutes.
- Webhook receipt must handle duplicate events and provider retries without duplicate side effects.
- Provider command workers must be idempotent under retry, crash, and response-loss paths.
- Metrics must avoid high-cardinality tenant/customer labels.
- No live provider tests may require production secrets in CI.
- Provider secrets must never appear in source, public config, logs, traces, analytics, or screenshots.

## Domain Invariants

- First-party delivery remains available independently of 3PL.
- A delivery attempt has at most one active provider assignment.
- Provider events never trust tenant IDs from headers or payloads.
- Unverified provider events never mutate tenant/order state.
- Terminal provider states cannot regress to in-transit states without support correction evidence.
- V2-019 never computes customer refunds locally.
- 3PL COD is disabled.
- Dunzo remains retired until a new active provider contract exists.

## Data Model

| Entity | Required Fields | Key Constraints |
|---|---|---|
| `third_party_delivery_provider` | provider id, key, display name, status, capabilities, country/city coverage refs, support refs, version | `provider_key` unique; production requires certification evidence. |
| `third_party_delivery_provider_environment` | provider id, environment, base URL, credential secret refs, webhook secret refs, callback URLs, status | Sandbox and production separated. |
| `3pl_provider_certification_evidence` | evidence id, provider, environment, artifact type, artifact URI/hash, owner, approver, approved/expiry timestamps, privacy class | Required for every status promotion after `draft`; secret values are never stored. |
| `third_party_delivery_tenant_config` | tenant id, outlet id, mode, enabled providers, fallback policy, quote age, support window, version | Defaults disabled; outlet-scoped enablement. |
| `3pl_quote` | quote id, tenant, outlet, checkout/order refs, provider, provider quote ref, amount paise, expiry, payload hash, status, `idempotency_record_scope`, `idempotency_record_ref_hash` | No raw-key uniqueness; quote replay/conflict authority is the shared V2-004 `idempotency_record`. |
| `3pl_command` | command id, command type, `idempotency_record_scope`, `idempotency_record_ref_hash`, provider, assignment/quote refs, state, payload hash, cost reservation ref | Persisted before provider egress; idempotency reference fields are non-authoritative support metadata. |
| `3pl_assignment` | assignment id, tenant, order, delivery attempt, provider, provider refs, canonical state, provider state, version | One active assignment per delivery attempt. |
| `3pl_provider_event` | event id, provider, account ref hash, raw body hash, provider event id hash, verified status, mapping status, processing result | Append-only; raw payload ref retention per V2-052. |
| `3pl_reconciliation_record` | assignment id, provider status, order state, refund/cost refs, mismatch type, resolution status | Scheduled and support-triggered. |
| `3pl_provider_launch_gate` | gate id, provider, environment, city/service scope, cert evidence ids, cost cap refs, support roster, privacy/security approvals, rollback drill id, approvers | Required before any F2 live production enablement. |

## API Contract

| Method | Path | Actor | Purpose | Stable Errors |
|---|---|---|---|---|
| GET | `/v1/operator/3pl/config` | operator with `3pl.config.read` | Read tenant/outlet provider config. | `auth.forbidden`, `3pl.disabled` |
| PATCH | `/v1/operator/3pl/config` | owner/operator with `3pl.config.write` | Request disabled/enabled config changes. | `3pl.provider_not_certified`, `3pl.oq_blocked`, `concurrency.version_conflict` |
| POST | `/v1/internal/3pl/quotes` | system service | Create quote command. | `3pl.disabled`, `3pl.cost_cap_blocked`, `3pl.quote_expired` |
| POST | `/v1/internal/3pl/assignments` | system service/operator action | Book provider assignment. | `3pl.provider_not_certified`, `3pl.assignment_not_ready`, `idempotency.key_reuse` |
| POST | `/v1/internal/3pl/assignments/{assignment_id}/cancel` | system/operator | Cancel provider assignment. | `3pl.assignment_terminal`, `3pl.cancel_pending` |
| POST | `/v1/webhooks/3pl/{provider}` | provider | Receive provider event. | 200 duplicate/no-op, 202 accepted, 401 invalid signature |
| POST | `/v1/admin/3pl/provider-events/{event_id}/replay` | support/SRE with step-up and case | Replay verified event. | `provider_event.not_verified`, `provider_event.unmapped`, `provider_event.illegal_replay` |
| POST | `/v1/admin/3pl/assignments/{assignment_id}/reconcile` | support/SRE with case | Force status poll/reconcile. | `3pl.provider_unavailable`, `3pl.assignment_terminal` |

All mutating endpoints use the V2-004 envelope with generated/returned `request_id`, `actor`, `expected_version`, and `reason_code` where applicable, and require the opaque `Idempotency-Key` header. `X-Request-Id`, `X-Correlation-Id`, and client operation identifiers are optional correlation only; they are excluded from idempotency scope, server `request_hash`, replay, and conflict authority. Same `Idempotency-Key` plus a different server canonical `request_hash` returns V2-004 `409 idempotency.key_reuse`. Error payloads use `3pl_stable_error_v1` plus the V2-004 API error envelope; provider raw errors are never returned.

API schema bindings:

| Endpoint | Request Schema | Response Schema | Producer | Consumer | Error Behavior | Privacy |
|---|---|---|---|---|---|---|
| `GET /v1/operator/3pl/config` | `tenant_id`, `outlet_id`, `provider_key?` query params | `3pl_operator_config_response_v1` with status enum, allowed capabilities, flag state, support window, version | Config API | Operator UI, support UI | 403 for missing capability or cross-tenant access; 404 only when tenant/outlet not visible. | No provider secrets or raw account refs. |
| `PATCH /v1/operator/3pl/config` | `3pl_operator_config_patch_v1` with `enabled`, `provider_keys`, `fallback_policy`, `expected_version`, `reason_code` | `3pl_operator_config_response_v1` | Operator API | Config table, audit log | Denies live enablement unless provider `production_certified`, F2 gate exists, and flags allow it. | Audit stores safe config diff only. |
| `POST /v1/internal/3pl/quotes` | `3pl_quote_request_v1` | `3pl_quote_response_v1` | Checkout/order worker | `3pl_quote`, cost guard, ops UI | Cost denial returns `3pl.cost_cap_blocked` before provider egress. | Quote excludes phone and raw address unless privacy gate explicitly allows. |
| `POST /v1/internal/3pl/assignments` | `3pl_book_request_v1` | `3pl_book_response_v1` | Dispatch worker | Provider adapter, `3pl_assignment`, order lifecycle | Idempotency key reuse with a non-matching server canonical `request_hash` returns V2-004 `409 idempotency.key_reuse`; provider timeout returns retryable stable error. | Raw contact/address dereferenced only in egress boundary. |
| `POST /v1/internal/3pl/assignments/{assignment_id}/cancel` | `3pl_cancel_request_v1` | `3pl_cancel_response_v1` | Order/cancel worker | Provider adapter, finance facts | Terminal assignment returns `3pl.assignment_terminal`; cancel pending blocks new assignment. | No customer refund amount in response. |
| `POST /v1/webhooks/3pl/{provider}` | raw bytes plus mapped `3pl_webhook_proof_v1` | `3pl_webhook_receipt_response_v1` with `receipt_id`, `processing_result` | Provider webhook endpoint | Event ledger, apply worker, DLQ | Invalid/stale proof returns 401 before parse; duplicate exact returns 200; duplicate conflict returns 202 DLQ/no side effect. | Stores hashes and encrypted raw payload ref only. |
| `POST /v1/admin/3pl/provider-events/{event_id}/replay` | `3pl_event_replay_request_v1` with `case_id`, `reason_code`, `expected_event_version` | `3pl_event_replay_response_v1` with `replay_id`, `side_effect_status` | Support/admin API | Apply worker, audit log | Unverified, unmapped, illegal, duplicate, or case-mismatch replay is denied. | Case-bound redacted view; raw payload requires break-glass. |
| `POST /v1/admin/3pl/assignments/{assignment_id}/reconcile` | `3pl_reconcile_request_v1` with `case_id`, `reason_code`, `poll_provider`, `expected_assignment_version` | `3pl_reconcile_response_v1` with mismatch and resolution refs | Support/admin API | Poll worker, reconciliation table | Provider unavailable records mismatch and does not mutate terminal state. | Safe hashes only in response. |

`3pl_operator_config_response_v1` includes `tenant_id`, `outlet_id`, `mode`, `enabled_provider_keys`, `provider_statuses`, `flag_state`, `fallback_policy`, `support_window`, `version`, `blocked_reasons`, and `updated_at`.

`3pl_webhook_receipt_response_v1` includes `receipt_id`, `processing_result`, `duplicate`, `accepted_for_apply`, and `trace_id`; it never echoes parsed provider payload.

`3pl_event_replay_request_v1` and `3pl_reconcile_request_v1` require `case_id`, `reason_code`, `requested_by_user_id`, `step_up_token_ref`, and `expected_version`. Replay/reconcile emits audit even when denied.

## State Machines

Provider certification uses the canonical enum in Provider Eligibility. Legal transitions are:

`draft -> commercial_review -> awaiting_contract_docs -> sandbox_candidate -> sandbox_enabled -> certification_testing -> production_certified`

`production_certified -> suspended -> certification_testing -> production_certified`

Any non-retired status may transition to `suspended` for incident/evidence expiry, and any status may transition to terminal `retired_provider` with Integrations approval. No status may transition out of `retired_provider`.

Quote:

`quote_requested -> quoted -> selected -> expired`

Failure states: `provider_error`, `rejected_over_cap`, `cost_cap_blocked`.

Assignment:

`assignment_requested -> provider_searching -> rider_assigned -> pickup_en_route -> arrived_pickup -> picked_up -> dropoff_en_route -> arrived_dropoff -> delivered_pending_validation -> delivered`

Alternate states: `cancel_requested`, `cancelled`, `failed_retryable`, `failed_terminal`, `rto_review`, `requires_operator_action`.

Forbidden transitions include terminal to in-transit, delivered without proof/validation, fallback before provider isolation, and customer refund mutation from provider cancel response alone.

Provider event processing:

`received_unverified -> proof_verified -> mapped -> apply_pending -> applied`

Alternate states: `duplicate_noop`, `duplicate_hash_mismatch_dlq`, `stale_signature_rejected`, `invalid_signature_rejected`, `unmapped_dlq`, `illegal_transition_dlq`, `replayed_applied`, `replayed_noop`.

Only `proof_verified` events can enter mapping. Only `mapped` events with legal transitions can enter `apply_pending`.

## Background Jobs and Async Work

| Job | Trigger | Idempotency | Recovery |
|---|---|---|---|
| `3pl_quote_dispatcher` | quote command | shared `idempotency_record` scope `3pl.quote.create` | retry budget, circuit breaker, cost denial |
| `3pl_assignment_dispatcher` | assignment command | shared `idempotency_record` scope `3pl.assignment.book` | reconcile by provider ref after response loss |
| `3pl_cancel_dispatcher` | cancel command | shared `idempotency_record` scope `3pl.assignment.cancel` | `provider_cancel_pending` and support reconcile |
| `3pl_webhook_apply_worker` | verified provider event | provider event id or raw hash | DLQ unmapped/illegal, no duplicate side effects |
| `3pl_status_poll_worker` | stale active assignment | assignment/window | status poll and reconciliation |
| `3pl_reconciliation_worker` | schedule/support action | assignment/date | mismatch record and alert |
| `3pl_payload_retention_worker` | daily | retention/date | delete/anonymize raw payload refs per V2-052 |

## Permissions Matrix

| Action | Allowed Actor | Denied Actors | Predicate | Controls | Tests |
|---|---|---|---|---|---|
| Read 3PL config | operator/owner with `3pl.config.read` | customer, rider, picker, cross-tenant staff | tenant/outlet membership | audit on detail | same-tenant allowed, cross-tenant denied |
| Enable/disable 3PL | owner/operator with `3pl.config.write` | support-only, customer, rider | outlet belongs to tenant and provider certified | step-up, reason, expected version | OQ block denied, no provider denied |
| Certify provider | platform integrations admin | tenant operators, support-only | platform scope | step-up, evidence refs | missing contract denied |
| Rotate provider secret | integrations admin | all tenant users | provider secret ref | step-up, secret never returned | no secret in logs |
| Request quote | system service | direct clients | checkout/order tenant resolved server-side | cost guard | cost cap blocked before egress |
| Assign 3PL | system/operator capability | customer, rider, picker | order tenant/outlet and ready state | idempotency, expected state | duplicate safe, not-ready denied |
| Cancel assignment | system/operator capability | customer direct except through order flow | assignment tenant/order | idempotency, reason | terminal denied |
| Fallback to first-party | system/operator capability | provider webhook, customer direct | V2-015 capacity and provider isolated | no double assignment | active double assignment denied |
| Apply webhook | system webhook worker | human actors | server-owned mapping | raw proof, global dedupe | spoofed tenant ignored |
| Replay event | support/SRE with case | operator-only, customer | verified event and case scope | step-up | unverified denied |
| View raw provider payload | security/support with approved case | operator, owner, general admin | case and retention bound | step-up, redaction | expired unavailable |

## Security and Privacy

- Provider credentials and webhook secrets are secret-manager refs only.
- Webhook raw body verification happens before JSON parsing.
- Tenant mapping never trusts provider-supplied tenant fields.
- Tracking URLs are treated as bearer secrets unless Security approves direct exposure.
- Quote egress avoids exact address and phone when possible.
- Assignment egress sends only minimum provider-required PII after dispatch eligibility.
- Customer phone masking or relay is preferred where provider supports it.
- Raw provider payload retention is short and governed by V2-052.
- Logs store hashes and safe IDs, not raw payload, full phone, full address, raw tracking URL, provider token, or delivery instructions.

Provider PII allowlists:

| Provider | Environment | Quote PII Allowed | Booking PII Allowed | Tracking URL Policy | Retention |
|---|---|---|---|---|---|
| `fake` | local/CI/staging | Synthetic geocode/address tokens only. | Synthetic pickup/dropoff/contact/OTP tokens only. | Zapna fake proxy URL only. | Raw fixture payloads may be retained with test artifacts; no real PII. |
| `borzo` | sandbox | Synthetic geocode/address/contact only. | Synthetic address/contact/OTP/instructions only. | Zapna proxy only; direct exposure forbidden. | Raw sandbox payload refs 14 days; safe hashes/audit 400 days. |
| `borzo` | production | Blocked until V2-019-BD-003 closes. Default allowlist after approval is pickup/dropoff address token dereference, contact relay ref, package summary, OTP ref, and instructions token only when contract requires it. | Same as quote plus provider-required pickup/dropoff full address and masked/relay phone after privacy gate approval. | Zapna proxy/deep link with signed token TTL <= 15 minutes unless Security approves direct exposure. | Raw encrypted payload refs 14 days, extendable to 30 days for active case/legal hold; safe hashes/audit 400 days unless V2-052 is stricter. |
| `porter` | sandbox | Synthetic-only until executable docs exist. | Synthetic-only until executable docs exist. | Zapna proxy only. | Raw sandbox payload refs 14 days; safe hashes/audit 400 days. |
| `porter` | production | No PII egress until V2-019-BD-001, V2-019-BD-003, and V2-019-BD-005 close. | No PII egress until production gate closes. | Direct exposure forbidden unless Security approves provider-specific URL safety. | Same as production defaults after approval. |
| `dunzo` | any | None. | None. | None. | No provider payload retention because egress is forbidden. |

Customer disclosure copy is blocked for production by V2-019-BD-003. Until approved, customer surfaces may say only Zapna-owned delivery states and must not identify a live provider, expose provider tracking, or imply customer consent to PII sharing.

Tracking proxy rules:

- Customer and operator clients receive `tracking_proxy_url` only, never raw provider tracking URL.
- Proxy token contains `assignment_id`, `tenant_id`, `audience`, `expires_at`, and `nonce`; token TTL is at most 15 minutes.
- Proxy denies expired token, wrong tenant, terminal assignment older than retention window, suspended provider without support case, and direct raw URL request.
- Direct raw provider URL exposure requires Security approval in `3pl_provider_launch_gate_v1` and must be tested as a distinct release gate.

Raw payload access:

- Default support/admin view is redacted and hash-based.
- Raw encrypted payload access requires case id, fresh step-up, Security approver, Support lead approver, reason code, one-hour access lease, and immutable audit.
- Raw payload access is denied after retention expiry unless V2-052 legal hold exists.
- Break-glass access never returns provider secrets, credential refs, or customer phone where relay/masked value is available.

## Support and Admin Operations

Support owner for F0 is the platform support lead for tooling validation. Production staffing and provider escalation contacts remain blocked by V2-019-BD-002.

Required production runbooks:

| Runbook | Owner | Trigger | Required Steps | Evidence |
|---|---|---|---|---|
| `3pl_inflight_incident_v1` | Support lead | Stuck assignment, provider outage, SLA breach, customer complaint. | Open case, inspect redacted timeline, attempt poll/reconcile, escalate provider, choose V2-015 fallback only after provider isolation, update customer via approved copy. | Case id, timeline screenshot, audit ids, provider ticket ref. |
| `3pl_webhook_dlq_v1` | SRE with Integrations | `duplicate_hash_mismatch`, unmapped event, illegal transition, stale replay spike. | Verify proof state, compare safe hashes, decide replay/no-op/escalate, never edit raw payload, record reason. | Replay/reconcile id, audit id, DLQ disposition. |
| `3pl_provider_suspension_v1` | Integrations | Credential compromise, signature change, cost schedule change, P1/P0 incident, expired evidence. | Set provider `suspended`, disable quote/book flags, notify Support/Ops/Finance/Security, keep poll/webhook/reconcile for active assignments. | Status audit, flag audit, incident ticket. |
| `3pl_raw_payload_breakglass_v1` | Security and Support | Legal/security/customer incident requiring raw payload. | Two-person approval, one-hour lease, view only in secure admin, export forbidden unless V2-052 legal workflow approves. | Approval ids, lease id, access audit. |
| `3pl_invoice_variance_v1` | Finance | Invoice variance crosses warning/block threshold. | Compare reservation, quote, assignment, provider invoice, cancel-fee facts; create reconciliation record; decide provider dispute or budget adjustment. | Reconciliation id, finance approval/dispute ref. |

Replay/reconcile SOP:

- Replay is allowed only for `proof_verified` and server-mapped events.
- Replay must be idempotent: if the target canonical state already reflects the event, response is `replayed_noop` and no side effects re-run.
- Replay cannot apply an event older than the current assignment terminal event unless Support and SRE attach correction evidence and V2-003 permits the correction transition.
- Reconcile can poll provider or compare stored evidence, but it cannot create a second active assignment or mutate customer refund totals.
- Every replay/reconcile request emits audit with `case_id`, `step_up_token_ref`, `requested_by`, `reason_code`, `before_state`, `after_state`, `side_effect_status`, and safe payload hashes.

## Fraud and Abuse Controls

| Risk | Detection | Automatic Behavior | Human Escalation |
|---|---|---|---|
| Quote spam | More than 20 quote requests per checkout intent per hour or more than 60 per tenant/outlet/provider per 10 minutes. | Rate-limit quotes with `3pl.provider_unavailable` safe detail and no provider egress. | Operations reviews tenant/outlet abuse if repeated twice in 24 hours. |
| Compromised provider webhook account | Invalid signatures > 5/min/provider for 5 minutes alert; > 20/min/provider for 5 minutes triggers suspension workflow. | Reject before parse; keep safe hashes; disable new quote/book for provider account if production. | Security and Integrations run `3pl_provider_suspension_v1`. |
| Fake delivered event | Provider sends delivered without proof, invalid terminal transition, or conflicting delivered evidence. | Move to `delivered_pending_validation` or DLQ; do not mark delivered. | Support case and provider escalation; 3 such events in 24 hours suspends provider pending recertification. |
| Cost anomaly | Quote over cap, invoice variance above threshold, cancel fee without approved schedule, or repeated override use. | Block egress or reconciliation payout path and emit mismatch. | Finance runbook and provider dispute. |
| Provider event id reuse with different body | Same provider event id and account hash with different raw hash. | Record `duplicate_hash_mismatch`, emit event, DLQ, no side effects. | SRE/Integrations review provider integrity. |

## Failure Modes

| Failure | Behavior | Recovery | Required Test |
|---|---|---|---|
| No certified provider | quote/book fails closed | first-party only or provider certification | eligibility test |
| Provider quote timeout | retry within budget; no stale quote | circuit breaker/fallback | timeout fixture |
| Quote over cap | reject/fallback | finance-approved override only | over-cap test |
| Booking response lost | retry same key or reconcile provider ref | poll/reconcile | idempotent booking test |
| Duplicate webhook | 200 and no duplicate side effect | none | duplicate webhook test |
| Invalid webhook signature | 401, no parse | provider/security review | invalid signature test |
| Tenant spoof in webhook | ignored after verified mapping mismatch | support review | spoof test |
| Out-of-order event | store history, do not regress canonical state | reconciliation | ordering test |
| Provider delivered without proof | `delivered_pending_validation` | proof poll or support review | proof-required test |
| Provider cancels after pickup | `rto_review` or operator action | V2-038 path | RTO test |
| Cost cap blocks call | no outbound egress | budget adjustment or first-party | cost guard test |
| Secret compromise | disable provider and rotate | incident runbook | rotation drill |

## Edge Cases

- Provider supplies no event id.
- Provider reuses event id with different body.
- Customer edits address after quote.
- Store packs late and quote expires.
- Provider arrives before handoff readiness.
- Provider returns delivered after customer cancellation.
- Poll status disagrees with webhook.
- Provider support manually cancels without webhook.
- City coverage differs by vehicle/service type.
- Tracking URL expires before customer opens it.
- Tenant disables 3PL while assignment is active.
- Provider changes webhook signature or cancellation fees.

## UI/UX Requirements

Customer surfaces:

- Show "Delivery partner" only when a server-active 3PL quote or assignment exists.
- Show delivery fee, ETA, cancellation policy, fallback, retry, and refund status from Zapna state.
- Do not show provider rider personal phone or raw provider IDs.
- Open provider tracking only through Zapna proxy/deep link unless Security approves direct exposure.

Operator surfaces:

- Show provider eligibility, quote age/amount, booking state, safe provider rider status, pickup/dropoff ETA, SLA timer, latest event, fallback option, cancel action, and provider support case link.
- Include disabled, conflict, retry, idempotent replay, permission-denied, provider outage, and cost-cap-blocked states.
- Event timeline distinguishes raw provider event, normalized state, duplicate, out-of-order ignored, and reconciliation correction.

First-party rider surfaces:

- No 3PL screen. Fallback work appears only as normal V2-015 assignment after server creation.

Support/admin surfaces:

- Case-bound redacted event viewer.
- Replay/reconcile controls require step-up and show duplicate-safe behavior.

## Observability

Metrics:

- `zapna_3pl_quote_requests_total{provider,environment,city,result}`
- `zapna_3pl_quote_latency_ms{provider,environment}`
- `zapna_3pl_assignment_requests_total{provider,environment,city,result}`
- `zapna_3pl_cancel_requests_total{provider,result}`
- `zapna_3pl_webhook_events_total{provider,result,canonical_event_type}`
- `zapna_3pl_webhook_signature_failures_total{provider}`
- `zapna_3pl_out_of_order_events_total{provider}`
- `zapna_3pl_reconciliation_mismatch_total{provider,mismatch_type}`
- `zapna_3pl_dead_letter_total{provider,reason}`
- `zapna_3pl_fallback_to_first_party_total{provider,reason}`

Structured logs use safe fields: `request_id`, `trace_id`, `tenant_id` where resolved, `outlet_id`, `order_id`, `delivery_attempt_id`, `assignment_id`, `provider`, `provider_account_ref_hash`, `provider_event_id_hash`, `raw_body_sha256`, `idempotency_record_scope`, `idempotency_record_ref_hash`, `state_from`, `state_to`, `result`, and `error_code`.

Alerts:

- P0: cross-tenant mapping accepted.
- P1: invalid webhook signatures > 5/min/provider for 5 minutes.
- P1: assignment failure rate > 5 percent for 10 minutes after 20 attempts.
- P1: production provider dead-letter event > 0.
- P1: stale active assignment beyond provider SLA + 10 minutes.
- P1: reconciliation mismatch involving delivered/cancelled/refund/cost > 0.
- P2: quote latency p95 > 3 seconds for 15 minutes.

Dashboard owner: Integrations owns the `3PL Provider Foundation` release dashboard. Operations owns the in-flight assignment panel. Finance owns cost and invoice variance panels. Support owns DLQ/replay/reconcile panels. Security owns webhook proof and raw payload access panels.

Release dashboard must show, at minimum, flag state by environment, quote/book/cancel counts, provider error rate, webhook invalid/stale/replay counts, DLQ depth, duplicate hash mismatch count, fallback to first-party count, assignment SLA breaches, invoice variance count, raw payload access count, and P1/P0 incidents. The dashboard link is required in `3pl_provider_launch_gate_v1` before any F2 production gate.

Event schema rules:

- V2-051 schema owner is Integrations unless a row names a different owner.
- Schemas are append-only for optional fields. Required field removal, enum semantic change, privacy class downgrade, or unit change requires a new event version.
- All events include common fields: `event_id`, `event_name`, `schema_version`, `occurred_at`, `produced_at`, `producer`, `tenant_id`, `outlet_id`, `order_id?`, `delivery_attempt_id?`, `assignment_id?`, `provider_key`, `environment`, `trace_id`, `privacy_class`, and `source_event_hash?`.
- Provider account refs, provider event ids, raw body hashes, idempotency record references, and tracking URLs are hashed or secret refs only.

| Event | Producer | Consumers | Additional Required Fields | Error Behavior | Privacy |
|---|---|---|---|---|---|
| `3pl.quote.created.v1` | Quote worker | Ops dashboard, Finance, Analytics | `quote_id`, `checkout_intent_id?`, `amount_paise`, `currency`, `expires_at`, `service_level`, `cost_guard_result`, `idempotency_record_ref_hash` | If cost guard denies, emit with `cost_guard_result=blocked` and no provider ref. | Pseudonymous operational. |
| `3pl.assignment.created.v1` | Assignment worker | Order lifecycle, Ops, Support | `assignment_id`, `provider_assignment_ref_hash`, `canonical_state`, `provider_state`, `cost_reservation_ref`, `idempotency_record_ref_hash` | If provider response is lost, emit only after local assignment is created or reconciliation resolves. | Pseudonymous operational. |
| `3pl.state.changed.v1` | Webhook apply, poll, replay, reconcile workers | Order lifecycle, Customer status, Ops, Support, Analytics | `state_from`, `state_to`, `provider_state`, `transition_source`, `proof_status`, `out_of_order_ignored`, `case_id?` | Illegal transition emits event with `out_of_order_ignored=true` and does not mutate canonical state. | Pseudonymous operational. |
| `3pl.cancel_fee.recorded.v1` | Cancel worker, reconcile worker | Finance, V2-012/V2-038 consumers, Support | `cancel_fee_amount_paise`, `currency`, `fee_evidence_hash`, `customer_refund_mutated=false`, `provider_cancel_ref_hash` | Missing schedule emits reconciliation mismatch and cannot affect customer refund. | Finance sensitive, no raw payload. |
| `3pl.fallback.requested.v1` | Dispatch worker, operator action | V2-015, Ops, Support, Analytics | `fallback_reason`, `provider_isolated`, `first_party_capacity_result`, `operator_action_required`, `sla_age_seconds` | If provider not isolated, V2-015 assignment is denied and event records blocked reason. | Pseudonymous operational. |
| `3pl.reconciliation.mismatch.v1` | Reconciliation worker, Finance | Finance, Support, Ops, SRE | `mismatch_type`, `expected_value_hash`, `actual_value_hash`, `severity`, `resolution_status`, `invoice_variance_paise?`, `invoice_variance_bps?` | P1 alert for delivered/cancelled/refund/cost mismatch. | Finance sensitive. |
| `3pl.webhook.duplicate_conflict.v1` | Webhook receipt | SRE, Security, Integrations | `provider_account_ref_hash`, `provider_event_id_hash`, `first_raw_body_sha256`, `second_raw_body_sha256`, `dlq_id` | DLQ/no side effects; provider may receive 202. | Security sensitive. |
| `3pl.cost_overrun.detected.v1` | Cost guard, Finance reconcile | Finance, Ops, Integrations | `quote_id?`, `assignment_id?`, `reservation_ref`, `cap_paise`, `actual_or_quote_paise`, `variance_paise`, `variance_bps`, `action` | Blocks egress or reconciliation payout path depending on phase. | Finance sensitive. |
| `3pl.support.case_opened.v1` | Support tooling | Support, Ops, Analytics | `case_id`, `reason_code`, `assignment_id?`, `sla_age_seconds`, `customer_visible`, `provider_escalated` | Case creation failure alerts P1 for active production assignment. | Case-scoped, redacted. |

Business KPI mapping:

| KPI | Event/Metric Source | Owner | Production Gate Target |
|---|---|---|---|
| Cost overrun rate | `3pl.cost_overrun.detected.v1`, `zapna_3pl_reconciliation_mismatch_total` | Finance | No blocking variance in internal live order phase; threshold reviewed before broader rollout. |
| Fallback success rate | `3pl.fallback.requested.v1`, V2-015 fallback result | Operations | Internal phase must prove fallback decision tree without double assignment. |
| Promise accuracy | `3pl.state.changed.v1` compared with V2-028 promised delivery window | Operations | No customer-visible promise for F0/F1; F2 requires dashboard panel and owner signoff. |
| Support burden | `3pl.support.case_opened.v1`, DLQ depth, replay/reconcile counts | Support | Staffed support window and runbook evidence required before live enablement. |
| Webhook trust health | Invalid/stale/replay/duplicate-conflict metrics and events | Security | No unresolved security P1/P0 before production certification. |

## Testing Plan

Unit tests:

- Provider eligibility, status transitions, capability fail-closed, quote cap, idempotency request-hash mismatch, state mapping, PII minimization, tracking URL redaction, log scrubber, forbidden transitions.
- Certification expiry and suspension tests for expired rate card, changed cancel-fee schedule, changed webhook proof, credential compromise, and recertification back through `certification_testing`.
- Cost guard tests for default `0` paise live cap, accepted fake cap `10000`, denied fake cap `10001`, override expiry, invoice warning/block variance, and V2-049 reservation absence.
- Fraud controls for quote spam limits, fake delivered without proof, invalid signature threshold, cost anomaly threshold, and provider event id body conflict.

Integration tests:

- RLS/object authorization, fake provider quote/book/cancel/status, webhook raw proof before parse, server-owned tenant mapping, cost guard denial before egress, payment/refund fact emission to fake consumers, secret rotation refs only.
- Webhook timestamp replay: valid HMAC but timestamp older than 300 seconds returns 401 `3pl.webhook_stale_signature`, does not parse body, records safe audit hash, and emits signature metric.
- Webhook nonce replay: second request with same provider/account/key/nonce within 24 hours returns `3pl.webhook_replay`, no side effects.
- Provider event id reused with different body: first verified event applies, second with same event id and different raw hash records `duplicate_hash_mismatch`, enters DLQ, emits `3pl.webhook.duplicate_conflict.v1`, and leaves canonical state unchanged.
- Tenant disables 3PL while assignment active: new quote/book is denied, existing assignment keeps webhook/poll/reconcile/support visibility, no forced cancel occurs, and rollback audit is emitted.
- Tracking proxy: raw provider URL is never returned to customer/operator APIs, proxy token expires after 15 minutes or less, wrong tenant is denied, and direct exposure path fails unless Security approval exists.
- Support replay/reconcile: case-bound step-up required, unverified/unmapped events denied, duplicate-safe replay returns `replayed_noop`, and audit contains case id/reason/before/after/side effect status.

Contract tests:

- OpenAPI schemas for internal/operator/admin/webhook/replay endpoints.
- Generic provider adapter fixtures.
- Borzo sandbox fixtures only where official docs support behavior.
- No Porter production fixture until contract docs exist.
- Dunzo retired path.
- Event schemas for `3pl.quote.created.v1`, `3pl.assignment.created.v1`, `3pl.state.changed.v1`, `3pl.cancel_fee.recorded.v1`, `3pl.fallback.requested.v1`, and `3pl.reconciliation.mismatch.v1`.
- Event schemas for `3pl.webhook.duplicate_conflict.v1`, `3pl.cost_overrun.detected.v1`, and `3pl.support.case_opened.v1`.
- DTO schema validation for all `3pl_*_request_v1`, `3pl_*_response_v1`, `3pl_stable_error_v1`, `3pl_webhook_proof_v1`, `3pl_provider_certification_evidence_v1`, and `3pl_provider_launch_gate_v1` schemas.
- Provider-specific contract fixtures cannot be promoted from sandbox to production unless evidence includes docs, privacy/security approvals, support escalation, rate/cancel schedule, and certification report.

E2E tests:

- First-party default never calls 3PL.
- Mode B blocked when no certified provider exists.
- Fake provider happy path quote, book, pickup, delivered, reconcile.
- Hybrid fallback with fake no-rider failure and V2-015 fake assignment.
- Cancel path emits provider cancel facts and no duplicate refund.
- Duplicate/out-of-order webhook path.
- Kill switch blocks new booking and preserves in-flight tracking.

Permission, concurrency, and observability tests:

- Every permissions row has allow and denial coverage.
- Concurrent assign/cancel/webhook/poll/fallback races preserve one active assignment.
- Metrics/logs/traces contain approved labels only and redact forbidden fields.
- Dashboard smoke proves all release dashboard panels load with fake data and no high-cardinality customer/provider-ref labels.
- Rollback drill test disables quote/book flags, proves no new egress within 2 minutes, and proves in-flight webhook/poll/reconcile/read paths continue.
- Raw payload access tests prove default denial, two-person break-glass approval, one-hour lease expiry, immutable audit, and denial after retention expiry.

Deterministic fake fixture set:

| Fixture | Input | Expected Output |
|---|---|---|
| `fake_quote_success_under_cap` | cap `10000`, quote `10000` | quote stored as `quoted`, event emitted, no live credentials required. |
| `fake_quote_over_cap` | cap `10000`, quote `10001` | `3pl.cost_cap_blocked`, no provider egress for live path, fallback requested. |
| `fake_book_response_lost` | persisted command, simulated lost response | retry same `Idempotency-Key` header with identical request hash, reconcile by provider ref, one assignment max. |
| `fake_webhook_stale_signature` | valid HMAC, timestamp older than 300 seconds | 401, no parse, safe audit hash only. |
| `fake_webhook_duplicate_body_conflict` | same provider event id, different raw hash | DLQ/no side effect, `3pl.webhook.duplicate_conflict.v1`. |
| `fake_tenant_disable_active_assignment` | assignment active, tenant disables flag | stop new quote/book; active assignment stays visible and reconcilable. |
| `fake_tracking_proxy_expired` | expired proxy token | deny access; raw provider URL never exposed. |
| `fake_provider_schedule_changed` | cancel-fee schedule hash changes after certification | provider `suspended`; production egress blocked pending recertification. |

## Acceptance Criteria

Foundation acceptance criteria:

- [ ] All live provider flags default false in local, CI, staging, and production manifests.
- [ ] Generic adapter interface and fake providers compile and pass tests without live credentials.
- [ ] Exact adapter DTOs, OpenAPI request/response schemas, stable error payloads, and event schemas listed in this spec are present and field-level validation tests pass.
- [ ] Canonical provider status enum, transition table, certification evidence model, expiry behavior, suspension, and recertification tests pass.
- [ ] Provider certification model prevents production use unless `production_certified`; expired or changed evidence suspends the provider.
- [ ] Borzo sandbox adapter, if built, uses secret refs, synthetic PII only, and official-doc-supported fixtures only.
- [ ] Porter production adapter remains blocked until Zapna-specific docs and webhook proof exist.
- [ ] Dunzo production adapter is absent or returns `3pl.provider_retired`.
- [ ] Quote, book, cancel, webhook, poll, replay, and reconciliation OpenAPI schemas exist and bind to the DTOs in this spec.
- [ ] Webhook proof tests cover raw-body canonicalization, header mapping, timestamp tolerance, nonce replay, stale signed requests, duplicate exact events, and duplicate event id with different body.
- [ ] Server-owned tenant mapping tests pass; provider-supplied tenant fields never select tenant context.
- [ ] Provider-specific PII allowlists, tracking proxy rules, retention values, raw payload access controls, and log redaction tests pass.
- [ ] Cost guard denial blocks outbound provider calls before egress when cap is `0`, reservation is missing, quote exceeds cap, or invoice variance crosses blocking threshold.
- [ ] Fallback decision tree tests pass for provider timeout, no rider, outage, over-cap quote, response loss, active assignment isolation, and operator/support escalation timing.
- [ ] Support/admin replay, reconcile, DLQ, raw payload break-glass, provider suspension, and invoice variance SOP tests pass with audit evidence.
- [ ] Payment/refund/cancel fee facts flow to owning specs; V2-019 has no local refund calculation.
- [ ] Analytics dashboard smoke and event schema compatibility tests pass for all V2-019 events.
- [ ] Rollback drill disables new quote/book within 2 minutes without losing in-flight receipt, polling, reconciliation, audit, support, or read visibility.

Production gate acceptance criteria:

- [ ] Every BLOCKED DECISION item in this spec is closed with artifact refs.
- [ ] `3pl_provider_launch_gate_v1` exists for the provider/environment/city/service scope and names approvers from Integrations, Operations, Support, Finance, Security/Privacy, and Release.
- [ ] Provider certification evidence is current, unexpired, and binds exact API/auth/webhook/rate/support/privacy/security/cost artifacts.
- [ ] Customer disclosure copy and tracking URL policy are approved for the provider.
- [ ] Support roster, provider escalation contacts, runbooks, dashboard link, alert thresholds, and rollback drill proof are attached.
- [ ] Upstream dependency owners accept live order, payment/refund, serviceability, fallback, delivery promise, failed delivery, flags, cost, versioning, event, audit, and retention contracts.
- [ ] A one-internal-order production drill passes with no P1/P0 alerts, no blocking invoice variance, no DLQ unresolved after support SLA, and successful rollback proof.

## Rollout Plan

Per-environment flag defaults:

| Environment | `global_enabled` | `fake_provider.enabled` | `shadow_quote.enabled` | `live_booking.enabled` | Provider production flags | Enforcement Test |
|---|---|---|---|---|---|---|
| local | false | true for fake-only tests | false | false | false | Live provider adapter cannot initialize without explicit test override and secret refs. |
| CI | false | true | false | false | false | CI fails if any live credential env var is required or provider SDK egress occurs. |
| staging | false | false by default; true only for named synthetic test run | false by default | false | false | Release manifest proves disabled defaults before deploy. |
| production | false | false | false | false | false | Startup check and release manifest prove no live quote/book/provider flags are true. |

Per-phase rollout gates:

| Phase | Allowed Work | Required Approvers | Required Artifacts | Go/No-Go Checks |
|---|---|---|---|---|
| F0 disabled foundation | Schemas, DTOs, fake providers, disabled config, OpenAPI, redaction, dashboards, tests, support/admin tooling. | Integrations lead, QA lead, Security reviewer for redaction. | CI report, OpenAPI/schema diff, fake fixture report, dashboard smoke, rollback drill report. | No live credentials, all live flags false, foundation acceptance criteria pass. |
| F1 sandbox certification | Synthetic sandbox credentials and sandbox-only certification. | Integrations, Security/Privacy, Support. | Sandbox credential secret refs, fixture pack, webhook proof docs, synthetic PII attestation, support dry-run. | No customer PII, provider below `production_certified`, no customer-visible surfaces. |
| F1.5 shadow quote | Internal tenant/outlet sandbox or fake shadow quote only. | Integrations, Operations, Finance, Security/Privacy. | Shadow quote plan, V2-049 synthetic budget, dashboard link, rollback command. | No customer-visible promise, no booking, no raw tracking, no P1/P0 alerts. |
| F2 internal live order | One live provider, one internal/staff order, one city/service scope. | Integrations, Operations, Support, Finance, Security/Privacy, Release. | Approved `3pl_provider_launch_gate_v1`, staffed support window, provider escalation, customer disclosure, cost cap, rollback drill proof. | All blocked decisions closed; clean reconciliation; rollback validates no new egress within 2 minutes. |
| F3 broader production | More orders, tenants, cities, or service levels. | Same as F2 plus business owner. | Post-F2 review, incident review, KPI dashboard, updated gate artifact. | One complete business day with no P1/P0, no unresolved DLQ beyond SLA, no blocking variance, fallback drill pass. |

`3pl_provider_launch_gate_v1` artifact fields:

`gate_id`, `provider_key`, `environment`, `city_scope`, `service_levels`, `tenant_ids`, `outlet_ids`, `flag_diff`, `certification_evidence_ids`, `contract_artifact_uri`, `rate_card_artifact_uri`, `cancel_fee_schedule_uri`, `dpa_privacy_approval_id`, `security_review_id`, `webhook_proof_artifact_id`, `v2_049_budget_ref`, `support_roster_ref`, `provider_escalation_ref`, `customer_disclosure_ref`, `dashboard_url`, `rollback_drill_id`, `approvers`, `approved_at`, `expires_at`, and `go_no_go_result`.

Rollback drill requirements:

- Owner: Release owner with Integrations and Support on call.
- Command/toggle: set `third_party_delivery.shadow_quote.enabled=false`, `third_party_delivery.live_booking.enabled=false`, and provider production flag false for the scoped provider.
- Success metrics: no new quote/book egress within 2 minutes, active assignments remain readable, webhook receipt still stores safe hashes, poll/reconcile still runs for active assignments, support event timeline remains visible, and alerts clear or downgrade as expected.
- Evidence retention: rollback drill report, flag audit, dashboard snapshot, and support case sample retained for 400 days or V2-052 retention class, whichever is stricter.

## Implementation Notes

- Keep provider modules as ports around normalized command/event models.
- Keep fake providers first-class for CI and local development.
- Borzo token and callback secret are secret refs only.
- Porter live behavior is not implemented until executable docs exist.
- Dunzo is retired and must not have live credentials or tenant-visible enablement.
- Store raw provider statuses for audit, but only canonical states drive Zapna behavior.
- Build lint should reject provider secrets and provider SDK imports outside approved integration modules.

## Open Questions

No open question blocks the F0 disabled generic/fake adapter contract when foundation acceptance criteria pass.

Production gates remain blocked until the BLOCKED DECISIONS section is closed:

- OQ-003 provider commercial/API access.
- OQ-012 delivery model.
- V2-019-OQ-001 express/scheduled 3PL scope.
- V2-019-OQ-002 support ownership.
- V2-019-OQ-003 over-cap quote ownership.
- V2-019-OQ-004 cancellation-fee pass-through.
- V2-019-OQ-005 Porter webhook auth.
- V2-019-OQ-006 Dunzo active successor.
- V2-019-OQ-007 PII disclosure copy.
- V2-019-OQ-008 3PL COD.
- V2-019-OQ-009 tracking URL safety.

Open questions cannot be used as implicit approval. If an answer is not attached to `3pl_provider_launch_gate_v1` with owner approval and expiry, live provider enablement remains denied.

## Definition of Done

Foundation implementation done means the disabled provider-independent foundation is built and verified with fake/sandbox fixtures, all live provider paths fail closed by default, exact DTO/OpenAPI/event schemas pass compatibility checks, secrets are refs only, no customer-visible 3PL route is enabled, and rollback preserves in-flight audit, support, and reconciliation.

Production done is out of scope for this implementation contract. It requires one provider to be production-certified with signed contracts, credentials, city/SLA/commercial/support/privacy/security evidence, dependent specs accepted, V2-049 budgets live, support staffed, customer disclosures approved, a complete `3pl_provider_launch_gate_v1`, and controlled rollout/rollback drill proof.

## Source References

- Borzo Business API docs, accessed 2026-06-13: https://borzodelivery.com/in/business-api/doc
- Borzo API Integration page, accessed 2026-06-13: https://borzodelivery.com/in/api-integration
- Porter official site/API FAQ, accessed 2026-06-13: https://porter.in/
- Porter Enterprise page, accessed 2026-06-13: https://porter.in/enterprise
- Business Today Dunzo offline report, accessed 2026-06-13: https://www.businesstoday.in/technology/news/story/dunzo-goes-offline-after-cofounder-kabeer-biswas-joins-flipkart-460763-2025-01-15
- Rest of World Dunzo shutdown report, accessed 2026-06-13: https://restofworld.org/2025/dunzo-shutdown-india-quick-commerce/
- Mint Reliance/Dunzo write-off report, accessed 2026-06-13: https://www.livemint.com/companies/start-ups/reliance-retail-investment-dunzo-quick-commerce-collapse-layoffs-kabeer-biswas-flipkart-jiomart-logistics-11754586032611.html
