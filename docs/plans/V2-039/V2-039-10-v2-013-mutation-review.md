# V2-039 Plan 10: Operator Activation Review

## Purpose

Independently prove that Plan 09 uses accepted authorization and idempotency
authority, preserves append-only commercial facts, and fails atomically.

## Independent review split

After the V2-039 activation commit and the accepted V2-013 Plan 01 typed
port/transport contract exist, dispatch:

- `codex-auto-review` `xhigh`: expected-version concurrency, lock reuse,
  idempotent replay, audit/response failure rollback, RLS, and evidence
  quality. This is the queue-approved forensic equivalent because Luna is not
  callable.
- Terra `xhigh`: V2-013/V2-026/V2-004 source authority, capability ownership,
  typed-port/deep-module boundary, and absence of duplicate persistence.

The concrete generated-client adapter is intentionally not a prerequisite:
V2-050 generation occurs later and V2-013 Plan 02 implements that adapter
afterward. V2-013 Plan 03 independently reviews the concrete adapter against
this accepted transport contract.

## Mandatory checks

- Accepted dependency authority-contract, accepted-source, review-head, and
  merge SHAs plus exact imported authorization/idempotency types are recorded;
  fresh ancestor checks pass before implementation and merge.
- No locally invented capability, authorizer, principal, middleware, HTTP
  contract, or runtime composition exists.
- Authorization and canonical-scope validation precede idempotency/database
  access.
- V2-039 owns the lock, reader, expected-version check, insert, and transaction.
- The V2-013 typed port/transport contract is thin and owns no SQL or version
  allocation; the later concrete generated adapter remains within that
  contract.
- First activation, sequential activation, stale claimant, concurrent claimant,
  replay, audit failure, response failure, and cross-tenant cases are covered.
- The implementation inserts one immediate version and never updates, retries,
  schedules, or upserts.
- Errors and evidence omit secrets, connection strings, and unnecessary
  commercial fact values.
- Every Plan 09 command is runnable from its stated working directory.

Focused reproductions run through the worker only:

```sh
cd services/core
go test ./internal/commercialconfig -run '^TestActivation' -count=1
ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/commercialconfig -run '^TestActivationIntegration$' -count=1
ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -race -tags=integration -p=1 ./internal/commercialconfig -run '^TestActivationIntegration$' -count=1
```

Both integration commands must fail if the dedicated cluster is absent or the
selected test skips.

## Verdict and completion

Each reviewer returns `APPROVE_PLAN_09` or `BLOCK_PLAN_09`. Conditional
approval is a block. Reproduced P0-P2 findings return to the implementation
owner for minimum repair, fresh affected gates, and fresh independent review.

After both reviewers approve, record:

- implementation and review commit SHAs;
- exact dependency SHAs;
- focused commands, exits, and summaries;
- worker termination evidence;
- rollback and operational ownership.

This verdict approves only the declared Plan 09 scope. It is not permission to
add shared contracts, generated clients, runtime wiring, V2-048, or V2-068
changes.
