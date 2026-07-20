# V2-026 Picker Outlet Membership Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: use `subagent-driven-development` to execute this plan task by task. Use Ponytail at `full`: reuse the existing V2-004 transaction, idempotency, audit, and RLS seams; add no generic membership framework, interface with one implementation, SQLC output, route, or UI.

**Goal:** Publish one tenant-safe outlet-membership authority and provisioning command that V2-016 can consume for unclaimed queue discovery and claim; `picker_assignment` remains authoritative for every claimed-task, order, line, pack, and pickup mutation.

**Architecture:** A concrete Postgres module in `internal/authstepup` owns bind, revoke, and active-membership lookup. The fixed pilot service principal enters through the existing platform-global transaction, switches the same transaction into tenant scope, uses the existing idempotency and required-audit stores, and keeps membership plus the six picker capability grants atomic. `authz` receives only the request-local `OutletScope` fact and predicate; it does not query storage.

**Tech Stack:** Go, PostgreSQL/Goose, existing Zapna `db`, `idempotency`, `audit`, and `authz` packages.

---

## Scope, evidence, and authority

- Owning foundation: V2-026. V2-004 owns transaction, RLS, audit, and stored-response idempotency semantics; V2-024 owns canonical `outlet`; V2-016 is a later consumer.
- Current evidence: `authz.EvaluateObjectPredicate` has `picker_assignment` but no outlet-membership predicate; `Actor` has no outlet scopes; no picker-outlet membership table, provisioning command, or lookup exists. `db.WithPlatformGlobal`, `db.WithTenantScopeTx`, `idempotency.PostgresStore.BeginTx`/`CompleteTx`, `audit.RequiredWriteTx`, and the `upload-access-provision` CLI pattern already exist and must be reused.
- Bounded gap: add the exact membership table, predicate, fixed pilot provisioning command, and lookup. Do not add picker API routes or business behavior.
- Forbidden dependencies: V2-048; V2-016-local membership persistence; parallel transaction/idempotency/audit authorities; generic membership frameworks; OpenAPI/generated clients; SQLC input or output; Frappe/POS/ERP; caller-selected requester identity.
- Migration reservation: `202607210026_v2_026_picker_outlet_membership.sql`. The round-trip test derives and records the actual predecessor from the foundation baseline; it must not require a downstream V2-016 migration.
- Operational prerequisite, not an implementation blocker: deployment ownership must provide a least-privilege `ZAPNA_PICKER_ACCESS_PROVISION_DATABASE_URL`; production readiness remains blocked without non-superuser/non-`BYPASSRLS` runtime and migrator evidence.

## Published contract

```go
const PredicatePickerOutletMembership = "picker_outlet_membership"

type OutletScope struct { TenantID, StoreID, OutletID string }

func PickerCapabilities() []string

func (s *PostgresPickerOutletMembershipStore) Bind(context.Context, PickerOutletMembershipBindRequest) (PickerOutletMembershipResult, error)
func (s *PostgresPickerOutletMembershipStore) Revoke(context.Context, PickerOutletMembershipRevokeRequest) (PickerOutletMembershipResult, error)
func (s *PostgresPickerOutletMembershipStore) ListActivePickerOutletMemberships(context.Context, actorID, tenantID string) ([]PickerOutletMembershipResult, error)
```

- Six grants: `picker.tasks.read`, `picker.tasks.claim`, `picker.orders.read`, `picker.lines.resolve`, `picker.orders.pack`, `picker.pickup.handoff`.
- Management capability: `picker.outlet_membership.provision`.
- Fixed requester: `a0260000-0016-4026-8026-000000000001`, identity hash `2bc93fb9413ff09b4ad7d33d79b44a9c6c8cff25044b734a818ba049299b285e` (the approved service-principal SHA-256 exception for `service:picker-access-provision:v1`).
- Idempotency scopes: `auth.picker_outlet_membership.bind.v1` and `auth.picker_outlet_membership.revoke.v1`.
- Stable problems: `idempotency.in_progress`, `idempotency.key_reuse`, `object.not_found`, retryable `object.version_conflict`, `auth.audit_unavailable`.
- Audit events: `auth.picker_outlet_membership.bound` and `auth.picker_outlet_membership.revoked`, with only requester/target actor IDs, tenant/store/outlet IDs, status/version, correlation ID, and hashed idempotency reference.
- Privacy: no raw idempotency key, credential, DSN, phone, or session material in audit, replay payload, logs, metrics, or CLI output.

## Owned paths

Create:

- `services/core/migrations/202607210026_v2_026_picker_outlet_membership.sql`
- `services/core/internal/authstepup/picker_outlet_membership.go`
- `services/core/internal/authstepup/picker_outlet_membership_test.go`
- `services/core/internal/authstepup/picker_outlet_membership_integration_test.go`
- `services/core/cmd/picker-access-provision/main.go`
- `services/core/cmd/picker-access-provision/main_test.go`

Modify only:

- `services/core/internal/authz/capability.go`
- `services/core/internal/authz/capability_test.go`
- `services/core/internal/authz/object_predicate.go`
- `services/core/internal/authz/object_predicate_test.go`
- `specs/_capability_registry.md`

Shared/generated files reserved for later integration: `cmd/core/main.go`, `httpserver/server.go`, OpenAPI snapshots, generated clients, SQLC queries/output, shared job registration, and V2-016 route files. This slice must not edit them.

## Transaction, failure, retry, and rollback contract

For bind and revoke, use exactly one `db.WithPlatformGlobal` transaction. Lock and verify the fixed active service actor and its exact active global `system_seed` management grant; switch that transaction with `db.WithTenantScopeTx`; call `BeginTx` before target reads; lock the active `tenant_member` target and require its active, unexpired `source='tenant_membership'`, `case_id IS NULL` grant for the requested tenant; then lock and validate the canonical outlet row as active, and lock all of that actor's picker memberships in the tenant in deterministic `(tenant_id,store_id,outlet_id,actor_id)` order before selected-row/final-grant decisions. Mutate membership plus all six grants, write required audit, store only the safe result with `CompleteTx`, then commit once. There is no network call in the transaction.

- Exact replay returns the stored safe result without domain locks or version change, but only after the fixed requester actor and management grant are locked and verified. Same key/different canonical request fails before mutation.
- Active bind is a no-op; revoked rebind clears `revoked_at`, resets `granted_at`, and increments once.
- Non-final revoke preserves grants; final revoke removes all six active grants.
- Expected-version mismatch returns retryable `object.version_conflict`; only an already-authorized requester receives a safe `Current` projection.
- Audit or idempotency-completion failure rolls back membership and grants. Race invariant: active membership exists if and only if all six grants are active.
- RLS is enabled and forced; runtime and table-owner tests must use non-superuser/non-`BYPASSRLS` roles. Cross-tenant results are hidden as `object.not_found`.
- Rollback is the Goose Down migration after dependent V2-016 consumers are disabled. Never down-migrate while active picker requests depend on the predicate.
- The CLI emits only its bounded result/error projection; required transactional audit contains the safe operation, requester/target IDs, tuple, status/version, correlation ID, and hashed idempotency reference.

## Task 1: Capability vocabulary and predicate

**Required skills:** `test-driven-development`, `ponytail:ponytail` at full, `zapna-with-tenant`, `zapna-pii-scrubber-india`.

**Files:** `services/core/internal/authz/capability.go`, `capability_test.go`, `object_predicate.go`, `object_predicate_test.go`, `specs/_capability_registry.md`.

- [ ] Add RED tests for the exact copied six-capability result and management capability.
- [ ] Add RED predicate tests proving exact active `tenant_member` + tenant + store + outlet + capability permits, while empty/wrong/inactive/absent facts hide as `object.not_found`; retain `picker_assignment` regressions.
- [ ] Prove this predicate is used only for unclaimed queue discovery/claim; claimed-task/order/line/pack/pickup mutation tests continue to require `picker_assignment`.
- [ ] Add the seven constants, `OutletScope`, `Actor.OutletScopes`, `PickerCapabilities`, and `PredicatePickerOutletMembership` with the smallest direct predicate branch.
- [ ] Add seven registry rows with V2-016 ownership for business grants and V2-026 ownership for provisioning.
- [ ] Run remotely: `cd services/core && go test ./internal/authz -run 'Test.*Picker' -count=1`.

Expected: RED fails only for the missing contract; GREEN exits 0 and returned capability slices cannot mutate registry state.

## Task 2: Migration and forced-RLS contract

**Depends on:** Task 1. **Required skills:** `test-driven-development`, `golang-database`, `zapna-with-tenant`, `review-failure-invariants`.

**Files:** migration and `picker_outlet_membership_integration_test.go`.

- [ ] Add RED Up/Down/Up, FK/check, exact seed-drift, and hostile RLS tests.
- [ ] Fail preflight unless `202606280001_v2_004_base_tables.sql`, `202607090024_v2_024_catalog_core.sql`, and `202606290053_v2_026_auth_step_up_hardening.sql` are present and applied; do not depend on downstream V2-016 migrations.
- [ ] Create the table with PK `(tenant_id,store_id,outlet_id,actor_id)`, composite canonical-outlet FK, actor FK, `active|revoked` coherence, positive version, and timestamps.
- [ ] Enable and force RLS with one exact-tenant `FOR ALL` policy using identical `USING`/`WITH CHECK`.
- [ ] Up sets the transaction-local platform sentinel and audited platform action before global RLS access, then seeds the exact active service actor and exact unexpired global `system_seed` capability; fail on drift rather than overwrite.
- [ ] Down sets the transaction-local platform sentinel and audited platform action, verifies seed identity/grant drift, then deletes only the exact capability and actor after dropping policy/table; verify Up/Down/Up.
- [ ] Run remotely with provisioned integration DSNs: `cd services/core && ZAPNA_REQUIRE_INTEGRATION_DB=1 go test ./internal/authstepup -run '^TestPickerOutletMembership.*(Migration|RLS)' -count=1`.

Expected: both runtime and table-owner roles fail cross-tenant reads/writes; migration round trip exits 0.

## Task 3: Concrete Postgres membership operations

**Depends on:** Task 2. **Required skills:** `test-driven-development`, `zapna-idempotency-pattern`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, `review-failure-invariants`.

**Files:** `picker_outlet_membership.go`, unit test, integration test.

- [ ] Add RED validation/canonical-hash/replay tests and integration cases for requester authorization, target/outlet hiding, paused/setup/closed outlet denial without mutation, bind/rebind/revoke, replay/reuse, version conflict, rollback, tenant-scoped deterministic list, and bind/revoke races.
- [ ] Implement only `PostgresPickerOutletMembershipStore`; do not add a one-implementation interface.
- [ ] Canonical request hash includes operation and target tuple/expected version, excludes request/correlation IDs, and never stores the raw idempotency key.
- [ ] Implement the exact transaction/lock sequence above and fixed six-grant invariant.
- [ ] Run remotely: `cd services/core && go test ./internal/authstepup -run '^TestPickerOutletMembership' -count=1` and the same integration lane with `ZAPNA_REQUIRE_INTEGRATION_DB=1`.

Expected: all focused tests exit 0; mutation/audit/idempotency failures are atomic; concurrency preserves the membership/grant equivalence.

## Task 4: Fixed pilot provisioning command

**Depends on:** Task 3. **Required skills:** `test-driven-development`, `golang-cli`, `golang-security`, `zapna-pii-scrubber-india`.

**Files:** `services/core/cmd/picker-access-provision/main.go`, `main_test.go`.

- [ ] Add RED parsing, fixed-requester, fail-before-factory, and bounded-output tests.
- [ ] Implement only `bind` and `revoke`. Bind flags: `--target-actor-id --tenant-id --store-id --outlet-id --idempotency-key --request-id`; revoke adds `--expected-version`.
- [ ] Read only `ZAPNA_PICKER_ACCESS_PROVISION_DATABASE_URL`; expose no requester override or general-DB fallback.
- [ ] Success prints correlation ID, status, and version. Version conflict prints correlation ID, problem code, and current version with nonzero exit. Other errors remain bounded.
- [ ] Run remotely: `cd services/core && go test ./cmd/picker-access-provision -count=1`.

Expected: focused command tests exit 0 and output contains no actor/tenant/outlet tuple, raw key, or DSN.

## Task 5: Slice verification and independent review

**Depends on:** Tasks 1–4. **Required skills:** `zapna-cloud-worker`, `verification-before-completion`, `requesting-code-review`, `zapna-slice-review-verdict`, `systematic-debugging` only on unexpected failures.

- [ ] Verify the exact source commit/hash in a fresh immutable cloud-worker snapshot.
- [ ] Run remotely:

```sh
: "${BASE_SHA:?set BASE_SHA to the recorded pre-slice commit}"
HEAD_SHA="$(git rev-parse HEAD)"
git cat-file -e "$BASE_SHA^{commit}"
git cat-file -e "$HEAD_SHA^{commit}"
printf 'BASE_SHA=%s\nHEAD_SHA=%s\n' "$BASE_SHA" "$HEAD_SHA"
git diff --check "$BASE_SHA...$HEAD_SHA"
(cd services/core && test -z "$(gofmt -l internal/authz/capability.go internal/authz/capability_test.go internal/authz/object_predicate.go internal/authz/object_predicate_test.go internal/authstepup/picker_outlet_membership.go internal/authstepup/picker_outlet_membership_test.go internal/authstepup/picker_outlet_membership_integration_test.go cmd/picker-access-provision/main.go cmd/picker-access-provision/main_test.go)")
(cd services/core && go test ./internal/authz ./internal/authstepup ./cmd/picker-access-provision -count=1)
(cd services/core && ZAPNA_REQUIRE_INTEGRATION_DB=1 ZAPNA_TEST_DATABASE_URL="$ZAPNA_TEST_DATABASE_URL" ZAPNA_TEST_MIGRATOR_DATABASE_URL="$ZAPNA_TEST_MIGRATOR_DATABASE_URL" go test ./internal/authstepup -run '^TestPickerOutletMembership' -count=1)
(cd services/core && go vet ./...)
(cd services/core && go test ./... -count=1)
corepack pnpm db:migration:check --report json --spec V2-026
corepack pnpm repo:security -- --spec V2-026 --report json
```

- [ ] Record exact commands, exit codes, summaries, source hash, DSN role attributes (never DSNs), and artifact paths.
- [ ] Dispatch independent Luna xhigh forensic review of RLS, lock ordering, idempotency, audit/privacy, migration rollback, CLI identity pinning, and concurrency.
- [ ] Keep production-readiness review separate. Only its independent reviewer may return `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`; missing dedicated secret/role or trusted RLS evidence must block readiness without invalidating verified implementation.
- [ ] Reproduce each material P0-P2 finding, apply the smallest fix, rerun affected and final remote verification, and obtain fresh independent review until no material implementation defect remains.
- [ ] Commit this completed slice in the V2-016 worktree. Slice A is independently mergeable and may execute concurrently in a separate worktree; under the user's single-worktree constraint serialize editors. V2-016 Plan 05 waits for both slice commits.

## Acceptance criteria

- [ ] Exact active outlet membership is the only published outlet-scope fact; generic tenant membership alone never authorizes picker outlet work.
- [ ] Outlet membership authorizes only unclaimed queue discovery/claim; `picker_assignment` remains mandatory after claim and is unchanged.
- [ ] Bind/revoke, six grants, audit, and idempotency complete or roll back atomically under forced RLS.
- [ ] Fixed pilot requester and management capability cannot be selected by the caller.
- [ ] V2-016 can later call `ListActivePickerOutletMemberships` and copy results into request-local `Actor.OutletScopes` without modifying this authority.
- [ ] No forbidden/shared/generated path is edited.
- [ ] Verification evidence is fresh and independent review has no valid P0-P2 implementation finding. Production readiness is not claimed without the dedicated secret/role and trusted environment evidence.
