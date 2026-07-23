# V2-004 Authority Namespace And Session-Boundary Repair Plan

> **Execution mode:** Use `executing-plans`, `using-git-worktrees`,
> `ponytail:ponytail` at `full`, `codebase-design`,
> `test-driven-development`, `golang-database`, `golang-testing`,
> `golang-security`, `zapna-with-tenant`, `systematic-debugging`,
> `review-failure-invariants`, `verification-before-completion`, and
> `requesting-code-review`. All tests and diagnostics run through
> `zapna-cloud-worker`.

**Goal:** Make the existing dedicated migration authority enforce a
public-only creation boundary, complete schema/default-ACL authority inventory,
and explicit temporary-schema-last resolution without changing its role model
or adding another migration seam.

**Architecture:** Extend `migrationSnapshotQuery`, `migrationSnapshot`, cutover
preflight, and transition validation inside the existing deep
`databasemigrate` module. Keep its one-query migration preflight and exact
Go-AST entrypoint gate. Real-Postgres hostile tests exercise cutover and runner
behavior. The shared spec/Plan 08/09/runbook remain owned by Plan 15's final
integration worktree.

**Depends on:** Plan 15 Tasks 1–2 have committed both real acceptance entries
and the minimal spec amendment. Set `AUTHORITY_CONTRACT_SHA` to that exact
commit. Do not begin source edits without it.

---

## Exact Owned Files

Modify only:

- `services/core/internal/databasemigrate/authority.go`
- `services/core/internal/databasemigrate/authority_test.go`
- `services/core/internal/databasemigrate/authority_integration_test.go`
- `services/core/internal/databasemigrate/migrate.go`
- `services/core/internal/databasemigrate/migrate_test.go`
- `scripts/v2-004/migration-authority-integration.mjs`
- `scripts/v2-004/migration-authority-integration.test.mjs`

Do not edit the shared amendment, Plan 08/09, runbook, evidence, migrations,
Compose, V2-012/V2-029/V2-033/V2-071 files, router, generated output, or
V2-068.

## Task 1: Verify the accepted worktree and record RED

- [ ] Create the exact authority worktree from `AUTHORITY_CONTRACT_SHA` as
  specified in Plan 10.
- [ ] Verify `git rev-parse HEAD` equals `AUTHORITY_CONTRACT_SHA`, branch is
  `codex/v2-004-authority-boundary-remediation`, and `git status --short` is
  empty.
- [ ] Read the second acceptance entry and independently recompute SHA-256 of
  the amendment. Stop if the hash, three roles, real identities, decisions, or
  references are incomplete.
- [ ] Add unit RED cases with these exact names:
  `TestValidateNamespaceTransitionRejectsNonPublicAdditions`,
  `TestValidateDefaultACLInventoryRejectsNonOwnerAuthority`, and
  `TestValidateMigrationSnapshotRequiresExplicitPgTempLast`,
  `TestValidateNamespaceAuthorityRejectsMigrationOwnerNonPublicAccess`,
  `TestValidateDefaultACLInventoryPreservesEmptyRowsAndGrantor`, and
  `TestValidateDefaultACLEffectiveOwnerDefaults`.
- [ ] Add the four audit-required integration RED tests:
  `TestMigrationAuthorityRejectsNonPublicAdditiveRelation`,
  `TestCutoverRejectsMigratorPrivilegeOnNonPublicSchema`,
  `TestMigrationAuthorityRejectsRuntimeDefaultACL`, and
  `TestMigrationAuthorityRejectsTemporarySchemaShadowing`.
  Add `TestMigrationAuthorityRejectsOwnerAuthorityOnNonPublicSchema`, which
  creates an owner-owned non-public schema and type/domain on real PostgreSQL,
  and `TestMigrationAuthorityRejectsUnsafeEffectiveOwnerDefaults`, which proves
  hard-wired/per-schema `PUBLIC` function/type authority fails.
- [ ] Add cutover phase tests:
  `TestCutoverRejectsOwnerAuthorityOnNonPublicSchema`,
  `TestCutoverAcceptsLegacyMissingOwnerDefaults`,
  `TestCutoverAcceptsSafeOwnerDefaultsIdempotently`, and
  `TestCutoverRejectsHostileDefaultACLBeforeMutation`.
- [ ] On the worker, run only the new unit selector without `-count=1` during
  RED development and record that failures prove the missing invariant rather
  than setup failure:

```powershell
& $worker run -RemoteCommand "cd '$remoteRepo/services/core' && go test -p=1 ./internal/databasemigrate -run '^(TestValidateNamespaceTransitionRejectsNonPublicAdditions|TestValidateDefaultACLInventoryRejectsNonOwnerAuthority|TestValidateMigrationSnapshotRequiresExplicitPgTempLast|TestValidateNamespaceAuthorityRejectsMigrationOwnerNonPublicAccess|TestValidateDefaultACLInventoryPreservesEmptyRowsAndGrantor|TestValidateDefaultACLEffectiveOwnerDefaults)$'"
```

Expected RED: current code accepts an owner-owned non-public addition, lacks a
complete default-ACL inventory, and accepts only `pg_catalog, public`.

## Task 2: Add typed schema and default-ACL inventory

- [ ] In `authority.go`, add private value types equivalent to:

```go
type schemaAuthorityState struct {
    Name, Owner string
    NonOwnerACL []aclState
    ApplicationUsage, ApplicationCreate bool
    RuntimeUsage, RuntimeCreate         bool
    MigratorUsage, MigratorCreate       bool
    MigrationOwnerUsage, MigrationOwnerCreate bool
    SchemaOwnerBypassRLS                bool
}

type defaultACLState struct {
    Owner, Namespace, ObjectType string
    Entries                      []defaultACLEntryState
}

type defaultACLEntryState struct {
    Grantor, Grantee, Privilege string
    Grantable                   bool
}

type relationOwnershipState struct {
    Namespace, Identity, Owner string
}
```

- [ ] Add `Schemas`, `DefaultACL`, and namespace-bearing relation inventory to
  `migrationSnapshot`; deep-clone all slices/maps in `clone`.
- [ ] Extend the existing `migrationSnapshotQuery` CTE/JSON result and its
  single `QueryRowContext(ctx, migrationSnapshotQuery).Scan(...)`. Do not add a
  second query or let `database` escape; keep
  `TestMigrationPreflightUsesOneCatalogQuery` green.
- [ ] Normalize row ordering by owner/namespace/object type and nested entry
  ordering by grantor/grantee/privilege/grantability. Preserve a catalog row
  whose ACL expands to zero entries. Use `<global>` for
  `defaclnamespace=0`; do not encode database names or OIDs.
- [ ] Inventory all namespaces except the exact system exclusions in Plan 10.
  For each, explode `COALESCE(nspacl, acldefault('n', nspowner))` and omit owner
  self privileges from `NonOwnerACL`.
- [ ] Compute effective schema privilege booleans with
  `pg_catalog.has_schema_privilege` for the application role, runtime,
  migrator, and `zapna_core_owner`. Record the actual schema owner's
  BYPASSRLS state.
- [ ] Inventory all `pg_default_acl` rows and nested exploded grants, including
  grantor; do not restrict the query to `public`, migrator, tables, or
  sequences. Separately calculate effective defaults after PostgreSQL's
  hard-wired global defaults and per-schema overlays for object kinds
  tables, sequences, functions, types/domains, and schemas.

Expected GREEN: unit snapshots can distinguish public/non-public namespaces,
direct versus effective authority, global/default namespace rows, grantee,
privilege, and grant option without a new catalog round trip.

## Task 3: Enforce exact transitions and active-state invariants

- [ ] Replace `validateRelationOwnershipTransition` with a namespace-aware
  transition:
  - every pre-existing identity remains with the same namespace and owner;
  - every additive relation has `Namespace=="public"` and
    `Owner==ownerRole`;
  - a non-public additive relation fails even when owner-owned.
- [ ] Add `validateSchemaAuthority`:
  - `public` owner and direct ACLs match the accepted owner/runtime/migrator
    contract;
  - runtime/migrator have `USAGE=true`, `CREATE=false`;
  - application effective access is inherited runtime `USAGE` only;
  - every non-public schema has no direct/effective application, runtime,
    migrator, `zapna_core_owner`, or `PUBLIC` authority;
  - no non-public schema is owned by `zapna_core_owner`;
  - non-public schema owners are NOBYPASS roles.
- [ ] Add `validateSchemaTransition` that preserves every pre-existing
  non-public name/owner/ACL record exactly and rejects every additive schema.
- [ ] Add `validateDefaultACLInventory` that rejects default rows owned by
  runtime/migrator, rejects every nested grant where `Grantee != Owner`, and
  rejects grantor drift. Treat hard-wired defaults as authority: require the
  effective owner defaults for future tables, sequences, functions,
  types/domains, and schemas to grant authority only to
  `zapna_core_owner`.
- [ ] Before any cutover mutation, validate an exact phase-specific owner
  default state:
  - legacy: both reviewed owner-global rows are absent; the owner role may be
    absent or may already exist with exact accepted attributes;
  - idempotent: both reviewed owner-global rows exist with exact owner-only
    entries;
  - reject one-row/partial states, owner per-schema rows, altered entries, and
    every unrelated unsafe row/grant.
  Hard-wired function/type `PUBLIC` defaults are tolerated only in the exact
  legacy phase so the accepted current deployment can upgrade. They are never
  accepted by the post-reconcile active-state validator.
- [ ] During cutover only, establish the exact global owner rows produced by:

```sql
ALTER DEFAULT PRIVILEGES FOR ROLE zapna_core_owner REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC
ALTER DEFAULT PRIVILEGES FOR ROLE zapna_core_owner REVOKE USAGE ON TYPES FROM PUBLIC
```

  Require those rows to contain only their owner self-grants, require no
  owner per-schema default rows, and preserve all unrelated rows exactly.
- [ ] Add `validateDefaultACLTransition`: cutover permits only the two reviewed
  owner-global row transitions above; post-Goose comparison requires complete
  row-and-entry equality, including empty rows and grantor.
- [ ] Apply active-state validators from `validateCatalogSnapshot`; apply
  transition validators after Goose before success.
- [ ] Extend `cutoverPreflight` with the same typed schema/default inventories.
  Cutover must reject a non-public migrator/runtime/application privilege and
  any `zapna_core_owner` ownership/effective `USAGE`/`CREATE` on a non-public
  schema before `reconcileRoles` or authority mutation. It must also apply the
  phase-specific default check above before mutation, then run the complete
  effective-default validator after role reconciliation and the two reviewed
  default transitions.
- [ ] Preserve and compare only the complete non-public schema owner/ACL/
  effective-authority inventory before commit. Validate `public` separately
  against its exact reviewed post-cutover owner/ACL target. Compare unrelated
  default rows exactly and validate the two explicit owner-global default
  transitions; do not apply a literal whole-namespace equality check that would
  reject the intended `public` transition.

Do not silently revoke hostile legacy privilege. Preflight drift fails without
mutation. Post-Goose additive drift is classified through the existing
postflight/committed-evidence-pending path and keeps runtime blocked; do not
claim Goose's already committed DDL rolled back.

## Task 4: Make temp resolution explicit

- [ ] Change only the cutover and migration session statements to:

```sql
SET LOCAL search_path TO pg_catalog, public, pg_temp
SET search_path TO pg_catalog, public, pg_temp
```

- [ ] Require the exact string `pg_catalog, public, pg_temp` in
  `validateMigrationSnapshot`.
- [ ] Keep `pg_catalog` qualification in all authority catalog queries and
  `public.` qualification in cutover mutations.
- [ ] In the hostile integration test, use one physical connection, create a
  real public relation and a colliding temp relation, and prove
  `to_regclass('name')`/an unqualified read resolves the public relation because
  explicit `pg_temp` is last. Also prove a hostile startup search path is
  overwritten and attested before Goose.
- [ ] Do not change legacy security-definer function definitions/configuration;
  their accepted inventory remains byte/hash stable.

## Task 5: Keep AST and evidence runners complete

- [ ] In `migrate_test.go`, extend the exact allowlist for the Plan 12 private
  V2-012 calls only:
  - `goose.UpTo` in the named private V2-012 fixture setup at literal head 39;
  - `DownOneAtExactHeadForFixture` in
    `TestPostgresDownRefusesDurableEvidence` at literal head 39.
- [ ] Extend
  `TestBoundedFixtureRollbackGateRequiresExactCallerAndLiteralHead` with
  positive exact V2-012 cases and negative wrong-path, wrong-function,
  non-literal, 38, 40, V2-068, and raw `goose.Down*` cases.
- [ ] Do not allow a helper outside
  `services/core/internal/storepayments/store_postgres_test.go`, a variable
  maximum, `goose.Up`, or discovery of a later migration.
- [ ] Add all ten authority/default integration selectors to
  `foundationCommands()` in
  `scripts/v2-004/migration-authority-integration.mjs`.
- [ ] Update its Node test to assert all ten selectors are present in the
  authority integration command. Do not add product suites or run V2-012/V2-071
  behavior from the foundation runner.

## Task 6: Focused cloud verification and independent review

- [ ] Run the required hostile integration command:

```powershell
& $worker run -RemoteCommand "cd '$remoteRepo' && set -a && . '$remoteEnv' && set +a && cd services/core && ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/databasemigrate -run '^(TestMigrationAuthorityRejectsNonPublicAdditiveRelation|TestCutoverRejectsMigratorPrivilegeOnNonPublicSchema|TestCutoverRejectsOwnerAuthorityOnNonPublicSchema|TestMigrationAuthorityRejectsRuntimeDefaultACL|TestMigrationAuthorityRejectsTemporarySchemaShadowing|TestMigrationAuthorityRejectsOwnerAuthorityOnNonPublicSchema|TestMigrationAuthorityRejectsUnsafeEffectiveOwnerDefaults|TestCutoverAcceptsLegacyMissingOwnerDefaults|TestCutoverAcceptsSafeOwnerDefaultsIdempotently|TestCutoverRejectsHostileDefaultACLBeforeMutation)$' -count=1"
```

- [ ] Run the exact AST gate:

```powershell
& $worker run -RemoteCommand "cd '$remoteRepo/services/core' && go test -p=1 ./internal/databasemigrate -run '^(TestGooseEntrypointsUseMigrationAuthority|TestBoundedFixtureRollbackGateRequiresExactCallerAndLiteralHead)$' -count=1"
```

- [ ] Run the affected Node runner contract only:

```powershell
& $worker run -RemoteCommand "cd '$remoteRepo' && node --experimental-strip-types --test scripts/v2-004/migration-authority-integration.test.mjs"
```

- [ ] Run `gofmt` remotely on the five changed Go files, transfer only the
  formatting diff back, and re-run the three commands if formatting changes
  source.
- [ ] Run `git diff --check` locally as Git inspection.
- [ ] Request two independent read-only Luna `xhigh` reviews:
  PostgreSQL/RLS/schema/default-ACL/temp/cutover and
  runner/AST/failure/evidence selectors. Record both scoped verdicts.
- [ ] Correct every valid P0–P2 with a failing regression first; rerun only the
  affected selector and fresh review. Use `review-failure-invariants` on a
  repeated class.
- [ ] Commit only the seven owned files:
  `fix(v2-004): close migration namespace authority`.

## Acceptance Criteria

- [ ] All non-system schemas and every default ACL entry are typed, ordered, and
  validated.
- [ ] Non-public schema/relation additions, non-owner defaults, and non-public
  migrator/runtime authority fail closed.
- [ ] `pg_temp` is explicit and last on the real runner connection.
- [ ] Migration preflight still has one catalog query and the AST gate admits
  only exact bounded seams.
- [ ] No product migration/behavior, runtime BYPASS, generic framework, or
  shared Plan/spec/evidence file changed.
- [ ] Review returns `APPROVE_SLICE_SCOPE` and
  `BLOCK_NOT_PRODUCTION_READY`.
