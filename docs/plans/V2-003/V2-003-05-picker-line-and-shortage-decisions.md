# V2-003 Picker Line And Shortage Decisions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Decide picker claim, first-Picked, unavailable-line, all-unavailable, and pack outcomes from trusted V2-016 facts without implementing picking, stock, or refund persistence.

**Architecture:** V2-016 owns picker tasks and assigned-picker authorization. V2-068 serializes the accepted fact with the order root and persists requested stock/window/refund effects. V2-003 only maps typed picker facts to legal order decisions.

**Tech Stack:** Go 1.26.4, standard-library `testing`, JSON sequence fixtures, integer paise.

---

## Required Skills

- `ponytail:ponytail` (`full`)
- `test-driven-development`
- `golang-testing`
- `zapna-paise-discipline`
- `verification-before-completion`

Apply Ponytail by using one focused `DecidePicking` function and table-driven tests; add no umbrella dispatcher, picker-task interface, stock adapter, refund calculator, substitution model, or workflow configuration.

## Files

- Create: `services/core/internal/orderlifecycle/picking.go`
- Create: `services/core/internal/orderlifecycle/picking_test.go`
- Create: `services/core/internal/orderlifecycle/testdata/picking/cancel_wins.json`
- Create: `services/core/internal/orderlifecycle/testdata/picking/first_picked_wins.json`
- Create: `services/core/internal/orderlifecycle/testdata/picking/partial_unavailable.json`
- Create: `services/core/internal/orderlifecycle/testdata/picking/all_unavailable.json`

## Exact Fact Vocabulary

```go
type PickingFactKind string

type PickingFact struct {
	Kind     PickingFactKind
	LineID   string
	Revision uint64
}

type PickingCommand struct {
	Meta FactMetadata
	Fact PickingFact
}
```

Validation requires a recognized fact kind, matching expected order version, non-empty line ID and non-zero revision for line facts, and empty line fields for claim/pack facts.

```text
picker_claimed
line_picked
line_unavailable
packed
ready_for_pickup
payment_received
collected
```

This plan handles `picker_claimed`, `line_picked`, `line_unavailable`, and mode-neutral `packed`. Plan 07 handles pickup readiness/payment/collection after packing.

### Task 1: Decide picker claim and first Picked

- [ ] Write failing tests proving:
  - `picker_claimed` accepts only `scheduled -> picking`;
  - `line_picked` requires `picking`, a pending line, and matching line revision;
  - first accepted `line_picked` requests `SetFirstPickedAt` exactly once;
  - every accepted line fact requests `SetLineState` with the exact line ID, matching revision, and target `picked` or `unavailable` state;
  - every accepted Picked line requests `ConsumeStockLine`;
  - a cancelled/expired/unable-to-fulfil order rejects picker facts;
  - no picker capability, assignment, or task state is implemented locally.

```go
func TestDecideFirstPickedRecordsCutoff(t *testing.T) {
	order := pickingOrderWithPendingLines()
	at := time.Date(2026, 7, 19, 13, 0, 0, 0, time.UTC)
	got := DecidePicking(order, PickingCommand{Meta: pickingMeta(at), Fact: PickingFact{
		Kind:     PickingLinePicked,
		LineID:   "line-1",
		Revision: 1,
	}})
	assertAcceptedWithEffects(t, got, EffectSetFirstPickedAt, EffectConsumeStockLine)
}
```

The test file defines `pickingOrderWithPendingLines`, `pickingMeta`, and `assertAcceptedWithEffects` as local test helpers with literal facts and direct effect-kind comparisons; no helper enters production code.

- [ ] Verify RED:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run 'TestDecidePickerClaim|TestDecideFirstPicked' -count=1
Pop-Location
```

- [ ] Implement `DecidePicking(order OrderFacts, command PickingCommand) Decision` claim/Picked branches and verify GREEN.

### Task 2: Decide partial unavailable

- [ ] Write failing tests proving one pending line unavailable requests:
  - `ReleaseStockLine`;
  - `SetListingAvailabilityZero`;
  - `RequestRefundIntent` with `picker_line_unavailable` and exact line revision for captured Razorpay;
  - `DecreaseAmountDue` by the positive frozen line total for COD/pay-at-pickup;
  - no delivery-fee change, minimum-order recomputation, or order cancellation;
  - order remains `picking`.

- [ ] Implement the partial-unavailable branch using only `FrozenLineTotalPaise`.
- [ ] Assert the complete next snapshot: the addressed line is `unavailable` at the accepted revision, amount due decreases by exactly the positive frozen line total for COD/pay-at-pickup, and all unrelated lines/order fields remain unchanged.
- [ ] Verify:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run TestDecidePartialUnavailable -count=1
Pop-Location
```

Expected: PASS.

### Task 3: Decide every-line unavailable

- [ ] Write failing tests proving the final unavailable line:
  - ends the order `unable_to_fulfil`;
  - releases that line and the window;
  - cancels picker work;
  - emits V2-038 trigger `all_lines_unavailable` for captured Razorpay;
  - emits no provider-refund trigger for COD/pay-at-pickup and closes unpaid amount due;
  - never calculates the remaining captured balance locally.

- [ ] Implement all-lines detection against the immutable post-command line projection.
- [ ] Verify:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run TestDecideAllLinesUnavailable -count=1
Pop-Location
```

Expected: PASS.

### Task 4: Decide delivery packing

- [ ] Write failing tests proving packing:
  - requires `picking`;
  - requires every line terminal;
  - requires at least one Picked line;
  - rejects every-line unavailable;
  - records `picking -> packed`;
  - behaves identically for delivery and pickup orders;
  - requests no rider assignment or operator approval.

- [ ] Implement the packing branch.
- [ ] Run:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run TestDecidePacked -count=1
Pop-Location
```

Expected: PASS.

### Task 5: Prove cancel-versus-first-Picked and shortage sequences

- [ ] Load the four reserved fixtures and apply each accepted decision to the next immutable snapshot.
- [ ] Assert:
  - cancellation winner makes later Picked invalid;
  - first-Picked winner makes cancellation return `order.cancellation_window_closed`;
  - partial shortages never alter the frozen delivery fee;
  - prior unavailable triggers are never emitted again;
  - the final unavailable line emits only `all_lines_unavailable`; V2-038 partitions liability against prior line obligations.
- [ ] Run:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run TestPickingSequences -count=1
Pop-Location
```

Expected: PASS.

### Task 6: Verify and commit

- [ ] Run the Plan 00 per-slice verification command.
- [ ] Record evidence in `docs/release/production-readiness/v2-003/reviews/05-picking/verification-commands.json`.
- [ ] Commit:

```powershell
git add services/core/internal/orderlifecycle/picking.go `
  services/core/internal/orderlifecycle/picking_test.go `
  services/core/internal/orderlifecycle/testdata/picking `
  docs/release/production-readiness/v2-003/reviews/05-picking/verification-commands.json
git commit -m "feat(v2-003): decide picker line outcomes"
```

## Acceptance Criteria

- [ ] First-Picked cutoff and both race outcomes are deterministic.
- [ ] Partial/all shortage decisions use frozen facts and exact V2-038 triggers.
- [ ] Every Picked/Unavailable fact asserts exact line-state/revision effects and the complete resulting immutable snapshot.
- [ ] No picker-task, stock, refund-allocation, provider, or transaction authority is introduced.
- [ ] Exported picking command/fact shapes and invalid combinations are table-tested.
