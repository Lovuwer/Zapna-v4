# V2-039 Plan 07: V2-068 Quote and Admission Handoff

## Purpose

Define the mandatory V2-039 consumer contract for the reconciled V2-068 plan.
This is a handoff plan only. Its implementation belongs to V2-068 and must not
be performed or committed under V2-039.

## Entry gate

Start only after:

- Plans 01-06 are review-clean;
- the V2-068 stale plan is reconciled against current main and
  `docs/plans/phase1-execution-program.md`;
- an authoritative applied-state audit records the environment disposition of
  the complete stale V2-068 migration history, especially
  `202607200068_v2_068_order_root.sql`;
- an accepted, source-hashed V2-068 reconciliation updates its global lock
  order to include V2-039 `LockScope` exactly once across every producer and
  consumer; and
- the accepted V2-004 atomic idempotency follow-up provides safe restart,
  prepared-commit, digest, successful-response completion, rollback, and
  ambiguous-replay behavior required by V2-068.

Record the exact V2-068 and V2-004 authority-contract, accepted-source,
review-head, and merge SHAs. Before implementation and again before merge,
prove each required dependency is present with:

```sh
git merge-base --is-ancestor <dependency-merge-sha> HEAD
```

Any absent, unreviewed, unpublished, or non-ancestor dependency blocks Plan 07.

## Mandatory ownership reconciliation

The V2-068 reconciliation must remove planned ownership of:

- its duplicate commercial-configuration table, indexes, triggers, RLS, ACL,
  fixtures, and migration;
- `orderroot_lock_commercial_revision` and every other V2-068 commercial-lock
  key or SQL expression;
- direct queries or writes to V2-039 persistence.

For every stale migration, record whether its exact bytes were never applied,
were applied only to disposable state, or reached any persistent/shared/CI/
staging/deployable environment. Any applied retained history requires an
explicit forward-only reconciliation before consumer work. V2-068 must not
edit, renumber, or pretend an applied migration never existed.

V2-039 remains sole owner of the three facts, their table, reader, activation
writer, and `LockScope`. V2-068 remains sole owner of calculations, quote and
admission orchestration, order/quote persistence, and the applied-version
snapshot on its records.

## Quote integration contract

In the reconciled V2-068 quote transaction:

1. acquire every lock in the accepted, source-hashed V2-068 global order;
2. call `commercialconfig.LockScope` at the single position chosen by that
   accepted V2-068 contract;
3. call `commercialconfig.NewTransactionReader(tx).ReadCurrent`;
4. calculate minimum-order and delivery-fee outcomes in paise;
5. persist the exact applied V2-039 version with the quote.

Pickup has zero delivery fee. Delivery is free when subtotal is greater than
or equal to the threshold. Minimum-order equality is admissible. Arithmetic
must reject overflow and never silently convert paise.

## Admission integration contract

In the reconciled V2-068 admission transaction, follow the same accepted
source-hashed V2-068 global order on every path and call the V2-039 lock once at
its accepted position. V2-039 does not prescribe a competing order.

After acquiring the commercial lock, read the current facts with the
transaction reader. Compare its version with the quote snapshot before
creating the order or children. A mismatch produces the stable V2-068 stale
quote/admission outcome and rolls back all writes. Same-key replay must traverse
the real V2-004 middleware and return the stored outcome.

V2-068 chooses the placement of the V2-039 lock in its transaction; it may not
reimplement that lock.

## Required V2-068 tests

- pickup, threshold equality, minimum equality, below-minimum, and overflow;
- quote snapshots the exact V2-039 version;
- activation concurrent with quote cannot produce mixed facts/version;
- activation between quote and admission yields the stable stale result and
  no order/children;
- replay returns the stored result without duplicate writes;
- successful response completion is atomic with durable writes;
- rollback leaves no durable success response;
- an ambiguous outcome replays through the accepted V2-004 digest/restart
  contract without a second mutation;
- quote records and responses contain no promotion/coupon adjustment, field,
  redemption, or execution path;
- lock-order tests use real connections, barriers, deadlines, and cleanup.

Use the strict Plan 01 fixture for happy-path values. Do not add shared
OpenAPI, generated clients, HTTP wiring, V2-048, promotion logic, or a second
commercial fixture. Seed persisted revisions only through the
integration-tagged V2-039-owned
`internal/testsupport/commercialconfigtest.SeedRevision`; V2-068 tests contain
no commercial-table SQL.

## Completion evidence

The reconciled V2-068 plan must name its exact owning quote and admission
implementation/review checkpoints, complete stale-history disposition,
accepted source-hashed global lock order, accepted V2-004 atomic-idempotency
contract, exact dependency SHAs with successful ancestor checks, focused
worker commands, and rollback behavior. Plan 08 reviews that evidence; no
V2-039 production file is changed by Plans 07-08.
