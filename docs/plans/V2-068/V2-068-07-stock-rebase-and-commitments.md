# V2-068 Stock Rebase And Commitments Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` or `executing-plans`; apply `ponytail:ponytail` at `full` intensity. Track every checkbox.

**Goal:** Implement the single stock-account authority, import rebase seam, commitment/consumption rules, and concurrency proof without giving catalog another transaction or creating holds.

**Architecture:** Private pgx account/commitment SQL lives in `orderroot`; `orderroot_rebase_listing_stock_account()` is the sole production rebase authority and the trigger calls it in the catalog transaction. Go owns commitment, consumption, and release decisions but does not duplicate the rebase algorithm. The trigger/function design remains blocked until the V2-025/V2-068 amendment accepts this transaction-free seam. V2-024/V2-025 owners alone change catalog publication code.

**Tech Stack:** Go, pgx, PostgreSQL trigger/constraints, V2-024 catalog publish.

---

## Scope And Dependencies

- Create `services/core/internal/orderroot/stock_account.go`, `stock_account_test.go`, `stock_rebase_test.go`, `stock_commitment.go`, `stock_commitment_test.go`, `stock_postgres.go`, `stock_postgres_test.go`, `stock_postgres_integration_test.go`, and `services/core/migrations/202607220068_v2_068_stock_rebase.sql`; consume `services/core/internal/orderroot/testdata/v2_068_stock_cases.json` without editing other fixtures. `stock_rebase_test.go` is a consumer/migration contract test; there is no production `stock_rebase.go` algorithm.
- Create the exclusively owned additive migration `services/core/migrations/202607220068_v2_068_stock_rebase.sql` containing `orderroot_rebase_listing_stock_account()` and the `stock_snapshot` trigger. Do not edit Plan 03's landed base migration.
- Do not modify `internal/catalog/**` or global SQLC files. Before this plan's migration work, the V2-024/V2-025 owner must merge checked `N.000 -> int64`, attested observation provenance, stable ascending `ListingID` apply ordering, and effective-ATS reads by changing `services/core/internal/db/queries/v2_024_catalog.sql`, regenerating `services/core/internal/db/queries_v2_024.go`, and testing `services/core/internal/db/v2_024_catalog_queries_test.go`, catalog read handlers, checkout snapshots, imports, commitments, release, consumption, and suppression.
- Required skills: Plan 00 defaults plus `codebase-design`, `golang-database`, `golang-concurrency`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `zapna-paise-discipline`, `review-failure-invariants`; Luna review `xhigh`.
- Depends on Plan 02, V2-024, and a reviewed/merged V2-025 contract that adds attested `source_observed_at`, provenance, checked whole-pack conversion, stable ascending apply ordering, and a transaction composition amendment reconciled with V2-068. Live DB tests depend on Plan 04. Pure arithmetic may proceed in parallel, but migration/trigger/function implementation is blocked until those contracts merge; `freshness_at` is forbidden as observation time.

## Exact Invariants

```text
available = max(0,
  imported_on_hand
  - active_unfulfilled_commitments
  - fulfilled_consumption_after_source_observed_at)
```

- Account source version/time/provenance never regresses. Duplicate source application is a no-op. Every quantity is a non-negative whole-pack `int64` derived from canonical `N.000`. Fixtures carry V2-025's attested `source_observed_at` and provenance identifier exactly after merge.
- Import/update of `stock_snapshot` invokes the trigger in the catalog transaction. After locking the account, `orderroot_rebase_listing_stock_account()` derives `consumption_after_new_observation` with checked `SUM(quantity_whole_packs)` from immutable `stock_consumption_ledger` rows in the same full listing scope where `occurred_at > imported.source_observed_at` (strictly greater; equality is assumed represented in the new source snapshot). That one SQL function replaces the account's old observation-relative aggregate, preserves active commitments, and appends one deduplicated exception when raw availability is negative. It never carries the aggregate relative to the old observation forward.
- Publish inputs are sorted before any listing/stock update. Admission later locks snapshot/account pairs in ascending listing ID in the same relative order, preventing trigger/admission inversion.
- Commit all lines or none. No negative account/commitment quantity and no partial group is visible. `stock.commitment_conflict` carries only safe listing/current availability facts.
- Fulfilled consumption and release are keyed by the authoritative lifecycle `(producer,source_fact_id)` pair plus effect coordinates, never by the fact ID alone. Every group/line terminal write persists both source columns; every consumption ledger row persists both source columns; the same producer/fact/effect replays as a no-op, while the same fact ID from another producer is an independent canonical fact. Overcommitment exception creation never auto-reconciles or mutates an accepted order.
- `EffectSetListingAvailabilityZero` sets the account suppression producer/fact pair and effective ATS zero in the same order-root transaction as line release. Import rebase preserves that pair and suppression. Only a future merged V2-057 operator-review fact may clear it; V2-068 creates no ad hoc recovery route.

## Tasks

After every pure stock-rule micro-step run `Push-Location services/core; go test ./internal/orderroot -run 'TestStock|TestCommitment' -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`; after every rebase/persistence/concurrency micro-step run `Push-Location services/core; go test -tags=integration ./internal/orderroot -run 'Test(FirstImport|DuplicateImport|ObservationBoundary|ImportRollback|ImportVsConsumption|ImportVsAdmission|LastStock|UnavailableSuppression)' -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`. RED must name the absent calculation or transaction invariant; GREEN is exit `0`.

`listing_stock_account.version` is the monotonic quote invalidation version. Every effective account mutation increments it exactly once in the same `UPDATE`: successful commitment, effective release, consumption, first picker-unavailable suppression, and each accepted import rebase, even when the recalculated ATS happens to equal its previous value. Replay/no-op (`UPDATE ... WHERE` returns no row), duplicate source fact, or already-suppressed repeat does not increment. Every mutation includes `version < 9223372036854775807`; exhaustion returns the existing generic system dependency problem, rolls back, and requires operator repair—never wraps. Quote creation freezes this version and admission requires exact equality after locking, not merely sufficient ATS. Tests cover one increment per operation, replay stability, equal-ATS import change, overflow rollback, preview/import and quote/admission concurrency, and projection exposure of the new version.

The exact pure Go API is:

```go
func DecideCommitments(accounts []StockAccount, lines []CommitmentLine) (CommitmentDecision, error)
func ApplyConsumption(account StockAccount, fact ConsumptionFact) (StockDecision, error)
func ReleaseCommitments(account StockAccount, fact ReleaseFact) (StockDecision, error)
```

- [ ] Add `TestFirstImport` against the live SQL function; run RED; implement only initialization and checked whole-pack assignment in `orderroot_rebase_listing_stock_account()`; run GREEN.
- [ ] Add older, duplicate, newer, active-commitment, consumption strictly before/equal/after the new observation, changed old-versus-new observation aggregate, negative clamp, and exception-dedup fixture cases individually against the same SQL function. Reject a negative/overflowed derived aggregate. After each RED add one SQL branch/checked arithmetic operation and rerun the named subtest.
- [ ] Add `TestDecideCommitments_SortsAndCommitsAllLines`; run RED; implement unique ascending ID normalization. Add insufficient-second-line RED; implement decision-only all-or-none; run GREEN.
- [ ] Add consumption replay, release replay, suppression persistence, producer-qualified identity, and integer-bound tests separately; implement one transition per GREEN. Prove same producer/fact/effect is a no-op, same fact ID from a different producer creates a separately attributable effect, and rollback leaves neither half of any producer/fact pair.
- [ ] Add migration-contract RED for function, trigger, observation/provenance columns, strict `occurred_at > new source_observed_at` ledger sum, supporting index, recursion guard, and refusing down. Only after the accepted spec amendment, add one SQL object at a time and rerun its named assertion.
- [ ] Use a trigger recursion condition that reacts only when the merged V2-025 source observation/provenance tuple changes; projection-only changes must not invoke rebase. Add RED/GREEN tests before writing the trigger body.
- [ ] Add each live scenario as a separate test (`FirstImport`, `DuplicateImport`, `ObservationBoundary`, `ImportRollback`, `ImportVsConsumption`, `ImportVsAdmission`, `LastStock`, `UnavailableSuppression`) with barriers and a two-second statement timeout; implement the minimum SQL needed for each GREEN. In `ImportVsConsumption`, prove both commit orders yield the same account aggregate relative to the new observation and no ledger row is lost/double-counted.
- [ ] Run the merged catalog-owner tests unchanged and record their commit SHA/output before this slice may merge.

- [ ] **Task 1: Add failing stock tests.** Drive commitment/consumption/release fixture cases in pure Go and drive every rebase fixture through the live SQL function: first import, newer/older/duplicate observation, active commitments, before/after observation consumption, negative clamp/exception, multi-line all-or-none, replay, release, producer-qualified same-ID/different-producer effects, rollback, and integer bounds.
- [ ] **Task 2: Implement pure non-rebase arithmetic.** Add `DecideCommitments`, `ApplyConsumption`, and `ReleaseCommitments` with checked sums/subtractions. No generic inventory framework and no Go copy of the rebase function.
- [ ] **Task 3: Verify the merged catalog-owner seam without editing it.** Add consumer contract tests in `internal/orderroot/stock_rebase_test.go` that compile against merged V2-024/V2-025 whole-pack/provenance facts and reject fractional, missing-observation, future-observation, and unsorted inputs before locks. Run existing catalog/query tests and assert customer reads show ATS after admission/release/consumption and `0.000` after Unavailable suppression.
- [ ] **Task 4: Implement and test the additive trigger through the real publish path.** First write migration-contract/live RED tests. Then create `202607220068_v2_068_stock_rebase.sql` using merged V2-025 observation fields. Under the locked account, the sole `orderroot_rebase_listing_stock_account()` implementation computes the checked ledger sum for the new observation with the exact strict boundary; `EXPLAIN` must use `stock_consumption_ledger_rebase_idx`. Execute every shared fixture directly against the function, then execute V2-024 publish and prove account creation/rebase/exception occur atomically; force a later publish failure and prove snapshot, derived aggregate, account, and exception all roll back.
- [ ] **Task 5: Implement private commitment SQL and concurrency tests.** Lock snapshot/account pairs ascending, run simultaneous import/admission and two admissions for last stock, assert no deadlock, no oversell, deterministic loser, correct source version, and invariant-preserving rollback.
- [ ] **Task 6: Verify and commit.** Commit only named `orderroot` files and `202607220068_v2_068_stock_rebase.sql` with `git commit -m "feat(v2-068): add stock commitment authority"`.

## Verification

```powershell
Push-Location services/core
go test ./internal/orderroot -run 'Test(Stock|Rebase|Commitment|QuantityWholePacks|PublishOrder)' -count=1
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
if ([string]::IsNullOrWhiteSpace($env:ZAPNA_TEST_DATABASE_URL)) { Pop-Location; throw 'ZAPNA_TEST_DATABASE_URL is required' }
go test -v -tags=integration ./internal/orderroot -run 'Test(FirstImport|DuplicateImport|ObservationBoundary|ImportRollback|ImportVsConsumption|ImportVsAdmission|LastStock|UnavailableSuppression)' -count=1
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-068
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --check
```

On Linux/cloud worker additionally run `go test -race ./internal/orderroot -count=1`; Windows inability to run race is a recorded external blocker, not a pass. Plan 08 approval is required.
