# V2-029 OpenAPI Generated Client Contract Gates Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Publish V2-029 route and schema contracts through the established OpenAPI/generated-client pipeline and add gates that prevent unsafe contract drift.

**Architecture:** This slice consumes final route records from Plans 04 and 06 and explicitly amends the V2-050 public-client boundary without replacing its artifacts. A separately named full runtime snapshot retains public and hidden/internal server contracts. A deterministic, signal-validated reachability filter produces `storefront-api.v1.openapi.json`; V2-050's `core.v1.json` remains an exact storefront compatibility alias, and the one existing TypeScript client is generated only from the filtered storefront snapshot. This slice does not add a second client, manual route string, or V2-048 flag contract.

**Tech Stack:** OpenAPI, Redocly CLI, openapi-typescript, Node.js 22.16.0, pnpm 10.12.1, existing V2-050 API gates.

---

## Source Inputs

- Primary spec sections: API Contract, Stable Problem Codes, Verification Evidence.
- Prerequisites: Plans 04 and 06.
- Existing contract roots: `packages/api-contracts/openapi`, `packages/api-client-ts/src/generated/core.ts`, `scripts/repo/api-gate.ts`.

## Mandatory Worker Skills

- [x] Use `using-git-worktrees`, `test-driven-development`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.

## Owned Files And Directories

- Create: `packages/api-contracts/openapi/core-service.v1.openapi.json`
- Create: `packages/api-contracts/openapi/core-service.v1.compat-baseline.json`
- Modify: `packages/api-contracts/openapi/core.v1.json` only as an exact V2-050 storefront compatibility alias
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Preserve or promote only through the existing V2-050 release process: `packages/api-contracts/openapi/core.v1.compat-baseline.json` as an exact alias
- Preserve through compatibility evaluation: `packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json`
- Modify: `packages/api-contracts/redocly.yaml`
- Modify: `packages/api-client-ts/src/generated/core.ts`
- Modify: `packages/api-client-ts/openapi-client-manifest.json`
- Modify: `scripts/repo/api-gate.ts`
- Modify: `scripts/repo/api-gate.test.mjs`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/route_record_test.go`
- Modify: `services/core/internal/api/health.go`
- Modify: `services/core/internal/api/openapi_test.go`
- Modify: `services/core/internal/apiversioning/namespace.go`
- Modify: `services/core/internal/apiversioning/namespace_test.go`
- Modify: `tools/storefront-api-usage/src/cli.mjs`
- Modify: `tools/storefront-api-usage/src/storefront-api-usage.test.mjs`
- Create: `docs/release/production-readiness/v2-029/v2-050-client-boundary-amendment.md`
- Create after completion: `docs/release/production-readiness/v2-029/plan-07-verification.md`

## Draft PR Continuity

- [x] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [x] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

### Phase A — gate and namespace bootstrap after Plans 02 and 03

- [x] Add failing API-gate tests that route `--spec V2-029` to V2-029 rather than the V2-004 fallback and recognize canonical `/v1/uploads` plus shared `/v1/internal` without admitting arbitrary roots.
- [x] Require namespace surface parity: `/v1/uploads -> uploads` and `/v1/internal -> internal` in migration rows, runtime derivation, route metadata, and gate fixtures.
- [x] Reuse and verify Plan 02's canonical `/v1/uploads` and shared `/v1/internal` persistence/runtime entries; extend only V2-029 API-gate dispatch, route-root recognition, and gate fixtures enough for Plans 04 and 06 to add contract-first routes. Do not create a second namespace source. Run `node --experimental-strip-types --test --test-name-pattern "V2-029|V2-050" scripts/repo/api-gate.test.mjs` and `go test ./internal/apiversioning -count=1`, commit/push Phase A, and record Plan 07 as in progress; do not mark the slice complete.

### Phase B — final contracts after Plans 04 and 06

- [x] Add failing API-gate tests for the five public V2-029 routes and two internal readiness routes, exact methods and operation IDs (`createStockSheetUpload`, `createProductImageUpload`, `finalizeUpload`, `getUploadMetadata`, `cancelUpload`, `getUploadReadyForParse`, `getUploadReadyImage`), including `upload.finalize.request` on the public finalize route, capability/auth classes, internal-version header on readiness, and idempotency header/strategy on every mutation.
- [x] Add failing tests that require the ten centrally registered upload problem codes with the Plan 00 status/retryability pairs and reject `system.internal` substitution or untyped generic errors for known upload states.
- [x] Add failing schema tests for allowed kinds/states, checksum field, safe dimensions, safe variant reference, size bounds, and absence of storage keys, signed URLs, raw scan payloads, raw EXIF, and source sheet data in examples or schemas.
- [x] Add a contract test proving resource-refresh idempotency descriptors are persistence-only and never appear as response schemas. Signed URL/policy/form fields may appear only in immediate create responses, with `Cache-Control: no-store`; metadata, finalize, cancel, readiness, examples, and errors must not contain them.
- [x] Add failing compatibility tests that reject removed V2-029 operations, a changed idempotency requirement, an unsafe new response field, or a public route for an internal readiness operation.
- [x] Gate the cancel route's Owner-only uploader predicate and prove generated metadata cannot imply Operator cancellation authority.
- [x] Contract the optional canonical `X-Zapna-Support-Case-ID` UUID header on `GET /v1/uploads/{upload_id}` only. It is an untrusted lookup key, never an authorization claim; it must be absent from create/finalize/cancel/readiness routes, every request/response body, and query parameters. The generated public client may expose only this typed optional metadata-read header and must not expose bind/revoke/resolver operations. Add route-record/OpenAPI/client tests proving malformed values and ordinary-tenant injection reach the same hidden-object behavior, the header cannot select the support path without a server-classified support/security actor, and no case ID appears in examples or responses.
- [x] Reconcile the generated V2-026 action-metadata addition without turning it into an API route: `v2_029_upload_support_case_bind` has exact operation identity `CLI upload-access-provision bind` and may exist in the existing auth-action metadata module, but it must be absent from DB HTTP route rows, runtime/OpenAPI operations, storefront paths, and `ZapnaApiClient` methods. A route-like pattern or public bind/revoke/resolver operation fails the gate.
- [x] Extend API metadata and OpenAPI models through the existing route-record generation path. Keep examples synthetic, opaque, and free of sensitive file or customer data.
- [x] Emit authoritative boolean `x-zapna-internal` and `x-zapna-hidden` extensions from every route record alongside the existing auth audience/class extensions. Repair `/readiness` so handler OpenAPI metadata agrees with the runtime record (`internal` audience, internal-network auth, `Internal=true`), and add tests that compare path, auth class, audience, internal, and hidden visibility before any filtering occurs.
- [x] Record the additive V2-050 boundary amendment: `core.v1.json` and its baseline remain exact storefront aliases; `core-service.v1.openapi.json` and its baseline become the non-client full runtime artifacts. Gate alias equality so V2-029 cannot repurpose a V2-050 compatibility path.
- [x] Keep all seven V2-029 routes in `core-service.v1.openapi.json`. Before writing `storefront-api.v1.openapi.json`, validate the visibility matrix, then remove operations with an internal path, `x-zapna-hidden=true`, `x-zapna-internal=true`, an internal audience, or a non-client auth class. Internal-network routes and `/v1/internal/*`, `/readiness`, `/metrics`, and `/v1/openapi.json` must declare internal visibility; a contradictory signal is a hard failure. Prune components unreachable from remaining public operations, copy the filtered document to both V2-050 storefront aliases, then generate the one TypeScript client and manifest.
- [x] Do not rewrite the frozen V2-050 compatibility baseline to hide removed operations. Classify a removal as a non-public boundary correction only when the baseline path/auth/audience signals prove the operation was never public-client authorized, the current full service artifact retains it, and the repository usage scan proves no TypeScript consumer. Ambiguous or public removals remain breaking and require the existing V2-050 major-version/emergency-exception process. Add negative tests proving a baseline refresh, a public removal, or a signal mismatch cannot bypass compatibility.
- [x] Add V2-024/V2-050 regression and compatibility evidence for the boundary amendment: all existing and V2-029 internal service operations remain in the full service contract but are absent from the current storefront snapshot, current `core.v1.json` alias, generated `paths`, generated components, and `ZapnaApiClient`. The frozen storefront/core compatibility baselines deliberately retain previously exposed internal operations so the boundary-only classifier is exercised. Verify repository usage has no dependency on the formerly exposed internal TypeScript methods; do not create a second internal client.
- [x] Extend `api:lint`, `api:check-drift`, and `api:compat` so `--spec V2-029` reports route, idempotency, internal-route, safe-schema, and compatibility evidence.
- [x] Reconcile exactly seven DB route rows and full service operations with runtime route records, operation IDs, auth/capability/visibility metadata, namespace ownership, lifecycle enums, and stable problem codes. Reconcile only the five public operations with the storefront snapshot/aliases/generated manifest; any boundary mismatch fails the gate.

## Slice Completion Record

- [x] Record Phase A and Phase B commands, exit codes, summaries, artifacts, and commits in `docs/release/production-readiness/v2-029/plan-07-verification.md`.
- [x] After Phase B, obtain an independent GPT-5.6 Luna high review with no valid blocking or material finding; fix findings and rerun verification/review when needed.
- [x] Only then check verified task/acceptance boxes, update Plan 00's ledger with exact commits, commit the final status/evidence delta, and push the existing draft PR branch.

## Verification Commands

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
Invoke-CheckedNative { node --experimental-strip-types --test scripts/repo/api-gate.test.mjs }
Push-Location services/core; go test ./internal/apiversioning ./internal/api -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Invoke-CheckedNative { corepack pnpm api:generate --report json --spec V2-029 }
Invoke-CheckedNative { corepack pnpm api:lint --report json --spec V2-029 }
Invoke-CheckedNative { corepack pnpm api:check-drift --report json --spec V2-029 }
Invoke-CheckedNative { corepack pnpm api:compat --report json --spec V2-029 }
Invoke-CheckedNative { corepack pnpm api:lint --report json --spec V2-024 }
Invoke-CheckedNative { corepack pnpm api:check-drift --report json --spec V2-024 }
Invoke-CheckedNative { corepack pnpm api:compat --report json --spec V2-024 }
Invoke-CheckedNative { corepack pnpm api:lint --report json --spec V2-050 }
Invoke-CheckedNative { corepack pnpm api:check-drift --report json --spec V2-050 }
Invoke-CheckedNative { corepack pnpm api:compat --report json --spec V2-050 }
Invoke-CheckedNative { corepack pnpm storefront-api:usage --report json --spec V2-050 }
Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

## Acceptance Criteria

- [x] OpenAPI and the generated client are the only V2-029 route/type source for Zapna-owned consumers.
- [x] Contract examples and models contain safe metadata only.
- [x] Mutations remain idempotent and internal readiness remains non-public.
- [x] The support-case transport is limited to the one metadata-read header; durable binding and resolution remain server-only and no client-visible surface grants support authority.
- [x] Contract gates reject unsafe drift without depending on V2-048.
- [x] The DB registry, runtime route inventory, full service snapshot, V2-050 storefront/alias snapshots, generated client, and manifest agree at their declared boundary; internal readiness stays hidden from public clients.
