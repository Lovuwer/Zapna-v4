# V2-051 DLQ Replay Request State Model Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add redacted DLQ state handling and replay request models while keeping replay execution disabled until V2-048 and V2-026 controls are available.
**Architecture:** Admin/read models expose safe summaries, acknowledgement and replay requests use V2-004 idempotency scopes, and execution workers fail closed when replay flag or step-up/capability checks are unavailable.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, V2-004 idempotency, V2-026 step-up integration points.

---

## Source Inputs

- Primary spec: `specs/V2-051-outbox-event-schema-registry-and-versioning.md`
- Required sections: Replay a Dead-Letter Row, Replay Behavior, Idempotency Keys, API Surface, Permissions Matrix, Dead-letter triage states
- Existing patterns: V2-004 error envelope, idempotency middleware, V2-026 step-up guard integration points

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:systematic-debugging`.
- [ ] Use `superpowers:requesting-code-review`.

## Owned Files And Directories

- Create: `services/core/internal/outbox/dlq.go`
- Create: `services/core/internal/outbox/replay.go`
- Create: `services/core/internal/outbox/replay_disabled_test.go`
- Modify: `services/core/internal/api`
- Modify: `services/core/internal/httpserver`
- Modify: `packages/api-contracts`
- Modify: `packages/api-client-ts` only for generated-client drift if route contracts are added.

## Tasks

- [ ] Add redacted read models.
  - Schema summaries expose event type, version, lifecycle, owner service, producer services, consumer names, hashes, and timestamps.
  - Outbox summaries expose event type/version, status, occurred_at, created_at, producer service, partition key hash, and hashes.
  - Dead-letter summaries expose event type/version, consumer, reason, state, attempts, safe summary, hashes, and timestamps.
  - No read model returns raw payload by default.

- [ ] Add API contracts in disabled-safe form.
  - `GET /v1/platform/events/schemas`
  - `GET /v1/platform/events/schemas/{event_type}/versions/{schema_version}`
  - `GET /v1/platform/events/consumers`
  - `GET /v1/platform/events/outbox`
  - `GET /v1/platform/events/dead-letters`
  - `POST /v1/platform/events/dead-letters/{id}/acknowledge`
  - `POST /v1/platform/events/replay-requests`
  - Mutating routes require capability and step-up integration points, but execution remains disabled if V2-026 integration is unavailable.

- [ ] Add DLQ acknowledgement model.
  - Require idempotency scope `event-dlq-ack:<dead_letter_id>`.
  - Require reason text and operator request id as correlation only.
  - Same idempotency key plus same request replays response.
  - Same key plus different request fails with `idempotency.key_reuse`.
  - Acknowledgement never deletes the DLQ row.

- [ ] Add replay request model.
  - Require idempotency scope `event-replay:<event_id>`.
  - Require mode-specific capability names `events.replay.dry_run`, `events.replay.execute`, and `events.replay.force`.
  - Require `service_owner_approval_id` for force replay.
  - Without V2-048 replay flag and V2-026 step-up verifier, return `EVENT_REPLAY_NOT_AUTHORIZED` or `EVENT_REPLAY_STEP_UP_REQUIRED` before side effects.
  - Dry-run validates state but does not invoke handlers.
  - Replay execution worker remains disabled by default.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/outbox ./internal/httpserver -run "TestDLQ|TestReplay|TestEventsAdmin" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-051
corepack pnpm api:generate --report json --spec V2-051
corepack pnpm api:check-drift --report json --spec V2-051
```

Expected output:

- Read models redact payloads and PII.
- Replay request execution is disabled without V2-048 plus V2-026 controls.
- Idempotency mismatch behavior matches V2-004.
- API gates accept route metadata and generated client output.

## Acceptance Criteria

- [ ] DLQ and replay data models exist.
- [ ] Admin/read surfaces expose only redacted summaries.
- [ ] Mutating replay/DLQ actions are idempotent.
- [ ] Replay execution remains fail-closed until dependencies land.
