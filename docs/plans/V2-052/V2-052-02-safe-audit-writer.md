# V2-052 Safe Audit Writer Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a safe V2-052 audit writer facade that validates fields before writing and fails closed when required audit writes cannot persist.
**Architecture:** The writer wraps existing audit validation patterns, writes to the V2-052 `audit_event` table, and keeps general audit payloads separate from sealed evidence metadata. Required writes return `audit.ErrAuditWriteFailed` on validation or persistence failure.
**Tech Stack:** Go 1.26.4, pgx v5, existing `services/core/internal/audit`, Postgres 16.8.

---

## Source Inputs

- Primary spec: `specs/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md`
- Required sections: Safe Audit Fields, API Contract audit requirements, Observability, Testing Plan
- Existing validation: `services/core/internal/audit/audit.go`
- Existing writer pattern: `services/core/internal/audit/postgres_writer.go`
- Plan dependency: `docs/plans/V2-052/V2-052-01-audit-event-shape.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:zapna-idempotency-pattern` when idempotency hashes appear in audit events.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for any failed gate.

## Owned Files And Directories

- Create: `services/core/internal/audit/v2_052_writer.go`
- Create: `services/core/internal/audit/v2_052_writer_test.go`
- Create: `services/core/internal/audit/v2_052_writer_integration_test.go`
- Modify: `services/core/internal/audit/audit.go`
- Modify: `services/core/internal/audit/audit_test.go`

## Tasks

- [ ] Write a failing unit test proving `RequiredV2052EventWrite` rejects a nil writer for required audit events.
- [ ] Write a failing unit test proving `RequiredV2052EventWrite` rejects unsafe payload fields before calling the writer.
- [ ] Write a failing unit test proving optional best-effort V2-052 audit writes never mask validation failures when used on protected or destructive-adjacent paths.
- [ ] Implement `V2052EventWriter`, `RequiredV2052EventWrite`, and `MemoryV2052EventWriter` using the same error style as existing `audit.RequiredWrite`.
- [ ] Implement `NewPostgresV2052EventWriter(pool)` that inserts only the V2-052 safe fields from plan 01.
- [ ] Add tests for event names from the can-do-now scope: `retention.audit_recorded`, `retention.class.proposed`, `retention.binding.validation_failed`, `retention.decision.recorded`, `legal_hold.requested`, `legal_hold.release_requested`, and `retention.protected_action_denied`.
- [ ] Add tests proving the writer rejects raw phone, email, OTP, token, bearer header, cookie, IP address, address, object key, object URI, provider payload, request body, response body, and support free text.
- [ ] Add an integration test proving a failed DB insert returns `audit.ErrAuditWriteFailed` and does not run the caller's protected mutation callback.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/audit -run "TestV2052Writer|TestRequiredV2052EventWrite|TestV2052AuditSafety" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/audit -run TestV2052WriterIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- Writer unit tests pass for required writes, unsafe payload rejection, cloned memory writes, and safe event names.
- Integration tests prove Postgres persistence and fail-closed behavior.
- If Postgres is unavailable, the integration verification is blocked with the exact missing `ZAPNA_TEST_DATABASE_URL` or service startup blocker.

## Acceptance Criteria

- [ ] Required V2-052 audit writes fail closed when validation or persistence fails.
- [ ] Writer tests prove no raw PII, secrets, object locators, or free text enter `audit_event`.
- [ ] The writer does not implement WORM sealing, Object Lock, sealed downloads, or production legal-hold enforcement.
