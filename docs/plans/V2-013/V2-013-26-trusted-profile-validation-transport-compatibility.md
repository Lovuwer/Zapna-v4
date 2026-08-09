# V2-013 Trusted Profile Validation Product Compatibility Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` and
> `test-driven-development` to implement this plan task-by-task. Steps use
> checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let V2-025 request its existing server-derived, mapping-profile
validation preview without requiring protected V2-033 source cells to make a
browser round trip.

**Architecture:** Extend the accepted V2-025 validation command with one
optional, closed preview source: `trusted_mapping_profile`. Absence preserves
client-row validation byte-for-byte. Trusted mode requires an active mapping
profile and exactly zero client rows. V2-025 keeps the existing tenant
transaction, idempotency reservation, run lock, V2-035 active-profile read,
V2-033 caller-transaction source-value projection, preview hashing, decisions,
audit, and transitions. Plan 27 separately owns the serialized V2-050
OpenAPI/generated-client and V2-013 controller integration.

**Tech Stack:** Go 1.26.4, PostgreSQL 16.8, V2-025 catalog import, V2-035
profiles, V2-033 staged source projection.

---

**Base:** `d19ed287b680c73d0e453225809f02f9948e20c0`

## Reproduced defect

- The retained 6,300-row ordinary-stock run reaches validation after Plan 25's
  rate-limit repair.
- Its active profile maps target fields from `column:N` references.
- V2-033 correctly omits those protected ordinal cell values from the public
  safe-row projection; public `normalized_values` contains allowlisted target
  facts instead.
- The V2-013 controller therefore cannot construct client validation rows and
  reports `The server staged-row projection cannot construct validation
  candidates.`
- Plan 05 already requires the source-cell composition to happen inside the
  caller transaction. `deriveTrustedPreview` already implements that accepted
  seam. The missing product contract is an explicit way to select it.

## Authority and scope

Module decision: **extend** V2-025 validation using the accepted V2-035 and
V2-033 caller-transaction seams. No new owner or parallel module is introduced.

Owned implementation paths:

- `services/core/internal/catalogimport/validate.go`
- `services/core/internal/catalogimport/http_runtime.go`
- `services/core/internal/catalogimport/postgres.go`
- `services/core/internal/catalogimport/workflow_test.go`
- `services/core/internal/catalogimport/http_runtime_test.go`
- `services/core/internal/catalogimport/postgres_integration_test.go`

Plan and capsule paths are also owned.

Forbidden: migrations, new routes, new capabilities, direct V2-033 table
reads, browser/raw-row projections, nested transactions, internal HTTP,
authorization/RLS changes, V2-024 Plan 12B work, and production data.

## Frozen product contract

Add a closed `ValidationPreviewSource` carried by `ValidateCommand`:

```text
""                         legacy accepted client-row validation
"trusted_mapping_profile"  server-derived active-profile validation
```

The HTTP body parser recognizes only the one nonempty value. Trusted mode
requires:

- canonical import/parse/profile IDs and positive versions;
- an exact mapping profile binding;
- valid stock mutation mode; and
- a present, non-null, exactly empty `rows` array.

Unknown source, trusted mode with any row, trusted mode without a profile, and
mixed modes fail as `request.validation_failed` before idempotency or store
work. `validateBody` must represent `rows` presence separately from slice
length (for example `*[]PreviewRow`): omitted and JSON `null` both remain
invalid, while a present `[]` is the only empty shape accepted in trusted mode.
The handler dereferences the validated non-nil field before constructing
`PreviewInput`. The existing closed JSON decoder remains unchanged.

The trusted request hash is domain-separated from legacy mode and binds:
tenant/store/outlet, import run/version, parse run/version, stock mode, mapping
profile ID/version, and exact preview-source discriminator. It contains no
source cells, raw rows, provider material, or browser-derived preview hash.
Idempotency is still reserved before the run lock. Replays require exact run
ID, `preview_ready`, expected resulting version, and nonempty valid preview and
decision-set hashes. Coordinate drift under the same key remains key reuse.

After the existing lock, trusted mode requires the request parse, stock, and
profile coordinates to equal the persisted run. It then calls the existing
`deriveTrustedPreview` in the same transaction and uses only that result for
provenance, transitions, decisions, audit, and idempotent completion. Missing,
partial, stale, wrong-kind, wrong-scope, revoked, or malformed profile/source
facts fail closed without transition, audit, or completion.

Legacy mode retains the current `BuildPreview` call, request hash, replay
validator, and trusted-vs-client hash comparison.

## Tasks

### Task 1: Pin the product gap RED

- [ ] Add HTTP tests for the trusted request shape and for omitted `rows`,
      `rows: null`, unknown source, nonempty rows, missing profile, zero
      versions, and mixed-mode rejection before the service/store. Require
      only a literal present `rows: []` to reach trusted-mode service logic.
- [ ] Add workflow tests proving trusted mode does not call `BuildPreview` over
      empty client rows while legacy validation remains unchanged.
- [ ] Add a store-level request-hash/replay test proving the trusted coordinate
      set is complete and domain-separated.
- [ ] Run the exact focused selectors through `zapna-cloud-worker`; the new
      tests must fail only because the trusted mode does not yet exist.

### Task 2: Implement the narrow V2-025 branch

- [ ] Add `ValidationPreviewSource` and carry it in `ValidateCommand`. Preserve
      the existing `WorkflowStore.Validate` signature unless a focused compile
      test proves that impossible.
- [ ] In `workflowService.Validate`, keep the current scope, run ID, version,
      idempotency, and input-scope checks. Legacy mode calls `BuildPreview`
      unchanged. Trusted mode validates the exact empty-row/profile shape and
      forwards normalized coordinates without constructing a client preview.
- [ ] In `PostgresStore.Validate`, retain one tenant transaction:
  - [ ] legacy mode stays byte-compatible;
  - [ ] trusted mode computes its coordinate-bound request hash before
        `beginWorkflowMutation`;
  - [ ] replay checks the exact stored server result without trusting a caller
        preview hash;
  - [ ] after the run lock, exact-request coordinates must equal persisted
        coordinates;
  - [ ] call existing `deriveTrustedPreview`, then compute provenance and use
        the derived preview for every remaining write.
- [ ] Keep idempotency before business locks and never complete idempotency
      after a failed derivation or transition.

### Task 3: Prove transaction, privacy, and replay behavior

- [ ] Add a focused PostgreSQL 16 integration selector proving a
      profile-backed staged run reaches `preview_ready` with server-derived
      values and replays the exact stored response.
- [ ] Add stale run/parse/profile version, same-key coordinate drift,
      cross-tenant, revoked/wrong-kind profile, and partial source-value cases.
      Require no partial transition, audit, decision set, or idempotency
      completion.
- [ ] Assert no raw/source cell enters the HTTP body, request hash, stored
      response, audit payload, error, or log.
- [ ] Run the focused unit and integration gates, `repo:verify:changed`, and
      `git diff --check`. Obtain independent review and repair every confirmed
      P0-P2 before Plan 27 consumes the commit.

## Focused verification

All commands run through `zapna-cloud-worker` from the exact candidate:

```text
cd services/core && go test -count=1 ./internal/catalogimport -run '^Test.*TrustedProfileValidationTransport'
cd services/core && go test -tags=integration -count=1 ./internal/catalogimport -run '^TestTrustedProfileValidationTransportPostgresIntegration$'
corepack pnpm repo:verify:changed --base d19ed287b680c73d0e453225809f02f9948e20c0
```

Then run exact scope, `git diff --check`, and independent final-diff review.

## Acceptance

- [ ] Trusted validation uses the existing V2-033/V2-035/V2-025
      caller-transaction path and one tenant transaction.
- [ ] Legacy client-row validation is behaviorally and idempotently unchanged.
- [ ] Replay, key reuse, stale coordinates, cross-tenant denial, and partial
      trusted-source failure are proven.
- [ ] No raw/source cell or parallel validation authority is introduced.
