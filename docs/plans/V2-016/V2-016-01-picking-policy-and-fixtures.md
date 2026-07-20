# V2-016 Plan 01: Picking Policy and Stable Fixtures

> **For implementation agents:** REQUIRED SUB-SKILLS: Use `using-git-worktrees` for branch `codex/v2-016-01-picking-policy`, then `executing-plans`. Apply Ponytail full mode and implement only the deep policy needed by the eight active routes.

**Goal:** Publish deterministic, transport- and persistence-free picking-task policy, typed picker inputs, and stable fixtures without duplicating V2-003 lifecycle policy.

**Architecture:** `DecideTask(TaskState, TaskCommand)` owns release, ordered claim events, assignment guards, cancellation, and safe task projections. It publishes typed picker inputs; merged V2-003 alone decides order/line/shortage/pack/pickup legality. It never opens a transaction or imports repositories, HTTP types, generated clients, or sibling worktrees.

**Tech Stack:** Go, table-driven tests, JSON fixtures.

---

## Scope, evidence, and ownership

Create only:

```text
services/core/internal/picking/doc.go
services/core/internal/picking/types.go
services/core/internal/picking/decide.go
services/core/internal/picking/problems.go
services/core/internal/picking/projection.go
services/core/internal/picking/types_test.go
services/core/internal/picking/decide_test.go
services/core/internal/picking/projection_test.go
services/core/internal/picking/testdata/release-boundary.json
services/core/internal/picking/testdata/claim-winner.json
services/core/internal/picking/testdata/claim-loser.json
services/core/internal/picking/testdata/wrong-picker.json
services/core/internal/picking/testdata/cancel-before-action.json
services/core/internal/picking/testdata/picked-input.json
services/core/internal/picking/testdata/unavailable-input.json
services/core/internal/picking/testdata/packed-delivery-input.json
services/core/internal/picking/testdata/packed-pickup-input.json
services/core/internal/picking/testdata/pickup-payment-and-collection-input.json
```

No `picking` package exists on `main`. Existing generic problems and the V2-004/V2-026 foundations are reused. V2-003/V2-068/V2-071/V2-028/V2-038 worktree code is forbidden until merged. This slice owns no migration, persistence, route, generated, runtime, order-lifecycle, stock, payment, refund, or rider file.

Published facts, capabilities, problems, queue ordering, claim semantics, and pickup semantics are exactly those in Plan 00. Facts contain tenant/outlet/order/task/line IDs, expected/result version, occurred-at, and fulfilment mode; they contain no phone, OTP, address, amount calculation, or free text.

## Behavior contract

- `available` is visible only when `now >= picking_release_at`.
- Claim returns ordered `claimed` then `picking` events and atomically ends in `picking`; an already assigned task returns the same result only for an idempotent replay supplied by the transaction owner, otherwise `picker.claim_conflict`.
- Only the assigned picker may mutate.
- `picked`, `unavailable`, `packed`, `payment_received`, and `collected` become typed inputs only after task assignment/version checks. V2-003 decides their lifecycle legality and consequences.
- A merged V2-003 cancellation fact terminalizes the task and defeats later picker inputs.

## Ordered tasks

### Task 1: Freeze fixtures and types

**Required skills:** Ponytail, `codebase-design`, `tdd`, `golang-testing`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`.

1. Create the ten exact files listed in Scope with input task state, command/input, ordered task events, next task state/version, and expected problem.
2. Add `types_test.go` that loads every fixture and fails because types/decoder do not exist.
3. Run:

```powershell
Push-Location services/core
go test ./internal/picking -run TestContractFixtures -count=1
Pop-Location
```

Expected RED: compile failure naming the missing contract.
4. Implement closed string enums and data-only types. Use this public shape:

```go
func DecideTask(now time.Time, state TaskState, command TaskCommand) (TaskDecision, error)
func QueueProjection(now time.Time, tasks []Task) []QueueItem
func PickerInput(state TaskState, action Action) (PickingInput, error)
```

5. Re-run; expected GREEN: all fixtures decode and enum validation passes.

### Task 2: Implement release, claim, and assignment rules

**Required skills:** Ponytail, `codebase-design`, `tdd`, `golang-testing`, `zapna-idempotency-pattern`.

1. Add table tests in `decide_test.go` and `projection_test.go` for exact release instant, unreleased exclusion, deterministic queue sort/cursor, two claim contenders, ordered claimed/picking events, same-picker replay input, wrong picker, stale version, and cancellation-before-action.
2. Run the focused tests and confirm RED:

```powershell
Push-Location services/core
go test ./internal/picking -run 'Test(Queue|Claim|Assignment|Cancellation)' -count=1
Pop-Location
```

3. Implement exhaustive command switching. Return existing generic `object.version_conflict`, `state.invalid_transition`, and `permission.denied` where the UI needs no picker-specific distinction.
4. Re-run locally; expected GREEN. Run the same package with `-race` only in the Linux/CGO command in Task 3.

### Task 3: Publish picker inputs and privacy checks

**Required skills:** Ponytail, `tdd`, `golang-testing`, `zapna-pii-scrubber-india`, `verification-before-completion`.

1. Add failing tests in `types_test.go` for all five typed inputs, assignment/version guards, duplicate task cancellation, and fact JSON PII denial. Assert that this package exposes no order-line, shortage, pack, payment, refund, or rider decision.
2. Implement only the typed inputs and task-local facts.
3. Run:

```powershell
Push-Location services/core
go test ./internal/picking -count=1
go vet ./internal/picking
Pop-Location
docker run --rm -v "${PWD}:/workspace" -w /workspace/services/core golang:1.26.4-bookworm go test -race ./internal/picking -count=1
```

Expected: exit `0`, all fixtures/tests pass, vet is silent, and the Linux/CGO race run exits `0`. If Docker/approved Linux CI is unavailable, race evidence is blocked.

## Transactions, failure, rollback, and observability

This pure slice performs no transaction, retry, RLS, logging, or I/O. It publishes deterministic errors/effects so Plan 13 can atomically persist them. Caller retries are safe only through V2-004 idempotency. Rollback is a code revert before consumers merge; fixture and fact names are compatibility contracts and must not be silently renamed. Plan 13 owns metrics; this module exposes bounded command/result labels only.

## Dependencies, concurrency, and acceptance

Foundation-only; it can start immediately. Plan 03 and Plan 05 may fan out only after independent approval. Accept when exact paths are the only changes, all active spec transitions and forbidden transitions are fixture-covered, no duplicate authority or external seam exists, and the commands above pass.

Request independent `gpt-5.6 Luna` review at `high` against V2-016, V2-003/V2-068 ownership, the deep-module checklist, fixture completeness, and Ponytail. Fix every P0-P2 finding, rerun all commands, and repeat until no material finding remains.
