# V2-003 Lifecycle Facts, States, And Transition Contract Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Publish the complete data-only interface used by every V2-003 lifecycle decision without importing runtime or persistence authorities.

**Architecture:** The `orderlifecycle` module exposes a small set of focused pure functions over immutable trusted facts prepared by V2-068. Each function returns a deterministic decision or projection; the module never opens transactions, persists data, authorizes actors, performs idempotency, or calls providers. There is no umbrella command, dispatcher, registry, factory, or interface.

**Tech Stack:** Go 1.26.4, standard-library `testing`, `time`.

---

## Required Skills

- `ponytail:ponytail` (`full`)
- `codebase-design`
- `test-driven-development`
- `golang-testing`
- `zapna-paise-discipline`
- `zapna-pii-scrubber-india`
- `verification-before-completion`

Apply Ponytail before adding any exported type: reuse existing foundation vocabulary, prefer plain structs/functions and the standard library, add no dependency, factory, repository interface, or configuration not required by this plan.

## Files

- Create: `services/core/internal/orderlifecycle/doc.go`
- Create: `services/core/internal/orderlifecycle/states.go`
- Create: `services/core/internal/orderlifecycle/states_test.go`
- Create: `services/core/internal/orderlifecycle/facts.go`
- Create: `services/core/internal/orderlifecycle/facts_test.go`
- Create: `services/core/internal/orderlifecycle/decision.go`
- Create: `services/core/internal/orderlifecycle/decision_test.go`
- Create: `services/core/internal/orderlifecycle/problems.go`
- Create: `services/core/internal/orderlifecycle/guards.go`

## Interface Contract

The complete behavior interface is:

```go
func DecideAdmission(facts AdmissionFacts) Decision
func DecidePayment(order OrderFacts, command PaymentCommand) Decision
func DecideCancellation(order OrderFacts, command CancellationCommand) Decision
func DecidePicking(order OrderFacts, command PickingCommand) Decision
func DecideFulfilment(order OrderFacts, command FulfilmentCommand) Decision
func ProjectCustomer(order OrderFacts, guards Guards) CustomerProjection
func EvaluateReorder(order OrderFacts, guards Guards) ReorderDecision
```

Plan 01 publishes common facts, metadata, decisions, guards, and `DecideAdmission`. Plans 03, 05, and 07 add the remaining focused functions in their disjoint owned files. Invalid focused-command shapes return `request.validation_failed`. V2-068 supplies trusted scope, expected-version, and idempotency results before calling these functions.

### Task 1: Freeze canonical states and value types

- [ ] **Step 1: Write failing state-validation tests**

```go
func TestOrderStateTerminality(t *testing.T) {
	t.Parallel()
	tests := []struct {
		state OrderState
		want  bool
	}{
		{StatePaymentExpired, true},
		{StateCancelled, true},
		{StateUnableToFulfil, true},
		{StateDeliveryFailed, true},
		{StateDelivered, true},
		{StateCollected, true},
		{StatePicking, false},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(string(tt.state), func(t *testing.T) {
			t.Parallel()
			if got := tt.state.Terminal(); got != tt.want {
				t.Fatalf("Terminal() = %v, want %v", got, tt.want)
			}
		})
	}
}
```

- [ ] **Step 2: Verify RED**

Run:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run TestOrderStateTerminality -count=1
Pop-Location
```

Expected: FAIL because `OrderState` and `Terminal` do not exist.

- [ ] **Step 3: Implement the exact state vocabulary**

```go
type OrderState string

const (
	StateAwaitingPayment OrderState = "awaiting_payment"
	StateConfirmed       OrderState = "confirmed"
	StateScheduled       OrderState = "scheduled"
	StatePicking         OrderState = "picking"
	StatePacked          OrderState = "packed"
	StateRiderAccepted   OrderState = "rider_accepted"
	StateOutForDelivery  OrderState = "out_for_delivery"
	StateReadyForPickup  OrderState = "ready_for_pickup"
	StateDelivered       OrderState = "delivered"
	StateCollected       OrderState = "collected"
	StatePaymentExpired  OrderState = "payment_expired"
	StateCancelled       OrderState = "cancelled"
	StateDeliveryFailed  OrderState = "delivery_failed"
	StateUnableToFulfil  OrderState = "unable_to_fulfil"
)

func (s OrderState) Terminal() bool {
	switch s {
	case StateDelivered, StateCollected, StatePaymentExpired, StateCancelled, StateDeliveryFailed, StateUnableToFulfil:
		return true
	default:
		return false
	}
}
```

Also define exact enums for `LineState` (`pending`, `picked`, `unavailable`), `PaymentMode` (`razorpay`, `cod`, `pay_at_pickup`), `FulfilmentMode` (`delivery`, `pickup`), `PaymentState` (`not_required`, `awaiting_capture`, `captured`, `failed`), and `RefundState` (`none`, `refund_pending`, `refunded`, `refund_failed`).

- [ ] **Step 4: Verify GREEN**

Run the Step 2 command. Expected: PASS.

### Task 2: Publish immutable order and line facts

- [ ] **Step 1: Write failing validation tests**

Test these exact failures:

- negative `FrozenTotalPaise`, `FrozenDeliveryFeePaise`, `FrozenUnitPricePaise`, `AmountDuePaise`, `CapturedPaise`, or `AllocatedRefundPaise`;
- `AllocatedRefundPaise > CapturedPaise`;
- duplicate/empty line IDs;
- non-positive line quantity;
- negative frozen line total;
- missing expiry for `awaiting_payment`;
- raw customer phone/address fields are impossible because the type exposes none.

```go
func TestOrderFactsValidateRejectsOverAllocatedRefunds(t *testing.T) {
	facts := validOrderFacts()
	facts.CapturedPaise = 10_000
	facts.AllocatedRefundPaise = 10_001
	if err := facts.Validate(); err == nil {
		t.Fatal("Validate() error = nil, want over-allocation error")
	}
}
```

- [ ] **Step 2: Verify RED**

Run:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run TestOrderFacts -count=1
Pop-Location
```

Expected: FAIL because the facts types do not exist.

- [ ] **Step 3: Implement the immutable facts**

```go
type LineFacts struct {
	LineID               string
	ProductName          string
	Revision             uint64
	State                LineState
	Quantity             int64
	FrozenUnitPricePaise int64
	FrozenLineTotalPaise int64
}

type StatusEventFacts struct {
	OccurredAt time.Time
	Previous   OrderState
	Next       OrderState
	Reason     string
}

type OrderFacts struct {
	OrderID                  string
	Version                  uint64
	State                    OrderState
	PaymentMode              PaymentMode
	PaymentState             PaymentState
	RefundState              RefundState
	FulfilmentMode           FulfilmentMode
	ExpiresAt                *time.Time
	FirstPickedAt            *time.Time
	CODCollectedAt           *time.Time
	PickupPaymentReceivedAt  *time.Time
	PickingReleaseAt         time.Time
	PickerTaskExists         bool
	WindowBooked             bool
	FrozenTotalPaise         int64
	FrozenDeliveryFeePaise   int64
	AmountDuePaise           int64
	CapturedPaise            int64
	AllocatedRefundPaise     int64
	Lines                    []LineFacts
	Timeline                 []StatusEventFacts
}
```

`Validate` returns descriptive Go errors for programmer/data-contract failures. It must not return transport problems and must not log fact values.

- [ ] **Step 4: Verify GREEN**

Run the Step 2 command. Expected: PASS.

### Task 3: Publish shared fact metadata and admission contract

- [ ] **Step 1: Write failing table-driven tests for metadata and admission shape**

Test missing fact ID, producer, source aggregate ID, source version, expected order version, occurrence time, and invalid admission facts. Test the three admission outcomes: prepaid produces `awaiting_payment`; COD and pay-at-pickup each produce the timeline `confirmed -> scheduled`.

- [ ] **Step 2: Implement only the shared types and focused admission function**

```go
type FactMetadata struct {
	FactID               string
	Producer             string
	SourceAggregateID    string
	SourceVersion        uint64
	ExpectedOrderVersion uint64
	OccurredAt           time.Time
	VerifiedAt           *time.Time
	ActorKind            string
	ActorIDDigest        string
	ReasonCode           string
}

type AdmissionFacts struct {
	PaymentMode PaymentMode
}

func DecideAdmission(facts AdmissionFacts) Decision
```

Later plan-owned command structs use only opaque IDs, enum values, integer paise, versions, and timestamps. They contain no tenant authority, raw phone/address, provider credential, transaction, repository, or lock fields. Do not predeclare later command payloads in this slice.

- [ ] **Step 3: Verify metadata and admission tests pass**

Run:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run 'TestFactMetadata|TestDecideAdmission' -count=1
Pop-Location
```

Expected: PASS.

### Task 4: Publish deterministic decisions and effect requests

- [ ] **Step 1: Write failing decision-shape tests**

Verify accepted decisions have no rejection code; rejected decisions have no effects or timeline transitions; effects cannot contain negative paise.

- [ ] **Step 2: Implement decision and effect types**

```go
type EffectKind string

const (
	EffectSetLineState              EffectKind = "set_line_state"
	EffectSetPaymentState           EffectKind = "set_payment_state"
	EffectSetRefundState            EffectKind = "set_refund_state"
	EffectSetCapturedPaise          EffectKind = "set_captured_paise"
	EffectSetFirstPickedAt          EffectKind = "set_first_picked_at"
	EffectSetCODCollectedAt         EffectKind = "set_cod_collected_at"
	EffectSetPickupPaymentReceived EffectKind = "set_pickup_payment_received_at"
	EffectConsumeStockLine          EffectKind = "consume_stock_line"
	EffectReleaseStockLine          EffectKind = "release_stock_line"
	EffectReleaseAllStock           EffectKind = "release_all_stock"
	EffectReleaseWindow             EffectKind = "release_window"
	EffectCancelPickingTask         EffectKind = "cancel_picking_task"
	EffectSetListingAvailabilityZero EffectKind = "set_listing_availability_zero"
	EffectDecreaseAmountDue         EffectKind = "decrease_amount_due"
	EffectRequestRefundIntent       EffectKind = "request_refund_intent"
	EffectEmitCompletionFact        EffectKind = "emit_completion_fact"
)

type Effect struct {
	Kind           EffectKind
	LineID         string
	AmountPaise    int64
	RefundTrigger  string
	LineRevision   uint64
	LineState      LineState
	PaymentState   PaymentState
	RefundState    RefundState
	OccurredAt     time.Time
	CompletionKind string
}

type StateTransition struct {
	Previous OrderState
	Next     OrderState
	Reason   string
}

type Decision struct {
	Accepted      bool
	RejectionCode string
	NextState     OrderState
	Timeline      []StateTransition
	Effects       []Effect
}
```

`NextState` and `Timeline` are the only requested order-state/timeline mutations. Do not duplicate them as effects. V2-068 persists them atomically with `Effects`; accepted decisions must end at the final `Timeline` state, and rejected decisions must have no state, timeline, or effects.

`EffectDecreaseAmountDue.AmountPaise` is always a positive decrement. V2-068 rejects a decrement greater than the current due and persists `current_due - AmountPaise`; closing an unpaid balance uses the exact current due. No effect means “add” or “set” implicitly.

Each focused function first validates its facts and command shape and rejects expected-version mismatch with `object.version_conflict`. Generic terminal mutations reject with `state.invalid_transition`, except that `DecidePayment` must inspect a verified capture for an eligible closed order before the terminal check: it records the captured projection and emits only `late_capture_after_closed_order`, without changing the terminal state. There is no shared dispatcher for later slices to modify.

- [ ] **Step 3: Implement the only V2-003-specific codes and guards**

```go
const (
	ProblemCancellationWindowClosed = "order.cancellation_window_closed"
	ProblemActionDisabled           = "order.action_disabled"
)

type Guards struct {
	CustomerCancelEnabled bool
	ReorderEnabled        bool
}
```

No admission, picker, rider, Razorpay, or recovery guard is added here.

- [ ] **Step 4: Verify GREEN**

Run:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -count=1
go vet ./internal/orderlifecycle
Pop-Location
```

Expected: both commands exit 0.

### Task 5: Verify module architecture and commit

- [ ] **Step 1: Run focused verification**

```powershell
Push-Location services/core
$unformatted = Get-ChildItem ./internal/orderlifecycle -Filter *.go |
  ForEach-Object { gofmt -l $_.FullName }
if ($unformatted) { $unformatted; Pop-Location; exit 1 }
go test ./internal/orderlifecycle -count=1
if ($LASTEXITCODE -ne 0) { $code = $LASTEXITCODE; Pop-Location; exit $code }
go vet ./internal/orderlifecycle
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
git diff --check
```

Expected: no unformatted files; tests, vet, and diff check exit 0.

- [ ] **Step 2: Record evidence**

Write exact commands, exit codes, pass/fail summary, and reviewed SHA to `docs/release/production-readiness/v2-003/reviews/01-contract/verification-commands.json`.

- [ ] **Step 3: Commit only reserved files**

```powershell
git add services/core/internal/orderlifecycle/doc.go `
  services/core/internal/orderlifecycle/states.go `
  services/core/internal/orderlifecycle/states_test.go `
  services/core/internal/orderlifecycle/facts.go `
  services/core/internal/orderlifecycle/facts_test.go `
  services/core/internal/orderlifecycle/decision.go `
  services/core/internal/orderlifecycle/decision_test.go `
  services/core/internal/orderlifecycle/problems.go `
  services/core/internal/orderlifecycle/guards.go `
  docs/release/production-readiness/v2-003/reviews/01-contract/verification-commands.json
git commit -m "feat(v2-003): publish order lifecycle contract"
```

## Acceptance Criteria

- [ ] The seven focused functions above are the complete behavior/projection interface; no umbrella command or dispatcher exists.
- [ ] All canonical states and terminal states match Plan 00.
- [ ] Facts contain frozen paise/line/window information but no PII or trusted tenant input.
- [ ] `NextState`, `Timeline`, and shared effects express every next-snapshot mutation without representing state/timeline twice.
- [ ] The module imports no runtime/persistence authority.
- [ ] Later plans can add disjoint behavior files without editing this plan's exported types.
