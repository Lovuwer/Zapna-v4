# V2-033 SQL Contract Deep Module Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `codebase-design`, `test-driven-development`, `systematic-debugging`, `review-failure-invariants`, and `verification-before-completion` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the V2-033-local SQL normalization, slicing, and mutation verifier with one reusable, token-aware SQL-contract module that fails closed on any executable drift while accepting only explicitly benign source transformations.

**Architecture:** Put PostgreSQL, PL/pgSQL, Goose, and SQLC source knowledge behind a small pure-Node ESM interface under `tools/gate-runner/src/sql-contract/`. A versioned declarative manifest owns the V2-033 executable-unit inventory, order, stable drift codes, token counts, and SHA-256 fingerprints. `scripts/repo/db-gate.ts` becomes a thin file-loading/report adapter, and adapter tests reuse the module's mutation interface instead of maintaining a second normalization or mutation implementation.

> **Historical result:** The deep-module seam and seven-function interface were established, but Plan 01F returned `BLOCK_SLICE_SCOPE`. Its implementation verified synthetic mutated documents and incompletely modeled SQLC directives, Goose boundaries, contextual dollar bodies, PostgreSQL literal/identifier semantics, benign unquoted-identifier case, and exhaustive real-source performance evidence. Plans 01G-01H supersede those mechanisms; do not patch this historical plan or treat its original evidence as review approval.

**Tech Stack:** Node.js 22.16.0 ESM, `node:test`, TypeScript repository gate adapter, SHA-256, PostgreSQL 16.8, PL/pgSQL, Goose v3, SQLC v1.29.0, Go 1.26.4.

---

## Source And Scope Boundaries

- Read and obey the active V2-033 spec, Plan 00, Plan 01A, historical Plan 01B, and this plan. The active spec wins any discrepancy.
- Foundation owner for release evidence and gates: V2-001; database/runtime/RLS: V2-004; auth/capability/audit: V2-026; route/OpenAPI/generated clients: V2-050. This plan extends the existing DB gate and introduces no parallel foundation.
- Forbidden or deferred dependencies: V2-048, V2-029 integration, live ERP/POS adapters, local agents, Tally writeback, Frappe-family runtime, and catalog publication.
- Do not change the V2-033 migration, SQLC source, or generated Go unless this exact verifier proves a real production-contract defect. If it does, stop with `NEEDS_CONTEXT` and request separate adjudication.
- Do not implement Plan 01C raw-evidence production privileges, V2-029 integration, parser-domain work, or Plan 03 and later behavior.
- Preserve every existing stable `DRIFT-DB-V2-033-*` code. A manifest unit maps to exactly one existing stable code; callers must not learn tokenization details.
- Long-term maintainability is a required gate: shared parsing, canonicalization, manifest verification, snapshotting, and mutation behavior belongs in the reusable module, not in the V2-033 adapter or its adapter tests.

## Files

- Add: `tools/gate-runner/src/sql-contract/lexer.mjs`
- Add: `tools/gate-runner/src/sql-contract/document.mjs`
- Add: `tools/gate-runner/src/sql-contract/contracts.mjs`
- Add: `tools/gate-runner/src/sql-contract/mutations.mjs`
- Add: `tools/gate-runner/src/sql-contract/sql-contract.test.mjs`
- Add: `scripts/repo/contracts/v2-033-db-contract.v1.json`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`
- Modify: `services/core/internal/db/v2_033_import_parser_queries_test.go`
- Modify only if required for full-return live assertions: `services/core/internal/db/rls_integration_test.go`
- Correct without changing historical commands, exits, timings, hashes, or live results: `docs/release/production-readiness/v2-033/reviews/01a-state-finalization/verification-commands.json`
- Add: `docs/release/production-readiness/v2-033/reviews/01e-sql-contract/verification-commands.json`
- Add: `docs/release/production-readiness/v2-033/reviews/01e-sql-contract/coverage-report.json`
- Add: `docs/release/production-readiness/v2-033/reviews/01e-sql-contract/sqlc-provenance.json`

## Locked Module Interface

The external seam is exactly these named pure functions. Internal helpers remain private unless another production caller proves a second adapter is needed.

```js
tokenizePostgres(source, options?)
parseSqlContractDocument({ migrationSource, querySource })
canonicalizeContractUnit(unit)
verifySqlContractManifest(document, manifest)
snapshotSqlContractManifest(document, definition)
mutateContractUnit(document, unitId, mutation)
generateExecutableTokenMutations(document, manifest)
```

- `tokenizePostgres` returns ordered typed tokens with original spans and executable/benign classification. It handles single-quoted strings, quoted identifiers, operators, punctuation, numeric/parameter tokens, PostgreSQL dollar-quoted bodies with arbitrary valid delimiter names, line/block comments, and nested block comments. Unterminated or ambiguous constructs throw a stable fail-closed parse error.
- `parseSqlContractDocument` recognizes Goose `Up`/`Down` sections, excludes `Down` from the active contract, recognizes SQLC `-- name: Name :cardinality` directives, and preserves SQLC placeholders such as `@name`, `sqlc.arg(name)`, and casts. It extracts ordered executable units without interpreting strings or comments as structure.
- `canonicalizeContractUnit` ignores whitespace, comments, SQL keyword case, and dollar-delimiter spelling only. It preserves executable token type/value, token order, string content, quoted identifiers, operators, punctuation, placeholders, and statement/unit order.
- `verifySqlContractManifest` validates manifest schema/version, exact source inventory and unit sequence, each unit's stable code, executable token count, and SHA-256 of the canonical token stream. Missing, extra, duplicated, reordered, malformed, or ambiguous units fail closed and return the owning stable code.
- `snapshotSqlContractManifest` is the only supported fingerprint-generation path. Snapshot output is deterministic and reviewable; the runtime gate never silently refreshes the manifest.
- `mutateContractUnit` applies one explicit token- or unit-level mutation and must prove the returned source differs from its input.
- `generateExecutableTokenMutations` generates deterministic insert, delete, replace, and adjacent-swap mutations for every executable token in every manifest unit, plus unit add/omit/duplicate/reorder mutations.

## Exact Manifest Contract

`scripts/repo/contracts/v2-033-db-contract.v1.json` must contain:

- `schema_version`, `contract_id`, and the migration/query relative source paths;
- exact ordered executable-unit inventory for active Goose `Up` migration statements, PL/pgSQL function/trigger bodies, grants/revokes/role-membership checks, indexes, and every V2-033 SQLC named query;
- one stable existing `DRIFT-DB-V2-033-*` code for each unit;
- executable token count and lowercase SHA-256 fingerprint for each unit;
- no environment paths, timestamps, generated-at values, secrets, or mutable acceptance flags.

The manifest inventory must cover the repeated review probes: exact transition graph; transition/finalizer scope; transition and claim `RETURNS TABLE` declarations, `RETURNING`, and SQLC projections; finalizer count/version expressions and statement order; worker-pickup index; exact grantees and forbidden runtime-role membership grants; actor binding; raw/sample/handoff scope; created-only initial state; and parent-lock `SECURITY DEFINER`, safe search path, and schema-qualified object access.

## Tasks

### Task 1: RED module-interface tests

- [ ] Write interface tests before module implementation and run them against the missing interface. Record an expected non-zero result caused by the absent module/exports.
- [ ] Add fixtures for PostgreSQL strings, quoted identifiers, operators, nested comments, PL/pgSQL dollar bodies, alternate dollar delimiter names, Goose `Up`/`Down`, SQLC directives/cardinality, `@name`, `sqlc.arg(name)`, casts, malformed dollar strings/comments, duplicate directives, and ambiguous unit ownership.
- [ ] Add benign-transform assertions for whitespace, comments, SQL keyword case, and dollar-delimiter-name changes. Each transformed unit must remain fingerprint-equivalent.
- [ ] Add fail-closed assertions for malformed or ambiguous input.

### Task 2: Implement the deep module

- [ ] Implement the lexer and document parser without a broad SQL-parser dependency. Hide all tokenization and extraction complexity behind the locked interface.
- [ ] Implement canonical token serialization and SHA-256 fingerprints. Never lowercase strings or quoted identifiers, reorder tokens, or normalize operators.
- [ ] Implement exact manifest schema/inventory/sequence verification and deterministic snapshots.
- [ ] Implement deterministic token and unit mutation helpers; every helper must assert that it changes source.

### Task 3: Prove mutation completeness at the interface

- [ ] For every executable token in every manifest unit, run insert, delete, replace, and adjacent-swap mutations. Every source-changing mutation must fail the owning stable code.
- [ ] For every executable unit, add, omit, duplicate, and reorder it. Each mutation must fail the owning inventory/stable code and may not be accepted by a neighboring unit.
- [ ] Record per-unit token counts, mutation counts, benign-transform counts, stable codes, and pass/fail totals in `coverage-report.json`.
- [ ] Keep exhaustive loops at the shared module interface for speed. Adapter tests contain only representative loading/report-shape and stable-code propagation cases.

### Task 4: Make the repository gate a thin adapter

- [ ] Load the two source files and versioned manifest, call `parseSqlContractDocument` and `verifySqlContractManifest`, and translate results into the existing DB-gate check/report shape.
- [ ] Delete V2-033-specific duplicated normalization, function/query slicing, semantic matching, and mutation logic from `db-gate.ts` and `db-gate.test.mjs` once the shared module is green.
- [ ] Import shared mutation helpers in adapter tests. Do not reimplement token parsing, query extraction, canonicalization, or mutation generation in adapter tests.
- [ ] Add representative RED probes for every repeated review class named in the manifest contract before replacing the old adapter logic.

### Task 5: Add live Go full-return assertions

- [ ] Add tests for `TransitionImportParseRun` and `ClaimImportParseRunForParsing` using pairwise-distinct UUID sentinels for tenant, store, outlet, parse run, upload, and actor.
- [ ] Check every returned field: tenant, store, outlet, parse run, upload, upload SHA-256, parser version, state, source format, three counts, actor, started/completed timestamps, version, created timestamp, and updated timestamp.
- [ ] Assert transition and claim declaration order, database return order, SQLC projection order, and generated Go scan order agree. A swapped UUID must fail a named assertion rather than remain type-compatible.

### Task 6: Evidence and provenance

- [ ] Correct the historical Plan 01A ledger summary to say the 21 tests were the then-implemented mutation set and were later shown incomplete; do not alter its commands, exit codes, timings, hashes, or live results.
- [ ] Run isolated SQLC v1.29.0 generation using the real migration directory and only the V2-033 query source; record tracked/generated hashes and dispose the temporary directory.
- [ ] Run full repository SQLC generation separately. Existing V2-024/V2-026/V2-050 ambiguity remains inherited; any V2-033 diagnostic blocks this plan.
- [ ] Run focused module, adapter, DB-gate, Go unit, and separate-role disposable PostgreSQL checks. Dispose only the container and temporary paths created by this plan.

## Verification

```powershell
node --test tools/gate-runner/src/sql-contract/sql-contract.test.mjs
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-033"
corepack pnpm db:migration:check --report json --spec V2-033
Push-Location services/core; go test ./internal/db -run "TestV2033|TestRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_MIGRATOR_DATABASE_URL='<distinct disposable migrator DSN>'
$env:ZAPNA_TEST_DATABASE_URL='<distinct disposable runtime DSN>'
Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportParser(RLS|StateGraph|RuntimeMutations|InsertInvariants|FinalizeCounts|HostileOrdering|FullReturnContract)" -count=1 -timeout=90s; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0 generate; $diagnostic=$LASTEXITCODE; Pop-Location; if ($diagnostic -eq 0) { Write-Output 'full SQLC config clean' } else { Write-Output 'record inherited diagnostics and confirm none reference V2-033' }
git diff --check
```

## Acceptance Criteria

- [ ] The shared SQL-contract module is deep: callers use the locked small interface and no caller duplicates tokenization, extraction, canonicalization, fingerprinting, or mutation logic.
- [ ] The exact V2-033 manifest inventory and order are versioned, every unit has an existing stable drift code, token count, and SHA-256, and the runtime gate never regenerates acceptance state.
- [ ] Every source-changing executable token mutation and every unit inventory/order mutation fails its stable code; all explicitly benign transforms remain fingerprint-equivalent.
- [ ] Malformed and ambiguous PostgreSQL/PLpgSQL/Goose/SQLC input fails closed.
- [ ] The repeated R2 probes are executable invariants, not documentation claims.
- [ ] Transition and claim live tests use pairwise-distinct UUIDs and assert every returned field.
- [ ] Production migration/query/generated files remain unchanged unless separately adjudicated after exact drift detection.
- [ ] Plan 01E evidence records exact commands/exits, coverage counts, hashes, artifacts, and inherited blockers. Plan 01C remains blocked until Plan 01F approves.
