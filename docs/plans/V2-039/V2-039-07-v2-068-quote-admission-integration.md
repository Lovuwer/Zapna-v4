# V2-039 Plan 07: V2-068 Quote and Admission Handoff

> **Deferred handoff, not an implementation slice:** V2-039 owns no
> `orderroot` file. The V2-068 owner must amend and execute existing V2-068
> Plans 05/06 and 09/10 through router Waves 3 and 4.

## Ownership and router position

V2-068 is the sole quote/admission authority. It decides minimum-subtotal
admission, delivery fee/free delivery, and pickup zero fee, then snapshots the
applied V2-039 revision version. V2-039 supplies immutable facts and one reader.

Route this handoff only after all Wave 2 rows in
`docs/plans/phase1-dependency-wave-router.md` are merged. Specifically:

- amend V2-068 Plan 05 and its paired Plan 06 review in router Wave 3;
- execute V2-068 Plans 07/08 at their unchanged router-owned stock checkpoint
  after Plan 06 and before Wave 4; this V2-039 handoff makes no amendment to
  those plans;
- amend V2-068 Plan 09 and its paired Plan 10 review in router Wave 4;
- preserve every other router prerequisite for those waves, including V2-014,
  V2-067, V2-071, V2-038, V2-025, V2-024, and the V2-004 follow-up.

Do not create a new V2-039 integration commit or bypass those existing plan/file
reservations.

Required skills for the V2-068 amendment owner: `writing-plans`,
`codebase-design`, Ponytail `full`, `domain-modeling`, `golang-database`,
`golang-security`, `golang-testing`, `zapna-paise-discipline`,
`zapna-with-tenant`, `review-failure-invariants`, and
`verification-before-completion`.

## Mandatory migration reconciliation before amendment

The unmerged V2-068 migration currently duplicates
`commerce_configuration_revision`. Before the V2-068 owner edits its source:

1. audit every persistent, shared, CI, staging, and deployable database for that
   exact migration;
2. if it was never applied, amend V2-068 Plan 03/file ownership so the V2-068
   owner removes only the duplicate table, indexes, constraints, immutable
   trigger, RLS policy, and ACL statements;
3. preserve V2-068-owned `orderroot_lock_commercial_revision` and order-root
   DDL;
4. if it was applied anywhere persistent or deployable, stop and publish an
   accepted forward-reconciliation plan—never rewrite applied history.

The audit and resulting source decision become inputs to V2-068's existing
Plan 04 schema review. Unmerged V2-068 source is evidence, not a dependency of
V2-039.

## Exact amendment to V2-068 Plans 05/06

The V2-068 owner adds these requirements to its existing quote slice, which
already exclusively owns `orderroot/quote*.go`:

1. In the accepted quote transaction and lock order, acquire
   `orderroot_lock_commercial_revision(tenant, store, outlet)`.
2. Construct `commercialconfig.NewTransactionReader(tx)` and read the exact
   tenant/store/outlet facts in that same transaction.
3. Reject subtotal below `minimum_order_subtotal_paise`.
4. For pickup, apply zero delivery fee unconditionally.
5. For delivery, apply zero when subtotal is at or above
   `free_delivery_subtotal_threshold_paise`; otherwise apply
   `delivery_fee_paise`.
6. Persist the exact `Facts.Version` in the quote snapshot.
7. Missing or invalid configuration fails closed through V2-068's bounded
   accepted error contract with zero quote write.

V2-068 must not query `commerce_configuration_revision` directly or copy its
validation. No lock is held over provider/network calls. All arithmetic remains
checked `catalog.Paise`; no promotion, discount, tax, handling, tip, surge, or
personalized-price branch is added.

Amend Plan 05 RED/GREEN tasks to consume
`commercialconfig/testdata/v2_039_commercial_configuration_cases.json` and
prove:

- pickup below threshold applies zero fee;
- delivery below threshold applies configured fee;
- delivery at threshold applies zero;
- subtotal equal to minimum is admissible;
- quote snapshots version 1 and then version 2 after activation;
- missing configuration creates no quote;
- activation versus quote uses two connections and barrier channels, not
  sleeps, and returns one coherent revision/version.

Amend Plan 06 so independent Luna review covers paise boundaries, plan
executability, lock order, fixture reuse, fail-closed behavior, and absence of
direct table access.

## Exact amendment to V2-068 Plans 09/10

The V2-068 owner adds these requirements to its existing atomic-admission slice,
which already exclusively owns `orderroot/admission*.go` and places its
transaction/SQL orchestration in `orderroot/postgres.go` and
`orderroot/postgres_test.go`. Apply the amendment inside those existing V2-068
file reservations; re-resolve the names against the landed V2-068 checkpoint
before editing and stop on an ownership conflict:

1. Follow the accepted idempotency and quote/cart lock order.
2. Acquire the same commercial advisory lock.
3. Read current facts through `NewTransactionReader(tx)`.
4. Compare current `Facts.Version` to the quote snapshot.
5. When equal, continue existing admission without recomputing the quote.
6. When different, commit V2-068's one stale/refreshed-quote outcome and no
   order, booking, stock commitment, or cart consumption.

The stale outcome follows existing V2-068 same-key replay and no-chain
semantics. V2-039 owns neither the replacement quote nor its bytes.

Amend Plan 09 RED/GREEN tasks to prove, with barrier channels and real separate
connections:

- activation versus admission in both lock directions;
- the `postgres.go` transaction trace acquires the V2-068 commercial lock before
  the transaction-bound reader and before any admission child write;
- changed revision never admits an order under stale facts;
- same-key stale replay traverses real V2-004 middleware and returns identical
  bytes with one replacement and no chain;
- no configuration fails closed with zero order-side writes;
- no direct configuration-table SQL exists in `orderroot`.

Amend Plan 10 so distinct Luna reviewers cover concurrency/idempotency and
paise/failure behavior, including plan executability. Terra separately checks
source authority and dependency direction.

## Retry, rollback, observability, and routed verification

The amendments retain V2-068's no in-process retry rule for `40001`, `40P01`,
ambiguous commit, cancellation, and domain outcomes. Roll back when possible;
online same-key replay owns recovery.

Use V2-068's bounded quote/admission outcome telemetry. Add only already-owned
bounded reason codes for configuration missing/changed. Never label or log
tenant, outlet, revision, subtotal, or fee. Rollback disables the V2-068
consumer while retaining every V2-039 fact.

Insert these focused commands into V2-068 Plans 05/09 and execute them only
through `zapna-cloud-worker` at their router checkpoints:

```sh
go test ./services/core/internal/orderroot -run '^TestQuote.*Commercial' -count=1
go test ./services/core/internal/orderroot -run '^TestAdmission.*Commercial' -count=1
go test ./services/core/internal/orderroot -run '^Test.*Commercial.*Concurrent' -count=1
go test -race ./services/core/internal/orderroot -run '^Test.*Commercial' -count=1
go vet ./services/core/internal/orderroot
git diff --check
```

Record evidence and commit under the existing V2-068 Plan 05 and Plan 09
checkpoints. Plan 07 creates no separate implementation commit.
