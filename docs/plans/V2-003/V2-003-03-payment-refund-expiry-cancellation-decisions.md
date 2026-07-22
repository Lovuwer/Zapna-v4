# V2-003 Payment, Refund, Expiry, And Cancellation Decisions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement deterministic application of verified payment/refund facts, ten-minute expiry, customer cancellation, and delayed capture without performing provider work or persisting refund obligations.

**Architecture:** V2-012 verifies provider outcomes and V2-004/V2-068 deduplicate delivery. This slice decides legal order-state and projection effects only. It emits one of the four typed V2-038 triggers when lifecycle facts require refund evaluation; it never calculates or persists an obligation.

**Tech Stack:** Go 1.26.4, standard-library `testing`, JSON sequence fixtures, integer paise.

---

## Required Skills

- `ponytail:ponytail` (`full`)
- `test-driven-development`
- `golang-testing`
- `zapna-paise-discipline`
- `zapna-saga-additive`
- `zapna-idempotency-pattern`
- `verification-before-completion`

Apply Ponytail by using the two focused functions `DecidePayment` and `DecideCancellation`; add no umbrella dispatcher, payment abstraction, provider adapter, retry framework, or configurable expiry because the spec already fixes those owners and values.

## Files

- Create: `services/core/internal/orderlifecycle/payment.go`
- Create: `services/core/internal/orderlifecycle/payment_test.go`
- Create: `services/core/internal/orderlifecycle/cancellation.go`
- Create: `services/core/internal/orderlifecycle/cancellation_test.go`
- Create: `services/core/internal/orderlifecycle/testdata/payment/capture_before_expiry.json`
- Create: `services/core/internal/orderlifecycle/testdata/payment/expiry_before_capture.json`
- Create: `services/core/internal/orderlifecycle/testdata/payment/cancel_before_first_picked.json`

Do not modify Plan 01-owned exported types.

## Exact Fact Vocabulary

```go
type PaymentCommandKind string

const (
	PaymentApplyFact PaymentCommandKind = "apply_fact"
	PaymentExpire    PaymentCommandKind = "expire"
)

type PaymentFactKind string

type PaymentFact struct {
	Kind        PaymentFactKind
	AmountPaise int64
}

type PaymentCommand struct {
	Kind PaymentCommandKind
	Meta FactMetadata
	Fact *PaymentFact
}

type CancellationCommand struct {
	Meta   FactMetadata
	Guards Guards
}
```

Validation requires exactly one payment fact for `apply_fact`, no fact for `expire`, positive captured/refund amounts, matching expected version, required verification time for provider facts, and a customer-cancel guard for cancellation.

`PaymentFact.Kind` values:

```text
capture_verified
capture_failed
refund_pending
refund_succeeded
refund_failed
```

Refund triggers emitted to V2-038:

```text
customer_cancel_before_first_picked
late_capture_after_closed_order
```

V2-038 alone decides eligibility, remaining unallocated liability, and obligation amount. V2-068 persists the accepted obligation atomically with lifecycle effects.

### Task 1: Implement verified capture and failure decisions

- [ ] **Step 1: Write failing tests**

Cover:

- verified capture before expiry produces timeline `awaiting_payment -> confirmed -> scheduled`;
- verified capture requests `EffectSetPaymentState(captured)` and `EffectSetCapturedPaise` for the exact verified amount, and the asserted next snapshot contains both projections;
- the decision requests no stock/window release;
- verified capture requires Razorpay mode and `captured` paise equal to frozen total;
- capture failure leaves the order `awaiting_payment` until expiry rather than releasing commitments;
- capture failure requests `EffectSetPaymentState(failed)` without changing the order state, and the next snapshot remains `awaiting_payment`;
- capture for COD/pay-at-pickup rejects with `state.invalid_transition`;
- refund facts request exactly `EffectSetRefundState(refund_pending|refunded|refund_failed)`, update only the orthogonal refund projection in the next snapshot, and emit no repeated refund obligation.

```go
func TestDecideCaptureVerifiedBeforeExpiry(t *testing.T) {
	now := time.Date(2026, 7, 19, 12, 5, 0, 0, time.UTC)
	order := awaitingPaymentOrder(now.Add(5 * time.Minute))
	got := DecidePayment(order, PaymentCommand{Kind: PaymentApplyFact, Meta: paymentMeta(now), Fact: &PaymentFact{
		Kind:          PaymentCaptureVerified,
		AmountPaise:   order.FrozenTotalPaise,
	}})
	if !got.Accepted || got.NextState != StateScheduled {
		t.Fatalf("DecidePayment() = %#v, want accepted scheduled", got)
	}
	want := []StateTransition{
		{Previous: StateAwaitingPayment, Next: StateConfirmed, Reason: "payment.capture_verified"},
		{Previous: StateConfirmed, Next: StateScheduled, Reason: "payment.capture_verified"},
	}
	if !reflect.DeepEqual(got.Timeline, want) {
		t.Fatalf("timeline = %#v, want %#v", got.Timeline, want)
	}
}
```

The test file imports `reflect`, `testing`, and `time`, and defines `awaitingPaymentOrder` and `paymentMeta` as local literal-fixture helpers in that file; they are not production abstractions.

- [ ] **Step 2: Verify RED**

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run 'TestDecideCapture|TestDecideRefund' -count=1
Pop-Location
```

Expected: FAIL because payment decisions are not implemented.

- [ ] **Step 3: Implement minimal payment decision table**

Implement `DecidePayment(order OrderFacts, command PaymentCommand) Decision` in `payment.go`. Validate `VerifiedAt`, amount/currency facts already normalized by V2-012, current state, payment mode, and expected version. Return timeline/effects without provider references or payloads.

- [ ] **Step 4: Verify GREEN**

Run the Step 2 command. Expected: PASS.

### Task 2: Implement exact ten-minute expiry

V2-068 owns construction and persistence of `ExpiresAt = admitted_at + 10 minutes` in the admission transaction. This slice only enforces that trusted persisted deadline; it must not recalculate the deadline from wall-clock or provider data.

- [ ] **Step 1: Write failing deterministic-time tests**

Test one nanosecond before expiry rejects with `state.invalid_transition`; expiry instant and later accept; accepted expiry ends `payment_expired` and requests:

- state/timeline update;
- all-stock release;
- window release;
- picker-task cancellation only when `OrderFacts.PickerTaskExists` is true;
- no refund trigger when no capture exists.

- [ ] **Step 2: Verify RED**

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run TestDecidePaymentExpiry -count=1
Pop-Location
```

Expected: FAIL because expiry is not implemented.

- [ ] **Step 3: Implement expiry**

```go
func decideExpiry(order OrderFacts, occurredAt time.Time) Decision {
	if order.State != StateAwaitingPayment || order.ExpiresAt == nil || occurredAt.Before(*order.ExpiresAt) {
		return reject("state.invalid_transition")
	}
	return accept(StatePaymentExpired,
		[]StateTransition{{Previous: StateAwaitingPayment, Next: StatePaymentExpired, Reason: "payment.expired"}},
		[]Effect{
			{Kind: EffectReleaseAllStock},
			{Kind: EffectReleaseWindow},
		},
	)
}
```

Append `EffectCancelPickingTask` only when `order.PickerTaskExists`; do not emit speculative no-op effects. The orderroot integrator writes every requested effect atomically and completes V2-004 idempotency in that transaction.

- [ ] **Step 4: Verify GREEN**

Run the Step 2 command. Expected: PASS.

### Task 3: Implement pre-first-Picked cancellation

- [ ] **Step 1: Write failing tests**

Cover cancellation:

- disabled guard returns `order.action_disabled`;
- any non-nil `FirstPickedAt` returns `order.cancellation_window_closed`;
- accepted cancellation ends `cancelled`, releases all unconsumed stock/window, cancels picker work;
- captured prepaid emits `customer_cancel_before_first_picked`;
- uncaptured prepaid emits no refund trigger;
- COD/pay-at-pickup emits no provider refund and closes amount due;
- terminal order rejects without effects.

- [ ] **Step 2: Verify RED**

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run TestDecideCustomerCancellation -count=1
Pop-Location
```

- [ ] **Step 3: Implement cancellation**

Implement `DecideCancellation(order OrderFacts, command CancellationCommand) Decision` using only frozen facts. For captured prepaid, emit:

```go
Effect{
	Kind:          EffectRequestRefundIntent,
	RefundTrigger: "customer_cancel_before_first_picked",
}
```

Do not calculate `CapturedPaise - AllocatedRefundPaise`; V2-038 owns that rule.

- [ ] **Step 4: Verify GREEN**

Run the Step 2 command. Expected: PASS.

### Task 4: Prove payment/expiry/cancellation permutations

- [ ] **Step 1: Add sequence-fixture loader**

Fixtures contain initial facts, ordered commands, expected decisions, and the next immutable snapshot after each accepted decision. They do not contain provider secrets or PII.

- [ ] **Step 2: Add these exact sequences**

- capture commits before expiry: capture schedules; expiry rejects and releases nothing;
- expiry commits before delayed capture: order stays `payment_expired`; delayed capture emits `late_capture_after_closed_order` and never reopens;
- cancellation commits before first Picked: later Picked rejects in Plan 05;
- first Picked commits first: cancellation returns `order.cancellation_window_closed`;
- exact fact replay is handled by V2-004/V2-068 stored idempotency result; conflicting fingerprint maps to `idempotency.key_reuse`;
- applying the same fact to an already advanced snapshot produces no duplicate lifecycle effect.
- applying verified late capture to an eligible `payment_expired` or `cancelled` snapshot records captured payment and emits only `late_capture_after_closed_order`; it bypasses generic terminal rejection and never reopens fulfilment.

- [ ] **Step 3: Run sequence tests**

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run TestPaymentCancellationSequences -count=1
Pop-Location
```

Expected: PASS for every fixture.

### Task 5: Verify and commit

- [ ] Run the Plan 00 per-slice verification command.
- [ ] Record fresh evidence in `docs/release/production-readiness/v2-003/reviews/03-payment/verification-commands.json`.
- [ ] Commit only reserved files:

```powershell
git add services/core/internal/orderlifecycle/payment.go `
  services/core/internal/orderlifecycle/payment_test.go `
  services/core/internal/orderlifecycle/cancellation.go `
  services/core/internal/orderlifecycle/cancellation_test.go `
  services/core/internal/orderlifecycle/testdata/payment `
  docs/release/production-readiness/v2-003/reviews/03-payment/verification-commands.json
git commit -m "feat(v2-003): decide payment expiry and cancellation"
```

## Acceptance Criteria

- [ ] Payment confirmation and refund projection are orthogonal and deterministic.
- [ ] Every payment/refund fact asserts exact projection effects and the complete resulting immutable snapshot.
- [ ] Exported payment/cancellation command shapes and every invalid payload combination are table-tested.
- [ ] Expiry/capture and cancellation/first-Picked winner semantics are fixture-backed.
- [ ] Late capture never reopens fulfilment.
- [ ] No refund amount, obligation persistence, provider call, transaction, or idempotency store is implemented here.
