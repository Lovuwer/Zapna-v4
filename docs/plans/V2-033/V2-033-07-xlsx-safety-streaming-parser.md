# V2-033 XLSX Safety And Streaming Parser Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Reject unsafe XLSX structures before staging and stream safe visible worksheets into the Plan 03 row contract.

**Architecture:** A bounded OOXML ZIP preflight rejects macros, external links, formulas, hidden sheets, encrypted/invalid structures, and expansion abuse before Excelize opens the workbook. Excelize v2.11.0 then reads raw cell values through streaming rows with explicit limits.

**Tech Stack:** Go 1.26.4, `archive/zip`, `encoding/xml`, Excelize v2.11.0, SHA-256.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority Rule

Only `.xlsx` is supported. Hidden sheets, formulas, macros, external links, and unsafe structures fail the entire run before handoff. Legacy `.xls`, vendor dialects, and archives are out of scope.

## Files

- Modify: `services/core/go.mod`
- Modify: `services/core/go.sum`
- Create: `services/core/internal/importparser/xlsx_safety.go`
- Create: `services/core/internal/importparser/xlsx_parser.go`
- Create: `services/core/internal/importparser/xlsx_fixture_test.go`
- Create: `services/core/internal/importparser/xlsx_parser_test.go`
- Create: `services/core/internal/importparser/testdata/xlsx/manifest.json`

## Mandatory Skills And PR Continuity

- [ ] Use `test-driven-development`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`; request security/dependency review for Excelize and stay on the existing draft PR.

## Tasks

- [ ] Pin `github.com/xuri/excelize/v2 v2.11.0`; record license, dependency/SBOM, and vulnerability gate evidence. Do not expose Excelize types outside `internal/importparser`.
- [ ] Build deterministic in-test OOXML fixtures for clean workbook, hidden/very-hidden sheet, formula, VBA part, external link/relationship, encrypted or malformed package, no data, duplicate headers, 11 sheets, 1,000,001 cells, and common headers.
- [ ] Implement ZIP preflight with entry count/name checks, path traversal denial, compressed/uncompressed accounting, and XML token limits. Reject `vbaProject`, macro-enabled content types, `externalLinks`, external relationships, data connections/query tables, DDE/OLE/embedded objects, and worksheet formula elements.
- [ ] Parse workbook metadata and reject any hidden or very-hidden worksheet. Reject the file rather than silently ignoring unsafe sheets.
- [ ] Open only preflight-approved bytes with Excelize `OpenReader` using `RawCellValue=true`, bounded `UnzipSizeLimit`/`UnzipXMLSizeLimit`, a controlled temporary directory, and no password.
- [ ] Use `GetSheetList`, `GetSheetVisible`, and `Rows`/`Columns`; close every row iterator and workbook on all paths. Never call formula calculation or bulk `GetRows`.
- [ ] Enforce 50 MiB source, 10 sheets, 50,000 total data rows, 1,000,000 inspected cells, and 300-second context deadline. Abort without final rows on any breach.
- [ ] Apply the same header, row, normalization, hash, duplicate-row, and blank-row rules as CSV. Sheet names and physical 1-based rows become source evidence.
- [ ] Populate the manifest with real generated fixture checksums and exact safe outcomes. Add the scrubbed pilot XLSX when supplied; until then keep actual-sheet readiness blocked.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser -run "TestXLSX" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/importparser -run "TestXLSX.*(Hidden|Formula|Macro|External|Limit|Cleanup)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:security -- --spec V2-033 --report json
```

## Acceptance Criteria

- [ ] Unsafe XLSX features fail closed before any final staged row exists.
- [ ] Safe workbooks use bounded raw-value streaming and deterministic source evidence.
- [ ] Resource cleanup and exact sheet/row/cell/time limits are tested.
- [ ] No XLS, TSV, XML, JSON, ZIP import, formula evaluation, or vendor adapter scope is added.
