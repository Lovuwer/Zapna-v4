spec_id: V2-012
title: PhonePe Payment Gateway Integration (Superseded Legacy Reference)
contract_status: Superseded Legacy Reference - Do Not Implement
production_enablement_status: Not Approved; Replaced By Razorpay V2-012
superseded_by: specs/V2-012-razorpay-full-integration.md
generated_at: 2026-06-25
legacy_provider_source_accessed_at: 2026-06-25
tombstoned_at: 2026-06-27

# V2-012: PhonePe Payment Gateway Integration Contract (Superseded Legacy Reference)

## Status

Contract status: superseded legacy reference. Do not implement this file, generate routes/clients/flags/metrics from it, or use it as provider-selection authority.

Canonical V2-012 provider: Razorpay, defined in `specs/V2-012-razorpay-full-integration.md`.

The PhonePe content below is retained for provenance only. It is deferred/legacy unless a later accepted ADR/spec reopens PhonePe as an alternate provider. All prepaid customer checkout work must follow Razorpay V2-012, with live money movement blocked until the validated `razorpay_production_evidence_manifest` and all production gates pass.

## Owner

Primary owner: Payments owner.

Required production approvers: Finance, SRE, Security, Support, Store
Operations, and the pilot launch owner.

Operational owners:

- API and domain services: Payments owner.
- Provider adapter and webhook workers: Payments owner with SRE review.
- Feature flags, alerts, and rollback execution: SRE.
- Refund, settlement, fee, tax, and finance-close rules: Finance.
- Support case lifecycle and operator UI workflow: Support owner.
- Secret storage, rotation, step-up, audit, and redaction: Security.
- Pilot tenant approval and go/no-go evidence: pilot launch owner.

## Summary

V2-012 defines Zapna's PhonePe prepaid integration for checkout orders. It
covers PhonePe Standard Checkout, server-created payment requests, order status
checks, provider webhooks, refunds, refund status checks, provider-event
ledgers, reconciliation, settlement facts, support recovery, observability, and
rollout controls.

Zapna ledgers are authoritative for Zapna payment state. PhonePe is a provider
fact source whose identifiers, payload hashes, webhooks, and status responses
are verified, mapped, deduped, and reconciled before they can change commerce
state.

V2-012 does not own pricing, tax calculation, invoice issuance, catalog,
inventory, address serviceability, picking, dispatch, delivery, or customer
support copy. It consumes frozen checkout facts and emits verified payment and
refund facts.

## Goals

- Accept prepaid INR PhonePe PG payments only for an existing V2-003 checkout
  intent, commerce order, and active reservation handoff.
- Keep COD, wallet, subscription, ONDC payment, and alternate provider paths
  disabled.
- Create PhonePe payment requests only server-side.
- Verify PhonePe webhooks and status responses before trusting provider state.
- Persist every PhonePe webhook as an immutable provider-event ledger row before
  business application.
- Store all money as integer paise. PhonePe payment and refund amounts are
  paise integers.
- Use stable merchant order IDs, merchant refund IDs, idempotency keys, request
  hashes, and event dedupe keys for replay-safe recovery.
- Keep live traffic gated by live credentials, webhook auth secret evidence,
  support/finance runbooks, smoke evidence, observability, retention approval,
  and rollback drills.

## Non-Goals

- Razorpay, COD, cash reconciliation, cash refunds, wallets, loyalty,
  subscriptions, rider tips, stored instruments, or ONDC payment.
- Building a provider dashboard replacement.
- Trusting client callbacks as payment truth.
- Tax invoice numbering, IRP submission, credit-note issuance, or GST rate
  policy. V2-040 and V2-056 own those artifacts.
- Any payment flow for an order that does not already exist in Zapna.
- AI, RAG, or LLM behavior.

## Provider Source Baseline

Official PhonePe developer documentation accessed on 2026-06-25 defines these
engineering defaults:

- PhonePe Payment Gateway supports website, mobile, backend SDK, payment-link,
  and autopay surfaces. Zapna Phase 1 uses the Standard Checkout/API path only.
- Standard Checkout prerequisites include PhonePe PG UAT and Production access,
  Client ID, Client Version, Client Secret, HTTP/JSON handling, and a test
  environment.
- Standard Checkout endpoints are:
  - authorization: `POST /v1/oauth/token`;
  - create payment: `POST /checkout/v2/pay`;
  - order status: `GET /checkout/v2/order/{merchantOrderId}/status`;
  - refund: `POST /payments/v2/refund`;
  - refund status: `GET /payments/v2/refund/{merchantRefundId}/status`.
- PhonePe provider API calls use `Authorization: O-Bearer <merchant-auth-token>`
  after token generation. Partner integrations must also send `X-MERCHANT-ID`
  for the end merchant.
- Sandbox base URL is `https://api-preprod.phonepe.com/apis/pg-sandbox`.
- Production authorization uses
  `https://api.phonepe.com/apis/identity-manager`; production payment/refund
  APIs use `https://api.phonepe.com/apis/pg`.
- PhonePe UAT sandbox material may provide a separate simulation host for some
  flows. Zapna environment profiles must record the exact official PhonePe host
  in use and prove it through UAT evidence before tests rely on it.
- Payment requests include `merchantOrderId`, `amount`, `expireAfter`, and
  `paymentFlow.type = PG_CHECKOUT`; the returned checkout URL/token is a
  customer handoff artifact, not payment truth.
- Order status checks can request latest-attempt or all-attempt details and are
  required as fallback when webhooks are delayed or missed.
- Refund requests include `merchantRefundId`, `originalMerchantOrderId`, and
  `amount`; `merchantRefundId` is merchant-generated, the refund amount is a
  paise integer, the documented minimum is 100 paise, and the refund amount
  cannot exceed the original initiated amount.
- PhonePe webhooks notify payment and refund status. Zapna must configure a
  webhook URL, HTTPS, prompt 2xx acknowledgement, idempotent duplicate handling,
  and provider auth verification.
- PhonePe webhook auth uses an `Authorization` header derived from configured
  webhook username and password. Zapna stores only secret-manager references and
  derived hashes, never raw credentials.
- PhonePe documented webhook events for this Phase 1 scope are
  `checkout.order.completed`, `checkout.order.failed`, `pg.refund.completed`,
  and `pg.refund.failed`. Zapna routes by the webhook `event` field, not by
  non-authoritative type aliases, and relies on root `payload.state` for
  payment/refund state.
- UAT webhook setup is coordinated with the PhonePe integration team, while
  production webhook setup is configured through the PhonePe Business Dashboard.

Public PhonePe documentation defines provider behavior defaults only. Zapna
production approval still requires the validated evidence manifest below.

## Production Evidence Manifest

Production PhonePe intake is accepted only through a checked-in or ticket-linked
manifest named `phonepe_production_evidence_manifest` for the exact target
tenant, outlet, account, and environment. The manifest may contain safe
identifiers, artifact paths, approval IDs, secret-manager or KMS references, and
proof hashes only. It must not contain raw client secrets, webhook username or
password values, bearer tokens, private keys, card/UPI/payment-instrument data,
raw provider payloads, customer PII, or screenshots that expose secrets.

Required manifest fields:

- `environment`: `live` or explicitly named pre-live environment; production
  customer money requires `live`.
- `phonepe_merchant_reference`: safe merchant/account reference accepted by
  Payments and Security.
- `client_id_reference`, `client_version_reference`, and
  `client_secret_manager_ref`: safe credential references, custodian, rotation
  policy, and proof hash.
- `webhook_auth_secret_manager_ref`: secret-manager/KMS reference for webhook
  username/password material and verification hash.
- `webhook_url`: production `POST /v1/webhooks/phonepe` endpoint URL,
  TLS/proxy path, owner service, and deployment artifact hash.
- `allowed_event_list`: exact PhonePe payment/refund event families enabled for
  the webhook, mapped to local handling states and dead-letter policy.
- `payment_order_evidence`: create-payment request/response smoke, status
  fallback smoke, amount/currency proof, and merchant order ID policy.
- `refund_evidence`: proof that refund retries use stable merchant refund IDs,
  stable idempotency keys, identical retry body hashes, status fallback, and
  duplicate-refund denial.
- `test_live_separation_evidence`: proof that UAT and live credentials,
  webhook auth material, provider object IDs, idempotency keys, settlement
  imports, dashboards, and smoke artifacts cannot mix.
- `settlement_report_access`: dashboard/report/API access evidence, sample hash,
  owner, and finance close package link.
- `smoke_run_ids`: internal live low-value payment, duplicate webhook replay,
  invalid-auth denial, status fallback, refund, refund status, cross-tenant
  denial, dashboard bundle, and rollback drill run IDs.
- `finance_approval`: Finance approval record for refunds, settlement close,
  provider fees/taxes, invoice/CN/GST treatment, and revenue recognition.
- `support_runbook`: support runbook path, staffing/escalation approval, refund
  authority coverage, customer messaging approval, and drill evidence.
- `rollback_owner`: named SRE rollback commander, Payments owner, backup owner,
  rollback trigger policy, and rollback drill evidence.
- `review_expiry_date`: review date, expiry date, revalidation owner, and rule
  that expired manifests automatically keep live flags disabled.

Every evidence class must include `artifact_file_path`, `artifact_sha256`,
`approval_record_id`, `approved_by`, and `approved_at`. A manifest with
placeholders, missing hashes, expired review, mixed UAT/live evidence, or
approval records outside the target tenant/outlet/account keeps
`payments.phonepe.live_mode` and all live money-moving flags disabled.

## Assumptions And Dependencies

V2 IDs below are the owning contracts for this legacy spec set. P0/P1 labels,
where included, are recovery-packet or product-source crosswalks only and do
not transfer ownership away from the V2 contract.

| Owning spec / packet crosswalk | Contract used by V2-012 |
|---|---|
| V2-003 / P1-006 | Checkout intent, commerce order, active reservation, payment handoff, captured-payment acceptance, refund-required state. |
| V2-004 / P0-002 | API envelope, request IDs, idempotency behavior, RLS, service principals, raw webhook route exception. |
| V2-024 / P1-003 | Catalog, listing, outlet, warehouse, UOM, MRP, inventory snapshot references. |
| V2-026 / P0-003 | Capabilities, target-bound step-up, service identity, two-person approval. |
| V2-039 / P1-003/P1-006 | Frozen payable total, tax snapshot reference, discount/funding allocation. |
| V2-048 / P0-004 | Payment kill switches and disabled-by-default live flags. |
| V2-050 / P0-002 | `/v1` route namespace and generated-client compatibility. |
| V2-051 / P0-004 | Event registry compatibility. |
| V2-052 / P0-004/P0-005 | Audit retention, provider payload retention, redaction, export, legal hold, and deletion policy. |

Production gates: V2-023 launch readiness, V2-040/V2-056 tax and invoice
behavior, PhonePe live account approval, support/finance staffing, retention
approval, production smoke, and rollback drills gate production traffic.

## Source Of Truth

| Fact | Source of truth | V2-012 behavior |
|---|---|---|
| Customer identity, session, step-up, device binding | V2-026 | Consumes authorization claims and target-bound step-up proof; fails closed when missing. |
| Commerce order, checkout intent, order payment state | V2-003 | Reads and updates only through accepted payment handoff and captured-payment acceptance contracts. |
| Pricing, promotions, taxes at checkout | V2-039 | Consumes frozen payable total and split inputs without recomputation. |
| Provider order/payment/refund/settlement facts | V2-012 local ledgers | Authoritative for Zapna payment state after verification, mapping, and transition guard success. |
| Provider raw facts | Verified PhonePe webhook/status/refund responses | Evidence only; never directly authoritative until imported into V2-012 rows. |
| Invoices and credit notes | V2-040 / V2-056 | V2-012 blocks settlement close when required artifact state is missing or mismatched. |
| Retention/redaction | V2-052 | V2-012 stores only approved classes; production blocked until retention approvals exist. |

Precedence rules:

1. A client callback cannot advance fulfillment by itself.
2. A provider webhook cannot create a Zapna commerce order or payment intent.
3. Provider metadata are opaque references only and cannot supply tenant,
   amount, order, customer, address, phone, item, or support truth.
4. Local transition guards win over provider event ordering.
5. Frozen payable totals are the only amount V2-012 may request from PhonePe.
6. Manual provider dashboard actions are not Zapna truth until reconciliation
   imports provider evidence and a support or finance case accepts it.

## Required Data Contracts

Required tables or equivalent schema names:

- `phonepe_payment_profile`
- `phonepe_payment_order`
- `phonepe_payment_attempt`
- `phonepe_provider_event`
- `phonepe_payment_fact`
- `phonepe_refund_intent`
- `phonepe_refund_attempt`
- `phonepe_settlement_fact`
- `phonepe_reconciliation_mismatch`
- `phonepe_support_action`

All tenant-scoped tables use RLS and transaction-local `app.tenant_id`. Provider
raw payload storage is disabled unless a later retention approval explicitly
allows encrypted raw-payload custody. The default storage contract is raw payload
hash plus redacted facts.

Persisted money fields must be named `*_paise` and use integer types. API
presentation may expose rupee strings only at serialization boundaries.

## Required Routes

V2-003 owns customer checkout confirmation at
`POST /v1/customer/checkout/intents/{checkout_intent_id}/confirm`. V2-012
consumes the resulting payment handoff and owns only the payment, refund,
webhook, admin, settlement, and profile routes below.

| Method | Route | Purpose |
|---|---|---|
| `POST` | `/v1/webhooks/phonepe` | Receives PhonePe payment/refund webhooks, verifies auth, stores event ledger row, and queues apply. |
| `GET` | `/v1/orders/{commerce_order_id}/payments` | Returns redacted payment state for the order. |
| `POST` | `/v1/orders/{commerce_order_id}/refund-intents` | Creates a refund intent after tax, support, and finance approval. |
| `GET` | `/v1/refund-intents/{refund_intent_id}/provider-attempts` | Returns redacted refund attempt state. |
| `POST` | `/v1/admin/payments/phonepe/events/{event_id}/replay` | Replays a stored provider event under step-up and case controls. |
| `POST` | `/v1/admin/payments/phonepe/reconciliation-jobs` | Starts reconciliation/status fallback jobs. |
| `GET` | `/v1/admin/payments/phonepe/reconciliation-jobs/{job_id}` | Reads reconciliation job state. |
| `GET` | `/v1/admin/payments/settlements` | Reads settlement facts and mismatch status. |
| `GET` | `/v1/tenants/{tenant_id}/payment-profiles/phonepe` | Reads safe PhonePe payment profile status. |

## Required Events

| Event | Producer | Notes |
|---|---|---|
| `payment.phonepe.order_requested.v1` | checkout confirm | No PII; amount in paise. |
| `payment.phonepe.order_created.v1` | payment adapter | No raw provider payload. |
| `payment.phonepe.status_checked.v1` | status fallback worker | Redacted provider state only. |
| `payment.phonepe.webhook_received.v1` | webhook route | Raw payload hash and event key only. |
| `payment.phonepe.webhook_verified.v1` | webhook verifier | Verification outcome, no raw auth material. |
| `payment.phonepe.fact_applied.v1` | apply worker | Emits after legal state transition. |
| `payment.phonepe.refund_requested.v1` | refund API/worker | Amount in paise, stable merchant refund ID. |
| `payment.phonepe.refund_status_checked.v1` | refund status worker | Redacted state only. |
| `payment.phonepe.reconciliation_mismatch.v1` | reconciliation worker | Mismatch class, severity, no provider IDs in global stream. |
| `payment.phonepe.rollback_state_changed.v1` | SRE flag controller | Change ticket and rollback reason only. |

## Metrics

| Metric | Type | Labels |
|---|---|---|
| `payment_phonepe_order_total` | counter | `environment`, `outcome`, `recovered_by_status` |
| `payment_phonepe_status_check_total` | counter | `environment`, `outcome`, `state` |
| `payment_phonepe_webhook_total` | counter | `environment`, `verification_status`, `mapping_state`, `processing_state` |
| `payment_phonepe_webhook_duplicate_total` | counter | `environment`, `same_hash` |
| `payment_phonepe_refund_total` | counter | `environment`, `outcome`, `reason_code` |
| `payment_phonepe_refund_status_total` | counter | `environment`, `outcome`, `state` |
| `payment_phonepe_reconciliation_mismatch_total` | counter | `environment`, `mismatch_type`, `severity` |
| `payment_phonepe_settlement_close_blocked_total` | counter | `environment`, `blocking_type` |
| `payment_phonepe_provider_latency_ms` | histogram | `environment`, `operation`, `outcome` |
| `payment_phonepe_unknown_state_age_seconds` | gauge | `environment`, `state_type`, `severity` |

Metric labels must not include tenant IDs, customer IDs, order IDs, provider IDs,
phone numbers, UPI handles, card data, addresses, or raw error messages.

## Security, Privacy, And Idempotency

- Tenant ID is derived from trusted session, order row, outlet mapping, or
  server-owned provider mapping. Request body tenant IDs, queue payload hints,
  PhonePe metadata, and client callbacks are not authority.
- Mutating HTTP endpoints require `Idempotency-Key`.
- Webhook dedupe uses the provider event ID where available. If PhonePe does
  not provide a stable event ID for a configured event family, Zapna uses a
  deterministic provider-event key derived from merchant order/refund ID, event
  type, provider state, provider timestamp, and raw payload hash.
- Incoming webhook Authorization is compared against the configured
  `SHA256(username:password)` value. Failed verification discards the webhook
  and triggers Order Status or Refund Status fallback instead of trusting the
  payload.
- Replays with the same key and same fingerprint return the stored result.
  Conflicting replays fail closed and emit audit.
- Webhook processing acknowledges only after verification and durable ledger
  insert. Business application may run async and must be replay-safe.
- Logs, audit, traces, metrics, support views, idempotency replay bodies, and
  evidence bundles must not expose raw PhonePe payloads, raw credentials, raw
  Authorization values, full provider identifiers, phone numbers, addresses,
  UPI handles, card details, object-store URLs, or raw tenant/customer IDs.

## Flags

All flags default disabled and are scoped by environment, tenant, outlet, and
operation where applicable:

- `payments.phonepe.profile_read`
- `payments.phonepe.profile_write`
- `payments.phonepe.order_create`
- `payments.phonepe.status_check`
- `payments.phonepe.webhook_ingest`
- `payments.phonepe.webhook_apply`
- `payments.phonepe.refund_send`
- `payments.phonepe.refund_status_check`
- `payments.phonepe.reconciliation_manual`
- `payments.phonepe.settlement_close`
- `payments.phonepe.live_mode`
- `payments.phonepe.rollback_new_money_movement_disabled`

P0-004 kill switch `payment.phonepe.live.enabled` gates live money movement.
Security, tenant isolation, audit, idempotency, and PII redaction checks cannot
be disabled by feature flags.

## Testing Plan

Unit tests:

- PhonePe auth-token request builder never logs raw secrets.
- Payment request builder sends paise integers and frozen merchant order IDs.
- Refund request builder sends paise integers and stable merchant refund IDs.
- Webhook Authorization verification accepts valid configured hash and rejects
  invalid, missing, or stale credentials.
- Raw payload hash is computed over exact bytes before parsing.
- Tenant resolver rejects request tenant hints and provider metadata.
- State machines reject forbidden transitions.
- Redaction removes secrets, raw payloads, payment handles, phone, email,
  address, item names, and raw notes.

Contract tests:

- OpenAPI fixtures cover every endpoint success and failure behavior, including
  auth denial, RLS denial, idempotency replay, idempotency conflict, and
  generated-client compatibility.
- Webhook fixtures cover valid auth, invalid auth, duplicate same hash, same
  event key with different payload hash, missing event key, malformed JSON after
  valid auth, unmapped event, out-of-order event, and delayed duplicate.
- Provider fake fixtures cover payment create timeout, status fallback,
  provider pending, provider failed, refund pending, refund failed, refund
  status fallback, settlement import, and manual dashboard correction import.

Integration tests:

- Payment create timeout recovers by merchant order ID status before retry.
- Duplicate and out-of-order webhooks produce no illegal state transition.
- RLS denies cross-tenant reads and writes for payment, refund, event, and
  settlement rows.
- Support actions require support case, capability, target-bound step-up, and
  approval where required.
- Kill switch disables new order creation while webhook ingest, reads, refund
  recovery, reconciliation, and support recovery remain available.

Production smoke tests, after manifest approval:

- One low-value live payment.
- One duplicate webhook replay.
- One invalid-auth webhook denial.
- One status fallback after delayed webhook.
- One refund and refund status check.
- One cross-tenant denial.
- One dashboard bundle.
- One rollback drill.

## Acceptance Criteria

Implementation acceptance behind disabled live flags requires:

- Schemas, RLS, indexes, constraints, FKs, audit hooks, transition guards, fake
  provider fixtures, and route contracts exist.
- Every provider identifier maps to at most one tenant/resource per environment.
- Webhook handler verifies before business application, stores raw hash, dedupes
  event keys, handles hash mismatch, handles missing event key, and dead-letters
  malformed JSON.
- Payment and refund requests use integer paise and stable merchant IDs.
- Status fallback prevents duplicate order creation and duplicate refund send.
- OpenAPI contract fixtures cover success, auth, RLS, idempotency replay,
  idempotency conflict, and error-envelope behavior.
- Event schemas and metric labels pass registry compatibility.
- Privacy/log/export redaction tests pass for provider payloads, payment
  evidence, support cases, settlement evidence, logs, traces, metrics, and
  analytics.
- Live flags remain disabled until production acceptance passes.

Production acceptance additionally requires:

- Validated `phonepe_production_evidence_manifest`.
- Live credentials, webhook auth, status fallback, refund, settlement, support,
  finance, retention, observability, and rollback evidence approved for the
  target account.
- V2-023 pilot tenant launch gates pass.
- Smoke tests listed above are recorded.

## Rollout And Rollback

Rollout plan:

1. Ship schema, RLS, indexes, adapter interfaces, fake fixtures, and contract
   tests with all live flags off.
2. Enable PhonePe UAT/sandbox in staging for an internal tenant after contract
   tests pass.
3. Test order creation, status fallback, webhook, refund, refund status,
   reconciliation, support replay, redaction, and secret rotation.
4. Build production gate evidence bundle and resolve blocked decisions.
5. Run internal production live smoke only after live credentials, webhook auth,
   support/finance runbooks, retention, observability, and rollback gates pass.
6. Enable one pilot tenant only after V2-023 launch gates pass.
7. Expand tenant by tenant with per-tenant approval.

Rollback disables new payment order creation through
`payments.phonepe.rollback_new_money_movement_disabled` and operation flags. It
keeps webhook ingest, payment reads, refund recovery, reconciliation, settlement
reads, and support recovery available.

Rollback execution requires change ticket ID, SRE owner, Payments owner
approval, Support and Finance notification, dashboard annotation, and an
in-flight recovery report.

## BLOCKED DECISIONS

### BD-001: PhonePe Live Account And Credential Evidence

- Owner: Payments owner with SRE, Security, and Finance.
- Required decision: approve live credentials, webhook auth, refund/status
  access, settlement access, and target account scope.
- PhonePe UAT sign-off or equivalent integration-team acceptance is required
  before production credentials are treated as valid evidence.
- Engineering gate: all live money-moving flags remain disabled until the
  validated `phonepe_production_evidence_manifest` supplies artifact paths,
  SHA-256 hashes, approval records, and smoke run IDs.

### BD-002: Retention And Raw Payload Approval

- Owner: Security/Privacy owner with V2-052 owner.
- Required decision: retention durations, redaction classes, legal hold behavior,
  export eligibility, deletion behavior, encrypted raw provider payload
  allowance, and support access rules.
- Engineering gate: production traffic and encrypted raw payload storage remain
  blocked until retention approvals are linked from the validated manifest.

### BD-003: Support And Finance Operating Model

- Owner: Support owner and Finance owner.
- Required decision: production staffing hours, refund thresholds, after-hours
  authority, SLA ownership, escalation path, approval workflow, and operator UI
  release sign-off.
- Engineering gate: single-person production money-moving thresholds remain INR
  0 and live money-moving support actions remain disabled until support runbook,
  finance approval, and approval record IDs are linked from the manifest.

### BD-004: Invoice, Credit Note, GST, And Revenue Recognition Close Rules

- Owner: Finance/Tax owner with V2-040 and V2-056 owners.
- Required decision: invoice and credit-note state requirements, GST treatment,
  provider fee/tax recognition, refund timing, settlement close package outputs,
  and revenue recognition policy.
- Engineering gate: production settlement close remains disabled until Finance
  approval and settlement report access evidence are linked from the manifest.

### BD-005: Pilot Tenant And Non-Zero Exposure Limits

- Owner: Pilot launch owner with Payments, Finance, Support, Store Operations,
  and SRE.
- Required decision: first pilot tenant/outlet, allowed operating hours, max paid
  orders per day, max amount per order, max daily gross amount, max refunds per
  day, pause thresholds, and customer/support communication plan.
- Engineering gate: live pilot exposure remains zero until per-tenant approval,
  smoke run IDs, support runbook evidence, and rollback owner evidence are
  linked from the manifest.

### BD-006: Webhook Auth Rotation Window

- Owner: Security owner with SRE.
- Required decision: previous-secret verify-only expiry window, change-window
  duration, rollback authority, and audit evidence requirements.
- Engineering gate: live webhook auth rotation cannot use previous-secret
  verification in production until secret version references, proof hashes,
  rotation approval, and `verify_until_at` evidence are linked from the
  manifest.

## Open Questions

No open question blocks implementation of fake adapters, schemas, RLS, contract
tests, and sandbox-only flows behind disabled live flags after global foundation
gates allow the work.

The blocked decisions above block production enablement and any live customer
money movement. PhonePe remains the selected provider path; unresolved work is
validating real artifacts and smoke evidence, not reopening provider selection.

## Definition Of Done

Implementation DoD behind disabled live flags:

- V2-012 schemas, RLS, state machines, adapter fakes, API contracts, event
  schemas, webhook ledger, refund idempotency, reconciliation, settlement facts,
  support APIs, tests, metrics, dashboards, alerts, and rollback controls are
  implemented and verified.
- Live flags remain disabled.
- Production blocked decisions are not bypassed.

Production DoD:

- Every blocked decision is resolved with evidence.
- Every production acceptance item passes.
- Live traffic is enabled tenant by tenant through launch readiness gates.

## Source References

- PhonePe Payment Gateway documentation:
  https://developer.phonepe.com/payment-gateway
- PhonePe authorization API:
  https://developer.phonepe.com/payment-gateway/website-integration/standard-checkout/api-integration/api-reference/authorization
- PhonePe initiate payment API:
  https://developer.phonepe.com/payment-gateway/website-integration/standard-checkout/api-integration/api-reference/create-payment/initiate-payment
- PhonePe order status API:
  https://developer.phonepe.com/payment-gateway/website-integration/standard-checkout/api-integration/api-reference/order-status
- PhonePe Website Standard Checkout introduction:
  https://developer.phonepe.com/payment-gateway/website-integration/standard-checkout/api-integration/api-integration-website
- PhonePe Webhook Handling:
  https://developer.phonepe.com/payment-gateway/website-integration/standard-checkout/api-integration/api-reference/webhook
- PhonePe Refund API:
  https://developer.phonepe.com/payment-gateway/website-integration/standard-checkout/api-integration/api-reference/refund
- PhonePe UAT Checklist:
  https://developer.phonepe.com/payment-gateway/uat-testing-go-live/uat-checklist
- PhonePe UAT Sandbox:
  https://developer.phonepe.com/payment-gateway/uat-testing-go-live/uat-sandbox
- PhonePe Go-Live:
  https://developer.phonepe.com/payment-gateway/uat-testing-go-live/go-live
