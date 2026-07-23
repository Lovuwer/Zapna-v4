# V2-012 Exact-Head PostgreSQL Fixture Repair Plan

> **Execution mode:** V2-012 owner only. Use `executing-plans`,
> `using-git-worktrees`, `ponytail:ponytail` at `full`,
> `test-driven-development`, `golang-database`, `golang-testing`,
> `golang-security`, `zapna-with-tenant`, `systematic-debugging`,
> `verification-before-completion`, and `requesting-code-review`. Run every
> test/diagnostic through `zapna-cloud-worker`.

**Goal:** Remove the two unconditional skips introduced by Plan 08, give
V2-012 a private exact-head migration fixture, and restore its five PostgreSQL
tests without changing payment behavior, schema, or production authority.

**Architecture:** Keep all fixture code private to the existing integration
test file. Stage an explicit baseline-plus-V2-012 manifest into a temporary
directory, allocate a cryptographically unique disposable database and two
distinct NOBYPASS logins through the existing authority-test cluster seam,
migrate that database's `public` schema to literal fixture head 39 as its
fixture owner, and connect the non-owner runtime with exact test privileges.
Dropping the database—not a schema—is the isolation boundary because reviewed
baseline migrations contain explicitly qualified `public.*` DDL. Reuse the
existing `integrationdb.DownOneAtExactHeadForFixture` rollback seam. Plan 11
owns the corresponding AST allowlist.

---

## Source Authority And Exact Files

Read:

- `docs/specs/V2-012-razorpay-full-integration.md`
- `docs/plans/V2-012/V2-012-00-plan-index.md`
- `docs/plans/V2-012/V2-012-01-payment-persistence-and-guards.md`
- V2-004 Plans 10–12
- the existing V2-071 private fixture only as a structural example.

Modify only:

- `services/core/internal/storepayments/store_postgres_test.go`
- `docs/plans/V2-012/V2-012-01-payment-persistence-and-guards.md`

The plan-file change records that V2-012 owns this private test fixture and
that it is not production migration authority. Do not edit
`202607200012_v2_012_store_payments.sql`, store production code, another test,
the V2-004 allocator/AST gate, shared Plan 08/spec/evidence, or any V2-068/V2-071
path.

## Task 1: Restore RED without unsafe full-head Goose

- [ ] Create the Plan 10 worktree from
  `56768a6d9f083856ebf7c8268f8af26c46a4cd1b`; verify exact HEAD/branch and
  clean status.
- [ ] Delete only:
  - `t.Skip(...)` at the start of
    `TestPostgresDownRefusesDurableEvidence`;
  - `t.Skip(...)` at the start of `storePaymentsTestPool`.
- [ ] Do not restore the old `goose.Down` over the repository migration
  directory and do not call `integrationdb.OpenMigrated`, which intentionally
  stops at the V2-004 foundation boundary.
- [ ] Run the required five-test command on the worker. Expected RED is a
  missing private V2-012 fixture or AST denial, never an absent database silently
  reported as a skip:

```powershell
& $worker run -RemoteCommand "cd '$remoteRepo' && set -a && . '$remoteEnv' && set +a && cd services/core && ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/storepayments -run '^(TestPostgresRLSAndConcurrentLogicalAttempt|TestPostgresConfigRotationStoreScopeAndAttemptCAS|TestPostgresReconciliationLeaseRecovery|TestPostgresFactOutcomeIdentityAndLeaseFencing|TestPostgresDownRefusesDurableEvidence)$'"
```

If `ZAPNA_REQUIRE_INTEGRATION_DB=1` and
`ZAPNA_AUTHORITY_TEST_CLUSTER_URL` is absent, fail the test. The two legacy
shared test DSNs are neither required nor permitted. PostgreSQL unavailability
blocks the slice.

## Task 2: Add the private manifest and exact-head opener

- [ ] Add private constants/helpers in the same test file:

```go
const v2012FixtureVersion = int64(39)

var v2012MigrationManifest = [...]string{
    // the exact 38 entries through:
    "202607190050_v2_050_phase1_product_namespaces.sql",
    "202607200012_v2_012_store_payments.sql",
}

func stageV2012MigrationFixture(t *testing.T) string
func openV2012ExactHeadFixture(t *testing.T) v2012ExactHeadFixture
```

- [ ] Copy the exact first 38 manifest names from the accepted V2-071 fixture,
  ending at `202607190050_v2_050_phase1_product_namespaces.sql`. Replace its
  final V2-071 entry with only
  `202607200012_v2_012_store_payments.sql`.
- [ ] Stage files into `t.TempDir()` with deterministic sequential names
  `00001_...` through `00039_v2_012_store_payments.sql`, reading bytes from
  `services/core/migrations`. Require exactly 39 entries and fail if any name
  contains `v2_068` or `v2_071`.
- [ ] Use only `ZAPNA_AUTHORITY_TEST_CLUSTER_URL` to reach the disposable
  PostgreSQL 16.8 authority-test cluster. Do not accept or mutate a
  caller-supplied/shared database through `ZAPNA_TEST_DATABASE_URL` or
  `ZAPNA_TEST_DATABASE_MIGRATION_URL`.
- [ ] Require and attest the three coordinator-provisioned fixed prerequisite
  NOLOGIN/NOBYPASS groups from Plan 10 before Goose. The fixture neither creates,
  changes, joins, nor drops those groups; container teardown owns them.
- [ ] Through a private test-only allocator in this file, generate a
  cryptographically unique database name, fixture-owner login/password, and
  runtime login/password. Both logins are `NOSUPERUSER NOBYPASSRLS NOCREATEDB
  NOCREATEROLE NOREPLICATION`; create the database owned by the fixture owner.
  The owner is the migration identity, the runtime is a distinct non-owner, and
  neither receives membership in any role.
- [ ] Run the entire staged manifest against that database's `public` schema as
  the fixture owner. Use only that database's `goose_db_version`; never point
  Goose at a pre-existing database or hide DDL behind `search_path`.
- [ ] Execute only `goose.UpTo(migratorDB, migrationDir, 39)`. The literal,
  caller, and path must match Plan 11's AST allowlist.
- [ ] Grant the runtime login only `USAGE` on `public`, `INSERT` on `public.store`,
  and `SELECT, INSERT, UPDATE` on
  `public.store_payment_provider_config`,
  `public.razorpay_payment_attempt`, and
  `public.store_payment_fact_outbox`. Do not grant `DELETE`, schema `CREATE`,
  ownership, role membership, BYPASSRLS, or default privileges unless a new
  failing focused test proves a strictly smaller exact need and the owner plan
  is re-reviewed.
- [ ] Assert before returning:
  - owner/migration and runtime session identities are distinct;
  - runtime is `NOSUPERUSER NOBYPASSRLS` and owns neither the database,
    `public`, nor any V2-012 table;
  - runtime has no direct or transitive memberships and
    `pg_has_role(runtime, owner, 'SET')`, plus the same probe for
    `zapna_core_owner`, `zapna_core_migrator`, every superuser, and every
    BYPASSRLS role, is false;
  - runtime has effective `USAGE` but not `CREATE` on `public`, and its
    effective relation privileges are exactly the grants listed above;
  - fixture Goose version is exactly 39;
  - all three V2-012 tables have RLS enabled and forced.
- [ ] Add a hostile isolated fixture case named
  `TestV2012ExactHeadFixtureRejectsRuntimeSetRoleReachability`: inject a
  `WITH SET TRUE` path from its runtime to its fixture owner and prove the
  opener's isolation validator fails before returning the pool.
- [ ] Cleanup closes the runtime pool and migrator DB, force-drops only the
  unique database, then drops only its two unique roles, even on test failure.
  Prove no object or role from the allocation remains.

The private fixture struct may hold only:

```go
type v2012ExactHeadFixture struct {
    runtime      *pgxpool.Pool
    migrator     *sql.DB
    migrationDir string
    databaseName string
    ownerRole    string
    runtimeRole  string
}
```

No exported helper or reusable product migration framework is allowed.

## Task 3: Restore all five behaviors

- [ ] Make `storePaymentsTestPool` return the private fixture's runtime pool;
  keep the four existing RLS/concurrency/CAS/lease/fencing test bodies
  unchanged.
- [ ] Restore `TestPostgresDownRefusesDurableEvidence` using its own exact-head
  fixture:
  1. seed durable payment evidence through existing test helpers;
  2. call
     `integrationdb.DownOneAtExactHeadForFixture(ctx, fixture.migrator,
     fixture.migrationDir, 39)`;
  3. require the existing `refusing destructive down migration` error;
  4. prove Goose remains at 39 and forced RLS remains enabled.
- [ ] Do not call raw `goose.Down*`, use a variable head, discover repository
  head, or include V2-068/V2-071 bytes.
- [ ] Add manifest/head assertions inside the shared fixture opener so every
  selected test proves the bounded fixture even though the required command
  names the original five tests plus the hostile membership test.

## Task 4: Record V2-012 ownership

- [ ] Add a bounded section to V2-012 Plan 01 that records:
  - `store_postgres_test.go` is V2-012-owned;
  - the private fixture includes baseline plus exact V2-012 head only;
  - it is test-only and confers no production migration or ACL authority;
  - Plan 11 owns the exact AST admission;
  - V2-068/V2-071 and future migrations are forbidden.
- [ ] Do not label the earlier blanket skip approved. Record it as superseded
  by this repair commit.

## Task 5: Verify, review, and commit

- [ ] Run the exact final command:

```powershell
& $worker run -RemoteCommand "cd '$remoteRepo' && set -a && . '$remoteEnv' && set +a && cd services/core && ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/storepayments -run '^(TestPostgresRLSAndConcurrentLogicalAttempt|TestPostgresConfigRotationStoreScopeAndAttemptCAS|TestPostgresReconciliationLeaseRecovery|TestPostgresFactOutcomeIdentityAndLeaseFencing|TestPostgresDownRefusesDurableEvidence|TestV2012ExactHeadFixtureRejectsRuntimeSetRoleReachability)$' -count=1"
```

Expected: six pass, zero fail, zero skip.

- [ ] After Plan 11 is available in the combined integration worktree, Plan 15
  runs the AST gate; this slice does not edit the gate.
- [ ] Run `gofmt` remotely on the one Go file and `git diff --check` locally.
- [ ] Request independent Luna `xhigh` read-only review of fixture isolation,
  NOBYPASS runtime, forced RLS, exact-head/down semantics, cleanup, and unchanged
  product behavior.
- [ ] Correct every valid P0–P2 with a failing focused regression and rerun the
  five-test selector.
- [ ] Commit only the two owned files:
  `test(v2-012): restore exact-head postgres coverage`.

## Acceptance Criteria

- [ ] All five named tests execute and pass without skips.
- [ ] Fixture head is literal 39, final migration is V2-012, and V2-068/V2-071
  cannot be discovered.
- [ ] The entire fixture is contained in one disposable database; cleanup
  removes that database and its two roles.
- [ ] Runtime is a NOBYPASS non-owner under forced RLS, has no path to assume a
  privileged role, and has only the exact effective privileges above.
- [ ] Payment behavior, migration bytes, production grants, and shared V2-004
  files are unchanged.
- [ ] Review returns `APPROVE_SLICE_SCOPE` and
  `BLOCK_NOT_PRODUCTION_READY`.
