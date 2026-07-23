# V2-067 Profile And Address Store Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: use `executing-plans` or
> `subagent-driven-development`, Ponytail full, `codebase-design`,
> `golang-database`, `golang-security`, `golang-testing`,
> `zapna-with-tenant`, `zapna-pii-scrubber-india`,
> `verification-before-completion`, and `requesting-code-review`.

**Goal:** Add the first reserved V2-067 migration and a tenant-safe store for
customer profile, immutable confirmed address versions, and one selected
address/version.

**Bounded scope:** This slice does not persist receiver data, complete
idempotency, register a route, edit SQLC/generated files, wire runtime, decide
serviceability, or call V2-068.

**Architecture:** Four V2-067 tables use forced tenant-and-customer-actor RLS
and explicit customer ownership predicates. A completely unexported repository
accepts an existing transaction; only Plan 05's module can enter
`db.WithTenant` and compose repository writes with audit and idempotency. No
direct repository or mutator is available to another package.

**Tech Stack:** PostgreSQL 16.8, Goose v3, pgx v5, V2-004 `db.WithTenant`,
real NOBYPASSRLS integration tests.

---

## Hard Prerequisites

- Plan 02 verdict is `APPROVE_SLICE_SCOPE`.
- The V2-004 forward migration-authority remediation is merged to the
  reconciled trunk and freshly verified. Its amendment acceptance, namespace/
  default-ACL/temp-path checks, and product migration execution path must be
  active. A clean but unimplemented worktree is not sufficient.
- Rebase is forbidden. Update the implementation base only by the coordinator's
  reviewed merge route.

## Exact Files

- Create:
  `services/core/migrations/202607230067_v2_067_customer_context.sql`
- Create: `services/core/internal/customercontext/store.go`
- Create: `services/core/internal/customercontext/store_test.go`
- Create:
  `services/core/internal/customercontext/store_integration_test.go`

Do not edit `services/core/sqlc.yaml`, `internal/db`, generated query files,
central test manifests, routes, OpenAPI, generated clients, or Plan 05 files.

## Reservation Gate

Before coding and immediately before merge:

```powershell
$ids=@('202607230067','v2_067_customer_context')
$roots=git worktree list --porcelain |
  Where-Object { $_ -like 'worktree *' } |
  ForEach-Object { $_.Substring('worktree '.Length) }
$matches=@()
foreach($root in $roots) {
  foreach($id in $ids) {
    $found=rg -l $id (Join-Path $root 'services/core/migrations') -g '*.sql'
    if($LASTEXITCODE -notin 0,1){exit $LASTEXITCODE}
    $matches += $found
  }
}
$unique=@($matches | Sort-Object -Unique)
if($unique.Count -gt 1){throw "V2-067 migration collision: $($unique -join ', ')"}
```

Expected before creation: no SQL file. Expected after creation: exactly the
owned filename. Any other result blocks.

## Exact Schema Contract

The one migration creates these four tables in `public`:

### `customer_profile`

- `(tenant_id uuid, customer_actor_id uuid)` primary key.
- `customer_actor_id` foreign key to V2-026 `auth_actor_identity(actor_id)`.
- `display_name text`, `phone_e164 text`, `language_code text NOT NULL DEFAULT
  'en'`, positive `version`, `updated_at`, `created_at`, optional
  `minimized_at`.
- Active rows require non-null display name/phone; minimized rows require both
  null. Name length `1..120`, language exactly `en`, phone check
  `^\+91[6-9][0-9]{9}$`.
- `phone_e164` is initialized only from the V2-026 normalized authenticated
  phone adapter. It is V2-067 contact/display data, cannot be used to resolve
  identity or start a session, and has no generic update operation.

### `customer_address`

- `address_id uuid` primary key and unique
  `(tenant_id,customer_actor_id,address_id)`.
- V2-026 customer FK, positive `current_version`, state `active|minimized`,
  timestamps.
- State `minimized` is schema support only; Plan 03 exposes no minimize
  mutation.

### `customer_address_version`

- `address_version_id uuid` primary key; tenant/customer/address identity,
  positive `address_version`, structured text, pincode/country, integer
  `latitude_e6`/`longitude_e6`, `confirmation_ref uuid`, `confirmed_at`,
  `created_at`, optional `minimized_at`.
- Unique `(tenant_id,customer_actor_id,address_id,address_version)` and
  `(tenant_id,customer_actor_id,address_id,address_version_id,address_version)`.
- Composite FK to `customer_address`.
- Exact text/phone/coordinate checks match Plan 01; country is `IN`.
- Active rows require all direct address/coordinate fields; minimized rows
  require them null while opaque IDs, versions, confirmation reference/time,
  and timestamps remain.

### `customer_address_selection`

- Primary key `(tenant_id,customer_actor_id)`.
- Selected address ID/version ID/version, positive monotonic
  `selection_version`, `selected_at`, timestamps.
- Composite FK to the exact immutable address-version tuple.
- No cart, quote, order, serviceability, store, or outlet columns.

For all tables:

```sql
ALTER TABLE <table> ENABLE ROW LEVEL SECURITY;
ALTER TABLE <table> FORCE ROW LEVEL SECURITY;
CREATE POLICY <table>_customer_isolation ON <table>
  FOR ALL
  USING (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    AND customer_actor_id::text =
      NULLIF(current_setting('app.actor_id', true), '')
  )
  WITH CHECK (
    tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid
    AND customer_actor_id::text =
      NULLIF(current_setting('app.actor_id', true), '')
  );
```

Use explicit per-object owner/runtime grants required by the verified V2-004
migration authority; do not alter default privileges. Down migration first
checks all four tables are empty and raises
`v2_067_down_requires_empty_customer_context` otherwise, then drops selection,
version, address, profile child-first. Production code rollback leaves additive
tables and audit/idempotency facts intact.

Do not invent a V2-067 field-encryption system: none is an accepted shared
foundation at the pinned base. This slice relies on the platform database
encryption-at-rest boundary, least-privilege grants, forced tenant-and-actor
RLS, private repository access, and PII-free observability. A future accepted
shared security spec may add encryption without changing these fact
interfaces.

## Private Repository Contract And Concurrency

Keep the repository type, constructor, interface, methods, and transaction
helpers unexported. Tests use the same package. Implement:

```go
type repository interface {
    loadFacts(context.Context, db.Tx, CustomerRef) (CustomerFacts, error)
    createProfile(context.Context, db.Tx, CustomerRef, createProfile) (ProfileFacts, error)
    renameProfile(context.Context, db.Tx, CustomerRef, renameProfile) (ProfileFacts, error)
    confirmAddress(context.Context, db.Tx, CustomerRef, confirmAddress) (ConfirmedAddressVersion, error)
    selectAddress(context.Context, db.Tx, CustomerRef, selectAddress) (SelectedAddressFacts, error)
}

type createProfile struct {
    displayName string
    phone       authstepup.NormalizedPhone
}

type renameProfile struct {
    displayName            string
    expectedProfileVersion int64
}

type confirmAddress struct {
    addressID             string
    expectedAddressVersion int64
    text                  AddressText
    latitudeE6            int32
    longitudeE6           int32
    confirmationRef       string
    confirmedAt           time.Time
}

type selectAddress struct {
    addressID                string
    addressVersionID         string
    addressVersion           int64
    expectedSelectionVersion int64
}
```

The concrete `postgresRepository` and `newPostgresRepository` remain
unexported in `store.go`. Repository methods never open, commit, or roll back a
transaction. Plan 03 tests call them through a same-package harness whose only
entry is `db.WithTenant`; Plan 05 owns the sole exported authenticated module
and the production transaction boundary. Use the existing `internal/db.Tx`
interface passed by `db.WithTenant`; do not require `pgx.Tx`, because the
shared idempotency and audit transaction APIs also consume `db.Tx`.

- Create profile verifies the referenced V2-026 row is active/customer. It
  inserts version 1. A duplicate returns the current row only for an exact
  idempotent service composition; Plan 05 owns public replay behavior.
- Rename profile locks the row and requires exact expected profile version.
  It cannot change phone.
- Confirm address locks/creates the stable address root, requires expected
  current version (`0` only for new address), inserts exactly one immutable
  version, and updates the root version in the same transaction.
- Select address locks the address root and selection row, requires the
  requested address version to equal the root's current active version, then
  insert/version-increments selection. It never edits the address version.
- Loads and every mutation predicate contain tenant and customer actor even
  under RLS. Hidden/wrong-owner rows return
  `customer_context.address_not_found`, not cross-tenant existence.
- Use parameterized pgx SQL, context-aware calls, database time, `FOR UPDATE`
  for version changes, and check affected row counts.

## Ordered RED/GREEN Tasks

### Task 1: Migration shape and constraints

Required skills: Ponytail full, `golang-database`, `golang-security`,
`golang-testing`, and `zapna-with-tenant`.

- [ ] RED: create integration tests that require the exact four tables,
  composite keys, FK to V2-026 identity, checks, forced RLS, empty-only Down,
  and no receiver/order columns.
- [ ] Run:

```powershell
scripts/worker.ps1 run -RemoteCommand 'cd services/core && go test -tags=integration ./internal/customercontext -run "^TestV2067CustomerContextMigration" -count=1'
```

Expected RED: migration/table missing.
- [ ] GREEN: write the exact migration contract and rerun; expected PASS.

### Task 2: Forced-RLS ownership matrix

Required skills: Ponytail full, `golang-database`, `golang-security`,
`golang-testing`, `zapna-with-tenant`, and `zapna-pii-scrubber-india`.

- [ ] RED/GREEN two tenants that reuse one globally valid customer actor UUID
  with distinct globally unique address UUIDs, two customers in one tenant,
  missing tenant context, wrong actor query predicates, and the runtime
  NOBYPASSRLS role. Separately prove a duplicate global `address_id` is
  rejected rather than used as an isolation fixture.
- [ ] Prove forced RLS itself hides cross-tenant rows and same-tenant
  other-customer rows, including attempts that omit or falsify explicit query
  predicates. Prove the owner/migrator role is not the tested runtime.
- [ ] Run the exact migration test selector; expected PASS with zero skip.

### Task 3: Profile RED/GREEN

Required skills: Ponytail full, `domain-modeling`, `golang-database`,
`golang-security`, `golang-testing`, and `zapna-pii-scrubber-india`.

- [ ] RED/GREEN create, duplicate, rename with expected version, stale rename,
  phone immutability, inactive/non-customer V2-026 actor, audit-free rollback
  seam, and safe error text.
- [ ] Run:

```powershell
scripts/worker.ps1 run -RemoteCommand 'cd services/core && go test ./internal/customercontext -run "^TestStore(Profile|Identity)" -count=1'
```

Expected: PASS.

### Task 4: Address and selection RED/GREEN

Required skills: Ponytail full, `domain-modeling`, `golang-database`,
`golang-security`, `golang-testing`, and `zapna-with-tenant`.

- [ ] RED/GREEN new address version 1, sequential edits, concurrent same
  expected version with one winner, no-op rollback on failure, stale selection,
  same-tenant wrong customer, cross-tenant hiding, immutable old version, and
  selected facts embedding the exact version.
- [ ] Run:

```powershell
scripts/worker.ps1 run -RemoteCommand 'cd services/core && go test ./internal/customercontext -run "^TestStore(Address|Selection)" -count=1'
```

Expected: PASS.

### Task 5: Focused migration/store gate

Required skills: `using-git-worktrees`, `zapna-cloud-worker`, and
`verification-before-completion`.

- [ ] Run remotely:

```powershell
scripts/worker.ps1 run -RemoteCommand 'corepack pnpm db:migration:check --report json --spec V2-067'
scripts/worker.ps1 run -RemoteCommand 'cd services/core && test -z "$(gofmt -l internal/customercontext/store*.go)" && go test ./internal/customercontext -count=1 && ZAPNA_REQUIRE_INTEGRATION_DB=1 go test -tags=integration ./internal/customercontext ./internal/db -count=1 && go test -race ./internal/customercontext -count=1'
```

Expected: every command exits `0`; real database/RLS tests are unskipped.
- [ ] Run local `git diff --check`.
- [ ] Stage only the four exact files and commit:

```powershell
git add services/core/migrations/202607230067_v2_067_customer_context.sql `
  services/core/internal/customercontext/store.go `
  services/core/internal/customercontext/store_test.go `
  services/core/internal/customercontext/store_integration_test.go
git commit -m "feat(v2-067): persist customer profiles and addresses"
```

- [ ] Request Plan 04 review before Plan 05.

## Acceptance Criteria

- [ ] Exactly one collision-free migration owns exactly four tables.
- [ ] V2-026 actor identity is referenced, never copied.
- [ ] RLS is enabled/forced, requires tenant plus authenticated customer actor,
  and customer ownership is explicit in every query.
- [ ] Repository and mutator symbols are unexported; only Plan 05 can publish
  the authenticated fact/mutation seam.
- [ ] Address versions remain immutable; selection is one monotonic fact.
- [ ] Down cannot destroy live data; code rollback preserves facts.
- [ ] No receiver, route, SQLC, generated, V2-068, or central runtime path
  changed.
