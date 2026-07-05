# V2-052 Audit Event Shape Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the V2-052 safe `audit_event` shape as an append-only, expand-only foundation without enabling WORM/Object Lock or production sealing claims.
**Architecture:** A new migration adds source-of-truth audit metadata with safe columns only. The table is append-only, tenant-aware where applicable, and compatible with existing `services/core/internal/audit` validation.
**Tech Stack:** Postgres 16.8, goose v3, pgx v5, Go 1.26.4, existing DB gate tooling.

---

## Source Inputs

- Primary spec: `specs/V2-052-audit-log-data-retention-matrix-legal-driven-per-class-ttls.md`
- Required sections: Source of Truth and Enforcement Boundaries, Data Model `audit_event`, Safe Audit Fields, Testing Plan
- Existing audit code: `services/core/internal/audit/audit.go`
- Existing audit writer: `services/core/internal/audit/postgres_writer.go`
- Existing base audit migration: `services/core/migrations/202606280001_v2_004_base_tables.sql`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.
- [ ] Use `superpowers:systematic-debugging` before changing fixes for any failed gate.

## Owned Files And Directories

- Create: `services/core/migrations/202607030052_v2_052_audit_event_foundation.sql`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`
- Create: `services/core/internal/audit/v2_052_event.go`
- Create: `services/core/internal/audit/v2_052_event_test.go`
- Create: `services/core/internal/audit/v2_052_event_integration_test.go`

## Tasks

- [ ] Add a failing DB gate test that expects the V2-052 audit table, append-only trigger, and safe column list to exist.
- [ ] Run `node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-052"` and confirm it fails because the V2-052 audit schema is absent.
- [ ] Create an expand-only migration for `audit_event` with `event_id`, `schema_version`, `event_name`, nullable `tenant_id`, `actor_hash`, `target_type`, `target_hash`, `request_id`, `correlation_id`, `decision`, `reason_code`, `retention_class`, `policy_version`, `idempotency_key_hash`, `payload`, `pii_class`, `redaction_version`, and `created_at`.
- [ ] Add checks that `schema_version = 'audit-event-v1'`, `pii_class = 'safe_operational_metadata'`, and `payload` is a JSON object.
- [ ] Add an append-only trigger that rejects `UPDATE` and `DELETE`.
- [ ] Add indexes for `created_at`, `event_name`, `tenant_id`, `retention_class`, and `(target_type, target_hash)`.
- [ ] Do not add object URI, object key, raw actor ID, raw target ID, raw subject ID, raw primary key, raw support note, raw request body, raw response body, phone, email, address, GPS, PAN, Aadhaar, OTP, token, secret, or provider payload columns.
- [ ] Add `audit.V2052Event` and validation helpers that reject missing required fields and unsafe payload values before any DB write.
- [ ] Add integration tests that prove append-only behavior and safe column constraints against Postgres.
- [ ] Extend `db:migration:check --spec V2-052` to fail if the table, trigger, indexes, schema check, or forbidden-column checks are absent.

## Verification Commands

```powershell
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs
corepack pnpm db:migration:check --report json --spec V2-052
Push-Location services/core; go test ./internal/audit -run "TestV2052Event" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test ./internal/audit -run TestV2052AuditEventIntegration -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- Unit tests pass for required-field validation and unsafe payload denial.
- DB gate reports the V2-052 audit table, append-only trigger, safe columns, and forbidden-column checks as present.
- Integration tests prove update/delete rejection and safe insert behavior.
- If Postgres is unavailable, the integration verification is blocked with the exact missing `ZAPNA_TEST_DATABASE_URL` or service startup blocker.

## Acceptance Criteria

- [ ] `audit_event` is append-only and schema-versioned.
- [ ] The schema stores only safe fields, hashes, reason codes, policy metadata, and safe payload JSON.
- [ ] The table does not claim WORM/Object Lock, sealed evidence, or production legal immutability.
- [ ] V2-052 DB gate checks block missing append-only and forbidden-column controls.
