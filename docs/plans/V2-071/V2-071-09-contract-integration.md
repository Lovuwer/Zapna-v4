# V2-071 API And Generated-Client Contract Integration Plan

> **For agentic workers:** Execute only in the designated Phase 1 contract-integration worktree after product contracts merge. Use `ponytail:ponytail` full and the repository generation pipeline.

**Goal:** Publish the five stable V2-071 operations, schemas, problem responses, route facts, fixtures, and generated TypeScript client without adding runtime behavior.

**Bounded scope:** This later integration slice owns only the architecture-hardening contract reservation. It must not edit product behavior, migrations, orderroot, runtime wiring, jobs, shared DB queries, or generated SQLC.

**Architecture:** Huma Go DTOs/registrations are the single source. Existing repository generation emits full-service/storefront JSON and TypeScript, and V2-050 compatibility gates compare the additive contract.

**Tech Stack:** Go 1.26.4, Huma v2, Redocly 2.35.1, openapi-typescript 7.8.0, Node 22.16.0, pnpm 10.12.1.

---

## Merge Gates And Skills

- Merged Plans 05/06 with stable handler DTOs.
- Merged Plan 07/08 selected-slot/version/problem contract for any order-facing schema reference.
- Merged V2-050 API foundation. If any contract exists only in a worktree, block.
- Merged architecture-hardening reservation amendment assigning every exact file below to this one contract-integration worktree; otherwise block.
- Owning specs: V2-050 API lifecycle plus V2-071 route contract. Forbidden: V2-048, hold routes, and invented order admission routes.
- Required skills: `using-git-worktrees`, `ponytail:ponytail`, `codebase-design`, `test-driven-development`, `golang-testing`, `golang-security`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, `requesting-code-review`.

## Exact Owned Files

- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/route_record_test.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/api/openapi_test.go`
- Modify: `scripts/repo/api-gate.ts`
- Modify: `scripts/repo/api-gate.test.mjs`
- Create: `packages/api-contracts/fixtures/v2-071-fulfilment-windows.valid.json`
- Create: `packages/api-contracts/fixtures/v2-071-fulfilment-windows.invalid.json`
- Regenerate: `packages/api-contracts/openapi/core-service.v1.openapi.json`
- Regenerate: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Regenerate: `packages/api-contracts/openapi/core.v1.json`
- Regenerate: `packages/api-client-ts/src/generated/core.ts`
- Regenerate: `packages/api-client-ts/openapi-client-manifest.json`

`services/core/internal/api/openapi.go` plus registered Huma handler DTOs are canonical. The three OpenAPI JSON files and TypeScript artifacts are generator-owned; never hand-edit them. Compatibility baselines remain unchanged for this additive release.

## Published Contract

Add exactly the five Plan 00 method/path/operation IDs. GETs have no idempotency header. Both POSTs require the existing idempotency header contract and advertise their stable scopes. All responses use the existing V2-004 problem envelope and enumerate only applicable V2-071 problem codes.

Schemas publish: mode `delivery|pickup`, slot state, local service date, UTC start/end/cutoff/picking release, slot/template version, advisory marker, safe availability, effective future template input, expected version, and close response. Tenant/store/outlet/actor/customer identity, raw capacity for customer if not required, address, coordinates, quote payload, and internal counters/events are not request-trusted fields.

Extend the merged canonical `CheckoutQuoteResponse` and `CreateOrderRequest` Huma DTOs in `services/core/internal/api/openapi.go` with one shared `FulfilmentWindowSelection` containing `slot_id`, `slot_version`, and `mode`. Quote ID/version remain the canonical V2-068 quote precondition outside this shared selection. Serviceability version is trusted stored-quote metadata returned by the quote response and reloaded server-side, never a request-authored selection field. If V2-068/V2-003 merge with different canonical type names, stop and amend this exact file/type manifest before editing. `fulfilment_window.quote_stale` and `.unserviceable` expose every Plan 01 `Problem.meta.current_facts` field, including explicit `delivery_serviceable=false`.

```go
type FulfilmentWindowSelection struct {
    SlotID      string `json:"slot_id" format:"uuid" required:"true"`
    SlotVersion int64  `json:"slot_version" minimum:"1" required:"true"`
    Mode        string `json:"mode" enum:"delivery,pickup" required:"true"`
}
```

Register the exact five Plan 00 `RouteRecord` values; do not add a route for the shared selection DTO.

No `/hold`, `/confirm-hold`, `/release-hold`, hold token, expiry, waitlist, or capacity reservation operation/schema may appear.

## Tasks

### Task 1: Make V2-071 a real gate target

- [ ] Add RED tests proving `--spec V2-071` selects V2-071 operations and fails if they are absent; unknown specs must fail closed rather than fall back to V2-001.
- [ ] Extend the smallest existing API-gate mapping/registry. Do not build a second generator.

### Task 2: Route records and source schemas

- [ ] Add RED route-record tests for exact method/path/operation, stable lifecycle, auth capability, idempotency scope, and rate policy.
- [ ] Add the five records and source schemas. `/v1/customer` and `/v1/operator` already exist; add no namespace migration.
- [ ] Add negative tests for duplicate operation IDs, missing problems, body scope fields, and any hold route/schema.

### Task 3: Order-selection contract

- [ ] Add RED Go/OpenAPI tests that quote response and order-create request round-trip the same `slot_id`, `slot_version`, and `mode`; canonical quote ID/version remains outside the selection; stale cart/address/quote/slot/mode/serviceability cases expose every safe current-facts field including explicit false serviceability.
- [ ] Extend the two merged DTOs in canonical Go source and assert generated TypeScript exports the shared selection in both operations.
- [ ] Add negative assertions for a hold token/expiry/resource and any request-trusted counter.

### Task 4: Compatibility fixtures

- [ ] Add synthetic request/response fixtures for delivery/pickup advisory, future template create/replay/version conflict/confirmed-orders rejection, operator list, close success with existing bookings, close replay/version conflict, and every applicable stable problem.
- [ ] Validate UUID/time/date/version bounds and reject unknown fields.
- [ ] PII scan fixtures for real-looking phone/address/coordinates/tokens/keys.

### Task 5: Generate and prove drift/compatibility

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
exit $code
```

Expected: all exit `0`. After the first generation, record `git diff --binary` hash for the five generated artifacts; run generation again and prove that hash is unchanged. Record JSON report paths.

```powershell
$generated = @(
  'packages/api-contracts/openapi/core-service.v1.openapi.json',
  'packages/api-contracts/openapi/storefront-api.v1.openapi.json',
  'packages/api-contracts/openapi/core.v1.json',
  'packages/api-client-ts/src/generated/core.ts',
  'packages/api-client-ts/openapi-client-manifest.json'
)
$first = (git diff --binary -- $generated | git hash-object --stdin).Trim()
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:generate --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$second = (git diff --binary -- $generated | git hash-object --stdin).Trim()
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
if ($first -ne $second) { throw "Second generation changed artifacts: $first -> $second" }
```

### Task 6: Commit and review

- [ ] Verify generated diffs correspond only to the five operations and referenced schemas; no unrelated formatting churn.
- [ ] Stage exactly the owned contract/generated files; commit `feat(v2-071): publish fulfilment window API`.
- [ ] Request Plan 10 before runtime integration.

## Acceptance Criteria

- [ ] Five and only five stable V2-071 routes are in canonical source, route records, fixtures, and generated client.
- [ ] `--spec V2-071` is real and fail-closed; no V2-001 fallback.
- [ ] Generation, drift, compatibility, usage, typecheck, and Go contract tests pass.
- [ ] No product/runtime/order/migration/SQLC path or hold contract changed.
