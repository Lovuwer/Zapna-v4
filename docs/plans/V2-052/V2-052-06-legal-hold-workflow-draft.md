# V2-052 Legal Hold Workflow Draft Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add legal-hold schema and workflow draft behavior behind disabled production flags, with dry-run retention decisions only.
**Architecture:** Legal holds are modeled as safe, append-audited workflow records. The slice supports request, approval draft, release request, release draft, matching, and replay decision recording without enforcing production legal holds or object legal-hold release.
**Tech Stack:** Go 1.26.4, Postgres 16.8, pgx v5, existing audit and idempotency patterns.

---

## Source Inputs

- Primary spec: `specs/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md`
- Required sections: Legal Hold, Admin and Support Workflows, Background Jobs, Rollback and Degraded Mode Behavior
- Plan dependencies: `V2-052-02-safe-audit-writer.md`, `V2-052-03-redaction-helpers.md`, and `V2-052-05-dry-run-retention-decisions.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-idempotency-pattern`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for any failed test.

## Owned Files And Directories

- Create: `services/core/migrations/202607030055_v2_052_legal_hold_draft.sql`
- Create: `services/core/internal/retention/legal_hold.go`
- Create: `services/core/internal/retention/legal_hold_test.go`
- Create: `services/core/internal/retention/legal_hold_integration_test.go`

## Tasks

- [ ] Write failing state-machine tests for `requested`, `approved`, `active`, `release_requested`, and `released`.
- [ ] Write failing tests that deny self-approval, missing reason code, missing case reference, raw subject identifiers, and missing safe scope hashes.
- [ ] Create `legal_hold` with hold ID, case ID hash, scope type, nullable tenant ID, subject hash, class key, state, reason code, requester hash, approver hash, release requester hash, release approver hash, review due timestamp, safe scope summary, created timestamp, updated timestamp, and released timestamp.
- [ ] Add constraints for allowed states and safe scope types.
- [ ] Add state transition helpers that require creator/approver separation and safe audit events.
- [ ] Add legal-hold matcher draft logic that returns hold matches as safe IDs/hashes and records only dry-run `blocked_by_legal_hold` retention decisions.
- [ ] Add replay helper tests proving legal-hold replay writes new decisions and never mutates old decisions.
- [ ] Add explicit guards that production enforcement, object legal-hold release, sealed artifact download, physical deletion pause enforcement, and live purge are disabled.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/retention -run "TestLegalHold" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/retention -run TestLegalHoldIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- State-machine tests pass for allowed transitions and denial cases.
- Integration tests prove safe persistence, immutable decision replay, and no production enforcement.

## Acceptance Criteria

- [ ] Legal-hold workflow draft records safe state, scope, and audit facts.
- [ ] Matching and replay produce dry-run decisions only.
- [ ] Production legal-hold enforcement, object legal-hold release, physical deletion pause enforcement, and sealed downloads remain disabled.
