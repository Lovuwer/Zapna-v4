# V2-001 Go OpenAPI Client Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Create the minimal Go core service baseline that emits deterministic Huma OpenAPI 3.1 snapshots and generates checked-in TypeScript API clients without adding product/domain APIs.
**Architecture:** `services/core` owns HTTP routing, health/readiness, build metadata, and Huma OpenAPI emission. `packages/api-contracts` owns canonical OpenAPI snapshots and lint config. `packages/api-client-ts` owns generated TypeScript types, a typed fetch wrapper, query-hook wrappers, and drift manifests.
**Tech Stack:** Go 1.26.x, standard library `net/http`, chi v5, Huma v2, Redocly CLI 1.34.5, openapi-typescript 7.8.0, openapi-fetch 0.13.7, TanStack React Query 5.80.7, pnpm 10.12.1.

---

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before claiming any task, checklist item, command, or plan is complete.
- [ ] Record fresh verification evidence for every command in this plan: command, exit code, pass/fail summary, and artifact path when one is produced.
- [ ] If any required command cannot run, mark this slice `blocked` with the exact missing tool, config, credential, or dependency.
- [ ] After this slice is verified by its implementation agent, hand it to the independent production-readiness review in `docs/plans/V2-001-05-production-readiness-review.md`.
- [ ] The implementation agent cannot self-approve production readiness.

## Owned Files And Directories

- `services/core/go.mod`
- `services/core/go.sum`
- `services/core/cmd/core/main.go`
- `services/core/internal/httpserver/server.go`
- `services/core/internal/api/openapi.go`
- `services/core/internal/api/health.go`
- `services/core/internal/api/errors.go`
- `services/core/internal/buildinfo/buildinfo.go`
- `services/core/sqlc.yaml`
- `services/core/migrations/`
- `packages/api-contracts/package.json`
- `packages/api-contracts/redocly.yaml`
- `packages/api-contracts/openapi/core.v1.json`
- `packages/api-contracts/fixtures/health.expected.json`
- `packages/api-client-ts/package.json`
- `packages/api-client-ts/tsconfig.json`
- `packages/api-client-ts/openapi-codegen.config.ts`
- `packages/api-client-ts/openapi-client-manifest.json`
- `packages/api-client-ts/src/generated/`
- `packages/api-client-ts/src/client.ts`
- `packages/api-client-ts/src/index.ts`
- `packages/release-manifest-schema/schemas/openapi-client-manifest.schema.json`

## Tasks

- [ ] Scaffold `services/core` as the Go backend module.
  - Use Go `1.26.x`.
  - Add chi v5 and Huma v2.
  - Add pgx v5, sqlc, goose, and River pins only as baseline dependencies/config references; do not create domain tables or workers in this plan.
  - Add `cmd/core/main.go` with normal server mode and an `--emit-openapi <path>` mode.
  - Expected result: `cd services/core; go test ./...` passes with only baseline packages.

- [ ] Implement baseline HTTP and API metadata.
  - Add `GET /healthz` and `GET /readyz`.
  - Add a shared error envelope with machine code, human-safe message key, correlation ID, and details object with no secrets.
  - Ensure Huma operation IDs are stable and include owner/version metadata.
  - Expected result: generated OpenAPI includes health/readiness operations and shared error schema refs.

- [ ] Emit canonical OpenAPI snapshots.
  - Write deterministic OpenAPI 3.1 JSON to `packages/api-contracts/openapi/core.v1.json`.
  - Keep any service-local OpenAPI output as temporary evidence only; the canonical snapshot is under `packages/api-contracts/openapi/`.
  - Normalize timestamps, ordering, server URL, and generated metadata so repeated emission is stable.
  - Expected result: running emission twice produces no diff.

- [ ] Configure OpenAPI linting.
  - Add `packages/api-contracts/redocly.yaml`.
  - Enforce OpenAPI 3.1, stable operation IDs, response schemas, error schema refs, version tag, and owner metadata.
  - Add `api:lint` root script.
  - Expected result: `corepack pnpm api:lint --report json` fails on missing operation IDs or missing error refs.

- [ ] Generate TypeScript client output.
  - Add `packages/api-client-ts/openapi-codegen.config.ts`.
  - Generate types into `packages/api-client-ts/src/generated/`.
  - Expose a typed client wrapper from `src/client.ts` using `openapi-fetch`.
  - Expose package entrypoints from `src/index.ts`.
  - Keep query-hook wrappers isolated to package-level adapters; UI components must not call raw transport directly.

- [ ] Add API client manifest and schema.
  - Define `packages/release-manifest-schema/schemas/openapi-client-manifest.schema.json`.
  - Write `packages/api-client-ts/openapi-client-manifest.json` with OpenAPI source hash, generator name/version, output file hashes, package version, commit SHA policy, compatibility snapshot hash, and React Query version.
  - Expected result: generated output and manifest hashes change together.

- [ ] Implement drift and compatibility scripts.
  - Add `api:generate` to emit OpenAPI, generate TypeScript, and update the client manifest.
  - Add `api:check-drift` to re-run generation and fail if committed output differs.
  - Add `api:compat` as first-snapshot report-only compatibility evidence unless `oasdiff` is added immediately.
  - Expected result: modifying Go response schema without regenerating clients fails `api:check-drift`.

## Verification Commands

```powershell
cd services/core
go version
go test ./...
go run ./cmd/core --emit-openapi ../../packages/api-contracts/openapi/core.v1.json

cd ../..
corepack pnpm api:lint --report json
corepack pnpm api:generate --report json
corepack pnpm api:check-drift --report json
corepack pnpm api:compat --report json
corepack pnpm --filter @zapna/api-client-ts typecheck
corepack pnpm --filter @zapna/api-client-ts build
```

Expected output:

- `go test ./...` exits `0`.
- `api:lint` exits `0` for the baseline health/readiness OpenAPI.
- `api:check-drift` exits `0` after generation and exits non-zero with a `DRIFT-` code when generated output is stale.
- `@zapna/api-client-ts` typechecks and builds from checked-in generated output.

## Acceptance Criteria

- [ ] `services/core` is a Go `1.26.x` module using `net/http`, chi v5, and Huma v2.
- [ ] Huma emits OpenAPI 3.1 into `packages/api-contracts/openapi/core.v1.json`.
- [ ] `packages/api-contracts` linting rejects invalid or incomplete API metadata.
- [ ] `packages/api-client-ts/src/generated/` is checked in and generated only from the canonical OpenAPI snapshot.
- [ ] `packages/api-client-ts/openapi-client-manifest.json` records generator versions and hashes.
- [ ] `api:check-drift` blocks stale generated client output.
- [ ] No catalog, auth, payment, checkout, inventory, reservation, notification, or tenant domain behavior is added.

## Blockers

- Exact Go `1.26.x` patch and CI image support must be confirmed.
- Decide whether `api:compat` uses `oasdiff` immediately or remains report-only for the first snapshot.
- Confirm package versioning convention for `@zapna/api-client-ts` before its manifest becomes release evidence.
- Future breaking API changes require V2-050 evidence; this plan can only create the initial additive baseline.
