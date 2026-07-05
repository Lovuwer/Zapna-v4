# V2-052 Retention Class Registry Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the provisional retention class registry, approval-record shell, table binding registry, and inventory checks with production approval disabled.
**Architecture:** Expand-only tables seed conservative classes as `disabled`, `blocked_pending_approval`, or `proposed_pending_approval`. Gates reject `approved` rows and destructive strategies that could run before legal, finance, privacy, security, SRE, and source-owner approvals exist.
**Tech Stack:** Postgres 16.8, goose v3, pgx v5, Go 1.26.4, Node.js 22.16.0 repo gates.

---

## Source Inputs

- Primary spec: `specs/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md`
- Required sections: Retention Class Registry, Conservative Default Retention Policy, Data Model `retention_class`, `production_approval_record`, `retention_table_binding`, `retention_binding_inventory`
- Existing DB gate: `scripts/repo/db-gate.ts`
- Plan dependency: `docs/plans/V2-052/V2-052-03-redaction-helpers.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:zapna-with-tenant` for tenant-scoped binding tests.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for any failed gate.

## Owned Files And Directories

- Create: `services/core/migrations/202607030053_v2_052_retention_registry.sql`
- Create: `services/core/internal/retention/class_registry.go`
- Create: `services/core/internal/retention/class_registry_test.go`
- Create: `services/core/internal/retention/class_registry_integration_test.go`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`

## Tasks

- [ ] Add failing DB gate tests that expect retention registry tables, status checks, seed class rows, and no `approved` seed rows.
- [ ] Create `retention_class` with class key, display name, owner spec, legal basis metadata, provisional retention days, warm retention days, erasure strategy, `worm_required`, `default_object_lock_days`, status, review dates, policy version, and timestamps.
- [ ] Constrain status to `disabled`, `blocked_pending_approval`, `proposed_pending_approval`, and `approved`, while seeding only non-approved statuses.
- [ ] Constrain strategy to `physical_delete`, `minimize_then_delete`, `redact_in_place`, `retain_sealed_only`, and `dry_run_only`.
- [ ] Add a check that `disabled` classes have zero destructive scheduling authority and cannot be used for active enforcement.
- [ ] Create `production_approval_record` as a shell for future approval evidence with status defaulting to non-approved states.
- [ ] Create `retention_table_binding` with source kind/name, class key, policy version, owner spec, redaction handler key, delete handler key, legal-hold matcher key, enabled flag, and approval evidence reference.
- [ ] Create `retention_binding_inventory` for generated inventory snapshots and binding gap reporting.
- [ ] Seed only conservative can-do-now class rows from the spec as `blocked_pending_approval` or `proposed_pending_approval`.
- [ ] Add registry helpers that load classes and return `retention.binding_missing` or `retention.policy_unapproved` for absent, disabled, or unapproved rows.
- [ ] Extend `db:migration:check --spec V2-052` to reject approved seed rows, duplicate enabled bindings, missing class rows, and forbidden destructive authority.

## Verification Commands

```powershell
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs
corepack pnpm db:migration:check --report json --spec V2-052
Push-Location services/core; go test ./internal/retention -run "TestRetentionClassRegistry" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/retention -run TestRetentionClassRegistryIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- DB gate reports registry tables, status constraints, seed rows, and no approved class promotion.
- Unit tests prove disabled/unapproved class behavior fails closed.
- Integration tests prove uniqueness, class loading, and binding gap behavior.

## Acceptance Criteria

- [ ] Retention class and binding registry tables exist without enabling production approval or destructive enforcement.
- [ ] Seed rows are non-approved only.
- [ ] Missing, disabled, duplicate, or unapproved bindings fail closed.
- [ ] No class can authorize physical deletion, production purge, live legal-hold enforcement, or WORM/Object Lock behavior in this phase.
