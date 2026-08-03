# V2-029 Fresh-Produce Contract And Runtime Integration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development`
> (recommended) or `executing-plans` to implement this plan task-by-task. Steps
> use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Integrate the reviewed fresh-produce upload behavior and persistence
into the established public route, route registry, OpenAPI, generated client,
worker/runtime composition, bounded observability, recovery command, and
existing V2-029 evidence gates.

**Architecture:** This is the serialized shared-surface integration slice.
It wires the Plan 14 module and Plan 15 persistence through V2-004/V2-050's
existing route/runtime/contract pipeline. It adds one public create route and
widens existing safe kind enums/allowlists; ready-for-parse, storage, scanner,
worker, recovery, and provider interfaces remain single and unchanged.

**Tech Stack:** Go 1.26.4, Huma v2, chi v5, Postgres 16.8, V2-004 runtime and
idempotency, V2-050 route/OpenAPI/generated-client gates, TypeScript 5.8.3,
Node.js 22.16.0, pnpm 10.12.1.

---

## Source Inputs And Prerequisites

- Normative spec: `docs/specs/V2-029-upload-service.md`.
- Coordinator program: `docs/plans/phase1-execution-program.md`, especially
  shared reservations and serialized Waves 7/10.
- Product contract:
  `docs/plans/V2-029/V2-029-14-fresh-produce-product-compatibility.md`.
- Persistence contract:
  `docs/plans/V2-029/V2-029-15-fresh-produce-persistence-compatibility.md`.
- Accepted contract/runtime foundations: V2-004, V2-026, V2-050, and V2-029
  Plans 04, 06, 07, 08, 09, 10, 11, 12, and 13.
- Start only after Plans 14 and 15 are merged/review-clean on the assigned
  integration base. That base must transitively contain the separately reviewed
  and merged V2-004 idempotency retry/restart and stored-response-digest
  follow-up.

## Foundation Usage Evidence

- Owning product/spec slice: V2-029 fresh-produce shared integration.
- API/runtime/RLS owner: V2-004; reuse the existing server, idempotency,
  transaction, worker, and listener composition.
- Auth/capability/audit owner: V2-026; reuse existing capabilities and object
  predicates. No new role, capability, step-up action, or support bypass.
- OpenAPI/generated-client owner: V2-050; use the established full-service,
  storefront alias, compatibility, generation, and drift pipeline.
- Release evidence owner: V2-001 and existing V2-029 Plans 08/09. This plan
  adds focused compatibility evidence only and does not run a second
  release-candidate session.
- Forbidden/deferred specs considered: V2-048, V2-025 approval/apply, generic
  upload/storage, second client generation, parser changes, and
  provider-specific branches remain excluded. V2-033 Plans 22-32 import-kind
  compatibility has landed and is a consumed dependency.
- New foundation introduced: No.

## Mandatory Worker Skills

- [x] Use Ponytail at `full`, `test-driven-development`,
  `systematic-debugging`, `verification-before-completion`, and
  `requesting-code-review`.
- [x] Read `docs/agent-guides/model-orchestration.md` before dispatch or review,
  use `zapna-slice-review-verdict`, and use `zapna-cloud-worker` for every
  build/test/generation/migration/diagnostic command.
- [x] Apply existing tenant, idempotency, API-generation, and evidence-schema
  patterns; do not add another middleware, client, runner, or smoke mode.

## Reserved Migration, Concurrency, And Merge Order

- Reserve
  `services/core/migrations/202607260030_v2_029_fresh_produce_route_registry.sql`
  for the one additive V2-050 route row.
- Recheck all migration identifiers and applied state immediately before
  implementation and merge. A collision blocks execution.
- This plan is a serialized integration worktree. No other lane may edit
  `internal/api`, `internal/httpserver`, `cmd/core`, shared jobs/observability,
  API snapshots, generated clients, or API/observability gates concurrently.
- Merge order is Plan 14 -> Plan 15 -> Plan 16 -> resume existing Plan 08 ->
  existing Plan 09.

## Exact Public And Consumer Contract

| Concern | Required behavior |
| --- | --- |
| Create route | `POST /v1/uploads/fresh-produce-sheets` |
| Operation ID | `createFreshProduceSheetUpload` |
| Capability | Existing `upload.request` |
| Idempotency | Required header; `resource_refresh`; exact scope `upload.create.fresh_produce_sheet.v1` |
| Auth/scope | Existing bearer/JWT membership and authoritative tenant/store/outlet handling |
| Guard | `uploads.fresh_produce_sheet.enabled`, default off |
| Create response | Existing no-store signed POST response; actual kind is `fresh_produce_sheet` |
| Other public routes | Existing generic finalize, metadata, and cancel routes; no duplicates |
| Internal readiness | Existing `GET /v1/internal/uploads/{upload_id}/ready-for-parse`; no new route |
| Safe DTO | Existing `StockSheetReadiness` fields, with kind enum widened to the two sheet kinds |
| Generated client | One new public create method from the existing storefront generator; no internal client |
| Provider/runtime | Existing storage, scanner, worker, source, recovery, and origin modules; no new adapter or process |
| Existing provider smoke mode | Add exact scenarios `fresh_csv_create_finalize_ready_source`, `fresh_xlsx_create_finalize_ready_source`, `fresh_guard_isolation`, and `fresh_idempotency_scope_isolation`, bound to command `provider.fresh_produce_end_to_end_pass_verified` / test `TestFreshProduceSheetPostgresS3EndToEndIntegration`. |
| Existing rollback smoke mode | Add exact checks `fresh_create_blocked`, `fresh_finalize_blocked`, `fresh_processing_blocked`, and `fresh_readiness_preserved`. |
| Live artifact boundary | Retain exactly the six Plan 13 smoke modes and existing artifact filenames; every new scenario is a closed additive member of an existing report. |

## Owned Shared Surfaces

Expected modifications are limited to the shared files actually required by
the integration:

- `services/core/migrations/202607260030_v2_029_fresh_produce_route_registry.sql`
- `services/core/internal/uploadcontract/api.go`
- `services/core/internal/api/route_record.go`
- `services/core/internal/api/route_record_test.go`
- `services/core/internal/api/openapi.go`
- `services/core/internal/api/openapi_test.go`
- `services/core/internal/api/upload_readiness_contract_test.go`
- `services/core/internal/httpserver/server.go`
- direct `services/core/internal/httpserver/*_test.go` upload route tests
- `services/core/cmd/core/*upload*_test.go` and runtime wiring only if the
  existing option/composition requires explicit registration
- `services/core/internal/jobs/upload_process*.go` tests/allowlists only where
  the shared scheduler enumerates upload kinds
- `services/core/internal/observability/storefront_runtime.go` and direct tests
- `services/core/internal/uploadrollback/production.go` and direct tests
- `services/core/cmd/upload-recovery/production.go` and direct tests
- `scripts/repo/api-gate.ts` and `scripts/repo/api-gate.test.mjs`
- `scripts/repo/observability-gate.ts` and
  `scripts/repo/observability-gate.test.mjs`
- `packages/api-contracts/openapi/core-service.v1.openapi.json`
- `packages/api-contracts/openapi/core-service.v1.compat-baseline.json` only
  through the accepted additive compatibility process
- `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- exact V2-050 storefront aliases affected by generation
- `packages/api-client-ts/src/generated/core.ts`
- `packages/api-client-ts/openapi-client-manifest.json`
- `ops/runbooks/v2-029-upload-incident.md`
- Fresh-only additive updates to the existing closed six-mode live-evidence
  authority:
  - `scripts/v2-029/upload-rc-capabilities.ts` and direct tests;
  - `scripts/v2-029/upload-rc-artifacts.ts` and direct release-artifact tests;
  - `scripts/v2-029/upload-smoke-export.ts` and direct tests;
  - `scripts/launch/smoke.ts` direct tests;
  - `tools/gate-runner/src/security-gate.mjs` and direct tests;
  - the existing rollback-drill producer and direct tests where its closed
    checks/sentinels must expand.

Do not modify V2-033 parser/import code or runbook, V2-024/V2-025 behavior,
`UploadStorage`, provider topology, image-origin behavior, auth capability
registries, or another generated client.

### Execution Ownership Expansion

Plan 16's public transaction acceptance requires the already-reviewed V2-004
`failed_retryable` restart and attempt-fencing primitives to be consumed by the
existing V2-029 upload transaction adapter. The coordinator therefore expands
this serialized worktree to `services/core/internal/uploads/store.go`,
`services/core/internal/uploads/postgres_store.go`, and their direct tests.
The adapter may restart only an exact `failed_retryable` record, bind resource
completion to the winning attempt ID, and leave ordinary `in_progress` records
untouched. Upload creation remains `resource_refresh`; this expansion adds no
stored-response path, middleware, table, migration, or parallel idempotency
authority.

Task 1 also exposed a bounded V2-004 cutover prerequisite: the accepted
post-cutover migration identity owned the upload tables but not the established
V2-050 namespace and route registries, so no later additive route seed could
execute. This worktree therefore expands to
`services/core/internal/databasemigrate/authority.go` and its direct tests to
adopt `api_namespace_registry` plus `api_route_version`, preserve only their
existing runtime `SELECT`/`INSERT`/`UPDATE` needs, and keep public, application,
and permanent migrator authority revoked. This is a foundation-owned ancestor
commit; it adds no route behavior or alternate registry.

The project owner accepted the resulting V2-004 amendment bytes at SHA-256
`8b1450ac66648aa3e33a2c53907417c88a060433347e00409a0cb069600dcbe2`.
The same amendment owns the exact-head disposable-database rollback/reapply
test seam; V2-029 product packages retain no raw post-cutover Goose entrypoint.

## Tasks

### Task 1: Register The Public Route And Runtime Handler

- [x] Add failing route-record/server tests for exact path, method, operation
  ID, capability, auth class, tenant source, object predicate, rate policy,
  audit event, error-code set, required idempotency key, resource-refresh
  strategy, no-store response, and public-listener-only dispatch.
- [x] Prove the fresh route is absent from the internal listener, the
  ready-for-parse route stays internal, and no new finalize/read/cancel or source
  route exists.
- [x] Add the one route record by extending the existing kind-driven route
  helper. Avoid a copied route constructor.
- [x] Register `HTTPHandlers.CreateFreshProduceSheet` in the existing upload
  route list. Reuse the existing middleware, security resolver, rate limiter,
  idempotency, audit, and request body limit.
- [x] Add the additive V2-050 route-registry migration with one deterministic
  opaque row, exact namespace ownership, active `/v1` lifecycle metadata, and
  idempotent insertion. Do not rewrite historical route migrations.
- [x] Match the accepted V2-050 expand-only route-registry policy: the down
  section intentionally retains the fresh route row and never disables,
  rewrites, or deletes registry history. Operational rollback uses the
  default-off fresh guard plus runtime rollback while the registry remains
  authoritative.
- [x] Add up/down/up tests proving exact route-row/runtime parity, idempotent
  reapply, preservation of every existing route row, retention of the fresh row
  across down, and rejection of a pre-existing conflicting row rather than
  silently normalizing its identity or ownership.

### Task 2: Prove The Public Transaction And Failure Contract

- [x] Add a real-Postgres/public-HTTP integration test covering default-off
  denial, fresh-only enablement, valid CSV/XLSX create, signer failure after
  commit, exact replay with the same upload/new transfer instruction,
  concurrent duplicate, safe restart from the accepted V2-004
  `failed_retryable` state, stale in-progress fencing, stored-response digest
  mismatch, idempotency-key reuse with changed body, stock/fresh scope
  separation, wrong tenant/store/outlet, missing capability, malformed body,
  unsupported type, oversize, checksum mismatch, and emergency pause.
- [x] Continue the accepted object through generic finalize, authoritative
  complete-content detection, scan/processing worker, clean ready-for-parse,
  and the verified exact-version byte source. Assert the returned kind is
  `fresh_produce_sheet` and no storage authority or row content enters the
  response/audit/telemetry.
- [x] Cover scanner outage/retry, infection/quarantine, unsafe workbook,
  stale-fence takeover, audit failure, cancellation, recovery export/restore,
  rollback pause, and guarded resume without affecting ordinary stock/image or
  unrelated commerce.
- [x] Prove the landed V2-033 Plans 22-32 parser path accepts the returned
  `fresh_produce_sheet` kind through its published contract. Do not weaken or
  duplicate the V2-033 kind check in this slice.

### Task 3: Extend The Safe Contract And OpenAPI Pipeline

- [x] Widen only safe upload-kind enums to
  `stock_sheet|fresh_produce_sheet|product_image`, and the ready-for-parse kind
  enum to `stock_sheet|fresh_produce_sheet`.
- [x] Add the fresh create operation through the existing route-record-to-Huma
  path with synthetic opaque examples and exact 15 MiB/CSV/XLSX constraints.
- [x] Keep signed URL/policy/form fields only in immediate create responses.
  Metadata, finalize, cancel, readiness, errors, examples, and client models
  must remain free of storage keys, signed authority, provider versions, KMS
  data, scanner output, rows, and filenames as authority.
- [x] Update the V2-029 API gate's exact expected route inventory from five to
  six public operations and from seven to eight public/internal product
  operations. Private variant-origin routes retain their separate existing
  contract.
- [x] Require exact operation/idempotency/guard/schema parity across DB route
  row, runtime record, full-service OpenAPI, storefront artifact, storefront
  aliases, generated manifest, and generated client.
- [x] Generate through the existing V2-050 pipeline. Do not hand-edit generated
  JSON or TypeScript and do not create a second client.
- [x] Run compatibility against the frozen prior baseline and require the new
  route/enum values to classify as additive. Any removal, internal-route
  exposure, idempotency weakening, or unsafe schema field is blocking.

### Task 4: Extend Shared Runtime Allowlists And Operations

- [x] Add `fresh_produce_sheet` to the shared worker queue-age initialization,
  worker/HTTP telemetry kind allowlists, central observability label registry,
  and deterministic observability gate.
- [x] Keep labels bounded to exact kind/state/result/problem/environment values
  and reject identifiers, filenames, checksums, refs, endpoints, provider
  replies, or content.
- [x] Extend the recovery command's kind validation to the three exact kinds
  while retaining authenticated tenant/store/outlet scope, maintenance fencing,
  manifest validation, exact-version authority, and no HTTP recovery surface.
- [x] Extend the rollback drill with a nonzero fresh-sheet sentinel alongside
  existing stock/image evidence. Prove pause blocks new fresh create/finalize
  and processing-to-ready, while existing ready fresh metadata/readiness remains
  readable outside maintenance/read-pause.
- [x] Update the V2-029 incident runbook's guard table and fresh-specific
  disable/resume checks. Do not add a V2-048 kill switch or duplicate recovery
  procedure.
- [x] Extend the existing `upload-provider-contract` live scenario authority
  with the four exact provider scenario IDs in the fixed contract, proving CSV
  and XLSX create, finalize, scan/safety clean, ready-for-parse, verified
  exact-version source, distinct guard, distinct idempotency scope, and
  cross-kind replay denial. Bind all four to the exact fresh-focused provider
  capability command/test in the fixed contract; do not add a seventh smoke
  mode or artifact.
- [x] Extend the existing `upload-rollback` report producer and closed validator
  with the four exact rollback checks in the fixed contract. Update
  `upload-smoke-export`, launch-smoke validation, and the security gate so
  missing/duplicate/unknown fresh scenario IDs fail closed. Preserve Plan 13's
  exact six report names and artifact inventory.

### Task 5: Focused Cloud Verification

- [x] Run the exact focused commands through `zapna-cloud-worker`:

```powershell
if (!$env:ZAPNA_TEST_DATABASE_URL) { throw 'ZAPNA_TEST_DATABASE_URL is required; focused integration tests must not skip' }
$env:ZAPNA_REQUIRE_INTEGRATION_DB = '1'
Push-Location services/core
go test ./internal/uploads ./internal/api ./internal/httpserver ./internal/jobs ./internal/observability ./internal/uploadrollback ./cmd/core ./cmd/upload-recovery -run "Test.*FreshProduce|Test.*Upload.*Route|Test.*Upload.*Readiness|Test.*Upload.*Runtime|Test.*Upload.*Observability|Test.*Upload.*Recovery|Test.*Upload.*Rollback" -count=1
if ($LASTEXITCODE -ne 0) { $code = $LASTEXITCODE; Pop-Location; exit $code }
go test -tags=integration ./internal/uploads ./internal/httpserver ./internal/jobs ./internal/uploadrollback ./cmd/core -run "Test.*FreshProduce|Test.*Upload.*Public.*Postgres|Test.*Upload.*Worker|Test.*Upload.*Rollback" -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
node --experimental-strip-types --test --test-name-pattern "V2-029|fresh" scripts/repo/api-gate.test.mjs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
node --experimental-strip-types --test --test-name-pattern "V2-029|fresh" scripts/repo/observability-gate.test.mjs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
node --experimental-strip-types --test scripts/v2-029/upload-rc-capabilities.test.mjs scripts/v2-029/upload-rc-release-artifacts.test.mjs scripts/v2-029/upload-smoke-export.test.mjs scripts/launch/smoke.test.mjs tools/gate-runner/src/security-gate.test.mjs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm db:migration:check --report json --spec V2-029
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:generate --report json --spec V2-029
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:lint --report json --spec V2-029
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:check-drift --report json --spec V2-029
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:compat --report json --spec V2-029
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:observability -- --spec V2-029 --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:security -- --spec V2-029 --report json
exit $LASTEXITCODE
```

Expected: every command exits `0`; integration tests run rather than skip; API
generation leaves no drift; the new operation is public/generated, the existing
readiness route remains internal, and observability/security gates accept the
third kind without unsafe fields. Provider-backed tests must also fail
explicitly when their required S3/KMS/ClamAV environment is absent; they may
not report success through a skip.

- [x] Run regression contract gates for V2-024 and V2-050 because the shared
  artifacts are reused:

```powershell
corepack pnpm api:lint --report json --spec V2-024
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:check-drift --report json --spec V2-024
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:compat --report json --spec V2-024
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:lint --report json --spec V2-050
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:check-drift --report json --spec V2-050
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:compat --report json --spec V2-050
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm storefront-api:usage --report json --spec V2-050
exit $LASTEXITCODE
```

- [x] Run local `git diff --check`, inspect the full scoped diff, and record
  exact commands, exits, summaries, durations, and cloud artifact paths.
- [x] Do not run the Plan 08 Docker release-candidate session or Plan 00's full
  frozen suite. Plan 08 remains the sole live-session owner.

### Task 6: Independent Review, Status, And Handoff

- [x] Obtain independent Luna xhigh review for public-route authorization,
  tenant isolation, resource-refresh idempotency, transaction/crash behavior,
  scanner/worker failures, recovery/rollback, safe schemas, generated drift,
  and plan executability.
- [x] Obtain independent Terra xhigh review for normative spec alignment,
  V2-004/V2-050 ownership, product/integration seam, route-count authority,
  the consumed V2-033 contract, and absence of parallel upload/storage/runtime
  foundations.
- [x] Prove or reproduce each proposed P0-P2 finding, repair confirmed findings
  minimally, rerun affected focused verification, and obtain fresh review until
  no valid material finding remains.
- [x] Update Plan 00's ledger with reviewed Plan 14/15/16 commits and residual
  blockers. Leave production readiness unchecked.
- [x] Hand off to existing Plan 08 for the single consolidated live session,
  then Plan 09 for frozen independent readiness review.

## Acceptance Criteria

- [x] The exact fresh create route is registered, authorized, idempotent,
  default-off, scoped, audited, rate-limited, and generated through existing
  foundations.
- [x] Create -> signed transfer -> finalize -> scan -> sheet safety -> ready ->
  ready-for-parse -> verified exact-version source works for fresh CSV/XLSX
  without a parallel authority.
- [x] Existing stock-sheet and product-image behavior remains compatible.
- [x] Ready-for-parse stays one internal route and returns the actual safe sheet
  kind with no storage/provider authority.
- [x] Recovery, rollback, observability, and security gates recognize the third
  kind and remain fail closed.
- [x] The landed V2-033 Plans 22-32 parser compatibility accepts the fresh
  kind through its published contract; no parser code is changed here.
- [x] No V2-048 dependency, generic file manager, second router/client,
  provider branch, public raw object, or production-readiness claim is added.
- [x] Slice verdict may be `APPROVE_SLICE_SCOPE`; production readiness remains
  `BLOCK_NOT_PRODUCTION_READY` until existing Plans 08/09 and remaining
  downstream compatibility gates close.
