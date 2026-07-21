# V2-068 Deep Contract And Fixtures Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` or `executing-plans`; apply `ponytail:ponytail` at `full` intensity before every design or coding decision. Track every checkbox.

**Goal:** Publish the smallest transaction-free `orderroot` contract, exact vocabulary, and cross-slice fixtures before persistence or handlers exist.

**Architecture:** A data-only public interface hides one private transaction authority. Pure commands/results consume IDs, versions, paise, whole-pack quantities, and already-authoritative upstream facts; they never expose repositories or reproduce upstream decisions.

**Tech Stack:** Go 1.26.4, standard library, V2-003 `orderlifecycle`, V2-004 problem/idempotency vocabulary, V2-024 catalog value types, JSON fixtures.

---

## Scope, Evidence, And Ownership

- Current gap: `services/core/internal/orderroot` does not exist. V2-003 decisions and V2-024 paise/quantity parsers already exist and must be reused.
- Create only: `services/core/internal/orderroot/doc.go`, `contract.go`, `contract_test.go`, `types.go`, `types_test.go`, `guards.go`, `guards_test.go`, `problems.go`, `problems_test.go`, `sealed_response.go`, `sealed_response_test.go`, `fixture_test.go`, and the four exact Plan 00 files under `services/core/internal/orderroot/testdata/`.
- Do not create stores, SQL, handlers, migrations, lifecycle algorithms, address/serviceability/window/payment-provider DTOs, or generated output.
- Required skills: `using-git-worktrees`, `ponytail:ponytail` full, `codebase-design`, `test-driven-development`, `golang-testing`, `zapna-paise-discipline`, `zapna-pii-scrubber-india`, `verification-before-completion`, and `requesting-code-review`; Plan 00's explicit review schema/verdict contract is authoritative.
- Depends on: reconciled baseline gate in Plan 00. Blocks Plans 03/05/07.

## Published Interface Shape

Implement this semantic shape; names are exact, while each command/result contains only fields exercised by a fixture or spec rule:

```go
type Interface interface {
	GetCart(context.Context, GetCartQuery) (Cart, error)
	SetCartLine(context.Context, SetCartLineCommand) (CartMutationResult, error)
	ReconcileCart(context.Context, ReconcileCartCommand) (CartMutationResult, error)
	PreviewCheckout(context.Context, PreviewCheckoutCommand) (QuoteMutationResult, error)
	PaymentMethods(context.Context, PaymentMethodsQuery) (PaymentMethods, error)
	AdmitOrder(context.Context, AdmitOrderCommand) (AdmitOrderResult, error)
	GetOrder(context.Context, GetOrderQuery) (Order, error)
	ListOrders(context.Context, ListOrdersQuery) (OrderPage, error)
	CancelOrder(context.Context, CancelOrderCommand) (OrderMutationResult, error)
	Reorder(context.Context, ReorderCommand) (CartMutationResult, error)
	ApplyPaymentFact(context.Context, ApplyPaymentFactCommand) (OrderMutationResult, error)
	ApplyFulfilmentFact(context.Context, ApplyFulfilmentFactCommand) (OrderMutationResult, error)
	ExpireAwaitingPayment(context.Context, ExpireAwaitingPaymentCommand) (ExpiryBatchResult, error)
	DispatchOutbox(context.Context, DispatchOutboxCommand) (OutboxBatchResult, error)
}

type Quantity int64 // whole packs; wire/database canonical form remains N.000
type Paise = catalog.Paise

type SealedResponse struct {
	StatusCode int
	Body       []byte
}

type CartMutationResult struct { Cart Cart; SealedResponse SealedResponse }
type QuoteMutationResult struct { Quote CheckoutQuote; SealedResponse SealedResponse }
type OrderMutationResult struct { Order Order; SealedResponse SealedResponse }
type AdmitOrderResult struct {
	Order            *Order
	ReplacementQuote *CheckoutQuote
	SealedResponse   SealedResponse
}

type Scope struct {
	TenantID, StoreID, OutletID, ActorID, ActorIDDigest, ActorType, RequestID string
}
type CustomerScope struct { Scope; CustomerID string }
type GetCartQuery struct { CustomerScope }
type SetCartLineCommand struct {
	CustomerScope
	ListingID, Quantity string
	ExpectedCartRevision uint64
}
type ReconcileCartCommand struct { CustomerScope; ExpectedCartRevision uint64 }
type PreviewCheckoutCommand struct {
	CustomerScope
	ExpectedCartRevision, CustomerContextVersion, SlotVersion uint64
	FulfilmentMode, SlotID string
}
type PaymentMethodsQuery struct { CustomerScope; QuoteID string }
type AdmitOrderCommand struct {
	CustomerScope
	QuoteID, SlotID, PaymentMode string
	ExpectedQuoteVersion, CustomerContextVersion, SlotVersion uint64
	ServiceabilityVersion *uint64
}
type GetOrderQuery struct { CustomerScope; OrderID string; Operator, Service bool }
type ListOrdersQuery struct { CustomerScope; Operator bool; Limit int; Cursor string }
type CancelOrderCommand struct { CustomerScope; OrderID string; ExpectedOrderVersion uint64 }
type ReorderCommand struct { CustomerScope; OrderID string; ExpectedCartRevision uint64 }
type ApplyPaymentFactCommand struct { Scope; OrderID string; Fact orderlifecycle.PaymentCommand }
type ApplyFulfilmentFactCommand struct { Scope; OrderID string; Picking *orderlifecycle.PickingCommand; Fulfilment *orderlifecycle.FulfilmentCommand }
type ExpireAwaitingPaymentCommand struct { Scope; Before time.Time; Limit int; Cursor string }
type DispatchOutboxCommand struct { Scope; Now time.Time; Limit int; ClaimOwner string; ClaimDuration time.Duration }
type OrderPage struct { Orders []Order; NextCursor string }
type ExpiryBatchResult struct { Examined int; Expired int; NextCursor string; OldestDueAt *time.Time }
type OutboxFactLag struct { FactType string; OldestUnpublishedAt time.Time }
type OutboxBatchResult struct { Claimed int; Published int; Retried int; Lag []OutboxFactLag }
```

`GetOrderQuery` permits exactly one audience mode: customer (`CustomerID` nonempty and both booleans false), operator (`CustomerID` empty, `Operator=true`, `Service=false`), or trusted internal workload (`CustomerID` empty, `Operator=false`, `Service=true`). All modes require the trusted embedded tenant/store/outlet `Scope`; service mode is a read-only exact-scope authorization lookup and never bypasses RLS or returns another outlet. Invalid zero/multiple modes fail closed before SQL. `OldestDueAt` and `OutboxFactLag` are bounded operational facts produced by `orderroot` from its tenant-scoped queries. The runtime may derive only age gauges from them; it never queries order/outbox tables directly. `Lag` contains only the three closed Plan 00 outbox fact types in lexical order and carries no IDs or payload data.

The value objects referenced above are not left to the implementer. Put these exact exported fields in `types.go` (JSON tags are part of the contract); private persistence-only fields belong in later files:

```go
type Cart struct {
	ID string `json:"cart_id"`
	Version uint64 `json:"version"`
	CustomerID string `json:"customer_id"`
	StoreID string `json:"store_id"`
	OutletID string `json:"outlet_id"`
	Lines []CartLine `json:"lines"`
	RequiresReconcile bool `json:"requires_reconcile"`
}
type CartLine struct {
	ListingID string `json:"listing_id"`
	DisplayName string `json:"display_name"`
	PackDisplay string `json:"pack_display"`
	Quantity string `json:"quantity"`
	SellingPricePaise Paise `json:"selling_price_paise"`
	MRPPaise *Paise `json:"mrp_paise,omitempty"`
	LineSubtotalPaise Paise `json:"line_subtotal_paise"`
	CatalogVersion uint64 `json:"catalog_version"`
	StockVersion uint64 `json:"stock_version"`
}
```

`Cart.RequiresReconcile` is derived, never caller-supplied. Persistence keeps one private 32-byte `reconciled_facts_sha256` on the cart. Its canonical input is every resulting cart line sorted by `listing_id`, with each field encoded as `(uint32 big-endian byte length || UTF-8 bytes)`: `listing_id`, decimal whole-pack quantity, `addable` as `true|false`, decimal selling-price paise, MRP presence `0|1`, decimal MRP paise when present, decimal catalog version, and decimal stock version. The empty cart hashes the empty byte sequence. `SetCartLine` and `ReconcileCart` recompute and store the digest from authoritative V2-024 facts in the same transaction; `GetCart` recomputes it without mutation and sets `RequiresReconcile` on mismatch; `PreviewCheckout` recomputes after locking and rejects a mismatch with `cart.reconcile_required`. The digest never appears in JSON, logs, audit safe facts, or commands.

```go
type QuoteBlocker struct { Kind string `json:"kind"`; RefetchRequired bool `json:"refetch_required"` }
type PaymentMethod struct { Mode string `json:"mode"`; Enabled bool `json:"enabled"`; DisabledReason string `json:"disabled_reason,omitempty"` }
type PaymentMethods struct { QuoteID string `json:"quote_id"`; QuoteVersion uint64 `json:"quote_version"`; Methods []PaymentMethod `json:"methods"` }
type ServiceabilitySnapshot struct { DecisionID string `json:"decision_id"`; Version uint64 `json:"version"`; Serviceable bool `json:"serviceable"`; ReasonCode string `json:"reason_code,omitempty"` }
type CheckoutQuote struct {
	ID string `json:"quote_id"`
	Version uint64 `json:"version"`
	CartID string `json:"cart_id"`
	CartVersion uint64 `json:"cart_version"`
	CustomerContextVersion uint64 `json:"customer_context_version"`
	ServiceabilityVersion *uint64 `json:"serviceability_version,omitempty"`
	CommercialRevision uint64 `json:"commercial_revision"`
	ExpiresAt time.Time `json:"expires_at"`
	Lines []CartLine `json:"lines"`
	SubtotalPaise Paise `json:"subtotal_paise"`
	MinimumSubtotalPaise Paise `json:"minimum_subtotal_paise"`
	MinimumMet bool `json:"minimum_met"`
	DeliveryFeePaise Paise `json:"delivery_fee_paise"`
	FreeDeliveryThresholdPaise Paise `json:"free_delivery_threshold_paise"`
	FreeDeliveryProgressPaise Paise `json:"free_delivery_progress_paise"`
	TotalPaise Paise `json:"total_paise"`
	FulfilmentMode string `json:"fulfilment_mode"`
	SlotID string `json:"slot_id"`
	SlotVersion uint64 `json:"slot_version"`
	Serviceability *ServiceabilitySnapshot `json:"serviceability,omitempty"`
	Methods []PaymentMethod `json:"payment_methods"`
	Blockers []QuoteBlocker `json:"blockers"`
}
type OrderLine struct {
	LineID string `json:"line_id"`
	ListingID string `json:"listing_id"`
	DisplayName string `json:"display_name"`
	PackDisplay string `json:"pack_display"`
	Quantity string `json:"quantity"`
	SellingPricePaise Paise `json:"selling_price_paise"`
	MRPPaise *Paise `json:"mrp_paise,omitempty"`
	LineSubtotalPaise Paise `json:"line_subtotal_paise"`
	Status string `json:"status"`
}
type CustomerActionsView struct { CanCancel bool `json:"can_cancel"`; CanReorder bool `json:"can_reorder"` }
type CustomerTimelineView struct { OccurredAt time.Time `json:"occurred_at"`; Status string `json:"status"` }
type CustomerLifecycleView struct { Status string `json:"status"`; RefundStatus string `json:"refund_status"`; Actions CustomerActionsView `json:"actions"`; Timeline []CustomerTimelineView `json:"timeline"` }
type Order struct {
	ID string `json:"order_id"`
	Version uint64 `json:"version"`
	CustomerID string `json:"customer_id"`
	StoreID string `json:"store_id"`
	OutletID string `json:"outlet_id"`
	Lifecycle CustomerLifecycleView `json:"lifecycle"`
	PaymentMode string `json:"payment_mode"`
	FulfilmentMode string `json:"fulfilment_mode"`
	SlotID string `json:"slot_id"`
	Lines []OrderLine `json:"lines"`
	SubtotalPaise Paise `json:"subtotal_paise"`
	DeliveryFeePaise Paise `json:"delivery_fee_paise"`
	TotalPaise Paise `json:"total_paise"`
	PaymentExpiresAt *time.Time `json:"payment_expires_at,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
```

`types.go` imports `errors`, `math`, `time`, and `internal/catalog`; `contract.go` imports `context`, `time`, and `internal/orderlifecycle`. Use these exact guard/problem declarations in their named files:

```go
type Guards struct { Cart, CheckoutPreview, OrderAdmission, COD, PayAtPickup, Razorpay bool }
type DomainError struct { Code string; StatusCode int; SafeFacts map[string]any }
func (e *DomainError) Error() string { return e.Code }
const (
	ProblemCartRevisionConflict = "cart.revision_conflict"
	ProblemCartListingNotAddable = "cart.listing_not_addable"
	ProblemCartQuantityCapped = "cart.quantity_capped"
	ProblemCartReconcileRequired = "cart.reconcile_required"
	ProblemQuoteStale = "checkout.quote_stale"
	ProblemQuoteExpired = "checkout.quote_expired"
	ProblemQuoteConsumed = "checkout.quote_consumed"
	ProblemMinimumNotMet = "checkout.minimum_not_met"
	ProblemUnserviceable = "checkout.unserviceable"
	ProblemPaymentModeUnavailable = "checkout.payment_mode_unavailable"
	ProblemStockChanged = "checkout.stock_changed"
	ProblemWindowFull = "fulfilment_window.full"
	ProblemWindowCutoffPassed = "fulfilment_window.cutoff_passed"
	ProblemStockCommitmentConflict = "stock.commitment_conflict"
	ProblemStockRebaseOvercommitted = "stock.rebase_overcommitted"
)
```

The arithmetic and response-sealing implementations are exact:

```go
func (q Quantity) Validate() error { if q <= 0 { return errors.New("quantity must be positive whole packs") }; return nil }
func checkedAddPaise(a,b Paise) (Paise,error) {
	if a < 0 || b < 0 || int64(a) > math.MaxInt64-int64(b) { return 0,errors.New("paise addition overflow") }
	return Paise(int64(a)+int64(b)),nil
}
func checkedMultiplyPaise(unit Paise, quantity Quantity) (Paise,error) {
	if unit < 0 || quantity <= 0 || (unit != 0 && int64(quantity) > math.MaxInt64/int64(unit)) { return 0,errors.New("paise multiplication overflow") }
	return Paise(int64(unit)*int64(quantity)),nil
}
func SealMutationResponse(status int,envelope any) (SealedResponse,error) {
	if status < 100 || status > 599 { return SealedResponse{},errors.New("invalid HTTP status") }
	var buf bytes.Buffer
	enc:=json.NewEncoder(&buf); enc.SetEscapeHTML(true)
	if err:=enc.Encode(envelope); err!=nil { return SealedResponse{},err }
	body:=bytes.Clone(buf.Bytes())
	if len(bytes.TrimSpace(body))==0 || !json.Valid(bytes.TrimSpace(body)) { return SealedResponse{},errors.New("invalid response JSON") }
	return SealedResponse{StatusCode:status,Body:body},nil
}
```

The four fixture files use one strict envelope, `{"schema_version":"1","cases":[...]}`. Their complete initial bodies are below. Later slices add cases by extending these arrays; they do not change existing fields or outcomes.

`v2_068_cart_quote_cases.json`:

```json
{"schema_version":"1","cases":[{"name":"cart_revision_conflict","quantity":"2.000","subtotal_paise":5000,"fee_paise":0,"total_paise":5000,"expected_problem":"cart.revision_conflict"},{"name":"cart_quantity_capped","quantity":"3.000","subtotal_paise":7500,"fee_paise":0,"total_paise":7500,"expected_problem":"cart.quantity_capped"},{"name":"delivery_below_free_threshold","quantity":"2.000","subtotal_paise":5000,"fee_paise":500,"total_paise":5500,"expected_problem":""},{"name":"delivery_at_free_threshold","quantity":"4.000","subtotal_paise":10000,"fee_paise":0,"total_paise":10000,"expected_problem":""},{"name":"pickup_fee_zero","quantity":"2.000","subtotal_paise":5000,"fee_paise":0,"total_paise":5000,"expected_problem":""},{"name":"minimum_not_met","quantity":"1.000","subtotal_paise":2500,"fee_paise":500,"total_paise":3000,"expected_problem":"checkout.minimum_not_met"},{"name":"quote_stale","quantity":"2.000","subtotal_paise":5000,"fee_paise":500,"total_paise":5500,"expected_problem":"checkout.quote_stale"},{"name":"quote_expired","quantity":"2.000","subtotal_paise":5000,"fee_paise":500,"total_paise":5500,"expected_problem":"checkout.quote_expired"},{"name":"quote_consumed","quantity":"2.000","subtotal_paise":5000,"fee_paise":500,"total_paise":5500,"expected_problem":"checkout.quote_consumed"}]}
```

`v2_068_stock_cases.json`:

```json
{"schema_version":"1","cases":[{"name":"zero_stock","imported":0,"active":0,"consumed_after_observation":0,"available":0,"expected_problem":"checkout.stock_changed"},{"name":"stock_capped","imported":5,"active":2,"consumed_after_observation":0,"available":3,"expected_problem":"cart.quantity_capped"},{"name":"import_rebase","imported":7,"active":2,"consumed_after_observation":1,"available":4,"expected_problem":""},{"name":"import_rebase_overcommitted","imported":1,"active":2,"consumed_after_observation":1,"available":0,"expected_problem":"stock.rebase_overcommitted"},{"name":"picker_unavailable_suppresses","imported":7,"active":1,"consumed_after_observation":0,"available":0,"expected_problem":""}]}
```

`v2_068_admission_cases.json`:

```json
{"schema_version":"1","cases":[{"name":"pickup_cod","mode":"cod","fulfilment":"pickup","same_key_replay":false,"expected_state":"","expected_problem":"checkout.payment_mode_unavailable"},{"name":"pickup_pay_at_pickup","mode":"pay_at_pickup","fulfilment":"pickup","same_key_replay":false,"expected_state":"scheduled","expected_problem":""},{"name":"delivery_cod","mode":"cod","fulfilment":"delivery","same_key_replay":false,"expected_state":"scheduled","expected_problem":""},{"name":"razorpay","mode":"razorpay","fulfilment":"delivery","same_key_replay":false,"expected_state":"awaiting_payment","expected_problem":""},{"name":"same_key_replay","mode":"cod","fulfilment":"delivery","same_key_replay":true,"expected_state":"scheduled","expected_problem":""},{"name":"last_stock_loser","mode":"cod","fulfilment":"delivery","same_key_replay":false,"expected_state":"","expected_problem":"stock.commitment_conflict"},{"name":"last_capacity_loser","mode":"cod","fulfilment":"delivery","same_key_replay":false,"expected_state":"","expected_problem":"fulfilment_window.full"},{"name":"transaction_rollback","mode":"cod","fulfilment":"delivery","same_key_replay":false,"expected_state":"","expected_problem":"stock.commitment_conflict"}]}
```

`v2_068_lifecycle_cases.json`:

```json
{"schema_version":"1","cases":[{"name":"cancel_release","fact":"customer_cancel","expected_state":"cancelled","expected_release":true,"expected_projection":"order"},{"name":"cancel_release_replay","fact":"customer_cancel","expected_state":"cancelled","expected_release":false,"expected_projection":"order"},{"name":"razorpay_expiry","fact":"payment_expired","expected_state":"payment_expired","expected_release":true,"expected_projection":"order"},{"name":"picked_consumes","fact":"line_picked","expected_state":"picking","expected_release":false,"expected_projection":"order"},{"name":"unavailable_releases","fact":"line_unavailable","expected_state":"picking","expected_release":true,"expected_projection":"order"},{"name":"all_unavailable_cancels","fact":"all_lines_unavailable","expected_state":"unable_to_fulfil","expected_release":true,"expected_projection":"order"},{"name":"delivery_completion_consumption","fact":"delivered","expected_state":"delivered","expected_release":false,"expected_projection":"order"},{"name":"reorder_current_catalog","fact":"reorder","expected_state":"","expected_release":false,"expected_projection":"cart"}]}
```

`fixture_test.go` expands every compact case over this immutable full-fact base before invoking a rule. A case may override only fields present in its strict case struct; thus no executor chooses missing IDs, versions, time, price, context, stock, or lifecycle state:

```go
var v2068FixtureBase = struct{
	TenantID,StoreID,OutletID,CustomerID,CartID,ListingID,QuoteID,SlotID,OrderID,LineID string
	OrderState,PaymentMode,PaymentState,RefundState,FulfilmentMode,LineState string
	DisplayName,PackDisplay,ListingState,ServiceabilityDecisionID,ServiceabilityReason,WindowDecisionID,WindowState,IdempotencyScope,IdempotencyKey,IdempotencyExecutionState,RequestFingerprint,KeyDigest,SourceFactID,Producer,SourceAggregateID,ActorKind,ActorIDDigest,ReasonCode string
	Now,SourceObservedAt,PickingReleaseAt,FactOccurredAt,SlotStartsAt,SlotEndsAt,SlotCutoffAt time.Time
	FactVerifiedAt *time.Time
	MRPPaise *int64
	CartVersion,CatalogVersion,StockVersion,QuoteVersion,CustomerContextVersion,ServiceabilityVersion,SlotVersion,OrderVersion,LineRevision,SourceVersion,ExpectedOrderVersion uint64
	SellingPricePaise,MinimumPaise,FreeThresholdPaise,ConfiguredFeePaise,ImportedOnHand,ActiveCommitments,ConsumptionAfterObservation,AvailableToSell,WindowCapacity,WindowBooked,QuantityWholePacks,FrozenTotalPaise,AmountDuePaise,CapturedPaise,AllocatedRefundPaise,RefundedPaise int64
	ListingAddable,ProviderActive,SlotEligible,Serviceable,PickerTaskExists,WindowIsBooked bool
}{
	TenantID:"00000000-0000-4000-8000-000000000068",StoreID:"00000000-0000-4000-8000-000000000069",OutletID:"00000000-0000-4000-8000-000000000070",CustomerID:"00000000-0000-4000-8000-000000000071",
	CartID:"00000000-0000-4000-8000-000000000072",ListingID:"00000000-0000-4000-8000-000000000073",QuoteID:"00000000-0000-4000-8000-000000000075",SlotID:"00000000-0000-4000-8000-000000000076",OrderID:"00000000-0000-4000-8000-000000000077",LineID:"00000000-0000-4000-8000-000000000078",
	Now:time.Date(2026,7,19,10,0,0,0,time.UTC),SourceObservedAt:time.Date(2026,7,19,9,55,0,0,time.UTC),PickingReleaseAt:time.Date(2026,7,19,10,30,0,0,time.UTC),
	CartVersion:3,CatalogVersion:5,StockVersion:7,QuoteVersion:2,CustomerContextVersion:4,ServiceabilityVersion:6,SlotVersion:8,OrderVersion:4,LineRevision:2,SourceVersion:3,ExpectedOrderVersion:4,
	OrderState:"scheduled",PaymentMode:"cod",PaymentState:"not_required",RefundState:"none",FulfilmentMode:"delivery",LineState:"pending",
	DisplayName:"Fixture Rice",PackDisplay:"1 kg pack",ListingState:"published",ServiceabilityDecisionID:"svc-v2-014-068",ServiceabilityReason:"serviceable",WindowDecisionID:"window-v2-071-068",WindowState:"open",IdempotencyScope:"orders.create.v1",IdempotencyKey:"test-only-v2-068-idem-001",IdempotencyExecutionState:"in_progress",RequestFingerprint:"sha256:393d62ce9dd265142771655db33ca26a98bc20d042eaf6aecefb53421008e80e",KeyDigest:"sha256:24023434685f439103275ad111726cee571a414baa498dcfe2fa0c3bd0725369",
	MRPPaise:func()*int64{v:=3000;return &v}(),SlotStartsAt:time.Date(2026,7,19,10,15,0,0,time.UTC),SlotEndsAt:time.Date(2026,7,19,11,15,0,0,time.UTC),SlotCutoffAt:time.Date(2026,7,19,10,10,0,0,time.UTC),
	SourceFactID:"fact-v2-068-001",Producer:"v2-016",SourceAggregateID:"00000000-0000-4000-8000-000000000077",ActorKind:"workload",ActorIDDigest:"sha256:ec441ede5e6cc923d3107d13d921eb7f5aa436bdf8a428ea2d1e512a0688aa4a",ReasonCode:"fixture",FactOccurredAt:time.Date(2026,7,19,10,1,0,0,time.UTC),FactVerifiedAt:func()*time.Time{v:=time.Date(2026,7,19,10,1,1,0,time.UTC);return &v}(),
	SellingPricePaise:2500,MinimumPaise:5000,FreeThresholdPaise:10000,ConfiguredFeePaise:500,ImportedOnHand:5,ActiveCommitments:1,ConsumptionAfterObservation:0,AvailableToSell:4,WindowCapacity:10,WindowBooked:2,QuantityWholePacks:2,FrozenTotalPaise:5500,AmountDuePaise:5500,
	ListingAddable:true,ProviderActive:true,SlotEligible:true,Serviceable:true,PickerTaskExists:true,WindowIsBooked:true,
}
```

The fixture base deliberately has no quote TTL or generated expiry. The `quote_expired` validation case constructs an already-issued quote at `Now.Add(-time.Nanosecond)` and non-expired validation cases use `Now.Add(time.Nanosecond)`; neither asserts creation duration. Plan 05 remains blocked until the approved spec amendment supplies the exact TTL and replaces those boundary-only values in quote-creation fixtures.

## Execution correction: executable-fixture authority invariants

The first two Plan 02 reviews classified a repeated `fixture_executability` failure. The earlier generic instruction to expand a case and then "invoke a rule" was underspecified and is stale if read as permission to implement test-local order transitions or to trust compact monetary outcomes. The corrected approach is mandatory before Plan 02 may approve:

- The cart/quote executor derives line subtotal from `v2068FixtureBase.SellingPricePaise` and parsed whole-pack quantity through `checkedMultiplyPaise`; it then derives fee and total. It must reject a fixture that changes both subtotal and total consistently away from unit-price times quantity.
- The lifecycle executor is an adapter to the merged V2-003 authority only. It calls `DecideAdmission` for every otherwise-eligible admission fixture; builds real `orderlifecycle.OrderFacts`, `FactMetadata`, and the applicable cancellation/payment/picking/fulfilment command; calls `DecideCancellation`, `DecidePayment`, `DecidePicking`, or `DecideFulfilment`; and uses `EvaluateReorder` for reorder. It derives every successful admission legal state and exact timeline from the returned V2-003 decision after V2-068-owned stock, capacity, fulfilment, and payment-eligibility checks. It derives lifecycle state, release, projection, and problem from returned decisions/effects. A local payment-mode-to-state switch, local lifecycle state machine, copied transition table, or locally invented producer/guard rule is forbidden. An injected counter and tampered-decision regression prove every successful admission fixture uses `DecideAdmission` and rejects changed state/timeline output.
- Test-only scenario selection may choose which V2-003 command to construct and may apply the compact case's explicit base overrides. It may not decide the lifecycle result. Rejection fixtures must exercise the real V2-003 version, transition, cancellation-window, and action-disabled paths.
- `unavailable_releases` requires a second deterministic pending line so V2-003 can distinguish a partial unavailability from `all_lines_unavailable`; add one test-only canonical `OtherLineID` to the immutable fixture facts and never infer an ID in the executor. `picked_consumes` first invokes the real picker-claimed decision, and delivery completion first invokes the real COD-collected decision when its frozen payment mode requires it. Apply preparation decisions through one generic decision/effect reducer; preparation code may not assign a transition result independently.
- `cancel_release_replay` invokes the real cancellation decision once, applies and records that accepted fact/result, then exercises both replay layers. Request identity A replays at V2-004 with no fact derivation. Distinct idempotency-key identity B carries the identical request body/fingerprint and identical applied-fact identity/coordinates; changing the request fingerprint merely because the key changed is forbidden. B must receive and store the applied-fact record's outcome/original effect cardinality while reporting zero newly-applied effects, and must not call `DecideCancellation` again. Assertions cover A initial, A replay, B initial-over-fact-replay, and B replay: all four retain the same original recorded-effect cardinality, while only A initial reports newly-applied effects. Treating an identical applied-fact replay as an error or calling `DecideCancellation` a second time is explicitly wrong because V2-003 correctly rejects cancellation from `cancelled`.
- The replay harness is an executable test seam, not a fabricated empty decision. It keeps two distinct indexes: V2-004 request identity `(tenant_id, exact scope, idempotency-key digest)` bound to the request fingerprint, and applied-fact identity `(tenant_id, producer, source_fact_id)`. The request-key value has no fact ID or producer field and accepts a completed replay before any fact is derived. A different fact ID inside a callback that would run only for a new request can never create a second execution under the same V2-004 identity; a fact collision is checked only in the applied-fact index. The applied-fact record binds the exact order ID, fact type, source aggregate ID/version, expected order version, canonical fact fingerprint, recorded outcome, and original applied-effect cardinality. Its test-only fact fingerprint is lowercase SHA-256 of canonical uint32-big-endian-length-prefixed UTF-8 `FactID`, `Producer`, fact type, `SourceAggregateID`, decimal `SourceVersion`, decimal `ExpectedOrderVersion`, UTC RFC3339Nano `OccurredAt`, the exact verified-at value or an explicit nil marker, `ActorKind`, `ActorIDDigest`, and `ReasonCode`, in that order; it never reuses the V2-004 request fingerprint. Tests bind this encoder to one immutable expected digest computed independently from the implementation and mutate every metadata field plus nil/non-nil/time-zone representations, so the implementation cannot verify itself with a shared oracle. Reusing its identity with any changed bound coordinate, metadata, or fact fingerprint fails closed; an identical fact returns that recorded outcome and original effect cardinality with `replayed=true` and zero newly-applied effects without invoking V2-003. Composition passes a new request's exact applied-fact replay through as its stored request result with zero new effects; it never converts `factResult.Replayed` into an error. Both indexes return the recorded result with `replayed=true` and zero newly-applied effects, and reject their own identity conflicts. Admission `same_key_replay` and cancellation use the request index; cancellation's first execution composes the applied-fact index before V2-003. Cancellation cases use exact scope `orders.cancel.v1`, and the injected cancellation counter proves exactly one V2-003 call across both replay layers.
- Lifecycle fixture assertions consume every returned effect exactly once. Each scenario has an exact effect-kind, line/revision, paise, completion/refund marker, and cardinality expectation; duplicate, missing, unsupported, or payload-drifted effects fail. Every scenario also has exact timeline cardinality, `Previous`, `Next`, and reason expectations, not merely final-state continuity. Preparation decisions are subject to the same timeline/effect checks.
- `FactMetadata.SourceAggregateID` comes from the immutable fixture fact and is never replaced with `OrderID` by the adapter. The earlier universal `SourceAggregateID == OrderID` assertion is wrong and must be removed: payment, picking, and fulfilment may use producer-owned aggregate IDs. Until the owning upstream contract is merged, injected decider tests prove the supplied coordinate is preserved byte-for-byte; producer-specific coordinate validation remains at the owning adapter and is not invented here.
- Fixture money validation rejects a selling price above MRP in addition to deriving subtotal from selling price times quantity. The regression mutates MRP below selling price and must fail even when other arithmetic remains internally consistent.
- Adversarial regressions must fail for a changed subtotal (even when total changes with it), fee, total, stock availability, admission state/problem, and lifecycle state/release/projection/problem. Add an authority-reuse regression that would fail if the lifecycle executor stopped invoking the named V2-003 entry points.

These invariants change the repair approach rather than adding another case-name oracle. They are part of Task 4 and Task 5 acceptance.

Commands carry trusted `TenantID`, `StoreID`, `OutletID`, actor/workload identity, request ID, and idempotency execution only where needed. Customer commands carry trusted `CustomerID`; bodies never supply trusted scope. Idempotent HTTP mutation results include one immutable `SealedResponse`; canonical package functions encode the exact data/problem envelope with `json.Encoder` and a trailing newline, matching V2-004 replay bytes. Handlers must write it unchanged. The job-only expiry and outbox batches are not HTTP results: the deep module owns due-order processing and outbox claim/publish/ack so jobs never query order tables. `Order` and `CheckoutQuote` freeze display name, unit price, quantity, line subtotal, fees, total, fulfilment selection snapshot, and the versions/decision IDs required by the active spec. Sensitive delivery/receiver content is represented by a merged V2-067 data fact at the adapter boundary; this plan does not invent it.

## Tasks

Use this exact RED/GREEN loop; each checkbox is one micro-step:

- [ ] Create `contract_test.go` with `func TestInterfaceHasExactMethodSet(t *testing.T)` and the fourteen names shown above.
- [ ] Run `Push-Location services/core; go test ./internal/orderroot -run TestInterfaceHasExactMethodSet -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`; expected RED is `undefined: Interface` (not a missing `go.mod`).
- [ ] Create `doc.go` and the smallest `contract.go` containing only the interface and named command/result structs printed above; rerun the same self-contained command and expect exit `0`.
- [ ] Add `func TestInterfaceExportsNoTransactionTypes(t *testing.T)` using `reflect.Type` and explicit forbidden package paths `internal/db` and `github.com/jackc/pgx`; run RED.
- [ ] Fill command/result fields one route at a time from the contract table; rerun after each method until GREEN.
- [ ] Create `types_test.go` with `TestCheckedPaiseAddOverflow`, `TestCheckedPaiseMultiplyOverflow`, and `TestQuantityMustBePositiveWholePacks`; run RED.
- [ ] Add `checkedAddPaise`, `checkedMultiplyPaise`, and `Quantity.Validate` in `types.go` using `math.MaxInt64` bounds; rerun each named test GREEN.
- [ ] Create `sealed_response_test.go` with the exact golden below; run RED, add `SealMutationResponse`, rerun GREEN.

```go
func TestSealMutationResponseCopiesCanonicalJSONLine(t *testing.T) {
	got, err := SealMutationResponse(201, map[string]any{"data": map[string]any{"order_id": "00000000-0000-4000-8000-000000000068"}})
	if err != nil { t.Fatal(err) }
	want := []byte("{\"data\":{\"order_id\":\"00000000-0000-4000-8000-000000000068\"}}\n")
	if got.StatusCode != 201 || !bytes.Equal(got.Body, want) { t.Fatalf("got %#v", got) }
}
```

- [ ] Add one fixture case, add its strict decoder assertion, run the named subtest RED, then fill the complete case and rerun GREEN. Repeat separately for each case category named in Task 4; never paste an unvalidated batch.
- [ ] Run `gofmt -w services/core/internal/orderroot/*.go`, focused test, full package test, vet, and diff check in that order; stop on the first nonzero.

- [ ] **Task 1: Prove the boundary with failing compile-time tests.** Create `contract_test.go` and `types_test.go`. Assert the exact method set and use reflection to reject parameters/results assignable to `db.Tx`, `pgx.Tx`, or exported repository/lock-token interfaces; names such as `StoreID`, `GetCartQuery`, and `GetOrderQuery` are valid. Assert the exact customer/operator/service `GetOrderQuery` one-of rule, including zero-mode, multi-mode, missing trusted scope, and cross-outlet rejection expectations. Assert that each internal fact command has exactly one authoritative nested `orderlifecycle.FactMetadata` and no duplicate outer fact ID/version fields. Assert checked money arithmetic, positive whole-pack domain values, guards default false, the 15 V2-068 problem codes are unique, and the four reused lifecycle codes retain the Plan 00 mappings. Canonical string-to-whole-pack conversion is deliberately Plan 07's V2-024 seam, not a Plan 01 dependency.
- [ ] Run `Push-Location services/core; go test ./internal/orderroot -run 'TestContract|TestQuantity|TestPaise|TestGuards|TestProblem' -count=1; $c=$LASTEXITCODE; Pop-Location; exit $c`. Expected before implementation: compile/test failure for missing contract. Record it.
- [ ] **Task 2: Implement the minimum types and interface.** Create `doc.go`, `contract.go`, `types.go`, `guards.go`, and `problems.go`. Reuse `catalog.Paise` for parsing instead of adding another parser; add checked arithmetic local to the order calculation only.
- [ ] **Task 3: Seal exact responses before persistence.** Create `sealed_response.go` and tests with this exact pure shape: `func SealMutationResponse(status int, envelope any) (SealedResponse, error)`. Reject status outside 100–599 and empty/invalid JSON. Golden tests compare exact bytes for an admitted order and a `checkout.quote_stale` replacement-quote problem, then mutate the caller buffer and prove the sealed copy is unchanged.
- [ ] **Task 4: Publish executable fixtures.** Add the four Plan 00 JSON files. Each case has `name`, complete input facts, exact outcome/problem, and safe current facts. Cover same-key replay, cart revision conflict, quote staleness/expiry/consumption, each payment mode, minimum/fee threshold, zero/capped stock, import rebase, admission rollback, cancellation, payment expiry, fulfilled consumption, reorder-to-current-catalog semantics, and one lifecycle rejection for each reused `object.version_conflict`, `state.invalid_transition`, `order.cancellation_window_closed`, and `order.action_disabled` code.
- [ ] **Task 5: Add a fixture decoder test.** Create `fixture_test.go`; reject unknown fields with `json.Decoder.DisallowUnknownFields`, require unique case names, canonical UUIDs, `N.000` quantities, integer paise, no raw phone/address/coordinates/provider payload, allow only the exact `test-only-v2-068-idem-001` synthetic key, and require exact expected problem codes. Tests prove the synthetic key is never copied to response/log/evidence facts.
- [ ] **Task 6: Verify and commit.** Run the commands below, inspect `git diff`, then commit only owned files with `git commit -m "feat(v2-068): publish orderroot contract"`.

## Verification And Expected Result

```powershell
Push-Location services/core
go test ./internal/orderroot -count=1
if ($LASTEXITCODE -ne 0) { Pop-Location; exit $LASTEXITCODE }
go vet ./internal/orderroot
$code=$LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm repo:spec
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --check
```

All commands exit `0`; every fixture decodes; boundary tests find no transaction/storage leakage. Plan 02 must record `APPROVE_SLICE_SCOPE` before dependent work begins. This slice is not production-ready.
