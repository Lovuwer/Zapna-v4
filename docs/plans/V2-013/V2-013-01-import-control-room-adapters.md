# V2-013 Plan 01: Import Control Room Typed Adapters

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`,
> `verification-before-completion`, `zapna-cloud-worker`, and Ponytail at
> `full`.

## Goal

Create thin, framework-native typed adapters for the bounded import control
room. They translate view intents to generated V2-050 client calls and
backend-owned projections; they contain no product rules or persistence.

## Exact transport contract

The later V2-050 integration must expose generated operations for:

- existing upload create/finalize/metadata and parse-run create/summary/rows;
- V2-035 mapping-run create/read and mapping-decision write;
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

- Modify: `apps/operator-dashboard/src/api-client.ts`
- Create: `apps/operator-dashboard/src/imports/import-control-room-adapter.ts`
- Create: `apps/operator-dashboard/src/imports/import-control-room-adapter.test.ts`
- Create: `apps/operator-dashboard/src/imports/import-control-room-model.ts`
- Create: `apps/operator-dashboard/src/imports/import-control-room-model.test.ts`
- Create only minimal existing-dashboard test fixtures required by these
  adapters.

No routes, OpenAPI, generated clients, backend runtime, product package,
browser persistence, or UI screen is owned here.

## Tasks

### Task 1: Characterize generated-client usage

- [ ] Add failing tests proving all requests pass through the existing
  generated-client wrapper.
- [ ] Prove mutations require explicit expected version and idempotency key;
  protected operations additionally require a supplied step-up proof.
- [ ] Prove the adapter cannot manufacture tenant/outlet scope, success state,
  versions, hashes, audit facts, or progress.

### Task 2: Define backend projection models

- [ ] Define discriminated, closed backend states for loading, empty,
  retryable failure, scanning, staged, mapping, validation-blocked, partial
  acceptance, awaiting approval, applying, repair-required, and published.
- [ ] Retain opaque IDs/hashes and safe audit metadata; omit raw uploads,
  prompts/responses, signed URLs, secrets, and unnecessary row data.
- [ ] Map unknown server enum members to one bounded incompatible-contract
  failure rather than guessing.

### Task 3: Implement typed adapters

- [ ] Add the minimum request adapters for the operations listed above.
- [ ] Preserve generated problem details and retryability.
- [ ] Accept abort signals and prevent stale responses from replacing newer
  server versions.
- [ ] Add the thin V2-039 activation adapter with no local capability or
  business validation.

### Task 4: Verify and commit

- [ ] Run through the cloud worker:

```powershell
corepack pnpm --filter @zapna/operator-dashboard test -- --runInBand
corepack pnpm --filter @zapna/operator-dashboard typecheck
corepack pnpm repo:spec
corepack pnpm repo:docs
```

- [ ] Run `git diff --check` locally.
- [ ] Commit as `feat(v2-013): add import control room adapters`.
- [ ] Independently review transport, authority, security, and generated-client
  boundaries; repair confirmed P0-P2 and repeat.

## Stop boundary

Stop before shared route/OpenAPI/client/runtime changes and before rendering
`/operator/imports`.
