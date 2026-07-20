# V2-016 Plan 13: Orderroot Transaction and HTTP Runtime Integration

> **For implementation agents:** REQUIRED SUB-SKILLS: Use `using-git-worktrees` for branch `codex/v2-016-13-runtime-integration`, then `executing-plans`. Apply Ponytail full mode; this plan wires accepted decisions and must not hide unfinished business behavior.

**Goal:** Compose the approved picking policy with V2-068’s sole transaction authority and expose the eight generated HTTP operations safely.

**Architecture:** Thin HTTP handlers authenticate, authorize, decode, and call one V2-068 orderroot application service. That service owns the V2-004 transaction, canonical locks, state rechecks, picking decision, stock/window/refund/task/audit/outbox writes, and idempotency completion. Provider/internal HTTP calls are forbidden inside the transaction.

**Tech Stack:** Go, PostgreSQL, V2-004 transaction/RLS/idempotency, V2-068 orderroot, generated API types.

---

## Scope, evidence, prerequisites, and ownership

Execute only in a reserved runtime-integration worktree after rebasing all merged owners. Own:

```text
services/core/internal/orderroot/picker_commands.go
services/core/internal/orderroot/picker_commands_test.go
services/core/internal/orderroot/picker_postgres_integration_test.go
services/core/internal/db/queries/v2_016_picking.sql
services/core/internal/db/queries_v2_016.go
services/core/internal/db/db.go
services/core/internal/db/models.go
services/core/internal/db/querier.go
services/core/internal/db/v2_016_picking.sql.go
services/core/migrations/202607210016_v2_016_picking_order_fk.sql
services/core/internal/httpserver/picker_handlers.go
services/core/internal/httpserver/picker_handlers_test.go
services/core/internal/httpserver/server.go
services/core/internal/httpserver/listener_router.go
services/core/cmd/core/main.go
services/core/cmd/core/*picker*_test.go
services/core/sqlc.yaml
```

Plans 02, 04, and 06 must approve their slices. Merged, published contracts from V2-003, V2-068, V2-071, V2-038, V2-028, and V2-026's `picker_outlet_membership` provisioning are mandatory; an unmerged worktree is forbidden. V2-012 is consulted for payment-state facts but picker code never calls Razorpay or calculates money. If any owner contract is absent or incompatible, stop and update the owning spec/plan—do not create an adapter, repository, or shadow state.

## Transaction and interface contract

Expose one narrow service:

```go
type PickerService interface {
    ListTasks(ctx context.Context, q ListTasksQuery) (TaskPage, error)
    GetOrder(ctx context.Context, q GetPickerOrderQuery) (OrderProjection, error)
    Execute(ctx context.Context, c PickerCommand) (PickerResult, error)
}
```

Task creation and mutation flow is exact:

1. Authenticate V2-026 session; resolve tenant/store/outlet server-side.
2. `BeginTx` and acquire V2-004 idempotency record.
3. Lock order root, fulfilment window, listing stock accounts by ascending `listing_id`, then task/children.
4. Recheck expected versions, assignment, release/payment/order state after locks.
5. Call V2-016 for task-local release/assignment and merged V2-003 for every order/line/shortage/pack/pickup legality decision; call V2-038 only for refund obligation policy.
6. Apply effects through V2-068: order/line, stock, capacity, refund obligation, task/event, delivery handoff fact, audit, outbox.
7. `CompleteTx` using the implemented V2-004 status/body-byte contract; reconstruct only deterministic transport headers (content type, correlation/version metadata) on replay and never claim persisted arbitrary headers.
8. Commit once.

Every accepted picker mutation, including claim, locks the existing order root in the canonical order. Cancellation and first-Picked serialize on that same lock. When V2-068 accepts an eligible scheduled order, the same transaction inserts exactly one task with V2-071's frozen `picking_release_at`; retry is protected by `(tenant_id, order_id)`, and cancellation terminalizes it. The post-merge migration adds the composite same-scope order FK without modifying either product migration. Reads run with `db.WithTenant`; no caller-supplied tenant/store/outlet predicate is trusted.

## Ordered tasks

### Task 1: Freeze composition and failure tests

**Required skills:** Ponytail, `codebase-design`, `tdd`, `golang-testing`, `zapna-idempotency-pattern`, `zapna-with-tenant`, `zapna-paise-discipline`.

1. Add failing fake-driven tests for task creation on eligible scheduling, duplicate scheduling replay, frozen release time, cancellation terminalization, every picker command, canonical lock order including claim, same-key replay status/body and deterministic reconstructed headers, key reuse mismatch, wrong tenant/store/outlet/picker, stale version, cancellation/first-Picked schedules, partial/all unavailable, delivery handoff, pickup payment sequencing, audit/outbox failure, and rollback.
2. Run:

```powershell
Push-Location services/core
go test ./internal/orderroot -run TestPicker -count=1
Pop-Location
```

Expected RED: service/composition absent.

### Task 2: Implement orderroot composition and SQL

**Required skills:** Ponytail, `tdd`, `golang-database`, `golang-security`, `golang-testing`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`.

1. Add typed SQL queries and the explicit same-scope FK integration migration; never concatenate SQL or accept tenant/store/outlet from a request body.
2. Implement task creation plus the transaction sequence. V2-016 maps task-local decisions; V2-003 maps all order/line/pack/pickup decisions.
3. Add real Postgres two-session tests for duplicate task creation, unreleased hiding, claim race with both ordered events, cancellation/first-Picked orderings, RLS and same-tenant wrong-outlet isolation, idempotent replay, deadlock-safe stock ordering, and injected audit/outbox failure.
4. Run:

```powershell
if ([string]::IsNullOrWhiteSpace($env:ZAPNA_TEST_DATABASE_URL)) { throw 'ZAPNA_TEST_DATABASE_URL is required' }
Push-Location services/core
go test ./internal/orderroot -run 'TestPickerPostgres(TaskCreation|ClaimRace|CancellationRace|RLS|Rollback)' -count=1
Pop-Location
```

Expected RED before the store/composition exists; GREEN afterward with exactly one committed authority and no partial writes.

### Task 3: Add thin handlers and runtime wiring

**Required skills:** Ponytail, `codebase-design`, `tdd`, `golang-security`, `zapna-pii-scrubber-india`.

1. Add RED handler tests for all eight generated operations, bearer/tenant/role/capability/object checks, input limits, problem mapping, cancellation, correlation ID, and no legacy routes.
2. Implement generated DTO mapping and central registration. No state machine or SQL belongs in handlers.
3. Run:

```powershell
if ([string]::IsNullOrWhiteSpace($env:ZAPNA_TEST_DATABASE_URL)) { throw 'ZAPNA_TEST_DATABASE_URL is required' }
Push-Location services/core
go test ./internal/picking ./internal/orderroot ./internal/httpserver ./cmd/core -count=1
go vet ./internal/picking ./internal/orderroot ./internal/httpserver ./cmd/core
Pop-Location
docker run --rm -v "${PWD}:/workspace" -w /workspace/services/core golang:1.26.4-bookworm go test -race ./internal/picking ./internal/orderroot ./internal/httpserver ./cmd/core -count=1
corepack pnpm db:migration:check
corepack pnpm api:check-drift
corepack pnpm repo:security
```

Expected: every command exits `0`; race evidence comes from Linux/CGO, and there are no partial writes, cross-scope data, drift, or secret/PII output. Missing Docker/approved Linux CI is blocking.

## Failure, retry, rollback, and observability

Serialization/deadlock errors may retry the entire transaction only under the bounded V2-004 policy with the same idempotency record; validation/auth/conflict errors do not retry. Audit/outbox/idempotency failure rolls back everything. HTTP cancellation propagates to DB work. Route disable/drain precedes runtime rollback; additive data remains readable and Down is deferred to Plan 15 approval. Emit bounded operation/outcome/latency/transaction-retry metrics and correlated traces; never use tenant/order/picker IDs as metric labels.

## Dependencies, concurrency, and acceptance

This is blocked until all named owner contracts merge. It cannot run beside another shared runtime/SQLC integration worktree. Accept when all business decisions come from owning deep modules, one transaction persists every effect and response, all eight handlers enforce server-side authorization, real Postgres/race commands pass, and only reserved integration paths changed.

Request independent `gpt-5.6 Luna` review at `xhigh` for transaction seams, lock order, idempotency, RLS/authz, refund/payment boundaries, failure atomicity, PII, and rollback. Correct every P0-P2, rerun all evidence, and repeat until no material finding remains.
