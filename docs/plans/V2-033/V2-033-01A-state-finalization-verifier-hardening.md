# V2-033 State Finalization And Verifier Hardening Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the Plan 01 database safe under hostile insert/finalize ordering and make its gates validate query and index semantics rather than names.

**Architecture:** Amend the original V2-033 migration and SQLC query source; do not add a second migration. Runtime receives no direct parse-run `UPDATE`: three migration-owned fixed `SECURITY DEFINER` functions own transition, claim, and finalization after validating exact tenant context and membership in the externally provisioned V2-004 runtime role. Parent-row locks serialize staged-row insertion with state changes and UUID tuple keysets provide stable pagination. The original local semantic-verifier approach was later proven incomplete by Plan 01B; Plans 01E-01F supersede that verifier mechanism with a shared token-aware contract module. Plan 11 still owns the worker transaction, River retry, and tenant-context reload.

**Tech Stack:** PostgreSQL 16.8, PL/pgSQL, goose v3, sqlc v1.29.0, pgx v5, Go 1.26.4, Node.js 22.16.0.

---

## Source And Foundation Boundaries

- Active source: `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`.
- Runtime/RLS owner: V2-004. Auth/capability/audit owner: V2-026. Route/client owner: V2-050.
- Extend only the Plan 01 migration/query/gate/test files. Do not add worker code, River jobs, upload behavior, support APIs, production role provisioning, or catalog writes.
- V2-004 externally provisions `zapna_core_runtime NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEROLE NOREPLICATION` before this migration. Plan 01A requires and verifies that role but never creates or alters it. Disposable verification uses a separate migrator login and a runtime login that is a member only of `zapna_core_runtime`.
- Plan 01A owns parse-run mutation ACLs and the three fixed transition functions. Plan 01C retains raw-column privileges, the raw-executor and maintenance role preconditions, the raw-reader function, and the cleanup function.

## Files

- Modify: `services/core/migrations/202607110033_v2_033_import_parser.sql`
- Modify: `services/core/internal/db/queries/v2_033_import_parser.sql`
- Regenerate: `services/core/internal/db/queries_v2_033.go`
- Modify: `services/core/internal/db/v2_033_import_parser_queries_test.go`
- Modify: `services/core/internal/db/rls_integration_test.go`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`
- Evidence: `docs/release/production-readiness/v2-033/reviews/01a-state-finalization/verification-commands.json`
- Evidence: `docs/release/production-readiness/v2-033/reviews/01a-state-finalization/live-transition-acl-report.json`
- Evidence: `docs/release/production-readiness/v2-033/reviews/01a-state-finalization/postgres-test.log`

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

`TransitionImportParseRun` must call only `public.transition_import_parse_run_v1(uuid, uuid, uuid, uuid, text, text, bigint)` and must reject `to_state='staged'`. `ClaimImportParseRunForParsing` must call only `public.claim_import_parse_run_for_parsing_v1(uuid, uuid, uuid)`, the worker-pickup specialization of `upload_verified -> parsing`. A transition into `failed_upload_not_ready`, `failed_unsafe_file`, `failed_parser_error`, or `cancelled` is permitted only when the exact-scope run has zero child rows; `staged -> superseded` retains its children. Every successful state mutation increments `version` exactly once; a stale expected version changes no row. `started_at` is set once when entering `parsing`. `completed_at` is set once when first entering `staged` or a failure/cancel state, and `staged -> superseded` retains the prior completion time. Generic transitions never alter counts.

A migration-owned `public.finalize_import_parse_run_v1(uuid, uuid, uuid, uuid, bigint, integer)` PL/pgSQL function is the SQLC finalization boundary. Parameters are tenant, store, outlet, parse run, expected version, and physical row total. All three mutation functions are `VOLATILE SECURITY DEFINER SET search_path = pg_catalog, pg_temp`, are owned by the migrator, schema-qualify every `public` object, and return the same explicit parse-run row contract below; claim returns zero or one row using the same contract:

```text
tenant_id uuid, store_id uuid, outlet_id uuid, result_parse_run_id uuid,
upload_id uuid, upload_sha256 text, parser_version text, state text,
source_format text, row_count_total integer, row_count_staged integer,
row_count_error integer, started_by_actor_id text, started_at timestamptz,
completed_at timestamptz, version bigint, created_at timestamptz,
updated_at timestamptz
```

Inside the function, a standalone `SELECT ... FOR UPDATE` statement first locks the exact-scope parent and requires `state='parsing'` plus the expected version. Only after that statement returns does a second standalone statement count exact-scope children. A third statement validates the supplied total, performs the state/version CAS update, and `RETURN QUERY` emits the explicit contract. PL/pgSQL's separate volatile statements are required so the child-count statement takes its READ COMMITTED snapshot after lock acquisition; a same-statement CTE, including `MATERIALIZED`, is forbidden because its snapshot may be fixed before waiting for the parent lock.

Before touching data, every mutation function must require `NULLIF(current_setting('app.tenant_id', true), '')::uuid` to equal its tenant parameter and `pg_has_role(session_user, 'zapna_core_runtime', 'MEMBER')`; missing, malformed, or mismatched tenant context and missing runtime membership raise SQLSTATE `42501`. The migration revokes `UPDATE` on `public.stock_import_parse_run` from `PUBLIC` and `zapna_core_runtime`, revokes `EXECUTE` on all three exact signatures from `PUBLIC`, and grants only those signatures to `zapna_core_runtime`. SQLC mutation queries may call only these fixed functions and may not issue direct parse-run `UPDATE`.

A `BEFORE INSERT` parse-run trigger must accept only `state='created'`, all three counts equal to zero, `version=1`, and `started_at IS NULL AND completed_at IS NULL`; every other insert raises SQLSTATE `55000`, including owner/migrator inserts. The staged-row insert trigger locks the same exact-scope parent `FOR SHARE` and accepts only `state='parsing'`. The parse-run transition trigger enforces the exact edge, zero-child failure/cancel, real derived counts, timestamp expressions, and `version = OLD.version + 1` rules for every update, including owner/migrator direct-update adversarial tests. Consequently an insert that locks first is visible to the post-lock count after it commits; a finalizer that locks first causes the later insert to fail after finalization commits.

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

- [ ] In disposable PostgreSQL 16.8, externally create `zapna_core_runtime NOLOGIN` plus distinct non-superuser, `NOBYPASSRLS` migrator/runtime logins; grant the runtime login only membership in `zapna_core_runtime`. Require `ZAPNA_TEST_MIGRATOR_DATABASE_URL` and `ZAPNA_TEST_DATABASE_URL`; migrations run only as migrator and runtime assertions only as runtime.
- [ ] Add real-Postgres tests covering every allowed and forbidden edge, generic rejection of `staged`, failure/cancel denial when any exact-scope child exists, stale versions, single-assignment timestamps, positive mixed counts `total=3, staged=1, error=1`, owner-trigger adversarial count/version/timestamp updates, and both hostile schedules.
- [ ] Add RED tests proving runtime direct `UPDATE` fails SQLSTATE `42501`, each fixed function succeeds with exact runtime membership/context, missing/mismatched context and wrong membership fail `42501`, and invalid initial inserts fail `55000` for state/count/version/start/completion drift.
- [ ] Use two distinct pgx backend PIDs and bounded channels. Set `statement_timeout`, give every channel receive and goroutine join an explicit deadline, rollback both transactions immediately on every failure path, and record both PIDs and lock-wait evidence. Schedule A holds the insert transaction after `FOR SHARE`, starts finalization, commits insert, then requires finalization to include the row; schedule B holds finalization after `FOR UPDATE`, starts insert, commits finalization, then requires insert SQLSTATE `55000` and unchanged counts.
- [ ] Run the integration test before implementation and record non-zero exit plus the violated invariant.

```powershell
$env:ZAPNA_TEST_MIGRATOR_DATABASE_URL='postgres://zapna_test_migrator:zapna_test_migrator@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test_runtime:zapna_test_runtime@127.0.0.1:5432/zapna_test?sslmode=disable'
Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportParser(StateGraph|RuntimeMutations|InsertInvariants|FinalizeCounts|HostileOrdering)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -eq 0) { throw 'RED test unexpectedly passed' }
```

### Task 2: Install the definer-only mutation and insert boundary

- [ ] Add a role precondition before V2-033 object creation that requires the externally provisioned `zapna_core_runtime`; never create/alter/grant role membership in the migration. Add the parse-run `BEFORE INSERT` invariant trigger and retain the exact-scope staged-row parent `FOR SHARE` trigger.
- [ ] Add the exact fixed `transition_import_parse_run_v1`, `claim_import_parse_run_for_parsing_v1`, and `finalize_import_parse_run_v1` signatures with `VOLATILE SECURITY DEFINER`, safe search path, migrator ownership, schema qualification, context/membership authorization, explicit return order, and state/CAS semantics. Finalization retains the three separate lock/count/update statements above.
- [ ] Revoke direct parse-run `UPDATE` from `PUBLIC` and runtime; revoke default `PUBLIC EXECUTE` and grant only the exact three function signatures to runtime. Convert all three SQLC mutation operations to explicit projections from those functions with no direct `UPDATE`.
- [ ] Extend the parse-run transition trigger to reject every illegal edge and enforce zero-child failure/cancel, immutable counts outside finalization, exact derived counts during finalization, single-assignment timestamps, one-step version increments, and real changed-`updated_at` expressions.
- [ ] Keep the migration expand-only, keep the ordinary immutable staged-row trigger, and prohibit any same-statement finalization CTE.

```sql
CREATE FUNCTION public.finalize_import_parse_run_v1(
  p_tenant_id uuid, p_store_id uuid, p_outlet_id uuid, p_parse_run_id uuid,
  p_expected_version bigint, p_row_count_total integer
) RETURNS TABLE (
  tenant_id uuid, store_id uuid, outlet_id uuid, result_parse_run_id uuid,
  upload_id uuid, upload_sha256 text, parser_version text, state text,
  source_format text, row_count_total integer, row_count_staged integer,
  row_count_error integer, started_by_actor_id text, started_at timestamptz,
  completed_at timestamptz, version bigint, created_at timestamptz, updated_at timestamptz
)
LANGUAGE plpgsql VOLATILE SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
AS $function$
DECLARE
  v_locked_parse_run_id uuid;
  v_actual_total integer;
  v_staged_count integer;
  v_error_count integer;
BEGIN
  SELECT run.parse_run_id
  INTO v_locked_parse_run_id
  FROM public.stock_import_parse_run AS run
  WHERE run.tenant_id = p_tenant_id AND run.store_id = p_store_id
    AND run.outlet_id = p_outlet_id AND run.parse_run_id = p_parse_run_id
    AND run.state = 'parsing' AND run.version = p_expected_version
  FOR UPDATE;
  IF NOT FOUND THEN RETURN; END IF;

  SELECT count(*)::integer,
    count(*) FILTER (WHERE row.row_state = 'staged')::integer,
    count(*) FILTER (WHERE row.row_state = 'parser_error')::integer
  INTO v_actual_total, v_staged_count, v_error_count
  FROM public.stock_import_staged_row AS row
  WHERE row.tenant_id = p_tenant_id AND row.store_id = p_store_id
    AND row.outlet_id = p_outlet_id AND row.parse_run_id = p_parse_run_id;
  IF p_row_count_total <> v_actual_total THEN RETURN; END IF;

  RETURN QUERY
  UPDATE public.stock_import_parse_run AS run
  SET state = 'staged', row_count_total = p_row_count_total,
    row_count_staged = v_staged_count, row_count_error = v_error_count,
    completed_at = now(), version = run.version + 1, updated_at = now()
  WHERE run.tenant_id = p_tenant_id AND run.store_id = p_store_id
    AND run.outlet_id = p_outlet_id AND run.parse_run_id = v_locked_parse_run_id
    AND run.state = 'parsing' AND run.version = p_expected_version
  RETURNING run.tenant_id, run.store_id, run.outlet_id, run.parse_run_id,
    run.upload_id, run.upload_sha256, run.parser_version, run.state,
    run.source_format, run.row_count_total, run.row_count_staged,
    run.row_count_error, run.started_by_actor_id, run.started_at,
    run.completed_at, run.version, run.created_at, run.updated_at;
END
$function$;
```

### Task 3: Replace text-cast pagination with UUID keysets

- [ ] In safe and raw row pages compare `(source_sheet_name, source_row_number, staged_row_id)` against `(@after_source_sheet_name, @after_source_row_number, @after_staged_row_id::uuid)` and order by the same tuple.
- [ ] Prohibit `OFFSET`, `staged_row_id::text`, and `CAST(staged_row_id AS text)` in safe/raw/sample/handoff queries.
- [ ] Add multi-page integration fixtures with duplicate sheet/row positions and UUIDs whose lexical ordering would expose text-cast or missing-tiebreaker drift; assert no duplicate, omission, or reorder across safe and raw pages.

### Task 4: Make DB gates semantic and mutation-complete

> **Historical result:** The implementation satisfied the then-enumerated mutations, but two Plan 01B reviews proved that local normalization/body slicing did not establish mutation completeness. Do not add another V2-033-local regex patch here. Plans 01E-01F supersede this task's verifier mechanism and acceptance claim.

- [ ] Replace name/presence-only checks with named-query body checks for transition, claim, finalize, insert, safe page, raw page, sample, handoff refs, and handoff counts.
- [ ] Parse and compare the exact graph with no missing or extra edge, every tenant/store/outlet/run scope predicate, zero-child polarity, real count/version/timestamp expressions, initial-insert invariants, exact index table/key/direction/predicate definitions, all three function signatures/arguments/return columns/ACL/security/search path/qualification, finalizer statement ordering/CAS, SQLC-only function calls, UUID keysets/no `OFFSET`, complete raw status/expiry/case/guard/scope authorization, and staged-only downstream joins/counts without escape clauses.
- [ ] Add one source-changing mutation per assertion and require its intended `DRIFT-DB-V2-033-*` code. The matrix includes graph extra/missing edges, scope-column removal, zero-child polarity, count/version/timestamp expression weakening, every initial-insert field, wrong/missing/reordered index keys/directions/predicate, wrong function signature/argument/return order, `SECURITY INVOKER`, `STABLE`, unsafe search path, unqualified `public` object, wrong/missing owner/ACL/member check, missing parent lock, count before lock, one-CTE lock/count, missing CAS, SQLC direct-update bypass, raw status/expiry/case/guard/scope weakening, downstream `OR true`, UUID-to-text cast, and `OFFSET`.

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
- [ ] Capture live `pg_roles`, `pg_class`, `pg_proc` (`prosecdef`, `proconfig`, owner), `has_table_privilege`, and exact-signature `has_function_privilege` evidence plus reviewed head SHA and bounded PostgreSQL test logs.

## Verification

```powershell
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-033"
corepack pnpm db:migration:check --report json --spec V2-033
Push-Location services/core; go test ./internal/db -run "TestV2033|TestRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_MIGRATOR_DATABASE_URL='postgres://zapna_test_migrator:zapna_test_migrator@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test_runtime:zapna_test_runtime@127.0.0.1:5432/zapna_test?sslmode=disable'
Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportParser(RLS|StateGraph|RuntimeMutations|InsertInvariants|FinalizeCounts|HostileOrdering)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0 generate; $diagnostic=$LASTEXITCODE; Pop-Location; if ($diagnostic -eq 0) { Write-Output 'full SQLC config clean' } else { Write-Output 'record inherited diagnostics and confirm none reference V2-033' }
```

## Acceptance Criteria

- [ ] Every staged-row insert and finalization is serialized on the exact-scope parent, and both hostile schedules pass against real Postgres.
- [ ] Runtime can mutate parse runs only through the three exact `VOLATILE SECURITY DEFINER` functions; direct `UPDATE` is denied, authorization is context/member-bound, finalizer child count occurs in a separate statement after the parent lock, and generic transitions cannot enter `staged`.
- [ ] Parse-run inserts enforce the exact created/zero-count/version-one/null-timestamp initial state for runtime and owner identities.
- [ ] Failure/cancel transitions require zero children, and the transition trigger enforces every count, timestamp, edge, and version invariant.
- [ ] Historical only: every then-named index and SQLC operation was locally gated and every then-enumerated mutation proved it changed source. Plans 01E-01F must establish the complete token/unit invariant before this slice can advance.
- [ ] Safe/raw pagination uses typed UUID keysets without text casts or `OFFSET` and passes multi-page tests.
- [ ] Plan 11 retains worker transaction/River retry/tenant reload ownership; no worker or API behavior is added here.
- [ ] Live catalog evidence proves migrator ownership, exact function ACLs/config/security, runtime membership, and non-superuser/non-BYPASSRLS identities; production remains externally blocked on V2-004 runtime-role provisioning evidence.
