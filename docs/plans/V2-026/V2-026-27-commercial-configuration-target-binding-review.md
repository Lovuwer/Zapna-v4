# V2-026 Plan 27: Commercial Configuration Target Binding Review

> **For independent reviewers:** Use `code-review`,
> `verification-before-completion`, `review-failure-invariants`,
> `zapna-with-tenant`, `zapna-idempotency-pattern`, and Ponytail at `full`.
> Reviewers must not be the Plan 26 implementation owner.

## Purpose

Independently prove that Plan 26 supplies the smallest safe V2-026
commercial-configuration target source and authoritative expected-version
binding required before V2-039 Plan 09, without leaking existence/version,
weakening tenant isolation, duplicating V2-004/V2-039 authority, or exposing a
route.

This is a slice review, not production-readiness approval. The inherited
production verdict remains `BLOCK_NOT_PRODUCTION_READY` until the owning
V2-026 production-readiness process and serialized runtime integration are
complete.

## Required independent review split

- Luna (`gpt-5.6 Luna`) at `xhigh`: forensic auth, RLS, no-existence-leak,
  expected-version comparison, challenge/guard race windows, token-consume
  ordering, idempotency/replay composition, failure mapping, tests, and fresh
  evidence.
- Terra at `xhigh`: V2-026/V2-039/V2-004 source authority, target identity,
  package and mux seam, no-migration decision, forbidden-dependency audit, and
  sufficiency as a prerequisite to V2-039 Plan 09.

Each reviewer receives only the owning specs/guides, Plans 24 through 27,
implementation commit/diff, verification evidence, and declared scope.

## Mandatory review checks

### Source authority and scope

- V2-026 owns target loading, hash/version binding, and denial semantics.
- V2-039 tables are read only; no V2-039 production/test/spec/plan file changed.
- V2-004 canonical request hash and replay behavior are reused without a second
  store or competing idempotency decision.
- The diff contains no runtime composition, route, OpenAPI, generated client,
  UI, migration, SQLC output, background worker, or activation mutation.
- No generic `auth_step_up_resource_authority` commercial row or duplicate
  version authority was introduced.

### Deterministic target identity

- Exact target type is `commercial_configuration`.
- Exact target ID is
  `commercial-configuration-v1:<lowercase-store-uuid>:<lowercase-outlet-uuid>`.
- Tenant is taken only from authenticated target lookup context, queried under
  `db.WithTenant`, returned from the authoritative row, and included in the
  target hash.
- Store and outlet both participate in identity; outlet UUID alone is rejected.
- Malformed or noncanonical IDs do not query the database and are
  indistinguishable from unowned resources.
- Same store/outlet UUIDs in distinct tenants cannot share authorization,
  proof, token, or target hash.

### First activation and expected version

- Outlet existence establishes the resource even when no commercial revision
  exists.
- Existing outlet plus no revision yields non-nil authoritative version zero.
- Existing revisions yield the greatest version for the exact full scope.
- Nil authoritative version cannot satisfy any action whose metadata requires
  expected version.
- Challenge creation and guard reload compare expected and authoritative
  versions before binding/hash verification.
- The authoritative source version remains unexported on `Target` and never
  enters canonical target JSON, challenge persistence, audit payloads, errors,
  logs, metrics, or traces.
- Mismatch never discloses the current version or whether a commercial row
  exists.

### Tenant, failure, race, and replay invariants

- Missing outlet, wrong store, wrong tenant, malformed ID, missing capability,
  and unauthorized actor share the stable outward not-owned behavior.
- Authoritative-version comparison is unreachable until exact source identity,
  tenant scope, capability, and object predicate pass, so unauthorized callers
  cannot use stale-version behavior as an existence oracle.
- Ambiguous tenant, missing server authority, cancellation, timeout,
  corruption, and database error fail unavailable and do not fall back to an
  unscoped or second-tenant read.
- Revision advancement before guard reload rejects before token consumption.
- Revision advancement after guard reload is left to V2-039's under-lock
  current read; rejection performs no insert and preserves the already-consumed
  token invariant.
- Exact V2-004 stored-success replay still requires current base identity and
  exact capability but performs no second source load, token consume, or
  insert.
- Reusing a key with changed actor, scope, facts, or expected version follows
  V2-004 conflict behavior and cannot mutate.
- No source transaction or advisory lock is held across guard and product
  mutation boundaries.

### Test and evidence quality

- Red tests failed for the expected missing behavior before production edits.
- Unit tests cover builder/parser, mux immutability/fallback, defensive pointer
  copies, canonical JSON exclusion, all required denial codes, and all
  generated expected-version-required actions.
- Migrated-head integration tests cover version zero/current maximum,
  cross-tenant same-UUID isolation, wrong store, missing outlet, RLS context,
  and safe database failure.
- Race tests cover concurrent/reloaded version behavior.
- Every Plan 26 worker command has a fresh exit code and pass/fail summary; the
  required integration test did not skip.
- Local `git diff --check` passed and the implementation commit is scoped.

## Review procedure

1. Read the accepted foundation inputs and Plan 26 before reading the diff.
2. Inspect the implementation commit and verify every changed path is owned.
3. Compare exact target ID construction, SQL predicates, source result,
   version comparison, canonical JSON, challenge flow, and guard consume order
   against Plan 26.
4. Reproduce every proposed P0-P2 with a focused test, trace, or exact
   code-path proof before requesting repair. Do not repair speculation.
5. Serialize database/race reproductions through `zapna-cloud-worker`; do not
   contend with another integration run.
6. After confirmed P0-P2 repair, require the implementation owner to rerun the
   affected focused worker gates and supply a new commit/evidence packet.
7. Repeat the affected independent review until both required review surfaces
   are clear. Record P3 without blocking the slice.

## Focused reviewer reproductions

Reviewers reuse the complete Plan 26 evidence and run only commands needed to
reproduce a confirmed material finding. The maximum standard focused set is:

```powershell
Push-Location services/core; go test ./internal/authstepup -run 'Test.*(CommercialConfiguration|ResourceTargetSourceMux|ExpectedVersion|TargetHash|Challenge|ProtectedRouteGuard)' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; $env:ZAPNA_REQUIRE_INTEGRATION_DB='1'; go test -race -v -tags=integration -p=1 ./internal/authstepup -run '^TestCommercialConfigurationTargetSourceIntegration$' -count=1; $code=$LASTEXITCODE; Remove-Item Env:\ZAPNA_REQUIRE_INTEGRATION_DB -ErrorAction SilentlyContinue; Pop-Location; if ($code -ne 0) { exit $code }
```

These commands run through `zapna-cloud-worker`. Local read-only inspection and
`git diff --check` are permitted. A missing worker, database, evidence item, or
required reviewer is a blocker, not a pass.

## Verdicts and gate

Each reviewer returns exactly one slice verdict:

- `APPROVE_SLICE_SCOPE`
- `BLOCK_SLICE_SCOPE`

Conditional approval equals `BLOCK_SLICE_SCOPE`. Plan 27 is complete only when
both independent surfaces return `APPROVE_SLICE_SCOPE`, every confirmed P0-P2
is repaired and freshly verified, and the implementation commit/evidence
packet is recorded.

Plan 27 also records:

```text
PRODUCTION_READINESS: BLOCK_NOT_PRODUCTION_READY
V2_039_PLAN_09_GATE: OPEN | BLOCKED
PLAN_26_IMPLEMENTATION_COMMIT: <sha>
LUNA_REVIEW_COMMIT: <sha>
TERRA_REVIEW_COMMIT: <sha>
```

`V2_039_PLAN_09_GATE` is `OPEN` only after both slice approvals. It does not
authorize runtime exposure or production rollout.
