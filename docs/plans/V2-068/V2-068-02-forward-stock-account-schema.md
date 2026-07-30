# V2-068 Forward Stock-Account Schema Plan

**Goal:** Add current-head stock-account coverage and immutable overcommitment
evidence without importing the stale full order schema or inferring invalid
source provenance.

**Architecture:** One forward-only migration creates only account/exception
objects. A V2-004-authorized bounded all-tenant block creates exactly one
zero/unknown/version-one account per existing V2-024 snapshot. The current
V2-024 projection remains unchanged until an approved V2-025 apply rebases an
account with valid provenance.

## Preconditions

Plan 01 must prove:

- the new migration ID is reserved and collision-free;
- V2-004 dedicated migration authority is merged/accepted;
- the V2-068 owner accepted the current all-tenant proposal/hash;
- the legal old-migration reconciliation path is known before any persistent,
  shared, staging, preview, or production application.

Missing authority, owner acceptance, or migration-ID reservation blocks this
plan. Unknown external applied state blocks deployment, not reviewable source
development on disposable databases, because this plan uses only a new
forward-only migration and preserves the blocker until reconciliation.

## Owned files

- `services/core/migrations/202607300068_v2_068_stock_account_rebase.sql`
- `services/core/internal/db/queries/v2_068_stock_account.sql`
- generated `services/core/internal/db/queries_v2_068.go`
- `services/core/internal/db/v2_068_stock_account_schema_test.go`
- `services/core/internal/db/v2_068_stock_account_integration_test.go`
- minimal SQLC config entry if required

Do not create order/cart/quote/commitment/consumption-ledger tables, edit
`202607200068`, create V2-039 commercial objects, or alter V2-024 migration
bytes.

## Schema

Create `listing_stock_account` scoped by
`(tenant_id,store_id,outlet_id,listing_id)` with:

- imported whole-pack on-hand;
- active unfulfilled commitment counter;
- fulfilled consumption strictly after current observation counter;
- available-to-sell whole packs;
- nullable observation instant, typed provenance/evidence hash, and source
  version;
- nullable complete online-suppression fact;
- positive account version and timestamp;
- composite FK to V2-024 listing;
- nonnegative/check-completeness constraints.

Create immutable `stock_overcommitment_exception` with scoped listing, unique
source/apply fact identity, imported/commitment/consumption quantities,
detected time, and FK to the account. It contains no customer/order/PII.

Enable and force tenant RLS; install exact owner/runtime ACLs and bounded
indexes. Runtime has no bypass role. Immutable exception rows reject
update/delete.

## Conservative bootstrap and continuous coverage

The all-tenant migration:

1. Uses only the merged V2-004 owner/migrator role-switching interface.
2. Locks the forced-RLS `stock_snapshot` source in the accepted mode, proves
   `READ COMMITTED`, grants only temporary exact privileges, switches to the
   migrator, inserts in deterministic scoped-key order, and proves source/target
   key parity for at least two tenants.
3. Creates accounts as zero/unknown/version one. It does not copy
   `quantity_available` into imported on-hand and does not reinterpret
   `freshness_at`, upload/parse/apply time, or server receipt as observation
   provenance.
4. Restores owner, revokes temporary grants, verifies ACL/RLS/owner invariants,
   and commits atomically.

Install a narrow security-invoker same-transaction coverage mechanism for new
`stock_snapshot` inserts. It creates only a zero/unknown account under the
publisher's existing tenant authority. It performs no business rebase.
Plan 03 may replace it only with equivalent same-transaction coverage.
The mechanism is idempotent under scoped uniqueness, creates the account before
the publisher attempts to lock it, and returns/permits verification of the
exact bootstrap version. Barrier tests cover two concurrent attempts to create
the same listing/snapshot/account and rollback after each insert.

## Tests and verification

Cover fresh/pre-migration databases, two tenants, unscoped denial, publisher-
first and migration-first barriers, rollback/retry, runner serialization,
hostile isolation/role/search path, parity failure, grant cleanup, unchanged
source RLS/owner/ACL, continuous coverage, and unknown account behavior.

Run these exact commands from repository root through
`zapna-cloud-worker`:

```powershell
corepack pnpm db:migration:check --report json --spec V2-068
Push-Location services/core; sqlc generate; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; $env:ZAPNA_REQUIRE_INTEGRATION_DB='1'; go test -tags=integration -p=1 -v ./internal/db -run '^TestV2068(StockAccountSchema|StockAccountRLS|StockAccountBootstrap|StockAccountConcurrentCreate)$' -count=1; $code=$LASTEXITCODE; Remove-Item Env:ZAPNA_REQUIRE_INTEGRATION_DB; Pop-Location; if ($code -ne 0) { exit $code }
```

Run `sqlc generate` a second time and require no diff. Require
`ZAPNA_AUTHORITY_TEST_CLUSTER_URL`; missing dedicated Postgres authority,
zero selected tests, or any selected skip blocks completion. Run
`git diff --check` locally. Record exact exits, selected/pass/fail/skip counts,
durations, role/ACL evidence, report paths, and disposable-resource cleanup.
