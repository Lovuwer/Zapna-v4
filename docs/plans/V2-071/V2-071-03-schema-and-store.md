# V2-071 Schema And Postgres Store Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` or `subagent-driven-development`. Use `ponytail:ponytail` at `full` intensity. Track each checkbox.

**Goal:** Add the one reserved V2-071 migration and a tenant-safe Postgres store for templates, materialized slots, advisory reads, close/configuration events, and read-only booking snapshots.

**Bounded scope:** This slice owns only `services/core/internal/fulfilmentwindows/**` and `services/core/migrations/202607200071_v2_071_fulfilment_windows.sql`. It does not write a booking or counter, register a route, edit SQLC, or depend on an unmerged order root.

**Architecture:** Four tenant/outlet-scoped tables are protected by forced RLS. The product store uses the existing pgx transaction interfaces directly, behind unexported repository details. Public module behavior remains transaction-free; the private V2-068 integration in Plan 07 performs booking writes.

**Tech Stack:** Go 1.26.4, pgx v5, Postgres 16.8, goose v3, V2-004 `db.WithTenant`, real-role integration tests.

---

## Dependencies And Skills

- Requires Plan 02 `APPROVE_SLICE_SCOPE`.
- Owning foundations: V2-004 (tenant transaction/RLS), V2-071 (schema).
- Forbidden until merged: V2-003, V2-014, V2-068 code; V2-048 in all forms.
- Required skills: `using-git-worktrees`, `ponytail:ponytail`, `codebase-design`, `test-driven-development`, `golang-database`, `golang-testing`, `golang-security`, `zapna-with-tenant`, `systematic-debugging`, `verification-before-completion`, `requesting-code-review`.

## Exact Files

- Create: `services/core/migrations/202607200071_v2_071_fulfilment_windows.sql`
- Create: `services/core/internal/fulfilmentwindows/store.go`
- Create: `services/core/internal/fulfilmentwindows/store_test.go`
- Create: `services/core/internal/fulfilmentwindows/store_integration_test.go`

### Bounded migration fixture ownership decision

V2-071 owns the private baseline-plus-V2-071 fixture already present in
`services/core/internal/fulfilmentwindows/store_integration_test.go`. The
owner repair is immutable at source commit
`1c5df2f2e2c15e985be4b636f7f5d5365fe67fb0`. This fixture is test-only V2-071
schema/store support; it is not V2-004 production migration authority and does
not widen the shared `integrationdb` allocator.

The owned fixture keeps its explicit 39-entry manifest, literal head `39`,
wrong-boundary `38` denial, and exact one-step rollback. It allocates one
cryptographically unique disposable database with distinct NOBYPASS owner and
runtime logins through `ZAPNA_AUTHORITY_TEST_CLUSTER_URL`, attests without
mutating or dropping the three coordinator-owned prerequisite groups, grants
the runtime only the exact privileges exercised by the existing tests, rejects
role reachability, and cleans up only its database and two roles.

Restoring full-head `goose.Up`, including or discovering V2-012, V2-068, or a
future migration, using a variable head, accepting a caller-supplied/shared
database, returning to schema-only isolation, or widening the shared allocator
is forbidden. The independent evidence and scoped verdict are recorded in
Plan 04.

Do not edit `services/core/sqlc.yaml`, `internal/db/queries/**`, generated `*sql.go`, central wiring, or another migration. Immediately before coding and merge run:

```powershell
$roots = git worktree list --porcelain |
  Where-Object { $_ -like 'worktree *' } |
  ForEach-Object { $_.Substring('worktree '.Length) }
$matches = @()
foreach ($root in $roots) {
  $found = rg -l "202607200071|v2_071_fulfilment_windows" (Join-Path $root 'services/core/migrations') -g '*.sql'
  if ($LASTEXITCODE -notin 0,1) { exit $LASTEXITCODE }
  $matches += $found
}
$unexpected = @($matches | Where-Object { (Split-Path $_ -Leaf) -ne '202607200071_v2_071_fulfilment_windows.sql' })
if ($unexpected.Count -gt 0 -or @($matches | Sort-Object -Unique).Count -gt 1) {
  throw "V2-071 migration reservation collision: $($matches -join ', ')"
}
```

Expected: only this reservation/plan before creation, then exactly this migration. Any collision blocks the slice.

## Reserved Schema Contract

All four tables carry `tenant_id uuid NOT NULL`, `store_id uuid NOT NULL`, `outlet_id uuid NOT NULL`, UUID primary keys, `created_at timestamptz NOT NULL`, and database constraints:

- `fulfilment_window_template`: immutable version rows; `mode`, local start minute, two-hour duration, capacity, preparation lead, effective date range, state (`enabled|disabled`), and `audit_reference`; unique `(tenant_id,store_id,outlet_id,mode,effective_from,version)`.
- `fulfilment_window_slot`: frozen UTC/local facts, `template_id`, `template_version`, `mode`, `capacity`, `booked_count DEFAULT 0`, cutoff, picking release, state, structural row `version`; unique `(tenant_id,store_id,outlet_id,local_service_date,starts_at,mode)`.
- `fulfilment_window_booking`: `order_id`, `slot_id`, immutable slot snapshot JSONB, active/released state, positive row `version`, `booked_at`, `released_at`, and release reason; unique `(tenant_id,order_id)`.
- `fulfilment_window_event`: append-only safe audit/domain fact with subject id, event type, reason code, actor id/type, correlation id, and non-PII JSONB metadata.

`audit_reference` is the trusted request/correlation UUID also written into the V2-004 audit entry; it is not a foreign key to the audit table because the accepted audit writer does not publish its generated row ID.

Use checks for exact enums, two-hour slot duration, valid local start minute, nonnegative capacity/counters, `booked_count <= capacity`, positive versions, valid date ranges, and release-field consistency. Every referenced unique key and foreign key contains `(tenant_id,store_id,outlet_id,...)`; same-tenant cross-store/outlet links must fail.

Do **not** add an `order_id` foreign key before V2-068's canonical order table is merged. The unique tenant/order key and Plan 07 transaction test protect the seam. `ponytail:` add that FK only through a separately reserved additive migration after both tables have a proven clean migration order.

Enable and force RLS on every table. Follow the existing V2-004 policy expression based on `app.tenant_id`; include both `USING` and `WITH CHECK`. Revoke direct mutation from runtime roles not already authorized by the repository pattern. Enforce append-only event behavior by denying `UPDATE`/`DELETE` to the runtime role and testing those statements. Down migration drops only these four tables, children first.

Use this complete migration shape; use the repository's established constraint naming convention:

```sql
-- +goose Up
CREATE TABLE fulfilment_window_template (
  template_id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  version bigint NOT NULL CHECK (version > 0),
  mode text NOT NULL CHECK (mode IN ('delivery','pickup')),
  local_start_minute smallint NOT NULL CHECK (local_start_minute BETWEEN 0 AND 1320),
  duration_minutes smallint NOT NULL DEFAULT 120 CHECK (duration_minutes = 120),
  capacity integer NOT NULL CHECK (capacity >= 0),
  preparation_lead_minutes integer NOT NULL DEFAULT 60 CHECK (preparation_lead_minutes >= 0),
  effective_from date NOT NULL,
  effective_to date,
  state text NOT NULL CHECK (state IN ('enabled','disabled')),
  audit_reference uuid NOT NULL,
  created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  CHECK (effective_to IS NULL OR effective_to >= effective_from),
  UNIQUE (tenant_id, store_id, outlet_id, template_id, version),
  UNIQUE (tenant_id, store_id, outlet_id, mode, effective_from, version)
);
CREATE TABLE fulfilment_window_slot (
  slot_id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  template_id uuid NOT NULL,
  template_version bigint NOT NULL,
  local_service_date date NOT NULL,
  starts_at timestamptz NOT NULL,
  ends_at timestamptz NOT NULL,
  mode text NOT NULL CHECK (mode IN ('delivery','pickup')),
  capacity integer NOT NULL CHECK (capacity >= 0),
  booked_count integer NOT NULL DEFAULT 0,
  cutoff_at timestamptz NOT NULL,
  picking_release_at timestamptz NOT NULL,
  state text NOT NULL CHECK (state IN ('open','closed','disabled')),
  version bigint NOT NULL CHECK (version > 0),
  created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  CHECK (ends_at = starts_at + interval '2 hours'),
  CHECK (cutoff_at <= starts_at),
  CHECK (picking_release_at <= starts_at),
  CHECK (booked_count >= 0 AND booked_count <= capacity),
  UNIQUE (tenant_id, store_id, outlet_id, local_service_date, starts_at, mode),
  UNIQUE (tenant_id, store_id, outlet_id, slot_id),
  FOREIGN KEY (tenant_id, store_id, outlet_id, template_id, template_version)
    REFERENCES fulfilment_window_template (tenant_id, store_id, outlet_id, template_id, version)
);
CREATE TABLE fulfilment_window_booking (
  booking_id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  order_id uuid NOT NULL,
  slot_id uuid NOT NULL,
  snapshot jsonb NOT NULL CHECK (jsonb_typeof(snapshot) = 'object'),
  state text NOT NULL CHECK (state IN ('active','released')),
  version bigint NOT NULL CHECK (version > 0),
  booked_at timestamptz NOT NULL,
  released_at timestamptz,
  release_reason text,
  created_at timestamptz NOT NULL DEFAULT statement_timestamp(),
  CHECK (
    (state='active' AND released_at IS NULL AND release_reason IS NULL) OR
    (state='released' AND released_at IS NOT NULL AND release_reason IN
      ('payment_expired','customer_cancelled_pre_pick','all_lines_unavailable'))
  ),
  UNIQUE (tenant_id, order_id),
  FOREIGN KEY (tenant_id, store_id, outlet_id, slot_id)
    REFERENCES fulfilment_window_slot (tenant_id, store_id, outlet_id, slot_id)
);
CREATE TABLE fulfilment_window_event (
  event_id uuid PRIMARY KEY,
  tenant_id uuid NOT NULL,
  store_id uuid NOT NULL,
  outlet_id uuid NOT NULL,
  subject_type text NOT NULL CHECK (subject_type IN ('template','slot','booking')),
  subject_id uuid NOT NULL,
  event_type text NOT NULL CHECK (event_type IN
    ('configuration','booking','release','closure','recovery')),
  reason_code text,
  actor_type text NOT NULL,
  actor_id text NOT NULL,
  correlation_id uuid NOT NULL,
  metadata jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(metadata)='object'),
  created_at timestamptz NOT NULL DEFAULT statement_timestamp()
);
ALTER TABLE fulfilment_window_template ENABLE ROW LEVEL SECURITY;
ALTER TABLE fulfilment_window_template FORCE ROW LEVEL SECURITY;
ALTER TABLE fulfilment_window_slot ENABLE ROW LEVEL SECURITY;
ALTER TABLE fulfilment_window_slot FORCE ROW LEVEL SECURITY;
ALTER TABLE fulfilment_window_booking ENABLE ROW LEVEL SECURITY;
ALTER TABLE fulfilment_window_booking FORCE ROW LEVEL SECURITY;
ALTER TABLE fulfilment_window_event ENABLE ROW LEVEL SECURITY;
ALTER TABLE fulfilment_window_event FORCE ROW LEVEL SECURITY;
CREATE POLICY fulfilment_window_template_tenant_isolation ON fulfilment_window_template
  FOR ALL USING (tenant_id=NULLIF(current_setting('app.tenant_id',true),'')::uuid)
  WITH CHECK (tenant_id=NULLIF(current_setting('app.tenant_id',true),'')::uuid);
CREATE POLICY fulfilment_window_slot_tenant_isolation ON fulfilment_window_slot
  FOR ALL USING (tenant_id=NULLIF(current_setting('app.tenant_id',true),'')::uuid)
  WITH CHECK (tenant_id=NULLIF(current_setting('app.tenant_id',true),'')::uuid);
CREATE POLICY fulfilment_window_booking_tenant_isolation ON fulfilment_window_booking
  FOR ALL USING (tenant_id=NULLIF(current_setting('app.tenant_id',true),'')::uuid)
  WITH CHECK (tenant_id=NULLIF(current_setting('app.tenant_id',true),'')::uuid);
CREATE POLICY fulfilment_window_event_tenant_isolation ON fulfilment_window_event
  FOR ALL USING (tenant_id=NULLIF(current_setting('app.tenant_id',true),'')::uuid)
  WITH CHECK (tenant_id=NULLIF(current_setting('app.tenant_id',true),'')::uuid);
REVOKE UPDATE, DELETE ON fulfilment_window_event FROM PUBLIC;
-- +goose StatementBegin
CREATE FUNCTION prevent_fulfilment_window_event_mutation()
RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  RAISE EXCEPTION 'fulfilment_window_event rows are append-only'
    USING ERRCODE='23514',
          CONSTRAINT='fulfilment_window_event_append_only';
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER fulfilment_window_event_append_only
  BEFORE UPDATE OR DELETE ON fulfilment_window_event
  FOR EACH ROW EXECUTE FUNCTION prevent_fulfilment_window_event_mutation();
-- +goose Down
DROP TRIGGER fulfilment_window_event_append_only ON fulfilment_window_event;
DROP FUNCTION prevent_fulfilment_window_event_mutation();
DROP TABLE fulfilment_window_event, fulfilment_window_booking,
  fulfilment_window_slot, fulfilment_window_template;
```

The integration role is the non-owner/no-BYPASSRLS role supplied by `ZAPNA_TEST_DATABASE_URL`; provisioning must grant that role only `SELECT, INSERT` on the event table.

## Tasks

### Task 1: Prove migration shape RED

- [ ] RED: add `TestV2071MigrationShape`, run it, and record the missing-migration failure.
- [ ] GREEN: create four table definitions/checks and rerun that test.
- [ ] RED/GREEN: add cross-tenant/store/outlet and invalid enum/counter/release cases, then composite keys/checks.
- [ ] RED/GREEN: add real-role forced-RLS and event UPDATE/DELETE denial tests, then policies/grants.
- [ ] RED/GREEN: add down/up assertions, then child-first Down statements.

### Task 2: Write and apply the migration

- [ ] Implement the schema above in the single reserved file. Reuse the accepted V2-032 append-only trigger/function pattern exactly for the event table; add no worker, generic event framework, or speculative partition.
- [ ] Apply up/down/up with the repository migration command and a real Postgres database:

```powershell
corepack pnpm db:migration:check --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
if ([string]::IsNullOrWhiteSpace($env:ZAPNA_TEST_DATABASE_URL)) { throw 'ZAPNA_TEST_DATABASE_URL is required' }
Push-Location services/core
go test -v -tags=integration ./internal/fulfilmentwindows -run TestV2071Migration -count=1
$code=$LASTEXITCODE
Pop-Location
exit $code
```

Expected: unique version/name gate exits `0`; up/down/up and every constraint/RLS assertion pass. A missing Postgres role/database is a blocker.

### Task 3: Implement tenant-safe store reads and configuration writes

- [ ] RED/GREEN one method at a time: `ListTemplates`, `CreateTemplateVersion`, `MaterializeHorizon`, `ListSlots`, `GetSlot`, `CloseSlot`, then `GetBookingSnapshot`; run its named test after each RED and GREEN.
- [ ] Implement parameterized pgx queries in `store.go`. Exported reads enter `db.WithTenant`; unexported `*Tx` helpers use the same-package caller transaction. Every predicate contains tenant, store, and outlet even under RLS.
- [ ] `CreateTemplateVersion` appends a version for windows whose start is strictly after database time; later-today and tomorrow windows are allowed. It writes its event atomically.
- [ ] `MaterializeHorizon` freezes only today/tomorrow with `INSERT ... ON CONFLICT DO NOTHING`, then re-reads canonical rows. `ponytail:` add a pre-generation worker only after measured midnight/read latency proves this bounded approach insufficient.
- [ ] `CloseSlot` locks the slot, uses expected structural row version, transitions open to closed, sets cutoff to `LEAST(existing_cutoff, database_now)`, increments structural version, and appends an event atomically. It may close a slot with existing bookings: accepted orders and their snapshots remain readable and unchanged.
- [ ] Unexported `store.go` helpers accept `db.Tx` for same-package Plan 05 composition; exported service methods never do. Counter-only booking/release writes in Plan 07 do not increment structural slot version.
- [ ] Never interpolate identifiers, trust tenant/outlet from input JSON, or log query arguments.

### Task 4: Prove RLS and race behavior

- [ ] Integration-test two tenants with the same outlet/order UUIDs and two store/outlet scopes inside one tenant: cross-tenant and cross-store/outlet reads/writes/links fail; unset tenant context fails closed; forced RLS still applies to the tested runtime role.
- [ ] Treat that isolation requirement as one executable matrix, not separate spot checks: seed both tenants with the same store/outlet/order UUIDs and their own slot/booking rows; seed a second real store/outlet scope inside the first tenant; prove each scope reads its own row, cross-scope `Get`/`Close` returns not-found without mutation, and a slot linked to another real scope's template fails the composite FK.
- [ ] Test concurrent materialization produces one slot per unique key; concurrent template version creation produces one winner; close rolls back with its event on failure.
- [ ] Test booked slot times/snapshot fields cannot be mutated by configuration APIs.

```powershell
Push-Location services/core
go test ./internal/fulfilmentwindows -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
if ([string]::IsNullOrWhiteSpace($env:ZAPNA_TEST_DATABASE_URL)) { throw 'ZAPNA_TEST_DATABASE_URL is required' }
go test -v -tags=integration ./internal/fulfilmentwindows ./internal/db -count=1
if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
go test -race ./internal/fulfilmentwindows -count=1
$code=$LASTEXITCODE
Pop-Location
exit $code
```

Expected: all exit `0`, no skipped RLS/concurrency tests.

### Task 5: Verify, commit, and request Plan 04

- [ ] Run `gofmt`, the migration scan, `db:migration:check`, targeted unit/integration/race tests, and `git diff --check`.
- [ ] Record commands, exit codes, database role, test summary, and report path in the draft PR.
- [ ] Stage only the four owned files; commit `feat(v2-071): persist fulfilment windows`.
- [ ] Request independent Plan 04 review before Plan 05.

## Acceptance Criteria

- [ ] The sole reserved migration owns all four required tables with forced RLS and executable constraints.
- [ ] Product persistence cannot create/release bookings or mutate counters.
- [ ] Configuration is versioned/future-only; close and events are atomic.
- [ ] No SQLC/generated/shared path, unmerged dependency, PII, hold, or worker was added.
