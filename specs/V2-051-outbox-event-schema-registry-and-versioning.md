spec_id: V2-051
title: V2-051: Outbox Event Schema Registry and Versioning
contract_status: Blocked - MVP payload owner decision required
delivery_status: BLOCKED_CONTRACT_DECISION
worktree_contract: docs/specs/00-phase1-workflow-map.md#worktree-execution-contract
production_enablement_status: Blocked
source_v2_spec: specs_v2/V2-051-outbox-event-schema-registry-and-versioning.md
worker_source: not_applicable_existing_ready_spec
generated_at: 2026-06-13

# V2-051: Outbox Event Schema Registry and Versioning

## Status

Blocked for implementation until the `BLOCKED DECISION` on exact MVP payload schemas and owner specs is resolved. Registry mechanics in this spec are implementable, but no MVP event version may be activated and this spec must not be treated as production-ready while that decision remains open.

MVP classification: Core foundation. This spec is required before production implementations of order, payment, delivery, notification, audit, search projection, export, and integration event flows.

## Owner

Platform/SRE owner.

Required reviewers: backend platform owner, security owner, privacy/compliance owner, QA/observability owner, and each producer/consumer service owner that registers an event.

## Summary

This spec defines the production contract for Zapna's Postgres-backed transactional outbox, event schema registry, schema versioning rules, consumer registration, replay, dead-letter handling, idempotency keys, ordering and partitioning, PII classification, compatibility tests, audit evidence, metrics, and rollout.

The registry is not a generic publish/subscribe system. It is a strict contract boundary for durable domain events emitted after a local business transaction commits. Producers may emit only registered `(event_type, schema_version)` pairs. Consumers may handle only explicitly accepted versions. Producer-side denials are audit-only rejected-publish records with no outbox row; dispatcher and consumer failures for persisted events fail closed into a dead-letter workflow with audit evidence.

## Problem

Outbox rows drive side effects that are not safe to infer from unversioned JSON payloads: notifications, ERP sync, audit rows, search projections, ledgers, refunds, delivery workflows, support exports, and admin dashboards. Rolling deploys can leave one service publishing a new shape while another service still consumes the old shape. Without a registry, a consumer can crash, silently drop an event, duplicate a side effect, or write corrupt state to a downstream mirror.

V2-051 closes that gap by making event identity, schema immutability, consumer compatibility, replay behavior, and dead-letter handling executable in CI and observable in production.

## Goals

- Define the authoritative event envelope, registry metadata, outbox tables, delivery tables, dead-letter tables, and replay request tables.
- Require immutable published event schemas and explicit version bumps for any payload-shape or semantic change.
- Enforce producer authorization, tenant context, payload validation, PII classification, and outbox insert inside the source transaction.
- Require each consumer to declare accepted event versions, idempotency scope, ordering needs, PII access, and retry/dead-letter policy.
- Provide compatibility tests for schema changes, consumer coverage, old/new producer coexistence, malformed payloads, unknown versions, duplicate delivery, replay, and ordering gaps.
- Provide concrete migration, rollout, rollback, dashboard, alert, and audit requirements.

## Non-Goals

- No Kafka, Pulsar, NATS, general event bus, provider-specific webhook bus, or workflow engine is introduced by this spec.
- No HTTP API request/response versioning is owned here; that belongs to V2-050.
- No ONDC-specific event catalog is owned here; ONDC specs may reuse the mechanics with a separate namespace after their legal/commercial gates.
- No consumer may treat event order as the only source of truth for money, inventory, tax, refund, or fulfillment decisions.
- No event payload may carry raw secrets, auth credentials, payment instruments, or raw Indian PII.

## Users and Personas

- Platform engineer registering a producer or consumer.
- Service owner reviewing schema evolution and dual-publish rollout.
- Background worker dispatching outbox deliveries.
- SRE replaying or triaging a dead-letter row.
- Security reviewer enforcing producer capability and PII policy.
- QA engineer writing compatibility and replay fixtures.
- Compliance reviewer checking audit, retention, and payload classification.

## Assumptions

- Postgres is the durable source for outbox events, delivery attempts, dead letters, replay requests, and registry snapshots.
- V2-004 supplies the tenant context, request id, stable error envelope, database transaction pattern, RLS baseline, and shared idempotency record contract.
- V2-026 supplies step-up requirements for sensitive administrative replay and dead-letter mutation actions.
- V2-048 supplies the concrete flags named in this spec.
- V2-050 governs synchronous API versioning and generated client compatibility; event schema versions are separate.
- V2-052 supplies the final audit and retention matrix. Until V2-052 is implemented, this spec uses conservative retention defaults.
- Event schemas are stored as JSON Schema Draft 2020-12 compatible with OpenAPI 3.1. Language-specific types and validators are generated artifacts, not the source of truth.

## Dependencies

Upstream implementation dependencies:

- V2-001 for CI jobs, migration execution, generated artifact policy, and production deployment gates.
- V2-004 for tenant context, RLS, transaction boundaries, stable errors, and idempotency records.
- V2-026 for platform-admin step-up and capability checks on replay/dead-letter actions.
- V2-048 for the rollout and kill-switch flags listed in this spec.
- V2-050 for API versioning separation and old-client compatibility rules.

Production enablement and implementation-blocking dependencies:

- V2-052 for final legal retention classes. Conservative defaults in this spec are valid for implementation and staging, but production retention changes require V2-052 signoff.
- `BD-051-001` in this spec must assign named owner specs and exact JSON Schema payload contracts for the eight MVP event versions before implementation readiness can be claimed.

### Release-Cut Build-Start Patch - 2026-06-16

For the first stable release slice with QR and BYO-ERP, build-start readiness is limited to contract scaffolding, CI validation, staging fixtures, and disabled-flag producers/consumers. This patch does not approve production event activation.

Owner mapping for release-cut QR and BYO events is mandatory before merge:

- V2-064 owns all QR event payload semantics, schemas, fixtures, producer allowlists, consumer contracts, replay/DLQ handling, and compatibility tests for `qr.campaign.*`, `qr.touch.*`, `qr.suggestion.*`, `qr.confirmation.*`, `qr.metric.*`, and `qr.audit.*`.
- V2-032 owns BYO ERP profile events, including `byo.erp-profile.*`.
- V2-033 owns BYO ERP source and snapshot ingestion events, including `byo.erp-source.*` and `byo.erp-snapshot.*`.
- V2-035 owns BYO catalog and object mapping events, including `byo.mapping.*`.
- V2-036 owns BYO reconciliation events, including `byo.reconciliation.*`.
- V2-037 owns BYO onboarding and operator audit events, including `byo.onboarding-audit.*`.

Each QR/BYO event required by the release slice must merge only with `contracts/events/<event_type>/v1.schema.json`, `v1.meta.yaml`, positive and negative synthetic fixtures, producer and consumer contract declarations, replay and DLQ behavior, and deterministic backward/forward compatibility tests. Placeholder schemas, ownerless metadata, inferred consumers, generic object payloads, and untested replay/DLQ paths keep the event in draft and block merge to the release branch.

Downstream consumers:

- V2-002, V2-003, V2-011, V2-012, V2-018, V2-023, V2-024, V2-028, V2-030, V2-038, V2-039, V2-040, V2-042, V2-043, V2-047, V2-049, V2-053, V2-056, V2-057, V2-061, V2-062, and any later spec that emits or consumes durable domain events.

## OSS/vendor research and build-vs-fork decision

| Field | Required content |
|---|---|
| Problem area | Transactional outbox, event schema registry, JSON Schema validation, generated event types, consumer compatibility, replay/DLQ handling, and safe event catalogs. |
| Searched repositories/packages/vendors | 2026-06-27 OSS reports: santhosh-tekuri/jsonschema, Ajv, invopop/jsonschema, Watermill, CloudEvents Go SDK, River, OpenTelemetry Go, and Prometheus Go client. |
| Candidates | Use Go JSON Schema validation and Ajv for CI/generated TypeScript fixture validation; use invopop/jsonschema only as scaffold aid; reference Watermill dispatcher/DLQ patterns; use CloudEvents only for optional interop tests. |
| Fork/adapt/build decision | Build Zapna's Postgres-backed outbox, registry, delivery, replay, DLQ, archive, and PII policy internally. OSS validators are dependencies behind registry tooling; generated schemas are never unreviewed authority. |
| Reason for rejecting candidates | Kafka/Pulsar/NATS/general event buses and CloudEvents routing cannot replace Zapna's tenant-scoped Postgres source of truth, idempotency, RLS, PII classification, or owner-spec event contracts. |
| License/legal/security approval | Required before adoption: license/provenance/SBOM/vulnerability review, generated-artifact drift checks, payload privacy review, and SRE operational approval. |
| Abstraction boundary/wrapper requirement | `contracts/events/<event_type>/v<N>.schema.json` and `v<N>.meta.yaml` are source of truth. Generated registries, Go/TypeScript types, catalogs, clients, worker caches, and dashboards are derived artifacts and must not be hand-edited. Each owner spec owns payload semantics, fixtures, producer allowlists, consumers, privacy class, replay/DLQ behavior, and compatibility notes. |
| Rollback/replace plan | `events.outbox.dispatcher.enabled` and `events.outbox.replay.enabled` remain default-off for production rollout. Publisher validation starts validate-only; any downgrade to warning mode requires incident commander and security approval. Existing event, delivery, idempotency, DLQ, replay, and audit rows remain durable during rollback. |
| Test fixture/adaptation plan | Schema immutability, malformed payloads, forbidden PII, generated type compile, consumer accepted-version coverage, replay idempotency, DLQ reason stability, archive restore, and synthetic-only catalog generation. |
| Owner approval evidence | Platform/SRE, backend platform, security, privacy/compliance, QA/observability, and each producer/consumer owner spec. V2-012 is the canonical Razorpay payment owner: business ledger events may stay provider-neutral, but provider-specific webhook/raw-provider events must use Razorpay-owned metadata and must not introduce PhonePe names in new generated registries. |

## Source of Truth and Contract Boundaries

Authoritative sources:

- Event schema source of truth is `contracts/events/<event_type>/v<N>.schema.json` plus `contracts/events/<event_type>/v<N>.meta.yaml`. Generated registries, generated language types, catalogs, worker caches, and dashboards are derived artifacts and cannot override those source files.
- Runtime registry source of truth is `event_schema_registry`, seeded from the generated registry snapshot. A worker may dispatch only when its generated snapshot hash matches the active database snapshot hash.
- Published event source of truth is `outbox_event`. The envelope fields persisted there are the only event envelope fields consumers may trust.
- Consumer delivery source of truth is `outbox_delivery`. Consumer handler logs, downstream projections, and notification state do not replace delivery state.
- Dead-letter source of truth is `outbox_dead_letter`. It records per-consumer failure state for persisted events only.
- Replay source of truth is `outbox_replay_request`. A replay request never mutates the original event payload, schema, event id, tenant, aggregate, partition key, or occurred timestamp.
- Archive source of truth is `outbox_archive_manifest`. Cold storage objects are valid only when their manifest checksum, row count, tenant scope, and legal-hold state match.
- Producer rejection source of truth is `outbox_publish_rejection` plus immutable audit events. Rejections that happen before `outbox_event` insertion do not create delivery or dead-letter rows.

Ownership rules:

- Platform/SRE owns registry mechanics, database tables, helper libraries, dispatcher, replay worker, retention archiver, metrics, dashboards, and runbooks.
- The owner service in each event metadata file owns payload semantics, producer allowlist, consumer contracts, fixtures, compatibility notes, rollout notes, and support runbook links.
- Security owns service identity, capability naming, RLS approval, step-up enforcement, and break-glass denial by default.
- Privacy/compliance owns PII classification, retention class approval, legal-hold behavior, and any future payload-inspection path.
- QA/observability owns deterministic fixture suites, compatibility tests, fault-injection tests, dashboard checks, and alert route verification.

Read/write paths:

- Writes to `event_schema_registry` occur only through deployment snapshot sync from generated artifacts.
- Writes to `outbox_event` occur only through the publisher helper inside the local source transaction.
- Writes to `outbox_delivery` occur only through the materializer, dispatcher, lease reaper, replay worker, or migration/backfill jobs named in this spec.
- Writes to `outbox_dead_letter` occur only from dispatcher, lease reaper, migration/backfill, or replay worker delivery failure paths.
- Writes to `outbox_replay_request`, acknowledgement, force replay, archive restore, and retention override operations require platform-admin capabilities, fresh step-up, reason text, idempotency key, and immutable audit evidence.
- Support and owner views are read-only redacted summaries unless an explicitly listed platform-admin mutation is used.

## User Journeys

### Register a New Event Version

1. A service owner adds `contracts/events/<event_type>/v<N>.schema.json` and `contracts/events/<event_type>/v<N>.meta.yaml`.
2. CI runs schema validation, schema immutability, PII classification, compatibility, generated-registry, generated-type, consumer-coverage, and catalog checks.
3. A reviewer confirms the event has an owner, producer capability, at least one consumer, synthetic examples, PII classification, retention class, and rollout note.
4. The deployment seeds or updates `event_schema_registry` from the generated registry snapshot.
5. Producers can emit the new version only after the registry row is active in the target environment.

### Publish an Event

1. A business transaction obtains a tenant-scoped database transaction.
2. The producer calls the approved publisher helper with `(event_type, schema_version, aggregate_type, aggregate_id, payload, producer_command_key)`. `producer_command_key` is worker/event publish identity, not HTTP replay authority; if the publish is triggered by a mutating HTTP route, that route still uses the V2-004 `Idempotency-Key` header and `idempotency_record`.
3. The helper checks tenant context, producer capability, schema lifecycle, payload schema, PII policy, partition key, and duplicate publish de-dupe using `producer_command_key`; this is not HTTP replay authority.
4. The helper inserts the business state and `outbox_event` row in the same transaction.
5. The dispatcher creates per-consumer `outbox_delivery` rows after commit and dispatches only to consumers that explicitly accept the version.

### Consume an Event

1. The dispatcher leases a pending delivery for one consumer.
2. It opens tenant context from `outbox_event.tenant_id`.
3. It validates the envelope, payload hash, schema hash, consumer contract, and accepted version.
4. It invokes the handler through the idempotency wrapper keyed to the consumer and original `event_id`.
5. It marks the delivery succeeded, schedules a retry, or writes a dead-letter row with a stable reason.

### Replay a Dead-Letter Row

1. A platform admin with `events.dlq.read` opens the dead-letter row; dry-run requires `events.replay.dry_run` and fresh step-up, replay requires `events.replay.execute` and fresh step-up, force replay requires `events.replay.force` plus service-owner approval, and acknowledgement requires `events.dlq.acknowledge`.
2. The admin chooses dry-run or replay, selects one consumer or all failed consumers, enters a reason, and supplies an idempotency key.
3. Dry-run validates schema, tenant, consumer acceptance, PII policy, and handler preconditions without side effects.
4. Replay reuses the original `event_id` by default so already-succeeded consumers remain no-op.
5. The replay request, outcome, delivery state changes, and any repeated idempotent no-ops are audited.

## Functional Requirements

- FR-001: Event identity is exactly `(event_type, schema_version)`. `event_type` must match `^[a-z][a-z0-9-]*(\.[a-z][a-z0-9-]*)+$`; `schema_version` starts at `1` and increases by one per event type.
- FR-002: Source schemas live under `contracts/events/` as JSON Schema Draft 2020-12-compatible files plus metadata. Generated registry files and language-specific validators must be regenerated in CI and must not be manually edited.
- FR-003: Published active schema bytes are immutable. Any payload-shape or semantic change requires a new `schema_version`, even when backward compatible.
- FR-004: Each event metadata file must declare `event_type`, `schema_version`, owning service, owner spec id, producer allowlist, producer capability, consumer contracts, privacy or PII classification, retention class, ordering key, dedupe or idempotency key, fixture paths, compatibility notes, reviewer approval references, and rollout note.
- FR-005: The shared envelope is mandatory on every outbox row and contains `event_id`, `tenant_id`, `event_type`, `schema_version`, `aggregate_type`, `aggregate_id`, `partition_key`, `partition_sequence`, `occurred_at`, `producer`, `correlation_id`, `causation_id`, `schema_hash`, and `payload_hash`.
- FR-006: Producers may insert an outbox row only through the publisher helper inside the local business transaction. Direct SQL inserts outside the helper fail CI.
- FR-007: The publisher helper must reject missing tenant context, missing transaction, inactive schema, unauthorized producer, invalid payload, PII policy violation, invalid partition key, or producer duplicate-publish hash mismatch; this is not HTTP `Idempotency-Key` replay authority.
- FR-008: Consumers must register explicit accepted versions. Wildcards, open-ended version ranges, and "latest" routing are forbidden.
- FR-009: The dispatcher must create one `outbox_delivery` row per registered consumer that should evaluate the event. Consumer success, retry, and dead-letter state are tracked per consumer.
- FR-010: Publisher-side failures before `outbox_event` insertion must not create delivery or dead-letter rows; they must write `outbox_publish_rejection` when safe, emit the required audit event, increment rejection metrics, and roll back the business transaction. Only failures for an already persisted `outbox_event`, including unknown versions, missing schemas, missing consumer contracts, dispatcher validation failures, handler failures after retry exhaustion, lease expiry exhaustion, ordering gaps, and dispatcher PII policy failures, write `outbox_dead_letter` rows. Replay incompatibility fails the replay request and leaves the existing dead-letter row open. Silent drop is forbidden.
- FR-011: Replay must use the original `event_id` unless a service owner creates a new corrective event through a normal producer path. Replay never edits the historical payload.
- FR-012: Consumer handlers must be idempotent on `(tenant_id, consumer_name, event_id)` before any side effect.
- FR-013: Event dispatch is partitioned by `partition_key`; only one delivery per `(consumer_name, tenant_id, partition_key)` may be leased at a time through the canonical `outbox_partition_lease` table.
- FR-014: Cross-partition order is not guaranteed. Consumers needing money, inventory, tax, or fulfillment correctness must read current aggregate state in the same tenant context before acting.
- FR-015: Event catalog generation is required. The catalog must use synthetic examples only and must never render real tenant payloads.
- FR-016: All replay, schema lifecycle, producer denial, PII rejection, dead-letter, and consumer-contract changes must write immutable audit events.

## Non-Functional Requirements

- Publisher validation adds no more than 30 ms p95 to a local transaction for payloads under 64 KB.
- Dispatcher lease-to-handler-start latency p95 is under 5 seconds while pending queue depth is below 10,000 rows per tenant.
- Dispatcher lag alerting must detect a single stuck partition within 5 minutes.
- Outbox payload size is capped at 64 KB after JSON serialization. Larger business data must be stored in the owning table or object store and referenced by id.
- The registry must support at least 200 event types, 20 active versions per event type, 50 consumers, and 1,000 deliveries per second in staging load tests before production enablement.
- All event tables use RLS or an equivalent service-only isolation control approved by the security owner. Interactive access to cross-tenant rows is denied.
- Logs, traces, metrics labels, audit rows, and catalog samples must not include raw event payload unless the field is explicitly synthetic or redacted.

## Domain Invariants

- `tenant_id` is present on every event row, delivery row, dead-letter row, replay request, audit event, and idempotency record.
- `event_id` is globally unique and is the durable idempotency key for consumer side effects; it is not HTTP replay authority.
- `payload_hash` and `schema_hash` are recorded before dispatch and checked before handler invocation.
- `occurred_at` is the persisted domain event timestamp and is part of the event envelope. `created_at` is the database insert timestamp and is never substituted for `occurred_at` except during explicit migration backfill with audit evidence.
- A producer cannot emit an event type unless its service identity has the event's declared producer capability.
- An active schema version cannot be edited, deleted, or reclassified. Deprecation and retirement create metadata transitions, not schema-byte changes.
- A dead-letter row is a recoverable operational state, not data loss. It remains queryable and replayable until the retention policy expires.
- A replay is not a mutation of the original event. It is a new delivery attempt against the same event identity with a separate audit trail.
- PII classification is part of the schema contract. An event version without field-level classification cannot become active.
- Consumer code cannot open tenant context for a tenant different from the event row's `tenant_id`.
- Durable correctness depends on database state and idempotency records, not on event arrival order alone.

## Data Model

### `event_schema_registry`

| Field | Type | Requirement |
|---|---|---|
| `event_type` | text | Required; regex enforced; part of primary key. |
| `schema_version` | integer | Required; positive; part of primary key. |
| `lifecycle_state` | enum | `draft`, `active`, `dual_publish`, `deprecated`, `retired`, `rejected`. |
| `schema_format` | text | Must be `json_schema_2020_12`. |
| `schema_json` | jsonb | Canonical schema bytes loaded from generated registry. |
| `schema_hash` | text | SHA-256 of canonical schema JSON; immutable once active. |
| `metadata_hash` | text | SHA-256 of metadata YAML; changes only through lifecycle transitions. |
| `owner_service` | text | Required service owner. |
| `producer_services` | text array | Non-empty allowlist. |
| `producer_capability` | text | Required capability, format `events.publish.<event_type>`. |
| `pii_classification` | jsonb | Field-level classification and retention class. |
| `partition_key_template` | text | Template using tenant and aggregate fields. |
| `ordering_class` | enum | `aggregate_partition`, `tenant_partition`, or `unordered`. |
| `replaces_schema_version` | integer | Required on a new row in `dual_publish`; points to the previous version. |
| `dual_publish_group` | uuid | Required on rows participating in one dual-publish rollout. |
| `activated_at` | timestamptz | Required when active or later. |
| `dual_publish_started_at` | timestamptz | Required when lifecycle state is `dual_publish`. |
| `deprecated_at` | timestamptz | Required when deprecated or later. |
| `retired_at` | timestamptz | Required when retired. |

Constraints and indexes:

- Primary key `(event_type, schema_version)`.
- Unique `(event_type, schema_hash)`.
- Check `schema_version >= 1`.
- Check active and later states have non-null `schema_hash`, `owner_service`, `producer_capability`, `pii_classification`, and `partition_key_template`.
- Check `dual_publish` rows have non-null `replaces_schema_version`, `dual_publish_group`, and `dual_publish_started_at`, and that `replaces_schema_version = schema_version - 1` unless a platform owner migration approval id is recorded in metadata.
- Index `(lifecycle_state, event_type, schema_version)`.

### `event_consumer_contract`

| Field | Type | Requirement |
|---|---|---|
| `consumer_name` | text | Stable unique name, format `<service>.<handler>`. |
| `owner_service` | text | Required owner. |
| `event_type` | text | Required. |
| `accepted_versions` | integer array | Non-empty explicit list; no wildcard. |
| `handler_ref` | text | Repository path or module identifier. |
| `idempotency_scope` | text | Must equal `event-consume:<consumer_name>`. |
| `max_attempts` | integer | Default 5; max 12. |
| `ordering_requirement` | enum | `none`, `same_partition_fifo`, or `read_current_state`. |
| `pii_access_class` | enum | `no_payload`, `reference_only`, `personal_data_approved`. |
| `side_effects` | text array | Declared downstream side effects. |
| `contract_hash` | text | SHA-256 of generated consumer metadata. |
| `state` | enum | `active`, `deprecated`, `retired`. |

Constraints and indexes:

- Primary key `(consumer_name, event_type)`.
- Check `accepted_versions` has no duplicates and all values are positive.
- Index `(event_type, state)`.

### `outbox_event`

| Field | Type | Requirement |
|---|---|---|
| `id` | uuid | Primary key. |
| `event_id` | uuid | Globally unique durable event identity. |
| `tenant_id` | uuid | Required; RLS key. |
| `event_type` | text | Required; FK to registry with `schema_version`. |
| `schema_version` | integer | Required. |
| `aggregate_type` | text | Required, for example `order`, `payment`, `delivery`, `notification`. |
| `aggregate_id` | uuid | Required when aggregate exists. |
| `partition_key` | text | Required; generated from metadata template. |
| `partition_sequence` | bigint | Required; monotonic per `(tenant_id, partition_key)`. |
| `payload` | jsonb | Required; validated against schema. |
| `payload_hash` | text | SHA-256 of canonical payload JSON. |
| `schema_hash` | text | Copied from registry at publish time. |
| `producer_service` | text | Required. |
| `producer_git_sha` | text | Required, 7 to 40 lowercase hex chars. |
| `producer_module` | text | Required source module. |
| `correlation_id` | uuid | Required from request/job context. |
| `causation_id` | uuid | Optional parent event id. |
| `status` | enum | `pending`, `dispatching`, `delivered`, `partially_dead_lettered`, `dead_lettered`, `archived`. |
| `occurred_at` | timestamptz | Required domain event timestamp copied into the envelope and hash inputs. |
| `created_at` | timestamptz | Required. |
| `status_updated_at` | timestamptz | Required whenever `status` changes. |

Constraints and indexes:

- Unique `(event_id)`.
- Unique `(tenant_id, partition_key, partition_sequence)`.
- Index pending work on `(status, tenant_id, partition_key, partition_sequence)`.
- Index lookup on `(tenant_id, event_type, schema_version, occurred_at desc)`.
- Payload is not indexed except fields explicitly approved by the data owner.

### `outbox_delivery`

| Field | Type | Requirement |
|---|---|---|
| `id` | uuid | Primary key. |
| `event_id` | uuid | FK to `outbox_event.event_id`. |
| `tenant_id` | uuid | Required; copied from event row. |
| `consumer_name` | text | FK to consumer contract. |
| `event_type` | text | Copied from event row for deterministic support summaries and indexes. |
| `schema_version` | integer | Copied from event row. |
| `partition_key` | text | Copied from event row; required for FIFO leasing. |
| `partition_sequence` | bigint | Copied from event row; required for FIFO leasing. |
| `state` | enum | `pending`, `leased`, `succeeded`, `retry_scheduled`, `dead_lettered`, `cancelled`. |
| `attempts` | integer | Starts at 0. |
| `next_attempt_at` | timestamptz | Required while retryable. |
| `lease_owner` | text | Worker id while leased. |
| `lease_expires_at` | timestamptz | Required while leased. |
| `idempotency_scope` | text | `event-consume:<consumer_name>`. |
| `last_error_code` | text | Stable error code when failed. |
| `last_error_hash` | text | Hash of redacted error details. |
| `succeeded_at` | timestamptz | Required in succeeded state. |
| `dead_letter_id` | uuid | FK when dead-lettered. |

Constraints and indexes:

- Unique `(event_id, consumer_name)`.
- Index `(state, next_attempt_at, tenant_id)`.
- Index `(consumer_name, state, next_attempt_at)`.
- Index `(consumer_name, tenant_id, partition_key, partition_sequence)`.
- Active leases require a matching row in `outbox_partition_lease`; advisory locks are allowed only as an additional optimization and are not the source of truth.

### `outbox_partition_lease`

This table is the canonical same-consumer same-partition lock. It is required because a partial index on `outbox_delivery` cannot safely enforce FIFO across joined event fields during concurrent leases.

| Field | Type | Requirement |
|---|---|---|
| `consumer_name` | text | Required; part of primary key. |
| `tenant_id` | uuid | Required; part of primary key. |
| `partition_key` | text | Required; part of primary key. |
| `delivery_id` | uuid | FK to the currently leased `outbox_delivery.id`. |
| `partition_sequence` | bigint | Sequence currently leased. |
| `lease_owner` | text | Worker id. |
| `lease_token` | uuid | Random token checked on release/renewal. |
| `lease_expires_at` | timestamptz | Required. |
| `created_at` | timestamptz | Required. |
| `updated_at` | timestamptz | Required. |

Constraints and transaction rules:

- Primary key `(consumer_name, tenant_id, partition_key)`.
- Unique `(delivery_id)`.
- Index `(lease_expires_at)`.
- Lease acquisition runs in `READ COMMITTED` with `SELECT ... FOR UPDATE SKIP LOCKED` over the earliest eligible `outbox_delivery` rows, then inserts or updates `outbox_partition_lease` in the same transaction.
- A lease can be acquired only for the lowest non-terminal `partition_sequence` for `(consumer_name, tenant_id, partition_key)` unless the consumer contract declares `ordering_requirement = none`.
- Stale-lock recovery is owned by `outbox_lease_reaper`: after `lease_expires_at`, it may reclaim the lock only when the stored `lease_token` still matches the leased delivery. Five recoveries for one delivery create `lease_expired` dead letter and delete the lock row.
- Releasing a lock requires the same `lease_token`; stale workers that cannot match the token must not update delivery state.

### `outbox_dead_letter`

| Field | Type | Requirement |
|---|---|---|
| `id` | uuid | Primary key. |
| `event_id` | uuid | Original event id. |
| `tenant_id` | uuid | Required; RLS key. |
| `event_type` | text | Copied from event row for support summaries without unsafe joins. |
| `schema_version` | integer | Copied from event row. |
| `consumer_name` | text | Failed consumer. |
| `reason` | enum | See dead-letter reasons below. |
| `reason_detail_hash` | text | Hash of redacted detail. |
| `payload_hash` | text | Copied from event row. |
| `schema_hash` | text | Copied from event row. |
| `partition_key` | text | Copied from event row. |
| `partition_sequence` | bigint | Copied from event row. |
| `attempts` | integer | Attempts made before dead-letter. |
| `state` | enum | `open`, `acknowledged`, `replay_pending`, `replayed`, `resolved`, `archived`. |
| `safe_summary` | text | Redacted summary; no raw payload or raw exception. |
| `created_at` | timestamptz | Required. |
| `acknowledged_by_actor_id` | uuid | Required when acknowledged. |
| `acknowledged_reason` | text | Required when acknowledged. |
| `replayed_at` | timestamptz | Required when replayed. |

Allowed reasons:

- `unknown_version`
- `schema_missing`
- `schema_hash_mismatch`
- `payload_validation_failed`
- `consumer_contract_missing`
- `handler_failed`
- `lease_expired`
- `ordering_gap`
- `tenant_suspended`
- `pii_policy_violation`
- `delivery_payload_hash_mismatch`
- `registry_snapshot_mismatch`

### `outbox_replay_request`

| Field | Type | Requirement |
|---|---|---|
| `id` | uuid | Primary key. |
| `tenant_id` | uuid | Required. |
| `event_id` | uuid | Original event id. |
| `consumer_name` | text | Optional; null means all failed consumers. |
| `requested_by_actor_id` | uuid | Platform admin actor. |
| `step_up_proof_id` | uuid | Required for dry-run, replay, force replay, and acknowledgement-adjacent replay operations. |
| `operator_request_id` | uuid | Operator correlation/business id only; not a replay or conflict key. |
| `idempotency_record_scope` | text | Required V2-004 HTTP idempotency scope for replay API requests. |
| `idempotency_record_ref_hash` | text | Required safe hash reference to the V2-004 `Idempotency-Key` header; not unique and not replay authority in this table. |
| `mode` | enum | `dry_run`, `replay`, `force_replay`. |
| `required_capability` | text | One of `events.replay.dry_run`, `events.replay.execute`, or `events.replay.force`. |
| `service_owner_approval_id` | uuid | Required for `force_replay`. |
| `reason` | text | Required; 20 to 1,000 chars. |
| `state` | enum | `requested`, `validated`, `executed`, `failed`, `cancelled`. |
| `result_summary` | jsonb | Redacted summary only. |
| `created_at` | timestamptz | Required. |
| `completed_at` | timestamptz | Required in terminal states. |

### `outbox_publish_rejection`

This table records producer-side denials that happen before an outbox row exists. Rows in this table are not events, are not dispatchable, and must never be replayed.

| Field | Type | Requirement |
|---|---|---|
| `id` | uuid | Primary key. |
| `tenant_id` | uuid | Nullable only when the failure is missing tenant context. |
| `requested_event_type` | text | Caller-supplied event type, redacted if malformed beyond safe logging rules. |
| `requested_schema_version` | integer | Caller-supplied version when parseable. |
| `producer_service` | text | Authenticated service when available. |
| `producer_module` | text | Source module when available. |
| `correlation_id` | uuid | Request/job correlation id when available. |
| `failure_code` | text | Stable publisher error code. |
| `request_hash` | text | SHA-256 of a redacted canonical rejection summary for diagnostics only; never raw payload and never replay authority. |
| `audit_event_id` | uuid | Immutable audit row for the rejection. |
| `created_at` | timestamptz | Required. |

Constraints and indexes:

- Index `(tenant_id, requested_event_type, created_at desc)`.
- Index `(failure_code, created_at desc)`.
- No payload column is allowed.

### `outbox_archive_manifest`

| Field | Type | Requirement |
|---|---|---|
| `id` | uuid | Primary key. |
| `archive_batch_id` | uuid | Stable id for one archive or restore batch. |
| `tenant_id` | uuid | Required. |
| `event_type` | text | Optional filter; null means mixed event types. |
| `date_range_start` | timestamptz | Inclusive occurred-at lower bound. |
| `date_range_end` | timestamptz | Exclusive occurred-at upper bound. |
| `tables_included` | text array | Includes event, delivery, dead-letter, replay, rejection, and idempotency tables as applicable. |
| `row_count` | bigint | Count of rows in canonical export. |
| `checksum_sha256` | text | SHA-256 over sorted canonical row tuples. |
| `storage_uri` | text | Cold storage object or prefix. |
| `encryption_key_ref` | text | KMS key reference. |
| `legal_hold` | boolean | Defaults false; true blocks purge and destructive overwrite. |
| `mode` | enum | `dry_run`, `archive`, `restore`, `purge`. |
| `state` | enum | `planned`, `running`, `completed`, `failed`, `restore_required`, `purge_blocked`. |
| `created_by` | text | Job or platform admin actor. |
| `created_at` | timestamptz | Required. |
| `completed_at` | timestamptz | Required for terminal states. |

Archive constraints:

- Unique `(archive_batch_id, mode)`.
- Index `(tenant_id, date_range_start, date_range_end)`.
- Archive and restore jobs must verify `row_count` and `checksum_sha256` before marking a manifest completed.
- Purge is disabled in production until V2-052 and OQ-004 approve the final retention matrix, DPO/compliance owner, purge capability, legal-hold override process, and evidence retention period.

## Event Schema Contract

### Source Tree

Required source layout:

```text
contracts/events/
  _envelope.schema.json
  registry.generated.json
  order.created/
    v1.schema.json
    v1.meta.yaml
    v1.example.synthetic.json
  payment.captured/
    v1.schema.json
    v1.meta.yaml
    v1.example.synthetic.json
```

Generated artifacts:

```text
packages/generated/events/
  registry.ts
  registry.go
  schemas/*.json
docs/events/catalog.md
```

The generated artifacts are overwritten by `pnpm events:generate`. CI fails if the generated registry or catalog differs from source.

### Envelope Schema

Every outbox event has this envelope outside the payload:

| Field | Requirement |
|---|---|
| `event_id` | UUID v7 generated once at publish time. |
| `event_type` | Regex-constrained dotted name. |
| `schema_version` | Positive integer. |
| `tenant_id` | UUID from current tenant context. |
| `aggregate_type` | Lowercase aggregate type. |
| `aggregate_id` | UUID when aggregate exists. |
| `partition_key` | Deterministic key from metadata template. |
| `partition_sequence` | Monotonic per tenant and partition. |
| `occurred_at` | Server timestamp with offset. |
| `producer.service` | One of the registered service names. |
| `producer.module` | Source module or package path. |
| `producer.git_sha` | Build SHA. |
| `correlation_id` | Request/job correlation id. |
| `causation_id` | Parent event id when emitted by a consumer. |
| `schema_hash` | Registry schema SHA-256. |
| `payload_hash` | Canonical payload SHA-256. |

`occurred_at` is persisted in `outbox_event.occurred_at`, included in envelope serialization, and included in envelope hash inputs. `created_at` is persisted separately as database insertion evidence, appears in support summaries, and is excluded from envelope compatibility and payload hash calculations.

### Initial MVP Event Versions

These versions must ship with this spec because they are needed by downstream pilot flows. Each row requires a JSON Schema file, metadata file, synthetic example, positive fixture, malformed fixture, PII classification, producer allowlist, and at least one consumer contract.

| Event | Version | Producer | Required consumers |
|---|---:|---|---|
| `order.created` | 1 | order service | audit, notifications, admin orders, reservation saga |
| `order.confirmed` | 1 | reservation saga | audit, notifications, picker dispatch, admin orders |
| `order.cancelled` | 1 | order service | audit, notifications, refund driver, inventory release |
| `payment.captured` | 1 | payment webhook handler | audit, ledger, notifications, order reconciliation |
| `payment.refunded` | 1 | refund driver | audit, ledger, notifications, support timeline |
| `delivery.rider-assigned` | 1 | delivery service | audit, notifications, rider assignment, admin delivery |
| `delivery.delivered` | 1 | delivery service | audit, ledger, notifications, ratings, support timeline |
| `notification.dispatched` | 1 | notification service | audit, admin notification timeline |

### MVP Payload Contract Gate

This platform spec defines the registry mechanics and the mandatory event identities above. It does not know the exact business payload fields for those eight events. Until `BD-051-001` is resolved, the source tree may contain only non-active draft stubs for those events and the registry snapshot sync must reject activation.

Decision-resolution boundary: JSON Schema 2020-12 and the registry rules in this spec define how payload contracts are validated and versioned; they do not define Zapna's domain payload semantics, owner spec IDs, producer allowlists, consumer contracts, or PII classifications. No worker may activate placeholder schemas, infer owner specs from event names, or substitute generic object schemas for the exact owner-approved files required by `BD-051-001`.

Activation requirements for each of the eight MVP versions:

- A named numbered owner spec and owning service are recorded in `v1.meta.yaml`.
- `v1.schema.json` defines exact `type`, `properties`, `required`, `additionalProperties`, enum values, numeric formats, timestamp formats, and reference-id formats. Catch-all object schemas are forbidden.
- Field-level PII classification exists for every property.
- The schema includes positive, malformed, missing-required-field, extra-field, forbidden-PII, and backward/forward compatibility fixtures.
- Required consumers declare accepted version `1`, handler reference, side effects, PII access class, idempotency scope, max attempts, and runbook.
- CI fails with `EVENT_MVP_SCHEMA_OWNER_BLOCKED` if any MVP event lacks owner spec mapping, exact schema, metadata, fixtures, or consumer contracts.

### Event Contract Release Bundle

Every production event version requires a release bundle rooted in `contracts/events/<event_type>/`. The bundle is the only acceptable source for event payload contract closure evidence and must include:

- `v<N>.schema.json` using JSON Schema Draft 2020-12-compatible syntax, explicit `type`, `properties`, `required`, validation formats, and bounded `additionalProperties`. Unbounded extension points are allowed only when the owning service records the approved extension point in `v<N>.meta.yaml`; catch-all object payloads are never acceptable.
- `v<N>.meta.yaml` with `event_type`, `schema_version`, `owning_service`, `owner_spec_id`, `producer_allowlist`, `consumer_contracts`, `privacy_or_pii_classification`, `retention_class`, `ordering_key`, `dedupe_or_consumer_identity_key` for non-HTTP consumer side-effect identity, `fixture_paths`, `compatibility_notes`, and reviewer approval references.
- Fixture references for positive, malformed, missing-required-field, extra-field, forbidden-PII, and backward/forward compatibility cases, plus deterministic compatibility output references from `pnpm events:generate` and `pnpm events:compatibility`.
- Producer and consumer records that identify the producing service, all required consumers, accepted versions, idempotency scope, side effects, PII access class, max attempts, and runbook.
- A release evidence docket entry with `gate_id`, `spec_id`, `event_type`, `schema_version`, `artifact_uri`, `artifact_hash`, `owner_role`, `named_owner`, `approval_state`, `approval_scope`, `environment`, `tenant_or_outlet_scope` when applicable, `timestamp`, `review_or_expiry_date`, `verification_command`, and `verification_result_uri`.

The release bundle and docket shape harden future evidence review only. They do not resolve `BD-051-001` or `BD-051-002` while any owner spec, exact contract file, artifact hash, compatibility result, named approval, retention approval, or verification result remains `missing_evidence`.

## Schema Versioning and Compatibility

### Lifecycle States

| State | Entry criteria | Allowed transitions |
|---|---|---|
| `draft` | Schema and metadata exist in a PR branch. | `active`, `rejected`. |
| `active` | CI passes and registry snapshot deployed. | Remains active while a replacement row enters `dual_publish`; later `deprecated`, or `retired` when no rows exist outside retention. |
| `dual_publish` | New replacement version is publishable while the prior version row remains `active` and is still emitted. | `active` for the new version in the same snapshot that changes the old version to `deprecated`. |
| `deprecated` | No new publishes allowed; consumers may still accept while draining. | `retired`. |
| `retired` | No pending deliveries, no open dead letters, no consumers accept it, and cold archive exists. | Terminal. |
| `rejected` | PR or activation failed review. | Terminal for that registry attempt. |

### Immutable Schema Rules

- Before activation, schema and metadata may change in the PR branch.
- After activation, `schema_json` and `schema_hash` are immutable.
- Comment-only metadata updates are allowed only when they do not change `metadata_hash` fields that affect generated code, PII policy, retention, producer allowlists, or consumer contracts.
- Removing, renaming, retyping, restructuring, requiring a formerly optional field, narrowing an enum, changing units, changing monetary meaning, changing timestamp semantics, changing aggregate identity, or changing PII classification requires a new schema version.
- Adding an optional field or widening an enum is the default backward-compatible change class, but still requires a new schema version. Compatibility tests may classify the new version as backward compatible, but the old active schema file still remains unchanged.
- Removing fields, changing types, renaming fields, changing required fields, changing semantic meaning, changing privacy class, changing retention class, changing ordering key, or changing dedupe/idempotency key requires a new schema version and either a breaking-change rollout or an explicit owner-approved compatibility exception with consumer migration evidence.
- Deleting a schema file is allowed only after the version is retired and the deletion PR includes the registry retirement audit id.

### Compatibility Classes

CI must classify each new `v<N+1>` against `v<N>`:

| Class | Allowed changes | Rollout requirement |
|---|---|---|
| `backward_compatible_additive` | Optional fields, enum widening with unknown handling, metadata-only owner note. | Consumers accept both versions before producer starts dual-publish. |
| `consumer_migration_required` | New required fields, renamed fields with adapters, semantic changes with same shape, owner-approved compatibility exceptions. | Consumers add new handlers or adapters before producer emits new version, and the exception approval is recorded in metadata. |
| `breaking_new_event_required` | Removed fields or identity, changed type, changed aggregate, changed tenant semantics, changed money/tax meaning, changed privacy class, changed retention class, changed ordering key, or changed dedupe/idempotency key without an approved migration path. | Product owner and platform owner must approve; old event remains until all old rows expire. |

The compatibility class is stored in the new version's metadata and rendered in the catalog.

### Deterministic Compatibility Test Matrix

CI runs these tests against the PR base registry snapshot and the generated registry from the PR:

| Test | Input | Required result |
|---|---|---|
| Active schema immutability | Active `schema_json` or `schema_hash` differs from PR base for same `(event_type, schema_version)`. | Fail with `EVENT_SCHEMA_IMMUTABILITY_VIOLATION`. |
| Metadata guarded fields | Active metadata changes producer allowlist, PII class, retention class, partition template, consumer contract, or semantic note without new version. | Fail with `EVENT_METADATA_CONTRACT_CHANGED`. |
| Version increment | New schema version skips an integer or reuses an existing version. | Fail with `EVENT_SCHEMA_VERSION_SEQUENCE_INVALID`. |
| Fixture determinism | Positive, malformed, missing-required, extra-field, forbidden-PII, and compatibility fixtures generate different results across two CI runs. | Fail with `EVENT_SCHEMA_FIXTURE_NONDETERMINISTIC`. |
| Consumer acceptance | Active consumer accepts a missing version or omits a newly active required version without migration note. | Fail with `EVENT_CONSUMER_VERSION_INVALID`. |
| Dual-publish readiness | New `dual_publish` row lacks previous row, compatible partition template, producer eligibility for both rows, or consumers/adapters for both versions. | Fail with `EVENT_DUAL_PUBLISH_NOT_READY`. |
| MVP payload gate | Any of the eight MVP events lacks exact owner spec mapping, exact schema, metadata, or fixtures. | Fail with `EVENT_MVP_SCHEMA_OWNER_BLOCKED`. |
| PII contract | A payload field lacks classification or fixture scanner detects forbidden raw PII. | Fail with `EVENT_PII_CONTRACT_INVALID`. |

### Dual-Publish Row Semantics

Dual-publish is represented by two immutable registry rows and one rollout group:

- The previous version row remains `active` while the rollout starts. Its schema bytes, schema hash, metadata hash, producer capability, PII classification, and partition template do not change.
- The new version row enters `dual_publish` with `replaces_schema_version` set to the previous version, `dual_publish_group` set to the rollout id, and `dual_publish_started_at` set by deployment snapshot sync.
- Producers are eligible to dual-publish only when the producer service is allowlisted and has `events.publish.<event_type>` for both rows, both rows have compatible partition templates, and all active consumers either accept both versions or have an approved migration plan in metadata.
- A dual-publish helper call must validate and insert the old and new event versions atomically in the same business transaction. If either version fails authorization, schema validation, PII policy, idempotency, or partition checks, the transaction rolls back and no partial outbox rows remain.
- Each version receives a distinct `event_id`, the same `correlation_id`, the same business publish de-dupe scope, and cross-linked `causation_id` or metadata that identifies the dual-publish group without changing payload schema.
- Ending dual-publish changes the new row from `dual_publish` to `active` and changes the previous row to `deprecated` in the same registry snapshot. A rollback before that point removes producer eligibility for the new row by reverting the registry snapshot to the previous row only; already-published new-version events remain durable and dispatchable to consumers that accepted them.
- A registry downgrade after the new row becomes `active` is a new lifecycle transition: set the new row to `deprecated`, reactivate producer eligibility for the previous row only if it is not `retired`, and audit `events.schema.deprecated`. Schema bytes are never edited or deleted as rollback.

## Publisher Contract

Publisher helper signature must require:

- Database transaction handle.
- `event_type`.
- `schema_version`.
- `aggregate_type`.
- `aggregate_id` when applicable.
- Typed payload.
- Caller-supplied `producer_command_key`; this is worker/event publish identity and not an HTTP request-body idempotency key.
- Optional causation event id.

Publisher helper behavior:

1. Read tenant id, request id, actor/service identity, and build SHA from trusted context.
2. Check `events.publish.<event_type>` capability for the producer service.
3. Check registry state is `active` or `dual_publish` for that version.
4. Validate payload against JSON Schema.
5. Run PII policy checks against field-level classification.
6. Compute canonical payload hash and schema hash.
7. Generate `event_id`, `partition_sequence`, and `occurred_at`. `occurred_at` is the trusted server timestamp for the domain event and is not derived from client input.
8. Insert `outbox_event` in the same transaction as the business state change.
9. Write or reuse the non-HTTP publish de-dupe record keyed as `outbox-publish:<producer_service>:<business_scope>:<producer_command_key>`.
10. For dual-publish, validate both versions before either insert and insert both rows atomically.
11. Return the envelope to the caller without dispatching before commit.

Publisher failure behavior:

| Failure | Error code | Audit/rejection behavior | Transaction result |
|---|---|---|---|
| Missing tenant context | `EVENT_TENANT_CONTEXT_REQUIRED` | Write `events.publish.denied`; write `outbox_publish_rejection` with nullable tenant. | Roll back; no outbox or DLQ row. |
| Missing transaction | `EVENT_TRANSACTION_REQUIRED` | Write `events.publish.denied`; write `outbox_publish_rejection` when correlation context exists. | Roll back; no outbox or DLQ row. |
| Producer not authorized | `EVENT_PRODUCER_DENIED` | Write `events.publish.denied`; write `outbox_publish_rejection`. | Roll back; no outbox or DLQ row. |
| Schema not active or blocked by MVP owner gate | `EVENT_SCHEMA_NOT_ACTIVE` or `EVENT_MVP_SCHEMA_OWNER_BLOCKED` | Write `events.publish.denied`; write `outbox_publish_rejection`. | Roll back; no outbox or DLQ row. |
| Payload invalid | `EVENT_PAYLOAD_INVALID` | Write `events.publish.denied`; write `outbox_publish_rejection` with redacted request hash. | Roll back; no outbox or DLQ row. |
| PII policy violation | `EVENT_PII_POLICY_VIOLATION` | Write `events.payload.pii_rejected`; write `outbox_publish_rejection`. | Roll back; no outbox or DLQ row. |
| Invalid partition key | `EVENT_PARTITION_KEY_INVALID` | Write `events.publish.denied`; write `outbox_publish_rejection`. | Roll back; no outbox or DLQ row. |
| Publish payload hash mismatch | `EVENT_PUBLISH_PAYLOAD_HASH_MISMATCH` | Write `events.publish.denied`; write `outbox_publish_rejection`. | Roll back and return 409; no outbox or DLQ row. |
| Dual-publish partial validation failure | `EVENT_DUAL_PUBLISH_ATOMICITY_FAILED` | Write one `outbox_publish_rejection` for the group with per-version safe failure codes. | Roll back both versions; no partial outbox or DLQ rows. |

Publisher rejections are operational evidence, not domain events. They are visible in platform diagnostics, metrics, and audit logs, but they cannot be replayed and must not create `outbox_delivery` or `outbox_dead_letter` rows.

## Consumer Contract

Each consumer registration must declare:

- `consumer_name`.
- Owner service.
- Event type.
- Explicit accepted versions.
- Handler reference.
- Idempotency scope `event-consume:<consumer_name>`.
- Max attempts and backoff.
- Ordering requirement.
- PII access class.
- Side effects.
- Dead-letter owner.
- Runbook URL or repository path.

Dispatcher behavior for each delivery:

1. Lease one pending delivery with a 60 second lease by acquiring `outbox_partition_lease` for `(consumer_name, tenant_id, partition_key)`.
2. Re-check that the event row and registry hash match.
3. Re-check that the consumer still accepts the event version.
4. Open tenant context from the event row.
5. Validate payload again before handler invocation.
6. Start or reuse idempotency record `(tenant_id, event-consume:<consumer_name>, event_id)`.
7. Invoke handler.
8. Mark idempotent replay as success when the same hash already succeeded.
9. Schedule retry on retryable errors with backoff `1m, 5m, 15m, 30m, 2h`, capped by the consumer's `max_attempts`.
10. Dead-letter on non-retryable errors or retry exhaustion.

Consumer handler rules:

- The handler must not mutate data before idempotency is acquired.
- The handler must not switch tenant context.
- The handler must not log raw payload.
- The handler must read current aggregate state when its side effect depends on money, inventory, tax, fulfillment, support privacy, or legal retention.
- The handler must treat unknown enum values as retryable or non-retryable by explicit code, not by default fallthrough.

### `outbox_event.status` Aggregation

`outbox_event.status` is derived from materialized `outbox_delivery`, `outbox_dead_letter`, replay, and archive state. It is not set by individual handlers directly.

| Aggregate status | Deterministic condition |
|---|---|
| `pending` | Event row exists and the materializer has not finalized the required consumer set. |
| `dispatching` | At least one required delivery is `pending`, `leased`, or `retry_scheduled`, and no delivery is currently `dead_lettered`. |
| `delivered` | All required deliveries for the event are terminal `succeeded` or `cancelled` because the consumer contract was retired before dispatch; no open, acknowledged, replay-pending, or unresolved dead-letter row exists for the event. |
| `partially_dead_lettered` | At least one required delivery has a non-archived dead-letter row and at least one required delivery is `succeeded`, `pending`, `leased`, or `retry_scheduled`. |
| `dead_lettered` | All required deliveries are `dead_lettered` or cancelled due to an unrecoverable contract removal, and at least one non-archived dead-letter row remains open, acknowledged, replay-pending, replayed, or resolved. |
| `archived` | `outbox_archive_manifest` completed archive for the event, all delivery and dead-letter rows included in the same manifest verify by checksum, and no replay request is active. |

Transition rules:

- The materializer sets `pending` to `dispatching` after all active consumer contracts for that event version have corresponding `outbox_delivery` rows.
- The dispatcher, lease reaper, and replay worker recompute the aggregate status in the same transaction as each delivery or dead-letter state change.
- A replay that succeeds for all failed consumers moves `partially_dead_lettered` or `dead_lettered` back to `delivered` only after related dead-letter rows are `resolved` or `replayed` with success evidence.
- A replay that fails leaves the status `partially_dead_lettered` or `dead_lettered` according to the table above and writes a new audit event.
- Archive state overrides delivery state only after checksum verification succeeds.

## Dead-Letter Behavior

Dead-letter rows must be created for each failed consumer, not only for the event as a whole. They are created only after an `outbox_event` row exists; publisher rejections before insert use `outbox_publish_rejection` and audit events instead.

Dead-letter creation must:

- Copy event id, tenant id, event type, schema version, consumer name, partition key, partition sequence, payload hash, schema hash, attempts, and stable reason.
- Redact error detail and store only `reason_detail_hash` plus a short safe summary.
- Emit audit action `events.dead_letter.created`.
- Increment `outbox_dead_letters_total`.
- Trigger an alert immediately for money, inventory, auth, privacy, audit, and compliance event types.

Dead-letter triage states:

| State | Meaning | Required actor/action |
|---|---|---|
| `open` | Awaiting owner review. | SRE or owning service reviews. |
| `acknowledged` | Human accepted ownership. | Platform admin enters reason. |
| `replay_pending` | Replay request validated and queued. | Replay job owns transition. |
| `replayed` | Replay job executed. | Audit stores delivery outcomes. |
| `resolved` | Owner confirms no further action. | Platform admin or service owner. |
| `archived` | Retention moved row to cold archive. | Cleanup job only. |

Dead-letter rows for money, inventory, audit, auth, and privacy events cannot be marked `resolved` until a service owner links corrective evidence.

## Replay Behavior

Replay modes:

- Dry-run validates eligibility and handler preconditions without side effects.
- Replay re-enqueues failed deliveries for the same `event_id`.
- Force replay targets a previously succeeded consumer and requires `events.replay.force`, fresh step-up, service-owner approval, and a reason. It still uses the same delivery de-dupe scope keyed by `event_id` and normally returns an idempotent no-op unless the owner-approved handler explicitly supports a corrective rerun.

Replay eligibility:

- Original event row exists in hot storage or is restored from cold archive.
- Registry schema for original `(event_type, schema_version)` is still available.
- Consumer contract accepts the version or the service owner provides a temporary replay-only adapter approved in code review.
- Dead-letter row is `open`, `acknowledged`, or `replay_pending`.
- Operator has tenant access, fresh step-up, a reason, and the mode-specific capability: `events.replay.dry_run`, `events.replay.execute`, or `events.replay.force`.

Replay invariants:

- Replay uses the same `event_id`, `payload_hash`, and `schema_hash`.
- Already-succeeded consumers are not invoked unless the replay request explicitly targets them and the service owner approves a force replay. Force replay still uses idempotency and normally produces a no-op.
- Replay cannot edit payload, schema version, tenant id, aggregate id, partition key, or occurred timestamp.
- Correcting bad business data requires a new compensating domain event emitted through a normal producer path.
- HTTP replay for replay requests uses only the V2-004 `Idempotency-Key` header and shared `idempotency_record (tenant_id, scope, key)`: same key plus same canonical request returns the stored response, and same key plus different canonical request returns `idempotency.key_reuse` before replay logic runs. `operator_request_id` is correlation/business identity only. Distinct HTTP idempotency keys may run only when no active replay request exists for the same `(tenant_id, event_id, consumer_name, mode)`; otherwise they fail with `EVENT_REPLAY_ALREADY_RUNNING`.

Replay error codes:

- `EVENT_REPLAY_NOT_AUTHORIZED`
- `EVENT_REPLAY_STEP_UP_REQUIRED`
- `EVENT_REPLAY_SCHEMA_MISSING`
- `EVENT_REPLAY_CONSUMER_NOT_COMPATIBLE`
- `EVENT_REPLAY_PAYLOAD_HASH_MISMATCH`
- `EVENT_REPLAY_TENANT_MISMATCH`
- `EVENT_REPLAY_ALREADY_RUNNING`
- `EVENT_REPLAY_FORCE_DENIED`
- `EVENT_REPLAY_SERVICE_OWNER_APPROVAL_REQUIRED`
- `EVENT_REPLAY_IDEMPOTENCY_MISMATCH`

## Idempotency Keys

Required keys:

| Scope | Key format | Owner | Retention |
|---|---|---|---|
| Publish | `(tenant_id, outbox-publish:<producer_service>:<business_scope>, producer_command_key)` | Producer service/worker; not HTTP replay authority | At least 90 days; longer for money events per V2-052. |
| Delivery | `(tenant_id, event-consume:<consumer_name>, event_id)` | Dispatcher and consumer | At least the event retention period. |
| Replay request | `(tenant_id, event-replay:<event_id>, Idempotency-Key header)` | Replay API through V2-004 `idempotency_record`; `operator_request_id` is correlation only | At least 1 year. |
| Dead-letter acknowledgement | `(tenant_id, event-dlq-ack:<dead_letter_id>, Idempotency-Key header)` | Admin API through V2-004 `idempotency_record`; `operator_request_id` is correlation only | At least 1 year. |

Hash mismatch behavior:

- HTTP/admin API replay uses V2-004 canonical request hashing in `idempotency_record`; same key and same request returns the stored result, while same key and different request returns `409 idempotency.key_reuse`.
- Delivery payload or correlation mismatch dead-letters with `delivery_payload_hash_mismatch` because it indicates handler, payload, or persisted envelope corruption; this is not HTTP `Idempotency-Key` replay authority.

## Ordering and Partitioning

Partition key:

- Default: `<tenant_id>:<aggregate_type>:<aggregate_id>`.
- Aggregate-less events must use `<tenant_id>:<event_type>:<business_key>`.
- Event metadata must declare the exact template and fields.
- Payload fields used in `partition_key` must be non-PII identifiers or opaque ids.

Partition sequence:

- `partition_sequence` is allocated transactionally per `(tenant_id, partition_key)`.
- The dispatcher leases deliveries in ascending `partition_sequence` for each `(consumer_name, partition_key)`.
- A later sequence for the same consumer and partition cannot be leased while an earlier sequence is pending, leased, retryable, or open in dead letter.
- Sequence allocation and `outbox_event` insert occur in the same database transaction. If the business transaction rolls back, the sequence value may have a gap, but no event row exists; ordering gap detection treats missing committed rows as a retryable backfill/migration condition for 5 minutes before DLQ.
- Tenant suspension pauses new lease acquisition for that tenant and leaves existing leases to finish or expire. Suspended-tenant blocked deliveries remain retryable and must not be silently cancelled.
- If a handler emits a causation event and then its own transaction fails, both the handler side effect and causation event must roll back together; if the causation event committed, the handler delivery record must also commit or the delivery must dead-letter with `delivery_payload_hash_mismatch`.

Guarantees:

- Same consumer and same partition: FIFO dispatch is required unless the consumer declares `ordering_requirement = none`.
- Different partitions: no ordering guarantee.
- Different consumers: no ordering guarantee.
- Semantic correctness: consumers must read current aggregate state if acting on money, inventory, tax, refund, delivery, support privacy, or compliance data.

Ordering gap handling:

- If sequence `N+1` exists but sequence `N` is missing in the same partition, dispatcher retries for 5 minutes.
- After 5 minutes, dispatcher dead-letters `N+1` with `ordering_gap`.
- The runbook must check migration/backfill errors, archived rows, and failed inserts before replay.

## PII Classification

Each payload field must be classified in metadata:

| Class | Meaning | Allowed in payload |
|---|---|---|
| `public_business` | Non-personal catalog or status data. | Yes. |
| `internal_reference` | Opaque ids such as `order_id`, `store_id`, `customer_id`. | Yes. |
| `personal_data_reference` | Reference that can identify a person only after authorized join. | Yes, with consumer PII access review. |
| `sensitive_personal` | Raw phone, email, address, exact coordinates, government id, payment instrument, health or restricted-SKU verification data. | No. |
| `secret` | Tokens, keys, OTPs, credentials, webhook secrets, card data, UPI handles. | No. |

Policy:

- Event payloads carry references, not raw PII.
- `customer_id`, `rider_id`, `operator_id`, and `address_id` are allowed only as references.
- Phone, email, raw address text, exact latitude/longitude, GSTIN, PAN, Aadhaar, UPI VPA, IFSC, OTP, bearer token, refresh token, private key, provider secret, raw card data, and passkey credential material are forbidden.
- Synthetic examples must use reserved fake UUIDs and fake values that cannot be confused with real Indian identifiers.
- Publisher validation scans payload values for forbidden patterns before insert.
- Log and trace exporters recursively redact `payload`, `headers`, and `reason_detail`.
- Catalog generation renders synthetic examples only and omits fields with `personal_data_reference` unless the example value is an opaque fake id.

## API Contract

Runtime APIs are platform-admin or service-internal APIs. Public customer, operator, picker, and rider clients do not call them.

| Method | Path | Auth | Required capability | Request | Response | Errors | Idempotency |
|---|---|---|---|---|---|---|---|
| GET | `/v1/platform/events/schemas` | Bearer admin or service token | `events.registry.read` | `event_type`, `state`, `cursor`, `limit` | Schema summaries and cursor | `EVENT_QUERY_INVALID`, `AUTH_REQUIRED`, `EVENT_REGISTRY_FORBIDDEN` | No |
| GET | `/v1/platform/events/schemas/{event_type}/versions/{schema_version}` | Bearer admin or service token | `events.registry.read` | Path params | Schema metadata, compatibility, consumers | `AUTH_REQUIRED`, `EVENT_REGISTRY_FORBIDDEN`, `EVENT_SCHEMA_NOT_FOUND` | No |
| GET | `/v1/platform/events/consumers` | Bearer admin or service token | `events.registry.read` | `event_type`, `consumer_name`, `cursor`, `limit` | Consumer contracts and cursor | `EVENT_QUERY_INVALID`, `AUTH_REQUIRED`, `EVENT_REGISTRY_FORBIDDEN` | No |
| GET | `/v1/platform/events/outbox` | Bearer admin | `events.outbox.read` | `tenant_id`, `event_type`, `status`, `cursor`, `limit` | Redacted event summaries including `occurred_at` and `created_at` | `EVENT_QUERY_INVALID`, `AUTH_REQUIRED`, `EVENT_OUTBOX_FORBIDDEN` | No |
| GET | `/v1/platform/events/dead-letters` | Bearer admin | `events.dlq.read` | `tenant_id`, `reason`, `state`, `cursor`, `limit` | Dead-letter summaries from persisted DLQ fields | `EVENT_QUERY_INVALID`, `AUTH_REQUIRED`, `EVENT_DLQ_FORBIDDEN` | No |
| POST | `/v1/platform/events/dead-letters/{id}/acknowledge` | Bearer admin plus step-up | `events.dlq.acknowledge` | `reason`, `operator_request_id` correlation only | Updated dead-letter state | `AUTH_REQUIRED`, `EVENT_DLQ_FORBIDDEN`, `EVENT_DLQ_NOT_FOUND`, `idempotency.key_reuse`, `EVENT_DLQ_STATE_CONFLICT`, `EVENT_REASON_INVALID` | Required |
| POST | `/v1/platform/events/replay-requests` | Bearer admin plus step-up | Mode-specific: `events.replay.dry_run`, `events.replay.execute`, or `events.replay.force` | `event_id`, `consumer_name`, `mode`, `reason`, `operator_request_id` correlation only, optional `service_owner_approval_id` | Replay request and dry-run result | Replay error codes listed below plus `AUTH_REQUIRED`, `EVENT_REASON_INVALID`, `idempotency.key_reuse` | Required |

List behavior:

- Cursor pagination is required.
- Default limit is 50; maximum limit is 200.
- Sort order is descending `created_at`, then descending `id`, unless an endpoint states otherwise.
- Event payload is never returned by default. A separate payload-inspection endpoint requires sealed compliance approval and is outside MVP scope.
- API errors use the V2-004 stable error envelope. All 4xx and 5xx responses include `error.code`, `error.message`, `request_id`, and redacted safe details only.
- API producers are platform admins or service-internal callers; API consumers are platform diagnostics, support/admin surfaces, replay workers, audit review, and SRE tooling. Payload privacy is redacted by default for every endpoint.

## Background Jobs and Async Work

| Job | Trigger | Payload | Retry | Idempotency | Dead letter | Observability |
|---|---|---|---|---|---|---|
| `event_registry_snapshot_sync` | Deploy or startup | Generated registry hash | Retry 5 times then block readiness | Registry hash | Alert, no DLQ | `event_registry_snapshot_mismatch_total` |
| `outbox_delivery_materializer` | New pending event | `event_id` | Until consumers materialized | `event-materialize:<event_id>` | `consumer_contract_missing` | Materialization count and failures |
| `outbox_dispatcher` | Pending delivery | `delivery_id` | Consumer backoff policy | Delivery idempotency key | Per-consumer DLQ | Lag, attempts, success, failure |
| `outbox_lease_reaper` | Schedule every minute | Expired leases | 5 lease recoveries | `lease-reap:<delivery_id>` | `lease_expired` | Expired lease count |
| `outbox_replay_worker` | Replay request | `replay_request_id` | 3 attempts | Replay idempotency key | Replay request failed | Replay result metrics |
| `event_catalog_generator` | CI nightly and release build | Registry hash | Fail build in CI | Registry hash | Not applicable | Catalog drift metric |
| `outbox_retention_archiver` | Nightly | Tenant, date range, dry-run | Resume by cursor | Archive cursor | Alert on failure | Archive count and lag |

## Permissions Matrix

| Action | Customer | Operator | Owner | Support | Platform admin | System service |
|---|---|---|---|---|---|---|
| View registry catalog | Denied | Denied | Denied | Read redacted only if support role includes platform diagnostics | Allowed with `events.registry.read` | Allowed with service token |
| Publish event | Denied | Denied | Denied | Denied | Denied through API | Allowed only with `events.publish.<event_type>` |
| Register schema | Denied | Denied | Denied | Denied | Code review approval only | Deployment sync only |
| View outbox summary | Denied | Tenant scoped support summary if explicitly granted | Tenant scoped support summary if explicitly granted | Tenant scoped redacted view | Platform scoped with reason | Service scoped |
| View payload | Denied | Denied | Denied | Denied by default; sealed compliance path only | Sealed compliance path only | Handler receives payload only for accepted version |
| View publish rejections | Denied | Denied | Denied | Tenant scoped redacted view if explicitly granted | Allowed with `events.outbox.read` and reason | Service scoped for own producer only |
| Acknowledge DLQ | Denied | Denied | View only if tenant owner and no payload | Denied | Allowed with `events.dlq.acknowledge`, fresh step-up, reason, and idempotency key | Denied |
| Replay dry-run | Denied | Denied | Denied | Denied | Allowed with `events.replay.dry_run`, fresh step-up, reason, and idempotency key | Replay worker validates approved request |
| Replay failed delivery | Denied | Denied | Denied | Denied | Allowed with `events.replay.execute`, fresh step-up, reason, and idempotency key | Replay worker executes approved request |
| Force replay succeeded consumer | Denied | Denied | Denied | Denied | Requires `events.replay.force`, service-owner approval, fresh step-up, reason, and idempotency key | Replay worker executes approved request |
| Archive restore | Denied | Denied | Denied | Denied | Requires `events.archive.restore`, fresh step-up, checksum verification, and reason | Archiver job restores approved manifest |
| Change retention/archive or purge | Denied | Denied | Denied | Denied | Requires V2-052-approved capability; production purge blocked until V2-052/OQ-004 gate passes | Archiver job only |

## Security and Privacy

- Service identities must be authenticated before publisher capability checks.
- Producer capability names are event-specific: `events.publish.order.created`, not broad event-write roles.
- Consumer handlers run under service identity plus event tenant context.
- RLS must deny interactive cross-tenant queries for event, delivery, dead-letter, and replay rows.
- Break-glass payload access is outside MVP and cannot be implemented without V2-052 and privacy owner approval.
- Replay dry-run, replay execution, force replay, dead-letter acknowledgement, archive restore, and any retention override require fresh step-up from V2-026 plus the action-specific capability in the permissions matrix.
- Payloads, headers, and handler errors are redacted before logging, tracing, audit, metrics labels, and alert notifications.
- Dead-letter summaries shown in admin surfaces contain event type, version, consumer, reason, hashes, timestamps, and safe owner metadata, not raw payload.
- Support and owner roles cannot view raw payloads, replay events, acknowledge dead letters, or change retention. They may view only tenant-scoped redacted summaries when explicitly granted diagnostics access.

## Failure Modes

| Failure | Expected behavior | Recovery | Required test |
|---|---|---|---|
| Producer emits unknown event type | Reject before insert with `EVENT_SCHEMA_NOT_ACTIVE`; write audit and `outbox_publish_rejection`; no DLQ. | Producer deploy blocked or rolled back. | Publisher unit and integration test. |
| Producer lacks capability | Reject, audit `events.publish.denied`, write `outbox_publish_rejection`, no outbox row, no DLQ. | Add capability through code review or fix producer. | Security permission test. |
| Payload violates schema | Reject before insert, write `outbox_publish_rejection`, no outbox row, no DLQ. | Fix producer payload or schema version. | Negative fixture test. |
| Payload contains forbidden PII | Reject before insert, audit `events.payload.pii_rejected`, write `outbox_publish_rejection`, no DLQ. | Replace raw value with reference id. | PII scanner test. |
| Dual-publish one version fails validation | Roll back both inserts and business transaction; write one grouped publish rejection. | Fix payload/schema or exit dual-publish. | Dual-publish atomic rollback test. |
| Dispatcher sees unknown version | Create per-consumer dead letter `unknown_version` for the persisted event. | Deploy compatible consumer or replay adapter. | Unknown version integration test. |
| Consumer throws retryable error | Retry with backoff under same idempotency key. | Auto-retry or DLQ after exhaustion. | Worker retry test. |
| Consumer side effect already succeeded | Idempotency returns stored success; no duplicate side effect. | Mark delivery succeeded. | Replay idempotency test. |
| Lease expires mid-handler | Lease reaper uses `outbox_partition_lease.lease_token`; returns to pending until cap, then DLQ. | Replay after owner review. | Lease expiry and stale-token test. |
| Ordering gap detected | Retry for 5 minutes, then DLQ `ordering_gap`. | Investigate missing sequence and replay. | Partition gap test. |
| Tenant suspended with pending deliveries | Stop new lease acquisition; existing leases finish or expire; no cancellation without owner action. | Resume tenant or acknowledge/replay after policy decision. | Suspended tenant delivery pause test. |
| Duplicate replay requests with different keys | Reject while an active replay exists for same `(tenant_id, event_id, consumer_name, mode)` using `EVENT_REPLAY_ALREADY_RUNNING`. | Use stored result or wait for active replay to finish. | Replay concurrency/idempotency test. |
| Handler emits causation event then fails | Handler transaction rolls back both side effect and causation event, or delivery DLQs with `delivery_payload_hash_mismatch` if commit evidence diverges. | Fix handler transaction boundary and replay. | Causation rollback test. |
| Registry snapshot differs by worker | Worker readiness fails; dispatcher pauses. | Deploy consistent registry artifact. | Snapshot mismatch test. |
| Dead-letter replay target no longer accepts version | Dry-run fails with `EVENT_REPLAY_CONSUMER_NOT_COMPATIBLE`. | Add replay adapter or compensating event. | Replay compatibility test. |
| Cold archive restore needed | Restore event, delivery, DLQ, replay, and idempotency rows by tenant/date/event id from `outbox_archive_manifest`. | Replay after checksum verification. | Archive restore test. |
| Production purge requested before V2-052/OQ-004 signoff | Return `EVENT_RETENTION_GATE_BLOCKED`; manifest state becomes `purge_blocked`. | Resolve legal retention gate and legal holds first. | Retention gate test. |

## Edge Cases

- Dual-publish creates v1 and v2 events in one business transaction, and one insert succeeds while the other would fail validation: required behavior is full rollback with no partial outbox rows.
- A consumer is deployed with accepted version metadata but the handler module is missing.
- A new enum value is backward compatible in schema but a consumer lacks explicit unknown-value handling.
- A tenant is suspended while deliveries are pending: required behavior is pause new leases and preserve retry state.
- A dead-letter row is replayed after the producer schema version is deprecated but not retired.
- A replay is requested twice by two admins with different idempotency keys: required behavior is one active replay and deterministic conflict for the second.
- `partition_sequence` is allocated but the surrounding business transaction rolls back.
- A handler emits a causation event and then fails before committing its own transaction: required behavior is atomic rollback or DLQ on divergent commit evidence.
- A large tenant has more than 10,000 pending deliveries in one partition.
- System clock skew affects created timestamps but not sequence ordering.

## UI/UX Requirements

This spec owns no end-user UI. Admin or support surfaces that expose registry, outbox, dead-letter, or replay information must follow these requirements:

- Show redacted metadata by default.
- Never render raw payload in MVP.
- Require explicit reason entry before acknowledge, replay, or force replay.
- Show dry-run result before replay execution.
- Show per-consumer state, attempt count, next retry time, last safe error code, and owning service.
- Link to the owning service runbook for each dead-letter reason.
- Display replay results as succeeded, idempotent no-op, retry scheduled, or dead-lettered.
- Show publish rejections as non-replayable audit evidence with stable failure code, producer service, requested event type/version, correlation id, and redacted request hash.
- Show archive manifests with row count, checksum, legal-hold state, restore state, and purge-blocked reason.
- Display stable error codes from the API contract, not raw exception messages.

## Observability

### Logs

Structured logs must include:

- `request_id`
- `correlation_id`
- `tenant_id`
- `event_id`
- `event_type`
- `schema_version`
- `consumer_name`
- `partition_key_hash`
- `partition_sequence`
- `delivery_state`
- `attempt`
- `error_code`
- `result`

Structured logs must not include raw `payload`, raw `headers`, raw error stack with payload values, phone, email, address, token, payment instrument, or provider secret.

### Metrics

Required metrics:

- `outbox_events_published_total`
- `outbox_events_publish_rejected_total`
- `outbox_publish_rejections_total`
- `outbox_delivery_materialized_total`
- `outbox_delivery_attempts_total`
- `outbox_delivery_succeeded_total`
- `outbox_delivery_failures_total`
- `outbox_dead_letters_total`
- `outbox_replay_requests_total`
- `outbox_replay_succeeded_total`
- `outbox_replay_noop_total`
- `outbox_dispatch_lag_seconds`
- `outbox_partition_lag_seconds`
- `outbox_delivery_attempt_duration_seconds`
- `event_payload_validation_failures_total`
- `event_schema_compatibility_failures_total`
- `event_registry_snapshot_mismatch_total`
- `event_pii_policy_violations_total`
- `event_consumer_idempotency_replays_total`
- `event_catalog_generation_failures_total`
- `event_mvp_schema_gate_failures_total`
- `outbox_archive_manifest_completed_total`
- `outbox_archive_restore_failures_total`
- `outbox_event_status_transitions_total`

Allowed labels:

- `event_type`
- `schema_version`
- `consumer_name`
- `producer_service`
- `reason`
- `state`
- `environment`

Forbidden labels:

- `tenant_id`
- `event_id`
- `aggregate_id`
- `customer_id`
- `phone`
- `email`
- raw exception text

### Alerts

| Severity | Trigger | Primary owner | Escalation route | Dashboard owner |
|---|---|---|---|---|
| P0 | Any dead letter for `payment.*`, `order.*`, `inventory.*`, `audit.*`, `auth.*`, or privacy/export events in production. | Platform/SRE on-call | Service owner plus incident commander immediately | QA/observability owner |
| P0 | `event_registry_snapshot_mismatch_total > 0` for 1 minute. | Platform/SRE on-call | Release owner and backend platform owner immediately | QA/observability owner |
| P1 | `outbox_dispatch_lag_seconds` p95 > 300 for 10 minutes. | Platform/SRE on-call | Owning consumer service after 10 minutes unresolved | QA/observability owner |
| P1 | Any partition lag over 900 seconds. | Platform/SRE on-call | Owning consumer service and tenant support lead | QA/observability owner |
| P1 | PII policy violations greater than zero in production. | Security owner | Privacy/compliance owner immediately | Security owner |
| P2 | Catalog generation failure on nightly main branch. | Backend platform owner | Release owner on next business day | QA/observability owner |
| P2 | Dead-letter rows open longer than 24 hours for non-critical event types. | Owning service | Platform/SRE if unresolved after 48 hours | QA/observability owner |
| P2 | Archive manifest failed or restore checksum mismatch in staging. | Platform/SRE owner | Privacy/compliance owner if production data involved | QA/observability owner |

### Analytics and SLO Ownership

Dashboards are operational analytics, not customer or merchant analytics. They must aggregate by event type, schema version, consumer, producer, reason, state, and environment only.

| Signal | SLO or budget | Owner | Required dashboard panel |
|---|---|---|---|
| Dispatcher lag | p95 under 300 seconds for production queues below documented capacity; error budget owned monthly. | Platform/SRE owner | Queue depth and p95/p99 lag by event type and consumer. |
| Partition lag | Any single partition lag over 900 seconds is a P1. | Platform/SRE owner | Top lagging partition hashes with tenant and aggregate ids redacted. |
| Dead-letter aging | P0 critical rows page immediately; P2 non-critical rows over 24 hours. | Owning service with Platform/SRE escalation | Open DLQ count and oldest age by reason and owner service. |
| Publish rejections | Any production spike above baseline requires owner review; PII violations are P1. | Producer service owner; security for PII | Rejection count by event type, producer, and stable error code. |
| Replay outcomes | Failed replay rate over 5% in a day requires runbook review. | Platform/SRE owner | Replay dry-run, executed, force replay, no-op, failed, and conflict counts. |
| Archive integrity | Any checksum mismatch blocks archive completion. | Platform/SRE owner and privacy/compliance owner | Archive/restore counts, checksum failures, legal-hold blocks, purge-blocked count. |

### Audit Events

Required audit actions:

- `events.schema.activated`
- `events.schema.dual_publish_started`
- `events.schema.deprecated`
- `events.schema.retired`
- `events.publish.denied`
- `events.payload.pii_rejected`
- `events.consumer_contract.changed`
- `events.dead_letter.created`
- `events.dead_letter.acknowledged`
- `events.replay.dry_run`
- `events.replay.executed`
- `events.replay.force_approved`
- `events.replay.force_denied`
- `events.archive.completed`
- `events.archive.restored`
- `events.retention.purge_blocked`

Audit payloads store metadata and hashes, not raw event payload.

## Retention, Archive, Restore, and Purge

Conservative defaults until V2-052/OQ-004:

- Hot `outbox_event`, `outbox_delivery`, `outbox_dead_letter`, `outbox_replay_request`, `outbox_publish_rejection`, and related idempotency evidence are retained for at least 365 days in all environments that carry production-like data.
- Money, order, refund, inventory, audit, auth, privacy/export, and compliance event classes are retained in hot storage for at least 400 days unless V2-052 requires longer.
- Cold archive retention is indefinite until V2-052/OQ-004 approve final retention periods, DPO/compliance owner, legal-hold process, purge approval flow, and evidence retention requirements.
- Production purge is disabled by default. Any purge attempt before the gate passes must fail closed with `EVENT_RETENTION_GATE_BLOCKED`, write `events.retention.purge_blocked`, and leave rows intact.
- Legal hold on a tenant, event type, archive manifest, order/payment aggregate, or compliance investigation blocks purge, destructive overwrite, and archive-object lifecycle deletion.
- Production purge, destructive overwrite, retention shortening, archive lifecycle deletion, and retention-policy enablement remain fail-closed until an approved V2-052/OQ-004 evidence docket exists with `owner_role`, `named_owner`, `decision_required`, `acceptable_evidence`, `artifact_path_or_link`, `approval_scope`, `expiry_or_review_date`, and `verification_command`.
- Role names, placeholder owners, public-law summaries, and spec prose are not approval evidence. DPO/compliance ownership, purge authority, retention periods, legal-hold override, and production approval workflow must not be inferred without the approved artifact path or link and verification command.

Archive behavior:

- `outbox_retention_archiver` first writes a dry-run `outbox_archive_manifest` with canonical row count and checksum.
- Archive apply exports rows in stable order by table name and primary key, writes encrypted cold storage, recomputes checksum from cold storage, and marks the manifest `completed` only when row count and checksum match.
- Hot rows may be marked `archived` only after manifest completion. Physical deletion or purge is blocked in production until V2-052/OQ-004 pass.
- Archive rollback sets the manifest to `restore_required`, restores hot rows from cold storage, verifies checksum, and writes `events.archive.restored`. Dispatcher and replay stay disabled for the affected tenant/date range until restore verification passes.
- Archive restore for replay must restore `outbox_event`, `outbox_delivery`, `outbox_dead_letter`, `outbox_replay_request`, relevant idempotency rows, and audit references needed to prove replay safety.

Production retention gate:

- Required V2-052/OQ-004 outcome: final retention matrix by event class, named DPO/compliance owner, purge capability name, legal-hold override process, required audit evidence, and production approval workflow.
- Engineering gate: production archive can run in dry-run and copy-only modes before V2-052/OQ-004, but production purge or shorter retention cannot ship until the above outcome is recorded and reviewed by Platform/SRE, security, privacy/compliance, and QA/observability owners.
- Missing docket behavior: before the approved V2-052/OQ-004 docket exists, production purge, destructive overwrite, retention shortening, archive lifecycle deletion, and retention-policy enablement return `EVENT_RETENTION_GATE_BLOCKED`; the system preserves rows, archive manifests, cold objects, and audit references.
- Shared docket behavior: a single V2-052/OQ-004 privacy-retention docket may cover this gate only with a V2-051 annex for event classes, production scope, retention periods, legal-hold behavior, purge/archive treatment, audit evidence, approver identity, and review cadence. Without that annex and artifact-backed verification, the evidence remains `missing_evidence`.

## Testing Plan

### Unit Tests

- Event type regex accepts valid dotted kebab-case names and rejects single-segment, uppercase, underscore, and space-containing names.
- Canonical JSON hashing is stable across key order.
- Schema lifecycle rejects edits to active schema hash.
- Compatibility classifier detects optional additions, enum widening, removed fields, renamed fields, type changes, required-field additions, semantic version notes, and PII reclassification.
- PII classifier rejects forbidden fields and values.
- Partition key generation is deterministic and rejects missing template fields.
- Idempotency key construction matches the required formats.
- Envelope hashing includes `occurred_at` and excludes `created_at`; migration fallback from `created_at` to `occurred_at` records audit evidence.
- Schema lifecycle tests prove the new version row enters `dual_publish`, the previous row remains immutable, and downgrade uses lifecycle transitions instead of schema edits.

### Integration Tests

- Publisher insert rolls back with the business transaction.
- Publisher insert succeeds only inside tenant context.
- RLS denies cross-tenant reads for event, delivery, dead-letter, and replay rows.
- Delivery materializer creates exactly one delivery per active consumer contract.
- Dispatcher validates payload against the stored schema hash before handler invocation.
- Consumer idempotency prevents duplicate side effects across retry and replay.
- Lease reaper recovers expired leases and dead-letters after cap.
- `outbox_partition_lease` concurrency test proves one lease per `(consumer_name, tenant_id, partition_key)` and stale `lease_token` cannot release a newer lease.
- Publisher-side schema inactive, payload invalid, PII violation, missing tenant, invalid partition, publish payload mismatch, and producer denied cases create audit/rejection rows and no outbox, delivery, or DLQ rows.
- Unknown version writes `unknown_version` dead letter.
- Ordering gap retries and then dead-letters.
- Registry snapshot mismatch blocks worker readiness.
- Replay dry-run, replay execution, force replay, and DLQ acknowledgement enforce their distinct capabilities, step-up, reason, idempotency key, and service-owner approval where required.
- `outbox_event.status` aggregation transitions match the table for all combinations of succeeded, retrying, dead-lettered, replayed, resolved, and archived deliveries.
- Archive manifest dry-run/apply/restore verifies row count and checksum; production purge fails closed before V2-052/OQ-004 gate.

### Contract Tests

- Every schema has positive, malformed, missing-required-field, extra-field, and forbidden-PII fixtures.
- Each of the eight MVP event versions has an exact owner spec mapping, exact JSON Schema, metadata, synthetic example, and deterministic fixtures before activation; otherwise CI fails with `EVENT_MVP_SCHEMA_OWNER_BLOCKED`.
- Every active `(event_type, schema_version)` has at least one active consumer.
- Every consumer accepted version exists in the registry.
- Every generated TypeScript and Go type compiles.
- Every event metadata file has owner, producer capability, PII classification, partition template, retention class, synthetic example, and rollout note.
- Compatibility tests run against PR base and fail on active schema edits.

### E2E Tests

- Publish `order.created` and verify audit, notifications, admin orders, and reservation consumers receive exactly one effective delivery.
- Dual-publish `order.created` v1 and v2 in one transaction and verify consumers accepting both versions succeed.
- Dual-publish `order.created` v1 and v2 with one invalid payload and verify full rollback with no partial outbox rows.
- Replay a dead-lettered `notification.dispatched` delivery and verify already-succeeded audit consumer remains no-op.
- Replay dry-run fails when consumer no longer accepts the schema version.
- Stop a dispatcher mid-handler, wait for lease expiry, and verify no duplicate side effect.
- Create two events for one order partition and verify the second is not leased before the first succeeds.
- Suspend a tenant with pending deliveries and verify no new leases start, existing leases finish or expire, and retry state is preserved.
- Make a handler emit a causation event and then fail; verify the side effect and causation event roll back together or the delivery dead-letters on divergent evidence.

### Migration Tests

- Expand migration creates all tables, enums, indexes, RLS policies, and generated registry seed rows.
- Migration validates any existing unversioned outbox rows, persists `occurred_at` from source domain timestamp or audited `created_at` fallback, and maps rows to versioned rows or dead-letters them with `payload_validation_failed`.
- Backfill is resumable by tenant and cursor.
- Rollback disables dispatch and replay without dropping event, delivery, dead-letter, replay, idempotency, or audit rows.
- Archive job dry-run count and checksum equal archive job applied count and checksum for a fixed sample; restore verifies the same checksum.

### Observability Tests

- Metrics are emitted with allowed labels only.
- Logs redact payload and forbidden PII.
- Alerts fire in staging for injected DLQ, registry mismatch, PII violation, and partition lag scenarios.
- Dashboard contains queue depth, dispatch lag, partition lag, delivery outcomes, dead letters by reason, replay outcomes, schema versions by state, and registry snapshot hash.
- Alert route tests verify each P0/P1/P2 alert has primary owner, escalation route, and dashboard owner.
- Dashboard tests verify publish rejections, replay outcomes, archive manifests, purge-blocked counts, SLO panels, and forbidden-label absence.

## Acceptance Criteria

- [ ] `BD-051-001` is resolved with named owner specs and exact JSON Schema payload contracts for the eight MVP event versions before this spec is eligible for engineering start.
- [ ] Source schema layout exists under `contracts/events/` with envelope, eight MVP event versions, metadata, exact schemas, and synthetic examples; placeholder catch-all schemas cannot become active.
- [ ] `pnpm events:generate` creates registry, generated types, and catalog deterministically.
- [ ] CI blocks active schema-byte edits and requires a new version for every payload-shape or semantic change.
- [ ] CI verifies every active event version has at least one consumer and every consumer accepted version exists.
- [ ] `outbox_event` persists both `occurred_at` and `created_at`; envelope hashing, API summaries, tests, and migration backfill use `occurred_at` as the domain event timestamp and never silently substitute `created_at`.
- [ ] Publisher helper enforces tenant context, transaction context, producer capability, active schema, payload validation, PII policy, partition key, and non-HTTP publish de-dupe.
- [ ] Publisher-side missing tenant, missing transaction, producer denied, schema inactive, payload invalid, PII violation, invalid partition, and publish payload hash mismatch cases create audit/rejection evidence and no outbox, delivery, or DLQ rows.
- [ ] Outbox inserts are atomic with source business transactions.
- [ ] Dual-publish validates and inserts old and new version rows atomically, defines row lifecycle states, and rolls back both versions on partial validation failure.
- [ ] Dispatcher materializes per-consumer deliveries and enforces consumer accepted versions.
- [ ] `outbox_partition_lease` enforces one active lease per `(consumer_name, tenant_id, partition_key)` under concurrency and supports stale-lock recovery by token.
- [ ] Consumer side effects are exactly-once-effective through delivery de-dupe keyed by `event_id` across retry and replay.
- [ ] Persisted-event unknown versions, schema missing/hash mismatch, dispatcher validation failures, handler retry exhaustion, ordering gaps, lease expiry exhaustion, tenant suspension, dispatcher PII violations, and delivery payload or correlation mismatches create per-consumer dead-letter rows with stable reasons and copied event type/version/partition fields.
- [ ] `outbox_event.status` is recomputed from delivery, DLQ, replay, and archive state according to the aggregation table.
- [ ] Replay dry-run, replay execution, force replay, and DLQ acknowledgement are audited, idempotent, step-up protected, capability-specific, and reuse original `event_id`.
- [ ] Partition sequencing prevents same-consumer same-partition out-of-order dispatch.
- [ ] Payloads, logs, metrics, traces, audit rows, dead-letter summaries, and catalog examples pass PII redaction checks.
- [ ] Dashboards, SLO panels, alert owner routes, escalation routes, and dashboard owners listed in Observability exist and pass staging fault injection.
- [ ] Conservative retention defaults, `outbox_archive_manifest`, archive dry-run/apply/restore checksum behavior, legal-hold blocking, and V2-052/OQ-004 production purge gate are implemented and tested.
- [ ] Migration and rollback tests pass with existing unversioned rows, `occurred_at` backfill, partial backfill resume, worker pause, replay disabled, archive dry-run/restore, and registry downgrade lifecycle transitions.

## Rollout Plan

1. Resolve `BD-051-001`; record named owner specs and exact JSON Schema payload contracts for the eight MVP events.
2. Add schema files, metadata files, fixtures, generated registry, generated types, catalog generator, and CI checks.
3. Deploy expand migration for registry, event, delivery, partition lease, dead-letter, replay, publish rejection, sequence, archive manifest, and idempotency tracking tables.
4. Deploy publisher helper and dispatcher in `validate_only` mode with `events.outbox.dispatcher.enabled = false`.
5. Backfill or classify existing outbox rows by tenant. Rows that already exist and cannot validate enter dead letter with `payload_validation_failed`; new publisher denials use `outbox_publish_rejection`.
6. Enable `events.schema.enforce_pii_gate` in staging and fix all violations.
7. Enable dispatcher in staging for seeded tenants; run publisher, consumer, replay, dead-letter, ordering, status aggregation, archive, and observability tests.
8. Run archive dry-run and copy-only archive in staging; verify restore checksums. Production purge remains disabled until V2-052/OQ-004 gate passes.
9. Enable production for one internal tenant with non-money events first.
10. Enable money, inventory, audit, and privacy event types only after P0 alerts, alert routes, dashboard owners, and runbooks pass staging fault injection.
11. Enable all MVP event types tenant by tenant.
12. After 7 days without open P0 dead letters and without unresolved publish-rejection spikes, permit downstream specs to rely on the registry for production rollout.

Rollback:

- Set `events.outbox.dispatcher.enabled = false` to stop new delivery leases.
- Set `events.outbox.publisher_validation_mode = warn` only if a production incident is caused by false-positive validation; the incident commander and security owner must approve.
- Keep publisher inserts, event rows, delivery rows, idempotency records, dead-letter rows, replay requests, and audit rows.
- Drain already leased deliveries or let leases expire.
- Disable replay with `events.outbox.replay.enabled = false`.
- Run reconciliation report by tenant, event type, consumer, and partition.
- For registry rollback before dual-publish completion, revert the generated registry snapshot so the new row is no longer producer-eligible; keep already-published new-version rows durable and dispatchable to accepting consumers.
- For registry downgrade after activation, transition the new row to `deprecated` and reactivate the previous row only if not retired; never edit active schema bytes.
- For archive rollback, set affected manifests to `restore_required`, restore hot rows from cold storage, verify checksum, and keep dispatcher/replay disabled for the affected tenant/date range until verification passes.
- Re-enable only after registry snapshot, validation, PII, archive checksum, status aggregation, and lag checks pass.

## Implementation Notes

- Prefer JSON Schema and OpenAPI-compatible generation over hand-written validators so Go and TypeScript code use the same registry.
- Store only hashes and redacted summaries in logs and audit rows.
- Use database transactions for business state and outbox insert; do not dispatch before commit.
- Use `outbox_partition_lease` as the canonical lock table for same-consumer same-partition leasing. Advisory locks may be used only as a performance hint and must not be required for correctness.
- Treat old specs and ADR references as evidence only; the rules in this file are the implementation authority for V2-051.

## BLOCKED DECISION

### BD-051-001: Exact MVP Payload Schemas and Owner Specs

- Owner: Product architecture owner with Platform/SRE owner, backend platform owner, and each event owner service.
- Required decision: Assign a named numbered owner spec and owning service for each of `order.created` v1, `order.confirmed` v1, `order.cancelled` v1, `payment.captured` v1, `payment.refunded` v1, `delivery.rider-assigned` v1, `delivery.delivered` v1, and `notification.dispatched` v1. Each owner must approve the exact JSON Schema payload contract, metadata, PII classification, fixtures, compatibility notes, producer allowlist, and consumer contract list.
- Missing evidence: committed `contracts/events/<event_type>/v1.schema.json` and `v1.meta.yaml` files, synthetic fixtures, deterministic compatibility-test results, named numbered owner spec IDs, owning-service approval records, and reviewer approval from Platform/SRE, security, privacy/compliance, and QA/observability. Draft stubs, inferred field lists, placeholder owners, or catch-all object schemas do not resolve this decision.
- Engineering gate: V2-051 is not eligible for engineering start, the eight MVP versions cannot become active, and downstream specs cannot rely on these events until the exact contract files exist under `contracts/events/`, pass deterministic compatibility tests, and are reviewed by Platform/SRE, security, privacy/compliance, QA/observability, and the owner service.

### BD-051-002: Production Retention Matrix

- Owner: Privacy/compliance owner with DPO/compliance owner named by V2-052/OQ-004.
- Required decision: Confirm final retention periods by event class, legal-hold process, purge approval workflow, purge capability name, archive evidence retention, and production DPO/compliance owner.
- Missing evidence: final V2-052/OQ-004 retention matrix, named production DPO/compliance owner, approved purge capability, legal-hold override workflow, required audit evidence, production approval workflow, approved artifact path or link, expiry or review date, and verification command. Platform/SRE may operate archive dry-run and copy-only modes before this evidence exists, but may not shorten retention or destroy production event records.
- Engineering gate: Production archive may run only in dry-run or copy-only mode before this decision. Production purge, destructive overwrite, shorter retention, or lifecycle deletion must fail closed with `EVENT_RETENTION_GATE_BLOCKED`.

## Definition of Done

- `BD-051-001` is resolved and the exact MVP payload contract files, metadata, and fixtures are committed.
- `BD-051-002` is resolved before any production purge or retention-shortening behavior is enabled.
- The registry source tree, generated artifacts, tables, APIs, jobs, flags, metrics, alerts, runbooks, and eight MVP event versions are implemented.
- CI fails on schema immutability violations, missing consumers, missing PII classification, generated artifact drift, compatibility failures, and stale catalog output.
- Staging demonstrates publish, consume, duplicate delivery, unknown version, dead letter, dry-run replay, replay execution, ordering gap, lease expiry, rollback, archive dry-run, and PII rejection.
- Production enablement evidence includes one successful publish, one successful consumer delivery, one idempotent replay no-op, one dead-letter alert test, one denied producer permission test, one partition lag test, and one dashboard screenshot or exported dashboard evidence.
