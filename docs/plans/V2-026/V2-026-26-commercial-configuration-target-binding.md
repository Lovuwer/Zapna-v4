# V2-026 Plan 26: Commercial Configuration Target Binding

> **For agentic workers:** REQUIRED SUB-SKILLS: Use `executing-plans`,
> `test-driven-development`, `verification-before-completion`,
> `zapna-cloud-worker`, `zapna-with-tenant`, `zapna-idempotency-pattern`,
> `review-failure-invariants`, and Ponytail at `full`.

## Goal

Supply the V2-026 resource target and typed guard result that V2-039 commercial
activation requires before V2-039 Plan 09 can execute: a deterministic
tenant/store/outlet identity, a production-loadable server-owned source,
fail-closed authoritative expected-version binding, and an in-process
authorization value that callers cannot forge.

This slice adds no route, idempotency orchestration, or commercial mutation. It
makes the shared V2-026 challenge and protected-route guard capable of proving
that the same existing outlet and current commercial revision were loaded
before proof issuance and immediately before token consumption. After the
one-use token is consumed and the post-consume registry/route check succeeds,
the guard returns the exact server-derived scope and target binding that
V2-039 Plan 09 must compare with its `Facts.Scope` before any idempotency or
database work.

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
  key-reuse conflict, actor binding, and persistence. Plan 26 publishes the
  typed authorization inputs and exact accepted V2-004 APIs that V2-039 Plan
  09 consumes. Plan 26 does not import V2-004, create a composition fixture, or
  claim replay/key-reuse behavior that cannot be exercised in this package.
- Runtime composition authority: V2-050 serialized integration composes the
  target-source mux and route middleware. Runtime composition is not part of
  this prerequisite slice.
- Ordering: V2-026 Plans 24 and 25 and V2-039 Plans 01 through 06 must be
  accepted first. Plan 26 implementation and its independent Luna-max Plan 27
  review must both be merged before V2-039 Plan 09 begins. A plan-only commit,
  an implementation commit without review, or a conditional/blocking verdict
  keeps Plan 09 blocked.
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
- `services/core/internal/authstepup/protected_route_guard.go` currently returns
  only `AuthorizationDecision`. It has no typed result carrying the
  server-loaded tenant/store/outlet scope, verified canonical target hash, and
  bound expected version to a downstream mutation.
- `services/core/cmd/core/main.go` loads generic resources only from
  `public.auth_step_up_resource_authority`.
- No commercial-configuration writer seeds that generic authority table, and
  the table has no current commercial version.
- V2-039 Plan 09 requires `expected_version = 0` when no current commercial
  row exists and requires an exact match to the current version otherwise.

Consequently, adding only the V2-039 mutation cannot construct a trusted
commercial `TargetBindingResource` or prove that its `Facts.Scope` matches the
resource consumed by the guard. The missing source, version comparison, and
sealed authorization result are V2-026 prerequisites.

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
  canonical target ID contains the same store/outlet UUIDs. The commercial
  source derives all three values from authenticated lookup context plus the
  row returned by the exact query; the request body is never a source.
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

## Read-only Postgres source

Add a V2-026-owned `ResourceTargetSource` for the frozen target type. It must:

1. read `TargetLookupFromContext(ctx)` and reject missing request, actor, or
   tenant authority as unavailable;
2. validate the exact target type and parse the frozen target ID;
3. call `db.WithTenant` with authenticated tenant, request ID, actor ID, and
   candidate tenant IDs;
4. run one parameterized query for the exact tenant/store/outlet tuple;
5. scan returned tenant/store/outlet text into separate strings and
   `current_version` into signed `int64`; `pgx.ErrNoRows` is the only unowned
   row outcome;
6. require the returned `tenantscope.Scope` to be canonical and byte-for-byte
   equal to the authenticated tenant and parsed store/outlet request scope;
7. convert a non-negative scanned `int64` to a defensively allocated `uint64`;
   zero is valid, while negative, NULL, overflow/unrepresentable, type, and
   other scan/conversion failures are unavailable;
8. return `Exists: true`, the verified authoritative tenant/scope and canonical
   target ID, `SoftDeleted: false`, and pointer-to-zero when the outlet exists
   but no commercial revision exists;
9. return the greatest existing revision when one or more revisions exist;
10. return `Exists: false` with no scope/version for an absent outlet, wrong store,
   cross-tenant scope, or malformed target ID;
11. convert cancellation, timeout, tenant ambiguity, returned-scope mismatch,
   negative/unrepresentable version, scan corruption, and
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

Use an explicit conversion helper that accepts only the scanned signed value:

```go
func commercialConfigurationAuthoritativeVersion(
	currentVersion int64,
) (*uint64, error)
```

It returns a newly allocated pointer for every non-negative value and
`ErrCommercialConfigurationTargetSourceUnavailable` for a negative value. A
database value outside PostgreSQL/Go `int64`, NULL, or otherwise corrupt never
reaches this helper successfully because `Scan` fails; that failure maps to the
same sentinel. Tests must use a fake row to force negative, NULL/type,
overflow/range, and generic scan failures. A second fake must return a
different tenant, store, or outlet despite the exact predicates; every mismatch
is treated as corruption/unavailable and exposes no returned component.

This is a read-only interpretation of the accepted V2-039 table. No migration,
default row, seed, authority-table entry, current-pointer table, trigger, or
repair SQL is required or permitted. `COALESCE(MAX(r.version), 0)` supplies the
first-activation zero only when the exact outlet row exists.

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

## Version, proof, and race behavior

| Situation | Required result |
| --- | --- |
| Existing outlet, no commercial revision, expected `0` | Challenge/guard target binding succeeds and hashes expected `0`. |
| Existing outlet, no commercial revision, expected `1+` | `auth.step_up_target_mismatch`; no current-version disclosure. |
| Current revision `N`, expected `N` | Challenge/guard target binding succeeds and hashes `N`. |
| Current revision `N`, expected `0` or another version | `auth.step_up_target_mismatch`; no current-version disclosure. |
| Version-required action, source returns nil version | `auth.step_up_unavailable`; proof cannot be issued or consumed. |
| Outlet absent, wrong store, malformed target, or cross-tenant lookup | Same `auth.step_up_target_not_owned` outward behavior. |
| Query returns a different tenant, store, or outlet than requested | `auth.step_up_unavailable`; no mismatched field is returned or disclosed. |
| `current_version` is negative, NULL, out of `int64` range, the wrong type, or otherwise fails scan/conversion | `auth.step_up_unavailable`; proof cannot be issued or consumed. |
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
- `services/core/internal/authstepup/commercial_configuration_target_source_integration_test.go`
- `services/core/internal/authstepup/protected_resource_route_authorization.go`
- `services/core/internal/authstepup/protected_resource_route_authorization_test.go`

Test-only reuse of `internal/commercialconfig/commercialconfigtest` and
`internal/integrationdb` is allowed. Plan 26 production code must not import
`internal/commercialconfig`, and Plan 26 must not add an import back from
V2-039 into V2-026. Plan 26 code and tests must not import
`internal/idempotency`. V2-039 Plan 09's consumption of the accepted V2-026
authorization result and V2-004 transaction APIs remains owned by Plan 09.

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

### Task 2: Enforce authoritative scope/version and return typed authority

- [ ] Add exported `ResourceTarget.Scope` and
  `ResourceTarget.AuthoritativeVersion` plus unexported `Target.resourceScope`
  and `Target.authoritativeVersion`; validate and defensively copy them in
  `loadResource` and `normalizeTarget`.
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

### Task 3: Implement the target source and mux

- [ ] Implement the immutable exact-type mux and its fallback/unknown-type
  tests.
- [ ] Implement the target ID helper and read-only Postgres source using only
  authenticated lookup context, `db.WithTenant`, and the static query above.
- [ ] Unit-test context validation, parser short-circuit, safe error mapping,
  immutable mux registration, defensive pointer copies, returned-scope
  equality, and signed-to-unsigned version conversion.
- [ ] Force negative, NULL/type, overflow/range, and generic scan failures plus
  independent returned tenant/store/outlet mismatches; require
  `auth.step_up_unavailable` with no raw values or fallback query.
- [ ] Add an integration test at migrated head that proves:
  - tenant A outlet with no revision returns authoritative zero;
  - tenant A revisions 1 and 2 return authoritative two;
  - tenant B cannot load tenant A's row;
  - the same store/outlet UUID pair in two tenants remains isolated;
  - wrong store and absent outlet are indistinguishable;
  - a database fault is unavailable and reveals no SQL or identifiers.

### Task 4: Freeze the later V2-039/V2-004 owner seam

- [ ] Record the exact Plan 09 `ActivationCommand`, `Activate` signature,
  snapshot validation, canonical hash body, `HashInput` field mapping,
  `BeginTx` outcome order, `LoadStoredReplayTx`, and
  `CompleteStoredResponseTx` handoff above in the implementation evidence.
- [ ] Prove the Plan 26 production/test diff has no
  `internal/idempotency` import, synthetic composition fixture, middleware
  order assertion, replay counter, key-reuse test, or product insert.
- [ ] Hand Plan 09 ownership of cross-scope-before-hash/DB, exact replay,
  terminal replay, key reuse, in-progress, one transaction, audit/response
  rollback, and call-order tests. Do not mark those behaviors proven by Plan 26.
- [ ] Record that guard-before-idempotency means each attempt consumes a fresh
  valid token once; an already-consumed token cannot reach replay, and token
  bytes are excluded from the canonical request hash.

### Task 5: Verify, commit, and hand off

- [ ] Inspect `git status --short` and stage only the owned Plan 26 files.
- [ ] Run all focused gates below through `zapna-cloud-worker`; record command,
  exit code, pass/fail summary, and artifact/report path.
- [ ] Run local `git diff --check`.
- [ ] Commit as
  `feat(v2-026): bind commercial configuration step-up targets`.
- [ ] Provide the commit SHA and evidence packet to the independent Plan 27
  Luna-max reviewer. Do not begin V2-039 Plan 09 until the Plan 26 plan,
  implementation, and approving Plan 27 review commits are all merged.

## Focused worker verification

Every Go and pnpm command must run on `zapna-cloud-worker`; do not install,
build, or run repository code on the local Windows host.

```powershell
Push-Location services/core; go test ./internal/authstepup -run 'Test.*(CommercialConfiguration|ResourceTargetSourceMux|ExpectedVersion|TargetHash|Challenge|ProtectedRouteGuard|ProtectedResourceRouteAuthorization)' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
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

1. Red-test checkpoint: target identity, authoritative scope/version, sealed
   result, no-leak, race, tenant isolation, scan corruption, and mux tests fail
   for the expected missing behavior.
2. Green checkpoint: the smallest owned implementation passes focused unit,
   integration, race, vet, spec, docs, and diff checks.
3. Scope checkpoint: diff contains only the owned V2-026 files; no migration,
   runtime, OpenAPI, UI, V2-004, V2-013, or V2-039 file changed.
4. Review checkpoint: the sole independent `gpt-5.6-luna` reviewer at `max`
   returns `APPROVE_SLICE_SCOPE` with no unrepaired P0-P2.

## Acceptance criteria

- [ ] Commercial target identity deterministically binds store and outlet while
  tenant remains authenticated, server-owned, RLS-scoped, and hash-bound.
- [ ] An existing outlet with no commercial row yields authoritative version
  zero; current rows yield their greatest version.
- [ ] Challenge and guard compare caller expected version with the
  source-loaded authoritative version and fail closed without leaking the
  current value.
- [ ] The typed guard entry point returns an unforgeable authorization value
  carrying verified action/capability/actor, full server scope, canonical
  target type/ID/hash, and expected version only after token consume and
  post-consume route recheck.
- [ ] Negative/unrepresentable/corrupt version scans and returned-scope
  mismatches fail `auth.step_up_unavailable` without fallback or disclosure.
- [ ] Guard reload plus V2-039's under-lock re-read covers both race windows and
  preserves V2-026 token-consume semantics.
- [ ] Plan 26 publishes the exact V2-039/V2-004 consumer contract but contains
  no idempotency composition proof; Plan 09 owns replay/key-reuse/order tests.
- [ ] No migration, runtime, OpenAPI, UI, V2-004, V2-013, or V2-039 change
  exists.
- [ ] Fresh worker evidence passes and Plan 27 independently approves the slice
  before V2-039 Plan 09 starts.
