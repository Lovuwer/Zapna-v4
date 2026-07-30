# V2-025 V2-050 API And Runtime Integration Plan

**Goal:** Add thin authenticated `/v1/catalog-import` adapters, generated
contracts/clients, route metadata, guards, and runtime wiring over the reviewed
workflow and in-process publisher.

**Architecture:** HTTP performs transport decoding, V2-026
authentication/capability checks, request fingerprinting, and exact problem
mapping only. Workflow/publish decisions remain in deep modules. Apply does not
use the generic middleware transaction begin; its handler passes validated
idempotency coordinates to the Plan 04 facade, which begins and completes the
record inside the domain transaction.

## Preconditions and paths

Plans 01-04 and focused V2-068 are merged, verified, and review-clean.

Likely owned paths:

- `services/core/internal/catalogimport/handlers.go`
- `services/core/internal/catalogimport/handlers_test.go`
- `services/core/internal/httpserver/server.go`
- focused route inventory/security tests under `internal/httpserver`
- `services/core/cmd/core/main.go`
- `packages/api-contracts/openapi/core.v1.json`
- required compatibility baseline through the repository-owned workflow
- `packages/api-client-ts/src/generated/core.ts`
- `packages/api-client-ts/openapi-client-manifest.json`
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

Mutations require `Idempotency-Key`; decision/approve/apply requests carry the
expected version. Scope comes only from trusted auth/action context, never the
body. Apply authorization and the apply guard are checked before entering the
deep facade, but the final approval/version/guard recheck happens under its
transaction locks.

## Security and guard rules

- Bind create/validate/decision/approve/apply to exact V2-026 capabilities;
  approval/apply use protected publish capability and accepted step-up policy.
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
- Add compile/contract tests using the generated client for every route and
  stable problem.

## Runtime wiring and deletion tests

Inject one `catalogimport.Service` and one `catalog.ApprovedImportPublisher`.
Fail startup when an enabled action lacks its durable dependency. Default-off
startup may retain the legacy V2-024 internal route, but V2-025 must operate
without any internal network path. Add a deletion test that removes/replaces
the legacy route/client registration and proves in-process apply still passes.

## Verification

Run focused Go handler/httpserver tests, repo OpenAPI checks, generated-client
typecheck/tests, route-registry checks, and `git diff --check`. Record each
command separately with exit code, duration, selected count, zero skips, and
artifact path. The legacy V2-024 staging/cutover attestation is deferred
release evidence and is not a development failure.
