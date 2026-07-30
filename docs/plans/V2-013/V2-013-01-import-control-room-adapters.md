# V2-013 Plan 01: Import Control Room Typed Adapters

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`,
> `verification-before-completion`, `zapna-cloud-worker`, and Ponytail at
> `full`.

## Goal

Create the thin, framework-native typed port and backend-projection models for
the bounded import control room before the new generated V2-050 operations
exist. This plan performs no HTTP. After serialized V2-050 generation, Plan 02
adds the concrete generated-client adapter before rendering the page.

## Exact transport contract

The later V2-050 integration must expose generated operations for:

- existing upload create/finalize/metadata and parse-run create/summary/rows;
- V2-035 mapping-run create/read, cursor-paged suggestion-list, and
  mapping-decision write;
- V2-025 import-run create/read, validate/preview, row-decision write,
  approval, apply, repair, and published-result read;
- V2-039 current-commercial-facts read and append-only activation;
- V2-024 published catalog/stock confirmation read.

Every mutation carries the server-issued expected version and the established
V2-004 idempotency header. Approval, apply, repair, and commercial activation
also carry the established V2-026 step-up proof bound to action, actor, scope,
target hash, expected version, and expiry. The adapter never creates these
facts locally.

V2-039 Plan 09 imports exactly:

- capability `commercial.configuration.activate`;
- the existing V2-026 authorization result/guard;
- a generated operation with body containing canonical commercial facts and
  `expected_version`, plus the standard idempotency and step-up headers.

V2-013 supplies only the transport adapter. V2-039 owns validation, lock,
version allocation, SQL, audit, transaction, and stored response.

## Owned files

- Create: `apps/operator-dashboard/src/imports/import-control-room-port.ts`
- Create: `apps/operator-dashboard/src/imports/import-control-room-port.test.mjs`
- Create: `apps/operator-dashboard/src/imports/import-control-room-model.ts`
- Create: `apps/operator-dashboard/src/imports/import-control-room-model.test.mjs`
- Modify: `apps/operator-dashboard/package.json` only to add a real focused
  `test:imports` Node test command; do not replace the historical deferred
  full-dashboard gate.
- Create only minimal existing-dashboard test fixtures required by these
  adapters.

No HTTP request, `api-client.ts` change, routes, OpenAPI, generated clients,
backend runtime, product package, browser persistence, or UI screen is owned
here.

## Tasks

### Task 1: Freeze the future generated-client boundary

- [ ] Define one UI-facing port whose method inputs require explicit
  server-issued expected version and idempotency key; protected operation
  inputs additionally require a supplied step-up proof.
- [ ] Define no generic request/URL method and no transport DTO that competes
  with the future generated client.
- [ ] Add a deterministic in-memory fake used only by model/component tests.
- [ ] Prove the port cannot manufacture tenant/outlet scope, success state,
  versions, hashes, audit facts, or progress.

### Task 2: Define backend projection models

- [ ] Define discriminated, closed backend states for loading, empty,
  retryable failure, scanning, staged, mapping, validation-blocked, partial
  acceptance, awaiting approval, applying, repair-required, and published.
- [ ] Retain opaque IDs/hashes and safe audit metadata; omit raw uploads,
  prompts/responses, signed URLs, secrets, and unnecessary row data.
- [ ] Map unknown server enum members to one bounded incompatible-contract
  failure rather than guessing.

### Task 3: Prove the typed port

- [ ] Cover every operation listed above as an explicit method with closed
  inputs and backend-owned results.
- [ ] Model generated problem details and retryability without defining HTTP
  status parsing.
- [ ] Accept abort signals and include server versions so the later adapter can
  prevent stale responses from replacing newer projections.
- [ ] Give suggestion-list an explicit typed page request containing the
  mapping-run ID, bounded page size, and optional opaque cursor. Return
  backend-owned suggestions plus the opaque continuation cursor; never derive
  suggestions or continuation state from the mapping-run summary.
- [ ] Add a focused port/fake test that retrieves successive suggestion pages
  through that method and proves the second page uses only the server-returned
  cursor.
- [ ] Include the thin V2-039 activation method with no local capability or
  business validation.

### Task 4: Verify and commit

- [ ] Run through the cloud worker:

```powershell
corepack pnpm --filter @zapna/operator-dashboard test:imports
corepack pnpm --filter @zapna/operator-dashboard typecheck
corepack pnpm repo:spec
corepack pnpm repo:docs
```

- [ ] Run `git diff --check` locally.
- [ ] Commit as `feat(v2-013): add import control room adapters`.
- [ ] Independently review transport, authority, security, and generated-client
  boundaries; repair confirmed P0-P2 and repeat.

## Stop boundary

Stop before any HTTP adapter, shared route/OpenAPI/client/runtime changes, and
before rendering `/operator/imports`.
