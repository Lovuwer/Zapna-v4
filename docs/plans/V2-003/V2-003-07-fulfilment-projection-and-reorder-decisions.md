# V2-003 Fulfilment, Projection, And Reorder Decisions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Map trusted V2-016/V2-028 fulfilment facts to order states, publish customer-safe projections/actions, and decide whether a source order may be reconciled into a fresh V2-068 cart.

**Architecture:** This slice consumes data-only facts and returns lifecycle decisions. It does not implement picker/rider tasks, capacity, COD custody, stock recovery, invoice issuance, list persistence, pagination storage, or cart reconciliation.

**Tech Stack:** Go 1.26.4, standard-library `testing`, JSON fixtures.

---

## Required Skills

- `ponytail:ponytail` (`full`)
- `test-driven-development`
- `golang-testing`
- `zapna-pii-scrubber-india`
- `verification-before-completion`

Apply Ponytail by keeping fulfilment mapping, projection, and reorder eligibility as the three focused functions `DecideFulfilment`, `ProjectCustomer`, and `EvaluateReorder`; use plain structs and switches, add no umbrella dispatcher, presentation framework, repository, event bus, or invoice/cart adapter.

## Files

- Create: `services/core/internal/orderlifecycle/fulfilment.go`
- Create: `services/core/internal/orderlifecycle/fulfilment_test.go`
- Create: `services/core/internal/orderlifecycle/projection.go`
- Create: `services/core/internal/orderlifecycle/projection_test.go`
- Create: `services/core/internal/orderlifecycle/reorder.go`
- Create: `services/core/internal/orderlifecycle/reorder_test.go`
- Create: `services/core/internal/orderlifecycle/testdata/fulfilment/delivery.json`
- Create: `services/core/internal/orderlifecycle/testdata/fulfilment/pickup.json`
- Create: `services/core/internal/orderlifecycle/testdata/fulfilment/customer_projection.json`

## Exact Fact Vocabulary

```go
type DeliveryFactKind string
type PickupFactKind string

type DeliveryFact struct {
	Kind DeliveryFactKind
}

type PickupFact struct {
	Kind PickupFactKind
}

type FulfilmentCommand struct {
	Meta     FactMetadata
	Delivery *DeliveryFact
	Pickup   *PickupFact
}
```

Validation requires exactly one delivery or pickup payload, a recognized kind, matching expected order version, and a fulfilment mode matching that payload. Trusted `cod_collected` and `payment_received` facts request their timestamp projection effects; later completion validates those immutable timestamps.

Delivery facts:

```text
rider_claimed
delivery_started
cod_collected
delivered
delivery_failed
```

Pickup facts:

```text
ready_for_pickup
payment_received
collected
```

### Task 1: Decide delivery transitions

- [ ] **Step 1: Write failing table-driven tests**

Cover:

- `rider_claimed`: `packed -> rider_accepted`;
- `delivery_started`: `rider_accepted -> out_for_delivery`;
- prepaid `delivered`: `out_for_delivery -> delivered`;
- COD `delivered` requires a trusted prior `cod_collected` fact;
- `delivery_failed`: active delivery state to terminal `delivery_failed`;
- V2-028 exclusively owns post-failure `return_disposition_recorded` and any stock-recovery workflow; it is not a V2-003 lifecycle command and the terminal `delivery_failed` snapshot remains unchanged;
- store-pickup orders reject all delivery facts.

```go
func TestDecideDeliveryFacts(t *testing.T) {
	tests := []struct {
		name string
		from OrderState
		fact DeliveryFact
		want OrderState
	}{
		{"rider claim", StatePacked, DeliveryFact{Kind: DeliveryRiderClaimed}, StateRiderAccepted},
		{"start", StateRiderAccepted, DeliveryFact{Kind: DeliveryStarted}, StateOutForDelivery},
		{"delivered", StateOutForDelivery, DeliveryFact{Kind: DeliveryDelivered}, StateDelivered},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			order := deliveryOrder(tt.from)
			got := DecideFulfilment(order, FulfilmentCommand{Meta: deliveryMeta(), Delivery: &tt.fact})
			if !got.Accepted || got.NextState != tt.want {
				t.Fatalf("DecideFulfilment() = %#v, want %s", got, tt.want)
			}
		})
	}
}
```

- [ ] **Step 2: Verify RED**

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run TestDecideDeliveryFacts -count=1
Pop-Location
```

- [ ] **Step 3: Implement `DecideFulfilment` delivery branches**

Use an explicit current-state/fact switch. `delivered` returns `EffectEmitCompletionFact` with `CompletionKind: "order.delivered"`; failure emits no automatic refund or stock-restoration effect.

- [ ] **Step 4: Verify GREEN**

Run Step 2. Expected: PASS.

### Task 2: Decide store-pickup transitions

- [ ] Write failing tests proving:
  - `ready_for_pickup`: `packed -> ready_for_pickup`;
  - Razorpay pickup may collect without `payment_received`;
  - pay-at-pickup requires trusted `payment_received` before `collected`;
  - accepted `payment_received` requests `EffectSetPickupPaymentReceived` with the fact timestamp and the next snapshot contains it;
  - collected ends terminal `collected`;
  - no OTP or operator approval is required;
  - collected emits `order.collected` completion fact.
- [ ] Implement the pickup branch in `DecideFulfilment`.
- [ ] Add delivery tests proving accepted `cod_collected` requests `EffectSetCODCollectedAt` with the fact timestamp, updates the complete next snapshot, and emits no state transition by itself.
- [ ] Verify:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run TestDecidePickupFacts -count=1
Pop-Location
```

Expected: PASS.

### Task 3: Publish customer-safe projections and actions

- [ ] **Step 1: Write failing projection tests**

Define and test exact customer labels:

```text
Awaiting payment
Confirmed
Scheduled
Picking
Packed
Rider accepted
Out for delivery
Ready for pickup
Delivered
Collected
Payment expired
Cancelled
Delivery failed
Unable to fulfil
```

Refund labels (`Refund pending`, `Refunded`) are separate fields and never replace the canonical label.

- [ ] **Step 2: Implement projection types**

```go
type CustomerActions struct {
	CanCancel  bool
	CanReorder bool
}

type CustomerProjection struct {
	OrderID       string
	Version       uint64
	Status        string
	RefundStatus  string
	Actions       CustomerActions
	Lines         []CustomerLine
	Timeline      []CustomerStatusEvent
}

type CustomerLine struct {
	ProductName   string
	Quantity      int64
	UnitPricePaise int64
	LineTotalPaise int64
	Status        string
}

type CustomerStatusEvent struct {
	OccurredAt time.Time
	Status     string
}
```

`ProjectCustomer` maps the current state, refund state, safe line detail, available actions, and the append-only status timeline. V2-068 applies it to each scoped order for paginated history and to one order for safe detail; loading, ownership filtering, and pagination stay outside this package. The projection exposes no phone, address, actor, provider, picker, rider, audit, or internal reason fields.

- [ ] Add fixtures proving a history entry and detail projection contain only the safe fields above, preserve chronological customer-safe statuses, and redact internal actor/source/reason metadata.

- [ ] **Step 3: Test cancellation action**

`CanCancel` is true only when the cancel guard is enabled, the order is nonterminal, and `FirstPickedAt == nil`. Reads remain available when guards are disabled.

- [ ] **Step 4: Verify**

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run TestCustomerProjection -count=1
Pop-Location
```

Expected: PASS.

### Task 4: Decide fresh-cart reorder eligibility

- [ ] Write failing tests proving:
  - disabled guard returns `order.action_disabled`;
  - a persisted own order in any terminal or active state may be a reorder source;
  - the decision emits only `reconcile_source_order_into_fresh_cart`;
  - no old quote, price, stock, address, serviceability, payment, or window snapshot is copied;
  - V2-068 returns current `changed`, `capped`, `unavailable`, and `unresolved` line results.
- [ ] Implement:

```go
type ReorderDecision struct {
	Allowed       bool
	RejectionCode string
	SourceOrderID string
}
```

The module returns the source order ID only. V2-068 loads source lines under tenant/customer scope and reconciles current facts.

- [ ] Verify:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run TestReorderEligibility -count=1
Pop-Location
```

Expected: PASS.

### Task 5: Verify fixture sequences and commit

- [ ] Run delivery, pickup, projection, terminal, and reorder fixtures:

```powershell
Push-Location services/core
go test ./internal/orderlifecycle -run 'TestDecideDelivery|TestDecidePickup|TestCustomerProjection|TestReorderEligibility|TestFulfilmentFixtures' -count=1
Pop-Location
```

- [ ] Run the Plan 00 per-slice verification command.
- [ ] Record evidence in `docs/release/production-readiness/v2-003/reviews/07-fulfilment/verification-commands.json`.
- [ ] Commit:

```powershell
git add services/core/internal/orderlifecycle/fulfilment.go `
  services/core/internal/orderlifecycle/fulfilment_test.go `
  services/core/internal/orderlifecycle/projection.go `
  services/core/internal/orderlifecycle/projection_test.go `
  services/core/internal/orderlifecycle/reorder.go `
  services/core/internal/orderlifecycle/reorder_test.go `
  services/core/internal/orderlifecycle/testdata/fulfilment `
  docs/release/production-readiness/v2-003/reviews/07-fulfilment/verification-commands.json
git commit -m "feat(v2-003): decide fulfilment and customer projection"
```

## Acceptance Criteria

- [ ] Delivery/pickup facts map to one canonical order state without implementing task state machines.
- [ ] COD collection and pickup payment facts assert exact timestamp effects and complete resulting immutable snapshots.
- [ ] COD/pay-at-pickup collection prerequisites are explicit.
- [ ] Customer projection is ownership-safe and refund-orthogonal.
- [ ] Reorder never copies stale commercial facts.
- [ ] Completion facts are stable inputs for V2-040, not invoice implementation.
- [ ] Exported fulfilment command/fact shapes and invalid combinations are table-tested.
