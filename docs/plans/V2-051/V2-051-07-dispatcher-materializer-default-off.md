# V2-051 Dispatcher Materializer Default Off Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add delivery materializer and dispatcher scaffolding that is disabled by default and fail-closed until V2-048 flag evaluation lands.
**Architecture:** The materializer can create per-consumer delivery rows in tests and controlled local flows. Dispatcher leasing and handler invocation are wired behind a fail-closed flag adapter and must not run in production until `events.outbox.dispatcher.enabled` is available from V2-048.
**Tech Stack:** Go 1.26.4, pgx v5, V2-004 jobs, Postgres partition leases.

---

## Source Inputs

- Primary spec: `specs/V2-051-outbox-event-schema-registry-and-versioning.md`
- Required sections: Consume an Event, Background Jobs and Async Work, Ordering and Partitioning, Failure Modes, Rollout Plan and Rollback
- Existing job patterns: `services/core/internal/jobs`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:systematic-debugging`.
- [ ] Use `superpowers:requesting-code-review`.

## Owned Files And Directories

- Create: `services/core/internal/outbox/materializer.go`
- Create: `services/core/internal/outbox/dispatcher.go`
- Create: `services/core/internal/outbox/flags.go`
- Create: `services/core/internal/outbox/materializer_test.go`
- Create: `services/core/internal/outbox/dispatcher_disabled_test.go`
- Modify: `services/core/internal/jobs`

## Tasks

- [ ] Add fail-closed flag adapter for dispatcher paths.
  - Reference exact keys `events.outbox.dispatcher.enabled`, `events.outbox.replay.enabled`, `events.outbox.publisher_validation_mode`, `events.schema.dual_publish.enabled`, `events.schema.enforce_pii_gate`, `events.catalog.generation.enabled`, and `events.retention.archiver.enabled`.
  - Until V2-048 runtime evaluator exists, return disabled for dispatcher, replay, catalog generation, dual publish, and archiver runtime paths.
  - Treat missing or invalid flag values as disabled.

- [ ] Add delivery materializer.
  - For a persisted event, read active consumer contracts that explicitly accept its version.
  - Create exactly one `outbox_delivery` row per accepted consumer.
  - Missing consumer contract for a persisted event creates DLQ reason `consumer_contract_missing`.
  - Do not dispatch or invoke handlers in materializer.

- [ ] Add disabled dispatcher skeleton.
  - On startup, check generated registry snapshot hash against DB snapshot.
  - If mismatch, fail readiness and increment `event_registry_snapshot_mismatch_total`.
  - If dispatcher flag is disabled or unavailable, do not lease deliveries and emit a safe disabled-state log without payloads.
  - If enabled in test harness only, lease by earliest eligible partition sequence using `outbox_partition_lease`.
  - Require token-matched release or renewal.

- [ ] Add job registration in disabled state.
  - Register descriptors for `outbox_delivery_materializer`, `outbox_dispatcher`, `outbox_lease_reaper`, and `outbox_replay_worker`.
  - Production scheduler keeps dispatcher, reaper, and replay disabled until V2-048 runtime flags exist.
  - Unit tests prove disabled jobs exit without side effects.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/outbox ./internal/jobs -run "TestMaterializer|TestDispatcherDisabled|TestOutboxFlag" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/jobs -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- Materializer creates deterministic delivery rows for accepted versions.
- Dispatcher does not lease or invoke handlers when V2-048 flag evaluation is unavailable.
- Registry snapshot mismatch blocks readiness.
- Disabled dispatcher path does not log raw payload data.

## Acceptance Criteria

- [ ] Delivery materialization exists and is testable.
- [ ] Dispatcher runtime is disabled by default.
- [ ] Flag keys are referenced exactly and fail closed until V2-048 lands.
- [ ] Partition lease skeleton enforces token safety in test harness paths.
