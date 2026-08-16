# V2-004 Plans 08–09 Forward Remediation Plan Index

> **For agentic workers:** REQUIRED SUB-SKILL: use `executing-plans` or
> `subagent-driven-development`, `using-git-worktrees`,
> `ponytail:ponytail` at `full` intensity, `codebase-design`,
> `golang-database`, `golang-testing`, `golang-security`,
> `zapna-with-tenant`, `review-failure-invariants`,
> `verification-before-completion`, and `requesting-code-review`.
> Reviews use `dispatching-parallel-agents` and
> `zapna-slice-review-verdict`. All builds, tests, Docker operations, and
> diagnostics run on `zapna-cloud-worker`; local work is limited to source
> inspection/editing and Git.

**Goal:** Repair the blocked V2-004 migration-authority slice forward from
`56768a6d9f083856ebf7c8268f8af26c46a4cd1b`, restore the V2-012 tests that the
slice disabled, obtain the missing product-owner decisions, and replace the
commit-bound Plan 08/09 evidence without rewriting the existing 22 commits.

**Architecture:** Keep the existing dedicated owner/migrator/runtime model,
single catalog snapshot, migration runner, private integration database
fixtures, AST gate, and evidence writer. Extend those seams with a complete
non-system namespace/default-ACL inventory and an explicit temp-schema-last
search path. Product owners adopt or repair only their own files. A single
integration branch owns the shared amendment, Plan 08/09, runbook, invalidation
record, replacement evidence, and review evidence.

**Tech Stack:** Go 1.26.4, PostgreSQL 16.8 catalogs and role membership options,
Goose v3, pgx v5/`database/sql`, Node.js 22.16.0, pnpm 10.12.1, Git worktrees,
the retained GCP worker caches, and the existing V2-004 evidence schemas.

---

## Source Authority And Non-Negotiable Bounds

Read, in order, before any slice:

1. `AGENTS.md`
2. `pnpm repo:context` and `tools/repo-layout/config/agent-routing.v1.json`
3. `docs/agent-guides/v2-foundation-spec-usage.md`
4. `specs/V2-004-storefront-api-base-scaffold.md`
5. `docs/specs/V2-004-dedicated-migration-authority-amendment.md`
6. `docs/plans/V2-004/V2-004-00-plan-index.md`
7. `docs/plans/V2-004/V2-004-08-dedicated-migration-authority.md`
8. `docs/plans/V2-004/V2-004-09-dedicated-migration-authority-review.md`
9. this index and the executing slice
10. the owning V2-012, V2-029, V2-033, or V2-071 spec/plans named by that
    slice.

The accepted V2-004 base spec remains the foundation. The dedicated migration
authority amendment is still marked
`proposal_pending_explicit_owner_acceptance`; a committed proposal and an agent
review are not owner acceptance.

Forbidden throughout:

- V2-068 migration `202607200068`, order-root behavior, or any other V2-068
  product behavior;
- dependency-router edits;
- runtime `BYPASSRLS`, RLS disabling, a tenant registry/manifest, a generic
  maintenance interface, or another migration authority;
- generated clients, OpenAPI snapshots, SQLC output, unrelated product
  modules, blanket grants, default-privilege shortcuts, and full-head product
  migration discovery;
- reset, rebase, squash, revert, history rewrite, merge to `main`, or push by an
  executing agent.

The planning baseline is exactly:

```text
base/source history head: 56768a6d9f083856ebf7c8268f8af26c46a4cd1b
old immutable source:     8aebbd8b7bd7442df681bb9c16c27739d35ddf9e
old implementation:       9f9162ce43b1c75d9a43e68adfcd5f757adc0d7b
old review head:          56768a6d9f083856ebf7c8268f8af26c46a4cd1b
```

The old chain is historically valid evidence for what ran, but its
`APPROVE_SLICE_SCOPE` claim is inactive because the merge-readiness audit found
material namespace, temp-schema, acceptance, ownership, and V2-012 coverage
gaps. Preserve every old artifact byte.

## Accepted Minimal Design

### Namespace and relation boundary

Use the existing internal `databasemigrate` module. Do not add a separate
catalog scanner.

- Inventory every non-system schema:
  `pg_catalog`, `information_schema`, `pg_toast*`, and `pg_temp_*` are excluded;
  every other namespace is included.
- A schema record contains its exact name, owner, normalized non-owner ACL, and
  effective `USAGE`/`CREATE` booleans for the application, runtime, migrator,
  and `zapna_core_owner` roles, plus the schema owner's BYPASSRLS state.
- `public` must be owner-owned. Its only direct non-owner ACLs remain
  migrator/runtime `USAGE`, never `CREATE`, and `PUBLIC` has neither.
- A pre-existing non-public schema must retain the exact same owner and ACL
  inventory across cutover/migration and must confer no direct or effective
  authority on `PUBLIC`, the application role, runtime, migrator, or
  `zapna_core_owner`. In particular, the role assumed by Goose can neither use
  nor create in a non-public schema.
- Any additive non-system schema fails postflight.
- Every additive relation must be in `public` and owned by
  `zapna_core_owner`. Existing relation identity/owner pairs remain unchanged.
- Cutover preflight rejects migrator/runtime/application privilege on any
  non-public schema before mutation.

### Default privileges

Inventory every row in `pg_catalog.pg_default_acl`, including database-global
entries where `defaclnamespace=0`, and keep each row distinct from its nested
ACL entries. A normalized row contains default owner, namespace (or the
explicit sentinel `<global>`), object type, and a possibly empty ordered entry
list. Each entry contains grantor, grantee, privilege, and grantability.

- Reject a default-ACL row owned by the migrator or runtime.
- Reject every exploded grant whose grantee is not the default owner. This
  includes `PUBLIC`, application, runtime, migrator, raw executor, maintenance,
  and unknown non-owner roles.
- Cutover preflight accepts only two owner-default phases: the exact legacy
  state with both reviewed owner rows absent (whether the owner role is not yet
  created or already exists with its exact attributes), or the exact already
  safe state with both rows present. Reject a partial pair, owner per-schema
  row, altered entry, or unrelated unsafe row before mutation.
- During cutover, install the exact owner-global safe defaults that revoke
  hard-wired `PUBLIC EXECUTE` on future owner functions and `PUBLIC USAGE` on
  future owner types/domains. Require the effective global-plus-per-schema
  defaults for owner-created tables, sequences, functions, types/domains, and
  schemas to grant authority only to the owner.
- Preserve every unrelated pre-cutover row byte-semantically and validate the
  exact reviewed `zapna_core_owner` transition. After cutover, a migration may
  not add, remove, or change any default-ACL row or entry, including empty rows
  or grantor identity.
- Continue requiring explicit per-object grants; do not replace them with
  `ALTER DEFAULT PRIVILEGES`.

### Temporary-schema boundary

The exact cutover and migration session path becomes:

```text
pg_catalog, public, pg_temp
```

`pg_temp` is deliberately explicit and last. PostgreSQL therefore does not
implicitly place the active temp namespace before `public`. Keep all catalog
queries `pg_catalog`-qualified. Do not change accepted security-definer bodies or
invent a migration SQL parser. A hostile real-Postgres test creates colliding
temporary/public relation names on the same physical connection and proves
unqualified resolution stays in `public`, while startup attempts to replace the
path are overwritten and the exact path is attested before Goose.

### V2-012 fixture

Reuse the existing disposable authority-cluster seam and the explicit manifest
pattern in `services/core/internal/fulfilmentwindows/store_integration_test.go`,
but keep the V2-012 allocator and manifest private to its test file:

- exactly the 38 accepted pre-product migrations through
  `202607190050_v2_050_phase1_product_namespaces.sql`;
- exactly `202607200012_v2_012_store_payments.sql` as private fixture head 39;
- explicitly no V2-068 or V2-071 migration;
- one cryptographically unique disposable database, unique owner login, unique
  runtime login, and unique Goose table per test fixture; the manifest owns that
  database's `public` schema and cleanup drops the whole database and both roles;
- NOBYPASS, non-owner runtime pool with only the table privileges used by these
  tests;
- distinct session identities, no role membership or `SET ROLE` path from
  runtime to the fixture owner/migrator, no effective schema `CREATE`, and exact
  effective relation privileges;
- exact-literal `goose.UpTo(..., 39)` and
  `integrationdb.DownOneAtExactHeadForFixture(..., 39)` allowed by the existing
  Go-AST gate.

Do not change payment store behavior, payment schema bytes, or production
privileges.

## Exact Ownership Decisions

Plan 15 replaces every retroactive `approved` label in Plan 08 with an exact
decision, owner, invariant, and immutable decision reference:

| Path | Decision | Owning authority |
| --- | --- | --- |
| `scripts/v2-029/upload-rc-synthetic-contract.ts` | retain prior narrow coordinator authorization | V2-004 transitive fixture input; no V2-029 behavior |
| `scripts/v2-029/upload-rc-synthetic.ts` | retain prior narrow coordinator authorization | V2-004 transitive fixture input; no V2-029 behavior |
| `scripts/v2-029/upload-rc-synthetic.test.mjs` | narrowly authorize fixture validation only | this forward-remediation decision; V2-029 test ownership |
| `services/core/internal/db/v2_033_privileges_integration_test.go` | narrowly authorize NOBYPASS fixture-pool substitution only | this forward-remediation decision; V2-033 test ownership |
| `scripts/v2-029/upload-rc-preflight.ts` | V2-029 owner must adopt/review; repair only within Plan 13 | V2-029 production deployment preflight |
| `scripts/v2-029/upload-rc-preflight.test.mjs` | V2-029 owner must adopt/review with source | V2-029 production deployment preflight |
| `services/core/internal/fulfilmentwindows/store_integration_test.go` | V2-071 owner must replace schema-only allocation with a disposable database, then own/review it | V2-071 Plan 03/04 |
| `services/core/internal/storepayments/store_postgres_test.go` | V2-012 must repair; the current blanket skips are rejected | V2-012 Plan 01 |

No path not listed above gains transitive authorization. Plan 15 must cite the
merged owner-plan/source commit for V2-012, V2-029, and V2-071. Wording inside
Plan 08 is not proof of approval.

## Durable Amendment Acceptance Record

Only the final integration worktree may create:

`docs/specs/V2-004-dedicated-migration-authority-acceptance.json`

Its exact schema is:

```json
{
  "schema_version": "v2-004.migration-authority-amendment-acceptance.v1",
  "amendment_path": "docs/specs/V2-004-dedicated-migration-authority-amendment.md",
  "acceptances": [
    {
      "amendment_sha256": "lowercase 64-hex",
      "decisions": [
        {
          "owner_role": "commerce_platform|security|sre",
          "reviewer_identity": "real non-empty owner identity",
          "decision": "ACCEPT",
          "decided_at": "UTC RFC3339",
          "decision_reference": "real immutable review/ticket/approval reference"
        }
      ]
    }
  ]
}
```

Rules:

- The first acceptance entry must bind exactly
  `5b8e281e8b5e30d1c14392cb3ad3897c2d411d95adbc46bcafd37aa74c52e3be`.
- It must contain exactly one `ACCEPT` decision for each of
  `commerce_platform`, `security`, and `sre`.
- Never infer a person from Git metadata, invent a name/reference, use an agent
  identity, or commit placeholders.
- After the minimal namespace/temp amendment changes the spec bytes, compute
  the new SHA-256 and add a second complete three-owner acceptance entry for
  that exact hash. Material implementation may start only after both entries
  exist and the file bytes hash to the second entry.
- A missing, duplicate, conditional, rejected, malformed, or unverifiable
  decision blocks implementation.

## Worktrees, Concurrency, And Merge Order

All paths below are fixed. Verify every worktree begins at its declared commit
and is clean.

### Final integration worktree

```powershell
git worktree add C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\V2-004-forward-integration `
  -b codex/v2-004-forward-integration `
  56768a6d9f083856ebf7c8268f8af26c46a4cd1b
```

This worktree alone owns the shared amendment, acceptance record, Plan 08/09,
runbook, invalidation record, replacement evidence, and review evidence.

Before code work:

1. obtain and commit the real three-owner acceptance entry for the old hash;
2. make the minimal amendment in Plan 15's integration worktree;
3. obtain the second real three-owner acceptance entry for the new hash;
4. commit the amended spec, both acceptances, and old-chain invalidation;
5. record that commit as `AUTHORITY_CONTRACT_SHA`.

### Parallel product/authority worktrees

V2-012, V2-029, and V2-071 may start concurrently from the fixed base:

```powershell
git worktree add C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\V2-012-exact-head-fixture `
  -b codex/v2-012-exact-head-fixture-remediation `
  56768a6d9f083856ebf7c8268f8af26c46a4cd1b
git worktree add C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\V2-029-preflight-owner `
  -b codex/v2-029-preflight-owner-review `
  56768a6d9f083856ebf7c8268f8af26c46a4cd1b
git worktree add C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\V2-071-bounded-fixture-owner `
  -b codex/v2-071-bounded-fixture-owner-review `
  56768a6d9f083856ebf7c8268f8af26c46a4cd1b
```

The V2-004 authority worktree starts only from the accepted
`AUTHORITY_CONTRACT_SHA`:

```powershell
git worktree add C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\V2-004-authority-boundary `
  -b codex/v2-004-authority-boundary-remediation `
  $env:AUTHORITY_CONTRACT_SHA
```

Authority implementation may then run concurrently with the three product
slices. Read-only Terra/Luna reviews may run in parallel only when their
surfaces are distinct.

### Exact integration order

From the final integration worktree, never rebase or squash:

1. merge `codex/v2-029-preflight-owner-review` with `--no-ff`;
2. merge `codex/v2-071-bounded-fixture-owner-review` with `--no-ff`;
3. merge `codex/v2-012-exact-head-fixture-remediation` with `--no-ff`;
4. merge `codex/v2-004-authority-boundary-remediation` with `--no-ff`;
5. amend Plan 08/09 and the runbook with exact merged decision/source SHAs;
6. complete read-only combined-source reviews and all valid P0–P2 fixes;
7. commit the final source/config/test/runbook state; call that immutable commit
   `NEW_SOURCE_CANDIDATE`;
8. generate and commit replacement implementation evidence only;
9. run Plan 09 read-only review and commit replacement review evidence only.

The coordinator may later merge this forward history without squash. This plan
does not authorize the executing agent to merge to `main`.

## Ordered Slices

| Order | Plan | Exact result | Concurrency |
| --- | --- | --- | --- |
| gate | 15 Tasks 1–2 | old acceptance, minimal spec revision, new acceptance, invalidation | final integration only; blocks authority code |
| 11 | V2-004 authority/spec repair | namespace/default ACL/temp path source and hostile tests | after gate; parallel with 12–14 |
| 12 | V2-012 exact-head fixture | five tests restored, no behavior change | parallel |
| 13 | V2-029 preflight ownership | owner adoption and focused test; repair only if material | parallel |
| 14 | V2-071 bounded fixture ownership | owner adoption and exact bounded test | parallel |
| 15 | final integration/evidence/review | ordered merges, shared docs, one final evidence run, independent review | after 11–14 |

## Cloud-Only Verification Protocol

The verification coordinator—not an individual parallel slice—owns the single
fixed worker lifecycle. Source/review work may run concurrently, but all remote
verification batches are queued and serialized through that coordinator so one
slice cannot stop another slice's process.

Use the absolute skill script. There are two explicit snapshot modes:

```powershell
$worker = 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1'
& $worker start
```

- Development RED/GREEN mode: create an exact canonical manifest containing
  base commit, sorted changed/deleted path, file mode, and SHA-256 for every
  staged, unstaged, and untracked intended file. Hash that manifest and overlay
  only those bytes onto a detached checkout of the base at
  `/var/tmp/zapna-v2-004-remediation/dev/<MANIFEST_SHA256>/repo`. Set
  `$remoteRepo` to that absolute path and `$remoteEnv` to the sibling
  `ephemeral/postgres.env`. Remotely recompute every file hash and require
  `git status --porcelain=v1` to match the manifest exactly. This is the only
  mode allowed for uncommitted RED/GREEN edits and pre-commit acceptance/hash
  validation; it is never release evidence.
- Final evidence mode: set `$candidate = git rev-parse HEAD`, use
  `/var/tmp/zapna-v2-004-remediation/candidates/$candidate/repo` and its sibling
  ephemeral environment directory, and copy the exact committed candidate.
  Prove remote `HEAD` equals `$candidate`, the checkout is clean, and tree/
  changed-file hashes match. Only this mode may generate final evidence.

Do not execute from the worker's retained mutable checkout. Every later
`-RemoteCommand` begins with `cd '$remoteRepo'`. Record the fully expanded
absolute command, not the PowerShell variable spelling.

For PostgreSQL lanes, the coordinator starts one pinned
`postgres:16.8-alpine@sha256:b0193ab17e40d8292932955de12d15f065ac9520ac382f6e661a52068e4c27b1`
container on loopback only. Before focused lanes it creates and attests exactly
three fixed prerequisite groups required by the bounded baseline:
`zapna_core_runtime`, `zapna_import_parser_raw_executor`, and
`zapna_import_parser_maintenance`, each
`NOLOGIN NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE NOREPLICATION
NOINHERIT`, with no memberships. The container owns those groups until teardown;
per-fixture owner/runtime logins remain unique.

The coordinator writes the generated ephemeral cluster connection environment
to `$remoteEnv` with mode `0600` and never prints or copies that file. Each
database command sources it in the same remote shell and sets
`ZAPNA_REQUIRE_INTEGRATION_DB=1`. The repaired V2-012 and V2-071 fixtures
allocate and drop their own databases from that cluster; no shared test
database DSN is used. Verbose output must show every selected test ran and zero
skips. Missing Docker/PostgreSQL/DSN state is a hard failure.

Reuse retained Go, pnpm, and BuildKit caches only when source/lockfile/toolchain
fingerprints match. Do not overwrite old remote evidence or prune caches. In a
`finally` path, remove the focused-test container and `$remoteEnv`, then run:

```powershell
& $worker stop
& $worker status
```

The final status must be exactly `TERMINATED`. Record exact commands, exit
codes, durations, relevant pass/fail summaries, remote snapshot/evidence paths,
and cache identity.

Required final affected-scope commands are:

```powershell
& $worker run -RemoteCommand "cd '$remoteRepo' && set -a && . '$remoteEnv' && set +a && cd services/core && ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/databasemigrate -run '^(TestMigrationAuthorityRejectsNonPublicAdditiveRelation|TestCutoverRejectsMigratorPrivilegeOnNonPublicSchema|TestCutoverRejectsOwnerAuthorityOnNonPublicSchema|TestMigrationAuthorityRejectsRuntimeDefaultACL|TestMigrationAuthorityRejectsTemporarySchemaShadowing|TestMigrationAuthorityRejectsOwnerAuthorityOnNonPublicSchema|TestMigrationAuthorityRejectsUnsafeEffectiveOwnerDefaults|TestCutoverAcceptsLegacyMissingOwnerDefaults|TestCutoverAcceptsSafeOwnerDefaultsIdempotently|TestCutoverRejectsHostileDefaultACLBeforeMutation)$' -count=1"
& $worker run -RemoteCommand "cd '$remoteRepo/services/core' && go test -p=1 ./internal/databasemigrate -run '^(TestGooseEntrypointsUseMigrationAuthority|TestBoundedFixtureRollbackGateRequiresExactCallerAndLiteralHead)$' -count=1"
& $worker run -RemoteCommand "cd '$remoteRepo' && set -a && . '$remoteEnv' && set +a && cd services/core && ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/storepayments -run '^(TestPostgresRLSAndConcurrentLogicalAttempt|TestPostgresConfigRotationStoreScopeAndAttemptCAS|TestPostgresReconciliationLeaseRecovery|TestPostgresFactOutcomeIdentityAndLeaseFencing|TestPostgresDownRefusesDurableEvidence|TestV2012ExactHeadFixtureRejectsRuntimeSetRoleReachability)$' -count=1"
& $worker run -RemoteCommand "cd '$remoteRepo' && node --experimental-strip-types --test scripts/v2-029/upload-rc-preflight.test.mjs"
& $worker run -RemoteCommand "cd '$remoteRepo' && set -a && . '$remoteEnv' && set +a && cd services/core && ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/fulfilmentwindows -run '^(TestV2071MigrationUpDownUpAndTenantIsolation|TestV2071MigrationFixtureIsBounded|TestV2071FixtureRejectsRuntimeSetRoleReachability)$' -count=1"
```

Do not prescribe or run `repo:test:unit`, all-package Go tests, a full repository
suite, V2-068 consumer tests, or unrelated product tests. Run
`migration-authority-integration.mjs --suite foundation` only once from the
final combined immutable candidate to generate replacement evidence. If a
material source defect is found after that run, the candidate and its evidence
are invalid; batch fixes, create a new candidate, and run it once for the
replacement candidate.

## Model Orchestration And Review Loop

- Planning/implementation owner: GPT-5.6.
- Architecture, source authority, ownership boundaries, merge order, and final
  plan/source adjudication: independent GPT-5.6 Terra, `xhigh`, read-only.
- PostgreSQL roles, schemas, RLS, ACL/default ACL, temp resolution, credentials,
  and cutover: independent GPT-5.6 Luna, `xhigh`, read-only.
- Fixture/AST/evidence executability and commit binding: a second independent
  GPT-5.6 Luna, `xhigh`, read-only.
- Never use GPT-5.4 or GPT-5.5.

Each reviewer records model role, reasoning effort, independence, read-only
status, reviewed SHAs, findings P0–P3 with path/line and failure class, and:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

Classify blockers as `slice_owned`, `inherited_global`, `external_evidence`, or
`future_full_spec_gate`. Conditional approval blocks. Correct every valid P0–P2,
rerun only affected focused commands, and request fresh independent review.
After a repeated failure class, use `review-failure-invariants` before changing
source again.

## Evidence Chain And Commit Contract

Preserve the existing implementation/review directories byte-for-byte. Add one
machine-readable invalidation record:

```text
docs/release/production-readiness/v2-004/evidence/migration-authority/
  supersession/56768a6d9f083856ebf7c8268f8af26c46a4cd1b.json
```

It records the three old SHAs, status `invalidated_by_forward_remediation`, the
audit finding IDs/classes, and no credentials, URL, tenant/database identity,
row payload, SQL, provider payload, or invented approval.

Replacement artifacts use candidate-addressed paths:

```text
docs/release/production-readiness/v2-004/evidence/migration-authority/
  candidates/<NEW_SOURCE_CANDIDATE>/implementation/
    authority.json
    migration.json
    integration.json
    verification-commands.json
  candidates/<NEW_SOURCE_CANDIDATE>/review/
    review.md
    finding-resolution.json
    integration.json
    verification-commands.json
```

Commit order is exact:

1. forward source/config/test/runbook candidate;
2. implementation-evidence commit containing only its four candidate-addressed
   implementation artifacts;
3. review-evidence commit containing only its four candidate-addressed review
   artifacts.

Every generated implementation artifact binds `NEW_SOURCE_CANDIDATE`.
Implementation verification hashes the other three implementation artifacts.
Review `verification-commands.json` provides the chain-level binding to both
`NEW_SOURCE_CANDIDATE` and the implementation-evidence commit and hashes all
implementation artifacts plus the three other review artifacts. The copied
review `integration.json` remains byte-identical to the implementation report
and retains its candidate-only schema; it is not edited to invent a second
binding. A source, config, test, spec, plan, or runbook change after candidate
creation invalidates all replacement evidence. Do not delete or modify old
evidence to make a gate pass.

## Coverage Matrix

| Required outcome | Owning plan |
| --- | --- |
| all non-system schema owner/ACL inventory | 11 |
| non-public additive schema/relation rejection | 11 |
| all `pg_default_acl` inventory and non-owner rejection | 11 |
| explicit temp-schema-last path and hostile proof | 11 |
| V2-012 five-test restoration/private exact head | 12 |
| V2-029 production preflight owner decision | 13 |
| V2-071 bounded fixture owner decision | 14 |
| synthetic-test and V2-033 narrow decisions | 15 |
| real Commerce/Security/SRE acceptances | 15, before 11 |
| old-chain invalidation and replacement candidate/evidence | 15 |
| final Terra/Luna reviews and scoped verdict | 15 |
| trusted staging/rollback | inherited global blocker; not repaired here |
| V2-068 consumer acceptance | future full-spec gate; not repaired here |

## Completion Boundary

This plan set is complete only when its planning documents have passed
independent Terra/Luna review, required docs/spec/hash/diff gates, and a scoped
planning commit. Execution completion later requires Plans 11–15, real owner
acceptance, focused cloud verification, replacement evidence, and review-clean
commits.

Neither planning completion nor later Plans 11–15 completion is a claim that
V2-004 overall is implemented, merge-ready, or production-ready. Trusted
staging/rollback remains `inherited_global`; V2-068 remains a
`future_full_spec_gate`.
