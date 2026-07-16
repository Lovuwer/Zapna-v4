spec_id: V2-049
title: V2-049: Per-Tenant Cost Guards, Metered Provider Caps, and Quotas
contract_status: Contract repaired but engineering-start gated
delivery_status: PLANNED_ENGINEERING_START_GATED
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_enablement_status: Gated
source_v2_spec: specs_v2/V2-049-per-tenant-cost-guards-metered-provider-caps-and-quotas.md
worker_source: not_applicable_existing_ready_spec
generated_at: 2026-06-13

# V2-049: Per-Tenant Cost Guards, Metered Provider Caps, and Quotas

## Status

Contract repaired but implementation-gated after this repair. Production enablement remains gated by the rollout, smoke evidence, monitoring, support, and reconciliation requirements in this spec; it must not be treated as production-ready until those gates pass for the target environment.

Implementation authority: this file is the production contract for per-tenant provider cost guards. The historical `specs/49-per-tenant-cost-guards.md` is evidence only.

## Owner

Platform/SRE owns the cost guard service, provider integration enforcement, dashboards, alerts, and runbooks.

Finance owns provider unit prices, default caps, monthly invoice reconciliation thresholds, and commercial approval for cap increases above tenant ceilings.

Provider-owning feature teams own their degradation behavior:

- V2-011 owns notification channel fallback and template parity.
- V2-014 owns maps/routing fallback and manual-address behavior.
- V2-022 owns AI prompt estimates and manual alternatives when AI is blocked.
- V2-012 owns payment provider money movements and reconciliation behavior.
- V2-029 owns upload storage behavior and upload-specific rate controls.
- V2-030 owns admin and owner portal route shells that expose this contract.
- V2-042 owns paid support-provider sync behavior, support-case visibility, and safe support metadata for Freshdesk or any replacement support provider.

## Summary

Zapna calls metered providers for AI, maps, notifications, delivery, uploads, support, and payment operations. This spec prevents one tenant, worker loop, provider retry storm, or admin mistake from creating unbounded third-party spend.

The feature has four authoritative responsibilities:

1. Define a versioned provider meter catalog with cost units, estimation rules, billing timing, enforcement mode, and required degradation behavior.
2. Enforce soft and hard caps through an atomic reservation, settlement, release, and reconciliation ledger before provider calls leave Zapna.
3. Notify tenants, platform operators, and SRE when spend crosses soft, projected, hard, or override thresholds.
4. Provide admin, owner, jobs, events, metrics, tests, and rollout gates that make cost guards a production prerequisite for any paid provider integration.

This is not a general-purpose quota editor. Every cap in this spec is tied to a metered provider action, a provider owner, a billing unit, and a caller-side behavior when the cap is reached.

## Problem

The old V2 scaffold used a reusable resource model and did not define the cost domain. The historical spec had useful provider lists and budget tables, but Agent 2 found a production race: hard caps were based on cached or live `SUM(cost_paise)` checks, while most costs were recorded after provider response. Concurrent workers could all pass the check and exceed hard caps before any meter event was inserted.

Zapna needs caps that are enforceable under concurrency, not only visible after aggregation. Cost guards must also avoid breaking critical flows such as OTP login, payment capture/refund, and required proof uploads in ways that create worse user or compliance outcomes.

## Goals

- Record every metered provider action in paise with a provider, action, unit, source module, request reference, and tenant.
- Reserve estimated paise atomically before paid outbound provider calls.
- Settle actual billed paise, release unused reservation, and preserve overruns if actual cost exceeds estimate.
- Enforce tenant-scoped, provider-scoped, action-scoped, and platform-global budgets for daily and monthly periods.
- Provide explicit fail-open, fail-closed, fallback, or observe-only behavior per provider action.
- Give owners/admins route-level visibility into spend, cap status, projections, alerts, overrides, and reconciliation drift.
- Require capability-based permissions, fresh step-up, reason capture, and two-person approval for high-impact cap changes.
- Integrate with notifications, maps, AI, payments, uploads, 3PL, support, feature flags, event registry, audit retention, and rollout gates.
- Prove the contract with unit, integration, E2E, contract, migration, permission, concurrency, and observability tests.

## Non-Goals

- Customer-facing subscription billing, tenant invoices, payment fees, GST treatment, wallet credits, promotions, or rider tips.
- Rate limiting for abuse prevention. Cost guards may block costly provider calls, but auth, fraud, API, and notification specs still own velocity controls.
- Provider credential storage, webhook signature verification, or provider business state transitions outside the cost ledger.
- Per-customer cost attribution UI.
- Multi-currency accounting. All persisted money in this spec is INR paise as `BIGINT`.
- Automated provider selection based on cheapest cost. Callers may define fallback behavior, but V2-049 does not route traffic by price.

## Users and Personas

- Store owner: views tenant spend, receives cap alerts, lowers caps, requests allowed cap increases, configures alert recipients/webhooks, and reviews cost-related degradation.
- Tenant operator: sees order-impacting degradation where their workflow is affected, but cannot change caps unless granted an owner-level capability.
- Platform admin: manages provider catalog, default budgets, platform-global caps, tenant ceilings, manual invoice entries, and cap-change approval queues.
- SRE on call: receives platform-global cap, runaway spend, stale reservation, provider drift, and cost-guard health alerts.
- Finance operator: reviews provider unit prices, invoice reconciliation drift, and cap increases above commercial ceilings.
- Support agent: can view tenant-facing cost-guard incidents linked to a support case, but cannot raise caps or override enforcement.
- System worker/provider module: reserves, settles, releases, and emits meter events for provider calls.

## Assumptions

- V2-004 provides tenant-scoped API foundations, Postgres, RLS, idempotency records, error envelopes, and worker tenancy rules.
- V2-026 provides fresh step-up and a canonical action registry.
- V2-030 provides admin and owner route shells.
- V2-048 provides feature flag and kill-switch evaluation.
- V2-050 provides route namespace and API compatibility rules.
- V2-051 provides event schema registration and versioning.
- V2-052 provides audit retention classes.
- Every provider-owning module can supply a stable request reference before the provider call.
- Budget periods use the tenant commercial timezone. For pilot tenants this is `Asia/Kolkata`; timestamps are stored in UTC with a persisted `period_key`.
- Provider prices are estimates until reconciled to invoices. A cost event records both estimated and settled paise so finance can analyze drift.

## Dependencies

Upstream implementation dependencies:

- V2-004: tenant context, API error envelope, idempotency, RLS, worker tenancy, OpenAPI.
- V2-011: notifications outbox, SMS/WhatsApp/email/push providers, channel fallback.
- V2-012: payment capture/refund/reconciliation paths that must never be cost-blocked.
- V2-014: MapmyIndia, self-hosted OSRM routing, Redis/H3 last-known-good/nearest-neighbor cache, geocode cache.
- V2-022: AI gateway and prompt-level token estimates. Deferred unless AI is in scope.
- V2-029: upload service states, upload kinds, object references, signed URL minting.
- V2-030: admin dashboard, owner portal shell, platform approvals.
- V2-042: support-provider sync ownership, support case scoping, and support incident surfaces.
- V2-048: rollout flags and kill switches.
- V2-050: API versioning and namespace registry.
- V2-051: event schema registry.
- V2-052: audit log and retention policy.

Downstream consumers:

- V2-019 3PL providers must reserve costs before quote/book/cancel calls when enabled.
- V2-022 AI gateway cannot make paid model calls without a cost reservation.
- V2-035 AI mapping must inherit AI provider reservations and human-review fallback.
- V2-047 analytics/reorder hints must reserve any paid AI work and observe backfill cost.
- V2-053 and V2-061 exports use cost guard signals for large export escalation but must not use this spec to block legal obligations.
- V2-023 pilot readiness must include V2-049 smoke tests before enabling any paid provider in production.

### Release-Cut Build-Start Patch - 2026-06-16

CostGuard build-start readiness for the first stable release slice is default-off and observe-only. Teams may merge schema scaffolding, SDK wiring, fake provider adapters, deterministic estimator fixtures, and fake provider tests while `cost_guard.global_mode = observe_only` and provider/action rows remain inactive or observe-only. This patch does not approve production paid-provider enablement.

Live AI or other live metered provider calls are not allowed without CostGuard reservation, settlement or observe-only metering, safe request references, and the provider/action smoke evidence required by this spec. Fake provider tests may bypass live reservation only when the provider metadata marks `adapter_type = fake`, the fixture asserts zero external side effects, and no real provider endpoint, credential, object key, signed URL, prompt, image, OCR payload, or customer data is present.

Provider metadata in CostGuard records is redaction-only: cost records, reservations, settlements, deferred-meter rows, logs, traces, metrics, fixtures, and audit events must not contain raw prompts, raw images, OCR text, extracted object content, upload object keys, signed URLs, provider credentials, customer identity values, or raw ERP rows. Only opaque request references, hashes, safe provider/action keys, approved adapter metadata, unit counts, price references, and owner evidence ids may be recorded.

External systems:

- AI Gateway providers approved by V2-022. For staging and production this means approved `google_vertex_gemini` only; `google_vertex_gemini` means Google Cloud Vertex/Gemini Enterprise Agent Platform endpoints, not Google AI Studio, Gemini Developer API, Generative Language API, API-key Gemini endpoints, self-hosted model paths, or non-Gemini providers.
- MapmyIndia.
- Self-hosted OSRM routing cost telemetry only if V2-014 routes it through CostGuard; this spec does not introduce hosted routing fallback providers.
- MSG91 SMS and voice OTP.
- Twilio WhatsApp.
- Mailgun email.
- Direct FCM/APNs or Expo Push Service, as chosen by V2-011.
- Borzo, Porter, Dunzo, or later 3PL providers when V2-019 is enabled.
- PhonePe PG for payment API operations that are observed but not blocked by this spec.
- S3/CloudFront and optional paid media processors for upload-related meter events.
- Freshdesk or support-provider APIs where paid support sync/summarization is enabled.

## User Journeys

### Owner Monitors Spend

1. Owner opens `/owner/cost`.
2. API returns current period burn, soft cap, hard cap, projection, last alert, and active override per provider.
3. Owner drills into a provider and sees action-level spend, blocked calls, degraded calls, and invoice drift where available.
4. Owner lowers a cap immediately or requests an increase within allowed ceilings.
5. Owner receives confirmation with the effective period and audit reference.

### Provider Call Reserves and Settles Cost

1. Caller asks the provider owner for an estimate using the provider meter catalog.
2. Caller invokes `CostGuard.reserve` with tenant, provider, action, request reference, estimate, and enforcement mode.
3. The cost guard locks the relevant tenant and platform budget periods and creates a reservation only if all hard-cap predicates pass.
4. Caller makes the provider call only after a reservation is returned or after an explicit provider rule allows observe-only fail-open behavior.
5. Caller settles the reservation with actual units and billed paise, releases it if the provider call was not billable, or leaves it for the stale-reservation job if the process crashes.
6. The ledger emits cost events and threshold events through the outbox after commit.

### Hard Cap Blocks Optional AI

1. Magic List OCR requests an AI reservation.
2. Tenant AI daily hard cap is exhausted.
3. Cost guard denies the reservation with `cost.hard_cap_exceeded`.
4. AI gateway returns a typed degraded result to its consumer.
5. The customer or operator is offered manual entry. No paid model call is made.
6. Owner and platform dashboards show a blocked AI action with reason and request reference.

### OTP Exceeds Budget But Login Continues Under Guardrails

1. Auth requests an MSG91 OTP reservation.
2. Tenant OTP budget is hard-breached.
3. OTP enforcement mode is `fail_open_critical_auth`.
4. Auth rate limits, device risk, fraud velocity controls, and phone abuse gates must pass first.
5. The OTP call proceeds and is recorded as `otp_fail_open_used`.
6. SRE and tenant owner receive repeat-limited alerts until cap is raised, abuse is mitigated, or the period rolls over.

### Admin Raises a Platform-Global Cap

1. Platform admin with `cost.global_budget.write` opens `/admin/cost/global-budgets`.
2. Admin submits a cap increase with reason, incident or finance ticket, effective period, and expiry if temporary.
3. Fresh step-up is required.
4. A second actor with `cost.global_budget.approve` approves. Self-approval is denied.
5. Budget version advances, caches invalidate, and `cost.budget.changed.v1` is emitted.
6. Audit captures before/after values without provider secrets or PII.

## Functional Requirements

### Provider Meter Catalog

- FR-001: A versioned `cost_provider_catalog` registry must define every metered provider/action before any caller can reserve cost.
- FR-002: Each catalog row must include `provider_key`, `action_key`, `owner_spec_id`, `owner_module`, `billing_unit`, `billing_timing`, `default_estimator_id`, `estimator_params_json`, `enforcement_mode`, `fallback_behavior`, `meter_cost_even_if_failed`, `requires_budget`, `active`, `price_seed_source`, `rollout_status`, `introduced_at`, and `retired_at`.
- FR-003: Catalog changes require `cost.provider_catalog.write`, fresh step-up, reason capture, and two-person approval if they change enforcement from observe-only to blocking or alter a critical provider rule.
- FR-004: Provider/action keys are stable event schema values. Renaming requires adding a new key and retiring the old key after all readers are compatible.
- FR-005: Unit prices are stored in paise per unit with effective-dated rows. Past meter events retain the unit price version used at settlement.
- FR-004A: For AI rows, `provider_key = ai-gateway` is the CostGuard owner boundary. The specific AI adapter is recorded only as safe metadata using `adapter_type=google_vertex_gemini` for live staging/production calls or `fake` for fixtures. CostGuard must reject AI metadata that names Google AI Studio, Gemini Developer API, Generative Language API, `generativelanguage.googleapis.com`, API-key Gemini endpoints, OpenAI, self-hosted model paths, non-Gemini providers, or unregistered aliases.
- FR-004B: For `adapter_type = google_vertex_gemini`, settlement metadata must include safe references to the approved Google Cloud project, region/location, Vertex endpoint or publisher model resource, exact model ID, quota profile, billing label set, and V2-022 provider approval evidence. No raw prompt, response, service-account key, API key, or customer data is allowed in CostGuard metadata.
- FR-004C: `adapter_type = self_hosted` is rejected/deferred for staging and production AI CostGuard rows unless a future accepted ADR/spec authorizes a new non-Gemini adapter path and updates V2-022, V2-035, and this CostGuard contract together.

Required v1 provider/action seed manifest:

| Provider key | Action key | Owner spec | Owner module | Billing unit | Billing timing | Default estimator and parameters | Enforcement mode | Fallback behavior | Meter failed cost | Requires budget | Active default | Price seed source | Rollout status |
|---|---|---|---|---|---|---|---|---|---:|---:|---:|---|---|
| `ai-gateway` | `magic_list_ocr` | `V2-022` | `ai_gateway` | `1000_tokens` | `pre_reserve_post_settle` | `est_ai_tokens_p95_v1(task=magic_list_ocr, fixture_tokens=1800, provider_minimum=true)` | `block` | `manual_entry_ai` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `ai-gateway` | `magic_list_parse` | `V2-022` | `ai_gateway` | `1000_tokens` | `pre_reserve_post_settle` | `est_ai_tokens_p95_v1(task=magic_list_parse, fixture_tokens=1200, provider_minimum=true)` | `block` | `manual_entry_ai` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `ai-gateway` | `regcert_classify` | `V2-022` | `ai_gateway` | `1000_tokens` | `pre_reserve_post_settle` | `est_ai_tokens_p95_v1(task=regcert_classify, fixture_tokens=2400, provider_minimum=true)` | `block` | `manual_review_ai` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `ai-gateway` | `support_summarize` | `V2-022` | `ai_gateway` | `1000_tokens` | `pre_reserve_post_settle` | `est_ai_tokens_p95_v1(task=support_summarize, fixture_tokens=1600, provider_minimum=true)` | `block` | `no_summary_manual_support` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `ai-gateway` | `catalog_mapping` | `V2-035` | `ai_gateway` | `1000_tokens` | `pre_reserve_post_settle` | `est_ai_tokens_p95_v1(task=catalog_mapping, fixture_tokens=2200, provider_minimum=true)` | `block` | `human_catalog_mapping` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `ai-gateway` | `catalog_product_image_regenerate` | `V2-066` | `ai_gateway` | `1000_tokens` | `pre_reserve_post_settle` | `est_ai_tokens_p95_v1(task=catalog_product_image_regenerate, fixture_tokens=3000, provider_minimum=true)` | `block` | `source_upload_required` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_gated` |
| `mapmyindia` | `geocode_forward` | `V2-014` | `maps` | `call` | `pre_reserve_post_settle` | `est_fixed_call_v1(units=1)` | `fallback` | `cached_or_manual_address` | false | true | true | `finance_contract_seed_required` | `pilot_blocking_candidate` |
| `mapmyindia` | `geocode_reverse` | `V2-014` | `maps` | `call` | `pre_reserve_post_settle` | `est_fixed_call_v1(units=1)` | `fallback` | `cached_or_manual_address` | false | true | true | `finance_contract_seed_required` | `pilot_blocking_candidate` |
| `mapmyindia` | `autocomplete` | `V2-014` | `maps` | `call` | `pre_reserve_post_settle` | `est_fixed_call_v1(units=1)` | `fallback` | `manual_address_entry` | false | true | true | `finance_contract_seed_required` | `pilot_blocking_candidate` |
| `mapmyindia` | `place_details` | `V2-014` | `maps` | `call` | `pre_reserve_post_settle` | `est_fixed_call_v1(units=1)` | `fallback` | `manual_address_entry` | false | true | true | `finance_contract_seed_required` | `pilot_blocking_candidate` |
| `twilio-whatsapp` | `template_send` | `V2-011` | `notifications` | `message_or_conversation` | `pre_reserve_post_settle` | `est_whatsapp_message_v1(units=1)` | `fallback` | `whatsapp_to_sms_email` | false | true | true | `invoice_backed_seed_required` | `pilot_blocking_candidate` |
| `twilio-whatsapp` | `freeform_send` | `V2-011` | `notifications` | `message_or_conversation` | `pre_reserve_post_settle` | `est_whatsapp_message_v1(units=1)` | `block` | `defer_freeform_notification` | false | true | true | `invoice_backed_seed_required` | `pilot_blocking_candidate` |
| `twilio-whatsapp` | `status_lookup` | `V2-011` | `notifications` | `call` | `pre_reserve_post_settle` | `est_fixed_call_v1(units=1)` | `defer_non_critical` | `defer_status_lookup` | false | true | true | `invoice_backed_seed_required` | `pilot_blocking_candidate` |
| `msg91-sms-transactional` | `send` | `V2-011` | `notifications` | `sms_segment` | `pre_reserve_post_settle` | `est_sms_segments_v1(encoding=auto)` | `fallback` | `sms_to_email_inbox` | false | true | true | `invoice_backed_seed_required` | `pilot_blocking_candidate` |
| `msg91-sms-otp` | `send` | `V2-011/V2-026` | `auth_notifications` | `sms_segment` | `pre_consume` | `est_sms_segments_v1(encoding=auto)` | `fail_open_critical_auth` | `auth_otp_fail_open_guarded` | false | true | true | `invoice_backed_seed_required` | `pilot_fail_open_guarded` |
| `msg91-voice-otp` | `send` | `V2-011/V2-026` | `auth_notifications` | `call` | `pre_consume` | `est_fixed_call_v1(units=1)` | `fail_open_critical_auth` | `auth_otp_fail_open_guarded` | false | true | true | `invoice_backed_seed_required` | `pilot_fail_open_guarded` |
| `mailgun-email` | `send` | `V2-011` | `notifications` | `message` | `pre_reserve_post_settle` | `est_email_message_v1(units=1)` | `fallback` | `email_to_app_inbox` | false | true | true | `invoice_backed_seed_required` | `pilot_blocking_candidate` |
| `mailgun-email` | `status_lookup` | `V2-011` | `notifications` | `call` | `pre_reserve_post_settle` | `est_fixed_call_v1(units=1)` | `defer_non_critical` | `defer_status_lookup` | false | true | true | `invoice_backed_seed_required` | `pilot_blocking_candidate` |
| `push-notification` | `send_direct_fcm` | `V2-011` | `notifications` | `message` | `post_observe` | `est_push_message_v1(units=1)` | `observe_only_operational` | `push_observe_no_block` | false | false | false | `zero_cost_seed_until_paid_provider_configured` | `seeded_inactive_until_configured` |
| `push-notification` | `send_direct_apns` | `V2-011` | `notifications` | `message` | `post_observe` | `est_push_message_v1(units=1)` | `observe_only_operational` | `push_observe_no_block` | false | false | false | `zero_cost_seed_until_paid_provider_configured` | `seeded_inactive_until_configured` |
| `push-notification` | `send_expo_push` | `V2-011` | `notifications` | `message` | `post_observe` | `est_push_message_v1(units=1)` | `observe_only_operational` | `push_observe_no_block` | false | false | false | `zero_cost_seed_until_paid_provider_configured` | `seeded_inactive_until_configured` |
| `borzo` | `quote` | `V2-019` | `delivery_3pl` | `call` | `pre_reserve_post_settle` | `est_fixed_call_v1(units=1)` | `fallback` | `drop_3pl_provider` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `borzo` | `book` | `V2-019` | `delivery_3pl` | `call` | `pre_reserve_post_settle` | `est_fixed_call_v1(units=1)` | `fallback` | `first_party_delivery_or_pre_promise_fail` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `borzo` | `cancel` | `V2-019` | `delivery_3pl` | `call` | `post_observe` | `est_fixed_call_v1(units=1)` | `observe_only_operational` | `reconcile_order_state` | false | false | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `borzo` | `status_lookup` | `V2-019` | `delivery_3pl` | `call` | `post_observe` | `est_fixed_call_v1(units=1)` | `observe_only_operational` | `defer_status_lookup` | false | false | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `porter` | `quote` | `V2-019` | `delivery_3pl` | `call` | `pre_reserve_post_settle` | `est_fixed_call_v1(units=1)` | `fallback` | `drop_3pl_provider` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `porter` | `book` | `V2-019` | `delivery_3pl` | `call` | `pre_reserve_post_settle` | `est_fixed_call_v1(units=1)` | `fallback` | `first_party_delivery_or_pre_promise_fail` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `porter` | `cancel` | `V2-019` | `delivery_3pl` | `call` | `post_observe` | `est_fixed_call_v1(units=1)` | `observe_only_operational` | `reconcile_order_state` | false | false | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `porter` | `status_lookup` | `V2-019` | `delivery_3pl` | `call` | `post_observe` | `est_fixed_call_v1(units=1)` | `observe_only_operational` | `defer_status_lookup` | false | false | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `dunzo` | `quote` | `V2-019` | `delivery_3pl` | `call` | `pre_reserve_post_settle` | `est_fixed_call_v1(units=1)` | `fallback` | `drop_3pl_provider` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `dunzo` | `book` | `V2-019` | `delivery_3pl` | `call` | `pre_reserve_post_settle` | `est_fixed_call_v1(units=1)` | `fallback` | `first_party_delivery_or_pre_promise_fail` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `dunzo` | `cancel` | `V2-019` | `delivery_3pl` | `call` | `post_observe` | `est_fixed_call_v1(units=1)` | `observe_only_operational` | `reconcile_order_state` | false | false | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `dunzo` | `status_lookup` | `V2-019` | `delivery_3pl` | `call` | `post_observe` | `est_fixed_call_v1(units=1)` | `observe_only_operational` | `defer_status_lookup` | false | false | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `phonepe-pg-api` | `order_create` | `V2-012` | `payments` | `api_call` | `post_observe` | `est_fixed_call_v1(units=1)` | `observe_only_critical_money` | `payment_observe_no_block` | false | false | true | `invoice_backed_seed_required` | `pilot_observe_only` |
| `phonepe-pg-api` | `capture` | `V2-012` | `payments` | `api_call` | `post_observe` | `est_fixed_call_v1(units=1)` | `observe_only_critical_money` | `payment_observe_no_block` | false | false | true | `invoice_backed_seed_required` | `pilot_observe_only` |
| `phonepe-pg-api` | `refund` | `V2-012` | `payments` | `api_call` | `post_observe` | `est_fixed_call_v1(units=1)` | `observe_only_critical_money` | `payment_observe_no_block` | false | false | true | `invoice_backed_seed_required` | `pilot_observe_only` |
| `phonepe-pg-api` | `status_lookup` | `V2-012` | `payments` | `api_call` | `post_observe` | `est_fixed_call_v1(units=1)` | `defer_non_critical` | `defer_payment_status_lookup` | false | false | true | `invoice_backed_seed_required` | `pilot_observe_only` |
| `phonepe-pg-api` | `reconcile_fetch` | `V2-012` | `payments` | `api_call` | `post_observe` | `est_fixed_call_v1(units=1)` | `defer_non_critical` | `defer_payment_reconcile_fetch` | false | false | true | `invoice_backed_seed_required` | `pilot_observe_only` |
| `upload-storage` | `object_write` | `V2-029` | `uploads` | `request` | `post_observe` | `est_fixed_call_v1(units=1)` | `observe_only_required_evidence` | `required_upload_observe` | false | false | true | `zero_cost_seed_until_paid_provider_configured` | `pilot_observe_only` |
| `upload-storage` | `cdn_egress_estimate` | `V2-029` | `uploads` | `gb` | `post_observe` | `est_gb_egress_p95_v1(fixture_gb=0.1000)` | `observe_only_operational` | `egress_observe_no_block` | false | false | true | `zero_cost_seed_until_paid_provider_configured` | `pilot_observe_only` |
| `upload-storage` | `image_transform` | `V2-029` | `uploads` | `transform` | `pre_reserve_post_settle` | `est_fixed_call_v1(units=1)` | `block` | `skip_optional_transform` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_until_configured` |
| `upload-storage` | `malware_scan_external` | `V2-029` | `uploads` | `request` | `pre_reserve_post_settle` | `est_fixed_call_v1(units=1)` | `defer_non_critical` | `use_internal_scan_or_queue` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_until_configured` |
| `freshdesk` | `ticket_sync` | `V2-042` | `support_sync` | `api_call` | `pre_reserve_post_settle` | `est_support_api_call_v1(units=1)` | `defer_non_critical` | `defer_support_sync` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `freshdesk` | `note_sync` | `V2-042` | `support_sync` | `api_call` | `pre_reserve_post_settle` | `est_support_api_call_v1(units=1)` | `defer_non_critical` | `defer_support_sync` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |
| `freshdesk` | `status_poll` | `V2-042` | `support_sync` | `api_call` | `pre_reserve_post_settle` | `est_support_api_call_v1(units=1)` | `defer_non_critical` | `defer_support_status_poll` | false | true | false | `finance_contract_seed_required` | `seeded_inactive_owner_deferred` |

Routing and ETA provider rows are intentionally absent from the active v1
manifest. If V2-014 later routes self-hosted OSRM telemetry through CostGuard,
that row must preserve the geo boundary fallback key
`redis_h3_last_known_good_or_unavailable`; CostGuard must not add hosted OSRM,
third-party routing, database-distance ETA, or map-matching fallback providers.

Seed import requirements:

- The migration seed is rejected unless every manifest row above exists exactly once with `catalog_version = 1`.
- `active default = false` rows are seeded for compatibility and contract tests but cannot be reserved until their owning spec explicitly enables them through a catalog change and rollout gate.
- Every active row must have a `cost_unit_price` row before production traffic. If finance has not approved a price, the row must remain inactive or must use `unit_price_paise = 0`, `pricing_source = zero_cost`, and an observe-only enforcement mode.
- `price seed source` is a seed expectation, not a price value. Finance owns the first non-zero unit price and must link the price row to a contract, invoice, provider API pull, or manual finance approval.
- Self-hosted providers, free provider tiers, or zero-price actions still produce meter events with `cost_paise = 0` when operational diagnostics require parity.

### Estimator Source of Truth

- FR-005A: Estimator code is owned by Platform/SRE in the CostGuard estimator library. Catalog rows may choose an estimator id and immutable parameters, but they must not carry executable formulas.
- FR-005B: Provider-owning modules provide request facts only: safe task key, requested units, owner estimate, message body length, encoding, byte count, max output tokens, or opaque provider class. They do not compute authoritative paise.
- FR-005C: Unit prices, minimum billable paise, and effective versions come from `cost_unit_price`. Missing active price rows make blocking rows fail closed with `cost.price_missing` before any provider call.
- FR-005D: Money rounding is deterministic: estimated units are rounded up to 4 decimal places, `estimated_paise = max(minimum_billable_paise, ceil(estimated_units * unit_price_paise))`, and all persisted money is integer paise.
- FR-005E: P95 windows use settled `cost_meter_event` units from the trailing 30 complete days for the same tenant/provider/action. If fewer than 100 tenant samples exist, use platform-level provider/action P95; if fewer than 100 platform samples exist, use the manifest fixture value.
- FR-005F: Under-estimation never rewrites a reservation. Settlement records the full actual cost, increments `overrun_paise`, emits `cost.estimator.underestimated.v1`, and opens a finance/SRE estimator review when actual paise exceeds estimate by more than 10 percent for 3 of the last 20 settled calls for the same provider/action.

Estimator formulas:

| Estimator id | Applies to | Formula |
|---|---|---|
| `est_fixed_call_v1` | maps, routing, status lookups, 3PL, PhonePe PG, upload requests, support API | `estimated_units = units` where v1 units default to 1.0000. |
| `est_ai_tokens_p95_v1` | AI token actions | `estimated_tokens = max(owner_prompt_estimate_tokens + max_output_tokens, p95_or_fixture_tokens)`; `estimated_units = ceil(estimated_tokens / 1000)`. |
| `est_sms_segments_v1` | SMS and SMS OTP | GSM-7 single part is 160 chars; GSM-7 multipart segment size is 153; UCS-2 single part is 70 chars; UCS-2 multipart segment size is 67. `estimated_units = ceil(chars / applicable_segment_size)`. |
| `est_whatsapp_message_v1` | WhatsApp send actions | `estimated_units = 1.0000` per accepted message or conversation price class selected by V2-011 template metadata. |
| `est_email_message_v1` | Mailgun send | `estimated_units = 1.0000` per message. |
| `est_push_message_v1` | Push send | `estimated_units = 1.0000`; default unit price is zero until a paid push provider is configured. |
| `est_gb_egress_p95_v1` | CDN egress | `estimated_units = ceil(max(request_bytes / 1073741824, p95_or_fixture_gb) to 4 decimals)`. |
| `est_support_api_call_v1` | Freshdesk/support sync | `estimated_units = 1.0000` per billable API call. |

Golden estimator fixtures:

| Fixture id | Estimator | Inputs | Unit price and minimum | Expected units | Expected paise |
|---|---|---|---|---:|---:|
| `est-fixture-fixed-call` | `est_fixed_call_v1` | `units=1` | `unit_price_paise=250`, `minimum_billable_paise=0` | 1.0000 | 250 |
| `est-fixture-ai-p95` | `est_ai_tokens_p95_v1` | `owner_prompt_estimate_tokens=900`, `max_output_tokens=500`, `p95_or_fixture_tokens=1550` | `unit_price_paise=300`, `minimum_billable_paise=100` | 2.0000 | 600 |
| `est-fixture-sms-gsm7` | `est_sms_segments_v1` | 161 GSM-7 chars | `unit_price_paise=40`, `minimum_billable_paise=0` | 2.0000 | 80 |
| `est-fixture-sms-ucs2` | `est_sms_segments_v1` | 71 UCS-2 chars | `unit_price_paise=45`, `minimum_billable_paise=0` | 2.0000 | 90 |
| `est-fixture-whatsapp` | `est_whatsapp_message_v1` | one template send | `unit_price_paise=650`, `minimum_billable_paise=0` | 1.0000 | 650 |
| `est-fixture-egress` | `est_gb_egress_p95_v1` | `request_bytes=57671680`, `p95_or_fixture_gb=0.0100` | `unit_price_paise=1200`, `minimum_billable_paise=0` | 0.0538 | 65 |
| `est-fixture-3pl` | `est_fixed_call_v1` | one quote call | `unit_price_paise=325`, `minimum_billable_paise=0` | 1.0000 | 325 |

### Budget Dimensions

- FR-006: Budgets must support these dimensions: `scope_type`, `tenant_id`, `provider_key`, `action_key`, `period_type`, `period_key`, `currency`, `soft_cap_paise`, `hard_cap_paise`, `tenant_ceiling_paise`, `effective_from`, and `effective_until`.
- FR-007: `scope_type` values are `tenant_all`, `tenant_provider`, `tenant_provider_action`, `platform_all`, `platform_provider`, and `platform_provider_action`.
- FR-008: `provider_key = null` is valid only for all-provider scope rows.
- FR-009: `action_key = null` is valid for provider-level rows; action-level rows cannot exist without a provider.
- FR-010: Period types are `day`, `month`, and `custom_window`. Pilot enablement must seed `day` and `month`; `custom_window` is only for incident overrides.
- FR-011: Tenant budget rows and platform-global rows are both evaluated for every reservation. If any applicable hard cap rejects a reservation, the reservation is denied unless a provider-specific fail-open rule applies.
- FR-012: Soft caps never block. They trigger tenant notification and SRE/finance notification when configured.
- FR-013: Hard caps block enforceable provider calls through the reservation path.
- FR-014: Tenant owners may lower caps without two-person approval if the new hard cap remains greater than consumed plus active reserved paise. Lowering below active spend schedules the lower cap for the next period.
- FR-015: Tenant owners may request increases up to `tenant_ceiling_paise` when they have `cost.tenant_budget.write`; increases above ceiling require platform finance approval.
- FR-016: Platform-global cap changes always require two-person approval from separate actors and cannot be approved by the requester.
- FR-016A: Policy selection returns at most six active policies for a reservation: `tenant_all`, `tenant_provider`, `tenant_provider_action`, `platform_all`, `platform_provider`, and `platform_provider_action`.
- FR-016B: Enforcement evaluates all selected policies with logical AND. More specific rows do not override broader rows; a hard rejection by any selected tenant or platform policy denies the reservation unless the catalog row is an explicit fail-open or observe-only critical mode.
- FR-016C: Display precedence for inherited defaults is action, then provider, then all-provider; this precedence is only for UI explanation and default form values, never for bypassing a broader cap.
- FR-016D: For the same scope tuple and period type, active policy effective windows must not overlap. A scheduled policy may overlap only when its `effective_from` is at or after the active policy `effective_until`.
- FR-016E: Missing active `tenant_all` or `platform_all` period rows are launch blockers for blocking enforcement. Missing provider/action period rows are materialized synchronously during reserve when the policy exists; if materialization fails, optional blocking providers fail closed and critical observe-only/fail-open providers use the deferred metering rules.
- FR-016F: SQL uniqueness for nullable dimensions uses generated normalized columns: `tenant_key = coalesce(tenant_id, '00000000-0000-0000-0000-000000000000'::uuid)`, `provider_key_norm = coalesce(provider_key, '*')`, and `action_key_norm = coalesce(action_key, '*')`.
- FR-016G: Active policy rows require a unique index on `(scope_type, tenant_key, provider_key_norm, action_key_norm, period_type, effective_from)` and an exclusion constraint that prevents overlapping `[effective_from, effective_until)` ranges for the same normalized tuple.
- FR-016H: Active period rows require a unique index on `(scope_type, tenant_key, provider_key_norm, action_key_norm, period_type, period_key)`.

### Atomic Reservations

- FR-017: Every enforceable paid provider call must create a `cost_budget_reservation` before the outbound call.
- FR-018: Reservation uses one database transaction that locks all applicable `cost_budget_period` rows with `SELECT ... FOR UPDATE` or an equivalent atomic write predicate.
- FR-019: The hard-cap predicate is `consumed_paise + active_reserved_paise + estimate_paise <= hard_cap_paise` for each applicable budget period row.
- FR-020: Redis may cache spend for dashboards and estimates, but Redis must not decide hard-cap enforcement.
- FR-021: `reserveCost` requires the `Idempotency-Key` request header and the V2-004 shared `idempotency_record` with primary key `(tenant_id, scope, key)`; the CostGuard scope is `cost_guard.reserve_cost.v1`. The server computes `request_hash` in that shared record, and `cost_budget_reservation` must not store raw caller keys, request hashes, response bodies, or decide HTTP replay.
- FR-022: A duplicate `reserveCost` request with the same `Idempotency-Key` and matching V2-004 `request_hash` returns the V2-004 stored response. The same key with a different `request_hash` returns `409 idempotency.key_reuse` before CostGuard handler logic; an in-progress duplicate returns `409 idempotency.in_progress`.
- FR-023: A reservation has one of these states: `reserved`, `settled`, `released`, `expired_released`, `blocked`, `overridden_settled`, `failed_reconcile`.
- FR-023A: A denied hard-cap reservation always persists a `cost_budget_reservation` row in state `blocked` with `reserved_paise = 0`, attempted `estimate_paise`, `blocked_reason`, and the rejecting `budget_period_id` values. This row is an audit and business uniqueness record; it never authorizes a provider call and is not the idempotency replay/hash/response authority.
- FR-023B: A `blocked` row consumes the business uniqueness of its original `(tenant_id, provider_key, action_key, request_ref)` for the full meter retention period. Same-`request_ref` retries resolve to the existing blocked business outcome, even after cap changes, override approval, or period rollover; V2-004 `idempotency_record` remains the only HTTP replay authority while its record is retained.
- FR-023C: Retrying the logical user workflow after a cap increase, override, or period rollover requires the provider owner to issue a new opaque `request_ref` and new `Idempotency-Key` header and, when applicable, set `retry_of_reservation_id` to the blocked reservation. The old blocked row is never mutated to reserved.
- FR-023D: V2-004 idempotency record expiry does not permit reusing a retained `request_ref`. After CostGuard retention expiry the caller must still create a new `request_ref` before another provider side effect for that workflow because provider side effects must remain uniquely traceable.
- FR-024: Reservations have `expires_at`. Default TTL is 10 minutes for synchronous calls, 30 minutes for queued notifications, and provider-specific for long-running AI jobs.
- FR-025: Callers must settle or release reservations. The stale-reservation job releases expired reservations only when no settlement was recorded.

### Settlement and Meter Events

- FR-026: Settlement records actual units, actual cost paise, provider request id, provider response id, unit price version, billed/failure status, and settlement source.
- FR-027: If actual cost is less than estimate, the unused reserved paise is released.
- FR-028: If actual cost is greater than estimate, the ledger records the full actual cost even if it breaches a hard cap. The overrun increments `overrun_paise`, emits an alert, and blocks later calls.
- FR-029: Provider failures release reservations unless the catalog row says failed calls are billable.
- FR-030: Pre-consumption providers such as OTP may settle before enqueue to avoid lost-response undercounting.
- FR-031: `cost_meter_event` is append-only. Corrections use `cost_meter_adjustment_event` with signed positive or negative paise and a reason.
- FR-032: Meter rows must never store phone numbers, email addresses, street addresses, GPS coordinates, raw prompts, customer names, payment tokens, provider secrets, or raw support text.

### Provider Behavior Rules

- FR-033: AI calls are blocked when hard caps reject reserve. The caller returns a typed degraded response and exposes a manual workflow.
- FR-034: MapmyIndia calls are blocked when hard caps reject reserve. Address flows may use cache not older than 30 days or switch to manual address entry. Checkout delivery eligibility must fail closed if no authoritative zone/routing fallback is available.
- FR-035: Routing and ETA use the V2-014 boundary: self-hosted OSRM first, then Redis/H3 last-known-good or nearest-neighbor cache, then low-confidence/unavailable. If CostGuard accounts for OSRM cost telemetry, the fallback behavior must be `redis_h3_last_known_good_or_unavailable` or an equivalent V2-014-owned key; CostGuard must not introduce hosted OSRM, third-party routing, database-distance ETA, or map-matching fallback providers.
- FR-036: WhatsApp calls are blocked when their hard cap rejects reserve. Critical transactional notifications must attempt the registered fallback channel sequence from V2-011.
- FR-037: Transactional SMS calls are blocked when their hard cap rejects reserve unless the action is an OTP critical auth flow.
- FR-038: OTP SMS and voice calls default to fail-open only after CostGuard verifies a signed `auth_cost_gate_token` from V2-026. The token expires after 60 seconds and must include `tenant_id`, `auth_attempt_ref`, `risk_bucket`, `phone_hash`, `device_hash`, `rate_gate_decision`, `fraud_gate_decision`, `issued_at`, and `signature`.
- FR-038A: OTP fail-open is allowed only when `rate_gate_decision = allow`, `fraud_gate_decision = allow`, and `risk_bucket` is `low` or `medium`. `high`, `confirmed_attack`, missing, expired, or invalid tokens return `cost.auth_gate_required` or `cost.auth_gate_denied` and no provider call is made.
- FR-038B: CostGuard adds cost-specific fail-open velocity ceilings even when auth/fraud allow the attempt: at most 3 fail-open OTP sends per `phone_hash` per 15 minutes per tenant, 5 per `device_hash` per hour per tenant, 10 per tenant per 5 minutes, and 30 per tenant per hour. Exceeding any ceiling forces fail-closed and emits `CostOtpFailOpenActive`.
- FR-038C: The fail-open path must emit `cost.otp_fail_open.used.v1`, write an audit event, increment low-cardinality metrics without tenant labels, and surface the active state to owner/admin dashboards.
- FR-039: Tenants may opt into OTP fail-closed only through an owner action with fresh step-up, confirmation, and platform warning. Platform can force fail-closed during confirmed SMS bombing incidents with two-person approval and incident link.
- FR-040: Mailgun email blocks non-critical sends at hard cap. Legal, invoice, payment, and account-security notices must fall back to app inbox and operational alerting if all external channels are blocked.
- FR-041: Push notification cost rows are dimensioned by the delivery strategy chosen by V2-011. Direct FCM/APNs and Expo Push must use separate action keys if both are enabled.
- FR-042: Payment capture, refund, transfer, payment webhook handling, and money reconciliation must never be blocked by this spec. Those operations are recorded as observe-only cost events and remain governed by V2-012.
- FR-043: Payment status polling and bulk reconciliation may be throttled or deferred by cost guard only when V2-012 marks the operation as non-critical and replay-safe.
- FR-044: Required upload object writes, delivery proof, return evidence, KYC evidence, and compliance evidence must not be blocked by tenant cost caps. They are observed and protected by upload rate/security controls from V2-029.
- FR-045: Optional paid upload transforms, external scan providers, and high-volume egress jobs may be blocked or deferred when caps are reached.
- FR-046: 3PL quote calls drop the blocked provider from the shortlist. 3PL book calls must either use an approved fallback or fail the assignment step before customer promise changes.
- FR-047: 3PL cancel and webhook/status repair calls are observe-only if blocking them would leave orders unreconciled.
- FR-048: Support-provider sync may defer non-critical polling at hard cap, but must not leak raw PII to provider payloads or logs.

### Overrides

- FR-049: Override types are `temporary_amount`, `temporary_period`, `single_request`, and `observe_only_incident`.
- FR-050: Overrides require `cost.override.request`, fresh step-up, reason, expected spend impact, expiry, and target scope.
- FR-051: Overrides for hard-cap bypass require approval by a separate actor with `cost.override.approve`.
- FR-052: Platform-global overrides require one SRE approver and one finance or incident commander approver.
- FR-053: Overrides expire automatically. Maximum duration is 4 hours for incident overrides, 24 hours for tenant provider overrides, and one period for finance-approved cap changes.
- FR-054: Overrides cannot disable tenant isolation, audit logging, idempotency, provider signature verification, auth rate limits, or fraud controls.
- FR-055: Every override emits audit and outbox events and appears in admin and owner timelines.

### Tenant Notifications

- FR-056: Tenant notifications are emitted for soft cap reached, projected hard cap, hard cap reached, provider action blocked, provider degraded, override requested, override approved, override expired, budget changed, OTP fail-open active, and reconciliation drift requiring tenant attention.
- FR-057: Notification delivery uses V2-011 system-control templates and is exempt from tenant provider budgets to avoid recursive budget lockouts.
- FR-058: System-control notifications remain subject to platform-global abuse limits and SRE alerting.
- FR-059: Tenant hard-breach webhooks are signed with tenant-specific HMAC secrets and deduped by `(tenant_id, event_type, budget_period_id, provider_key, action_key)`.
- FR-060: Tenant webhook payloads include no PII and no provider secrets.
- FR-061: Tenant notifications are rate limited per severity: soft cap once per threshold per period, projected breach at most every 6 hours, hard breach every state transition, OTP fail-open every 15 minutes while active.

## Non-Functional Requirements

- Reservation p95 latency must be under 75 ms when budget period rows are hot and under 200 ms at p99 during normal provider traffic.
- Reservation correctness has priority over latency; hard-cap enforcement must use database atomicity.
- Cost ledger writes must be idempotent, replay-safe, and durable before provider side effects are considered complete. During CostGuard primary persistence outage, critical fail-open or observe-only callers may proceed only after writing the required owner-module deferred-meter outbox record.
- Ledger and budget tables must support at least 10 million meter events per month with monthly partitions and bounded tenant-scoped indexes.
- No metric label may include tenant id, request reference, provider response id, phone, email, address, prompt, or customer id.
- Cost guard outage behavior is provider-specific. Optional paid calls fail closed; critical auth and money/required evidence paths follow the explicit fail-open or observe-only rules above only when durable deferred metering is available.
- All public and admin APIs return RFC7807-style problem responses with stable `code`, `request_id`, and `correlation_id`.
- Owner and admin cost pages must load initial summary in under 1 second p95 for a tenant with 13 months of retained meter data.

## Domain Invariants

- Persisted money is integer paise. Rupees are display-only.
- A paid provider call that has blocking enforcement cannot leave Zapna before a reservation or approved override exists.
- Hard caps are enforced against consumed plus active reserved paise, not historical aggregation alone.
- Platform-global budgets are evaluated in addition to tenant budgets.
- Observe-only operations still create meter events.
- Critical money movement, legal obligations, auth OTP fail-open paths, and required evidence uploads cannot be silently blocked by a tenant budget.
- Fallbacks must be explicit and audited; callers cannot swallow cost guard errors.
- Tenant context comes from authenticated membership, server-owned object lookup, or trusted worker iteration. Queue payload tenant ids are verified by reloading the source object.
- Provider request references are opaque IDs and never carry PII.
- Budget changes never alter historical meter events.
- Corrections are append-only adjustments with reason, actor, and approval where required.
- Admin and owner capabilities are checked by capability name, not role string.
- Self-approval and same-actor request/approve flows are denied.
- Alerts and dashboards are launch-blocking; a cap without alerting is not production-ready.

## Source of Truth and Write Paths

Cost and quota enforcement source of truth:

| Domain | Source of truth | Write path | Read path | Rollback behavior |
|---|---|---|---|---|
| Provider/action catalog | `cost_provider_catalog` plus V2-051 event schema keys | Admin catalog change request, approval, migration seed | CostGuard SDK, admin catalog API | Add new catalog version or retire active row; never rewrite historical version. |
| Unit prices | `cost_unit_price` effective-dated rows | Finance-approved price change with audit | Estimator library and reconciliation | Add corrected price version; historical meter rows keep original `unit_price_id`. |
| Budget policy | `cost_budget_policy` | Owner/admin budget mutation with version and approval controls | Owner/admin APIs and period materializer | Revert by new policy version; historical periods are not rewritten except approved adjustment. |
| Budget state | `cost_budget_period` | Reserve, settle, release, adjustment apply, verifier recompute | CostGuard enforcement and dashboards | Switch enforcement to observe-only; keep periods and run verifier/reconciliation. |
| Reservation state | `cost_budget_reservation` | CostGuard `reserveCost`, `settleCost`, `releaseCost`, stale reaper | Provider-owner modules, support/admin timelines | Terminal rows are immutable; repair uses adjustment or reconciliation state, not mutation. |
| Meter ledger | `cost_meter_event` and `cost_meter_adjustment_event` | Settlement, observe-only import, approved adjustment | Finance, admin, owner safe aggregates | Append compensating adjustment; never update or delete meter events. |
| Deferred metering | Owner-module `cost_deferred_meter_outbox` plus CostGuard import status | Critical owner module before provider side effect during CostGuard outage | SRE/admin outage dashboard | Import when CostGuard recovers; unresolved records block hard-enforcement rollout. |
| Rollout mode | V2-048 flags named in this spec | SRE/admin approved flag change | CostGuard SDK cached flag evaluation | Emergency flag forces observe-only within propagation SLO; meter/audit writes stay active. |

All state-changing writes emit V2-052 audit events with actor or service principal, tenant, capability, target id, before/after where applicable, reason, request id, `idempotency_record_ref_hash` when applicable, approval ids, and result. Tenant-scoped reads use RLS plus capability checks. Cross-tenant admin reads require purpose-bound application functions and case or reason capture.

## Data Model

All tenant-scoped tables use RLS. Platform-global rows are accessible only through purpose-bound admin capabilities and audited application functions, not broad interactive RLS bypass.

### `cost_provider_catalog`

| Field | Type | Required | Notes |
|---|---|---:|---|
| `provider_key` | text | yes | Stable key such as `ai-gateway`. |
| `action_key` | text | yes | Stable action key unique within provider. |
| `catalog_version` | integer | yes | Incremented on behavior-changing edits. |
| `owner_spec_id` | text | yes | Example `V2-011`. |
| `owner_module` | text | yes | Code module that must call cost guard. |
| `billing_unit` | text | yes | `call`, `message`, `segment`, `1000_tokens`, `gb`, `transform`, etc. |
| `billing_timing` | enum | yes | `pre_consume`, `pre_reserve_post_settle`, `post_observe`. |
| `default_estimator_id` | enum | yes | One of the estimator ids in this spec. |
| `estimator_params_json` | jsonb | yes | Immutable safe parameters such as fixture values; no executable logic. |
| `enforcement_mode` | enum | yes | `block`, `fallback`, `fail_open_critical_auth`, `observe_only_critical_money`, `observe_only_required_evidence`, `observe_only_operational`, `defer_non_critical`. |
| `fallback_behavior` | text | yes | Machine key that maps to owner module behavior. |
| `meter_cost_even_if_failed` | boolean | yes | True only if provider bills failed attempts. |
| `requires_budget` | boolean | yes | False only for observe-only or zero-cost operational rows. |
| `price_seed_source` | enum | yes | `finance_contract_seed_required`, `invoice_backed_seed_required`, `zero_cost_seed_until_paid_provider_configured`, `manual_finance_seed_required`. |
| `rollout_status` | enum | yes | `pilot_blocking_candidate`, `pilot_observe_only`, `pilot_fail_open_guarded`, `seeded_inactive_owner_deferred`, `seeded_inactive_until_configured`. |
| `active` | boolean | yes | Inactive keys cannot be newly reserved. |
| `introduced_at`, `retired_at` | timestamptz | yes/no | Compatibility window for generated clients and historical settlement. |
| `created_at`, `updated_at` | timestamptz | yes | Audit also records actor and reason. |

Primary key: `(provider_key, action_key, catalog_version)`.

Active uniqueness: one active row per `(provider_key, action_key)`.

### `cost_unit_price`

| Field | Type | Required | Notes |
|---|---|---:|---|
| `id` | uuid | yes | Primary key. |
| `provider_key`, `action_key` | text | yes | FK to active catalog key. |
| `currency` | text | yes | `INR` in v1. |
| `unit_price_paise` | bigint | yes | Non-negative. |
| `minimum_billable_paise` | bigint | yes | Non-negative provider minimum used by estimators; default 0. |
| `pricing_source` | enum | yes | `contract`, `invoice`, `manual_finance`, `provider_api`, `zero_cost`. |
| `effective_from`, `effective_until` | timestamptz | yes/no | No overlapping active ranges per provider/action. |
| `approved_by_actor_id` | uuid | yes | Finance/platform approval. |
| `approval_event_id` | uuid | yes | Links to approval audit. |

### `cost_budget_policy`

Defines desired caps and ceilings. Period instances are materialized into `cost_budget_period`.

| Field | Type | Required | Notes |
|---|---|---:|---|
| `id` | uuid | yes | Primary key. |
| `scope_type` | enum | yes | `tenant_all`, `tenant_provider`, `tenant_provider_action`, `platform_all`, `platform_provider`, `platform_provider_action`. |
| `tenant_id` | uuid | no | Null only for platform scopes. |
| `provider_key` | text | no | Null for all-provider scopes. |
| `action_key` | text | no | Null unless action-scoped. |
| `period_type` | enum | yes | `day`, `month`, `custom_window`. |
| `timezone` | text | yes | Pilot default `Asia/Kolkata`. |
| `soft_cap_paise` | bigint | yes | `>= 0`. |
| `hard_cap_paise` | bigint | yes | `>= soft_cap_paise`. |
| `tenant_ceiling_paise` | bigint | no | Tenant max raise without platform finance approval. |
| `status` | enum | yes | `active`, `scheduled`, `retired`. |
| `version` | integer | yes | Optimistic concurrency token. |
| `effective_from`, `effective_until` | timestamptz | yes/no | Cap version range. |
| `tenant_key`, `provider_key_norm`, `action_key_norm` | generated | yes | Normalized nullable dimensions used by unique and exclusion constraints. |

Required constraints:

- `tenant_id is not null` for `tenant_*` scopes and null for `platform_*` scopes.
- `provider_key is null` only for `*_all`; `action_key is null` only for all-provider and provider scopes.
- Unique index on `(scope_type, tenant_key, provider_key_norm, action_key_norm, period_type, effective_from)`.
- Exclusion constraint prevents overlapping `[effective_from, effective_until)` ranges for the same normalized tuple when `status in ('active', 'scheduled')`.

### `cost_budget_period`

Materialized budget row used for enforcement.

| Field | Type | Required | Notes |
|---|---|---:|---|
| `id` | uuid | yes | Primary key. |
| `policy_id` | uuid | yes | FK to policy version. |
| `scope_type`, `tenant_id`, `provider_key`, `action_key`, `period_type` | same as policy | yes/no | Copied for lock locality. |
| `period_key` | text | yes | Example `2026-06-13` or `2026-06`. |
| `period_start_at`, `period_end_at` | timestamptz | yes | UTC boundaries. |
| `soft_cap_paise`, `hard_cap_paise` | bigint | yes | Copied from policy. |
| `consumed_paise` | bigint | yes | Settled billed cost plus adjustments. |
| `active_reserved_paise` | bigint | yes | Sum of active reservations. |
| `overrun_paise` | bigint | yes | Settled actual cost above reserved/hard cap. |
| `status` | enum | yes | `ok`, `soft_breached`, `projected_hard_breach`, `hard_breached`, `override_active`, `closed`. |
| `last_recomputed_at` | timestamptz | no | Verification aggregation timestamp. |
| `version` | integer | yes | Incremented on reserve/settle/release. |
| `tenant_key`, `provider_key_norm`, `action_key_norm` | generated | yes | Normalized nullable dimensions used by unique constraints. |

Unique index: `(scope_type, tenant_key, provider_key_norm, action_key_norm, period_type, period_key)`.

### `cost_budget_reservation`

| Field | Type | Required | Notes |
|---|---|---:|---|
| `id` | uuid | yes | Reservation id. |
| `tenant_id` | uuid | yes | Tenant for the provider call. |
| `provider_key`, `action_key` | text | yes | Catalog key. |
| `request_ref` | text | yes | Opaque caller reference. |
| `caller_module` | text | yes | Owner module. |
| `idempotency_record_scope` | text | yes | V2-004 scope reference, normally `cost_guard.reserve_cost.v1`; retained for support correlation only. |
| `idempotency_record_ref_hash` | text | yes | Safe hash reference to the V2-004 `(tenant_id, scope, key)` row; no raw caller key and no `request_hash`. |
| `estimate_units` | numeric(14,4) | yes | Non-negative. |
| `estimate_paise` | bigint | yes | Non-negative. |
| `reserved_paise` | bigint | yes | Same as estimate unless override changes amount. |
| `settled_units` | numeric(14,4) | no | Actual units. |
| `settled_paise` | bigint | no | Actual cost. |
| `released_paise` | bigint | yes | Released unused reserve. |
| `overrun_paise` | bigint | yes | Actual above reserve. |
| `state` | enum | yes | Reservation states listed above. |
| `enforcement_mode` | enum | yes | Copied from catalog. |
| `override_id` | uuid | no | If allowed by override. |
| `retry_of_reservation_id` | uuid | no | Links a later attempt to a prior blocked reservation. |
| `blocked_reason` | enum | no | `tenant_hard_cap`, `platform_hard_cap`, `missing_period`, `price_missing`, `auth_gate_denied`, `persistence_unavailable`. Required for `blocked`. |
| `denied_budget_period_ids` | uuid[] | no | Period rows that rejected the reservation. Required for cap-denied `blocked`. |
| `expires_at` | timestamptz | yes | Stale release threshold. |
| `created_at`, `blocked_at`, `settled_at`, `released_at` | timestamptz | yes/no | Lifecycle timestamps. |

Unique index: `(tenant_id, provider_key, action_key, request_ref)`.

### `cost_meter_event`

| Field | Type | Required | Notes |
|---|---|---:|---|
| `id` | uuid | yes | Primary key. |
| `tenant_id` | uuid | yes | RLS key. |
| `reservation_id` | uuid | no | Null only for observe-only post events with no reservation. |
| `provider_key`, `action_key` | text | yes | Catalog key. |
| `catalog_version`, `unit_price_id` | integer/uuid | yes/no | Price source. |
| `request_ref` | text | yes | Opaque reference. |
| `provider_request_id`, `provider_response_id` | text | no | Opaque provider IDs only. |
| `units` | numeric(14,4) | yes | Non-negative. |
| `cost_paise` | bigint | yes | Non-negative for meter event. |
| `billing_result` | enum | yes | `billed_success`, `billed_failure`, `not_billed_released`, `zero_cost`, `deferred_imported`. |
| `occurred_at`, `recorded_at` | timestamptz | yes | Provider time and platform time. |
| `metadata_json` | jsonb | yes | Safe IDs only; schema-owned by provider catalog. |

Monthly partitions by `recorded_at`. Retention follows V2-052; v1 keeps 13 months hot and archives older partitions if legally allowed.

### `cost_meter_adjustment_event`

Append-only correction ledger. This is the only place signed corrections are stored; `cost_meter_event.cost_paise` remains non-negative.

| Field | Type | Required | Notes |
|---|---|---:|---|
| `id` | uuid | yes | Primary key. |
| `tenant_id` | uuid | yes | RLS key. |
| `source_meter_event_id` | uuid | no | Meter event being corrected, if one exists. |
| `recon_run_id` | uuid | no | Reconciliation run that discovered the correction. |
| `budget_period_id` | uuid | yes | Period whose counters will be recomputed. |
| `provider_key`, `action_key` | text | yes | Catalog key. |
| `request_ref` | text | no | Opaque reference when correction is request-specific. |
| `adjustment_units` | numeric(14,4) | no | Signed unit correction when applicable. |
| `adjustment_paise` | bigint | yes | Signed non-zero paise correction. |
| `reason_code` | enum | yes | `invoice_drift`, `duplicate_meter`, `missed_deferred_meter`, `provider_credit`, `provider_surcharge`, `manual_finance_correction`. |
| `state` | enum | yes | `requested`, `approved`, `applied`, `rejected`. |
| `requested_by_actor_id`, `approved_by_actor_id`, `applied_by_actor_id` | uuid | yes/no | Separate requester/approver for all manual corrections. |
| `audit_event_id`, `approval_event_id` | uuid | yes/no | V2-052 audit linkage. |
| `applied_at`, `recorded_at` | timestamptz | yes/no | Application and ledger timestamps. |
| `metadata_json` | jsonb | yes | Safe IDs only; no provider secrets or raw PII. |

Adjustment lifecycle:

1. Finance or SRE creates `requested` with reason, source evidence, signed `adjustment_paise`, and target period.
2. A separate approver with `cost.adjustment.approve` approves or rejects. Self-approval is denied.
3. Applying an approved adjustment atomically inserts the adjustment event, recomputes `cost_budget_period.consumed_paise`, evaluates threshold state, links the audit event, and emits `cost.adjustment.applied.v1`.
4. Reversal is another signed adjustment with `reason_code = manual_finance_correction`; applied rows are never edited or deleted.

Monthly partitions use `recorded_at`. Reconciliation treats applied adjustments as part of metered totals for the adjusted period and separately reports gross meter, net adjustment, and net metered paise.

### Owner-Module `cost_deferred_meter_outbox`

Provider-owning modules that contain critical fail-open or observe-only flows must create a local durable outbox with this schema before making a paid provider call when CostGuard primary persistence is unavailable. The table may live in the owning module schema, but the schema and importer contract are owned by V2-049.

| Field | Type | Required | Notes |
|---|---|---:|---|
| `id` | uuid | yes | Primary key. |
| `tenant_id` | uuid | yes | Tenant context verified from source object. |
| `provider_key`, `action_key` | text | yes | Catalog key. |
| `request_ref` | text | yes | Opaque reference; unique per provider side effect. |
| `caller_module` | text | yes | Owner module. |
| `critical_mode` | enum | yes | `fail_open_critical_auth`, `observe_only_critical_money`, `observe_only_required_evidence`, `observe_only_operational`. |
| `estimate_units`, `estimate_paise` | numeric(14,4)/bigint | yes | Best known estimate at call time. |
| `actual_units`, `actual_paise` | numeric(14,4)/bigint | no | Filled when provider response is known. |
| `billing_result` | enum | yes | Same values allowed by `cost_meter_event`, except `deferred_imported`. |
| `auth_cost_gate_token_hash` | text | no | Required for OTP fail-open; token body is not stored. |
| `provider_request_id`, `provider_response_id` | text | no | Opaque ids only. |
| `metadata_json` | jsonb | yes | Safe IDs only. |
| `state` | enum | yes | `pending`, `imported`, `failed_terminal`, `superseded`. |
| `attempt_count`, `last_attempt_at`, `created_at` | integer/timestamptz | yes/no | Import retry metadata. |

The `cost-deferred-meter-importer` imports pending records into `cost_meter_event` with `billing_result = deferred_imported`, emits `cost.deferred_meter.imported.v1`, and marks the owner outbox record `imported`. Pending deferred records older than 5 minutes page SRE; pending records older than 24 hours block hard-enforcement rollout for the provider/action.

### `cost_budget_alert`

| Field | Type | Required | Notes |
|---|---|---:|---|
| `id` | uuid | yes | Primary key. |
| `budget_period_id` | uuid | yes | FK to period. |
| `tenant_id` | uuid | no | Null for platform-global. |
| `severity` | enum | yes | `info`, `soft`, `projected`, `hard`, `p1`, `p0`. |
| `alert_key` | text | yes | Dedupe key. |
| `event_type` | text | yes | Registered event name. |
| `fired_at` | timestamptz | yes | Timestamp. |
| `notification_state` | enum | yes | `pending`, `sent`, `failed_retryable`, `failed_terminal`, `suppressed`. |
| `payload_json` | jsonb | yes | No PII. |

Unique index: `(budget_period_id, alert_key)`.

### `cost_override`

| Field | Type | Required | Notes |
|---|---|---:|---|
| `id` | uuid | yes | Primary key. |
| `scope_type`, `tenant_id`, `provider_key`, `action_key` | same as budget | yes/no | Override target. |
| `override_type` | enum | yes | Listed above. |
| `amount_paise` | bigint | no | For amount override. |
| `request_ref` | text | no | For single request override. |
| `state` | enum | yes | `requested`, `approved`, `active`, `expired`, `revoked`, `rejected`. |
| `requested_by_actor_id`, `approved_by_actor_id`, `revoked_by_actor_id` | uuid | yes/no | Separate actors for approve. |
| `reason`, `ticket_ref`, `incident_ref` | text | yes/no | Reason is always required. |
| `starts_at`, `expires_at` | timestamptz | yes | Bounded validity. |

### `cost_recon_run`

| Field | Type | Required | Notes |
|---|---|---:|---|
| `id` | uuid | yes | Primary key. |
| `provider_key` | text | yes | Provider. |
| `period_start_at`, `period_end_at` | timestamptz | yes | Invoice window. |
| `invoice_source` | enum | yes | `provider_api`, `manual_upload`, `manual_entry`. |
| `metered_paise`, `invoice_paise`, `drift_paise` | bigint | yes | Signed drift allowed. |
| `drift_pct_bps` | integer | yes | Basis points. |
| `status` | enum | yes | `ok`, `investigate`, `blocked_enforcement`, `manual_required`, `closed`. |
| `owner_actor_id` | uuid | no | Finance owner if investigation. |
| `notes` | text | no | No PII. |

## API Contract

All routes use `/v1`. All list routes use cursor pagination, server-owned filter allowlists, and deterministic sort keys. All mutation routes require the `Idempotency-Key` request header, expected version where applicable, and return stable problem codes. Mutations use only V2-004 `idempotency_record` for HTTP replay, `request_hash`, and stored responses; JSON bodies do not carry idempotency fields.

### Internal Cost Guard Service API

CostGuard is an internal Go package/service boundary under `services/core`. Go core backend callers use the package/service boundary directly; other backend services use an internal HTTP endpoint. It is not exposed to customer, owner, or operator clients, and it must not be implemented outside the Go core runtime.

Common schema rules:

- JSON field names are snake_case. UUIDs are strings. Timestamps are RFC3339 UTC strings. Paise fields are signed or unsigned int64 as defined below.
- `provider_key`, `action_key`, `enforcement_mode`, `fallback_behavior`, `billing_result`, and event names must match the catalog/enums in this spec.
- Requests with `metadata_json` are rejected unless the provider catalog metadata schema allowlists every key and value type.
- All state-changing responses include `request_id`, `correlation_id`, `audit_event_id` when an audit event is produced, and `outbox_event_ids` after commit.

`reserveCost` idempotency uses required header `Idempotency-Key`, V2-004 scope `cost_guard.reserve_cost.v1`, and server-computed `request_hash` in `idempotency_record`. The JSON request body contains no idempotency fields. `cost_budget_reservation` may store only `idempotency_record_scope` and `idempotency_record_ref_hash` for support correlation.

`reserveCost` request schema:

| Field | Type | Required | Notes |
|---|---|---:|---|
| `tenant_id` | uuid string | yes | Server-verified tenant, not trusted from client payloads. |
| `provider_key`, `action_key` | string | yes | Active catalog key. |
| `request_ref` | string | yes | Opaque provider-owner reference, max 128 chars, no PII. |
| `caller_module` | string | yes | Must match catalog `owner_module`. |
| `estimate_units` | decimal string | yes | Non-negative, 4 decimal places max. |
| `estimate_paise` | int64 | yes | Non-negative estimator result. |
| `override_id` | uuid string | no | Required when bypassing a hard cap. |
| `auth_cost_gate_token` | string | no | Required only for OTP fail-open. |
| `metadata_json` | object | yes | Safe opaque IDs only. |

`reserveCost` success schema:

| Field | Type | Required | Notes |
|---|---|---:|---|
| `reservation_id` | uuid string | yes | Persisted reservation or blocked row id. |
| `state` | enum | yes | `reserved` or `blocked` for reserve responses. |
| `decision` | enum | yes | `allowed`, `blocked`, `observe_only_allowed`, `fail_open_allowed`. |
| `effective_enforcement_mode` | enum | yes | Catalog mode or approved override mode. |
| `estimate_paise`, `reserved_paise` | int64 | yes | `reserved_paise = 0` for blocked. |
| `budget_periods` | array | yes | Items contain `budget_period_id`, `scope_type`, `hard_cap_paise`, `consumed_paise`, `active_reserved_paise`, `decision`. |
| `blocked_reason` | enum | no | Required when `state = blocked`. |
| `retry_requires_new_request_ref` | boolean | yes | Always true for `blocked`. |
| `outbox_event_ids` | uuid string array | yes | Empty only when no event emitted. |

Example `reserveCost` blocked response:

```json
{
  "reservation_id": "11111111-1111-1111-1111-111111111111",
  "state": "blocked",
  "decision": "blocked",
  "effective_enforcement_mode": "block",
  "estimate_paise": 600,
  "reserved_paise": 0,
  "budget_periods": [
    {
      "budget_period_id": "22222222-2222-2222-2222-222222222222",
      "scope_type": "tenant_provider_action",
      "hard_cap_paise": 10000,
      "consumed_paise": 9800,
      "active_reserved_paise": 100,
      "decision": "hard_cap_exceeded"
    }
  ],
  "blocked_reason": "tenant_hard_cap",
  "retry_requires_new_request_ref": true,
  "outbox_event_ids": ["33333333-3333-3333-3333-333333333333"]
}
```

`settleCost` request schema:

| Field | Type | Required | Notes |
|---|---|---:|---|
| `reservation_id` | uuid string | yes for reserved calls | Not used for pure observe-only import. |
| `observe_only_request_ref` | string | no | Required when there was no reservation. |
| `actual_units` | decimal string | yes | Non-negative. |
| `actual_paise` | int64 | yes | Non-negative. |
| `provider_request_id`, `provider_response_id` | string | no | Opaque provider ids. |
| `billing_result` | enum | yes | `billed_success`, `billed_failure`, `not_billed_released`, `zero_cost`, `deferred_imported`. |
| `unit_price_id` | uuid string | no | Required for billable settlement. |
| `metadata_json` | object | yes | Safe metadata only. |

`settleCost` success schema returns `meter_event_id`, `reservation_state`, `settled_paise`, `released_paise`, `overrun_paise`, `period_statuses[]`, `outbox_event_ids[]`, and `audit_event_id` when the settlement was manual or deferred.

`releaseCost` request schema contains required `reservation_id`, `release_reason` enum (`provider_not_called`, `provider_not_billable`, `caller_cancelled`, `stale_expired`, `manual_repair`), optional `metadata_json`, and required idempotency headers. Success returns `reservation_id`, `state = released` or `expired_released`, `released_paise`, `period_statuses[]`, and `outbox_event_ids[]`.

`observeCost` request schema contains required `tenant_id`, `provider_key`, `action_key`, `request_ref`, `caller_module`, `units`, `cost_paise`, `billing_result`, `metadata_json`, and optional `deferred_outbox_id`. It is accepted only for catalog modes `observe_only_critical_money`, `observe_only_required_evidence`, `observe_only_operational`, or imported deferred records. Success returns `meter_event_id`, `period_statuses[]`, and `outbox_event_ids[]`.

| Operation | Caller | Request | Success | Errors |
|---|---|---|---|---|
| `reserveCost` | Provider-owning modules | Header `Idempotency-Key`; body tenant_id, provider_key, action_key, request_ref, estimate_units, estimate_paise, caller_module, metadata_json | reservation id, state, effective caps, warnings | `cost.provider_unknown`, `cost.price_missing`, `cost.estimate_invalid`, `cost.hard_cap_exceeded`, `cost.platform_hard_cap_exceeded`, `cost.override_required`, `cost.guard_unavailable`, `cost.auth_gate_required`, `cost.auth_gate_denied`, `tenant.scope_mismatch`, `idempotency.key_missing`, `idempotency.in_progress`, `idempotency.key_reuse` |
| `settleCost` | Provider-owning modules/workers | reservation_id or observe-only request_ref, actual_units, actual_paise, provider ids, billing_result, metadata_json | meter event id, period statuses, released/overrun paise | `cost.reservation_not_found`, `cost.reservation_terminal`, `cost.settlement_invalid`, `cost.metadata_rejected` |
| `releaseCost` | Provider-owning modules/workers | reservation_id, release_reason | released state and paise | `cost.reservation_not_found`, `cost.reservation_terminal` |
| `observeCost` | Observe-only critical flows | tenant_id, provider_key, action_key, request_ref, units, cost_paise, billing_result | meter event id | `cost.provider_unknown`, `cost.guard_unavailable`, `cost.deferred_meter_unavailable`, `cost.metadata_rejected` |

### Admin APIs

| Method | Path | Capability | Purpose |
|---|---|---|---|
| GET | `/v1/admin/cost/providers` | `cost.provider_catalog.read` | List provider/action catalog, enforcement modes, owners, and price versions. |
| POST | `/v1/admin/cost/providers/{provider_key}/actions/{action_key}/changes` | `cost.provider_catalog.write` | Request provider catalog or price change. |
| POST | `/v1/admin/cost/provider-change-requests/{id}/approve` | `cost.provider_catalog.approve` | Approve catalog or price change. |
| GET | `/v1/admin/cost/budgets` | `cost.budget.read` | List tenant and platform budgets with filters. |
| GET | `/v1/admin/cost/budgets/{budget_policy_id}` | `cost.budget.read` | Budget policy, current periods, alerts, overrides, history. |
| POST | `/v1/admin/cost/budget-change-requests` | `cost.budget.write` | Request cap changes. |
| POST | `/v1/admin/cost/budget-change-requests/{id}/approve` | `cost.budget.approve` | Approve cap changes requiring second actor. |
| POST | `/v1/admin/cost/overrides` | `cost.override.request` | Request temporary override. |
| POST | `/v1/admin/cost/overrides/{id}/approve` | `cost.override.approve` | Approve temporary override. |
| POST | `/v1/admin/cost/overrides/{id}/revoke` | `cost.override.revoke` | Revoke active override. |
| GET | `/v1/admin/cost/meter-events` | `cost.meter.read` | Search safe meter events by tenant/provider/action/time. |
| GET | `/v1/admin/cost/reconciliation-runs` | `cost.reconcile.read` | List provider invoice reconciliation runs. |
| POST | `/v1/admin/cost/reconciliation-runs` | `cost.reconcile.write` | Start manual reconciliation or enter manual invoice data. |
| POST | `/v1/admin/cost/test-tenant-webhook` | `cost.webhook.test` | Send signed test event to tenant webhook. |

### Owner APIs

| Method | Path | Capability | Purpose |
|---|---|---|---|
| GET | `/v1/owner/cost/summary` | `cost.tenant.read` | Tenant current spend, projections, cap states, alerts. |
| GET | `/v1/owner/cost/providers/{provider_key}` | `cost.tenant.read` | Provider drilldown by action and period. |
| PATCH | `/v1/owner/cost/budgets/{budget_policy_id}` | `cost.tenant_budget.write` | Lower caps or request allowed raise. |
| GET | `/v1/owner/cost/alerts` | `cost.tenant.read` | Alert timeline. |
| PUT | `/v1/owner/cost/notification-settings` | `cost.notification_settings.write` | Configure recipients and webhook URL. |
| POST | `/v1/owner/cost/test-webhook` | `cost.notification_settings.write` | Send signed test webhook. |
| POST | `/v1/owner/cost/otp-fail-closed-opt-in` | `cost.tenant_budget.write` plus fresh step-up | Opt into OTP fail-closed with confirmation. |

### External API Schema Registry

| Schema | Producer | Consumer | Required fields | Error behavior | Privacy |
|---|---|---|---|---|---|
| `CostSummaryResponse.v1` | Cost API | Owner/admin UI | `tenant_id`, `period_type`, `period_key`, `currency`, `generated_at`, `ledger_watermark_at`, `verifier_watermark_at`, `data_age_seconds`, `providers[]`, `alerts[]`, `active_overrides[]` | Stale data returns 200 with `stale=true`; unavailable returns `503 cost.summary_unavailable`. | Owner sees own tenant only; admin tenant ids require capability and reason. |
| `ProviderDrilldownResponse.v1` | Cost API | Owner/admin UI | `provider_key`, `actions[]`, `blocked_reservations[]`, `degraded_events[]`, `invoice_drift`, `pagination` | Unknown provider returns `404 cost.provider_unknown` without cross-tenant leakage. | No raw provider payloads or PII. |
| `BudgetPolicyMutationRequest.v1` | Owner/admin UI | Cost API | `scope_type`, `tenant_id`, `provider_key`, `action_key`, `period_type`, `soft_cap_paise`, `hard_cap_paise`, `effective_from`, `reason`, `expected_version` | Version conflict returns `409 cost.budget_version_conflict`; approval requirement returns `202` with `approval_request_id`. | Reason text is audit-visible and must not contain PII. |
| `CatalogChangeRequest.v1` | Admin UI | Cost API | `provider_key`, `action_key`, `catalog_version`, changed catalog fields, `reason`, `expected_version` | Blocking mode changes return `202` pending approval. Invalid estimator returns `422 cost.estimator_unknown`. | No provider credentials. |
| `OverrideRequest.v1` | Owner/admin UI | Cost API | `scope_type`, target dimensions, `override_type`, `amount_paise` or `request_ref`, `starts_at`, `expires_at`, `reason`, `ticket_ref` or `incident_ref` | Missing approval returns `202`; self-approval returns `403 cost.self_approval_denied`. | Visible in timelines with safe reason only. |
| `AdjustmentRequest.v1` | Finance/admin UI | Cost API | `tenant_id`, `provider_key`, `action_key`, `budget_period_id`, `adjustment_paise`, `reason_code`, `source_reference`, `reason` | Always returns `202` pending separate approval; invalid sign or period returns `422 cost.adjustment_invalid`. | Source reference must be opaque attachment or ticket id. |
| `WebhookSettingsRequest.v1` | Owner UI | Cost API | `webhook_url`, `enabled_event_types[]`, `secret_rotation_mode`, `expected_version` | Invalid URL returns `422 cost.webhook_url_invalid`; stale version returns `409 cost.budget_version_conflict`. | Secret returned only once on create/rotate. |

All list responses use `items[]`, `next_cursor`, `sort`, `filters_applied`, `generated_at`, `ledger_watermark_at`, and `data_age_seconds`. Cursor tokens are opaque, tenant-scoped, expire after 15 minutes, and include no filter values in plaintext.

### Error Codes

Minimum stable error codes:

- `cost.provider_unknown`
- `cost.provider_inactive`
- `cost.estimate_invalid`
- `cost.hard_cap_exceeded`
- `cost.platform_hard_cap_exceeded`
- `cost.soft_cap_alerted`
- `cost.override_required`
- `cost.override_expired`
- `idempotency.key_missing`
- `idempotency.in_progress`
- `idempotency.key_reuse`
- `cost.reservation_not_found`
- `cost.reservation_terminal`
- `cost.settlement_invalid`
- `cost.metadata_rejected`
- `cost.price_missing`
- `cost.budget_version_conflict`
- `cost.approval_required`
- `cost.self_approval_denied`
- `cost.tenant_ceiling_exceeded`
- `cost.critical_flow_observe_only`
- `cost.guard_unavailable`
- `cost.deferred_meter_unavailable`
- `cost.auth_gate_required`
- `cost.auth_gate_denied`
- `cost.adjustment_invalid`
- `cost.webhook_url_invalid`

## Events, Analytics, and Webhooks

All outbox events use this envelope: `event_id` uuid, `event_type` string, `schema_version` integer, `occurred_at` RFC3339 UTC, `producer = cost_guard`, `tenant_id` uuid or null, `correlation_id`, `request_id`, `idempotency_record_ref_hash` when applicable, and `payload` object. Event payloads contain no raw PII, provider secrets, prompts, support text, addresses, GPS coordinates, phone numbers, emails, payment identifiers, or upload object keys.

| Event type | Producer | Consumers | Payload schema | Error behavior | Owner |
|---|---|---|---|---|---|
| `cost.budget.changed.v1` | Cost API | Owner/admin UI, audit timeline, analytics, notification worker | `budget_policy_id`, `scope_type`, `tenant_id`, `provider_key`, `action_key`, `period_type`, `old_soft_cap_paise`, `new_soft_cap_paise`, `old_hard_cap_paise`, `new_hard_cap_paise`, `effective_from`, `effective_until`, `approval_event_id`, `audit_event_id`, `change_reason_code` | Outbox retry until delivered; duplicate consumers dedupe by `event_id`. | Platform/SRE plus Finance for price/cap approvals. |
| `cost.reservation.blocked.v1` | CostGuard reserve | Provider owner, owner/admin UI, analytics | `reservation_id`, `tenant_id`, `provider_key`, `action_key`, `request_ref_hash`, `estimate_paise`, `blocked_reason`, `budget_period_ids[]`, `retry_requires_new_request_ref` | Provider owner must not call provider; UI may show delayed within dashboard freshness SLO. | Platform/SRE. |
| `cost.threshold.crossed.v1` | Threshold evaluator | Notification worker, tenant webhook dispatcher, owner/admin UI | `budget_period_id`, `scope_type`, `tenant_id`, `provider_key`, `action_key`, `threshold_type`, `soft_cap_paise`, `hard_cap_paise`, `consumed_paise`, `active_reserved_paise`, `projected_paise`, `severity` | Notification failures do not roll back ledger; DLQ alerts. | Platform/SRE. |
| `cost.provider.degraded.v1` | Provider owner through CostGuard | Owner/admin UI, support timeline, analytics | `tenant_id`, `provider_key`, `action_key`, `fallback_behavior`, `reservation_id`, `request_ref_hash`, `degraded_reason`, `user_visible` boolean | Provider owner must return typed degraded response to caller. | Provider-owning spec. |
| `cost.otp_fail_open.used.v1` | CostGuard OTP path | SRE alerting, owner/admin UI, auth/fraud analytics | `tenant_id`, `provider_key`, `action_key`, `auth_attempt_ref_hash`, `risk_bucket`, `velocity_bucket`, `fail_open_count_window`, `audit_event_id` | Missing/invalid auth token blocks provider call; event delivery retry does not retry OTP. | V2-026 and Platform/SRE. |
| `cost.override.state_changed.v1` | Cost API | Owner/admin UI, audit timeline, notification worker | `override_id`, `scope_type`, `tenant_id`, `provider_key`, `action_key`, `override_type`, `old_state`, `new_state`, `starts_at`, `expires_at`, `approved_by_actor_id`, `audit_event_id` | Consumers dedupe by `override_id` plus `new_state`. | Platform/SRE. |
| `cost.adjustment.applied.v1` | Adjustment apply transaction | Finance, admin UI, budget verifier, analytics | `adjustment_event_id`, `tenant_id`, `provider_key`, `action_key`, `budget_period_id`, `adjustment_paise`, `reason_code`, `recon_run_id`, `audit_event_id` | Budget verifier recomputes period if consumer lag exceeds 5 minutes. | Finance plus Platform/SRE. |
| `cost.estimator.underestimated.v1` | Settlement transaction | Finance, SRE, provider owner | `tenant_id`, `provider_key`, `action_key`, `reservation_id`, `estimate_paise`, `actual_paise`, `overrun_paise`, `unit_price_id`, `estimator_id` | Does not roll back settlement; opens estimator review when threshold is met. | Platform/SRE plus provider owner. |
| `cost.reconciliation.completed.v1` | Reconciliation job | Finance, SRE, admin UI, analytics | `recon_run_id`, `provider_key`, `period_start_at`, `period_end_at`, `metered_paise`, `adjustment_paise`, `invoice_paise`, `drift_paise`, `drift_pct_bps`, `status` | Drift above threshold pages finance/SRE; event retry does not reopen closed run. | Finance. |
| `cost.deferred_meter.imported.v1` | Deferred-meter importer | SRE, owner/admin UI, analytics | `deferred_outbox_id`, `meter_event_id`, `tenant_id`, `provider_key`, `action_key`, `request_ref_hash`, `age_seconds`, `critical_mode` | Import failure leaves owner outbox pending and alerts after 5 minutes. | Platform/SRE plus provider owner. |

Analytics datasets:

- `cost_meter_daily_aggregate_v1` is produced by the budget verifier and consumed by owner/admin dashboards. Fields: `tenant_id`, `provider_key`, `action_key`, `period_key`, `consumed_paise`, `adjustment_paise`, `active_reserved_paise`, `blocked_count`, `degraded_count`, `otp_fail_open_count`, `generated_at`, `ledger_watermark_at`.
- `cost_rollout_guardrail_v1` is produced by rollout checks and consumed by release gates. Fields: `environment`, `provider_key`, `action_key`, `enforcement_mode`, `smoke_evidence_id`, `hard_block_test_passed`, `observe_only_meter_test_passed`, `dashboard_freshness_passed`, `alert_test_passed`, `created_at`.
- Analytics exports suppress tenant identifiers unless the consumer has tenant-detail capability; aggregate exports with fewer than 5 tenants per bucket are suppressed.

Tenant hard-breach webhook contract:

- Event type: `cost.tenant_hard_breach.v1`.
- Producer: `cost-tenant-webhook-dispatcher`.
- Consumer: tenant-configured HTTPS endpoint.
- Required headers: `Zapna-Event-Id`, `Zapna-Event-Type`, `Zapna-Signature-Timestamp`, `Zapna-Signature-V1`, `Zapna-Delivery-Attempt`.
- Signature: HMAC-SHA256 over `timestamp + "." + raw_body` using the active tenant webhook secret.
- Replay tolerance: receivers must reject timestamps older than 5 minutes; Zapna suppresses duplicate deliveries with the same `event_id` and accepts owner-triggered test replay only with a new `event_id`.
- Payload fields: `event_id`, `event_type`, `schema_version = 1`, `tenant_id`, `budget_period_id`, `provider_key`, `action_key`, `period_type`, `period_key`, `hard_cap_paise`, `consumed_paise`, `active_reserved_paise`, `blocked_reservation_id`, `occurred_at`, `dashboard_url`, `test_mode`.
- Delivery errors: non-2xx responses retry with exponential backoff for 24 hours, then move to DLQ, show owner-visible failed state, and emit `CostTenantWebhookDLQ`.

## State Machines

### Reservation

| State | Allowed Transitions | Guard |
|---|---|---|
| `reserved` | `settled`, `released`, `expired_released`, `overridden_settled`, `failed_reconcile` | Reservation exists and not terminal. |
| `blocked` | terminal | Persisted for every denied reservation; consumes original request reference and never authorizes provider side effects. |
| `settled` | terminal | Meter event exists. |
| `released` | terminal | No billed event or only not-billed meter event. |
| `expired_released` | terminal | Stale-reservation job verified no settlement. |
| `overridden_settled` | terminal | Approved override linked. |
| `failed_reconcile` | `settled`, `released` | Manual repair with reason and audit. |

Forbidden transitions:

- Terminal reservation to any non-terminal state.
- Settlement with negative paise.
- Release after settlement except through an adjustment event.
- Cross-tenant settlement by payload tenant id.
- Retrying a `blocked` reservation with the same `request_ref`.

### Budget Period

| State | Meaning | Transitions |
|---|---|---|
| `ok` | Under soft cap and projection below hard cap. | `soft_breached`, `projected_hard_breach`, `hard_breached`, `override_active`, `closed`. |
| `soft_breached` | Consumed plus active reserved reached soft cap. | `projected_hard_breach`, `hard_breached`, `override_active`, `closed`. |
| `projected_hard_breach` | Period-end projection reaches hard cap. | `hard_breached`, `override_active`, `closed`, `soft_breached` after projection clears. |
| `hard_breached` | Consumed plus active reserved reached hard cap. | `override_active`, `closed`; may return to `soft_breached` only after approved correction. |
| `override_active` | Approved temporary override is active. | previous non-terminal status after expiry, `closed`. |
| `closed` | Period ended and reconciliation finalization completed. | terminal except manual adjustment opens a new period adjustment record. |

### Override

| State | Allowed Transitions | Guard |
|---|---|---|
| `requested` | `approved`, `rejected`, `expired` | Fresh step-up and reason required. |
| `approved` | `active`, `revoked`, `expired` | Second actor required. |
| `active` | `expired`, `revoked` | Expiry or explicit revoke. |
| `rejected` | terminal | Reason required. |
| `expired` | terminal | Automatic or manual expiry. |
| `revoked` | terminal | Reason required. |

### Meter Adjustment

| State | Allowed Transitions | Guard |
|---|---|---|
| `requested` | `approved`, `rejected` | Reason, evidence reference, and signed paise required. |
| `approved` | `applied`, `rejected` | Separate approver required; target period still exists. |
| `applied` | terminal | Budget period counters recomputed and event emitted. |
| `rejected` | terminal | Reason required. |

### Deferred Meter Import

| State | Allowed Transitions | Guard |
|---|---|---|
| `pending` | `imported`, `failed_terminal`, `superseded` | Owner-module outbox record exists before provider side effect. |
| `imported` | terminal | Corresponding `cost_meter_event` exists with `billing_result = deferred_imported`. |
| `failed_terminal` | terminal | Import cannot be repaired automatically; SRE/finance manual adjustment required. |
| `superseded` | terminal | A newer outbox record or direct settlement covers the same provider side effect. |

## Background Jobs and Async Work

| Job | Trigger | Behavior | Idempotency | Alert |
|---|---|---|---|---|
| `cost-period-materializer` | hourly and at period boundary | Creates budget period rows for current and next period from active policies. | `(policy_id, period_key)` | missing period rows for active provider. |
| `cost-stale-reservation-reaper` | every 2 minutes | Releases expired reservations with no settlement; emits stale counter. | reservation id | stale reservations > 0 for 10 minutes. |
| `cost-budget-verifier` | every 5 minutes | Recomputes consumed and active reserved from ledger into period rows; detects mismatch. | `(budget_period_id, verifier_window)` | any mismatch over 1 paise. |
| `cost-threshold-evaluator` | after reserve/settle and every 5 minutes | Emits soft/projected/hard alerts and tenant notifications. | `(budget_period_id, threshold_key)` | failed alert dispatch. |
| `cost-tenant-webhook-dispatcher` | cost alert outbox | Sends signed tenant webhooks with retry and DLQ. | event id | DLQ > 0. |
| `cost-provider-invoice-recon` | monthly at 02:00 IST on the 3rd and manual trigger | Compares provider invoices/API reports with meter totals. | `(provider_key, period_start_at, period_end_at)` | drift above threshold. |
| `cost-unit-price-drift-check` | after reconciliation | Flags providers whose invoice drift likely indicates stale unit price. | recon run id | drift above finance threshold. |
| `cost-deferred-meter-importer` | every minute and after CostGuard recovery | Imports owner-module deferred outbox records into `cost_meter_event`, marks imported, and emits import events. | `(caller_module, deferred_outbox_id)` | pending > 5 minutes or failed_terminal > 0. |
| `cost-adjustment-applier` | approved adjustment event | Applies approved signed corrections, recomputes period counters, and emits `cost.adjustment.applied.v1`. | adjustment event id | apply failure > 0. |
| `cost-partition-maintainer` | daily | Creates next meter partition and marks old partitions for archive. | partition key | partition missing for next month. |
| `cost-alert-suppression-cleanup` | daily | Clears expired suppression/override state. | date key | cleanup failure. |

All jobs process one tenant at a time or platform-global scopes through trusted system functions. Worker payload tenant ids are treated as hints and verified by loading source rows.

## Permissions Matrix

| Action | Required Capability | Allowed Actors | Explicitly Denied | High-Risk Control | Audit Event |
|---|---|---|---|---|---|
| View own tenant cost summary | `cost.tenant.read` | Store owner, delegated finance user | Customer, picker, rider, same-tenant staff without capability, cross-tenant user | none | `cost.viewed.v1` |
| View provider drilldown | `cost.tenant.read` | Store owner, delegated finance user | Same as above | no PII, no raw request payload | `cost.provider_drilldown.viewed.v1` |
| Lower tenant cap | `cost.tenant_budget.write` | Store owner | Operator without owner grant, support, platform viewer | Fresh step-up if lowering can block critical workflow; version check | `cost.budget.change_requested.v1` |
| Raise tenant cap within ceiling | `cost.tenant_budget.write` | Store owner | Support, platform viewer | Fresh step-up; approval required when threshold policy says so | `cost.budget.change_requested.v1` |
| Raise above tenant ceiling | `cost.budget.write` and `cost.budget.approve` | Platform admin plus finance approver | Tenant owner alone, requester approving own request | Two-person, finance ticket | `cost.budget.change_approved.v1` |
| Change platform-global cap | `cost.global_budget.write` and `cost.global_budget.approve` | SRE/admin requester plus separate finance or incident approver | Any single actor | Two-person, fresh step-up, incident or finance reference | `cost.global_budget.changed.v1` |
| Change provider catalog or unit price | `cost.provider_catalog.write` and sometimes `.approve` | Platform admin, finance for prices | Tenant actors, support | Two-person when enforcement/price changes affect spend | `cost.provider_catalog.changed.v1` |
| Request override | `cost.override.request` | Platform admin/SRE; tenant owner for tenant-scoped single-request where enabled | Support-only actor, customer, field staff | Fresh step-up, reason, expiry | `cost.override.requested.v1` |
| Approve override | `cost.override.approve` | Separate platform admin/SRE/finance according to scope | Requester, inactive member | Two-person, no self-approval | `cost.override.approved.v1` |
| Revoke override | `cost.override.revoke` | SRE/admin | Tenant actor unless tenant-scoped own override policy allows | Reason required | `cost.override.revoked.v1` |
| Run reconciliation | `cost.reconcile.write` | Finance operator, SRE | Tenant owner, support | Manual invoice input needs source attachment reference | `cost.reconciliation.started.v1` |
| Request meter adjustment | `cost.adjustment.request` | Finance operator, SRE | Tenant owner, support, requester approving own request | Signed paise, source reference, reason | `cost.adjustment.requested.v1` |
| Approve meter adjustment | `cost.adjustment.approve` | Separate finance approver or SRE approver | Requester, support, tenant owner | Two-person, no self-approval | `cost.adjustment.approved.v1` |
| Read meter events | `cost.meter.read` | Platform admin/SRE/finance, tenant owner for own safe subset | Support without case, cross-tenant actor | Case required for tenant-detail admin reads | `cost.meter_events.viewed.v1` |
| Provider reservation/settlement | service capability `cost.guard.call` | Provider-owning service modules and workers | Client apps, untrusted service tokens | mTLS/scoped service token where cross-service | `cost.reservation.created.v1`, `cost.consumption.recorded.v1` |
| Write deferred meter outbox | service capability `cost.deferred_meter.write` | Critical provider-owning service modules only | Client apps, non-critical provider modules | Durable local outbox before provider side effect | `cost.deferred_meter.queued.v1` |

## Security and Privacy

- All admin and owner routes require authenticated sessions and capability checks.
- High-risk cost actions use fresh step-up from V2-026; access-token-only elevation is insufficient.
- The API never checks `role === platform_admin` or equivalent role strings.
- Tenant owner routes can read only their tenant rows and safe aggregate meter events.
- Support can view cost incidents only through a linked support case and cannot change caps.
- Interactive admin database pools must not bypass RLS for tenant detail reads.
- Cross-tenant aggregate dashboards use purpose-built aggregate queries that suppress tenant detail unless the actor has the relevant tenant-detail capability and case/reason.
- Provider request references, metadata, logs, traces, alerts, and webhooks contain opaque IDs only.
- AI prompts, OCR images, support notes, phone numbers, emails, addresses, GPS coordinates, payment identifiers, and upload object keys are not meter metadata unless an owning spec explicitly classifies a safe opaque reference.
- Tenant hard-breach webhooks use HMAC-SHA256 over the raw JSON body with timestamp and replay window.
- Webhook secrets are rotated by V2-030/V2-011 mechanisms and never returned after creation.
- Audit entries include actor, tenant, action, target, before/after cap values, reason, approval ids, request id, `idempotency_record_ref_hash` when applicable, and result. They do not include provider secrets or raw PII.

### AI Cost-Guard Boundary

- AI metering in this spec is `provider_api_call_cost_control`; V2-049 does not own AI task output quality, RAG retrieval, prompt construction, or model-tool decisions.
- The source of truth for AI cost is the CostGuard reservation, estimator fixture, unit price, settlement, and meter ledger. Raw prompts, OCR images, generated text, retrieved documents, and support notes are never CostGuard inputs or metadata.
- AI provider calls require the service capability `cost.guard.call` and the owning AI module permission boundary from V2-022/V2-035. CostGuard cannot be used to grant model access.
- AI provider vocabulary follows V2-022 and V2-035: staging and production live adapters are approved `google_vertex_gemini` only. Any CostGuard request that uses "Gemini" must resolve to `google_vertex_gemini` with Vertex/Gemini Enterprise evidence; Studio/API-key Gemini endpoints, self-hosted model paths, non-Gemini providers, and unregistered aliases are rejected.
- Failure/refusal behavior for blocked AI cost is deterministic: no paid model call is made, the owner module returns a typed degraded result, and manual entry or human review is exposed by the owning module.
- LLM security controls for prompt injection and retrieval authorization remain owned by the AI specs; V2-049 contract tests assert only that unsafe AI payloads are rejected from cost metadata and audit/log fields.

## Failure Modes

| Failure | Expected Behavior | Recovery | Tests |
|---|---|---|---|
| Concurrent calls near hard cap | Only calls whose reservations fit under locked budget rows proceed. Others receive `cost.hard_cap_exceeded`. | No manual repair needed. | 100-worker race test. |
| Provider call succeeds but process crashes before settlement | Reservation remains active until stale reaper; provider reconciliation later detects missing settlement. | Reconcile by provider request id, settle or release with audit. | Crash-after-provider fixture. |
| Actual cost exceeds estimate | Full actual cost is recorded; overrun alert fires; future calls block. | Finance updates estimator/unit price if recurring. | Over-estimate and under-estimate tests. |
| Redis unavailable | Enforcement still works through Postgres; dashboards may show stale-cache warning. | Restore cache; no cap bypass. | Redis outage integration test. |
| Budget period row missing | Reservation fails closed for enforceable optional providers; critical observe-only paths continue only with durable deferred metering and alert. | Materializer creates missing row; deferred importer records cost; SRE alert. | Missing-period and deferred-meter test. |
| CostGuard primary database unavailable | Optional blocking provider calls fail closed with `cost.guard_unavailable`. Critical fail-open or observe-only calls proceed only when the owning module durably writes `cost_deferred_meter_outbox`; otherwise they fail with `cost.deferred_meter_unavailable`. | Import deferred records after recovery, run verifier and reconciliation, keep hard enforcement paused until pending age is under 5 minutes. | Cost DB outage optional fail-closed and critical deferred-meter recovery tests. |
| Blocked reservation retried after cap raise | Same `request_ref` returns the original `blocked` state. New attempt succeeds only with new `request_ref` and optional `retry_of_reservation_id`. | Owner module creates new request reference after user/admin retry. | Cap raise, override, period rollover, and idempotency retention retry tests. |
| Manual or reconciliation correction needed | Signed `cost_meter_adjustment_event` is requested, approved by a separate actor, applied append-only, and period counters recompute. | Finance/SRE reviews source evidence; reversal is another adjustment. | Adjustment apply, reversal, audit, and counter recompute tests. |
| OTP cap breached during SMS attack | OTP proceeds only if auth/fraud rate gates pass; alerts repeat; platform can force fail-closed by incident override. | Fraud/SRE mitigation and cap review. | SMS bombing simulation. |
| Payment refund would exceed cost cap | Cost guard records observe-only event and does not block refund. | V2-012 reconciliation owns outcome. | Payment refund E2E. |
| Required proof upload over budget | Upload proceeds under V2-029 limits; meter observe-only event records cost. | Upload abuse/rate controls handle misuse. | Required evidence upload test. |
| Tenant webhook fails | Delivery retries with backoff, then DLQ and owner-visible failed state. | Owner can test/update webhook; admin replay with reason. | Webhook DLQ test. |
| Provider invoice drift > threshold | Reconciliation status `investigate`; finance and SRE alerted; hard enforcement for affected provider can be paused to observe-only only by approved incident override. | Update unit price or correct ledger with adjustment. | Invoice fixture drift tests. |
| Cross-tenant meter read attempt | Deny without leaking existence. | Audit denial and abuse metric. | Cross-tenant negative permission test. |
| Admin self-approves cap increase | Deny `cost.self_approval_denied`. | Separate approver required. | Permission test. |

## Edge Cases

- Period boundary while provider call is in flight: reservation belongs to period at reserve time; settlement updates the reserved period.
- Tenant timezone changes: new periods use new timezone only after next period boundary; historical periods do not move.
- Provider price changes mid-period: reservation uses price version effective at reserve time; finance can reconcile drift later.
- V2-004 idempotency record expires while the same request reference is retained: duplicate resolves to the terminal reservation/meter outcome through CostGuard business uniqueness without treating the reservation row as a stored-response authority; after retention expiry caller must use a new request reference.
- Action key retired while queue has pending reservations: settlement remains valid for the catalog version captured on reservation.
- Tenant suspended: optional provider calls block; required money/legal/auth recovery paths follow owning spec rules and emit alerts.
- Platform cap hard-breached but tenant cap has room: platform cap wins.
- Tenant cap has override but platform cap does not: platform cap wins.
- Owner lowers cap below active reserved amount: change is scheduled for next period.
- Estimate is zero for a provider later found billable: settlement records overrun and blocks future calls until price is fixed.

## UI/UX Requirements

V2-049 owns the page contracts below. V2-030 owns the app shell, navigation chrome, admin network boundary, and shared components.

### Admin Routes

| Route | Purpose | Required States |
|---|---|---|
| `/admin/cost` | Platform cost overview, top tenants by spend, top providers, hard blocks, drift, override status. | loading, ready, no data, filtered empty, stale verifier, provider outage, permission denied, server error. |
| `/admin/cost/tenants/:tenantId` | Tenant drilldown across provider/action/period. | loading, ready, tenant not found or no access, no spend, hard breached, override active, webhook failing, reconciliation mismatch. |
| `/admin/cost/providers` | Provider catalog and unit prices. | loading, ready, pending approval, price stale, retired action, validation error, conflict. |
| `/admin/cost/budgets` | Budget policy table and bulk filter. | loading, ready, filtered empty, change pending, conflict, approval required. |
| `/admin/cost/approvals` | Cap, provider catalog, price, and override approval queue. | empty, pending, step-up required, approve success, reject success, expired, self-approval denied. |
| `/admin/cost/reconciliation` | Monthly provider invoice reconciliation and manual entries. | no runs, running, ok, investigate, manual required, input validation error, attachment missing, closed. |

### Owner Routes

| Route | Purpose | Required States |
|---|---|---|
| `/owner/cost` | Tenant cost dashboard by provider, current period, projection, alerts. | loading, ready, no spend, soft breached, hard breached, degraded providers, stale data, permission denied. |
| `/owner/cost/providers/:providerKey` | Provider/action drilldown and blocked/degraded timeline. | no actions, ready, cap exhausted, fallback active, export denied, server error. |
| `/owner/cost/budgets` | Edit tenant caps and notification settings. | read-only, edit, lower scheduled, raise requested, approval pending, validation error, conflict, step-up required. |
| `/owner/cost/alerts` | Alert timeline and webhook delivery status. | empty, sent, suppressed, webhook failed, retry pending. |

### UI Validation

- Cap amount fields accept whole rupee display input but submit paise integers.
- Forms reject negative values, hard cap below soft cap, cap below consumed plus active reserved for immediate changes, invalid webhook URL, missing reason, and stale version.
- Confirmation modals show provider/action, current cap, proposed cap, effective period, expected impact, and whether two-person approval is required.
- Destructive or high-impact controls are disabled with explicit reason when capability, step-up, approval, or budget state is missing.
- Tables define columns, sort keys, filters, cursor pagination, CSV export permissions, and no raw PII exports.

### Dashboard Freshness

- Owner and admin cost APIs must return `generated_at`, `ledger_watermark_at`, `verifier_watermark_at`, `data_age_seconds`, and `stale` in every dashboard response.
- Owner dashboard data is stale when `data_age_seconds > 120` or the budget verifier watermark is older than 5 minutes.
- Admin/platform dashboard data is stale when `data_age_seconds > 300` or the budget verifier watermark is older than 5 minutes.
- Stale dashboards must show the last successful watermark, disable cap raise/lower controls that depend on current spend, and keep read-only drilldowns available with a stale banner.
- Freshness is monitored by `zapna_cost_dashboard_data_age_seconds`; release gates fail if seeded owner or admin dashboards exceed the stale threshold during smoke tests.

## Observability

### Metrics

| Metric | Type | Labels | Notes |
|---|---|---|---|
| `zapna_cost_reservation_total` | counter | provider_key, action_key, outcome, enforcement_mode | Reserve attempts by outcome. |
| `zapna_cost_settlement_total` | counter | provider_key, action_key, billing_result | Settlement outcomes. |
| `zapna_cost_reserved_paise_total` | counter | provider_key, action_key | Estimated paise reserved. |
| `zapna_cost_consumed_paise_total` | counter | provider_key, action_key, billing_result | Actual settled paise. |
| `zapna_cost_hard_block_total` | counter | provider_key, action_key, scope_type | Hard blocks. |
| `zapna_cost_degraded_total` | counter | provider_key, action_key, fallback_behavior | Caller-side degradation. |
| `zapna_cost_otp_fail_open_total` | counter | channel, risk_bucket | OTP fail-open uses; no tenant labels. |
| `zapna_cost_override_total` | counter | override_type, scope_type, outcome | Override lifecycle. |
| `zapna_cost_stale_reservation_total` | counter | provider_key, action_key | Expired reservations released. |
| `zapna_cost_budget_verifier_mismatch_total` | counter | scope_type | Ledger/period mismatch. |
| `zapna_cost_reconcile_drift_paise` | gauge | provider_key | Latest reconciliation drift. |
| `zapna_cost_webhook_delivery_total` | counter | outcome | Tenant alert webhook delivery. |
| `zapna_cost_adjustment_total` | counter | provider_key, action_key, reason_code, outcome | Adjustment request/apply lifecycle. |
| `zapna_cost_deferred_meter_queue_depth` | gauge | caller_module, provider_key, action_key, critical_mode | Pending owner-module deferred meter records. |
| `zapna_cost_persistence_outage_total` | counter | caller_module, provider_key, action_key, outcome | CostGuard unavailable decisions. |
| `zapna_cost_dashboard_data_age_seconds` | gauge | surface | Owner/admin dashboard freshness; surface is `owner`, `admin`, or `platform`. |

Tenant-level dashboards query Postgres with access controls rather than high-cardinality Prometheus labels.

### Logs

Structured logs use event names:

- `cost.reserve.requested`
- `cost.reserve.allowed`
- `cost.reserve.blocked`
- `cost.settle.recorded`
- `cost.release.recorded`
- `cost.threshold.crossed`
- `cost.degraded`
- `cost.override.state_changed`
- `cost.reconciliation.completed`
- `cost.verifier.mismatch`
- `cost.adjustment.applied`
- `cost.deferred_meter.imported`
- `cost.persistence_outage.decision`

Required safe fields: `request_id`, `correlation_id`, `tenant_id_hash`, `provider_key`, `action_key`, `reservation_id`, `budget_period_id`, `request_ref_hash`, `outcome`, `error_code`, `override_id`, and `audit_event_id`.

### Traces

Required spans:

- `cost.reserve`
- `cost.reserve.lock_budget_periods`
- `cost.provider_call`
- `cost.settle`
- `cost.release`
- `cost.threshold.evaluate`
- `cost.webhook.dispatch`
- `cost.reconcile.fetch_invoice`
- `cost.reconcile.compare`

Provider-owning modules must connect the provider call span to the reservation and settlement spans using the same trace id.

### Alerts

| Alert | Severity | Condition | Route |
|---|---|---|---|
| `CostHardCapBreached` | P1 tenant, P0 platform | any hard breach event | owner notification, SRE for platform/global. |
| `CostPlatformRunawaySpend` | P0 | platform consumed plus reserved grows above configured slope for 10 minutes | SRE page. |
| `CostOtpFailOpenActive` | P1 | OTP fail-open count > 0 for 15 minutes or spike over fraud threshold | SRE plus tenant owner. |
| `CostVerifierMismatch` | P1 | verifier mismatch over 1 paise for any active period | SRE. |
| `CostReservationStaleSpike` | P2/P1 | stale releases exceed threshold per provider | provider owner and SRE. |
| `CostReconVarianceHigh` | P1 | reconciliation variance exceeds finance threshold, default 5 percent | finance and SRE. |
| `CostTenantWebhookDLQ` | P2 | any tenant cost webhook in DLQ | platform support and owner UI. |
| `CostGuardReserveErrors` | P1 | reserve errors over 1 percent for 5 minutes excluding expected hard blocks | SRE. |
| `CostDeferredMeterBacklog` | P1 | any pending deferred meter record older than 5 minutes or queue depth increasing for 10 minutes | SRE and provider owner. |
| `CostDashboardStale` | P2/P1 | owner/admin seeded dashboard data age exceeds stale threshold for 5 minutes; P1 during rollout gate | SRE. |
| `CostGuardPersistenceUnavailable` | P1/P0 | CostGuard database unavailable for 1 minute; P0 if critical deferred writes also fail | SRE page. |

## Testing Plan

### Unit Tests

- Budget period boundary calculation for daily/monthly/custom periods and timezone changes.
- Golden estimator fixtures in this spec for AI p95 token cost, SMS segment counts, WhatsApp conversations, maps calls, self-hosted OSRM telemetry when V2-014 routes it through CostGuard, uploads, support sync, and 3PL calls.
- Soft, projected, and hard threshold derivation.
- Reservation state machine and forbidden transitions.
- Blocked reservation terminal behavior and new-request-reference retry rule.
- Budget policy selection returning the six applicable scope rows, display precedence, and AND enforcement.
- Override expiry, self-approval denial, and scope matching.
- Signed adjustment lifecycle and forbidden negative `cost_meter_event.cost_paise`.
- Provider behavior mapping for block, fallback, fail-open, observe-only, and defer.
- OTP fail-open auth gate token validation, risk buckets, and velocity ceilings.
- Paise-only input parsing and display serialization.
- Metadata scrubber rejecting PII-shaped fields.

### Integration Tests

- Postgres RLS for tenant rows and platform-global admin access paths.
- Atomic reservation under concurrent workers at cap boundary.
- Reserve, settle, release, stale release, and overrun flows against real database transactions.
- V2-004 idempotency replay, in-progress, and `request_hash` key-reuse for reserve and settle.
- Tenant and platform budget evaluation in the same reservation.
- Policy no-overlap constraints and nullable normalized unique indexes for all six scope types.
- Missing period row behavior for optional fail-closed and critical deferred-meter paths.
- Threshold alert dedupe and outbox emission.
- Deferred-meter importer from owner-module outbox into `cost_meter_event`.
- Adjustment apply transaction recomputing consumed counters and threshold state.
- Provider fake integrations for AI, MapmyIndia, MSG91, Twilio, Mailgun, push, PhonePe PG observe-only, uploads, and 3PL.
- Monthly partition creation and archive handoff.
- Reconciliation run with provider invoice fixtures.

### E2E Tests

- AI hard cap blocks Magic List and surfaces manual entry.
- Map geocode hard cap uses cache or manual address; checkout fails closed when no route fallback exists.
- WhatsApp hard cap falls back to SMS/email according to V2-011 template pair registry.
- SMS OTP hard cap uses fail-open only after auth/fraud gates pass and emits alerts.
- SMS OTP hard cap fails closed when auth token is missing, high risk, or velocity ceilings are exceeded.
- Payment refund proceeds while observe-only cost event is recorded.
- Required upload proof proceeds while optional transform is blocked.
- CostGuard database outage fails optional paid provider calls closed and allows critical flows only through durable deferred-meter outbox.
- 3PL quote drops blocked providers and book falls back or fails before promise change.
- Owner lowers cap, requests increase, and receives approval timeline.
- Platform admin requests and second actor approves a platform-global override.
- Tenant webhook receives signed hard-breach event and rejects replay.

### Contract Tests

- OpenAPI schemas for owner/admin routes.
- Internal CostGuard reserve/settle/release request and response schemas.
- Outbox event schemas registered with V2-051 for budget, blocked reservation, threshold, degradation, OTP fail-open, override, adjustment, reconciliation, and deferred-meter events.
- Provider invoice fixture parsers for supported providers.
- Problem response codes and compatibility with generated TypeScript clients.
- Tenant webhook HMAC fixtures, timestamp tolerance, replay denial, and payload shape.
- Dashboard schema fixtures prove `generated_at`, `ledger_watermark_at`, `verifier_watermark_at`, `data_age_seconds`, and `stale` are present on owner/admin responses.

### Permission Tests

- Every permissions matrix row has allow, missing capability deny, same-tenant wrong relationship deny, cross-tenant deny, expired step-up deny, and self-approval deny coverage.
- Support case-scoped read cannot mutate caps.
- Tenant owner cannot view platform-global rows.
- Platform viewer cannot approve changes.

### Concurrency Tests

- 100 parallel reservations for the last paise under a tenant cap.
- Parallel tenant and platform cap exhaustion where platform cap wins.
- Settlement racing stale reaper.
- Duplicate provider callback settlement.
- Actual cost over estimate while other workers are reserving.
- Cap change racing reservation.
- Blocked retry after cap raise, override approval, period rollover, and idempotency retention.
- Override expiry racing reservation.

### Migration Tests

- Forward migration creates enums/tables/indexes/partitions/RLS policies.
- Backfill seeds provider catalog, unit prices, default budgets, tenant ceilings, and platform-global rows idempotently.
- Partial backfill resume after failure.
- Rollback or safe-disable path keeps ledger tables and switches enforcement to observe-only.
- Validation SQL proves consumed/reserved counters match meter events plus signed adjustments.
- Migration seeds the exact provider/action manifest and fails on missing estimator id, missing price seed expectation, duplicate action key, or invalid active default.

### Observability Tests

- Metrics emitted with approved labels only.
- Logs redact provider metadata and PII-shaped inputs.
- Trace spans connect reserve, provider call, and settle.
- Alerts fire in staging for hard cap, OTP fail-open, verifier mismatch, and reconciliation drift.
- Alerts fire in staging for deferred-meter backlog, dashboard staleness, and CostGuard persistence outage.
- Dashboards render seeded tenant, provider, platform-global, stale-data, and reconciliation cases.

## Acceptance Criteria

- [ ] Provider catalog seed contains every manifest row in this spec with exact `provider_key`, `action_key`, owner, module, unit, timing, estimator id/params, enforcement mode, fallback key, failed-cost flag, budget flag, active default, price seed source, and rollout status.
- [ ] Estimator golden fixtures pass exactly, including p95 fallback windows, rounding, provider minimum handling, and under-estimate overrun response.
- [ ] Budget policy selection, active no-overlap constraints, nullable normalized indexes, missing-period handling, and six-scope AND enforcement are covered by deterministic tests.
- [ ] Every paid enforceable provider call path uses `reserveCost` before outbound call.
- [ ] Hard caps are enforced with database atomicity against consumed plus active reserved paise.
- [ ] Blocked reservation rows persist as terminal audit/business uniqueness records, consume their original request reference, rely on V2-004 `idempotency_record` for HTTP replay/hash/response, and require a new request reference for retry after cap raise, override, period rollover, or idempotency expiry.
- [ ] Settlement records actual cost, releases unused reserve, and captures overruns.
- [ ] Signed `cost_meter_adjustment_event` corrections require approval, audit linkage, partitioning, counter recomputation, reconciliation reporting, and event emission.
- [ ] Critical auth, money, legal, and required evidence flows follow explicit fail-open or observe-only rules and alert.
- [ ] OTP fail-open uses the V2-026 auth gate token, risk bucket allowlist, and cost-specific velocity ceilings defined in this spec.
- [ ] CostGuard persistence outage tests prove optional provider calls fail closed and critical fail-open/observe-only paths proceed only through durable deferred-meter outbox with recovery import.
- [ ] Owner and admin routes implement route states, validation, capability checks, step-up, approval, and audit.
- [ ] Owner/admin dashboard responses include freshness watermarks and stale state, and stale thresholds are monitored and tested.
- [ ] Internal APIs, owner/admin APIs, outbox events, analytics aggregates, and tenant webhooks have schema-complete contract tests for required fields, enum values, error behavior, versioning, replay, and privacy constraints.
- [ ] Tenant hard-breach webhooks are signed, deduped, replay-safe, and testable.
- [ ] Monthly reconciliation compares provider invoices to meter totals and alerts on drift.
- [ ] All unit, integration, E2E, contract, permission, concurrency, migration, and observability tests pass.
- [ ] Rollout can enable observe-only, alert-only, and blocking enforcement per provider/action.
- [ ] Production readiness gate blocks paid providers without cost guard smoke evidence matching `cost_guard_smoke_evidence_v1`.

## Rollout Plan

1. Add schema, RLS policies, partitions, provider catalog seed, default unit prices, default budget policies, and platform-global policies with enforcement disabled.
2. Deploy provider-owner SDK/module functions and require new provider integrations to link the SDK at compile time.
3. Set `cost_guard.global_mode = observe_only` and seed provider/action flags in staging and production for all provider actions. Record meter events without blocking.
4. Run budget verifier and reconciliation dry runs for at least one complete daily period in staging and one controlled production tenant.
5. Enable soft-cap alerting for one internal tenant and platform-global budgets. Verify owner/admin UI, webhooks, alerts, logs, traces, and dashboards.
6. Enable hard-cap enforcement for optional providers in this order: AI, maps autocomplete/geocode, self-hosted OSRM telemetry only if V2-014 routes it through CostGuard, non-critical notifications, optional upload transforms, 3PL quote, 3PL book.
7. Keep OTP, payment money movement, and required evidence uploads in their explicit fail-open or observe-only modes until their owning specs prove stronger safe behavior.
8. Make cost guard smoke tests a release prerequisite for any paid provider action.
9. Rollback path: set provider/action enforcement to observe-only through an approved emergency flag, keep meter and audit writes active, stop optional provider queues if runaway spend continues, and run reconciliation after mitigation.
10. Cleanup: remove obsolete provider keys only after no active reservations, meter events remain queryable by retired key, and generated clients are compatible.

### Rollout Flags and Rollback

V2-048 owns flag storage and propagation. V2-049 owns these flag names and values:

| Flag | Values | Owner | Propagation SLO | Verification |
|---|---|---|---|---|
| `cost_guard.global_mode` | `disabled`, `observe_only`, `alert_only`, `blocking` | Platform/SRE | p95 60 seconds, p99 120 seconds | SDK reports active value in `cost_guard_flag_snapshot`. |
| `cost_guard.provider.{provider_key}.mode` | same as global | Platform/SRE plus provider owner | p95 60 seconds, p99 120 seconds | Provider/action smoke calls show expected decision. |
| `cost_guard.provider.{provider_key}.{action_key}.mode` | same as global | Platform/SRE plus provider owner | p95 60 seconds, p99 120 seconds | `reserveCost` response includes `effective_enforcement_mode`. |
| `cost_guard.emergency_observe_only` | boolean | SRE incident commander | p95 30 seconds, p99 60 seconds | All blocking rows return observe-only or fail-open critical decision; meter/audit writes remain enabled. |
| `cost_guard.stop_optional_provider_queues` | boolean | SRE incident commander | p95 30 seconds, p99 60 seconds | Optional provider queues pause dequeue and emit queue-paused metric. |

Rollback completion query uses `cost_guard_decision_log`, an operational view over structured `cost.reserve.*`, `cost.degraded`, and `cost.persistence_outage.decision` logs with fields `provider_key`, `action_key`, `effective_enforcement_mode`, and `decided_at`:

```sql
select provider_key, action_key, effective_enforcement_mode, count(*) as decisions
from cost_guard_decision_log
where decided_at >= now() - interval '10 minutes'
group by provider_key, action_key, effective_enforcement_mode;
```

Rollback is complete only when every targeted provider/action reports `observe_only`, `defer_non_critical`, or its critical fail-open/observe-only mode for two consecutive verification windows, and no `block` decision appears after the flag propagation SLO.

### Smoke Evidence Artifact

Every paid provider production enablement must attach a `cost_guard_smoke_evidence_v1` artifact to the release gate record under `release_evidence.cost_guard_smoke[]`.

Required fields:

| Field | Type | Required | Notes |
|---|---|---:|---|
| `evidence_id` | uuid | yes | Stable artifact id. |
| `release_id`, `environment` | string | yes | Release gate and target environment. |
| `provider_key`, `action_key`, `enforcement_mode` | string | yes | Targeted provider/action. |
| `tenant_id_hash` | string | yes | Hash only; no raw tenant id in release artifact. |
| `test_run_id` | string | yes | CI or staging smoke test run. |
| `scenario` | enum | yes | `reserve_allow`, `hard_block`, `observe_only`, `deferred_meter`, `webhook_delivery`, `dashboard_freshness`, `rollback_flag`. |
| `reservation_id`, `meter_event_id`, `audit_event_id`, `outbox_event_id` | uuid | no | Required when produced by the scenario. |
| `trace_id`, `log_query_ref`, `metric_query_ref` | string | yes | References to retained observability evidence. |
| `dashboard_screenshot_ref` | string | no | Required for dashboard freshness scenario. |
| `webhook_delivery_id` | uuid | no | Required for webhook scenario. |
| `verification_result` | enum | yes | `pass` or `fail`. |
| `reviewed_by_actor_id`, `created_at` | uuid/timestamptz | yes | Release approver and timestamp. |

Release gates reject hard enforcement when any required scenario is missing, failed, older than 7 days, or produced against a different provider/action/mode.

## Implementation Notes

- Use the database as the enforcement authority. Redis is a cache only.
- Use `BIGINT` paise for every money field.
- Use monthly partitions for meter events and indexes that support tenant/provider/action/time queries.
- Keep provider metadata schemas narrow and reviewed by the owning spec.
- Do not add a broad admin database role that bypasses tenant isolation for interactive reads.
- Provider-owner modules must expose test fixtures that simulate success, billable failure, non-billable failure, timeout, duplicate settlement, and invoice drift.
- Budget dashboards must distinguish `consumed`, `active reserved`, `projected`, `overrun`, and `invoice drift`.

## Open Questions

No open question blocks implementation because this spec defines defaults when commercial decisions are pending:

- Finance owns unit price updates. If finance does not approve a provider price, that provider can run only in observe-only mode outside production pilot.
- AI and 3PL are deferred unless their owning specs reclassify them as pilot scope. Their provider catalog rows may exist inactive.
- V2-011 chooses direct FCM/APNs or Expo Push. V2-049 supports separate push action keys for either choice.
- PhonePe PG transaction fees remain owned by V2-012 payment settlement and tenant billing, not this cost guard.

## Definition of Done

- V2-049 has migrated schema, seeded provider catalog, seeded budget policies, and platform-global backstops.
- All provider-owning modules in scope call reserve/settle/release or observe-only APIs according to their catalog rows.
- Owner and admin routes are implemented with capabilities, step-up, approval states, validation, and visual/state tests.
- Alerts, dashboards, runbooks, and tenant notifications are live before hard enforcement.
- Provider invoice reconciliation runs with fixtures and one real or manually entered invoice cycle before production hard enforcement.
- Paid provider rollout is blocked unless cost guard smoke evidence is attached to the release gate.
