# V2-033 Immutable Import-Kind Persistence Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Persist one immutable `stock_sheet|fresh_produce_sheet` import kind
on every V2-033 parse run and expose it through additive v2 database projections
without weakening the rolling v1 contract, tenant isolation, mutation
functions, idempotency, or failure behavior.

**Architecture:** A new additive Goose migration upgrades the established `stock_import_parse_run` authority, backfills kind from the exact scoped V2-029 upload row, and adds version-2 definer functions with kind-complete return signatures. Existing SQLC source and the token-aware V2-033 database contract gate become the single checked projection surface; no applied migration or version-1 function is rewritten.

**Tech Stack:** PostgreSQL 16.8, Goose v3, PL/pgSQL `SECURITY DEFINER`, sqlc v1.29.0, pgx v5, Go 1.26.4, Node.js SQL-contract gate.

---

> **Hard dependency:** Plan 23 must record `APPROVE_SLICE_SCOPE`. This slice uses the type contract from Plan 22 but does not wire routes, handlers, jobs, workers, samples, handoffs, OpenAPI, or generated TypeScript clients; those are Plans 26-30.

## Foundation Usage Evidence

- Owning product/spec slice: V2-033 parser-run persistence compatibility.
- Foundation owner for migration/RLS/runtime/idempotency: V2-004.
- Foundation owner for upload kind/readiness: V2-029.
- Foundation owner for auth/capability/audit: V2-026.
- Foundation owner for OpenAPI/generated clients: V2-050.
- Existing authority extended: `stock_import_parse_run`, its existing forced-RLS policies, fixed definer mutation functions, SQLC source, and V2-033 SQL-contract deep module.
- Forbidden dependencies: V2-048, V2-035 mapping authority, V2-024/V2-025 publication authority, new upload/runtime/query foundations, and edits to existing applied migrations.
- New foundation introduced: No.

## Migration Reservation And Applied-State Rule

- Reserve `services/core/migrations/202607280033_v2_033_import_kind.sql`. The planning scan found no `202607280033*` collision across registered worktrees on 2026-07-28.
- Immediately before implementation and again before merge, scan every registered worktree plus the accepted integration base for the identifier and run the repository migration check. If the identifier exists with different bytes or an environment reports it applied with a different checksum, stop as a genuine migration-authority conflict.
- Never edit `202607110033_v2_033_import_parser.sql`,
  `202607160033_v2_033_parse_worker.sql`, or any other existing migration. This
  is an expand-only compatibility migration: its `Down` section always raises
  stable error `v2_033_import_kind_expand_only` and never drops functions,
  triggers, constraints, or the column. Operational rollback disables/drains
  parsing and redeploys v1-compatible code while leaving the additive schema
  intact; any future schema contraction requires a separately planned forward
  migration after proven consumer retirement.

## Database Contract

- Add `stock_import_parse_run.import_kind TEXT` with no default. Upgrade order is: add nullable column; join every existing run to exactly one `upload_object` on tenant, store, outlet, and upload ID; copy only `stock_sheet|fresh_produce_sheet`; fail the migration if any run has no exact scoped upload, multiple matches, or another kind; then set `NOT NULL` and add the exact check. Never infer stock from history or use an unscoped upload lookup.
- Add one `BEFORE INSERT` lineage trigger that resolves exactly one
  `upload_object` with the same tenant/store/outlet/upload ID, requires its kind
  to be `stock_sheet|fresh_produce_sheet`, and requires the parse-run checksum
  to equal the canonical existing V2-033 text form
  `'sha256:' || encode(upload_object.content_sha256, 'hex')`. The upload column
  remains `BYTEA` and every v1/v2 parse-run SQLC checksum remains TEXT; no
  alternate casing, bare hex, decoding heuristic, or new checksum format is
  accepted. For the pre-Plan-26 insert shape,
  the trigger derives the missing kind from that row; for the additive v2 insert
  shape, it verifies the supplied kind equals it. Missing, ambiguous,
  cross-scope, invalid-kind, or checksum-mismatch lineage fails atomically.
  This is a source-derived rolling-deployment bridge, not a column default or
  client authority.
- The trigger function is migration-owned `SECURITY DEFINER` with fixed
  `search_path`, fully qualified objects, exact runtime-role and tenant-context
  checks matching the established parse-run insert boundary, and no callable
  grant to `PUBLIC` or application roles. Errors expose only a stable bounded
  database failure class, never upload existence, checksum, or cross-scope
  details.
- Extend `protect_stock_import_parse_run_immutable_fields()` so even the table owner/test migrator cannot change kind on an existing run. Preserve every current immutable-field, state, counter, timestamp, scope, runtime-role, and direct-`UPDATE` invariant.
- PostgreSQL cannot change an existing function's return shape with `CREATE OR REPLACE`. Add `resolve_import_parse_run_worker_scope_v2`, `transition_import_parse_run_v2`, `claim_import_parse_run_for_parsing_v2`, and `finalize_import_parse_run_v2` with the same arguments/security/behavior as the effective v1 functions and with `import_kind` in one stable return position after `source_format`. Leave every v1 function untouched.
- Versioned replacement is required here instead of transactional `DROP/CREATE` under the v1 names: Plan 24 lands before the Plan 26 runtime consumer, so preserving v1 keeps the currently deployed/query-compiled reader shape valid while the new SQLC source and later runtime move to v2. The migration creates all v2 functions and exact ACLs atomically; Plan 26 proves no runtime path remains on v1 before a future cleanup plan may remove it.
- Inventory every V2-033 `RETURNS TABLE` definer. Raw-row reader and cleanup functions remain byte-for-byte behaviorally unchanged because they return staged-row evidence or cleanup counts, not parse-run lineage; tests must prove no accidental ACL/search-path/body drift.
- Preserve every existing SQLC query name and result shape so the current
  binary remains green after Plan 24. Add parallel `*V2` create/get, worker
  scope, transition, claim, finalize, and handoff-count queries that expose
  kind and call the additive v2 functions. Plan 26 atomically moves production
  callers to those v2 queries and proves no production path remains on the
  bridge. Safe row/raw queries do not duplicate kind per row.
- Forced RLS and exact tenant/store/outlet predicates remain unchanged. Kind is safe lineage, never a tenant discriminator or authorization input.
- Existing parse-start idempotency remains the sole request-deduplication authority. This slice creates no key, table, replay service, or job field. Database tests prove conflicting retry/duplicate insert attempts cannot replace kind or mutate the accepted row; Plan 26 proves end-to-end stored-response replay with the trusted readiness kind.

## Files

- Create: `services/core/migrations/202607280033_v2_033_import_kind.sql`
- Modify: `services/core/internal/db/queries/v2_033_import_parser.sql`
- Regenerate: `services/core/internal/db/queries_v2_033.go`
- Modify: `services/core/internal/db/v2_033_import_parser_queries_test.go`
- Create: `services/core/internal/db/v2_033_import_kind_integration_test.go`
- Modify: `services/core/internal/databasemigrate/migrate_test.go` — extend the
  bounded fixture rollback AST allowlist only for
  `TestV2033ImportKindCompatibility` at exact head `202607280033`, so the test
  can prove the expand-only `Down` rejects before mutation; this adds no
  production rollback authority.
- Modify: `scripts/repo/contracts/v2-033-db-contract.v2.json`
- Modify: `tools/gate-runner/src/sql-contract/document.mjs`
- Modify: `tools/gate-runner/src/sql-contract/contracts.mjs`
- Modify: `tools/gate-runner/src/sql-contract/mutations.mjs`
- Modify: `tools/gate-runner/src/sql-contract/exhaustive-runner.mjs`
- Modify: `tools/gate-runner/src/sql-contract/exhaustive-worker.mjs`
- Modify: `tools/gate-runner/src/sql-contract/sql-contract.test.mjs`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`
- Evidence: `docs/release/production-readiness/v2-033/reviews/24-import-kind-persistence/verification-commands.json`
- Evidence: `docs/release/production-readiness/v2-033/reviews/24-import-kind-persistence/live-contract-report.json`

## Tasks

### Task 1: RED migration and projection tests

- [ ] Add source tests that require the reserved additive migration, forbid edits to predecessor V2-033 migrations, require no column default, and require exact scoped `upload_object` join/backfill, cardinality failure, closed-enum/not-null, and immutability statements.
- [ ] Add SQLC source tests that require additive `*V2`
  create/get/resolve/transition/claim/finalize/handoff-count projections with
  `import_kind`, while every v1 query name/result shape remains unchanged.
  Forbid `SELECT *`, `alias.*`, client-table kind authority, or a second parse
  run table.
- [ ] Add live upgrade tests from the exact pre-compatibility migration head:
  existing stock and fresh uploads backfill their exact kind; missing,
  cross-tenant, cross-store/outlet, duplicate, or product-image lineage aborts
  the migration; old-shape NULL/omitted kind derives from exact lineage; and
  blank/unknown/product-image or mismatched non-NULL kind fails with no partial
  row.
- [ ] Add live tests that the old insert derives exact scoped kind, the v2
  insert accepts the real BYTEA-to-`sha256:<lowercase hex>` equivalence and
  rejects bare/uppercase/malformed/checksum mismatch, direct kind updates fail for runtime
  and migration-owner identities, same-ID retry/conflicting-kind insert cannot
  replace the row, and concurrent conflicting inserts leave at most one
  immutable kind.
- [ ] Exercise every v2 state transition, worker resolve, claim, finalizer, get, and handoff-count projection for both kinds. Assert exact scope, kind, state, version, counts, and no cross-tenant/store/outlet visibility; prove every v1 function remains callable with its original return shape.
- [ ] In a disposable database, prove `Down` always fails with exactly
  `v2_033_import_kind_expand_only` and leaves every v1/v2 function, trigger,
  constraint, column, and row byte-for-byte intact. Reapplying the committed
  head remains idempotent through the repository migration authority.

### Task 2: Implement the additive database change

- [ ] Write the migration in one transaction with explicit Goose `Up`/`Down` sections. Preserve all current function `SECURITY DEFINER`, owner, fixed `search_path`, role-membership, tenant-context, lock, state, supersession, ACL, and revoke/grant behavior.
- [ ] Backfill through an exact scoped `upload_object` join and explicitly
  validate one eligible kind/checksum match per run before setting `NOT NULL`.
  Compare checksum with exactly
  `'sha256:' || encode(upload_object.content_sha256, 'hex')`.
  Add the insert lineage trigger before enforcing `NOT NULL`; do not add even a
  transient column default.
- [ ] Replace only the trigger-returning immutability function, which keeps its existing signature, and add four new v2 run-returning definer functions copied from the effective v1 bodies. Add kind to declarations, local row reads, `RETURN QUERY` projections, and v2 callers in one stable order.
- [ ] Create the insert-lineage trigger function with fixed search path,
  qualified objects, tenant-context/runtime-membership enforcement, bounded
  errors, migration ownership, and revoked callable privileges. Its exact
  source upload lookup and checksum comparison must occur in the same insert
  statement transaction.
- [ ] Revoke v2 execute from `PUBLIC` and non-runtime roles, grant only the same runtime group authorized for each v1 counterpart, and leave all v1 ownership/ACL/body bytes unchanged.
- [ ] Make `Down` unconditionally raise
  `v2_033_import_kind_expand_only` before any mutation. Document Plan 30's
  code/config rollback that leaves the additive database contract in place;
  do not add a custom GUC, self-attested session bypass, or destructive Down.

### Task 3: Update SQLC and regenerate without hand edits

- [ ] Append additive v2 query definitions with explicit kind
  parameters/projections to the existing V2-033 query file. Keep all v1 query
  text/result shapes, scope predicates, cursors, and privacy boundaries
  unchanged.
- [ ] Use the Plan 01 isolated SQLC v1.29.0 procedure: ephemeral config outside the repository, real migration directory, only `v2_033_import_parser.sql`, `pgx/v5`, and `emit_methods_with_db_argument: true`.
- [ ] Copy SQLC's native V2-033 query output unchanged to `queries_v2_033.go`, prove source/generated SHA-256 provenance, and delete the temporary config/output. Do not hand-edit generated Go or commit a second SQLC config.

### Task 4: Extend the existing v2 SQL-contract authority to the additive migration

- [ ] Preserve the manifest path, contract ID, and schema version in `v2-033-db-contract.v2.json`. Extend schema-v2 parsing compatibly so `sources.migrations` may list the base parser migration, parse-worker migration, and compatibility migration in exact order while legacy single-`migration` callers still work.
- [ ] Parse each Goose file independently, retain its exact annotations/statement-block ownership, and namespace/ordinal duplicate unit identities so later `CREATE OR REPLACE` functions are distinct and mutation-addressable. Do not concatenate SQL text or weaken the PostgreSQL lexer.
- [ ] Update `v2-033-db-contract.v2.json` from the real ordered sources and point the active DB gate/exhaustive runner at that unchanged path. Preserve every existing stable-code family while adding explicit import-kind/backfill/v2-function units.
- [ ] Add stable drift coverage for the kind column/check/scoped backfill/immutability, each additive v2 definer declaration/body projection, SQLC v2 `AS` lists, create/get/handoff queries, ACL/search-path preservation, unchanged v1 function units, and ordered migration inventory.
- [ ] Extend real-source exhaustive mutation workers to load every manifest source, reparse all changed sources, bound/clean all workers, and fail if a token/unit/source/order mutation is missed. Do not reduce the existing v2 mutation corpus or lexical tests.

### Task 5: Live RLS, retry, failure, and migration evidence

- [ ] Apply the full committed migration head through the disposable migrator identity and run runtime assertions through the existing runtime identity; preserve the existing raw-executor and maintenance role separation.
- [ ] Record catalog evidence for column type/default/nullability/check, trigger definition, function owner/security/search path/ACL, exact return columns, and forced-RLS policies.
- [ ] Prove cross-tenant/store/outlet get/v2-transition/v2-claim/v2-finalize/handoff denial, exact scoped backfill and insert-lineage failure, checksum mismatch, direct-update denial, invalid-kind atomic failure, concurrent conflicting insert behavior, pre-/post-cutover parse creation, unchanged v1 behavior, and unchanged raw/maintenance privileges.
- [ ] Run the exact focused commands below through `zapna-cloud-worker`, record command/exits/summaries/durations/artifacts, run local `git diff --check`, and commit as `feat(v2-033): persist immutable import kind`.

## Verification

Run only through `scripts/worker.ps1 run -RemoteCommand`:

```powershell
node --test --test-name-pattern="V2-033.*ordered migration|V2-033.*import kind|current V2-033 manifest inventory and exhaustive reparsing" tools/gate-runner/src/sql-contract/sql-contract.test.mjs
node --test --test-concurrency=1 tools/gate-runner/src/sql-contract/sql-contract.test.mjs
node --experimental-strip-types --test --test-name-pattern "V2-033" scripts/repo/db-gate.test.mjs
corepack pnpm db:migration:check --report json --spec V2-033
Push-Location services/core; go test ./internal/db -run "TestV2033.*(ImportKind|Queries|Contract)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_MIGRATOR_DATABASE_URL='postgres://zapna_test_migrator:zapna_test_migrator@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test_runtime:zapna_test_runtime@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL='postgres://zapna_test_raw_executor:zapna_test_raw_executor@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_MAINTENANCE_DATABASE_URL='postgres://zapna_test_maintenance:zapna_test_maintenance@127.0.0.1:5432/zapna_test?sslmode=disable'
Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportKindCompatibility" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Local deterministic checks:

```powershell
git diff --check
git diff -- services/core/migrations/202607110033_v2_033_import_parser.sql services/core/migrations/202607160033_v2_033_parse_worker.sql
```

The second command must print no diff.

## Acceptance Criteria

- [ ] Migration `202607280033` is collision-free, additive, expand-only, and no
  predecessor migration changed; destructive Down is impossible.
- [ ] Every old run is backfilled from exactly one same-tenant/store/outlet
  V2-029 upload row or the migration fails; every old- or v2-shape insert is
  atomically bound to that upload's exact kind and checksum; kind has no
  default and cannot be updated.
- [ ] Every additive v2 projection/definer returns the same immutable kind in
  an exact tested order, while all v1 SQLC/function signatures remain intact
  for the rolling bridge.
- [ ] `Down` always fails before mutation; operational rollback leaves the
  additive schema intact and any future contraction is separately planned.
- [ ] Forced RLS, tenant/store/outlet scope, definer security, ACLs, state locks, raw privacy, idempotency authority, and failure atomicity are unchanged or strengthened.
- [ ] SQLC output is generated with recorded provenance, and the updated v2 contract exhaustively binds the ordered real migration/query sources without weakening existing coverage.
- [ ] No route, handler, worker, job payload, sample/handoff DTO, OpenAPI, generated TypeScript client, upload authority, mapping, catalog, or stock behavior changes in this slice.
