# V2-016 Plan 03: Picking Task Schema and Forced RLS

> **For implementation agents:** REQUIRED SUB-SKILLS: Use `using-git-worktrees` for branch `codex/v2-016-03-task-schema`, then `executing-plans`. Apply Ponytail full mode; persist only task assignment/event state, never a second order-line authority.

**Goal:** Add tenant-safe picking-task persistence that supports release queries and atomic claim.

**Architecture:** One additive Goose migration creates the task projection and append-only task events. Order/line state stays in V2-068. Integration tests prove forced RLS, tenant mismatch denial, release ordering, and claim concurrency.

**Tech Stack:** PostgreSQL, Goose SQL, Go integration tests.

---

## Scope, evidence, and ownership

Own exactly:

```text
services/core/migrations/202607200016_v2_016_picking_tasks.sql
services/core/internal/picking/postgres_integration_test.go
services/core/internal/picking/testdata/sql/*.json
```

Plan 02 must approve Plan 01. Reuse `db.WithTenant` and established migration/RLS helpers. The reserved V2-068 order-root migration has not merged, so this migration records `order_id` as a tenant-scoped identifier without a cross-table FK; Plan 13 owns the explicit post-merge `202607210016_v2_016_picking_order_fk.sql`. Do not modify V2-068's product migration or create line outcome, inventory, amount, payment, refund, window, delivery, idempotency, audit, or outbox tables.

## Schema contract

`picking_task`: tenant/store/outlet/order IDs, fulfilment mode, frozen `picking_release_at`, state, assigned picker ID nullable, version, created/updated timestamps; unique `(tenant_id, task_id)`, unique `(tenant_id, order_id)`, and composite FK `(tenant_id, store_id, outlet_id)` to the canonical outlet. `picking_task_event`: tenant/task/event IDs, event type, command sequence, actor ID, occurred-at, result version, bounded JSON payload; composite FK `(tenant_id, task_id)` to `picking_task`, unique `(tenant_id, event_id)`, and unique `(tenant_id, task_id, result_version, command_sequence)`. Both force RLS; policies require the V2-004 tenant context. Revoke UPDATE/DELETE on task events and enforce immutability with a trigger so table-owner mistakes also fail. Claim writes internal events `picking.task.claimed` sequence 1 and `picking.task.started` sequence 2 with the same `expected_version + 1`, then stores final state `picking`.

```sql
UPDATE picking_task
SET state = 'picking', assigned_picker_id = $picker, version = version + 1
WHERE tenant_id = $tenant AND store_id = $store AND outlet_id = $outlet AND task_id = $task
  AND state = 'available' AND assigned_picker_id IS NULL
  AND picking_release_at <= $now AND version = $expected
RETURNING ...;
```

Zero rows are re-read inside the same transaction to distinguish not-found, release, version, and claim conflict.

## Ordered tasks

### Task 1: Write failing schema/RLS tests

**Required skills:** Ponytail, `tdd`, `golang-testing`, `golang-database`, `golang-security`, `zapna-with-tenant`.

1. Add Postgres tests for Up/Down, constraints, forced RLS, missing/wrong tenant, same-tenant reads, stable release ordering, and absence of a line table.
2. Run with a dedicated database:

```powershell
if ([string]::IsNullOrWhiteSpace($env:ZAPNA_TEST_DATABASE_URL)) { throw 'ZAPNA_TEST_DATABASE_URL is required' }
Push-Location services/core
go test ./internal/picking -run 'TestPostgres(Migration|RLS|ReleaseQuery)' -count=1
Pop-Location
```

Expected RED: migration/table absent. Never print the URL.

### Task 2: Add the migration and concurrency proof

**Required skills:** Ponytail, `tdd`, `golang-database`, `golang-security`, `zapna-with-tenant`, `zapna-pii-scrubber-india`.

1. Implement Up/Down with constraints, a release index on `(tenant_id, store_id, outlet_id, state, picking_release_at, order_id)`, forced RLS, event immutability, and deterministic cleanup.
2. Add a two-connection claim test; exactly one update returns a row, its two events are ordered `picking.task.claimed`,`picking.task.started`, and the loser maps to `picker.claim_conflict`.
3. Add event append, orphan/wrong-task rejection, same-tenant wrong-store/outlet, cross-tenant, and same-tenant UPDATE/DELETE denial tests.
4. Treat negative SQL tests as executable failure invariants: assert the intended
   SQLSTATE and, when PostgreSQL supplies one, the exact constraint or trigger
   name. A payload-size test must use an allowed key and assert
   `picking_task_event_payload_size_check`, so a different rejected field cannot
   make the verifier pass.
5. Run:

```powershell
Push-Location services/core
go test ./internal/picking -run TestPostgres -count=1
Pop-Location
corepack pnpm db:migration:check
```

Expected: exit `0`; one claim winner, no cross-tenant visibility, migration gate passes. Concurrency correctness is deterministic here; the Linux/CGO race command in Plan 01/13 supplies race evidence after integration.

## Transactions, security, failure, rollback, and observability

The migration defines storage only. Plan 13 owns `BeginTx`/`CompleteTx`, lock order, audit/outbox, and retries. No PII or money is stored. Event payload keys are allowlisted and size-bounded; no raw request JSON. Query errors fail closed. Down drops policies/events/task in dependency order and is used only after route disable/drain and retention approval. Useful metrics are emitted by Plan 13, not SQL triggers.

## Dependencies, concurrency, and acceptance

Depends on approved Plan 02 and `ZAPNA_TEST_DATABASE_URL`. It may run concurrently with Plan 05 but not edit contract/runtime files. Accept only with fresh Postgres evidence, migration gate exit `0`, exact reserved identifier, no duplicate line authority, and an explicit assertion that only Plan 13’s `202607210016...` may add the order FK.

Request independent `gpt-5.6 Luna` review at `xhigh` for RLS, tenant isolation, claim concurrency, migration rollback, PII, and ownership. Correct P0-P2 findings and repeat verification/review to zero material findings.
