# V2-071 Contract Integration Independent Review Plan

> **Reviewer mode:** Read-only independent GPT-5.6 Luna, reasoning `high`; use `zapna-slice-review-verdict`.

**Goal:** Prove Plan 09 publishes exactly the accepted API from canonical sources, with reproducible generated clients and no runtime/product scope.

## Skills And Checklist

Use `code-review`, `codebase-design`, `golang-testing`, `golang-security`, `zapna-pii-scrubber-india`. Read V2-050/V2-071, Plans 00/09, route/source/generated diffs, fixtures, and fresh JSON reports.

Review only Plan 09's reserved API/OpenAPI/fixture/generated-client/gate files; no migration, product, orderroot, SQLC, or runtime path may appear. V2-050 and merged Plans 05/07 own the inputs; V2-048 and holds remain forbidden. Write evidence only to `docs/release/production-readiness/v2-071/reviews/09-contract/{review.md,finding-resolution.json,verification-commands.json}`.

Set `BASE_SHA` to the integration base immediately before Plan 09 and `HEAD_SHA` to the candidate. Require/verify both SHAs, inspect the non-empty commit/diff range, and confirm every changed path is in Plan 09's exact manifest.

```powershell
if ([string]::IsNullOrWhiteSpace($env:BASE_SHA) -or [string]::IsNullOrWhiteSpace($env:HEAD_SHA)) { throw 'BASE_SHA and HEAD_SHA are required' }
git rev-parse --verify "$env:BASE_SHA^{commit}"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git rev-parse --verify "$env:HEAD_SHA^{commit}"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git log --oneline "$env:BASE_SHA..$env:HEAD_SHA"; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --quiet "$env:BASE_SHA...$env:HEAD_SHA"
if ($LASTEXITCODE -eq 0) { throw 'review diff is empty' }
if ($LASTEXITCODE -gt 1) { exit $LASTEXITCODE }
$allowed=@(
  'services/core/internal/api/route_record.go','services/core/internal/api/route_record_test.go',
  'services/core/internal/api/openapi.go','services/core/internal/api/openapi_test.go',
  'scripts/repo/api-gate.ts','scripts/repo/api-gate.test.mjs',
  'packages/api-contracts/fixtures/v2-071-fulfilment-windows.valid.json',
  'packages/api-contracts/fixtures/v2-071-fulfilment-windows.invalid.json',
  'packages/api-contracts/openapi/core-service.v1.openapi.json',
  'packages/api-contracts/openapi/storefront-api.v1.openapi.json',
  'packages/api-contracts/openapi/core.v1.json',
  'packages/api-client-ts/src/generated/core.ts',
  'packages/api-client-ts/openapi-client-manifest.json'
)
$unexpected=@(git diff --name-only "$env:BASE_SHA...$env:HEAD_SHA" | Where-Object { $_ -notin $allowed })
if ($unexpected.Count -gt 0) { throw "Out-of-scope paths: $($unexpected -join ', ')" }
```

- [ ] Exactly five method/path/operation records match Plan 00; no hold or invented order route.
- [ ] Capabilities, rate policies, idempotency scopes, lifecycle, and stable problems are exact and applicable.
- [ ] Trusted scope/PII/internal counters are absent from customer-controlled schemas and fixtures.
- [ ] Customer response is clearly advisory; versions/cutoff/picking release/mode are coherent.
- [ ] Merged checkout quote and order-create request round-trip one shared slot/version/mode selection; stale causes return safe current facts; generated TypeScript contains both uses.
- [ ] `--spec V2-071` fails closed and does not use another spec's registry/evidence.
- [ ] OpenAPI source is canonical; generated output has no manual edits and second generation is clean.
- [ ] Compatibility, drift, usage, typecheck, API tests, and negative hold/unknown-field tests are fresh.
- [ ] Diff touches only the designated contract reservation; no runtime or business behavior is hidden here.

## Verdict Loop

- [ ] Return P0-P3 findings first with exact file/line, evidence, class, invariant, and owner.
- [ ] Emit `slice_scope_verdict: APPROVE_SLICE_SCOPE|BLOCK_SLICE_SCOPE`.
- [ ] Emit `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`.
- [ ] Valid P0-P2 requires RED contract/gate test, smallest canonical-source fix, regeneration, all Plan 09 commands, and new independent review.
- [ ] Conditional approval blocks; repeated class invokes `review-failure-invariants`.

## Fresh Verification

```powershell
corepack pnpm api:lint --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:generate --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:check-drift --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:compat --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm storefront-api:usage --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:typecheck --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Push-Location services/core
go test ./internal/api ./internal/apiversioning -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check $env:BASE_SHA...$env:HEAD_SHA
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

Expected: every command exits `0`, a second generation is clean, reports select V2-071, and artifacts bind exact SHAs.

**Pass condition:** explicit `APPROVE_SLICE_SCOPE`, no valid P0-P2, and clean second generation. This permits Plan 11 only.
