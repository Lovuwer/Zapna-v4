# V2-051 Publisher Validation Rejection Evidence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement publisher validation and safe publisher-side rejection evidence without activating domain producers.
**Architecture:** Producers can publish only through a Go helper inside a tenant-scoped transaction. With V2-048 still in progress, the helper runs in validate-only/default-deny mode unless tests inject an explicit local test policy.
**Tech Stack:** Go 1.26.4, pgx v5, JSON Schema validation, V2-004 tenant context, V2-004 idempotency records, V2-004 audit writer.

---

## Source Inputs

- Primary spec: `specs/V2-051-outbox-event-schema-registry-and-versioning.md`
- Required sections: Publish an Event, Functional Requirements FR-006 through FR-010, Idempotency Keys, Failure Modes, Audit Events
- Existing patterns: `services/core/internal/idempotency`, `services/core/internal/audit`, `services/core/internal/jobs/worker_context.go`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:systematic-debugging`.
- [ ] Use `superpowers:requesting-code-review`.

## Owned Files And Directories

- Create: `services/core/internal/events/validator.go`
- Create: `services/core/internal/events/validator_test.go`
- Create: `services/core/internal/outbox/publisher.go`
- Create: `services/core/internal/outbox/publisher_test.go`
- Create: `services/core/internal/outbox/publisher_integration_test.go`
- Create: `services/core/internal/outbox/rejection.go`
- Create: `services/core/internal/outbox/rejection_test.go`
- Modify: `services/core/internal/audit`
- Modify: `services/core/internal/observability`

## Tasks

- [ ] Define publisher inputs.
  - Require event type, schema version, aggregate type, aggregate id, payload, producer command key, producer service, producer module, producer git SHA, correlation id, and occurred timestamp.
  - Treat `producer_command_key` as non-HTTP publish de-dupe identity only.
  - Load tenant id from V2-004 tenant transaction context; do not accept tenant id from caller input.

- [ ] Validate context and registry.
  - Reject missing tenant context with `EVENT_PUBLISH_TENANT_REQUIRED`.
  - Reject missing transaction with `EVENT_PUBLISH_TX_REQUIRED`.
  - Fetch `(event_type, schema_version)` from `event_schema_registry`.
  - Require lifecycle state active or dual-publish for real publish.
  - With V2-048 unavailable, fail closed for runtime activation and allow only test-local validation mode.
  - Validate producer service and producer capability.

- [ ] Validate payload and partition.
  - Validate payload JSON against stored schema JSON and schema hash.
  - Compute canonical payload hash.
  - Reject forbidden PII according to metadata.
  - Generate partition key from metadata.
  - Reject partition keys that use raw PII payload fields.
  - Allocate partition sequence in the same transaction as event insert.

- [ ] Add publish de-dupe.
  - Use V2-004 idempotency storage with scope `outbox-publish:<producer_service>:<business_scope>`.
  - Same key plus same canonical request returns stored event identity.
  - Same key plus different canonical request fails before outbox insert.

- [ ] Add safe rejection evidence.
  - Insert `outbox_publish_rejection` only for pre-outbox failures.
  - Never create delivery or DLQ rows for pre-outbox rejection.
  - Use stable failure codes: tenant required, transaction required, schema inactive, producer forbidden, payload invalid, PII policy violation, partition invalid, idempotency mismatch, and flag disabled.
  - Audit action `events.publish.denied`; for PII policy failures also emit `events.payload.pii_rejected`.
  - Store hashes and safe metadata only.
  - Increment low-cardinality rejection metrics with allowed labels only.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/events ./internal/outbox -run "TestValidator|TestPublisher|TestPublishRejection" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/outbox -run TestPublisherIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- Missing tenant, missing transaction, inactive schema, producer denied, invalid payload, forbidden PII, invalid partition, flag disabled, and publish hash mismatch all fail before outbox insert.
- Valid synthetic local test publish inserts one event atomically with the business transaction.
- Runtime activation remains fail-closed while V2-048 flag evaluation is unavailable.

## Acceptance Criteria

- [ ] Producers can publish only through the helper.
- [ ] Failed validation creates no outbox row.
- [ ] Publisher-side failures write safe rejection/audit evidence when safe.
- [ ] Runtime publishing remains default-deny until V2-048 controls exist.
