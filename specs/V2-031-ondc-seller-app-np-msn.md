spec_id: V2-031
title: ONDC Seller App / NP-MSN Disabled Sandbox
contract_status: Repair Draft - disabled sandbox implementation only; production and global engineering start remain gated
production_enablement_status: Gated
source_v2_spec: specs_v2/V2-031-ondc-seller-app-np-msn.md
worker_source: blocked_unblock_work/V2-031
generated_at: 2026-06-13

# V2-031: ONDC Seller App / NP-MSN Disabled Sandbox

## Status

- implementation_contract_status: Repair Draft - disabled non-production adapter sandbox only. Not production-ready and not globally released for engineering until shared foundation gates clear.
- production_enablement_status: Deferred/Gated - no production ONDC traffic.
- pilot_boundary_status: Deferred/not pilot boundary. ONDC is not Phase 1 core and does not block pilot readiness.
- default_runtime_posture: disabled globally, disabled per environment, disabled per tenant, and no production secrets configured.
- active_contract_file: `specs/V2-031-ondc-seller-app-np-msn.md`.
- source_spec_file_provenance: `specs_v2/V2-031-ondc-seller-app-np-msn.md` only; this legacy source path is not an active contract destination.
- output_scope: this repaired contract is written to `specs/V2-031-ondc-seller-app-np-msn.md`; production enablement remains outside this scope.

## Owner

- Product scope owner: founder/product.
- Protocol implementation owner: integrations/backend.
- Security owner: SRE/security.
- Legal/tax/finance owner: legal and finance.
- Commercial/certification owner: commercial/integrations lead.
- Support owner: support lead.

No owner approval is assumed by this document. Owner approvals are gates for production enablement, not prerequisites for building the disabled sandbox.

## Summary

This spec defines a safe implementation-ready ONDC seller-side adapter sandbox. The sandbox lets Zapna implement protocol envelopes, signing verification, fake registry/key fixtures, ACK/NACK behavior, idempotency, callback outbox simulation, redaction, observability, and contract tests without connecting to live ONDC participants or mutating production commerce state.

The sandbox is not an ONDC launch. It must not create production registry credentials, expose production endpoints, publish catalog, confirm orders, dispatch live callbacks, perform settlement, calculate statutory deductions/collections, or create buyer support obligations.

## Problem

The previous V2-031 status correctly blocked live ONDC because legal, tax, commercial, security, support, and certification readiness were missing. That also made it hard to build low-risk protocol foundations. The safe path is to separate disabled adapter implementation from production enablement.

## Goals

- Implement a local/non-production ONDC adapter sandbox with all runtime flags default false.
- Prove raw-body signature verification, digest handling, timestamp/expiry checks, registry-key lookup abstraction, ACK/NACK results, and replay/idempotency behavior with fake keys and fixtures.
- Model ONDC context, protocol message, callback outbox, certification-run, readiness, and disabled tenant/provider mapping records.
- Enforce canonical Zapna ownership for catalog, order, payment, fulfillment, refund, support, invoice, tax, audit, and event behavior.
- Provide production gates that fail closed until owner approvals and official certification evidence exist.

## Non-Goals

- No buyer-app/BAP implementation.
- No ONDC logistics-provider/LSP implementation.
- No production ONDC subscriber registration, registry lookup, gateway call, or buyer-app callback.
- No production signing or encryption keys.
- No tenant self-service ONDC onboarding.
- No live catalog publication, order confirmation, settlement, tax automation, IGM workflow, or support SLA.
- No hardcoded GST TCS, income-tax TDS, settlement fee, logistics fee, buyer charge, seller charge, or marketplace fee assumptions.
- No parallel order, catalog, inventory, payment, tax, support, settlement, audit, or event source of truth.

## Users and Personas

- Sandbox developer: builds and tests protocol behavior with fake participants.
- Integration reviewer: verifies ONDC protocol, signing, schema, and disabled-flag boundaries.
- Security reviewer: verifies key handling, raw-body verification, replay protection, and redaction.
- Product/legal/finance/commercial/support owners: later approve or reject production gates.
- Operator/admin reviewer: inspects redacted protocol messages and readiness records through V2-013/V2-030 surfaces when those surfaces exist.

## Assumptions

- ONDC remains deferred unless OQ-002 is explicitly changed.
- Zapna may later act as one ONDC seller-side subscriber, with tenants mapped under Zapna-owned provider/location records.
- Sandbox environments use fake tenants, fake providers, local test keys, and local callback targets only.
- Production behavior must pin exact official ONDC/Beckn domain, version, schema, IGM, RSF, log validation, and Pramaan packs.
- All money values, if represented in sandbox fixtures, are non-authoritative examples and cannot encode production rates.
- Tenant identity is resolved from server-owned provider/location mapping, never from inbound body fields alone.

## Dependencies

### Internal Dependencies

| Dependency | Sandbox use | Production gate |
|---|---|---|
| V2-003 | Define order commit port and fake order commit outcomes. | Live `confirm`, cancel, update, fulfillment, and order reconciliation must use accepted canonical order/reservation state. |
| V2-004 | Follow API, idempotency, RLS, raw-body ingress, and error taxonomy patterns. | Public production endpoint exposure waits for V2-004 acceptance. |
| V2-013/V2-030 | Define capabilities and admin API contracts only. | Route placement and UI shell are owned by those specs. |
| V2-018/V2-024 | Use fake catalog projection fixtures. | Live search/catalog publication waits for canonical catalog validation and projection acceptance. |
| V2-038 | Define refund/return/cancel ports only. | Live cancellation, return, refund, and adjustment outcomes wait for accepted invariants. |
| V2-039 | Use fake quote snapshots. | Live select/init quote and fee behavior waits for accepted pricing/discount/fee ownership. |
| V2-040/V2-056 | Model missing tax config blockers only. | Live invoice, credit note, GST, and tax engine behavior waits for approved tax configuration. |
| V2-042 | Define support/IGM ledger ports only. | Live support and helpdesk workflows wait for support staffing and SLA approvals. |
| V2-048 | Use disabled flags and kill-switch contracts. | Production enablement waits for accepted flag/rollout controls. |
| V2-049 | Define cost-guard hooks for validation/callback jobs. | Live metered egress and provider costs wait for budgets and reconciliation controls. |
| V2-051 | Reserve event names and outbox semantics. | Production event emission waits for event registry acceptance. |
| V2-052 | Define redaction and retention classes. | Raw protocol storage/export waits for audit, retention, and PII policy approval. |
| V2-062/V2-063 | Keep mapping simple and fake. | Real multi-outlet or storefront interactions must align with those specs if enabled. |

### External Dependencies

- ONDC registry and NP portal access.
- FQDN ownership, SSL, OCSP, callback URL, and environment credentials.
- Ed25519 signing and X25519 encryption key custody.
- ONDC RET/core/IGM/RSF version pins.
- Pramaan and official log validation pack.
- NBBL/RSF/NOCA settlement onboarding, if applicable.
- GST and income-tax counsel review.
- Support staffing, SLA, escalation, and evidence retention policy.

## Functional Requirements

### FR-001 Disabled Runtime Envelope

- The adapter must boot with `ondc.np_msn.enabled=false`.
- Production environment must additionally require `ondc.registry.production.enabled=false` by default.
- No outbound network call to ONDC registry, gateway, buyer app, Pramaan, or settlement endpoints may occur unless an explicit non-production allowlist flag and endpoint allowlist are set.
- Sandbox tests must prove live-looking URLs are denied by default.

### FR-002 Fake Participant Harness

- Provide fake BAP, gateway, registry, and seller-side participant fixtures.
- Fake registry records must include subscriber ID, unique key ID, signing public key, encryption public key, environment, expiry, and revocation status.
- Test private keys may exist only in test fixtures marked non-production and must never be used by production configuration.
- Fixture names must make non-production status explicit.

### FR-003 Signing and Verification

- Verify inbound requests against raw request bytes before business deserialization.
- Support the documented `Authorization` and `X-Gateway-Authorization` header shapes.
- Validate BLAKE-512 digest, `created`, `expires`, Ed25519 signature, algorithm, subscriber ID, and unique key ID.
- Look up public keys through a registry abstraction backed by fake registry data in sandbox.
- Reject invalid, expired, replayed, unsigned, unknown-key, or unsupported-algorithm requests before business processing.

### FR-004 `on_subscribe` Sandbox

- Implement only `POST /ondc/sandbox/on_subscribe` for this contract.
- Do not register `/ondc/{environment}/on_subscribe`, `/ondc/staging/on_subscribe`, `/ondc/preprod/on_subscribe`, or `/ondc/production/on_subscribe`.
- If a generic router receives `/ondc/{environment}/on_subscribe`, it must route by the environment policy in API Contract and fail closed for every value except the literal `sandbox`.
- Decrypt fake challenge payloads using local X25519 fixtures.
- Return synchronous fake challenge responses.
- Deny production `environment` values unless production gates are approved in a future spec update.

### FR-005 Protocol Actions

- Define disabled sandbox handlers for `search`, `select`, `init`, `confirm`, `status`, `track`, `cancel`, `update`, `rating`, and `support`.
- Persist protocol metadata for fake messages: domain, action, core version, transaction ID, message ID, BAP ID, BAP URI, BPP ID, BPP URI, timestamp, TTL, environment, tenant mapping result, signature status, and ACK/NACK result.
- Return ACK only after sandbox schema, signature, idempotency, fake tenant mapping, and disabled-flag checks pass.
- Return NACK for disabled global flag, disabled tenant flag, invalid schema, invalid signature, stale TTL, duplicate replay mismatch, unsupported action, missing fake mapping, or blocked compliance state.

### FR-006 Callback Outbox Simulation

- Queue callbacks for `on_search`, `on_select`, `on_init`, `on_confirm`, `on_status`, `on_track`, `on_cancel`, `on_update`, `on_rating`, and `on_support`.
- Sign callback payloads with non-production keys.
- Dispatch only to local/fake allowlisted URLs.
- Treat any non-allowlisted callback URL as blocked and record a dead-letter reason.
- Do not call live `bap_uri` values.

### FR-007 Tenant and Provider Mapping

- Model fake provider ID and location ID mappings to fake tenant/store/outlet records.
- Require `tenant.ondc.enabled=false` by default.
- Deny fake tenant participation unless a test explicitly enables sandbox-only tenant state.
- Include `tenant_id`, `environment`, and immutable external identifiers on tenant-scoped records.
- Add RLS/service-layer tests that one fake tenant cannot access another fake tenant's ONDC messages, orders, catalog projections, or support issues.

### FR-008 Canonical Backend Boundaries

- Define ports for catalog projection, quote creation, order commit, fulfillment projection, refund/cancel outcome, invoice/tax facts, support ticketing, event outbox, and audit retention.
- Sandbox implementations of these ports must be fakes.
- Production implementations must be blocked until owning V2 specs are accepted.
- The ONDC adapter must never write canonical order, catalog, inventory, payment, tax, support, settlement, or invoice state directly.

### FR-009 Readiness Gates

- Store one readiness record per environment with gates for product scope, legal, tax, finance, commercial, security, certification, support, operations, and canonical dependency acceptance.
- Every gate must include owner, status, approver identity, evidence reference, approved_at, expires_at, and revocation reason.
- Production flags cannot be enabled while any required gate is missing, expired, revoked, or failed.
- Sandbox gates may be marked `not_required_for_disabled_sandbox` only when the sandbox has no live traffic or production secrets.

### FR-010 Certification Tracking

- Track certification runs with official source versions, log validation utility version/commit, Pramaan flow pack, report ID, artifact path, result, failures, and approving owner.
- A passing local fake validation is not a Pramaan pass.
- Production readiness requires real Pramaan/log-validation artifacts from approved environments.

### FR-011 Settlement, Tax, and IGM Blockers

- Model RSF, settlement, tax, and IGM states as blocked unless approved gates exist.
- Sandbox may persist fake settlement/tax/IGM payloads for schema tests only.
- No statutory rate, deduction, collection, settlement transfer, invoice, credit note, or SLA obligation may be treated as approved.

### FR-012 Kill Switch

- The global kill switch must block new discovery, selection, initialization, confirmation, catalog publication, and callback dispatch.
- In sandbox, the kill switch may still allow audit inspection, redacted message read, and fake replay into local-only queues.
- Production kill-switch behavior for legally required support, cancellation, refund, reconciliation, and audit must be approved before live traffic.

## Non-Functional Requirements

- Fail closed on missing keys, invalid signatures, disabled flags, unknown tenants, expired messages, missing schema pins, and missing readiness gates.
- Preserve raw-body bytes only in restricted storage classes; operator views use redacted payloads.
- Do not log private keys, auth headers, signatures, full addresses, phone numbers, payment identifiers, or tax identifiers.
- All jobs must be idempotent, retry-bounded, tenant-scoped where applicable, and dead-letter aware.
- Tests must run without internet access and without production credentials.

## Domain Invariants

- ONDC IDs are lookup keys, not tenant authority.
- `transaction_id` spans the ONDC transaction; `message_id` deduplicates request/callback cycles.
- ACK means accepted for durable processing, not business success.
- NACK must not trigger business mutation.
- A callback cannot be sent after TTL expiry unless the pinned certified flow explicitly permits the behavior.
- Production order confirmation cannot precede canonical order commit.
- Settlement cannot close while order, refund, tax, bank, or protocol facts mismatch.
- Tax behavior is effective-dated configuration approved by finance/legal, never code constants.

## Source of Truth and Ownership

This spec owns only disabled sandbox protocol records and fake projections. Canonical commerce records remain owned by their dependency specs and cannot be written by the ONDC adapter.

| State | Source of truth | Producer | Consumer | Write path | Rollback and support visibility |
|---|---|---|---|---|---|
| Sandbox environment posture | `ondc_sandbox_environment` | Platform owner or SRE/security admin API | Protocol handlers, deploy guards, dashboards | Admin API or migration seed only; flags default false | Set all flags false, stop dispatch jobs, preserve audit; visible to platform owner and SRE/security |
| Fake registry participant | `ondc_fake_registry_participant` | Fixture loader | Signature verifier, callback signer | Fixture manifest import only | Disable fixture row or mark revoked; visible as redacted key ID and expiry |
| Protocol message | `ondc_protocol_message` | `/ondc/sandbox/*` handlers | Callback job, admin message view, analytics | Raw request ingress after flag and environment checks | No destructive rollback; correction is append-only status transition with audit |
| Callback outbox | `ondc_callback_outbox` | Sandbox protocol processor | Callback dispatcher, DLQ sweeper | Processor inserts only local/fake allowlisted targets | Set unsent rows to `cancelled_by_rollback`, keep DLQ reason; support sees redacted target category |
| Readiness gate | `ondc_readiness_gate` | Admin readiness API | Production guards, dashboards, approvers | Owner approval/revocation APIs with evidence | Revoke gate, force production flags false, audit approver and reason |
| Certification run | `ondc_certification_run` | Admin certification API or artifact indexer | Readiness dashboard, certification reviewers | Artifact indexer stores local fake evidence only | Mark superseded or rejected; no official pass unless blocked production decisions are closed |
| Fake commerce projections | `ondc_fake_order_projection`, `ondc_fake_settlement_projection`, `ondc_fake_tax_projection`, `ondc_fake_igm_issue` | Sandbox fakes | Contract tests and admin redacted views | Fake ports only, never canonical stores | Truncate only in test databases; production rollback is not applicable because production writes are blocked |
| Audit and restricted access | `ondc_admin_audit_log` | Admin APIs, restricted log view, replay workflow | Security, compliance review | Append-only audit service | Audit is immutable; support escalates disputed entries to SRE/security |

## Protocol Fixture Manifest

The disabled sandbox cannot be implemented until the following manifest is checked in with the exact values below or a superseding manifest approved by SRE/security and integrations/backend. Production certification cannot reuse this sandbox manifest as official ONDC evidence.

Manifest path: `tests/fixtures/ondc/v2-031/fixture_manifest.json`

Required manifest values:

| Field | Required value |
|---|---|
| `manifest_id` | `ondc-v2-031-sandbox-2026-06-15` |
| `fixture_scope` | `disabled_non_production_sandbox_only` |
| `route_environment` | `sandbox` |
| `context.domain` | `ONDC:RET10` for local grocery/supermarket sandbox fixtures only |
| `context.core_version` | `1.2.0` for local sandbox fixtures only |
| `schema_pack_id` | `ondc-retail-sandbox-local-pack-2026-06-15` |
| `schema_paths` | `tests/fixtures/ondc/v2-031/schemas/context.schema.json`, `tests/fixtures/ondc/v2-031/schemas/action-message.schema.json`, `tests/fixtures/ondc/v2-031/schemas/ack-nack.schema.json`, `tests/fixtures/ondc/v2-031/schemas/callback.schema.json` |
| `accepted_source_types` | `official_schema_copy`, `official_log_validation_copy`, `zapna_local_fixture`, `generated_negative_vector` |
| `source_version_fields` | `source_name`, `source_url_or_archive_ref`, `source_commit_or_version`, `retrieved_at`, `sha256`, `approved_by`, `approved_at` |
| `header_grammar_id` | `zapna-ondc-signature-grammar-v1` |
| `digest_algorithm` | `BLAKE2b-512`; digest input is the exact raw HTTP request body bytes before JSON parsing or whitespace normalization |
| `digest_header_value` | `BLAKE-512={base64(blake2b512(raw_body_bytes))}` |
| `signature_algorithm` | `ed25519` only |
| `signature_base_string` | `(created): {created_unix}\n(expires): {expires_unix}\ndigest: BLAKE-512={digest_base64}` |
| `authorization_header_grammar` | `Signature keyId="{subscriber_id}|{unique_key_id}|ed25519",algorithm="ed25519",created="{created_unix}",expires="{expires_unix}",headers="(created) (expires) digest",signature="{signature_base64}"` |
| `gateway_header_grammar` | Same grammar as `authorization_header_grammar`, validated against the fake gateway participant and carried in `X-Gateway-Authorization` |
| `created_expires_skew_seconds` | `300`; reject if `created` is more than 300 seconds in the future or past relative to verifier time |
| `max_signature_validity_seconds` | `300`; reject if `expires - created > 300` or `expires <= verifier_time` |
| `context_ttl_format` | ISO-8601 duration string; sandbox positive vectors use `PT30S`; reject malformed, non-positive, or expired TTL values |
| `registry_fixture_ids` | `fake-bap-ret10-001`, `fake-gateway-ret10-001`, `fake-seller-zapna-001` |
| `callback_signature_shape` | Callback responses are signed with the same digest and signature grammar over callback raw body bytes using `fake-seller-zapna-001` test key |

Required fixture files and vector outcomes:

| Vector ID | Fixture path | Expected result |
|---|---|---|
| `CRYPTO-POS-001` | `tests/fixtures/ondc/v2-031/requests/search.valid.signed.json` and `.headers.json` | HTTP 202 ACK, persisted `signature_status=verified`, callback queued |
| `CRYPTO-NEG-001` | `tests/fixtures/ondc/v2-031/requests/search.body-tampered.json` | HTTP 401 NACK `ondc.signature_invalid`; no business port called |
| `CRYPTO-NEG-002` | `tests/fixtures/ondc/v2-031/requests/search.digest-mismatch.json` | HTTP 401 NACK `ondc.signature_invalid`; digest mismatch audit |
| `CRYPTO-NEG-003` | `tests/fixtures/ondc/v2-031/requests/search.expired-created.json` | HTTP 401 NACK `ondc.signature_expired` |
| `CRYPTO-NEG-004` | `tests/fixtures/ondc/v2-031/requests/search.unknown-key.json` | HTTP 401 NACK `ondc.registry_key_missing` |
| `CRYPTO-NEG-005` | `tests/fixtures/ondc/v2-031/requests/search.revoked-key.json` | HTTP 401 NACK `ondc.registry_key_missing` with registry reason `revoked` |
| `CRYPTO-NEG-006` | `tests/fixtures/ondc/v2-031/requests/search.unsupported-algorithm.json` | HTTP 401 NACK `ondc.signature_invalid` |
| `CRYPTO-NEG-007` | `tests/fixtures/ondc/v2-031/requests/search.gateway-header-invalid.json` | HTTP 401 NACK `ondc.signature_invalid`; both headers must verify when gateway header is present |
| `IDEMPOTENCY-POS-001` | Replay `search.valid.signed.json` unchanged | HTTP 200 duplicate ACK/NACK envelope with the same `protocol_message_ref_hash`, `protocol_duplicate=true`, and no second callback |
| `IDEMPOTENCY-NEG-001` | Replay same `message_id` with changed digest | HTTP 409 NACK `ondc.message_duplicate`, replay attempt audit |
| `SCHEMA-NEG-001` | `tests/fixtures/ondc/v2-031/requests/search.schema-invalid.json` | HTTP 422 NACK `ondc.schema_invalid` |
| `CALLBACK-POS-001` | `tests/fixtures/ondc/v2-031/callbacks/on_search.valid.json` | Signed callback sent only to fake allowlisted URL |
| `CALLBACK-NEG-001` | `tests/fixtures/ondc/v2-031/callbacks/on_search.live-target.json` | Callback not sent; DLQ `ondc.callback_target_not_allowlisted` |

The fixture manifest must also list fake BAP, fake gateway, fake registry, fake seller, fake callback target, fake tenant, fake provider, fake location, and schema pack IDs. Test private keys may appear only under `tests/fixtures/ondc/v2-031/keys/non_production/` and must be rejected by production config scanners.

## Data Model

All tables require `created_at`, `updated_at`, `created_by`, `updated_by`, and `request_id` unless explicitly append-only. IDs are UUIDs generated server-side. Tenant IDs are server-resolved from fake provider/location mapping and never trusted from inbound body fields.

Enums:

- `ondc_route_environment`: `sandbox` only.
- `ondc_readiness_environment`: `sandbox`, `staging`, `preprod`, `production`; only `sandbox` may be used by protocol routes in this contract.
- `ondc_action`: `search`, `select`, `init`, `confirm`, `status`, `track`, `cancel`, `update`, `rating`, `support`.
- `ondc_callback_action`: `on_search`, `on_select`, `on_init`, `on_confirm`, `on_status`, `on_track`, `on_cancel`, `on_update`, `on_rating`, `on_support`.
- `ondc_signature_status`: `not_checked`, `verified`, `invalid`, `expired`, `missing_key`, `revoked_key`, `unsupported_algorithm`.
- `ondc_schema_status`: `not_checked`, `valid`, `invalid`, `unpinned`.
- `ondc_processing_state`: `received`, `raw_body_captured`, `signature_verified`, `schema_verified`, `mapped_to_fake_tenant`, `acked`, `nacked`, `queued`, `fake_applied`, `callback_queued`, `duplicate_ignored`, `dead_lettered`, `production_blocked`.
- `ondc_callback_status`: `queued`, `target_allowlist_checked`, `signed_with_test_key`, `sent_to_fake_target`, `acked`, `target_not_allowlisted`, `ttl_expired`, `signature_failed`, `dead_lettered`, `cancelled_by_rollback`.
- `ondc_readiness_status`: `not_required_for_disabled_sandbox`, `required_for_production`, `submitted`, `approved`, `expired`, `rejected`, `revoked`, `missing_evidence`.

Migration-ready schema requirements:

| Table | Primary key and required fields | Unique constraints and indexes | RLS/service predicate | Retention and payload class |
|---|---|---|---|---|
| `ondc_sandbox_environment` | `environment_id`, `route_environment`, `readiness_environment`, `global_enabled`, `tenant_default_enabled`, `registry_mode`, `endpoint_allowlist_json`, `kill_switch_enabled`, `readiness_summary` | Unique `route_environment`; index `kill_switch_enabled` | Platform owner/SRE read-write; other admins read redacted status only | Config retained while feature exists; no PII |
| `ondc_fake_registry_participant` | `participant_id`, `subscriber_id`, `role`, `unique_key_id`, `signing_public_key_ref`, `encryption_public_key_ref`, `environment`, `expires_at`, `revoked_at`, `fixture_manifest_id` | Unique `(environment, subscriber_id, unique_key_id)`; index `(expires_at, revoked_at)` | SRE/security write; integrations read redacted key metadata | Fixture config retained with manifest; public keys only |
| `ondc_protocol_message` | `protocol_message_id`, `environment`, `tenant_id`, `action`, `transaction_id`, `message_id`, `subscriber_id`, `unique_key_id`, `digest_base64`, `raw_payload_ref`, `redacted_payload_ref`, `signature_status`, `schema_status`, `ack_status`, `error_code`, `processing_state` | Unique protocol event identity `(environment, subscriber_id, unique_key_id, action, transaction_id, message_id)`; unique accepted digest `(environment, subscriber_id, unique_key_id, action, transaction_id, message_id, digest_base64)`; indexes `(tenant_id, created_at)`, `(transaction_id)`, `(message_id)`, `(error_code, created_at)` | Tenant-scoped reads only for internal services with matching `tenant_id`; platform/SRE cross-tenant requires audited purpose | Raw restricted 30 days; redacted protocol 180 days; identifiers hashed in analytics |
| `ondc_callback_outbox` | `callback_id`, `protocol_message_id`, `environment`, `tenant_id`, `callback_action`, `target_uri_hash`, `target_allowlist_result`, `signed_payload_ref`, `retry_count`, `next_attempt_at`, `dead_letter_reason`, `status` | Unique `(protocol_message_id, callback_action)`; indexes `(status, next_attempt_at)`, `(tenant_id, created_at)` | Same tenant predicate as protocol message; support sees redacted target category only | Raw signed payload 30 days; redacted callback 180 days |
| `ondc_tenant_seller_profile` | `tenant_profile_id`, `tenant_id`, `sandbox_enabled`, `fake_statutory_profile_ref`, `support_readiness_status`, `production_gate_status` | Unique `tenant_id`; index `sandbox_enabled` | Tenant admin has no ONDC write; platform/SRE write only | Fake statutory fields are non-production and restricted 30 days |
| `ondc_provider_outlet` | `provider_outlet_id`, `tenant_id`, `store_id`, `outlet_id`, `fake_provider_id`, `fake_location_id`, `environment`, `active` | Unique `(environment, fake_provider_id, fake_location_id)`; index `(tenant_id, active)` | Mapping read/write by platform/SRE; protocol service reads active mapping only | No customer PII; retained while fixture manifest active |
| `ondc_certification_run` | `certification_run_id`, `environment`, `manifest_id`, `source_versions_json`, `validation_pack_ref`, `artifact_path`, `result`, `failures_json`, `approved_by`, `approved_at` | Unique `(environment, manifest_id, artifact_path)`; index `(result, created_at)` | Platform/SRE/commercial read; platform/SRE write; official pass blocked until production decisions close | Artifact metadata 365 days; raw artifacts follow V2-052 when accepted |
| `ondc_readiness_gate` | `readiness_gate_id`, `environment`, `gate_name`, `owner_role`, `status`, `evidence_ref`, `approver_user_id`, `approved_at`, `expires_at`, `revocation_reason` | Unique `(environment, gate_name)`; index `(status, expires_at)` | Owner role write by capability; all writes audited | Gate evidence metadata 365 days; restricted evidence references only |
| `ondc_fake_order_projection`, `ondc_fake_settlement_projection`, `ondc_fake_tax_projection`, `ondc_fake_igm_issue` | Projection ID, `tenant_id`, `environment`, `protocol_message_id`, fake payload ref, fake state, `non_production=true` | Unique `(protocol_message_id, projection_type)`; index `(tenant_id, created_at)` | Fake port write only; no direct admin mutation | Test databases may truncate; non-production payload retention 30 days |
| `ondc_admin_audit_log` | `audit_id`, `actor_user_id`, `actor_role`, `capability`, `purpose_code`, `entity_type`, `entity_id`, `request_id`, `ip_hash`, `user_agent_hash`, `result`, `created_at` | Append-only; index `(actor_user_id, created_at)`, `(entity_type, entity_id)`, `(purpose_code, created_at)` | SRE/security read; legal/finance limited to compliance purpose rows | Audit 365 days minimum; immutable |

Duplicate handling is inbound ONDC protocol event dedupe, not an HTTP stored-response authority. The first accepted protocol identity `(environment, subscriber_id, unique_key_id, action, transaction_id, message_id)` persists the protocol message and callback enqueue decision. An identical duplicate returns a freshly generated duplicate ACK/NACK envelope with the same non-authoritative `protocol_message_ref_hash` and no second fake business call or callback. A duplicate protocol identity with a different digest returns HTTP 409 NACK `ondc.message_duplicate`, emits a replay audit event, and does not call any fake business port. HTTP request replay, when needed for Zapna-owned mutating APIs, remains owned by V2-004.

## API Contract

### Environment Routing Policy

Only the fixed `/ondc/sandbox/*` route family exists in this spec. `sandbox` is a route literal, not an arbitrary environment placeholder.

| Request path | Required behavior |
|---|---|
| `/ondc/sandbox/on_subscribe` | Registered only in local/non-production deployments; returns fake challenge response when flags, schema, and signatures pass |
| `/ondc/sandbox/{action}` where action is in `ondc_action` | Registered only in local/non-production deployments; runs disabled sandbox protocol contract |
| `/ondc/staging/*` | Not registered; return HTTP 404 if no generic router exists, or HTTP 422 NACK `ondc.environment_not_allowed` if a generic route guard receives it |
| `/ondc/preprod/*` | Not registered; return HTTP 404 if no generic router exists, or HTTP 422 NACK `ondc.environment_not_allowed` if a generic route guard receives it |
| `/ondc/production/*` or `/ondc/live/*` | Not registered for this spec; any generic route guard must return HTTP 403 NACK `ondc.production_disabled`, audit the attempt, and increment `ondc_sandbox_live_endpoint_blocks_total` |
| `/ondc/{environment}/on_subscribe` with any value other than `sandbox` | Not a valid contract route; fail by the rules above |

### Public-Looking Sandbox Endpoints

Registered sandbox endpoints:

- `POST /ondc/sandbox/on_subscribe`
- `POST /ondc/sandbox/search`
- `POST /ondc/sandbox/select`
- `POST /ondc/sandbox/init`
- `POST /ondc/sandbox/confirm`
- `POST /ondc/sandbox/status`
- `POST /ondc/sandbox/track`
- `POST /ondc/sandbox/cancel`
- `POST /ondc/sandbox/update`
- `POST /ondc/sandbox/rating`
- `POST /ondc/sandbox/support`

Common request contract:

| Field | Requirement |
|---|---|
| Headers | `Content-Type: application/json`, `Authorization` using manifest grammar, optional `X-Gateway-Authorization` using same grammar when fake gateway is present |
| Body | Raw JSON bytes are preserved before parsing; body must contain `context` and `message` objects validated by the pinned schema pack |
| `context` | Must include `domain`, `action`, `core_version`, `transaction_id`, `message_id`, `bap_id`, `bap_uri`, `timestamp`, `ttl`; callback-producing requests also resolve `bpp_id` and `bpp_uri` from fake seller fixture |
| `message` | Action-specific object validated by `action-message.schema.json`; fake data only |
| Producer | Fake BAP or fake gateway fixture |
| Consumer | ONDC sandbox protocol handler, fake business ports, callback outbox |
| Privacy | Raw body restricted; redacted body used for operator display and analytics |

Common ACK body:

```json
{
  "context": {
    "domain": "ONDC:RET10",
    "action": "search",
    "core_version": "1.2.0",
    "transaction_id": "txn-fixture-001",
    "message_id": "msg-fixture-001",
    "bap_id": "fake-bap-ret10-001",
    "bpp_id": "fake-seller-zapna-001"
  },
  "message": {
    "ack": {
      "status": "ACK"
    }
  },
  "error": null,
  "protocol_message_ref_hash": "sha256:{protocol_message_reference}",
  "protocol_duplicate": false
}
```

Common NACK body:

```json
{
  "context": {
    "domain": "ONDC:RET10",
    "action": "search",
    "core_version": "1.2.0",
    "transaction_id": "txn-fixture-001",
    "message_id": "msg-fixture-001"
  },
  "message": {
    "ack": {
      "status": "NACK"
    }
  },
  "error": {
    "code": "ondc.signature_invalid",
    "message": "Request signature could not be verified for the pinned sandbox fixture.",
    "retryable": false
  },
  "protocol_message_ref_hash": "sha256:{protocol_message_reference}",
  "protocol_duplicate": false
}
```

HTTP status matrix:

| Condition | HTTP status | ACK/NACK | Error code | Side effects |
|---|---:|---|---|---|
| First valid sandbox request | 202 | ACK | none | Persist protocol message, enqueue one callback if applicable |
| Exact duplicate protocol event | 200 | Duplicate ACK or NACK envelope | Duplicate marker, same protocol reference | No new fake business call and no second callback |
| Duplicate protocol identity with changed digest | 409 | NACK | `ondc.message_duplicate` | Audit replay attempt only |
| Global flag, tenant flag, or kill switch disabled | 503 | NACK | `ondc.disabled` | Audit, no fake business call |
| Production route or environment requested | 403 | NACK | `ondc.production_disabled` | Audit and alert candidate |
| Staging/preprod route requested | 422 | NACK | `ondc.environment_not_allowed` | Audit only |
| Invalid or expired signature/header/digest | 401 | NACK | `ondc.signature_invalid` or `ondc.signature_expired` | No JSON business deserialization beyond redaction-safe error extraction |
| Unknown or revoked fake key | 401 | NACK | `ondc.registry_key_missing` | No fake business call |
| Invalid schema or unpinned schema | 422 | NACK | `ondc.schema_invalid` | Persist redacted validation failure |
| TTL expired | 422 | NACK | `ondc.ttl_expired` | Persist exception state |
| Fake tenant/provider not mapped | 422 | NACK | `ondc.tenant_not_mapped` | No fake business call |
| Fake tenant not sandbox-enabled | 403 | NACK | `ondc.tenant_not_enabled` | No fake business call |
| Canonical dependency port would be used in production mode | 503 | NACK | `ondc.canonical_dependency_not_ready` | Force disabled and alert |

### Callback Contract

Callback actions are inserted into `ondc_callback_outbox` only after the inbound request reaches ACK. The callback producer is the sandbox protocol processor; the consumer is the sandbox callback dispatcher; external consumers must be local/fake allowlisted targets only.

Callback payload contract:

```json
{
  "target_uri": "http://127.0.0.1:18031/fake-bap/on_search",
  "headers": {
    "Authorization": "Signature keyId=\"fake-seller-zapna-001|seller-key-001|ed25519\",algorithm=\"ed25519\",created=\"{created_unix}\",expires=\"{expires_unix}\",headers=\"(created) (expires) digest\",signature=\"{signature_base64}\"",
    "Digest": "BLAKE-512={digest_base64}",
    "Content-Type": "application/json"
  },
  "body": {
    "context": {
      "domain": "ONDC:RET10",
      "action": "on_search",
      "core_version": "1.2.0",
      "transaction_id": "txn-fixture-001",
      "message_id": "msg-callback-001",
      "bap_id": "fake-bap-ret10-001",
      "bpp_id": "fake-seller-zapna-001",
      "timestamp": "{iso8601}",
      "ttl": "PT30S"
    },
    "message": {}
  }
}
```

Callback result handling:

| Callback outcome | Required behavior |
|---|---|
| Target host is loopback or configured fake hostname and allowlist passes | Sign payload with non-production key and dispatch |
| Target host is live-looking, public, missing, or changed after ACK | Do not send; set `status=target_not_allowlisted`, `dead_letter_reason=ondc.callback_target_not_allowlisted` |
| Fake target returns ACK | Set `status=acked` and store redacted response metadata |
| Fake target returns NACK or 4xx | Retry only if retryable by fixture manifest; otherwise DLQ |
| Transport timeout or 5xx | Retry with bounded backoff from Background Jobs and DLQ after max attempts |
| TTL expires before dispatch | Do not send; DLQ `ondc.ttl_expired` |

### Internal Admin APIs

Route placement is owned by V2-013/V2-030, but these backend contracts must be deterministic if exposed. Permission failures return HTTP 403 with the shared admin error envelope and audit the denied capability.

| API | Permission | Request | Response | Status and filters |
|---|---|---|---|---|
| `GET /v1/admin/ondc/readiness` | `ondc.readiness.read` | Query: `environment`, `gate_name`, `status`, `page_token`, `page_size` max 100 | Page of readiness gates with evidence refs, owner, status, expiry, redacted approver identity | 200; 403 on missing permission |
| `POST /v1/admin/ondc/readiness/{gate}/approve` | Gate-specific approve capability | Body: `environment`, `evidence_ref`, `expires_at`, `approval_note`, `request_id` | Updated gate row and audit ID | 200; 400 invalid body; 403 denied; 409 stale gate state |
| `POST /v1/admin/ondc/readiness/{gate}/revoke` | Gate-specific approve capability or SRE/security | Body: `environment`, `revocation_reason`, `request_id` | Gate row with `status=revoked` and audit ID | 200; 403 denied; 404 missing gate |
| `GET /v1/admin/ondc/sandbox/messages` | `ondc.sandbox.message.read_redacted` | Query: `tenant_id`, `action`, `transaction_id`, `message_id`, `error_code`, `from`, `to`, `page_token`, `page_size` max 100 | Redacted protocol message page; no raw headers, signatures, addresses, phone, tax, or payment data | 200; 403 denied |
| `POST /v1/admin/ondc/sandbox/messages/{message_id}/replay` | `ondc.sandbox.message.replay` | Body: `purpose_code`, `approval_user_id`, `dry_run`, `request_id` | Replay job ID, original message ID, `dry_run` result, audit ID | 202; 403 denied; 409 missing approval or kill switch conflict |
| `GET /v1/admin/ondc/sandbox/callbacks` | `ondc.sandbox.message.read_redacted` | Query: `status`, `dead_letter_reason`, `action`, `tenant_id`, `from`, `to`, `page_token`, `page_size` max 100 | Redacted callback page with target category and retry state | 200; 403 denied |
| `POST /v1/admin/ondc/sandbox/kill-switch` | `ondc.kill_switch.write` | Body: `enabled`, `reason`, `request_id` | Environment posture, affected jobs, audit ID | 200; 403 denied |
| `GET /v1/admin/ondc/certification-runs` | `ondc.readiness.read` | Query: `environment`, `manifest_id`, `result`, `page_token`, `page_size` max 100 | Page of run metadata and redacted artifact refs | 200; 403 denied |
| `POST /v1/admin/ondc/certification-runs` | `ondc.certification_run.write` | Body: `manifest_id`, `source_versions`, `validation_pack_ref`, `artifact_path`, `result`, `failures`, `request_id` | Certification run row and audit ID | 201; 400 invalid source versions; 403 denied |

### Events and Outbox Payloads

Events are sandbox analytics and audit events, not production commerce events. The producer must write to the local event outbox only after the database transaction commits. V2-051 remains the global registry owner, but this spec defines the payloads required for V2-031 implementation.

| Event | Producer | Consumer | Payload schema | Error behavior | Owner and privacy |
|---|---|---|---|---|---|
| `ondc.sandbox.protocol_message_received` | Protocol handler | Metrics, admin dashboard | `event_id`, `environment`, `tenant_hash`, `action`, `transaction_id_hash`, `message_id_hash`, `fixture_manifest_id`, `received_at` | If outbox write fails, NACK `ondc.environment_not_ready` and rollback protocol insert | Integrations/backend; no raw IDs in analytics |
| `ondc.sandbox.protocol_message_acked` | Protocol handler | Metrics, callback processor | Prior fields plus `protocol_message_id`, `idempotency_replayed=false`, `callback_required` | If event write fails, do not enqueue callback | Integrations/backend; restricted entity ID visible to SRE |
| `ondc.sandbox.protocol_message_nacked` | Protocol handler | Metrics, security dashboard | Prior fields plus `error_code`, `signature_status`, `schema_status`, `retryable` | If event write fails, keep NACK response and alert event-outbox failure | SRE/security; no raw payload |
| `ondc.sandbox.callback_queued` | Sandbox processor | Callback dispatcher | `callback_id`, `protocol_message_id`, `callback_action`, `target_category`, `ttl_expires_at` | If write fails, mark protocol message `dead_lettered` | Integrations/backend; target URI hashed |
| `ondc.sandbox.callback_blocked` | Callback dispatcher | Security dashboard | `callback_id`, `dead_letter_reason`, `target_category`, `action`, `tenant_hash` | DLQ row is source of truth if event write fails | SRE/security; no full URI |
| `ondc.sandbox.callback_dispatched` | Callback dispatcher | Metrics | `callback_id`, `attempt`, `duration_ms`, `fake_target_status`, `result` | Retry by job policy | Integrations/backend; fake target only |
| `ondc.sandbox.readiness_gate_changed` | Admin readiness API | Readiness dashboard, audit | `gate_name`, `environment`, `old_status`, `new_status`, `owner_role`, `evidence_ref_hash`, `actor_user_hash` | Admin mutation fails if audit write fails | Product/platform owner; evidence refs restricted |
| `ondc.sandbox.certification_run_recorded` | Certification API/indexer | Readiness dashboard | `certification_run_id`, `manifest_id`, `result`, `source_version_hashes`, `artifact_ref_hash` | Reject run if source version manifest invalid | Commercial/integrations; artifacts restricted |
| `ondc.sandbox.production_guard_blocked` | Route guard, deploy guard, secret scanner | Security dashboard, alerting | `guard_name`, `environment`, `reason`, `request_id`, `actor_user_hash` if available | Guard must fail closed even if event write fails | SRE/security; no secrets |
| `ondc.sandbox.restricted_log_accessed` | Restricted log service | Audit dashboard | `actor_user_hash`, `capability`, `purpose_code`, `entity_type`, `entity_id_hash`, `result` | Access denied if audit write fails | SRE/security and legal/finance limited view |
| `ondc.sandbox.replay_requested` | Replay API | Audit, callback processor | `message_id_hash`, `actor_user_hash`, `approver_user_hash`, `purpose_code`, `dry_run`, `result` | Reject replay if approval, purpose, or audit write is missing | SRE/security; raw replay payload not emitted |

### Error Codes

Error envelope fields are `code`, `message`, `retryable`, `details.redacted`, and `request_id`. Allowed protocol error codes:

- `ondc.disabled`
- `ondc.production_disabled`
- `ondc.environment_not_allowed`
- `ondc.environment_not_ready`
- `ondc.signature_invalid`
- `ondc.signature_expired`
- `ondc.registry_key_missing`
- `ondc.schema_invalid`
- `ondc.message_duplicate`
- `ondc.ttl_expired`
- `ondc.tenant_not_mapped`
- `ondc.tenant_not_enabled`
- `ondc.callback_target_not_allowlisted`
- `ondc.canonical_dependency_not_ready`
- `ondc.tax_config_missing`
- `ondc.settlement_blocked`
- `ondc.igm_not_enabled`
- `ondc.certification_required`

## State Machines

### Sandbox Environment

`disabled -> local_enabled -> fake_registry_loaded -> fake_keys_loaded -> schema_pack_pinned -> sandbox_tests_passing`

Exception states: `blocked_live_endpoint`, `blocked_production_secret`, `schema_pack_missing`, `kill_switch_enabled`.

### Readiness Gate

`not_required_for_disabled_sandbox -> required_for_production -> submitted -> approved -> expired`

Exception states: `rejected`, `revoked`, `missing_evidence`.

### Protocol Message

`received -> raw_body_captured -> signature_verified -> schema_verified -> mapped_to_fake_tenant -> acked -> queued -> fake_applied -> callback_queued -> callback_blocked_or_sent_to_fake_target`

Exception states: `nacked`, `duplicate_ignored`, `ttl_expired`, `dead_lettered`, `production_blocked`.

### Callback

`queued -> target_allowlist_checked -> signed_with_test_key -> sent_to_fake_target -> acked`

Exception states: `target_not_allowlisted`, `ttl_expired`, `signature_failed`, `dead_lettered`.

## Background Jobs and Async Work

| Job | Producer/consumer | Retry and DLQ policy | Monitoring and rollback |
|---|---|---|---|
| `ondc_fake_registry_key_refresh` | Reads fixture manifest and writes fake participant expiry/revocation state | One startup attempt and one manual retry only; failure sets environment `schema_pack_missing` or `environment_not_ready` | Alert if fixture load fails; rollback by disabling environment flags and restoring prior manifest row |
| `ondc_sandbox_callback_dispatcher` | Consumes `ondc_callback_outbox` rows with `status=queued` | Max 3 attempts per callback; backoff 30 seconds, 2 minutes, 10 minutes; then DLQ `dead_lettered`; no retry after TTL expiry | Dashboard tracks queue age and DLQ count; rollback marks unsent rows `cancelled_by_rollback` |
| `ondc_protocol_dead_letter_sweeper` | Reads failed protocol and callback states, emits summaries | No external retries; runs every 15 minutes in sandbox | Alert if DLQ count exceeds threshold; support sees redacted reason summaries |
| `ondc_certification_artifact_indexer` | Reads local artifact path submitted through admin API and writes metadata | Max 2 attempts; fail closed if manifest source hashes are missing | Failed index does not imply failed certification; rollback marks run `rejected` with reason |
| `ondc_redaction_verifier` | Scans redacted views and payload refs before admin display/export | Synchronous for display; nightly batch for stored refs; any failure blocks view/export | Any raw PII finding triggers security alert and kill switch recommendation |
| `ondc_readiness_gate_expiry_sweeper` | Reads readiness gates and expires stale approvals | Runs hourly; no retry beyond scheduler retry; production flags forced false on failure to evaluate | Alert if a non-false production flag exists with missing/expired gate |
| `ondc_production_guard_check` | Deploy-time and startup guard for routes, bindings, outbound endpoints, and secrets | Fails build/startup immediately; no runtime retry | Rollback by removing production route/binding/secret and redeploying with all flags false |

## Permissions Matrix

| Capability | Platform owner | Legal/finance | Support lead | Support agent | SRE/security | Tenant admin |
|---|---|---|---|---|---|---|
| `ondc.readiness.read` | yes | yes | yes | no | yes | no |
| `ondc.readiness.write_sandbox` | yes | no | no | no | yes | no |
| `ondc.legal_gate.approve` | no | yes | no | no | no | no |
| `ondc.sandbox.message.read_redacted` | yes | yes | yes | yes | yes | no |
| `ondc.protocol_log.view_restricted` | no | limited | no | no | yes | no |
| `ondc.sandbox.message.replay` | yes | no | no | no | yes | no |
| `ondc.certification_run.write` | yes | no | no | no | yes | no |
| `ondc.key.rotate_test` | no | no | no | no | yes | no |
| `ondc.kill_switch.write` | yes | no | no | no | yes | no |
| `ondc.tenant.enable_production` | no | no | no | no | no | no |

Production tenant enablement is intentionally unavailable in the sandbox contract.

Permission semantics:

- `limited` for legal/finance on `ondc.protocol_log.view_restricted` means they may view readiness evidence metadata, source-version evidence, tax/settlement blocker notes, and redacted payload snippets needed for compliance review. They must not view raw bodies, raw headers, signatures, private keys, full callback URIs, full addresses, phone numbers, payment identifiers, or tax identifiers.
- Every restricted read, replay request, readiness mutation, kill-switch mutation, and certification mutation must write `ondc_admin_audit_log` before returning success. If audit write fails, the user action fails closed.
- Tenant admins have no ONDC capability in this disabled sandbox contract. Support agents can view redacted protocol summaries only and cannot replay, approve, export, or view restricted logs.
- Permission tests must cover every matrix cell with allow/deny expectations, including legal/finance limited access, support-agent denial for restricted logs, and tenant-admin denial for all ONDC APIs.

## Security and Privacy

### Key and Signature Controls

- Test keys must be segregated from production configuration and clearly marked non-production.
- Production private keys must not exist for this spec until security approves key custody through a future production contract.
- Signature verification must use raw request bytes before body normalization.
- Replay protection must include subscriber ID, unique key ID, action, transaction ID, message ID, digest, `created`, and `expires`.
- Sandbox callback dispatch must deny non-local or non-allowlisted targets.
- Tests must prove production-like endpoints, production implementations, production route bindings, and production secrets fail closed.

### Redaction, Retention, and Export Matrix

| Data class | Examples | Raw storage | Redacted display | Retention | Export rule |
|---|---|---|---|---|---|
| Signature secrets and auth headers | `Authorization`, `X-Gateway-Authorization`, signatures, private-key refs | Store only in restricted raw payload ref if needed for fixture verification; never in logs | Show header presence, algorithm, key ID hash, and verification result only | Raw 30 days; derived status 180 days | No export except SRE/security incident bundle with purpose and audit |
| Protocol identifiers | `transaction_id`, `message_id`, fake subscriber IDs, fake provider/location IDs | Store raw in sandbox tables | Admin display may show full fake IDs; analytics use hashes | 180 days | Redacted admin CSV allowed for platform/SRE only |
| Customer or merchant PII accidentally present | Full address, phone, email, tax ID, payment ID, bank details | Sandbox fixtures must not include these; if detected, quarantine restricted ref and block display | Show `redacted_detected=true` and field class only | Quarantine 7 days unless security extends for incident | Export blocked unless legal/security incident approval exists |
| Fake statutory, tax, settlement, or IGM fields | Fake GST/TDS/RSF/IGM examples | Restricted non-production payload only | Show fake status and blocker reason, not raw IDs | 30 days raw, 180 days redacted | Legal/finance limited export of redacted evidence only |
| Readiness evidence refs | Artifact path, source version, approval note | Store metadata only; artifacts follow V2-052 when accepted | Show evidence ref hash and owner/status | 365 days | Export metadata for approvers and auditors |
| Audit records | Actor, capability, purpose, entity, result | Append-only audit table | SRE/security full audit; legal/finance limited compliance rows | 365 days minimum | Security-controlled export only |

Purpose codes for restricted reads and replay are limited to `debug_signature`, `investigate_replay`, `certification_evidence`, `security_incident`, and `legal_finance_review`.

Restricted access audit schema: `audit_id`, `actor_user_id`, `actor_role`, `capability`, `purpose_code`, `entity_type`, `entity_id`, `request_id`, `ip_hash`, `user_agent_hash`, `approval_user_id`, `result`, `created_at`.

### Replay Approval Workflow

- Replay is local-only and can enqueue only fake callbacks or dry-run fake business ports.
- Replay requires `ondc.sandbox.message.replay`, an allowed `purpose_code`, an audit write, and approval by a second platform owner or SRE/security user unless `dry_run=true`.
- Replay must reuse the original raw payload ref and must not edit the original protocol message. Results are appended as a new replay audit record.
- Replay is denied while the kill switch is enabled unless SRE/security sets `dry_run=true` for investigation.

### Support and Security Escalation

- Support agents see redacted message summaries, error codes, readiness state, callback DLQ reason, and escalation ID only.
- Support escalates signature failures, live endpoint attempts, live callback targets, redaction failures, production-secret findings, and replay disputes to SRE/security.
- SRE/security may enable the kill switch, revoke readiness gates, quarantine raw refs, and open a security incident.
- Legal/finance receives only limited redacted evidence for tax, settlement, certification, and compliance blocker review.

## Failure Modes

| Failure | Required behavior |
|---|---|
| Global ONDC flag disabled | NACK and do not enqueue business work. |
| Production environment requested | Return `ondc.production_disabled` and audit the attempt. |
| Live URL appears in sandbox callback | Dead-letter with `ondc.callback_target_not_allowlisted`. |
| Missing fake registry key | NACK with `ondc.registry_key_missing`. |
| Invalid digest or signature | NACK before business deserialization. |
| Expired `created`/`expires` or TTL | NACK or route to sandbox exception ledger. |
| Duplicate message | Return original idempotent outcome. |
| Fake provider not mapped | NACK with `ondc.tenant_not_mapped`. |
| Canonical dependency port called in production mode | Fail closed with `ondc.canonical_dependency_not_ready`. |
| Tax config requested for live order | Block with `ondc.tax_config_missing`. |
| Settlement flow requested | Block with `ondc.settlement_blocked`. |
| IGM live support requested | Block with `ondc.igm_not_enabled`. |
| Raw PII appears in operator view | Block view/export and alert security. |

## Edge Cases

- Gateway-forwarded request has both `Authorization` and `X-Gateway-Authorization`; verify both according to pinned rules.
- Header algorithm mismatches key ID algorithm; NACK.
- Valid signature over altered normalized JSON but invalid raw body digest; NACK.
- Reused `message_id` with different digest; NACK and audit replay attempt.
- `bap_uri` host differs from expected fake participant allowlist; block callback.
- TTL expires after ACK but before callback; do not send stale callback unless certified flow later permits it.
- Production flag accidentally enabled without readiness gates; alert and force disabled.
- Test fixture includes statutory rates; test must assert they are examples and not production config.

## UI/UX Requirements

No customer-facing or tenant-facing UI is owned by this spec. Any admin/operator UI must be routed through V2-013/V2-030 and must show:

- ONDC disabled/production-gated status.
- Redacted message inspection.
- Sandbox replay controls.
- Readiness gate evidence and expiry.
- Certification run artifacts.
- Kill-switch state.

## Observability

### Metrics

Metric labels must use bounded enums and hashes only. Raw transaction IDs, message IDs, subscriber IDs, tenant IDs, URIs, headers, signatures, and payload fields are forbidden as metric labels.

| Metric | Unit | Required labels | Cardinality limit | Owner | Dashboard and alert mapping |
|---|---|---|---|---|---|
| `ondc_sandbox_protocol_messages_total` | count | `environment`, `action`, `result`, `error_code` | `action` <= 10, `error_code` <= allowed list | Integrations/backend | Protocol QA dashboard; alert on zero successful fixture traffic during CI smoke |
| `ondc_sandbox_signature_failures_total` | count | `environment`, `failure_reason`, `participant_role` | `failure_reason` <= 8 | SRE/security | Security dashboard; alert if >5 failures in 10 minutes outside CI |
| `ondc_sandbox_nacks_total` | count | `environment`, `action`, `error_code` | bounded by action/error enums | Integrations/backend | Protocol QA dashboard; alert if valid fixture NACKs in CI |
| `ondc_sandbox_callback_dispatch_total` | count | `environment`, `callback_action`, `result` | `callback_action` <= 10 | Integrations/backend | Callback dashboard; alert if dispatch success rate <95 percent over 30 minutes in sandbox smoke |
| `ondc_sandbox_callback_blocked_total` | count | `environment`, `reason`, `target_category` | `target_category` in `loopback`, `fake_host`, `public_host`, `missing`, `invalid` | SRE/security | Security dashboard; alert immediately on `public_host` |
| `ondc_sandbox_callback_dead_letters_total` | count | `environment`, `dead_letter_reason`, `callback_action` | bounded | Integrations/backend | DLQ dashboard; alert if >10 DLQs in 30 minutes or oldest DLQ >60 minutes |
| `ondc_sandbox_replay_attempts_total` | count | `environment`, `purpose_code`, `result` | purpose enum only | SRE/security | Audit dashboard; alert on denied replay spike >3 in 15 minutes |
| `ondc_sandbox_redaction_failures_total` | count | `environment`, `data_class`, `surface` | `data_class` <= redaction matrix | SRE/security | Security dashboard; page on any value >0 |
| `ondc_sandbox_live_endpoint_blocks_total` | count | `guard_name`, `environment`, `reason` | guard enum only | SRE/security | Production guard dashboard; page on any value >0 |
| `ondc_readiness_gate_missing_total` | count | `environment`, `gate_name`, `owner_role` | gate enum only | Product/platform owner | Readiness dashboard; alert if production flag non-false and missing gate count >0 |
| `ondc_certification_artifact_failures_total` | count | `environment`, `manifest_id_hash`, `failure_reason` | manifest hash capped to latest 20 | Commercial/integrations | Certification dashboard; alert if latest run cannot be indexed |
| `ondc_feature_flag_state` | gauge | `environment`, `flag_name`, `state` | flag enum only | SRE/security | Production guard dashboard; alert if any production ONDC flag is non-false |
| `ondc_sandbox_job_queue_age_seconds` | seconds | `job_name`, `queue`, `environment` | job enum only | Integrations/backend | Operations dashboard; alert if callback queue age >300 seconds |
| `ondc_sandbox_event_outbox_failures_total` | count | `event_name`, `error_class` | event enum only | SRE/security | Event outbox dashboard; alert if >0 for production guard or restricted access events |

### Logs and Traces

- Trace by environment, action, transaction ID, message ID, fake subscriber ID, fake tenant ID, and `protocol_message_ref_hash`.
- Never log private keys, auth headers, signatures, full addresses, phone numbers, payment tokens, or tax identifiers.

### Dashboards, Alerts, and Runbooks

| Dashboard | Owner | Required panels | Alert thresholds | Runbook |
|---|---|---|---|---|
| ONDC Sandbox Safety | SRE/security | Production guard blocks, live callback blocks, redaction failures, production secret scan result, restricted log access | Page on any production route/binding/secret finding, any redaction failure, or any public callback target | `runbooks/ondc/v2-031-sandbox-safety.md` |
| ONDC Sandbox Protocol QA | Integrations/backend | ACK/NACK totals by action, signature failures, schema failures, protocol duplicate results, fixture manifest version | Fail CI on any required positive vector NACK or expected negative vector ACK | `runbooks/ondc/v2-031-protocol-qa.md` |
| ONDC Callback and DLQ | Integrations/backend | Queue age, retry attempts, DLQ count, callback dispatch duration, callback target categories | Alert if oldest queued callback >300 seconds, DLQ >10 in 30 minutes, or success rate <95 percent in sandbox smoke | `runbooks/ondc/v2-031-callback-dlq.md` |
| ONDC Readiness Gate Audit | Product/platform owner and SRE/security | Gate status by owner, expiry, evidence refs, revocations, certification run result | Alert if production flag is non-false while any required gate is missing, expired, rejected, revoked, or missing evidence | `runbooks/ondc/v2-031-readiness-gates.md` |

Runbooks must include triage owner, severity, customer impact statement of "no live ONDC traffic in this contract", immediate rollback steps, evidence to capture, and support handoff instructions.

## Testing Plan

Required CI jobs for this spec:

- `ondc-v2-031-fixture-manifest`: validates manifest schema, source-version fields, fixture hashes, accepted source types, and required vector files.
- `ondc-v2-031-crypto-vectors`: runs all `CRYPTO-*` vectors against raw-body digest, Ed25519 signature, header grammar, `created`, `expires`, TTL, unknown key, revoked key, and unsupported algorithm cases.
- `ondc-v2-031-api-contract`: verifies ACK/NACK bodies, HTTP status matrix, protocol duplicate behavior, callback payloads, admin pagination/filtering, permission failures, and error envelopes.
- `ondc-v2-031-data-rls`: verifies unique constraints, protocol duplicate digest mismatch behavior, tenant predicates, and restricted storage classes.
- `ondc-v2-031-security-privacy`: verifies redaction matrix, purpose capture, audit schema, replay approval, restricted log access, and export denial.
- `ondc-v2-031-production-guards`: verifies production routes, production implementations, production outbound endpoints, and production secrets cannot be registered for this spec.
- `ondc-v2-031-observability-rollout`: verifies metrics labels, alert rules, runbook references, phase gates, rollback steps, and dashboard ownership metadata.

### Unit Tests

- BLAKE-512 digest construction from raw request bytes.
- Ed25519 signature success/failure.
- Header parsing for `Authorization` and `X-Gateway-Authorization`.
- `created`, `expires`, and TTL validation.
- Fake registry lookup, expiry, revocation, and missing-key behavior.
- X25519 fake challenge decryption for `on_subscribe`.
- Disabled flag NACKs.
- Tenant/provider mapping denial.
- Redaction of protocol payloads and headers.
- Source-version manifest validation for every fixture source.
- Error envelope serialization for every allowed error code.
- Retention class assignment for raw, redacted, audit, and quarantine refs.

### Integration Tests

- Valid fake `search` request verifies signature, maps fake tenant, persists protocol message, returns ACK, and queues fake callback.
- Invalid signature never reaches fake business port.
- Duplicate message returns deterministic duplicate outcome without repeating side effects.
- Production environment request fails closed.
- Live callback URL is blocked.
- Kill switch blocks new protocol actions.
- Restricted log view requires permission and purpose.
- `POST /ondc/sandbox/on_subscribe` returns a fake challenge response only for literal `sandbox`.
- `/ondc/staging/*`, `/ondc/preprod/*`, and `/ondc/production/*` fail by the Environment Routing Policy.
- Callback dispatcher respects retry delays, max attempts, TTL expiry, and DLQ reason.
- Readiness gate revocation forces production flags false and emits audit/event records.

### Contract Tests

- Validate fake request and callback payloads against pinned schema fixtures.
- Assert all supported sandbox actions have paired callback definitions.
- Assert unsupported or unpinned action sets fail closed.
- Assert exact ACK body, NACK body, HTTP status, `protocol_message_ref_hash`, and `protocol_duplicate` value for every fixture vector.
- Assert duplicate exact requests return the deterministic duplicate outcome and do not enqueue a second callback.
- Assert duplicate changed-digest requests return HTTP 409 NACK `ondc.message_duplicate`.
- Assert admin API responses honor pagination, filters, redaction, permission failure envelope, and max page size 100.
- Assert sandbox event payloads include producer-owned schema fields and omit raw IDs from analytics.

### Security and Operational Tests

- RLS/tenant isolation tests for ONDC sandbox tables.
- Permission tests for readiness, replay, restricted log, certification, and kill-switch APIs.
- Replay attack tests for altered digest, expired timestamp, and reused message ID.
- Key rotation drill using non-production keys.
- Redaction failure drill.
- Production-secret detection test.
- Production route registration guard test rejects `/ondc/production/*`, `/ondc/staging/*`, `/ondc/preprod/*`, and generic `/ondc/{environment}/*` bindings.
- Production implementation binding guard test rejects non-fake `OndcRegistryClient`, `OndcCallbackTransport`, `OndcCatalogPort`, `OndcOrderPort`, `OndcTaxPort`, `OndcSettlementPort`, and `OndcSupportPort` implementations in this spec.
- Production outbound network test proves registry, gateway, buyer app, Pramaan, settlement, and public callback hosts are denied by default.
- Permission matrix tests cover every cell: platform owner, legal/finance, support lead, support agent, SRE/security, and tenant admin.
- Restricted export tests prove raw payload, raw headers, signatures, full callback URI, address, phone, payment, and tax fields cannot be exported without security/legal incident approval.
- Observability tests assert all metrics use bounded labels and no raw identifiers.

## Acceptance Criteria

- `ondc.np_msn.enabled=false`, tenant ONDC flags false, registry production false, callback dispatch false, and all production readiness gates missing or `required_for_production` by default.
- Only `/ondc/sandbox/*` routes are registered for this spec; `/ondc/staging/*`, `/ondc/preprod/*`, `/ondc/production/*`, `/ondc/live/*`, and generic `/ondc/{environment}/*` fail closed according to the Environment Routing Policy.
- No production ONDC endpoint, registry, gateway, buyer app, Pramaan, settlement, or public callback network call can occur by default or during required CI.
- The fixture manifest exists at `tests/fixtures/ondc/v2-031/fixture_manifest.json`, includes every required source-version field, and pins the schema pack, header grammar, digest algorithm, signature base string, TTL/skew rules, registry fixture IDs, callback signature shape, and vector file hashes.
- Every `CRYPTO-*`, `IDEMPOTENCY-*`, `SCHEMA-*`, and `CALLBACK-*` vector returns the exact HTTP status, ACK/NACK body, error code, protocol duplicate marker, persistence state, and callback decision defined in Protocol Fixture Manifest.
- ACK responses use HTTP 202 for first accepted requests; exact duplicate requests return HTTP 200 with a deterministic duplicate body, the same `protocol_message_ref_hash`, and `protocol_duplicate=true`; changed-digest duplicates return HTTP 409 NACK `ondc.message_duplicate`.
- Admin APIs enforce pagination/filtering, permission failures, purpose capture, audit-before-success, redaction, and the legal/finance limited-access semantics.
- Data migrations define primary keys, unique constraints, indexes, enums, retention classes, and RLS/service-layer predicates listed in Data Model.
- Sandbox callbacks dispatch only to local/fake allowlisted targets; live-looking targets are never called and are DLQ'd with `ondc.callback_target_not_allowlisted`.
- No sandbox path mutates canonical Zapna catalog, order, inventory, payment, refund, invoice, tax, support, settlement, audit, or event stores directly.
- Metrics, events, dashboards, alerts, runbooks, retry/backoff limits, and DLQ thresholds are implemented with bounded labels and named owners.
- Redaction, restricted storage, retention, export denial, replay approval, and support/security escalation tests pass.
- Deploy/startup guard checks fail if production routes, production implementation bindings, production outbound endpoints, or production secrets are present.
- Production readiness remains blocked until every BLOCKED DECISION is closed by its owner and a future production contract supersedes this disabled sandbox spec.

## Rollout Plan

| Phase | Entry criteria | Exit criteria and artifacts | Required CI checks | Rollback | Approver |
|---|---|---|---|---|---|
| S0: local disabled shell | Shared foundation branches available for local development; no production ONDC credentials present | Sandbox module boots with all flags false; only fake interfaces registered; production route guard present | `ondc-v2-031-production-guards`, unit tests for disabled flags | Disable module flag, remove sandbox route registration, redeploy with previous config | Integrations/backend and SRE/security |
| S1: fixture and crypto contract | S0 complete; fixture manifest reviewed by integrations/backend and SRE/security | Manifest, schema paths, fake participants, raw-body digest, signature, timestamp, TTL, and ACK/NACK vector tests pass | `ondc-v2-031-fixture-manifest`, `ondc-v2-031-crypto-vectors`, `ondc-v2-031-api-contract` | Revert manifest pointer to prior approved manifest and force flags false | Integrations/backend and SRE/security |
| S2: fake mapping, callbacks, privacy | S1 complete; fake tenant/provider fixture loaded | Tenant mapping, callback outbox, DLQ, redaction, retention, permission, replay approval, and audit tests pass | `ondc-v2-031-data-rls`, `ondc-v2-031-security-privacy`, callback integration tests | Stop dispatcher, mark queued callbacks `cancelled_by_rollback`, keep audit and redacted records | Platform owner, support lead, SRE/security |
| S3: observability and certification tracker | S2 complete; dashboard/runbook metadata available | Metrics, alerts, runbooks, certification-run metadata, source-version validation, and readiness sweeper pass | `ondc-v2-031-observability-rollout`, certification contract tests | Disable jobs, mark certification runs superseded/rejected, preserve artifacts | Commercial/integrations, product/platform owner, SRE/security |
| P0: production stop gate | S0-S3 may be complete | No production launch. Production flags, routes, implementations, secrets, registry calls, callbacks, settlement, IGM, tax, support SLA, and certification claims remain blocked | All required CI checks plus production guard scan on release branch | Force all ONDC flags false, remove any accidental production binding/secret, revoke readiness gates, open security incident if live endpoint or secret existed | Founder/product, legal/finance, commercial, support, SRE/security |

Release is blocked if any CI check above is missing, skipped, or non-deterministic. Rollback must be non-destructive for audit and protocol records; data correction uses append-only status changes.

## Implementation Notes

- Prefer dependency-injected `OndcRegistryClient`, `OndcCallbackTransport`, `OndcCatalogPort`, `OndcOrderPort`, `OndcTaxPort`, `OndcSettlementPort`, and `OndcSupportPort` interfaces.
- Production implementations of those interfaces must not be registered in this sandbox phase.
- Use `ondc_route_environment=sandbox` for protocol routes. `staging`, `preprod`, and `production` may appear only in readiness records and production guard checks; they are not valid route prefixes in this contract.
- Store production-readiness checks in code even before production implementations exist.
- Treat official docs as moving inputs; pin exact versions or commits before certification.

## BLOCKED DECISIONS

These decisions are outside the disabled sandbox scope. Engineering must not enable production ONDC traffic, production credentials, production callbacks, production certification claims, settlement, tax automation, IGM, or tenant production onboarding until every applicable gate is closed in a future production contract.

| ID | Owner | Required decision | Engineering gate |
|---|---|---|---|
| BD-V2-031-001 | Commercial/integrations lead with founder/product | Approved ONDC role, registration model, domain set, protocol versions, IGM/RSF/NTS versions, and official source packs | No production route, registry call, Pramaan claim, certification pass, or live participant mapping may be enabled |
| BD-V2-031-002 | SRE/security with commercial/integrations | Production FQDN, SSL/OCSP, callback URL, registry credentials, Ed25519/X25519 key custody, rotation, revocation, and break-glass process | No production secret, private key, outbound registry/gateway/client, or production callback transport may exist |
| BD-V2-031-003 | Legal, tax, and finance | GST TCS, income-tax TDS, settlement onboarding, fee model, invoice/credit-note responsibility, and statutory evidence retention | No live quote, confirm, settlement, invoice, refund, tax, or statutory deduction/collection behavior may run through ONDC |
| BD-V2-031-004 | Support lead with legal/commercial | IGM, buyer support, escalation, SLA, evidence retention, and helpdesk operating model | No live support, issue, rating, cancellation, return, refund, or dispute workflow may be exposed to ONDC participants |
| BD-V2-031-005 | Owners of V2-003, V2-018/V2-024, V2-038, V2-039, V2-040/V2-056, V2-042, V2-051, and V2-052 | Accepted canonical commerce, tax, support, event, audit, and retention contracts for live ONDC interactions | No ONDC adapter may write or rely on production canonical stores beyond fake sandbox ports |
| BD-V2-031-006 | Founder/product with commercial and SRE/security | Production rollout limit, tenant eligibility, marketplace fairness, operational staffing, and rollback authority | No tenant production enablement flag, pilot expansion, or marketplace exposure may be configured |
| BD-V2-031-007 | SRE/security with legal/privacy | Final production privacy, retention, deletion, export, and restricted-log access policy | No raw production protocol payload retention, export, or compliance dashboard may be enabled |

## Open Questions

- OQ-V2-031-001: Is ONDC in pilot scope? Default answer remains no.
- OQ-V2-031-002: What exact ONDC role and registration model is approved?
- OQ-V2-031-003: Which ONDC domain, protocol version, IGM version, and RSF/NTS version will be certified?
- OQ-V2-031-004: What is Zapna's GST TCS posture?
- OQ-V2-031-005: What is Zapna's income-tax TDS posture?
- OQ-V2-031-006: What settlement onboarding and commercial model is required?
- OQ-V2-031-007: Which payment modes are allowed?
- OQ-V2-031-008: What tenant/store compliance documents are mandatory?
- OQ-V2-031-009: What support and IGM operating model is approved?
- OQ-V2-031-010: What data retention and export policy applies?
- OQ-V2-031-011: How are multi-outlet tenants represented?
- OQ-V2-031-012: What production rollout limit is acceptable?

## Definition of Done

- Required sandbox code and tests can be implemented without external ONDC credentials.
- All production enablement paths are blocked by flags, environment checks, missing readiness gates, and absent production secrets.
- Test evidence proves fake protocol behavior and production fail-closed behavior.
- No shared registry edits are required for this worker output, and this repaired active spec remains disabled-sandbox-only.
