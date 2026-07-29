# V2-033 Import Kind OpenAPI And Generated Client Compatibility Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Expose immutable `import_kind` additively through the existing V2-050 route/OpenAPI/generated-client authority after the review-clean runtime supports it.

**Architecture:** The five established V2-033 routes, operation IDs, capabilities, request shapes, and public/internal visibility remain unchanged. Existing runtime response types generate required closed-enum response fields, the shared API gates prove the field is present everywhere run lineage is returned and absent from parse-create input, and the existing TypeScript client is regenerated from the canonical snapshots.

**Tech Stack:** Huma v2, V2-050 `RouteRecord`, OpenAPI 3.1 snapshots, Redocly, openapi-typescript, Node.js test runner.

---

> **Source authority:** The active V2-033 spec and review-clean Plan 26 runtime types control. This plan does not add a route or an `import_kind` request parameter; it publishes an additive server-owned response fact.

## Foundation Usage Evidence And Dependencies

- API lifecycle, route registry, snapshots, generation, and compatibility: extend V2-050 only.
- Runtime DTO authority: exact Plan 26 reviewed head.
- Required reviewed ancestors: Plan 27 `APPROVE_SLICE_SCOPE` against the exact
  Plan 26 runtime head, plus V2-050 Plan 10
  `combined_slice_scope_verdict: APPROVE_SLICE_SCOPE` against the exact Plan 09
  head in
  `docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/review-verdict.json`.
  The exact Plan 10 evidence commit is the last commit touching that verdict
  artifact and must contain all five Plan 10 coordinator artifacts with commit
  message `docs(v2-050): record required response exception review`. Both
  reviewed heads and the Plan 09/10 commits must be ancestors of the Plan 28
  checkout; otherwise stop before editing or generation.
- Forbidden: client-supplied kind, new route/method/operation ID, a second OpenAPI generator/client, public exposure of internal routes, upload/storage fields, raw-value weakening, or catalog/stock authority.
- New foundation introduced: No.

## Files

> **Minimal planning ownership expansion:** V2-050 Plan 09 discovered that its
> live compatibility reports must remain `not_applicable` because the pre-Plan-28
> OpenAPI has no `import_kind`. This consumer plan therefore owns the first
> actual live additive/exception-ID assertion; no additional implementation
> authority or file is introduced by this clarification.

- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/route_record_test.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/api/openapi_test.go`
- Modify: `services/core/internal/api/openapi_importparser_contract_test.go`
- Modify: `services/core/internal/apiversioning/route_scan_test.go`
- Modify: `packages/api-contracts/openapi/core.v1.json`
- Modify: `packages/api-contracts/openapi/core-service.v1.openapi.json`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Modify/generated: `packages/api-client-ts/src/generated/core.ts`
- Modify: `packages/api-client-ts/src/index.ts`
- Modify: `packages/api-client-ts/openapi-client-manifest.json`
- Modify: `packages/api-client-ts/src/client.test.mjs`
- Modify: `scripts/repo/api-gate.ts`
- Modify: `scripts/repo/api-gate.test.mjs`

No route-registry migration is needed because method, path, namespace, auth class, capability, idempotency, schema version, and status do not change. If execution discovers an actual registry mismatch, stop this slice and prove the mismatch before expanding ownership.

## Mandatory Skills And Execution Order

- [ ] Use Ponytail `full`, `executing-plans`, `test-driven-development`, `zapna-pii-scrubber-india`, `systematic-debugging`, and `verification-before-completion`.
- [ ] Start only after Plan 27 approves the exact runtime head and V2-050 Plan 10 approves the exact Plan 09 head. Parse `docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/review-verdict.json`, require `combined_slice_scope_verdict: APPROVE_SLICE_SCOPE`, `v2_033_plan_28_gate: OPEN`, and its reviewed Plan 09 head; derive the exact Plan 10 evidence commit with `git log -1 --format=%H -- docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/review-verdict.json`, require its subject to equal `docs(v2-050): record required response exception review`, and use `git merge-base --is-ancestor` to prove both the reviewed Plan 09 head and Plan 10 evidence commit are ancestors of the checkout. Serialize OpenAPI generation and generated-client edits.
- [ ] Run generation, Go/Node tests, and API gates only through `zapna-cloud-worker`.

## Tasks

### Task 1: Lock The Additive Contract

- [ ] Add failing runtime/OpenAPI tests requiring `import_kind` with exact enum `stock_sheet | fresh_produce_sheet` in the parse-create response, safe summary, row-list data, scrubbed sample, and staged handoff schemas.
- [ ] Add negative tests proving parse-create request, path/query/header parameters, cursor payload, row objects, and River job schemas cannot accept or override `import_kind`.
- [ ] Keep all five methods, paths, operation IDs, capabilities, auth classes, idempotency metadata, internal headers, response status codes, and public/internal visibility byte-for-byte equivalent except for generated schema digests.
- [ ] Require every V2-033 example to carry a valid kind where the response schema requires it. Examples remain synthetic and contain no raw real rows, PII, object keys, signed URLs, filenames as authority, or publish instructions.

### Task 2: Generate Canonical Artifacts

- [ ] Generate the canonical core, service, and storefront snapshots using the existing V2-050 generator. Do not hand-edit generated JSON or TypeScript.
- [ ] Regenerate `packages/api-client-ts/src/generated/core.ts`, exports, and manifest. Public generated response types expose the closed union; internal operations follow the existing V2-050 exclusion/visibility policy.
- [ ] Confirm old clients remain compatible with the additive response property and no existing property changes optionality, type, enum, status, or meaning.

### Task 3: Deepen Existing Gates Minimally

- [ ] Extend the current V2-033 API gate inventory to compare runtime, route records, all applicable OpenAPI snapshots, generated output, and the active spec for the exact kind enum and required response placement.
- [ ] Run the V2-050 named-exception classifier against the actual generated service/storefront documents. In both `api:compat --spec V2-050` and `--spec V2-033`, require `required_response_exception_changes` to contain exactly the eight authorized location-preserving additions, each tagged `required_response_exception_id: "v2_033_import_kind_required_response_addition_v1"`, and require the sorted unique ID array to contain only that ID. Do not require the entire compatibility report to contain only eight changes: ordinary frozen-baseline route/schema additions remain separately visible in `ordinary_compatibility_changes`, and their canonical sets/digests must exactly equal the corresponding pre-Plan-28 values recorded by Plan 09. `not_applicable`, a missing/extra tagged entry or ID, changed ordinary set/digest, or new unrelated drift is a failure.
- [ ] Add artifact-shaped mutations for missing kind, open/string-only kind, an image/unknown kind, kind present in create input, stale generated output, and mismatch between public/service snapshots.
- [ ] Keep forbidden-scope protections intact: no old ERP routes/contracts, live adapters, V2-048, object handles, AI publish, or canonical catalog/stock writers.
- [ ] Reuse existing scripts and package commands; do not add a new gate runner or package.

## Focused Cloud Verification

Run only these commands through `C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1 run -RemoteCommand` against the exact source snapshot:

```powershell
Push-Location services/core
go test ./internal/api ./internal/apiversioning -run "Test.*V2033.*(ImportKind|OpenAPI|Route)|Test.*ImportParse.*Contract" -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
node --experimental-strip-types --test --test-name-pattern "V2-033|import_kind" scripts/repo/api-gate.test.mjs packages/api-client-ts/src/client.test.mjs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:generate --report json --spec V2-033
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:lint --report json --spec V2-033
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:check-drift --report json --spec V2-033
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$v2050CompatArtifact = "/var/tmp/v2-033-plan28/api-compat-v2-050.json"
$v2033CompatArtifact = "/var/tmp/v2-033-plan28/api-compat-v2-033.json"
New-Item -ItemType Directory -Force (Split-Path $v2050CompatArtifact) | Out-Null
corepack pnpm api:compat --report json --spec V2-050 | Tee-Object -FilePath $v2050CompatArtifact
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:compat --report json --spec V2-033 | Tee-Object -FilePath $v2033CompatArtifact
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
if (-not (Test-Path $v2050CompatArtifact) -or -not (Test-Path $v2033CompatArtifact)) { exit 1 }
Write-Output "V2-050 compatibility artifact: $v2050CompatArtifact"
Write-Output "V2-033 compatibility artifact: $v2033CompatArtifact"
exit 0
```

Expected: every command exits `0`; the V2-050 compatibility command runs first and fails fast before V2-033 on error; both named JSON artifact paths exist; generation leaves no drift; `import_kind` is a required closed response field in each declared lineage schema, absent from create input, and represented as the same TypeScript union. Each report's exception subset contains exactly the eight tagged additions and only `v2_033_import_kind_required_response_addition_v1`; its separate ordinary set/digest equals Plan 09 evidence and contains no new unrelated drift.

Run local `git diff --check`, inspect generated diffs for scope and unsafe examples, and record exact commands, exits, summaries, source SHA, generator/tool versions, artifact digests, and cloud paths.

## Acceptance Criteria

- [ ] Runtime, route contracts, OpenAPI snapshots, generated TypeScript, examples, and API gates agree on the exact two-value kind.
- [ ] The create request and all queue/authority inputs remain kind-free.
- [ ] The change is additive and old-client compatible.
- [ ] Actual V2-050 and V2-033 compatibility reports carry exactly eight tagged exception additions and only the named V2-050 exception ID; their separate ordinary sets equal Plan 09 evidence. The Plan 09 `not_applicable` exception state is no longer accepted after generation.
- [ ] Internal routes remain internal and privacy/authority constraints remain unchanged.
- [ ] No route migration, parallel generator/client, upload authority, catalog/stock writer, or V2-048 behavior is introduced.
