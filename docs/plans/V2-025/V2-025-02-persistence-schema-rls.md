# V2-025 Persistence, Schema, And RLS Plan

**Goal:** Add the forward-only V2-025 workflow schema, generated queries, RLS,
and database-enforced linkage from a pending V2-025 apply ledger to exactly one
new V2-024 publish receipt.

**Architecture:** V2-025 state is additive. Existing V2-024 receipts and
approval evidence remain readable. New V2-025 apply rows use a nullable
legacy-safe link added to `catalog_publish_ledger`; a unique scoped foreign key
makes every new receipt belong to at most one V2-025 apply. A security-invoker
transition guard permits `catalog_apply_ledger.state='applied'` only when its
one linked receipt exists in the same transaction.

## Preconditions

- Plan 01 is merged and independently review-clean.
- Re-run the all-ref/worktree migration scan from Plan 00 and reserve the exact
  collision-free migration ID before creating SQL.
- Record V2-004 migration-authority status and current database owner/runtime
  ACL conventions. Missing dedicated migration authority blocks any global
  backfill; this migration performs no cross-tenant V2-068 backfill.
- Inspect the exact current V2-033 staged-row and V2-024 ledger keys on the
  immutable implementation base.

## Owned files

- `services/core/migrations/202607300025_v2_025_catalog_import_publish.sql`
- `services/core/internal/db/queries/v2_025_catalog_import.sql`
- `services/core/internal/db/queries_v2_025.go`
- `services/core/internal/db/v2_025_catalog_import_schema_test.go`
- `services/core/internal/db/v2_025_catalog_import_integration_test.go`
- the minimal SQLC manifest/config entry if generation requires it

Do not create V2-068 stock tables, edit old migration bytes, hand-edit
unrelated generated output, or add handler/runtime code.

## Forward schema

Create tenant/store/outlet-scoped tables:

1. `catalog_import_run`
   - composite primary key including `import_run_id`;
   - composite FK to V2-033 `stock_import_parse_run`;
   - optional mapping profile coordinate/version;
   - exact state, version, preview hash/summary counts, creator, approval
     identity/times, apply time, and immutable created timestamp;
   - legal transition/version/timestamp checks and immutable lineage.
2. `catalog_import_row_decision`
   - composite FK to run and V2-033 staged row;
   - one stable `decision_id` and one unique staged row per run;
   - decision, normalized approved JSON, validation errors, warnings,
     observation/provenance JSON and hash, reviewer, `row_version`, row hash;
   - JSON type/size limits, closed decision values, actor requirements, and
     immutable staged lineage.
3. `catalog_apply_ledger`
   - workflow authority keyed by scoped `apply_ledger_id`, unique import run;
   - `pending`, `applied`, `failed`, `repair_required`, `rolled_forward`;
   - approved preview/row/provenance hashes and row count;
   - source observation/provenance evidence, mutation/exception counts,
     before/after hashes, actor, version, timestamps;
   - pending rows have no publish outcome; applied rows require complete
     outcome fields.
4. `catalog_apply_recovery_evidence`
   - immutable tenant/store/outlet-scoped evidence keyed by
     `recovery_evidence_id`, with composite FK to the exact apply ledger/run;
   - binds prior ledger/run versions and state, closed classification
     `confirmed_rollback|ambiguous_or_mismatch|confirmed_committed`,
     protected-action audit reference/digest, actor, V2-004 idempotency
     attempt/fence coordinate digest, exact linked receipt/result fact digest
     when applicable, target transition, and database statement time;
   - contains no raw step-up proof, raw idempotency key, raw response, raw
     catalog/stock facts, secret, or cross-tenant identifier;
   - unique constraints prevent reuse for another ledger version, target
     transition, or attempt fence; update/delete are forbidden.

Extend `catalog_publish_approval_evidence` additively with nullable legacy-safe
V2-025 fields: import-run version, preview hash, approved decision-set hash,
provenance hash, and apply-ledger ID. New V2-025 writers require every field;
old V2-024 evidence remains valid only for the legacy default-off route.

Extend `catalog_publish_ledger` with nullable `apply_ledger_id`. Add a scoped
foreign key to `catalog_apply_ledger` and a partial unique index for non-null
links. New in-process V2-025 receipt insertion requires this value. Existing
receipts remain unchanged.

Add a security-invoker transition trigger on `catalog_apply_ledger` that:

- permits exactly this graph:
  `pending -> applied|failed|repair_required`,
  `failed -> pending|repair_required`,
  `repair_required -> pending|rolled_forward`, and no transition out of
  `applied|rolled_forward`;
- permits entry to `failed` only when a matching scoped immutable
  `confirmed_rollback` recovery-evidence row binds the locked prior
  ledger/run versions, attempt fence, protected action, target state, and
  proof that no linked receipt/domain effect exists;
- permits entry to `repair_required` only when a matching
  `ambiguous_or_mismatch` recovery-evidence row binds the same coordinates,
  never from a transport timeout alone;
- permits `failed|repair_required -> pending` only through Plan 04's protected
  `RepairApply`, with a matching scoped `confirmed_rollback` evidence row,
  expected ledger/run versions, a new V2-004 attempt fence, unchanged
  approval/preview/row/provenance hashes, and proof that no linked
  receipt/domain effect exists;
- permits `repair_required -> rolled_forward` only after exact linked receipt,
  domain hashes/counts, audit, and stored-response agreement proves the atomic
  transaction committed and a matching `confirmed_committed` evidence row
  binds those fact digests; it may fill only missing V2-025 workflow metadata;
- increments version exactly once;
- on entry to `applied`, verifies exactly one scoped V2-024 receipt links the
  apply ledger and its source run, actors, approved count, before/after hashes,
  and mutation counts agree;
- forbids changing applied identity/evidence;
- reveals no cross-tenant existence.

## RLS, ACL, and indexing

- Enable and force RLS on every new table using the established
  `app.tenant_id` policy pattern.
- Use exact composite tenant/store/outlet FKs; never rely on a UUID alone.
- Add bounded indexes for run listing/state, stable preview paging, staged-row
  lookup, active approval, pending apply, and receipt lookup.
- Use the current V2-004 owner/runtime ACL pattern. No blanket grants,
  `SECURITY DEFINER`, bypass-RLS runtime, tenant registry, or maintenance API.
- Destructive down is unsupported; Goose down must fail clearly or remove only
  objects proven unused in disposable tests according to repository policy.

## Generated query surface

Generate typed queries for:

- create/lock/read/transition import run with expected version;
- page staged rows and decisions in stable order;
- upsert a decision with expected row version before approval;
- lock current approval plus pending apply ledger;
- insert/revoke/supersede approval evidence;
- create pending apply ledger in the approval transaction;
- read exact approved rows and all approval-bound hashes;
- insert/link/read apply outcome without raw cross-package SQL.
- CAS a pending ledger into `failed|repair_required` with exact expected
  version and durable outcome classification;
- CAS `failed|repair_required` back to `pending` with a new attempt fence while
  freezing all approved evidence;
- CAS `repair_required` to `rolled_forward` only with the exact linked
  receipt/reconciliation proof.
- insert/read the immutable recovery-evidence row and perform the transition
  CAS in the same caller-owned transaction; transition queries require the
  exact `recovery_evidence_id` and matching scoped/version/fence coordinates.

Every mutation query includes tenant/store/outlet coordinates. Queries used by
Plan 04 accept the caller-owned transaction through generated query binding;
they do not begin or commit.

## TDD and migration gates

1. RED/GREEN fresh migration and schema contract tests.
2. RED/GREEN wrong-tenant, wrong-store/outlet, missing tenant, and owner-bypass
   denial using at least two tenants.
3. RED/GREEN every legal/illegal state and expected-version transition.
4. RED/GREEN duplicate staged decision, duplicate apply, and one-to-one receipt
   enforcement.
5. RED/GREEN applied-without-receipt, mismatched hashes/counts/actors, rollback,
   and same-transaction receipt-plus-transition.
6. RED/GREEN JSON shape/size, actor separation, hash shape, timestamp, and
   immutable evidence constraints.
7. RED/GREEN failed/repair-required entry authority, protected fenced recovery
   to pending, rolled-forward reconciliation, stale CAS, wrong-tenant denial,
   and proof that applied/rolled-forward are terminal.
8. RED/GREEN missing/forged/stale/reused/cross-tenant recovery evidence,
   mismatched protected-action/attempt fence/receipt digest, concurrent fences,
   direct transition-query bypass attempts, and evidence immutability.
9. Run SQLC generation, then prove a second generation produces no diff.

## Verification

Run these exact commands from repository root through
`zapna-cloud-worker`, passing each complete block as
`& 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1' run -RemoteCommand '<block>'`:

```powershell
corepack pnpm db:migration:check --report json --spec V2-025
Push-Location services/core; sqlc generate; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; $env:ZAPNA_REQUIRE_INTEGRATION_DB='1'; go test -tags=integration -p=1 -count=1 -v ./internal/db -run '^TestV2025(CatalogImportSchema|CatalogImportRLS|CatalogImportMigration|CatalogImportRollback|CatalogApplyLedger)$'; $code=$LASTEXITCODE; Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB; Pop-Location; if ($code -ne 0) { exit $code }
```

Require `ZAPNA_AUTHORITY_TEST_CLUSTER_URL`. Run `sqlc generate` a second time
and require no diff. Apply the migration from both a clean database and the
latest accepted pre-migration fixture in the selected integration test; inject
rollback/retry there and prove existing V2-024 receipt bytes are unchanged.
Zero selected tests or any selected skip blocks completion. Record cwd, exact
exits, selected/pass/fail/skip counts, durations, migration/SQLC report paths,
and disposable-resource cleanup. Run `git diff --check` locally.

A missing integration database or migration authority blocks completion.
