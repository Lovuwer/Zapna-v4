# V2-032 Guardrail Event Store Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Persist tiny source-truth guardrail assertion events with safe references and no raw import, POS, AI, customer, or support data.
**Architecture:** An expand-only migration adds `source_truth_guardrail_event` and sqlc queries. A small store records assertion outcomes and links high-risk blocks to `api_audit_log` without introducing product tables.
**Tech Stack:** Postgres 16.8, goose v3, sqlc, pgx v5, Go 1.26.4, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Inputs

- Primary spec section: Core Data Model, `source_truth_guardrail_event`
- Prior plan: `docs/plans/V2-032/V2-032-02-source-truth-assertion-runtime.md`
- Existing DB baseline: `services/core/migrations/202606280001_v2_004_base_tables.sql`
- Existing sqlc config: `services/core/sqlc.yaml`
- Existing DB gate: `scripts/repo/db-gate.ts` and `scripts/repo/db-gate.test.mjs`

## Mandatory Worker Skills

- [ ] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice, then keep commits scoped to the owned files below.
- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:systematic-debugging` before fixing failed migration or integration tests.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/migrations/202607050032_v2_032_source_truth_guardrail_event.sql`
- Create: `services/core/internal/db/queries/v2_032_source_truth_guardrails.sql`
- Modify: `services/core/sqlc.yaml`
- Create: `services/core/internal/sourcetruth/store.go`
- Create: `services/core/internal/sourcetruth/store_test.go`
- Create: `services/core/internal/sourcetruth/store_integration_test.go`
- Modify: `services/core/internal/sourcetruth/handlers.go`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`

## Tasks

- [ ] Create `source_truth_guardrail_event` with `event_id UUID PRIMARY KEY`, `tenant_id UUID NOT NULL`, `store_id UUID NOT NULL`, `outlet_id UUID NOT NULL`, `source_spec TEXT NOT NULL`, `guardrail_code TEXT NOT NULL`, `result TEXT NOT NULL`, `safe_ref TEXT NOT NULL`, `audit_event_id UUID`, and `created_at TIMESTAMPTZ NOT NULL DEFAULT now()`.
- [ ] Add checks allowing only V2-032 source specs, guardrail codes, and result values `passed`, `blocked`, and `warned`.
- [ ] Add a safe-ref check rejecting whitespace, URL schemes, object-store keys, signed query strings, JSON blobs, raw row text, email-like text, phone-like text, and strings longer than 160 characters.
- [ ] Add indexes for `(tenant_id, store_id, outlet_id, created_at DESC)`, `(guardrail_code, result, created_at DESC)`, and `(safe_ref, created_at DESC)`.
- [ ] Enable RLS so store/outlet-scoped reads and writes require the V2-004 tenant context; platform support reads require explicit platform case context.
- [ ] Add a foreign key from `audit_event_id` to `api_audit_log(id)` and require `audit_event_id` for blocked results from protected publish, checkout authority, or feature-flag weakening attempts.
- [ ] Add insert and list queries for recording events and reading safe diagnostics windows by `store_id`, `outlet_id`, `safe_ref`, and time range.
- [ ] Wire sqlc so generated DB code includes V2-032 queries.
- [ ] Update the assertion handler to record one event per check and return the created `event_id` as `evidence_ref`.
- [ ] Extend `db-gate.ts --spec V2-032` to fail when the table, checks, indexes, RLS policies, safe-ref constraints, or audit linkage are missing.
- [ ] Extend `db-gate.test.mjs` with valid and invalid migration fixtures for V2-032.

## Verification Commands

```powershell
corepack pnpm db:migration:check --report json --spec V2-032
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs
Push-Location services/core; go test ./internal/sourcetruth -run "TestStore|TestPostgresGuardrailEventStore" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/db ./internal/audit ./internal/sourcetruth -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected output:

- DB gate reports the V2-032 table, constraints, indexes, RLS, and audit linkage as present.
- Store tests prove safe event insertion, blocked-result audit requirements, wrong tenant denial, support case-bound reads, and safe-ref rejection.
- Integration tests pass against Postgres when `ZAPNA_TEST_DATABASE_URL` is configured; without Postgres, the slice is blocked with that exact missing prerequisite.

## Acceptance Criteria

- [ ] Guardrail events are tiny, append-only evidence records.
- [ ] Events contain `store_id`, `outlet_id`, source spec, guardrail code, result, safe ref, and timestamp.
- [ ] No event can store raw stock rows, signed URLs, object keys, raw prompts, provider responses, POS payloads, or customer PII.
- [ ] Blocked protected actions have auditable evidence.
