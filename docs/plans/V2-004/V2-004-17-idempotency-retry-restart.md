# V2-004 Idempotency Retry/Restart Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: use `writing-plans`,
> `ponytail:ponytail` at `full`, `test-driven-development`,
> `golang-testing`, `golang-security`, `golang-database`, and
> `verification-before-completion`. Implement only the five reserved files;
> do not add production scaffolding or a fourth plan artifact.

**Goal:** Implement explicit same-hash failure CAS, explicit single-winner
restart, CAS-safe completion, and fail-closed durable replay recovery while
preserving the existing V2-004 idempotency authority.

**Architecture:** Preserve the existing `Store` contract and add one internal
`RetryStore` capability in `store.go`; implement identical semantics in
`MemoryStore` and `PostgresStore`, and make middleware consume only durable
verified replay. Prepared response state is never a client success. Tests
remain in the two reserved test files.

**Tech Stack:** Go standard library, existing `db.WithTenant` and Postgres
transaction primitives, package `testing`, `worker.ps1` lifecycle with remote
`gofmt`/focused `go test`, and local PowerShell `git diff --check`.

## Scope and authority

The historical planning base (`PLANNING_BASE_SHA`) is
`3280e261131257b0e436a6c62aea4bd5f9b6079f`; it is plan ancestry only. The
coordinator must supply and record the exact full `IMPLEMENTATION_BASE_SHA`,
the merged reviewed-plan/integration head selected after plan merge, before
Wave 2. Plan 17 produces `IMPLEMENTATION_HEAD`; the implementation gate is
exactly `IMPLEMENTATION_BASE_SHA..IMPLEMENTATION_HEAD`, not a Plan 16/17/18
document commit and not the historical planning base.

Implement against the recorded implementation base with V2-004 spec SHA `9B30B9E1B21E1E9CC89BD330970D891BAAC683A4C033105DB3BC9EE1C1DB36D6`, Phase 1 program SHA `DAAD419E7CD6278B619724D0D4EFF1A0070A179857BE48A9699552FB59491E4C`, accepted
authority contract commit `4ba7ab7c65322eaa1195d7ff984de044145df5ef`, and accepted amendment `76813DE345A787E6637AA928B41AECD1D5EFB933ED5E09C38B2DBF564DACEE70` (sole
`project_owner`: Joel). Historical review head
`dc08ad27b8e0082734c80a9a25bf02dd788af540` is an ancestor and
does not authorize a restart implementation. If any value changes, stop and
return to Plan 16.

### Owned files (exactly five)

- `services/core/internal/idempotency/store.go`
- `services/core/internal/idempotency/postgres_store.go`
- `services/core/internal/idempotency/middleware.go`
- `services/core/internal/idempotency/idempotency_test.go`
- `services/core/internal/idempotency/postgres_store_integration_test.go`

No spec, migration, database-query/SQLC file, generated client, route,
downstream package, shared runtime, worker registration, or observability
schema may change. Existing inline statements in `postgres_store.go` may be
minimally amended only to express the required state/hash CAS; do not create a
new query surface or schema dependency.

## API shape to implement

Keep the existing `Store` authority and add the smallest typed operations
needed by both implementations. Names below are the contract; preserve
existing compatibility helpers only when they delegate to these operations.

```go
type Record struct {
	TenantID       string
	Scope          string
	Key            string
	RequestHash    string
	ResponseStatus int
	ResponseBody   []byte
	ExecutionDigest []byte // derived on load/context; never persisted as integrity proof
	ResourceType   string
	ResourceID     string
	ActorType      string
	ActorID        string
	RequestID      string
	ExpiresAt      time.Time
	State          string
}

const BeginTerminalReplay = "terminal_replay"

type StoredResponseCompletion struct {
	TenantID       string
	Scope          string
	Key            string
	RequestHash    string
	ResponseStatus int
	ResponseBody   []byte
	ExecutionDigest []byte // expected only for same-execution stored-response completion
}

type RetryableFailure struct {
	RequestHash    string
	SafeStatus     int
	SafeResponse   []byte
	ProofReference string // bounded opaque safe reference; not proof material
}

type RetryCASResult struct {
	Won    bool
	Record Record // current durable/locked state, never a guessed state
}

type RetryStore interface {
	Store
	MarkFailedRetryable(context.Context, string, string, string, RetryableFailure) (RetryCASResult, error)
	RestartFailedRetryable(context.Context, string, string, string, string) (RetryCASResult, error)
	CompleteInProgressCAS(context.Context, string, string, string, string, int, []byte) error
	LoadStoredReplay(context.Context, string, string, string, string) (Record, error)
}

// MarkFailedRetryable is an explicit same-hash CAS. The caller must establish
// a durable no-side-effect/reconciliation precondition and provide the exact
// safe status/body to persist; the store never infers proof from errors.
MarkFailedRetryable(ctx context.Context, tenant, scope, key string,
	failure RetryableFailure) (RetryCASResult, error)

// RestartFailedRetryable is the only operation that may claim a retry. It is
// explicit, same-hash, one-winner, and never called by Middleware.
RestartFailedRetryable(ctx context.Context, tenant, scope, key, requestHash string) (RetryCASResult, error)

// CompleteInProgressCAS publishes exact replay bytes only for the expected
// in_progress/request-hash row. A stale completion cannot overwrite a winner.
CompleteInProgressCAS(ctx context.Context, tenant, scope, key, requestHash string,
	status int, body []byte) error

// LoadStoredReplay returns a durable completed/failed_terminal record after
// validating request hash and status/body shape, then deriving the execution
// checksum. It cannot prove at-rest integrity from that self-derived checksum.
LoadStoredReplay(ctx context.Context, tenant, scope, key, requestHash string) (Record, error)
```

The concrete `MemoryStore` and `PostgresStore` methods must return parity
outcomes/errors for missing records, wrong hash, terminal state, invalid tenant
identity, invalid proof reference, and a losing CAS. The store validates only
that `RetryableFailure.ProofReference` is non-empty, bounded (maximum 256
bytes), opaque, and safe (no control characters or raw request/tenant/response
material); it does not persist or verify that reference. The caller's domain or
reconciliation authority owns the real no-side-effect precondition. The
reference is never emitted in telemetry. Generic middleware never invokes abort
or restart. Do not add a public restart HTTP route or scheduler.

Postgres exposes transaction-bound methods plus non-transaction wrappers in
the existing `PostgresStore`, with wrappers entering the existing tenant
transaction boundary:

```go
func (s *PostgresStore) MarkFailedRetryableTx(ctx context.Context, tx db.Tx,
	 tenant, scope, key string, failure RetryableFailure) (RetryCASResult, error)
func (s *PostgresStore) RestartFailedRetryableTx(ctx context.Context, tx db.Tx,
	 tenant, scope, key, requestHash string) (RetryCASResult, error)
func (s *PostgresStore) CompleteInProgressCASTx(ctx context.Context, tx db.Tx,
	 tenant, scope, key, requestHash string, status int, body []byte) error
func (s *PostgresStore) LoadStoredReplayTx(ctx context.Context, tx db.Tx,
	 tenant, scope, key, requestHash string) (Record, error)

func (s *PostgresStore) MarkFailedRetryable(ctx context.Context, tenant, scope, key string,
	 failure RetryableFailure) (RetryCASResult, error)
func (s *PostgresStore) RestartFailedRetryable(ctx context.Context, tenant, scope, key, requestHash string) (RetryCASResult, error)
func (s *PostgresStore) CompleteInProgressCAS(ctx context.Context, tenant, scope, key, requestHash string, status int, body []byte) error
func (s *PostgresStore) LoadStoredReplay(ctx context.Context, tenant, scope, key, requestHash string) (Record, error)
```

`Store` and its existing `Begin`/`Complete` callers remain source-compatible;
middleware type-asserts the internal `RetryStore` capability and fails closed
if the stronger recovery contract is unavailable.

`ExecutionDigest` is valid only when `ResponseStatus` and exact
`ResponseBody` are stored. Resource-only completions keep their existing
resource identity and no stored response/digest; they must continue to replay
through the established resource path. Preserve the exact regression selector
`TestPostgresResourceRefreshCompletionIsTransactionalAndCarriesNoStoredResponse`.

Legacy fulfilment-window callers may construct `StoredResponseCompletion`
without the new `RequestHash`/`ExecutionDigest` fields. Preserve compatibility
inside the existing transaction: `CompleteStoredResponseTx` must lock/load the
row's request hash in that same `db.Tx`, derive the digest from the exact bytes,
and CAS the completion without editing any consumer. Resource-only completion
continues to carry no stored response or digest. Add the focused regression
`TestPostgresLegacyStoredResponseCompletionBindsDigestAndReplaysExactBytes`.

The legacy `Store.Complete(ctx, tenant, scope, key, status, body)` signature
has direct callers and remains unchanged. Its safe implementation loads the
current row under the memory lock or the existing Postgres transaction, binds
the row's own `request_hash`, and permits completion only from `in_progress`.
It must never overwrite `completed`, `failed_terminal`, or `failed_retryable`;
stale/terminal calls return the existing conflict/not-found outcome. Add
`TestMemoryStoreLegacyCompleteBindsCurrentRequestHashAndProtectsTerminal` and
`TestPostgresStoreLegacyCompleteBindsCurrentRequestHashAndProtectsTerminal`.

### Digest implementation in `store.go`

Use the standard library only. Define one unexported canonical encoder and one
exported-for-package-test helper if needed:

```go
const replayDigestVersion = "v2-004.idempotency-replay.v1"

func replayDigest(tenant, scope, key, requestHash string, status int, body []byte) [32]byte {
	h := sha256.New()
	writeLengthDelimited(h, []byte(replayDigestVersion))
	writeLengthDelimited(h, []byte("idempotency-replay"))
	writeLengthDelimited(h, []byte(tenant))
	writeLengthDelimited(h, []byte(scope))
	writeLengthDelimited(h, []byte(key))
	writeLengthDelimited(h, []byte(requestHash))
	writeLengthDelimited(h, []byte(strconv.Itoa(status)))
	writeLengthDelimited(h, body) // exact bytes, no JSON re-encoding
	var digest [32]byte
	copy(digest[:], h.Sum(nil))
	return digest
}

func writeLengthDelimited(h io.Writer, value []byte) {
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(value)))
	_, _ = h.Write(length[:])
	_, _ = h.Write(value)
}
```

The snippet is additive: preserve every existing `Record` field and existing
resource replay behavior; `ExecutionDigest` is the only derived field added to
the in-memory contract.

The actual helper must use an unambiguous byte-length prefix (not a delimiter
alone), encode the status deterministically, and reject malformed status/body
combinations before hashing. Empty exact bytes are valid for statuses that
permit no body (including 204); do not reject `len(body)==0` globally. The
checksum is derived on each write/read, not persisted as a new field, and never
emitted as raw request/response material in telemetry. It binds the
prepared/committed/outer response and is recomputed from exact durable bytes
during recovery, but self-recomputation is not independent at-rest integrity
or tamper proof. Compare a checksum only when the same execution context has a
prepared/committed expected checksum; after restart/replay derive and
propagate the checksum without claiming at-rest verification.

## Task checklist

### 1. Establish explicit state/CAS errors and caller-owned proof handling

- [ ] Add typed/sentinel errors for `wrong_request_hash`,
      `restart_not_allowed`, `proof_reference_invalid`,
      `terminal_state_protected`, `durable_replay_unverified`, and
      `tenant_identity_invalid`, reusing existing package errors where they
      already express the same condition.
- [ ] Keep state strings exactly `in_progress`, `completed`,
      `failed_retryable`, and `failed_terminal`.
- [ ] Implement `MarkFailedRetryable` as a locked memory update and a
      Postgres `UPDATE ... WHERE tenant_id AND scope AND key AND request_hash
      AND state = 'in_progress'`, requiring caller-owned durable
      reconciliation/no-side-effect precondition and exact safe status/body.
      Rows-affected zero must re-read/return the current state without
      converting a terminal record into retryable.
- [ ] Validate only the bounded opaque `ProofReference`, persist the supplied
      safe retryable status/body with `failed_retryable`, and do not persist or
      verify the reference. A failed transaction or caller-owned precondition
      failure leaves `in_progress` unchanged. Generic middleware never invokes
      this operation.
- [ ] Validate response shape without a global non-empty-body rule: exact nil/
      empty bytes are valid for statuses that permit no body (including 204),
      while malformed status/body combinations fail closed.

### 2. Implement explicit restart with one winner

- [ ] Implement `RestartFailedRetryable` as a state/hash CAS from
      `failed_retryable` to `in_progress`. The memory mutex and Postgres row
      lock/rows-affected result must yield exactly one `Won=true` under
      concurrent callers; every loser reads the winner's current record.
- [ ] Reject wrong hash, invalid tenant identity, `completed`, and
      `failed_terminal` without mutation. Preserve exact terminal response
      bytes for replay and never expose internal state as a customer payload;
      `failed_terminal` replays its stored safe terminal status/body and needs
      no new terminal API.
- [ ] On a winning restart, clear the stored retryable status/body and derived
      execution digest before returning `in_progress`; terminal safe response
      bytes remain protected and replayable.
- [ ] Do not call restart from `Middleware`, `Begin`, timeout handling, panic
      recovery, or response flushing. The explicit operation is available only
      to an already-authorized caller in the owning transaction path.

### 3. Make completion and recovery fail closed

- [ ] Change completion writes to require the expected request hash and
      `state='in_progress'`; use the same predicate for memory and Postgres.
      A stale completion returns a typed conflict/not-found error and cannot
      overwrite `completed` or `failed_terminal`.
- [ ] Carry `RequestHash` and `ExecutionDigest` through the existing
      stored-response execution context without editing downstream callers.
      Explicit tenant identity, scope, key, and request hash validation must
      fail closed for a durable completion; do not turn a missing context into
      an all-tenant lookup.
- [ ] Keep prepared and committed markers separate. A prepared completion is
      an intent only. `Middleware` must call `LoadStoredReplay` and verify
      exact status/body, comparing the checksum only when the same execution
      context supplied a prepared/committed expected checksum, before flushing
      a committed success; any missing
      durable row, digest mismatch, or ambiguous transaction result writes a
      safe `system.internal` problem and flushes no success bytes.
- [ ] For `Begin`/recovery replay, verify the durable completed record before
      `WriteHeader`/`Write`; terminal failure replays its existing safe response
      as named `BeginTerminalReplay` without invoking `next`; middleware loads
      and replays the safe stored terminal status/body exactly.
- [ ] Define the terminal path precisely:
      `BeginTerminalReplay -> LoadStoredReplay` (accepting
      `completed`/`failed_terminal`) -> validate status/body shape -> derive
      the execution checksum -> write the exact safe response -> never call
      `next`. This path propagates a checksum but makes no at-rest integrity
      claim.
- [ ] Keep resource-only completion behavior unchanged: no stored response or
      execution digest is synthesized, and
      `TestPostgresResourceRefreshCompletionIsTransactionalAndCarriesNoStoredResponse`
      remains green.
- [ ] Keep audit/metric labels bounded to existing scope/outcome names; never
      add raw key, body, tenant, request hash, or digest material to telemetry.

### 4. Maintain Memory/Postgres parity and tenant safety

- [ ] Ensure memory operations require explicit non-empty tenant/scope/key
      identity validation (non-empty/trimmed; do not force UUID format because
      existing memory tests use identities such as `tenant-a`). A nil context
      is not a tenant selector and must not become an all-tenant fallback.
- [ ] Keep Postgres operations under the existing `db.WithTenant`/transaction
      boundary. Use the existing RLS contract and no migration. No-context and
      cross-tenant cases are RLS-focused integration tests. SQL predicates must
      include tenant, scope, key, request hash, and expected state where the
      operation is a CAS; non-Tx wrappers retain the existing UUID/context
      validation. Parity means state/outcome/CAS semantics for valid identities,
      not identical transport validation.
- [ ] Preserve rollback and ambiguous-commit handling: transaction rollback
      leaves the prior state; an ambiguous commit never causes middleware to
      assume success and requires durable replay verification.
- [ ] Make ambiguous-commit tests deterministic: the middleware unit test uses
      a fake `RetryStore`/commit-marker seam; the Postgres test uses an owned
      transaction-return hook/test wrapper where available, never network
      timing or sleep-based races.

## Exact focused tests and selectors

Add or update only the two reserved test files. Test names are stable review
selectors and must remain exact:

### `idempotency_test.go` (Memory + middleware)

- `TestReplayDigestVersionedDomainSeparatedLengthDelimited`
- `TestReplayDigestUsesExactReplayBytes`
- `TestMemoryStoreMarkFailedRetryableRequiresSameHashAndDurablePrecondition`
- `TestMemoryStoreMarkFailedRetryableRollbackLeavesInProgress`
- `TestMemoryStoreRestartFailedRetryableSingleWinner`
- `TestMemoryStoreRestartDoesNotTouchCompletedOrFailedTerminal`
- `TestMemoryStoreCompletionCASRejectsStaleHash`
- `TestMemoryStoreTerminalReplayPreservesExactStatusAndBytes`
- `TestMemoryStoreBeginReturnsTerminalReplayOutcome`
- `TestMemoryStoreLegacyCompleteBindsCurrentRequestHashAndProtectsTerminal`
- `TestMemoryStoreRecoveryFailsClosedOnMalformedStoredReplay`
- `TestMemoryStoreTwoTenantsSameScopeKeyAreIsolated`
- `TestMemoryStoreRejectsInvalidTenantIdentity`
- `TestMemoryStoreConcurrentRestartSingleWinner`
- `TestMiddlewareNeverAutomaticallyRestartsFailedRetryable`
- `TestMiddlewarePreparedCompletionNeverFlushesSuccess`
- `TestMiddlewareCommittedCompletionRequiresDurableExactReplay`
- `TestMiddlewareReplaysFailedTerminalSafeResponseWithoutNext`
- `TestMiddlewareAmbiguousCommitFailsClosed`

Run the exact memory/middleware selector:

```text
^Test(ReplayDigestVersionedDomainSeparatedLengthDelimited|ReplayDigestUsesExactReplayBytes|MemoryStoreMarkFailedRetryableRequiresSameHashAndDurablePrecondition|MemoryStoreMarkFailedRetryableRollbackLeavesInProgress|MemoryStoreRestartFailedRetryableSingleWinner|MemoryStoreRestartDoesNotTouchCompletedOrFailedTerminal|MemoryStoreCompletionCASRejectsStaleHash|MemoryStoreTerminalReplayPreservesExactStatusAndBytes|MemoryStoreBeginReturnsTerminalReplayOutcome|MemoryStoreLegacyCompleteBindsCurrentRequestHashAndProtectsTerminal|MemoryStoreRecoveryFailsClosedOnMalformedStoredReplay|MemoryStoreTwoTenantsSameScopeKeyAreIsolated|MemoryStoreRejectsInvalidTenantIdentity|MemoryStoreConcurrentRestartSingleWinner|MiddlewareNeverAutomaticallyRestartsFailedRetryable|MiddlewarePreparedCompletionNeverFlushesSuccess|MiddlewareCommittedCompletionRequiresDurableExactReplay|MiddlewareReplaysFailedTerminalSafeResponseWithoutNext|MiddlewareAmbiguousCommitFailsClosed)$
```

### `postgres_store_integration_test.go` (Postgres + RLS)

- `TestPostgresStoreRLSRejectsCrossTenantRecord`
- `TestPostgresStoreRequiresTenantContext`
- `TestPostgresStoreTwoTenantsSameScopeKeyAreIsolated`
- `TestPostgresStoreMarkFailedRetryableCASAndRollback`
- `TestPostgresStoreRestartFailedRetryableSingleWinner`
- `TestPostgresStoreTerminalRowsAreProtectedAndReplayExactBytes`
- `TestPostgresStoreBeginReturnsTerminalReplayOutcome`
- `TestPostgresStoreLegacyCompleteBindsCurrentRequestHashAndProtectsTerminal`
- `TestPostgresStoreCompletionCASRejectsStaleHash`
- `TestPostgresStorePreparedOnlyNeverPublishesSuccess`
- `TestPostgresStoreAmbiguousCommitFailsClosed`
- `TestPostgresResourceRefreshCompletionIsTransactionalAndCarriesNoStoredResponse`
- `TestPostgresLegacyStoredResponseCompletionBindsDigestAndReplaysExactBytes`

Run the exact Postgres/RLS selector:

```text
^Test(PostgresStore(RLSRejectsCrossTenantRecord|RequiresTenantContext|TwoTenantsSameScopeKeyAreIsolated|MarkFailedRetryableCASAndRollback|RestartFailedRetryableSingleWinner|TerminalRowsAreProtectedAndReplayExactBytes|BeginReturnsTerminalReplayOutcome|LegacyCompleteBindsCurrentRequestHashAndProtectsTerminal|CompletionCASRejectsStaleHash|PreparedOnlyNeverPublishesSuccess|AmbiguousCommitFailsClosed)|PostgresResourceRefreshCompletionIsTransactionalAndCarriesNoStoredResponse|PostgresLegacyStoredResponseCompletionBindsDigestAndReplaysExactBytes)$
```

Tests must assert no cross-tenant visibility, no operation without tenant
context, one restart winner, rollback preserving the prior row, ambiguous
commit fail-closed behavior, exact replay bytes, and terminal protection. Do
not add a migration or alter fixture schema to make a test pass.

## Verification protocol

Use the exact cloud-worker script and immutable development snapshot convention.
All source edits remain local. The worker formats only a disposable development
snapshot; the formatted bytes are copied back locally, checked, and then
transferred to a new immutable test snapshot. The worker guide supports only
`start`, `run -RemoteCommand`, `stop`, and `status`; the procedure below uses
only those actions. A missing clean base checkout, any transfer/hash mismatch,
or inability to create the new test snapshot is a hard blocker.

- [ ] Build the canonical local manifest from the exact five paths and the
      coordinator-recorded `IMPLEMENTATION_BASE_SHA`.
- [ ] Verify the worker's clean detached base checkout at the exact
      `IMPLEMENTATION_BASE_SHA` before overlaying files.
- [ ] Transfer the five local files by base64 payload through
      `worker.ps1 run -RemoteCommand`, recompute each remote SHA-256, and stop
      on any mismatch.
- [ ] Run remote `gofmt -w` only in the disposable development snapshot,
      retrieve those formatted bytes through `run -RemoteCommand`, and write
      them back to the five local intended files.
- [ ] Run local `git diff --check`, create a fresh manifest from the formatted
      local bytes, and transfer them to a new immutable test snapshot whose
      per-file hashes match that manifest. Run all tests only there.

```powershell
$worktree = 'C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\V2-004-idempotency-followup'
$worker = 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1'
$implementationBase = $env:IMPLEMENTATION_BASE_SHA
$implementationHead = $env:IMPLEMENTATION_HEAD
$remoteRoot = '/var/tmp/v2-004-idempotency-retry-restart'
$remoteBase = "$remoteRoot/base"
$remoteDev = "$remoteRoot/development/$implementationHead"
$remoteTest = "$remoteRoot/test/manifest-pending"
$remoteEnv = "$remoteTest/ephemeral/postgres.env"
$manifestLocal = Join-Path $env:TEMP "v2-004-idempotency-$implementationHead-manifest.json"
$implementationFiles = @(
  'services/core/internal/idempotency/store.go',
  'services/core/internal/idempotency/postgres_store.go',
  'services/core/internal/idempotency/middleware.go',
  'services/core/internal/idempotency/idempotency_test.go',
  'services/core/internal/idempotency/postgres_store_integration_test.go'
)

if ([string]::IsNullOrWhiteSpace($implementationBase) -or
    [string]::IsNullOrWhiteSpace($implementationHead)) {
  throw 'concrete IMPLEMENTATION_BASE_SHA and IMPLEMENTATION_HEAD are required'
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

function Write-WorkerFile {
  param(
    [Parameter(Mandatory)][string]$RemotePath,
    [Parameter(Mandatory)][byte[]]$Bytes
  )
  $parent = [IO.Path]::GetDirectoryName($RemotePath).Replace('\\', '/')
  $encoded = [Convert]::ToBase64String($Bytes)
  Invoke-WorkerRemote "mkdir -p '$parent' && printf '%s' '$encoded' | base64 -d > '$RemotePath'"
}

function Read-WorkerFile {
  param([Parameter(Mandatory)][string]$RemotePath)
  $encoded = ((Invoke-WorkerRemote "base64 -w0 '$RemotePath'") | Out-String).Trim()
  if ([string]::IsNullOrWhiteSpace($encoded)) { throw "empty remote file: $RemotePath" }
  [Convert]::FromBase64String($encoded)
}

function Get-Sha256Hex {
  param([Parameter(Mandatory)][byte[]]$Bytes)
  $hash = [Security.Cryptography.SHA256]::Create().ComputeHash($Bytes)
  ([BitConverter]::ToString($hash) -replace '-', '').ToLowerInvariant()
}

function Get-LocalManifest {
  param([Parameter(Mandatory)][string]$BasePath)
  $entries = foreach ($path in ($implementationFiles | Sort-Object)) {
    $bytes = [IO.File]::ReadAllBytes((Join-Path $BasePath $path))
    [ordered]@{
      path = $path
      mode = '100644'
      sha256 = Get-Sha256Hex $bytes
      bytes = $bytes.Length
    }
  }
  [ordered]@{
    schema_version = 'v2-004.idempotency-retry-restart.manifest.v1'
    implementation_base_sha = $implementationBase
    implementation_head = $implementationHead
    files = @($entries)
  }
}

try {
  & $worker start
  if ($LASTEXITCODE -ne 0) { throw 'worker start failed' }

  # The coordinator must provide this clean detached base checkout; verify it
  # through the supported SSH wrapper before creating disposable snapshots.
  $baseHead = (Invoke-WorkerRemote "git -C '$remoteBase' rev-parse HEAD").Trim()
  if ($baseHead -cne $implementationBase) { throw 'remote base SHA mismatch' }
  $baseStatus = (Invoke-WorkerRemote "git -C '$remoteBase' status --porcelain=v1").Trim()
  if (-not [string]::IsNullOrWhiteSpace($baseStatus)) { throw 'remote base is not clean' }

  Invoke-WorkerRemote "test ! -e '$remoteDev' && cp -a '$remoteBase' '$remoteDev'"
  foreach ($path in $implementationFiles) {
    $localPath = Join-Path $worktree $path
    $remotePath = "$remoteDev/$($path.Replace('\\', '/'))"
    Write-WorkerFile $remotePath ([IO.File]::ReadAllBytes($localPath))
    $expected = Get-Sha256Hex ([IO.File]::ReadAllBytes($localPath))
    $actual = (Invoke-WorkerRemote "sha256sum '$remotePath' | cut -d' ' -f1").Trim()
    if ($actual -cne $expected) { throw "development transfer hash mismatch: $path" }
  }

  & $worker run -RemoteCommand "cd '$remoteDev/services/core' && gofmt -w internal/idempotency/store.go internal/idempotency/postgres_store.go internal/idempotency/middleware.go internal/idempotency/idempotency_test.go internal/idempotency/postgres_store_integration_test.go"
  if ($LASTEXITCODE -ne 0) { throw 'remote gofmt write failed' }

  foreach ($path in $implementationFiles) {
    $remotePath = "$remoteDev/$($path.Replace('\\', '/'))"
    $localPath = Join-Path $worktree $path
    [IO.File]::WriteAllBytes($localPath, (Read-WorkerFile $remotePath))
  }
  & git -C $worktree diff --check
  if ($LASTEXITCODE -ne 0) { throw 'local diff check failed after formatting sync' }
  Assert-ImplementationHead

  $manifest = Get-LocalManifest $worktree
  $manifestJson = $manifest | ConvertTo-Json -Depth 6 -Compress
  [IO.File]::WriteAllText($manifestLocal, $manifestJson, [Text.UTF8Encoding]::new($false))
  $manifestHash = Get-Sha256Hex ([Text.UTF8Encoding]::new($false).GetBytes($manifestJson))
  $remoteTest = "$remoteRoot/test/$manifestHash"
  $remoteEnv = "$remoteTest/ephemeral/postgres.env"
  Invoke-WorkerRemote "test ! -e '$remoteTest' && cp -a '$remoteBase' '$remoteTest'"
  foreach ($path in $implementationFiles) {
    $localPath = Join-Path $worktree $path
    $remotePath = "$remoteTest/$($path.Replace('\\', '/'))"
    Write-WorkerFile $remotePath ([IO.File]::ReadAllBytes($localPath))
    $expected = ($manifest.files | Where-Object path -eq $path).sha256
    $actual = (Invoke-WorkerRemote "sha256sum '$remotePath' | cut -d' ' -f1").Trim()
    if ($actual -cne $expected) { throw "immutable test snapshot hash mismatch: $path" }
  }
  Write-WorkerFile "$remoteTest/manifest.json" ([Text.UTF8Encoding]::new($false).GetBytes($manifestJson))
  $remoteManifestHash = (Invoke-WorkerRemote "sha256sum '$remoteTest/manifest.json' | cut -d' ' -f1").Trim()
  if ($remoteManifestHash -cne $manifestHash) { throw 'manifest transfer hash mismatch' }

  & $worker run -RemoteCommand "cd '$remoteTest/services/core' && gofmt -l internal/idempotency/store.go internal/idempotency/postgres_store.go internal/idempotency/middleware.go internal/idempotency/idempotency_test.go internal/idempotency/postgres_store_integration_test.go > /tmp/v2-004-idempotency-gofmt.list && test ! -s /tmp/v2-004-idempotency-gofmt.list"
  if ($LASTEXITCODE -ne 0) { throw 'remote gofmt check failed' }

  & $worker run -RemoteCommand "cd '$remoteTest/services/core' && go test -p=1 -v -count=1 ./internal/idempotency -run '^Test(ReplayDigestVersionedDomainSeparatedLengthDelimited|ReplayDigestUsesExactReplayBytes|MemoryStoreMarkFailedRetryableRequiresSameHashAndDurablePrecondition|MemoryStoreMarkFailedRetryableRollbackLeavesInProgress|MemoryStoreRestartFailedRetryableSingleWinner|MemoryStoreRestartDoesNotTouchCompletedOrFailedTerminal|MemoryStoreCompletionCASRejectsStaleHash|MemoryStoreTerminalReplayPreservesExactStatusAndBytes|MemoryStoreBeginReturnsTerminalReplayOutcome|MemoryStoreLegacyCompleteBindsCurrentRequestHashAndProtectsTerminal|MemoryStoreRecoveryFailsClosedOnMalformedStoredReplay|MemoryStoreTwoTenantsSameScopeKeyAreIsolated|MemoryStoreRejectsInvalidTenantIdentity|MemoryStoreConcurrentRestartSingleWinner|MiddlewareNeverAutomaticallyRestartsFailedRetryable|MiddlewarePreparedCompletionNeverFlushesSuccess|MiddlewareCommittedCompletionRequiresDurableExactReplay|MiddlewareReplaysFailedTerminalSafeResponseWithoutNext|MiddlewareAmbiguousCommitFailsClosed)$'"
  if ($LASTEXITCODE -ne 0) { throw 'memory/middleware focused tests failed' }

  # Coordinator provisions one serialized loopback PostgreSQL 16.8 container,
  # writes mode-0600 $remoteEnv with ZAPNA_AUTHORITY_TEST_CLUSTER_URL, and
  # removes both container and env in this finally block.
  & $worker run -RemoteCommand "cd '$remoteTest' && set -a && . '$remoteEnv' && set +a && cd services/core && go test -p=1 -v -count=1 ./internal/idempotency -run '^Test(PostgresStore(RLSRejectsCrossTenantRecord|RequiresTenantContext|TwoTenantsSameScopeKeyAreIsolated|MarkFailedRetryableCASAndRollback|RestartFailedRetryableSingleWinner|TerminalRowsAreProtectedAndReplayExactBytes|BeginReturnsTerminalReplayOutcome|LegacyCompleteBindsCurrentRequestHashAndProtectsTerminal|CompletionCASRejectsStaleHash|PreparedOnlyNeverPublishesSuccess|AmbiguousCommitFailsClosed)|PostgresResourceRefreshCompletionIsTransactionalAndCarriesNoStoredResponse|PostgresLegacyStoredResponseCompletionBindsDigestAndReplaysExactBytes)$'"
  if ($LASTEXITCODE -ne 0) { throw 'postgres/RLS focused tests failed' }
}
finally {
  # Existing coordinator teardown removes the one PostgreSQL 16.8 container
  # and $remoteEnv, then stops the worker. Capture exact status text.
  & $worker stop
  $statusText = (& $worker status | Out-String).Trim()
  if ($statusText -cne 'TERMINATED') { throw "worker status was '$statusText'" }
}
```

The coordinator records each command, exit code, verbose selected-test count
(zero skips), snapshot manifest/hash, PostgreSQL 16.8 container identity,
`ZAPNA_AUTHORITY_TEST_CLUSTER_URL` setup, teardown, and exact `TERMINATED`
status text. The local-only final check is:

```powershell
git -C $worktree diff --check
if ($LASTEXITCODE -ne 0) { throw 'local diff check failed' }
```

No local build/test substitute is accepted. If any required remote command,
snapshot transfer, database setup, or teardown cannot run, report the exact
blocker and do not claim completion.

## Handoff to Plan 18

- [ ] Record the five-file diff and all focused command evidence.
- [ ] Confirm no spec/migration/db-query/SQLC/downstream/shared-runtime file
      changed.
- [ ] Provide Plan 18 reviewers the immutable base/head SHAs and exact
      selectors; reviewers must remain read-only.
- [ ] Keep the scoped decision separate from production readiness:
      `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`.
