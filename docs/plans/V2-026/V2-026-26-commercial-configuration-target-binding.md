# V2-026 Plan 26: Commercial Configuration Target Binding

> **For agentic workers:** REQUIRED SUB-SKILLS: Use `executing-plans`,
> `test-driven-development`, `verification-before-completion`,
> `zapna-cloud-worker`, `zapna-with-tenant`, `zapna-idempotency-pattern`,
> `review-failure-invariants`, and Ponytail at `full`.

## Goal

Supply the V2-026 resource target that V2-039 commercial activation requires
before V2-039 Plan 09 can execute: a deterministic tenant/store/outlet
identity, a production-loadable server-owned source, and fail-closed
authoritative expected-version binding for first and subsequent activations.

This slice adds no route and performs no commercial mutation. It makes the
shared V2-026 challenge and protected-route guard capable of proving that the
same existing outlet and the same current commercial revision were loaded
before proof issuance and immediately before token consumption.

## Foundation ownership and dependency order

- Required authority inputs:
  `docs/agent-guides/v2-foundation-spec-usage.md`,
  `docs/specs/00-phase1-workflow-map.md`,
  `specs/V2-026-auth-step-up-hardening.md`,
  `specs/_step_up_action_registry.md`,
  `docs/specs/V2-039-store-promotions-and-coupons.md`,
  `docs/plans/V2-039/V2-039-01-commercial-facts-and-fixture.md` through
  `V2-039-06-current-facts-reader-review.md`, and the accepted V2-004
  idempotency implementation/evidence.
- Owning foundation: V2-026 owns protected-action target loading, target hash
  construction, expected-version proof binding, denial codes, and token
  consume ordering.
- Read-only source authority: accepted V2-039 Plans 01 through 06 own
  `public.outlet` scope and append-only
  `public.commerce_configuration_revision`; this plan reads those accepted
  tables without modifying their schema or package.
- Idempotency authority: V2-004 owns canonical request hashing, exact replay,
  key-reuse conflict, actor binding, and persistence. This plan must reuse
  those semantics and must not add a second idempotency store or hash.
- Runtime composition authority: V2-050 serialized integration composes the
  target-source mux and route middleware. Runtime composition is not part of
  this prerequisite slice.
- Ordering: V2-026 Plans 24 and 25 and V2-039 Plans 01 through 06 must be
  accepted first. Plan 26 and its Plan 27 review must be accepted before
  V2-039 Plan 09 begins.
- Before implementation, record the merge SHA for V2-026 Plan 25, V2-039 Plan
  06, and the accepted V2-004 idempotency seam, then require
  `git merge-base --is-ancestor <dependency-merge-sha> HEAD` to exit `0` for
  each SHA. Missing, unreviewed, unpublished, or non-ancestor input is a hard
  blocker.
- Production readiness remains blocked. This slice neither exposes nor enables
  `POST /v1/operator/commercial-configuration/activations`.

## Discovery evidence and proven gap

The codebase-memory graph MCP required by repository instructions was not
available in the execution environment. The planning pass therefore used the
required `rg` fallback and recorded these code paths:

- `services/core/internal/authstepup/target_loader.go` requires a non-empty
  `ResourceTarget` from `ResourceTargetSource` before challenge creation or
  protected-route consumption.
- `services/core/internal/authstepup/target_hash.go` currently binds a supplied
  `expected_version` into the hash but does not compare it with a version
  loaded from the resource source.
- `services/core/cmd/core/main.go` loads generic resources only from
  `public.auth_step_up_resource_authority`.
- No commercial-configuration writer seeds that generic authority table, and
  the table has no current commercial version.
- V2-039 Plan 09 requires `expected_version = 0` when no current commercial
  row exists and requires an exact match to the current version otherwise.

Consequently, adding only the V2-039 mutation cannot construct a trusted
commercial `TargetBindingResource`; the missing source and version comparison
are a V2-026 prerequisite.

## Frozen target identity

Use this exact contract:

```go
const CommercialConfigurationTargetType = "commercial_configuration"
const commercialConfigurationTargetIDVersion = "commercial-configuration-v1"

// Result:
// commercial-configuration-v1:<lowercase-store-uuid>:<lowercase-outlet-uuid>
func CommercialConfigurationTargetID(storeID string, outletID string) (string, error)
```

Rules:

- The target ID contains exactly the format version, store UUID, and outlet
  UUID. Both UUIDs are canonical lowercase values with no whitespace.
- Tenant ID is deliberately absent from the client-carried target ID. The
  server loads it only from the authenticated `TargetLookupContext`, queries
  under `db.WithTenant`, and includes the authoritative tenant in the V2-026
  target hash.
- Full resource identity is therefore
  `(tenant_id, store_id, outlet_id)`. The same store/outlet UUID pair in a
  second tenant produces a different target hash because `tenant_id` is a
  canonical hash field.
- `target_id = outlet_id` is forbidden because V2-039 defines outlet identity
  with the full tenant/store/outlet composite.
- A tenant/store/outlet string supplied as three client-authoritative fields,
  a random challenge ID, a commercial revision ID, or a hash of the scope is
  forbidden.
- The source parses the exact frozen form. Malformed, uppercase, padded,
  versionless, extra-component, store-only, and outlet-only forms are treated
  exactly like an unowned resource and never reach SQL.

## Server-owned resource and version contract

Extend the in-memory V2-026 source result and target with a nullable
authoritative version:

```go
type ResourceTarget struct {
	TargetType           string
	TargetID             string
	TenantID             string
	OwnerActorID         string
	AuthoritativeVersion *uint64
	Exists               bool
	SoftDeleted          bool
}

type Target struct {
	ActionKey           string
	ActorID             string
	Binding             TargetBinding
	CaseID              string
	OwnerActorID        string
	TargetID            string
	TargetType          string
	TenantID            string
	AuthorizedTenantID  string
	ExpectedVersion     *uint64
	authoritativeVersion *uint64
}
```

The implementation may align whitespace with `gofmt`, but it must preserve
these semantics:

- A non-nil pointer means the source authoritatively loaded a versioned
  resource. Pointer-to-zero is valid and distinct from nil.
- Nil means the source cannot establish an authoritative version. Every
  protected action whose generated metadata has
  `RequiresExpectedVersion() == true` must fail with
  `auth.step_up_unavailable`; accepting a caller-supplied value without an
  authoritative comparison is forbidden.
- `ResourceTarget.AuthoritativeVersion` and `Target.authoritativeVersion` are
  internal lookup state. The target field remains unexported. Neither value may
  be serialized, logged, stored in the challenge, or added to canonical target
  JSON.
- The supplied and already-validated `ExpectedVersion` remains the only version
  in canonical target JSON and continues to select `auth-target-v2`.
- `loadResource` copies the authoritative version defensively. No pointer from
  a mutable fake/source may be retained.
- The version comparison occurs only after exact source identity, tenant scope,
  current capability, and object predicate succeed. An unauthorized or
  cross-tenant caller therefore cannot distinguish an existing stale target
  from a missing target.
- `bindExpectedVersion` performs, in order:
  1. missing required caller value ->
     `auth.step_up_proof_invalid` / `expected_version_missing`;
  2. missing authoritative source value ->
     `auth.step_up_unavailable` / `authoritative_version_unavailable`;
  3. unequal caller and authoritative values ->
     `auth.step_up_target_mismatch` / `expected_version_mismatch`;
  4. equal values -> bind a defensive copy to `Target.ExpectedVersion`.
- A mismatch response, denial detail, log, metric, trace, and audit record must
  not reveal the current version, tenant, store, outlet, or target ID.

This fail-closed rule applies to every generated V2-026 action that requires an
expected version. Existing sources for those actions must return their own
authoritative version before they can pass; Plan 26 implements only the
commercial source.

## Read-only Postgres source

Add a V2-026-owned `ResourceTargetSource` for the frozen target type. It must:

1. read `TargetLookupFromContext(ctx)` and reject missing request, actor, or
   tenant authority as unavailable;
2. validate the exact target type and parse the frozen target ID;
3. call `db.WithTenant` with authenticated tenant, request ID, actor ID, and
   candidate tenant IDs;
4. run one parameterized query for the exact tenant/store/outlet tuple;
5. return `Exists: true`, the authoritative tenant and canonical target ID,
   `SoftDeleted: false`, and pointer-to-zero when the outlet exists but no
   commercial revision exists;
6. return the greatest existing revision when one or more revisions exist;
7. return `Exists: false` with no version for an absent outlet, wrong store,
   cross-tenant scope, or malformed target ID;
8. convert cancellation, timeout, tenant ambiguity, scan corruption, and
   database failure to the established safe source-unavailable path.

Use this constructor and stable sentinel:

```go
var ErrCommercialConfigurationTargetSourceUnavailable =
	errors.New("commercial configuration target source unavailable")

func NewPostgresCommercialConfigurationTargetSource(
	database db.Beginner,
) ResourceTargetSource
```

The sentinel contains no request, actor, tenant, store, outlet, target, SQL, or
version value. Malformed/noncanonical target IDs return an unowned result with
nil error; missing server lookup authority and operational failures return the
sentinel.

Use this query shape, with no dynamic SQL:

```sql
SELECT
	o.tenant_id::text,
	o.store_id::text,
	o.outlet_id::text,
	COALESCE(MAX(r.version), 0)::bigint AS current_version
FROM public.outlet AS o
LEFT JOIN public.commerce_configuration_revision AS r
	ON r.tenant_id = o.tenant_id
	AND r.store_id = o.store_id
	AND r.outlet_id = o.outlet_id
WHERE o.tenant_id = $1::uuid
	AND o.store_id = $2::uuid
	AND o.outlet_id = $3::uuid
GROUP BY o.tenant_id, o.store_id, o.outlet_id
```

Outlet existence, not commercial-row existence, establishes the resource.
This is what permits a valid first activation with expected version zero.
Outlet status and commercial-fact validation remain V2-039 mutation concerns;
this source must not silently invent an activation status policy.

Add a small immutable `ResourceTargetSourceMux` in V2-026:

```go
func NewResourceTargetSourceMux(
	fallback ResourceTargetSource,
	typed map[string]ResourceTargetSource,
) (ResourceTargetSource, error)
```

It routes an exact target type to its registered source and otherwise delegates
to the existing generic resource source. The constructor clones the map and
rejects blank keys and nil typed sources. With no fallback, unknown target
types return an unowned result rather than panic. The mux adds no capability,
tenant, or fallback-to-another-tenant behavior.

## Version, proof, race, and replay behavior

| Situation | Required result |
| --- | --- |
| Existing outlet, no commercial revision, expected `0` | Challenge/guard target binding succeeds and hashes expected `0`. |
| Existing outlet, no commercial revision, expected `1+` | `auth.step_up_target_mismatch`; no current-version disclosure. |
| Current revision `N`, expected `N` | Challenge/guard target binding succeeds and hashes `N`. |
| Current revision `N`, expected `0` or another version | `auth.step_up_target_mismatch`; no current-version disclosure. |
| Version-required action, source returns nil version | `auth.step_up_unavailable`; proof cannot be issued or consumed. |
| Outlet absent, wrong store, malformed target, or cross-tenant lookup | Same `auth.step_up_target_not_owned` outward behavior. |
| Revision advances after challenge but before guard reload | Guard rejects the stale expected version before token consume. |
| Revision advances after guard reload but before V2-039 row lock | V2-039 Plan 09 rejects under lock; no insert occurs and the already-consumed token stays consumed per V2-026. |
| Exact successful V2-004 replay | Stored response is replayed; no second insert and no second token consumption. |
| Same idempotency key with changed actor, scope, facts, or expected version | Existing V2-004 key-reuse conflict semantics; no second insert. |

Do not hold a V2-026 target-source transaction open into V2-039. The guard
reload closes before product logic. V2-039 Plan 09 remains the final
linearization point under its advisory lock and re-reads the current revision.

## Owned files

Modify:

- `services/core/internal/authstepup/target_loader.go`
- `services/core/internal/authstepup/target_hash.go`
- `services/core/internal/authstepup/target_loader_test.go`
- `services/core/internal/authstepup/expected_version_binding_test.go`
- `services/core/internal/authstepup/challenge_test.go`
- `services/core/internal/authstepup/protected_route_guard_test.go`

Create:

- `services/core/internal/authstepup/resource_target_source_mux.go`
- `services/core/internal/authstepup/resource_target_source_mux_test.go`
- `services/core/internal/authstepup/commercial_configuration_target_source.go`
- `services/core/internal/authstepup/commercial_configuration_target_source_test.go`
- `services/core/internal/authstepup/commercial_configuration_target_source_integration_test.go`
- `services/core/internal/authstepup/commercial_configuration_target_idempotency_test.go`

Test-only reuse of `internal/commercialconfig/commercialconfigtest` and
`internal/integrationdb` is allowed. Plan 26 production code must not import
`internal/commercialconfig`, and Plan 26 must not add an import back from
V2-039 into V2-026. V2-039 Plan 09's already-declared consumption of the
accepted V2-026 authorization result remains owned by Plan 09.

## Explicitly forbidden files and changes

- No migration, table, column, view, seed, trigger, SQLC generation, or write
  query. In particular, do not seed
  `public.auth_step_up_resource_authority` for commercial configuration.
- No edits under `services/core/internal/commercialconfig/**`.
- No edits to `services/core/cmd/core/**`, server composition, route
  registration, handlers, middleware order, or feature flags.
- No OpenAPI, API-contract, generated TypeScript, UI, mobile, owner portal,
  operator dashboard, or V2-013 edits.
- No V2-039 spec, plan, implementation, migration, or test edits.
- No commercial activation insert/update/upsert/retry logic.
- No new auth principal, capability, role, proof format, token format,
  idempotency layer, cache, worker, or background job.
- No V2-048 feature flag, kill switch, rollout API, SDK, experiment, or
  evidence dependency.
- No raw tenant/store/outlet IDs or current versions in outward denial details,
  logs, metrics, traces, or audit payloads.

If runtime wiring or a V2-039 edit appears necessary while executing this plan,
stop with `BLOCKED_SCOPE_ESCAPE` and report the exact path and reason.

## Executable tasks

### Task 1: Freeze identity and no-leak behavior

- [ ] Record dependency merge SHAs and run the ancestor checks before creating
  a production diff.
- [ ] Add failing table tests for the exact target ID builder/parser, including
  lowercase canonical success and malformed, padded, uppercase, versionless,
  wrong-version, store-only, outlet-only, and extra-component denial.
- [ ] Add failing loader tests proving absent outlet, wrong store, cross-tenant
  resource, soft-deleted fake, missing capability, and unauthorized actor have
  the same outward not-owned code and disclose no scope field.
- [ ] Add a golden canonical-target test proving tenant and expected version
  change the hash while the authoritative source version never appears in
  canonical JSON.
- [ ] Run the focused red tests and record their expected failure summaries
  before implementation.

### Task 2: Enforce authoritative expected version

- [ ] Add exported `ResourceTarget.AuthoritativeVersion` and unexported
  `Target.authoritativeVersion` to the in-memory source/target contract and copy
  them defensively in `loadResource` and `normalizeTarget`.
- [ ] Change `bindExpectedVersion` to apply the ordered missing,
  unavailable, mismatch, and equality rules above.
- [ ] Add failing-then-passing challenge and protected-guard tests for version
  zero, current positive version, stale version, missing authoritative version,
  revision advancement before guard reload, token non-consumption on
  pre-consume mismatch, and the existing consumed-token invariant after a
  downstream stale failure.
- [ ] Prove all generated expected-version-required actions fail closed when
  their source omits an authoritative version.

### Task 3: Implement the target source and mux

- [ ] Implement the immutable exact-type mux and its fallback/unknown-type
  tests.
- [ ] Implement the target ID helper and read-only Postgres source using only
  authenticated lookup context, `db.WithTenant`, and the static query above.
- [ ] Unit-test context validation, parser short-circuit, safe error mapping,
  immutable mux registration, and defensive pointer copies.
- [ ] Add an integration test at migrated head that proves:
  - tenant A outlet with no revision returns authoritative zero;
  - tenant A revisions 1 and 2 return authoritative two;
  - tenant B cannot load tenant A's row;
  - the same store/outlet UUID pair in two tenants remains isolated;
  - wrong store and absent outlet are indistinguishable;
  - a database fault is unavailable and reveals no SQL or identifiers.

### Task 4: Prove V2-004 composition without changing it

- [ ] Add a focused test that uses the existing V2-004 canonical request hash
  to prove identical actor/scope/facts/expected-version input is stable and
  changing actor, scope, facts, or expected version changes the hash.
- [ ] Prove an exact stored-success replay does not call the target source or
  token consumer a second time in the composition fixture.
- [ ] Prove key reuse with changed expected version reaches the existing V2-004
  conflict path before any product insert. Do not duplicate V2-004 middleware
  implementation inside the fixture.
- [ ] Record the runtime-order handoff for V2-050: a valid current base
  identity and exact capability plus the canonical V2-004 request hash may
  return an exact stored success before the one-use protected guard; a cache
  miss must run the guard before product mutation. Plan 26's synthetic
  composition test freezes that invariant without editing runtime wiring.

### Task 5: Verify, commit, and hand off

- [ ] Inspect `git status --short` and stage only the owned Plan 26 files.
- [ ] Run all focused gates below through `zapna-cloud-worker`; record command,
  exit code, pass/fail summary, and artifact/report path.
- [ ] Run local `git diff --check`.
- [ ] Commit as
  `feat(v2-026): bind commercial configuration step-up targets`.
- [ ] Provide the commit SHA and evidence packet to the independent Plan 27
  reviewers. Do not begin V2-039 Plan 09 until Plan 27 is clear.

## Focused worker verification

Every Go and pnpm command must run on `zapna-cloud-worker`; do not install,
build, or run repository code on the local Windows host.

```powershell
Push-Location services/core; go test ./internal/authstepup -run 'Test.*(CommercialConfiguration|ResourceTargetSourceMux|ExpectedVersion|TargetHash|Challenge|ProtectedRouteGuard)' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; $env:ZAPNA_REQUIRE_INTEGRATION_DB='1'; go test -v -tags=integration -p=1 ./internal/authstepup -run '^TestCommercialConfigurationTargetSourceIntegration$' -count=1; $code=$LASTEXITCODE; Remove-Item Env:\ZAPNA_REQUIRE_INTEGRATION_DB -ErrorAction SilentlyContinue; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; $env:ZAPNA_REQUIRE_INTEGRATION_DB='1'; go test -race -v -tags=integration -p=1 ./internal/authstepup -run '^TestCommercialConfigurationTargetSourceIntegration$' -count=1; $code=$LASTEXITCODE; Remove-Item Env:\ZAPNA_REQUIRE_INTEGRATION_DB -ErrorAction SilentlyContinue; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go vet ./internal/authstepup; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:spec
corepack pnpm repo:docs
```

Expected results:

- Every command exits `0`.
- The integration test runs against migrated head; a skipped integration test
  is a blocker.
- No migration or generated-file diff is produced.
- All red/green output and final evidence are attached. Prior output and agent
  confidence are not evidence.

## Commit and review checkpoints

1. Red-test checkpoint: target identity, authoritative-version, no-leak, race,
   tenant isolation, mux, and replay-composition tests fail for the expected
   missing behavior.
2. Green checkpoint: the smallest owned implementation passes focused unit,
   integration, race, vet, spec, docs, and diff checks.
3. Scope checkpoint: diff contains only the owned V2-026 files; no migration,
   runtime, OpenAPI, UI, V2-004, V2-013, or V2-039 file changed.
4. Review checkpoint: Plan 27 returns `APPROVE_SLICE_SCOPE` from both required
   independent review surfaces with no unrepaired P0-P2.

## Acceptance criteria

- [ ] Commercial target identity deterministically binds store and outlet while
  tenant remains authenticated, server-owned, RLS-scoped, and hash-bound.
- [ ] An existing outlet with no commercial row yields authoritative version
  zero; current rows yield their greatest version.
- [ ] Challenge and guard compare caller expected version with the
  source-loaded authoritative version and fail closed without leaking the
  current value.
- [ ] Guard reload plus V2-039's under-lock re-read covers both race windows and
  preserves V2-026 token-consume semantics.
- [ ] V2-004 exact replay and key-reuse behavior are reused, not reimplemented.
- [ ] No migration, runtime, OpenAPI, UI, V2-013, or V2-039 change exists.
- [ ] Fresh worker evidence passes and Plan 27 independently approves the slice
  before V2-039 Plan 09 starts.
