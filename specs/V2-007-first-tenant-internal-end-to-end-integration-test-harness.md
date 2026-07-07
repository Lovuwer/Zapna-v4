spec_id: V2-007
title: V2-007 Resolved Spec: First Tenant Internal End-to-End Integration Test Harness
contract_status: Repaired Contract - Gated by Acceptance Evidence
production_enablement_status: Not Production-Ready; Production Launch Gated by V2-023
source_v2_spec: specs_v2/V2-007-first-tenant-internal-end-to-end-integration-test-harness.md
worker_source: blocked_unblock_work/V2-007
generated_at: 2026-06-13

# V2-007 Resolved Spec: First Tenant Internal End-to-End Integration Test Harness

generated_at: 2026-06-13

## Status

- contract_status: Repaired Contract - Gated by Acceptance Evidence for local, CI, and staging harness use
- production_enablement_status: Not Production-Ready; production launch use remains gated by V2-023

V2-007 is not a production launch approval spec and must not be represented as production-ready. Engineering may implement this local, CI, and staging harness only after the acceptance artifacts in this spec are review-approved. The harness must never use production credentials, real customer data, live customer tenants, or irreversible external side effects. A V2-007 `go` result is internal harness evidence only; it does not override the shared readiness no-go or any V2-023 launch gate.

## Owner

Primary owner: QA/SRE release owner.

Required reviewers for contract acceptance: Storefront API owner, Bridge/integration owner, Reservation/order owner, Payments owner, Catalog/search owner, Notification/realtime owner, Rider/delivery owner, Provisioning owner, Security owner, and Product/operations owner for V2-023 evidence use.

## Summary

V2-007 defines an internal first-tenant E2E harness for local, CI, and staging. The harness seeds one deterministic synthetic tenant and one isolation tenant, runs catalog, checkout, reservation, payment, ERP/order commit, inventory, WebSocket, delivery OTP, idempotency, tenant isolation, rollback rehearsal, and evidence sealing checks, then emits `go`, `no_go`, or `blocked_dependency`.

The unblock adds two explicit contracts:

- `E2E-SEED-001`: deterministic internal tenant seed contract.
- `E2E-FAKE-001`: fake-provider contract pack for unavailable onboarding/provisioning/provider dependencies.

## Problem

The previous V2-007 contract required a fully provisioned tenant but upstream onboarding and provisioning contracts are dependency-gated. Waiting for full production onboarding would block the harness, while using direct database setup or live provider credentials would weaken security and launch controls.

## Goals

- Make the harness implementation-ready for local, CI, and staging.
- Define deterministic synthetic tenant, actor, catalog, inventory, order, delivery, search, and provider-event fixtures.
- Define fake-provider contracts for provisioning, ERP/Bridge, payment, notification OTP, search projection, WebSocket, delivery, and feature flags.
- Preserve V2-007 go/no-go semantics for harness runs.
- Keep production launch approval outside V2-007 and gated by V2-023.
- Abort on production credentials, real customer data, live tenant IDs, or unsafe evidence.

## Non-Goals

- No production customer launch approval.
- No V2-017 Act 6 live activation.
- No production smoke replacement for V2-023.
- No live payment capture, live provider webhook, real customer PII, or real customer tenant data.
- No direct business-data SQL writes except harness-owned run metadata and read-only RLS probes.
- No POSNext offline billing, BYO-ERP, ONDC, wallet, surge, tipping, restricted SKU, cold-chain, multi-outlet, or production app release gate.

## Users and Personas

- QA release runner starts local, CI, or staging runs and reads results.
- SRE reviewer inspects traces, metrics, failure artifacts, and rollback rehearsal.
- Platform engineer uses fixture bindings and contract transcripts to debug failures.
- Security reviewer verifies tenant isolation, idempotency, audit, redaction, and no-credential guarantees.
- V2-023 release owner may consume sealed evidence only through V2-023 gates.

## Assumptions

- V2-004 owns API envelope, idempotency, RLS, generated clients, request IDs, stable errors, and worker tenant context.
- V2-021 owns full provisioning when available and permits `source = internal_e2e`.
- V2-017 owns live launch state and is not required for V2-007 local/CI/staging harness implementation.
- V2-023 owns production launch approval.
- Local and CI use fakes by default.
- Staging may use fakes or owning-spec-approved test-mode providers.
- Live credentials and real customer data are always forbidden.

## Dependencies

### Upstream Contracts

| Spec | Required capability | Accepted modes | Owner approval artifact | Missing behavior |
|---|---|---|---|---|
| V2-001 | CI, artifact retention, migration gate, evidence conventions | real contract only | CI/release owner signs `dependency_acceptance.v1` with artifact retention path | `blocked_dependency` before side effects |
| V2-002 | Bridge/connector catalog/order integration | real contract or `erp_bridge_fake` | Bridge owner approves schema refs and fake version in provider manifest | `blocked_dependency` before side effects |
| V2-003 | Checkout, reservation, order state, inventory reservation | real contract or `commerce_fake` | Reservation/order owner approves request/response fixtures and duplicate semantics | `blocked_dependency` before side effects |
| V2-004 | API envelope, idempotency, RLS, generated clients, stable errors | real foundation only | Storefront API owner approves generated client and error fixture compatibility | `blocked_dependency` before side effects |
| V2-005 | WebSocket order event and backfill contract | real contract or `websocket_fake` | Realtime owner approves `order.status_changed.v1` fixture and denial tests | `blocked_dependency` before side effects |
| V2-006 | Act 0 evidence input | real contract or `act0_internal_equivalent` fixture | Product/operations owner approves synthetic Act 0 evidence ID | `blocked_dependency` before side effects |
| V2-011 | Notification test sink | real test sink or `notification_sink_fake` | Notification owner approves OTP hash-only evidence | `blocked_dependency` before side effects |
| V2-012 | Payment fake or staging test-mode contract | `payment_fake`; staging may use approved test mode | Payments owner approves credential source, endpoint allowlist, rotation, and redaction proof | `blocked_dependency` before side effects |
| V2-013 | Operator action API | real contract or `operator_action_fake` | Operator API owner approves action/audit fixtures | `blocked_dependency` before side effects |
| V2-015 | Delivery OTP API | real contract or `delivery_otp_fake` | Rider/delivery owner approves OTP success, wrong, and replay fixtures | `blocked_dependency` before side effects |
| V2-017 | Production live activation state | read-only launch-state guard only | Product/operations owner confirms no V2-007 path sets `launch_state = live` | `safety_refused` if live path is configured |
| V2-018/V2-024 | Catalog, stock, and search projection | real contract or `catalog_search_fake` | Catalog/search owner approves stock/search fixture hashes and stale projection tests | `blocked_dependency` before side effects |
| V2-021 | Provisioning path with `source = internal_e2e` | real internal provisioning or `provisioning_fake` | Provisioning owner approves write path and no-live-credential evidence | `blocked_dependency` before side effects |
| V2-048/V2-050/V2-051/V2-052 | Flags, versioning, event registry, audit/evidence retention | real contracts; local/CI may use matching fakes | QA/SRE, release, and security owners approve flag, schema version, event, and retention fixtures | `blocked_dependency` before side effects |

Before the first business fixture is created, the harness must build `dependency_acceptance.v1` and persist it in the evidence manifest. Each row records `dependency_id`, `accepted_mode`, `owner`, `schema_id`, `schema_version`, `approval_artifact_uri`, `expires_at`, and `redaction_status`. A missing, expired, or hash-mismatched approval returns exit code `20`, `go_no_go = blocked_dependency`, and leaves `side_effect_started_at = null`.

Staging provider test mode additionally requires `provider_test_mode_approval.v1` with provider owner, credential source, non-production endpoint allowlist, secret rotation or expiration timestamp no more than 14 days out, redaction scanner fixture proof, and rollback owner. Test-mode credentials are never accepted in local or CI.

### Downstream Consumers

- V2-023 may consume sealed V2-007 evidence but still owns production launch approval.
- V2-008, V2-009, V2-016, V2-028, V2-038, V2-057, and V2-059 may add later suites but do not expand this base contract.

## E2E-SEED-001: Deterministic Internal Seed Contract

### Seed Modes

| Mode | Environments | Behavior |
|---|---|---|
| `full_provisioning` | staging | Uses V2-021 provisioning run `source = internal_e2e` when implemented. |
| `contract_seed` | local, ci, staging | Uses `provisioning_fake` with the same evidence, state, idempotency, and redaction behavior. |

The CLI defaults to `contract_seed` for local and CI. Staging support for `contract_seed` is a required implementation capability, but staging execution remains disabled until `e2e.first_tenant.contract_seed_enabled` is explicitly enabled by the rollout gate. Production is refused.

### Seed Preconditions

- `environment` is `local`, `ci`, or `staging`.
- `payment_mode` is `fake`, except staging may use an owning-spec-approved test mode.
- `seed_profile_id = first_tenant_internal_v1`.
- `act0_evidence_id` is a synthetic evidence reference with source `internal_e2e`.
- The seed actor has `internal_e2e.run` and provisioning test capability.
- No live credential, production provider endpoint, real customer phone/email, or real tenant ID is configured.
- `dependency_acceptance.v1` has passed for every required real contract or fake.
- `side_effect_started_at` is null until dependency acceptance and environment safety have both passed.
- Business fixture creation uses only the owning service API or the fake-provider API declared in the provider manifest. Direct SQL writes are allowed only for harness-owned `e2e_*` tables; RLS probes are read-only.

### Tenant A Fixture

| Field | Value |
|---|---|
| fixture_key | `V2-007:first-tenant:<environment>:tenant-a` |
| tenant_slug | `zapna-internal-test` |
| business_name | `Zapna Internal Test Store` |
| owner_phone | `+919999900000` |
| owner_email | `internal-test@zapna.invalid` |
| city | `Perumbavoor` |
| state | `Kerala` |
| country | `IN` |
| timezone | `Asia/Kolkata` |
| currency | `INR` |
| provisioning_status | `trial_ready` or accepted internal equivalent |
| launch_state | `not_live` or `setup_in_progress`, never `live` |
| source | `internal_e2e` |
| analytics_exclusion | required |
| settlement_exclusion | required |

### Tenant B Isolation Fixture

| Field | Value |
|---|---|
| fixture_key | `V2-007:first-tenant:<environment>:tenant-b` |
| tenant_slug | `zapna-internal-isolation-test` |
| business_name | `Zapna Internal Isolation Store` |
| owner_phone | `+919999900001` |
| owner_email | `isolation-test@zapna.invalid` |
| city | `Perumbavoor` |
| state | `Kerala` |
| country | `IN` |
| launch_state | `not_live` or `setup_in_progress`, never `live` |

Tenant B must have distinct tenant ID, ERP reference, Bridge tenant reference, search token, order IDs, idempotency keys, WebSocket channels, worker context, and fixture bindings.

### Actors

| Actor | Fixture key | Required use |
|---|---|---|
| platform runner | `actor:platform:e2e-runner` | Starts/seals runs. |
| tenant A customer | `actor:tenant-a:customer` | Checkout and WS subscribe. |
| tenant A operator | `actor:tenant-a:operator` | Accept, pack, ready. |
| tenant A rider | `actor:tenant-a:rider` | Delivery completion. |
| tenant B customer | `actor:tenant-b:customer` | Denied cross-tenant probes. |
| tenant B operator | `actor:tenant-b:operator` | Denied cross-tenant probes. |

All actors use synthetic identity values under `.invalid` email domains and allowlisted non-routed test phone numbers.

### Catalog and Inventory Fixtures

Tenant A item:

| Field | Value |
|---|---|
| fixture_key | `catalog:tenant-a:TEST-COCONUT-OIL-1L` |
| sku | `TEST-COCONUT-OIL-1L` |
| title | `Internal Test Coconut Oil 1L` |
| uom | `EA` |
| initial_sellable_qty | `20.000` |
| checkout_qty | `1.000` |
| final_sellable_qty | `19.000` |
| reserved_final_qty | `0.000` |
| unit_price_paise | `22000` |
| mrp_paise | `24000` |
| tax_snapshot | named fixture snapshot from accepted catalog/pricing contract or fake; not production tax authority |

Tenant B item:

| Field | Value |
|---|---|
| fixture_key | `catalog:tenant-b:TEST-ISOLATION-RICE-1KG` |
| sku | `TEST-ISOLATION-RICE-1KG` |
| title | `Internal Isolation Rice 1kg` |
| uom | `EA` |
| initial_sellable_qty | `3.000` |
| unit_price_paise | `9900` |
| mrp_paise | `12000` |

### Seed Postconditions

The seed step passes only when evidence shows:

- both tenants exist and are marked `internal_e2e = true`;
- both tenants are excluded from analytics, settlement, real customer messaging, and real provider billing;
- Tenant A can use Bridge, ERP fake/adapter, catalog/search, checkout, payment fake/test mode, notification sink, WebSocket, operator, rider, audit, idempotency, and feature flags;
- Tenant B has enough data to prove cross-tenant denial;
- no tenant is `live`;
- all fixture IDs are stored in `e2e_fixture_binding`.

## E2E-FAKE-001: Fake Provider Contract Pack

Every fake must emit a `provider_contract_manifest.json` entry conforming to `e2e.provider_contract_manifest.v1`. The manifest is the source of truth for accepted fake version, owner approval, schema compatibility, deterministic fixture keys, supported failure injections, redaction proof, and code SHA. A fake without an accepted manifest is unavailable and causes `blocked_dependency` before side effects.

| Fake | Required behavior |
|---|---|
| `provisioning_fake` | Implements V2-021 `source = internal_e2e`; validates synthetic Act 0 equivalent; creates/fetches deterministic tenant environment; marks `trial_ready`; writes sealed redacted evidence; never creates live credentials. |
| `erp_bridge_fake` | Accepts catalog event, creates ERP order reference, writes stock ledger references, registers Bridge tenant config, supports duplicate same-hash no-op and same-ID different-hash rejection. |
| `catalog_search_fake` | Projects catalog documents with tenant token scoping; supports missing projection, stale version, cross-tenant token denial, and duplicate document checks. |
| `commerce_fake` | Implements checkout preview/confirm, reservation TTL, order state transitions, idempotency replay, body-hash mismatch, and recovery after simulated timeout. |
| `payment_fake` | Captures exactly once; emits deterministic provider event IDs; supports duplicate and out-of-order events; rejects hash mismatch; writes ledger and reconciliation references; never stores card, UPI, or provider secrets. |
| `notification_sink_fake` | Receives delivery OTP notification; exposes raw OTP only to harness memory; writes OTP hash, notification ID, sink event ID, and redaction proof. |
| `websocket_fake` | Enforces tenant/object authorization; emits `order.status_changed.v1`; supports token expiry/reconnect; exposes fallback backfill transcript. |
| `operator_action_fake` | Accepts, packs, and marks ready with capability checks and audit. |
| `delivery_otp_fake` | Creates rider assignment, verifies correct OTP once, rejects wrong OTP, rejects replay with new idempotency key, and returns same response for exact idempotent replay. |
| `feature_flag_fake` | Disables and restores new checkout/catalog entry points for Tenant A without hiding committed order, audit, idempotency, payment ledger, provider event ledger, or evidence rows. |
| `audit_retention_fake` | Stores redacted audit/evidence references with V2-052-compatible retention labels for local/CI. |

### Fake Provider Schemas

All fake-provider schemas are JSON and use `schema_version = 1`. Producer is the harness service unless stated otherwise. Consumer is the owning fake or the harness evidence sealer. Privacy classification for every payload is `synthetic_internal`; raw OTP, token, card, UPI, phone, address, provider secret, ERP secret, private key, search master key, and raw webhook body are forbidden.

#### `e2e.fake_request.v1`

Required fields:

| Field | Type | Constraint |
|---|---|---|
| `schema_id` | string | exactly `e2e.fake_request.v1` |
| `run_id` | uuid | existing `e2e_test_run.run_id` |
| `fake_name` | enum | one of the fake names in `E2E-FAKE-001` |
| `operation` | string | stable operation name from the fake manifest |
| `tenant_id` | uuid | server-resolved tenant ID; never trusted from client input |
| `fixture_key` | string | deterministic fixture key in `e2e_fixture_binding` |
| `idempotency_key_hash` | string | lowercase SHA-256 hex; raw key is never stored |
| `payload_hash` | string | lowercase SHA-256 hex of canonical JSON payload |
| `trace_id` | string | trace ID or null only before tracing starts |
| `failure_injection` | string or null | must be declared in manifest |
| `payload_ref` | object | references only; no raw secret or raw OTP |

Internal fake-provider behavior: same `fake_name`, `operation`, `idempotency_key_hash`, and `payload_hash` returns the original response. Same internal fake-provider key with a different `payload_hash` returns `E2E_HASH_MISMATCH` as a non-HTTP harness label mapped away from HTTP replay authority; mutating HTTP replay conflicts remain V2-004 `idempotency.key_reuse` using canonical `request_hash`. Missing manifest, unsupported operation, or unsupported failure injection returns `E2E_DEPENDENCY_MISSING`.

#### `e2e.fake_event.v1`

Required fields:

| Field | Type | Constraint |
|---|---|---|
| `schema_id` | string | exactly `e2e.fake_event.v1` |
| `event_id` | string | deterministic per fake, run, operation, and sequence |
| `event_type` | string | registered in the manifest |
| `producer` | string | fake name or approved test-mode provider |
| `consumer` | string | harness step key or owning service |
| `run_id` | uuid | existing run |
| `tenant_id` | uuid | server-owned tenant mapping |
| `fixture_key` | string | deterministic fixture key |
| `object_ref` | object | redacted IDs only |
| `payload_hash` | string | lowercase SHA-256 hex |
| `idempotency_key_hash` | string | lowercase SHA-256 hex |
| `occurred_at` | timestamp | UTC |
| `trace_id` | string | required after `environment_safety` |
| `redaction_status` | enum | `pending`, `passed`, `failed` |

Duplicate `event_id` plus same `payload_hash` is a no-op and must be counted in `e2e_first_tenant_idempotency_replay_total`. Duplicate `event_id` plus different `payload_hash` is `E2E_HASH_MISMATCH`, a non-HTTP fake-event label mapped away from HTTP replay authority; any mutating HTTP conflict remains V2-004 `idempotency.key_reuse` using canonical `request_hash`, with `no_go` and a required audit denial.

#### `e2e.provider_contract_manifest.v1`

Required fields: `schema_id`, `run_id`, `fake_name`, `fake_version`, `owner`, `schema_refs`, `supported_operations`, `supported_failure_injections`, `deterministic_fixture_keys`, `event_ids`, `approval_artifact_uri`, `redaction_status`, `redaction_proof_artifact_id`, `code_sha`, `sha256`, `created_at`, and `expires_at`.

The manifest fails validation if `expires_at` is in the past, `owner` is absent, `schema_refs` does not include every request/event schema used by the fake, or `redaction_status != passed`.

#### WebSocket Payload Schema: `order.status_changed.v1`

Producer is `websocket_fake` or the approved realtime service. Consumers are the Tenant A synthetic customer probe and the harness evidence sealer. Payload fields are `schema_id`, `event_id`, `run_id`, `tenant_id`, `order_id`, `previous_status`, `new_status`, `sequence`, `occurred_at`, `trace_id`, and `payload_hash`. Tenant B subscription attempts must return `E2E_FORBIDDEN_TENANT_SCOPE` without emitting payload data.

### Event Ownership Matrix

| Event or payload | Producer | Consumer | Schema | Error behavior | Owner | Privacy constraint |
|---|---|---|---|---|---|---|
| Dependency acceptance | Harness dependency preflight | Evidence sealer, run reader | `dependency_acceptance.v1` | missing/expired/hash mismatch returns `E2E_DEPENDENCY_MISSING` | QA/SRE | owner approvals and hashes only |
| Fake provider request | Harness service | Named fake provider | `e2e.fake_request.v1` | unsupported operation/failure injection returns `E2E_DEPENDENCY_MISSING`; fake-provider hash mismatch returns non-HTTP harness label `E2E_HASH_MISMATCH`, while HTTP replay conflict maps to V2-004 `idempotency.key_reuse` via canonical `request_hash` | Fake domain owner | no raw secrets or raw OTP |
| Fake provider event | Named fake provider | Harness step and evidence sealer | `e2e.fake_event.v1` | duplicate same hash no-op; duplicate different hash returns non-HTTP fake-event label `E2E_HASH_MISMATCH`, while HTTP replay conflict maps to V2-004 `idempotency.key_reuse` via canonical `request_hash` | Fake domain owner | redacted IDs and payload hashes only |
| Order status WebSocket | Realtime service or `websocket_fake` | Synthetic customer probe, evidence sealer | `order.status_changed.v1` | cross-tenant subscription returns `E2E_FORBIDDEN_TENANT_SCOPE` | Realtime owner | no customer PII |
| Internal action audit | Internal API middleware | Security reviewer, evidence sealer | `e2e.internal_action.v1` | missing audit for state change is `no_go` | Security owner | hashes and redacted references only |
| Evidence manifest | Evidence sealer | V2-023 launch gate, QA/SRE, security | `evidence.manifest.v1` | redaction failure returns exit `40`; missing required artifact is `no_go` | QA/SRE plus security | synthetic internal evidence only |

#### Canonical Fake Event Example

```json
{
  "schema_id": "e2e.fake_event.v1",
  "event_id": "evt_V2_007_payment_capture_0001",
  "event_type": "payment.captured.fake.v1",
  "producer": "payment_fake",
  "consumer": "checkout_confirm",
  "run_id": "00000000-0000-7007-0000-000000000001",
  "tenant_id": "00000000-0000-7007-0000-00000000000a",
  "fixture_key": "catalog:tenant-a:TEST-COCONUT-OIL-1L",
  "object_ref": { "order_ref": "ord_v2_007_tenant_a_0001" },
  "payload_hash": "sha256:fixture-payment-capture-hash",
  "idempotency_key_hash": "sha256:fixture-idempotency-hash",
  "occurred_at": "2026-06-15T00:00:00Z",
  "trace_id": "trace-v2-007-0001",
  "redaction_status": "passed"
}
```

## User Journeys

1. QA runs `pnpm e2e:first-tenant --env <local|ci|staging> --seed-mode <contract_seed|full_provisioning> --payment-mode <fake|phonepe_test>`.
2. The harness performs environment safety checks and refuses production or live credentials.
3. The harness creates an `e2e_test_run` row and evidence directory.
4. The harness seeds Tenant A and Tenant B through `E2E-SEED-001`.
5. The harness injects Tenant A catalog event through ERP/Bridge fake or accepted connector.
6. The harness verifies Storefront catalog, stock rows, and search projection.
7. The harness runs checkout preview and confirm with payment fake/test mode.
8. The harness verifies reservation, payment ledger, ERP order commit, platform order finalization, and final inventory.
9. The harness verifies WebSocket event delivery and fallback backfill.
10. The harness retrieves OTP from the notification test sink, completes delivery, and runs wrong/replay OTP cases.
11. The harness runs tenant isolation and idempotency negative tests.
12. The harness rehearses safe-disable rollback and restores flags.
13. The harness seals redacted evidence and computes `go`, `no_go`, or `blocked_dependency`.

## Functional Requirements

- FR-001: The harness must be runnable by one non-interactive command in local, CI, and staging.
- FR-002: The harness must refuse `environment = production`.
- FR-003: The harness must refuse live credentials, live provider webhooks, real tenant IDs, and non-allowlisted identity values.
- FR-004: The harness must support `seed-mode = contract_seed` in local, CI, and staging.
- FR-005: The harness may support `seed-mode = full_provisioning` in staging only when V2-021 internal provisioning is implemented.
- FR-006: `contract_seed` must use the deterministic fixtures in `E2E-SEED-001`.
- FR-007: A missing required fake or contract returns exit code `20` and decision `blocked_dependency` before business side effects begin.
- FR-008: No V2-007 seed may set `launch_state = live`.
- FR-009: Every fake-provider request and event must include tenant ID, run ID, fixture key, idempotency key hash, payload hash, and trace ID when available.
- FR-010: Duplicate same-ID same-hash fake events must no-op successfully.
- FR-011: Duplicate same-ID different-hash fake events must fail with stable hash-mismatch error and audit denial.
- FR-012: Checkout confirm must create or reuse platform checkout/order identity before payment capture.
- FR-013: Payment fake capture must occur exactly once per successful checkout.
- FR-014: Final Tenant A fixture inventory must be sellable `19.000`, reserved `0.000`, with no reconciliation mismatch.
- FR-015: WebSocket cross-tenant subscriptions must be denied.
- FR-016: Tenant B API/search/WS/RLS/worker/webhook access to Tenant A data must fail.
- FR-017: OTP evidence may store only OTP hash, notification ID, and sink event ID.
- FR-018: Mutating HTTP idempotency uses V2-004 `idempotency_record` semantics: same opaque `Idempotency-Key` plus same canonical `request_hash` returns the stored response; same key plus a different canonical `request_hash` returns 409 `idempotency.key_reuse`.
- FR-019: Rollback rehearsal must disable new entry points and preserve committed order, audit, idempotency, payment ledger, provider event ledger, and evidence access.
- FR-020: Evidence sealing must fail if raw OTP, token, provider secret, card, UPI, ERP secret, search master key, raw phone, or raw address appears in artifacts.

## Non-Functional Requirements

- Local/CI fake-mode run target: <= 15 minutes excluding first-time dependency downloads.
- Staging fake/test-mode run target: <= 30 minutes excluding provisioning cold start.
- Catalog sync: <= 30 seconds local/CI, <= 60 seconds staging.
- Checkout saga p95 over 10 local fake confirms: < 8 seconds.
- WebSocket event: <= 5 seconds or fallback backfill <= 10 seconds.
- Delivery complete API p95 excluding notification sink: <= 2 seconds.
- No raw secret, token, OTP, card, UPI, ERP credential, raw phone, or raw address in logs, traces, metrics, screenshots, or evidence.

## Domain Invariants

- Contract fakes are not shortcuts. They must implement the same safety, idempotency, duplicate, tenant, and evidence semantics expected from the real contract.
- Search is never checkout authority.
- Tenant ID is part of every business row, event, job payload, evidence record, and idempotency scope.
- V2-007 seed tenants are synthetic, internal, non-live, and excluded from analytics, settlement, real messaging, and real provider billing.
- V2-007 `go` is harness evidence only, not production launch approval.
- Tenant isolation, duplicate payment/order side effect, inventory mismatch, audit gap, raw unsafe evidence, and rollback data loss are non-waivable no-go classes.

## Data Model

### Source of Truth

- `e2e_test_run` is the source of truth for run state, terminal state, decision, exit code, and command hash.
- `e2e_fixture_binding` is the source of truth for fixture-to-business-object references created by service APIs or fakes.
- `e2e_provider_contract_manifest` is the source of truth for accepted fake/test-mode provider contracts for a run.
- `e2e_test_step_result` is the source of truth for per-step assertions and failure classification.
- `e2e_evidence_artifact` is the source of truth for sealed artifact hashes, retention, and redaction state.
- The sealed `evidence.manifest.v1` is the only artifact V2-023 may consume. If DB state and the manifest disagree, V2-023 must treat the run as `no_go` until the evidence sealer rebuilds and revalidates the manifest from the DB.
- Business domain data remains owned by the upstream service or fake that created it. V2-007 stores only synthetic references, hashes, and evidence links.

### DDL Contract

The physical schema may use the platform's migration DSL, but it must enforce the following SQL-equivalent constraints.

```sql
CREATE TABLE e2e_test_run (
  run_id UUID PRIMARY KEY,
  spec_id TEXT NOT NULL CHECK (spec_id = 'V2-007'),
  environment TEXT NOT NULL CHECK (environment IN ('local', 'ci', 'staging')),
  seed_mode TEXT NOT NULL CHECK (seed_mode IN ('contract_seed', 'full_provisioning')),
  payment_mode TEXT NOT NULL CHECK (payment_mode IN ('fake', 'phonepe_test')),
  contract_status TEXT NOT NULL,
  production_enablement_status TEXT NOT NULL,
  lifecycle_state TEXT NOT NULL CHECK (
    lifecycle_state IN (
      'created', 'safety_checked', 'seeded', 'catalog_synced',
      'checkout_confirmed', 'inventory_verified', 'realtime_verified',
      'delivery_verified', 'isolation_verified', 'rollback_rehearsed',
      'evidence_sealed', 'decided', 'aborted'
    )
  ),
  terminal_state TEXT NULL CHECK (
    terminal_state IS NULL OR terminal_state IN (
      'go', 'no_go', 'blocked_dependency', 'safety_refused', 'evidence_failed'
    )
  ),
  go_no_go TEXT NULL CHECK (go_no_go IS NULL OR go_no_go IN ('go', 'no_go', 'blocked_dependency')),
  exit_code INTEGER NULL CHECK (exit_code IS NULL OR exit_code IN (0, 10, 20, 30, 40)),
  decision_reason_code TEXT NULL,
  runner_actor_id TEXT NOT NULL,
  command_hash TEXT NOT NULL,
  git_sha TEXT NOT NULL,
  dependency_acceptance_sha256 TEXT NULL,
  side_effect_started_at TIMESTAMPTZ NULL,
  tenant_a_id UUID NULL,
  tenant_b_id UUID NULL,
  primary_order_id TEXT NULL,
  evidence_manifest_uri TEXT NULL,
  evidence_manifest_sha256 TEXT NULL,
  retention_until TIMESTAMPTZ NOT NULL,
  cleanup_after TIMESTAMPTZ NOT NULL,
  started_at TIMESTAMPTZ NOT NULL,
  completed_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (environment <> 'production'),
  CHECK (seed_mode <> 'full_provisioning' OR environment = 'staging'),
  CHECK (payment_mode <> 'phonepe_test' OR environment = 'staging'),
  CHECK ((terminal_state IS NULL) = (go_no_go IS NULL)),
  CHECK (terminal_state <> 'safety_refused' OR go_no_go = 'no_go'),
  CHECK (terminal_state <> 'evidence_failed' OR go_no_go = 'no_go'),
  CHECK (terminal_state <> 'blocked_dependency' OR go_no_go = 'blocked_dependency'),
  CHECK (terminal_state <> 'go' OR (go_no_go = 'go' AND exit_code = 0)),
  CHECK (terminal_state <> 'no_go' OR (go_no_go = 'no_go' AND exit_code = 10)),
  CHECK (terminal_state <> 'blocked_dependency' OR exit_code = 20),
  CHECK (terminal_state <> 'safety_refused' OR exit_code = 30),
  CHECK (terminal_state <> 'evidence_failed' OR exit_code = 40)
);

CREATE UNIQUE INDEX e2e_test_run_command_hash_uq ON e2e_test_run(run_id, command_hash);
CREATE INDEX e2e_test_run_env_started_idx ON e2e_test_run(environment, started_at DESC);
CREATE INDEX e2e_test_run_terminal_idx ON e2e_test_run(terminal_state, completed_at DESC);

CREATE TABLE e2e_fixture_binding (
  id UUID PRIMARY KEY,
  run_id UUID NOT NULL REFERENCES e2e_test_run(run_id) ON DELETE RESTRICT,
  tenant_id UUID NULL,
  fixture_key TEXT NOT NULL,
  fixture_type TEXT NOT NULL CHECK (
    fixture_type IN ('tenant', 'actor', 'catalog_item', 'order', 'payment', 'delivery', 'search_doc', 'flag', 'audit')
  ),
  external_ref JSONB NOT NULL,
  created_via TEXT NOT NULL CHECK (created_via IN ('service_api', 'fake_provider_api')),
  cleanup_policy TEXT NOT NULL CHECK (cleanup_policy IN ('retain_for_evidence', 'delete_temp_only', 'expire_by_ttl')),
  retention_until TIMESTAMPTZ NOT NULL,
  expires_at TIMESTAMPTZ NULL,
  redaction_status TEXT NOT NULL CHECK (redaction_status IN ('pending', 'passed', 'failed')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (created_via <> 'direct_sql'),
  CHECK (cleanup_policy <> 'expire_by_ttl' OR expires_at IS NOT NULL)
);

CREATE UNIQUE INDEX e2e_fixture_binding_run_fixture_uq ON e2e_fixture_binding(run_id, fixture_key);
CREATE INDEX e2e_fixture_binding_tenant_idx ON e2e_fixture_binding(tenant_id, fixture_type);
CREATE INDEX e2e_fixture_binding_cleanup_idx ON e2e_fixture_binding(cleanup_policy, expires_at);

CREATE TABLE e2e_provider_contract_manifest (
  id UUID PRIMARY KEY,
  run_id UUID NOT NULL REFERENCES e2e_test_run(run_id) ON DELETE RESTRICT,
  fake_name TEXT NOT NULL,
  fake_version TEXT NOT NULL,
  owner TEXT NOT NULL,
  schema_refs JSONB NOT NULL,
  supported_operations JSONB NOT NULL,
  failure_injections JSONB NOT NULL,
  fixture_keys JSONB NOT NULL,
  event_ids JSONB NOT NULL,
  approval_artifact_uri TEXT NOT NULL,
  redaction_status TEXT NOT NULL CHECK (redaction_status IN ('passed', 'failed')),
  redaction_proof_artifact_id UUID NULL,
  sha256 TEXT NOT NULL,
  code_sha TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at TIMESTAMPTZ NOT NULL,
  CHECK (length(sha256) >= 64),
  CHECK (redaction_status = 'passed')
);

CREATE UNIQUE INDEX e2e_provider_contract_manifest_run_fake_uq
  ON e2e_provider_contract_manifest(run_id, fake_name, fake_version);
CREATE INDEX e2e_provider_contract_manifest_expiry_idx ON e2e_provider_contract_manifest(expires_at);

CREATE TABLE e2e_test_step_result (
  id UUID PRIMARY KEY,
  run_id UUID NOT NULL REFERENCES e2e_test_run(run_id) ON DELETE RESTRICT,
  step_key TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('pending', 'running', 'passed', 'failed', 'blocked_dependency', 'safety_refused')),
  assertion_count INTEGER NOT NULL DEFAULT 0 CHECK (assertion_count >= 0),
  failed_assertion_count INTEGER NOT NULL DEFAULT 0 CHECK (failed_assertion_count >= 0),
  failure_code TEXT NULL,
  blocked_dependency_code TEXT NULL,
  timeout_seconds INTEGER NOT NULL CHECK (timeout_seconds > 0),
  retry_count INTEGER NOT NULL DEFAULT 0 CHECK (retry_count >= 0),
  trace_id TEXT NULL,
  evidence_artifact_ids JSONB NOT NULL,
  started_at TIMESTAMPTZ NOT NULL,
  completed_at TIMESTAMPTZ NULL,
  CHECK (failed_assertion_count <= assertion_count),
  CHECK (status <> 'blocked_dependency' OR blocked_dependency_code IS NOT NULL)
);

CREATE UNIQUE INDEX e2e_test_step_result_run_step_uq ON e2e_test_step_result(run_id, step_key);
CREATE INDEX e2e_test_step_result_status_idx ON e2e_test_step_result(status, completed_at DESC);

CREATE TABLE e2e_evidence_artifact (
  artifact_id UUID PRIMARY KEY,
  run_id UUID NOT NULL REFERENCES e2e_test_run(run_id) ON DELETE RESTRICT,
  artifact_type TEXT NOT NULL CHECK (
    artifact_type IN ('command_output', 'api_transcript', 'event_transcript', 'sql_rls_proof', 'metric_window', 'trace_ref', 'failure_injection', 'rollback_report', 'redaction_report', 'manifest', 'screenshot')
  ),
  uri TEXT NOT NULL,
  content_sha256 TEXT NOT NULL,
  redaction_status TEXT NOT NULL CHECK (redaction_status IN ('pending', 'passed', 'failed')),
  binary_scanned BOOLEAN NOT NULL DEFAULT false,
  contains_screenshot BOOLEAN NOT NULL DEFAULT false,
  retention_until TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (length(content_sha256) >= 64),
  CHECK (contains_screenshot = false OR binary_scanned = true)
);

CREATE UNIQUE INDEX e2e_evidence_artifact_run_uri_uq ON e2e_evidence_artifact(run_id, uri);
CREATE INDEX e2e_evidence_artifact_retention_idx ON e2e_evidence_artifact(retention_until);

CREATE TABLE e2e_run_lock (
  run_id UUID PRIMARY KEY REFERENCES e2e_test_run(run_id) ON DELETE RESTRICT,
  lock_owner TEXT NOT NULL,
  lease_expires_at TIMESTAMPTZ NOT NULL,
  acquired_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
```

### Retention and Cleanup

- Local and CI sealed evidence is retained for 30 days. Staging sealed evidence is retained for 90 days. A V2-052 retention policy may extend these periods but may not shorten them for V2-023-consumable evidence.
- `retain_for_evidence` fixtures remain until `retention_until`; cleanup may only call owning service cleanup APIs or fake-provider cleanup APIs.
- `delete_temp_only` fixtures are deleted at run end after evidence sealing, then verified absent from provider/fake state.
- `expire_by_ttl` fixtures are cleaned by a daily `e2e_fixture_cleanup` job after `expires_at`.
- Cleanup failures create `E2E_CLEANUP_FAILED`, keep the run `no_go`, and leave evidence available for support triage.
- No cleanup job may directly delete business-domain rows outside harness-owned `e2e_*` tables.

## API and CLI Contract

### CLI

The CLI writes one redacted JSON object to stdout conforming to `e2e.cli_result.v1`. Human-readable progress may go to stderr, but stderr must pass the redaction scanner before evidence sealing.

| Command | Required request fields | Behavior |
|---|---|---|
| `pnpm e2e:first-tenant --env <local|ci|staging> --seed-mode <contract_seed|full_provisioning> --payment-mode <fake|phonepe_test>` | `environment`, `seed_mode`, `payment_mode`, optional `run_id` | Runs the full harness. |
| `pnpm e2e:first-tenant --step <step_key> --run-id <run_id>` | `run_id`, `step_key` | Runs one step only when fixture bindings exist and prior required steps passed. |
| `pnpm e2e:first-tenant --seal-evidence <run_id>` | `run_id` | Rebuilds redacted manifest and decision from stored results. |

Exit codes:

- `0`: `go`.
- `10`: `no_go`.
- `20`: `blocked_dependency`.
- `30`: `safety_refused`, represented as `go_no_go = no_go`.
- `40`: `evidence_failed`, represented as `go_no_go = no_go`.

#### `e2e.cli_result.v1`

Required fields: `schema_id`, `schema_version`, `spec_id`, `run_id`, `command`, `environment`, `seed_mode`, `payment_mode`, `lifecycle_state`, `terminal_state`, `go_no_go`, `exit_code`, `decision_reason_code`, `evidence_manifest_uri`, `evidence_manifest_sha256`, `step_results`, `started_at`, `completed_at`, and `error`.

`step_results[]` entries contain `step_key`, `status`, `assertion_count`, `failed_assertion_count`, `failure_code`, `blocked_dependency_code`, `trace_id`, and `evidence_artifact_ids`. `error` is null on `go`; otherwise it conforms to `e2e.error.v1`.

Example:

```json
{
  "schema_id": "e2e.cli_result.v1",
  "schema_version": 1,
  "spec_id": "V2-007",
  "run_id": "00000000-0000-7007-0000-000000000001",
  "command": "full_run",
  "environment": "ci",
  "seed_mode": "contract_seed",
  "payment_mode": "fake",
  "lifecycle_state": "decided",
  "terminal_state": "go",
  "go_no_go": "go",
  "exit_code": 0,
  "decision_reason_code": "ALL_MANDATORY_STEPS_PASSED",
  "evidence_manifest_uri": "evidence/V2-007/00000000-0000-7007-0000-000000000001/manifest.json",
  "evidence_manifest_sha256": "sha256:fixture-manifest-hash",
  "step_results": [],
  "started_at": "2026-06-15T00:00:00Z",
  "completed_at": "2026-06-15T00:12:00Z",
  "error": null
}
```

### Internal API

All routes are internal-only, unavailable on public edges, and require service identity plus the listed capability. Every state-changing route requires `Idempotency-Key`, writes `e2e.internal_action.v1` audit, and uses the V2-004 envelope. Raw secrets, raw OTP, raw phone, and raw address are forbidden in request, response, error, and audit payloads.

| Method | Path | Capability | Request schema | Response schema | Error behavior |
|---|---|---|---|---|---|
| POST | `/v1/internal/e2e/first-tenant/runs` | `internal_e2e.run` | `e2e.start_run_request.v1` | `e2e.run_response.v1` | `400`, `403`, `409`, `422`, `424`, `429` |
| POST | `/v1/internal/e2e/first-tenant/runs/{run_id}/seed` | `internal_e2e.run` | `e2e.seed_request.v1` | `e2e.run_response.v1` | `403`, `404`, `409`, `422`, `424`, `429` |
| POST | `/v1/internal/e2e/first-tenant/runs/{run_id}/steps/{step_key}` | `internal_e2e.run` | `e2e.step_request.v1` | `e2e.step_response.v1` | `403`, `404`, `409`, `422`, `424`, `429` |
| GET | `/v1/internal/e2e/first-tenant/runs/{run_id}` | `internal_e2e.read` | none | `e2e.run_response.v1` | `403`, `404`, `429` |
| POST | `/v1/internal/e2e/first-tenant/runs/{run_id}/rollback-rehearsal` | `internal_e2e.rollback_rehearse` | `e2e.rollback_request.v1` | `e2e.step_response.v1` | `403`, `404`, `409`, `422`, `429` |
| POST | `/v1/internal/e2e/first-tenant/runs/{run_id}/seal` | `internal_e2e.seal_evidence` | `e2e.seal_request.v1` | `e2e.run_response.v1` | `403`, `404`, `409`, `422`, `429`, `500` |

#### Request Schemas

- `e2e.start_run_request.v1`: `schema_id`, `environment`, `seed_mode`, `payment_mode`, optional `run_id`, `runner_actor_id`, `git_sha`, `command_hash`, `dependency_acceptance_sha256`, and `requested_at`.
- `e2e.seed_request.v1`: `schema_id`, `run_id`, `seed_profile_id = first_tenant_internal_v1`, `dependency_acceptance_sha256`, `trace_id`, and `requested_at`.
- `e2e.step_request.v1`: `schema_id`, `run_id`, `step_key`, `fixture_binding_version`, `trace_id`, optional `failure_injection`, and `requested_at`.
- `e2e.rollback_request.v1`: `schema_id`, `run_id`, `flag_snapshot_sha256`, `reason`, `trace_id`, and `requested_at`.
- `e2e.seal_request.v1`: `schema_id`, `run_id`, `artifact_root_uri`, `redaction_rule_set_version`, `trace_id`, and `requested_at`.

#### Response and Error Schemas

`e2e.run_response.v1` returns `schema_id`, `run_id`, `lifecycle_state`, `terminal_state`, `go_no_go`, `exit_code`, `decision_reason_code`, `tenant_a_id`, `tenant_b_id`, `primary_order_id`, `evidence_manifest_uri`, `evidence_manifest_sha256`, `step_summary`, and `redaction_status`.

`e2e.step_response.v1` returns `schema_id`, `run_id`, `step_key`, `status`, `assertion_count`, `failed_assertion_count`, `failure_code`, `blocked_dependency_code`, `trace_id`, `evidence_artifact_ids`, `started_at`, and `completed_at`.

`e2e.error.v1` returns `schema_id`, `code`, `message`, `retryable`, `safe_to_show`, `run_id`, `step_key`, `trace_id`, and `redacted_details`. Stable codes are `E2E_INVALID_REQUEST`, `E2E_FORBIDDEN`, `E2E_RUN_CONFLICT`, `E2E_INVALID_STATE`, `E2E_DEPENDENCY_MISSING`, `E2E_SAFETY_REFUSED`, `E2E_HASH_MISMATCH` for non-HTTP harness/fake-provider payload-hash mismatches only, `E2E_REDACTION_FAILED`, `E2E_RATE_LIMITED`, and `E2E_INTERNAL`; mutating HTTP replay conflicts use V2-004 `idempotency.key_reuse` with canonical `request_hash`.

## State Machines

Run state:

`created -> safety_checked -> seeded -> catalog_synced -> checkout_confirmed -> inventory_verified -> realtime_verified -> delivery_verified -> isolation_verified -> rollback_rehearsed -> evidence_sealed -> decided`

Terminal states:

- `go`
- `no_go`
- `blocked_dependency`
- `safety_refused`
- `evidence_failed`

Step statuses:

- `pending`
- `running`
- `passed`
- `failed`
- `blocked_dependency`
- `safety_refused`

### Decision Semantics Truth Table

This table is authoritative across CLI output, API response, DB rows, evidence manifest, and terminal states.

| Condition | DB `terminal_state` | DB `go_no_go` | CLI exit | Evidence state | Retry behavior |
|---|---|---|---|---|---|
| All mandatory step keys pass, evidence sealed, no non-waivable failure | `go` | `go` | `0` | sealed `evidence.manifest.v1` with `decision = go` | Same run ID replays original result; new validation uses new run ID |
| Any non-waivable failure after side effects, including tenant leak, duplicate side effect, inventory mismatch, audit gap, rollback data loss, wrong OTP accepted | `no_go` | `no_go` | `10` | sealed manifest with failed step artifacts | Same run ID replays original result unless an explicit recovery run is started with a new run ID |
| Required dependency, fake, approval, schema, or test credential is absent before side effects | `blocked_dependency` | `blocked_dependency` | `20` | minimal sealed dependency report; `side_effect_started_at = null` | Same run ID may be resumed after dependency acceptance changes if command hash is unchanged |
| Production environment, live credential, real customer data, live tenant ID, or non-allowlisted identity is detected before side effects | `safety_refused` | `no_go` | `30` | minimal sealed safety report; no business fixtures | Retry requires corrected configuration; same unsafe command replays refusal |
| Redaction or manifest sealing fails | `evidence_failed` | `no_go` | `40` | manifest is not consumable; redaction failure artifact only contains scanner metadata and hashes | Must fix artifact leak and rerun sealer; V2-023 cannot consume |
| Runner crashes before terminal state | null | null | process failure | partial artifacts retained and marked `pending` | Recovery job resumes from last passed step or marks `no_go` if side-effect reconciliation cannot prove safety |

## Mandatory Step Keys

1. `environment_safety`
2. `seed_contracts`
3. `seed_tenant_a`
4. `seed_tenant_b`
5. `catalog_sync`
6. `catalog_idempotency`
7. `checkout_confirm`
8. `checkout_idempotency`
9. `inventory_verification`
10. `websocket_order_event`
11. `delivery_otp_success`
12. `delivery_otp_negative`
13. `tenant_isolation_api_search_ws`
14. `tenant_isolation_rls_worker_webhook`
15. `rollback_rehearsal`
16. `evidence_seal`
17. `decision`

## Background Jobs and Async Work

| Job | Trigger | Required behavior |
|---|---|---|
| `e2e_first_tenant_runner` | CLI/internal API | Executes steps, resumes from persisted state, records fixture bindings. |
| `e2e_seed_contract_runner` | seed step | Uses full V2-021 internal provisioning or `provisioning_fake`; refuses live activation. |
| `e2e_catalog_waiter` | catalog event | Waits for Storefront/search evidence and duplicate behavior. |
| `e2e_checkout_waiter` | checkout confirm | Waits for payment/order/ERP/reconciliation evidence. |
| `e2e_ws_probe` | operator action | Captures WebSocket and fallback evidence. |
| `e2e_otp_probe` | delivery assignment | Reads test sink in memory, records only hashes/references. |
| `e2e_isolation_probe` | Tenant B seeded | Runs API, search, WS, RLS, webhook, and worker probes. |
| `e2e_rollback_rehearsal` | post-delivery | Disables new entry points, verifies retained state, restores flags. |
| `e2e_evidence_sealer` | end of run | Redacts, hashes, writes manifest, computes decision. |

Retries use bounded backoff: 1s, 2s, 5s, 10s, then fixed 10s until step timeout.

### Duplicate Run and Crash Recovery

- Run start acquires `e2e_run_lock` using `run_id` and `command_hash`.
- Same `run_id` plus same `command_hash` while a lease is active returns `E2E_RUN_CONFLICT` without changing state.
- Same `run_id` plus same `command_hash` after a terminal state returns the original `e2e.cli_result.v1` and original exit code.
- Same `run_id` plus a different `command_hash` returns `E2E_RUN_CONFLICT`, `terminal_state = no_go`, and exit code `10`.
- Expired leases may be taken by the recovery job only after reading `e2e_test_step_result` and `e2e_fixture_binding`.
- A crash before `side_effect_started_at` may resume from `created` or `safety_checked`.
- A crash after side effects must reconcile fixture bindings, fake events, idempotency records, audit rows, and evidence artifact hashes before running the next step.
- Partial seed is recoverable only if the seed rerun proves same fixture keys, same tenant IDs, same payload hashes, and no `launch_state = live`. Otherwise the run is `no_go`.
- Parallel CI runs must use distinct run IDs. Fixture keys include environment and run ID in all idempotency scopes even when display fixture names are deterministic.

### Rollback Rehearsal Recovery

`e2e_rollback_rehearsal` must snapshot all affected flags before disabling entry points. Flag updates use compare-and-swap against the snapshot version. The run writes `rollback_restore_pending = true` before the first flag change and clears it only after the original values are restored and verified.

If the runner crashes or times out while `rollback_restore_pending = true`, the recovery job must:

1. Acquire `e2e_run_lock`.
2. Read the flag snapshot and current flag versions.
3. Restore original values with compare-and-swap or record `E2E_ROLLBACK_RESTORE_CONFLICT`.
4. Verify committed order, audit, idempotency, payment ledger, provider event ledger, and evidence rows remain readable.
5. Seal a rollback report artifact.

Failure to restore within 5 minutes is `terminal_state = no_go`, exit code `10`, alert `V2-007 rollback restore failed`, and requires QA/SRE escalation.

## Permissions Matrix

| Action | Allowed actor | Denied actors | Required controls |
|---|---|---|---|
| Start run | Internal CI/SRE actor with `internal_e2e.run` | Customer, operator, rider, support without capability | Non-production guard, live credential guard. |
| Seed tenants | Harness service with internal seed capability | Tenant owner, ordinary admin | Synthetic allowlist, V2-021 or fake contract evidence. |
| Run fake provider step | Harness service | Human direct provider actor | Manifest, idempotency, redacted transcript. |
| Run checkout | Synthetic Tenant A customer | Tenant B actors, support | Idempotency, fake/test payment only. |
| Run operator action | Synthetic Tenant A operator | Customer, rider, Tenant B operator | Capability and audit. |
| Run rider delivery | Synthetic Tenant A rider | Customer, operator, Tenant B rider | Assignment token, OTP anti-replay. |
| RLS probe | Harness read-only DB role | App runtime writers | Read-only tenant context, no bypass. |
| Rollback rehearsal | SRE/release actor | Tenant users | Reason, audit, restore plan. |
| Read evidence | QA/SRE/security capability | Tenant users | Redacted artifacts only. |
| Seal evidence | Harness service | Human direct file edits | Redaction must pass. |

### Capability Issuance, Audit, and Network Boundary

- Internal APIs are exposed only on the internal service mesh or CI private network. They must not be routed through public API gateways, customer apps, merchant apps, or support UI backends.
- Capabilities are issued only to CI service identity, QA/SRE release identity, harness service identity, and security review identity. Tokens expire in 60 minutes or less and are revoked automatically at job completion.
- Over-privileged identities are denied. A token with support, tenant admin, customer, operator, rider, or ordinary platform-admin capability but without the exact `internal_e2e.*` capability returns `E2E_FORBIDDEN`.
- Rate limits: max 2 active local runs per developer identity, max 4 active CI runs per branch, max 1 active staging run per environment, and max 10 read-summary requests per minute per identity.
- Every state-changing request writes `e2e.internal_action.v1` audit with `actor_id`, `capability`, `route`, `run_id`, `step_key`, `idempotency_key_hash`, `request_hash`, `decision`, `trace_id`, and `created_at`.
- Audit payloads store only hashes, IDs, and redacted references. Raw request bodies are forbidden.

## Security and Privacy

- `production` environment is refused.
- Live payment, provider, ERP, search, notification, and webhook credentials are refused.
- `.invalid` emails and allowlisted synthetic phone numbers are the only identity values permitted.
- Raw OTP may exist only in notification fake/test sink and harness memory.
- Evidence must not contain raw OTP, raw phone, raw address, token, card, UPI, provider secret, ERP secret, private key, search master key, or raw webhook body.
- Provider fakes resolve tenant from server-owned mappings, not request-supplied tenant IDs.
- Direct SQL probes are read-only and must prove RLS rather than bypass it.
- Tenant context must be cleared between Tenant A and Tenant B probes.

### Redaction Scanner Contract

`e2e.redaction_rules.v1` is the source of truth for evidence safety. The evidence sealer must run it against every artifact before writing or uploading `evidence.manifest.v1`.

Required detector classes:

- raw OTP and OTP-like six-digit values when associated with delivery, notification, or auth context;
- raw phone, raw address, and real email domains outside `.invalid`;
- payment card, UPI, provider payment token, provider secret, ERP secret, private key, webhook secret, bearer token, cookie, and search master key patterns;
- raw webhook bodies and unredacted provider request/response bodies;
- binary and screenshot OCR text containing any forbidden value.

Artifact coverage is mandatory for command output, stderr, API transcripts, fake-provider request/event transcripts, WebSocket transcripts, SQL/RLS proofs, metric exports, trace exports, screenshots if any, manifest attachments, rollback reports, and failure-injection reports.

If any detector fires, the sealer must stop, write only `redaction_failure_summary.json` with artifact ID, detector class, hash, and byte/line offset, set `terminal_state = evidence_failed`, set `go_no_go = no_go`, and return exit code `40`. The unsafe artifact must not be uploaded or exposed through the read API.

## Failure Modes

| Failure | Decision |
|---|---|
| Missing required fake, approval, schema, or seed path before side effects | `blocked_dependency`, exit `20`, no business side effects |
| Production environment, live credential, real customer data, live tenant ID, or non-allowlisted identity detected before side effects | `safety_refused`, `go_no_go = no_go`, exit `30` |
| Tenant seed partial failure after side effects | `no_go` unless idempotent retry proves the exact required seed state |
| Catalog duplicate creates duplicate listing/search doc | `no_go` |
| Same event ID different payload hash is accepted | `no_go` |
| Payment captured twice | `no_go` |
| Payment captured without platform order identity | `no_go` |
| Inventory final quantity differs from `19.000` sellable and `0.000` reserved | `no_go` |
| Tenant cross-read, search cross-hit, accepted spoof, or cross-tenant WS event | `no_go` |
| Correct OTP replay with new key succeeds | `no_go` |
| Rollback hides committed order, audit, idempotency, ledger, or evidence | `no_go` |
| Evidence contains unsafe raw data | `evidence_failed`, `go_no_go = no_go`, exit `40` |
| Redaction failure artifact cannot be safely written | `no_go`, exit `10`, QA/SRE escalation |
| Rollback flag restore fails after crash recovery | `no_go`, exit `10`, QA/SRE escalation |

## Edge Cases

- Harness crash after seed and resume from fixture bindings.
- Duplicate harness run with same run ID.
- Catalog event arrives before fake search index is ready.
- Payment fake event arrives before order finalization and is reconciled idempotently.
- Worker tenant context switches from Tenant A to Tenant B and back.
- WebSocket token expires during wait.
- Rollback flag flips between checkout preview and confirm.
- Evidence seal runs after a failed test and still preserves redacted artifacts.

## UI/UX Requirements

No customer, operator, rider, or launch UI is owned by V2-007. Internal dashboard implementation is optional. If present, it must show run state, step state, decision, evidence URI, failed assertion code, fake-provider manifest versions, and rollback result. It must not show raw OTP, raw phone, payment secret, ERP secret, provider token, or tenant credential.

## Observability

Required logs: `run_id`, `step_key`, `environment`, `seed_mode`, `payment_mode`, `tenant_id`, `fixture_key`, `fake_name`, `idempotency_key_hash`, `payload_hash`, `trace_id`, `assertion`, `result`, `error_code`, and `duration_ms`.

### Metrics

| Metric | Type | Required dimensions | Cardinality controls |
|---|---|---|---|
| `e2e_first_tenant_run_total` | counter | `environment`, `seed_mode`, `payment_mode`, `terminal_state`, `go_no_go` | no `run_id` label |
| `e2e_first_tenant_step_duration_seconds` | histogram | `environment`, `step_key`, `status` | `step_key` enum only |
| `e2e_first_tenant_assertion_total` | counter | `environment`, `step_key`, `status`, `failure_code` | `failure_code` stable enum |
| `e2e_first_tenant_catalog_sync_seconds` | histogram | `environment`, `status` | no SKU label |
| `e2e_first_tenant_checkout_saga_seconds` | histogram | `environment`, `payment_mode`, `status` | no order ID label |
| `e2e_first_tenant_ws_event_seconds` | histogram | `environment`, `status`, `path` | `path` is `ws` or `backfill` |
| `e2e_first_tenant_idempotency_replay_total` | counter | `environment`, `fake_name`, `operation`, `status` | `operation` manifest enum |
| `e2e_first_tenant_isolation_failure_total` | counter | `environment`, `probe_type`, `status` | `probe_type` enum |
| `e2e_first_tenant_rollback_rehearsal_total` | counter | `environment`, `status`, `restore_status` | no flag key label |
| `e2e_first_tenant_evidence_redaction_failure_total` | counter | `environment`, `artifact_type`, `detector_class` | detector class enum only |
| `e2e_first_tenant_fake_contract_missing_total` | counter | `environment`, `fake_name`, `dependency_id` | dependency ID from acceptance matrix |

`run_id` must not be a metric time-series label. It is available as a trace attribute, log field, and exemplar link only. Metrics containing unknown labels, raw tenant IDs, raw order IDs, phone, address, token, or provider identifiers are invalid and must fail evidence sealing.

### Dashboards and Alerts

| Dashboard | Owner | Contents |
|---|---|---|
| `V2-007 First Tenant E2E Health` | QA/SRE | run decisions, step latency, flaky step count, dependency-missing count |
| `V2-007 Evidence Safety` | Security | redaction failures, artifact coverage, unsafe detector classes, manifest sealing state |
| `V2-007 Rollback and Cleanup` | QA/SRE | rollback restore status, cleanup backlog, expired fixtures, retention deletes |
| `V2-007 Staging Provider Test Mode` | Payments/SRE | test-mode approvals, credential expiration, provider endpoint allowlist status |

Alerts route to QA/SRE on-call and the named domain owner from the dependency matrix.

| Alert | Threshold | Severity | Owner |
|---|---|---|---|
| `V2-007 blocked dependency before CI required gate` | any required CI run exits `20` for 2 consecutive runs | P2 | QA/SRE plus dependency owner |
| `V2-007 evidence redaction failed` | any exit `40` | P1 | Security plus QA/SRE |
| `V2-007 rollback restore failed` | restore pending longer than 5 minutes or `E2E_ROLLBACK_RESTORE_CONFLICT` | P1 | QA/SRE plus release owner |
| `V2-007 tenant isolation failure` | any isolation failure | P1 | Security plus Storefront API owner |
| `V2-007 staging provider credential expiring` | credential expires within 48 hours | P2 | Provider owner plus SRE |
| `V2-007 CI required gate flaking` | 2 `no_go` runs for infrastructure-only reason in 24 hours | P2 | QA/SRE |

### Trace Retention and Correlation

Required traces: `e2e.run`, `e2e.seed_contracts`, `e2e.catalog_sync`, `e2e.checkout_confirm`, `e2e.inventory_verify`, `e2e.websocket_probe`, `e2e.delivery_otp`, `e2e.tenant_isolation`, `e2e.rollback_rehearsal`, and `e2e.evidence_seal`.

Every trace has `run_id`, `step_key`, `environment`, `trace_id`, and `evidence_artifact_id` attributes. Traces are sampled at 100 percent for local/CI/staging harness runs, retained for 14 days in tracing storage, and referenced by hash in `evidence.manifest.v1` for the evidence retention period.

### Analytics Exclusion Verification

Synthetic tenants and fixture objects must be excluded from product analytics, settlement, real messaging, and provider billing pipelines. The `analytics_exclusion_verification` assertion runs before `decision` and must prove:

- product analytics event exports contain zero rows for Tenant A and Tenant B fixture IDs;
- settlement and provider billing exports contain zero rows for V2-007 payment/order references;
- real messaging providers contain zero deliveries for V2-007 phones/emails;
- only harness metrics, traces, logs, and evidence artifacts include the run ID.

Any positive count outside harness telemetry is `no_go` and must name the leaking pipeline in the failed assertion artifact.

## Evidence Artifacts

Every run writes `evidence/V2-007/<run_id>/manifest.json` or an equivalent object-storage path conforming to `evidence.manifest.v1`. The manifest is immutable once sealed; corrections require a new manifest version with a new hash and audit reason.

Required fields:

| Field | Type | Constraint |
|---|---|---|
| `schema_id` | string | exactly `evidence.manifest.v1` |
| `schema_version` | integer | `1` |
| `spec_id` | string | `V2-007` |
| `run_id` | uuid | matches `e2e_test_run.run_id` |
| `environment` | enum | `local`, `ci`, `staging` |
| `seed_mode` | enum | `contract_seed`, `full_provisioning` |
| `payment_mode` | enum | `fake`, `phonepe_test` |
| `dependency_acceptance` | object | `dependency_acceptance.v1` hash and artifact URI |
| `provider_contract_manifests` | array | one `e2e.provider_contract_manifest.v1` reference per fake/test provider |
| `fixture_bindings` | array | fixture keys and redacted external refs only |
| `artifacts` | array | artifact ID, type, URI, hash, redaction status, retention date |
| `api_transcript_refs` | array | request IDs and idempotency key hashes only |
| `event_transcript_refs` | array | event IDs and payload hashes only |
| `sql_rls_proof_refs` | array | aggregate counts only |
| `metric_window` | object | start/end timestamps and metric query hashes |
| `trace_refs` | array | trace IDs and trace hash references |
| `failure_injection_results` | array | failure injection name, expected code, observed code |
| `rollback_report` | object | snapshot hash, restore status, verification assertions |
| `redaction_scan_result` | object | rule version, scanned artifact count, detector failures |
| `decision` | object | `terminal_state`, `go_no_go`, `exit_code`, `decision_reason_code` |
| `reviewer_fields` | object | QA/SRE/security reviewer IDs and timestamps when reviewed |
| `retention_until` | timestamp | matches DB retention |
| `privacy_classification` | string | `synthetic_internal` |

The manifest must include command output, API transcript, event transcript, SQL/RLS proof, metric window, trace IDs, failure-injection results, rollback report, redaction scan result, decision, and reviewer fields. It must not include raw OTP, raw phone, raw address, raw request bodies, tokens, secrets, card, UPI, provider credential, ERP credential, private key, search master key, or raw webhook body.

## Testing Plan

All validation commands must fail on schema mismatch, unexpected payload fields, missing redaction proof, missing owner approval, wrong exit code, or unsafe artifact content. The minimum command set is:

- `pnpm test:e2e-v2-007:unit`
- `pnpm test:e2e-v2-007:contracts`
- `pnpm test:e2e-v2-007:migrations`
- `pnpm test:e2e-v2-007:permissions`
- `pnpm test:e2e-v2-007:failure-injection`
- `pnpm e2e:first-tenant --env ci --seed-mode contract_seed --payment-mode fake`

### Unit Tests

- Seed fixture generator rejects non-allowlisted phones, real email domains, raw addresses, live tenant IDs, and production endpoints.
- Fake-provider manifest schema validates all required fields, owner approvals, expiry, schema refs, failure injections, and redaction proof.
- Idempotency key builder scopes by run, tenant, step, operation, and action.
- Go/no-go evaluator maps `safety_refused` to `go_no_go = no_go`, exit `30`, and maps `evidence_failed` to `go_no_go = no_go`, exit `40`.
- Evidence redactor rejects every forbidden detector class and writes only redaction metadata.
- Metrics validator rejects high-cardinality labels, including `run_id` as a time-series label.

### Schema Contract Tests

- Every internal API route has request, response, and `e2e.error.v1` fixtures with stable status codes.
- `e2e.cli_result.v1` validates `go`, `no_go`, `blocked_dependency`, `safety_refused`, and `evidence_failed` examples.
- `e2e.fake_request.v1`, `e2e.fake_event.v1`, `e2e.provider_contract_manifest.v1`, `order.status_changed.v1`, and `evidence.manifest.v1` validate against canonical fixtures.
- Fake event duplicate same-ID same-hash and same-ID different-hash fixtures produce the expected no-op or non-HTTP fake-event `E2E_HASH_MISMATCH` behavior; mutating HTTP replay conflicts remain V2-004 `idempotency.key_reuse` using canonical `request_hash`.
- WebSocket cross-tenant denial fixture returns `E2E_FORBIDDEN_TENANT_SCOPE` without payload leakage.

### Migration and Data Constraint Tests

- DDL enforces enum values, non-null fields, check constraints, unique indexes, foreign keys, run locks, and retention timestamps.
- `full_provisioning` outside staging fails migration/API validation.
- `phonepe_test` outside staging fails migration/API validation.
- `terminal_state = safety_refused` requires `go_no_go = no_go` and exit `30`.
- Duplicate `e2e_fixture_binding(run_id, fixture_key)` is rejected.
- Expired fixtures are selected by cleanup index and only deleted through owning service or fake cleanup APIs.

### Permission and Capability Tests

- Every internal route denies missing, wrong, expired, over-privileged, support, tenant admin, customer, operator, and rider identities.
- State-changing routes require idempotency keys and write `e2e.internal_action.v1` audit.
- Public edge routing to every internal path is impossible or returns `404` before auth details are exposed.
- Rate-limit tests enforce local, CI, staging, and read-summary quotas.

### Integration Tests

- `contract_seed` creates Tenant A and Tenant B fixture bindings through service or fake APIs, never direct SQL.
- `provisioning_fake` reaches `trial_ready` without `live` and records no live credentials.
- Dependency preflight missing one fake returns exit `20`, `blocked_dependency`, and `side_effect_started_at = null`.
- Catalog event duplicate and hash mismatch behavior pass.
- Checkout same-key replay and mismatched-body behavior pass.
- Payment fake duplicate and out-of-order events reconcile once.
- Notification sink OTP retrieval writes no raw OTP evidence.
- RLS probes deny Tenant A/B cross-read.
- Rollback rehearsal disables new entry points, restores flags, and verifies committed state.
- Analytics exclusion verification proves zero rows in product analytics, settlement, real messaging, and provider billing.

### E2E Tests

- Full local fake-mode run.
- Full CI fake-mode run.
- Full staging fake-mode run after `contract_seed` staging rollout approval.
- Staging provider test-mode run only when owner approval, non-production credential source, endpoint allowlist, expiry, and redaction proof exist.
- Crash/resume after seed, payment capture, before evidence seal, and during rollback flag restore.
- Negative tenant isolation suite across API, search, WS, RLS, worker, and webhook spoofing.

### Failure-Injection Tests

- Kill runner after writing `rollback_restore_pending = true`; recovery restores flags within 5 minutes or records `E2E_ROLLBACK_RESTORE_CONFLICT`.
- Kill runner after one tenant seed; rerun proves exact fixture hashes or marks `no_go`.
- Missing dependency before side effects returns exit `20` and creates no business fixtures, provider events, or messages.
- Duplicate same run ID with same command hash replays terminal result; duplicate same run ID with different command hash returns `E2E_RUN_CONFLICT`.
- Concurrent CI runs with distinct run IDs do not reuse fixture bindings or idempotency keys.
- Redaction scanner fixtures run against command output, API transcript, event transcript, SQL proof, metrics, traces, screenshots, rollback report, and manifest attachments.

## Go/No-Go Thresholds

`go` requires:

- all mandatory step keys pass;
- all required fakes or real accepted contracts are present;
- no P0/P1 alert active except synthetic alerts created and cleared by rollback rehearsal;
- catalog sync within thresholds;
- checkout saga within thresholds;
- WebSocket event or fallback within thresholds;
- final inventory sellable `19.000`, reserved `0.000`;
- zero duplicate order/payment/ERP/delivery/catalog/search side effects;
- zero tenant isolation failures;
- zero audit gaps;
- zero evidence redaction failures;
- rollback rehearsal passes and restores flags.

`blocked_dependency` is used only when a required upstream contract, fake, environment fixture, or provider test-mode credential is absent before business side effects begin.

`no_go` is automatic for tenant isolation leak, duplicate money/order side effect, wrong OTP accepted, inventory mismatch, missing audit, rollback data loss, live credential use, raw unsafe evidence, or unsealed evidence.

## Acceptance Criteria

### Schema and Data Acceptance Gates

- [ ] `pnpm test:e2e-v2-007:contracts` validates `e2e.cli_result.v1`, all internal API request/response/error schemas, fake-provider request/event schemas, `order.status_changed.v1`, and `evidence.manifest.v1`.
- [ ] `pnpm test:e2e-v2-007:migrations` validates all DDL-equivalent constraints, indexes, uniqueness, FK ownership, retention timestamps, cleanup selectors, and source-of-truth precedence.
- [ ] `pnpm test:e2e-v2-007:permissions` validates capability denial for every internal route with missing, wrong, expired, over-privileged, support, tenant, customer, operator, and rider identities.
- [ ] `dependency_acceptance.v1` exists for every required dependency with owner, mode, schema ID/version, approval artifact, expiry, and redaction status.
- [ ] Staging `contract_seed` and provider test mode remain disabled until their rollout approval artifacts exist.

### Step-Key Assertion Matrix

| Step key | Required input | Deterministic assertions | Required artifacts | Failure code | Decision impact |
|---|---|---|---|---|---|
| `environment_safety` | CLI/API request with env, seed mode, payment mode, runner actor, command hash | env is local/ci/staging; no production endpoint; no live credential; only `.invalid` email and allowlisted phone; no live tenant ID; token has exact capability | command output, safety scan report, audit row | `E2E_SAFETY_REFUSED` | `safety_refused`, `go_no_go = no_go`, exit `30`, no side effects |
| `seed_contracts` | `dependency_acceptance.v1` and provider manifests | every required dependency has accepted real/fake mode, owner approval, schema version, unexpired artifact, passed redaction proof | dependency acceptance artifact, provider manifest refs | `E2E_DEPENDENCY_MISSING` | `blocked_dependency`, exit `20`, `side_effect_started_at = null` |
| `seed_tenant_a` | `first_tenant_internal_v1`, Tenant A fixture, accepted provisioning path | Tenant A exists through service/fake API; `internal_e2e = true`; not live; analytics/settlement/messaging/billing exclusions set; fixture bindings persisted | seed transcript, fixture binding rows, audit row | `E2E_SEED_TENANT_A_FAILED` | `no_go` after side effects unless idempotent retry proves exact state |
| `seed_tenant_b` | Tenant B fixture and isolation actor fixtures | Tenant B distinct from Tenant A for tenant ID, ERP ref, search token, order IDs, idempotency keys, WS channels, worker context | seed transcript, fixture binding rows, audit row | `E2E_SEED_TENANT_B_FAILED` | `no_go` after side effects unless idempotent retry proves exact state |
| `catalog_sync` | Tenant A catalog fixture and bridge/catalog fake or real contract | catalog event accepted; listing visible to Tenant A only; search projection scoped; stock starts at `20.000`; sync <= threshold | event transcript, catalog/search proof, metric window | `E2E_CATALOG_SYNC_FAILED` | `no_go` |
| `catalog_idempotency` | duplicate same-hash and different-hash catalog events | same event ID and hash no-ops; same event ID with different hash returns non-HTTP event label `E2E_HASH_MISMATCH`; mutating HTTP replay conflict maps to V2-004 `idempotency.key_reuse` using canonical `request_hash`; no duplicate listing/search doc | event transcript, audit denial, idempotency metric | non-HTTP `E2E_HASH_MISMATCH` | `no_go` if mismatch is accepted or duplicate is created |
| `checkout_confirm` | Tenant A customer, one item, payment fake/test mode | checkout/order identity exists before capture; payment capture exactly once; ERP/order commit present; no live payment credential | API transcript, payment event, order refs, audit row | `E2E_CHECKOUT_CONFIRM_FAILED` | `no_go` |
| `checkout_idempotency` | exact replay and canonical `request_hash` conflict replay | exact HTTP replay with the same opaque `Idempotency-Key` and same canonical `request_hash` returns the stored response; same key with a different canonical `request_hash` returns V2-004 409 `idempotency.key_reuse`; no duplicate order/payment | API transcript, idempotency proof, audit denial | `E2E_IDEMPOTENCY_FAILED` | `no_go` |
| `inventory_verification` | committed order and inventory fixture | Tenant A final sellable qty `19.000`; reserved qty `0.000`; no reconciliation mismatch; Tenant B stock unchanged | SQL/API aggregate proof, inventory event refs | `E2E_INVENTORY_MISMATCH` | `no_go` |
| `websocket_order_event` | Tenant A customer WS token and order status change | Tenant A receives `order.status_changed.v1` within 5s or backfill within 10s; Tenant B subscription denied without payload | WS transcript, backfill transcript, denial audit | `E2E_WS_EVENT_FAILED` | `no_go` |
| `delivery_otp_success` | Tenant A rider assignment and notification sink | OTP read only in memory; delivery completion succeeds once; evidence stores OTP hash, notification ID, sink event ID only | notification sink ref, delivery API transcript, OTP hash proof | `E2E_DELIVERY_OTP_FAILED` | `no_go` |
| `delivery_otp_negative` | wrong OTP, replay OTP, new idempotency key | wrong OTP rejected; correct OTP replay with new key rejected; exact replay returns original response; no raw OTP evidence | API transcript, audit denial, redaction report | `E2E_OTP_NEGATIVE_FAILED` | `no_go` |
| `tenant_isolation_api_search_ws` | Tenant B customer/operator tokens and Tenant A object refs | Tenant B API read, search hit, WS subscription, and event spoof are denied; no Tenant A payload leaks | API/search/WS transcripts, audit denials | `E2E_TENANT_ISOLATION_FAILED` | non-waivable `no_go` |
| `tenant_isolation_rls_worker_webhook` | read-only DB role, worker context switch, webhook spoof fixture | RLS denies cross-tenant counts; worker context clears between tenants; spoofed webhook cannot route to Tenant A | SQL/RLS proof, worker trace, webhook denial | `E2E_TENANT_ISOLATION_FAILED` | non-waivable `no_go` |
| `rollback_rehearsal` | flag snapshot, committed order, release actor | new entry points disabled; committed order/audit/idempotency/ledger/events/evidence remain readable; original flags restored with CAS; crash recovery passes | rollback report, flag snapshot, restore audit, metrics | `E2E_ROLLBACK_FAILED` | `no_go`; alert if restore pending > 5 min |
| `evidence_seal` | artifact root, redaction rules, step results | all required artifacts present; schemas validate; redaction scanner covers every channel; manifest hash persisted; retention set | manifest, redaction scan, artifact hashes | `E2E_REDACTION_FAILED` | `evidence_failed`, `go_no_go = no_go`, exit `40` |
| `decision` | all step results, metrics, alerts, manifest | computes truth-table result; `go` only if all mandatory steps pass, no P0/P1 alert, no leaks, no rollback gap, no redaction failure | CLI result, run response, final audit row | `E2E_DECISION_FAILED` | `go`, `no_go`, or `blocked_dependency` per truth table |

V2-023 launch approval remaining outside V2-007 is an acceptance criterion: any implementation that lets V2-007 directly approve production launch fails this spec.

## Rollout Plan

1. Implement tables, CLI, internal API, seed contract, fake-provider manifests, evidence schema, and redaction scanner behind `e2e.first_tenant.enabled = false`.
2. Run migration, schema, permission, and redaction contract tests locally.
3. Enable `contract_seed` local fake-mode for QA/SRE only.
4. Add CI fake-mode as non-blocking with artifacts retained for 30 days.
5. Promote CI fake-mode to required only after the CI promotion gate below passes.
6. Enable staging `contract_seed` fake-mode only after QA/SRE and security approve `staging_contract_seed_approval.v1`.
7. Enable staging `full_provisioning` only after V2-021 internal provisioning acceptance artifact exists.
8. Enable staging provider test mode only after `provider_test_mode_approval.v1` exists for each provider.
9. Allow V2-023 to consume sealed evidence only through V2-023 gates and only from `evidence.manifest.v1`.

### CI Required Promotion Gate

Clean run means all mandatory step keys pass, terminal state is `go`, exit code is `0`, redaction failures are zero, tenant isolation failures are zero, rollback restore status is `restored`, analytics exclusion verification passes, and no infrastructure retry exceeded the bounded retry budget.

Promotion to required CI needs:

- three consecutive clean runs on the target branch family;
- no P0/P1 harness alert open;
- schema/migration/permission/failure-injection tests passing in the same commit window;
- QA/SRE owner approval artifact `ci_required_promotion.v1`;
- rollback condition documented: if two required CI runs in 24 hours fail for harness infrastructure rather than product regression, QA/SRE disables the required gate and opens a support incident.

### Staging Provider Test-Mode Approval

Each provider test-mode approval must include provider name, owner, credential source, non-production endpoint allowlist, secret expiration or rotation date no more than 14 days out, redaction proof artifact, fake-vs-test-mode schema compatibility proof, and rollback owner. Missing or expired approval returns `blocked_dependency` before side effects.

### Rollout Monitoring

QA/SRE watches the four V2-007 dashboards during each phase. Promotion is paused if any P1 alert fires, if evidence redaction fails, if cleanup backlog includes expired staging fixtures older than 24 hours, or if staging provider credentials are within 48 hours of expiration.

## Feature Flags

| Flag | Default | Owner | Preconditions | Rollback operation | Post-rollback verification |
|---|---|---|---|---|---|
| `e2e.first_tenant.enabled` | false | QA/SRE | schema, migration, permission, and redaction tests pass | set false through approved flag service/API with audit reason `V2-007 rollback` | start-run API returns `E2E_FORBIDDEN` or disabled response; existing evidence remains readable |
| `e2e.first_tenant.contract_seed_enabled` | true in local/CI, false in staging until accepted | QA/SRE | dependency acceptance and staging approval for staging | set false for target environment | new seed requests fail before side effects; prior fixture evidence remains readable |
| `e2e.first_tenant.staging_test_mode_enabled` | false | Payments/SRE | provider approval, credential expiry, endpoint allowlist, redaction proof | set false and revoke/rotate test credential | payment/provider steps return `blocked_dependency`; no live capture occurs |
| `e2e.first_tenant.rollback_rehearsal_enabled` | false | Release owner | flag snapshot storage and restore test pass | set false after restoring snapshot | rollback route refuses new rehearsal; committed state still readable |
| `e2e.first_tenant.evidence_upload_enabled` | false | SRE/security | redaction scanner pass and retention bucket policy approved | set false and keep local sealed artifacts | sealer writes local manifest only; read API shows upload disabled |

Every flag change must be audited with actor, old value, new value, reason, approval artifact, trace ID, and rollback owner. A flag rollback is incomplete until the post-rollback verification column passes and is attached to the run evidence.

## Monitoring, Support, and Runbooks

| Scenario | First response | Escalation owner | Engineering gate |
|---|---|---|---|
| `no_go` | Inspect failed step artifact, trace, and audit row; do not rerun with same run ID unless recovery rules allow | Domain owner for failed step plus QA/SRE | CI/staging promotion paused until root cause classified |
| `blocked_dependency` | Verify missing dependency row in `dependency_acceptance.v1`; confirm no side effects | Dependency owner | Harness work can continue only on unrelated fakes; required run stays blocked |
| `safety_refused` | Remove production/live/real-data config; rotate any exposed test secret; review safety report | Security plus QA/SRE | No rerun until configuration review is attached |
| `evidence_failed` | Quarantine unsafe artifact locally, inspect redaction summary, patch detector or producer | Security | V2-023 cannot consume evidence; upload remains disabled |
| rollback restore failure | Run recovery job, restore flags, verify committed state, keep alert open | QA/SRE plus release owner | Required CI and staging runs paused |
| staging flake | Classify as infrastructure, provider test-mode, or product regression using trace and metric window | QA/SRE plus provider/domain owner | CI required rollback if two infra flakes in 24 hours |
| cleanup failure | Run cleanup job against owning service/fake APIs; never direct-delete business rows | QA/SRE plus service owner | Promotion paused if expired staging fixtures exceed 24 hours |

## Implementation Notes

- Do not edit production onboarding to make this harness pass.
- Do not complete V2-017 Act 6 or set `launch_state = live`.
- Do not use direct database writes for business fixtures unless a table is explicitly harness-owned.
- Prefer V2-021 `source = internal_e2e`; use `provisioning_fake` when V2-021 is unavailable.
- Missing fake contracts are `blocked_dependency`, not pass or skip.
- Store only redacted provider references, hashes, and fixture keys.

## BLOCKED DECISION

No V2-007-local, CI, or staging harness contract decision is intentionally left unknowable in this repaired spec. The remaining blocked decision is external to V2-007 production enablement:

| Owner | Required decision | Engineering gate |
|---|---|---|
| V2 readiness/release owner with V2-023 production launch owner | Clear or maintain the shared V2 readiness no-go and decide whether sealed V2-007 evidence may be consumed by V2-023 launch gates | V2-007 may produce internal local/CI/staging evidence only. It must not approve production launch, use production credentials, or be marked production-ready until V2-023 and the shared readiness gate say so. |

## Definition of Done

- Status metadata uses one normalized production-enable meaning: not production-ready; launch gated by V2-023.
- `E2E-SEED-001`, `E2E-FAKE-001`, CLI, API, fake-event, WebSocket, and evidence schemas are implemented and schema-tested.
- DDL-equivalent migrations enforce source-of-truth rules, constraints, indexes, retention, cleanup, and duplicate-run locking.
- Local and CI fake-mode runs pass and produce sealed `evidence.manifest.v1`.
- Staging `contract_seed` runs only after staging approval, and staging provider test mode runs only after provider approval, credential expiry, endpoint allowlist, and redaction proof exist.
- The step-key assertion matrix passes for all mandatory steps.
- Failure-injection tests cover dependency-missing before side effects, rollback crash restore, partial seed recovery, duplicate run ID, concurrent CI runs, and redaction across all artifact channels.
- Dashboards, alerts, support runbooks, cleanup jobs, and feature-flag rollback verification are in place.
- V2-023 consumes V2-007 evidence only as gated launch evidence, not as direct production approval.

