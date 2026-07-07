spec_id: V2-012
title: Razorpay Full Integration
contract_status: Implementation Contract Repaired - Production Blocked
production_enablement_status: Blocked Until Gate Evidence Exists
source_v2_spec: specs_v2/V2-012-razorpay-full-integration.md
worker_source: specs_v2_readiness_review/repair_packets/numbered/V2-012.repair.json
generated_at: 2026-06-13
repaired_at: 2026-06-15

# V2-012: Razorpay Full Integration Contract

## Status

Contract status: implementation contract repaired for engineering review behind disabled live flags.

Production enablement status: blocked. V2-012 must not be described as production-ready and must not move live customer money until every production gate and blocked decision in this spec has written evidence.

Allowed implementation work, after the global foundation gates allow V2-012 work, is limited to schema migrations, RLS, provider adapter interfaces, fake Razorpay fixtures, state-machine tests, OpenAPI contract tests, webhook ledger tests, refund idempotency tests, reconciliation jobs, settlement facts, observability, support tooling, and rollout/rollback controls with all live flags disabled.

Razorpay test credentials are expected and acceptable for non-live parity work. The user-supplied `razorpay.txt` evidence is classified as `test_mode_auth_evidence_for_sandbox_parity`, which is valid for sandbox/test-mode adapter work, state-machine tests, Checkout signature verification tests, fake-or-sandbox webhook/refund/reconciliation smoke where configured, and live-parity implementation planning. It is not live credential evidence.

Live prepaid checkout remains disabled until the production gate evidence bundle proves live credentials, live webhook secret, Route approvals, support/finance staffing, GST/invoice/CN behavior, retention approval, production smoke, monitoring, and rollback drills. Public Razorpay documentation can define engineering evidence defaults, but it cannot substitute for Zapna-specific live account access, key custody records, finance signoff, or production smoke artifacts.

Provider decision: Razorpay is the production payment provider path for prepaid payments in this spec. The user's statement that Razorpay is available is accepted as a provider-selection decision only; it is not accepted as production evidence, credential evidence, Route evidence, webhook evidence, refund evidence, settlement evidence, support evidence, finance approval, or launch approval. Once the real artifact below exists, remaining work is artifact validation and smoke verification, not provider selection.

## Owner

Primary owner: Payments owner.

Required production approvers: Finance, SRE, Security, Support, Store Operations, and the V2-023 launch owner.

Operational owners:

- API and domain services: Payments owner.
- Provider adapter and webhook workers: Payments owner with SRE review.
- Feature flags, alerts, and rollback execution: SRE.
- Refund, reversal, settlement, fee, and tax close rules: Finance.
- Support case lifecycle and operator UI workflow: Support owner.
- Secret storage, rotation, step-up, audit, and redaction: Security.
- Pilot tenant approval and go/no-go evidence: V2-023 launch owner.

## Summary

V2-012 defines Zapna's Razorpay prepaid integration for storefront orders. It covers Razorpay Orders, Checkout signature verification, capture or captured-payment verification, Route Linked Accounts, Route transfers, refunds, transfer reversals, provider webhooks, reconciliation, settlement facts, support recovery, analytics, and rollout controls.

Zapna ledgers are authoritative for Zapna payment state. Razorpay is a provider fact source whose identifiers, payload hashes, webhooks, and settlement reports are verified, mapped, deduped, and reconciled before they can change commerce state.

V2-012 does not own pricing, tax calculation, invoice issuance, catalog, inventory, address serviceability, or order fulfillment. It consumes frozen checkout facts and emits payment facts.

## Problem

The prior readiness state mixed implementation readiness with production enablement. Live-account, Route, support, finance, retention, GST, and rollout items block customer money movement. They do not justify incomplete local contracts for schemas, APIs, events, tests, or support recovery.

The repaired contract closes these implementation gaps:

- Provider events require a durable event ledger, raw payload hash, provider event ID handling, replay state, and dead-letter state.
- Tenant mapping never trusts request headers, URLs, body fields, provider notes, or client-supplied tenant hints.
- Provider order creation and capture require an existing V2-003 checkout intent, commerce order, active reservation evidence, and frozen V2-039 payable total.
- Refund retries preserve one provider idempotency key and one provider request body hash for the logical refund.
- Partial multi-transfer refunds use explicit transfer reversal intents.
- Live and test credentials cannot mix.
- Provider dashboard changes do not become Zapna truth until imported by reconciliation and accepted by a support or finance case.
- APIs, events, metrics, dashboards, RLS, acceptance criteria, and tests are locally deterministic.

## Goals

- Accept prepaid INR Razorpay payments only for an existing V2-003 checkout/order handoff.
- Keep COD disabled.
- Require a server-created Razorpay Order and verified Checkout signature.
- Require local provider account, order, payment, refund, transfer, reversal, and settlement mappings.
- Persist every provider webhook in a provider event ledger before business application.
- Use stable refund idempotency keys with `X-Refund-Idempotency`.
- Reconcile payments, refunds, transfers, reversals, settlements, provider fees, provider taxes, invoices, credit notes, order facts, and inventory snapshot references before settlement close.
- Keep live traffic gated by live credentials, live webhook secret, Route approvals, support/finance runbook, smoke evidence, observability, retention approval, and rollback drills.

## Public-Source-Backed Payment Evidence Defaults

- Live account evidence must distinguish Razorpay test and live modes, record the live Merchant ID/account scope, key id reference, secret custody location, rotation plan, allowed app/site whitelist, environment binding, and two-person approval. Key secrets must never appear in specs, tickets, logs, source, screenshots, or research artifacts.
- Test-mode credential evidence may unblock sandbox/staging adapter work and parity tests only. Live credentials will be provided later after the integration works and must be referenced through environment variables, secret-manager, or KMS evidence; live key material must never be committed in a plaintext repo file.
- Webhook evidence must prove endpoint mode, enabled events, `X-Razorpay-Signature` verification over the exact raw body with the active or previous verify-only webhook secret, duplicate/replay handling, invalid-signature denial, and secret-rotation behavior before any webhook can update payment, refund, settlement, invoice, or revenue state.
- Refund evidence must use one stable `X-Refund-Idempotency` key and identical retry body per logical refund, preserve 409/in-progress handling, and link refund id, amount allocation, credit-note/no-adjustment classification, approver, case, reconciliation status, and settlement impact.
- Route and settlement evidence must link Linked Account status, product configuration/Route activation, transfer creation source, transfer reversal or `reverse_all` rule, settlement/recon report access, UTR/settlement identifiers where available, fee/tax lines, and finance close package approval.
- Test/live separation evidence must prove distinct keys, provider object IDs, webhook secrets, settlement imports, smoke artifacts, idempotency keys, and dashboards for test versus live. Any mixed-mode artifact keeps live flags disabled.
- These defaults do not close BD-001 through BD-006; Razorpay live account approval, Route activation, retention approval, support/finance operating model, GST close rules, pilot exposure limits, and production webhook rotation windows remain blocked decisions.

### `razorpay_production_evidence_manifest`

Production Razorpay intake is accepted only through a checked-in or ticket-linked manifest named `razorpay_production_evidence_manifest` for the exact target tenant/outlet/account/environment. The manifest may contain safe identifiers, artifact paths, approval IDs, secret-manager or KMS references, and proof hashes only. It must not contain raw API key secrets, webhook secrets, Basic Auth values, private keys, bearer tokens, card/UPI/payment-instrument data, raw provider payloads, customer PII, or screenshots that expose secrets.

Required manifest fields:

- `environment`: `live` or explicitly named pre-live environment; production customer money requires `live`.
- `razorpay_account_reference`: Merchant ID, account ID, or safe account reference accepted by Payments and Security.
- `live_mode_status`: live mode enabled/disabled state plus Dashboard evidence path and hash.
- `key_custody_secret_manager_ref`: secret-manager/KMS reference for live key material, key ID reference, custodian, rotation policy, and proof hash; raw secrets are forbidden.
- `webhook_secret_version_ref`: secret-manager/KMS version reference for the active webhook secret and any previous verify-only secret, with `verify_until_at`, proof hash, and rotation approval.
- `webhook_url`: production webhook endpoint URL, mode, owner service, TLS/proxy path, and deployment artifact hash.
- `allowed_event_list`: exact Razorpay event names enabled for the webhook, mapped to local handling states and dead-letter policy.
- `route_linked_account_status`: Route activation/product configuration status, linked-account IDs or safe references, dashboard/API evidence path, and required only-if-used split/transfer model.
- `capture_mode`: Dashboard/API capture setting, local capture policy, and evidence that V2-012 capture behavior matches the selected mode.
- `refund_idempotency_evidence`: proof that refund retries use stable `X-Refund-Idempotency` keys and identical retry body hashes, including 409/in-progress handling evidence.
- `settlement_report_access`: Dashboard report access or `/v1/settlements/recon/combined` access evidence, report sample hash, owner, and finance close package link.
- `test_live_separation_evidence`: proof that test and live keys, webhook secrets, provider object IDs, idempotency keys, settlement imports, dashboards, and smoke artifacts cannot mix.
- `smoke_run_ids`: internal live low-value payment, refund, duplicate webhook replay, invalid-signature denial, provider-order recovery, settlement import, cross-tenant denial, dashboard bundle, and rollback drill run IDs.
- `finance_approval`: Finance approval record for refunds, settlement close, provider fees/taxes, invoice/CN/GST treatment, and revenue recognition.
- `support_runbook`: support runbook path, staffing/escalation approval, refund authority coverage, customer messaging approval, and drill evidence.
- `rollback_owner`: named SRE rollback commander, Payments owner, backup owner, rollback trigger policy, and rollback drill evidence.
- `review_expiry_date`: review date, expiry date, revalidation owner, and rule that expired manifests automatically keep live flags disabled.

The manifest must include `artifact_file_path`, `artifact_sha256`, `approval_record_id`, `approved_by`, and `approved_at` for each evidence class. A manifest with placeholders, missing hashes, expired review, mixed test/live evidence, or approval records outside the target tenant/outlet/account keeps `payments.razorpay.live_mode` and all live money-moving flags disabled.

BD-001 through BD-006 remain blocked until the actual manifest artifact, file path, SHA-256 hash, owner approval record, and smoke evidence exist and are validated. Public Razorpay docs and provider availability choose the engineering path; they do not close Zapna production gates.

The sanitized user-supplied test-key evidence does not close production blockers. Production live money movement remains blocked until live environment or secret-manager references, live webhook secret references, Route/settlement/refund evidence, finance approval, support runbook, rollback owner, and smoke run IDs are present in the validated manifest.

## Non-Goals

- COD, cash reconciliation, cash refunds, or cash collection.
- ONDC payment or settlement.
- Wallet, loyalty, subscriptions, rider tipping, direct rider payout, or customer stored instruments.
- Tax invoice numbering, IRP submission, or credit-note issuance. V2-040 owns those artifacts.
- GST rate-change policy and DPDP retention policy. V2-056 and V2-052 own the canonical rules.
- A provider dashboard replacement.
- Any payment flow for an order that does not already exist in Zapna.
- Any AI, RAG, or LLM behavior.

## Users and Personas

- Customer: pays for their own order and views payment/refund status.
- Store owner: completes payment onboarding and views settlement status.
- Store operator: views order payment/refund blockers for tenant orders.
- Support agent: investigates stuck payments, refunds, events, and recovery cases.
- Finance operator: reviews settlement, provider fees/taxes, reversals, mismatches, waivers, and close packages.
- Platform admin: rotates provider credentials and webhook secrets under high-risk controls.
- System worker: creates provider objects, applies webhooks, retries safely, reconciles provider state, and imports settlements.

## Assumptions And Dependencies

### Implementation Required Or Fakeable

| Spec | Contract used by V2-012 |
|---|---|
| V2-003 | Existing checkout intent, commerce order, active reservation, order payment handoff, captured-payment acceptance, refund-required states. |
| V2-004 | API envelope, request IDs, idempotency behavior, RLS, service principals, raw webhook route exception. |
| V2-024 | Catalog, listing, outlet, warehouse, UOM, MRP, and inventory snapshot references. |
| V2-026 | Capabilities, target-bound step-up, service identity, two-person approval. |
| V2-039 | Frozen payable total, tax snapshot reference, discount/funding allocation, transfer split inputs. |
| V2-048 | Payment kill switches and disabled-by-default live flags. |
| V2-050 | `/v1` route namespace and generated-client compatibility. |
| V2-051 | Event registry compatibility. This spec owns the V2-012 event payload contract until V2-051 rejects or supersedes it. |
| V2-052 | Audit retention, provider payload retention, redaction, export, legal hold, and deletion policy. |

### Production Gates

V2-023 launch readiness, V2-040/V2-056 tax/invoice behavior, Razorpay live account approvals, Route activation, support/finance staffing, V2-052 retention approval, production smoke, and rollback drills gate production traffic.

### Release-Cut Build-Start Patch - 2026-06-16

Build-start scope for the first stable release slice is Razorpay sandbox/test mode only. Test API keys prove sandbox parity only: adapter compatibility, signature handling, fake-or-sandbox webhook/refund/reconciliation behavior, and live-parity implementation planning. They do not prove production enablement, live key custody, Route activation, support/finance readiness, production smoke, or any live customer money movement. Live enablement requires a later validated `razorpay_production_evidence_manifest` for the exact target scope.

QR and BYO-ERP commerce flows must never initiate Razorpay order creation, Checkout, capture, refund, transfer reversal, or other payment side effects until V2-003/V2-039/V2-040/V2-056 canonical checks have all passed in the same checkout handoff: durable commerce order exists, active stock reservation exists, frozen price/tax snapshot references are present, and canonical store/serviceability revalidation succeeds. QR attribution, preferred-store suggestions, ERP mirror rows, and support notes are not payment authority and cannot bypass these prerequisites.

## Source Of Truth

### Canonical Ownership

| Fact | Source of truth | V2-012 behavior |
|---|---|---|
| Customer identity, session, step-up, device binding | V2-026 | Consumes authorization claims and target-bound step-up proof; fails closed when missing. |
| Commerce order, checkout intent, order payment state | V2-003 | Reads and updates only through accepted payment handoff and captured-payment acceptance contracts. |
| Pricing, promotions, taxes at checkout | V2-039 | Consumes frozen payable total and split inputs without recomputation. |
| Catalog, inventory, stock reservation evidence | V2-024 and V2-003 | Reads snapshot references and active reservation evidence; never mutates inventory. |
| Provider order/payment/refund/transfer/reversal/settlement facts | V2-012 local ledgers | Authoritative for Zapna payment state after verification, mapping, and transition guard success. |
| Provider raw facts | Razorpay verified payloads, fetches, and reports | Evidence only; never directly authoritative until imported into V2-012 rows. |
| Invoices and credit notes | V2-040 | V2-012 blocks settlement close when required artifact state is missing or mismatched. |
| Retention/redaction | V2-052 | V2-012 stores only approved classes; production blocked until V2-052 approval exists. |
| Event registry | V2-051 | V2-012 emits the schemas in this spec and must pass registry compatibility before release. |

### Precedence Rules

1. A client callback cannot advance fulfillment by itself.
2. A provider webhook cannot create a Zapna commerce order or payment intent.
3. Provider notes are opaque references only and cannot supply tenant, amount, order, customer, or support truth.
4. Local transition guards win over provider event ordering. Out-of-order events are persisted and applied only if legal for current state.
5. Frozen V2-039 payable totals are the only amount V2-012 may charge or capture.
6. Manual provider dashboard actions are not Zapna truth until reconciliation imports provider evidence and a support/finance case accepts it.
7. Settlement close requires agreement between V2-012 ledgers, Razorpay settlement facts, V2-003 order facts, V2-024 inventory snapshot references, V2-040 invoice/CN facts, provider fee facts, and provider tax facts.

### State-Changing Surface Contract

| Surface | Producer | Consumer | Source of truth changed | Audit | Rollback and recovery |
|---|---|---|---|---|---|
| Payment profile create/resume | Store owner or onboarding worker | Payments API | `razorpay_payment_profile` | `payment_profile.audit` | Disable profile flag; keep reads and sync. |
| Provider order create/recover | Customer checkout API or worker | Razorpay adapter | `payment_intent` | `payment_intent.audit` | Kill new order flag; recover by receipt. |
| Checkout verification/capture | Customer callback and capture worker | Payments domain, V2-003 | `payment_attempt`, `payment_intent` | `payment_attempt.audit` | Stop capture flag; fetch provider status and reconcile. |
| Webhook ingest/apply | Razorpay | Webhook ledger and event worker | `razorpay_provider_event`, mapped ledgers | `provider_event.audit` | Keep ingest on; pause apply flag; replay after fix. |
| Refund and reversal | Support/system/finance | Refund and reversal workers | `refund_intent`, `refund_attempt`, `transfer_reversal_intent` | `refund.audit`, `reversal.audit` | Stop provider sends; reconcile unknowns before retry. |
| Reconciliation and settlement close | Finance/system worker | Settlement ledger | `settlement_ledger`, mismatch rows | `settlement.audit` | Reopen close package; preserve immutable facts. |
| Admin replay/secret rotation | SRE/support/platform admin | System workers | event replay state or secret version state | immutable admin audit | Revert active secret pointer only through two-person change. |

## Functional Requirements

### Defaults And Eligibility

- FR-001: Razorpay prepaid is the only V2-012 payment method.
- FR-002: COD is disabled. `payment.cod.enabled` defaults false and release gates fail if it is enabled without a separate COD contract.
- FR-003: V2-012 accepts only a V2-003 payment handoff containing `checkout_intent_id`, `commerce_order_id`, `tenant_id`, `outlet_id`, active reservation evidence, frozen payable total, currency, tax snapshot reference, pricing snapshot reference, and transfer split inputs.
- FR-004: New provider order creation is blocked unless the tenant/outlet payment profile is active, Route product status is `activated`, live/test environment matches, relevant flags are enabled, and no tenant suspension block is active.
- FR-005: Live mode is disabled by default at global, environment, tenant, outlet, and route levels.

### Provider Order And Checkout

- FR-006: Razorpay Orders are created server-side only.
- FR-007: Provider order receipt is deterministic, ASCII, and within Razorpay length constraints: `zp_<env>_<commerce_order_short>`.
- FR-008: Provider notes contain opaque Zapna IDs only; no customer phone, email, address, item names, cart lines, support notes, or raw tenant names.
- FR-009: If provider order creation times out, recovery fetches or reconciles by receipt before any retry that could create a duplicate provider order.
- FR-010: Checkout callback requires `razorpay_order_id`, `razorpay_payment_id`, and `razorpay_signature`.
- FR-011: Signature verification uses HMAC-SHA256 over `razorpay_order_id + "|" + razorpay_payment_id` with the environment key secret and constant-time comparison.
- FR-012: Capture requires locked local rows, exact amount match to the frozen payable total, valid provider order mapping, idempotency key, and V2-003 order acceptance path.
- FR-013: A client callback alone cannot advance fulfillment.
- FR-014: Duplicate Checkout verification returns the stored idempotent result and never schedules a second capture.

### Provider Webhooks

- FR-015: Webhook endpoint is `POST /v1/webhooks/razorpay`.
- FR-016: The endpoint accepts raw bytes and headers. Business JSON parsing happens only after signature verification.
- FR-017: `raw_payload_sha256` over exact raw bytes is stored for every received event before business parsing.
- FR-018: Signature verification uses the active webhook secret version, or a previous verify-only version until its configured `verify_until_at`.
- FR-019: Deduplicate globally by `(environment, provider_event_id)` from `x-razorpay-event-id`.
- FR-020: Same `(environment, provider_event_id)` with a different `raw_payload_sha256` is persisted as provider/audit `hash_mismatch`, produces a P0 alert, returns 202 to the provider, and is never applied automatically. This provider body hash is not HTTP replay authority.
- FR-021: Missing provider event ID after a valid signature is persisted as `missing_event_id`, dead-lettered, returns 202, and requires provider fetch or support/SRE review.
- FR-022: Tenant mapping uses only server-owned provider account, order, payment, refund, transfer, or settlement mappings.
- FR-023: Verified but unmapped events are persisted as `verified_unmapped` and reconciled later.
- FR-024: Out-of-order events are legal inputs and must be compared against current local state before applying.
- FR-025: Malformed JSON after valid signature is stored as `malformed_json`, dead-lettered, and reconciled through provider fetch before retrying any money movement.

Provider webhook close rule: only signed webhook payloads verified against the raw request body and an approved current or previous verify-only secret may become finance/tax evidence. Invalid-signature, stale, duplicate, parsed-before-verification, or V2-052-unapproved raw provider payloads must be rejected or quarantined and must not update settlement close, refund close, invoice/CN/DN state, or revenue recognition.

### Refunds And Transfer Reversals

- FR-026: Every refund starts as one logical `refund_intent`.
- FR-027: Provider refund idempotency key is stable: `rfnd_<refund_intent_id>`.
- FR-028: Provider refund retries use the same `X-Refund-Idempotency` key and identical provider request body hash.
- FR-029: Attempt number must not appear in the provider idempotency key.
- FR-030: Full refunds or single-transfer partial refunds may use `reverse_all=true` only when the stored transfer ledger proves eligibility.
- FR-031: Partial refunds across multiple transfers must create explicit `transfer_reversal_intent` rows and must not use `reverse_all`.
- FR-032: Transfer reversal calls are locally idempotent through unique local keys, fetch-before-retry, provider notes hash, and support review after uncertain timeouts.
- FR-033: Customer refund status can show processing before credit-note availability, but settlement close remains blocked until required V2-040 artifacts are present.

Refund/reversal evidence default: a production refund is finance-closeable only when evidence records original payment id, refund id, idempotency key or duplicate-prevention proof, refund amount allocation, credit-note or no-GST-adjustment classification, Route transfer reversal or reverse_all decision, settlement impact, reconciliation status, approver, timestamp, and tenant/outlet scope. Refund evidence without transfer/reversal and settlement linkage is insufficient for production acceptance.

### Reconciliation, Settlement, And Support

- FR-034: Reconciliation compares provider orders, payments, refunds, transfers, reversals, settlement reports, provider fees, provider taxes, invoices, credit notes, order facts, and inventory snapshot references to local ledgers.
- FR-035: Settlement close blocks on payment, refund, transfer, reversal, invoice, credit-note, order, inventory, provider fee, or provider tax mismatches.

Repo-default finance/tax close policy: production settlement close, revenue recognition, refund close, and GST adjustment remain fail-closed unless the close package links the approved invoice/CN/DN state, customer taxable value, customer GST, provider fee, provider fee tax, refund timing, transfer/reversal state, settlement identifier, and V2-056 GST interpretation approval. Provider fee/tax lines must not be netted against customer GST or invoice/CN/DN tax amounts. Missing or stale Finance/Tax/Legal approval keeps production money movement and close outputs blocked.

- FR-036: Support actions require capability, support case, safe reason code, immutable audit, and step-up where risk requires it.
- FR-037: Manual production money-moving support actions use a default single-person threshold of INR 0. Any production support-initiated refund, provider refund retry, transfer reversal retry, settlement waiver, or provider event replay that can affect money requires two-person approval until a non-zero threshold is approved in a blocked decision.
- FR-038: Provider dashboard manual actions are not authoritative until reconciliation imports them and a support/finance case accepts the evidence.

## Non-Functional Requirements

- All money values are signed `BIGINT` paise; launch currency is `INR`.
- Provider mutating workers are at-least-once and locally idempotent.
- Webhook ingest verifies, persists, and acknowledges accepted, duplicate, unmapped, or dead-lettered events within 2 seconds p95; business application may be asynchronous.
- Payment status reads are p95 under 300 ms excluding provider fetches.
- Provider outages fail closed for new payment, refund, transfer reversal, and settlement close operations.
- Recovery rows remain readable and recoverable during provider outages and kill-switch rollback.
- All state transitions run inside database transactions with version checks or equivalent compare-and-swap guards.
- All admin/support money actions are audit-emitting and case-scoped.

## Domain Invariants

- A Zapna commerce order exists before Razorpay order creation or capture.
- One captured provider payment may fund an order unless a later split-payment spec is accepted.
- Provider identifiers map to exactly one Zapna tenant/resource per environment.
- Webhook tenant mapping never trusts request tenant hints.
- Refund amount cannot exceed captured amount minus pending/processed refunds.
- A logical refund has one provider idempotency key for its lifetime.
- Transfer reversal amount cannot exceed remaining reversible transfer amount.
- Settlement close requires payment, refund, transfer, reversal, invoice/CN, order, inventory, provider fee, and provider tax agreement.
- Test and live environments never share credentials, secrets, provider IDs, idempotency keys, or settlement close packages.

## Data Model And DDL Contract

The following is the minimum implementable DDL contract. Implementations may add internal columns, but must not remove these columns, constraints, indexes, RLS policies, transition guards, or audit hooks.

### Common Columns

Every tenant-scoped table includes:

- `id UUID PRIMARY KEY`
- `tenant_id UUID NOT NULL`
- `created_at TIMESTAMPTZ NOT NULL`
- `updated_at TIMESTAMPTZ NOT NULL`
- `created_by_actor_type TEXT NOT NULL`
- `created_by_actor_id UUID NULL`
- `updated_by_actor_type TEXT NOT NULL`
- `updated_by_actor_id UUID NULL`
- `version BIGINT NOT NULL DEFAULT 1`

Every provider object table includes:

- `environment TEXT NOT NULL CHECK (environment IN ('test','live'))`
- `provider TEXT NOT NULL DEFAULT 'razorpay'`
- `last_provider_fetch_at TIMESTAMPTZ NULL`
- `provider_payload_hash TEXT NULL`
- `provider_payload_redaction_version TEXT NULL`

All state-changing tables emit immutable audit records with `audit_event_type`, `resource_type`, `resource_id`, `tenant_id`, `environment`, `actor_type`, `actor_id`, `support_case_id`, `step_up_proof_id`, `approval_id`, `before_status`, `after_status`, `reason_code`, `request_id`, `idempotency_key_hash`, `provider_object_id`, `safe_payload`, and `created_at`.

### Required Enums

| Enum | Values |
|---|---|
| `payment_profile_status` | `draft`, `kyc_pending`, `account_created`, `route_requested`, `active`, `suspended`, `disabled`, `rejected` |
| `route_product_status` | `not_requested`, `requested`, `activated`, `rejected`, `suspended`, `unknown` |
| `provider_event_mapping_state` | `unverified`, `verified_unmapped`, `mapped`, `missing_event_id`, `hash_mismatch`, `malformed_json`, `tenant_conflict` |
| `provider_event_processing_state` | `received`, `duplicate`, `queued`, `applied`, `ignored_illegal_transition`, `dead_lettered`, `replay_requested`, `replay_applied`, `failed_retryable`, `failed_terminal` |
| `payment_intent_status` | `provider_order_create_pending`, `provider_order_created`, `client_attempt_pending`, `signature_verified`, `capture_requested`, `captured_pending_order_acceptance`, `captured`, `provider_order_unknown_after_timeout`, `provider_order_create_failed`, `payment_failed`, `capture_unknown_after_timeout`, `capture_failed_retryable`, `capture_failed_terminal`, `refund_required_order_rejected`, `payment_reconciliation_required`, `partially_refunded`, `fully_refunded` |
| `payment_attempt_status` | `callback_received`, `signature_valid`, `signature_invalid`, `provider_fetch_pending`, `capture_pending`, `captured`, `failed`, `duplicate_ignored`, `reconciliation_required` |
| `transfer_status` | `planned`, `provider_pending`, `provider_processed`, `settlement_pending`, `settled`, `provider_unknown_after_timeout`, `provider_failed_retryable`, `provider_failed_terminal`, `reconciliation_required` |
| `refund_status` | `intent_created`, `approval_pending`, `approved`, `provider_request_pending`, `provider_pending`, `provider_processed`, `transfer_reversal_pending`, `credit_note_pending`, `reconciled`, `cancelled_before_provider`, `rejected`, `provider_unknown_after_timeout`, `provider_failed_retryable`, `provider_failed_terminal`, `refund_reconciliation_required` |
| `reversal_status` | `planned`, `provider_request_pending`, `provider_succeeded`, `reconciled`, `provider_unknown_after_timeout`, `provider_failed_retryable`, `provider_failed_terminal`, `reversal_reconciliation_required`, `finance_adjustment_required` |
| `settlement_status` | `imported`, `matching`, `blocked`, `waiver_requested`, `waived`, `closed`, `reopened` |
| `mismatch_status` | `detected`, `assigned`, `evidence_attached`, `resolved`, `waiver_requested`, `waived`, `blocked_close` |
| `support_case_status` | `opened`, `triaged`, `approval_pending`, `approved`, `executed`, `reconciled`, `closed`, `rejected` |

### Tables

#### `razorpay_payment_profile`

Purpose: tenant/outlet/environment provider account and Route status.

Required columns: common columns plus `outlet_id UUID NOT NULL`, `provider_account_id TEXT NULL`, `merchant_reference_id TEXT NOT NULL`, `profile_status payment_profile_status NOT NULL`, `route_product_status route_product_status NOT NULL`, `environment TEXT NOT NULL`, `onboarding_error_code TEXT NULL`, `onboarding_error_message_safe TEXT NULL`, `route_error_code TEXT NULL`, `route_error_message_safe TEXT NULL`, `live_enablement_blocked_reason TEXT NULL`, `last_sync_at TIMESTAMPTZ NULL`, `activated_at TIMESTAMPTZ NULL`, `suspended_at TIMESTAMPTZ NULL`, `support_case_id UUID NULL`.

Constraints and indexes:

- Unique `(environment, tenant_id, outlet_id)`.
- Unique `(environment, provider_account_id)` where `provider_account_id IS NOT NULL`.
- Index `(tenant_id, outlet_id, profile_status, route_product_status)`.
- Check live profiles cannot be `active` when `route_product_status <> 'activated'`.

RLS:

- Store owner/operator reads only their tenant/outlet rows.
- Payments service principal can write.
- Support reads require support capability and support case.
- Platform admin secret rotation cannot read provider secret material through this table.

#### `razorpay_provider_event`

Purpose: immutable raw webhook ledger and replay ledger.

Required columns: `id UUID PRIMARY KEY`, `environment TEXT NOT NULL`, `provider_event_id TEXT NULL`, `raw_payload_sha256 TEXT NOT NULL`, `signature_header_hash TEXT NOT NULL`, `secret_version_id UUID NULL`, `signature_verification_status TEXT NOT NULL`, `mapping_state provider_event_mapping_state NOT NULL`, `processing_state provider_event_processing_state NOT NULL`, `provider_object_type TEXT NULL`, `provider_object_id TEXT NULL`, `tenant_id UUID NULL`, `mapped_resource_type TEXT NULL`, `mapped_resource_id UUID NULL`, `received_at TIMESTAMPTZ NOT NULL`, `verified_at TIMESTAMPTZ NULL`, `applied_at TIMESTAMPTZ NULL`, `dead_letter_reason_code TEXT NULL`, `dead_lettered_at TIMESTAMPTZ NULL`, `replay_requested_by_actor_id UUID NULL`, `replay_support_case_id UUID NULL`, `replay_reason_code TEXT NULL`, `last_error_code TEXT NULL`, `last_error_safe TEXT NULL`, `attempt_count INT NOT NULL DEFAULT 0`, `version BIGINT NOT NULL DEFAULT 1`.

Constraints and indexes:

- Unique `(environment, provider_event_id)` where `provider_event_id IS NOT NULL`.
- Unique `(environment, provider_event_id, raw_payload_sha256)` where `provider_event_id IS NOT NULL`.
- Index `(environment, raw_payload_sha256)`.
- Index `(environment, mapping_state, processing_state, received_at)`.
- Index `(tenant_id, mapped_resource_type, mapped_resource_id)`.

Transition guards:

- `unverified` can only move to verified/dead-letter states after signature evaluation.
- `hash_mismatch`, `missing_event_id`, `malformed_json`, and `tenant_conflict` cannot move to `applied` without explicit replay approval and a successful provider fetch.
- Duplicate events return stored result and do not change mapped ledgers.

RLS:

- No customer/store actor access.
- Support/SRE read requires capability and case.
- Webhook service principal may insert.
- Event apply worker may update processing state.

#### `payment_intent`

Purpose: local payment lifecycle for one commerce order.

Required columns: common columns plus `checkout_intent_id UUID NOT NULL`, `commerce_order_id UUID NOT NULL`, `outlet_id UUID NOT NULL`, `environment TEXT NOT NULL`, `currency CHAR(3) NOT NULL DEFAULT 'INR'`, `amount_paise BIGINT NOT NULL`, `pricing_snapshot_id UUID NOT NULL`, `tax_snapshot_id UUID NOT NULL`, `reservation_evidence_id UUID NOT NULL`, `transfer_split_snapshot_id UUID NULL`, `provider_order_id TEXT NULL`, `provider_receipt TEXT NOT NULL`, `provider_order_status TEXT NULL`, `status payment_intent_status NOT NULL`, `capture_mode TEXT NOT NULL CHECK (capture_mode IN ('manual','captured_by_provider'))`, `captured_amount_paise BIGINT NOT NULL DEFAULT 0`, `captured_at TIMESTAMPTZ NULL`, `v2_003_acceptance_status TEXT NULL`, `last_reconciliation_at TIMESTAMPTZ NULL`, `support_case_id UUID NULL`.

Constraints and indexes:

- Unique `(tenant_id, commerce_order_id)`.
- Unique `(environment, provider_order_id)` where `provider_order_id IS NOT NULL`.
- Unique `(environment, provider_receipt)`.
- Check `amount_paise > 0`.
- Check `captured_amount_paise BETWEEN 0 AND amount_paise`.
- Index `(tenant_id, checkout_intent_id)`.
- Index `(tenant_id, status, updated_at)`.

Transition guards:

- Cannot enter `provider_order_created` without provider order ID and exact amount.
- Cannot enter `signature_verified` without a valid `payment_attempt`.
- Cannot enter `captured_pending_order_acceptance` without locked V2-003 acceptance attempt.
- Cannot enter `captured` without V2-003 captured-payment acceptance.
- Cannot transition from `captured` to `payment_failed`.

#### `payment_attempt`

Purpose: Checkout callback or provider payment attempt.

Required columns: common columns plus `payment_intent_id UUID NOT NULL REFERENCES payment_intent(id)`, `environment TEXT NOT NULL`, `provider_order_id TEXT NOT NULL`, `provider_payment_id TEXT NULL`, `signature_status TEXT NOT NULL`, `status payment_attempt_status NOT NULL`, `amount_paise BIGINT NOT NULL`, `currency CHAR(3) NOT NULL`, `checkout_callback_hash TEXT NOT NULL`, `provider_payment_status TEXT NULL`, `capture_request_hash TEXT NULL`, `idempotency_key_hash TEXT NOT NULL`, `failure_code TEXT NULL`, `failure_safe_message TEXT NULL`, `captured_at TIMESTAMPTZ NULL`.

Constraints and indexes:

- Unique `(environment, provider_payment_id)` where `provider_payment_id IS NOT NULL`.
- Unique `(payment_intent_id, idempotency_key_hash)`.
- FK `payment_intent_id`.
- Check callback provider order equals parent provider order.
- Check amount/currency equals parent frozen amount/currency.

#### `transfer_intent`

Purpose: planned and actual Route transfers from a captured payment.

Required columns: common columns plus `payment_intent_id UUID NOT NULL REFERENCES payment_intent(id)`, `environment TEXT NOT NULL`, `outlet_id UUID NOT NULL`, `recipient_provider_account_id TEXT NOT NULL`, `amount_paise BIGINT NOT NULL`, `currency CHAR(3) NOT NULL DEFAULT 'INR'`, `split_snapshot_id UUID NOT NULL`, `provider_transfer_id TEXT NULL`, `provider_transfer_status TEXT NULL`, `status transfer_status NOT NULL`, `remaining_reversible_paise BIGINT NOT NULL`, `settlement_ledger_id UUID NULL`.

Constraints and indexes:

- Unique `(environment, provider_transfer_id)` where present.
- Unique `(payment_intent_id, recipient_provider_account_id, split_snapshot_id)`.
- Check `remaining_reversible_paise BETWEEN 0 AND amount_paise`.
- Recipient account must match active server-owned payment profile at creation time.

#### `refund_intent`

Purpose: logical refund with stable provider idempotency.

Required columns: common columns plus `payment_intent_id UUID NOT NULL REFERENCES payment_intent(id)`, `source_type TEXT NOT NULL`, `source_id UUID NOT NULL`, `amount_paise BIGINT NOT NULL`, `currency CHAR(3) NOT NULL DEFAULT 'INR'`, `reason_code TEXT NOT NULL`, `status refund_status NOT NULL`, `provider_idempotency_key TEXT NOT NULL`, `provider_request_body_sha256 TEXT NULL`, `approval_id UUID NULL`, `support_case_id UUID NULL`, `requires_credit_note BOOLEAN NOT NULL DEFAULT true`, `credit_note_status TEXT NULL`, `customer_visible_status TEXT NOT NULL`.

Constraints and indexes:

- Unique `(tenant_id, source_type, source_id, payment_intent_id)`.
- Unique `(provider_idempotency_key)`.
- Check `amount_paise > 0`.
- Check total active refunds for payment do not exceed captured amount minus terminal failed/cancelled refunds.

#### `refund_attempt`

Purpose: provider refund send/retry attempts.

Required columns: common columns plus `refund_intent_id UUID NOT NULL REFERENCES refund_intent(id)`, `environment TEXT NOT NULL`, `attempt_number INT NOT NULL`, `provider_refund_id TEXT NULL`, `provider_idempotency_key TEXT NOT NULL`, `request_body_sha256 TEXT NOT NULL`, `provider_status TEXT NULL`, `status TEXT NOT NULL`, `failure_code TEXT NULL`, `failure_safe_message TEXT NULL`, `sent_at TIMESTAMPTZ NULL`, `reconciled_at TIMESTAMPTZ NULL`.

Constraints and indexes:

- Unique `(refund_intent_id, attempt_number)`.
- Unique `(environment, provider_refund_id)` where present.
- Check provider idempotency key equals parent `refund_intent.provider_idempotency_key`.
- Check request hash equals parent `provider_request_body_sha256` after first send.

#### `transfer_reversal_intent`

Purpose: explicit transfer reversals for partial multi-transfer refunds.

Required columns: common columns plus `refund_intent_id UUID NOT NULL REFERENCES refund_intent(id)`, `transfer_intent_id UUID NOT NULL REFERENCES transfer_intent(id)`, `environment TEXT NOT NULL`, `amount_paise BIGINT NOT NULL`, `provider_reversal_id TEXT NULL`, `provider_notes_sha256 TEXT NOT NULL`, `local_idempotency_key TEXT NOT NULL`, `status reversal_status NOT NULL`, `support_case_id UUID NULL`, `failure_code TEXT NULL`, `failure_safe_message TEXT NULL`.

Constraints and indexes:

- Unique `(tenant_id, refund_intent_id, transfer_intent_id)`.
- Unique `(environment, provider_reversal_id)` where present.
- Unique `(local_idempotency_key)`.
- Check amount does not exceed `transfer_intent.remaining_reversible_paise` under lock.

#### `settlement_ledger`

Purpose: provider settlement imports, mismatch lifecycle, close packages, fees, and taxes.

Required columns: common columns plus `environment TEXT NOT NULL`, `provider_settlement_id TEXT NOT NULL`, `settlement_date DATE NOT NULL`, `currency CHAR(3) NOT NULL DEFAULT 'INR'`, `gross_amount_paise BIGINT NOT NULL`, `provider_fee_paise BIGINT NOT NULL`, `provider_tax_paise BIGINT NOT NULL`, `net_amount_paise BIGINT NOT NULL`, `payment_total_paise BIGINT NOT NULL`, `refund_total_paise BIGINT NOT NULL`, `transfer_total_paise BIGINT NOT NULL`, `reversal_total_paise BIGINT NOT NULL`, `invoice_match_status TEXT NOT NULL`, `credit_note_match_status TEXT NOT NULL`, `order_match_status TEXT NOT NULL`, `inventory_snapshot_match_status TEXT NOT NULL`, `status settlement_status NOT NULL`, `mismatch_count INT NOT NULL DEFAULT 0`, `close_package_hash TEXT NULL`, `closed_by_actor_id UUID NULL`, `closed_at TIMESTAMPTZ NULL`, `waiver_approval_id UUID NULL`.

Constraints and indexes:

- Unique `(environment, provider_settlement_id)`.
- Unique `(tenant_id, environment, settlement_date, provider_settlement_id)`.
- Check `gross_amount_paise - provider_fee_paise - provider_tax_paise - refund_total_paise = net_amount_paise` for provider-reported arithmetic rows, unless a mismatch row exists.
- Index `(tenant_id, settlement_date, status)`.

#### `razorpay_reconciliation_mismatch`

Purpose: deterministic mismatch tracking.

Required columns: common columns plus `environment TEXT NOT NULL`, `scope_type TEXT NOT NULL`, `scope_id TEXT NOT NULL`, `mismatch_type TEXT NOT NULL`, `severity TEXT NOT NULL CHECK (severity IN ('P0','P1','P2'))`, `expected_source TEXT NOT NULL`, `actual_source TEXT NOT NULL`, `expected_value_hash TEXT NOT NULL`, `actual_value_hash TEXT NOT NULL`, `safe_summary TEXT NOT NULL`, `status mismatch_status NOT NULL`, `assigned_owner TEXT NOT NULL`, `support_case_id UUID NULL`, `finance_case_id UUID NULL`, `waiver_approval_id UUID NULL`, `resolved_at TIMESTAMPTZ NULL`.

Constraints and indexes:

- Unique `(environment, scope_type, scope_id, mismatch_type, expected_value_hash, actual_value_hash)`.
- Index `(tenant_id, status, severity, created_at)`.

### Migration Order

1. Create enums.
2. Create tables without live flags enabled.
3. Add FKs, unique indexes, partial indexes, and check constraints.
4. Add RLS policies and service-principal policies.
5. Add audit triggers/hooks.
6. Add transition guard functions or equivalent domain guard tests.
7. Seed disabled feature flags.
8. Install fake provider fixtures.
9. Run contract, migration, RLS, and transition tests before any sandbox traffic.

## API Contract

All authenticated endpoints use V2-004 `/v1` envelope, request ID, tenant context, idempotency, pagination, RLS, and error conventions. The webhook endpoint is unauthenticated but signature-protected and rate-limited.

### Common Envelope

Success:

```json
{
  "request_id": "req_01J...",
  "data": {},
  "error": null
}
```

Failure:

```json
{
  "request_id": "req_01J...",
  "data": null,
  "error": {
    "code": "state_conflict",
    "message": "Payment intent is not eligible for this operation.",
    "target": "payment_intent.status",
    "retry_after_seconds": null,
    "details": {
      "safe_reason_code": "capture_already_terminal"
    }
  }
}
```

Common error codes: `invalid_request`, `unauthenticated`, `forbidden`, `step_up_required`, `not_found`, `idempotency.key_reuse`, `state_conflict`, `amount_mismatch`, `provider_signature_invalid`, `provider_unavailable`, `rate_limited`, `rls_denied`, `approval_required`, `retention_policy_blocked`, `production_gate_blocked`.

Idempotency conflict behavior:

- Same key and same request hash returns the original response body and status.
- Same key plus a different server canonical `request_hash` returns the V2-004 HTTP 409 `idempotency.key_reuse`.
- Missing idempotency key on mutating authenticated endpoints returns `400 invalid_request`.

### Endpoint Schemas

| Method and path | Producer and consumer | Auth | Request schema | Response schema | Status and errors | Privacy |
|---|---|---|---|---|---|---|
| `POST /v1/tenants/{tenant_id}/payment-profiles/razorpay` | Store owner/onboarding worker -> Payments API | `payment_profile.write`; step-up for live | `outlet_id`, `environment`, `merchant_reference_id`, `legal_entity_reference_id`, `return_url`, `support_case_id?` | `payment_profile_id`, `tenant_id`, `outlet_id`, `environment`, `profile_status`, `route_product_status`, `provider_account_id?`, `next_action`, `blocked_reason?` | `201`, `200` idempotent, `403`, `409`, `422 production_gate_blocked` | No secret, bank, owner PII, or provider raw KYC payload returned. |
| `GET /v1/tenants/{tenant_id}/payment-profiles/razorpay?outlet_id=&environment=` | Store/support/finance -> Payments API | read capability; support case for support | Query `outlet_id`, `environment` | Profile status, Route status, safe errors, last sync, required remediation codes | `200`, `403`, `404` | Redacted provider details only. |
| `POST /v1/orders/{commerce_order_id}/payments/razorpay/order` | Customer checkout -> Payments API -> Razorpay adapter | customer owns order or checkout service | `checkout_intent_id`, `tenant_id`, `outlet_id`, `reservation_evidence_id`, `pricing_snapshot_id`, `tax_snapshot_id`, `expected_amount_paise`, `currency` | `payment_intent_id`, `provider_order_id`, `provider_receipt`, `amount_paise`, `currency`, `key_id_public`, `environment`, `expires_at`, `status` | `201`, `200` idempotent, `403`, `404`, `409 state_conflict`, `422 amount_mismatch`, `503 provider_unavailable` | Returns public key ID only; no key secret or customer PII. |
| `POST /v1/orders/{commerce_order_id}/payments/razorpay/verify` | Customer checkout callback -> Payments API | customer owns order | `razorpay_order_id`, `razorpay_payment_id`, `razorpay_signature`, `checkout_intent_id` | `payment_intent_id`, `payment_attempt_id`, `payment_status`, `order_acceptance_status`, `customer_next_state`, `refund_required` | `200`, `202 capture_pending`, `400`, `401 provider_signature_invalid`, `403`, `409`, `422 amount_mismatch`, `429` | No provider raw payment method details. |
| `GET /v1/orders/{commerce_order_id}/payments` | Customer/store/support/finance -> Payments API | object-scoped read | Query optional `include_refunds=true` | Redacted payment, refund, transfer, reconciliation, and customer-visible states | `200`, `403`, `404` | Customer sees only own order; store sees tenant orders; support masked by case. |
| `POST /v1/orders/{commerce_order_id}/refund-intents` | System/support/finance -> Payments API | `refund.intent.write`; step-up; support/finance case | `source_type`, `source_id`, `amount_paise`, `reason_code`, `support_case_id`, `customer_visible_reason_code`, `credit_note_expected` | `refund_intent_id`, `status`, `provider_idempotency_key_hash`, `approval_required`, `customer_visible_status` | `201`, `200` idempotent, `403`, `409`, `422 amount_mismatch`, `approval_required` | Does not expose provider idempotency key to customer. |
| `POST /v1/refund-intents/{refund_intent_id}/provider-attempts` | Refund worker/support -> Razorpay adapter | `refund.provider.retry`; step-up for support | `support_case_id`, `action='send_or_retry'`, `expected_request_body_sha256` | `refund_attempt_id`, `refund_status`, `provider_refund_id?`, `next_retry_at?`, `reconciliation_required` | `202`, `200` idempotent, `403`, `409 idempotency.key_reuse`, `422`, `503` | Redacted provider response only. |
| `POST /v1/webhooks/razorpay` | Razorpay -> Webhook service | Raw signature only | Raw bytes plus provider headers | `event_ledger_id?`, `processing_state`, `duplicate`, `dead_lettered` | `202 accepted`, `200 duplicate`, `401 provider_signature_invalid`, `429 rate_limited` | Raw payload never returned; logs contain hashes only. |
| `POST /v1/admin/payments/razorpay/events/{event_id}/replay` | SRE/support -> Event worker | `provider_event.replay`; step-up; case | `support_case_id`, `reason_code`, `expected_raw_payload_sha256`, `replay_mode` | `event_id`, `previous_processing_state`, `new_processing_state`, `queued_job_id` | `202`, `403`, `404`, `409 state_conflict`, `approval_required` | Safe summary only. |
| `POST /v1/admin/payments/razorpay/reconciliation-jobs` | Finance/SRE -> Reconciliation worker | `payment.reconcile`; case for manual | `scope_type`, `scope_id`, `tenant_id?`, `environment`, `from`, `to`, `support_case_id?`, `reason_code` | `job_id`, `scope`, `status`, `estimated_rows`, `dashboard_url` | `202`, `403`, `409`, `422`, `429` | Does not export raw provider payloads. |
| `GET /v1/admin/payments/settlements` | Finance/support -> Settlement API | `settlement.read`; support case for support | Query `tenant_id?`, `environment`, `from`, `to`, `status`, `page_size`, `page_cursor` | `items[]`, `next_cursor`, each item contains safe settlement totals, mismatch count, close state | `200`, `403`, `422` | Finance-only exact money fields; support sees masked summary unless case-approved. |

Pagination: list endpoints use opaque `page_cursor`, default `page_size=50`, max `page_size=200`, stable sort by `created_at DESC, id DESC`.

### Required API Examples

Create provider order success:

```json
{
  "request_id": "req_payment_order_001",
  "data": {
    "payment_intent_id": "9f2f4e5e-1111-4444-9999-000000000012",
    "provider_order_id": "order_test_123",
    "provider_receipt": "zp_test_ordshort12",
    "amount_paise": 149900,
    "currency": "INR",
    "key_id_public": "test_public_key_id_placeholder",
    "environment": "test",
    "expires_at": "2026-06-15T10:30:00Z",
    "status": "provider_order_created"
  },
  "error": null
}
```

Verify callback invalid signature:

```json
{
  "request_id": "req_verify_001",
  "data": null,
  "error": {
    "code": "provider_signature_invalid",
    "message": "Payment verification failed.",
    "target": "razorpay_signature",
    "retry_after_seconds": null,
    "details": {
      "safe_reason_code": "checkout_signature_mismatch"
    }
  }
}
```

Webhook duplicate response:

```json
{
  "event_ledger_id": "0a2c5a20-3333-4444-8888-000000000012",
  "processing_state": "duplicate",
  "duplicate": true,
  "dead_lettered": false
}
```

OpenAPI acceptance fixtures must include one success and one failure example for every endpoint in the table, including auth denial, RLS denial, idempotency conflict, and state conflict.

## State Machines

### Payment Intent

`provider_order_create_pending -> provider_order_created -> client_attempt_pending -> signature_verified -> capture_requested -> captured_pending_order_acceptance -> captured`

Failure/recovery states: `provider_order_unknown_after_timeout`, `provider_order_create_failed`, `payment_failed`, `capture_unknown_after_timeout`, `capture_failed_retryable`, `capture_failed_terminal`, `refund_required_order_rejected`, `payment_reconciliation_required`, `partially_refunded`, `fully_refunded`.

Forbidden transitions:

- Capture without signature/webhook verification.
- Capture without V2-003 order acceptance.
- Cross-tenant provider ID remap.
- `captured -> payment_failed`.
- Any live capture while live gates are blocked.

### Refund Intent

`intent_created -> approval_pending -> approved -> provider_request_pending -> provider_pending -> provider_processed -> transfer_reversal_pending -> credit_note_pending -> reconciled`

Failure/recovery states: `cancelled_before_provider`, `rejected`, `provider_unknown_after_timeout`, `provider_failed_retryable`, `provider_failed_terminal`, `refund_reconciliation_required`.

### Transfer And Reversal

Transfer: `planned -> provider_pending -> provider_processed -> settlement_pending -> settled`.

Reversal: `planned -> provider_request_pending -> provider_succeeded -> reconciled`.

Recovery states include `provider_unknown_after_timeout`, `provider_failed_retryable`, `provider_failed_terminal`, `reversal_reconciliation_required`, and `finance_adjustment_required`.

### Provider Event

`received -> verified_unmapped|mapped|missing_event_id|hash_mismatch|malformed_json|tenant_conflict -> queued -> applied|ignored_illegal_transition|dead_lettered`

Replay: `dead_lettered|ignored_illegal_transition|failed_retryable -> replay_requested -> queued -> replay_applied|failed_terminal`.

## Background Jobs And Async Work

| Job | Producer | Consumer | Behavior | Failure behavior |
|---|---|---|---|---|
| `razorpay_linked_account_sync` | Scheduler | Payment profile table | Polls/syncs account and product activation status. | Safe status only; no live enablement without gates. |
| `razorpay_order_create_worker` | Payment API | Razorpay adapter | Creates or recovers Razorpay Orders by deterministic receipt. | Marks unknown and fetches by receipt before retry. |
| `razorpay_capture_worker` | Verify API/event worker | Razorpay adapter and V2-003 | Captures/fetches payment status under lock. | Unknown state blocks fulfillment and alerts. |
| `razorpay_webhook_ingest` | Razorpay | Provider event ledger | Stores raw hash, verifies signature, dedupes provider event ID. | Dead-letters safe failure states. |
| `razorpay_event_apply_worker` | Provider event queue | Payment/refund/transfer ledgers | Applies verified mapped events through state machines. | Illegal transitions are persisted and reconciled. |
| `razorpay_refund_worker` | Refund API | Razorpay adapter | Sends refund with stable `X-Refund-Idempotency`. | Unknown state fetches before retry. |
| `razorpay_transfer_reversal_worker` | Refund worker | Razorpay adapter | Creates/reconciles transfer reversals with local idempotency. | Requires support review after uncertain timeout. |
| `razorpay_payment_reconciliation` | Scheduler/admin API | Reconciliation tables | Compares provider and local payment/refund/transfer/reversal state. | Opens mismatch rows and blocks close. |
| `razorpay_settlement_import` | Scheduler/finance API | Settlement ledger | Imports settlement reports and provider fees/taxes. | Missing reports alert finance/SRE. |
| `razorpay_settlement_close` | Finance API | Settlement ledger | Blocks or closes tenant/day settlement. | Cannot close with unresolved mismatch. |
| `payment_crash_recovery_scanner` | Scheduler | Payment ledgers | Recovers provider unknown states and orphan facts. | Escalates aged unknowns. |

## Webhook, Fraud, And Abuse Hardening

### Webhook Replay And Spoof Controls

- Signature verification happens before JSON parsing.
- Invalid signature returns `401 provider_signature_invalid`, records only safe hashes and counters, and never stores raw parsed facts.
- Previous webhook secrets are verify-only, never signing secrets, and require `verify_until_at`. Production rotation is blocked until Security approves the exact expiry window.
- If a signed provider timestamp header is available and covered by the signature, events older than configured freshness are stored as `dead_lettered` with `stale_signed_timestamp`. If no signed timestamp is available, freshness is not inferred; dedupe, hash, event ID, and reconciliation controls apply.
- Same provider event ID with a different provider payload hash is provider/audit evidence for a P0 and is never auto-applied; it is not HTTP `Idempotency-Key` replay authority.
- Missing provider event ID is dead-lettered after signature evaluation.
- Malformed JSON after valid signature is dead-lettered and reconciled by provider fetch.
- Replay requires `provider_event.replay`, target-bound step-up, support case, reason code, and expected raw hash.

### Rate Limits And Lockouts

These limits are implementation defaults for tests and sandbox. Production non-zero limits require SRE approval before live traffic.

| Surface | Limit | Behavior |
|---|---|---|
| Checkout verify | 5 attempts per provider order per 10 minutes and 20 attempts per customer per 10 minutes | `429 rate_limited`; P2 after repeated customer failures; no capture. |
| Webhook invalid signature | 30 failures per source IP per minute | `429 rate_limited`; P1 alert after 50 failures in 5 minutes. |
| Webhook accepted events | 600 events per source IP per minute, burst 1200 | Queue accepted events where possible; shed with 429 only before persistence. |
| Refund provider send/retry | 3 automatic retries per refund intent per 30 minutes | Further retry requires support/finance case. |
| Event replay | 10 replay requests per support case per hour | `429 rate_limited`; SRE override requires two-person approval. |
| Reconciliation job start | 3 active jobs per tenant and 10 manual starts per tenant per day | `429 rate_limited`; scheduled jobs continue. |
| Settlement waiver | 1 open waiver per settlement package | `409 state_conflict` until resolved. |

Anomaly alerts:

- P0 if a captured provider payment cannot map to exactly one Zapna order.
- P0 if a provider refund appears for a refund intent with a different Razorpay provider/audit idempotency hash; this is not the V2-004 HTTP `request_hash`.
- P1 if checkout verification signature failures exceed baseline by 5x in 15 minutes.
- P1 if support replay volume exceeds 3 cases in 1 hour.
- P1 if reconciliation mismatch rate exceeds 2 percent of paid orders for a pilot tenant.

## Reconciliation And Settlement Close Algorithm

### Matching Keys

| Fact | Primary match | Secondary evidence |
|---|---|---|
| Provider order | `(environment, provider_order_id)` | deterministic receipt, amount, currency |
| Provider payment | `(environment, provider_payment_id)` | provider order ID, amount, currency, capture status |
| Refund | `(environment, provider_refund_id)` | `X-Refund-Idempotency`, payment ID, amount |
| Transfer | `(environment, provider_transfer_id)` | recipient provider account, split snapshot, amount |
| Reversal | `(environment, provider_reversal_id)` | transfer ID, notes hash, refund intent |
| Settlement | `(environment, provider_settlement_id)` | settlement date, provider account, UTR/reference where available |
| Invoice/CN | V2-040 artifact ID | order/refund ID, amount, tax snapshot |
| Order/inventory | V2-003/V2-024 references | checkout handoff IDs, reservation evidence |

### Tolerances And Precedence

- Money tolerance is zero paise. Any one-paise difference is a mismatch.
- Currency tolerance is zero; only `INR` is supported.
- Quantity, inventory snapshot, invoice, credit-note, and order references must match exactly by ID/version.
- Provider fee and provider tax totals must match provider settlement reports exactly. Local accounting outputs must not recompute provider fees or taxes.
- Frozen checkout total from V2-039 wins over provider amount for allowed capture. Provider amount mismatch blocks capture or close.
- Provider settlement facts can prove external money movement but cannot mutate local order/payment state without transition guard success.

### Mismatch Lifecycle

`detected -> assigned -> evidence_attached -> resolved`

Waiver path: `detected -> assigned -> evidence_attached -> waiver_requested -> waived`

Blocked path: any unresolved or unwaived mismatch sets settlement status `blocked` and emits `payment_razorpay_settlement_close_blocked`.

Waiver rules:

- Finance owner can request waiver only with finance case, safe reason code, evidence hash, and exact impacted paise.
- Two-person approval is required for any waiver.
- Waiver does not alter immutable provider or Zapna facts; it only allows settlement package close with an explicit exception row.
- P0 mismatches cannot be waived while customer money movement is unresolved.

### Close Package Outputs

Settlement close produces an immutable close package with:

- Tenant, outlet, environment, settlement date, provider settlement ID.
- Gross, refund, transfer, reversal, fee, tax, and net totals in paise.
- Counts of payments, refunds, transfers, reversals, invoices, credit notes, and mismatch waivers.
- Hashes of provider report, local ledger extract, invoice/CN extract, and reconciliation result.
- Approver IDs, approval timestamps, and audit event IDs.

## Permissions Matrix

| Action | Allowed actor | Capability | High-risk control | Audit payload |
|---|---|---|---|---|
| Create payment profile | Owner or onboarding worker | `payment_profile.write` | Step-up for live environment | tenant, outlet, environment, safe onboarding status |
| Read payment profile | Owner/operator/support | `payment_profile.read` | Support case for platform support | tenant, outlet, actor, case |
| Create provider order | Customer owning order or checkout worker | `payment.order.create` | Existing V2-003 handoff and idempotency key | order, amount hash, provider receipt |
| Verify Checkout callback | Customer owning order | `payment.verify` | Signature verification and provider mapping | provider order/payment hashes, result |
| Apply webhook | System worker only | service principal | Raw signature and provider mapping required | event ID, raw hash, mapping state |
| Create refund intent | System/support/finance | `refund.intent.write` | Step-up; case/source event required | amount, reason, case, approval need |
| Retry refund | Refund worker/support | `refund.provider.retry` | Step-up, identical body hash, approval if production | refund intent, attempt, hash |
| Retry transfer reversal | Finance/support | `transfer_reversal.retry` | Step-up, case ID, two-person approval in production | transfer, reversal, amount |
| Replay provider event | SRE/support | `provider_event.replay` | Verified event, step-up, case ID, expected hash | event, reason, replay mode |
| Start reconciliation | Finance/SRE | `payment.reconcile` | Case for manual scoped run | scope, job, actor |
| Close settlement | Finance | `settlement.close` | Step-up; two-person approval for waiver | close package hash, mismatch count |
| Rotate webhook secret | Platform admin | `provider_secret.rotate` | Two-person approval and change window | secret version IDs, verify-until |

Denied-permission tests are required for every row in this matrix.

## Support And Admin Operations

### Support Case Lifecycle

Support cases that touch payment money movement use:

`opened -> triaged -> approval_pending -> approved -> executed -> reconciled -> closed`

Terminal alternatives: `rejected`, `closed_no_action`.

Required case fields: `support_case_id`, `tenant_id`, `commerce_order_id?`, `payment_intent_id?`, `refund_intent_id?`, `settlement_ledger_id?`, `severity`, `safe_reason_code`, `customer_impact`, `requested_action`, `approver_ids`, `step_up_proof_ids`, `evidence_hashes`, `operator_notes_redacted`, `created_at`, `closed_at`.

### Hours, SLAs, And Authority

Production money movement requires named Support, Finance, Payments, and SRE on-call owners for the pilot window before live traffic. Until non-zero thresholds and after-hours authority are approved, production manual money movement is limited as follows:

- Single-person manual refund threshold: INR 0.
- Single-person transfer reversal threshold: INR 0.
- Single-person settlement waiver threshold: INR 0.
- After-hours manual money movement: disabled except P0 incident mitigation with incident commander, Finance approver, Payments approver, target-bound step-up, and post-incident reconciliation.

SLA defaults:

- P0 captured payment unmapped or duplicate refund: acknowledge within 15 minutes, mitigate within 60 minutes.
- P1 capture unknown over 10 minutes, refund unknown over 15 minutes, verified unmapped money event over 15 minutes: acknowledge within 30 minutes, mitigate or assign owner within 4 hours.
- P1 settlement import missing by next business day cutoff: acknowledge within 1 business hour, block close until resolved.
- P2 onboarding status issue or UX support state: acknowledge by next business day.

### Operator UI Requirements

Support and finance UIs must:

- Use V2-012 APIs only.
- Display safe reason codes, case status, current state, next allowed action, required approver, SLA timer, and audit status.
- Disable action buttons when capability, step-up, approval, idempotency, support case, retention, or production gate requirements are missing.
- Never instruct direct database edits or untracked provider dashboard changes.
- Show customer-facing refund status and internal settlement status separately.

## Security And Privacy

- Checkout and webhook signature verification are mandatory.
- Webhook raw body must not be parsed before verification.
- Raw provider payload storage defaults to hash plus redacted parsed facts. Encrypted raw references require V2-052 approval.
- Key secret, webhook secret, live credentials, Basic Auth value, full card/UPI details, phone, email, address, item names, and raw provider payloads are never returned, logged, exported, or source-controlled.
- Provider notes contain opaque IDs only.
- Interactive admin roles cannot bypass RLS for tenant payment ledgers.
- Provider dashboard changes require reconciliation import and support/finance case evidence.
- Support views are masked by default and require support case scope.
- Analytics and metrics must not expose raw customer identity or full provider object payloads.

### Retention And Redaction Matrix

Production is blocked until V2-052 approves exact retention classes and durations. The implementation contract must support the following minimum matrix:

| Artifact | Default stored form | Access | Export | Deletion/redaction |
|---|---|---|---|---|
| Webhook raw bytes | Not stored; `raw_payload_sha256` stored | SRE/support safe hash only | Hash only | Hash retained per audit policy; raw bytes unavailable by default. |
| Redacted provider facts | Parsed safe fields and provider IDs | Payments/support/finance by capability | Finance/support safe export | Redact customer PII and payment instrument details. |
| Payment/refund ledger rows | Canonical local facts | Tenant/customer/support/finance scoped | Finance exact money; customer own order | Immutable money facts retained under V2-052. |
| Support case evidence | Evidence hash and redacted notes | Case-scoped support/finance/security | Case export with masks | Redact notes and PII according to V2-052. |
| Settlement close package | Hashes and accounting totals | Finance/SRE | Finance export | Retained for finance/audit period; exact period blocked. |
| Logs/traces | IDs, hashes, safe codes only | Engineering/SRE | No raw export | Automated redaction tests required. |

## Failure Modes

| Failure | Required behavior |
|---|---|
| Provider order timeout after creation | Mark unknown; recover by receipt before retry. |
| Duplicate Checkout callback | Return stored idempotent result; no second capture. |
| Cross-order provider order spoof | Reject, audit, and open reconciliation. |
| Duplicate webhook same hash | Return 200/202 after recording duplicate; no side effects. |
| Duplicate webhook with different provider payload hash | Persist provider/audit hash mismatch, P0 alert, no side effects. |
| Missing event ID | Dead-letter after signature evaluation; require reconciliation. |
| Out-of-order webhook | Store and apply only if legal for current state. |
| Refund 409 in progress | Retry later with the same opaque `Idempotency-Key` and same canonical `request_hash`; conflicting canonical request returns V2-004 409 `idempotency.key_reuse`. |
| Refund timeout after creation | Fetch/reconcile before retry. |
| Transfer reversal timeout | Fetch reversals and compare notes/hash before another call. |
| Linked Account suspended | Block new provider objects; keep recovery paths on. |
| Settlement report missing | Block settlement close and alert finance/SRE. |
| Retention policy missing | Block production and raw payload storage beyond hashes. |

## Edge Cases

- Captured provider payment cannot map to one order: P0 incident.
- Order expires while Checkout is open: callback/webhook moves to refund/manual recovery if captured.
- Multiple attempts on one order: failed attempts persist; only one captured attempt may fund the order.
- Tax/CN missing after refund: customer refund may process, settlement close remains blocked.
- Tenant disabled after capture: new actions blocked, recovery continues.
- Provider malformed JSON after accepted request: mark unknown and fetch/reconcile before retry.
- Provider dashboard refund appears without local refund intent: import as mismatch, block settlement close, require finance/support case before customer messaging changes.

## UI/UX Requirements

V2-012 owns backend states. Consuming UIs must render provider order creating, Checkout pending, verifying, captured, failed, refund processing, partially refunded, fully refunded, support review, reconciliation blocked, settlement blocked, and production gate blocked states.

Customer-facing copy must not expose provider error internals. Required customer states:

| State | Customer title | Customer action |
|---|---|---|
| `client_attempt_pending` | Payment pending | Continue Checkout or wait for confirmation. |
| `signature_verified` / `capture_requested` | Verifying payment | Do not retry until status refresh completes. |
| `captured` | Payment received | Show receipt/status from order page. |
| `payment_failed` | Payment failed | Offer retry only if V2-003 order is still payable. |
| `refund_required_order_rejected` | Refund processing | Show expected status updates, not provider internals. |
| `provider_unknown_after_timeout` | Payment under review | Show support escalation path. |
| `partially_refunded` / `fully_refunded` | Refund processed | Show redacted refund timeline. |

Merchant onboarding UI must show safe remediation codes for Linked Account, Route activation, rejected, suspended, or production gate blocked states. It must not expose provider raw KYC payloads.

## APIs, Events, Analytics, Dashboards, And Monitoring

### Product And Domain Events

All events include common fields: `schema_version`, `event_id`, `occurred_at`, `producer`, `environment`, `tenant_id`, `outlet_id?`, `actor_type`, `actor_id_hash?`, `request_id`, `support_case_id?`, `privacy_class`, and `safe_reason_code?`.

| Event | Producer | Consumers | Additional payload | Error behavior | Privacy |
|---|---|---|---|---|---|
| `payment_razorpay_profile_state_changed` | profile API/sync worker | support, merchant onboarding analytics | `payment_profile_id`, `old_status`, `new_status`, `route_product_status`, `blocked_reason` | emit only after DB commit | No KYC raw payload. |
| `payment_razorpay_order_created` | order API/worker | checkout, analytics, SRE | `payment_intent_id`, `commerce_order_id`, `amount_paise`, `currency`, `provider_order_id_hash`, `idempotent_recovery` | failed provider create emits no success event; metric increments | No customer PII. |
| `payment_razorpay_checkout_verified` | verify API | order saga, analytics, support | `payment_intent_id`, `payment_attempt_id`, `signature_result`, `next_state` | invalid signature emits event with safe reason only | Provider payment ID hashed for analytics. |
| `payment_razorpay_capture_result` | capture worker | V2-003, support, finance | `payment_intent_id`, `old_status`, `new_status`, `amount_paise`, `v2_003_acceptance_status` | unknown state emits retry/alert fields | No payment method details. |
| `payment_razorpay_webhook_ingested` | webhook service | SRE, event worker | `provider_event_id_hash?`, `raw_payload_sha256`, `mapping_state`, `processing_state`, `duplicate`, `dead_letter_reason_code?` | invalid signature emits metric only, not domain event | Raw payload forbidden. |
| `payment_razorpay_event_applied` | event apply worker | support, finance | `event_ledger_id`, `mapped_resource_type`, `mapped_resource_id`, `old_status`, `new_status` | illegal transition emits ignored event | Safe IDs only. |
| `payment_razorpay_refund_state_changed` | refund API/worker | customer status, support, finance | `refund_intent_id`, `payment_intent_id`, `old_status`, `new_status`, `amount_paise`, `approval_required` | provider unknown emits retry fields | No provider raw response. |
| `payment_razorpay_transfer_reversal_state_changed` | reversal worker | finance, support | `reversal_intent_id`, `transfer_intent_id`, `old_status`, `new_status`, `amount_paise` | unknown emits support review need | Finance/support only. |
| `payment_razorpay_reconciliation_mismatch_detected` | reconciliation worker | finance, SRE, support | `mismatch_id`, `scope_type`, `severity`, `mismatch_type`, `expected_value_hash`, `actual_value_hash` | duplicate mismatch suppresses duplicate event | Hashes and safe summary only. |
| `payment_razorpay_settlement_close_blocked` | settlement close worker | finance, SRE | `settlement_ledger_id`, `mismatch_count`, `blocking_types`, `next_owner` | emitted on every blocked close attempt with idempotent key | Finance restricted. |
| `payment_razorpay_support_action_recorded` | support/admin API | audit, security, support | `support_case_id`, `action`, `resource_type`, `resource_id`, `approval_id?`, `step_up_proof_id_hash` | failed authorization emits audit denial event | No raw notes. |
| `payment_razorpay_rollback_state_changed` | SRE flag controller | SRE, support, product | `flag_name`, `old_value`, `new_value`, `scope`, `change_ticket_id`, `rollback_reason` | emit after flag change commit | No customer PII. |

Event registry acceptance requires V2-051 compatibility for names, versioning, payload fields, privacy class, producer, consumer, and deprecation behavior.

### Metrics

| Metric | Type | Labels | Cardinality rule | Owner |
|---|---|---|---|---|
| `payment_razorpay_provider_order_total` | counter | `environment`, `outcome`, `recovered_by_receipt` | no tenant label in global metrics | Payments/SRE |
| `payment_razorpay_capture_total` | counter | `environment`, `outcome`, `failure_code` | failure code allowlist | Payments/SRE |
| `payment_razorpay_webhook_total` | counter | `environment`, `verification_status`, `mapping_state`, `processing_state` | provider IDs forbidden | SRE |
| `payment_razorpay_webhook_duplicate_total` | counter | `environment`, `same_hash` | boolean only | SRE |
| `payment_razorpay_webhook_unmapped_total` | counter | `environment`, `provider_object_type` | allowlist object type | Payments/SRE |
| `payment_razorpay_refund_total` | counter | `environment`, `outcome`, `reason_code` | reason code allowlist | Payments/Finance |
| `payment_razorpay_transfer_reversal_total` | counter | `environment`, `outcome` | no provider transfer label | Finance |
| `payment_razorpay_reconciliation_mismatch_total` | counter | `environment`, `mismatch_type`, `severity` | mismatch type allowlist | Finance/SRE |
| `payment_razorpay_settlement_close_blocked_total` | counter | `environment`, `blocking_type` | blocking type allowlist | Finance |
| `payment_razorpay_provider_latency_ms` | histogram | `environment`, `operation`, `outcome` | operation allowlist | SRE |
| `payment_razorpay_unknown_state_age_seconds` | gauge | `environment`, `state_type`, `severity` | no resource IDs | SRE |
| `payment_razorpay_support_action_total` | counter | `environment`, `action`, `outcome` | action allowlist | Support/Security |

### Dashboards

| Dashboard | Owner | Source | Required panels | Alert route |
|---|---|---|---|---|
| Payments provider health | SRE | metrics and event ledger | provider latency, order create outcomes, capture outcomes, unknown age | SRE P0/P1 |
| Webhook integrity | SRE/Security | webhook metrics and provider event table | invalid signature, duplicates, hash mismatch, unmapped age, dead-letter count | SRE/Security |
| Refund and reversal operations | Finance/Support | refund and reversal ledgers | refund latency, retry count, unknowns, approvals, reversals | Finance/Support |
| Settlement close | Finance | settlement ledger and mismatch table | close packages, mismatch type, fee/tax totals, blocked age | Finance |
| Product payment funnel | Product/Payments | privacy-safe analytics events | order created, checkout verified, captured, failed, refund requested | Product/Payments |
| Rollout and rollback | SRE/V2-023 | flags, smoke events, incidents | tenant exposure, gate status, rollback state, support staffing | SRE/V2-023 |

## Testing Plan

### Unit Tests

- Signature verification with exact HMAC payload and constant-time compare.
- Raw payload SHA-256 over exact bytes.
- Tenant resolver rejects request tenant hints and provider notes.
- State machines reject forbidden transitions.
- Refund idempotency key and request hash remain stable.
- Transfer reversal bounds and remaining reversible amount locks.
- Redaction helpers remove secrets, raw payloads, card/UPI details, phone, email, address, item names, and raw notes.

### Contract Tests

- OpenAPI tests for every endpoint include exact request body, response body, status code, error envelope, auth denial, RLS denial, idempotency replay, and idempotency conflict.
- Webhook fixtures cover valid signature, invalid signature, duplicate same hash, same event ID with different provider payload hash (provider/audit only, not HTTP `request_hash`), missing event ID, malformed JSON after valid signature, previous secret before expiry, previous secret after expiry, stale signed timestamp when available, and unmapped event.
- Event registry fixtures validate every event in this spec against V2-051.
- Provider adapter fake fixtures cover order create timeout, receipt recovery, capture unknown, refund 409, refund timeout, transfer reversal timeout, settlement import, and provider dashboard manual refund import.

### Integration Tests

- Provider order timeout recovery fetches by receipt before retry.
- Manual capture fetch-before-retry prevents double capture.
- Duplicate and out-of-order webhooks produce no illegal state transition.
- Linked Account and Route activation block prepaid until eligible.
- RLS denies cross-tenant reads and writes for payment, refund, event, and settlement rows.
- Support actions require support case, capability, target-bound step-up, and approval where required.

### Settlement And Reconciliation Fixtures

- Exact match closes settlement.
- One-paise payment mismatch blocks close.
- Provider fee mismatch blocks close.
- Provider tax mismatch blocks close.
- Missing invoice blocks close.
- Missing credit note after refund blocks close.
- Reversal mismatch blocks close.
- Inventory/order reference mismatch blocks close.
- Waiver path requires two-person approval and keeps immutable mismatch row.

### Permission And Step-Up Negative Tests

- Refund retry denied without `refund.provider.retry`.
- Transfer reversal retry denied without finance/support capability.
- Event replay denied without case, step-up, or expected raw hash.
- Settlement waiver denied without two-person approval.
- Secret rotation denied without two-person approval and change window.

### Privacy And Observability Tests

- Logs, traces, metrics, events, exports, and support views contain no secret, raw payload, full provider payload, full phone/email/address, card/UPI data, item names, or unredacted PII.
- Each P0/P1 alert can be triggered in staging and links to a runbook.
- Dashboard panels render for sandbox data without high-cardinality labels.

### Rollout Drills

- Kill switch disables new provider order creation/capture while webhook ingest, refunds, reconciliation, and support recovery remain available.
- Rollback communication, support banner, and dashboard state update after flag change.
- Secret rotation accepts active and configured previous secret until `verify_until_at`, then rejects previous secret.
- Production smoke cannot run unless all blocked decisions are resolved.

## Acceptance Criteria

Implementation acceptance behind disabled live flags requires:

- All tables, enums, indexes, constraints, FKs, RLS policies, audit hooks, migration order, and transition guards in this spec exist.
- Every provider identifier maps to at most one tenant/resource per environment.
- Webhook handler verifies raw body before parsing, stores raw hash, dedupes by provider event ID, handles hash mismatch, handles missing event ID, and dead-letters malformed JSON.
- OpenAPI contract fixtures cover every endpoint success and failure behavior, including auth, RLS, status codes, error codes, pagination, idempotency replay, and idempotency conflict.
- Linked Account and Route activation block prepaid until eligible.
- Provider order creation is crash-recoverable by receipt.
- Capture cannot double-capture and cannot advance fulfillment without V2-003 acceptance.
- Refunds use stable `X-Refund-Idempotency` keys and stable request hashes.
- Partial multi-transfer refunds use explicit reversal intents.
- Reconciliation covers payments, refunds, transfers, reversals, linked accounts, settlements, provider fees, provider taxes, invoices, credit notes, order facts, and inventory snapshot references.
- Event schemas and metric labels in this spec pass V2-051 compatibility.
- Privacy/log/export redaction tests pass for provider payloads, payment evidence, support cases, settlement evidence, logs, traces, metrics, and analytics.
- Support/finance runbooks, dashboards, alerts, rollout flags, and rollback evidence exist before production enablement.

Production acceptance additionally requires:

- Every blocked decision below is resolved with owner sign-off and evidence.
- Live credentials, live webhook secret, Route approvals, live capture mode, refund idempotency, transfers, reversals, webhook events, and settlement reports are approved for the target account.
- V2-052 retention/redaction approval exists for every V2-012 table, event, log, trace, artifact, support case, and export.
- V2-040/V2-056 invoice, credit-note, GST, and revenue recognition behavior is accepted by Finance/Tax.
- Support and finance staffing, SLAs, non-zero thresholds, after-hours authority, and approval workflow are approved.
- V2-023 pilot tenant gates and per-tenant launch checklist pass.
- One live low-value payment, one refund, one duplicate webhook replay, one invalid signature denial, one provider order recovery drill, one settlement import, one cross-tenant denial, one dashboard bundle, and one rollback drill are recorded.

## Rollout, Rollback, Monitoring, And Support

### Flags

All flags default disabled and are scoped by environment, tenant, outlet, and operation where applicable:

- `payments.razorpay.profile_write`
- `payments.razorpay.provider_order_create`
- `payments.razorpay.checkout_verify`
- `payments.razorpay.capture`
- `payments.razorpay.webhook_ingest`
- `payments.razorpay.webhook_apply`
- `payments.razorpay.refund_send`
- `payments.razorpay.transfer_reversal_send`
- `payments.razorpay.reconciliation_manual`
- `payments.razorpay.settlement_close`
- `payments.razorpay.live_mode`
- `payments.razorpay.rollback_new_money_movement_disabled`

Flag owner: SRE. Business approval for live tenant flags: Payments owner, Finance, Support, Store Operations, V2-023 launch owner.

### Rollout Plan

1. Ship schema, RLS, indexes, provider adapter interfaces, fake fixtures, and contract tests with all live flags off.
2. Enable Razorpay test/sandbox in staging for an internal tenant after contract tests pass; test credentials are acceptable here when loaded from environment variables or the approved secret store.
3. Test order, Checkout verification, capture/captured verification, webhook, refund, transfer reversal, settlement import, support replay, redaction, and secret rotation.
4. Build production gate evidence bundle and resolve blocked decisions.
5. Run internal production live smoke only after live credentials, webhook secret, Route approvals, support/finance runbook, retention, observability, and rollback gates pass.
6. Enable one pilot tenant only after V2-023 launch gates pass.
7. Roll out tenant by tenant with per-tenant approval.
8. Expand only when pilot metrics, support cases, settlement close, and rollback drills meet gate criteria.

### Pilot Tenant Criteria And Exposure

Pilot criteria:

- Tenant and outlet pass V2-023 launch readiness.
- Active Razorpay profile and Route product status `activated`.
- Support, Finance, Payments, and SRE owners named for the pilot window.
- Dashboard, alerts, refund/reversal runbooks, and settlement close runbook are active.
- Customer support messaging and merchant onboarding remediation codes are approved.

Exposure limits:

- Non-zero live exposure is a blocked production decision owned by V2-023 and Finance.
- Until approved, pilot live exposure limit is zero.
- After approval, exposure limits must be recorded per tenant as max live paid orders per day, max amount per order, max gross amount per day, max refunds per day, allowed operating hours, and pause thresholds.

Pause thresholds:

- Any P0 immediately pauses new provider order creation and capture.
- Any unresolved P1 over SLA pauses tenant expansion.
- Settlement close blocked for two consecutive business days pauses expansion.
- Refund unknown state older than SLA pauses refund sends except recovery.

### Rollback

Rollback disables new provider order creation/capture through `payments.razorpay.rollback_new_money_movement_disabled` and operation flags. It keeps webhook ingest, payment reads, refund recovery, reconciliation, settlement reads, and support recovery available.

Rollback execution requires:

- Change ticket ID.
- SRE owner.
- Payments owner approval.
- Support and Finance notification.
- Dashboard annotation.
- In-flight row recovery report covering provider order unknowns, capture unknowns, refund unknowns, reversal unknowns, unmapped events, and settlement close blocks.
- Forward-fix migration plan if schema/data correction is required.

## AI Usage

No AI, RAG, or LLM behavior is in scope. V2-012 must not use AI to decide payment state, support authorization, refunds, reconciliation, settlement close, risk thresholds, or customer messaging.

## BLOCKED DECISIONS

### BD-001: Razorpay Live Account, Route, And Capture Evidence

- Owner: Payments owner with SRE and Finance.
- Required decision: approve live credentials, live webhook secret, Route activation, transfers, reversals, refund idempotency, webhook event coverage, settlement report access, and live capture mode for the target account.
- Engineering gate: `payments.razorpay.live_mode`, provider order create, capture, refund send, transfer reversal send, and settlement close remain disabled for live until the validated `razorpay_production_evidence_manifest` supplies artifact paths, SHA-256 hashes, approval records, and smoke run IDs.

### BD-002: V2-052 Retention And Raw Payload Approval

- Owner: Security/Privacy owner with V2-052 owner.
- Required decision: exact retention durations, redaction classes, legal hold behavior, export eligibility, deletion behavior, encrypted raw provider payload allowance, and support access rules for payment evidence, provider payloads, settlement evidence, logs, traces, and support cases.
- Engineering gate: production traffic and encrypted raw payload storage remain blocked until retention approvals are linked from the validated manifest; default implementation stores raw payload hash plus redacted facts only.

### BD-003: Support And Finance Operating Model

- Owner: Support owner and Finance owner.
- Required decision: production staffing hours, non-zero refund/reversal/waiver thresholds, after-hours authority, SLA ownership, escalation path, approval workflow, and operator UI release sign-off.
- Engineering gate: single-person production money-moving thresholds remain INR 0 and live money-moving support actions remain disabled until support runbook, finance approval, and approval record IDs are linked from the validated manifest.

### BD-004: Invoice, Credit Note, GST, And Revenue Recognition Close Rules

- Owner: Finance/Tax owner with V2-040 and V2-056 owners.
- Required decision: invoice and credit-note state requirements, GST treatment, provider fee/tax recognition, refund timing, settlement close package accounting outputs, and revenue recognition policy.
- Engineering gate: production settlement close remains disabled; customer refunds may be implemented only behind non-live or sandbox gates until Finance approval and settlement report access evidence are linked from the validated manifest.

### BD-005: Pilot Tenant And Non-Zero Exposure Limits

- Owner: V2-023 launch owner with Payments, Finance, Support, Store Operations, and SRE.
- Required decision: first pilot tenant/outlet, allowed operating hours, max paid orders per day, max amount per order, max daily gross amount, max refunds per day, pause thresholds, and customer/support communication plan.
- Engineering gate: live pilot exposure remains zero until per-tenant approval, smoke run IDs, support runbook evidence, and rollback owner evidence are linked from the validated manifest.

### BD-006: Production Webhook Secret Rotation Window

- Owner: Security owner with SRE.
- Required decision: exact previous-secret verify-only expiry window, signed timestamp freshness rule if provider-supported, change-window duration, rollback authority, and audit evidence requirements.
- Engineering gate: live webhook secret rotation cannot use previous-secret verification in production until webhook secret version references, proof hashes, rotation approval, and `verify_until_at` evidence are linked from the validated manifest; tests must use configured `verify_until_at`.

## Open Questions

No open question blocks implementation of fake adapters, schemas, RLS, contract tests, and sandbox-only flows behind disabled live flags after global foundation gates allow the work.

The blocked decisions above block production enablement and any live customer money movement. Razorpay remains the selected provider path; the unresolved work is validating real artifacts and smoke evidence, not reopening provider selection.

## Definition Of Done

Implementation DoD behind disabled live flags:

- V2-012 schemas, RLS, state machines, adapter fakes, API contracts, event schemas, webhook ledger, refund idempotency, reconciliation, settlement facts, support APIs, tests, metrics, dashboards, alerts, and rollback controls are implemented and verified.
- Live flags remain disabled.
- Production blocked decisions are not bypassed.

Production DoD:

- Every blocked decision is resolved with evidence.
- Every production acceptance item passes.
- Live traffic is enabled tenant by tenant through V2-023 gates.

## Source References

Provider docs were listed as accessed on 2026-06-13 in the prior target spec. This evidence-intake patch rechecked official Razorpay documentation on 2026-06-16 for API authentication, Orders/Checkout signature verification, webhook validation, refund idempotency, Route/transfers/reversals, and settlement reconciliation. These public docs define provider behavior defaults only; Zapna production approval still requires the validated `razorpay_production_evidence_manifest`.

- Orders API: https://razorpay.com/docs/api/orders/create/
- API authentication: https://razorpay.com/docs/api/authentication/
- Server integration and Checkout signature: https://razorpay.com/docs/payments/server-integration/nodejs/integration-steps/
- Standard Checkout integration and signature: https://razorpay.com/docs/payments/payment-gateway/web-integration/standard/integration-steps/
- Payment capture: https://razorpay.com/docs/api/payments/capture/
- Refund idempotency: https://razorpay.com/docs/api/refunds/normal-refunds-idempotent/?preferred-country=IN
- Webhook validation: https://razorpay.com/docs/webhooks/validate-test/
- Webhook best practices: https://razorpay.com/docs/webhooks/best-practices/
- Route overview: https://razorpay.com/docs/api/payments/route/
- Route Linked Accounts: https://razorpay.com/docs/payments/route/linked-account/
- Create Linked Account: https://razorpay.com/docs/api/payments/route/create-linked-account/
- Request product configuration: https://razorpay.com/docs/api/payments/route/request-product-config/
- Create transfers from orders: https://razorpay.com/docs/api/payments/route/create-transfers-orders/
- Create a direct transfer with idempotency: https://razorpay.com/docs/api/payments/route/direct-transfers-idempotent-request/
- Reverse a transfer: https://razorpay.com/docs/api/payments/route/reverse-a-transfer/
- Refund payments and reverse transfer: https://razorpay.com/docs/api/payments/route/refund-payments-and-reverse-transfer/
- Payment reversals: https://razorpay.com/docs/payments/route/reversal/
- Settlement reconciliation API: https://razorpay.com/docs/api/settlements/fetch-recon/
- Settlements dashboard reports: https://razorpay.com/docs/payments/settlements/dashboard/
