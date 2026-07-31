# V2-039 Plans 09-10 Current Revalidation

Revalidation baseline:
`9856281cb5188a2b932171893f9e6dd9feb0fefb`

Scope: planning/docs only. No production code, cloud worker, database, Go,
Docker, pnpm, staging, Git staging, or commit action is authorized by this
revalidation.

## Result

Plans 00, 09, and 10 required material repair. They now freeze the exact
V2-026/V2-039/V2-004/V2-050/V2-013 owner seams, concrete Plan 09 source/query
paths, sealed authorization checks, transaction order, and sole independent
review route.

The plan set is ready to merge as planning authority, but Plan 09 is not ready
to execute at this base. V2-026 Plans 26-27 planning is merged; its production
implementation plus approving Plan 27 review merge is absent.

| Dependency | Evidence at baseline | Revalidation decision |
| --- | --- | --- |
| V2-039 facts | implementation `57ed21b0894ed96b97bf1e3ad332dd1044c5afa6`, ancestor exit `0` | retained |
| V2-039 persistence/RLS | implementation `29999dea23bce220da00c1b60ebdd05f310ed93c`, ancestor exit `0` | retained |
| V2-039 reader/lock | implementation `3280e261131257b0e436a6c62aea4bd5f9b6079f`, ancestor exit `0` | retained |
| V2-013 thin transport | plan `31eb825faf163c6f9fde71f4e0086659195edfc5`, implementation `fc09820c73ea961cf9c3aed4b9757cf1e1b4d10e`, reviewed merge `bc325934a95f8fba99ba58a052baaa89ad634535`; all ancestor exits `0` | accepted as transport-only |
| V2-004 idempotency audit | review head `32c5991587face5d6f5eec7237ed6ab4e5e3c1a4`, merge `2649e64de9f0cadaf46c9d37383986eae3cda831`; both ancestor exits `0` | accepted |
| V2-026 commercial target binding | Plans 26-27 planning merge `3c3e119b706ea23b65518d1a460709d998fa313f`, ancestor exit `0`; named Plan 26 production files absent | planning accepted; implementation/review dependency unsatisfied |

The current accepted V2-004 amendment file hashes to
`74e8da854006e5afa111c6801192471ebf4ffcc9c1d92515982ed17130bb0f4d`.

## Required reviewed-dependency sequence

The non-circular sequence is:

1. accept and merge this Plans 09-10 revalidation;
2. implement V2-026 Plan 26 against this accepted owner/proof contract;
3. obtain the sole independent Plan 27
   `gpt-5.6-luna` review at reasoning effort `max`;
4. merge the accepted Plan 26 implementation and its approving Plan 27 review;
5. provide that reviewed merge as
   `V2_026_PLAN_26_REVIEWED_MERGE_SHA`;
6. prove the exact reviewed merge is an ancestor of the Plan 09 execution
   base; and
7. only then execute V2-039 Plan 09 and its sole Luna-max Plan 10 review.

The existing planning merge
`3c3e119b706ea23b65518d1a460709d998fa313f` cannot be substituted for step 4.

## Frozen owner seams

- **V2-026:** sealed
  `ProtectedResourceRouteAuthorization`, deterministic commercial target
  ID/parser/hash, expected-version binding, injected target-facts port, action
  `commercial_configuration_activate`, and capability
  `commercial.configuration.activate`.
- **V2-039:** concrete
  `NewPostgresStepUpTargetFactsSource`, outlet/current-revision query and
  signed scan, commercial lock/current reader/append-only insert, activation
  transaction, audit, and stored response.
- **V2-004:** `CanonicalRequestHash`, `PostgresStore.BeginTx`,
  `LoadStoredReplayTx`, `CompleteStoredResponseTx`, and their exact
  claim/replay/completion invariants.
- **V2-050:** later serialized source-mux composition, route record, OpenAPI,
  generated client, and central runtime wiring.
- **V2-013:** thin typed UI transport/port now; concrete generated-client
  adapter only after V2-050. It owns no backend runtime or persistence.

No V2-013-local capability, SQL, version allocator, idempotency wrapper,
direct HTTP runtime, or authorization substitute is allowed. No V2-050
composition is pulled into Plan 09.

## Revalidated Plan 09 file ownership

Plan 09 creates:

- `services/core/internal/commercialconfig/step_up_target_source.go`
- `services/core/internal/commercialconfig/step_up_target_source_test.go`
- `services/core/internal/commercialconfig/step_up_target_source_integration_test.go`
- `services/core/internal/commercialconfig/activation.go`
- `services/core/internal/commercialconfig/activation_test.go`
- `services/core/internal/commercialconfig/activation_postgres.go`
- `services/core/internal/commercialconfig/activation_postgres_test.go`
- `services/core/internal/commercialconfig/activation_postgres_integration_test.go`

It may make only bounded target-query/validation/test amendments to:

- `services/core/internal/commercialconfig/reader.go`
- `services/core/internal/commercialconfig/reader_postgres.go`
- `services/core/internal/commercialconfig/reader_postgres_test.go`
- `services/core/internal/commercialconfig/reader_postgres_integration_test.go`

Those twelve paths are the entire Plan 09 production/test edit surface.

## Revalidated source and security proof

The source must distinguish:

- outlet absent: `OutletExists: false`, zero scope, version zero;
- outlet present without a revision: `OutletExists: true`, exact full scope,
  version zero; and
- outlet present with revisions: `OutletExists: true`, exact full scope,
  greatest version.

It scans PostgreSQL version into signed `int64` and converts only a proven
non-negative value to `uint64`. Negative, NULL/type, overflow/range, scan,
query, cancellation, timeout, database, and tenant/store/outlet mismatch
failures are safe errors, never trusted facts.

The integration proof uses `integrationdb.OpenMigratedHead` and the production
application/runtime identity. It records session/current users, superuser and
bypass flags, membership, owners, exact ACLs, RLS/FORCE-RLS, and tenant-policy
shape for every queried relation. Skips or owner/migrator/admin execution
block. If the accepted non-owner requirement fails for either relation, the
slice stops for an authority-owner repair; Plan 09 cannot broaden privileges
or weaken forced RLS.

## Revalidated activation and V2-004 order

Before hash, idempotency, transaction, lock, read, or write, Plan 09 requires:

- a valid sealed snapshot;
- canonical command facts and `ExpectedVersion <= math.MaxInt64-1`;
- exact action/capability and tenant-member actor;
- complete tenant/store/outlet scope equality;
- recomputed commercial target type/ID, non-empty target hash, and equal
  expected version;
- valid paise facts and opaque idempotency key; and
- UUID request ID.

Every target/authority mismatch produces the same no-detail denial and zero
hash/idempotency/database/product-audit calls.

The private V2-004 hash binds POST path, empty query, store/outlet, expected
version, all three paise values, snapshot actor/tenant, operation
`activateCommercialConfiguration`, idempotency scope
`commercial.configuration.activate.v1`, and
`ReplayEvidenceHash: snapshot.TargetHash`. Raw token/idempotency key and
correlation-only IDs remain excluded.

The stateful order is:

```text
preflight
  -> CanonicalRequestHash
  -> db.WithTenant
  -> PostgresStore.BeginTx
       -> BeginKeyReuse / BeginInProgress: safe conflict + audit, no product SQL
       -> BeginReplay / BeginTerminalReplay: LoadStoredReplayTx, no product SQL
       -> BeginStarted: LockScope -> current read -> version compare -> insert
                        -> canonical audit -> CompleteStoredResponseTx
```

Completion uses `AttemptID: begin.Record.RequestID` in the same transaction.
Errors and unknown outcomes roll back/fail unavailable. Because authorization
precedes idempotency, every attempt needs fresh step-up proof; consumed proof
never reaches `BeginTx`, while fresh proof for an identical verified request
may replay.

## Review route

This revalidation and future Plan 10 each use exactly one independent
`gpt-5.6-luna` reviewer at `max`. A valid P0-P2 finding is reproduced or
proved, minimally repaired, locally reverified, and returned to that same sole
reviewer for a fresh verdict.

Planning verdicts are `APPROVE_PLAN_SET` or `BLOCK_PLAN_SET`. Plan 10 verdicts
are `APPROVE_PLAN_09` or `BLOCK_PLAN_09`. Neither verdict is production
approval.

## Local-only verification command set

The four-file set used by every command is:

```powershell
$planFiles = @(
  'docs/plans/V2-039/V2-039-00-plan-index.md',
  'docs/plans/V2-039/V2-039-09-v2-013-mutation-adapter.md',
  'docs/plans/V2-039/V2-039-10-v2-013-mutation-review.md',
  'docs/plans/V2-039/V2-039-plan-09-10-current-revalidation.md'
)
```

Consistency scan:

```powershell
$ErrorActionPreference = 'Stop'
$requiredByFile = [ordered]@{
  $planFiles[0] = @(
    '9856281cb5188a2b932171893f9e6dd9feb0fefb',
    '74e8da854006e5afa111c6801192471ebf4ffcc9c1d92515982ed17130bb0f4d',
    '3c3e119b706ea23b65518d1a460709d998fa313f',
    'step_up_target_source.go',
    'reader_postgres_integration_test.go',
    'PostgresStore.BeginTx',
    'CompleteStoredResponseTx',
    'gpt-5.6-luna'
  )
  $planFiles[1] = @(
    'V2_026_PLAN_26_REVIEWED_MERGE_SHA',
    'NewPostgresStepUpTargetFactsSource',
    'OutletExists: false',
    'OutletExists: true',
    'signed `int64`',
    'math.MaxInt64-1',
    'CanonicalRequestHash',
    'BeginTerminalReplay',
    'LoadStoredReplayTx',
    'CompleteStoredResponseTx',
    'AttemptID:      begin.Record.RequestID'
  )
  $planFiles[2] = @(
    'exactly one independent `gpt-5.6-luna`',
    '`max`',
    'V2_026_PLAN_26_REVIEWED_MERGE_SHA',
    'production application/runtime login',
    'BeginKeyReuse',
    'BeginTerminalReplay',
    'AttemptID: begin.Record.RequestID',
    'BLOCK_PLAN_09'
  )
  $planFiles[3] = @(
    ('PLAN_09_EXECUTION_' + 'GATE'),
    ('BLOCKED_PENDING_' + 'V2_026_PLAN_26_IMPLEMENTATION_AND_PLAN_27_APPROVING_REVIEW_MERGE'),
    ('V2_050_WIRING_' + 'GATE'),
    ('PRODUCTION_' + 'READINESS')
  )
}
foreach ($entry in $requiredByFile.GetEnumerator()) {
  $text = Get-Content -Raw -LiteralPath $entry.Key
  foreach ($required in $entry.Value) {
    if ($text.IndexOf($required, [StringComparison]::Ordinal) -lt 0) {
      throw "missing required contract in $($entry.Key): $required"
    }
  }
}
Write-Output 'consistency scan: all required contracts present'
```

Stale-reviewer-routing scan:

```powershell
$stalePattern = 'codex-auto-revie[w]|Terr[a]|xhig[h]|Luna is not callabl[e]|when Luna is unavailabl[e]'
$staleHits = Select-String -LiteralPath $planFiles -Pattern $stalePattern -CaseSensitive
if ($staleHits) { $staleHits | ForEach-Object { $_.ToString() }; throw 'stale reviewer routing found' }
Write-Output 'stale reviewer routing scan: clean'
```

Production-placeholder scan:

```powershell
$placeholderPattern = 'TO[D]O|TB[D]|implement late[r]|fill in detail[s]|handle edge case[s]|similar to Tas[k]'
$placeholderHits = Select-String -LiteralPath $planFiles -Pattern $placeholderPattern -CaseSensitive
if ($placeholderHits) { $placeholderHits | ForEach-Object { $_.ToString() }; throw 'production placeholder found' }
Write-Output 'production placeholder scan: clean'
```

Diff scans:

```powershell
$reviewBase = '9856281cb5188a2b932171893f9e6dd9feb0fefb'
$reviewHead = git rev-parse HEAD
if ($LASTEXITCODE -ne 0) { throw 'review head resolution failed' }
git merge-base --is-ancestor $reviewBase $reviewHead
if ($LASTEXITCODE -ne 0) { throw 'review base is not an ancestor of review head' }
git diff --check "$reviewBase...$reviewHead" -- $planFiles
if ($LASTEXITCODE -ne 0) { throw 'scoped diff check failed' }
$expectedChanged = $planFiles | Sort-Object
$actualChanged = @(git diff --name-only "$reviewBase...$reviewHead") | Sort-Object
$difference = Compare-Object -ReferenceObject $expectedChanged -DifferenceObject $actualChanged
if ($difference) { $difference | Format-Table | Out-String | Write-Output; throw 'changed-file scope mismatch' }
Write-Output 'immutable diff scans: clean and exactly four planning files changed'
Write-Output 'STATUS'
git status --short
```

## Fresh verification evidence

The four command blocks above were executed as one local PowerShell
invocation from
`C:\tmp\zapna-v2039-revalidation-resume`.

| Verification | Exit | Relevant result | Artifact |
| --- | ---: | --- | --- |
| required-contract consistency scan | `0` | `consistency scan: all required contracts present` | none |
| stale-reviewer-routing scan | `0` | `stale reviewer routing scan: clean` | none |
| production-placeholder scan | `0` | `production placeholder scan: clean` | none |
| immutable `9856281c...HEAD` `git diff --check` plus exact changed-file comparison | `0` | `immutable diff scans: clean and exactly four planning files changed` | none |
| final `git status --short` in the same invocation | `0` | clean committed worktree | none |

No required local command was unavailable. No cloud worker, Go, database,
Docker, pnpm, staging, commit, or production-readiness gate was run.

## Gate state

`REVALIDATION_PLAN_VERDICT: APPROVE_PLAN_SET`

`PLAN_09_EXECUTION_GATE: BLOCKED_PENDING_V2_026_PLAN_26_IMPLEMENTATION_AND_PLAN_27_APPROVING_REVIEW_MERGE`

`V2_050_WIRING_GATE: BLOCKED`

`PRODUCTION_READINESS: BLOCK_NOT_PRODUCTION_READY`
