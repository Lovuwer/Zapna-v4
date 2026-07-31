# V2-039 Plan 09: Authorized Commercial Configuration Activation

> **Execution discipline:** use `executing-plans`,
> `verification-before-completion`, `ponytail` at `full`, `codebase-design`,
> `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-paise-discipline`,
> `zapna-pii-scrubber-india`, and `golang-security`.

## Purpose

Implement the V2-039-owned PostgreSQL target-facts source and append-only
activation service consumed by the accepted V2-026 authorization seam. V2-013
remains a thin typed transport contract. V2-050 alone later owns route,
OpenAPI, generated-client, and runtime composition.

This plan adds no HTTP handler, middleware, UI, migration, generated client,
generic authorization abstraction, or runtime wiring.

## Hard dependency and ancestry gate

Do not edit production code until all of the following are true:

1. V2-039 Plans 01-06 and this Plans 09-10 revalidation are accepted and
   merged.
2. The accepted V2-013 Plan 01 transport contract is an ancestor. Its reviewed
   merge at the revalidation base is
   `bc325934a95f8fba99ba58a052baaa89ad634535`.
3. The V2-004 dedicated-authority audit merge
   `2649e64de9f0cadaf46c9d37383986eae3cda831` is an ancestor.
4. V2-026 Plan 26 has been implemented, Plan 27 has produced an approving
   independent `gpt-5.6-luna` review at `max`, and the merge containing both
   the accepted implementation and its approving review is an ancestor.

The current base contains V2-026 Plans 26-27 planning merge
`3c3e119b706ea23b65518d1a460709d998fa313f`, but not their implementation and
approving-review merge. The planning merge is not a substitute for the
reviewed implementation dependency.

The coordinator must provide the exact reviewed dependency through
`V2_026_PLAN_26_REVIEWED_MERGE_SHA`. Before implementation and again before
merge, run:

```powershell
$reviewedPlan26Merge = $env:V2_026_PLAN_26_REVIEWED_MERGE_SHA
if ($reviewedPlan26Merge -cnotmatch '\A[0-9a-f]{40}\z') {
  throw 'V2_026_PLAN_26_REVIEWED_MERGE_SHA must be one lowercase 40-hex commit'
}
git cat-file -e "$reviewedPlan26Merge^{commit}"
if ($LASTEXITCODE -ne 0) { throw 'reviewed V2-026 dependency commit is absent' }
git merge-base --is-ancestor $reviewedPlan26Merge HEAD
if ($LASTEXITCODE -ne 0) { throw 'reviewed V2-026 dependency is not an ancestor' }
```

Record the V2-026 Plan 26 plan, implementation, Plan 27 approving-review, and
reviewed-merge SHAs in Plan 09 evidence. Inspect the reviewed merge and prove
that it contains the Plan 26 owned production/tests and the Plan 27 approving
ledger. An absent, unreviewed, incomplete, or non-ancestor dependency is
`BLOCKED_PREREQUISITE`, not permission to recreate its types locally.

## Accepted owner boundaries

- V2-026 owns
  `authstepup.ProtectedResourceRouteAuthorization`, its sealed snapshot,
  commercial target ID/parser/hash, expected-version binding, the injected
  `CommercialConfigurationTargetFactsSource` port, action
  `commercial_configuration_activate`, and capability
  `commercial.configuration.activate`.
- V2-039 owns the concrete PostgreSQL target-facts source, exact
  outlet/current-revision query and scan, commercial lock, current reader,
  append-only insert, activation transaction, audit, and durable response.
- V2-004 owns `CanonicalRequestHash`, `PostgresStore.BeginTx`,
  `LoadStoredReplayTx`, `CompleteStoredResponseTx`, and their record/replay
  invariants.
- V2-013 owns only its already accepted typed UI transport/port. It owns no
  SQL, capability, version allocator, idempotency logic, or backend runtime.
- V2-050 later composes the V2-039 source into the V2-026 mux and owns the
  route/OpenAPI/generated-client/runtime integration. Plan 09 leaves the port
  unwired.

## Exact owned files

Create:

- `services/core/internal/commercialconfig/step_up_target_source.go`
- `services/core/internal/commercialconfig/step_up_target_source_test.go`
- `services/core/internal/commercialconfig/step_up_target_source_integration_test.go`
- `services/core/internal/commercialconfig/activation.go`
- `services/core/internal/commercialconfig/activation_test.go`
- `services/core/internal/commercialconfig/activation_postgres.go`
- `services/core/internal/commercialconfig/activation_postgres_test.go`
- `services/core/internal/commercialconfig/activation_postgres_integration_test.go`

Make only the bounded query/validation/test amendments required by the target
source in:

- `services/core/internal/commercialconfig/reader.go`
- `services/core/internal/commercialconfig/reader_postgres.go`
- `services/core/internal/commercialconfig/reader_postgres_test.go`
- `services/core/internal/commercialconfig/reader_postgres_integration_test.go`

Preserve the accepted Plan 05 `Reader`, `NewTransactionReader`, and
`ReadCurrent` semantics for quote/admission consumers. No equivalent
outlet/revision SQL, scanner, constructor, or integration fixture may exist
outside `internal/commercialconfig`.

## Concrete target-facts source

Implement this exact constructor:

```go
func NewPostgresStepUpTargetFactsSource(
	database db.Beginner,
) authstepup.CommercialConfigurationTargetFactsSource
```

The source accepts the V2-026
`CommercialConfigurationTargetFactsLookup`, validates its complete
tenant/store/outlet scope through the existing `ReadCurrentQuery` validation
and safe-error authority, and enters `db.WithTenant` using the lookup tenant,
request, and actor. It owns one parameterized query that:

1. selects the outlet by exact `(tenant_id, store_id, outlet_id)`;
2. reads the greatest matching `commerce_configuration_revision.version`
   using descending version order and a one-row limit; and
3. preserves the distinction between an absent outlet and an existing outlet
   with no commercial revision.

The result contract is exact:

- no outlet row (`pgx.ErrNoRows`) returns `OutletExists: false` with zero scope
  and zero version;
- an existing outlet with no revision returns `OutletExists: true`, the exact
  returned tenant/store/outlet scope, and version zero;
- an existing outlet with revisions returns `OutletExists: true`, the exact
  returned scope, and the greatest revision version.

Scan the database version into signed `int64` first. Convert to `uint64` only
after proving it is non-negative. Negative, NULL/type, overflow/range, generic
scan, query, or returned-scope mismatch failures map to `ErrCurrentCorrupt` or
`ErrCurrentRead`; they never cross the V2-026 port as trusted facts. Errors and
evidence omit scope components, versions, SQL, DSNs, roles, and row values.

Unit and migrated-head integration tests must prove:

- outlet absent versus outlet existing with no revision/version zero;
- greatest version for the exact scope;
- independent tenant, store, and outlet mismatch rejection;
- negative signed value, NULL/type, overflow/range, and generic scan failure;
- same outlet UUID under another tenant cannot leak;
- cancellation, timeout, and database failure fail safely.

The integration test must execute through the production application/runtime
identity returned by `integrationdb.OpenMigratedHead`. It records and asserts
`session_user`, `current_user`, `rolsuper`, `rolbypassrls`, role membership,
owner, exact relation privileges, `relrowsecurity`, `relforcerowsecurity`, and
the exact tenant-policy shape for every queried relation. The exercised login
must be non-superuser, `NOBYPASSRLS`, unable to assume owner/migrator/admin
roles, and non-owner of the protected commercial relation. It must have only
the accepted privileges needed for the query. If the stricter accepted Plan
26 non-owner proof fails for either queried relation, stop for an
authority-owner repair; Plan 09 must not widen ACLs or weaken forced RLS.
Skipping, using an owner/migrator/admin pool, or proving only a synthetic role
blocks the slice.

## Exact activation API

Implement:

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

The future transport calls
`ProtectedRouteGuard.AuthorizeProtectedResourceRoute` exactly once and passes
the sealed authorization value directly. It must not pass a snapshot,
boolean, capability, tenant override, or reconstructed actor.

## Mandatory preflight before hash or database work

`Activate` synchronously performs all of these checks before
`CanonicalRequestHash`, `db.WithTenant`, `PostgresStore.BeginTx`, `LockScope`,
reader SQL, or insert SQL:

1. call `authorization.Snapshot()` and require `ok`;
2. canonicalize `command.Scope`, require
   `command.ExpectedVersion <= math.MaxInt64-1`, construct candidate `Facts`
   with the exact canonical scope, and set its server-owned version to
   `int64(command.ExpectedVersion) + 1`;
3. require action
   `authstepup.StepUpActionCommercialConfigurationActivate`, capability
   `commercial.configuration.activate`, non-empty actor identity, and actor
   type `authstepup.ActorTypeTenantMember`;
4. canonicalize the snapshot scope and require full tenant/store/outlet
   equality through `snapshot.Scope.Matches(facts.Scope)`;
5. recompute
   `authstepup.CommercialConfigurationTargetID(facts.Scope.StoreID,
   facts.Scope.OutletID)` and require exact target type
   `authstepup.CommercialConfigurationTargetType`, target ID, non-empty target
   hash, and `snapshot.ExpectedVersion == command.ExpectedVersion`;
6. run `facts.Validate()`, validate the opaque idempotency key, and require
   `command.RequestID` to be a UUID.

Failures in authorization, action/capability, actor, scope, target, hash, or
expected-version binding return the one no-detail
`auth.step_up_target_mismatch` outcome. Table tests independently alter
tenant, store, outlet, target type, target ID, target hash, action,
capability, actor type, and expected version and assert zero hash,
idempotency, tenant-transaction, lock, reader, writer, and product-audit
calls. Invalid facts, overflow, key, or request ID likewise perform zero
idempotency/database work.

## Exact V2-004 hash binding

Marshal this private canonical body, not transport bytes:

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

Then call:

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

The hash binds normalized method/path/query, canonical body, actor type/ID,
tenant, operation, idempotency scope, and verified target hash in the accepted
V2-004 order. `RequestID`, `CorrelationID`, and `ClientOperationID` are
correlation-only and excluded by V2-004. The idempotency key and raw step-up
token are never hash or authorization input.

## Exact transaction, begin, replay, and completion order

Only after successful preflight and hash creation may the service enter one
`db.WithTenant` transaction using `snapshot.Scope.TenantID`,
`command.RequestID`, and `snapshot.ActorID`. Its first stateful call is:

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

Leave `ExpiresAt` zero so the accepted store applies its 24-hour default. Then
handle exactly the five accepted outcomes:

1. `BeginKeyReuse` and `BeginInProgress`: return the established safe conflict
   and required safe idempotency-outcome audit; call no commercial lock, read,
   or insert.
2. `BeginReplay` and `BeginTerminalReplay`: call
   `LoadStoredReplayTx(ctx, tx, snapshot.Scope.TenantID,
   commercialConfigurationActivationIdempotencyScope,
   command.IdempotencyKey, requestHash)` and return only its verified stored
   status/body plus the safe replay audit; call no commercial lock, read, or
   insert.
3. `BeginStarted`: call `LockScope`; read current facts with
   `NewTransactionReader`; treat `ErrCurrentNotFound` as current version zero;
   safely compare the signed current version with expected version; insert
   exactly `current + 1`; write the canonical audit event; and call:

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

Any begin error or unknown outcome rolls back and fails unavailable. Any lock,
read, version conflict, insert, audit, response serialization, or completion
failure rolls back the same transaction. There is no update, upsert, scheduled
activation, in-process retry, second lock, caller TTL, or in-memory version
allocator.

The protected guard runs before idempotency. Every HTTP attempt, including an
identical replay attempt, therefore needs and consumes a fresh valid step-up
token. A consumed token fails before `BeginTx`; a fresh proof for the identical
verified target/request may reach `BeginReplay`. No generic middleware may
preempt or wrap this route a second time.

## Focused tests

Write failures first and prove:

- every preflight mismatch has zero downstream calls;
- exact hash field inclusion and correlation/raw-token exclusion;
- first activation uses expected version zero only for an existing outlet
  with no revision, then versions increase exactly by one;
- stale and concurrent same-scope claimants create no extra row;
- `BeginKeyReuse`, `BeginInProgress`, `BeginReplay`,
  `BeginTerminalReplay`, `BeginStarted`, begin error, and unknown outcome have
  the exact call order and product-SQL counters above;
- verified stored replay returns no second product insert;
- an already consumed token cannot reach `BeginTx`, while fresh proof may
  replay;
- audit and `CompleteStoredResponseTx` failures roll back the new revision;
- cancellation, timeout, ambiguous database failure, and corrupt current
  version fail closed without in-process retry;
- cross-tenant same-UUID access is blocked under the production runtime
  identity; and
- concurrency uses real connections, barriers, bounded contexts, and cleanup,
  never sleeps.

## Implementation order

1. Record and prove every dependency and revalidation ancestor.
2. Add failing target-source unit tests, then the smallest source/query/reader
   implementation.
3. Add failing production-identity integration tests and prove ACL/RLS and
   target-facts behavior.
4. Add failing activation preflight/hash/call-order unit tests.
5. Implement the minimum sealed-authorization consumer and V2-004 mapping.
6. Add failing transaction, replay, rollback, tenant-isolation, and concurrency
   integration tests, then the minimum append-only transaction.
7. Run focused gates and hand the scoped diff/evidence to Plan 10.

## Focused implementation verification

Run Go and repository gates through the one task-owned
`zapna-cloud-worker` lifecycle when Plan 09 is executed:

```sh
cd services/core
go test ./internal/commercialconfig -run '^(TestPostgresStepUpTargetFactsSource|TestActivation)' -count=1
ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/commercialconfig -run '^(TestPostgresStepUpTargetFactsSourceIntegration|TestActivationIntegration)$' -count=1
ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -race -tags=integration -p=1 ./internal/commercialconfig -run '^(TestPostgresStepUpTargetFactsSourceIntegration|TestActivationIntegration)$' -count=1
go vet ./internal/commercialconfig
cd ../..
corepack pnpm repo:spec
corepack pnpm repo:docs
```

Run locally:

```powershell
git diff --check
```

Record each exact command, exit, summary, artifact, dependency SHA, and final
worker status. Both integration commands must fail if the dedicated authority
cluster is absent or any selected test skips. An unavailable prerequisite,
fixture, worker, database, authorization seam, or atomic V2-004 seam blocks
implementation completion.
