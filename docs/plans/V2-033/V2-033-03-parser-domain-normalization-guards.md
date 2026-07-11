# V2-033 Parser Domain Normalization And Guards Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Define the pure parser domain contract for active states, errors, guards, header candidates, value normalization, and deterministic row evidence.

**Architecture:** `internal/importparser` owns deterministic, side-effect-free parsing policy. It produces advisory normalized candidates while preserving ordered headers/raw strings; V2-035/V2-025 retain mapping and approval authority.

**Tech Stack:** Go 1.26.4, Unicode NFC, SHA-256, decimal-to-paise helpers, fixed-scale decimal quantity strings.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority Rule

The active V2-033 spec controls all types and behavior. Supplemental canonicalization/header aliases may be used only when they remain candidates and do not become mapping decisions.

## Files

- Create: `services/core/internal/importparser/types.go`
- Create: `services/core/internal/importparser/problems.go`
- Create: `services/core/internal/importparser/state.go`
- Create: `services/core/internal/importparser/guards.go`
- Create: `services/core/internal/importparser/header_dictionary.go`
- Create: `services/core/internal/importparser/normalize.go`
- Create: `services/core/internal/importparser/hash.go`
- Create: `services/core/internal/importparser/domain_test.go`
- Create: `services/core/internal/importparser/normalize_test.go`
- Modify: `services/core/internal/authz/capability.go`
- Modify: `services/core/internal/authz/capability_test.go`

## Mandatory Skills And PR Continuity

- [ ] Use `test-driven-development`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`; use the existing V2-033 draft PR.

## Tasks

- [ ] Add failing tests for the nine exact `import_parser.*` public codes, four exact guard keys/defaults, active state transitions, source formats, row states, and fail-closed guard decisions.
- [ ] Define typed run/row/source-format values, `ParserLimits` with 50 MiB/50,000 rows/10 sheets/1,000,000 cells/300 seconds, safe field-path errors, and parser version/fingerprint values. Permit `superseded` only when a newer run for the same scoped upload has successfully reached `staged`; prior rows remain immutable and become ineligible for handoff.
- [ ] Define candidate keys for item code/SKU, barcode/PLU, display name, brand, category, pack size, unit, MRP paise, selling-price paise, fixed-scale stock quantity, tax hints, active marker, and image reference.
- [ ] Add versioned candidate aliases including `ItemDesc -> display_name`, `Rate -> selling_price`, and `Bal -> stock_quantity`, plus the compatible comprehensive-spec aliases. Normalize aliases case-insensitively after Unicode NFC, whitespace collapse, punctuation folding, and BOM removal.
- [ ] Reject duplicate source headers after normalized header identity collision, but preserve original ordered header strings. Unknown headers remain in evidence and do not fail merely because no candidate mapping exists.
- [ ] Normalize text without losing non-English content; represent absent sentinels consistently; parse money with base-10 arithmetic into non-negative integer paise; parse quantity into a canonical fixed-scale decimal string without floating point or coercing missing values to zero.
- [ ] Make normalized JSON explicitly advisory by storing candidate source header, normalized value, and deterministic reason code. Do not store confidence, approval, category decisions, duplicate rejection, or publish eligibility.
- [ ] Define `row_hash` as SHA-256 over canonical JSON containing source sheet, 1-based row, ordered original headers, and aligned parsed raw strings. Define a separate normalized-candidate digest so parser-version changes do not alter source evidence identity.
- [ ] Add V2-026 capability strings for owner/operator parse start/read/retry, worker parse, mapping sample read, publish handoff read, support summary, and elevated case-bound raw read. Extend existing capability contracts only; do not add roles or middleware.
- [ ] Add tests for Unicode, ambiguous/unknown aliases, duplicate headers, sub-paise prices, negative prices, large integers, fixed-scale quantities, missing stock, source/candidate hash stability, and logs/errors containing no raw values.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/authz -run "Test.*(Domain|Normalize|Header|Hash|Capability)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] Exact active states, errors, guards, limits, and capability strings have executable tests.
- [ ] Candidate normalization is deterministic, paise/quantity safe, and never mapping or publish authority.
- [ ] Ordered raw evidence and parser-version-independent row hashes are stable.
- [ ] No adapter, certification, V2-048, AI, catalog, or live ERP behavior exists.
