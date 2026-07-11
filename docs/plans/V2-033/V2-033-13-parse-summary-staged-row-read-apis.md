# V2-033 Parse Summary And Staged Row Read APIs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Expose safe parse summaries and paginated staged-row evidence while keeping raw cell strings behind explicit authorization and a default-off guard.

**Architecture:** Read handlers use scoped safe SQLC projections by default. Raw values are added only for owner/operator or elevated case-bound support access after capability/object checks and `import.parser.safe_raw_values.enabled`; pagination remains stable and signed.

**Tech Stack:** Go 1.26.4, Huma v2, V2-026 route authorization/support case binding, V2-050 pagination, forced RLS.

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

## Mandatory Skills And PR Continuity

- [ ] Use `test-driven-development`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`; use the existing draft PR.

## Tasks

- [ ] Add failing route tests for safe summary, every active state, wrong scope/nonexistence, missing capability, support without case, raw guard off, raw capability absent, stable pagination, invalid/tampered/cross-run cursor, parser errors, and no raw leakage.
- [ ] Implement `GET /v1/imports/parse-runs/{parse_run_id}` returning opaque IDs, source format, parser version, state, row counts, checksum digest, and timestamps only. Never include upload object reference, signed URL, raw filename authority, raw values, or unsafe error text.
- [ ] Implement `GET /v1/imports/parse-runs/{parse_run_id}/rows` with signed cursor ordered by `(source_sheet_name, source_row_number, staged_row_id)`, bounded page size, row state, ordered source headers, normalized advisory candidates, safe error codes/field paths, and row hash.
- [ ] Default row output omits raw values. Include raw values only when the caller has the explicit raw-read capability, object/scope authorization, support case binding when applicable, and the safe-raw guard is enabled.
- [ ] Return existence-hiding authorization problems for wrong scope. Audit summary/row/raw reads with safe diff metadata and never log row content or cursor internals.
- [ ] Register both GET routes with V2-050 metadata, pagination contract, capability/object predicate, audit events, stable problems, and generated-client tags.
- [ ] Add RLS-backed integration tests proving cross-tenant/store/outlet denial and that toggling the raw guard cannot bypass capability/case requirements.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/api ./internal/httpserver -run "Test.*ParseRun.*(Summary|Rows|Raw|Cursor)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test -tags=integration ./internal/importparser -run "Test.*ParseRunRead.*RLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] Summary and default row responses are safe and strictly scoped.
- [ ] Raw values require guard, capability, object/scope authorization, and case binding where applicable.
- [ ] Pagination is stable, signed, bounded, and cannot cross run or scope.
- [ ] Reads expose no upload storage, signed transfer, customer, catalog, or publish authority.
