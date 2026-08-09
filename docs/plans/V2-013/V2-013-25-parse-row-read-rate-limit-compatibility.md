# V2-013 Parse-Row Read Rate-Limit Compatibility Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use
> `executing-plans` to implement this plan task-by-task. Steps use checkbox
> (`- [ ]`) syntax for tracking.

**Goal:** Let the bounded `/operator/imports` control room read every immutable
V2-033 staged row needed for a V2-025 validation preview without hitting a
write-class rate limit.

**Architecture:** Extend the existing V2-033 public staged-row `GET` route and
V2-050 route metadata. Keep the accepted 99-row page maximum, signed cursor,
tenant/capability/object checks, raw-value guard, audit, RLS, and V2-025
validation authority unchanged. Classify only the paginated rows route with
the repository's established `catalog.read.default.v1` policy, which already
owns operator-import and import-downstream safe reads.

**Tech Stack:** Go 1.26.4, V2-033 staged-row API, V2-050 `RouteRecord`, canonical
OpenAPI generation, retained V2-013 operator host, Chrome.

---

**Base:** `f0829b0653c87152240dde40e2cbc4c54a734c03`

## Reproduced defect

- The accepted value-only stock fixture stages 6,300 data rows.
- V2-033 limits the public row projection to 99 rows per page, so the V2-013
  controller must issue 64 sequential `GET` requests.
- Chrome and the retained Core returned `200` for pages 1-20 and
  `429 rate.limit.exceeded` for page 21.
- `parseRunRowsRouteRecord` inherits `admin.high_risk.default.v1`, whose
  committed contract is a 20-per-60-second `POST` policy.
- The controller therefore cannot construct a complete V2-025 validation
  candidate for any staged run above 1,980 rows.

## Authority and scope

Module decision: **extend** the existing V2-033 staged-row read route and V2-050
route metadata consumed by V2-013.

Owned implementation paths:

- `services/core/internal/api/route_record.go`
- `services/core/internal/api/route_record_test.go`
- `services/core/internal/httpserver/parse_run_read_test.go`
- `packages/api-contracts/openapi/core-service.v1.openapi.json`
- `packages/api-contracts/openapi/core.v1.json`
- `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- `packages/api-client-ts/openapi-client-manifest.json`

Plan and capsule paths are also owned. No migration, handler, controller,
generated TypeScript client, persistence, auth, RLS, cursor, raw-value, upload,
mapping, validation, approval, apply, catalog, or stock authority changes.

## Tasks

### Task 1: Pin the runtime regression

- [ ] Add `TestParseRunRowsRouteAllowsFullSheetPaginationBudget` to
      `services/core/internal/httpserver/parse_run_read_test.go`. Construct the
      existing real public handler and issue 64 authenticated, same-tenant
      staged-row `GET` requests. Require every response to remain `200`; the
      current route must fail at request 21 with `429`.
- [ ] Add an exact assertion to
      `TestV2033SummaryRowsRoutesPublishSafeContracts` that the rows record uses
      `catalog.read.default.v1`. Do not change the summary route in this slice.
- [ ] Run the two selectors through `zapna-cloud-worker` and record the expected
      RED caused only by the inherited high-risk policy.

### Task 2: Make the minimal route correction

- [ ] After `parseRunReadRouteRecord(record)` in
      `parseRunRowsRouteRecord`, assign:

      ```go
      record.RateLimitPolicyKey = "catalog.read.default.v1"
      ```

- [ ] Do not change the route method, path, capability, object predicate,
      audit event, errors, pagination maximum, cursor fields, raw guard, or
      examples.
- [ ] Rerun the exact Task 1 selectors through the worker and require GREEN.

### Task 3: Reconcile the serialized contract

- [ ] Run `corepack pnpm api:generate` once from the exact candidate snapshot.
- [ ] Accept only the three canonical OpenAPI snapshot changes and the
      OpenAPI-digest update in `packages/api-client-ts/openapi-client-manifest.json`.
      The generated TypeScript client must remain byte-identical because the
      request/response schema is unchanged.
- [ ] Run the focused V2-033 route/OpenAPI and runtime-policy selectors through
      the worker.
- [ ] Run `corepack pnpm repo:verify:changed --base
      f0829b0653c87152240dde40e2cbc4c54a734c03`.

### Task 4: Prove the retained flow

- [ ] Refresh only the exact retained host source snapshot and integrated Core
      from the review candidate. Preserve synthetic V2-029 storage/database
      state, V2-026 identities, and the running Windows tunnel.
- [ ] Reopen the server-owned import run in Chrome and retry validation.
- [ ] Require at least 64 successful staged-row pages with no `429`, followed
      by a successful V2-025 validation request and visible preview.
- [ ] Continue the accepted Plan 23 creator/approver walkthrough through
      protected approval, atomic apply, and V2-024 catalog/stock confirmation.
- [ ] Record only safe operation names, counts, statuses, hashes, durations,
      and screenshots. Never record raw rows, cursors, cookies, signed fields,
      proof tokens, prompts, provider responses, or secrets.

## Focused verification

All build, test, generation, and runtime commands run through
`zapna-cloud-worker` from an exact candidate snapshot:

```text
cd services/core && go test -count=1 ./internal/api -run '^TestV2033SummaryRowsRoutesPublishSafeContracts$'
cd services/core && go test -count=1 ./internal/httpserver -run '^TestParseRunRowsRouteAllowsFullSheetPaginationBudget$'
corepack pnpm api:generate
cd services/core && go test -count=1 ./internal/api ./internal/httpserver -run '^Test(V2033SummaryRowsRoutesPublishSafeContracts|V2033RouteRegistrySeedMatchesRuntimeContract|RuntimeRateLimitPoliciesMatchCommittedConfig|ParseRunSummaryRowsRoutesUseSharedSecurityAndHandlers|ParseRunRowsRouteAllowsFullSheetPaginationBudget)$'
corepack pnpm repo:verify:changed --base f0829b0653c87152240dde40e2cbc4c54a734c03
```

Then run `git diff --check`, exact-scope checks, candidate-bound independent
review, and the resumed Chrome walkthrough. Repair confirmed P0-P2 findings
before landing.

## Acceptance

- [ ] A 6,300-row staged run can be read in 64 bounded signed-cursor pages
      without rate-limit failure.
- [ ] The route remains a tenant-scoped, capability-protected, audited safe
      projection and raw values remain default-denied.
- [ ] No page-size, security, persistence, validation, approval, apply, or
      publication authority is weakened or duplicated.
- [ ] The retained `/operator/imports` flow proceeds beyond validation and
      completes the remaining accepted Plan 23 evidence.
