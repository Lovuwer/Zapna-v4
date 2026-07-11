# V2-033 State Finalization And Verifier Hardening Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the Plan 01 database safe under hostile insert/finalize ordering and make its gates validate query and index semantics rather than names.

**Architecture:** Amend the original V2-033 migration and SQLC query source; do not add a second migration. A parent-row lock serializes staged-row insertion with finalization, one dedicated finalizer is the only route into `staged`, UUID tuple keysets provide stable pagination, and mutation tests prove every semantic verifier detects source drift. Plan 11 still owns the worker transaction, River retry, and tenant-context reload, while this plan makes the Plan 01 database reject misuse independently of that worker.

**Tech Stack:** PostgreSQL 16.8, PL/pgSQL, goose v3, sqlc v1.29.0, pgx v5, Go 1.26.4, Node.js 22.16.0.

---

## Source And Foundation Boundaries

- Active source: `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`.
- Runtime/RLS owner: V2-004. Auth/capability/audit owner: V2-026. Route/client owner: V2-050.
- Extend only the Plan 01 migration/query/gate/test files. Do not add worker code, River jobs, upload behavior, support APIs, role provisioning, or catalog writes.
- Database privilege separation and raw/maintenance functions belong to Plan 01C. This plan hardens the current raw query semantics; Plan 01C must update the semantic gate when it replaces that body with a fixed function call.

## Files

- Modify: `services/core/migrations/202607110033_v2_033_import_parser.sql`
- Modify: `services/core/internal/db/queries/v2_033_import_parser.sql`
- Regenerate: `services/core/internal/db/queries_v2_033.go`
- Modify: `services/core/internal/db/v2_033_import_parser_queries_test.go`
- Modify: `services/core/internal/db/rls_integration_test.go`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`
- Evidence: `docs/release/production-readiness/v2-033/reviews/01a-state-finalization/verification-commands.json`

## Locked Database Contract

The only permitted state edges are:

```text
created -> upload_verified | failed_upload_not_ready | cancelled
upload_verified -> parsing | failed_unsafe_file | failed_parser_error | cancelled
parsing -> failed_unsafe_file | failed_parser_error | cancelled
parsing -> staged                         dedicated finalizer only
staged -> superseded
failed_upload_not_ready | failed_unsafe_file | failed_parser_error | cancelled | superseded -> no state
```

`TransitionImportParseRun` must reject `to_state='staged'`. `ClaimImportParseRunForParsing` is the worker-pickup specialization of `upload_verified -> parsing`. Every successful state mutation increments `version` exactly once; a stale expected version changes no row. `started_at` is set once when entering `parsing`. `completed_at` is set once when first entering `staged` or a failure/cancel state, and `staged -> superseded` retains the prior completion time. Generic transitions never alter counts.

The finalizer must lock the exact tenant/store/outlet/run parent `FOR UPDATE` before counting children, require `state='parsing'` and the expected version, require `row_count_total = count(*)`, derive staged/error counts from `row_state`, set `completed_at`, and increment version once. The insert trigger must lock the same exact-scope parent `FOR SHARE` and accept only `state='parsing'`. Consequently an insert that locks first is included after it commits; a finalizer that locks first causes the later insert to fail after finalization commits.

## Exact Index Contract

| Index | Table | Ordered keys | Predicate |
| --- | --- | --- | --- |
| `stock_import_parse_run_scope_idx` | `stock_import_parse_run` | `tenant_id ASC, store_id ASC, outlet_id ASC, created_at DESC, parse_run_id ASC` | none |
| `stock_import_parse_run_upload_lineage_idx` | `stock_import_parse_run` | `tenant_id ASC, store_id ASC, outlet_id ASC, upload_id ASC, upload_sha256 ASC, created_at DESC` | none |
| `stock_import_parse_run_worker_pickup_idx` | `stock_import_parse_run` | `tenant_id ASC, store_id ASC, outlet_id ASC, state ASC, created_at ASC, parse_run_id ASC` | `state = 'upload_verified'` |
| `stock_import_staged_row_page_idx` | `stock_import_staged_row` | `tenant_id ASC, store_id ASC, outlet_id ASC, parse_run_id ASC, source_sheet_name ASC, source_row_number ASC, staged_row_id ASC` | none |
| `stock_import_staged_row_hash_idx` | `stock_import_staged_row` | `tenant_id ASC, store_id ASC, outlet_id ASC, parse_run_id ASC, row_hash ASC` | none |
| `import_parser_guard_policy_lookup_idx` | `import_parser_guard_policy` | `tenant_id ASC, store_id ASC, outlet_id ASC, guard_key ASC, enabled ASC` | none |

The gate must parse each definition and compare table, ordered columns, explicit direction after normalizing omitted `ASC`, and normalized predicate. Name-only checks do not pass.

## Tasks

### Task 1: RED tests for state and hostile ordering

- [ ] Add real-Postgres tests covering every allowed and forbidden edge, generic rejection of `staged`, stale versions, single-assignment timestamps, exact counts, and both hostile schedules.
- [ ] Use two independent pgx connections and channels: schedule A holds the insert transaction after the trigger takes `FOR SHARE`, starts finalization, commits insert, then requires finalization to include the row; schedule B holds finalization after `FOR UPDATE`, starts insert, commits finalization, then requires insert SQLSTATE `55000` and unchanged counts.
- [ ] Run the integration test before implementation and record non-zero exit plus the violated invariant.

```powershell
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'
Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportParser(StateGraph|FinalizeCounts|HostileOrdering)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -eq 0) { throw 'RED test unexpectedly passed' }
```

### Task 2: Serialize insert and finalization in the original migration/query

- [ ] Add a `BEFORE INSERT` trigger whose function selects the exact-scope parent `FOR SHARE`, raises SQLSTATE `55000` when absent or not `parsing`, and returns `NEW` only for `parsing`.
- [ ] Rewrite finalization around a materialized `locked_run` CTE that selects the exact-scope expected-version parent `FOR UPDATE`, then counts only that run's rows and updates only the locked parent.
- [ ] Strengthen parse-run checks and transition SQL to enforce the locked graph, count, timestamp, and version rules above. Keep the migration expand-only and keep the ordinary immutable staged-row trigger.

```sql
WITH locked_run AS MATERIALIZED (
  SELECT tenant_id, store_id, outlet_id, parse_run_id
  FROM stock_import_parse_run
  WHERE tenant_id = @tenant_id AND store_id = @store_id
    AND outlet_id = @outlet_id AND parse_run_id = @parse_run_id
    AND state = 'parsing' AND version = @expected_version
  FOR UPDATE
), row_counts AS (
  SELECT count(*)::integer AS total_count,
    count(*) FILTER (WHERE row_state = 'staged')::integer AS staged_count,
    count(*) FILTER (WHERE row_state = 'parser_error')::integer AS error_count
  FROM stock_import_staged_row AS row
  JOIN locked_run USING (tenant_id, store_id, outlet_id, parse_run_id)
)
```

### Task 3: Replace text-cast pagination with UUID keysets

- [ ] In safe and raw row pages compare `(source_sheet_name, source_row_number, staged_row_id)` against `(@after_source_sheet_name, @after_source_row_number, @after_staged_row_id::uuid)` and order by the same tuple.
- [ ] Prohibit `OFFSET`, `staged_row_id::text`, and `CAST(staged_row_id AS text)` in safe/raw/sample/handoff queries.
- [ ] Add multi-page integration fixtures with duplicate sheet/row positions and UUIDs whose lexical ordering would expose text-cast or missing-tiebreaker drift; assert no duplicate, omission, or reorder across safe and raw pages.

### Task 4: Make DB gates semantic and mutation-complete

- [ ] Replace name/presence-only checks with named-query body checks for transition, claim, finalize, insert, safe page, raw page, sample, handoff refs, and handoff counts.
- [ ] Assert the exact transition graph and generic staged exclusion; lock-before-count finalization; parent-state insert trigger; expected version and version increment; UUID keysets/no `OFFSET`; raw authorization; same-scope staged parent for sample/handoff; staged-only handoff counts; and explicit projections.
- [ ] Add one mutation per semantic assertion. Each mutation must first prove the source text changed, then run the gate and require the specific `DRIFT-DB-V2-033-*` failure. Include wrong index table, reordered/missing key, direction drift, predicate removal/change, lock removal, count-before-lock, generic staged entry, parent-state removal, UUID-to-text cast, `OFFSET`, raw guard/capability removal, sample parent-state removal, and handoff parent-state removal.

```js
assert.notEqual(mutatedSource, source, "mutation must change source");
const report = await collectMutatedV2033((_migration) => mutatedMigration, (_queries) => mutatedQueries);
assert.equal(report.status, "fail");
assert.ok(report.checks.some((check) => check.code === expectedCode && check.status === "fail"));
```

### Task 5: Regenerate and verify

- [ ] Run the isolated SQLC v1.29.0 procedure already fixed in Plan 01 using the real migration and only the V2-033 query file. Copy the native query output unchanged, compare SHA-256 hashes, delete the temporary directory, and record both hashes.
- [ ] Run the full repository SQLC configuration separately. Existing V2-024/V2-026/V2-050 ambiguity is inherited evidence; any V2-033 diagnostic blocks this plan.
- [ ] Run all verification commands and commit only the seven files plus the verification ledger.

## Verification

```powershell
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-033"
corepack pnpm db:migration:check --report json --spec V2-033
Push-Location services/core; go test ./internal/db -run "TestV2033|TestRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'
Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportParserRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0 generate; $diagnostic=$LASTEXITCODE; Pop-Location; if ($diagnostic -eq 0) { Write-Output 'full SQLC config clean' } else { Write-Output 'record inherited diagnostics and confirm none reference V2-033' }
```

## Acceptance Criteria

- [ ] Every staged-row insert and finalization is serialized on the exact-scope parent, and both hostile schedules pass against real Postgres.
- [ ] Only the dedicated finalizer can enter `staged`; counts, timestamps, state edges, and versions satisfy the locked contract.
- [ ] Every named index and SQLC operation is semantically gated, every mutation proves it changed source, and each mutation fails the intended check.
- [ ] Safe/raw pagination uses typed UUID keysets without text casts or `OFFSET` and passes multi-page tests.
- [ ] Plan 11 retains worker transaction/River retry/tenant reload ownership; no worker or API behavior is added here.
