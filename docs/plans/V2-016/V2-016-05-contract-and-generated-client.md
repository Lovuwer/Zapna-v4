# V2-016 Plan 05: Route, OpenAPI, Fixture, and Generated-Client Integration

> **For implementation agents:** REQUIRED SUB-SKILLS: Use `using-git-worktrees` for branch `codex/v2-016-05-contract-integration`, then `executing-plans`. Apply Ponytail full mode; publish exactly eight active operations and no legacy V2-016 surface.

**Goal:** Publish the stable picker HTTP contract and generated client after the policy contract is approved.

**Architecture:** A dedicated V2-050 contract-integration worktree owns all shared API and generated artifacts. It maps Plan 01 facts/problems to transport DTOs; it contains no runtime or business decisions.

**Tech Stack:** OpenAPI, route registry SQL, TypeScript generation, Go route metadata tests.

---

## Scope, evidence, and ownership

After rebasing onto merged V2-033, discover the exact generator-owned filenames and own only:

```text
services/core/internal/api/route_record.go
services/core/internal/api/route_record_test.go
services/core/internal/api/openapi.go
services/core/internal/api/openapi_test.go
services/core/migrations/202607200050_v2_016_picker_routes.sql
packages/api-contracts/openapi/core-service.v1.openapi.json
packages/api-contracts/openapi/storefront-api.v1.openapi.json
packages/api-contracts/openapi/core.v1.json
packages/api-contracts/fixtures/v2-016-picker-routes.json
packages/api-contracts/fixtures/v2-016-picker-problems.json
packages/api-contracts/fixtures/v2-016-picker-task-order.json
specs/_route_namespace_registry.md
scripts/repo/api-gate.ts
scripts/repo/api-gate.test.mjs
tools/storefront-api-usage/src/cli.mjs
tools/storefront-api-usage/src/cli.test.mjs
packages/api-client-ts/src/generated/core.ts
packages/api-client-ts/openapi-client-manifest.json
packages/api-client-ts/src/picker-operations.ts
packages/api-client-ts/src/picker-operations.test.ts
packages/api-client-ts/src/index.ts
```

Plan 02 must approve Plan 01. Recheck `202607200050...` is unused before editing; if occupied, stop and update the shared hardening ledger before work. Do not edit existing foundation/auth migrations. V2-033 is an unmerged forbidden donor until it lands. This is strictly a V2-050 contract integration plan: callable wrapper generation and the usage-gate repair are mandatory outputs, but identity/session/outlet provisioning remain external V2-026 prerequisites.

Publish only the eight routes from the active spec. Mutation bodies require `expected_version`; mutation headers require `Idempotency-Key`; all operations require bearer auth and tenant resolution. Queue/claim use V2-026's merged `picker_outlet_membership`; order/line/pack/pickup routes use `picker_assignment`. V2-026 alone edits/provisions the capability registry. Capabilities, HTTP problem mappings, and retry instructions are those in Plan 00. Authorized cancellation/version/claim conflicts carry a typed `current` task/order projection in the problem extension; hidden tenant/outlet/assignment failures remain projection-free `object.not_found`.

## Ordered tasks

### Task 1: Freeze route fixtures and negative legacy assertions

**Required skills:** Ponytail, `codebase-design`, `tdd`, `golang-testing`, `zapna-idempotency-pattern`, `zapna-with-tenant`, `zapna-pii-scrubber-india`.

1. Add failing tests asserting exact methods/paths, schemas, guards, capabilities, problem lists, generated tags, and absence of pairing/device/offline/scan/substitution/weight/handoff-challenge routes. Freeze `v2-016-picker-task-order.json` with fresh/stale queue pages, claimed order/lines, `allowed_actions`, versions, cancellation/current projection, delivery, pickup, Razorpay, and pay-at-pickup states; Go/OpenAPI/wrapper and mobile tests must consume this same fixture.
2. Run:

```powershell
Push-Location services/core
go test ./internal/api -run 'TestPicker(RouteRecords|OpenAPI)' -count=1
Pop-Location
```

Expected RED: picker operations absent.

### Task 2: Publish route records and OpenAPI

**Required skills:** Ponytail, `tdd`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`.

1. Add the additive route-seed migration and contract definitions.
2. Define opaque cursor pagination, stale-safe timestamps, `expected_version`, typed success bodies, and RFC 9457-compatible problems with authorized `current` projections and no PII examples.
3. Replace/tombstone legacy registry entries; never re-enable retired routes.
4. Run:

```powershell
Push-Location services/core
go test ./internal/api -run 'TestPicker(RouteRecords|OpenAPI|Problems)' -count=1
Pop-Location
corepack pnpm api:lint --report json --spec V2-016
```

Expected GREEN: exit `0`; eight operations and authorized/hidden problems match fixtures.

### Task 3: Generate once and prove runtime client guarantees

**Required skills:** Ponytail, `tdd`, `expo-data-fetching`, `zapna-pii-scrubber-india`, `verification-before-completion`.

1. Extend `api-gate.ts` so generation emits type-safe callable wrappers in `picker-operations.ts`; generated `core.ts` remains generator-only. Export wrappers from `index.ts`. Do not hand-edit `core.ts`.
2. Add contract tests for all eight callable wrappers, idempotency/expected-version placement, AbortSignal forwarding, fresh bearer lookup, authorized current-projection decoding, and projection-free hidden errors.
3. Correct storefront usage analysis so generated wrappers and the existing shared logout operation are recognized without permitting handwritten picker route literals.
4. Run:

```powershell
corepack pnpm api:generate
corepack pnpm api:lint
corepack pnpm api:check-drift
corepack pnpm api:compat --report json --spec V2-016
corepack pnpm storefront-api:usage --report json --spec V2-016
node --experimental-strip-types --test packages/api-client-ts/src/*.test.mjs packages/api-client-ts/src/*.test.ts
corepack pnpm --filter @zapna/api-client-ts typecheck
```

Expected: all exit `0`, drift is empty, all eight wrappers are callable, no app route literal is allowlisted, and existing logout purge remains green.

## Transactions, security, retry, rollback, and observability

This slice performs no DB transaction or request retry. Contracts declare tenant/auth/object/idempotency/audit/error metadata; Plan 13 enforces them. Schemas expose opaque IDs and bounded enums only. Rollback disables these route records additively before runtime rollback; generated clients remain backward-compatible. Operation IDs are the metric span names used later.

## Dependencies, concurrency, and acceptance

Depends on approved Plan 02, merged V2-033, and separately accepted/merged V2-026 contracts for native Kratos mobile session completion, picker capability provisioning, and outlet-scoped queue/claim authorization. No V2-016 worktree may invent or copy those contracts; their absence is a genuine blocker. Plan 05 may run beside Plan 03 only after those prerequisites merge. It is the sole shared-contract editor. App Plans 07/09/11 consume its merged callable wrappers and never edit them. Accept when exactly eight operations exist, legacy forbidden operations are absent, generation is reproducible, all commands pass, and route/problem/task-order fixtures are stable.

Request independent `gpt-5.6 Luna` review at `high` for active-spec coverage, auth/idempotency metadata, privacy, compatibility, invented scope, and shared-file collisions. Fix P0-P2 findings and repeat to no material findings.
