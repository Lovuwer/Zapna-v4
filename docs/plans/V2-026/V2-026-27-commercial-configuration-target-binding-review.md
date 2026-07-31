# V2-026 Plan 27: Commercial Configuration Target Binding Review

> **For the independent reviewer:** Use `code-review`,
> `verification-before-completion`, `review-failure-invariants`,
> `zapna-with-tenant`, `zapna-idempotency-pattern`, and Ponytail at `full`.
> The reviewer must not be the Plan 26 implementation owner.

## Purpose

Independently prove that Plan 26 supplies the smallest safe V2-026
commercial-configuration target source and authoritative expected-version
binding plus an unforgeable typed protected-resource authorization required
before V2-039 Plan 09, without leaking existence/version, weakening tenant
isolation, duplicating V2-004/V2-039 authority, or exposing a route.

This is a slice review, not production-readiness approval. The inherited
production verdict remains `BLOCK_NOT_PRODUCTION_READY` until the owning
V2-026 production-readiness process and serialized runtime integration are
complete.

## Required independent review

The sole reviewer/adjudicator is independent `gpt-5.6-luna` at reasoning effort
`max`. The reviewer covers forensic auth, RLS, no-existence-leak,
expected-version comparison, challenge/guard race windows, typed-result
unforgeability, token-consume ordering, source authority, no-migration
decision, failure mapping, forbidden dependencies, tests, and fresh evidence.
The Plan 26 implementation owner cannot perform or adjudicate this review.

The reviewer receives the owning specs/guides, Plans 24 through 27, V2-039 Plan
09, the accepted V2-004 `hash.go`/`store.go`/`postgres_store.go` source at its
recorded merge SHA, implementation commit/diff, verification evidence, and
declared scope. No second model, fallback reviewer, architecture reviewer, or
conditional approval is required or permitted by this slice.

## Mandatory review checks

### Source authority and scope

- V2-026 owns target loading, hash/version binding, and denial semantics.
- V2-039 tables are read only; no V2-039 production/test/spec/plan file changed.
- Plan 26 production and tests do not import `internal/idempotency`, create a
  V2-004 store/hash wrapper, or assert replay/key-reuse/middleware order.
- The plan evidence publishes the exact V2-039 Plan 09 consumer mapping for
  `HashInput`, `CanonicalRequestHash`, `PostgresStore.BeginTx`,
  `LoadStoredReplayTx`, and `CompleteStoredResponseTx`; Plan 09 owns executable
  replay, key-reuse, and transaction-order proof.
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

### Typed protected-resource result

- Exact exported producer is
  `(*ProtectedRouteGuard).AuthorizeProtectedResourceRoute(context.Context,
  ProtectedRouteGuardRequest) (ProtectedResourceRouteAuthorization,
  AuthorizationDecision, error)`.
- `ProtectedResourceRouteAuthorization` has only unexported state and no
  exported constructor, setter, decoder, interface substitute, or boolean
  shortcut. Its zero value and a caller-constructed snapshot are not authority.
- `Snapshot()` returns `(snapshot, false)` for an invalid/zero value and a
  defensive value copy for a guard-created result.
- The snapshot contains exact action, capability, actor ID/type,
  `tenantscope.Scope`, canonical target type/ID, already-verified target hash,
  and bound expected version.
- The result is constructed only after authoritative target reload and version
  comparison, stored-target-hash verification, successful one-use token
  consumption, and successful post-consume registry/action/route recheck.
- Every failure returns the zero result. Existing `GuardProtectedRoute` callers
  remain source-compatible and execute the guard body only once.
- Plan 26 tests independently alter tenant, store, outlet, action, capability,
  actor, actor type, target type, target ID, target hash, and expected version
  in guard/source inputs and require a zero result. Snapshot-copy mutation does
  not change the sealed value. The handoff assigns command-to-snapshot mismatch
  tests to V2-039 Plan 09.

### First activation and expected version

- Outlet existence establishes the resource even when no commercial revision
  exists.
- Existing outlet plus no revision yields non-nil authoritative version zero.
- Existing revisions yield the greatest version for the exact full scope.
- Query output scans `current_version` through signed `int64`; negative,
  NULL/type, overflow/range, and generic scan failures are all
  `auth.step_up_unavailable`.
- A returned tenant, store, or outlet that differs from the authenticated and
  parsed request scope is corruption/unavailable, not an unowned result.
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
  negative/unrepresentable version, scan corruption, returned-scope mismatch,
  and database error fail unavailable and do not fall back to an unscoped or
  second-tenant read.
- Revision advancement before guard reload rejects before token consumption.
- Revision advancement after guard reload is left to V2-039's under-lock
  current read; rejection performs no insert and preserves the already-consumed
  token invariant.
- Plan 26 makes no claim that V2-004 replay precedes the guard or avoids a
  second token consume. Its handoff explicitly requires guard-before-
  idempotency: every attempt needs a fresh valid token, and an already-consumed
  token never reaches `BeginTx`.
- The handoff requires V2-039 Plan 09 to compare the sealed snapshot with
  candidate `Facts.Scope`, canonical target identity, and expected version
  before `CanonicalRequestHash`, idempotency, or database access.
- The exact hash body and fields bind store/outlet, three monetary facts,
  expected version, actor, tenant, operation, scope, and verified target hash;
  raw step-up token and correlation-only identifiers are excluded.
- V2-039 Plan 09, not Plan 26, owns exact replay, terminal replay, key reuse,
  in-progress, audit, rollback, and no-second-product-insert proof using the
  named V2-004 APIs.
- No source transaction or advisory lock is held across guard and product
  mutation boundaries.

### Test and evidence quality

- Red tests failed for the expected missing behavior before production edits.
- Unit tests cover builder/parser, mux immutability/fallback, defensive pointer
  copies, canonical JSON exclusion, sealed-result construction/copy negatives,
  every full-scope mismatch, safe scan/conversion failures, all required denial
  codes, and all generated expected-version-required actions.
- Migrated-head integration tests cover version zero/current greatest version,
  cross-tenant same-UUID isolation, wrong store, missing outlet, RLS context,
  and safe database failure.
- Race tests cover concurrent/reloaded version behavior.
- Every Plan 26 worker command has a fresh exit code and pass/fail summary; the
  required integration test did not skip.
- Local `git diff --check` passed and the implementation commit is scoped.

## Review procedure

1. Read the accepted foundation inputs and Plan 26 before reading the diff.
2. Inspect the implementation commit and verify every changed path is owned.
3. Compare exact target ID construction, SQL predicates, signed scan/conversion,
   returned-scope equality, source result, version comparison, canonical JSON,
   challenge flow, sealed-result construction, and guard consume order against
   Plan 26.
4. Verify the V2-039 handoff names every type/signature/hash field/API/outcome
   and keeps its executable replay/key-reuse/order tests out of the Plan 26
   diff.
5. Reproduce every proposed P0-P2 with a focused test, trace, or exact
   code-path proof before requesting repair. Do not repair speculation.
6. Serialize database/race reproductions through `zapna-cloud-worker`; do not
   contend with another integration run.
7. After confirmed P0-P2 repair, require the implementation owner to rerun the
   affected focused worker gates and supply a new commit/evidence packet.
8. Repeat the independent Luna-max review until it is clear. Record P3 without
   blocking the slice.

## Focused reviewer reproductions

The reviewer reuses the complete Plan 26 evidence and runs only commands needed to
reproduce a confirmed material finding. The maximum standard focused set is:

```powershell
Push-Location services/core; go test ./internal/authstepup -run 'Test.*(CommercialConfiguration|ResourceTargetSourceMux|ExpectedVersion|TargetHash|Challenge|ProtectedRouteGuard|ProtectedResourceRouteAuthorization)' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; $env:ZAPNA_REQUIRE_INTEGRATION_DB='1'; go test -race -v -tags=integration -p=1 ./internal/authstepup -run '^TestCommercialConfigurationTargetSourceIntegration$' -count=1; $code=$LASTEXITCODE; Remove-Item Env:\ZAPNA_REQUIRE_INTEGRATION_DB -ErrorAction SilentlyContinue; Pop-Location; if ($code -ne 0) { exit $code }
```

These commands run through `zapna-cloud-worker`. Local read-only inspection and
`git diff --check` are permitted. A missing worker, database, evidence item, or
required reviewer is a blocker, not a pass.

## Verdicts and gate

The independent Luna-max reviewer returns exactly one slice verdict:

- `APPROVE_SLICE_SCOPE`
- `BLOCK_SLICE_SCOPE`

Conditional approval equals `BLOCK_SLICE_SCOPE`. Plan 27 is complete only when
the sole reviewer returns `APPROVE_SLICE_SCOPE`, every confirmed P0-P2 is
repaired and freshly verified, and the implementation commit/evidence packet
is recorded.

Plan 27 also records:

```text
PRODUCTION_READINESS: BLOCK_NOT_PRODUCTION_READY
V2_039_PLAN_09_GATE: OPEN | BLOCKED
PLAN_26_IMPLEMENTATION_COMMIT: <sha>
LUNA_MAX_REVIEW_COMMIT: <sha>
LUNA_MAX_REVIEW_MODEL: gpt-5.6-luna
LUNA_MAX_REVIEW_REASONING: max
```

`V2_039_PLAN_09_GATE` is `OPEN` only after the Plan 26 plan commit,
implementation commit, and approving Plan 27 Luna-max review commit are all
merged and are ancestors of the Plan 09 execution base. It does not authorize
runtime exposure or production rollout.
