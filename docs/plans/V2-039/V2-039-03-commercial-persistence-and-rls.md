# V2-039 Plan 03: Commercial Persistence and Forced RLS

## Preconditions and boundaries

Implement the one V2-039-owned immutable revision table and its database
contracts. Do not start until:

1. Plans 01 and 02 are merged and review-clean;
2. the V2-004 migration-authority remediation is merged and freshly verified;
3. the phase dependency router names that remediated authority as usable; and
4. a fresh all-ref/all-worktree scan confirms the migration reservation.

The current V2-004 migration authority is forbidden until those conditions are
met. Do not manually bypass or replace it.

Required skills: `writing-plans`, `codebase-design`, Ponytail `full`,
`domain-modeling`, `golang-database`, `golang-security`, `golang-testing`,
`zapna-paise-discipline`, `zapna-with-tenant`, and
`verification-before-completion`.

## Owned files and reservation

Create only:

- `services/core/migrations/202607230039_v2_039_commercial_configuration.sql`
- `services/core/internal/commercialconfig/migration_contract_test.go`
- `services/core/internal/commercialconfig/schema_integration_test.go`

Before editing:

```sh
git log --all --name-only --pretty=format: -- services/core/migrations |
  rg '202607230039|v2_039_commercial_configuration'
```

Also scan every registered worktree. Any hit other than this reservation stops
the slice for adjudication.

## Exact persistence contract

Create `commerce_configuration_revision` with:

```text
tenant_id UUID NOT NULL
store_id UUID NOT NULL
outlet_id UUID NOT NULL
version BIGINT NOT NULL
minimum_order_subtotal_paise BIGINT NOT NULL
delivery_fee_paise BIGINT NOT NULL
free_delivery_subtotal_threshold_paise BIGINT NOT NULL
effective_at TIMESTAMPTZ NOT NULL
created_by_actor_id TEXT NOT NULL
created_at TIMESTAMPTZ NOT NULL DEFAULT statement_timestamp()
PRIMARY KEY (tenant_id, store_id, outlet_id, version)
```

Use the accepted composite outlet foreign key and naming pattern already used
by V2-071. Add named checks:

- version `> 0`;
- minimum `> 0`;
- fee `>= 0`;
- threshold `>= minimum`.

Add the current-read index:

```sql
(tenant_id, store_id, outlet_id, effective_at DESC, version DESC)
```

There is no mutable current pointer, JSON payload, generic key/value column,
currency field, soft delete, implicit seed, or tenant-wide/outlet fallback.

## Immutability, ACL, and RLS

- Enable and force row-level security.
- Add the canonical tenant policy using
  `tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid` in
  both `USING` and `WITH CHECK`.
- Revoke all privileges from `PUBLIC`.
- Grant `zapna_core_runtime` only `SELECT, INSERT`.
- Revoke `UPDATE, DELETE, TRUNCATE` explicitly from `zapna_core_runtime`.
- Add a `BEFORE UPDATE OR DELETE` trigger that raises SQLSTATE `23514` with a
  bounded safe message. Revoke public execute on its trigger function.
- Preserve the trigger even though ACLs reject normal runtime changes; this is
  defense in depth for migrator/owner sessions.

Use a per-migration trigger function name containing `v2_039`; do not create a
shared generic immutability framework.

The down section must raise a clear exception saying the immutable fact table
requires forward repair. Never drop the table or facts in rollback.

## Transaction and initial-state behavior

This migration creates schema only. It inserts no configuration and acquires no
commercial advisory lock. Version allocation and activation belong to later
V2-013 Plan 09. Reads fail closed until version 1 exists.

The table name intentionally matches the unmerged V2-068 duplicate so the later
Plan 07 can remove that duplicate DDL before integration. V2-068 is not a
source dependency and its migration must not be copied.

## RED/GREEN tasks

1. **RED — migration contract.** Add a test that opens the reserved file and
   requires the exact table, columns, constraints, forced RLS, policy, grants,
   immutable trigger, and failing down section. Expect failure because the file
   is absent. Add one DDL block at a time until it passes.
2. **RED — invalid paise rows.** Under the migration-authority-owned real
   migrator test setup, insert minimum zero, fee negative, and threshold below
   minimum. Expect SQLSTATE `23514` for each; implement/fix one check per GREEN.
3. **RED — immutable revisions.** Insert one valid row, then attempt runtime
   `UPDATE` and `DELETE`; expect permission denial. Repeat as the test migrator
   and expect trigger SQLSTATE `23514`.
4. **RED — forced tenant isolation.** With two tenants and two outlets, use a
   real `NOBYPASSRLS` runtime connection and `db.WithTenant`. Tenant A can read
   only A; direct reads without tenant context return zero rows or the accepted
   RLS failure; inserting tenant B while scoped to A fails.
5. **RED — uniqueness and parent scope.** Duplicate a version and use mismatched
   tenant/store/outlet coordinates; expect unique/FK rejection.
6. **GREEN — rollback contract.** Invoke the down section in a disposable
   database and prove it raises without dropping data.

No test may use a superuser to claim runtime isolation.

## Verification and rollback evidence

Run through `zapna-cloud-worker`:

```sh
go test ./services/core/internal/commercialconfig -run '^TestV2039MigrationContract$' -count=1
go test ./services/core/internal/commercialconfig -run '^TestV2039SchemaIntegration/' -count=1
corepack pnpm repo:migration-contract
go vet ./services/core/internal/commercialconfig
git diff --check
```

If the remediated authority exposes a different accepted focused migration
command, replace only `repo:migration-contract` with that exact documented
command and record the authority commit. Missing authority or Docker/runtime
preconditions block the slice; a mocked schema test is not a substitute.

Rollback is disable-new-readers plus a reviewed forward migration. Record the
applied migration, affected environment, disabling action, forward-repair
owner, and immutable-row count. Never delete accepted revisions.

Commit only owned files:

```sh
git commit -m "feat(v2-039): persist commercial revisions"
```

Do not merge until Plan 04 returns no valid P0-P2 finding.
