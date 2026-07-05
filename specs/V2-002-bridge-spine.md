spec_id: V2-002
title: Bridge/Core Integration Spine
contract_status: Paused future reference - native ERPNext/Frappe connector not current scope
production_enablement_status: Paused - not a current implementation or production blocker
source_v2_spec: specs_v2/V2-002-bridge-spine.md
worker_source: blocked_unblock_work/V2-002
generated_at: 2026-06-13

---
spec_id: V2-002
title: Bridge/Core Integration Spine
contract_status: Paused future reference - native ERPNext/Frappe connector not current scope
production_enablement_status: Paused - not a current implementation or production blocker
readiness_model: contract_status plus production_enablement_status
mvp_classification: Future native ERP connector reference; current V2 ERP direction is BYO manual import/reconciliation
source_spec: specs_v2/V2-002-bridge-spine.md
source_hardening_dir: spec_hardening_work/V2-002
resolved_at: 2026-06-13
owners:
  platform_sre: service runtime, tenant isolation, workers, release, rollback, cutover
  integrations: future ERPNext/Frappe connector app and adapter fixtures if reopened; current BYO import/reconciliation is owned by BYO specs
  security: future connector credentials, service identity, high-risk controls, cross-tenant admin access
upstream_contracts:
  - V2-001
  - V2-004
  - V2-026
  - V2-048
  - V2-050
  - V2-051
  - V2-052
downstream_consumers:
  - V2-003
  - V2-007
  - V2-011
  - V2-012
  - V2-018
  - V2-024
  - V2-032
  - V2-033
  - V2-036
  - V2-040
  - V2-056
feature_flags:
  - future_only.integration.spine.enabled
  - future_only.integration.connector_inbound.enabled
  - future_only.integration.adapter_shadow_reads.enabled
  - future_only.integration.adapter_mutating_commands.enabled
  - future_only.integration.replay.enabled
  - future_only.integration.cutover.enabled
---

# V2-002: Bridge/Core Integration Spine

## Status

Contract status: Paused future reference - native ERPNext/Frappe connector not current scope.

Production enablement status: Paused - not a current implementation or production blocker.

Current V2 scope note: V2 current direction is strictly BYO ERP. ERPNext/Frappe/POSNext native connector, ERPNext migrations, Frappe app, and POSNext cashier flows are paused future scope unless a later accepted spec/ADR reopens them. V2-002 is retained only as a future-reference native connector contract; it must not block current BYO ERP implementation, V2-001 Phase 0, or active commerce specs.

This revision preserves the old native connector safety contract as reference material, but it is not production-ready and does not authorize engineering start on native ERPNext/Frappe dependencies. V2-004 owns the platform API/RLS/idempotency baseline. Current BYO ERP implementation is governed by V2-032+ and related accepted BYO specs; those specs may reuse safety principles here but do not depend on V2-002 being implemented.

## Owner

If a later accepted spec/ADR reopens this scope, Platform/SRE owns service runtime, tenant isolation, worker tenancy, rollout, release evidence, rollback, cutover, dashboards, alerts, on-call routing, and kill-switch execution. Integrations owns the future ERPNext/Frappe connector app, adapter fixtures, canary verification, and connector setup funnel metrics. Security owns future connector credentials, service tokens, protected action registration, cross-tenant admin controls, production high-risk approval rules, and credential/audit privacy review. Product/support ownership for consuming admin, onboarding, and support displays remains unresolved for any future reactivation.

## Summary

V2-002 documents a paused future integration spine between Zapna Core and tenant ERPNext/Frappe sites. It is reference material for a possible future native connector and for safety vocabulary around tenant integration configuration, trusted tenant resolution, adapter calls, connector app security, inbound connector events, outbound integration events, integration worker tenancy, idempotency scopes, replay, and cutover.

If reopened, the runtime may be a legacy Bridge compatibility service, a Core module, or an internal service boundary. Runtime shape is not the contract. The future contract is that every ERP/Frappe read, command, connector event, worker job, replay, and cutover action goes through the same tenant resolver, adapter boundary, V2-004 idempotency storage, V2-051 event schema gate, V2-026 protected-action guard, audit path, retention policy, support visibility contract, and observability controls. No production route, worker, connector, or service identity is active under the current BYO ERP direction.

## Problem

Bridge evidence had useful tenant cache, Frappe connector, outbox, idempotency, and `withTenant` worker behavior, but it left ownership boundaries implicit. If native ERPNext/Frappe scope is reopened, later specs will need a clear integration spine that is safe under stale caches, spoofed tenant IDs, credential rotation, connector retries, ERP outages, worker replay, and runtime cutover.

The previous idempotency ownership split is recorded here as future reference: V2-004 owns the platform baseline, and a reopened V2-002 would own native integration scopes and behavior. These future gates are not current implementation blockers.

## Goals

- Preserve the future trusted path for resolving tenant integration config before any adapter call or connector event processing.
- Keep the native `erpnext_frappe_native` connector and adapter boundary paused until a later accepted spec/ADR reopens native ERP scope.
- Confirm current Phase 1 BYO-ERP remains manual import/reconciliation evidence into Zapna canonical backend, not live checkout authority.
- Document future connector inbound events and Core outbound integration event safety requirements: idempotent, replayable, schema-versioned, tenant-scoped, and observable.
- Document future integration worker tenancy under transaction-local tenant context.
- Prevent future duplicate ERP side effects during retries, credential rotation, replay, and Bridge/Core cutover if native scope reopens.
- Define future production gates without making them current blockers.

## Non-Goals

- V2-003 owns reservation, checkout/order saga, stock holds, and ERP order-commit business states.
- V2-004 owns the public API platform baseline, shared `idempotency_record` model, RLS, tenant context, error envelope, route metadata, and generated-client gates.
- V2-012 owns payment provider ledgers and PhonePe PG webhook behavior.
- V2-018, V2-024, and V2-057 own catalog/search/inventory domain models beyond connector transport and import feeds.
- V2-032 through V2-037 own concrete BYO-ERP/Tally/on-prem adapter products. They may consume this spine but cannot use V2-002 to become live checkout authority.
- ONDC channel behavior remains outside this spine.
- No customer, picker, rider, operator, owner, or admin UI is owned by V2-002.

## Users and Personas

- Platform SRE: deploys, monitors, rolls back, and cuts over the integration spine.
- Integrations engineer: would implement the ERPNext/Frappe adapter, connector DocTypes, and fixtures only after a later accepted spec/ADR reopens native scope.
- Store owner/operator: authorizes an integration through onboarding/admin surfaces owned elsewhere.
- Platform support/admin staff: views integration health and requests approved replay, revoke, or rotation.
- Background system worker: dispatches outbox events, processes connector inbound events, and runs reconciliation under tenant context.
- Future Frappe connector app: emits tenant events and accepts whitelisted commands only if reopened.

## Assumptions

- V2-004 would be accepted before any future V2-002 implementation uses production route, RLS, and idempotency behavior.
- The pilot native ERP path is paused; current V2 pilot ERP direction is strictly BYO manual import/reconciliation evidence.
- If native ERP scope is reopened, each production tenant has at most one active native ERP integration record per environment.
- Platform database access for tenant-scoped rows uses transaction-local tenant context. Session-pooling and statement-pooling modes are forbidden for tenant-scoped writes.
- Redis can accelerate cache, leases, pubsub, retry budgets, and circuit-breaker state. Redis is not correctness storage.
- KMS or an approved secrets manager encrypts connector and ERP credentials at rest.
- V2-051 event schemas are required before production event emission.
- V2-026 protected-action registry rows are required before production replay, revoke, rotation, or cutover mutation.

## Dependencies

The dependencies below are future reactivation dependencies only. No current BYO ERP, V2-001, or active commerce implementation may use paused V2-002 evidence as a blocker unless a later accepted spec/ADR explicitly reopens native ERPNext/Frappe connector scope.

| Spec | Relationship | Required Before |
|---|---|---|
| V2-001 | Future release, migration, smoke, rollback, evidence baseline. | Future native connector production deploy if reopened. |
| V2-004 | API envelope, RLS, tenant context, shared `idempotency_record`, worker tenant rules, OpenAPI metadata, stable errors. | Future V2-002 routes/workers if reopened. |
| V2-026 | Step-up guard, high-risk action registry, two-person approval pattern. | Future protected admin actions. |
| V2-048 | Feature flag and kill-switch registry. | Future tenant rollout and emergency disable. |
| V2-050 | Route namespace/version metadata and generated client compatibility. | Future externally callable route promotion. |
| V2-051 | Event schema registry, publisher helper, PII classification, replay and DLQ rules. | Future connector event emission and integration outbox dispatch. |
| V2-052 | Retention classes, legal holds, safe-field audit payloads, export/erasure eligibility, artifact storage, and support access rules. | Future retention, archive, purge, replay, and audit behavior. |
| V2-003 and other domain specs | Command schema, business state, compensation semantics. | Future live ERP mutating commands for those domains. |

Resolved ownership:

- V2-004 owns physical DDL and base semantics for the shared `idempotency_record` table keyed by `(tenant_id, scope, key)`.
- V2-002 owns integration idempotency scopes: `connector.inbound_event.v1`, `erp.rpc_command.v1`, `integration.worker.v1`, `integration.event_replay.v1`, `integration.cutover_command.v1`, `integration.config_write.v1`, `integration.verify.v1`, `integration.revoke.v1`, `integration.cache_invalidate.v1`, and `integration.connector_secret_rotate.v1`.

## Phase 1 Mapping

| Flow | Phase 1 Status | Authority |
|---|---|---|
| Native ERPNext/Frappe connector | Paused future scope. Not a current implementation path or blocker. | Requires later accepted spec/ADR before any transport, connector app, bench, or domain command work. |
| BYO-ERP assisted import/read-only sync | Current direction, owned by V2-032+ BYO specs and related accepted BYO contracts. | Zapna canonical backend remains authority. External ERP/POS files are input evidence only. |
| BYO-ERP live checkout, reservation, invoice, refund, or stock authority | Out of scope. | Not approved by V2-002. |
| ONDC channel integration | Out of scope/deferred. | Owning ONDC spec only if reclassified. |

## Adapter Registration and Authority Guards

| Adapter Class | Registration Owner | Allowed Operations | Forbidden Operations | Runtime Guard |
|---|---|---|---|---|
| `erpnext_frappe_native` | Future V2-002 plus owning domain command specs if reopened | Future-only: `verifyConnection`, `fetchDocument`, `listChangedDocuments`, domain-registered `invokeWhitelistedCommand`, `getHealthSnapshot`, `rotateConnectorSecret` | all current use; unregistered ERP commands, direct SQL/domain state mutation, stock reservation DocTypes owned by V2-003 | disabled unless a later accepted spec/ADR reopens native scope and defines registry rows, command schema, idempotency scope, and event schema |
| BYO read-only import adapter | Owning BYO spec only | Manual upload/import/reconciliation contracts defined in BYO specs | checkout authority, reservation, invoice, refund, tax, payment, stock authority, `invokeWhitelistedCommand` | build and runtime tests in BYO specs reject write-capable methods; V2-002 implementation is not required |
| Any future channel adapter | Owning channel spec | none until explicitly registered | all live commerce mutations | disabled by default and cannot use V2-002 as implicit approval |

Every adapter call must include `adapter_key`, `operation`, `tenant_id`, `config_version`, `idempotency_scope` where applicable, `logical_command_id` for mutating commands, and `source_spec_id`. Missing registry rows fail closed with `integration.adapter_not_registered`.

## Source of Truth and Authority Boundaries

| Concern | Source of Truth | Read Path | Write Path | Audit and Rollback |
|---|---|---|---|---|
| Tenant integration availability | `tenant_integration_config.status` | resolver reads DB first on cache miss/version mismatch | admin config routes only | `integration.config.updated`; rollback sets prior status with reason and version guard |
| Runtime/cutover writer selection | `tenant_integration_config.cutover_phase` plus `integration_cutover_evidence` | cutover controller reads evidence rows and config version | cutover phase route only | `integration.cutover.phase-changed`; rollback uses previous legal phase and preserved ledgers |
| Integration idempotency | V2-004 shared `idempotency_record` with V2-002 scopes | middleware and workers by tenant/scope/key | route, worker, replay, and adapter boundaries | immutable key/hash rows; replay returns stored terminal response when hash matches |
| Connector inbound truth | `connector_inbound_event` | workers reload by row ID under tenant context | connector inbound endpoint after HMAC/nonce verification | event audit plus raw body hash; replay only from `dead` rows |
| Core outbound delivery truth | `integration_outbox_event` and `integration_outbox_attempt` | dispatcher claims due rows | source transaction inserts event before commit | attempts preserve delivery evidence; rollback never truncates rows |
| ERP command truth | `erp_rpc_call_ledger` plus owning domain record | adapter lookup by logical command ID | adapter boundary only | replay uses same logical command ID and idempotency key |
| Worker progress | `tenant_worker_checkpoint` | worker loads checkpoint after tenant context | worker compare-and-set lock renewal | checkpoint history supports replay-window validation |
| Public event schema truth | V2-051 active schema registry row | publisher and contract tests | V2-051 registry process | production emit fails closed when schema, producer capability, consumer contract, or PII class is missing |
| Support/admin visibility | Consuming UI/support owner TBD, using V2-002 read APIs | read-only API projections | no direct writes from UI beyond approved routes | every protected action requires reason, case/scope, audit, and rollback owner |

`status` and `cutover_phase` have separate meanings. `status` controls whether integration operations are allowed. `cutover_phase` controls which runtime is primary for a tenant. Neither field may store values from the other field's enum.

## Runtime Compatibility and Service Identity

| Runtime Profile | Allowed Use | Service Identity Requirement | Failure Isolation | Production Gate |
|---|---|---|---|---|
| `bridge_compat_service` | Legacy Bridge-compatible runtime during migration and shadow | one registered service principal for routes and one for workers | independent process, per-tenant worker leases, no shared mutable tenant cache as truth | release manifest names image, routes, workers, credentials, and rollback command |
| `core_module` | Core-owned module after V2-004 route/RLS baseline acceptance | Core service principal with V2-002 capabilities scoped by route and worker | module must use same tenant resolver, idempotency scopes, and worker tenancy tests | compatibility report proves OpenAPI, event, audit, and metrics parity |
| `internal_integration_service` | Separate internal service boundary if selected by Platform/SRE | internal service token with route-bound capabilities and no tenant-owner impersonation | network isolation, independent circuit breakers, and per-tenant kill switch | production runbook proves degraded-mode, fail-closed auth, and rollback |

No production release may mix two primary writer runtimes for one tenant. The selected runtime profile and service identity are a blocked production decision until recorded in the production gate artifact.

## Feature Flags and Kill Switches

The flags below are reserved future names only. They are not current V2 feature flags, and V2-048 does not need to register them for the active BYO ERP direction. If a later accepted spec/ADR reopens native ERPNext/Frappe connector scope, all flags must be default-off in every environment except explicitly approved test fixtures before use outside local development.

| Flag | Owner | Default | Enables | Emergency Disable Semantics | SLA |
|---|---|---|---|---|---|
| `integration.spine.enabled` | Future Platform/SRE | off | future resolver, internal adapter boundary, read-only health | all future V2-002 routes return maintenance except health reads; workers stop claiming new leases | 15 minutes |
| `integration.connector_inbound.enabled` | Future Integrations | off | future `POST /v1/integrations/erpnext/events` | endpoint verifies auth then returns `503 integration.disabled`; connector retries without data loss | 15 minutes |
| `integration.adapter_shadow_reads.enabled` | Future Integrations | off | future read-only ERP canaries and comparison | stop new reads, preserve ledgers and checkpoints | 30 minutes |
| `integration.adapter_mutating_commands.enabled` | Future Platform/SRE plus owning domain | off | future domain-registered mutating ERP commands | fail closed before ERP call; existing idempotency rows remain readable | 5 minutes |
| `integration.replay.enabled` | Future Platform/SRE | off | future admin replay for dead events | reject new replay requests; in-flight jobs finish or release lease by timeout | 15 minutes |
| `integration.cutover.enabled` | Future Platform/SRE release owner | off | future cutover phase changes | freeze phase changes; rollback command remains available to release owner | 5 minutes |

## User Journeys

1. Future tenant connector setup: an admin/onboarding workflow writes disabled config, installs the connector app, verifies signatures, runs an ERP read canary, and transitions to enabled only after evidence.
2. Future Core-to-ERP command: a domain service loads a tenant-owned object, resolves config from trusted state, creates or reuses V2-004 idempotency, calls the adapter, records the call ledger, commits local state, and emits outbox only after commit.
3. Future Frappe-to-Core event: connector hooks enqueue local outbox rows, connector flush signs raw events, Core verifies HMAC before parsing JSON, deduplicates by tenant/event ID, persists a ledger row, and processes under tenant context.
4. Future worker replay: an approved admin replays a dead event with the original logical idempotency key, reason, audit, and step-up proof. Replay cannot run if tenant is revoked or suspended.
5. Future runtime cutover: Bridge and Core shadow, compare hashes, prove one writer per tenant, switch per tenant, retain ledgers, and preserve rollback authority.
6. Current BYO import/reconciliation: owning BYO specs define manual upload/import/reconciliation without allowing external ERP checkout authority; they may reuse these safety principles without implementing V2-002.

## Functional Requirements

The requirements below are future-reference requirements only. They are not current implementation blockers, and no current route, worker, connector app, Frappe bench, or ERPNext migration is required by V2-002.

- FR-001: All ERP/Frappe calls must use the V2-002 tenant resolver and adapter interface. Domain code must not call tenant ERP URLs directly.
- FR-002: Tenant context must derive only from trusted sources: authenticated tenant membership, server-owned mapping, connector credential mapping, persistent object lookup, or approved platform case. User-provided tenant IDs are assertions only.
- FR-003: The native adapter key is `erpnext_frappe_native`. Other adapters require their owning specs and cannot be smuggled into V2-002.
- FR-004: `tenant_integration_config` is the source of truth for status, endpoint, connector identity, secret versions, config version, and cutover phase.
- FR-005: Every connector inbound event, ERP mutating command, integration worker action, replay, credential rotation, revoke, and cutover command must use the V2-004 shared `idempotency_record`.
- FR-006: Same idempotency key and same canonical hash replays the stored response or terminal status. Same key and different hash returns V2-004 `idempotency.key_reuse`.
- FR-007: Connector hooks enqueue local Frappe outbox rows only. They must not make inline HTTP calls while ERP document transactions are open.
- FR-008: Connector inbound events must verify HMAC over the raw request body before JSON business fields are trusted.
- FR-009: V2-002 event emission must use V2-051 schema metadata, payload hash, schema hash, producer capability, PII classification, and consumer contract checks.
- FR-010: Outbox dispatch must claim rows through leases and compare-and-set updates. Two workers must not deliver the same attempt concurrently.
- FR-011: Worker code must process one tenant at a time and clear tenant context after every job. Multi-tenant batch payloads are forbidden.
- FR-012: Config invalidation must use Redis pubsub plus persistent `config_version`. Missed pubsub messages cannot allow stale credentials after version divergence or revoke is observed.
- FR-013: Revoked, suspended, maintenance, or decommissioned tenants fail closed before credential decrypt or adapter call.
- FR-014: Adapter retries are allowed only for idempotent reads and mutating commands with logical command IDs and idempotency keys.
- FR-015: Circuit breakers are per `(tenant_id, adapter, operation_group)` with single-flight half-open probes.
- FR-016: Connector credential rotation supports dual verification for no more than 24 hours and logs only versions/hashes.
- FR-017: The connector app must enforce a `Quickmart Bridge` role or equivalent permission on custom DocTypes and whitelisted methods.
- FR-018: Runtime cutover must prove exactly one writer per tenant can issue ERP mutating commands.
- FR-019: Rollback preserves idempotency, event ledgers, connector cursors, and cutover state. Rollback never truncates ledgers or reissues completed ERP commands.
- FR-020: Replay, revoke, rotation, credential-bearing config write, DLQ drain, and cutover phase change require reason capture, audit, V2-026 protected-action guard, and production two-person approval where configured.

## Non-Functional Requirements

- Tenant resolver p95 latency must be <= 25 ms on L1 hit, <= 75 ms on Redis hit, and <= 250 ms on database or secret-manager miss, measured without ERP calls.
- ERP adapter read timeout is 5 seconds. ERP mutating command timeout is 15 seconds. Connector inbound HTTP timeout at connector side is 10 seconds.
- Live tenant traffic requires at least two stateless integration service instances.
- Outbox dispatch lag p95 must remain under 120 seconds for enabled tenants during normal operation.
- Duplicate connector event processing is side-effect-free and returns HTTP 200 with a duplicate status after verification.
- Metrics must use low-cardinality labels. Raw tenant IDs are forbidden in metrics and allowed in logs/traces only where the logging/privacy baseline permits.
- No endpoint, job, log, metric, trace, event, or audit row may store raw ERP API keys, connector secrets, bearer tokens, OTPs, payment tokens, private keys, or full customer addresses.

## Domain Invariants

- A tenant integration config in `revoked`, `suspended`, `maintenance`, or `decommissioned` cannot issue ERP mutating commands.
- The resolver never trusts `X-Tenant-ID`, path tenant, queue tenant, or connector body tenant without a trusted lookup.
- Redis loss affects performance only, not idempotency, event ledger state, replay state, or cutover state.
- Frappe connector event IDs are unique per tenant. Core enforces unique `(tenant_id, connector_event_id)`.
- Core outbound event IDs are globally unique. Attempts are child records and do not change event identity.
- Every adapter mutating command has one logical command ID and one idempotency key. Attempt numbers are not provider idempotency keys.
- Connector outbox backlog overflow routes new Frappe events into a DLQ DocType and raises an alert. Silent drop is forbidden.
- Cutover is per tenant. A global switch cannot move all tenants without per-tenant evidence rows.
- Direct SQL against tenant-scoped integration rows outside tenant context is a build failure.
- External ERP or BYO read-only import cannot override Zapna canonical checkout, order, reservation, payment, inventory reservation, invoice, refund, or tax state.

## Data Model

No table, Redis key, Frappe DocType, bench artifact, or migration in this section is required for the active BYO ERP direction. The data model is retained only for a future native ERPNext/Frappe connector reactivation.

### Imported V2-004 Table

| Entity | Ownership | V2-002 Usage |
|---|---|---|
| `idempotency_record` | V2-004 owns DDL, RLS, canonical request hash, replay state, and base middleware. The primary key is `(tenant_id, scope, key)`. | V2-002 owns integration scopes, command hash inputs, replay/cutover retention minimums, and error mapping. |

Required V2-002 scope rows use V2-004 fields: `tenant_id`, `scope`, `key`, `request_hash`, `response_status`, `response_body`, `state`, `resource_type`, `resource_id`, `actor_type`, `actor_id`, `request_id`, `expires_at`, `created_at`, and `updated_at`.

### Postgres Tables Owned By V2-002

| Entity | Required Fields | Constraints | Indexes | Ownership/Tenancy |
|---|---|---|---|---|
| `tenant_integration_config` | `tenant_id`, `environment`, `erp_type`, `erp_base_url`, `erp_site_name`, `site_slug`, `status`, `cutover_phase`, `region`, `config_version`, encrypted ERP credential refs, `secret_key_version`, `connector_id`, encrypted connector secret ref, `connector_secret_version`, `last_verified_at`, `revoked_at`, `maintenance_reason`, `created_at`, `updated_at`, `updated_by_actor_id` | Future native connector only; `erp_type = 'erpnext_frappe_native'` is disabled unless a later accepted spec/ADR reopens it; HTTPS required outside local/CI; status and phase enums enforced | unique `(environment, site_slug)`; unique `(environment, connector_id)`; `(status, updated_at desc)` | Tenant-scoped. Tenant owner read through approved UI; system worker through `withTenant`; platform writes through audited admin function. |
| `integration_outbox_event` | `event_id`, `tenant_id`, `producer`, `aggregate_type`, `aggregate_id`, `event_type`, `schema_version`, `schema_hash`, `payload`, `payload_hash`, `idempotency_key`, `status`, `attempt_count`, `next_attempt_at`, `lease_owner`, `lease_until`, `last_error_code`, `created_at`, `updated_at`, `trace_id` | PK `event_id`; schema active in V2-051 before production emit; payload hash required | unique `(tenant_id, event_type, aggregate_type, aggregate_id, idempotency_key)`; `(tenant_id, status, next_attempt_at)` | Tenant-scoped with RLS; written in source transaction. |
| `integration_outbox_attempt` | `attempt_id`, `event_id`, `tenant_id`, `attempt_no`, `target_kind`, `target_url_hash`, `started_at`, `completed_at`, `result`, `http_status`, `error_code`, `response_hash`, `worker_id` | PK `attempt_id`; FK `event_id`; unique `(event_id, attempt_no)`; raw response body forbidden by default | `(tenant_id, event_id)`, `(result, started_at desc)` | Tenant-scoped audit/replay evidence. |
| `connector_inbound_event` | `id`, `tenant_id`, `connector_id`, `connector_event_id`, `event_type`, `schema_version`, `schema_hash`, `occurred_at`, `received_at`, `raw_body_hash`, `payload`, `payload_hash`, `status`, `idempotency_key`, `processing_attempt_count`, `last_error_code`, `dead_at`, `trace_id` | PK `id`; unique `(tenant_id, connector_event_id)`; signature must be verified before `accepted` | `(tenant_id, status, received_at)`, `(event_type, received_at desc)` | Tenant-scoped with RLS; source ledger for Frappe-to-Core events. |
| `erp_rpc_call_ledger` | `call_id`, `tenant_id`, `adapter`, `operation`, `logical_command_id`, `idempotency_key`, `request_hash`, `response_hash`, `status`, `http_status`, `attempt_count`, `started_at`, `completed_at`, `error_code`, `trace_id` | PK `call_id`; unique `(tenant_id, adapter, operation, logical_command_id)` for mutating commands; raw ERP payloads forbidden | `(tenant_id, status, started_at desc)`, `(tenant_id, operation, started_at desc)` | Tenant-scoped operational ledger. |
| `tenant_worker_checkpoint` | `worker_name`, `tenant_id`, `cursor_value`, `cursor_hash`, `state`, `locked_by`, `locked_until`, `last_success_at`, `last_error_code`, `updated_at` | PK `(worker_name, tenant_id)`; lock renewed by owner only | `(worker_name, state, locked_until)` | Tenant-scoped worker progress and replay cursor. |
| `integration_cutover_evidence` | `tenant_id`, `environment`, `phase`, `evidence_type`, `evidence_hash`, `artifact_uri`, `observed_at`, `approved_by_actor_id`, `expires_at`, `notes` | PK `(tenant_id, environment, phase, evidence_type, observed_at)`; artifact URI points to immutable evidence | `(tenant_id, environment, phase)`, `(expires_at)` | Platform-owned evidence; tenant detail access audited. |

### Redis Keys

| Key | Purpose | TTL | Correctness Role |
|---|---|---:|---|
| `tenant:config:{environment}:{tenant_id}` | L2 resolver cache with non-secret config and encrypted secret refs | 300 seconds | Cache only |
| `tenant:config:version:{environment}:{tenant_id}` | Fast version check | 300 seconds | Cache only; DB is source |
| `tenant:revoked:{environment}:{tenant_id}` | Fast revoke marker before credential decrypt | 10 minutes | Fast fail-closed signal; DB is source |
| `tenant:config.invalidated` | Pubsub invalidation message | none | Hint only |
| `integration:cb:{tenant_id_hash}:{adapter}:{operation_group}` | Circuit-breaker state | 10 minutes | Availability only |
| `integration:retry_budget:{tenant_id_hash}:{minute}` | Retry budget counter | 2 minutes | Availability only |

### Frappe Connector DocTypes

This section is paused future scope. The current V2 baseline must not create these DocTypes, install a Frappe app, or require a staging bench.

| DocType | Required Fields | Constraints |
|---|---|---|
| `Platform Connector Settings` | `tenant_id`, `connector_id`, `platform_endpoint_url`, `connector_secret_version`, `outbound_signing_secret` as Password, `erp_api_key_version`, `sync_enabled`, `push_events_enabled`, `debug_mode`, `max_event_retries`, `last_event_pushed_at`, `last_verified_at` | Single DocType. `Quickmart Bridge` and System Manager only. Secrets excluded from fixtures. |
| `Platform Outbound Event` | `event_id`, `tenant_id`, `event_type`, `schema_version`, `schema_hash`, `reference_doctype`, `reference_name`, `payload`, `payload_hash`, `status`, `occurred_at`, `attempt_count`, `last_attempt_at`, `next_retry_at`, `last_error` | Unique `event_id`; hooks insert `pending`; flush worker transitions. |
| `Platform Outbound Event DLQ` | all outbound event fields plus `dlq_reason`, `moved_at`, `operator_note` | Inserted on backlog cap or terminal failure. |
| `Platform Command Receipt` | `tenant_id`, `platform_command_id`, `idempotency_scope`, `idempotency_key_hash`, `logical_command_id`, `erp_doc_type`, `erp_doc_name`, `response_hash`, `applied_at`, `created_at` | Connector-side audit mirror only. It is not an idempotency table, does not store request hashes, response bodies, replay state, or expiry, and is never consulted to decide replay. Unique `(tenant_id, logical_command_id)` prevents duplicate connector-side application after the platform has already authorized the command through V2-004 shared `idempotency_record` keyed by `(tenant_id, scope, key)`. |
| `Platform Document Map` | `tenant_id`, `platform_entity_type`, `platform_entity_id`, `erp_doctype`, `erp_name`, `connector_event_id`, `status`, `created_at` | Unique `(tenant_id, platform_entity_type, platform_entity_id, erp_doctype)`. |
| `Platform Sync Log` | `tenant_id`, `direction`, `event_id`, `operation`, `status`, `duration_ms`, `error_code`, `created_at` | Retain 30 days unless retention spec requires longer. |

V2-002 does not create `Quickmart Stock Reservation`; V2-003 owns that DocType and business logic.

### Frappe Staging Bench Evidence Contract

This evidence contract is paused future scope and is not a current V2-001, BYO ERP, or active commerce blocker.

Frappe staging validation is accepted only when one immutable artifact set exists per connector package version and bench version.

| Artifact Field | Required Value |
|---|---|
| `artifact_type` | `frappe_staging_bench_evidence` |
| `bench_version` | exact Frappe/ERPNext bench version under test |
| `connector_package_version` | exact package version, commit, and build hash |
| `fixture_set_version` | fixture collection ID covering DocTypes, hooks, whitelisted methods, signing, duplicate events, DLQ, revoke, rotation, and replay |
| `tenant_id` / `environment` | staging tenant and environment only unless production gate explicitly promotes it |
| `evidence_uri` | immutable URI under the release evidence store |
| `evidence_hash` | SHA-256 of the complete artifact bundle manifest |
| `approved_by_actor_id` | Integrations approver, different from artifact producer |
| `observed_at` / `expires_at` | observation time and expiry not more than 30 days later |

Acceptance requires tests proving the `Quickmart Bridge` role permissions, absence of forbidden inline HTTP hooks during ERP transactions, HMAC signing, nonce handling, duplicate delivery, DLQ routing, credential rotation, revoke fail-closed behavior, and replay recovery.

## Retention, Archive, Purge, and Replay Windows

These are V2-002 minimum retention floors. V2-052 must register matching or stricter classes before production; if V2-052 requires a shorter privacy retention, production remains blocked until Security and Privacy approve the conflict resolution.

| Artifact | Hot Retention | Archive Retention | Purge Rule | Replay Window | Privacy Constraints |
|---|---:|---:|---|---|---|
| V2-004 shared `idempotency_record` for V2-002 scopes | 90 days | hash/status metadata 400 days | purge `response_body` after 30 days unless legal hold; keep request/response hashes | until `expires_at`, max 90 days | no secrets, tokens, raw ERP payloads, or raw connector bodies |
| `integration_outbox_event` | 90 days after terminal state | 400 days after terminal state | purge payload after 90 days; keep schema hash, payload hash, status, and attempts | `dead` rows replayable for 30 days after `dead_at` | payload must match V2-051 PII class and redaction policy |
| `integration_outbox_attempt` | 90 days | 400 days | never store raw response body by default; purge response snippets after 30 days if approved | child of parent event replay window | target URL stored only as hash |
| `connector_inbound_event` | 30 days for parsed payload, 90 days for status | hash/status metadata 400 days | raw body is not stored; parsed payload purged after 30 days unless legal hold | `dead` rows replayable for 30 days after `dead_at` | raw body hash only; tenant/customer PII redacted from logs |
| `erp_rpc_call_ledger` | 180 days | 400 days | keep logical command ID, hashes, status, and ERP reference hash; purge approved sanitized response after 30 days | mutating command recovery allowed for 90 days using same logical command ID | no raw ERP credentials or full ERP payloads |
| `tenant_worker_checkpoint` | current row plus 30 days checkpoint history | 180 days | purge superseded cursor snapshots after 180 days | replay cannot use a cursor older than 30 days without release approval | cursor values hashed where they can reveal external IDs |
| `integration_cutover_evidence` | until tenant reaches `bridge_retired` plus 180 days | 400 days after `bridge_retired` | purge only after rollback deadline, audit hold, and support hold expire | rollback deadline set per phase change, max 30 days unless approved | artifact URI must not contain raw tenant/customer PII |
| Protected-action audit rows | per audit/retention baseline, minimum 400 days | per audit/retention baseline | V2-002 cannot purge audit rows directly | not replayable; used as proof | safe-field audit payload only |
| Redis nonces and cache keys | TTL in Redis key table | none | expiry only; Redis is not audit storage | no replay after nonce expiry unless persisted event exists | nonce store outage fails closed for connector inbound |

## API Contract

All routes, examples, and OpenAPI components in this section are paused future-reference material for native ERPNext/Frappe connector reactivation. No current route or client contract is required by V2-002.

All routes use V2-004 problem envelopes, request IDs, correlation IDs, idempotency behavior, route metadata, audit rows, and OpenAPI requirements. V2-050 route/version policy applies before production exposure.

### Admin and Setup Endpoints

| Method | Path | Auth and Capability | Request | Success Response | Error Codes | Idempotency |
|---|---|---|---|---|---|---|
| GET | `/v1/admin/tenants/{tenant_id}/integration` | Bearer, `integration.config.read`, platform case or tenant-owner scope | path `tenant_id` | config without secrets, status, phase, versions, health | `tenant.not_found`, `auth.capability_missing`, `tenant.scope_mismatch` | read-only |
| PUT | `/v1/admin/tenants/{tenant_id}/integration` | Bearer, `integration.config.write`; V2-026 step-up for credential fields | config fields, secret refs, `expected_config_version`, `reason` | updated version and status | `integration.invalid_url`, `integration.unsupported_adapter`, `config.version_conflict`, `auth.step_up_required` | required, scope `integration.config_write.v1` |
| POST | `/v1/admin/tenants/{tenant_id}/integration/verify` | Bearer, `integration.verify.run` | checks and expected config version | per-check result and artifact IDs | `integration.verify_failed`, `erp.timeout`, `connector.signature_invalid` | required, scope `integration.verify.v1` |
| POST | `/v1/admin/tenants/{tenant_id}/integration/revoke` | Bearer, `integration.credential.revoke`, V2-026 step-up and production two-person | version, reason, revoke flags | status `revoked`, cache invalidation ID | `auth.two_person_required`, `config.version_conflict`, `tenant.already_revoked` | required, scope `integration.revoke.v1` |
| POST | `/v1/admin/tenants/{tenant_id}/integration/connector-secret/rotate` | Bearer, `integration.credential.rotate`, V2-026 step-up and production two-person | old version, new secret ref, rotation window, reason | new version and expiry | `auth.two_person_required`, `secret.window_too_long`, `config.version_conflict` | required, scope `integration.connector_secret_rotate.v1` |
| POST | `/v1/admin/tenants/{tenant_id}/integration/cache-invalidate` | Bearer, `integration.cache.invalidate` | expected version, reason | invalidation message ID | `config.version_conflict`, `auth.capability_missing` | required, scope `integration.cache_invalidate.v1` |
| GET | `/v1/admin/tenants/{tenant_id}/integration/events` | Bearer, `integration.events.read` | cursor, limit, status, type, date filters | redacted event page | `pagination.invalid_cursor`, `filter.invalid` | read-only |
| POST | `/v1/admin/tenants/{tenant_id}/integration/events/{event_id}/replay` | Bearer, `integration.events.replay`, V2-026 step-up and production two-person | source, reason, expected status | replay job ID and original idempotency key | `event.not_found`, `event.status_not_replayable`, `tenant.revoked`, `auth.step_up_required` | required, scope `integration.event_replay.v1` |
| POST | `/v1/admin/tenants/{tenant_id}/integration/cutover-phase` | Bearer, `integration.cutover.write`, V2-026 step-up, release approval | from/to phase, evidence IDs, reason | new phase and rollback deadline | `cutover.evidence_missing`, `cutover.illegal_transition`, `auth.approval_required` | required, scope `integration.cutover_command.v1` |

### OpenAPI Component Requirements

All request and response bodies below must be emitted as OpenAPI components with synthetic examples. Every error response uses the V2-004 problem envelope shape:

```json
{
  "error": {
    "code": "config.version_conflict",
    "message": "Configuration version does not match.",
    "request_id": "req_0001",
    "details": {
      "expected_config_version": 7,
      "actual_config_version": 8
    }
  }
}
```

| Component | Required Fields | Validation |
|---|---|---|
| `IntegrationConfigResponse` | `tenant_id`, `environment`, `adapter`, `status`, `cutover_phase`, `config_version`, `connector_id`, `connector_secret_version`, `erp_base_url_host`, `erp_site_name`, `site_slug`, `last_verified_at`, `health`, `flags`, `read_only_authority_warning` | no secret material; host only if URL is sensitive; `status` and `cutover_phase` from separate enums |
| `IntegrationConfigWriteRequest` | `environment`, `adapter`, `erp_base_url`, `erp_site_name`, `site_slug`, `connector_id`, `erp_credential_ref`, `connector_secret_ref`, `expected_config_version`, `reason` | HTTPS outside local/CI; adapter registered; reason 10-500 chars; secret refs use approved KMS/secrets URI |
| `IntegrationVerifyRequest` | `expected_config_version`, `checks`, `reason` | checks in `["connectivity","permissions","signing","docType_permissions","read_canary"]` |
| `IntegrationVerifyResponse` | `verification_id`, `status`, `checks[]`, `artifact_uri`, `artifact_hash`, `expires_at` | failed checks include stable `error_code`; artifact expires within 30 days |
| `CredentialRevokeRequest` | `expected_config_version`, `reason`, `revoke_erp_credentials`, `revoke_connector_secret` | at least one revoke flag true; V2-026 protected-action proof required in production |
| `ConnectorSecretRotateRequest` | `expected_config_version`, `old_connector_secret_version`, `new_connector_secret_ref`, `dual_verify_until`, `reason` | dual window <= 24 hours; new secret ref never returned |
| `CacheInvalidateRequest` | `expected_config_version`, `reason` | idempotent by config version |
| `IntegrationEventPageResponse` | `items[]`, `next_cursor`, `redaction_policy` | no raw payload by default; filters cannot leak tenant existence |
| `EventReplayRequest` | `source`, `reason`, `expected_status`, `original_idempotency_key` | source in `["connector_inbound_event","integration_outbox_event"]`; row must be `dead` unless release override |
| `EventReplayResponse` | `replay_job_id`, `source_event_id`, `idempotency_key`, `status` | returns original logical key, never creates a new business key |
| `CutoverPhaseChangeRequest` | `from_phase`, `to_phase`, `expected_config_version`, `evidence_ids[]`, `rollback_deadline_at`, `reason` | legal transition; evidence unexpired; rollback deadline <= 30 days unless release override |
| `CutoverPhaseChangeResponse` | `tenant_id`, `environment`, `cutover_phase`, `rollback_deadline_at`, `evidence_ids[]`, `audit_event_id` | phase reflects committed config row |

Canonical request hashes use UTF-8 bytes of JSON with keys sorted lexicographically, no insignificant whitespace, ISO-8601 UTC timestamps, and redacted secret values represented by their secret refs. The canonical `IntegrationConfigWriteRequest` fixture is:

```json
{"adapter":"erpnext_frappe_native","connector_id":"conn_0001","connector_secret_ref":"kms://zapna/prod/conn_0001/v2","environment":"staging","erp_base_url":"https://erp.example.test","erp_credential_ref":"kms://zapna/prod/erp_0001/v5","erp_site_name":"tenant-0001","expected_config_version":7,"reason":"staging verification","site_slug":"tenant-0001"}
```

Its request hash is `sha256:a271f10f5e61bdcbca47b46d61818cece31265532101cd5d0d823ef931c8c754`. Contract tests must include same-key/same-hash replay and same-key/different-hash `idempotency.key_reuse` cases for every mutating route.

### Connector Inbound Endpoint

| Method | Path | Auth | Headers | Body | Success | Errors |
|---|---|---|---|---|---|---|
| POST | `/v1/integrations/erpnext/events` | Connector HMAC over raw body plus connector ID lookup | `X-Connector-ID`, `X-Connector-Timestamp`, `X-Connector-Nonce`, `X-Connector-Signature`, `Idempotency-Key`, optional `Traceparent` | event ID, tenant assertion, event type, schema version, occurrence time, reference, payload, payload hash | `202 accepted` or `200 duplicate` with request ID | `connector.signature_invalid`, `connector.timestamp_skew`, `connector.nonce_replay`, `tenant.scope_mismatch`, `schema.unknown`, `payload.hash_mismatch`, `idempotency.key_reuse` |

Timestamp skew over 300 seconds is rejected. Nonces are stored for 10 minutes per connector. Body `tenant_id` must match the tenant mapped from `X-Connector-ID`.

Connector request body component `ConnectorInboundEventRequest`:

| Field | Type | Required | Validation and Privacy |
|---|---|---|---|
| `tenant_id` | string | yes | assertion only; must equal credential-mapped tenant before processing |
| `connector_event_id` | string | yes | unique per mapped tenant; 1-128 chars |
| `event_type` | string | yes | active V2-051 schema or connector-owned staging schema |
| `schema_version` | integer | yes | initially `1`; unknown versions return `schema.unknown` |
| `occurred_at` | string date-time | yes | cannot be more than 24 hours in future |
| `reference` | object | yes | `doctype`, `name`; no customer PII |
| `payload` | object | yes | max body size 256 KiB after decompression; field-level PII class from schema |
| `payload_hash` | string | yes | SHA-256 of canonical `payload` |

Canonical connector fixture payload bytes:

```json
{"doctype":"Sales Order","name":"SO-0001","status":"Submitted"}
```

`payload_hash` is `sha256:670b7e8eff45448a6f35d127b6bc122fd8051d1c049fbf2932dd85708487357f`.

Canonical connector request bytes:

```json
{"connector_event_id":"evt_frappe_0001","event_type":"frappe.sales_order.submitted","occurred_at":"2026-06-15T00:00:00Z","payload":{"doctype":"Sales Order","name":"SO-0001","status":"Submitted"},"payload_hash":"sha256:670b7e8eff45448a6f35d127b6bc122fd8051d1c049fbf2932dd85708487357f","reference":{"doctype":"Sales Order","name":"SO-0001"},"schema_version":1,"tenant_id":"tenant_0001"}
```

`raw_body_hash` is `sha256:dd7aa7e2a9e699a48bea831960f3b500580bcd51d0714902508e9d3be37df465`. The endpoint rejects body size over 256 KiB with `payload.too_large`. If the nonce store is unavailable, the endpoint fails closed with `connector.nonce_store_unavailable` after signature verification and before ledger acceptance.

### Internal Adapter Interface

The adapter boundary is an internal typed interface, not a public API.

| Method | Inputs | Output | Idempotency | Notes |
|---|---|---|---|---|
| `verifyConnection` | tenant, config version, checks | per-check status and sanitized ERP metadata | `integration.verify.v1` | No ERP mutation. |
| `fetchDocument` | tenant, doctype, name, allowlist | sanitized document and modified timestamp | read-only | Redact disallowed fields. |
| `listChangedDocuments` | tenant, doctype, cursor, limit, modified_after | references/documents and next cursor | read-only | Cursor in `tenant_worker_checkpoint`. |
| `invokeWhitelistedCommand` | tenant, command, logical command ID, idempotency key, payload | command result, ERP refs, response hash | `erp.rpc_command.v1` | Only commands registered by owning domain spec. |
| `getHealthSnapshot` | tenant, config version | status, versions, queue depth | read-only | Used by readiness/admin health. |
| `rotateConnectorSecret` | tenant, old version, new secret ref, expiry | new version, dual window | `integration.connector_secret_rotate.v1` | Requires admin route and audit. |

## Event Contract

V2-002 events must be registered through V2-051 before production emission. Event types use schema version `1` initially, field-level PII classification, synthetic examples only, producer capability `events.publish.<event_type>`, and explicit consumers.

Required event types:

| Event Type | Producer | Required Consumers | Required Payload Fields | PII Class | Error Behavior |
|---|---|---|---|---|---|
| `integration.config.updated` | admin integration API | support/admin projection, audit search, integration health dashboard | `tenant_id`, `environment`, `config_version`, `status`, `cutover_phase`, `changed_fields`, `actor_id`, `reason_code` | internal tenant/admin identifiers | publish fails closed for credential-bearing changes |
| `integration.verify.started` | verify route | support/admin projection, setup funnel analytics | `tenant_id`, `environment`, `verification_id`, `checks`, `actor_id`, `config_version` | internal tenant/admin identifiers | route still records audit if analytics consumer unavailable |
| `integration.verify.completed` | verify worker/route | support/admin projection, setup funnel analytics, alert evaluator | `tenant_id`, `environment`, `verification_id`, `status`, `checks[]`, `artifact_uri`, `artifact_hash`, `expires_at` | internal tenant/admin identifiers; no secrets | failed publish blocks production gate acceptance |
| `integration.credential.revoked` | revoke route | security audit, support/admin projection, worker stop controller | `tenant_id`, `environment`, `revoked_versions`, `actor_id`, `reason_code`, `config_version` | security-sensitive internal | publish failure aborts revoke unless audit fallback succeeds |
| `integration.connector-secret.rotated` | rotate route | security audit, support/admin projection, setup funnel analytics | `tenant_id`, `environment`, `old_version`, `new_version`, `dual_verify_until`, `actor_id` | security-sensitive internal; no secret values | publish failure aborts production rotation |
| `connector.event.received` | connector inbound API | inbound processor, support/admin projection, connector health dashboard | `tenant_id`, `connector_id`, `connector_event_id`, `event_type`, `schema_version`, `raw_body_hash`, `payload_hash`, `status` | schema-defined, payload excluded | rejected events still publish redacted rejection event when safe |
| `connector.event.applied` | connector inbound processor | support/admin projection, reconciliation worker, connector health dashboard | `tenant_id`, `connector_event_id`, `event_type`, `result`, `resource_type`, `resource_id`, `idempotency_key_hash` | internal tenant/resource identifiers | duplicate applies publish `result=duplicate` |
| `connector.event.rejected` | connector inbound API/processor | security audit, connector health dashboard, support/admin projection | `connector_id`, `reason`, `schema_version`, `raw_body_hash`, `request_id` | no tenant label unless verified | never includes raw payload or unverified tenant |
| `integration.outbox.dispatched` | outbox dispatcher | support/admin projection, downstream consumer health, alert evaluator | `tenant_id`, `event_id`, `event_type`, `target_kind`, `attempt_no`, `result`, `error_code`, `latency_ms` | internal tenant/resource identifiers | failed dispatch creates attempt row before publish |
| `integration.event.replay-requested` | replay route | security audit, support/admin projection, replay worker | `tenant_id`, `source`, `source_event_id`, `actor_id`, `reason_code`, `original_idempotency_key_hash`, `approval_ids` | protected admin action | publish failure aborts replay request |
| `integration.cutover.phase-changed` | cutover route | release dashboard, support/admin projection, audit search | `tenant_id`, `environment`, `from_phase`, `to_phase`, `evidence_ids`, `rollback_deadline_at`, `actor_id` | protected admin/release action | publish failure aborts phase change |
| `integration.cutover.mismatch-detected` | cutover comparator | release dashboard, alert evaluator, support/admin projection | `tenant_id`, `environment`, `phase`, `evidence_type`, `expected_hash`, `actual_hash`, `sample_window` | internal tenant/hash data | P0 alert; phase cannot advance |

Production publisher behavior:

1. Use V2-051 publisher helper inside the local transaction.
2. Check tenant context, service identity, producer capability, active schema, PII policy, payload validation, and publish idempotency.
3. Store event, schema hash, payload hash, causation/correlation, and partition sequence before dispatch.
4. Do not dispatch before commit.

Event schema evolution:

- Version `1` is the initial version for each event.
- Additive optional fields require a minor schema registry update and consumer compatibility proof.
- Required field removal, PII class escalation, or semantic changes require a new major schema version and dual-publish or migration evidence.
- Consumer lag and error metrics are required for every consumer named above before production emit.

## State Machines

### Tenant Integration Config

`tenant_integration_config.status` controls operational availability only. It must never contain cutover/runtime values.

| Status | Allowed Transitions | Guard | Side Effects |
|---|---|---|---|
| `draft` | `verifying`, `revoked`, `decommissioned` | config row exists with no accepted canary | no adapter calls except validation reads |
| `verifying` | `enabled`, `maintenance`, `revoked`, `decommissioned` | connector and ERP canaries complete | publish invalidation and verification result |
| `enabled` | `maintenance`, `suspended`, `revoked`, `decommissioned` | config version match | adapter calls allowed per flags and cutover phase |
| `maintenance` | `enabled`, `suspended`, `revoked` | reason; approval if over 24 hours | fail new mutating ERP calls |
| `suspended` | `enabled`, `revoked`, `decommissioned` | suspension approval | fail all adapter calls except health/evidence |
| `revoked` | `draft`, `decommissioned` | new credentials and new config version required | purge caches; block credential decrypt |
| `decommissioned` | terminal | retention plan | block all adapter calls |

Legal `status` and `cutover_phase` combinations:

| Status | Legal Cutover Phases | Operational Meaning |
|---|---|---|
| `draft` | `legacy_primary_core_off` | config is incomplete; no connector inbound or ERP adapter calls |
| `verifying` | `legacy_primary_core_off`, `legacy_primary_core_shadow` | canary reads and signing checks only |
| `enabled` | any non-terminal cutover phase, plus `bridge_retired` for migrated tenants | operations follow flags, adapter registry, and one-writer rule |
| `maintenance` | current phase frozen | health/evidence reads only; no new mutating ERP calls |
| `suspended` | current phase frozen | all adapter calls fail except support health/evidence reads |
| `revoked` | current phase frozen until re-provisioned | secret decrypt and connector inbound fail closed |
| `decommissioned` | `bridge_retired` only after retention evidence | all integration operations disabled |

Illegal combinations are build-time and migration failures. Examples: `status='cutover_shadow'`, `status='cutover_primary'`, `status='bridge_readonly'`, `cutover_phase='enabled'`, and any `draft` config outside `legacy_primary_core_off`.

Migration/backfill rules for legacy overlapping states:

| Legacy Status | New Status | New Cutover Phase | Required Evidence |
|---|---|---|---|
| `provisioning` | `draft` if no canary, else `verifying` | `legacy_primary_core_off` | config row hash and canary status |
| `cutover_shadow` | `enabled` | `legacy_primary_core_shadow` | shadow read parity evidence |
| `cutover_primary` | `enabled` | `core_primary_bridge_shadow` | one-writer lock evidence |
| `bridge_readonly` | `enabled` | `bridge_readonly_replay` | pending event drain/replay evidence |

If required migration evidence is missing, backfill sets `status='maintenance'`, keeps the safest known `cutover_phase`, disables mutating flags for the tenant, emits `integration.config.updated`, and creates a release-blocking evidence gap.

### Integration Outbox Event

| State | Allowed Transitions | Guard |
|---|---|---|
| `pending` | `claimed`, `quarantined` | schema registered and tenant enabled |
| `claimed` | `delivering`, `retry_wait`, `dead` | lease owner valid |
| `delivering` | `acknowledged`, `retry_wait`, `dead` | idempotency persisted |
| `retry_wait` | `pending`, `dead` | retry due and attempts remain |
| `acknowledged` | terminal except replay child job | response hash recorded |
| `quarantined` | `pending`, `dead` | schema/payload issue fixed |
| `dead` | `pending` through admin replay only | reason, capability, original key |

### Connector Inbound Event

| State | Allowed Transitions | Guard |
|---|---|---|
| `received_unverified` | `accepted`, `rejected` | signature, timestamp, nonce, tenant mapping |
| `accepted` | `processing`, `duplicate_accepted` | idempotency created or found |
| `processing` | `applied`, `retry_wait`, `dead` | tenant context and schema valid |
| `retry_wait` | `processing`, `dead` | retry due |
| `applied` | terminal | source mutation completed |
| `duplicate_accepted` | terminal | existing same-hash idempotency row |
| `rejected` | terminal | invalid signature, schema, scope, or hash |
| `dead` | `processing` via admin replay only | replay capability and tenant enabled |

### Cutover Phase

`tenant_integration_config.cutover_phase` controls runtime writer/cutover only. It must never control whether credentials are revoked, a tenant is suspended, or a config is decommissioned.

| Phase | Next Phases | Required Evidence |
|---|---|---|
| `legacy_primary_core_off` | `legacy_primary_core_shadow` | legacy health, ledger snapshot, resolver parity |
| `legacy_primary_core_shadow` | `dual_emit_compare`, `legacy_primary_core_off` | shadow reads match, no Core ERP writes |
| `dual_emit_compare` | `core_primary_bridge_shadow`, `legacy_primary_core_shadow` | payload hashes match; target tenant DLQ zero |
| `core_primary_bridge_shadow` | `bridge_readonly_replay`, `legacy_primary_core_shadow` | one-writer lock and rollback drill |
| `bridge_readonly_replay` | `bridge_retired`, `core_primary_bridge_shadow` | legacy pending events drained or replayed |
| `bridge_retired` | terminal | retention and audit evidence stored |

ERP dual writes are forbidden in every phase.

## Background Jobs and Async Work

| Job | Trigger | Payload | Retry Policy | Idempotency Key | Timeout | Dead Letter | Manual Recovery |
|---|---|---|---|---|---:|---|---|
| `tenant-config-cache-invalidator` | config write/revoke | tenant, environment, version | 3 attempts then alert | tenant/version | 10s | alert only | rerun invalidation |
| `integration-outbox-dispatcher` | due outbox event | `event_id` only | 1m, 5m, 30m, 2h, 12h, max 10 | event key | 30s | `dead` | admin replay |
| `connector-inbound-processor` | accepted event | event row ID only | 30s, 2m, 10m, 1h, max 8 | connector event ID | 60s | `dead` | replay after fix |
| `erp-credential-rotation-verifier` | rotation | tenant and versions | every 5m until expiry | new version | 15s | force maintenance | security rollback/revoke |
| `tenant-integration-reconciler` | hourly/cutover | tenant and cursor | bounded hourly | cursor hash | 10m | checkpoint blocked | rerun from checkpoint |
| `connector-dlq-drain` | approved replay | DLQ ID and approval IDs | none automatic | DLQ ID | 5m | remains DLQ | manual analysis |
| `cutover-shadow-comparator` | shadow phase | tenant, phase, sample | every 15m | tenant/phase/window | 10m | phase cannot advance | release review |

Worker payloads contain object IDs, not full business payloads. Workers reload the row, derive tenant from persisted state, compare payload assertions, enter tenant context, and clear context in `finally`.

## Permissions Matrix

| Action | Allowed Actor and Capability | Tenant Source | Object Predicate | High-Risk Controls | Denied Actors and Tests | Audit Event |
|---|---|---|---|---|---|---|
| Read integration health | tenant owner or platform support with `integration.config.read` | path tenant plus membership/case | config tenant equals actor/case tenant | none for health-only | unrelated tenant, no case | `integration.health.read` |
| Write integration config | platform admin with `integration.config.write` | path tenant plus case | target tenant exists and case permits change | reason; step-up for credential fields | tenant owner direct write, stale step-up, wrong version | `integration.config.updated` |
| Verify connector | platform admin or integration worker with `integration.verify.run` | path tenant plus config | config tenant equals path | reason in production | cross-tenant path spoof | `integration.verify.started`, `integration.verify.completed` |
| Revoke credentials | security/platform admin with `integration.credential.revoke` | path tenant plus config | config tenant equals path | step-up, two-person in production, incident/case | single approver, tenant owner, wrong tenant | `integration.credential.revoked` |
| Rotate connector secret | security/platform admin with `integration.credential.rotate` | path tenant plus config | old version matches expected | step-up, two-person, window <= 24h | missing approval, extended window | `integration.connector-secret.rotated` |
| Receive connector event | connector app with valid HMAC | connector credential mapping | mapped tenant equals body tenant | nonce/timestamp replay check | invalid signature, body tenant spoof | `connector.event.received` |
| Process connector event | system worker | event ledger row | event tenant equals context | idempotency required | job payload tenant spoof | `connector.event.applied` |
| Dispatch outbox event | system worker | event row | event tenant equals context | lease and idempotency | expired lease, tenant revoked, schema missing | `integration.outbox.dispatched` |
| Replay dead event | admin with `integration.events.replay` | ledger row plus path tenant | row tenant equals path | step-up, reason, original key, production two-person | customer/operator, wrong tenant, non-dead without approval | `integration.event.replay-requested` |
| Change cutover phase | release owner with `integration.cutover.write` | config and evidence rows | evidence tenant equals target | step-up, release approval, rollback owner | missing evidence, illegal transition | `integration.cutover.phase-changed` |
| Cross-tenant aggregate health | platform SRE with `integration.fleet.read` | platform context | aggregate only | redaction | support without fleet capability | `integration.fleet.read` |

## Security and Privacy

The native connector controls below apply only if a later accepted spec/ADR reopens ERPNext/Frappe connector scope.

- Connector inbound auth uses HMAC-SHA256 over exact raw body plus timestamp and nonce. Verification occurs before JSON parsing.
- Platform derives tenant from `connector_id` and secret version, then compares body tenant.
- Connector nonce storage is a security dependency. If nonce read/write is unavailable after signature verification, connector inbound fails closed with `connector.nonce_store_unavailable`; it must not accept events by relying on timestamp alone.
- Core-to-Frappe calls use HTTPS outside local/CI and approved credentials scoped to `Quickmart Bridge`.
- Mutating connector methods require `Idempotency-Key`, `X-Platform-Command-ID`, timestamp, and platform signature or authenticated ERP API token.
- Connector hooks must not register Stock Ledger Entry hooks in this spec.
- Secrets are encrypted, excluded from fixtures, and never logged.
- Dual secret verification expires automatically and cannot exceed 24 hours.
- Interactive admin pools do not receive database `BYPASSRLS`.
- Adapter allowlists redact ERP fields before returning/logging payloads.
- Event payloads follow V2-051 PII classification. PII-bearing events cannot go to unclassified logs or analytics.

## Failure Modes

The native ERPNext/Frappe failure modes below are retained for future-reference only. They do not authorize current native connector implementation.

| Failure | Expected Behavior | Recovery | Required Test |
|---|---|---|---|
| L1 cache stale after revoke | DB status or revoke marker blocks decrypt before adapter call | flush cache and rerun canary | warm L1 revoke test |
| Redis unavailable | Resolver reads DB and fails closed on revoked status | alert; degraded latency | Redis outage test |
| DB unavailable | readiness fails; no stale mutating config use | remove instance from traffic | dependency test |
| Secret decrypt failure | no ERP call; `secret.decrypt_failed` | security/SRE alert | decrypt failure test |
| Duplicate connector event | duplicate success with no mutation | inspect ledger | duplicate event test |
| Invalid connector signature | reject before parse | alert on spike | raw-body negative tests |
| Out-of-order connector event | ledger stored; domain transition validates or dead-letters | reconciliation/domain repair | out-of-order fixtures |
| Frappe backlog over cap | new events route to DLQ and P1 alert | drain or pause connector | backlog cap test |
| ERP read timeout | retry within budget, then `erp.timeout` | breaker/degraded status | timeout test |
| ERP command timeout after ERP success | replay uses same logical command to recover same ERP reference | reconcile ledger | lost response test |
| Circuit open | fail fast except single health probe | half-open after cooldown | breaker test |
| Worker tenant spoof | reload row rejects mismatch before context | audit and alert | spoofed job test |
| Worker crash after ERP command | recover through command ledger and idempotency | replay/reconcile | crash injection |
| Audit write failure | protected mutation aborts | restore audit path | audit failure test |
| Cutover mismatch | phase cannot advance | release triage | mismatch test |
| Rollback after Core primary | previous writer replays only unacknowledged events through shared idempotency | rollback drill | cutover rollback E2E |

## Edge Cases

- Connector clock skew over five minutes.
- Nonce replay inside and after nonce retention.
- Tenant status changes while an event is leased.
- Old connector flushes during secret rotation.
- ERPNext returns HTTP 200 with malformed JSON or missing document name.
- Frappe bench update disables connector permissions.
- `config_version` changes between resolver lookup and adapter command.
- Same event ID emitted by two tenants.
- Event schema version exists but payload hash mismatches.
- Cutover rollback while a replay job is still leased.
- BYO read-only import row maps to canonical entities that changed since import extraction.

## UI/UX Requirements

These display contracts are future-reference only and must not block current BYO ERP work.

V2-002 owns no direct UI, but it owns the support/admin visibility contract that consuming surfaces must implement before production support. The exact consuming UI/admin/support spec IDs remain blocked until Product and Platform Support assign owners.

| Display Contract | Data Source | Required States | Required User-Facing Safety Behavior | Acceptance Test |
|---|---|---|---|---|
| Integration health summary | `GET /v1/admin/tenants/{tenant_id}/integration` | `status`, `cutover_phase`, `config_version`, `last_verified_at`, `health` | show maintenance/suspended/revoked distinctly; never show secret values | owner surface renders every status and phase fixture |
| Connector lag and inbound status | event list API plus metrics projection | accepted, duplicate, rejected, dead, lag seconds | rejected/dead rows show stable reason and support case link | fixture with one dead event displays replay eligibility |
| Outbox lag and DLQ | event list API plus `integration_outbox_depth` | pending, retry_wait, dead, acknowledged | dead rows cannot be replayed without protected-action approval | deny replay control without V2-026 proof |
| Credential rotation window | config response and audit projection | old/new versions, `dual_verify_until`, expired | expired old secret visibly fails and cannot be extended beyond 24 hours | fixture proves no raw secret appears |
| Replay approval state | replay response and audit projection | requested, approved, denied, running, completed, failed | display original idempotency key hash and reason | replay without reason/approval is blocked |
| Cutover phase and rollback deadline | config response plus cutover evidence | all legal phases and rollback deadline | phase advance disabled until evidence rows are unexpired and target DLQ is zero | illegal transition fixture blocks action |
| BYO read-only authority warning | adapter registry and config response | read-only import enabled/disabled | explicit warning that external ERP cannot become checkout/order/inventory authority | BYO fixture displays warning on every import view |

Support/admin surfaces must use masked lookup keys, case-scoped authorization, immutable audit for protected actions, and runbook links for every P0/P1 alert shown to an operator.

## Observability

These observability dashboards, alerts, and runbooks are future-reference only for native ERPNext/Frappe connector reactivation.

### Logs

Structured logs include `request_id`, `trace_id`, allowed `tenant_id`, `tenant_hash`, `environment`, `actor_id`, `connector_id`, `config_version`, `adapter`, `operation`, `event_id`, `idempotency_scope`, `idempotency_key_hash`, `worker_name`, `lease_owner`, `result`, `error_code`, and duration. Logs exclude raw secrets, raw ERP payloads, raw connector payloads, and raw customer PII.

### Metrics

| Metric | Type | Labels | Requirement |
|---|---|---|---|
| `integration_tenant_resolver_lookup_total` | counter | source, cache_layer, result, environment | every resolver call |
| `integration_tenant_resolver_latency_seconds` | histogram | cache_layer, environment | p95 thresholds |
| `integration_erp_call_total` | counter | adapter, operation_group, result, environment | adapter outcomes |
| `integration_erp_call_latency_seconds` | histogram | adapter, operation_group, result, environment | read/write separation |
| `integration_erp_circuit_open_total` | counter | adapter, operation_group, environment | breaker open transition |
| `integration_outbox_events_total` | counter | event_type, status, environment | state transitions |
| `integration_outbox_depth` | gauge | status, environment | depth by state |
| `integration_outbox_lag_seconds` | histogram | event_type, environment | creation to ack |
| `connector_inbound_events_total` | counter | event_type, result, environment | accepted/duplicate/rejected/dead |
| `connector_signature_failures_total` | counter | reason, environment | no tenant label |
| `integration_worker_tenant_context_errors_total` | counter | worker_name, environment | P0 on non-zero |
| `integration_cutover_mismatch_total` | counter | phase, evidence_type, environment | P0 in production |
| `integration_setup_funnel_total` | counter | step, result, environment | connector setup, verification, rotation, revoke, and first successful event |
| `integration_event_consumer_lag_seconds` | histogram | event_type, consumer, environment | consumer lag for each V2-002 event consumer |
| `integration_event_consumer_errors_total` | counter | event_type, consumer, error_code, environment | consumer processing failures |
| `integration_replay_requests_total` | counter | source, result, environment | replay approval and execution outcomes |
| `integration_retention_purge_total` | counter | artifact, result, environment | purge/archive job results |

### Traces

Required spans: `tenant.resolve`, `tenant.config.decrypt`, `erp.adapter.call`, `integration.outbox.insert`, `integration.outbox.dispatch`, `connector.event.verify`, `connector.event.persist`, `connector.event.apply`, `worker.with_tenant`, and `cutover.compare`.

### Dashboards

| Dashboard | Owner | Panels | Alert Route | Runbook Artifact |
|---|---|---|---|---|
| Integration Spine Health | Platform/SRE | resolver rate/latency, ERP call latency/error, circuit breaker state, worker tenant context errors | platform-oncall P0/P1 | `runbooks/integration-spine-health` gate artifact |
| Connector Operations | Integrations | connector accepted/duplicate/rejected/dead counts, Frappe backlog/DLQ, setup funnel, credential rotation windows | integrations-oncall P1/P2; security-oncall for signature spikes | `runbooks/frappe-connector-ops` gate artifact |
| Event and Consumer Health | Platform/SRE plus V2-051 event owner | outbox depth/lag, consumer lag/error by event type, DLQ and replay counts | platform-oncall P1; consumer owner on sustained lag | `runbooks/integration-events-consumers` gate artifact |
| Cutover and Rollback | Platform/SRE release owner | phase distribution, mismatch count, rollback deadlines, evidence expiry, target DLQ zero check | release-oncall P0/P1 | `runbooks/integration-cutover-rollback` gate artifact |

Dashboard production acceptance requires owner, alert route, and runbook artifact URI in the production gate evidence. A dashboard without an owner and runbook cannot satisfy acceptance.

### Alerts

- P0 to platform-oncall: any `integration_worker_tenant_context_errors_total` increase in production; runbook `runbooks/integration-spine-health`.
- P0 to release-oncall: any `integration_cutover_mismatch_total` increase in `core_primary_bridge_shadow` or later; runbook `runbooks/integration-cutover-rollback`.
- P0 to platform-oncall and security-oncall: audit failure for revoke, replay, credential rotation, or cutover phase change; runbook `runbooks/protected-integration-actions`.
- P1 to platform-oncall: outbox p95 lag over 120 seconds for 10 minutes; runbook `runbooks/integration-events-consumers`.
- P1 to integrations-oncall and security-oncall: connector rejected signature count over 20 in 5 minutes; runbook `runbooks/frappe-connector-ops`.
- P1 to integrations-oncall: ERP circuit breaker remains open over 15 minutes; runbook `runbooks/frappe-connector-ops`.
- P1 to integrations-oncall: Frappe active outbox rows exceed 40,000 for one tenant; runbook `runbooks/frappe-connector-ops`.
- P2 to platform-oncall: resolver Redis hit rate below 50 percent for 15 minutes while DB is healthy; runbook `runbooks/integration-spine-health`.

## Testing Plan

The test plan below is future-reference only for native ERPNext/Frappe connector reactivation. Current BYO ERP verification is owned by V2-032+ and related BYO specs.

### Unit Tests

- Tenant resolver trusted-source matrix.
- L1/L2 cache, Redis miss, DB miss, pubsub invalidation, Redis reconnect, single-flight, revocation fast path.
- V2-004 canonical request hash and key-reuse behavior for integration scopes.
- Connector HMAC raw-body verification, timestamp skew, nonce replay, and dual-secret windows.
- Connector nonce store outage and eviction fail closed before ledger acceptance.
- Adapter retry, budget, timeout, circuit, half-open, and malformed JSON.
- State transitions for config status, cutover phase, outbox, and connector inbound, including illegal status/phase enum combinations.
- Canonical request hash fixtures for admin config write and connector inbound body.

### Integration Tests

- Postgres RLS isolates tenants with same idempotency key and connector event ID.
- `withTenant` sets and clears transaction-local tenant context.
- Outbox insert and source mutation commit atomically.
- Dispatcher lease compare-and-set prevents duplicate delivery.
- Redis invalidation updates resolver output after version change.
- Connector endpoint verifies signature before parsing and rejects tenant mismatch.
- Frappe bench installs DocTypes with `Quickmart Bridge` permissions and no forbidden hooks.
- Retention/archive/purge jobs remove payload/body fields while preserving required hashes, statuses, audit references, and replay-window constraints.
- Status/cutover migration backfill maps legacy overlapping states or forces maintenance when evidence is missing.

### E2E Tests

- Provision staging connector, verify connection, process one inbound event, dispatch one outbound command fixture, and inspect ledgers.
- Rotate connector secret, prove old/new signatures during window, then old signature fails after expiry.
- Revoke credentials while workers have leased events; workers stop before ERP calls and events remain replayable.
- Force ERP timeout after successful command and prove replay returns same ERP reference.
- Execute cutover shadow comparison, block on mismatch, advance after matching evidence, and run rollback drill.
- Run assisted BYO read-only import fixture into canonical backend without enabling external checkout authority.
- Render consuming support/admin display fixtures for health, lag, DLQ, credential rotation, replay approval, cutover, and BYO read-only authority warning after the owner decision is closed.

### Contract Tests

- OpenAPI fixtures for admin/setup and connector inbound endpoints.
- V2-051 JSON schema fixtures for all V2-002 event types.
- Event consumer contract fixtures proving producer, consumer, payload schema, PII class, error behavior, consumer lag metric, and consumer error metric for every V2-002 event.
- Adapter fixtures for success, retryable failure, terminal failure, malformed response, and idempotent replay.
- Frappe whitelisted method fixtures proving required idempotency headers and command IDs.

### Permission and Security Tests

- Every permission matrix row has allow and deny tests.
- Cross-tenant path spoof denies without existence leak.
- Platform support without case cannot view tenant detail.
- Connector body tenant mismatch fails even with valid signature for another tenant.
- Replay, revoke, rotate, and cutover fail without V2-026 protected-action proof.
- Logs and traces pass credential and raw payload redaction scans.
- Support/admin read tests prove case-scoped authorization, masked lookup keys, and no tenant existence leak.

### Concurrency and Crash Tests

- Concurrent resolver cache miss performs one DB fetch.
- Two dispatchers racing one event produce one winner.
- Worker crash after ERP command recovers through ledger and idempotency.
- Duplicate connector event arrives while first attempt is in progress.
- Config version changes during adapter call; subsequent call observes new version.

### Migration and Cutover Tests

- Forward migration creates tables, constraints, indexes, RLS, and enum checks.
- Safe-disable path prevents new adapter calls without deleting ledgers.
- Backfill from old Bridge ledger is resumable by tenant and validates counts/hash totals.
- Cutover phase changes require evidence and cannot skip phases.
- Production gate artifact validation rejects missing owner, approver, URI, hash, expiry, rollback deadline, runbook, or support owner fields.

## Acceptance Criteria

- [ ] V2-004 shared `idempotency_record` is used for all V2-002 idempotency scopes.
- [ ] V2-002 tables, indexes, constraints, RLS policies, and Redis key conventions exist or are mapped to existing equivalents with tests.
- [ ] Admin/setup and connector inbound endpoints satisfy the OpenAPI components, canonical hash fixtures, body size limits, version compatibility behavior, error envelopes, and negative auth tests in this spec.
- [ ] V2-051 event schemas exist for every V2-002 event with producer, consumer, payload schema, PII class, schema evolution rule, consumer lag metric, consumer error metric, and synthetic example.
- [ ] `tenant_integration_config.status` and `tenant_integration_config.cutover_phase` use non-overlapping enums, legal-combination checks, transition guards, and migration/backfill tests.
- [ ] Retention, archive, purge, legal hold, and replay-window tests cover every idempotency scope, ledger, checkpoint, cutover evidence artifact, and audit reference listed in this spec.
- [ ] `erpnext_frappe_native` remains future-disabled; no live-write adapter is enabled by current V2 scope.
- [ ] BYO-ERP Phase 1 import/read-only sync cannot become checkout authority; runtime tests reject BYO `invokeWhitelistedCommand`, reservation, checkout, invoice, refund, tax, payment, and stock-authority paths.
- [ ] Future connector DocTypes, hooks, scheduler jobs, and permissions match this contract in a live Frappe test bench only after native scope is reopened.
- [ ] Future Frappe staging bench evidence artifact names bench version, connector package version, fixture set version, evidence URI/hash, approver, observation time, and expiry only after native scope is reopened.
- [ ] No connector hook makes inline HTTP calls during ERP document transactions.
- [ ] Every integration mutation, connector event, worker replay, and cutover command uses persisted idempotency.
- [ ] Worker tenancy tests prove no tenant-scoped query runs outside tenant context.
- [ ] Outbox and inbound duplicate, retry, DLQ, and replay paths pass unit, integration, and E2E tests.
- [ ] Connector nonce store outage and eviction tests prove fail-closed behavior.
- [ ] Protected admin actions emit audit events and require V2-026 controls.
- [ ] V2-051 event schemas and producer capabilities are active before production emit.
- [ ] Support/admin display contract has assigned owning spec IDs and tests for health, lag, DLQ, credential rotation, replay approval, cutover, and BYO authority warning displays.
- [ ] Dashboards and alerts exist with the metric names above, owner, on-call route, threshold, privacy labels, and runbook artifact URI.
- [ ] Feature flags are registered default-off with owner, disable semantics, emergency rollback SLA, and support communication rule.
- [ ] Cutover cannot advance without evidence rows, zero unresolved target DLQ, and rollback drill evidence.
- [ ] Production gate artifact validation passes for every required gate; a `remaining_gates.md` reference alone is not sufficient evidence.

## Production Gate Evidence Artifacts

Production gate evidence artifacts in this section are future-reference only. They are not current V2 implementation blockers and must not be required for BYO ERP manual import/reconciliation.

Each production gate must be represented as a machine-checkable artifact row. External documents may be linked, but the row below is the acceptance contract.

| Field | Required Semantics |
|---|---|
| `gate_id` | stable ID, for example `V2-002-GATE-V2-051-events` |
| `spec_id` | `V2-002` |
| `tenant_id` / `environment` | target tenant and environment, or `global` when registry-wide |
| `artifact_type` | one of `release_baseline`, `api_baseline`, `protected_action_registry`, `feature_flag_registry`, `route_compatibility`, `event_schema_registry`, `retention_registry`, `frappe_staging_bench_evidence`, `domain_command_contract`, `cutover_evidence`, `dashboard_runbook`, `support_surface_assignment` |
| `artifact_uri` | immutable evidence URI; mutable docs are not sufficient |
| `artifact_hash` | SHA-256 of the artifact or artifact manifest |
| `owner_team` | accountable owner team |
| `producer_actor_id` | actor or automation that produced evidence |
| `approver_actor_id` | different eligible approver where required |
| `approval_role` | release, security, privacy, integrations, support, or domain owner |
| `approved_at` / `expires_at` | approval time and evidence expiry |
| `rollback_owner` / `rollback_deadline_at` | required for flags, routes, mutating commands, and cutover |
| `runbook_uri` | required for dashboards, alerts, rollout, and rollback |
| `evidence_status` | `pending`, `accepted`, `expired`, `rejected`, or `superseded` |

Required gates before any production enablement:

| Gate ID | Owner | Required Artifact Type | Blocks |
|---|---|---|---|
| `V2-002-GATE-V2-001-release` | Platform/SRE | `release_baseline` | all production deploy |
| `V2-002-GATE-V2-004-api` | Platform/SRE | `api_baseline` | route, RLS, worker, and idempotency implementation |
| `V2-002-GATE-V2-026-protected-actions` | Security | `protected_action_registry` | replay, revoke, rotation, credential-bearing config write, DLQ drain, cutover |
| `V2-002-GATE-V2-048-flags` | Platform/SRE | `feature_flag_registry` | any tenant rollout or emergency disable |
| `V2-002-GATE-V2-050-routes` | Platform/SRE | `route_compatibility` | externally callable routes and generated clients |
| `V2-002-GATE-V2-051-events` | Event platform owner | `event_schema_registry` | production event emission and consumer processing |
| `V2-002-GATE-V2-052-retention` | Security/Privacy | `retention_registry` | production retention, purge, archive, support access, and audit payloads |
| `V2-002-GATE-frappe-staging` | Integrations | `frappe_staging_bench_evidence` | connector package promotion |
| `V2-002-GATE-runtime-identity` | Platform/SRE | `release_baseline` | production route/worker enablement |
| `V2-002-GATE-support-surfaces` | Product/Support | `support_surface_assignment` | production support and any UI-dependent acceptance |
| `V2-002-GATE-domain-commands` | Owning domain specs | `domain_command_contract` | mutating ERP commands |
| `V2-002-GATE-cutover-tenant` | Release owner | `cutover_evidence` | tenant cutover phase advance |

`remaining_gates.md` can be used only as a human checklist if every checklist item also has an accepted artifact row with the schema above.

## Rollout Plan

1. Keep all V2-002 feature flags default-off and register disable semantics, owners, on-call routes, and rollback SLAs in V2-048.
2. Ship expand-only schema for V2-002 tables and read-only resolver code only after the V2-004 API/RLS/idempotency baseline artifact is accepted.
3. Register V2-002 capabilities, protected-action rows, route metadata, event schema files, retention classes, dashboards, and runbooks in their owning systems.
4. Backfill tenant integration config from old Bridge records in staging and validate versions, connector IDs, secret refs, status mapping, cutover phase mapping, retention policy, and evidence gaps.
5. If native scope is reopened, deploy connector app to staging Frappe with events disabled and produce the Frappe staging bench evidence artifact with bench version, package version, fixture set, URI, hash, approver, and expiry.
6. Enable resolver shadow mode in staging without ERP writes.
7. Enable connector inbound loopback in staging and replay duplicates, nonce outage, schema unknown, payload hash mismatch, and body-too-large fixtures.
8. Enable adapter shadow reads and compare sanitized ERP read outputs.
9. Assign consuming UI/admin/support owner specs and pass display fixtures before production support or UI-dependent acceptance.
10. If native scope is reopened, enable one internal production tenant for read-only health and connector inbound only after release, route, event, retention, dashboard, support, and Frappe staging gates pass.
11. Enable mutating adapter commands only after owning domain command specs pass and `integration.adapter_mutating_commands.enabled` has an accepted rollback artifact.
12. Move tenants through cutover phases one tenant at a time with unexpired evidence rows, zero unresolved target DLQ, rollback drill evidence, rollback owner, and rollback deadline.
13. Roll back by tenant by setting `status='maintenance'` or reverting to the previous legal `cutover_phase`, disabling flags, stopping new leases, keeping ledgers, and replaying only unacknowledged events through shared idempotency.

## Implementation Notes

- Runtime may be TypeScript/Fastify Bridge compatibility code, Go Core modules, or both during cutover.
- Adapter interface should be small and command-oriented. Domain specs register command names and payload schemas.
- Use database transactions for source mutation plus outbox insert.
- Do not emit provider or ERP side effects before commit.
- Store raw connector bodies only if retention/privacy specs classify and encrypt them; default is hash plus parsed payload.
- Build lint must reject direct ERP HTTP clients and direct tenant table queries outside the adapter/tenant context package.
- V2-002 routes that require unavailable V2-026 rows must return fail-closed step-up/registration errors instead of permitting unprotected mutations.

## BLOCKED DECISIONS

| ID | Owner | Required Decision | Engineering Gate |
|---|---|---|---|
| `BD-V2-002-001-runtime-service-identity` | Platform/SRE | Select the production runtime profile (`bridge_compat_service`, `core_module`, or `internal_integration_service`) and register the exact route and worker service identities, deployment unit, compatibility matrix, and rollback command. | Blocks any production V2-002 route, worker, connector inbound, or adapter enablement. Staging contract tests may run against all profiles, but production gate `V2-002-GATE-runtime-identity` must be accepted first. |
| `BD-V2-002-002-support-ui-owner` | Product/Support with Platform/SRE | Assign exact consuming UI/admin/support spec IDs and owners for integration health, lag, DLQ, credential rotation, replay approval, cutover, and BYO read-only authority warning displays. | Blocks production support readiness, UI-dependent acceptance criteria, and tenant rollout beyond internal read-only canary. Production gate `V2-002-GATE-support-surfaces` must be accepted first. |
| `BD-V2-002-003-retention-registry-binding` | Security/Privacy | Bind every V2-002 table, event, log, trace, audit payload, evidence artifact, and support projection to accepted V2-052 retention/privacy classes, including legal hold and erasure/export eligibility. | Blocks production retention, purge, archive, support access, event emission, and audit payload approval. Production gate `V2-002-GATE-V2-052-retention` must be accepted first. |
| `BD-V2-002-004-domain-command-ownership` | Owning domain specs with Integrations | Approve each mutating ERP command schema, business-state transition, compensation behavior, and replay semantics before `invokeWhitelistedCommand` is enabled for that domain. | Blocks `integration.adapter_mutating_commands.enabled` for that command and any production ERP write. Production gate `V2-002-GATE-domain-commands` must be accepted first. |

## Open Questions

No product behavior question is resolved by inference in this spec. The blocked decisions above remain open engineering gates and prevent any claim that V2-002 is production-ready.

Future production gates remain for release evidence, API/RLS/idempotency baseline, protected-action registry rows, event schema activation, retention/privacy registry rows, feature flags, route/version compatibility, Frappe staging evidence, runtime/service identity selection, support surface assignment, per-tenant cutover evidence, and domain command ownership. They are not current BYO ERP blockers.

## Definition of Done

- This paused reference is not implemented in current V2 scope and does not block BYO ERP work.
- If native scope is reopened, V2-002 resolver, adapter, connector event, outbox, worker tenancy, security, observability, rollout, and cutover tests must pass in CI.
- If native scope is reopened, all V2-002 routes, events, flags, protected actions, retention classes, dashboards, alerts, and support display contracts must be represented in the owning registries through accepted gate artifacts.
- If native scope is reopened, staging Frappe bench evidence must prove connector install, exact bench/package/fixture versions, signature verification, duplicate handling, credential rotation, revoke fail-closed behavior, replay, and rollback.
- A future production release cannot enable mutating ERP commands until owning domain specs prove command schema, state machine, and compensation behavior.
- Future production enablement remains false until every production gate artifact listed in this spec is accepted and unexpired. A `remaining_gates.md` link without accepted artifact rows does not satisfy future Definition of Done.
