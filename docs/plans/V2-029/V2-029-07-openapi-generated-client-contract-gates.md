# V2-029 OpenAPI Generated Client Contract Gates Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Publish V2-029 route and schema contracts through the established OpenAPI/generated-client pipeline and add gates that prevent unsafe contract drift.

**Architecture:** This slice consumes final route records from Plans 04 and 06. It updates only contract snapshots, generated client output, and API-gate assertions; it does not add a second client, manual route string, or V2-048 flag contract.

**Tech Stack:** OpenAPI, Redocly CLI, openapi-typescript, Node.js 22.16.0, pnpm 10.12.1, existing V2-050 API gates.

---

## Source Inputs

- Primary spec sections: API Contract, Stable Problem Codes, Verification Evidence.
- Prerequisites: Plans 04 and 06.
- Existing contract roots: `packages/api-contracts/openapi`, `packages/api-client-ts/src/generated/core.ts`, `scripts/repo/api-gate.ts`.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.

## Owned Files And Directories

- Modify: `packages/api-contracts/openapi/core.v1.json`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Modify: `packages/api-contracts/openapi/core.v1.compat-baseline.json`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json`
- Modify: `packages/api-client-ts/src/generated/core.ts`
- Modify: `scripts/repo/api-gate.ts`
- Modify: `scripts/repo/api-gate.test.mjs`

## Draft PR Continuity

- [ ] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [ ] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [ ] Add failing API-gate tests for the five public V2-029 routes and two internal readiness routes, exact methods, operation IDs, auth metadata, internal-version header on readiness, and idempotency header on every mutation.
- [ ] Add failing tests that require the ten stable upload problem codes and reject untyped generic errors for known upload states.
- [ ] Add failing schema tests for allowed kinds/states, checksum field, safe dimensions, safe variant reference, size bounds, and absence of storage keys, signed URLs, raw scan payloads, raw EXIF, and source sheet data in examples or schemas.
- [ ] Add failing compatibility tests that reject removed V2-029 operations, a changed idempotency requirement, an unsafe new response field, or a public route for an internal readiness operation.
- [ ] Extend API metadata and OpenAPI models through the existing route-record generation path. Keep examples synthetic, opaque, and free of sensitive file or customer data.
- [ ] Generate TypeScript types with the existing command and commit only generated V2-029 contract output.
- [ ] Extend `api:lint`, `api:check-drift`, and `api:compat` so `--spec V2-029` reports route, idempotency, internal-route, safe-schema, and compatibility evidence.

## Verification Commands

```powershell
node --experimental-strip-types --test scripts/repo/api-gate.test.mjs --test-name-pattern "V2-029"
corepack pnpm api:generate --report json --spec V2-029
corepack pnpm api:lint --report json --spec V2-029
corepack pnpm api:check-drift --report json --spec V2-029
corepack pnpm api:compat --report json --spec V2-029
```

## Acceptance Criteria

- [ ] OpenAPI and the generated client are the only V2-029 route/type source for Zapna-owned consumers.
- [ ] Contract examples and models contain safe metadata only.
- [ ] Mutations remain idempotent and internal readiness remains non-public.
- [ ] Contract gates reject unsafe drift without depending on V2-048.
