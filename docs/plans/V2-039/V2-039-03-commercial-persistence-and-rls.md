# V2-039 Plan 03: Commercial Persistence and Forced RLS

> **For agentic workers:** REQUIRED SUB-SKILL: use `executing-plans` or
> `subagent-driven-development`, `using-git-worktrees`,
> `ponytail:ponytail` at `full`, `codebase-design`, `domain-modeling`,
> `golang-database`, `golang-security`, `golang-testing`,
> `zapna-paise-discipline`, `zapna-with-tenant`, and
> `verification-before-completion`.

**Goal:** Add the sole V2-039 immutable revision table and prove its owner,
ACL, forced-RLS, constraint, and isolation behavior through the merged V2-004
migration authority.

**Architecture:** One expand-only Goose migration creates one owner-owned
table. A minimal test-only extension of the existing
`testsupport/integrationdb` allocator applies the repository head through
`databasemigrate.Up`; it does not create another role model, runner, or
credential seam.

**Tech Stack:** PostgreSQL 16.8, Goose v3, pgx v5, V2-004
`databasemigrate`, Go 1.26.4.

---

## Preconditions and reservation

Do not start until Plans 01–02 are merged and review-clean. Confirm the current
base contains:

- accepted V2-004 amendment hash
  `76813de345a787e6637aa928b41aecd1d5efb933ed5e09c38b2dbf564dacee70`;
- authority contract `4ba7ab7c65322eaa1195d7ff984de044145df5ef`;
- reviewed candidate
  `4849ad2d54fb1094d0088172fddad3ee500e560f`; and
- merge `09cd8fb0b5edb095210bbb298fc48009676556cb`.

Before editing and immediately before merge:

```powershell
git log --all --name-only --pretty=format: -- services/core/migrations |
  rg '202607230039|v2_039_commercial_configuration'
git worktree list --porcelain
```

For every registered worktree, inspect its `services/core/migrations` for the
same identifier/name. Audit authoritative persistent/shared/CI/staging/
deployable Goose state. The expected result is no collision and no applied
V2-039 bytes. Any hit or unverifiable applied state blocks the slice; never
rewrite an applied migration.

## Owned files

Create:

- `services/core/migrations/202607230039_v2_039_commercial_configuration.sql`
- `services/core/internal/commercialconfig/migration_contract_test.go`
- `services/core/internal/commercialconfig/schema_integration_test.go`

Modify only for the test seam:

- `services/core/internal/testsupport/integrationdb/postgres.go`
- `services/core/internal/testsupport/integrationdb/postgres_test.go`

Reserve those two shared test-support files for this slice; stop on concurrent
overlap. Do not modify `internal/databasemigrate`, its commands/scripts,
authority roles, OpenAPI, SQLC, runtime wiring, V2-068, or any other migration.

## Minimal authority-fixture extension

Keep `OpenMigrated` behavior byte-for-byte equivalent for existing callers.
Extract its body to one private helper taking an apply mode:

```go
type migrationApplyMode uint8

const (
	applyAcceptedBaseline migrationApplyMode = iota
	applyRepositoryHead
)
```

The existing `OpenMigrated` calls the helper with `applyAcceptedBaseline` and
still invokes `databasemigrate.UpToForFixture(..., baselineVersion)`.

Add:

```go
func OpenMigratedHead(
	ctx context.Context,
	migrationDir string,
	schemaPrefix string,
) (*pgxpool.Pool, func(context.Context) error, error)
```

It calls the same private allocator/cutover code with `applyRepositoryHead`,
which invokes only:

```go
databasemigrate.Up(ctx, migratorURL, migrationDir)
```

Both modes return only the existing `NOBYPASSRLS` application/runtime pool and
cleanup function. Do not return or log admin/migrator URLs or passwords. Add
tests proving:

- existing `OpenMigrated` stops at `baselineVersion`;
- `OpenMigratedHead` reaches the repository’s exact current Goose head;
- returned `session_user/current_user` are the non-owner, non-superuser,
  `NOBYPASSRLS` application login;
- cleanup drops only the cryptographically unique fixture database/role; and
- missing `ZAPNA_AUTHORITY_TEST_CLUSTER_URL` fails closed.

No private V2-039 allocator or direct Goose call is allowed.

## Exact migration

The Up section creates:

```sql
CREATE TABLE commerce_configuration_revision (
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  version bigint NOT NULL,
  minimum_order_subtotal_paise bigint NOT NULL,
  delivery_fee_paise bigint NOT NULL,
  free_delivery_subtotal_threshold_paise bigint NOT NULL,
  created_by_actor_id text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  CONSTRAINT commerce_configuration_revision_pkey
    PRIMARY KEY (tenant_id, store_id, outlet_id, version),
  CONSTRAINT commerce_configuration_revision_outlet_fk
    FOREIGN KEY (tenant_id, store_id, outlet_id)
    REFERENCES outlet (tenant_id, store_id, outlet_id),
  CONSTRAINT commerce_configuration_revision_version_positive
    CHECK (version > 0),
  CONSTRAINT commerce_configuration_revision_minimum_positive
    CHECK (minimum_order_subtotal_paise > 0),
  CONSTRAINT commerce_configuration_revision_delivery_fee_nonnegative
    CHECK (delivery_fee_paise >= 0),
  CONSTRAINT commerce_configuration_revision_threshold_valid
    CHECK (
      free_delivery_subtotal_threshold_paise
        >= minimum_order_subtotal_paise
    ),
  CONSTRAINT commerce_configuration_revision_actor_valid
    CHECK (
      btrim(created_by_actor_id) <> ''
      AND octet_length(created_by_actor_id) <= 256
    )
);
```

The primary key already supports an exact-scope backward scan by `version`; do
not add a redundant current-read index. There is no `effective_at`, schedule,
current pointer, JSON payload, generic key/value column, currency, seed,
default, soft delete, update path, or V2-068 column.

## Immutability, owner, ACL, and RLS

The migration:

1. enables and forces RLS;
2. creates one `FOR ALL` tenant policy with the exact canonical expression in
   both `USING` and `WITH CHECK`:

   ```sql
   tenant_id =
     NULLIF(current_setting('app.tenant_id', true), '')::uuid
   ```

3. revokes all table privileges from `PUBLIC`;
4. grants `zapna_core_runtime` exactly `SELECT, INSERT`;
5. explicitly revokes `UPDATE, DELETE, TRUNCATE, REFERENCES, TRIGGER`;
6. creates one V2-039-named `BEFORE UPDATE OR DELETE` trigger function that
   raises SQLSTATE `23514` and a constant bounded message;
7. revokes all function privileges from `PUBLIC` and runtime; and
8. relies on the accepted owner’s existing exact `REFERENCES` privilege on
   `outlet`; it adds no blanket/default privilege.

The owner-switching runner must leave the table and trigger function owned by
`zapna_core_owner`, with no permanent migrator privileges or default-ACL
change. The application login reaches the table only through inherited
`zapna_core_runtime`.

The Down section performs no drop or delete. It raises SQLSTATE `55000` with
the constant message:

```text
V2-039 commercial revisions require a reviewed forward repair
```

## RED/GREEN tasks

1. Add `TestV2039MigrationContract` before the migration. Require the exact
   table/columns/constraints, no `effective_at`, forced RLS, canonical policy,
   exact grants/revokes, immutable trigger, and refusing Down. Record the
   missing-file failure.
2. Add the migration one invariant at a time until the contract test passes.
3. Add the `OpenMigratedHead` tests before the helper and record the missing
   symbol failure. Refactor only the existing allocator/apply choice; require
   both baseline and head modes to pass.
4. Add `TestV2039SchemaIntegration/owner_acl_and_rls`. Apply the full current
   head through `OpenMigratedHead`; query catalogs through the returned runtime
   pool and prove non-owner/NOBYPASS identity, owner, forced RLS, policy,
   runtime privileges, and absent public/migrator privileges.
5. Seed canonical parent tenant/store/outlet rows through `db.WithTenant`.
   Insert one valid revision through the runtime pool and prove exact scoped
   readback.
6. Insert minimum zero, negative fee, threshold below minimum, empty actor, and
   overlong actor. Require SQLSTATE `23514` for each.
7. With tenant A and B, prove missing context returns no rows, A cannot read or
   insert B, and mismatched tenant/store/outlet fails.
8. Prove duplicate version and missing/mismatched parent scope fail.
9. Attempt runtime `UPDATE`/`DELETE` and require permission denial. The contract
   and catalog checks must also prove the owner/migrator trigger defense exists;
   do not expose privileged credentials merely to invoke it.
10. Prove the Down SQL is non-destructive by contract and record the operational
    rollback: disable readers/activation, preserve rows, reserve a reviewed
    forward repair. Do not bypass the fixture to run Down.

## Focused verification and checkpoint

Through `zapna-cloud-worker`, with a dedicated PostgreSQL 16.8 authority-test
cluster and no shared DSN:

```sh
cd services/core && go test ./internal/commercialconfig -run '^TestV2039MigrationContract$' -count=1
cd services/core && ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/testsupport/integrationdb ./internal/commercialconfig -run '^(TestOpenMigrated.*|TestV2039SchemaIntegration/)' -count=1
cd services/core && go test ./internal/databasemigrate -run '^TestGooseEntrypointsUseMigrationAuthority$' -count=1
corepack pnpm db:migration:check --report json
cd services/core && go vet ./internal/testsupport/integrationdb ./internal/commercialconfig
```

The worker command must fail if the dedicated cluster variable is absent or a
selected integration test skips. Run `git diff --check` locally. Record exact
commands, exits, durations, test counts/skips, remote snapshot, and artifact
paths. Remove the test container/ephemeral environment in a finally path.

Commit only the five owned files:

```sh
git add services/core/migrations/202607230039_v2_039_commercial_configuration.sql
git add services/core/internal/commercialconfig/migration_contract_test.go
git add services/core/internal/commercialconfig/schema_integration_test.go
git add services/core/internal/testsupport/integrationdb/postgres.go
git add services/core/internal/testsupport/integrationdb/postgres_test.go
git commit -m "feat(v2-039): persist commercial revisions"
```

Do not merge until both Plan 04 reviewers approve.
