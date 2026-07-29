# V2-033 Import-Kind Template Validation Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the existing CSV/XLSX parser interpret `stock_sheet` and `fresh_produce_sheet` through one closed, deterministic template-validation contract without creating another upload, mapping, catalog, or stock authority.

**Architecture:** `internal/importparser` adds a closed `ImportKind` value and
new additive kind-aware parser entry points. The current unkinded stock parser
entry points and worker call sites remain source-compatible until Plan 26
performs the reviewed runtime cutover; they cannot parse fresh produce or emit
kind-aware results. The existing header dictionary, row evidence, normalizers,
CSV/XLSX readers, and fixture oracles remain the implementation authority;
unknown columns and all raw evidence are preserved for V2-035/V2-025 rather
than guessed here.

**Tech Stack:** Go 1.26.4, `encoding/csv`, Excelize v2.11.0, SHA-256 fixture oracles.

---

> **Spec precedence:** The active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md` and V2-029 readiness contract win every discrepancy. This plan introduces no client-supplied kind.

## Foundation Usage Evidence

- Owning product/spec slice: V2-033 parser template validation.
- Foundation dependencies read: V2-004, V2-026, V2-029, V2-050, active V2-033 spec, Plans 00/03-08.
- Foundation owner for API/runtime/RLS: V2-004.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for upload kind/readiness: V2-029.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Forbidden or deferred dependencies: V2-048 and live ERP/POS adapter scope.
- Existing files/routes/gates extended: existing `internal/importparser` domain, CSV/XLSX readers, and fixture manifests only.
- New foundation introduced: No.

## Kind And Validation Contract

- `ImportKind` is a closed value with exactly `stock_sheet` and `fresh_produce_sheet`. Blank, unknown, or product-image values fail before header analysis or row consumption.
- New kind-aware parser entry points require a server-owned kind. Plan 26 later
  copies it from the trusted V2-029 `StockSheetReadiness.Kind` and switches the
  production worker atomically. Existing unkinded entry points retain their
  historical ordinary-stock behavior only as a compile/deployment bridge; they
  cannot select fresh produce and are forbidden from the production worker
  after Plan 26.
- Kind changes template validation only. It never selects a table, catalog, stock ledger, mapper, parser engine, object store, route stack, or worker.
- Existing header aliases remain candidate evidence, not mappings. Unknown headers remain ordered source evidence and never fail solely for being unknown.
- The active specs distinguish MRP policy as `optional` for
  `fresh_produce_sheet` and `conditional` for ordinary `stock_sheet`, where
  V2-025/V2-024 decide legal/commercial applicability. V2-033 records that
  bounded policy in kind-aware parser metadata and the candidate digest, but
  absence of a recognized MRP header or value is not a parser error and does
  not change row state for either kind. Do not invent a pilot-specific header
  inventory or decide applicability in this slice.
- A present MRP candidate uses the existing paise normalizer for both kinds.
  Invalid present values remain parser errors; missing/unmapped values remain
  preserved for downstream review.
- A resolved `stock_quantity` keeps its existing fixed-scale evidence value. If its normalized fractional component is not `.000`, add safe row error `whole_pack_quantity_required`; do not round, truncate, reject the file, or claim canonical publication authority. Unresolved/unknown columns are not guessed as quantity.
- `row_hash` remains a hash of source evidence only and therefore is unchanged by kind. Parser identity/candidate digest binds `ImportKind`, because the same bytes interpreted under different template rules are not interchangeable parser results.

## Files

- Modify: `services/core/internal/importparser/types.go`
- Modify: `services/core/internal/importparser/problems.go`
- Modify: `services/core/internal/importparser/hash.go`
- Modify: `services/core/internal/importparser/decoder.go`
- Modify: `services/core/internal/importparser/csv_parser.go`
- Modify: `services/core/internal/importparser/xlsx_parser.go`
- Modify: `services/core/internal/importparser/domain_test.go`
- Modify: `services/core/internal/importparser/normalize_test.go`
- Modify: `services/core/internal/importparser/csv_parser_test.go`
- Modify: `services/core/internal/importparser/xlsx_parser_test.go`
- Modify: `services/core/internal/importparser/xlsx_fixture_test.go`
- Modify: `services/core/internal/importparser/testdata/csv/manifest.json`
- Modify: `services/core/internal/importparser/testdata/xlsx/manifest.json`
- Create: `services/core/internal/importparser/testdata/csv/stock_kind.csv`
- Create: `services/core/internal/importparser/testdata/csv/fresh_produce_kind.csv`

## Tasks

### Task 1: RED closed-kind and digest tests

- [ ] Add tests that `ImportKinds()` returns exactly `stock_sheet`, `fresh_produce_sheet`; validation rejects blank/unknown/product-image kinds; and returned slices cannot mutate the registry.
- [ ] Add `NewKindParserIdentity` (or an equivalently explicit additive API)
  that requires kind and binds it into the fingerprint. Keep
  `NewParserIdentity` source-compatible for current callers until Plan 26.
  Prove identical candidates under different kinds produce different candidate
  digests while identical source evidence keeps the same `row_hash`.
- [ ] Add tests that missing/invalid kind on the new kind-aware entry points
  fails before `ParsedRowConsumer.Consume`, `Commit`, or any fixture side
  effect for both CSV and XLSX. Existing entry points must continue to compile
  and pass their historical tests.

### Task 2: RED kind-specific template tests

- [ ] Add table-driven assembler/parser tests for ordinary headers `ItemDesc,MRP,Rate,Bal`, fresh headers `ItemDesc,Rate,Bal`, and the thought-experiment headers `Rate,Bal,ItemDesc`.
- [ ] Prove fresh rows without MRP remain staged with policy `optional`;
  ordinary rows without a recognized MRP candidate remain staged with policy
  `conditional`; neither absence produces a parser error. Invalid present MRP
  values retain the existing safe error.
- [ ] Prove an unknown column named outside the versioned dictionary is preserved byte-for-byte and does not satisfy or independently fail a candidate requirement.
- [ ] Prove resolved quantities `0`, `4`, `004.000`, and `-2.000` retain canonical fixed-scale values without a whole-pack error, while `4.1`, `12.250`, and `-2.500` retain their normalized values and add exactly `whole_pack_quantity_required`.
- [ ] Prove missing quantity is not coerced to zero, invalid quantity retains the existing `invalid_quantity` error, and no row diagnostic contains a raw value.

### Task 3: Implement the minimum shared parser policy

- [ ] Add the closed `ImportKind` type/registry and bounded
  `MRPRequirement` metadata with exactly `conditional|optional`; keep existing
  indexed `headers[n]` and `raw_values[n]` error behavior unchanged.
- [ ] Add explicit kind-aware CSV/XLSX/assembler APIs that require
  `ImportKind`, while retaining the existing source-compatible entry points as
  the temporary stock-only bridge. Reuse one parser implementation and one
  header dictionary.
- [ ] After header analysis, preserve whether a recognized MRP candidate
  exists together with the kind policy. Never turn absence into a parser error
  or infer legal/commercial applicability.
- [ ] After existing quantity normalization, inspect the normalized fixed-scale string without floating point. Add the advisory whole-pack error only for a resolved quantity whose fractional component is not `000`.
- [ ] Preserve ignored-blank behavior, existing safe error ordering, source-column ordering, raw strings, row hashes, numeric normalizers, limits, and transactional consumer abort/commit behavior.

### Task 4: Refresh deterministic CSV/XLSX oracles

- [ ] Add the two small CSV fixtures and generated XLSX cases for both kinds using only established common aliases. Record kind, checksum, exact row counts, row states, safe errors, row hashes, and candidate digests in the existing manifests.
- [ ] Run new compatibility fixtures through the explicit kind-aware APIs.
  Keep historical fixture runners green through the existing entry points
  until Plan 26 removes every production use of that bridge; never relabel an
  old fixture merely to suppress an error.
- [ ] Add mutation assertions proving changing manifest kind, expected safe reason, row state, row hash, candidate digest, or fixture bytes fails the oracle.
- [ ] Keep `pilot_fixture_status: external_evidence`; synthetic fixtures do not claim actual pilot-sheet coverage.

### Task 5: Focused cloud verification and commit

- [ ] Run the exact commands below through `zapna-cloud-worker`, record command, exit code, summary, duration, and artifact path, then run local `git diff --check`.
- [ ] Confirm the scoped diff does not add any route, client, database, worker, upload, mapping, catalog, or stock change and does not depend on V2-048 or adapter-platform changes.
- [ ] Commit the reviewable product slice as `feat(v2-033): validate import templates by kind`.

## Verification

Run only through `scripts/worker.ps1 run -RemoteCommand`:

```powershell
Push-Location services/core; go test ./internal/importparser -run "Test.*(ImportKind|Template|WholePack|CandidateDigest)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/importparser -run "Test(CSV|XLSX).*(Manifest|Kind|Fixture|Determinism)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/importparser -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Local deterministic check:

```powershell
git diff --check
```

## Acceptance Criteria

- [ ] The only accepted kinds on kind-aware entry points are `stock_sheet` and
  `fresh_produce_sheet`; missing/unknown kinds fail closed. Historical
  unkinded entry points remain compile-compatible only until Plan 26 and cannot
  select fresh produce.
- [ ] Kind is server-owned, affects template validation only, and is bound into candidate identity without changing source row hashes.
- [ ] Fresh MRP policy is optional and ordinary MRP policy is conditional;
  missing evidence is preserved without a parser error so V2-025/V2-024 retain
  applicability authority.
- [ ] Resolved fractional pack stock is preserved with an advisory parser error; no rounding or publication authority is introduced.
- [ ] CSV/XLSX kind fixtures are deterministic, mutation-sensitive, and retain the real pilot fixture as external evidence.
- [ ] No route, OpenAPI, generated client, runtime wiring, SQL, migration, upload authority, mapping, catalog, or stock code changes in this slice.
