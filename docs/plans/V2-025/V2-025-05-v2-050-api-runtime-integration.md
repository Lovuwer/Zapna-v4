# V2-025 V2-050 API And Runtime Integration Plan

**Goal:** In the single queue-owned
`codex/operator-import-v2-050-integration` worktree, add every stable
V2-035/V2-025/V2-039 operator route, OpenAPI contract, generated client, route
metadata, and central runtime composition required by `/operator/imports`.

**Architecture:** HTTP performs transport decoding, V2-026
authentication/capability checks, request fingerprinting, and exact problem
mapping only. Workflow/publish decisions remain in deep modules. Apply does not
use the generic middleware transaction begin; its handler passes validated
idempotency coordinates to the Plan 04 facade, which begins and completes the
record inside the domain transaction.

> **Historical authority note:** The shared V2-050 transport, contract, and
> runtime work described here is superseded by the immutable V2-050 Plans 11/12
> at commit `d4b1ceb103e23cb9588bb8e65da014946ce5350a` (Plan 11 blob
> `132c33b806322c73dd43d0d67e358ca7ba6ac49d`; Plan 12 blob
> `454b4f757328deebadf6390b463f2f4627065af2`). Those plans, not this
> historical document, own the frozen `ScopedDecisionCoordinateResolver`
> consumer contract.

## Preconditions and paths

Block this lane until all of the following exact checkpoints are merged,
verified, and review-clean:

- V2-025 Plans 01-04 and append-only Plans 07-13, including an independent
  `APPROVE_SLICE_SCOPE` for Plans 09, 11, and 13. The current V2-050 Plans
  11/12 must receive the exact `DECISION_RESOLVER_IMPLEMENTATION_SHA` and
  `DECISION_RESOLVER_REVIEW_SHA` and prove all accepted V2-025 implementation
  and review SHAs are ancestors before generation or runtime composition.
- focused V2-068 Plans 01-05;
- V2-024 Plans 14-15;
- V2-035 product Plans 01-05, including the reviewed constructors,
  configuration, job, observability, and smoke-harness contract handoff;
- V2-026 Plans 24-25;
- V2-004 import-control-room consumer audit;
- V2-039 Plans 09-10, reviewed against the accepted V2-013 typed
  port/transport contract. The concrete generated-client adapter remains a
  post-generation V2-013 Plan 02 consumer and is not a prerequisite cycle.

Record every implementation head, review head, and accepted merge SHA. Before
generation and again before runtime composition, run
`git merge-base --is-ancestor <accepted-merge-sha> HEAD` for each checkpoint.
Any missing/stale/non-ancestor dependency blocks this lane; it may not generate
a partial combined contract.

This is the only plan/worktree allowed to edit shared V2-050 and runtime
composition paths. Product-owned typed handlers may be supplied by their
reviewed product checkpoints; this lane registers them.

Complete shared-file manifest:

- `services/core/internal/catalogimport/handlers.go`
- `services/core/internal/catalogimport/handlers_test.go`
- `services/core/internal/commercialconfig/handlers.go`
- `services/core/internal/commercialconfig/handlers_test.go`
- `services/core/internal/httpserver/server.go`
- `services/core/internal/api/route_record.go`
- `services/core/internal/api/openapi.go`
- `services/core/internal/api/problem.go`
- shared route/security registry sources and generated metadata
- focused route inventory/security tests under `internal/httpserver`
- `services/core/cmd/core/main.go`
- `packages/api-contracts/openapi/core.v1.json`
- `packages/api-contracts/openapi/core-service.v1.openapi.json`
- `packages/api-contracts/openapi/core.v1.compat-baseline.json` and
  `packages/api-contracts/openapi/core-service.v1.compat-baseline.json` only
  through the accepted compatibility workflow
- required compatibility baseline through the repository-owned workflow
- `packages/api-client-ts/src/generated/core.ts`
- generated client export/alias files changed by the repository generator,
  discovered and recorded before editing
- `packages/api-client-ts/openapi-client-manifest.json`
- V2-050-owned compatibility, usage, and generation fixtures
- one V2-025-owned route-registry migration only if V2-050/V2-004 policy
  requires database registration; reserve it separately before creation

Do not edit unrelated public contracts or generate an internal HTTP client.

## Routes

Implement the spec routes:

- `POST /v1/catalog-import/runs`
- `POST /v1/catalog-import/runs/{import_run_id}/validate`
- `GET /v1/catalog-import/runs/{import_run_id}/preview`
- `POST /v1/catalog-import/rows/{decision_id}`
- `POST /v1/catalog-import/runs/{import_run_id}/approve`
- `POST /v1/catalog-import/runs/{import_run_id}/apply`
- `POST /v1/catalog-import/runs/{import_run_id}/repair`

Also register the complete reviewed V2-035 mapping operations, V2-039
commercial current-facts/activation operations, existing upload/parse reads,
and published catalog/stock confirmation operations consumed by V2-013. One
generation checkpoint covers the combined stable contract.

The V2-035 set includes a distinct cursor-paged
`GET /v1/mapping/runs/{mapping_run_id}/suggestions` operation with safe
response, capability/object predicate, generated client, and V2-013
adapter/rendering tests.

Mutations require `Idempotency-Key`; decision/approve/apply/repair requests
carry the expected version. Scope comes only from trusted auth/action context,
never the body. Apply authorization and the apply guard are checked before
entering the deep facade, but the final approval/version/guard recheck happens
under its transaction locks. Repair requires `repair_required`, exact failed
apply/ledger version, the protected `catalog.import.repair` action and step-up
proof, and may only select the accepted forward-repair or rollback-compatible
recovery command.

## Security and guard rules

- Bind create/validate/decision/approve/apply/repair to exact V2-026
  capabilities; approval/apply/repair use their exact protected actions and
  accepted step-up policy.
- Preserve approval/apply actor separation.
- Wire the four V2-025 guards plus emergency pause as a closed, default-off
  snapshot. Do not import V2-048 runtime/SDK.
- Conceal wrong tenant/store/outlet existence.
- Body limits and preview page limits are explicit and bounded.
- Problems/audit/telemetry exclude raw rows, provenance values/references,
  hashes that could correlate source material, actor identity, and raw
  idempotency keys.

## Idempotency adapter

Reuse V2-004 canonical request hashing. Create/validate/decision/approve may use
the established middleware only when their domain transaction does not require
the idempotency row inside it; prefer transaction-aware service operations for
all state changes. Apply must not call `Store.Begin` in middleware. A
route-specific preflight validates key/body/hash and delegates once to Plan 04.
Replay headers are derived from the returned durable replay.

## OpenAPI and generation

- Add exact schemas, enums, expected versions, problems, and page cursors.
- Keep all published names under V2-050 `/v1`.
- Run repository OpenAPI composition, compatibility, route inventory,
  generated-client, and manifest drift gates.
- Run generation twice and require the second run to produce no diff.
- Add compile/contract tests using the generated client for every V2-035,
  V2-025 (including repair), V2-039, and dashboard-read route and
  stable problem.

## Runtime wiring and deletion tests

Inject one `catalogimport.Service` and one V2-025
`catalogimport.ApprovedImportApplier`, composed with the transaction-bound
V2-024 catalog and V2-068 rebase seams.
Fail startup when an enabled action lacks its durable dependency. Default-off
startup may retain the legacy V2-024 internal route, but V2-025 must operate
without any internal network path. Add a deletion test that removes/replaces
the legacy route/client registration and proves in-process apply still passes.

## Verification

Run these exact commands from repository root through
`zapna-cloud-worker`:

```powershell
Push-Location services/core; go test ./internal/catalogimport ./internal/mapping ./internal/commercialconfig ./internal/httpserver ./cmd/core -run "Test.*(CatalogImport|Mapping|Commercial|OperatorImport|Route|Runtime|Composition|LegacyRouteDeletion)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:generate --report json --spec V2-025
corepack pnpm api:lint --report json --spec V2-025
corepack pnpm api:check-drift --report json --spec V2-025
corepack pnpm api:compat --report json --spec V2-025
corepack pnpm storefront-api:usage --report json --spec V2-025
corepack pnpm --filter @zapna/api-client-ts test
corepack pnpm --filter @zapna/api-client-ts typecheck
corepack pnpm repo:typecheck --report json
```

Run `api:generate` a second time and require a clean diff. Each focused test
command must select at least one test and may not skip. Record every command
with exit code, duration, selected/pass/fail/skip counts, and artifact path.
Run `git diff --check` locally. The legacy V2-024 staging/cutover attestation
is deferred release evidence and is not a development failure.
