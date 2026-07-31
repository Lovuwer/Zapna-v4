# V2-026 Plan 26: Commercial Configuration Target Binding

> **For agentic workers:** REQUIRED SUB-SKILLS: Use `executing-plans`,
> `test-driven-development`, `verification-before-completion`,
> `zapna-cloud-worker`, `zapna-with-tenant`, `zapna-idempotency-pattern`,
> `review-failure-invariants`, and Ponytail at `full`.

## Goal

Supply the V2-026 resource target and typed guard result that V2-039 commercial
activation requires before V2-039 Plan 09 can execute: a deterministic
tenant/store/outlet identity, a source-neutral injected facts port,
fail-closed authoritative expected-version binding, and an in-process
authorization value that callers cannot forge.

This slice adds no PostgreSQL query, commercialconfig dependency, route,
runtime wiring, idempotency orchestration, or commercial mutation. It makes the
shared V2-026 challenge and protected-route guard consume an injected,
typed server-facts source and prove that the same existing outlet and current
commercial revision were loaded before proof issuance and immediately before
token consumption. After the one-use token is consumed and the post-consume
registry/route check succeeds, the guard returns the exact server-derived scope
and target binding that V2-039 Plan 09 must compare with its `Facts.Scope`
before any idempotency or database work.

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
- Commercial facts authority: accepted V2-039 Plans 01 through 06 own
  `public.outlet`, append-only `public.commerce_configuration_revision`, the
  commercialconfig reader boundary, and all SQL that establishes outlet
  existence/current version. Plan 26 defines only the typed injected port and
  its V2-026 resource-target adapter. V2-039 Plan 09 owns the concrete
  commercialconfig implementation of that port.
- Idempotency authority: V2-004 owns canonical request hashing, exact replay,
  key-reuse conflict, actor binding, and persistence. Plan 26 publishes the
  typed authorization inputs and exact accepted V2-004 APIs that V2-039 Plan
  09 consumes. Plan 26 does not import V2-004, create a composition fixture, or
  claim replay/key-reuse behavior that cannot be exercised in this package.
- Runtime composition authority: only serialized V2-050 integration may create
  the V2-039 concrete source, inject it into the V2-026 target adapter, register
  that adapter in the resource-target mux, compose the guard/route, and enable
  the live route. V2-013 owns only its thin generated transport adapter; it is
  not a backend runtime-composition owner.
- Ordering: V2-026 Plans 24 and 25 and V2-039 Plans 01 through 06 must be
  accepted first. Before Plan 09 execution, a separate V2-039-owned
  revalidation of Plans 00, 09, and 10 must also be accepted and merged. That
  revalidation must enumerate the exact concrete source, unit/integration
  tests, current-target query/reader changes, signed-version scan proof, and
  production runtime-identity ACL/RLS proof assigned below. Plan 26
  implementation and its independent Luna-max Plan 27 review must both be
  merged before V2-039 Plan 09 implements the concrete facts source/query. A
  plan-only commit, an implementation commit without review, an absent V2-039
  revalidation, or a conditional/blocking verdict keeps Plan 09 blocked. The
  route remains unavailable until the later V2-050 wiring and independent
  wiring review also merge.
- Before implementation, record the merge SHA for V2-026 Plan 25, V2-039 Plan
  06, and the accepted V2-004 idempotency seam, then require
  `git merge-base --is-ancestor <dependency-merge-sha> HEAD` to exit `0` for
  each SHA. Missing, unreviewed, unpublished, or non-ancestor input is a hard
  blocker.
- Before V2-039 Plan 09 execution, record the accepted V2-039 Plans 09-10
  revalidation merge SHA and require
  `git merge-base --is-ancestor <revalidation-merge-sha> HEAD` to exit `0`.
  The revalidation commit must amend V2-039 Plan 00, Plan 09, and Plan 10 to
  enumerate exactly:
  `services/core/internal/commercialconfig/step_up_target_source.go`,
  `step_up_target_source_test.go`,
  `step_up_target_source_integration_test.go`, the required current-target
  query and accepted reader changes, signed-`int64` scan/corruption proof, and
  production application/runtime-identity ACL/RLS proof. An absent,
  unaccepted, unmerged, or non-ancestor revalidation is
  `BLOCKED_SCOPE_ESCAPE`; Plan 09 must not start. This V2-026 slice records the
  prerequisite but does not edit any V2-039 document.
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
- `services/core/internal/authstepup/protected_route_guard.go` currently returns
  only `AuthorizationDecision`. It has no typed result carrying the
  server-loaded tenant/store/outlet scope, verified canonical target hash, and
  bound expected version to a downstream mutation.
- `services/core/internal/commercialconfig/reader_postgres.go` is the accepted
  V2-039 current-facts SQL authority. It distinguishes an existing revision
  from no revision, but the protected-target source also needs to distinguish
  an existing outlet with no revision from a nonexistent outlet.
- `services/core/cmd/core/main.go` currently composes only the generic resource
  authority. There is no accepted V2-039-to-V2-026 concrete source injection or
  live-route wiring.
- V2-039 Plan 09 requires `expected_version = 0` when no current commercial
  row exists and requires an exact match to the current version otherwise.

Consequently, V2-026 must publish a source-neutral target adapter and sealed
authorization result before V2-039 can implement the authoritative facts
source. Neither implementation alone wires production: serialized V2-050 must
compose them later.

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
- The V2-026 adapter parses the exact frozen form. Malformed, uppercase, padded,
  versionless, extra-component, store-only, and outlet-only forms are treated
  exactly like an unowned resource and never call the injected facts source.

## Server-owned resource, scope, and version contract

Extend the in-memory V2-026 source result and target with the authoritative
operational scope and nullable authoritative version:

```go
type ResourceTarget struct {
	TargetType           string
	TargetID             string
	TenantID             string
	OwnerActorID         string
	Scope                tenantscope.Scope
	AuthoritativeVersion *uint64
	Exists               bool
	SoftDeleted          bool
}

type Target struct {
	ActionKey            string
	ActorID              string
	Binding              TargetBinding
	CaseID               string
	OwnerActorID         string
	TargetID             string
	TargetType           string
	TenantID             string
	AuthorizedTenantID   string
	ExpectedVersion      *uint64
	resourceScope        tenantscope.Scope
	authoritativeVersion *uint64
}
```

The implementation may align whitespace with `gofmt`, but it must preserve
these semantics:

- A non-nil pointer means the source authoritatively loaded a versioned
  resource. Pointer-to-zero is valid and distinct from nil.
- `ResourceTarget.Scope` is mandatory for
  `CommercialConfigurationTargetType`. It is valid authority only when
  `Scope.CanonicalUUIDs()`, `Scope.TenantID == ResourceTarget.TenantID`, and the
  canonical target ID contains the same store/outlet UUIDs. The V2-026 adapter
  derives the requested scope from authenticated lookup context plus the parsed
  target ID and accepts returned authority only when the injected V2-039 facts
  match it exactly; the request body is never a source.
- Existing non-commercial resource sources may leave `ResourceTarget.Scope`
  zero and preserve their current behavior. If any source supplies a nonzero
  scope, `loadResource` validates and copies it into unexported
  `Target.resourceScope`. A commercial missing/incomplete scope or any supplied
  scope inconsistent with resource tenant/target identity is source corruption
  and fails `auth.step_up_unavailable`; it must not degrade to an unowned
  result.
- Nil means the source cannot establish an authoritative version. Every
  protected action whose generated metadata has
  `RequiresExpectedVersion() == true` must fail with
  `auth.step_up_unavailable`; accepting a caller-supplied value without an
  authoritative comparison is forbidden.
- `ResourceTarget.AuthoritativeVersion`, `ResourceTarget.Scope`,
  `Target.authoritativeVersion`, and `Target.resourceScope` are lookup state.
  The `Target` fields remain unexported. They are not added to canonical target
  JSON, challenge persistence, or generic audit/telemetry payloads. Only the
  sealed post-consume authorization result below may expose a defensive scope
  copy to its in-process consumer.
- The supplied and already-validated `ExpectedVersion` remains the only version
  in canonical target JSON and continues to select `auth-target-v2`.
- `loadResource` copies the authoritative version defensively. No pointer from
  a mutable fake/source may be retained.
- `normalizeTarget` defensively copies both lookup-only fields and rejects a
  supplied resource scope/tenant inconsistency; a zero scope remains allowed
  for existing non-commercial resources, while non-resource targets must carry
  neither lookup-only field.
- For every resource binding, `TargetLoader.loadResource` executes this exact
  order:
  1. reject a blank `request.Capability`;
  2. require a non-nil capability source;
  3. call `CurrentCapabilitySnapshot` exactly once with the authenticated actor
     and authenticated `request.TenantID`, before any `ResourceTargetSource`
     call;
  4. require that already-loaded live snapshot to contain the exact requested
     capability; a missing/revoked capability returns the stable not-owned
     denial and does not call the resource or commercial facts source;
  5. only then call `ResourceTargetSource`;
  6. require the returned resource tenant to equal canonical authenticated
     `request.TenantID`, and validate any supplied scope as canonical and
     exactly consistent with that tenant and target identity; commercial
     resources must supply the complete tenant/store/outlet scope;
  7. reuse the same capability snapshot, without a second capability read, for
     the exact capability and object-predicate evaluation;
  8. only after those checks bind and compare the authoritative version.
- A capability-snapshot operational error fails safely without calling the
  resource/facts source. A resource-source operational error is exposed as
  `auth.step_up_unavailable` only after the caller's live capability for the
  authenticated tenant has been established. Revoked, missing, or
  capability-unauthorized callers never call the resource/facts source and
  cannot observe its missing/error/corruption behavior.
- For commercial configuration, the owner-capability predicate is satisfied
  only after canonical full-scope equality proves that returned tenant, store,
  and outlet are the authenticated requested resource. Source identity and
  existence are not authorization inputs before that equality check.
- The authoritative-version comparison is therefore unreachable until exact
  source identity, authenticated tenant/full-scope equality, the reused live
  capability snapshot, and the object predicate pass. An unauthorized or
  cross-tenant caller cannot distinguish a stale, missing, corrupt, or
  unavailable target.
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
commercial facts port and resource-target adapter, not its concrete facts
authority.

## Unforgeable protected-resource authorization handoff

Create
`services/core/internal/authstepup/protected_resource_route_authorization.go`
with these exact public types and methods:

```go
type ProtectedResourceRouteAuthorization struct {
	state *protectedResourceRouteAuthorizationState
}

type ProtectedResourceRouteAuthorizationSnapshot struct {
	ActionKey       string
	Capability      string
	ActorID         string
	ActorType       ActorType
	Scope           tenantscope.Scope
	TargetType      string
	TargetID        string
	TargetHash      string
	ExpectedVersion uint64
}

func (
	authorization ProtectedResourceRouteAuthorization,
) Snapshot() (ProtectedResourceRouteAuthorizationSnapshot, bool)

func (
	g *ProtectedRouteGuard,
) AuthorizeProtectedResourceRoute(
	ctx context.Context,
	request ProtectedRouteGuardRequest,
) (ProtectedResourceRouteAuthorization, AuthorizationDecision, error)
```

`protectedResourceRouteAuthorizationState` and its constructor are unexported.
There is no exported constructor, field setter, deserializer, interface-based
substitute, or boolean-authorized shortcut. A zero value returns
`(ProtectedResourceRouteAuthorizationSnapshot{}, false)`. `Snapshot` returns a
fresh value copy, so changing that copy cannot change the authorization
object. Downstream services accept `ProtectedResourceRouteAuthorization`
itself and call `Snapshot`; they never accept the constructible snapshot as
authority.

Refactor the current guard body into one unexported execution path so each
public entry point executes it exactly once:

- existing `GuardProtectedRoute` keeps its current signature and discards the
  internal target/result; its existing callers, including
  `services/core/internal/authstepup/session_handlers.go`, do not change;
- `AuthorizeProtectedResourceRoute` uses the same path, requires
  `TargetBindingResource`, a canonical `resourceScope`, a non-nil bound
  `ExpectedVersion`, and a verified non-empty target hash;
- the sealed state is created only after target reload, authoritative-version
  comparison, stored-target-hash verification, successful one-use token
  consumption, and successful post-consume registry/action/route recheck;
- on any denial or error it returns the zero authorization value. Construction
  failure after token consumption fails `auth.step_up_unavailable` and never
  returns partial authority;
- the state copies exact action/capability/actor identity from the verified
  guard context, exact scope from `Target.resourceScope`, canonical
  target type/ID from the normalized target, target hash from the already
  verified token claim, and the bound expected-version value.

Focused tests in
`services/core/internal/authstepup/protected_resource_route_authorization_test.go`
must prove zero-value rejection, no exported construction path, snapshot-copy
immutability, no result before or on token-consume/post-consume denial, and the
exact positive commercial fields. Guard/source table negatives independently
change tenant, store, outlet, target type, target ID, target hash, expected
version, action, capability, actor, and actor type and require a zero result.
Snapshot mutation tests call `Snapshot` again and prove the sealed result did
not change. Plan 09 owns command-to-snapshot mismatch tests.

## Injected commercial facts port and V2-026 target adapter

Create
`services/core/internal/authstepup/commercial_configuration_target_source.go`
with only this source-neutral port, data contract, adapter, and stable safe
error:

```go
var ErrCommercialConfigurationTargetFactsUnavailable =
	errors.New("commercial configuration target facts unavailable")

type CommercialConfigurationTargetFactsLookup struct {
	Scope     tenantscope.Scope
	RequestID string
	ActorID   string
}

type CommercialConfigurationTargetFacts struct {
	Scope          tenantscope.Scope
	OutletExists   bool
	CurrentVersion uint64
}

type CommercialConfigurationTargetFactsSource interface {
	LoadCommercialConfigurationTargetFacts(
		context.Context,
		CommercialConfigurationTargetFactsLookup,
	) (CommercialConfigurationTargetFacts, error)
}

func NewCommercialConfigurationResourceTargetSource(
	factsSource CommercialConfigurationTargetFactsSource,
) (ResourceTargetSource, error)
```

The V2-026 adapter owns only this sequence:

1. reject a nil facts source at construction;
2. read `TargetLookupFromContext(ctx)` and require non-empty request/actor
   authority plus a canonical authenticated tenant;
3. validate the exact target type and parse the frozen target ID; malformed or
   noncanonical IDs return an unowned result without calling the injected
   source;
4. construct one lookup scope from authenticated tenant plus parsed store and
   outlet, validate it with `CanonicalUUIDs`, and call the injected source
   exactly once;
5. map every source error to
   `ErrCommercialConfigurationTargetFactsUnavailable`, without exposing or
   branching on its text;
6. for `OutletExists == false`, require zero scope/version fields and return an
   unowned resource; contradictory absence facts are unavailable corruption;
7. for `OutletExists == true`, require returned scope to be canonical and
   `facts.Scope.Matches(lookup.Scope)` and
   `facts.CurrentVersion <= math.MaxInt64`; any tenant/store/outlet mismatch or
   value outside the signed database-version domain is unavailable corruption;
8. return `ResourceTarget{Exists: true, SoftDeleted: false}` with exact
   tenant/scope/target identity and a fresh pointer copy of
   `facts.CurrentVersion`. Zero is valid and means an existing outlet with no
   commercial revision.

This adapter imports no `db`, `pgx`, SQL helper, `commercialconfig`, or
`internal/idempotency` package. Unit tests use a small fake
`CommercialConfigurationTargetFactsSource` to prove parser short-circuit,
single call, defensive result copies, absent outlet, version zero/current
version, source failure, contradictory absence, and independent returned
tenant/store/outlet mismatch plus out-of-domain unsigned version. Plan 26 owns
no integration database test.

## V2-039 Plan 09 concrete facts-source owner

After the accepted Plan 26 implementation and Plan 27 review are merged,
V2-039 Plan 09 owns these additional concrete files beside its activation
files:

- `services/core/internal/commercialconfig/step_up_target_source.go`
- `services/core/internal/commercialconfig/step_up_target_source_test.go`
- `services/core/internal/commercialconfig/step_up_target_source_integration_test.go`

The concrete constructor is:

```go
func NewPostgresStepUpTargetFactsSource(
	database db.Beginner,
) authstepup.CommercialConfigurationTargetFactsSource
```

That adapter remains inside `commercialconfig`, reuses the accepted
`ReadCurrentQuery` validation/safe-error authority, enters
`db.WithTenant` with the lookup tenant/request/actor, and owns the sole exact
outlet-exists/current-version query. It returns:

- `OutletExists: false` with zero scope/version only for `pgx.ErrNoRows`;
- `OutletExists: true`, exact returned scope, and version zero when the outlet
  exists with no revision;
- `OutletExists: true` and the greatest revision for the exact scope otherwise.

The V2-039 implementation scans the database version into signed `int64` before
conversion. Negative, NULL/type, overflow/range, generic scan error, and a
returned tenant/store/outlet mismatch are `ErrCurrentCorrupt` or
`ErrCurrentRead` and never cross the injected port as trusted facts. It
converts only a non-negative signed value to `uint64`. The error contains no
scope component, version, SQL, DSN, role, or row data.

V2-039 Plan 09 unit/integration tests own outlet absent versus existing/no-row
version zero, greatest current version, returned-scope equality, every signed
scan/corruption failure, cross-tenant same-UUID isolation, cancellation,
timeout, and database failure. The migrated-head integration fixture must prove
the query runs through the production application/runtime identity: record
`session_user`, `current_user`, `rolsuper`, `rolbypassrls`, table owner, exact
relation privileges, and RLS/FORCE-RLS state; require the exercised identity to
be non-owner, non-superuser, `NOBYPASSRLS`, and limited to the accepted read
authority. Skips or owner/migrator/admin execution block the slice.

No equivalent outlet/revision SQL, row scanner, Postgres constructor, or
integration fixture may exist under `internal/authstepup` or any package
outside `internal/commercialconfig`. No migration, default row, seed,
authority-table entry, current-pointer table, trigger, or repair SQL is added.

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

## Serialized V2-050 wiring gate

Plan 26 deliberately leaves the injected port unwired. After the accepted
V2-026 Plan 26/27 and V2-039 Plan 09/review commits are ancestors, serialized
V2-050 integration alone may implement the equivalent of:

```go
factsSource := commercialconfig.NewPostgresStepUpTargetFactsSource(database)
commercialTargetSource, err :=
	authstepup.NewCommercialConfigurationResourceTargetSource(factsSource)
resourceSource, err := authstepup.NewResourceTargetSourceMux(
	existingGenericResourceSource,
	map[string]authstepup.ResourceTargetSource{
		authstepup.CommercialConfigurationTargetType: commercialTargetSource,
	},
)
```

V2-050 owns the concrete `services/core/cmd/core/**` composition, route record,
OpenAPI/generated-client/runtime integration, default-off/live-route gate, and
focused wiring tests. Those tests must prove the injected concrete is the
V2-039 type, the exact target type reaches it once, unknown types retain the
existing fallback, nil/missing wiring fails closed, and the activation route is
not registered/enabled before every dependency/review ancestor is present.
V2-013 consumes the generated transport only and does not construct backend
services.

Passing Plan 26 unit tests means only that the port/adapter/guard contract is
implementable. It does not mean the source is production-loaded, composed,
reachable, wired, route-enabled, or production-ready. Plan 26 remains unwired
and `BLOCK_NOT_PRODUCTION_READY`.

## Version, proof, and race behavior

| Situation | Required result |
| --- | --- |
| Existing outlet, no commercial revision, expected `0` | Challenge/guard target binding succeeds and hashes expected `0`. |
| Existing outlet, no commercial revision, expected `1+` | `auth.step_up_target_mismatch`; no current-version disclosure. |
| Current revision `N`, expected `N` | Challenge/guard target binding succeeds and hashes `N`. |
| Current revision `N`, expected `0` or another version | `auth.step_up_target_mismatch`; no current-version disclosure. |
| Version-required action, source returns nil version | `auth.step_up_unavailable`; proof cannot be issued or consumed. |
| Outlet absent, wrong store, malformed target, or cross-tenant lookup | Same `auth.step_up_target_not_owned` outward behavior. |
| Injected facts return a different tenant, store, or outlet than requested | V2-026 returns `auth.step_up_unavailable`; no mismatched field is returned or disclosed. |
| V2-039 sees negative, NULL, out-of-`int64`-range, wrong-type, or failed version scan/conversion | V2-039 returns a source error; V2-026 maps it to `auth.step_up_unavailable`; proof cannot be issued or consumed. |
| Revision advances after challenge but before guard reload | Guard rejects the stale expected version before token consume. |
| Revision advances after guard reload but before V2-039 row lock | V2-039 Plan 09 rejects under lock; no insert occurs and the already-consumed token stays consumed per V2-026. |
| Typed-result scope differs from candidate `Facts.Scope` in tenant, store, or outlet | V2-039 Plan 09 rejects before hashing, idempotency, or database access. |
| Zero/forged result, wrong action/capability/actor, wrong target type/ID/hash, or wrong expected version | V2-039 Plan 09 rejects before hashing, idempotency, or database access. |

Do not hold a V2-026 target-source transaction open into V2-039. The guard
reload closes before product logic. V2-039 Plan 09 remains the final
linearization point under its advisory lock and re-reads the current revision.

## Exact V2-039 Plan 09 consumer handoff

Plan 26 owns only the trusted input type. V2-039 Plan 09 owns the following
consumer seam and all orchestration/replay/key-reuse proof in
`services/core/internal/commercialconfig/activation.go`,
`activation_test.go`, `activation_postgres.go`,
`activation_postgres_test.go`, and
`activation_postgres_integration_test.go`:

```go
const commercialConfigurationActivationOperationID =
	"activateCommercialConfiguration"
const commercialConfigurationActivationIdempotencyScope =
	"commercial.configuration.activate.v1"

type ActivationCommand struct {
	Scope                              tenantscope.Scope
	ExpectedVersion                    uint64
	MinimumOrderSubtotalPaise          Paise
	DeliveryFeePaise                   Paise
	FreeDeliverySubtotalThresholdPaise Paise
	IdempotencyKey                     string
	RequestID                          string
}

func (service *ActivationService) Activate(
	ctx context.Context,
	authorization authstepup.ProtectedResourceRouteAuthorization,
	command ActivationCommand,
) (ActivationResult, error)
```

The later transport adapter calls
`ProtectedRouteGuard.AuthorizeProtectedResourceRoute` once and passes the
returned authorization value directly to `Activate`. It does not pass the
snapshot, reconstruct scope/actor fields, or turn the result into a boolean.
`Activate` must do all of the following synchronously, before
`idempotency.CanonicalRequestHash`, `db.WithTenant`,
`idempotency.PostgresStore.BeginTx`, `commercialconfig.LockScope`, reader SQL,
or insert SQL:

1. call `authorization.Snapshot()` and require `ok`;
2. require `command.Scope.CanonicalUUIDs()` and construct candidate `Facts`
   with that exact `Facts.Scope`; safely require
   `command.ExpectedVersion <= math.MaxInt64-1`, then set the server-owned
   candidate `Facts.Version = int64(command.ExpectedVersion) + 1`;
3. require snapshot action
   `authstepup.StepUpActionCommercialConfigurationActivate`, capability
   `commercial.configuration.activate`, non-empty actor identity, and
   `snapshot.ActorType == authstepup.ActorTypeTenantMember`;
4. require `snapshot.Scope.CanonicalUUIDs()` and
   `snapshot.Scope.Matches(facts.Scope)`;
5. recompute
   `authstepup.CommercialConfigurationTargetID(facts.Scope.StoreID,
   facts.Scope.OutletID)` and require exact target type
   `authstepup.CommercialConfigurationTargetType`, exact target ID, non-empty
   verified target hash, and
   `snapshot.ExpectedVersion == command.ExpectedVersion`;
6. run `facts.Validate()`, validate the opaque idempotency key, and require
   `command.RequestID` to be a valid UUID before it becomes a tenant/audit
   correlation value.

Every failure in steps 1, 3, 4, or 5 maps to one no-detail
`auth.step_up_target_mismatch` response. Cross-scope table tests change tenant,
store, and outlet independently and assert zero calls to the canonical hash
function, idempotency store, `db.WithTenant`, `LockScope`, reader, writer, and
product-mutation audit sink. Only the established safe denial audit path may
run, without raw identifiers or current values. Invalid/overflow inputs in
steps 2 and 6 also perform zero idempotency or database work.

After those checks, Plan 09 uses the accepted V2-004 APIs exactly as follows.
It marshals this private hash body (not the transport bytes and never the raw
step-up token):

```go
type commercialConfigurationActivationHashBody struct {
	StoreID                            string `json:"store_id"`
	OutletID                           string `json:"outlet_id"`
	ExpectedVersion                    uint64 `json:"expected_version"`
	MinimumOrderSubtotalPaise          Paise  `json:"minimum_order_subtotal_paise"`
	DeliveryFeePaise                   Paise  `json:"delivery_fee_paise"`
	FreeDeliverySubtotalThresholdPaise Paise  `json:"free_delivery_subtotal_threshold_paise"`
}
```

It then calls:

```go
requestHash, err := idempotency.CanonicalRequestHash(idempotency.HashInput{
	Method:             http.MethodPost,
	Path:               "/v1/operator/commercial-configuration/activations",
	RawQuery:           "",
	Body:               canonicalHashBody,
	ActorID:            snapshot.ActorID,
	ActorType:          string(snapshot.ActorType),
	TenantID:           snapshot.Scope.TenantID,
	OperationID:        commercialConfigurationActivationOperationID,
	Scope:              commercialConfigurationActivationIdempotencyScope,
	ReplayEvidenceHash: snapshot.TargetHash,
	RequestID:          command.RequestID,
})
```

`CanonicalRequestHash` includes, in order, normalized method, path, normalized
query, canonical JSON body, actor type, actor ID, tenant ID, operation ID,
idempotency scope, and the non-empty replay-evidence hash. Its current
`RequestID`, `CorrelationID`, and `ClientOperationID` fields are correlation
only and excluded from the hash; Plan 09 must not use any of them, the
idempotency key, or the raw step-up token as authority. Store/outlet and all
three monetary facts plus expected version are body-bound. Actor and tenant are
server-bound. The verified target hash binds the consumed V2-026 target.

Only then may Plan 09 enter `db.WithTenant` with
`snapshot.Scope.TenantID`, `command.RequestID`, and `snapshot.ActorID`. Inside
that one transaction it calls the exact accepted API before any V2-039
lock/read/write:

```go
begin, err := idempotencyStore.BeginTx(ctx, tx, idempotency.Record{
	TenantID:    snapshot.Scope.TenantID,
	Scope:       commercialConfigurationActivationIdempotencyScope,
	Key:         command.IdempotencyKey,
	RequestHash: requestHash,
	ActorType:   string(snapshot.ActorType),
	ActorID:     snapshot.ActorID,
	RequestID:   command.RequestID,
})
```

The zero `ExpiresAt` deliberately delegates to the existing
`PostgresStore.BeginTx` 24-hour default; Plan 09 accepts no client TTL. It
handles the result as follows:

- the record uses tenant/scope/key/request hash above, actor type/ID from the
  snapshot, request ID from the command, and no caller-supplied identity;
- `BeginKeyReuse` and `BeginInProgress` return the established V2-004 conflict
  and write its required safe idempotency outcome audit, without `LockScope`,
  product read, or insert;
- `BeginReplay` and `BeginTerminalReplay` call
  `LoadStoredReplayTx(ctx, tx, tenantID, scope, key, requestHash)` and return
  only its verified stored status/body, with the required safe replay audit and
  without V2-039 lock/read/insert;
- only `BeginStarted` calls V2-039 `LockScope`, reads current facts with
  `NewTransactionReader`, compares the current signed version with the safely
  converted expected version, inserts exactly `current + 1`, writes the
  canonical audit event, and calls this exact completion in the same
  transaction:

```go
err = idempotencyStore.CompleteStoredResponseTx(
	ctx,
	tx,
	idempotency.StoredResponseCompletion{
		TenantID:       snapshot.Scope.TenantID,
		Scope:          commercialConfigurationActivationIdempotencyScope,
		Key:            command.IdempotencyKey,
		RequestHash:    requestHash,
		AttemptID:      begin.Record.RequestID,
		ResponseStatus: response.Status,
		ResponseBody:   response.Body,
	},
)
```

An error or any outcome outside the five accepted `Begin*` constants rolls
back and fails unavailable; Plan 09 must not continue to product SQL.

The V2-039 Plan 09 tests—not authstepup tests—own call counters and real
transaction proof for this order, exact replay, key reuse, in-progress,
rollback, and no second product insert. Because the protected guard precedes
the V2-004 claim, every HTTP attempt, including an exact replay attempt, needs
a fresh valid step-up token and consumes that token once. Reusing an already
consumed token fails before idempotency; a fresh token for the identical
verified target/request may reach `BeginReplay`. The raw token is excluded from
the request hash. No generic idempotency middleware may preempt this order or
wrap this route a second time.

Plan 26 must not import `internal/idempotency`, add an authstepup idempotency
fixture, or claim Plan 09's replay/key-reuse tests as V2-026 evidence. If Plan
09 cannot consume this exact typed seam and order, Plan 09 stops for a
prerequisite-plan repair; it does not invent a boolean authorizer or move the
proof back into Plan 26.

## Owned files

Modify:

- `services/core/internal/authstepup/target_loader.go`
- `services/core/internal/authstepup/target_hash.go`
- `services/core/internal/authstepup/protected_route_guard.go`
- `services/core/internal/authstepup/target_loader_test.go`
- `services/core/internal/authstepup/expected_version_binding_test.go`
- `services/core/internal/authstepup/challenge_test.go`
- `services/core/internal/authstepup/protected_route_guard_test.go`

Create:

- `services/core/internal/authstepup/resource_target_source_mux.go`
- `services/core/internal/authstepup/resource_target_source_mux_test.go`
- `services/core/internal/authstepup/commercial_configuration_target_source.go`
- `services/core/internal/authstepup/commercial_configuration_target_source_test.go`
- `services/core/internal/authstepup/protected_resource_route_authorization.go`
- `services/core/internal/authstepup/protected_resource_route_authorization_test.go`

Plan 26 production code and tests must not import `internal/commercialconfig`,
`internal/integrationdb`, `internal/db`, `pgx`, or `internal/idempotency`.
V2-039 Plan 09's concrete source/query and consumption of the accepted V2-026
authorization result plus V2-004 transaction APIs remain owned by Plan 09.

## Explicitly forbidden files and changes

- No migration, table, column, view, seed, trigger, SQLC generation, read/write
  query, SQL string, row scanner, Postgres constructor, DB fixture, or
  integration-tagged test. In particular, do not seed
  `public.auth_step_up_resource_authority` for commercial configuration.
- No edits under `services/core/internal/commercialconfig/**`.
- No edits to `services/core/cmd/core/**`, server composition, V2-050 wiring,
  route registration, handlers, middleware order, or feature flags.
- No OpenAPI, API-contract, generated TypeScript, UI, mobile, owner portal,
  operator dashboard, or V2-013 edits.
- No V2-039 spec, plan, implementation, migration, or test edits.
- No V2-004 spec, plan, implementation, or test edits; no authstepup
  idempotency/hash import, composition fixture, replay counter, or key-reuse
  test.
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
- [ ] Record the accepted V2-039 Plans 09-10 revalidation merge SHA and the
  successful
  `git merge-base --is-ancestor <revalidation-merge-sha> HEAD` result before
  Plan 09 execution. If V2-039 Plan 00/09/10 do not enumerate the exact
  concrete source/test/query/reader/signed-scan/runtime-identity proof scope,
  stop with `BLOCKED_SCOPE_ESCAPE`; do not repair V2-039 documents in this
  slice.
- [ ] Add failing table tests for the exact target ID builder/parser, including
  lowercase canonical success and malformed, padded, uppercase, versionless,
  wrong-version, store-only, outlet-only, and extra-component denial.
- [ ] Add failing loader tests with exact capability/resource-source call
  counters proving blank capability, missing capability source, capability
  revocation, current-capability denial, and current-capability lookup
  unavailability never call `ResourceTargetSource` or the injected commercial
  facts source. Missing/revoked capability and unauthorized actor use the
  stable not-owned outward behavior; operational capability failure remains
  safe and discloses no resource scope or existence.
- [ ] Add current-capability-valid loader cases proving absent outlet, wrong
  store, cross-tenant resource, soft-deleted fake, source missing/error, and
  source corruption are evaluated only after the single live snapshot. Require
  safe not-owned/unavailable mapping as specified, one source call, no second
  capability read, and no scope/version disclosure.
- [ ] Add a golden canonical-target test proving tenant and expected version
  change the hash while the authoritative source version never appears in
  canonical JSON.
- [ ] Run the focused red tests and record their expected failure summaries
  before implementation.

### Task 2: Enforce authoritative scope/version and return typed authority

- [ ] Add exported `ResourceTarget.Scope` and
  `ResourceTarget.AuthoritativeVersion` plus unexported `Target.resourceScope`
  and `Target.authoritativeVersion`; validate and defensively copy them in
  `loadResource` and `normalizeTarget`.
- [ ] Reorder every resource-binding `loadResource` path to validate the
  nonblank capability and capability source, load one live
  `CurrentCapabilitySnapshot` against authenticated `request.TenantID`, deny
  missing/revoked capability before resource lookup, then load the resource,
  require authenticated tenant and applicable canonical full-scope equality,
  evaluate the exact capability/object predicate from that same snapshot, and
  only then bind/compare authoritative version. Do not perform a second
  capability read.
- [ ] Change `bindExpectedVersion` to apply the ordered missing,
  unavailable, mismatch, and equality rules above.
- [ ] Add failing-then-passing challenge and protected-guard tests for version
  zero, current positive version, stale version, missing authoritative version,
  revision advancement before guard reload, token non-consumption on
  pre-consume mismatch, and the existing consumed-token invariant after a
  downstream stale failure.
- [ ] Prove all generated expected-version-required actions fail closed when
  their source omits an authoritative version.
- [ ] Add the sealed `ProtectedResourceRouteAuthorization`, defensive snapshot,
  and `AuthorizeProtectedResourceRoute` entry point with the exact signatures
  above. Keep existing guard callers source-compatible.
- [ ] Prove the new entry point returns a nonzero value only after successful
  consume and post-consume recheck. Require zero results for altered
  tenant/store/outlet, target, expected-version, action/capability, and actor
  guard/source inputs, and prove changing an exported snapshot cannot change
  the sealed value.

### Task 3: Implement the injected target adapter and mux

- [ ] Implement the immutable exact-type mux and its fallback/unknown-type
  tests.
- [ ] Implement the exact target ID helper, typed facts port, and source-neutral
  resource-target adapter using only authenticated lookup context and the
  injected facts source.
- [ ] Unit-test context validation, parser short-circuit, safe error mapping,
  immutable mux registration, single source call, defensive pointer copies,
  absent/contradictory facts, version zero/current version, and independent
  returned tenant/store/outlet mismatch plus a version above `math.MaxInt64`.
- [ ] With a valid current capability, unit-test facts-source missing/error,
  cancellation, timeout, contradictory absence, returned-scope corruption,
  and version-domain corruption; require the exact safe unavailable/not-owned
  mapping, one facts-source call, and no disclosed raw value. With capability
  revoked/denied/unavailable, assert the facts-source call count remains zero.
- [ ] Force the fake source to return cancellation, timeout, corruption, and
  generic failures; require `auth.step_up_unavailable` with no raw values,
  fallback source, or second call.
- [ ] Prove the Plan 26 diff contains no `db`, `pgx`, `commercialconfig`,
  Postgres constructor, SQL text, row scanner, integration fixture, or
  integration-tagged test.

### Task 4: Freeze the V2-039/V2-004/V2-050 owner seams

- [ ] Verify and record the accepted V2-039 Plans 09-10 revalidation merge SHA,
  exact Plan 00/09/10 owned-path/proof enumeration, and ancestor exit `0`.
  Treat absence or mismatch as `BLOCKED_SCOPE_ESCAPE` and do not execute Plan
  09.
- [ ] Record the exact Plan 09 `ActivationCommand`, `Activate` signature,
  snapshot validation, canonical hash body, `HashInput` field mapping,
  `BeginTx` outcome order, `LoadStoredReplayTx`, and
  `CompleteStoredResponseTx` handoff above in the implementation evidence.
- [ ] Record the exact V2-039 `NewPostgresStepUpTargetFactsSource` constructor,
  commercialconfig-only query/scan ownership, signed-version failure behavior,
  production runtime-identity ACL evidence, and unit/integration file ownership.
- [ ] Prove the Plan 26 production/test diff has no
  `internal/idempotency`/database/commercialconfig import, duplicate SQL,
  integration fixture, synthetic composition fixture, middleware order
  assertion, replay counter, key-reuse test, or product insert.
- [ ] Hand Plan 09 ownership of cross-scope-before-hash/DB, exact replay,
  terminal replay, key reuse, in-progress, one transaction, audit/response
  rollback, and call-order tests. Do not mark those behaviors proven by Plan 26.
- [ ] Record that guard-before-idempotency means each attempt consumes a fresh
  valid token once; an already-consumed token cannot reach replay, and token
  bytes are excluded from the canonical request hash.
- [ ] Record the exact serialized V2-050 composition/gate above. Plan 26 remains
  unwired, V2-013 remains transport-only, and no route is live from this slice.

### Task 5: Verify, commit, and hand off

- [ ] Inspect `git status --short` and stage only the owned Plan 26 files.
- [ ] Run all focused gates below through `zapna-cloud-worker`; record command,
  exit code, pass/fail summary, and artifact/report path.
- [ ] Run local `git diff --check`.
- [ ] Commit as
  `feat(v2-026): bind commercial configuration step-up targets`.
- [ ] Provide the commit SHA and evidence packet to the independent Plan 27
  Luna-max reviewer. Do not begin V2-039 Plan 09 until the Plan 26 plan,
  implementation, approving Plan 27 review, and accepted V2-039 Plans 09-10
  revalidation commits are all merged and pass their ancestry checks. Do not
  enable the route until V2-039 Plan 09/review and V2-050 wiring/review also
  merge.

## Focused worker verification

Every Go and pnpm command must run on `zapna-cloud-worker`; do not install,
build, or run repository code on the local Windows host.

```powershell
Push-Location services/core; go test ./internal/authstepup -run 'Test.*(CommercialConfiguration|ResourceTargetSourceMux|ExpectedVersion|TargetHash|Challenge|ProtectedRouteGuard|ProtectedResourceRouteAuthorization)' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go vet ./internal/authstepup; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm repo:spec
corepack pnpm repo:docs
```

Expected results:

- Every command exits `0`.
- No database/integration command is part of Plan 26; any authstepup integration
  test or SQL/DB import is a scope failure, not extra evidence.
- No migration, runtime, or generated-file diff is produced.
- All red/green output and final evidence are attached. Prior output and agent
  confidence are not evidence.

## Commit and review checkpoints

1. Red-test checkpoint: target identity, injected facts port, authoritative
   scope/version, sealed result, no-leak, source-failure, returned-scope, and mux
   tests fail for the expected missing behavior.
2. Green checkpoint: the smallest owned implementation passes focused unit,
   vet, spec, docs, and diff checks.
3. Scope checkpoint: diff contains only the owned V2-026 files; no migration,
   runtime, OpenAPI, UI, V2-004, V2-013, or V2-039 file changed.
4. Review checkpoint: the sole independent `gpt-5.6-luna` reviewer at `max`
   returns `APPROVE_SLICE_SCOPE` with no unrepaired P0-P2.

## Acceptance criteria

- [ ] Commercial target identity deterministically binds store and outlet while
  tenant remains authenticated, server-owned, RLS-scoped, and hash-bound.
- [ ] The injected contract represents absent outlet separately from an
  existing outlet at authoritative version zero; the V2-039 concrete source,
  not Plan 26, proves database behavior.
- [ ] Challenge and guard compare caller expected version with the
  source-loaded authoritative version and fail closed without leaking the
  current value.
- [ ] Every resource-binding loader performs exactly one live capability read
  against authenticated `request.TenantID` before resource lookup. Blank,
  missing, revoked, denied, or unavailable capability authority cannot call the
  resource/facts source; the same snapshot is reused after authenticated
  tenant/full-scope equality for exact capability/object predicate, before
  authoritative-version binding.
- [ ] Commercial owner-capability authorization occurs only after canonical
  tenant/store/outlet equality. Only a currently capability-authorized caller
  can receive a safe source operational error; revoked/unauthorized callers
  cannot distinguish source missing, error, or corruption.
- [ ] The typed guard entry point returns an unforgeable authorization value
  carrying verified action/capability/actor, full server scope, canonical
  target type/ID/hash, and expected version only after token consume and
  post-consume route recheck.
- [ ] V2-039 owns negative/unrepresentable/corrupt signed scans; every V2-039
  source error and every returned-scope mismatch fails
  `auth.step_up_unavailable` in V2-026 without fallback or disclosure.
- [ ] Guard reload plus V2-039's under-lock re-read covers both race windows and
  preserves V2-026 token-consume semantics.
- [ ] Plan 26 publishes the exact V2-039/V2-004 consumer contract but contains
  no idempotency composition proof; Plan 09 owns replay/key-reuse/order tests.
- [ ] Plan 26 contains no SQL/database/commercialconfig dependency or
  integration test; the concrete query exists only under V2-039
  `internal/commercialconfig`.
- [ ] Serialized V2-050 is the only concrete runtime-wiring/live-route owner;
  Plan 26 remains unwired and `BLOCK_NOT_PRODUCTION_READY`.
- [ ] No migration, runtime, OpenAPI, UI, V2-004, V2-013, or V2-039 change
  exists.
- [ ] An accepted and merged V2-039 Plans 09-10 revalidation commit amends
  V2-039 Plan 00/09/10 with the exact concrete source files, unit/integration
  tests, current-target query/reader changes, signed-scan proof, and production
  runtime-identity ACL/RLS proof; its recorded merge SHA is an ancestor of the
  Plan 09 execution base. Absence hard-blocks Plan 09 as
  `BLOCKED_SCOPE_ESCAPE`.
- [ ] Fresh worker evidence passes and Plan 27 independently approves the slice
  before V2-039 Plan 09 starts.
