# V2-039 Plan 09: Authorized Operator Activation

## Purpose

Add V2-039-owned, append-only activation persistence for an authorized
operator. The eventual V2-013 operator surface is only an adapter; it does not
own the table, version allocation, lock, transaction, or write.

## Dependency gate

Do not implement this plan until all are true:

- Plans 01-06 are review-clean;
- V2-013 has an accepted plan naming the operator transport and exact
  capability;
- V2-026 has an accepted authorization type/entry point for that capability;
- any required V2-004 mutation-idempotency follow-up is accepted.

The implementation must import the accepted constants and types verbatim. Do
not invent a V2-039-local capability string, authorizer abstraction, principal
format, idempotency middleware, or HTTP contract. Absence of any prerequisite
is a hard execution blocker, not permission to scaffold around it.

Record exact authority-contract, accepted-source, review-head, and merge SHAs
for V2-013, V2-026, and the required V2-004 follow-up. Before implementation
and again before merge, require:

```sh
git merge-base --is-ancestor <dependency-merge-sha> HEAD
```

for every dependency. Any absent, unreviewed, unpublished, or non-ancestor
dependency blocks Plan 09.

## Owned files

- `services/core/internal/commercialconfig/activation.go`
- `services/core/internal/commercialconfig/activation_test.go`
- `services/core/internal/commercialconfig/activation_postgres.go`
- `services/core/internal/commercialconfig/activation_postgres_test.go`
- `services/core/internal/commercialconfig/activation_postgres_integration_test.go`

The later V2-013 plan owns its adapter files and runtime composition. Shared
OpenAPI, generated clients, and runtime wiring are outside this plan.

## Transaction contract

After the accepted V2-013/V2-026 adapter authorizes the exact capability and
validates canonical scope, execute through the accepted V2-004 idempotency
path. Inside one `db.WithTenant` transaction:

1. call V2-039 `LockScope`;
2. read the current version with `NewTransactionReader`;
3. require the caller's expected version (`0` only when no row exists);
4. validate all three facts with the Plan 01 constructor;
5. insert exactly one row at `current version + 1`, using database statement
   time as activation time;
6. write the existing canonical audit event and idempotency response in the
   same transaction.

There is no `UPDATE`, scheduled activation, automatic retry, upsert, in-memory
version allocator, or second lock. Unique/conflict errors map to one stable
concurrent-change outcome. Authorization and malformed input fail before
idempotency or database access. Any audit or response-write failure rolls back
the inserted version.

The activation service accepts only the exact trusted authorization result
defined by the accepted dependency. It must not accept a caller-supplied
boolean, capability string, tenant override, or unverified actor identifier.

## Tests

Write focused failures first:

- unauthorized/wrong-scope requests perform no idempotency or database work;
- invalid facts and expected versions fail before insert;
- first activation requires expected version `0`;
- successful activation writes version `1`, then the next version exactly;
- stale expected version creates no row;
- concurrent same-scope activations serialize and only one expected-version
  claimant succeeds;
- audit failure and stored-response failure roll back the new row;
- same-key replay returns the stored response without a second version;
- cross-tenant reads/writes remain blocked by the runtime role.

Use real connections, barriers, bounded contexts, and cleanup for concurrency.
Do not prove ordering with sleeps.

## Implementation order

1. Record all required authority-contract, accepted-source, review-head, and
   merge SHAs; prove every merge is an ancestor of `HEAD`; and record the exact
   imported authorization/idempotency contracts.
2. Add failing unit tests for authorization handoff, validation, and expected
   version behavior.
3. Add the minimum activation command/service in the deep module.
4. Add failing transaction and concurrency integration tests.
5. Implement the one append-only insert using the existing reader and lock.
6. Add the thin V2-013 adapter only in its owning plan.
7. Run focused verification and commit the V2-039 files separately.

## Focused verification

Run Go and pnpm commands through `zapna-cloud-worker` only:

```sh
cd services/core
go test ./internal/commercialconfig -run '^TestActivation' -count=1
ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/commercialconfig -run '^TestActivationIntegration$' -count=1
ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -race -tags=integration -p=1 ./internal/commercialconfig -run '^TestActivationIntegration$' -count=1
go vet ./internal/commercialconfig
cd ../..
corepack pnpm repo:spec
corepack pnpm repo:docs
```

Run locally:

```sh
git diff --check
```

Record exact commands, exits, summaries, and dependency SHAs. Stop if a
dependency, database fixture, worker, or atomic audit/idempotency seam is
unavailable. Both integration commands must fail if the dedicated cluster is
absent or the selected test skips.
