# V2-013 Import Control Room Action Contract Constructibility Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use
> `subagent-driven-development` or `executing-plans` to implement this plan
> task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make every server-owned upload-to-publish transition required by
`/operator/imports` constructible from generated responses without guessing a
parse version, row-decision ID, mapping profile, apply hash, or repair fact.

**Architecture:** Repair facts at their existing owners, then regenerate once.
V2-033 publishes its persisted parse version and resolves only the source
columns named by an accepted profile inside the caller transaction. V2-035
supplies an in-transaction active-profile read seam and a tenant-scoped public
profile read needed for restart-safe operator work. V2-025 composes those owner
seams to build trusted candidates. V2-025 exposes a separate tenant-scoped row
action-coordinate read and
opaque apply/repair coordinates through its existing run-detail response.
V2-050 owns the additive route/OpenAPI/generated-client/runtime integration;
V2-013 consumes the generated facts behind its route-local controller.

**Tech Stack:** Go 1.26.4, PostgreSQL 16.8, SQLC 1.29.0, Huma/OpenAPI 3.1,
generated TypeScript client, Next 15.5.21, React 19.1.0.

---

## Authority, evidence, and stop boundary

- Owning consumer: V2-013 Plan 02, bounded `/operator/imports` only.
- Product owners: V2-033 parse versions, V2-035 mapping profiles, V2-025
  validate/preview/decision/approve/apply/repair, V2-026 capabilities and
  step-up, V2-050 routes/OpenAPI/generated clients/runtime.
- Exact base: `d63696b0800dc2ef173869e1aa18713a6177ea29`.
- The existing V2-025 Plan 12 mutation resolver remains unchanged. A separate
  read resolves the already-public mutation coordinate from the preview's safe
  `(import_run_id, staged_row_id)` pair; it does not expose `decision_id` in
  preview/run JSON and does not weaken the body-pair assertion, locked-row
  recheck, idempotency ordering, RLS, or concealment rules.
- No new table, persistence authority, API namespace, capability, or state
  machine is authorized. One V2-033 forward-only migration may add only the
  fixed requested-source-value function/ACL described below; it must not grant
  the runtime role direct `raw_values_json` column access or weaken the
  existing elevated raw-reader. Two read-only routes are authorized: the V2-035
  public profile read and the V2-025 row action-coordinate read. Their V2-050
  registry rows share one forward-only migration whose filename is not
  guessed here: Task 4 must complete the V2-050 Plan 11 allocator/ref/
  worktree/applied-state scan and use the approved reserved path.
- No V2-048 dependency, V2-024 Plan 12B cutover, internal HTTP, nested
  transaction, generated-file hand edit, browser-derived hash/ID/version,
  provider prompt/response exposure, or production data operation is allowed.
- V2-024 external cutover evidence remains `BLOCK_NOT_PRODUCTION_READY` and
  does not block this bounded milestone.

## Frozen additive contract

### V2-033 parse version

`ImportParseRunCreated` and `ImportParseRunSummary` add required
`version: integer >= 1`. `ParseRunCreateResult` returns the persisted initial
version and `parseRunSummaryFromDB` copies `GetImportParseRunV2Row.Version`
after rejecting non-positive values. V2-013 uses this value for V2-025 create
and validate and never substitutes `1`. This publishes the existing persisted
column and invariant from the accepted
`202607110033_v2_033_import_parser.sql`; it adds no schema or migration.

### V2-035 active-profile transaction seam

Add a mapping-owned read-only session:

```go
type ActiveProfileCoordinate struct {
	ProfileID     string
	ProfileVersion int64
	ImportKind    importparser.ImportKind
	FieldMap      map[TargetField]string
}

type ActiveProfileReadSession interface {
	ReadActiveProfile(
		context.Context,
		RequestContext,
		importparser.ImportKind,
		string,
		int64,
	) (ActiveProfileCoordinate, error)
}
```

The PostgreSQL adapter is created over the caller-owned `db.DBTX`; it does not
start or commit a transaction. It requires the exact trusted tenant/store/
outlet, import kind, profile ID and profile version, and returns only an active
profile. Missing, revoked, wrong-kind, wrong-version, wrong-scope, duplicate,
or malformed profiles fail closed without returning field-map fragments.

V2-025 injects that mapping-owned session factory into its existing
`PostgresStore`. During `Validate`, after the existing tenant transaction and
run lock, it reads the exact persisted profile.

The existing V2-035 product `ProfileService.Profile` also receives a public
bearer route:

```text
GET /v1/mapping/profiles/{mapping_profile_id}
operationId: getMappingProfile
capability: mapping.profile.read
guard: none (safe read remains available while creation/activation is stopped)
idempotency: none
step-up: none
```

It uses the trusted bearer tenant/store/outlet scope, conceals wrong-scope
absence, returns the existing closed `MappingProfileEnvelope`, and exposes no
provider body, prompt, raw row, actor, approval proof, or persistence detail.
The existing internal service-token profile route remains unchanged.

### V2-033 approved source-value transaction seam

V2-033 adds a caller-transaction read session that accepts the trusted
tenant/store/outlet/parse-run coordinate plus the deduplicated `column:N`
references from that already-validated active profile. The ordinary runtime
role intentionally lacks direct `raw_values_json` SELECT. Therefore its SQLC
query must call one V2-033-owned `SECURITY DEFINER` fixed function, never query
that column directly. The function validates exact `app.tenant_id`,
`app.actor_id`, and `app.request_id` context, exact tenant/store/outlet/
parse-run scope, a staged parent, the actor's active
`catalog.import.validate` capability, canonical requested refs, and bounded
pagination. Only `zapna_core_runtime` receives execute; PUBLIC, the raw
executor, and maintenance roles are explicitly revoked.

The fixed function validates the complete requested-ref set before emitting
anything, performs the ordinal-to-persistence-key lookup inside PostgreSQL,
and returns only staged coordinate plus requested-ref/value projection. It
never returns `raw_values_json`, `source_columns_json`, or an unrequested cell
to the runtime. The existing
`list_import_parser_raw_values_v1` function, its distinct raw pool/role,
capability, guard, and audit behavior remain unchanged.

The function owner is the established migration authority, never the runtime
role. It is `SECURITY DEFINER` with fixed
`SET search_path = pg_catalog, pg_temp`; every repository object reference is
schema-qualified. The migration revokes PUBLIC and every non-runtime role
before granting only exact execute to `zapna_core_runtime`.

The resolver uses the same deterministic duplicate/blank-header persistence-key
algorithm as `persistedParsedRow`, requires canonical one-based `column:N`
references within every row's source-column bounds, and returns only:

```go
type ProfileSourceValues struct {
	StagedRowID    string
	SourceValues  map[string]string // requested source ref -> exact cell string
}
```

It returns every and only requested source ref for every eligible staged row.
Missing keys, duplicate staged rows, inconsistent column layouts, malformed
JSON, wrong parent/scope/state, or partial results fail closed before any
candidate or preview mutation. The seam is product-internal: it is not added
to the public parse-run row/handoff API, logs, evidence, mapping provider, or
browser contract, and it never exposes the full raw row.

`BuildProfileFieldMap` remains the canonicalizer: it accepts only reviewed
`column_mapping` suggestions, whose current deterministic/provider validators
require canonical `column:N` refs. Staged-row suggestions may remain valid
advisory records under V2-035, but they never enter `field_map_json`. A decoded
profile containing `row:`, a header string, or any other non-canonical source
ref is persistence corruption and fails closed before the V2-033 read.

V2-025 composes the exact active `FieldMap` with this V2-033 projection and
then passes only allowlisted target/value pairs to `NormalizeCandidate`. It
preserves source row coordinates, parser issues, image readiness checks, stock
observation provenance, and trusted preview hashing. The no-profile template
path remains byte-compatible.

### V2-025 row action-coordinate read

Add:

```text
GET /v1/catalog-import/runs/{import_run_id}/rows/{staged_row_id}/action-coordinate
operationId: getCatalogImportRowActionCoordinate
capability: catalog.import.decision.write
guard: catalog_import.validate.enabled
idempotency: none
step-up: none
```

The V2-025 product seam accepts trusted tenant/store/outlet plus the exact path
pair and returns:

```go
type RowActionCoordinate struct {
	DecisionID      string `json:"decision_id"`
	ImportRunID     string `json:"import_run_id"`
	StagedRowID     string `json:"staged_row_id"`
	RunVersion      uint64 `json:"run_version"`
	DecisionVersion uint64 `json:"decision_version"`
}
```

The SQLC query uses exact tenant/store/outlet/run/staged predicates and parent
parse-run consistency, returns every candidate, and never uses `LIMIT 1`.
Zero rows and wrong scope map to concealed not-found. Duplicates, malformed
IDs, parent mismatch, non-positive versions, or database failure fail closed
to dependency-unready. The read exposes no candidate, source value, actor,
idempotency, identity binding, or raw error. The subsequent mutation still
resolves the returned public ID through `ScopedDecisionCoordinateResolver`,
compares the body pair, reserves idempotency inside the product transaction,
and rechecks the locked row before mutation.

### V2-025 action coordinates

`CatalogImportRunResponse` adds optional `action_coordinates`. The server
returns no object for states without a constructible next mutation.

```go
type CatalogImportActionCoordinates struct {
	Apply  *CatalogImportApplyRequest  `json:"apply,omitempty"`
	Repair *CatalogImportRepairRequest `json:"repair,omitempty"`
}
```

- `approved` returns exactly one complete `apply` request body with the
  selected apply ledger/version and the frozen preview, approved-row,
  decision-set, catalog-publish-row, approval-evidence, provenance, and
  identity-binding hashes. It omits `expected_attempt_fence_digest`.
- `applying` returns the same complete `apply` body and requires the current
  attempt-fence digest for crash/retry continuation.
- `apply_failed` and `repair_required` return exactly one complete `repair`
  request body. V2-025 reads the current durable apply ledger, receipt, stored
  response, audit agreement, and before/after hashes in the same read-only
  tenant snapshot, classifies the facts with the existing recovery validator,
  creates a fresh server-issued recovery evidence UUID, and computes the
  existing recovery fact digest. The protected repair mutation locks and
  revalidates every echoed fact before writing.
- `applied`, `approval_revoked`, and all pre-approval terminal/intermediate
  states omit action coordinates.

Every present UUID, version, enum, digest, count, state, and agreement must pass
the existing closed validators. Partial coordinates, SQL `NULL` in a required
field, multiple receipts/idempotency records, actor/audit disagreement,
cross-scope facts, or an impossible state/presence combination return
`ErrImportRunStateCorrupt` and map to `system.dependency_unready`. The public
projection contains no actor ID, raw row, approval reference, idempotency key,
stored response bytes, SQL text, prompt/provider body, secret, or signed URL.
The UI treats each coordinate as opaque and may only add a fresh idempotency
key and the exact one-use V2-026 proof.

## Task 1: Publish the persisted V2-033 parse version

**Files:**
- Modify `services/core/internal/importparser/handlers_start.go`
- Modify `services/core/internal/importparser/handlers_read.go`
- Modify `services/core/internal/importparser/read_store.go`
- Modify `services/core/internal/importparser/enqueue.go`
- Modify `services/core/internal/db/queries/v2_033_import_parser.sql`
- Regenerate `services/core/internal/db/queries_v2_033.go`
- Modify focused parser handler/store tests

- [ ] Add RED tests proving create and summary responses return the persisted
  positive version, reject zero/negative persisted versions, preserve it
  across staged/retry reads, and never derive it from parser version or state.
- [ ] Run on the cloud worker:

```powershell
Push-Location services/core
go test ./internal/importparser -run 'Test.*ParseRun.*Version' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw 'V2-033 parse-version RED unexpectedly passed' }
```

- [ ] Add `Version uint64` to the two product response types, make create use
  the persisted `CreateImportParseRunV2` result rather than a literal, and make
  summary validate and copy SQLC `Version`. Extend the create query's explicit
  `RETURNING` projection with `created.version`; do not add a second read.
- [ ] Rerun the same focused selector and require a nonzero selected count,
  zero skips, and exit `0`.
- [ ] Commit only V2-033 product/test files as
  `fix(v2-033): publish parse run version`.

## Task 2: Make active mapping profiles usable by V2-025

**Files:**
- Modify `services/core/internal/importparser/worker_store.go`
- Create `services/core/internal/importparser/profile_source_values.go`
- Modify `services/core/internal/db/queries/v2_033_import_parser.sql`
- Regenerate `services/core/internal/db/queries_v2_033.go`
- Create allocator-approved
  `services/core/migrations/<reserved>_v2_033_profile_source_values.sql`
- Modify the existing migration authority inventory and focused ACL tests
- Create focused V2-033 source-value session unit/integration tests
- Modify `services/core/internal/mapping/profile_service.go`
- Create `services/core/internal/mapping/profile_read_session.go`
- Modify `services/core/internal/mapping/handlers.go`
- Create focused mapping session unit/integration tests
- Modify focused mapping HTTP tests
- Modify `services/core/internal/catalogimport/postgres.go`
- Modify `services/core/internal/catalogimport/trusted_preview_test.go`
- Modify focused catalog-import PostgreSQL integration tests
- Modify only the minimal runtime composition files needed to inject the
  mapping-owned session factory into the existing V2-025 store

- [ ] Add RED V2-033 tests proving requested `column:N` refs resolve through
  ordinary, blank, and duplicate headers while the caller receives only the
  requested cells. Add malformed/out-of-range refs, inconsistent layouts,
  duplicate staged rows, malformed source/raw JSON, missing persistence keys,
  wrong parent/scope/state, cancellation, and no-public-serialization cases.
- [ ] Add RED tests for valid active ordinary/fresh-produce profiles mapping
  those owner-projected cells into allowlisted candidate fields. Add hostile
  cases for inactive/revoked, wrong kind/version/tenant/store/outlet,
  duplicate target, missing source field, non-allowlisted target, persisted
  header-name/`row:`/non-canonical source refs, and cancellation. Assert no full
  raw row crosses the V2-033 seam and no partial preview, audit, run
  transition, or idempotency completion occurs.
- [ ] Run:

```powershell
Push-Location services/core
go test ./internal/importparser ./internal/db ./internal/mapping ./internal/catalogimport -run 'Test.*(ProfileSourceValues|ProfileSourceValueFunctionACL|ActiveProfileReadSession|PublicMappingProfileRead|ProfileBearingTrustedPreview)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw 'mapping-profile RED unexpectedly passed' }
```

- [ ] Against the isolated authority test database, run:

```powershell
Push-Location services/core
go test -tags=integration ./internal/db -run 'Test.*ProfileSourceValueFunctionACL' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

  Require a nonzero selected count, zero skips, and fresh
  `ZAPNA_AUTHORITY_TEST_CLUSTER_URL`/migration-directory evidence.

- [ ] Before writing the V2-033 migration, scan `main`, every local ref/
  worktree, repository migration history, and available non-production applied
  state; reserve and record a collision-free V2-033 filename.
- [ ] Implement the V2-033 caller-transaction source-value session and its
  explicit SQLC call to the fixed function. The function must validate session
  context, active `catalog.import.validate`, exact staged parent/scope,
  canonical requested refs, and bounds before emitting; it returns only the
  requested ref/value projection. It must be owned by the migration authority,
  use fixed safe search path and qualified objects, and be executable only by
  `zapna_core_runtime`. Prove `proowner`, `proconfig`, `prosecdef`, effective
  privileges, runtime direct-raw denial, raw-role function denial, and the
  unchanged elevated function/ACL through unit SQL-shape plus tagged authority
  database integration tests.
- [ ] Factor the persistence-key algorithm so write/read use one
  implementation. Decode raw JSON only inside V2-033 and return the exact
  requested `column:N` subset; do not add raw values to an existing safe/public
  projection and do not add a table or schema column.
- [ ] Implement the mapping-owned caller-transaction session and inject both
  narrow owner factories. Reuse `RequirementsFor`, closed `TargetField`
  values, and existing profile state/version checks. Do not query V2-033 or
  V2-035 tables from V2-025 and do not open a nested transaction.
- [ ] Add the public read handler over `ProfileService.Profile`. Authenticate
  and authorize before lookup, require exact tenant/store/outlet/profile
  scope, conceal absence, preserve the current internal route, and emit only
  the existing `MappingProfileEnvelope`.
- [ ] Replace only the unconditional profile rejection in
  `deriveTrustedPreview`; keep the no-profile path unchanged and apply the
  exact active field map to safe staged values.
- [ ] Rerun the focused selector and the existing V2-025 validate/preview
  selectors; require nonzero selected counts, zero skips, exit `0`.
- [ ] Commit V2-033 files first as
  `feat(v2-033): resolve approved profile source values`, mapping-owner files
  second as `feat(v2-035): expose active profile reads`, then
  V2-025/runtime files as `fix(v2-025): validate active mapping profiles`.

## Task 3: Publish row and run action coordinates from V2-025

**Files:**
- Modify `services/core/internal/catalogimport/preview.go`
- Modify `services/core/internal/catalogimport/read.go`
- Create `services/core/internal/catalogimport/row_action_coordinate.go`
- Create `services/core/internal/catalogimport/action_coordinates.go`
- Modify `services/core/internal/catalogimport/postgres.go`
- Modify `services/core/internal/db/queries/v2_025_catalog_import.sql`
- Regenerate `services/core/internal/db/queries_v2_025.go`
- Modify focused preview/read/recovery/HTTP tests

- [ ] Add RED tests proving the row action-coordinate read resolves the true
  decision ID from the exact safe run/staged pair, never aliases staged-row ID,
  never selects the first duplicate, and conceals cross-scope absence. Re-run
  the existing public-ID resolver and locked-row mismatch tests unchanged.
- [ ] Add RED table tests for the full action-coordinate state/presence matrix,
  approved initial apply, applying resume fence, committed/rollback/ambiguous
  repair classification, corrupt/partial/multiple durable facts, tenant
  concealment, cancellation, and restart-stable reads apart from the fresh
  recovery evidence UUID.
- [ ] Run:

```powershell
Push-Location services/core
go test ./internal/catalogimport ./internal/db -run 'Test.*(RowActionCoordinate|ActionCoordinates|ScopedDecisionCoordinate|Recovery)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -eq 0) { throw 'V2-025 action-coordinate RED unexpectedly passed' }
```

- [ ] Implement the separate product read and explicit SQLC query. Keep
  `PreviewRow.DecisionID` as `json:"-"` and retain the existing resolver and
  mutation checks.
- [ ] Add one explicitly projected, tenant-scoped, read-only SQLC query for the
  selected apply/approval/receipt/idempotency/audit facts. It must use exact
  tenant/store/outlet/run predicates, return every candidate needed to detect
  duplicates, omit raw rows and unrelated columns, and contain no mutation or
  `FOR UPDATE`.
- [ ] Decode and validate the closed action-coordinate union inside V2-025.
  Reuse the existing apply and recovery digest/agreement validation helpers;
  do not copy their algorithms into HTTP or UI.
- [ ] Rerun the focused tests, SQLC generation twice with byte-identical output,
  and the existing apply/recovery PostgreSQL integration selectors; require
  nonzero selected counts, zero skips, exit `0`.
- [ ] Commit only V2-025/SQLC product files as
  `feat(v2-025): publish operator action coordinates`.

## Task 4: Serialize V2-050 OpenAPI and generated-client integration

**Files:**
- Modify `services/core/internal/api/openapi.go`
- Modify `services/core/internal/api/operator_import_route_records.go`
- Modify focused `services/core/internal/apiversioning/` reconciliation tests
- Create the allocator-approved forward-only V2-050 route-registry migration
  path recorded by this task
- Modify `services/core/internal/catalogimport/http_runtime.go`
- Modify `services/core/internal/httpserver/server.go`
- Modify `services/core/cmd/core/main.go`
- Modify focused OpenAPI contract tests
- Regenerate `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Regenerate `packages/api-client-ts/src/generated/*`
- Update only the generated-client manifest/export files produced by the
  repository generator

- [ ] Add RED route/OpenAPI tests for required parse `version`, the exact
  public mapping-profile read, the exact row action-coordinate operation, the
  closed optional run action-coordinate union, canonical formats/enums, and
  absence of secrets/raw recovery material.
- [ ] Perform the complete V2-050 Plan 11 migration allocator gate before
  writing a migration: scan `main`, every local ref, worktree, migration
  history/table evidence available to this non-production lane, and active
  allocation records; obtain the existing API-platform owner approval for
  exactly the two read-only route rows and reserved filename; record the scan/
  approval artifact. Stop this serialized task on a collision or unknown
  applied-state conflict.
- [ ] Add the approved forward-only migration and startup reconciliation
  fixture. Register the route once through the existing lifecycle/security/
  runtime composition.
- [ ] Run the repository generator twice. Require byte-identical second output,
  updated source/spec hashes, no compatibility baseline refresh, and no change
  to V2-024 Plan 12B artifacts.
- [ ] Run:

```powershell
Push-Location services/core
go test ./internal/api ./internal/importparser ./internal/mapping ./internal/catalogimport ./internal/httpserver ./cmd/core -run 'Test.*(OpenAPI|ParseRun|PublicMappingProfileRead|CatalogImport|Runtime|Composition)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-050
corepack pnpm api:generate --report json --spec V2-050
corepack pnpm api:generate --report json --spec V2-050
corepack pnpm api:check-drift --report json --spec V2-050
corepack pnpm api:compat --report json --spec V2-050
corepack pnpm storefront-api:usage --report json --spec V2-050
corepack pnpm --filter @zapna/api-client-ts typecheck
```

- [ ] Commit only serialized V2-050/generated files as
  `feat(v2-050): generate operator action coordinates`.

## Task 5: Finish the generated-client-only V2-013 controller

**Files:**
- Resume the preserved Plan 02 worktree and its existing partial files under
  `apps/operator-dashboard/src/auth/` and
  `apps/operator-dashboard/src/imports/`
- Modify `apps/operator-dashboard/src/api-client.ts`
- Modify focused import-controller/view/browser tests

- [ ] Remove the staged-row/decision-ID alias and call the required generated
  row action-coordinate read. Missing, duplicate, stale, or mismatched
  coordinates become `contract.incompatible`.
- [ ] Preserve generated parse version through the port/controller and use it
  for import create/validate.
- [ ] Add facade methods over the existing generated
  `createMappingProfile`, `activateMappingProfile`, and
  `revokeMappingProfile` operations plus the newly generated public
  `getMappingProfile` read. Every create/activate/revoke call uses a fresh
  idempotency key.
  Only an owner session with the existing exact V2-026 capability may activate
  or revoke through the existing step-up coordinator; operators receive an
  explicit owner-handoff state. Use `state_version` as the activation/revocation
  expected version and the activated profile's `profile_version` as the
  V2-025 `MappingProfileBinding.version`; never interchange them.
- [ ] Consume `action_coordinates` opaquely. The controller adds only fresh
  idempotency and the matching one-use proof, sends the generated apply/repair
  body unchanged, clears proof material, then refreshes backend-owned state.
- [ ] Keep React behind the route-local safe controller interface. Unknown or
  partial coordinates quarantine the run with no mutation action. Do not place
  session credentials, step-up material, blobs, signed fields, or raw provider
  data in Query cache/DOM/storage/logs. Opaque non-secret action coordinates
  may remain only in the bounded import-run Query response until mutation,
  refresh, version change, navigation, or unmount; never render or persist the
  full body.
- [ ] Run the exact Plan 02 dashboard commands through the worker:

```powershell
corepack pnpm --filter @zapna/operator-dashboard test:imports
corepack pnpm --filter @zapna/operator-dashboard test:imports:browser
corepack pnpm --filter @zapna/operator-dashboard test:imports:accessibility
corepack pnpm --filter @zapna/operator-dashboard typecheck
corepack pnpm --filter @zapna/operator-dashboard build
```

  Every selector must select at least one test with zero skips and exit `0`.
  Start the built app on an isolated worker port, require a non-5xx
  `/operator/imports` landmark, then terminate it.
- [ ] Commit the resumed UI repair as
  `fix(v2-013): complete generated import workflow`.

## Task 6: Evidence, review, and landing

- [ ] Run local `git diff --check` at every commit and record exact source
  heads, file manifests, worker snapshot hashes, commands, exits, selected/
  pass/fail/skip counts, durations, and artifacts.
- [ ] Run one independent Luna-max implementation review using Plan 06 after
  all product/generated/UI commits are integrated. Confirm each P0-P2 finding
  before repair, batch confirmed repairs, rerun only affected focused gates,
  and obtain one narrow rereview.
- [ ] Run the Plan 03 design-review, final combined repository gate, real
  restricted Gemini smoke, and Computer Use walkthrough only after Plan 06 is
  clear. External Gemini authority or V2-024 cutover evidence is recorded
  separately and does not turn an unrun required walkthrough into a pass.
- [ ] Preserve commits in dependency order:
  V2-033 parse/version + source projection -> V2-035 -> V2-025 -> V2-050 ->
  V2-013. Do not squash, rebase, push, open a PR, deploy, or touch production
  data.

## Acceptance

The existing client-supplied `import_run_id` on create remains the accepted
V2-025 request identity and is not a server state/version coordinate; this plan
does not change that frozen create contract.

The plan is complete only when the generated client can construct every
required upload, parse, mapping-profile, validate, decision, approve, apply,
repair, commercial, and confirmation operation from server-issued facts; the
dashboard guesses no ID/hash/version; mapping-profile validation succeeds for
both import kinds; refresh/restart preserves backend-owned action state; all
focused gates and Plan 06 review pass; and no material P0-P2 remains.
