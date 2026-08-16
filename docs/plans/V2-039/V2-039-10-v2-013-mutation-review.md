# V2-039 Plan 10: Operator Activation Review

## Purpose

Independently prove that Plan 09 uses freshly reviewed authorization and the
accepted idempotency authority, preserves append-only commercial facts, and
fails atomically.

## Independent review split

After the V2-039 activation commit exists, the fresh Plans 02/04/06 verdicts
are durably tied to immutable commits `57ed21b0`, `29999dea`, and `3280e261`;
a fresh independent V2-013 implementation verdict is tied to exact head
`fc09820c`; fresh V2-026 Plan 25 forensic and source-authority verdicts are
tied to exact head `43512fdb`; a focused V2-026-owned
commercial-configuration `TargetBindingResource` source contract and
implementation are independently approved, merged, and recorded by exact
immutable plan/implementation/review/merge SHAs; and all exact prerequisite
merge commits remain ancestors, dispatch:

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

This review follows Plan 09 immediately and must finish review-clean before
the serialized V2-050 route/OpenAPI/generated-client/runtime lane starts.

## Mandatory checks

- Merged dependency provenance is exact, and V2-013/V2-026 implementation
  acceptance is established by fresh durable exact-head reviews: V2-013 plan
  `31eb825faf163c6f9fde71f4e0086659195edfc5`, implementation
  `fc09820c73ea961cf9c3aed4b9757cf1e1b4d10e`, merge
  `bc325934a95f8fba99ba58a052baaa89ad634535`; V2-026 plan
  `b3198751ee7ac2e2f9cdbc21f5e5a14567bea455`, implementation
  `43512fdb4632e5626d816bc160d1b76e28a61909`, merge
  `5d305cc22ad0086953242a2d98e7c34e5b8353e3`; and V2-004 consumer-audit head
  `32c5991587face5d6f5eec7237ed6ab4e5e3c1a4`, merge
  `2649e64de9f0cadaf46c9d37383986eae3cda831`. Exact imported
  authorization/idempotency types are recorded, and fresh ancestor checks pass
  before implementation and merge.
- Fresh independent Plans 02/04/06 verdicts cite the exact immutable
  implementation commits. A plan template, merge ancestry, or an unbound
  historical review statement does not satisfy this check.
- A fresh independent V2-013 implementation verdict cites exact head
  `fc09820c73ea961cf9c3aed4b9757cf1e1b4d10e`.
- Fresh V2-026 Plan 25 forensic security/tenant/step-up/expected-version and
  Terra source-authority verdicts cite exact head
  `43512fdb4632e5626d816bc160d1b76e28a61909`.
- The focused V2-026 prerequisite owns and implements the exact
  commercial-configuration resource target identity and version semantics,
  including first activation with caller `expected_version = 0` when no row
  exists and later versions. Independent forensic and source-authority
  verdicts cite its exact immutable heads and merge.
- Plan 09 consumes the trusted V2-026 authorization result and does not
  construct, derive, hash, reinterpret, or locally source the resource target.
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

Before approval, also require recorded successful worker evidence, run from
the repository root, for:

```sh
corepack pnpm repo:spec
corepack pnpm repo:docs
```

The worker must reach `TERMINATED`. Stage only the intended V2-039 files and
record successful `git diff --cached --check`; unstaged-only diff evidence is
not sufficient.

## Verdict and completion

Each reviewer returns `APPROVE_PLAN_09` or `BLOCK_PLAN_09`. Conditional
approval is a block. Reproduced P0-P2 findings return to the implementation
owner for minimum repair, fresh affected gates, and fresh independent review.

After both reviewers approve, record:

- implementation and review commit SHAs;
- exact dependency SHAs;
- focused commands, exits, and summaries;
- worker `repo:spec`/`repo:docs` exits, final `TERMINATED` state, and staged
  diff-check evidence;
- rollback and operational ownership.

This verdict approves only the declared Plan 09 scope. It is not permission to
add shared contracts, generated clients, runtime wiring, V2-048, or V2-068
changes. After approval, hand off to the serialized V2-050 integration lane;
do not start that lane before both Plan 10 reviewers approve.
