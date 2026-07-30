# V2-025 Atomic In-Process Apply Plan

**Goal:** Apply one approved import through a deep in-process publisher so
V2-004 idempotency, V2-025 workflow state, V2-024 catalog publication, and
focused V2-068 stock rebase commit or roll back together.

**Architecture:** `internal/catalogimport` owns the one transaction-opening
command. It composes the reviewed transaction-free V2-024 Plan 14 catalog seam
and the transaction-free focused V2-068 rebase seam. Do not create an HTTP
client or a second transaction owner. The existing legacy V2-024 HTTP handler
continues to delegate to the catalog seam inside its own legacy transaction;
V2-025 never calls that handler.

## Preconditions

- Plans 01-03 are merged and review-clean.
- Focused V2-068 migration/rebase contract is merged on the selected current
  base. If it is not, catalog-only apply may be tested behind a closed stock
  guard, but the V2-025 apply endpoint cannot be enabled or declared complete.
- V2-004 `BeginTx`, `CompleteStoredResponseTx`, prepared completion, explicit
  retry/restart, and durable replay are available.
- Reconcile overlapping edits in current `internal/catalog`; never overwrite
  another worktree's changes.

## Owned production paths

Prefer these small additions/edits:

- `services/core/internal/catalogimport/apply.go`
- `services/core/internal/catalogimport/apply_postgres.go`
- `services/core/internal/catalogimport/apply_test.go`
- `services/core/internal/catalogimport/apply_postgres_integration_test.go`
- `services/core/internal/catalogimport/recovery.go`
- `services/core/internal/catalogimport/recovery_test.go`
- `services/core/internal/catalogimport/recovery_postgres_integration_test.go`
- minimal V2-025 query/store additions required for run, approval, ledger,
  audit, and exact response ownership
- transaction-bound adapter tests proving delegation to V2-024 and V2-068

V2-024 Plan 14 and focused V2-068 are prerequisites and own their respective
production/query files. Do not expose `db.Tx` in the exported facade, call the
legacy route, add a provider call, make `catalogimport` own V2-024/V2-068 SQL,
or let either dependency open a nested transaction.

## Facade

Implement the semantic shape:

```go
type ApprovedImportApplier interface {
    ApplyApprovedImport(context.Context, ApprovedImportCommand) (SealedApplyResult, error)
}
```

The command contains trusted tenant/store/outlet/actor/request coordinates,
idempotency key and canonical request hash, import-run/apply-ledger/version,
preview/approved-row/approval/provenance hashes, and no caller-supplied
mutation counts or before/after hash.

## Exact transaction and lock order

The V2-025 `ApplyApprovedImport` implementation owns one
`coredb.WithTenant` call:

1. `BeginTx` using the final apply scope/key/hash. Handle replay, in-progress,
   terminal replay, and key reuse before domain writes.
2. Lock import run, active approval evidence, pending apply ledger, then
   approved decisions in stable staged-row order. Recheck exact versions,
   hashes, actors, counts, provenance, guard snapshot, and `approved` state.
3. Bind V2-024 Plan 14 to the current transaction and call `Prepare`; it locks
   the V2-024 outlet scope, affected products/listings, compatibility siblings,
   validates compatibility and transactional V2-029 readiness, and computes
   the protected before-state.
4. Call V2-024 `ApplyCatalog`; it writes catalog rows and creates only a
   zero/unknown V2-024 snapshot for each new listing. The V2-068 coverage
   mechanism creates the matching zero/unknown account in the same
   transaction. It returns the exact protected stock inputs expected before
   finalization.
5. Normalize all existing and newly created listing IDs. For each ascending
   ID, lock `stock_snapshot` then `listing_stock_account`. Reject
   duplicate/unsorted coordinates, missing bootstrap rows, and unexpected
   versions before rebase.
6. For each stock row, preserve the
   immutable imported source fact, invoke the V2-068 pure rebase decision, write
   the account, bounded exception, and V2-024 current projection. Never write
   approved imported on-hand directly into `quantity_available`.
7. Pass the exact V2-068 projection results to V2-024 `Finalize`; it rejects
   any missing/mismatched result, computes the protected after-state, and
   inserts one V2-024 receipt carrying `apply_ledger_id`.
8. Transition the V2-025 ledger/run to applied, append the V2-025 safe audit,
   seal exact bytes, prepare and `CompleteStoredResponseTx`.
9. Commit, publish prepared completion, and return the same sealed bytes.

The V2-068 formula is:

```text
available = max(0, imported_on_hand
  - active_unfulfilled_commitments
  - fulfilled_consumption strictly after source_observed_at)
```

Preserve online suppression; suppressed projection remains zero. A lower
import records one idempotent overcommitment exception and never cancels or
rewrites an accepted commitment/order. Use whole packs only and the V2-024
fixed-scale wire/database representation.

## Failure and recovery

- Every injected failure before commit leaves workflow state, catalog,
  account, projection, exception, both ledgers, audit, and idempotency
  completion unchanged.
- No in-process retry for `40001`, `40P01`, cancellation, unknown database
  error, or ambiguous commit.
- Same-key replay loads exact durable bytes. Ambiguous completion returns
  success only after exact durable response/digest verification.
- A retryable failure transition requires caller-owned durable proof that the
  whole transaction did not commit.

Implement a protected `RepairApply` command before exposing the repair route.
It owns no alternate catalog/stock path. In a tenant transaction it binds
V2-004 idempotency, locks run/approval/apply ledger and the linked V2-024
receipt, and reconciles only durable facts:

- confirmed rollback with no receipt/domain effects may CAS
  `repair_required|failed` to a fresh pending attempt using a new attempt
  fence while preserving the frozen approval hashes;
- a confirmed committed receipt whose scope/run/ledger, hashes, counts, audit,
  and stored response all agree returns the exact durable replay and CASes the
  workflow to its committed terminal state without repeating effects;
- absent, partial, mismatched, or ambiguous facts remain
  `repair_required` and fail closed for operator escalation;
- a protected roll-forward may only complete missing V2-025 workflow metadata
  after proving the catalog/stock transaction committed atomically; it may not
  republish, rebase, manufacture a receipt, or infer success from transport
  timeout.

Before any recovery CAS, insert one immutable
`catalog_apply_recovery_evidence` row in the same transaction. It binds the
locked scope/ledger/run/prior versions, closed durable-outcome classification,
target transition, protected-action audit digest, actor, new V2-004
attempt/fence coordinate digest, and exact receipt/result fact digest when
applicable. The CAS names that evidence ID; the database trigger independently
requires every bound coordinate to match. No raw step-up proof, idempotency
key, response, catalog/stock fact, or secret is persisted.

Every repair transition requires expected ledger/run versions, the exact
`catalog.import.repair` capability and step-up proof, actor/audit facts,
canonical request hash, immutable matching recovery evidence, and durable
V2-004 exact-response completion. Concurrent repair/apply and repeat repair are
CAS/idempotency safe.

## Required tests

- approval revoked/hash drift/row-version drift immediately before apply;
- identical replay, key reuse, concurrent same key, concurrent different key
  against one ledger;
- lock-trace assertion for the exact order above;
- stock rows whose UUID order differs from listing order;
- brand-new product/listing import, concurrent same-identity creation in both
  arrival orders, exact zero/unknown snapshot/account bootstrap versions, and
  rollback at every bootstrap/lock boundary;
- import versus order admission with barriers, no sleeps and no deadlock;
- active commitment, release, post-observation consumption boundary,
  pre-observation exclusion, lower-import clamp, exception replay,
  suppression, version increments, and whole-pack rejection;
- rollback after every write boundary and commit-failure response suppression;
- two tenants/wrong store/outlet RLS;
- one-to-one V2-025 ledger/V2-024 receipt and exact count/hash agreement;
- staged V2-024 Prepare/ApplyCatalog/V2-068/Finalize order, finalization
  mismatch denial, single-use prepared value, and no nested `WithTenant`;
- deletion test proving apply works without the legacy HTTP route/client.
- confirmed rollback retry, confirmed committed exact replay, ambiguous/mixed
  fact denial, protected repair CAS, concurrent repair/apply, audit failure,
  response-completion failure, and proof of no duplicate catalog/stock effect.
- missing, forged, stale, reused, wrong-scope, or mismatched recovery evidence
  cannot authorize a transition; concurrent attempt fences produce one winner.

## Focused verification

```powershell
Push-Location services/core
gofmt -w internal/catalogimport
go test -count=1 -v ./internal/catalogimport ./internal/catalog ./internal/orderroot -run 'Test(ApprovedImport|CatalogPublish|StockRebase|Concurrent|Rollback|Ambiguous)'
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
go vet ./internal/catalogimport ./internal/catalog ./internal/orderroot
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
```

Run these additional exact commands through `zapna-cloud-worker`, with
`ZAPNA_AUTHORITY_TEST_CLUSTER_URL` present and selected skips treated as
failures. Pass each complete block as
`& 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1' run -RemoteCommand '<block>'`:

```powershell
Push-Location services/core; $env:ZAPNA_REQUIRE_INTEGRATION_DB='1'; go test -tags=integration -p=1 -count=1 -v ./internal/catalogimport ./internal/catalog ./internal/orderroot -run 'Test(ApprovedImport|RepairApply|CatalogPublish|StockRebase|Concurrent|Rollback|Ambiguous)'; $code=$LASTEXITCODE; Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; $env:ZAPNA_REQUIRE_INTEGRATION_DB='1'; go test -race -tags=integration -p=1 -count=1 -v ./internal/catalogimport ./internal/orderroot -run 'Test(ApprovedImport|RepairApply|ImportAdmission|Concurrent|Rollback|Ambiguous)'; $code=$LASTEXITCODE; Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB; Pop-Location; if ($code -ne 0) { exit $code }
```

Record exact commands, cwd, exits, selected/pass/fail/skip counts (zero skips),
durations, and report paths. Run `git diff --check` locally. Independent
`codex-auto-review` at `xhigh` must cover
concurrency/failure/security; use xhigh for RLS/privacy/migration findings.
Terra adjudicates source ownership. Valid P0-P2 findings restart repair,
verification, and review.
