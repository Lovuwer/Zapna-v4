spec_id: V2-033
title: V2-033: Phase 1 CSV/XLSX Parser And Staging Boundary
status: Multi-supermarket import contract
updated_at: 2026-08-03

# V2-033: Phase 1 CSV/XLSX Parser And Staging Boundary

## Status

This is the Phase 1 parser/staging contract for independent supermarket
tenants, each with exactly one outlet. It replaces the previous ERP connector
and adapter-certification platform scope.

Implementation may start as a disabled parser/staging slice once V2-029 upload readiness and V2-004/V2-026/V2-050 foundations are available. It is not a live ERP, POS, adapter platform, or separate flag-platform rollout.

## Purpose

Convert a clean uploaded stock sheet into immutable staged rows with source evidence. V2-033 is the boundary between file upload and catalog import review:

```text
V2-029 clean stock sheet
-> V2-033 parse and stage rows
-> V2-035 mapping suggestions
-> V2-025 validate/preview/approve/apply
```

V2-033 does not publish catalog records and does not connect to any external POS or ERP.

## Phase 1 Scope

- Parse CSV and XLSX files uploaded through V2-029.
- Support the pilot supermarket's ordinary stock sheet plus the separate
  fresh-produce template and common header variations for each kind.
- Preserve row number, sheet name where applicable, source column names, raw cell strings, parser version, checksum, and safe parser errors.
- Produce typed staged rows for item code/SKU, optional barcode/PLU, display
  name, brand, category, fixed pack, unit, optional/required MRP according to
  import kind, selling price, integer pack stock, tax hints, active marker, and
  optional image reference.
- Preserve `import_kind = stock_sheet|fresh_produce_sheet`; it changes template
  validation only and never selects another catalog/stock authority.
- Detect duplicate headers, missing required evidence, unsupported file structures, hidden sheets, formulas, macros, external links, excessive rows, and unsafe encodings.
- Hand staged rows and safe samples to V2-035 and V2-025.

## Out Of Scope

- Live ERP/POS connections, live Tally, ODBC, database reads, screen scraping, RPA, webhooks, polling, local-agent work, source-specific certification platform, connector marketplace, generic adapter registry, POS writeback, voucher push, stock mutation, customer checkout authority, Frappe, ERPNext, POSNext, generic BYO ERP platform behavior, or AI direct publish.
- Canonical product/listing/stock writes; V2-025/V2-024 own approved publish.
- Mapping decisions; V2-035 suggests and V2-025/operator approval decides.

## Dependencies And Foundation

| Dependency | Use |
|---|---|
| V2-029 | Provides clean `stock_sheet` or `fresh_produce_sheet` uploads and checksum metadata. |
| V2-004 | Tenant/outlet context, jobs, idempotency, error envelope, Postgres. |
| V2-026 | Capabilities for parse start, parser retry, support diagnostics. |
| V2-050 | `/v1` routes and generated client compatibility. |
| V2-035 | Consumes scrubbed sample snapshots for suggestions. |
| V2-025 | Consumes staged rows for validation, preview, approval, and apply. |
| Domain guards | Parser enablement and emergency stop are owned by V2-033/import flow. |

External docs checked on 2026-07-04:

- Go `encoding/csv` for RFC 4180-style CSV parsing and parser errors: https://pkg.go.dev/encoding/csv
- Excelize for Go XLSX reading, including streaming worksheet reads: https://pkg.go.dev/github.com/xuri/excelize/v2

## Core Data Model

### `stock_import_parse_run`

| Field | Notes |
|---|---|
| `parse_run_id` | Stable id. |
| `store_id`, `outlet_id` | Required scope. |
| `upload_id` | V2-029 clean stock sheet. |
| `upload_sha256` | Copied from V2-029 for lineage. |
| `parser_version` | Immutable parser build/version. |
| `state` | State machine below. |
| `row_count_total` | Count of physical rows inspected. |
| `row_count_staged` | Count of rows staged. |
| `row_count_error` | Count with parser errors. |
| `source_format` | `csv` or `xlsx`. |
| `started_by_actor_id` | Operator or worker. |
| `created_at`, `completed_at` | Timestamps. |

### `stock_import_staged_row`

| Field | Notes |
|---|---|
| `staged_row_id` | Stable id. |
| `parse_run_id` | Parent run. |
| `store_id`, `outlet_id` | Required scope. |
| `source_sheet_name` | XLSX sheet name or `csv`. |
| `source_row_number` | 1-based physical row number. |
| `source_columns_json` | Ordered source headers. |
| `raw_values_json` | Raw cell values as strings; access restricted. |
| `normalized_values_json` | Parser-normalized candidate values. |
| `parser_errors_json` | Stable safe error codes and field paths. |
| `row_hash` | Hash over source row evidence. |
| `row_state` | `staged`, `parser_error`, or `ignored_blank`. |

## API Contract

All mutating APIs require `Idempotency-Key`.

| Route | Method | Purpose |
|---|---|---|
| `/v1/imports/parse-runs` | `POST` | Start parse for a ready V2-029 sheet under `import.parser.run.create`. |
| `/v1/imports/parse-runs/{parse_run_id}` | `GET` | Fetch safe scoped summary under `import.parser.run.read`. |
| `/v1/imports/parse-runs/{parse_run_id}/rows` | `GET` | Page safe staged rows under `import.parser.row.read`; raw cell values require the additional `import.parser.row.raw.read`. |
| `/v1/imports/parse-runs/{parse_run_id}/retry` | `POST` | Retry one retryable failed run under `import.parser.run.retry`. |
| `/v1/internal/imports/parse-runs/{parse_run_id}/sample` | `GET` | Provide bounded scrubbed samples to the V2-035 service under `import.parser.sample.read`. |
| `/v1/internal/imports/parse-runs/{parse_run_id}/handoff` | `GET` | Provide staged row refs/counts and safe validation values to the V2-025 service under `import.parser.handoff.read`. |

### Stable Problem Codes

- `import_parser.upload_not_ready`
- `import_parser.unsupported_file_type`
- `import_parser.file_too_large`
- `import_parser.too_many_rows`
- `import_parser.unsafe_xlsx_features`
- `import_parser.duplicate_headers`
- `import_parser.no_data_rows`
- `import_parser.wrong_store_or_outlet`
- `import_parser.feature_disabled`

## Roles And Capabilities

| Actor | Capability |
|---|---|
| Owner | `import.parser.run.create`, `import.parser.run.read`, and safe `import.parser.row.read` for the current outlet. |
| Operator | Owner capabilities plus `import.parser.run.retry`; raw cell review additionally requires `import.parser.row.raw.read`. |
| Backend worker | `import.parser.worker.execute`; read bytes only through V2-029 safe handle and write only V2-033 staging rows. |
| Mapping service | `import.parser.sample.read`; scrubbed bounded sample only. |
| Import publish service | `import.parser.handoff.read`; staged references/counts and safe validation values only. |

Interactive routes require a current paired staff session, server-loaded
tenant/store/outlet/upload/run ownership, expected version and V2-004
idempotency for create/retry, bounded pagination, and immutable audit. They are
routine import operations and need no fresh step-up; raw-value access is a
separate capability, field-level redacted, audited on every read, and default
off. Internal handoffs require distinct least-privilege service identities,
private transport, exact consumer purpose, and object predicates; service
actors cannot call interactive create/retry/raw routes. Cross-scope, unsafe
upload, stale version, non-retryable state, and capability mismatch fail closed.

## Parser Guards

| Guard | Default | Effect |
|---|---|---|
| `import.parser.enabled` | Off | Enables parse-run creation. |
| `import.parser.xlsx.enabled` | Off | Enables XLSX parsing after safety fixtures pass. |
| `import.parser.safe_raw_values.enabled` | Off | Enables authorized operator raw-value review. |
| `import.parser.emergency_stop` | Off | Blocks new parse starts and pauses workers at checkpoints. |

Parser guards must not bypass upload scan-clean checks, tenant/outlet scope,
audit, or raw-value redaction.

## State Machine

```text
created
-> upload_verified
-> parsing
-> staged
```

Terminal or recovery states:

```text
failed_upload_not_ready
failed_unsafe_file
failed_parser_error
cancelled
superseded
```

`staged` does not mean approved. It only means rows are available for V2-035/V2-025 review.

## Thought Experiments

- Sheet has `Rate`, `Bal`, and `ItemDesc`: parser preserves these headers and raw values; mapping remains pending until V2-035/V2-025 assign meanings.
- Duplicate SKU/barcode with different prices: parser stages both rows and emits duplicate candidates as safe evidence; V2-025 decides whether to reject or approve.
- XLSX hidden sheet/formula/macro/external link: parser fails the run or marks unsafe rows before any mapping or publish handoff.
- Operator uploads the same file twice: checksum and row hashes make parse output comparable; V2-025 decides whether to reuse or reject duplicate import attempts.
- Customer orders during parsing: checkout uses current published V2-024 records only; staged rows are invisible to customers.
- Parser crashes after staging some rows: run is retried idempotently or marked failed; partial rows are not handed off as complete.
- AI asks for raw file contents: only the scrubbed sample endpoint exists; no provider receives full raw file or object key.

## Verification Evidence

Implementation must record:

- Exact parser test commands and exit codes for CSV, XLSX, hidden sheet, formula, macro, external link, duplicate header, duplicate row, bad encoding, and row-limit fixtures.
- Fixture names, upload checksums, parser version, row counts, and parse error counts.
- RLS/cross-tenant denial tests for parse runs and staged rows.
- Idempotency replay tests for parse-run creation and retry.
- Handoff tests proving V2-035 receives scrubbed samples and V2-025 receives staged refs, not object keys or signed URLs.

## Definition Of Done

- Clean CSV/XLSX stock sheets parse into immutable staged rows with row-level source evidence.
- Unsafe or unsupported files fail closed before mapping or publish.
- V2-033 contains no live ERP/POS transport, local-agent, adapter-certification platform, or writeback behavior.
- V2-035 and V2-025 can consume staged rows through versioned internal contracts.
- Verification proves parser determinism, redaction, idempotency, tenant/outlet isolation, and safe disable behavior.

## V2-074 Tenant Scope Amendment

Each parse run belongs to one independent supermarket tenant and its exactly
one outlet. The parser accepts an onboarding-issued tenant/outlet context and
must reject mismatched payload, upload, or caller context before reading rows.
It does not create tenants/outlets or activate supermarkets. Raw source data
remains restricted and scrubbed before V2-035 receives a sample.

Implementation remains pending. The required E2E receipt proves two tenants,
cross-tenant RLS denial, idempotent retry, safe interruption with no partial
handoff, redacted traces, and completion-contract publication through V2-050.
