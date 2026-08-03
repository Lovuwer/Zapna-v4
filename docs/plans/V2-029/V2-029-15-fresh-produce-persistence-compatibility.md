# V2-029 Fresh-Produce Persistence Compatibility Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development`
> (recommended) or `executing-plans` to implement this plan task-by-task. Steps
> use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the existing forced-RLS V2-029 persistence and generated query
module store, claim, complete, recover, and return clean
`fresh_produce_sheet` uploads without changing any public route or client
contract.

**Architecture:** One additive owner migration widens the existing upload-kind
and guard-key constraints. The canonical `v2_029_uploads.sql` source remains
the sole query authority and is regenerated through the existing pinned
`sqlc.v2_029.yaml` pipeline. Existing tables, safe projections, worker
eligibility/fencing, and RLS policies are reused unchanged.

**Tech Stack:** Postgres 16.8, goose v3, pgx v5, SQLC 1.30.0, Go 1.26.4,
existing V2-004 migration authority, and V2-029 DB gates.

---

## Source Inputs And Prerequisites

- Normative spec: `docs/specs/V2-029-upload-service.md`.
- Coordinator program: `docs/plans/phase1-execution-program.md`, especially
  Waves 3 and 10 plus shared-file reservations.
- Accepted persistence plan:
  `docs/plans/V2-029/V2-029-02-upload-schema-rls-queries.md`.
- Product contract:
  `docs/plans/V2-029/V2-029-14-fresh-produce-product-compatibility.md`.
- Start only after Plan 14 is merged/review-clean on the assigned integration
  base, which transitively contains the accepted V2-004 idempotency follow-up,
  and after a fresh global migration-ID/applied-state scan.

## Foundation Usage Evidence

- Owning product/spec slice: V2-029 fresh-produce persistence compatibility.
- Migration/RLS/runtime owner: V2-004; use the reviewed owner-migration
  authority and existing forced-RLS transaction helpers.
- Auth/capability/audit owner: V2-026; no auth record changes.
- OpenAPI/generated-client owner: V2-050; no route or contract changes.
- Release evidence owner: V2-001 plus V2-029 Plans 08/09.
- Forbidden/deferred specs considered: V2-048, new upload tables, a parallel
  SQL query source, parser/import persistence, and global platform discovery
  remain excluded.
- New foundation introduced: No.

## Mandatory Worker Skills

- [x] Use Ponytail at `full`, `test-driven-development`,
  `systematic-debugging`, `verification-before-completion`, and
  `requesting-code-review`.
- [x] Read `docs/agent-guides/model-orchestration.md` before dispatch or review,
  use `zapna-slice-review-verdict`, and use `zapna-cloud-worker` for every
  build/test/migration/diagnostic command.
- [x] Treat forced RLS, migration rollback, and lease fencing as security
  boundaries; a missing integration database is a blocker, not a skip.

## Reserved Migration And Ownership

- Reserve
  `services/core/migrations/202607260029_v2_029_fresh_produce_sheet.sql`.
- The implementation owner must rerun a full migration filename/identifier and
  applied-state scan immediately before creating the file and immediately
  before merge. Any collision or already-applied unknown migration blocks the
  slice and requires coordinator reassignment; do not rename silently.
- This plan owns:
  - the one additive migration;
  - `services/core/internal/db/queries/v2_029_uploads.sql`;
  - regenerated `services/core/internal/db/v2029sqlc/**`;
  - direct V2-029 DB and Postgres adapter integration tests;
  - V2-029 sections of `scripts/repo/db-gate.ts` and its tests.
- This plan does not own public/internal route registry migrations, API
  contracts, `cmd/core`, shared jobs/observability, generated clients, or
  release evidence.

### Execution Ownership Expansion

The coordinator explicitly authorized this execution branch to close the
bounded V2-004 migration-authority gap in the same lane. Governed migration
could not alter `upload_object` or `upload_guard_policy` after cutover because
those two existing V2-029 tables remained application-owned.

This expansion is limited to
`services/core/internal/databasemigrate/authority.go`, its direct unit and
integration tests, and the existing
`services/core/internal/db/rls_integration_test.go` fixture path resolution
required by the authority API's absolute-path contract. Cutover transfers only those two tables to
`zapna_core_owner`, grants only runtime CRUD to `zapna_core_runtime`, preserves
forced RLS and the exact tenant-isolation policies, and verifies the policy
fingerprint is unchanged. It adds no table, role, blanket grant, bypass,
parallel migration authority, or shared OpenAPI/generated-client/runtime work.

## Fixed Persistence Contract

| Concern | Required behavior |
| --- | --- |
| Upload constraint | `upload_object_kind_check` permits exactly `stock_sheet`, `fresh_produce_sheet`, and `product_image`. |
| Guard constraint | `upload_guard_policy_guard_key_check` permits the existing five keys plus `uploads.fresh_produce_sheet.enabled`. |
| Existing rows | The migration is expand-only and preserves every row, key, RLS policy, index, foreign key, state, lease, audit, and sealed reference. |
| Ready sheet query | `GetV2029CleanStockSheetReadiness` accepts exactly the two sheet kinds and retains exact tenant/store/outlet/upload, ready, clean, and complete predicates. |
| Complete processing | `CompleteV2029UploadProcessing` permits either sheet kind without variants; product images still require exactly three variants. |
| Worker discovery | Existing durable state/lease predicate remains the only queue authority and treats fresh rows identically to stock rows. |
| Recovery | Existing scoped inventory/export/restore queries return fresh rows without widening tenant or platform authority. |

## Tasks

### Task 1: Reserve And Gate The Additive Migration

- [x] Run and record the global migration filename/identifier/applied-state scan.
  Require the reserved identifier to be unused.
- [x] Add failing DB-gate mutation tests that require the exact three-kind and
  six-guard-key sets and reject missing fresh, unknown extra kinds/keys,
  rewritten historical migration authority, constraint removal without
  replacement, or a non-forced-RLS parallel table.
- [x] Run RED:

```powershell
node --experimental-strip-types --test --test-name-pattern "V2-029.*fresh|fresh.*V2-029" scripts/repo/db-gate.test.mjs
```

Expected: nonzero because the additive migration and widened verifier contract
do not exist.

- [x] Create the additive migration. Drop and recreate only
  `upload_object_kind_check` and `upload_guard_policy_guard_key_check` with the
  exact widened sets. Do not edit `202607100029_v2_029_uploads.sql`, create a
  new table, seed tenant/store/outlet IDs, or change RLS/policies.
- [x] Add rollback SQL only when it can prove no fresh rows or guard rows exist;
  otherwise fail rollback closed with a clear operator error rather than
  deleting or coercing data.

### Task 2: Widen The Canonical Queries And Regenerate SQLC

- [x] Add failing static/query tests for clean fresh readiness and fenced
  processing completion.
- [x] Change only the canonical SQL:
  - `kind = 'stock_sheet'` in clean-sheet readiness becomes the exact
    two-sheet-kind predicate;
  - the sheet arm of `CompleteV2029UploadProcessing` accepts the same exact two
    kinds;
  - product-image variant requirements stay unchanged.
- [x] Inspect every kind predicate in the canonical source. Widen only
  sheet-generic operations; keep product-image variant, blocked-policy, and
  image-readiness predicates product-image-only.
- [x] Regenerate through the existing pinned owner:

```powershell
Push-Location services/core
docker run --rm -v "${PWD}:/src" -w /src sqlc/sqlc:1.30.0 generate -f sqlc.v2_029.yaml
$code = $LASTEXITCODE
Pop-Location
exit $code
```

- [x] Prove `services/core/internal/db/queries_v2_029.go` remains alias-only,
  `services/core/sqlc.yaml` does not acquire V2-029 ownership, and committed
  generated output exactly matches clean regeneration.

### Task 3: Prove Forced-RLS And Worker/Recovery Behavior

- [x] Add real-Postgres tests that create one fresh upload under tenant A and
  prove no-context, tenant B, wrong-store, and wrong-outlet reads/claims fail.
- [x] Cover the complete lifecycle: requested insert, guard snapshot with fresh
  enabled, finalize facts, scan queue, fenced claim, scan-clean processing,
  ready completion without variants, clean readiness, safe metadata, and
  storage-reference inventory.
- [x] Prove stock/fresh/image rows can coexist with the same checksum without a
  global dedup uniqueness constraint.
- [x] Prove missing fresh guard uses the compiled default off, a scoped fresh
  guard row does not enable stock, duplicate/malformed/unknown rows fail closed,
  and ordinary tenant access cannot read sealed references or support bindings.
- [x] Cover scanner retry, expired lease takeover, stale-fence rejection,
  recovery export/restore query adapters, and product-image variant lineage
  unchanged.
- [x] Add down-migration tests for both the empty-compatible case and the
  fail-closed case with at least one fresh upload or guard row.

### Task 4: Run Focused Cloud Verification

- [x] Run only these commands through `zapna-cloud-worker`, using a fresh
  disposable Postgres database:

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
if (!$env:ZAPNA_TEST_DATABASE_URL) { throw 'ZAPNA_TEST_DATABASE_URL is required; focused integration tests must not skip' }
$env:ZAPNA_REQUIRE_INTEGRATION_DB = '1'
Invoke-CheckedNative { node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/db-gate.test.mjs }
Invoke-CheckedNative { corepack pnpm db:migration:check --report json --spec V2-029 }
Invoke-CheckedNative { corepack pnpm db:v2-029:sqlc:verify }
Push-Location services/core
& docker run --rm -v "${PWD}:/src" -w /src sqlc/sqlc:1.30.0 vet -f sqlc.v2_029.yaml
$code = $LASTEXITCODE
if ($code -eq 0) { & go test ./internal/db ./internal/uploads -run "TestV2029.*FreshProduce|TestFreshProduce.*Postgres|TestV2029Upload.*RLS|TestV2029UploadLeaseRecoveryAndFencing" -count=1; $code = $LASTEXITCODE }
if ($code -eq 0) { & go test -tags=integration ./internal/db ./internal/uploads -run "TestV2029.*FreshProduce|TestFreshProduce.*Postgres|TestV2029Upload.*RLS|TestV2029UploadLeaseRecoveryAndFencing" -count=1; $code = $LASTEXITCODE }
Pop-Location
exit $code
```

Expected: every command exits `0`; SQLC drift is empty; the focused integration
tests run rather than skip; DB-gate JSON reports the exact three kinds and six
guards.

- [x] Run local `git diff --check` and a scoped diff inspection.
- [x] Record exact commands, exits, summary, database fixture identity in
  bounded form, and cloud artifact paths.

### Task 5: Independent Review And Handoff

- [x] Obtain independent Luna xhigh review for migration safety, forced RLS,
  tenant/store/outlet isolation, worker fencing/retry, constraint rollback,
  recovery, SQLC drift, and test executability.
- [x] Obtain independent Terra xhigh review for V2-004 migration authority,
  single query-source ownership, spec alignment, and the Plan 16 boundary.
- [x] Prove or reproduce each proposed P0-P2 finding, repair confirmed findings
  minimally, rerun affected verification, and obtain fresh review until no
  valid material finding remains.
- [x] Commit only the reviewed migration/query/generated/test/gate files. Do not
  merge, push, rebase, or regenerate API clients in this slice unless the
  coordinator invocation explicitly authorizes that action.

## Acceptance Criteria

- [x] Existing V2-029 tables and forced-RLS policies remain the sole persistence
  authority.
- [x] Exactly three upload kinds and six guard keys can persist.
- [x] Clean fresh sheets use the same scoped readiness, worker, and recovery
  queries as ordinary stock sheets.
- [x] Product-image variant lineage and blocked-policy constraints are unchanged.
- [x] Migration rollback never destroys or coerces fresh data.
- [x] No route, capability, OpenAPI, generated client, shared runtime, parser,
  catalog, upload provider, or V2-048 behavior is added.
- [x] Slice verdict may be `APPROVE_SLICE_SCOPE`; production readiness remains
  `BLOCK_NOT_PRODUCTION_READY` pending Plan 16, Plan 08 live evidence, and
  Plan 09 review. V2-033 Plans 22-32 compatibility has landed and is not a
  remaining blocker.
