# V2-004 V2-026 Registry Authority Repair Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: use `executing-plans`,
> `ponytail:ponytail` at `full`, `test-driven-development`,
> `golang-database`, `golang-security`, `golang-testing`,
> `verification-before-completion`, and `zapna-cloud-worker`. Work only in the
> four files reserved by Plan 19.

**Goal:** Add the smallest exact V2-004 column-ACL and six-key row barrier
needed to run the unchanged V2-026 import-control-room registry migration.

**Architecture:** Extend the existing authority state machine rather than
adding another migration lane. One dedicated registry state loader and
validator is reused by cutover preflight, postflight, migration snapshots,
security fingerprints, and unmanaged-authority enforcement. Cutover enables
non-FORCE RLS, installs one exact six-key owner policy, and grants the exact
column matrix transactionally only from the validated legacy phase. Two
dedicated integration fixtures use the existing production owner-switching
runner for fresh and preseeded-conflict repository-head evidence.

**Tech Stack:** Go 1.26.4, PostgreSQL 16.8 `pg_attribute`/`aclexplode`
catalogs, existing V2-004 cutover and dedicated integration database, Goose
v3, standard `testing`.

---

## Task 1: Prove immutable inputs and freeze the RED contract

**Files:**

- Modify: `services/core/internal/databasemigrate/authority_test.go`
- Test only: `services/core/migrations/202607300026_v2_026_import_control_room_permissions.sql`

- [ ] Record `IMPLEMENTATION_BASE_SHA` and prove Plan 19 is its ancestor.
- [ ] Compute the consumer migration SHA-256 and fail unless it equals
  `3D32E403308478494454703274644E3F8F7ED3654E164326A5A6C4B5D87729D8`.
- [ ] Add `TestV2026RegistryOwnerColumnACLRequiresExactMatrix`. Its table
  cases must cover exact success and rejection of missing one entry, excess
  column, wrong privilege, grant option, wrong grantee, relation-level grant,
  broad `SELECT`, `DELETE`, `TRUNCATE`, `REFERENCES`, and `TRIGGER`.
- [ ] Add
  `TestV2026RegistryAuthorityAcceptsOnlyLegacyOrExactPhase`,
  `TestV2026RegistryPolicyRequiresExactSixKeyBarrier` and
  `TestValidateMigrationSnapshotRejectsV2026RegistryAuthorityDrift`.
- [ ] Run the unit selector remotely and record the expected RED failures
  caused by the missing state/validator.

```powershell
$worker = 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1'
$remoteRepo = $env:IMPLEMENTATION_REMOTE_SNAPSHOT
if ([string]::IsNullOrWhiteSpace($remoteRepo)) {
  throw 'IMPLEMENTATION_REMOTE_SNAPSHOT is required'
}
& $worker run -RemoteCommand "cd '$remoteRepo/services/core' && go test -count=1 ./internal/databasemigrate -run '^Test(V2026RegistryOwnerColumnACLRequiresExactMatrix|V2026RegistryAuthorityAcceptsOnlyLegacyOrExactPhase|V2026RegistryPolicyRequiresExactSixKeyBarrier|ValidateMigrationSnapshotRejectsV2026RegistryAuthorityDrift)$'"
if ($LASTEXITCODE -eq 0) { throw 'expected RED before implementation' }
```

## Task 2: Add one reusable snapshot, inventory, and validator

**Files:**

- Modify: `services/core/internal/databasemigrate/authority.go`
- Modify: `services/core/internal/databasemigrate/authority_test.go`

- [ ] Define one `v2026RegistryAuthorityState` containing application owner,
  relation ACL, ordered non-owner column ACL, RLS/FORCE-RLS flags, exact
  ordered column names/types/nullability, normalized constraints, indexes,
  triggers, complete normalized policy inventory, and one catalog-security
  SHA-256.
- [ ] Implement one catalog-qualified loader for
  `public.auth_step_up_action`. Missing/duplicate identity or catalog scan
  failure is an error.
- [ ] Define the exact matrix once in Go and reuse it for validation and grant
  statement construction. Do not duplicate three independent allowlists.
- [ ] Validate only `legacy` or `exact` phases before mutation. Both phases
  require the exact application owner, FORCE RLS false, zero relation ACL,
  unchanged non-RLS schema/security inventory, and no grantable entry. Legacy
  additionally requires RLS disabled, zero policies, and zero owner column
  ACL. Exact additionally requires RLS enabled, the exact column matrix, and
  exactly one permissive `FOR ALL` policy named
  `auth_step_up_action_v2026_import_control_room_owner`, solely to
  `zapna_core_owner`.
- [ ] Define the six action keys once in stable lexical order and use that
  closed list for both canonical `USING` and `WITH CHECK` expressions. Compare
  normalized catalog expressions, not source whitespace. Reject missing,
  extra, wrong-role, wrong-command, restrictive, differently named, or
  predicate-drifted policies.
- [ ] Add this state to `cutoverPreflight` and `migrationSnapshot`, clone it
  safely, and validate it in preflight, postflight, and migration snapshot
  checks.
- [ ] Remove `auth_step_up_action` from the generic unrelated-relation
  inventory only after the dedicated state is loaded. Preserve every other
  unrelated relation exactly; do not let the ACL transition disappear from
  both inventories.
- [ ] Include its normalized owner/relation/column/security inventory in the
  existing catalog fingerprint and evidence result without serializing row
  values or credentials.
- [ ] Run the Task 1 selector remotely and require GREEN.

## Task 3: Enforce the matrix in unmanaged-authority checks

**Files:**

- Modify: `services/core/internal/databasemigrate/authority.go`
- Modify: `services/core/internal/databasemigrate/authority_test.go`

- [ ] Extend `validateOwnerHasNoUnmanagedAuthority` to inspect both relation
  and column ACLs. It may allow only the existing accepted relation grants
  plus the exact `auth_step_up_action` column matrix.
- [ ] Ensure relation ownership and relation-level grants on
  `auth_step_up_action` remain unmanaged and fail closed.
- [ ] Ensure owner authority obtained through `PUBLIC`, runtime, migrator,
  application login, raw executor, maintenance, unknown role, default ACL, or
  grant option fails.
- [ ] Add `TestValidateOwnerHasNoUnmanagedV2026RegistryAuthority` with exact,
  partial, excess, relation-level, default-ACL, and wrong-grantee cases.
- [ ] Run remotely:

```powershell
$worker = 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1'
$remoteRepo = $env:IMPLEMENTATION_REMOTE_SNAPSHOT
& $worker run -RemoteCommand "cd '$remoteRepo/services/core' && go test -count=1 ./internal/databasemigrate -run '^Test(V2026Registry|ValidateOwnerHasNoUnmanagedV2026RegistryAuthority|ValidateMigrationSnapshotRejectsV2026RegistryAuthorityDrift)'"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

## Task 4: Install the grant transactionally and prove hostile paths

**Files:**

- Modify: `services/core/internal/databasemigrate/authority.go`
- Modify: `services/core/internal/databasemigrate/authority_integration_test.go`

- [ ] In the existing cutover transaction, after the legacy phase is proven,
  install the row barrier and then the exact grants:

```sql
CREATE POLICY auth_step_up_action_v2026_import_control_room_owner
ON public.auth_step_up_action
AS PERMISSIVE
FOR ALL
TO zapna_core_owner
USING (action_key IN (
  'catalog_import_apply',
  'catalog_import_approve',
  'catalog_import_repair',
  'commercial_configuration_activate',
  'mapping_profile_activate',
  'mapping_profile_revoke'
))
WITH CHECK (action_key IN (
  'catalog_import_apply',
  'catalog_import_approve',
  'catalog_import_repair',
  'commercial_configuration_activate',
  'mapping_profile_activate',
  'mapping_profile_revoke'
));
ALTER TABLE public.auth_step_up_action ENABLE ROW LEVEL SECURITY;
GRANT INSERT (
  action_key, owner_spec_id, capability, allowed_actor_types, proof_policy,
  ttl_seconds, target_binding, two_person_policy, route_patterns, audit_event,
  enabled, enforcement_mode, registry_version
) ON public.auth_step_up_action TO zapna_core_owner;
GRANT UPDATE (
  owner_spec_id, capability, allowed_actor_types, proof_policy, ttl_seconds,
  target_binding, two_person_policy, route_patterns, audit_event, enabled,
  enforcement_mode, registry_version, disabled_at, disabled_reason,
  disabled_by_actor_id
) ON public.auth_step_up_action TO zapna_core_owner;
GRANT SELECT (
  action_key, owner_spec_id, capability, allowed_actor_types, proof_policy,
  ttl_seconds, target_binding, two_person_policy, route_patterns, audit_event,
  enabled, enforcement_mode, registry_version
) ON public.auth_step_up_action TO zapna_core_owner;
```

- [ ] Do not revoke or rewrite an unknown state. Hostile partial/excess states
  must fail before mutation.
- [ ] Add
  `TestAuthorityCutoverGrantsExactV2026RegistryBarrierAndIsIdempotent`.
- [ ] Add
  `TestAuthorityCutoverRejectsV2026RegistryAuthorityDriftWithoutMutation`
  covering broad relation select, each forbidden privilege class, grant
  option, partial/excess column ACL, wrong grantee, default ACL, RLS-enabled
  legacy state, RLS-disabled exact state, FORCE RLS, missing/extra policy,
  wrong name/role/command/permissiveness, and widened or mismatched predicates.
- [ ] Add
  `TestV2026RegistryOwnerPolicyAllowsSixKeysAndDeniesUnrelatedRows`. As
  `zapna_core_owner`, prove exact SELECT/INSERT/UPDATE and
  `INSERT ... ON CONFLICT DO UPDATE` behavior for all six keys. Prove
  SELECT returns no unrelated row and INSERT, UPDATE, and conflict-update of
  an unrelated key are denied with zero row mutation.
- [ ] In the same test, connect as the V2-026 application login and prove its
  pre-cutover owner behavior is unchanged while FORCE RLS remains false.
- [ ] Add
  `TestAuthorityCutoverRollsBackV2026RegistryBarrierAndRetries`: inject failure
  after policy creation, RLS enablement, and grants but before commit; prove
  legacy RLS/policy/ACL state and rows remain unchanged, then retry and prove
  exact state.
- [ ] Prove the application role remains table owner and the six V2-026 rows
  are byte-semantically unchanged across cutover.

## Task 5: Prove fresh and preseeded repository-head convergence

**Files:**

- Modify: `services/core/internal/databasemigrate/authority_integration_test.go`
- Modify: `services/core/internal/testsupport/integrationdb/postgres_test.go`
- Test only:
  `services/core/migrations/202607300026_v2_026_import_control_room_permissions.sql`

- [ ] Extend the existing dedicated `OpenMigratedHead` test to assert
  migration `202607300026` is applied through the V2-004 runner, the six exact
  action keys exist in disabled/shadow version-1 state, V2-026 application
  ownership remains, and the exact RLS/policy/column matrix is present.
- [ ] Add
  `TestV2026ImportPermissionsRepositoryHeadFreshAndConflictConvergence`.
  Use two separate instances of the existing local
  `authorityIntegrationHarness`. Path one starts at the legacy boundary,
  performs Cutover, then invokes existing production `Up` to repository head
  and proves six exact rows were inserted. Path two starts at the legacy
  boundary, pre-seeds all six keys as the V2-026 application owner with
  deliberately stale but constraint-valid values, performs Cutover, then
  invokes the same production `Up` and proves all six rows converged through
  the immutable migration's `ON CONFLICT DO UPDATE` assignments.
- [ ] For both paths prove repository head is exact, unrelated rows are
  inaccessible and zero-mutated by `zapna_core_owner`, application-login
  behavior is unchanged, and no relation/default/role/RLS/policy/security
  drift appears.
- [ ] Recompute the migration SHA-256 after both paths; it must equal the
  immutable hash above.
- [ ] Do not add a raw Goose call, down/up seam, migration entry point, or
  second allocator. Do not change `postgres.go`, production migration
  entrypoints, or migration SQL.

## Task 6: Focused final verification and commit

- [ ] Build an immutable worker snapshot bound to
  `IMPLEMENTATION_BASE_SHA`, the four changed files, and the unchanged
  migration hash.
- [ ] Run only these commands through `zapna-cloud-worker`, serially:

```powershell
$worker = 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1'
$remoteRepo = $env:IMPLEMENTATION_REMOTE_SNAPSHOT
if ([string]::IsNullOrWhiteSpace($remoteRepo)) {
  throw 'IMPLEMENTATION_REMOTE_SNAPSHOT is required'
}
& $worker run -RemoteCommand "cd '$remoteRepo/services/core' && gofmt -l internal/databasemigrate/authority.go internal/databasemigrate/authority_test.go internal/databasemigrate/authority_integration_test.go internal/testsupport/integrationdb/postgres_test.go > /tmp/v2-004-v2-026-gofmt.list && test ! -s /tmp/v2-004-v2-026-gofmt.list"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
& $worker run -RemoteCommand "cd '$remoteRepo/services/core' && go test -count=1 ./internal/databasemigrate -run '^Test(V2026Registry|ValidateOwnerHasNoUnmanagedV2026RegistryAuthority|ValidateMigrationSnapshotRejectsV2026RegistryAuthorityDrift)'"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
& $worker run -RemoteCommand "cd '$remoteRepo/services/core' && go test -tags=integration -p=1 -count=1 ./internal/databasemigrate -run '^Test(AuthorityCutover(GrantsExactV2026RegistryBarrierAndIsIdempotent|RejectsV2026RegistryAuthorityDriftWithoutMutation|RollsBackV2026RegistryBarrierAndRetries)|V2026RegistryOwnerPolicyAllowsSixKeysAndDeniesUnrelatedRows|V2026ImportPermissionsRepositoryHeadFreshAndConflictConvergence)$'"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
& $worker run -RemoteCommand "cd '$remoteRepo/services/core' && go test -tags=integration -p=1 -count=1 ./internal/testsupport/integrationdb -run '^TestOpenMigratedHeadAppliesRepositoryHeadAndCleansUniqueFixture$'"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
& $worker run -RemoteCommand "cd '$remoteRepo' && corepack pnpm repo:spec && corepack pnpm repo:docs"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

The coordinator provisions exactly one disposable PostgreSQL 16.8 authority
fixture and removes it in `finally`. Record exact commands, exits, selected
test counts, zero skips, duration, snapshot manifest/hash, unchanged migration
hash, and cleanup.

- [ ] Use these exact immutable artifact locations:

```text
IMPLEMENTATION_REMOTE_SNAPSHOT=/var/tmp/v2-004-v2-026-registry-authority/test/${MANIFEST_SHA256}
EVIDENCE_DIR=/home/jtkongogle25_gmail_com/zapna-evidence/v2-004-v2-026-registry-authority/${IMPLEMENTATION_HEAD}/${MANIFEST_SHA256}
EVIDENCE_DIR/source-manifest.json
EVIDENCE_DIR/verification-commands.json
EVIDENCE_DIR/unit.log
EVIDENCE_DIR/cutover-postgres.log
EVIDENCE_DIR/repository-head-convergence-postgres.log
EVIDENCE_DIR/cleanup.json
```

`source-manifest.json` binds the full implementation base/head, the four
reserved file modes/byte counts/SHA-256 values, the amended contract SHA-256,
and the immutable migration SHA-256. `verification-commands.json` records the
exact remote command, working directory, UTC start/end, duration, exit code,
selected pass/fail/skip counts, and log path. `cleanup.json` records the exact
disposable database/container identifiers, their test-only classification,
removal results, and final worker state supplied by the lifecycle owner. No
URL, credential, salt, tenant identifier, registry payload, or row value may
enter these artifacts.

- [ ] Run locally:

```powershell
git diff --check
git diff --name-only $env:IMPLEMENTATION_BASE_SHA..HEAD
```

- [ ] The final diff contains only the four reserved Go files. Commit:

```text
fix(v2-004): authorize immutable V2-026 registry migration
```

- [ ] Hand the exact implementation base/head, manifest, migration hash, and
  command ledger to Plan 21. Do not merge, push, or claim production
  readiness.
