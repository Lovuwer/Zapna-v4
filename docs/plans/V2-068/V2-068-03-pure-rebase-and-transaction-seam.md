# V2-068 Pure Rebase And Caller-Transaction Seam Plan

**Goal:** Implement the pure rebase rule and generated transaction-bound query
surface used by V2-025 without a SQL trigger, HTTP call, or nested transaction.

**Architecture:** The intended deep `orderroot` module owns pure stock facts and
decisions. Generated V2-068 queries lock/read/write account state on a
caller-owned transaction. V2-025's `catalogimport` command owns orchestration
and commit while invoking V2-024 and V2-068 transaction-bound seams.

## Preconditions and owned paths

Plan 02 is merged and review-clean. If the reviewed `orderroot` contract is not
on current main, manually reconcile only its compatible data-only foundation
before adding these owned files; never merge the stale branch wholesale.

Own:

- `services/core/internal/orderroot/stock_rebase.go`
- `services/core/internal/orderroot/stock_rebase_test.go`
- `services/core/internal/orderroot/testdata/v2_068_stock_rebase_cases.json`
- focused additions to `services/core/internal/db/queries/v2_068_stock_account.sql`
- regenerated `services/core/internal/db/queries_v2_068.go`
- focused query integration tests

Do not add a transaction-opening stock service, SQL business trigger/function,
catalog HTTP client, or duplicate projection table.

## Pure decision

Input facts contain whole-pack imported on-hand, active commitments,
post-observation consumption, current suppression, current account version,
source observation/provenance hash/version, and stable apply/source fact ID.

The decision:

```text
raw = imported_on_hand
    - active_unfulfilled_commitments
    - fulfilled_consumption_strictly_after_source_observed_at
available = max(0, raw)
projected_available = 0 when online-suppressed, otherwise available
```

- Reject negative/non-whole input, incomplete provenance, non-monotonic source
  version, future/ambiguous observation, and arithmetic overflow.
- Preserve commitment and consumption counters byte-for-byte.
- Preserve suppression until an independently authorized operator fact clears
  it; import never clears it.
- Emit one bounded overcommitment decision when `raw < 0`.
- Identical source/apply fact and identical facts are replay/no version change.
- Conflicting reuse of a source/apply fact fails closed.
- A material accepted change increments account/projection versions exactly
  once.

## Query seam

Generate queries to:

- lock `stock_snapshot` by exact scoped listing;
- lock `listing_stock_account` immediately afterward;
- read aggregate counters/source/suppression/version;
- update account with expected version and unchanged preserved counters;
- insert one immutable exception with conflict-safe identical replay;
- update V2-024 projection with expected version and V2-068-derived available;
- verify resulting account/projection.

Queries do not begin/commit and do not take a pool. Plan 04/V2-025 binds them to
the one existing tenant transaction.

## Verification

Fixture/unit cases include zero stock, lower import, active commitments,
consumption exactly before/equal/after observation, suppression, replay,
source-version conflict, exception replay/conflict, overflow, and whole-pack
rejection. Live tests prove query lock order, expected-version CAS, rollback,
RLS, and exact projection agreement.

Run these exact commands through `zapna-cloud-worker` from repository root,
passing each complete block as
`& 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1' run -RemoteCommand '<block>'`:

```powershell
Push-Location services/core; go test -count=1 -v ./internal/orderroot ./internal/db -run '^TestV2068(StockRebase|StockAccountQuery|StockLockOrder|StockRebaseRollback)$'; $code=$LASTEXITCODE; if ($code -eq 0) { go vet ./internal/orderroot ./internal/db; $code=$LASTEXITCODE }; if ($code -eq 0) { sqlc generate; $code=$LASTEXITCODE }; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; $env:ZAPNA_REQUIRE_INTEGRATION_DB='1'; go test -tags=integration -p=1 -count=1 -v ./internal/db -run '^TestV2068(StockAccountQuery|StockLockOrder|StockRebaseRollback)Integration$'; $code=$LASTEXITCODE; Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB; Pop-Location; if ($code -ne 0) { exit $code }
```

Require `ZAPNA_AUTHORITY_TEST_CLUSTER_URL`. Run `sqlc generate` a second time
and require no diff. Zero selected tests or any selected skip blocks
completion. Record cwd, exact exits, selected/pass/fail/skip counts, durations,
and report paths. Run local `git diff --check`. Independent
`codex-auto-review` at `xhigh` reviews arithmetic, replay, failure, and query
safety.
