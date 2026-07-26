# V2-004 Idempotency Retry/Restart Independent Review Plan

> **For agentic workers:** REQUIRED SUB-SKILL: use `writing-plans`,
> `ponytail:ponytail` at `full`, `review-failure-invariants`,
> `verification-before-completion`, `requesting-code-review`, and
> `zapna-slice-review-verdict`. This plan is read-only: reviewers do not patch
> implementation, specifications, migrations, database queries/SQLC, or any
> shared/downstream runtime.

**Goal:** Independently determine whether the bounded V2-004 retry/restart
slice satisfies its explicit CAS, terminal replay, durable recovery, tenant
isolation, and failure-path contract, and issue a scoped slice verdict only.

**Architecture:** Two independent Luna xhigh reviewers inspect disjoint
surfaces of the same immutable implementation head. Terra xhigh is the sole
source-authority checker and final slice-decision owner. Reviewers consume the
five-file diff and focused evidence; they do not create a second authority or
run broad repository gates.

**Tech Stack:** Read-only Git inspection, existing Go `testing`, the provided
`worker.ps1` lifecycle with remote `gofmt`/focused tests only, and local
PowerShell `git diff --check`. No production code is written by this plan.

## Immutable authority and review inputs

- Historical planning base (`PLANNING_BASE_SHA`):
  `3280e261131257b0e436a6c62aea4bd5f9b6079f`; plan ancestry only.
- Implementation base (`IMPLEMENTATION_BASE_SHA`): the exact full SHA of the
  merged reviewed-plan/integration head selected after plan merge and recorded
  before Wave 2. It is not a Plan 16/17/18 document commit.
- Implementation head (`IMPLEMENTATION_HEAD`): the exact full Plan 17 commit.
  The review gate is exactly `IMPLEMENTATION_BASE_SHA..IMPLEMENTATION_HEAD`.
- V2-004 base spec SHA-256:
  `9B30B9E1B21E1E9CC89BD330970D891BAAC683A4C033105DB3BC9EE1C1DB36D6`.
- Phase 1 execution-program SHA-256:
  `DAAD419E7CD6278B619724D0D4EFF1A0070A179857BE48A9699552FB59491E4C`.
- Accepted authority-contract commit:
  `4ba7ab7c65322eaa1195d7ff984de044145df5ef`.
- Accepted amendment SHA-256:
  `76813DE345A787E6637AA928B41AECD1D5EFB933ED5E09C38B2DBF564DACEE70`,
  accepted by sole `project_owner` Joel.
- Historical review head:
  `dc08ad27b8e0082734c80a9a25bf02dd788af540`, verified as an ancestor of the
  planning base and not treated as approval for this implementation.
- Review head: the exact Plan 17 implementation commit supplied by the
  coordinator. Reviewers must record its full SHA and reject a moving branch.

Verify the immutable relationship and exact implementation scope before review:

```powershell
$historical = 'dc08ad27b8e0082734c80a9a25bf02dd788af540'
if ([string]::IsNullOrWhiteSpace($env:PLANNING_BASE_SHA) -or
    [string]::IsNullOrWhiteSpace($env:IMPLEMENTATION_BASE_SHA) -or
    [string]::IsNullOrWhiteSpace($env:IMPLEMENTATION_HEAD)) {
  throw 'concrete planning/implementation SHAs are required before review'
}
git merge-base --is-ancestor $historical $env:PLANNING_BASE_SHA
if ($LASTEXITCODE -ne 0) { throw 'historical review head is not an ancestor' }
git merge-base --is-ancestor $env:IMPLEMENTATION_BASE_SHA $env:IMPLEMENTATION_HEAD
if ($LASTEXITCODE -ne 0) { throw 'implementation base is not an ancestor of implementation head' }
git diff --name-only $env:IMPLEMENTATION_BASE_SHA..$env:IMPLEMENTATION_HEAD
git diff --check $env:IMPLEMENTATION_BASE_SHA..$env:IMPLEMENTATION_HEAD
```

The coordinator must transfer the exact five-file implementation bytes to a
new immutable review snapshot, recompute its manifest/hash, and prove the
snapshot matches `IMPLEMENTATION_BASE_SHA..IMPLEMENTATION_HEAD` before any
review command. Missing transfer, hash validation, or snapshot proof blocks
review.

The changed-name output must contain exactly these five implementation files:

```text
services/core/internal/idempotency/store.go
services/core/internal/idempotency/postgres_store.go
services/core/internal/idempotency/middleware.go
services/core/internal/idempotency/idempotency_test.go
services/core/internal/idempotency/postgres_store_integration_test.go
```

Any spec, migration, database-query/SQLC, generated output, route, downstream,
shared runtime, worker-registration, or observability-schema path is a
scope-blocking finding. `hash.go` is existing support and must remain unchanged.

## Review assignments (independent and read-only)

### Luna xhigh reviewer A — storage, CAS, and tenant safety

Review only the implementation and tests for:

- same-hash `in_progress -> failed_retryable` CAS requiring explicit
  no-side-effect proof and preserving rollback;
- explicit same-hash `failed_retryable -> in_progress` restart with exactly one
  concurrent winner and no middleware/reaper auto-restart;
- CAS-safe completion against stale hash/state and terminal-state protection;
- versioned/domain-separated/length-delimited SHA-256 digest over tenant,
  scope, key, request hash, status, and exact replay bytes; digest derived but
  not persisted and no raw material in telemetry;
- Memory/Postgres parity, explicit tenant-identity validation, RLS, two-tenant
  isolation, transaction rollback, and ambiguous commit behavior;
- test isolation and absence of schema/migration/query-surface widening.

### Luna xhigh reviewer B — middleware, recovery, and failure paths

Review only the implementation and tests for:

- terminal completed/failed response replay without invoking `next`;
- durable exact response and digest verification before any success flush;
- prepared-only completion never flushing success;
- ambiguous commit, malformed/missing durable row, digest mismatch, and stale
  completion all failing closed with a customer-safe problem;
- bounded audit/metric labels with no raw key, body, tenant, request hash, or
  digest material;
- exact focused selectors and zero-skip evidence for middleware, recovery,
  rollback, concurrency, RLS, and two-tenant cases.

Both Luna reviewers must report findings first, with no conditional approval,
and must not edit code or plan files. A reviewer may run only the smallest
focused reproduction for a material finding.

### Terra xhigh — sole source authority and final slice decision

Terra alone verifies the full-hash authority chain, accepted amendment/sole
owner decision, base/review ancestry, five-file reservation, forbidden-scope
compliance, and synchronization between Plans 16/17/18 and the declared
contract. Terra then adjudicates reproduced Luna findings and records the sole
final `slice_scope_verdict`. Terra must not delegate or infer this decision
from a Luna review. Terra's production decision is always
`BLOCK_NOT_PRODUCTION_READY` for this bounded slice.

## Contract review checklist

- [ ] `MarkFailedRetryable` cannot mutate without same request hash and an
      caller-owned no-side-effect/reconciliation precondition. The store only
      validates a non-empty bounded opaque safe proof reference; it does not
      persist or verify that reference.
- [ ] Timeout, disconnect, panic, rollback, and ambiguous commit cannot be
      treated as proof and cannot silently publish `failed_retryable`.
- [ ] `RestartFailedRetryable` is explicit, same-hash, one-winner, and never
      invoked automatically by middleware.
- [ ] `completed` and `failed_terminal` are immutable terminal states; exact
      safe response replay is preserved.
- [ ] Completion requires expected hash/state; stale completion cannot win.
- [ ] Prepared completion is not client-visible; committed success is flushed
      only after durable exact response/digest verification.
- [ ] Recovery fails closed for absent/malformed/mismatched durable data.
- [ ] Digest encoding is versioned, domain-separated, length-delimited, and
      SHA-256 over the exact required fields; it is derived, not persisted, and
      self-derivation alone is not treated as database-integrity proof.
- [ ] Digest is valid only for stored-response completions, binds the
      prepared/committed/outer response, and is recomputed from exact durable
      bytes for recovery. Constant-time comparison is only between a same-
      execution prepared/committed expected checksum and the outer response;
      restart/replay self-derivation is not at-rest tamper proof. Resource-only
      replay remains digest-free and preserves
      `TestPostgresResourceRefreshCompletionIsTransactionalAndCarriesNoStoredResponse`.
- [ ] No raw request/response/digest/tenant/key material enters telemetry.
- [ ] Memory validates explicit tenant identity; Postgres no-context and
      cross-tenant behavior is enforced by the existing RLS-focused tests.
- [ ] RLS rejects cross-tenant access; two tenants may reuse a scope/key safely.
- [ ] Rollback leaves prior state; ambiguous commit never implies success.

## Exact focused test selectors reviewers may reproduce

Reviewers reuse Plan 17 evidence first. If a material concern requires a fresh
reproduction, use only these exact selectors:

```text
^Test(ReplayDigestVersionedDomainSeparatedLengthDelimited|ReplayDigestUsesExactReplayBytes|MemoryStoreMarkFailedRetryableRequiresSameHashAndDurablePrecondition|MemoryStoreMarkFailedRetryableRollbackLeavesInProgress|MemoryStoreRestartFailedRetryableSingleWinner|MemoryStoreRestartDoesNotTouchCompletedOrFailedTerminal|MemoryStoreCompletionCASRejectsStaleHash|MemoryStoreTerminalReplayPreservesExactStatusAndBytes|MemoryStoreBeginReturnsTerminalReplayOutcome|MemoryStoreLegacyCompleteBindsCurrentRequestHashAndProtectsTerminal|MemoryStoreRecoveryFailsClosedOnMalformedStoredReplay|MemoryStoreTwoTenantsSameScopeKeyAreIsolated|MemoryStoreRejectsInvalidTenantIdentity|MemoryStoreConcurrentRestartSingleWinner|PostgresStoreRLSRejectsCrossTenantRecord|PostgresStoreRequiresTenantContext|PostgresStoreTwoTenantsSameScopeKeyAreIsolated|PostgresStoreMarkFailedRetryableCASAndRollback|PostgresStoreRestartFailedRetryableSingleWinner|PostgresStoreTerminalRowsAreProtectedAndReplayExactBytes|PostgresStoreBeginReturnsTerminalReplayOutcome|PostgresStoreLegacyCompleteBindsCurrentRequestHashAndProtectsTerminal|PostgresStoreCompletionCASRejectsStaleHash|PostgresStorePreparedOnlyNeverPublishesSuccess|PostgresStoreAmbiguousCommitFailsClosed|PostgresResourceRefreshCompletionIsTransactionalAndCarriesNoStoredResponse|PostgresLegacyStoredResponseCompletionBindsDigestAndReplaysExactBytes)$
```

```text
^Test(MiddlewareNeverAutomaticallyRestartsFailedRetryable|MiddlewarePreparedCompletionNeverFlushesSuccess|MiddlewareCommittedCompletionRequiresDurableExactReplay|MiddlewareReplaysFailedTerminalSafeResponseWithoutNext|MiddlewareAmbiguousCommitFailsClosed)$
```

No `go test ./...`, repository-wide typecheck, migration runner, SQLC
regeneration, or unrelated package test is permitted as review evidence. A
Postgres reproduction may provision or reuse the same single serialized
PostgreSQL 16.8 focused container and its `ZAPNA_AUTHORITY_TEST_CLUSTER_URL`
environment; it must be removed in `finally`.

## Bounded worker protocol for reproduction

`worker.ps1` is restricted to lifecycle and remote `gofmt`/focused tests. Keep
the worker serial per reviewer and always stop it in `finally`. Reviewers reuse
Plan 17's immutable snapshot and evidence first; source transfer/manifest
hashes are checked before any reproduction:

```powershell
param([ValidateSet('A','B')][string]$ReviewerRole)
$worktree = 'C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\V2-004-idempotency-followup'
$worker = 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1'
$manifestHash = $env:IMPLEMENTATION_MANIFEST_HASH
$implementationBase = $env:IMPLEMENTATION_BASE_SHA
$implementationHead = $env:IMPLEMENTATION_HEAD
$remoteRoot = '/var/tmp/v2-004-idempotency-retry-restart'
$remoteRepo = "$remoteRoot/test/$manifestHash"
$remoteEnv = "$remoteRepo/ephemeral/postgres.env"
$remoteManifest = "$remoteRepo/manifest.json"
$selectorA = '^(Test(ReplayDigestVersionedDomainSeparatedLengthDelimited|ReplayDigestUsesExactReplayBytes|MemoryStoreMarkFailedRetryableRequiresSameHashAndDurablePrecondition|MemoryStoreMarkFailedRetryableRollbackLeavesInProgress|MemoryStoreRestartFailedRetryableSingleWinner|MemoryStoreRestartDoesNotTouchCompletedOrFailedTerminal|MemoryStoreCompletionCASRejectsStaleHash|MemoryStoreTerminalReplayPreservesExactStatusAndBytes|MemoryStoreBeginReturnsTerminalReplayOutcome|MemoryStoreLegacyCompleteBindsCurrentRequestHashAndProtectsTerminal|MemoryStoreRecoveryFailsClosedOnMalformedStoredReplay|MemoryStoreTwoTenantsSameScopeKeyAreIsolated|MemoryStoreRejectsInvalidTenantIdentity|MemoryStoreConcurrentRestartSingleWinner|PostgresStoreRLSRejectsCrossTenantRecord|PostgresStoreRequiresTenantContext|PostgresStoreTwoTenantsSameScopeKeyAreIsolated|PostgresStoreMarkFailedRetryableCASAndRollback|PostgresStoreRestartFailedRetryableSingleWinner|PostgresStoreTerminalRowsAreProtectedAndReplayExactBytes|PostgresStoreBeginReturnsTerminalReplayOutcome|PostgresStoreLegacyCompleteBindsCurrentRequestHashAndProtectsTerminal|PostgresStoreCompletionCASRejectsStaleHash|PostgresStorePreparedOnlyNeverPublishesSuccess|PostgresStoreAmbiguousCommitFailsClosed|PostgresResourceRefreshCompletionIsTransactionalAndCarriesNoStoredResponse|PostgresLegacyStoredResponseCompletionBindsDigestAndReplaysExactBytes))$'
$selectorB = '^(Test(MiddlewareNeverAutomaticallyRestartsFailedRetryable|MiddlewarePreparedCompletionNeverFlushesSuccess|MiddlewareCommittedCompletionRequiresDurableExactReplay|MiddlewareReplaysFailedTerminalSafeResponseWithoutNext|MiddlewareAmbiguousCommitFailsClosed))$'
$implementationFiles = @(
  'services/core/internal/idempotency/store.go',
  'services/core/internal/idempotency/postgres_store.go',
  'services/core/internal/idempotency/middleware.go',
  'services/core/internal/idempotency/idempotency_test.go',
  'services/core/internal/idempotency/postgres_store_integration_test.go'
)
if ($manifestHash -cnotmatch '^[0-9a-f]{64}$') {
  throw 'coordinator-recorded IMPLEMENTATION_MANIFEST_HASH must be lowercase 64-hex'
}
if ([string]::IsNullOrWhiteSpace($implementationBase) -or
    [string]::IsNullOrWhiteSpace($implementationHead)) {
  throw 'coordinator-recorded IMPLEMENTATION_BASE_SHA and IMPLEMENTATION_HEAD are required'
}

function Assert-ImplementationHead {
  $ancestorArgs = @('-C', $worktree, 'merge-base', '--is-ancestor', $implementationBase, $implementationHead)
  & git @ancestorArgs
  if ($LASTEXITCODE -ne 0) { throw 'implementation base is not an ancestor of implementation head' }

  $nameArgs = @('-C', $worktree, 'diff', '--name-only', '--no-ext-diff', "${implementationBase}..${implementationHead}")
  $changedPaths = @((& git @nameArgs) | Where-Object { -not [string]::IsNullOrWhiteSpace($_) } | Sort-Object)
  $expectedPaths = @($implementationFiles | Sort-Object)
  if (($changedPaths -join "`n") -cne ($expectedPaths -join "`n")) {
    throw 'implementation head diff is not exactly the five owned paths'
  }

  $quietArgs = @('-C', $worktree, 'diff', '--quiet', '--no-ext-diff', $implementationHead, '--') + $implementationFiles
  & git @quietArgs
  if ($LASTEXITCODE -ne 0) { throw 'local implementation files differ from implementation head' }

  foreach ($path in $implementationFiles) {
    $trackedArgs = @('-C', $worktree, 'ls-files', '--error-unmatch', '--', $path)
    & git @trackedArgs *> $null
    if ($LASTEXITCODE -ne 0) { throw "implementation path is untracked: $path" }
    $statusArgs = @('-C', $worktree, 'status', '--porcelain=v1', '--untracked-files=all', '--', $path)
    $status = @(& git @statusArgs)
    if ($LASTEXITCODE -ne 0 -or $status.Count -ne 0) { throw "implementation path is dirty: $path" }
    $headBlobArgs = @('-C', $worktree, 'rev-parse', "${implementationHead}:$path")
    $headBlob = (& git @headBlobArgs).Trim()
    if ($LASTEXITCODE -ne 0) { throw "implementation head blob is unavailable: $path" }
    $localBlobArgs = @('-C', $worktree, 'hash-object', '--', $path)
    $localBlob = (& git @localBlobArgs).Trim()
    if ($LASTEXITCODE -ne 0 -or $localBlob -cne $headBlob) { throw "local implementation bytes do not match implementation head: $path" }
  }
}

function Invoke-WorkerRemote {
  param([Parameter(Mandatory)][string]$Command)
  $output = & $worker run -RemoteCommand $Command
  if ($LASTEXITCODE -ne 0) { throw "remote command failed: $Command" }
  $output
}

function Read-WorkerFile {
  param([Parameter(Mandatory)][string]$RemotePath)
  $encoded = ((Invoke-WorkerRemote "base64 -w0 '$RemotePath'") | Out-String).Trim()
  if ([string]::IsNullOrWhiteSpace($encoded)) { throw "empty remote file: $RemotePath" }
  [Convert]::FromBase64String($encoded)
}

function Assert-ImmutableManifest {
  $actualManifestHash = (Invoke-WorkerRemote "sha256sum '$remoteManifest' | cut -d' ' -f1").Trim()
  if ($actualManifestHash -cne $manifestHash) {
    throw 'immutable review manifest hash mismatch'
  }
  try {
    $manifest = ([Text.Encoding]::UTF8.GetString((Read-WorkerFile $remoteManifest))) | ConvertFrom-Json
  } catch {
    throw "immutable review manifest is not valid JSON: $($_.Exception.Message)"
  }
  if ($manifest.schema_version -cne 'v2-004.idempotency-retry-restart.manifest.v1' -or
      $manifest.implementation_base_sha -cne $implementationBase -or
      $manifest.implementation_head -cne $implementationHead) {
    throw 'immutable review manifest does not bind the recorded implementation base/head'
  }
  $expectedPaths = @($implementationFiles | Sort-Object)
  $manifestFiles = @($manifest.files)
  if ($manifestFiles.Count -ne $expectedPaths.Count) {
    throw 'immutable review manifest file count mismatch'
  }
  $actualPaths = @($manifestFiles | ForEach-Object { [string]$_.path })
  if (($actualPaths -join "`n") -cne ($expectedPaths -join "`n")) {
    throw 'immutable review manifest paths are not the exact sorted five owned files'
  }
  foreach ($index in 0..($expectedPaths.Count - 1)) {
    $entry = $manifestFiles[$index]
    if ([string]$entry.mode -cne '100644' -or [string]$entry.sha256 -cnotmatch '^[0-9a-f]{64}$') {
      throw "immutable review manifest mode/hash invalid: $($expectedPaths[$index])"
    }
    $remotePath = "$remoteRepo/$($expectedPaths[$index])"
    $remoteHash = (Invoke-WorkerRemote "sha256sum '$remotePath' | cut -d' ' -f1").Trim()
    if ($remoteHash -cne [string]$entry.sha256) {
      throw "immutable review source hash mismatch: $($expectedPaths[$index])"
    }
    $remoteBytes = [int64](Invoke-WorkerRemote "wc -c < '$remotePath'").Trim()
    if ($remoteBytes -ne [int64]$entry.bytes) {
      throw "immutable review source byte-count mismatch: $($expectedPaths[$index])"
    }
  }
}

try {
  & $worker start
  if ($LASTEXITCODE -ne 0) { throw 'worker start failed' }
  Assert-ImplementationHead
  Assert-ImmutableManifest
  # Coordinator validates the immutable five-file source manifest/hash at
  # $remoteRepo before this first remote command. Review snapshots are
  # immutable: gofmt -l only; never rewrite formatting in Plan 18.
  & $worker run -RemoteCommand "cd '$remoteRepo/services/core' && gofmt -l internal/idempotency/store.go internal/idempotency/postgres_store.go internal/idempotency/middleware.go internal/idempotency/idempotency_test.go internal/idempotency/postgres_store_integration_test.go > /tmp/v2-004-idempotency-review-gofmt.list && test ! -s /tmp/v2-004-idempotency-review-gofmt.list"
  if ($LASTEXITCODE -ne 0) { throw 'remote gofmt check failed' }
  # Role-conditioned exact selector; reviewer A is storage/CAS (Memory plus
  # Postgres/RLS/resource replay) and reviewer B is middleware/recovery.
  # Do not broaden either selector.
  $selector = switch ($ReviewerRole) {
    'A' { $selectorA }
    'B' { $selectorB }
    default { throw 'ReviewerRole must be A or B' }
  }
  & $worker run -RemoteCommand "cd '$remoteRepo' && set -a && . '$remoteEnv' && set +a && cd services/core && go test -p=1 -v -count=1 ./internal/idempotency -run '$selector'"
  if ($LASTEXITCODE -ne 0) { throw 'focused reproduction failed' }
}
finally {
  # Coordinator removes the focused PostgreSQL 16.8 container and env first.
  & $worker stop
  $statusText = (& $worker status | Out-String).Trim()
  if ($statusText -cne 'TERMINATED') { throw "worker status was '$statusText'" }
}
```

Record command, exit code, duration, selected test count, zero skips, and final
worker state. Reviewers do not run a second confidence suite. The only local
verification is:

```powershell
git -C $worktree diff --check
if ($LASTEXITCODE -ne 0) { throw 'local diff check failed' }
```

## Findings, adjudication, and verdict

Each Luna report must classify every finding as one of:
`slice_owned`, `inherited_global`, `external_evidence`, or
`future_full_spec_gate`, and must include priority P0-P3, exact file/line,
reproduction selector, and resolution requirement. Only reproduced P0-P2
findings restart implementation. P3/style observations do not block the
scoped decision.

- [ ] Luna A report is complete and independent.
- [ ] Luna B report is complete and independent.
- [ ] Any material finding is reproduced before repair; no reviewer patches.
- [ ] If repair is required, rerun Plan 17 focused verification and both Luna
      reviews against the new immutable head.
- [ ] Terra verifies hashes, ownership, ancestry, exact five-file scope, and
      all valid finding resolutions.
- [ ] Terra records exactly one final `slice_scope_verdict`:
      `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`.
- [ ] Record `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`.
- [ ] Confirm worker state `TERMINATED` for every reproduction lane.

The review is not production approval and does not authorize merge, push,
migration, downstream integration, or a new implementation file. If a required
review command cannot run, the result is blocked with the exact command and
blocker recorded.
