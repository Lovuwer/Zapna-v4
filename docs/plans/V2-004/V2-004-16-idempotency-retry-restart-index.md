# V2-004 Idempotency Retry/Restart Plan Index

> **For agentic workers:** REQUIRED SUB-SKILL: use `writing-plans`,
> `ponytail:ponytail` at `full`, `verification-before-completion`,
> `using-git-worktrees`, and `requesting-code-review`. This is a bounded
> planning/index document; it creates no production code, migrations, SQL,
> generated output, or downstream runtime edits.

**Goal:** Define one bounded V2-004 idempotency retry/restart implementation
slice and one read-only review slice with explicit CAS, terminal replay,
durable recovery, and Memory/Postgres parity.

**Architecture:** Keep the existing idempotency store as the sole authority.
Plan 17 changes only the five reserved files; Plan 18 is read-only. Explicit
restart is an operation a caller must invoke, never middleware behavior. No new
transaction, route, worker, migration, schema, or downstream adapter is added.

**Tech Stack:** Go standard library and existing V2-004 `db.WithTenant`/
Postgres store, `testing`, the existing `worker.ps1` lifecycle, remote focused
`gofmt`/`go test`, and local PowerShell `git diff --check`.

## Slice intent

Make retry/restart behavior explicit and crash-safe for the existing V2-004
idempotency store and middleware. The implementation is one narrow slice in
the five reserved Go files below, followed by a read-only independent review.
The slice must preserve tenant isolation, durable replay semantics, rollback
behavior, and fail-closed recovery without adding a second transaction or
idempotency authority.

## Source authority and immutable starting facts

- Historical planning base SHA (`PLANNING_BASE_SHA`):
  `3280e261131257b0e436a6c62aea4bd5f9b6079f`. This anchors plan ancestry only.
- Implementation base SHA (`IMPLEMENTATION_BASE_SHA`): the exact full SHA of
  the merged reviewed-plan/integration head selected after the plan merge and
  recorded by the coordinator before Wave 2. It is not inferred from a Plan
  16/17/18 document commit.
- Implementation head SHA (`IMPLEMENTATION_HEAD`): the exact full SHA produced
  by Plan 17 after the five-file implementation slice. The five-file gate is
  `IMPLEMENTATION_BASE_SHA..IMPLEMENTATION_HEAD`.
- V2-004 base spec SHA-256: `9B30B9E1B21E1E9CC89BD330970D891BAAC683A4C033105DB3BC9EE1C1DB36D6`.
- Phase 1 execution-program SHA-256: `DAAD419E7CD6278B619724D0D4EFF1A0070A179857BE48A9699552FB59491E4C`.
- Accepted authority-contract commit: `4ba7ab7c65322eaa1195d7ff984de044145df5ef`.
- Accepted amendment SHA-256: `76813DE345A787E6637AA928B41AECD1D5EFB933ED5E09C38B2DBF564DACEE70`; accepted by the sole
  `project_owner`, Joel. No other owner or agent may be invented or inferred.
- Existing review head: `dc08ad27b8e0082734c80a9a25bf02dd788af540`; it is an ancestor of the planning base
  and is historical input, not approval of this slice.

Before Wave 2, the coordinator records the exact implementation base/head
values and checks the historical review ancestry and five-file scope:

```powershell
git rev-parse HEAD
git merge-base --is-ancestor dc08ad27b8e0082734c80a9a25bf02dd788af540 3280e261131257b0e436a6c62aea4bd5f9b6079f
if ($LASTEXITCODE -ne 0) { throw "historical review head is not an ancestor" }
if ([string]::IsNullOrWhiteSpace($env:IMPLEMENTATION_BASE_SHA) -or
    [string]::IsNullOrWhiteSpace($env:IMPLEMENTATION_HEAD)) {
  throw "concrete implementation SHAs are required before Wave 2"
}
git merge-base --is-ancestor $env:IMPLEMENTATION_BASE_SHA $env:IMPLEMENTATION_HEAD
if ($LASTEXITCODE -ne 0) { throw "implementation base is not an ancestor of implementation head" }
git diff --name-only $env:IMPLEMENTATION_BASE_SHA..$env:IMPLEMENTATION_HEAD
git diff --check $env:IMPLEMENTATION_BASE_SHA..$env:IMPLEMENTATION_HEAD
```

The coordinator must record the full `IMPLEMENTATION_BASE_SHA` and its
ancestor proof before Wave 2. Plans 16, 17, and 18 may be ancestors in the
planning history, but none may be substituted as the implementation base or
implementation head.

If any immutable hash differs, stop and update this complete plan set before
touching implementation files.

## Exact implementation ownership

Only the following five implementation files may change in the implementation
slice:

1. `services/core/internal/idempotency/store.go`
2. `services/core/internal/idempotency/postgres_store.go`
3. `services/core/internal/idempotency/middleware.go`
4. `services/core/internal/idempotency/idempotency_test.go`
5. `services/core/internal/idempotency/postgres_store_integration_test.go`

`hash.go` is existing support and is not reserved for this slice. No other Go
file, package, migration, database query/SQL, SQLC output, API/OpenAPI/client,
worker registration, observability schema, or downstream/shared runtime path
may be edited. The plan does not create a new adapter, repository, route,
migration, or feature flag; the existing `Store` contract remains compatible,
with the internal `RetryStore` capability adding only the explicit
CAS/recovery operations defined in Plan 17.

## Contract to implement

The store remains the single authority for a `(tenant, scope, key)` record.
The following transitions and protections are mandatory:

- A same-request-hash `in_progress -> failed_retryable` transition is an
  explicit compare-and-swap (CAS), and is allowed only after the caller proves
  that no domain side effect was committed. The caller supplies an exact safe
  retryable status/body and a bounded opaque proof reference; the caller's
  domain/reconciliation authority owns the real precondition, and the store
  must not infer it from a timeout or an HTTP disconnect.
- `failed_retryable -> in_progress` is an explicit restart operation. It has one
  database/memory winner, requires the same request hash, and is never attempted
  automatically by middleware. A losing restart returns the current durable
  state for safe handling.
- `completed` and `failed_terminal` are protected terminal states. They cannot
  be restarted or overwritten. A completed terminal record replays its exact
  stored status/body and propagates its derived execution checksum; a terminal
  failure returns named `BeginTerminalReplay`, loads the safe stored terminal
  response, and never runs the handler.
- Completion is CAS-safe: only the expected in-progress ownership may publish
  the exact response, and a stale/losing completion cannot overwrite a winner.
- A prepared completion is an intent only. It never flushes success to the
  client and never makes the durable record completed until the owning domain
  transaction commits.
- Recovery may return success only after reading a durable `completed` row with
  the exact response bytes and matching derived execution-binding checksum.
  Missing, malformed, or ambiguous status/bytes fail closed with a safe
  internal problem. The checksum binds prepared/committed/outer stored-response
  bytes and exact durable replay bytes; it is not independent at-rest
  integrity/tamper proof because it is self-derived. Resource-only completions
  remain checksum-free.
- Memory and Postgres implementations expose identical outcomes, error
  classes, CAS rules, and terminal protection for valid identities. Memory
  validates non-empty/trimmed identities; Postgres wrappers additionally retain
  existing `db.WithTenant` UUID/context and RLS rules.

### Replay digest contract

`store.go` owns a versioned, domain-separated, length-delimited SHA-256
execution-binding checksum.
The digest covers, in a fixed order, `tenant`, `scope`, `key`, `request_hash`,
`status`, and the exact replay bytes. The checksum is derived on read/write and
is not persisted as a new column or emitted in raw form in telemetry. It does
not provide independent at-rest integrity or tamper proof because it is
self-derived. Length prefixes prevent delimiter ambiguity; a version/domain
prefix prevents reuse across unrelated payloads. Telemetry may contain only
bounded outcome labels and the existing safe scope/reference fields.

## Work order

1. Plan 17 implements the contract in the five reserved files and adds only
   focused tests.
2. The implementation owner runs the required focused worker commands, local
   `git diff --check`, and records fresh exit evidence. The worker must end in
   exact state `TERMINATED`.
3. Plan 18 dispatches independent Luna xhigh reviewers for storage/concurrency
   and middleware/failure paths. Terra xhigh alone adjudicates source
   authority and the final slice-scope decision. Reviewers are read-only.
4. Any valid P0-P2 finding is reproduced with the smallest focused worker test,
   repaired in the reserved five files only, then reviewed again. A plan/spec/
   authority mismatch stops the slice rather than widening scope.

## Required implementation-plan checklist

- [ ] Read this index and the V2-004 foundation usage guide before coding.
- [ ] Verify all immutable hashes and the ancestor relation above.
- [ ] Before Wave 2, record full `IMPLEMENTATION_BASE_SHA`, prove it is the
      exact merged reviewed-plan/integration head, and record its ancestor
      proof to `IMPLEMENTATION_HEAD`.
- [ ] Confirm the exact five-file reservation and clean unrelated worktree
      status; leave all unrelated changes untouched.
- [ ] Implement explicit CAS/restart/recovery semantics in Plan 17.
- [ ] Add exact focused tests named in Plan 17, including RLS, two tenants,
      explicit tenant-identity validation, concurrency, rollback, and
      ambiguous commit behavior.
- [ ] Run worker lifecycle plus remote `gofmt`/focused tests only; run local
      `git diff --check` only for local diff verification.
- [x] Record the durable plan-creation review below, including the original
      Terra findings as resolved provenance, final Luna review, and Terra's
      final fresh decision.
- [x] Obtain Terra's final fresh rereview and decision under Plan 18.
- [ ] Finish with worker state `TERMINATED`; do not claim production readiness.

## Durable plan-creation review record

The coordinator has populated the durable creation-review record after the
requirements, hash-authority review, repairs, final Luna review, and Terra's
fresh final decision. The recorded timestamp is the coordinator-supplied UTC
review time:

```json
{
  "schema_version": "v2-004.idempotency-retry-restart.plan-review.v1",
  "plan": "V2-004-16/17/18",
  "planning_base_sha": "3280e261131257b0e436a6c62aea4bd5f9b6079f",
  "implementation_base_sha": null,
  "implementation_head_sha": null,
  "spec_sha": "9B30B9E1B21E1E9CC89BD330970D891BAAC683A4C033105DB3BC9EE1C1DB36D6",
  "phase1_program_sha": "DAAD419E7CD6278B619724D0D4EFF1A0070A179857BE48A9699552FB59491E4C",
  "authority_contract_commit": "4ba7ab7c65322eaa1195d7ff984de044145df5ef",
  "amendment_sha": "76813DE345A787E6637AA928B41AECD1D5EFB933ED5E09C38B2DBF564DACEE70",
  "accepted_by": "Joel",
  "reviewers": [
    {"agent": "/root/luna_idempotency_forensics", "model": "gpt-5.6-luna", "effort": "xhigh", "decision": "APPROVE", "basis": "requirements"},
    {"agent": "/root/terra_idempotency_authority", "model": "gpt-5.6-terra", "effort": "xhigh", "decision": "APPROVE", "basis": "hash.go adjudication"}
  ],
  "status": "APPROVED_PLAN_SET",
  "resolved_provenance": {
    "agent": "/root/terra_idempotency_authority",
    "model": "gpt-5.6-terra",
    "effort": "xhigh",
    "decision": "BLOCK_PLAN_SET",
    "findings": {"P1": 2, "P2": 3},
    "repair_status": "resolved_in_plan_revisions"
  },
  "final_luna_review": {
    "agent": "/root/luna_idempotency_plan_final_review",
    "model": "gpt-5.6-luna",
    "effort": "xhigh",
    "decision": "APPROVE_PLAN_SET",
    "findings": {"P0": 0, "P1": 0, "P2": 0},
    "condition": "satisfied"
  },
  "terra_final_fresh_decision": {
    "agent": "/root/terra_idempotency_authority",
    "model": "gpt-5.6-terra",
    "effort": "xhigh",
    "decision": "APPROVE_PLAN_SET",
    "findings": {"P0": 0, "P1": 0, "P2": 0}
  },
  "decision": "APPROVE_PLAN_SET",
  "reviewed_at": "2026-07-26T13:51:15Z"
}
```

The original Terra block (two P1 and three P2 findings) is retained as resolved
provenance. Final Luna's condition is satisfied by this record update, and
Terra's delivered fresh rereview decision is recorded above.
This record is retained by
the coordinator's existing evidence workflow; no fourth file is created by
this plan.

## Explicit non-goals and forbidden widening

- No migration, schema/index change, SQL query, SQLC regeneration, or RLS
  policy edit; use the existing database contract and tests.
- No middleware-driven restart, background reaper, retry scheduler, or worker
  behavior.
- No downstream route, checkout/order, payment, stock, webhook, audit,
  notification, or shared observability runtime changes.
- No raw request body, tenant identity, response payload, or digest material in
  logs/metrics/traces.
- No production-readiness approval. This slice can receive only a scoped
  decision; full readiness remains outside the plan.

## Acceptance criteria

- [ ] `git diff --name-only IMPLEMENTATION_BASE_SHA..IMPLEMENTATION_HEAD` lists
      only the five reserved implementation files.
- [ ] Same-hash failure CAS, explicit single-winner restart, terminal replay,
      completion CAS, prepared-only behavior, and fail-closed recovery are all
      covered by focused tests.
- [ ] Memory/Postgres behavior is parity-tested, including RLS/two tenants,
      explicit tenant-identity validation, concurrency, rollback, and
      ambiguous commit paths.
- [ ] Digest is versioned/domain-separated/length-delimited SHA-256, derived
      but not persisted, and telemetry remains non-sensitive.
- [ ] Remote focused tests and gofmt exit 0; local `git diff --check` exits 0;
      worker is `TERMINATED`.
- [ ] Independent Luna xhigh reviews are complete; Terra xhigh alone records
      source-authority and final `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`.
- [ ] `production_readiness_verdict` remains
      `BLOCK_NOT_PRODUCTION_READY`.
