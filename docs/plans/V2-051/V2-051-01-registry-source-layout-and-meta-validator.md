# V2-051 Registry Source Layout And Meta Validator Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Create the V2-051 event contract source tree, envelope schema, metadata schema, and metadata validation tests.
**Architecture:** `contracts/events` becomes the source of truth. Generated artifacts under `packages/api-contracts/events` are derived only and must not override source files.
**Tech Stack:** JSON Schema Draft 2020-12, YAML, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Ajv.

---

## Source Inputs

- Primary spec: `specs/V2-051-outbox-event-schema-registry-and-versioning.md`
- Required sections: Source of Truth and Contract Boundaries, Functional Requirements FR-001 through FR-004, Envelope Schema, Event Contract Release Bundle, PII Classification
- Existing references: `specs/_event_schema_registry.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:systematic-debugging` for any failing schema or drift check.
- [ ] Use `superpowers:requesting-code-review`.

## Owned Files And Directories

- Create: `contracts/events/README.md`
- Create: `contracts/events/envelope.schema.json`
- Create: `contracts/events/metadata.schema.json`
- Create: `contracts/events/fixtures/envelope.valid.json`
- Create: `contracts/events/fixtures/envelope.invalid-missing-tenant.json`
- Create: `packages/api-contracts/events/README.md`
- Create: `scripts/repo/events-metadata.test.mjs`
- Modify: `package.json` only to reserve `events:validate`, `events:generate`, and `events:compatibility` script names if absent.

## Tasks

- [ ] Add `contracts/events/README.md`.
  - State that `contracts/events/<event_type>/v<N>.schema.json` and `v<N>.meta.yaml` are the only source of truth.
  - State that generated registries, generated language types, catalogs, worker caches, and dashboards are derived artifacts.
  - State that raw secrets, auth credentials, payment instruments, phone numbers, email, address, and raw Indian PII are forbidden.
  - State that the eight MVP event identities are blocked until `BD-051-001`.

- [ ] Add `contracts/events/envelope.schema.json`.
  - Use Draft 2020-12.
  - Require `event_id`, `tenant_id`, `event_type`, `schema_version`, `aggregate_type`, `partition_key`, `partition_sequence`, `occurred_at`, `producer`, `correlation_id`, `schema_hash`, and `payload_hash`.
  - Allow nullable `aggregate_id` and `causation_id`.
  - Enforce event type regex `^[a-z][a-z0-9-]*(\.[a-z][a-z0-9-]*)+$`.
  - Enforce `schema_version` as integer `minimum: 1`.
  - Enforce `schema_hash` and `payload_hash` as lowercase SHA-256 hex strings.
  - Set `additionalProperties: false`.

- [ ] Add `contracts/events/metadata.schema.json`.
  - Require `event_type`, `schema_version`, `lifecycle_state`, `owning_service`, `owner_spec_id`, `producer_allowlist`, `producer_capability`, `consumer_contracts`, `privacy_or_pii_classification`, `retention_class`, `ordering_key`, `dedupe_or_consumer_identity_key`, `fixture_paths`, `compatibility_notes`, `reviewer_approval_refs`, and `rollout_note`.
  - Permit lifecycle states `draft`, `active`, `dual_publish`, `deprecated`, `retired`, `rejected`, and `blocked_pending_owner_decision`.
  - Enforce `producer_capability` equals `events.publish.<event_type>`.
  - Enforce each consumer `idempotency_scope` equals `event-consume:<consumer_name>`.
  - Reject wildcard versions, open-ended ranges, and `latest`.
  - Require `activation_allowed: false` when lifecycle state is `blocked_pending_owner_decision`.

- [ ] Add envelope fixtures and tests.
  - Valid fixture uses synthetic UUIDs, `system.event_contract_probe`, schema version `1`, producer service `core`, and synthetic hash values.
  - Invalid fixture omits `tenant_id`.
  - Tests prove the valid fixture passes and invalid fixture fails.

## Verification Commands

```powershell
corepack pnpm events:validate -- --spec V2-051 --report json
node --experimental-strip-types --test scripts/repo/events-metadata.test.mjs
corepack pnpm repo:test:unit --report json
```

Expected output:

- Valid envelope fixture passes.
- Missing-tenant fixture fails with a stable V2-051 validation error.
- Metadata schema rejects wildcard consumer versions and mismatched producer capability.

## Acceptance Criteria

- [ ] `contracts/events` exists and names source-of-truth rules.
- [ ] The envelope schema contains every V2-051 envelope field and rejects unregistered extra fields.
- [ ] Metadata schema covers every V2-051 required metadata field.
- [ ] Synthetic fixtures contain no raw PII or production-looking identifiers.
