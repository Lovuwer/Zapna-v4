# V2-033 Parse Summary And Staged Row Read APIs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Expose safe parse summaries and paginated staged-row evidence while keeping raw cell strings behind explicit authorization and a default-off guard.

**Architecture:** Read handlers use scoped safe SQLC projections by default. Raw values are added only for tenant owner/operator access after capability/object checks and `import.parser.safe_raw_values.enabled`; production opens raw evidence through a dedicated raw-executor database pool. Support raw access fails closed until V2-026 accepts a parse-run-to-support-case authority contract. Pagination remains stable and signed.

**Tech Stack:** Go 1.26.4, Huma v2, V2-026 route authorization/capabilities/audit, V2-050 pagination, forced RLS.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority Rule

The active spec authorizes safe summaries and authorized raw-value operator views. It does not authorize raw downloads, support exports, object keys, signed URLs, or customer-facing access.

## Files

- Create: `services/core/internal/importparser/handlers_read.go`
- Create: `services/core/internal/importparser/handlers_read_test.go`
- Create: `services/core/internal/importparser/pagination.go`
- Create: `services/core/internal/importparser/pagination_test.go`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/route_record_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/httpserver/server_test.go`
- Modify: `services/core/cmd/core/main.go`
- Modify: `services/core/cmd/core/main_test.go`
- Modify: V2-050 route-record migration/source metadata only; Plan 17 owns OpenAPI and generated-client regeneration.

## Mandatory Skills And PR Continuity

- [ ] Use `test-driven-development`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`; use the existing draft PR.

## Tasks

- [ ] Add failing route tests for safe summary, every active state, wrong scope/nonexistence, missing capability, support fail-closed behavior, raw guard off, raw capability absent, stable pagination, invalid/tampered/cross-run cursor, parser errors, and no raw leakage.
- [ ] Implement `GET /v1/imports/parse-runs/{parse_run_id}` returning opaque IDs, source format, parser version, state, row counts, checksum digest, and timestamps only. Never include upload object reference, signed URL, raw filename authority, raw values, or unsafe error text.
- [ ] Implement `GET /v1/imports/parse-runs/{parse_run_id}/rows` only for `staged` runs, with signed cursor ordered by `(source_sheet_name, source_row_number, staged_row_id)`, a public maximum of 99 rows, a 100-row database fetch for `has_more`, row state, ordered source headers, normalized advisory candidates, safe error codes/field paths, and row hash. Summary may report every run state.
- [ ] Default row output omits raw values. Include raw values only when a tenant owner/operator has the explicit raw-read capability, object/scope authorization, and the safe-raw guard is enabled. Support raw access fails closed: V2-026 has no accepted parse-run-to-support-case authority contract, so do not reuse V2-029 private support internals or invent a parallel case-binding seam.
- [ ] Return existence-hiding authorization problems for wrong scope. Audit summary/row/raw reads with safe diff metadata and never log row content or cursor internals.
- [ ] Register both GET routes with V2-050 route metadata, pagination contract, capability/object predicate, audit events, stable problems, and generated-client tags. Do not regenerate OpenAPI or TypeScript clients; Plan 17 owns combined generation.
- [ ] Wire production configuration, construction, and close ordering in `cmd/core`: safe reads use the core runtime pool, raw reads require a separately configured raw-executor DSN/pool matching the existing V2-033 ACL, and the core runtime pool is never used as a raw authority.
- [ ] Add RLS-backed integration tests with distinct migrator/runtime/raw-executor identities proving cross-tenant/store/outlet denial, direct core-runtime raw denial, dedicated raw-executor access only after application authorization, and that toggling the raw guard cannot bypass capability/object requirements.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/api ./internal/httpserver -run "Test.*ParseRun.*(Summary|Rows|Raw|Cursor)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_MIGRATOR_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; $env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_runtime_test:zapna_runtime_test@127.0.0.1:5432/zapna_test?sslmode=disable'; $env:ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL='postgres://zapna_test_raw_executor:zapna_test_raw_executor@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test -tags=integration ./internal/importparser -run "Test.*ParseRunRead.*RLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] Summary and default row responses are safe and strictly scoped.
- [ ] Raw values require the dedicated raw-executor pool plus guard, capability, and object/scope authorization; support access fails closed pending an accepted V2-026 case-binding contract.
- [ ] Pagination is stable, signed, bounded, and cannot cross run or scope.
- [ ] Reads expose no upload storage, signed transfer, customer, catalog, or publish authority.
