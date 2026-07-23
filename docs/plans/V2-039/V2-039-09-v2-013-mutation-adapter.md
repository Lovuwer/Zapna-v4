# V2-039 Plan 09: Later V2-013 Operator Mutation Adapter

> **Deferred and blocked:** this plan creates no HTTP or UI and is not part of
> the V2-039 implementation tranche.

## Ownership and prerequisites

V2-013 later owns the operator mutation adapter that appends V2-039 facts.
V2-039 continues to own the facts, table, and reader. V2-068 owns the advisory
lock function. The adapter must not invent a second lock or mutate a quote.

Do not start until:

1. V2-039 Plans 01-06 are merged and review-clean;
2. V2-004 migration-authority, idempotency, and audit remediation is merged and
   verified;
3. V2-068's `orderroot_lock_commercial_revision` is merged and verified;
4. an accepted V2-013 implementation plan names this adapter;
5. V2-026 publishes and merges
   `authz.CapabilityOperatorCommercialConfigurationWrite` with wire value
   `operator.commercial_configuration.write` and the trusted scoped operator
   authorizer described below.

The stale legacy `platform.config.pricing.write` and every promotion/coupon
capability are forbidden. They do not authorize this adapter. Until V2-026 and
V2-013 accept and merge the exact capability and authorizer above, this plan is
blocked; Plan 09 does not edit the central registry.

Required skills: `writing-plans`, `codebase-design`, Ponytail `full`,
`domain-modeling`, `golang-database`, `golang-security`, `golang-testing`,
`zapna-paise-discipline`, `zapna-with-tenant`,
`review-failure-invariants`, and `verification-before-completion`.

## Later-owned files

Create only:

- `services/core/internal/commercialconfig/operator_mutation.go`
- `services/core/internal/commercialconfig/operator_mutation_test.go`
- `services/core/internal/commercialconfig/operator_mutation_postgres.go`
- `services/core/internal/commercialconfig/operator_mutation_postgres_test.go`
- `services/core/internal/commercialconfig/operator_mutation_postgres_integration_test.go`

Do not edit V2-039 reader/facts/SQL, V2-068 `orderroot`, V2-013 HTTP/UI,
OpenAPI, generated clients, SQLC output, capability registry, or central runtime
wiring in this plan.

## Exact command and result

The adapter is constructed with the V2-026-owned trusted authorizer:

```go
type ActivationAuthorizer interface {
    AuthorizeCommercialConfigurationActivation(
        context.Context,
        authz.Actor,
        tenantscope.Scope,
    ) (authz.Decision, error)
}
```

The input `authz.Actor` must come from the canonical authenticated V2-026
snapshot. The authorizer requires the exact commercial-configuration capability
and exact tenant/store/outlet operator assignment. It fails closed on expired,
missing, stale, ambiguous, or cross-outlet authority. The adapter accepts no
caller-supplied authorization boolean, display role, capability string, tenant
header, or precomputed `Allowed` flag.

The private adapter accepts a complete replacement revision:

```go
type ActivateCommand struct {
    Actor                              authz.Actor
    Scope                              tenantscope.Scope
    RequestID                          string
    ActorID                            string
    IdempotencyKey                     string
    IdempotencyFingerprint             [32]byte
    ExpectedVersion                    uint64
    MinimumOrderSubtotalPaise          Paise
    DeliveryFeePaise                   Paise
    FreeDeliverySubtotalThresholdPaise Paise
}

type ActivateResult struct {
    Facts Facts
}
```

The first activation requires `ExpectedVersion == 0` and inserts version 1.
Every later activation requires the current version and inserts
`ExpectedVersion + 1`. The caller cannot supply a version, effective time,
tenant context, audit event, SQL, or partial patch. `effective_at` and
`created_at` come from the same database `statement_timestamp()` inside the
transaction.

Validate canonical scope, bounded request/actor/idempotency coordinates,
fingerprint, paise facts, and `ExpectedVersion < math.MaxInt64` before opening
the transaction so `ExpectedVersion + 1` fits PostgreSQL `BIGINT`. Use the
accepted V2-004 stable validation/idempotency error contract. Never echo fact
values.

After structural validation and before idempotency or any database call, invoke
the injected trusted authorizer. A denied decision returns stable
`auth.capability_denied`; authorizer unavailability fails closed with the
accepted auth dependency error. Neither path opens a transaction. The adapter
uses the actor ID from the trusted actor snapshot and rejects a different
caller-supplied `ActorID`.

## Transaction and advisory-lock order

Only after successful trusted authorization, one database transaction executes:

1. enter the real V2-004 idempotency boundary and validate fingerprint/replay;
2. apply `db.WithTenant` with canonical scope, request, and actor;
3. acquire `orderroot_lock_commercial_revision(tenant, store, outlet)`;
4. read the current version through
   `commercialconfig.NewTransactionReader(tx)`;
5. treat not-found as current version 0 only for first activation;
6. compare current to `ExpectedVersion`; on mismatch, persist the accepted
   bounded conflict response through V2-004 and make no fact/audit write;
7. insert the complete next immutable revision with immediate database time;
8. append the V2-004 audit record with bounded event
   `operator.commercial_configuration.activated`, scope coordinates, old/new
   versions, and no paise values;
9. store the sealed idempotency success response;
10. commit and only then expose success bytes.

The lock order is identical to V2-068's commercial seam. No `UPDATE`, `DELETE`,
upsert, current-pointer write, or `MAX(version)+1` outside the lock is allowed.
The adapter performs no quote recalculation and no provider/network call.

Audit failure, idempotency completion failure, insert failure, cancellation,
serialization/deadlock, and ambiguous commit expose no success and roll back
when possible. Do not retry in process. The operator must replay online with
the same key; a changed fingerprint is rejected.

## RED/GREEN tasks

1. **RED — validation before transaction.** Table-test invalid scope, each
   paise invariant, missing idempotency coordinates, and max expected version.
   Assert zero database calls, then add one validation branch per GREEN.
2. **RED — trusted authorization.** Using the accepted V2-026 authorizer, prove
   exact capability plus exact outlet assignment allows the command. Missing
   capability, display-role-only, expired snapshot, tenant mismatch, store
   mismatch, outlet mismatch, and authorizer failure return the accepted stable
   error with zero idempotency/database calls. A fake boolean or caller
   capability string cannot be passed to the API.
3. **RED — first activation.** With no row and expected 0, assert one version-1
   row with database time, one audit row, sealed success, and returned facts.
4. **RED — next activation.** Seed version 1, expected 1, and assert one version
   2 while version 1 remains byte-for-byte unchanged.
5. **RED — stale expected version.** Assert bounded conflict, zero new facts,
   zero activation audit, and sealed replay of the conflict.
6. **RED — same-key replay and fingerprint conflict.** Run through real V2-004
   middleware; identical replay returns identical bytes and one revision.
   Changed fingerprint is rejected and writes nothing.
7. **RED — concurrent activations.** Use two connections and barriers. Two
   different keys with expected version N serialize on the V2-068 lock; exactly
   one inserts N+1 and one returns conflict. No duplicate/gap appears.
8. **RED — mutation versus quote/admission.** In the V2-068 integration test
   surface, barrier both lock directions and prove the behavior specified by
   Plan 07. This is a cross-plan acceptance test; do not copy quote logic here.
9. **RED — rollback matrix.** Inject failure after lock, insert, audit,
   idempotency completion, and commit. Before each next injection point, assert
   fact/audit/idempotency atomicity for the previous one.
10. **GREEN — negative architecture check.** Confirm no HTTP/UI, partial patch,
   generic config, scheduling, promotion, direct quote write, new lock
   function, or in-process retry.

All concurrency tests use barrier channels, real separate connections, bounded
timeouts, and leak cleanup. Sleeps are forbidden.

## Observability, rollback, and verification

Emit only existing bounded mutation outcome categories: success, validation,
version conflict, authorization, idempotency conflict, dependency failure, and
transaction failure. Do not label or log tenant/outlet, keys, versions, or
paise values. The audit record is the durable operator trail.

Rollback disables the later mutation entry point and retains every revision.
Repair bad accepted data only with another validated immutable revision.

Run through `zapna-cloud-worker`:

```sh
go test ./services/core/internal/commercialconfig -run '^TestActivate' -count=1
go test ./services/core/internal/commercialconfig -run '^TestActivatePostgresIntegration/' -count=1
go test -race ./services/core/internal/commercialconfig -run '^TestActivate.*Concurrent' -count=1
go vet ./services/core/internal/commercialconfig
git diff --check
```

Record exact commands, exits, summaries, and artifacts. Commit only the five
owned files:

```sh
git commit -m "feat(v2-013): activate commercial revisions"
```

Do not merge until Plan 10 has no valid P0-P2 finding.
