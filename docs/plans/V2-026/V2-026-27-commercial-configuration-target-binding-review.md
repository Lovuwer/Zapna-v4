# V2-026 Plan 27: Commercial Configuration Target Binding Review

> **For the independent reviewer:** Use `code-review`,
> `verification-before-completion`, `review-failure-invariants`,
> `zapna-with-tenant`, `zapna-idempotency-pattern`, and Ponytail at `full`.
> The reviewer must not be the Plan 26 implementation owner.

## Purpose

Independently prove that Plan 26 supplies the smallest safe V2-026
commercial-configuration target-ID/parser, injected facts-source port,
source-neutral resource adapter, authoritative expected-version binding, and
unforgeable typed protected-resource authorization required before V2-039 Plan
09, without leaking existence/version, weakening tenant isolation, duplicating
V2-004/V2-039 authority, or exposing/wiring a route.

This is a slice review, not production-readiness approval. The inherited
production verdict remains `BLOCK_NOT_PRODUCTION_READY` until the owning
V2-026 production-readiness process and serialized runtime integration are
complete.

## Required independent review

Every fresh or repeated queue review uses one independent `gpt-5.6-luna`
reviewer at reasoning effort `max`. That reviewer is the sole reviewer and
adjudicator and covers forensic auth, RLS, no-existence-leak,
expected-version comparison, challenge/guard race windows, typed-result
unforgeability, token-consume ordering, source authority, no-migration
decision, failure mapping, forbidden dependencies, tests, and fresh evidence.
The Plan 26 implementation owner cannot perform or adjudicate this review.

The reviewer receives the owning specs/guides, Plans 24 through 27, the
accepted V2-039 Plans 09-10 revalidation commit and merge SHA, revalidated
V2-039 Plans 00, 09, and 10, accepted V2-039
`reader.go`/`reader_postgres.go`, the accepted V2-004
`hash.go`/`store.go`/`postgres_store.go` source at its recorded merge SHA,
implementation commit/diff, verification evidence, and declared scope. No
second model, fallback reviewer, architecture reviewer, or conditional approval
is required or permitted by this slice.
Earlier review packets remain historical evidence only. They do not satisfy,
replace, approve, or adjudicate a fresh/repeated queue review.

## Mandatory review checks

### Source authority and scope

- V2-026 owns target-ID parsing, the injected typed facts port, source-neutral
  `ResourceTargetSource` adapter, hash/version binding, and denial semantics.
- Plan 26 changes no V2-039 production/test/spec/plan file and contains no
  `db`, `pgx`, `commercialconfig`, SQL, row scanner, Postgres constructor,
  database fixture, or integration-tagged test.
- The port contains only canonical scope/request/actor lookup, outlet-exists,
  and unsigned current-version facts. The V2-026 adapter calls it once,
  validates exact returned scope, copies version defensively, and maps every
  source failure to unavailable.
- V2-039 Plan 09 is the sole concrete
  `NewPostgresStepUpTargetFactsSource` and commercialconfig query/scan owner. It
  owns outlet-absent versus existing/version-zero, greatest version, returned
  scope, signed `int64` corruption, production runtime-identity ACL, RLS, and
  integration proof.
- No equivalent outlet/revision SQL exists outside
  `services/core/internal/commercialconfig`.
- Before Plan 09 executes, an accepted V2-039-owned revalidation commit must
  amend Plan 00, Plan 09, and Plan 10 to enumerate exactly
  `step_up_target_source.go`, `step_up_target_source_test.go`,
  `step_up_target_source_integration_test.go`, required current-target
  query/reader changes, signed-`int64` scan/corruption proof, and production
  application/runtime-identity ACL/RLS proof. Its recorded merge SHA must
  satisfy
  `git merge-base --is-ancestor <revalidation-merge-sha> HEAD` with exit `0`
  on the Plan 09 execution base. Missing, unaccepted, unmerged, incomplete, or
  non-ancestor revalidation is `BLOCKED_SCOPE_ESCAPE`; Plan 09 cannot execute.
- Plan 26/27 record and enforce that prerequisite but do not edit V2-039 plans.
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
- Malformed or noncanonical IDs do not call the injected facts source and are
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

- The injected contract distinguishes absent outlet from existing outlet at
  current version zero without nullable/ambiguous version authority.
- The V2-026 adapter accepts existing outlet/version zero and positive versions
  only from a successful injected result whose returned full scope exactly
  matches authenticated tenant plus parsed store/outlet and whose unsigned
  version remains within the signed database-version domain.
- V2-039 Plan 09, not Plan 26, must scan `current_version` through signed
  `int64`; negative, NULL/type, overflow/range, generic scan failure, and
  returned-scope mismatch never become trusted port results.
- Any injected source error or contradictory/mismatched returned facts become
  `auth.step_up_unavailable`, not an unowned result.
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
- Every resource binding validates a nonblank capability and non-nil
  capability source, then calls `CurrentCapabilitySnapshot` exactly once
  against authenticated `request.TenantID` before calling
  `ResourceTargetSource`. Missing/revoked capability denies as not-owned;
  capability-source operational failure fails safely; neither path calls the
  resource or commercial facts source.
- After that live capability succeeds, the loader calls the resource source,
  requires the returned resource tenant to equal authenticated
  `request.TenantID`, validates any supplied canonical scope against tenant and
  target identity, and requires complete tenant/store/outlet equality for
  commercial configuration. It reuses the already-loaded snapshot for exact
  capability and object-predicate evaluation and performs no second capability
  read.
- The commercial owner-capability predicate cannot pass before canonical full
  scope equality. Authoritative-version comparison is unreachable until exact
  source identity, authenticated tenant/full scope, the reused current
  capability, and the object predicate pass, so unauthorized callers cannot
  use stale, missing, error, or corruption behavior as an existence oracle.
- Resource-source operational errors are mapped to safe unavailable only for a
  caller whose live capability was established first. Revoked, denied, or
  otherwise unauthorized callers never call the resource/facts source.
- Ambiguous tenant, missing server authority, cancellation, timeout,
  injected source error, contradictory absence, and returned-scope mismatch
  fail unavailable and do not fall back to another source or tenant. The
  concrete V2-039 source separately owns negative/unrepresentable scan and
  database-error proof.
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
  every full-scope mismatch, injected failure/contradictory facts,
  out-of-domain unsigned version, all required denial codes, and all generated
  expected-version-required actions.
- Exact call-counter tests cover blank capability, missing capability source,
  revocation, current-capability denial, and current-capability lookup
  unavailability and prove zero resource/facts-source calls. They also prove
  one capability read, no second capability read, and—only when current
  capability is valid—one source call with safe handling of source
  missing/error/cancellation/timeout/corruption and no scope/version disclosure.
- Plan 26 has no database/integration test. The review treats an authstepup SQL
  string, DB import, Postgres fake, migrated-head fixture, or
  integration-tagged test as a scope defect.
- V2-039 Plan 09's later unit/integration evidence, including production
  runtime-identity ACL/RLS proof, is a separate prerequisite to V2-050 wiring;
  it is not fabricated or pre-approved by Plan 27.
- Every Plan 26 worker command has a fresh exit code and pass/fail summary.
- Local `git diff --check` passed and the implementation commit is scoped.

## Review procedure

1. Read the accepted foundation inputs and Plan 26 before reading the diff.
2. Verify the accepted V2-039 Plans 09-10 revalidation commit amends V2-039
   Plan 00/09/10 with every exact path and proof listed above. Record its merge
   SHA and require
   `git merge-base --is-ancestor <revalidation-merge-sha> HEAD` to exit `0`
   on the proposed Plan 09 execution base. Otherwise record
   `BLOCKED_SCOPE_ESCAPE` and keep Plan 09 blocked.
3. Inspect the implementation commit and verify every changed path is owned.
4. Compare exact target ID construction, injected port/data types,
   capability-before-resource order, authenticated request tenant, single
   capability read/reused snapshot, source call counters, returned-scope
   equality, defensive version copy, error mapping, canonical JSON, challenge
   flow, sealed-result construction, and guard consume order against Plan 26.
5. Verify the V2-039 handoff names every type/signature/hash field/API/outcome
   plus the concrete commercialconfig source/query, signed scan, runtime
   identity/ACL evidence, and keeps all executable DB/replay/key-reuse/order
   tests out of the Plan 26 diff.
6. Verify the V2-050 handoff is the only backend composition/live-route owner,
   V2-013 remains transport-only, and Plan 26 is explicitly unwired.
7. Reproduce every proposed P0-P2 with a focused test, trace, or exact
   code-path proof before requesting repair. Do not repair speculation.
8. After confirmed P0-P2 repair, require the implementation owner to rerun the
   affected focused worker gates and supply a new commit/evidence packet.
9. Repeat the independent Luna-max review until it is clear. Record P3 without
   blocking the slice.

## Focused reviewer reproductions

The reviewer reuses the complete Plan 26 evidence and runs only commands needed to
reproduce a confirmed material finding. The maximum standard focused set is:

```powershell
Push-Location services/core; go test ./internal/authstepup -run 'Test.*(CommercialConfiguration|ResourceTargetSourceMux|ExpectedVersion|TargetHash|Challenge|ProtectedRouteGuard|ProtectedResourceRouteAuthorization)' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

These commands run through `zapna-cloud-worker`. Local read-only inspection and
`git diff --check` are permitted. Plan 27 runs no database/integration
reproduction because Plan 26 owns no database behavior. A missing worker,
evidence item, or required reviewer is a blocker, not a pass.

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
V2_050_WIRING_GATE: BLOCKED
PLAN_26_WIRING_STATE: UNWIRED
V2_039_PLANS_09_10_REVALIDATION_MERGE_SHA: <sha>
V2_039_REVALIDATION_ANCESTOR_EXIT: 0
PLAN_26_IMPLEMENTATION_COMMIT: <sha>
LUNA_MAX_REVIEW_COMMIT: <sha>
LUNA_MAX_REVIEW_MODEL: gpt-5.6-luna
LUNA_MAX_REVIEW_REASONING: max
```

`V2_039_PLAN_09_GATE` is `OPEN` only after the Plan 26 plan commit,
implementation commit, approving Plan 27 Luna-max review commit, and accepted
V2-039 Plans 09-10 revalidation merge commit are all merged and are ancestors
of the Plan 09 execution base. The revalidation ancestry command must have exit
`0`; an absent or incomplete revalidation records `BLOCKED_SCOPE_ESCAPE` and
forces this gate to `BLOCKED`.

`V2_050_WIRING_GATE` remains `BLOCKED` in every Plan 27 verdict. Only a later
serialized V2-050 slice may open it after the accepted V2-039 concrete
source/query, Plan 09 activation implementation, their independent reviews, and
the V2-050 wiring/review are merged. `UNWIRED` never means production-loaded,
reachable, route-enabled, or ready for rollout.
