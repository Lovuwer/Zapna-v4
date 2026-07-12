# V2-033 CSV Streaming Parser And Fixtures Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Parse bounded CSV uploads into deterministic row evidence and advisory candidates without loading the full file into memory.

**Architecture:** A strict `encoding/csv` reader streams one physical record at a time through the Plan 03 normalizer. Fixture manifests bind input checksums, parser version, row hashes, candidates, safe errors, and exact counts.

**Tech Stack:** Go 1.26.4 `encoding/csv`, `golang.org/x/text`, SHA-256, testdata fixture manifests.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority Rule

Only CSV is added here. TSV/TXT and vendor dialects from the supplemental spec are forbidden. The active spec controls error codes and staged-row meaning.

## Files

- Create: `services/core/internal/importparser/decoder.go`
- Create: `services/core/internal/importparser/csv_parser.go`
- Create: `services/core/internal/importparser/csv_parser_test.go`
- Create: `services/core/internal/importparser/testdata/csv/manifest.json`
- Create: `services/core/internal/importparser/testdata/csv/clean.csv`
- Create: `services/core/internal/importparser/testdata/csv/common_headers.csv`
- Create: `services/core/internal/importparser/testdata/csv/duplicate_headers.csv`
- Create: `services/core/internal/importparser/testdata/csv/duplicate_rows.csv`
- Create: `services/core/internal/importparser/testdata/csv/no_data.csv`
- Create: `services/core/internal/importparser/testdata/csv/bad_encoding.bin`
- Create: `services/core/internal/importparser/testdata/csv/row_limit.csv.fixture.json`

## Mandatory Skills And PR Continuity

- [ ] Use `test-driven-development`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`; keep all work on the existing draft PR.

## Tasks

- [ ] Add failing fixture-oracle tests for clean CSV, `Rate/Bal/ItemDesc`, quoted commas/newlines, CRLF, duplicate headers, duplicate rows, blank rows, no data, malformed quotes, unsupported/lossy encoding, 50 MiB, and 50,001 rows.
- [ ] Implement BOM-aware UTF-8/UTF-16LE/UTF-16BE and strict Windows-1252 decoding. Reject undecodable/lossy data with a safe internal parser error; do not silently fall through to ISO-8859-1 when it would hide invalid bytes.
- [ ] Stream with `csv.Reader.Read`, strict quotes, first-record field count, `FieldPos`, and `InputOffset`; never use `ReadAll`. Preserve returned field strings and use the 1-based physical starting line of each CSV record for `source_row_number` and `row_hash`, while keeping parser line/column diagnostics safe.
- [ ] Enforce 50 MiB before reading and 50,000 logical data records during streaming, separately from physical source-line evidence. Return the exact public `file_too_large` or `too_many_rows` problem at the boundary and leave no partial final rows.
- [ ] Treat the first non-empty record as ordered source headers. Require at least one nonblank source-column name and one nonblank data row as minimum source evidence; a missing/blank header record or absent data returns `no_data_rows`. Detect normalized duplicate headers before any row output.
- [ ] Emit `ignored_blank` for structurally present blank rows only when physical-row evidence must be retained; otherwise count ignored physical blanks without handing them downstream. Stage duplicate item rows independently because V2-025 owns duplicate decisions.
- [ ] Produce deterministic `ParsedRow` values containing source columns, raw strings, advisory candidates, safe field errors, row state, source row number, and hashes from Plan 03.
- [ ] Populate the manifest with real fixture SHA-256 values, parser version, exact total/staged/error counts, expected row hashes/candidate digests, and expected safe codes. Generated row-limit data must be deterministic and not committed as a huge file.
- [ ] Add a scrubbed representative pilot CSV and its manifest entry when supplied. Until then, record `external_evidence` and do not claim actual-sheet completion.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser -run "TestCSV" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/importparser -run "TestCSV.*(Limit|Encoding|Determinism)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] CSV processing is streaming, deterministic, bounded, and produces active-spec row evidence.
- [ ] Every required CSV verification fixture has a real checksum and oracle.
- [ ] Duplicate rows are staged as evidence; duplicate headers, unsafe encoding, no data, and limits fail safely.
- [ ] Pilot-sheet support remains blocked until the scrubbed representative fixture exists.
