# V2-013 Import Control Room Contract Compatibility Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Correct the pre-generation V2-013 typed port for the V2-039
unconfigured commercial state, V2-025 named hashes, and the frozen identity
binding-set hash, while deleting ownerless read/projection assumptions.

**Architecture:** Preserve the transport-only port and in-memory fake while
correcting the pre-generation assumptions. V2-013 models server-owned
discriminated state and named hashes, carries the server-owned identity
binding-set hash as opaque display evidence, and derives none of them. It adds
no URL, HTTP DTO authority, capability, persistence, or business-state
inference.

**Tech Stack:** TypeScript, Node test runner, existing operator-dashboard package, future V2-050 generated TypeScript client.

---

## Authority and dependencies

- Owning adapter/spec: `docs/specs/V2-013-operator-dashboard-base.md`.
- Accepted Plans 01-03 remain unchanged history.
- Dependencies: V2-039 Plan 11 current-commercial read, V2-026 Plan 28 read
  permission, V2-025 Plan 07 import-run detail, and the review-clean V2-025
  Plans 08-09 frozen catalog-identity correction. V2-050 generation is a
  successor, not an execution dependency of this pre-generation plan.
- Dependency order is:
  `V2-026 Plan 28 -> V2-039 Plan 11`; V2-025 Plan 07 then the review-clean
  V2-025 Plans 08-09 correction; both product contracts then precede this
  V2-013 Plan 04 consumer. Plans 08-09 must be merged with dual
  `APPROVE_SLICE_SCOPE` before this plan starts or resumes. Serialized V2-050
  follows Plan 04, and the existing V2-013 Plan 02 then consumes the generated
  client.
- V2-025 Plan 08 augments Plan 07's run-detail state/presence contract; Plan
  09 independently reviews that complete candidate. This plan consumes only
  the review-clean result and never adds a parallel identity authority.
- This plan must merge before serialized V2-050 generation. It contains no
  generated-client adapter execution. Its appended number is an authority
  correction, not permission to render the page early.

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

export type ConfiguredCommercialConfigurationState = Extract<
  CommercialConfigurationState,
  { readonly configured: true }
>;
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

The activation result is exactly the configured variant:

```ts
activateCommercialConfiguration(
  input: CommercialConfigurationActivationInput
): Promise<PortResult<ConfiguredCommercialConfigurationState>>;
```

Update the port result map, scripted fake, model transition, fixtures, and
tests to that exact result. An activation success with `configured=false`,
version zero, missing facts, or a non-positive/non-safe version is
`contract.incompatible`; it is never coerced into configured state.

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
  readonly identityBindingSetHash?: string;
};
```

The server field `identity_binding_set_hash` maps to the exact
`identityBindingSetHash` transport/display field. It is an opaque
server-owned value: V2-013 preserves its presence and bytes, but never
computes, compares, normalizes, combines, or derives it from rows, state,
response bytes, IDs, or any local projection. The pre-generation fake may
script the field; it may not manufacture a value or use its presence to claim
success or enable a mutation.

The V2-025 Plan 08 state/presence matrix is exact:

| Import-run state | Server `identity_binding_set_hash` | V2-013 transport/display result |
|---|---|---|
| `created`, `validating`, `validation_failed`, `cancelled`, `superseded` | Must be SQL `NULL`/absent | Omitted |
| `preview_ready`, `review_in_progress`, `approval_revoked` | SQL `NULL`/absent or canonical prefixed lowercase SHA-256 | Omitted or preserved exactly |
| `approved`, `applying`, `applied`, `apply_failed`, `repair_required` | Must be canonical prefixed lowercase SHA-256 | Preserved exactly |

The later generated-client adapter and the model boundary must preserve this
matrix: a required value that is absent, a forbidden value that is present,
or a malformed present value becomes the bounded `contract.incompatible`
failure. V2-013 performs no repair, fallback to an empty string, state
inference, or hash derivation. The optional field may be displayed as opaque
evidence only; it never controls transitions, action availability, or
publication semantics.

Remove required `projectionHash`. Do not rename/combine/derive the three
V2-025-owned hashes (`previewHash`, `approvedDecisionSetHash`, and
`identityBindingSetHash`). `version` is the mandatory optimistic-concurrency
precondition. UI projection models may carry optional `previewHash` and
`identityBindingSetHash` under those exact names; they must not relabel either
as a generic projection hash or derive either value.

In `import-control-room-model.ts`, replace `ProjectionBase.projectionHash`
with `ProjectionBase.previewHash?: string` and add optional
`ProjectionBase.identityBindingSetHash?: string`; read only the server fields
`preview_hash` and `identity_binding_set_hash`. The model never derives a hash
from state or response bytes. The run-summary boundary enforces the matrix
above before carrying the opaque identity hash for display.

Delete the ownerless `PublishedCatalogStockConfirmation` type, its port result
map entry, its read method, fake script entry, model field, fixtures, and
tests. No accepted V2-024 contract authorizes that read. Also delete every
`projectionHash` method, input, result-map key, fake member, and model field;
do not preserve a deprecated alias. Published UI confirmation remains blocked
until a future accepted V2-024 read contract names its route, operation,
schema, capability, scope, version, and problems.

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
versions, and preservation through the scripted fake. Cover activation success
through every port result map/model transition and prove it accepts only
`ConfiguredCommercialConfigurationState`; unconfigured/partial/invalid
activation results fail as `contract.incompatible`.

- [ ] **Step 2: Run RED**

```powershell
corepack pnpm --filter @zapna/operator-dashboard test:imports
if ($LASTEXITCODE -eq 0) {
  throw 'compatibility tests must fail before correction'
}
```

- [ ] **Step 3: Implement the discriminated state**

Update the port result map and in-memory script types. Add one narrow
transport-contract boundary validator; add no V2-039 monetary policy rules.

- [ ] **Step 4: Run GREEN**

```powershell
corepack pnpm --filter @zapna/operator-dashboard test:imports
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

## Task 2: Remove ownerless reads and replace the invented projection hash

**Files:**
- Modify all four owned port/model test/source files.

- [ ] **Step 1: Write failing deletion and named-hash tests**

Prove created carries neither named hash, preview-ready may carry
`previewHash` and `identityBindingSetHash`, approved carries all required
named hashes, and the full Plan 08 identity-binding matrix is enforced:
forbidden present, required absent, malformed, uppercase, unprefixed, wrong-
length, whitespace, or empty-but-present identity hashes become
`contract.incompatible`. Prove the server field
`identity_binding_set_hash` is copied unchanged to
`identityBindingSetHash`, never derived or used to gate a transition, and no
type/model/fake uses `projectionHash` or
`PublishedCatalogStockConfirmation`. Add a source-boundary assertion over only
the two implementation files (exclude both test files, which must name the
forbidden identifiers as test expectations) that fails on either forbidden
identifier.

- [ ] **Step 2: Update types and models**

Add mandatory `version` and the three optional transport fields
`previewHash`, `approvedDecisionSetHash`, and `identityBindingSetHash`; apply
the exact Plan 08 state presence matrix above. Rename any V2-025-derived model
field to `previewHash`, carry the opaque identity hash under its exact
camel-case name, retain no generic hash field, and derive nothing from row
data, state, IDs, or response bytes. Delete the unowned published-confirmation
method and all associated maps/fixtures instead of substituting another read.

- [ ] **Step 3: Run tests and typecheck**

```powershell
corepack pnpm --filter @zapna/operator-dashboard test:imports
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm --filter @zapna/operator-dashboard typecheck
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

## Post-generation amendment to existing Plan 02

This section is not a Plan 04 task or acceptance requirement. It corrects the
later execution instructions without rewriting accepted Plan 02 history.

**Files:**
- No files in this Plan 04 task.
- Modify later under the existing V2-013 Plan 02 only:
  `apps/operator-dashboard/src/imports/` generated-client adapter/tests and
  the minimal existing `apps/operator-dashboard/src/api-client.ts` wrapper
  already owned by Plan 02.

Plan 02 must apply the following exact commercial map:

After serialized V2-050 generation is merged, Plan 02 maps
`getCurrentCommercialConfiguration` to `CommercialConfigurationState` and
maps activation to `ConfiguredCommercialConfigurationState`. Invalid
cross-field shapes become `contract.incompatible`; it does not infer from
local storage.

Plan 02 must apply the following exact import-run map:

Plan 02 maps `getCatalogImportRun` version and `preview_hash`,
`approved_decision_set_hash`, and `identity_binding_set_hash` according to the
V2-025 Plans 07-08 state/hash requiredness matrices. It maps the server
identity field to `identityBindingSetHash` unchanged, preserves omission versus
presence, and turns matrix violations into `contract.incompatible`; it adds no
URL, hand-written transport DTO, generic hash, derived hash, or
published-confirmation call.

Plan 02 must add these control-flow tests:

Plan 02 tests show read versions feed later explicit mutation preconditions,
reads send no idempotency/expected-version controls, protected mutations
still require proof, and no method is added for an unaccepted V2-024 read.

Plan 04 must not run generated-client compatibility as acceptance evidence.
The existing Plan 02 runs its generated-client and dashboard gates only after
the V2-050 generation checkpoint is merged.

## Verification, review, and stop boundary

- Run Node/pnpm through `zapna-cloud-worker`; run `git diff --check` locally.
- Record commands, cwd, exits, selected/pass/fail/skip counts, duration,
  artifacts, source SHA, and worker lifecycle state. The root serialized queue
  owns termination and may retain the worker between adjacent gates.
- Require independent `gpt-5.6-luna` review at `high` for the pre-generation
  port/fake/model correction, version provenance, discriminated activation
  result, Plan 07-08 hash presence/transport mapping, deletion of ownerless
  surfaces, and negatives.
- Plan 04 acceptance is: the two focused RED/GREEN tasks pass, typecheck
  passes, forbidden identifier checks pass, and the pre-generation changes
  are review-clean.
- Stop immediately after that checkpoint. Do not wait for or execute V2-050
  generation here, render UI, add an HTTP/generated adapter, or manufacture
  backend facts. Serialized V2-050 generation is next; existing V2-013 Plan 02
  executes the generated adapter only after that generated checkpoint merges.

## Foundation Usage Evidence

- Owning slice: V2-013 adapter compatibility.
- Dependencies: V2-004, V2-025 Plans 07-09, V2-026, V2-039, V2-050.
- Domain persistence/RLS owners: V2-025 and V2-039; V2-013 owns none.
- Idempotency foundation owner: V2-004.
- Auth/capability/audit owner: V2-026.
- Routes/OpenAPI/generated-client/central-runtime owner: V2-050.
- Release owner: V2-001.
- Forbidden/deferred: V2-048.
- Existing foundation extended: V2-013 typed port/fake/model.
- New foundation introduced: No.
