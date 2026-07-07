BLOCK_NOT_PRODUCTION_READY

# V2-004 API and Generated Client Review

Scope: OpenAPI metadata, generated-client drift and compatibility, TypeScript compile/build, generated-client manifest, hardcoded route/direct transport usage gate, base-only OpenAPI route surface, and generated-client publication hold evidence.

Verdict: BLOCK_NOT_PRODUCTION_READY

Current Evidence Blocker: Trusted V2-004 staging smoke and rollback drill proof is absent. Fixture/self-attested V2-004 evidence is not production-ready evidence.

- [P0] Trusted V2-004 staging smoke and rollback drill proof is absent; fixture/self-attested evidence cannot prove production readiness.

## Basis

- Reviewed primary inputs: `specs/V2-004-storefront-api-base-scaffold.md`, `docs/plans/V2-004/V2-004-07-production-readiness-review.md`, `docs/release/production-readiness/v2-004/reviewer-packet.md`, `docs/release/production-readiness/v2-004/evidence/verification-commands.json`, `scripts/repo/api-gate.ts`, `scripts/repo/api-gate.test.mjs`, `packages/api-contracts/openapi/core.v1.json`, `packages/api-client-ts/src/generated/core.ts`, `packages/api-client-ts/openapi-client-manifest.json`, and `tools/storefront-api-usage/src/cli.mjs`.
- OpenAPI surface is base-only: `/health`, `/metrics`, `/readiness`, `/v1/openapi.json`, and `/v1/version`; no downstream product-domain route is present in the committed contract.
- The generated-client manifest records `openapi-client-manifest.v1`, source and generated-output SHA-256 values, `openapi-typescript` `7.8.0`, package `@zapna/api-client-ts` `0.0.0`, operation count `5`, compatibility snapshot hash, and publication state `generated`.
- Publication hold evidence is present in `docs/release/production-readiness/v2-004/evidence/release-manifest.fixture-v2-004.json` as `held-until-contract-gates-pass`, and rollback evidence moves `api.generated_client.publication_state` from `candidate` to `held`.
- No P1 findings for this API/generated-client review scope.

## Fresh Verification

| Command | Exit | Summary | Artifacts |
| --- | ---: | --- | --- |
| `corepack pnpm api:lint --report json` | 0 | Passed 94 checks covering OpenAPI 3.1, owner metadata, allowed V2-004 route roots, operation IDs, required metadata extensions, committed rate-limit policy keys, and shared problem-envelope responses. | `packages/api-contracts/openapi/core.v1.json`, `packages/api-contracts/redocly.yaml`, `services/core/config/api_rate_limit_policy.v1.json` |
| `corepack pnpm api:check-drift --report json` | 0 | Passed 3 drift checks: committed OpenAPI snapshot matches the Go emitter, generated TypeScript client is current, and the OpenAPI client manifest is current. | `packages/api-contracts/openapi/core.v1.json`, `packages/api-client-ts/src/generated/core.ts`, `packages/api-client-ts/openapi-client-manifest.json` |
| `corepack pnpm api:compat --report json` | 0 | Compatibility baseline reported no removed or renamed operations. | `packages/api-contracts/openapi/core.v1.json`, `packages/api-contracts/openapi/core.v1.compat-baseline.json` |
| `corepack pnpm storefront-api:usage --report json` | 0 | Generated-client usage gate passed; no handwritten Storefront API route/type or direct fetch usage was found in scanned UI/package surfaces. | `tools/storefront-api-usage/src/cli.mjs` |
| `corepack pnpm --filter @zapna/api-client-ts typecheck` | 0 | `tsc -p tsconfig.json --noEmit` completed for `@zapna/api-client-ts`. | none |
| `corepack pnpm --filter @zapna/api-client-ts build` | 0 | Package build script completed with `tsc -p tsconfig.json --noEmit`. | none |
| `node --experimental-strip-types --test scripts/repo/api-gate.test.mjs tools/storefront-api-usage/src/storefront-api-usage.test.mjs` | 0 | TAP reported 5 tests passed, 0 failed; covered deterministic client/manifest generation, compatibility pass/fail behavior, and storefront usage scanner pass/fail behavior. | `scripts/repo/api-gate.test.mjs`, `tools/storefront-api-usage/src/storefront-api-usage.test.mjs` |
| `node -e "const fs=require('fs'); const p=JSON.parse(fs.readFileSync('packages/api-contracts/openapi/core.v1.json','utf8')); const paths=Object.keys(p.paths).sort(); const allowed=['/health','/metrics','/readiness','/v1/openapi.json','/v1/version']; const extra=paths.filter(x=>!allowed.includes(x)); console.log(JSON.stringify({paths,extra},null,2)); process.exit(extra.length===0?0:1);"` | 0 | Printed only the five allowed base paths and `extra: []`. | `packages/api-contracts/openapi/core.v1.json` |
| `node -e "const fs=require('fs'); const manifest=JSON.parse(fs.readFileSync('docs/release/production-readiness/v2-004/evidence/release-manifest.fixture-v2-004.json','utf8')); const drill=JSON.parse(fs.readFileSync('docs/release/production-readiness/v2-004/evidence/rollback-drill.fixture.json','utf8')); const control=drill.controls.find(c=>c.control==='api.generated_client.publication_state'); console.log(JSON.stringify({releaseManifestState: manifest.rollout_gates.generated_client_publication_state, rollbackPriorState: control?.prior_state, rollbackState: control?.rollback_state, proof: control?.proof}, null, 2)); process.exit(manifest.rollout_gates.generated_client_publication_state==='held-until-contract-gates-pass' && control?.rollback_state==='held' ? 0 : 1);"` | 0 | Confirmed release manifest publication hold state and rollback drill transition to `held`. | `docs/release/production-readiness/v2-004/evidence/release-manifest.fixture-v2-004.json`, `docs/release/production-readiness/v2-004/evidence/rollback-drill.fixture.json` |
