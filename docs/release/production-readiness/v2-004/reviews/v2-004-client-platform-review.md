BLOCK_NOT_PRODUCTION_READY

# V2-004 Client Platform Production Readiness Review

Scope: API/OpenAPI/generated TypeScript client readiness, UI generated-client usage, and generated-client publication rollback controls for the V2-004 base scaffold.

Verdict: BLOCK_NOT_PRODUCTION_READY

Current Evidence Blocker: Trusted V2-004 staging smoke and rollback drill proof is absent. Fixture/self-attested V2-004 evidence is not production-ready evidence.

- [P0] Trusted V2-004 staging smoke and rollback drill proof is absent; fixture/self-attested evidence cannot prove production readiness.

Evidence reviewed:

- `specs/V2-004-storefront-api-base-scaffold.md`
- `docs/plans/V2-004/V2-004-07-production-readiness-review.md`
- `docs/release/production-readiness/v2-004/reviewer-packet.md`
- `scripts/repo/api-gate.ts`
- `tools/storefront-api-usage/src/cli.mjs`
- `packages/api-contracts/openapi/core.v1.json`
- `packages/api-contracts/openapi/core.v1.compat-baseline.json`
- `packages/api-client-ts/openapi-client-manifest.json`
- `packages/api-client-ts/src/client.ts`
- `packages/api-client-ts/src/index.ts`
- `packages/api-client-ts/src/generated/core.ts`
- `docs/release/production-readiness/v2-004/evidence/verification-commands.json`
- `docs/release/production-readiness/v2-004/evidence/release-manifest.fixture-v2-004.json`
- `docs/release/production-readiness/v2-004/evidence/rollback-drill.fixture.json`
- `docs/release/production-readiness/v2-004/evidence/rollback-pointer.fixture-v2-004.json`
- `docs/release/production-readiness/v2-004/evidence/smoke.fixture-v2-004-rollback.rollback.json`

Findings:

- Go-emitted OpenAPI is represented by a committed OpenAPI 3.1.0 snapshot with 5 base operations: `getHealth`, `getInternalMetrics`, `getReadiness`, `getOpenAPI`, and `getVersion`.
- `api:lint` enforces required V2-004 route metadata, stable operation IDs, generated-client tags, package exports, committed rate-limit keys, and shared problem-envelope responses.
- `api:check-drift` independently re-emits OpenAPI from `services/core` and verifies the committed OpenAPI snapshot, generated TypeScript client, and client manifest match generator output.
- `@zapna/api-client-ts` exports the generated `paths`, `operations`, and `components` types plus the typed `createZapnaApiClient` boundary; the generated file is current and contains the `openapi-typescript` generated header.
- The Storefront API usage gate scans the app surfaces and packages, allowing only the generated/client boundary; no hardcoded Storefront API route strings, direct `/v1` fetches, or handwritten request/response types were reported.
- Generated-client publication hold and rollback evidence is present: the release manifest records `generated_client_publication_state` as `held-until-contract-gates-pass`, the rollback drill records `api.generated_client.publication_state` moving from `candidate` to `held`, and the rollback smoke confirms that control plus evidence preservation.

Fresh commands run:

- `corepack pnpm api:lint --report json` exit 0: 94 passed, 0 failed.
- `corepack pnpm api:check-drift --report json` exit 0: 3 passed, 0 failed.
- `corepack pnpm api:compat --report json` exit 0: 1 passed, 0 failed.
- `corepack pnpm storefront-api:usage --report json` exit 0: 1 passed, 0 failed, 0 findings.
- `corepack pnpm --filter @zapna/api-client-ts typecheck` exit 0.
- `corepack pnpm --filter @zapna/api-client-ts build` exit 0.
