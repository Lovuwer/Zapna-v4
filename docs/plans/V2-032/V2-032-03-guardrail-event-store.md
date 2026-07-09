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

- [x] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice, then keep commits scoped to the owned files below.
- [x] Use `superpowers:test-driven-development`.
- [x] Use `superpowers:zapna-with-tenant`.
- [x] Use `superpowers:zapna-pii-scrubber-india`.
- [x] Use `superpowers:systematic-debugging` before fixing failed migration or integration tests.
- [x] Use `superpowers:verification-before-completion`.
- [x] Use `superpowers:requesting-code-review` after implementation verification.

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

- [x] Create `source_truth_guardrail_event` with `event_id UUID PRIMARY KEY`, `tenant_id UUID NOT NULL`, `store_id UUID NOT NULL`, `outlet_id UUID NOT NULL`, `source_spec TEXT NOT NULL`, `guardrail_code TEXT NOT NULL`, `result TEXT NOT NULL`, `safe_ref TEXT NOT NULL`, `audit_event_id UUID`, and `created_at TIMESTAMPTZ NOT NULL DEFAULT now()`.
- [x] Add checks allowing only V2-032 source specs, guardrail codes, and result values `passed`, `blocked`, and `warned`.
- [x] Add a safe-ref check rejecting whitespace, URL schemes, object-store keys, signed query strings, JSON blobs, raw row text, email-like text, phone-like text, and strings longer than 160 characters.
- [x] Add indexes for `(tenant_id, store_id, outlet_id, created_at DESC)`, `(guardrail_code, result, created_at DESC)`, and `(safe_ref, created_at DESC)`.
- [x] Enable RLS so store/outlet-scoped reads and writes require the V2-004 tenant context; platform support reads require explicit platform case context.
- [x] Add a foreign key from `audit_event_id` to `api_audit_log(id)` and require `audit_event_id` for blocked results from protected publish, checkout authority, or feature-flag weakening attempts.
- [x] Add insert and list queries for recording events and reading safe diagnostics windows by `store_id`, `outlet_id`, `safe_ref`, and time range.
- [x] Wire sqlc so generated DB code includes V2-032 queries.
- [x] Update the assertion handler to record one event per check and return the created `event_id` as `evidence_ref`.
- [x] Extend `db-gate.ts --spec V2-032` to fail when the table, checks, indexes, RLS policies, safe-ref constraints, or audit linkage are missing.
- [x] Extend `db-gate.test.mjs` with valid and invalid migration fixtures for V2-032.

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

- [x] Guardrail events are tiny, append-only evidence records.
- [x] Events contain `store_id`, `outlet_id`, source spec, guardrail code, result, safe ref, and timestamp.
- [x] No event can store raw stock rows, signed URLs, object keys, raw prompts, provider responses, POS payloads, or customer PII.
- [x] Blocked protected actions have auditable evidence.

## Completion Evidence

Fresh verification for the V2-032-03 repair pass was recorded under `artifacts/v2-032/slice03/`.

| Command | Exit | Summary | Artifact |
| --- | ---: | --- | --- |
| `corepack pnpm db:migration:check --report json --spec V2-032` | 0 | DB migration gate passed `48` checks with `0` failures, including V2-032 table, checks, safe-ref, indexes, canonical support-case target binding, support-case scope, RLS, audit, and append-only checks. | `artifacts/v2-032/slice03/review-fix2-db-migration-check.log` |
| `node --experimental-strip-types --test scripts/repo/db-gate.test.mjs` | 0 | DB gate suite passed `108/108`, including V2-032 invalid fixtures for missing safe-ref constraints, signed-query expiry/token marker gaps, weak audit linkage, extra RLS policies, canonical support-case FK, canonical support-case target binding, row-bound support-case scope writes, platform-sentinel writes, tenant/store misalignment, append-only trigger binding, raw evidence markers, and POS-payload markers. | `artifacts/v2-032/slice03/review-fix2-db-gate-test.log` |
| `Push-Location services/core; $env:ZAPNA_TEST_DATABASE_URL="postgres://zapna_test:zapna_test@127.0.0.1:61218/postgres?sslmode=disable"; $env:ZAPNA_REQUIRE_INTEGRATION_DB="1"; go test ./internal/sourcetruth -run "TestStore\|TestPostgresGuardrailEventStore" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | Required store/Postgres command passed against Postgres 16.8 using `zapna_test`, a non-superuser/non-BYPASSRLS role, with canonical support-case target binding coverage. | `artifacts/v2-032/slice03/review-fix2-sourcetruth-postgres-focused.log` |
| `Push-Location services/core; go test ./internal/sourcetruth -list "TestStore\|TestPostgresGuardrailEventStore\|TestHandler\|TestCheckRejects\|TestCheckAllowsCanonical\|TestStoredHandlerReturnsAuditUnavailableWhenEventStoreMissing"; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | Listed matching store, Postgres, handler, rejection, canonical flag-policy-marker, and missing-store persistence tests so focused `-run` commands are not false-green. | `artifacts/v2-032/slice03/review-fix2-go-sourcetruth-test-list.log` |
| `Push-Location services/core; go test ./internal/db ./internal/audit ./internal/sourcetruth -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | Required DB, audit, and source-truth package tests passed. | `artifacts/v2-032/slice03/review-fix2-go-db-audit-sourcetruth.log` |
| `Push-Location services/core; go test ./cmd/core -run "TestProductionSourceTruthGuardrailRouteWithoutEventStoreFailsPersistenceUnavailable\|TestProductionSourceTruthGuardrailRouteUsesConfiguredServiceTokenScope\|TestProductionSourceTruthGuardrailRouteMissingConfigFailsClosed" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | Production route regressions passed, including missing event-store failure mapped to documented persistence-unavailable behavior. | `artifacts/v2-032/slice03/review-fix2-go-cmd-core-production-route.log` |
| `Push-Location services/core; go test ./internal/httpserver ./internal/api ./cmd/core -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | Affected HTTP server, API, and core bootstrap tests passed. | `artifacts/v2-032/slice03/review-fix2-go-httpserver-api-cmd.log` |
| `Push-Location services/core; go test ./internal/api -run "TestOpenAPISourceTruthGuardrailCheckContract" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | OpenAPI contract test passed for UUID evidence refs and safe request-context policy-marker handling. | `artifacts/v2-032/slice03/go-openapi-focused.log` |
| `Push-Location services/core; go test ./internal/sourcetruth ./internal/api -run "TestCheckRejectsSensitiveSafeRefs\|TestCheckAllowsCanonicalFeatureFlagPolicyMarkerSafeRefs\|TestCheckRejectsUnsafeRequestContext\|TestStoreRejectsUnsafeSafeRefsBeforeDBWrite\|TestStoreRecordsCanonicalFeatureFlagPolicyMarkerSafeRef\|TestOpenAPISourceTruthGuardrailCheckContract" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | Runtime/store/API regressions passed for canonical `flag:source_truth.pos_writeback` safe refs while continuing to reject POS-payload/raw/provider/customer evidence markers. | `artifacts/v2-032/slice03/review-fix-green-go-regressions.log` |
| `node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "tenant-store alignment\|safe-ref\|signed-query\|canonical support case FK\|support case scope writes without row binding"` | 0 | Focused DB-gate regression command passed `107/107`, covering tenant/store alignment, safe-ref fixture coverage, signed-query expiry/token marker coverage, canonical support-case FK checks, and support-case scope row-binding checks. | `artifacts/v2-032/slice03/review-fix-green-db-gate-focused.log` |
| `corepack pnpm api:generate --report json --spec V2-032` | 0 | OpenAPI snapshots, generated TypeScript client, and manifest regenerated. | `artifacts/v2-032/slice03/api-generate.log` |
| `corepack pnpm api:lint --report json --spec V2-032` | 0 | API lint passed `857` checks with `0` failures. | `artifacts/v2-032/slice03/api-lint.log` |
| `corepack pnpm api:check-drift --report json --spec V2-032` | 0 | API drift check passed `5` checks with `0` failures. | `artifacts/v2-032/slice03/api-check-drift.log` |
| `corepack pnpm api:compat --report json --spec V2-032` | 0 | API compatibility gate passed `2` checks with `0` failures. | `artifacts/v2-032/slice03/api-compat.log` |
| `git -c core.whitespace=-cr-at-eol diff --check -- services/core/migrations/202607050032_v2_032_source_truth_guardrail_event.sql services/core/internal/sourcetruth/store_integration_test.go services/core/internal/sourcetruth/store.go services/core/internal/sourcetruth/handlers.go services/core/internal/sourcetruth/handlers_test.go services/core/cmd/core/main.go services/core/cmd/core/main_test.go services/core/internal/db/queries/v2_032_source_truth_guardrails.sql services/core/internal/db/queries_v2_032.go scripts/repo/db-gate.ts scripts/repo/db-gate.test.mjs docs/plans/V2-032/V2-032-03-guardrail-event-store.md docs/plans/V2-032/V2-032-00-plan-index.md docs/release/production-readiness/v2-032/reviews/v2-032-review-findings-backlog.md` | 0 | Slice-scoped whitespace check found no whitespace errors; artifact includes Git CRLF conversion warnings for existing line-ending normalization. | `artifacts/v2-032/slice03/review-fix2-git-diff-check-slice03-clean.log` |
| `corepack pnpm source-truth:guardrail -- --spec V2-032 --report json` | 0 | Post-doc source-truth guardrail passed `127` checks with `0` failures. | `artifacts/v2-032/slice03/review-fix2-source-truth-guardrail-after-docs.log` |

The Postgres server version command `docker exec zapna-v2-slice-rls-20260705141230 psql -U postgres -d postgres -c "SHOW server_version;"` exited `0` and reported `16.8` in `artifacts/v2-032/slice03/review-fix2-postgres-server-version.log`. The Postgres test role setup command `docker exec zapna-v2-slice-rls-20260705141230 psql -U postgres -d postgres -c "GRANT CREATE ON DATABASE postgres TO zapna_test;"` exited `0` and is recorded at `artifacts/v2-032/slice03/postgres-test-role-setup.log`; the test itself verified the role is not superuser and does not bypass RLS.

Production readiness was not evaluated or approved by this slice.
