# V2-068 Contract Integration Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use `ponytail:ponytail` full and follow Plan 00's exact review schema/verdict contract. This plan is read-only.

**Goal:** Prove route registry, migration seed, OpenAPI, generated clients, visibility, auth metadata, and compatibility are one coherent source truth.

**Architecture:** Read-only independent review of the serialized Plan 13 shared-contract integration; it owns evidence only and verifies generated files are derived from one source truth.

**Tech Stack:** Go route/OpenAPI tests, Goose v3, Redocly, openapi-typescript, Node.js/pnpm API gates.

**Required skills:** `codebase-design`, `golang-testing`, `golang-security`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`; Luna `high`, escalating to `xhigh` for security/privacy.

**Owned artifacts:** `docs/release/production-readiness/v2-068/reviews/13-contract/review.md`, `finding-resolution.json`, and `verification-commands.json`.

`finding-resolution.json` must use the exact paired-review schema in Plan 00, bind implementation Plan 13 as `plan_path`, bind this file as `review_plan_path`, and record the reviewed slice SHA; Plan 16 later requires the independent final-candidate refresh defined in Plan 00.

## Review Tasks

- [ ] Compare the fourteen route records, route seed, OpenAPI operations, handler constructors, capabilities, idempotency scopes, guards, problem codes, and generated methods field-for-field.
- [ ] Confirm internal facts cannot appear in storefront output and customer ownership/operator assignment are represented by existing V2-026 predicates.
- [ ] Run the command set for the current review phase: initial slice uses Plan 13's fixed preview commands; candidate refresh uses the ordinary active-candidate block below. In either phase the second generation must be hash/diff clean, frozen-client fixtures execute, and additive compatibility is inspected.
- [ ] Inspect the merge-base diff for unrelated shared-file rewrites or hidden business behavior. Re-scan migration versions and active worktrees.
- [ ] For the initial `review_phase=slice`, prove all fourteen code/seed lifecycle values are `proposed`, proposed DB-only rows reconcile without nonlocal startup failure, and the exact temporary generation seam is only `buildAPI/buildOpenAPIDocument(includeOrderroot)`, `registerOrderrootDocumentationRoutes`, `WriteV2068ContractOpenAPIFile`, and closed `--emit-openapi-contract-set v2-068`. Ordinary Runtime/OpenAPI/`OpenAPIRouteKeys` must exclude V2-068, invalid flag combinations must fail, seed replay must not downgrade an active row, and the checkpoint is non-deployable.
- [ ] For Plan 16's `review_phase=candidate_refresh`, review the specifically authorized Plan 15 transition in the final candidate: all code/seed rows are active; Runtime, ordinary OpenAPI, `OpenAPIRouteKeys`, and the seed contain each operation once; the temporary branch/writer/CLI/api-gate flag is absent; only the five named generated artifacts changed and second generation is clean; lifecycle parity/replay/compatibility tests pass; and no unrelated Plan 13-owned behavior drifted. This phase-aware refresh may approve the active final state and must not require the initial proposed state to remain.
- [ ] Return P0–P3 findings and both verdicts; approve slice only with no P0–P2. Production remains `BLOCK_NOT_PRODUCTION_READY`.
- [ ] Persist the signed verdict, resolutions, reviewed SHAs/hashes, and command evidence in the owned directory.

## Verification

For `review_phase=slice`, run the exact Plan 13 verification block with its external preview root. For `review_phase=candidate_refresh`, the temporary preview flags must be absent and run this exact ordinary-source command set on the manifest candidate:

```powershell
corepack pnpm db:migration:check --report json --spec V2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:lint --report json --spec V2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:generate --report json --spec V2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:generate --report json --spec V2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:check-drift --report json --spec V2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --exit-code -- packages/api-contracts/openapi/core-service.v1.openapi.json packages/api-contracts/openapi/core.v1.json packages/api-contracts/openapi/storefront-api.v1.openapi.json packages/api-client-ts/src/generated/core.ts packages/api-client-ts/openapi-client-manifest.json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:compat --report json --spec V2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm storefront-api:usage --report json --spec V2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm source-truth:forbidden-scope -- --spec V2-068 --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Push-Location services/core
go test ./internal/api ./internal/authz ./internal/apiversioning ./internal/orderroot ./internal/httpserver ./cmd/core -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check
```

**Acceptance:** exact cross-artifact parity, clean regeneration, no storefront/internal leak, no forbidden scope, and `APPROVE_SLICE_SCOPE`.
