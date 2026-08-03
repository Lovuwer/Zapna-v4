# V2-033 Schema RLS And Immutable Staging Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the forced-RLS persistence and safe query boundary for parse runs, immutable staged rows, and parser-owned guards.

**Architecture:** One expand-only migration creates tenant/store/outlet-scoped records. Final staged rows are append-only; state changes occur on parse runs, and raw-value reads use a separate authorized projection.

**Tech Stack:** Postgres 16.8, goose v3, sqlc, pgx v5, Go 1.26.4, existing V2-004 tenant transaction helpers.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority Rule

The active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md` controls. If this plan differs, stop and correct this plan before implementation. The older `specs/V2-033...` supplies only compatible limits/canonicalization and does not add tables or adapter-platform scope.

## Files

- Create: `services/core/migrations/202607110033_v2_033_import_parser.sql`
- Create: `services/core/internal/db/queries/v2_033_import_parser.sql`
- Modify: `services/core/sqlc.yaml`
- Create/generated: `services/core/internal/db/queries_v2_033.go`
- Create: `services/core/internal/db/v2_033_import_parser_queries_test.go`
- Modify: `services/core/internal/db/rls_integration_test.go`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`
- Modify: `docs/plans/V2-033/V2-033-01-schema-rls-immutable-staging.md` (deterministic SQLC generation correction)

## Deterministic SQLC Generation Correction

The repository-wide `services/core/sqlc.yaml` remains the source inventory, but
the current full SQLC v1.29.0 invocation is not a usable generator for this
slice because inherited V2-024/V2-026/V2-050 queries fail strict analysis. For
Plan 01, run SQLC v1.29.0 with an ephemeral config outside the repository that
uses the real `services/core/migrations` schema and only
`services/core/internal/db/queries/v2_033_import_parser.sql`. Generate into a
temporary directory, copy/rename only SQLC's native generated V2-033 query Go
file unchanged to `services/core/internal/db/queries_v2_033.go`, and discard
the temporary `db.go`, `models.go`, config, and directory. Record the exact
command and provenance in verification evidence. Do not hand-edit generated
Go and do not commit a parallel SQLC config or script.

The ephemeral Go generator settings are `sql_package: pgx/v5` and
`emit_methods_with_db_argument: true`, matching the existing package `DBTX`
boundary without copying temporary support files. Use explicit result aliases
where needed so the native query file declares query-local row types instead
of referring to temporary schema models. Set `$sqlcConfig = Join-Path $env:TEMP
'zapna-v2033-sqlc-review\sqlc.yaml'`; the generation command is
`go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0 generate --file $sqlcConfig`;
verify the copied file hash equals SQLC's native query-file hash before deleting
the temporary directory.

All V2-033 alias/table star projections (`SELECT alias.*`, `RETURNING table.*`,
or `RETURNING *`) are forbidden because they make isolated generation depend
on fragile model expansion. Use explicit, stable column lists. Run the full
repository config separately and record its inherited exit `1`; that command
is diagnostic evidence and must not be claimed clean or repaired in this
slice.

## Mandatory Split Repair Sequence

Plan 01 implementation exists in commits `1395997` and `b67ec68`, but Plan 01 is not approved. Repeated authorization, concurrency, and verifier failures activated the Plan 00 split triggers. Before Plan 02 may issue an umbrella verdict, execute these documents in order:

1. `V2-033-01A-state-finalization-verifier-hardening.md`
2. `V2-033-01B-state-finalization-verifier-hardening-review.md`
3. `V2-033-01C-raw-evidence-database-privileges.md`
4. `V2-033-01D-raw-evidence-database-privileges-review.md`
5. `V2-033-02-schema-rls-immutable-staging-review.md`

All repairs amend the original migration, query source, generated query file, gates, and tests. They must not add a second V2-033 migration. Plan 03 remains blocked until Plans 01B, 01D, and 02 each record `APPROVE_SLICE_SCOPE`.

## Mandatory Skills And PR Continuity

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.
- [ ] Create the assigned `codex/` capsule branch/worktree from the accepted
  dependency head. After verification, commit only the files above. Do not push
  or open a PR unless the user explicitly authorizes it.

## Tasks

- [ ] Write failing DB-gate tests requiring `stock_import_parse_run`, `stock_import_staged_row`, and `import_parser_guard_policy`; tenant/store/outlet scope; forced RLS; constrained states; immutable row evidence; and separate safe/raw projections.
- [ ] Create `stock_import_parse_run` with opaque run ID, tenant/store/outlet, V2-029 upload ID/SHA-256, immutable parser version, exact active states, source format `csv|xlsx`, physical/staged/error counts, actor, timestamps, and optimistic version for state transitions.
- [ ] Create `stock_import_staged_row` with opaque row ID, run/scope, sheet name or `csv`, 1-based source row, ordered source headers, raw cell strings, normalized candidate JSON, stable safe error JSON, row hash, and `staged|parser_error|ignored_blank` state.
- [ ] Enforce same-scope composite foreign keys. Deny UPDATE/DELETE of final staged rows through grants and an immutable-row trigger; allow test/retention cleanup only through an explicitly privileged maintenance role outside ordinary tenant queries.
- [ ] Create `import_parser_guard_policy` with scoped key, boolean value, updater, version, and timestamps. Seed only the four active keys with all defaults false.
- [ ] Apply and force RLS to every table. Add indexes for scoped run lookup, upload lineage, state/worker pickup, row pagination, row hash comparison, and guard lookup; do not add global dedup uniqueness.
- [ ] Add SQLC queries for create/get/transition run, worker pickup, count finalization, insert staged row, safe row page, elevated raw row page, scrubbed sample input, handoff refs/counts, and guard snapshot. Safe queries must omit `raw_values_json`.
- [ ] Add unit and real-Postgres tests for no-context denial, cross-tenant/store/outlet denial, pooled-context isolation, immutable-row denial, safe-projection omission, and privileged raw projection requiring the caller's established authorization path.
- [ ] Extend `db:migration:check --spec V2-033` to report tables, constraints, indexes, forced RLS, immutable rows, exact states, guard defaults, and raw projection separation.

## Verification

```powershell
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-033"
corepack pnpm db:migration:check --report json --spec V2-033
Push-Location services/core; go test ./internal/db -run "TestV2033|TestRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportParserRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [ ] All records are tenant/store/outlet scoped and forced-RLS protected.
- [ ] Staged rows are immutable after final insertion, and safe reads cannot expose raw values.
- [ ] Exact active states and guard defaults are database constrained.
- [ ] No catalog, mapping, upload, adapter, or flag-platform table is introduced.
- [ ] Plans 01A-01D are complete and approved, and Plan 02 has reviewed their combined result; this original plan does not independently claim slice approval.
