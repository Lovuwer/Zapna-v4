# V2-025 Tenant-Scoped Decision Coordinate Resolver Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`,
> `ponytail` at `full`, `test-driven-development`, the relevant Go/PostgreSQL
> security skills, and `verification-before-completion`. Steps use checkbox
> (`- [ ]`) syntax.

**Goal:** Give the V2-050 decision and identity-binding routes a product-owned,
tenant-scoped typed handoff from their public `decision_id` to exactly one
`import_run_id`/`staged_row_id` pair, while making duplicate, mismatched, and
cross-scope coordinates fail closed without adding another persistence or API
authority.

**Architecture:** `catalogimport` validates the trusted scope and decision
write capability, reads all rows for the public decision ID through one
V2-025-owned SQLC query, and returns a closed `ScopedDecisionCoordinate` value
only when exactly one internally consistent row exists. The V2-050 Plans 11/12
adapters call that exact product port for both decision and identity-binding
requests. Their body `import_run_id` and staged-row field are assertion-only:
each must match the resolved triple or the adapter returns concealed not-found;
the body never selects scope or replaces the resolver result. The product
transactions retain their accepted idempotency-before-lock order and recheck
the public ID/row pair while holding exact locks before mutation. No V2-050
code imports SQLC/pgx or queries product persistence, and no route, OpenAPI,
client, or migration is added by this slice.

**Tech Stack:** Go 1.26.4, pgx v5, SQLC, PostgreSQL 16.8, V2-004 tenant/RLS
transactions and idempotency, V2-026 capability/guard checks, and the existing
V2-025 catalog-import row-decision tables.

---

## Authority, preconditions, and ownership

- Owning specification: `docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md`.
- Planning base: `fd618a0c0de738fcf5bc28dc2b62c12d3588f444`.
- Frozen V2-050 consumer authority: commit
  `d4b1ceb103e23cb9588bb8e65da014946ce5350a`, Plan 11 blob
  `132c33b806322c73dd43d0d67e358ca7ba6ac49d`, and Plan 12 blob
  `454b4f757328deebadf6390b463f2f4627065af2`.
- The spec SHA-256 is the immutable value recorded in
  `docs/plans/V2-025/V2-025-00-current-plan-index.md`:
  `1e2280222f8782f181acff857fc52d2a469b3390bca70e28d37fdcf5bef45bdc`.
- Implementation may start only after accepted V2-025 Plans 01-04 and 07-11
  are ancestors of the candidate, their focused evidence is fresh, and the
  V2-004/V2-026 foundations remain the transaction, RLS, capability, guard,
  idempotency, audit, and problem authorities.
- The existing row-decision primary key is scoped by
  `(tenant_id, store_id, outlet_id, import_run_id, decision_id)` and therefore
  does not make `decision_id` globally unique. The resolver must inspect every
  matching row in the trusted store/outlet scope and must never use a first-row
  result.
- No new migration is authorized. The current V2-025 table, foreign keys, RLS,
  and immutable-ID trigger are sufficient; a future index or schema change
  requires a separate migration-owner plan.

### Foundation usage evidence

- Owning product/spec slice: V2-025 public decision-coordinate handoff.
- API/runtime/RLS/idempotency owner: V2-004; use `Scope`, `db.WithTenant`, and
  existing SQLC query patterns.
- Auth/capability/guard owner: V2-026; use `catalog.import.decision.write`
  and the existing validate guard with trusted actor/tenant membership.
- Public route/OpenAPI/generated-client owner: V2-050 Plans 11/12; they consume
  only the typed product method in their serialized Task 2 lane. The older
  V2-025 Plan 05 prose is not consumer authority.
- Release evidence owner: V2-001.
- Forbidden dependencies: V2-048 flags/SDKs, direct HTTP, a second catalog or
  decision store, client-selected tenant/store/outlet scope, and any alias
  based on staged-row order, SKU, barcode, source row, or display similarity.
- New foundation introduced: No.

## Frozen product contract

Create these closed types in
`services/core/internal/catalogimport/decision_resolver.go`:

```go
type ScopedDecisionCoordinate struct {
	DecisionID  string
	ImportRunID string
	StagedRowID string
}

type ScopedDecisionCoordinateResolver interface {
	ResolveScopedDecisionCoordinate(
		context.Context,
		trustedScope Scope,
		decisionID string,
	) (ScopedDecisionCoordinate, error)
}
```

`ScopedDecisionCoordinate` exposes only the canonical public decision ID and the
two product coordinates required by `DecisionCommand` and
`BindCatalogIdentityCommand`; it exposes no SQLC row, transaction, parse
payload, actor, source value, scope override, idempotency key, or raw error
detail. `Service` adds the same `ResolveScopedDecisionCoordinate` method so
both V2-050 adapters use the product interface without a type assertion or
persistence import. There is deliberately no query wrapper or caller-supplied
pair in this port.

Add stable errors with no scope facts:

```go
var (
	ErrDecisionCoordinateNotFound = errors.New("catalog_import.decision_not_found")
	ErrDecisionCoordinateCorrupt  = errors.New("catalog_import.decision_coordinate_corrupt")
)
```

The service normalizes the public `decisionID` after `guardedScope` has authenticated
the actor and checked `CapabilityDecisionWrite` plus `GuardedActionValidate`.
Missing rows, including a decision ID belonging to another tenant/store/outlet,
return `ErrDecisionCoordinateNotFound`; duplicate rows, missing parent facts,
parse-run mismatch, malformed persisted UUIDs, and any projection that cannot
prove one exact coordinate return `ErrDecisionCoordinateCorrupt`. Neither
error includes a count, ID, scope, or SQL detail.

Add `DecisionID string` to `DecisionCommand` as an optional identity binding.
The existing pair-only command remains valid for internal callers. A resolver
handoff command contains all three canonical values, and
`PostgresStore.Decide` locks the exact staged row for every resolver-bound
command and compares `DecisionID` with that locked row before changing any
decision, preview hash, identity binding, audit, or committing durable
idempotency state. The idempotency reservation already made inside the same
transaction must roll back on a mismatch. A non-empty ID with only one pair
member, a malformed ID, or a locked-row ID mismatch is rejected before product
mutation. Pair-only internal callers retain their existing behavior.

V2-050 Plans 11/12 consume the seam exactly as follows:

1. Build `catalogimport.Scope` only from the already authenticated trusted
   tenant/store/outlet and actor/request context.
2. Call `ResolveScopedDecisionCoordinate(ctx, trustedScope, decisionID)` with
   the route path's untrusted `decision_id`.
3. For `POST /v1/catalog-import/rows/{decision_id}`, require the body
   `import_run_id` and `staged_row_id` to equal the resolved
   `ImportRunID`/`StagedRowID`. For the frozen identity-binding body, the
   staged-row field is `selections.binding_row_id`; require that field and
   body `import_run_id` to equal the same resolved pair. These body values are
   consistency assertions only: they do not select a row, scope, or public
   ID. Any mismatch maps to concealed `ErrDecisionCoordinateNotFound` before
   the product command is called.
4. Copy the returned triple unchanged into one `DecisionCommand` or
   `BindCatalogIdentityCommand` (`Selections.BindingRowID` is the staged-row
   coordinate) and call that service once. The product lock recheck binds the
   command to the same public ID even if another transaction changes the
   surrounding decision set between the read and write.

Both V2-050 adapters map only `ErrDecisionCoordinateNotFound` to the existing
concealed `object.not_found` response and map
`ErrDecisionCoordinateCorrupt`/database failures to
`system.dependency_unready` without exposing resolver facts. They must not
query `catalog_import_row_decision`, import generated SQLC, infer an
`import_run_id`, or alias one decision ID to another row. A body-pair mismatch
is indistinguishable from a missing/cross-scope decision at this boundary.

## Owned files

- Create `services/core/internal/catalogimport/decision_resolver.go`.
- Create `services/core/internal/catalogimport/decision_resolver_test.go`.
- Create `services/core/internal/catalogimport/decision_resolver_postgres.go`.
- Create `services/core/internal/catalogimport/decision_resolver_postgres_test.go`.
- Create `services/core/internal/catalogimport/decision_resolver_postgres_integration_test.go`.
- Modify `services/core/internal/catalogimport/service.go` only to expose the
  typed resolver on `Service` and its guarded delegation.
- Modify `services/core/internal/catalogimport/decisions.go` only for the
  `DecisionCommand.DecisionID` validation and exact target rules.
- Modify `services/core/internal/catalogimport/postgres.go` only for the
  decision request fingerprint and locked-row public-ID recheck.
- Modify `services/core/internal/db/queries/v2_025_catalog_import.sql` with
  the one read-only coordinate query below; this remains the V2-025 SQLC owner,
  not a V2-050 shared-contract edit.
- Regenerate `services/core/internal/db/queries_v2_025.go`.
- Create `services/core/internal/db/v2_025_decision_resolver_query_test.go`.

Do not modify `services/core/internal/api/**`,
`services/core/internal/httpserver/**`, `services/core/cmd/core/**`,
`packages/api-contracts/**`, `packages/api-client-ts/**`, any migration, V2-024
catalog code, V2-033 parser code, or V2-050 route/runtime files.

## Task 1: Freeze the typed port and RED/GREEN service boundary

**Files:** `decision_resolver.go`, `decision_resolver_test.go`,
`service.go`, and focused service tests.

- [ ] Add the exact types and sentinel errors above. Implement
  `workflowService.ResolveScopedDecisionCoordinate` by calling `guardedScope`
  with `GuardedActionValidate` and `CapabilityDecisionWrite`, normalizing the
  decision UUID, then delegating to a private
  `scopedDecisionCoordinateStore` interface. Do not call a repository when
  authorization, guard, or UUID validation fails.
- [ ] Add RED tests named
  `TestResolveScopedDecisionCoordinateRequiresCapabilityBeforeLookup`,
  `TestResolveScopedDecisionCoordinateRequiresValidateGuardBeforeLookup`,
  `TestResolveScopedDecisionCoordinateNormalizesUUIDAndReturnsTypedCoordinate`,
  `TestResolveScopedDecisionCoordinateRejectsInvalidDecisionID`, and
  `TestResolveScopedDecisionCoordinateReturnsStoreUnavailableWithoutResolver`.
  The recording store asserts the normalized trusted `Scope`, exact canonical
  decision ID, one delegation, and no extra fields.
- [ ] Add table-driven tests for wrong tenant, wrong store, and wrong outlet.
  Each returns only `ErrDecisionCoordinateNotFound`; assert that no scope
  value appears in `err.Error()` and that the product method never substitutes
  a caller-supplied pair.
- [ ] Add consumer-contract tests named
  `TestScopedDecisionCoordinateDecisionBodyPairMustMatch` and
  `TestScopedDecisionCoordinateIdentityBindingBodyPairMustMatch`. A decision
  body `import_run_id`/`staged_row_id` pair and the frozen identity-binding
  body `import_run_id`/`selections.binding_row_id` pair each accept only the
  resolver's exact triple; every mismatch returns concealed
  `ErrDecisionCoordinateNotFound`, and neither product command is called.
- [ ] Run the focused unit RED command through the cloud worker and confirm
  the new tests fail because the port is absent. Implement the minimum code,
  rerun the same command, and require selected count greater than zero, zero
  skips, and all tests passing.

The service method is a read-only product lookup, but it uses the mutation
capability/validate guard because its only consumer is the row-decision write
command. Emergency pause therefore blocks this lookup before any product read;
ordinary preview reads retain their existing behavior.

## Task 2: Add one SQLC query and a fail-closed adapter

**Files:** `services/core/internal/db/queries/v2_025_catalog_import.sql`,
`services/core/internal/db/queries_v2_025.go`,
`decision_resolver_postgres.go`, `decision_resolver_postgres_test.go`, and
`v2_025_decision_resolver_query_test.go`.

- [ ] Add this exact SQLC source:

```sql
-- name: ListCatalogImportDecisionCoordinates :many
SELECT decision.decision_id,
       decision.import_run_id,
       decision.staged_row_id,
       decision.parse_run_id,
       run.parse_run_id AS run_parse_run_id,
       staged.parse_run_id AS staged_parse_run_id
FROM public.catalog_import_row_decision AS decision
LEFT JOIN public.catalog_import_run AS run
  ON run.tenant_id = decision.tenant_id
 AND run.store_id = decision.store_id
 AND run.outlet_id = decision.outlet_id
 AND run.import_run_id = decision.import_run_id
LEFT JOIN public.stock_import_staged_row AS staged
  ON staged.tenant_id = decision.tenant_id
 AND staged.store_id = decision.store_id
 AND staged.outlet_id = decision.outlet_id
 AND staged.parse_run_id = decision.parse_run_id
 AND staged.staged_row_id = decision.staged_row_id
WHERE decision.tenant_id = @tenant_id::uuid
  AND decision.store_id = @store_id::uuid
  AND decision.outlet_id = @outlet_id::uuid
  AND decision.decision_id = @decision_id::uuid
ORDER BY decision.import_run_id, decision.staged_row_id;
```

  The query is read-only, has exact scope predicates on the decision and both
  joins, returns every matching generation, and deliberately leaves parent
  facts nullable so the adapter can classify a mismatch as corruption rather
  than silently treating it as not found. It must not use `LIMIT 1`,
  `SELECT *`, `FOR UPDATE`, mutation CTEs, or a client-selected run ID.
- [ ] Regenerate SQLC and implement
  `PostgresStore.ResolveScopedDecisionCoordinate` inside the existing
  `withTenant`
  read transaction. Convert every returned row into a private raw value,
  require exactly one row, require every UUID to be valid and canonical, and
  require `decision.parse_run_id == run.parse_run_id == staged.parse_run_id`.
  Zero rows return `ErrDecisionCoordinateNotFound`; more than one row or any
  failed equality/presence check returns `ErrDecisionCoordinateCorrupt`.
  Return only the three fields in `ScopedDecisionCoordinate`.
- [ ] Add adapter tests named
  `TestDecodeScopedDecisionCoordinateRejectsDuplicateRows`,
  `TestDecodeScopedDecisionCoordinateRejectsMissingParentFacts`,
  `TestDecodeScopedDecisionCoordinateRejectsParseRunMismatch`,
  `TestDecodeScopedDecisionCoordinateRejectsMalformedUUID`, and
  `TestDecodeScopedDecisionCoordinateReturnsOnlyCanonicalTriple`. Use explicit
  `pgtype.UUID{Valid:false}` and mismatched parent UUIDs; never make a test
  pass by selecting the first row.
- [ ] Add `TestV2025ScopedDecisionCoordinateQueryShape` that reads the SQL source and
  asserts the exact decision/run/staged scope predicates, decision-ID
  predicate, deterministic `ORDER BY`, and explicit projection. It must reject
  `LIMIT 1`, `FOR UPDATE`, `SELECT *`, `INSERT`, `UPDATE`, `DELETE`, raw
  `normalized_approved_json`, raw staged values, actor IDs, and idempotency
  columns. Assert the generated method
  `ListCatalogImportDecisionCoordinates` exists.

## Task 3: Bind the public ID through decision and identity-binding commands

**Files:** `services/core/internal/catalogimport/decisions.go`,
`services/core/internal/catalogimport/postgres.go`, and focused unit tests
covering the existing `BindCatalogIdentityCommand` shape.

- [ ] Add `DecisionID` normalization and target validation to
  `workflowService.Decide`: pair-only commands remain accepted; resolver
  handoffs require all three IDs; one missing pair member, malformed UUID, or
  empty target is an `ErrInvalidDomainValue` before the store call.
- [ ] Include a canonical target marker in the decision request fingerprint.
  Preserve existing pair-only hash bytes when `DecisionID` is empty; when it is
  present, append `decision_id:<canonical-id>` before candidate, observation,
  and reopen fields. Add
  `TestDecisionRequestHashBindsPublicDecisionID` proving two commands with the
  same pair but different public IDs cannot share a request hash, while two
  pair-only commands retain the existing hash.
- [ ] In `PostgresStore.Decide`, for every command with a non-empty
  `DecisionID`, call `LockCatalogImportDecisionByStagedRow` immediately after
  the import-run lock (including the non-reopen path; the reopen path reuses
  and rechecks the lock after its approved transition). Before
  `loadFullPreview` or any product preview/decision/identity/audit mutation,
  require `postgresUUIDString(locked.DecisionID) == command.DecisionID`. The
  idempotency reservation remains uncommitted until this check and must roll
  back on mismatch. Return `ErrDecisionCoordinateCorrupt` on mismatch; do not
  recompute, alias, or update the row. Add
  `TestDecisionCommandRejectsMismatchedPublicIDBeforeStore` and a PostgreSQL
  assertion that row version, decision, preview hash, identity binding, audit,
  and idempotency facts are unchanged after rejection.
- [ ] Keep internal pair-only callers working and do not expose `DecisionID`
  in `PreviewRow` JSON, run detail, OpenAPI, or generated-client output.
- [ ] Keep the existing `BindCatalogIdentityCommand` shape and its product
  lock/replay checks. The resolver handoff supplies `DecisionID`,
  `ImportRunID`, and the staged-row coordinate through
  `Selections.BindingRowID`; the V2-050 body pair must already have matched
  those values before the product command is called. Add
  `TestIdentityBindingHandoffRejectsMismatchedResolvedPair` and a PostgreSQL
  assertion that a mismatch is concealed before catalog identity allocation,
  binding, audit, or durable idempotency completion.

### Frozen transaction and lock order

Every mutation consumer preserves the accepted order; this resolver does not
move idempotency after locks or create a second transaction:

1. V2-026 authentication/capability/guard checks run before product lookup and
   before entering the mutation transaction.
2. Inside `withTenant`, `beginWorkflowMutation` reserves idempotency in the
   same transaction before any import-run or decision-row lock.
3. The product store locks the import run and exact staged/decision row in the
   existing stable order.
4. It compares the resolved public `DecisionID` and the exact pair before
   `loadFullPreview`, catalog identity work, audit, or other product mutation.
5. It performs the existing product mutation and completes durable idempotency,
   then commits once.

Any public-ID/pair mismatch returns an error that rolls back the entire tenant
transaction, including the idempotency reservation; no durable idempotency,
audit, identity-binding, preview, or decision fact may remain. Do not reorder
`beginWorkflowMutation` after locks to make this check earlier.

## Task 4: Prove scope, duplicate, and failure behavior on real PostgreSQL

**Files:** `decision_resolver_postgres_integration_test.go` and focused test
fixtures only.

- [ ] Seed one accepted parse run, import run, staged row, and decision row in
  tenant/store/outlet A. Resolve its decision ID with the exact A scope through
  `ResolveScopedDecisionCoordinate` and assert the canonical triple matches the
  inserted row. Exercise both the decision and identity-binding handoff
  builders with that same triple.
- [ ] Seed the same decision UUID in tenant B and in a different store/outlet.
  Resolve with A and assert the A row; resolve with a scope that cannot see A
  and assert `ErrDecisionCoordinateNotFound` with no A IDs in the error or
  result. This proves cross-tenant and cross-outlet concealment under forced
  RLS and explicit predicates.
- [ ] Seed two distinct import runs in one scope with the same decision UUID
  (the current scoped primary key permits this). Resolve that UUID and assert
  `ErrDecisionCoordinateCorrupt`, no coordinate result, and no arbitrary
  first-row behavior. Keep both rows unchanged.
- [ ] Exercise resolver handoffs followed by `Decide` and
  `BindCatalogIdentity` with a tampered public ID or body pair. Assert the
  locked-row comparison fails closed before any mutation and that the entire
  transaction rolls back its idempotency reservation, audit, preview,
  decision, and identity-binding facts. Verify the same idempotency key can be
  retried after rollback and that a successful replay returns the exact stored
  response without re-running product work.
- [ ] Add barrier-controlled concurrent tests for resolver/read versus each
  mutation consumer, stable import-run/row lock ordering, no deadlock, and
  retry after a transient serialization/dependency failure. The tests must
  prove no cross-run alias, no committed mismatch reservation, and no partial
  catalog identity allocation. Exercise context cancellation and a closed
  database dependency and assert the exact context/database error reaches the
  product boundary without leaking SQL or scope details.

## Task 5: Focused verification and immutable V2-050 handoff

- [ ] Run the following commands through the queue-owned
  `zapna-cloud-worker`. The worker must receive the exact candidate snapshot;
  `ZAPNA_AUTHORITY_TEST_CLUSTER_URL` is required for the integration block.

```powershell
& 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1' run -RemoteCommand @'
set -euo pipefail
cd /home/jtkongogle25_gmail_com/zapna-snapshots/v2025-decision-resolver-plan/services/core
go test -json ./internal/catalogimport ./internal/db -count=1 -run 'Test.*(ScopedDecisionCoordinate|DecisionCommand|IdentityBinding|V2025DecisionResolver)' | tee /tmp/v2025-decision-resolver-unit.jsonl
node -e 'const fs=require("fs");const e=fs.readFileSync("/tmp/v2025-decision-resolver-unit.jsonl","utf8").trim().split(/\n/).filter(Boolean).map(JSON.parse);const r=e.filter(x=>x.Action==="run"&&x.Test).length;const s=e.filter(x=>x.Action==="skip"&&x.Test).length;if(r===0||s!==0)process.exit(1);'
go vet ./internal/catalogimport
sha256sum internal/db/queries_v2_025.go > /tmp/v2025-decision-resolver-generated.before
docker run --rm -v "$PWD:/src" -w /src sqlc/sqlc:1.29.0@sha256:0de3f476fb9c11192b4dd5413c531512e9fc5b3ec3cce075b7d7b4709a0c3e58 generate -f sqlc.yaml
sha256sum internal/db/queries_v2_025.go > /tmp/v2025-decision-resolver-generated.first
docker run --rm -v "$PWD:/src" -w /src sqlc/sqlc:1.29.0@sha256:0de3f476fb9c11192b4dd5413c531512e9fc5b3ec3cce075b7d7b4709a0c3e58 generate -f sqlc.yaml
sha256sum internal/db/queries_v2_025.go > /tmp/v2025-decision-resolver-generated.second
diff -u /tmp/v2025-decision-resolver-generated.first /tmp/v2025-decision-resolver-generated.second
: "${ZAPNA_AUTHORITY_TEST_CLUSTER_URL:?ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required}"
export ZAPNA_REQUIRE_INTEGRATION_DB=1
go test -json -tags=integration -p=1 ./internal/catalogimport ./internal/db -count=1 -run 'Test.*(ScopedDecisionCoordinate|DecisionCommand|IdentityBinding).*Integration' | tee /tmp/v2025-decision-resolver-integration.jsonl
node -e 'const fs=require("fs");const e=fs.readFileSync("/tmp/v2025-decision-resolver-integration.jsonl","utf8").trim().split(/\n/).filter(Boolean).map(JSON.parse);const r=e.filter(x=>x.Action==="run"&&x.Test).length;const s=e.filter(x=>x.Action==="skip"&&x.Test).length;if(r===0||s!==0)process.exit(1);'
'@
```

  Record the worker job ID, remote snapshot SHA-256 manifest, every command's
  exit code, selected/pass/fail/skip counts, durations, SQLC second-run hash,
  and artifact paths. A missing worker, authority database, SQLC prerequisite,
  zero selected test, or selected skip blocks the implementation checkpoint.
  Local verification is limited to source inspection and `git diff --check`.
- [ ] Run local `git diff --check`; confirm `git status --short` contains only
  the owned resolver/query/test paths; and create one implementation commit
  containing no route, OpenAPI, client, migration, or unrelated generated-file
  changes. Record its exact SHA as `DECISION_RESOLVER_IMPLEMENTATION_SHA` in
  the handoff packet.
- [ ] After independent Plan 13 review returns `APPROVE_SLICE_SCOPE`, record
  the review evidence commit SHA as `DECISION_RESOLVER_REVIEW_SHA`. V2-050
  Plans 11/12 must consume both actual SHAs and prove each is an ancestor of
  their integration head with `git merge-base --is-ancestor`; any
  source/query/generated change creates a new implementation SHA and requires
  a fresh review SHA.

## Acceptance and stop boundary

- [ ] Authorized V2-050 decision and identity-binding callers obtain one typed
  triple from a public decision ID without importing product persistence or
  selecting scope from the request; both body pair assertions match or return
  concealed not-found.
- [ ] Missing/wrong-scope IDs are uniformly concealed; duplicate IDs,
  mismatched parent facts, malformed persisted rows, and tampered handoffs are
  fail-closed with no partial mutation.
- [ ] The resolver is read-only and transaction-safe; `Decide` performs the
  final locked identity check and binds the public ID into idempotency
  fingerprints when present.
- [ ] Unit, SQL-shape, and real-PostgreSQL tests are nonzero and zero-skip with
  fresh worker evidence; the generated query is twice stable.
- [ ] Stop before any V2-050 route, OpenAPI, generated-client, runtime,
  dashboard, migration, or production-readiness work. Plan 13 independently
  reviews this exact implementation candidate before V2-050 consumes it.
