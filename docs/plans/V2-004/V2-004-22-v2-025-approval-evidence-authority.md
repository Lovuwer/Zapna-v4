# V2-004 V2-025 Approval-Evidence Migration Authority Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use
> `superpowers:executing-plans` to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Extend the accepted V2-004 catalog migration authority to the existing
`public.catalog_publish_approval_evidence` relation so the V2-025 Plan 02
migration can add approval-bound columns through the owner-switching runner.

**Architecture:** Reuse the existing V2-004 catalog cutover module. Add the
approval-evidence relation to its closed relation inventory and add one exact
adoption phase for databases where the previously accepted three catalog
relations are already `zapna_core_owner`-owned while approval evidence remains
application-owned. Preserve forced RLS, policy bytes, empty column ACLs, and
grant runtime only the existing non-grantable `SELECT,INSERT,UPDATE` matrix.

**Tech Stack:** Go 1.26, PostgreSQL 16.8 catalog inspection, forced RLS, the
existing V2-004 authority cutover, and the dedicated integration database
fixture.

---

## Authority and current-state proof

- Base: `a55222191fd4cfd5d0256c23b20837ce8d0981f9`.
- `services/core/migrations/202607090024_v2_024_catalog_core.sql` creates
  `public.catalog_publish_approval_evidence` before the accepted V2-004 cutover
  boundary `202607190050`, with forced RLS and the
  `catalog_publish_approval_evidence_tenant_isolation` policy.
- `services/core/internal/catalog/postgres_store.go` reads the relation for the
  current V2-024 approval verifier; the relation is not speculative.
- The accepted catalog authority evidence at
  `docs/release/production-readiness/v2-004/evidence/catalog-migration-ownership/verification-commands.json`
  adopts only `product`, `listing`, and `catalog_publish_ledger`.
- Therefore an already-cut-over database has an exact, expected mixed state:
  the prior three relations are owner-owned and approval evidence remains
  application-owned. Blindly adding a fourth allowlist member would reject that
  applied state. One closed additive adoption phase is required.

## Owned files

- `docs/plans/V2-004/V2-004-00-plan-index.md`
- `docs/plans/V2-004/V2-004-22-v2-025-approval-evidence-authority.md`
- `services/core/internal/databasemigrate/authority.go`
- `services/core/internal/databasemigrate/authority_test.go`
- `services/core/internal/databasemigrate/authority_integration_test.go`

Do not edit V2-025 product files, migrations, V2-024 migration bytes,
`scripts/repo/db-gate.ts`, runtime routes, OpenAPI, generated clients, or
production data.

## Task 1: Record the exact prerequisite

- [ ] Add this plan and link it from `V2-004-00-plan-index.md`.
- [ ] Record that this is a bounded foundation prerequisite, not V2-025 product
  behavior or a production-readiness approval.
- [ ] Keep the V2-025 worktree unchanged until this prerequisite is verified,
  independently reviewed, committed, and merged.

## Task 2: RED the closed relation inventory and applied-state adoption

- [ ] Add
  `TestV2025ApprovalEvidenceUsesCatalogMigrationAuthority` to
  `authority_test.go`. It must require
  `catalog_publish_approval_evidence` in the closed catalog cutover inventory.
- [ ] Add
  `TestAuthorityCutoverAdoptsV2025ApprovalEvidenceAuthority` to
  `authority_integration_test.go`. Start from a cut-over fixture, restore only
  approval evidence to the application-owned/no-runtime-ACL state, rerun
  cutover, and require owner ownership plus exact runtime
  `SELECT,INSERT,UPDATE`.
- [ ] Extend the existing owner-switching DDL probe to alter approval evidence
  inside a rolled-back transaction.
- [ ] On the cloud worker, apply the test-only patch to the immutable base and
  run:

```powershell
Push-Location services/core
go test ./internal/databasemigrate -run '^TestV2025ApprovalEvidenceUsesCatalogMigrationAuthority$' -count=1
$unitCode=$LASTEXITCODE
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
go test -tags=integration -p=1 ./internal/databasemigrate -run '^TestAuthorityCutoverAdoptsV2025ApprovalEvidenceAuthority$' -count=1
$integrationCode=$LASTEXITCODE
Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB
Pop-Location
if ($unitCode -eq 0 -or $integrationCode -eq 0) { exit 1 }
```

Expected: both commands fail only because approval evidence is not yet in the
closed authority inventory/adopted ownership set.

## Task 3: GREEN the existing V2-004 authority module

- [ ] Add `catalog_publish_approval_evidence` to
  `catalogMigrationCutoverRelations`.
- [ ] Add one exact prior-state phase: core, registries, V2-033 inventory, and
  the previously accepted catalog relations are owner-owned; only approval
  evidence is application-owned. Reject every other partial or mixed state.
- [ ] Preserve the exact historical V2-033-adoption and registry-readoption
  phases by treating approval evidence as application-owned in those states;
  the relation did not belong to their already-accepted catalog inventory.
- [ ] Reuse the existing catalog relation validation and ownership loop. The
  legacy side requires the application owner, forced RLS, empty relation ACL,
  and empty column ACL. The adopted side requires `zapna_core_owner`, forced
  RLS, empty column ACL, and non-grantable runtime
  `SELECT,INSERT,UPDATE`.
- [ ] Add the relation to the exact migration snapshot and unmanaged-authority
  inventories. Do not add a new role, grant, migration runner, or callback.
- [ ] Preserve the pre/post catalog security hash so ownership adoption cannot
  change RLS, policy, or column-ACL bytes.

## Task 4: Focused cloud verification

- [ ] From the repository root, run through `zapna-cloud-worker`:

```powershell
Push-Location services/core
go test ./internal/databasemigrate -count=1
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
go test -tags=integration -p=1 ./internal/databasemigrate -run '^TestAuthorityCutover(AdoptsHistoricalCatalogMigrationOwnership|AdoptsV2025ApprovalEvidenceAuthority|RejectsCatalogColumnACLAndRetries|RollsBackEveryMutationClassAndRetries|RejectsHostilePreflightWithoutMutation)$' -count=1
$code=$LASTEXITCODE
Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB
Pop-Location
if ($code -ne 0) { exit $code }
```

Require `ZAPNA_AUTHORITY_TEST_CLUSTER_URL`, zero selected skips, exact
command/exit/test-count/duration evidence, and disposable database cleanup.

- [ ] Run locally:

```powershell
git diff --check
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git status --short
```

- [ ] Obtain independent `gpt-5.6-luna` review at reasoning effort `max` for
  ownership, RLS/ACL, applied-state adoption, rollback, and hostile
  partial-state behavior. Do not route this review to Terra,
  `codex-auto-review`, or a different Luna effort. Repair only reproduced P0-P2
  findings and rerun the focused worker commands.

## Acceptance

- [ ] Exact legacy, exact already-adopted, and exact prior-three-relation
  cutover states converge transactionally.
- [ ] Partial/mixed ownership, relation ACL drift, column ACL drift, disabled or
  unforced RLS, and policy drift fail before mutation.
- [ ] Runtime receives only non-grantable `SELECT,INSERT,UPDATE`; migrator,
  application login, `PUBLIC`, and unknown roles receive no direct authority.
- [ ] Existing approval rows and RLS/policy bytes remain unchanged.
- [ ] V2-025 Plan 02 remains blocked until this prerequisite commit is reviewed
  and merged.
