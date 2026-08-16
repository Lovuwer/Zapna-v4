# V2-039 Plan 09: Authorized Operator Activation

## Purpose

Add V2-039-owned, append-only activation persistence for an authorized
operator. The eventual V2-013 operator surface is only an adapter; it does not
own the table, version allocation, lock, transaction, or write.

## Dependency gate

Do not implement this plan until all are true:

- fresh independent Plan 02, Plan 04, and Plan 06 verdicts are durably tied to
  immutable implementation commits
  `57ed21b0894ed96b97bf1e3ad332dd1044c5afa6`,
  `29999dea23bce220da00c1b60ebdd05f310ed93c`, and
  `3280e261131257b0e436a6c62aea4bd5f9b6079f`;
- V2-013's typed transport is present at merged implementation head
  `fc09820c73ea961cf9c3aed4b9757cf1e1b4d10e`, and a fresh independent
  implementation review is durably tied to that exact head;
- V2-026's capability and authorization entry point are present at merged
  implementation head `43512fdb4632e5626d816bc160d1b76e28a61909`,
  and fresh Plan 25 forensic and source-authority reviews are durably tied to
  that exact head;
- a focused V2-026-owned prerequisite plan has defined and implemented the
  commercial-configuration `TargetBindingResource` source with exact target
  identity and version semantics, explicitly covering first activation with
  caller `expected_version = 0` when no row exists and later-version
  activations; its independent forensic and source-authority reviews approve
  exact immutable implementation and contract heads, and its merge is an
  ancestor of the Plan 09 base; and
- the accepted V2-004 repository consumer contract is present through audit
  head `32c5991587face5d6f5eec7237ed6ab4e5e3c1a4`.

The implementation commits for Plans 01, 03, and 05 are merged, but repository
history contains no durable approval ledger for their paired Plans 02, 04, and
06 reviews. The review-plan verdict strings are templates, not evidence.
Therefore merged ancestry alone does not satisfy the first gate.

The implementation must import the exact review-clean constants and types
verbatim. Do
not invent a V2-039-local capability string, authorizer abstraction, principal
format, idempotency middleware, or HTTP contract. Absence of any prerequisite
is a hard execution blocker, not permission to scaffold around it.

The merged dependency provenance at revalidation base
`c15fcbcf394a1b346c7c696f1758027b16804220` is:

| Dependency | Final plan/audit head | Implementation head | Merge | Durable implementation review |
| --- | --- | --- | --- | --- |
| V2-013 typed transport | `31eb825faf163c6f9fde71f4e0086659195edfc5` | `fc09820c73ea961cf9c3aed4b9757cf1e1b4d10e` | `bc325934a95f8fba99ba58a052baaa89ad634535` | missing; fresh exact-head review required |
| V2-026 capability/authorization | `b3198751ee7ac2e2f9cdbc21f5e5a14567bea455` | `43512fdb4632e5626d816bc160d1b76e28a61909` | `5d305cc22ad0086953242a2d98e7c34e5b8353e3` | missing; fresh Plan 25 forensic and source-authority reviews required |
| V2-004 idempotency consumer contract | `32c5991587face5d6f5eec7237ed6ab4e5e3c1a4` | accepted retry/restart/fencing chain recorded by the audit | `2649e64de9f0cadaf46c9d37383986eae3cda831` | accepted repository consumer audit |

The focused V2-026 target-source prerequisite does not yet have accepted
immutable provenance. Do not dispatch Plan 09 until its owner records exact
plan, implementation, independent-review, and merge SHAs. Do not substitute
the existing action registration or target-binding enum for that missing
source contract.

Before implementation and again before merge, require:

```sh
git merge-base --is-ancestor <dependency-merge-sha> HEAD
```

for every dependency. Any absent, unreviewed, unpublished, or non-ancestor
dependency blocks Plan 09.

After these gates pass, execute Plan 09 and Plan 10 before the serialized
V2-050 route/OpenAPI/generated-client/runtime integration. A concrete
generated-client adapter is intentionally later and is not a Plan 09
prerequisite.

## Owned files

- `services/core/internal/commercialconfig/activation.go`
- `services/core/internal/commercialconfig/activation_test.go`
- `services/core/internal/commercialconfig/activation_postgres.go`
- `services/core/internal/commercialconfig/activation_postgres_test.go`
- `services/core/internal/commercialconfig/activation_postgres_integration_test.go`

The later V2-013 plan owns its adapter files and runtime composition. Shared
OpenAPI, generated clients, and runtime wiring are outside this plan.

## Transaction contract

Plan 09 accepts only the trusted authorization result produced under the
review-clean V2-026 prerequisite contract for its exact target binding, then
executes through the accepted V2-004 idempotency path. Plan 09 may validate
that handoff but must not construct, derive, hash, or reinterpret the V2-026
target identity or version. Inside one `db.WithTenant` transaction:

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
defined by the review-clean dependency. It must not accept a caller-supplied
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
   merge SHAs, including the focused V2-026 target-source prerequisite; prove
   every merge is an ancestor of `HEAD`; and record the exact imported
   authorization/idempotency contracts.
2. Add failing unit tests for authorization handoff, validation, and expected
   version behavior.
3. Add the minimum activation command/service in the deep module.
4. Add failing transaction and concurrency integration tests.
5. Implement the one append-only insert using the existing reader and lock.
6. Stop at the `commercialconfig` boundary and hand the reviewable Plan 09
   result to Plan 10. Do not add or modify any V2-013 adapter,
   V2-050 route/OpenAPI/client/runtime file, or dashboard file. After Plan 10
   approves, the serialized V2-050 lane runs; only afterward may V2-013 Plan 02
   add the concrete generated-client adapter.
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
git diff --cached --check
```

Stage only the intended V2-039 implementation files before the cached check.
Record exact commands, exits, summaries, dependency SHAs, worker
`TERMINATED` evidence, and staged-diff evidence. Stop if a dependency,
database fixture, worker, or atomic audit/idempotency seam is unavailable.
Both integration commands must fail if the dedicated cluster is absent or the
selected test skips. Plan 09 cannot be approved without successful worker
`repo:spec`/`repo:docs` and staged `git diff --cached --check` evidence.
