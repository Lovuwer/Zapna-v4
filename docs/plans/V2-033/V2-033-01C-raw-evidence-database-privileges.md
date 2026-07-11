# V2-033 Raw Evidence Database Privileges Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Enforce raw-evidence and retention boundaries with live PostgreSQL object privileges and fixed security-definer functions while preserving V2-004 and V2-026 ownership.

**Architecture:** Amend the original V2-033 migration; do not add a second migration. Plan 01A already requires the V2-004-provisioned runtime group, separate migrator/runtime identities, definer-only parse-run mutations, and parse-run ACLs. Plan 01C extends the precondition with the V2-004-provisioned raw-executor and maintenance groups, adds column-scoped raw-evidence access, one fixed raw-reader function, and one fixed maintainer function without weakening the accepted Plan 01A boundary.

**Tech Stack:** PostgreSQL 16.8 roles/ACLs, PL/pgSQL `SECURITY DEFINER`, goose v3, sqlc v1.29.0, pgx v5, Go 1.26.4, Node DB gate.

---

## Foundation Ownership And Production Block

- V2-004 owns external cluster-role provisioning. Plan 01A requires `zapna_core_runtime`; Plan 01C extends the same migration precondition to `zapna_import_parser_raw_executor` and `zapna_import_parser_maintenance`. The migration never executes `CREATE ROLE`, `ALTER ROLE`, `GRANT role TO role`, or a production bootstrap for any of them.
- V2-033 owns only privileges on its database objects. V2-026 retains ownership of actor context, capability `import.parser.raw_values.read`, `case_id`, capability status/expiry, and audit semantics.
- Production readiness remains `external_evidence` blocked until deployment evidence proves V2-004 provisions all three roles before the V2-033 migrator runs. Do not modify V2-026 evidence compose or represent a test-role bootstrap as production provisioning.
- Raw support-case mode remains unavailable until a later accepted V2-026-backed Plan 13 path defines case-bound authorization and audit. This plan permits only `case_id IS NULL`; callers cannot supply a capability name or choose a support mode.

## Disposable Identity Model

The three application roles are privilege groups, not login identities:

```text
zapna_core_runtime                       NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEROLE NOREPLICATION
zapna_import_parser_raw_executor         NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEROLE NOREPLICATION
zapna_import_parser_maintenance          NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEROLE NOREPLICATION
```

A disposable-cluster admin bootstrap, outside the migration, creates those groups plus four distinct test logins: `zapna_test_migrator`, `zapna_test_runtime`, `zapna_test_raw_executor`, and `zapna_test_maintenance`. It grants only `zapna_core_runtime` to the runtime login, only `zapna_import_parser_raw_executor` to the raw-executor login, and only `zapna_import_parser_maintenance` to the maintenance login. The migrator login is not a member of an application group and is the sole identity that applies/owns the migration. All four logins are `NOSUPERUSER NOBYPASSRLS NOCREATEROLE NOREPLICATION`; the three application groups remain `NOLOGIN`. This bootstrap is disposable test infrastructure and is not V2-004 production provisioning evidence.

Integration tests must require these exact environment variables and must not substitute one DSN for another:

```text
ZAPNA_TEST_MIGRATOR_DATABASE_URL
ZAPNA_TEST_DATABASE_URL
ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL
ZAPNA_TEST_MAINTENANCE_DATABASE_URL
```

`ZAPNA_TEST_DATABASE_URL` is always the runtime login. Migration setup uses only `ZAPNA_TEST_MIGRATOR_DATABASE_URL`; raw and maintenance assertions use only their named executor DSNs.

## Files

- Modify: `services/core/migrations/202607110033_v2_033_import_parser.sql`
- Modify: `services/core/internal/db/queries/v2_033_import_parser.sql`
- Regenerate: `services/core/internal/db/queries_v2_033.go`
- Modify: `services/core/internal/db/v2_033_import_parser_queries_test.go`
- Modify: `services/core/internal/db/rls_integration_test.go`
- Modify: `scripts/repo/db-gate.ts`
- Modify: `scripts/repo/db-gate.test.mjs`
- Evidence: `docs/release/production-readiness/v2-033/reviews/01c-raw-privileges/verification-commands.json`
- Evidence: `docs/release/production-readiness/v2-033/reviews/01c-raw-privileges/live-acl-report.json`

## Required Role And Grant Matrix

| Identity | Required access | Explicitly absent |
| --- | --- | --- |
| migrator/current migration owner | distinct login; owns V2-033 tables/functions and applies DDL | membership in runtime/raw/maintenance groups; runtime assertion use |
| `zapna_core_runtime` | Plan 01A's exact transition/claim/finalize function execute; parse-run safe `SELECT`/`INSERT` without direct `UPDATE`; guard access; column-level staged-row `SELECT` excluding `raw_values_json`; column-level `INSERT` including raw input | direct parse-run `UPDATE`, raw column `SELECT`, table-wide staged-row `SELECT`, staged-row `DELETE`, raw/maintenance function execute, role membership/admin option |
| `zapna_import_parser_raw_executor` | `EXECUTE` only on the exact raw-reader signature | direct table/sequence/raw-column access, maintenance execute, role membership/admin option |
| `zapna_import_parser_maintenance` | `EXECUTE` only on the exact cleanup signature | direct table/raw-column/`DELETE` access, raw-reader execute, role membership/admin option |
| `PUBLIC` | none on V2-033 tables/functions | all table privileges and function execute |

The insert query must still insert `raw_values_json`, but `RETURNING` must omit it. Revoke table-wide privileges before applying the exact grants so inherited/default ACLs cannot widen access.

## Fixed Raw Reader Contract

Create `public.list_import_parser_raw_values_v1(uuid, uuid, uuid, uuid, uuid, text, text, integer, uuid, integer)` with parameters in this order: tenant, store, outlet, parse run, actor, request ID, after sheet, after row, after staged-row UUID, limit. It returns explicit row columns including `raw_values_json`, never accepts a capability/case/guard parameter, and satisfies all of these rules:

```sql
SECURITY DEFINER
SET search_path = pg_catalog, pg_temp
```

- Validate `current_setting('app.tenant_id', true)`, `app.actor_id`, and `app.request_id` exactly match the tenant, actor, and request-ID parameters; reject missing or malformed settings.
- Hardcode `capability.capability = 'import.parser.raw_values.read'`, `case_id IS NULL`, `status='active'`, and unexpired capability.
- Require exact-scope `import.parser.safe_raw_values.enabled=true` and an exact-scope parent run in `state='staged'`.
- Enforce `limit BETWEEN 1 AND 100`; use `(source_sheet_name, source_row_number, staged_row_id)` UUID keyset ordering without text casts or `OFFSET`.
- Schema-qualify every referenced `public` object while the search path remains `pg_catalog, pg_temp`. Revoke execute from `PUBLIC`; grant only the exact signature to `zapna_import_parser_raw_executor`.
- Set owner to the migrator role/current migration owner, verify it is not owned by an executor role, and return no secret/object key beyond the explicit staged-row evidence contract.

`ListImportStagedRowsElevatedRaw` must become a SQLC `SELECT` from this fixed function, pass only established context fields plus cursor/limit, and expose no user-selectable capability. Plan 01A's semantic gate must be updated to require this function call and forbid direct raw-table access.

## Fixed Maintenance Contract

Create `public.cleanup_import_parser_staged_rows_v1(uuid, uuid, uuid, uuid, text)` with tenant, store, outlet, parse run, and action. It returns only `parse_run_id` and `deleted_row_count`. Its exact rules are:

- `SECURITY DEFINER SET search_path = pg_catalog, pg_temp`, every referenced `public` object schema-qualified, migrator ownership, `PUBLIC` execute revoked, execute granted only to `zapna_import_parser_maintenance`.
- Require `pg_has_role(session_user, 'zapna_import_parser_maintenance', 'MEMBER')` and internally set transaction-local marker `app.import_parser_maintenance_marker=v2_033_cleanup_v1`.
- Accept actions exactly `retention_cleanup` and `test_fixture_cleanup`.
- Lock the exact tenant/store/outlet/run parent and allow only `failed_upload_not_ready`, `failed_unsafe_file`, `failed_parser_error`, `cancelled`, or `superseded`. A `staged`, `created`, `upload_verified`, or `parsing` run is never directly cleaned.
- The ordinary immutable trigger remains installed. It permits `DELETE` only when both the exact transaction-local marker is present and `pg_has_role(session_user, 'zapna_import_parser_maintenance', 'MEMBER')` is true; it always rejects `UPDATE`.
- Return only safe counts/IDs. Do not return deleted rows, raw JSON, source headers, hashes, normalized values, or parser errors.

## Tasks

### Task 1: RED privilege and precondition tests

- [ ] Through a disposable-cluster admin bootstrap create the three exact `NOLOGIN` groups and four distinct test logins described above. Grant each application login only its one group; give every login/group `NOSUPERUSER NOBYPASSRLS NOCREATEROLE NOREPLICATION`; never make migrator a group member.
- [ ] Require all four exact DSN environment variables. Apply the migration only through `ZAPNA_TEST_MIGRATOR_DATABASE_URL`, then open separate pgx pools for runtime, raw executor, and maintenance and bind every assertion to the matching pool.
- [ ] Prove migration fails with a named missing-role precondition before any V2-033 object is created. Provision the three V2-004-owned roles in the test harness, rerun migration as migrator, and verify separate ownership.
- [ ] Add RED tests for runtime direct `SELECT raw_values_json`, `SELECT *`, `COPY (SELECT raw_values_json ...)`, `INSERT ... RETURNING raw_values_json`, direct `DELETE`, `SET ROLE`/membership escalation, raw executor direct table access, maintainer direct delete/raw access, arbitrary action, active-run cleanup, marker spoof, and cross-scope function calls.
- [ ] Add positive tests for runtime safe reads/raw inserts without raw return, raw executor fixed staged-only pages, and maintainer terminal exact-scope cleanup with a safe result.

### Task 2: Extend migration role preconditions and exact ACLs

- [ ] Preserve Plan 01A's early `zapna_core_runtime` precondition and extend it to resolve the raw-executor and maintenance groups with `to_regrole`/`pg_roles`, raising a role-specific exception before V2-033 object creation when either is absent. Do not create or alter roles.
- [ ] After object creation revoke `ALL` from `PUBLIC` and the three application roles, then apply the grant matrix above using explicit column lists. Include `raw_values_json` in runtime `INSERT` columns and exclude it from runtime `SELECT` columns.
- [ ] Preserve Plan 01A's migrator-owned `SECURITY DEFINER` transition/claim/finalize functions, runtime-only exact execute grants, direct parse-run `UPDATE` denial, safe search path, and tenant/member authorization; Plan 01C must not replace or widen them.
- [ ] Ensure `InsertImportStagedRow RETURNING` omits `raw_values_json`; regenerate SQLC because the result type must no longer carry raw input back to runtime.

### Task 3: Add fixed security-definer functions

- [ ] Implement the raw-reader function exactly as specified, including context parsing, hardcoded capability, `case_id IS NULL`, active/unexpired check, guard, staged parent, bounded UUID keyset, fixed search path, owner, and execute ACL.
- [ ] Implement the maintenance function and marker-aware immutable trigger exactly as specified. The function must set the marker itself after validating action/role and before the exact-scope delete.
- [ ] Make the SQLC elevated raw query call the raw-reader function. Do not add a SQLC cleanup query to the ordinary runtime query set; maintenance invokes the fixed signature through its separate connection/identity.

### Task 4: Gate live ACLs, owners, and function security

- [ ] Extend `db:migration:check --spec V2-033` static checks without weakening Plan 01A. Reject role creation, missing raw/maintenance role preconditions, a named application group without `NOLOGIN`, table-wide runtime select, raw select grants, raw/delete grants, public function execute, unsafe search paths, unqualified `public` objects, wrong owner targets, mutable capability parameters, missing staged/case/guard/context checks, weak cleanup states/actions/marker/role checks, and raw-returning insert SQL.
- [ ] Add live catalog checks using `pg_roles`, `pg_class`, `pg_proc`, `pg_namespace`, `information_schema.role_column_grants`, `aclexplode`, `has_table_privilege`, `has_column_privilege`, and `has_function_privilege`. The report must identify actual owner, `prosecdef`, `proconfig`, exact signature ACLs, and each allowed/denied matrix cell.
- [ ] Add mutation tests for every static/live contract. Every mutation asserts source changed before expecting the named gate failure.

```js
assert.notEqual(mutatedSource, source, "mutation must change source");
assert.equal(report.status, "fail");
assert.ok(report.checks.some(({ code, status }) => code === expectedCode && status === "fail"));
```

### Task 5: Regenerate, verify, and preserve external block

- [ ] Regenerate the query Go file through the Plan 01 isolated SQLC v1.29.0 workflow, compare hashes, and delete temporary files. Do not hand-edit generated Go.
- [ ] Run all checks with separate identities, record exact commands/exits and the live ACL report, and confirm no disposable role/container remains.
- [ ] Record production readiness as `external_evidence` blocked until V2-004 deployment proof exists. Do not add a V2-033 production role bootstrap or change V2-026 evidence infrastructure.

## Verification

```powershell
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-033"
corepack pnpm db:migration:check --report json --spec V2-033
Push-Location services/core; go test ./internal/db -run "TestV2033|TestRLS" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_TEST_MIGRATOR_DATABASE_URL='postgres://zapna_test_migrator:zapna_test_migrator@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test_runtime:zapna_test_runtime@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL='postgres://zapna_test_raw_executor:zapna_test_raw_executor@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_MAINTENANCE_DATABASE_URL='postgres://zapna_test_maintenance:zapna_test_maintenance@127.0.0.1:5432/zapna_test?sslmode=disable'
Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportParser(RLS|Privileges|RawExecutor|Maintenance)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
git diff --check
```

## Acceptance Criteria

- [ ] The combined migration requires but never creates the three V2-004-owned database roles; Plan 01A's runtime precondition and mutation ACL remain intact while Plan 01C adds and tests the raw/maintenance missing-role behavior before object creation.
- [ ] The three privilege groups are `NOLOGIN`; disposable tests use four distinct login DSNs, migration runs only as migrator, and each runtime/raw/maintenance assertion uses its own identity.
- [ ] Runtime cannot directly read/return/copy raw evidence or delete staged rows; raw executor and maintainer have only their exact function execute grants.
- [ ] Raw reads use fixed tenant/actor/request context, hardcoded capability, `case_id IS NULL`, active/unexpired capability, enabled guard, staged parent, bounded UUID pagination, `search_path=pg_catalog,pg_temp`, and schema-qualified `public` objects.
- [ ] Cleanup requires the exact role plus marker, action, terminal state, and scope; ordinary immutability remains effective and safe results expose no raw evidence.
- [ ] Live ACL/owner/function-security evidence passes, while production readiness remains externally blocked on V2-004 deployment role provisioning.
