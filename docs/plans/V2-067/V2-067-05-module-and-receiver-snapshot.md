# V2-067 Transactional Module And Receiver Snapshot Implementation Plan

> **Implementation skills:** `writing-plans`, `codebase-design`,
> `domain-modeling`, Ponytail full, `golang-database`, `golang-security`,
> `golang-testing`, `zapna-with-tenant`, `zapna-idempotency-pattern`,
> `zapna-india-otp-dlt`, `zapna-pii-scrubber-india`,
> `verification-before-completion`, and `zapna-cloud-worker`.

**Goal:** Publish one deep, authenticated, idempotent, audited customer-context
module and privately persist immutable alternate-receiver material without
adding a raw receiver read or reveal seam.

**Prerequisites:** Plan 04 recorded `APPROVE_SLICE_SCOPE`; migration
`202607230067` is merged and verified; the V2-004 migration authority remains
accepted; the second migration reservation is collision-free.

**Bounded scope:** No HTTP/OpenAPI/generated files, central wiring, live
MSG91, cart/quote/order integration, rider reveal/cache, deletion execution,
Android UI, Google provider composition, or V2-068 code.

## Exact Owned Files

Create only:

- `services/core/migrations/202607230167_v2_067_receiver_snapshot.sql`
- `services/core/internal/customercontext/module.go`
- `services/core/internal/customercontext/module_test.go`
- `services/core/internal/customercontext/receiver_store.go`
- `services/core/internal/customercontext/receiver_store_integration_test.go`

Do not edit Plan 01/03 files unless an independently confirmed material
finding requires a separately reviewed repair commit. Do not edit
`internal/authstepup`, `internal/db`, `internal/audit`, `internal/idempotency`,
SQLC, API, HTTP, OpenAPI, generated clients, central runtime, or V2-068 paths.

## Migration Reservation Gate

Before creating the SQL file, scan every registered worktree:

```powershell
$id='202607230167'
$roots=@((git worktree list --porcelain |
  Select-String '^worktree ' |
  ForEach-Object { $_.Line.Substring(9) }))
$matches=@()
foreach($root in $roots){
  $matches += @(Get-ChildItem -LiteralPath (Join-Path $root 'services/core/migrations') -File -ErrorAction SilentlyContinue |
    Where-Object { $_.Name -like "$id*" } |
    ForEach-Object { $_.FullName })
}
$unique=@($matches | Sort-Object -Unique)
if($unique.Count -gt 1){throw "V2-067 receiver migration collision: $($unique -join ', ')"}
```

Expected before creation: no SQL file. Expected after creation: exactly the
owned filename. V2-004 authority not `MERGED_VERIFIED`, another match, or an
unreviewed prerequisite blocks implementation.

## Private Receiver Schema

The migration creates only `public.customer_receiver_snapshot`:

- `receiver_snapshot_id uuid` primary key;
- `tenant_id uuid`, `customer_actor_id uuid`, `address_id uuid`,
  `address_version_id uuid`, positive `address_version`, positive
  `selection_version`;
- private nullable `receiver_name text` and `receiver_phone_e164 text`;
- `alternate_receiver boolean NOT NULL CHECK (alternate_receiver)`;
- `created_at`, optional `minimized_at`;
- composite FK to the exact customer address-version tuple from migration
  `202607230067`, plus a V2-026 customer actor FK;
- active rows require name and phone; minimized rows require both null;
  receiver name follows the 120-rune/control rules and phone matches
  `^\+91[6-9][0-9]{9}$`.

The table is insert-only for the runtime role: grant only `INSERT`, with no
`SELECT`, `UPDATE`, or `DELETE`. Exact idempotency replay comes from the
existing PII-free stored response, never by reading this table. A later
retention/reveal-owned migration must add narrowly scoped service grants;
this tranche cannot activate them.

Enable and force RLS. Both `USING` and `WITH CHECK` require the current
`app.tenant_id` and current `app.actor_id = customer_actor_id`. Use the
verified V2-004 owner/runtime grant pattern. Down raises
`v2_067_down_requires_empty_receiver_snapshot` unless the table is empty.
Application rollback leaves rows, audit, and idempotency history intact.

No accepted shared field-encryption layer exists at the pinned foundation.
Keep raw receiver material within the encrypted-at-rest database boundary,
least grants, forced tenant-and-actor RLS, and private repository. Do not
invent local cryptography.

## Deep Interface And Private Input

Publish one module boundary:

```go
type Module interface {
    Facts(context.Context, authstepup.AuthContext) (CustomerFacts, error)
    Apply(
        ctx context.Context,
        auth authstepup.AuthContext,
        idempotencyKey string,
        mutation Mutation,
    ) (MutationResult, error)
}

type Mutation interface {
    customerContextMutation()
}

type MutationResult struct {
    Profile  *ProfileFacts
    Address  *ConfirmedAddressVersion
    Selected *SelectedAddressFacts
    Receiver *ReceiverSnapshotFacts
}
```

The closed mutation set is `CreateProfile`, `RenameProfile`,
`ConfirmAddress`, `SelectAddress`, and `CreateReceiverSnapshot`.
The fourth `Apply` argument is named `idempotencyKey`; validate it with the
existing `idempotency.ValidateKey(idempotencyKey)` before constructing the
existing `idempotency.Record` and calling `PostgresStore.BeginTx`. Do not add a
V2-067 key type.

The other four mutations are also sealed. Exact factories are:

```go
func NewCreateProfile(
    displayName string,
    phone authstepup.NormalizedPhone,
) (Mutation, error)

func NewRenameProfile(
    displayName string,
    expectedProfileVersion int64,
) (Mutation, error)

func NewConfirmAddress(
    addressID string,
    expectedAddressVersion int64,
    text AddressText,
    latitudeE6 int32,
    longitudeE6 int32,
    confirmationRef string,
    confirmedAt time.Time,
) (Mutation, error)

func NewSelectAddress(
    addressID string,
    addressVersionID string,
    addressVersion int64,
    expectedSelectionVersion int64,
) (Mutation, error)
```

Create-profile accepts only the V2-026-normalized phone. Rename cannot change
phone and requires a positive current profile version. Confirm-address uses an
empty `addressID` plus expected version `0` only to create a new stable address;
an existing canonical UUID requires a positive expected current version.
Address-version ID/version are server-generated. Select-address requires
canonical address/version UUIDs, a positive immutable address version, and
expected selection version `0` only when no prior selection exists. Every
factory validates Plan 01 rules, returns only safe problem codes, and carries
no tenant/actor override.

`CreateReceiverSnapshot` privately carries receiver name and V2-026
`NormalizedPhone`. Its exact factory is:

```go
func NewCreateReceiverSnapshot(
    name string,
    phone authstepup.NormalizedPhone,
    expectedSelectionVersion int64,
) (Mutation, error)
```

The constructor validates without logging, serializing, or echoing either
restricted argument, requires a positive expected selection version, and
returns a sealed mutation whose concrete type and fields are unexported. Its
result is the Plan 01 opaque `ReceiverSnapshotFacts` and never includes
receiver material. In the same transaction, the module locks and re-reads the
customer's selection and requires its version to equal
`expectedSelectionVersion`; drift returns
`customer_context.selection_version_conflict` without inserting or completing
idempotency. Callers cannot provide or override customer, address, or address
version identity.

`Facts` publishes profile and selected immutable address facts to authenticated
customer consumers. It does not expose receiver material or tables.
`CustomerRefFromAuth` is the only identity binding and accepts exact
V2-026 customer auth context. No request body, header, phone, or receiver value
can select the customer.

## Transaction, Idempotency, And Audit Contract

`Facts` runs in one `db.WithTenant` transaction, loads only the authenticated
customer's facts, and writes required protected-read audit
`customer.context.read` before returning. The safe read audit contains
profile/selection presence booleans and versions only. Audit failure rolls
back and returns `system.internal` with no facts.

Each mutation runs in one `db.WithTenant` transaction and uses the existing
V2-004 idempotency repository in that transaction. Exact scopes:

- `customer.profile.create.v1`
- `customer.profile.rename.v1`
- `customer.address.confirm.v1`
- `customer.address.select.v1`
- `customer.receiver.snapshot.create.v1`

The canonical request hash includes the trusted customer reference,
mutation kind, expected versions, and canonicalized input. It may include raw
PII in memory for collision safety but must never be stored, logged, printed,
or placed in an error. Stored responses contain only resource IDs, versions,
timestamps, and presence booleans. Same scope/key/hash replays the exact opaque
result; changed hash returns existing `idempotency.key_reuse`; concurrent work
returns existing `idempotency.in_progress`.

Use `audit.RequiredWriteTx` in the same transaction. Exact event types:

- `customer.profile.created`
- `customer.profile.renamed`
- `customer.address.version_confirmed`
- `customer.address.selected`
- `customer.receiver.snapshot_created`

Safe audit fields contain only event kind, opaque resource IDs, positive
versions, `alternate_receiver`, result code, and
`privacy_class=restricted_customer_context`. Use the shared hashed actor
representation. Never include display/receiver names, phones, address text,
pincode, coordinates, confirmation/provider values, idempotency key/hash, or
session data. Audit failure rolls back the mutation and idempotency completion.
The module has no operation that reads raw receiver material, so no receiver
protected-read event exists in this tranche.

## Failure, Retry, And Observability

- Validation, hidden/not-found, actor/tenant mismatch, and expected-version
  failures use Plan 00 codes and are not retried.
- Serialization, deadlock, and connection failures are retryable only with
  the same key and canonical request. A failed attempt commits no mutation,
  accepted audit, or completed idempotency response.
- Telemetry uses existing bounded mechanisms only: operation from the five
  fixed scopes, outcome `success|replay|rejected|conflict|internal`, and safe
  problem code. Do not emit actor/customer/address/snapshot IDs or any raw
  customer/address/receiver field to logs, metrics, traces, or analytics.
- Logs may carry the existing request correlation token only if the shared
  scrubber already permits it. Errors are stable, non-echoing, and wrap no
  driver SQL/value dump.

## Ordered RED/GREEN Tasks

### Task 1: Receiver migration and forced-RLS matrix

Required skills: Ponytail full, `golang-database`, `golang-security`,
`golang-testing`, `zapna-with-tenant`, and `zapna-pii-scrubber-india`.

- [ ] RED: require the exact insert-only table, constraints, composite FKs,
  empty-only Down, least grants, and forced tenant-plus-actor policies.
- [ ] Prove with the real NOBYPASSRLS role that cross-tenant and same-tenant
  other-customer insert/read attempts fail even when SQL omits ownership
  predicates; missing actor/tenant context fails closed.
- [ ] Run on the worker:

```powershell
scripts/worker.ps1 run -RemoteCommand 'cd services/core && go test -tags=integration ./internal/customercontext -run "^TestV2067ReceiverSnapshotMigration$" -count=1'
```

Expected RED: migration/table missing. Implement only the specified migration
and repository, rerun, and expect PASS with zero skip.

### Task 2: Authenticated deep module

Required skills: Ponytail full, `codebase-design`, `domain-modeling`,
`golang-security`, `golang-testing`, `zapna-with-tenant`, and
`zapna-india-otp-dlt`.

- [ ] RED every mutation and `Facts` for missing/wrong auth type, inactive
  identity, tenant/actor mismatch, invalid value, stale version, hidden row,
  and happy path.
- [ ] Prove `Facts` returns nothing when its protected-read audit fails and its
  audit safe map contains only presence booleans and versions.
- [ ] Prove profile phone originates from V2-026 normalization and no module
  operation changes auth/session/OTP state.
- [ ] Implement the module and run:

```powershell
scripts/worker.ps1 run -RemoteCommand 'cd services/core && go test ./internal/customercontext -run "^TestModule(Auth|Facts|Profile|Address|Selection)$" -count=1'
```

Expected: PASS.

### Task 3: Immutable alternate receiver

Required skills: Ponytail full, `domain-modeling`, `golang-database`,
`golang-security`, `golang-testing`, `zapna-india-otp-dlt`, and
`zapna-pii-scrubber-india`.

- [ ] RED invalid/private receiver input, non-positive expected selection
  version, selection drift between customer confirmation and apply,
  address-version drift, stale customer, raw-value echo, post-insert mutation,
  and same-tenant other-customer access.
- [ ] Validate the private name and V2-026 normalized phone, lock and re-read
  the selection and immutable address version, require the exact expected
  selection version, insert once, and return only the opaque fact. Prove drift
  returns non-retryable `customer_context.selection_version_conflict` with no
  receiver row, accepted audit, or completed idempotency response.
- [ ] Run:

```powershell
scripts/worker.ps1 run -RemoteCommand 'cd services/core && go test ./internal/customercontext -run "^TestModuleReceiverSnapshot" -count=1'
```

Expected: PASS.

### Task 4: Idempotency, concurrency, and rollback

Required skills: Ponytail full, `golang-database`, `golang-security`,
`golang-testing`, `zapna-with-tenant`, and `zapna-idempotency-pattern`.

- [ ] RED exact replay, key reuse with changed PII/version, concurrent same
  key, concurrent selection change, injected audit failure, serialization
  retry, and connection failure.
- [ ] Prove one committed resource/audit/idempotency completion on success,
  stable opaque replay, and no residue on failure.
- [ ] Run:

```powershell
scripts/worker.ps1 run -RemoteCommand 'cd services/core && go test -tags=integration ./internal/customercontext -run "^TestModule(Idempotency|Concurrency|Rollback)$" -count=1'
```

Expected: PASS with zero skip.

### Task 5: Privacy and bounded observability

Required skills: Ponytail full, `golang-security`, `golang-testing`,
`zapna-pii-scrubber-india`, and `zapna-idempotency-pattern`.

- [ ] Construct unmistakable synthetic profile/address/receiver values only
  in test memory; drive success, replay, every problem, audit failure, and
  database failure.
- [ ] Capture logs, metrics labels, traces, errors, audit safe maps,
  idempotency stored responses, and returned receiver facts. Use non-echoing
  assertions that none contains any sensitive byte sequence.
- [ ] Prove static fixtures/evidence contain no raw address/receiver material.
- [ ] Run:

```powershell
scripts/worker.ps1 run -RemoteCommand 'cd services/core && go test ./internal/customercontext -run "^(TestModulePrivacySurfaces|TestModuleProblemCodes|TestModuleBoundedTelemetry)$" -count=1'
```

Expected: PASS.

### Task 6: Affected-package gate and commit

Required skills: `using-git-worktrees`, `zapna-cloud-worker`, and
`verification-before-completion`.

Run the focused package gates only, once on the worker:

```powershell
scripts/worker.ps1 run -RemoteCommand 'cd services/core && test -z "$(gofmt -l internal/customercontext/*.go)" && go test ./internal/customercontext -count=1'
scripts/worker.ps1 run -RemoteCommand 'cd services/core && go test -tags=integration ./internal/customercontext -count=1'
```

Expected: both exit `0`; integration tests have zero skip. Locally run
`git diff --check`, inspect `git status --short`, stage only the five owned
files, and commit:

```powershell
git add services/core/migrations/202607230167_v2_067_receiver_snapshot.sql `
  services/core/internal/customercontext/module.go `
  services/core/internal/customercontext/module_test.go `
  services/core/internal/customercontext/receiver_store.go `
  services/core/internal/customercontext/receiver_store_integration_test.go
git commit -m "feat(v2-067): add customer context module"
```

Record commands, exit codes, pass summaries, commit SHA, and worker status.

## Slice Acceptance

- [ ] The private receiver table is insert-only, forced-RLS isolated by tenant
  and customer actor, and has no raw read/reveal interface.
- [ ] The module publishes stable customer/address/selection facts and only an
  opaque receiver fact.
- [ ] The Plan 03 repository is unexported; `Module` is the only importable
  read/mutation fact seam, and receiver input is constructible only through its
  validating non-echoing factory.
- [ ] All mutations are atomic with V2-004 idempotency and required audit.
- [ ] Retries, rollback, errors, and observability satisfy the exact contracts.
- [ ] No deferred owner path was edited.
- [ ] Plan 06 independent review remains required; this slice does not claim
  production readiness.
