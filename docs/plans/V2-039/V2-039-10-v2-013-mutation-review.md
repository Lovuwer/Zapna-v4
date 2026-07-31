# V2-039 Plan 10: Commercial Configuration Activation Review

## Purpose

Independently decide whether Plan 09 faithfully consumes the accepted V2-026
sealed authorization and V2-004 idempotency seams, owns the concrete
commercial target source, preserves append-only tenant isolation, and fails
atomically.

This is an implementation-review verdict for the declared Plan 09 scope. It
is not production-readiness approval and does not authorize V2-050 runtime
wiring or a V2-013 concrete adapter.

## Sole independent reviewer

Use exactly one independent `gpt-5.6-luna` reviewer at reasoning effort
`max`. The reviewer is read-only and did not implement Plan 09. Give it:

- the V2-039 spec, Plan 00, Plan 09, and this review plan;
- V2-026 Plans 26-27 and the exact reviewed implementation merge;
- accepted V2-013 Plan 01 and V2-004 authority/idempotency sources;
- current base, dependency/revalidation/implementation SHAs;
- the complete scoped diff; and
- the fresh Plan 09 verification ledger.

Do not split this review across models. If a reproduced P0-P2 finding is
repaired, rerun affected gates and return the repaired surface to the same sole
reviewer for a fresh verdict.

## Review prerequisites

Before review begins, prove and record:

1. the accepted Plans 09-10 revalidation merge is an ancestor;
2. V2-013 reviewed transport merge
   `bc325934a95f8fba99ba58a052baaa89ad634535` is an ancestor;
3. V2-004 audit merge
   `2649e64de9f0cadaf46c9d37383986eae3cda831` is an ancestor;
4. the coordinator-supplied
   `V2_026_PLAN_26_REVIEWED_MERGE_SHA` is one lowercase 40-hex commit, contains
   the accepted Plan 26 implementation plus Plan 27 approving Luna-max review,
   and is an ancestor; and
5. the Plan 09 implementation commit and every required focused-verification
   result exist.

The V2-026 Plans 26-27 planning merge
`3c3e119b706ea23b65518d1a460709d998fa313f` alone does not satisfy item 4.
Missing or non-ancestor evidence returns `BLOCK_PLAN_09`.

## Mandatory source and ownership checks

- The only new production/test paths are the eight Plan 09 create paths and
  the four bounded reader amendments enumerated in Plan 09.
- V2-026 remains the sole owner of the sealed authorization, target parser/ID/
  hash, expected-version binding, target-facts port, action, and capability.
- V2-039 remains the sole owner of the concrete Postgres source/query/scan,
  commercial lock/reader/insert, activation transaction, audit, and durable
  response.
- V2-013 remains a thin typed transport/port and contains no SQL, capability,
  idempotency, version allocation, direct runtime, or persistence logic.
- V2-050 alone remains the future source-mux/route/OpenAPI/generated-client/
  runtime composition owner.
- No duplicate outlet/revision query, Postgres constructor, migration,
  authority row, current-pointer table, seed, default, trigger, repair SQL,
  middleware, or generic authorizer was introduced.

## Mandatory target-source checks

- `NewPostgresStepUpTargetFactsSource(db.Beginner)` returns the exact V2-026
  `CommercialConfigurationTargetFactsSource` port and uses `db.WithTenant`
  with lookup tenant/request/actor.
- One exact-scope query distinguishes outlet absence from an existing outlet
  with no revision and returns the greatest revision otherwise.
- The returned tenant, store, and outlet all equal the requested canonical
  scope. Cross-tenant reuse of the same UUIDs cannot leak.
- The database version is scanned into signed `int64`; only a proven
  non-negative value becomes `uint64`.
- Negative, NULL/type, overflow/range, scan, query, cancellation, timeout,
  database, and returned-scope failures map safely to `ErrCurrentCorrupt` or
  `ErrCurrentRead`.
- The production application/runtime login is the exercised identity. Evidence
  includes session/current users, superuser and bypass flags, membership,
  owners, exact privileges, RLS/FORCE-RLS, and exact tenant policies for every
  queried relation. Owner/migrator/admin or skipped execution blocks approval.
  A failure of the accepted non-owner requirement blocks for an owning
  authority repair; Plan 09 may not widen privileges or weaken RLS.
- Existing Plan 05 reader/quote semantics are unchanged.

## Mandatory authorization and hash checks

- `Activate` accepts only
  `authstepup.ProtectedResourceRouteAuthorization` plus the exact
  `ActivationCommand`.
- Snapshot validity, canonical command facts, safe
  `ExpectedVersion <= math.MaxInt64-1`, exact action/capability, tenant-member
  actor, full tenant/store/outlet equality, recomputed target type/ID,
  non-empty verified target hash, equal expected version, fact validation,
  idempotency key, and UUID request ID all precede hash and database work.
- Each forged or cross-scope case maps to the one no-detail target-mismatch
  outcome and has zero hash/idempotency/transaction/lock/read/write/product
  audit calls.
- The private hash body binds store, outlet, expected version, and all three
  paise facts.
- `HashInput` uses POST,
  `/v1/operator/commercial-configuration/activations`, empty raw query,
  snapshot actor type/ID and tenant, operation
  `activateCommercialConfiguration`, scope
  `commercial.configuration.activate.v1`, replay evidence
  `snapshot.TargetHash`, and command request ID.
- Correlation/client-operation IDs, the idempotency key, and raw step-up token
  are not authority or hash input.

## Mandatory transaction and failure checks

- The order is preflight, canonical hash, `db.WithTenant`,
  `PostgresStore.BeginTx`, and only then any V2-039 lock/read/write.
- `BeginKeyReuse` and `BeginInProgress` produce the established conflict/safe
  audit and zero product SQL.
- `BeginReplay` and `BeginTerminalReplay` call
  `LoadStoredReplayTx` and return only its verified stored response/safe audit
  with zero product SQL.
- Only `BeginStarted` locks, reads, compares expected version, inserts
  `current + 1`, audits, and calls `CompleteStoredResponseTx` in the same
  transaction with `AttemptID: begin.Record.RequestID`.
- Any begin error/unknown outcome or lock/read/insert/audit/completion failure
  rolls back and fails closed. There is no update, upsert, scheduled
  activation, second lock, in-process retry, caller TTL, or in-memory version.
- Guard-before-idempotency is preserved: every attempt requires fresh proof,
  a consumed token never reaches `BeginTx`, and fresh proof for an identical
  verified request may replay without a second insert.
- Concurrency tests use real connections, barriers, bounded contexts, and
  cleanup rather than sleeps.
- Errors, logs, audit, and evidence omit tokens, keys, DSNs, raw scope IDs,
  row values, and unnecessary paise values.

## Focused reproductions

The sole reviewer reuses the complete implementation ledger and runs only
focused reproductions needed to prove a material concern. When Plan 09 is
executed, the implementation owner must already have recorded these worker
commands:

```sh
cd services/core
go test ./internal/commercialconfig -run '^(TestPostgresStepUpTargetFactsSource|TestActivation)' -count=1
ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -v -tags=integration -p=1 ./internal/commercialconfig -run '^(TestPostgresStepUpTargetFactsSourceIntegration|TestActivationIntegration)$' -count=1
ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -race -tags=integration -p=1 ./internal/commercialconfig -run '^(TestPostgresStepUpTargetFactsSourceIntegration|TestActivationIntegration)$' -count=1
go vet ./internal/commercialconfig
```

Integration selections must fail if the authority cluster is absent or a test
skips. The reviewer records every focused reproduction command, exit, and
result, without rerunning unrelated full suites.

## Verdict and handoff

Return exactly one verdict:

- `APPROVE_PLAN_09`; or
- `BLOCK_PLAN_09`.

Conditional approval is `BLOCK_PLAN_09`. Findings state severity, exact
file/line, failure class, violated invariant, reproduction/direct proof, and
minimum correction. The owner must reproduce or prove P0-P2 findings before
repair.

After approval, record the implementation and review SHAs, all prerequisite
SHAs, commands/exits/summaries, artifacts, rollback ownership, and worker
termination. V2-050 remains separately blocked until both the accepted V2-026
Plan 26/27 reviewed merge and the approved V2-039 Plan 09/10 merge are
ancestors. Only after serialized V2-050 generation/composition may V2-013 add
and independently review its concrete generated-client adapter.

Production verdict remains `BLOCK_NOT_PRODUCTION_READY`.
