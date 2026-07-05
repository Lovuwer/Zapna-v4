# V2-052 Dry-Run Retention Decisions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add immutable dry-run retention decisions and deterministic legal-calendar fixtures without performing physical deletion, purge, cold migration, or production TTL enforcement.
**Architecture:** The classifier reads provisional registry data, legal-calendar rules, and legal-hold draft matches, then records immutable `retention_decision` rows with safe hashes and no-op actions. Destructive candidate actions are converted to `dry_run_only`, `skip_unapproved_policy`, or `blocked_by_legal_hold`.
**Tech Stack:** Go 1.26.4, Postgres 16.8, pgx v5, Asia/Kolkata fixed-date fixture tests.

---

## Source Inputs

- Primary spec: `specs/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md`
- Required sections: Legal Calendar Rule Fixtures, Retention Decision, DPDP Erasure Interaction, Testing Plan
- Plan dependencies: `V2-052-03-redaction-helpers.md` and `V2-052-04-retention-class-registry.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-idempotency-pattern` for classify/replay commands.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for any failed test.

## Owned Files And Directories

- Create: `services/core/migrations/202607030054_v2_052_retention_decisions.sql`
- Create: `services/core/internal/retention/decision.go`
- Create: `services/core/internal/retention/decision_test.go`
- Create: `services/core/internal/retention/legal_calendar.go`
- Create: `services/core/internal/retention/legal_calendar_test.go`
- Create: `services/core/internal/retention/decision_integration_test.go`

## Tasks

- [ ] Write failing legal-calendar tests for LC-052-001 through LC-052-010 using fixed Asia/Kolkata dates from the spec.
- [ ] Write a failing test proving `financial_invoice` picks the later of the GST 72-month floor and Companies Act eight-financial-year floor.
- [ ] Write a failing test proving leap-day fixed-day calculations match LC-052-009.
- [ ] Create `retention_decision` with `decision_id`, nullable `tenant_id`, `source_kind`, `source_name`, `row_reference_hash`, `subject_hash`, `class_key`, `policy_version`, `action`, `retain_until_at`, `scheduled_delete_at`, `legal_hold_id`, `dry_run`, `reason_code`, `error_code`, `idempotency_key_hash`, `safe_summary`, `created_at`, and nullable `completed_at`.
- [ ] Add an append-only trigger that rejects update and delete.
- [ ] Implement legal-calendar helpers with deterministic date math and no wall-clock dependency in tests.
- [ ] Implement a dry-run classifier that records `dry_run_only` for destructive candidates when the class is not approved.
- [ ] Implement `skip_unapproved_policy` for unapproved or disabled classes and `blocked_by_legal_hold` for active draft holds.
- [ ] Ensure `physical_delete`, `minimize_then_delete`, `redact_in_place`, and `retain_sealed_only` are never executed by this slice; they may appear only as planned candidates in safe decision metadata.
- [ ] Add integration tests proving decision rows are immutable and tenant-separated.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/retention -run "TestLegalCalendar|TestDryRunRetentionDecision|TestNoPhysicalDeletion" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/retention -run TestRetentionDecisionIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- Legal-calendar fixture tests pass with deterministic retain-until timestamps.
- Dry-run classifier tests prove destructive candidates do not mutate source rows.
- Integration tests prove immutable decision rows and tenant separation.

## Acceptance Criteria

- [ ] Every retention decision is written before any destructive-adjacent work.
- [ ] Can-do-now decisions are dry-run, skipped, or blocked only.
- [ ] No physical deletion, production purge, warm-row delete, or cold migration code is executed.
- [ ] Decision rows contain safe hashes and summaries only.
