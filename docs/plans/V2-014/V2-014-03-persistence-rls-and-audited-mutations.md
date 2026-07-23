# V2-014 Plan 03: Persistence, Forced RLS, And Audited Mutations

> **For agentic workers:** REQUIRED SUB-SKILL: use `test-driven-development`, Ponytail full, `golang-database`, `golang-security`, `golang-context`, `golang-testing`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, and `verification-before-completion`.

**Goal:** Persist immutable outlet policies, exact-address override snapshots, and decision facts with forced RLS and atomic V2-004 audit/idempotency composition.

**Hard gate:** Do not start until Plan 02 is approved and the V2-004 forward-remediation conditions in Plan 00 are merged and freshly verified.

**Files:**

- Create: `services/core/migrations/202607230014_v2_014_serviceability_core.sql`
- Create: `services/core/internal/serviceability/store.go`
- Create: `services/core/internal/serviceability/postgres_bridge.go`
- Create: `services/core/internal/serviceability/postgres_bridge_test.go`
- Create: `services/core/internal/serviceability/mutation.go`
- Create: `services/core/internal/serviceability/store_test.go`
- Create: `services/core/internal/serviceability/store_integration_test.go`
- Create: `services/core/internal/serviceability/mutation_test.go`
- Create: `services/core/internal/serviceability/mutation_integration_test.go`

Do not edit SQLC inputs/output or any shared database package.

## Task 1: Reconfirm authority and reservation

- [ ] Rebase onto the merged V2-004 remediation and record its commit/evidence.
- [ ] Re-run both Plan 00 reservation scans; expect no output.
- [ ] Inspect the accepted V2-004 migration template, runtime role/grants, tenant helper, audit, and idempotency APIs through the knowledge graph.
- [ ] Stop if V2-004 still reports `BLOCK_SLICE_SCOPE` or the exact accepted API differs; update this plan before code.

## Task 2: RED migration contract

- [ ] Write integration assertions before the migration for the exact three tables, composite outlet foreign keys, unique policy/override versions, bounds/checks, append-only triggers, least-privilege grants, forced tenant RLS using `app.tenant_id`, mandatory store/outlet predicates, and cross-tenant/cross-outlet denial.
- [ ] Assert the decision table cannot persist raw coordinates/address/provider data.
- [ ] Assert the override uniqueness key excludes `effect`, each override composite-references its exact policy revision, and simultaneous allow/deny rows for one address hash/version cannot be committed.
- [ ] Hostile-insert tests require a decision to composite-reference its exact policy and optional exact override/effect, require match ID/version/effect to be all null or all non-null, reject an allow reference labeled deny or a deny reference labeled allow, and reject every allowed/reason/match/distance inconsistency listed in Plan 00.

RED:

```powershell
Invoke-V2014Worker 'cd services/core && test -n "$ZAPNA_TEST_DATABASE_URL" && export ZAPNA_REQUIRE_INTEGRATION_DB=1 && go test ./internal/serviceability -run "TestServiceabilityMigration|TestServiceabilityRLS" -count=1'
```

Expected: non-zero because the migration/tables do not exist.

## Task 3: GREEN immutable schema

- [ ] Add the three Plan 00 tables using the accepted V2-004 owner/grant template.
- [ ] Use database UTC time, UUID primary keys, positive versions, coordinate/radius/time/check constraints, and full scope columns.
- [ ] Add unconditional `BEFORE UPDATE OR DELETE` rejection triggers for all three tables and independently omit runtime update/delete grants.
- [ ] Use one unique key for `(tenant_id,store_id,outlet_id,serviceability_version)` and exactly one override key for `(tenant_id,store_id,outlet_id,serviceability_version,address_ref_hash)` without `effect`.
- [ ] Add the exact unique referenced keys and composite decision-to-policy and nullable decision-to-override/effect foreign keys from Plan 00 without adding effect to the one-row-per-address identity key.
- [ ] Add no direct foreign key/cascade to a customer-address table and no deletion/redaction worker; assert opaque address references are classified as pseudonymous and remain under the conservative unapproved retention state described in Plan 00.
- [ ] Re-run the Task 2 command; expect exit 0.

## Task 4: Store decisions and transaction seam

- [ ] Unit-test the caller-owned `WithTenantScopeTx` PostgreSQL bridge bound to trusted scope/request/actor facts, with no pgx type in the `DeliveryDecider` interface.
- [ ] Lock the trusted outlet policy scope, load one complete policy/override snapshot, calculate once, and insert one immutable decision before returning.
- [ ] Persist address ID/version, policy revision ID, the single `serviceability_version`, algorithm version, distance/radius, reason/source, and matched override ID/version/effect; never add a redundant policy-version column or persist customer pin coordinates/raw address/provider data.
- [ ] Never commit/rollback a caller-owned transaction and never open a provider call while a DB transaction is active.
- [ ] Test missing trusted request/actor rejection, cancellation before query, cancellation before insert, missing configuration, caller rollback, ambiguous outer-commit propagation, SQLSTATE `40001`/`40P01` retry classification, and tenant/outlet isolation.

RED/GREEN:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability -run "TestStore|TestTransactionalDecider" -count=1'
```

Expected RED before store code; GREEN exits 0.

## Task 5: Versioned audited mutations

- [ ] Implement create-policy and create-override-version commands using trusted scope and separately supplied authorized actor context.
- [ ] Lock the outlet row, compare expected version, copy the bounded set of every unexpired active-or-scheduled override, apply one change, write V2-004 idempotency result, and write required audit in the same transaction.
- [ ] Hash the actor through existing audit helpers; audit only safe event/version/effect/reason metadata.
- [ ] Test same-key replay, conflicting fingerprint, stale version, 501st override, invalid lifetime, audit failure rollback, idempotency failure rollback, concurrent writers, cross-tenant replay, and raw-PII absence.

RED/GREEN:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability -run "TestPolicyMutation|TestOverrideMutation" -count=1'
```

Expected RED before mutation code; GREEN exits 0.

## Task 6: Focused persistence verification

- [ ] Run package unit and integration tests once, serializing the DB run:

```powershell
Invoke-V2014Worker 'cd services/core && go test ./internal/serviceability -count=1'
Invoke-V2014Worker 'cd services/core && test -n "$ZAPNA_TEST_DATABASE_URL" && export ZAPNA_REQUIRE_INTEGRATION_DB=1 && go test ./internal/serviceability -run "Integration|Migration|RLS" -count=1'
Invoke-V2014Worker 'corepack pnpm db:migration:check --report json'
```

- [ ] Record exact commands, exit codes, summaries, database role/version, migration hash, and worker snapshot under `docs/release/production-readiness/v2-014/reviews/03-persistence/`. The generic DB gate has no V2-014 filter; the named migration/RLS integration tests are the V2-014-specific evidence.
- [ ] Commit only Plan 03 files/evidence, then invoke Plan 04.
