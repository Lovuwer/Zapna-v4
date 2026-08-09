# V2-013 Trusted Profile Validation Client Integration Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` and
> `test-driven-development` to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Serialize Plan 26's accepted trusted validation mode once through
V2-050 and make `/operator/imports` use it through the generated client.

**Architecture:** V2-050 adds the optional closed
`preview_source: "trusted_mapping_profile"` field to the existing validation
request and regenerates the canonical client once. V2-013 sends that mode with
an exact active profile and `rows: []`. It stops crawling the public staged-row
API for validation and continues to render only V2-025 preview results. No
route, capability, persistence, or product behavior is introduced here.

**Tech Stack:** Huma/OpenAPI 3.1, generated TypeScript client, Next 15.5.21,
React 19.1.0, retained V2-013 host, Chrome.

---

**Base:** `d19ed287b680c73d0e453225809f02f9948e20c0`

Execution prerequisite: the independently review-clean Plan 26 product commit
must be the direct integration ancestor before this plan is executed.

## Authority and scope

Module decision: **extend** the V2-050 serialized
`ValidateCatalogImportRunRequest` and the existing V2-013 controller. Plan 26
owns product semantics. This plan owns no product persistence or authorization.

Owned implementation paths:

- `services/core/internal/api/openapi.go`
- `services/core/internal/api/operator_import_openapi_test.go`
- `packages/api-contracts/openapi/core-service.v1.openapi.json`
- `packages/api-contracts/openapi/core.v1.json`
- `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- `packages/api-client-ts/src/generated/core.ts`
- `packages/api-client-ts/openapi-client-manifest.json`
- `apps/operator-dashboard/src/imports/import-control-room-controller.ts`
- `apps/operator-dashboard/src/imports/import-control-room-controller.test.ts`

Plan and capsule paths are also owned. No generated file may be hand-edited.

## Tasks

### Task 1: Pin the generated-client and controller gap RED

- [ ] Add an OpenAPI assertion that
      `ValidateCatalogImportRunRequest.preview_source` is optional, closed to
      exactly `trusted_mapping_profile`, and pins `rows` as required and
      non-null. Trusted mode must serialize a literal `rows: []`; omitted and
      JSON-null rows are never valid. The schema must expose no raw/source
      value fields.
- [ ] Add a controller test with an active profile and intentionally redacted
      staged rows. Require one validation request with exact run/parse/profile
      versions, `preview_source: "trusted_mapping_profile"`, `rows: []`, and
      zero `listImportParseRunRows` calls. Current code must fail this test.
- [ ] Run both exact selectors through `zapna-cloud-worker` and record RED.

### Task 2: Serialize V2-050 once

- [ ] Add the optional field to `ValidateCatalogImportRunRequest` and register
      it with the existing closed-enum finalizer.
- [ ] Run `corepack pnpm api:generate` once from the exact candidate.
- [ ] Accept only deterministic changes to the three canonical OpenAPI
      snapshots, generated Core client, and generated manifest. Require the
      generator's complete file manifest and byte-identical second generation.
- [ ] Run the focused OpenAPI tests and generated-client typecheck. Do not
      refresh compatibility baselines.

### Task 3: Switch V2-013 to backend-owned preview construction

- [ ] Build the validation body only from server-issued import/parse/profile
      coordinates plus stock mode, explicit trusted source, and `rows: []`.
- [ ] Remove the validation-time staged-row crawl, validation-only
      `stagedRows` state, and `buildValidationBody` candidate reconstruction
      when no other call site exists.
- [ ] Keep preview read, row decisions, approval, apply, refresh,
      cancellation, and quarantine behavior unchanged.
- [ ] Add tests for exact generated request shape, inactive-profile
      quarantine, retry/cancellation, zero safe-row reads, and absence of
      raw/source values in controller state or serialized requests.
- [ ] Run focused import, browser, accessibility, typecheck, and build gates.

### Task 4: Review, refresh, and complete the retained run

- [ ] Run `repo:verify:changed`, exact generated-output scope, and
      `git diff --check`. Obtain independent review over contract closure,
      generated drift, privacy, retry/restart, and controller behavior. Repair
      every confirmed P0-P2 and narrowly rereview.
- [ ] Rebuild only the integrated Core and dashboard from the review-clean
      candidate. Preserve the synthetic database, object storage, V2-026
      identities, Windows tunnel, and retained run.
- [ ] In Chrome, refresh the same run and require:

```text
trusted validation -> visible preview -> recoverable mapping/validation
correction -> decisions -> protected approval -> atomic apply ->
V2-024 catalog and stock confirmation
```

- [ ] Record only safe operation names, counts, statuses, hashes, durations,
      and screenshots. Never record raw/source cells, cursors, cookies, signed
      fields, proof tokens, prompts, provider responses, or secrets.
- [ ] Leave the worker, host processes, and tunnel running for user testing.

## Focused verification

All commands run through `zapna-cloud-worker` from the exact candidate:

```text
cd services/core && go test -count=1 ./internal/api -run '^TestOpenAPIV2050OperatorImport(SchemasStayWithinReviewedBoundary|RoutesPublishExactOperations)$'
corepack pnpm --filter @zapna/operator-dashboard exec vitest run src/imports/import-control-room-controller.test.ts
corepack pnpm api:generate
corepack pnpm --filter @zapna/api-client-ts typecheck
corepack pnpm --filter @zapna/operator-dashboard exec playwright test src/imports/imports.spec.ts
corepack pnpm --filter @zapna/operator-dashboard typecheck
corepack pnpm --filter @zapna/operator-dashboard build
corepack pnpm repo:verify:changed --base d19ed287b680c73d0e453225809f02f9948e20c0
```

Then run exact scope, `git diff --check`, independent review, candidate-bound
host refresh, and the resumed Chrome walkthrough.

## Acceptance

- [ ] The generated client publishes the exact optional closed mode.
- [ ] V2-013 validates with `rows: []` and never reads protected profile source
      cells or crawls public staged rows for candidate construction.
- [ ] The retained 6,300-row run reaches preview and completes protected
      approval, atomic apply, and V2-024 publication confirmation.
- [ ] Worker, host, and tunnel remain running for user testing.
