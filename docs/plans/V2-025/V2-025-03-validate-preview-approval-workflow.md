# V2-025 Validate, Preview, Decision, And Approval Workflow Plan

**Goal:** Implement tenant-scoped import-run creation, deterministic
validation/preview, row decisions, protected approval/revocation, and creation
of one pending apply ledger.

**Architecture:** `catalogimport.Service` is the sole workflow interface.
Postgres adapters use one V2-004 tenant transaction per mutation and the
generated Plan 02 queries. Validation consumes V2-033 staged evidence and
V2-029 image readiness; optional V2-035 output is evidence only. No workflow
action writes V2-024 catalog rows.

## Preconditions and owned files

Plans 01 and 02 must be merged, freshly verified, and review-clean.

Own:

- `services/core/internal/catalogimport/service.go`
- `services/core/internal/catalogimport/postgres.go`
- `services/core/internal/catalogimport/create.go`
- `services/core/internal/catalogimport/validate.go`
- `services/core/internal/catalogimport/decisions.go`
- `services/core/internal/catalogimport/approval.go`
- matching unit and Postgres integration tests in the same package

Only add fixture cases to Plan 01 fixture arrays; do not rewrite accepted cases.
Do not add HTTP routes, publisher mutations, or V2-068 writes.

## Workflow rules

- Create requires a staged, exact-scope V2-033 parse run and prevents a second
  active V2-025 run for the same parse generation unless the earlier run is
  terminal.
- Validate locks the run, reads stable staged evidence, resolves mapping/image
  facts outside any provider call, computes the Plan 01 preview, replaces only
  the current unapproved decision generation atomically, and transitions to
  `preview_ready`.
- Preview is a read-only stable page plus exact summary/hash/version.
- Row decision requires expected run and row versions. `edit_accept` stores a
  fully normalized approved row, not a patch. Reject/hold never become publish
  rows.
- Any decision mutation after preview recomputes the approved decision-set hash
  and makes prior approval unusable.
- Approve is a protected action. In one tenant transaction it calls V2-004
  transaction-aware idempotency, locks run then decisions, rechecks every
  blocking issue and observation proof, enforces actor/capability separation,
  freezes approval evidence, creates exactly one `pending`
  `catalog_apply_ledger`, seals/completes the exact response, and commits.
- Revoke/supersede locks in the same order and cannot revoke an applying or
  applied ledger.
- Gemini/mapping output cannot auto-approve structured catalog facts. Automatic
  clean decisions remain distinguishable from human decisions.

## Failure behavior

Dependency unavailability, cancellation, hash drift, expected-version
conflict, or audit failure rolls back the mutation. Raw row data, image
references, provenance values, mapping prompts/output, actor IDs, and
idempotency keys never enter logs/metrics/problems. There is no timeout-based
automatic retry/restart; callers use the explicit V2-004 retry contract only
after durable no-side-effect proof.

## TDD order

1. Service guard/default-deny tests before repository calls.
2. Create scope/parse-state/idempotency/concurrent duplicate tests.
3. Deterministic validation and preview replacement rollback tests.
4. Stable paging and cross-tenant concealment tests.
5. Decision expected-version, edit normalization, hash drift, and concurrency.
6. Approval capability, actor separation, provenance freeze, pending-ledger
   creation, exact replay/key reuse, revoke/apply race, and rollback injection.
7. Live two-tenant RLS tests and audit safe-fact assertions.

## Verification

```powershell
Push-Location services/core
gofmt -w internal/catalogimport
go test -count=1 -v ./internal/catalogimport -run 'Test(Create|Validate|Preview|Decision|Approve|Revoke|Postgres|Concurrent)'
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
go vet ./internal/catalogimport
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Run `git diff --check` locally.

Run the required PostgreSQL/RLS suite through `zapna-cloud-worker` from
repository root using
`& 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1' run -RemoteCommand '<block>'`:

```powershell
Push-Location services/core; $env:ZAPNA_REQUIRE_INTEGRATION_DB='1'; go test -tags=integration -p=1 -count=1 -v ./internal/catalogimport -run '^(TestPostgresIntegration|TestRLSIntegration|TestConcurrentIntegration|TestConcurrentMutationMatrixIntegration)$'; $code=$LASTEXITCODE; Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB; Pop-Location; if ($code -ne 0) { exit $code }
```

Require `ZAPNA_AUTHORITY_TEST_CLUSTER_URL`; zero selected tests or any selected
skip blocks completion. Record cwd, exact exit, selected/pass/fail/skip counts,
duration, report path, and disposable-resource cleanup. Then obtain
independent workflow, security, and idempotency review before Plan 04.
