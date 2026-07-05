# V2-033 Parser And Staging Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:using-git-worktrees` before implementation, then use `superpowers:subagent-driven-development` (recommended) or `superpowers:executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Convert clean V2-029 stock sheet uploads into immutable staged rows with safe parser evidence for V2-035 mapping suggestions and V2-025 publish review.
**Architecture:** `internal/stockimport` verifies a clean upload, parses CSV/XLSX into source-evidence rows, stores immutable staging records, and exposes only scrubbed samples and staged refs. It never connects to live ERP/POS systems and never writes canonical catalog or stock.
**Tech Stack:** Go 1.26.4, `encoding/csv`, Excelize v2, Huma v2, pgx v5, sqlc, Postgres 16.8, Node.js 22.16.0, pnpm 10.12.1.

---

## Mandatory Worker Skills

- [ ] Use `superpowers:using-git-worktrees` before implementation; each task below names its branch.
- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant` for parse runs and staged rows.
- [ ] Use `superpowers:zapna-idempotency-pattern` for parse-run creation and retry.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for raw values, scrubbed samples, logs, telemetry, support output, and evidence.
- [ ] Use `superpowers:systematic-debugging` before fixing failed parser or staging tests.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.
- [ ] Use `zapna-slice-review-verdict` for independent review.

## Task V2-033-01: Parse Run Schema, RLS, And Queries

**Worktree:** `.worktrees/v2-033-schema` on branch `codex/v2-033-schema`

**Files:**
- Create: `services/core/migrations/202607050033_v2_033_import_parser_staging.sql`
- Create: `services/core/internal/db/queries/v2_033_import_parser.sql`
- Modify: `services/core/sqlc.yaml`
- Create: `services/core/internal/db/queries_v2_033_test.go`
- Modify: `services/core/internal/db/rls_integration_test.go`

- [ ] Write failing tests for `stock_import_parse_run` and `stock_import_staged_row` constraints, row states, parser state machine, row hashes, and RLS denial.
- [ ] Store `parse_run_id`, `store_id`, `outlet_id`, `upload_id`, copied `upload_sha256`, parser version, source format, counts, actor, timestamps, source sheet, physical row number, ordered source columns, raw strings, normalized values, safe parser errors, row hash, and row state.
- [ ] Keep rows immutable after staging; retries create explicit retry/supersede behavior instead of mutating completed evidence.

Run:

```powershell
corepack pnpm db:migration:check --report json --spec V2-033
Push-Location services/core; go test ./internal/db -run 'TestV2033|TestRLS' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0` or a documented missing `ZAPNA_TEST_DATABASE_URL` blocker.

## Task V2-033-02: CSV Parser Core

**Worktree:** `.worktrees/v2-033-csv-parser` on branch `codex/v2-033-csv-parser`

**Files:**
- Create: `services/core/internal/stockimport/parser.go`
- Create: `services/core/internal/stockimport/parser_test.go`
- Create: `services/core/internal/stockimport/testdata/csv/pilot_stock_sheet.csv`
- Create: `services/core/internal/stockimport/testdata/csv/duplicate_headers.csv`
- Create: `services/core/internal/stockimport/testdata/csv/bad_encoding.csv`

- [ ] Write failing tests for CSV row number preservation, source column ordering, raw cell strings, parser version, checksum lineage, duplicate headers, missing data rows, bad encoding, and row-limit failure.
- [ ] Implement deterministic CSV parsing with Go `encoding/csv`.
- [ ] Normalize candidate values for SKU/item code, barcode/PLU, display name, brand, category, pack size, unit, MRP, selling price, stock quantity, tax hints, active marker, and optional image reference without making mapping decisions.
- [ ] Emit safe parser error codes only; do not include object keys, signed URLs, or full raw files in errors.

Run:

```powershell
Push-Location services/core; go test ./internal/stockimport -run 'TestCSV|TestParserCore' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-033-03: XLSX Safety Parser

**Worktree:** `.worktrees/v2-033-xlsx-parser` on branch `codex/v2-033-xlsx-parser`

**Files:**
- Modify: `services/core/go.mod`
- Modify: `services/core/go.sum`
- Create: `services/core/internal/stockimport/xlsx.go`
- Create: `services/core/internal/stockimport/xlsx_test.go`
- Create: `services/core/internal/stockimport/testdata/xlsx/pilot_stock_sheet.xlsx`
- Create: `services/core/internal/stockimport/testdata/xlsx/unsafe_features.xlsx`

- [ ] Write failing tests for XLSX source sheet names, hidden sheets, formulas, macros, external links, unsafe structures, excessive rows, and disabled XLSX flag behavior.
- [ ] Add Excelize v2 reader behind `import.parser.xlsx.enabled`.
- [ ] Fail unsafe files before staging, mapping, or handoff.
- [ ] Preserve raw strings and physical row numbers for safe XLSX rows.

Run:

```powershell
Push-Location services/core; go test ./internal/stockimport -run 'TestXLSX|TestUnsafeXLSX' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-033-04: Parse Service, Store, And Worker

**Worktree:** `.worktrees/v2-033-staging-service` on branch `codex/v2-033-staging-service`

**Files:**
- Create: `services/core/internal/stockimport/service.go`
- Create: `services/core/internal/stockimport/postgres_store.go`
- Create: `services/core/internal/stockimport/service_test.go`
- Create: `services/core/internal/jobs/import_parser.go`
- Create: `services/core/internal/jobs/import_parser_test.go`

- [ ] Write failing tests for ready V2-029 stock-sheet verification, upload-not-ready failure, idempotent parse-run creation, retry/supersede, partial-run failure, and no handoff until staged.
- [ ] Use `db.WithTenant` for every parse-run and staged-row DB access.
- [ ] Copy `upload_sha256` from V2-029 for lineage.
- [ ] Pause workers at checkpoints when `import.parser.emergency_stop` is active.

Run:

```powershell
Push-Location services/core; go test ./internal/stockimport ./internal/jobs -run 'TestParseService|TestImportParserWorker' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-033-05: Parse APIs And Problem Codes

**Worktree:** `.worktrees/v2-033-apis` on branch `codex/v2-033-apis`

**Files:**
- Create: `services/core/internal/stockimport/handlers.go`
- Create: `services/core/internal/stockimport/handlers_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/api/problem.go`
- Modify: `services/core/internal/api/route_record.go`

- [ ] Write failing tests for `POST /v1/imports/parse-runs`, `GET /v1/imports/parse-runs/{parse_run_id}`, and `GET /v1/imports/parse-runs/{parse_run_id}/rows`.
- [ ] Require `Idempotency-Key` on parse-run creation.
- [ ] Gate parse creation with `import.parser.enabled`; gate safe raw-value review with `import.parser.safe_raw_values.enabled`.
- [ ] Return exact problem codes: `import_parser.upload_not_ready`, `import_parser.unsupported_file_type`, `import_parser.file_too_large`, `import_parser.too_many_rows`, `import_parser.unsafe_xlsx_features`, `import_parser.duplicate_headers`, `import_parser.no_data_rows`, `import_parser.wrong_store_or_outlet`, `import_parser.feature_disabled`.

Run:

```powershell
Push-Location services/core; go test ./internal/stockimport ./internal/httpserver -run 'TestParseAPI|TestParserProblemCodes' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-033-06: Scrubbed Samples And Handoff

**Worktree:** `.worktrees/v2-033-handoff` on branch `codex/v2-033-handoff`

**Files:**
- Create: `services/core/internal/stockimport/sample.go`
- Create: `services/core/internal/stockimport/handoff.go`
- Create: `services/core/internal/stockimport/privacy_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/api/openapi.go`

- [ ] Write failing tests for `GET /v1/internal/imports/parse-runs/{parse_run_id}/sample` and `GET /v1/internal/imports/parse-runs/{parse_run_id}/handoff`.
- [ ] Provide V2-035 scrubbed samples and V2-025 staged row refs/counts only after the run is fully `staged`.
- [ ] Prove samples do not contain object keys, signed URLs, full raw files, raw provider payloads, customer/order/payment/staff data, or customer-visible authority.
- [ ] Prove staged rows are invisible to customers and cannot publish without V2-025/V2-024.

Run:

```powershell
Push-Location services/core; go test ./internal/stockimport -run 'TestSample|TestHandoff|TestPrivacy' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-033-07: Contracts, Flags, Evidence, And Review

**Worktree:** `.worktrees/v2-033-contracts` on branch `codex/v2-033-contracts`

**Files:**
- Modify: `packages/api-contracts/openapi/core.v1.json`
- Modify: `packages/api-client-ts/src/generated/core.ts`
- Modify: feature flag registry file owned by V2-048; resolve through `docs/plans/V2-048-feature-flags-kill-switches` before editing.
- Modify: `scripts/repo/api-gate.ts`
- Create: `docs/release/production-readiness/v2-033/reviewer-packet.md`

- [ ] Add exact V2-033 routes, operation IDs, generated clients, and feature flags.
- [ ] Register flags: `import.parser.enabled`, `import.parser.xlsx.enabled`, `import.parser.safe_raw_values.enabled`, `import.parser.emergency_stop`.
- [ ] Add evidence for CSV, XLSX, hidden sheet, formula, macro, external link, duplicate header, duplicate row, bad encoding, row limit, RLS denial, idempotency replay, redaction, and disabled flags.
- [ ] Request independent review using `zapna-slice-review-verdict`.

Run:

```powershell
corepack pnpm api:generate --report json --spec V2-033
corepack pnpm api:lint --report json --spec V2-033
corepack pnpm api:check-drift --report json --spec V2-033
corepack pnpm api:compat --report json --spec V2-033
corepack pnpm flags:contract
corepack pnpm repo:test:unit --report json
corepack pnpm repo:typecheck --report json
```

Expected: exit `0`; production readiness remains blocked until independent review returns `APPROVE_PRODUCTION_READY`.

## Out Of Scope

- [ ] Do not implement live ERP/POS/Tally, ODBC, database reads from external systems, screen scraping, RPA, webhooks, polling, local-agent work, connector marketplace, adapter registry, POS writeback, voucher push, stock mutation, Frappe, ERPNext, POSNext, canonical catalog writes, stock writes, checkout authority, or AI direct publish.
