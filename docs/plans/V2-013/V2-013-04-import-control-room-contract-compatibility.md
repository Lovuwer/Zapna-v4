# V2-013 Import Control Room Contract Compatibility Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Align the V2-013 typed port with the V2-039 unconfigured commercial state and V2-025 named optional hashes without inventing a dashboard-owned projection hash.

**Architecture:** Preserve the transport-only port and in-memory fake while correcting two pre-generation assumptions. V2-013 models server-owned discriminated state and named hashes; it adds no URL, HTTP DTO authority, capability, persistence, or business-state inference.

**Tech Stack:** TypeScript, Node test runner, existing operator-dashboard package, future V2-050 generated TypeScript client.

---

## Authority and dependencies

- Owning adapter/spec: `docs/specs/V2-013-operator-dashboard-base.md`.
- Accepted Plans 01-03 remain unchanged history.
- Dependencies: V2-039 Plan 11 current-commercial read, V2-026 Plan 28 read
  permission, V2-025 Plan 07 import-run detail, and later V2-050 generation.
- Dependency order is:
  `V2-026 Plan 28 -> V2-039 Plan 11`, while V2-025 Plan 07 may proceed
  independently after its own prerequisites; both product contracts then
  precede this V2-013 Plan 04 consumer, and serialized V2-050 follows.
- This plan must merge before V2-050 generated operations are consumed by
  V2-013 Plan 02. Its appended number is an authority correction, not
  permission to render the page early.

## Exact compatibility contract

The port consumes these exact downstream contracts and owns none of them:

The exact Operation IDs are `getCurrentCommercialConfiguration` and
`getCatalogImportRun`; V2-013 neither aliases nor reconstructs them.

| Read | Route / operation | Schema | Capability | Scope | Idempotency/version/problems |
|---|---|---|---|---|---|
| Commercial | `GET /v1/operator/commercial-configuration` / `getCurrentCommercialConfiguration` | `CommercialConfigurationCurrentEnvelope` | `commercial.configuration.read` | Authenticated tenant plus trusted store/outlet; no body/query scope | No idempotency or request expected version; response version `0` or `>=1`; generated problems preserved |
| Import run | `GET /v1/catalog-import/runs/{import_run_id}` / `getCatalogImportRun` | `CatalogImportRunEnvelope` | `catalog.import.run.read` | Authenticated tenant plus trusted store/outlet and path run ID | No idempotency or request expected version; response version `>=1`; generated problems preserved |

The adapter maps `auth.capability_denied`, concealed `object.not_found`,
`request.validation_failed`, `system.dependency_unready`, and any generated
route-lifecycle problem into `BackendProblem` without parsing HTTP status into
new business meaning.

Replace the always-configured commercial type with:

```ts
export type CommercialConfigurationState =
  | {
      readonly configured: false;
      readonly version: 0;
    }
  | {
      readonly configured: true;
      readonly version: number;
      readonly minimumOrderSubtotalPaise: number;
      readonly deliveryFeePaise: number;
      readonly freeDeliverySubtotalThresholdPaise: number;
    };
```

Configured state accepts only a positive safe integer version and safe integer
paise values returned by the generated client. It does not duplicate V2-039
business validation. Unconfigured state accepts exact version zero and absent
paise fields. Other combinations map to the bounded
`contract.incompatible` failure.

```ts
readCurrentCommercialFacts(
  input: RequestControl
): Promise<PortResult<CommercialConfigurationState>>;
```

Activation remains protected and accepts the supplied server-issued
`expectedVersion`, idempotency key, and proof. First activation uses the zero
returned by the read; the adapter never manufactures zero.

Correct import summary to:

```ts
export type ImportRunState =
  | "created"
  | "validating"
  | "preview_ready"
  | "review_in_progress"
  | "approved"
  | "applying"
  | "applied"
  | "validation_failed"
  | "approval_revoked"
  | "apply_failed"
  | "repair_required"
  | "cancelled"
  | "superseded";

export type ImportRunSummary = {
  readonly importRunId: string;
  readonly state: ImportRunState;
  readonly version: number;
  readonly previewHash?: string;
  readonly approvedDecisionSetHash?: string;
};
```

Remove required `projectionHash`. Do not rename/combine/derive the two
V2-025-owned hashes. `version` is the mandatory optimistic-concurrency
precondition. UI projection models may carry optional `previewHash` under that
exact name; they must not relabel it as a generic projection hash.

In `import-control-room-model.ts`, replace `ProjectionBase.projectionHash`
with `ProjectionBase.previewHash?: string` and read only the server field
`preview_hash`. The model never derives a hash from state or response bytes.

Read semantics:

- `readCurrentCommercialFacts` and `readImportRun` send neither
  `Idempotency-Key` nor `expected_version`;
- both preserve the returned server version;
- later mutations carry explicit server version and established idempotency;
- protected mutations also carry the supplied V2-026 proof.

## Ownership and owned files

- Modify: `apps/operator-dashboard/src/imports/import-control-room-port.ts`
- Modify: `apps/operator-dashboard/src/imports/import-control-room-port.test.mjs`
- Modify: `apps/operator-dashboard/src/imports/import-control-room-model.ts`
- Modify: `apps/operator-dashboard/src/imports/import-control-room-model.test.mjs`
- Modify only minimal fixtures under the same package.

Forbidden: generated output before V2-050, `src/api-client.ts`, URLs, direct
HTTP/fetch/Axios, backend files, capability strings, SQL/migrations, browser
persistence, business validation, target hashes, or local server-state
inference.

## Task 1: Correct commercial state

**Files:**
- Modify: `apps/operator-dashboard/src/imports/import-control-room-port.ts`
- Modify: `apps/operator-dashboard/src/imports/import-control-room-port.test.mjs`

- [ ] **Step 1: Write failing compatibility tests**

Cover exact unconfigured state, configured positive version/facts, rejection
of unconfigured paise fields, rejection of configured zero/negative/non-safe
versions, and preservation through the scripted fake.

- [ ] **Step 2: Run RED**

```powershell
corepack pnpm --filter @zapna/operator-dashboard test:imports
if ($LASTEXITCODE -eq 0) {
  throw 'compatibility tests must fail before correction'
}
```

- [ ] **Step 3: Implement the discriminated state**

Update the port result map and in-memory script types. Add one narrow
generated-adapter-boundary validator; add no V2-039 monetary policy rules.

- [ ] **Step 4: Run GREEN**

```powershell
corepack pnpm --filter @zapna/operator-dashboard test:imports
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

## Task 2: Replace the invented projection hash

**Files:**
- Modify all four owned port/model test/source files.

- [ ] **Step 1: Write failing named-hash tests**

Prove created carries neither hash, preview-ready may carry `previewHash`,
approved may carry both, and no type/model/fake uses `projectionHash`.

- [ ] **Step 2: Update types and models**

Add mandatory `version` and the two optional named hashes. Rename any
V2-025-derived model field to `previewHash`; retain no generic hash field and
derive nothing from row data.

- [ ] **Step 3: Run tests and typecheck**

```powershell
corepack pnpm --filter @zapna/operator-dashboard test:imports
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm --filter @zapna/operator-dashboard typecheck
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

## Task 3: Prove generated-client compatibility

**Files:**
- Modify later under V2-013 Plan 02: minimal generated-client adapter/tests.

- [ ] **Step 1: Map commercial read**

Map `getCurrentCommercialConfiguration` exactly. Invalid cross-field shapes
become `contract.incompatible`; do not infer from local storage.

- [ ] **Step 2: Map import-run detail**

Map `getCatalogImportRun` version and optional named hashes. Add no URL,
hand-written transport DTO, or generic hash.

- [ ] **Step 3: Prove control flow**

Tests show read versions feed later explicit mutation preconditions, while
reads send no idempotency/expected-version controls and protected mutations
still require proof.

- [ ] **Step 4: Run generated adapter gates**

```powershell
corepack pnpm --filter @zapna/api-client-ts test
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm --filter @zapna/api-client-ts typecheck
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm --filter @zapna/operator-dashboard test:imports
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm --filter @zapna/operator-dashboard typecheck
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

## Verification, review, and stop boundary

- Run Node/pnpm through `zapna-cloud-worker`; run `git diff --check` locally.
- Record commands, cwd, exits, selected/pass/fail/skip counts, duration,
  artifacts, source SHA, and worker lifecycle state. The root serialized queue
  owns termination and may retain the worker between adjacent gates.
- Require independent `gpt-5.6-luna` review at `high` for generated-client-only
  transport, version provenance, discriminated validation, hash naming,
  stale-response behavior, and negatives.
- Stop until V2-039 Plan 11, V2-026 Plan 28, V2-025 Plan 07, and serialized
  V2-050 generation are reviewed and merged. Do not render UI, add HTTP, or
  manufacture backend facts.

## Foundation Usage Evidence

- Owning slice: V2-013 adapter compatibility.
- Dependencies: V2-004, V2-025, V2-026, V2-039, V2-050.
- Domain persistence/RLS owners: V2-025 and V2-039; V2-013 owns none.
- Idempotency foundation owner: V2-004.
- Auth/capability/audit owner: V2-026.
- Routes/OpenAPI/generated-client/central-runtime owner: V2-050.
- Release owner: V2-001.
- Forbidden/deferred: V2-048.
- Existing foundation extended: V2-013 typed port/fake/model.
- New foundation introduced: No.
