# V2-051 Core Outbox Expand Migration RLS Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add V2-051 registry, outbox, delivery, partition lease, DLQ, replay, publish rejection, and archive manifest database foundations.
**Architecture:** An expand-only migration creates durable tables with constraints, indexes, forced RLS for tenant-scoped rows, append-only evidence where required, and sqlc query boundaries. No runtime dispatch or replay is enabled by this plan.
**Tech Stack:** Postgres 16.8, goose v3, sqlc, pgx v5, Go 1.26.4.

---

## Source Inputs

- Primary spec: `specs/V2-051-outbox-event-schema-registry-and-versioning.md`
- Required sections: Data Model, Source of Truth and Contract Boundaries, Idempotency Keys, Ordering and Partitioning, Retention Archive Restore and Purge
- Existing migration style: `services/core/migrations/202606280001_v2_004_base_tables.sql`, `services/core/migrations/202606280050_v2_050_api_versioning.sql`
- Existing DB gate: `scripts/repo/db-gate.ts`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:systematic-debugging`.
- [ ] Use `superpowers:requesting-code-review`.

## Owned Files And Directories

- Create: `services/core/migrations/202607030051_v2_051_event_registry_outbox.sql`
- Create: `services/core/internal/db/queries/v2_051_event_registry_outbox.sql`
- Modify: `services/core/sqlc.yaml`
- Create: `services/core/internal/events/registry.go`
- Create: `services/core/internal/events/registry_store.go`
- Create: `services/core/internal/events/registry_store_test.go`
- Create: `services/core/internal/outbox/store.go`
- Create: `services/core/internal/outbox/store_test.go`
- Create: `services/core/internal/outbox/store_integration_test.go`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`

## Tasks

- [ ] Add registry tables.
  - Create `event_schema_registry` with primary key `(event_type, schema_version)`, lifecycle state, schema format, schema JSON/hash, metadata hash, owner service, producer services, producer capability, PII classification, partition key template, ordering class, dual-publish fields, and lifecycle timestamps.
  - Create `event_consumer_contract` with consumer name, owner service, event type, explicit accepted versions, handler reference, idempotency scope, max attempts, ordering requirement, PII access class, side effects, contract hash, and state.
  - Create `event_registry_snapshot` with snapshot hash, generated timestamp, git SHA, source count, active count, blocked MVP count, and sync result.

- [ ] Add outbox tables.
  - Create `outbox_event` with event identity, tenant id, event type/version, aggregate fields, partition key/sequence, payload, payload hash, schema hash, producer metadata, correlation, causation, status, occurred timestamp, created timestamp, and status timestamp.
  - Create `outbox_delivery` with copied event identity fields, consumer name, partition fields, state, attempts, retry/lease fields, idempotency scope, last error code/hash, success timestamp, and dead-letter reference.
  - Create `outbox_partition_lease` with primary key `(consumer_name, tenant_id, partition_key)`, delivery id, sequence, lease owner, lease token, expiry, and timestamps.

- [ ] Add DLQ, replay, rejection, and archive tables.
  - Create `outbox_dead_letter` with copied event fields, reason, reason detail hash, payload/schema hashes, partition fields, attempts, safe summary, state, acknowledgement fields, replay timestamp, and timestamps.
  - Create `outbox_replay_request` with tenant, event id, optional consumer, requester, step-up proof id, operator request id, V2-004 idempotency scope/ref hash, mode, required capability, service-owner approval id, reason, state, result summary, and timestamps.
  - Create `outbox_publish_rejection` with nullable tenant only for missing tenant context, requested event type/version, producer metadata, correlation id, failure code, redacted request hash, audit event id, and created timestamp. Do not add a payload column.
  - Create `outbox_archive_manifest` with dry-run/copy-only archive evidence and no production purge behavior.

- [ ] Add RLS and invariants.
  - Enable and force RLS on tenant-scoped event, delivery, dead-letter, replay, rejection, and archive tables.
  - Enforce no payload index except explicitly approved future data-owner indexes.
  - Enforce active schema immutability with trigger or equivalent guard.
  - Enforce replay force mode requires `service_owner_approval_id`.
  - Enforce publish rejection rows reference immutable `api_audit_log`.

- [ ] Extend DB gate.
  - Fail when V2-051 tables, constraints, indexes, forced RLS policies, or append-only/evidence guards are absent.
  - Fail when publish rejection has a payload column.
  - Fail when production purge or retention shortening can run before V2-052 evidence.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json --spec V2-051
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/events ./internal/outbox -run "TestRegistryStore|TestStore" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/db ./internal/events ./internal/outbox -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- DB gate reports all V2-051 tables and RLS policies.
- Store tests prove tenant isolation, uniqueness, no payload in publish rejection, partition sequence uniqueness, and blocked purge behavior.

## Acceptance Criteria

- [ ] All V2-051 Can Do Now tables exist.
- [ ] Tenant-scoped tables enable and force RLS.
- [ ] Registry and active schema immutability are enforced.
- [ ] Publish rejection rows cannot store raw payloads.
- [ ] Runtime dispatcher, replay, and purge behavior remain disabled.
