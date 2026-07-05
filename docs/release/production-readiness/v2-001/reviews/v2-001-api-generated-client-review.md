# V2-001 API And Generated Client Review

Reviewer: independent subagent `019f0a30-d5f0-7461-aa7c-56ff00d7dc0d`
Reviewed scope: Huma OpenAPI emission, generated TypeScript client, drift, compatibility, and direct transport boundaries
Review date: 2026-06-27

## Verdict

BLOCK_NOT_PRODUCTION_READY

## Blockers

- [P0] `services/core/internal/api/openapi.go`: OpenAPI was hand-built with `map[string]any` at review time; Huma was only pinned and blank-imported.
- [P0] `scripts/repo/api-gate.ts` and `packages/api-client-ts/openapi-codegen.config.ts`: generated TypeScript client used a local renderer and did not use pinned `openapi-typescript@7.8.0`.
- [P0] `scripts/repo/api-gate.ts`: `api:lint` did not run Redocly despite `packages/api-contracts/redocly.yaml`.
- [P0] `scripts/repo/api-gate.ts`: compatibility was not production-blocking and `api:compat` returned first-snapshot report-only/not-applicable evidence.
- [P0] `package.json`: `repo:lint` routes to a deferred report-only/not-applicable gate, so direct transport boundaries are not enforced.
- [P1] `.github/workflows/repo-baseline.yml` and `.github/rulesets/v2-001-branch-protection.json`: required `api-compat` and `repo-lint` contexts were not produced by workflow jobs at review time.

## Evidence Reviewed

- `go version`: exit `0`, `go1.26.4 windows/amd64`.
- `go test ./...`: exit `0`.
- `go run ./cmd/core --emit-openapi <temp path>`: exit `0`, wrote OpenAPI output.
- `corepack pnpm api:check-drift --report json`: exit `0`, three checks passed.
- `corepack pnpm --filter @zapna/api-client-ts typecheck`: exit `0`.
- `corepack pnpm --filter @zapna/api-client-ts build`: exit `0`.
- Not run: `corepack pnpm api:generate --report json`; blocker: no-edit review and the command writes tracked artifacts.
