package orderroot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

const v2068SyntheticIdempotencyKey = "test-only-v2-068-idem-001"

var (
	v2068UUIDPattern     = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	v2068QuantityPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.000$`)
)

type fixtureEnvelope[T any] struct {
	SchemaVersion string `json:"schema_version"`
	Cases         []T    `json:"cases"`
}

type fixtureCartQuoteCase struct {
	Name            string `json:"name"`
	Quantity        string `json:"quantity"`
	SubtotalPaise   int64  `json:"subtotal_paise"`
	FeePaise        int64  `json:"fee_paise"`
	TotalPaise      int64  `json:"total_paise"`
	ExpectedProblem string `json:"expected_problem"`
}

type fixtureStockCase struct {
	Name                     string `json:"name"`
	Imported                 int64  `json:"imported"`
	Active                   int64  `json:"active"`
	ConsumedAfterObservation int64  `json:"consumed_after_observation"`
	Available                int64  `json:"available"`
	ExpectedProblem          string `json:"expected_problem"`
}

type fixtureAdmissionCase struct {
	Name            string `json:"name"`
	Mode            string `json:"mode"`
	Fulfilment      string `json:"fulfilment"`
	SameKeyReplay   bool   `json:"same_key_replay"`
	ExpectedState   string `json:"expected_state"`
	ExpectedProblem string `json:"expected_problem"`
}

type fixtureLifecycleCase struct {
	Name               string `json:"name"`
	Fact               string `json:"fact"`
	ExpectedState      string `json:"expected_state"`
	ExpectedRelease    bool   `json:"expected_release"`
	ExpectedProjection string `json:"expected_projection"`
	ExpectedProblem    string `json:"expected_problem,omitempty"`
}

type v2068FixtureFacts struct {
	TenantID, StoreID, OutletID, CustomerID, CartID, ListingID, QuoteID, SlotID, OrderID, LineID    string
	OrderState, PaymentMode, PaymentState, RefundState, FulfilmentMode, LineState                   string
	DisplayName, PackDisplay, ListingState, ServiceabilityDecisionID, ServiceabilityReason          string
	WindowDecisionID, WindowState, IdempotencyScope, IdempotencyKey, IdempotencyExecutionState      string
	RequestFingerprint, KeyDigest, SourceFactID, Producer, SourceAggregateID                        string
	ActorKind, ActorIDDigest, ReasonCode                                                            string
	Now, SourceObservedAt, PickingReleaseAt, FactOccurredAt, SlotStartsAt, SlotEndsAt, SlotCutoffAt time.Time
	FactVerifiedAt                                                                                  *time.Time
	MRPPaise                                                                                        *int64
	CartVersion, CatalogVersion, StockVersion, QuoteVersion, CustomerContextVersion                 uint64
	ServiceabilityVersion, SlotVersion, OrderVersion, LineRevision, SourceVersion                   uint64
	ExpectedOrderVersion                                                                            uint64
	SellingPricePaise, MinimumPaise, FreeThresholdPaise, ConfiguredFeePaise                         int64
	ImportedOnHand, ActiveCommitments, ConsumptionAfterObservation, AvailableToSell                 int64
	WindowCapacity, WindowBooked, QuantityWholePacks, FrozenTotalPaise, AmountDuePaise              int64
	CapturedPaise, AllocatedRefundPaise, RefundedPaise                                              int64
	ListingAddable, ProviderActive, SlotEligible, Serviceable, PickerTaskExists, WindowIsBooked     bool
}

type v2068ExpandedFixture[T any] struct {
	Facts                v2068FixtureFacts
	Override             T
	Name                 string
	Quantity             string
	SubtotalPaise        int64
	FeePaise             int64
	TotalPaise           int64
	ExpectedState        string
	ExpectedProblem      string
	ExpectedProjection   string
	ExpectedRelease      bool
	SameKeyReplay        bool
	ExpectedCartRevision uint64
	QuoteExpiresAt       time.Time
	QuoteStale           bool
	QuoteConsumed        bool
	StockOperation       string
	StockConflict        bool
	CapacityConflict     bool
	Rollback             bool
	LifecycleFact        string
	ReorderEnabled       bool
}

var v2068FixtureBase = v2068FixtureFacts{
	TenantID: "00000000-0000-4000-8000-000000000068", StoreID: "00000000-0000-4000-8000-000000000069", OutletID: "00000000-0000-4000-8000-000000000070", CustomerID: "00000000-0000-4000-8000-000000000071",
	CartID: "00000000-0000-4000-8000-000000000072", ListingID: "00000000-0000-4000-8000-000000000073", QuoteID: "00000000-0000-4000-8000-000000000075", SlotID: "00000000-0000-4000-8000-000000000076", OrderID: "00000000-0000-4000-8000-000000000077", LineID: "00000000-0000-4000-8000-000000000078",
	Now: time.Date(2026, 7, 19, 10, 0, 0, 0, time.UTC), SourceObservedAt: time.Date(2026, 7, 19, 9, 55, 0, 0, time.UTC), PickingReleaseAt: time.Date(2026, 7, 19, 10, 30, 0, 0, time.UTC),
	CartVersion: 3, CatalogVersion: 5, StockVersion: 7, QuoteVersion: 2, CustomerContextVersion: 4, ServiceabilityVersion: 6, SlotVersion: 8, OrderVersion: 4, LineRevision: 2, SourceVersion: 3, ExpectedOrderVersion: 4,
	OrderState: "scheduled", PaymentMode: "cod", PaymentState: "not_required", RefundState: "none", FulfilmentMode: "delivery", LineState: "pending",
	DisplayName: "Fixture Rice", PackDisplay: "1 kg pack", ListingState: "published", ServiceabilityDecisionID: "svc-v2-014-068", ServiceabilityReason: "serviceable", WindowDecisionID: "window-v2-071-068", WindowState: "open", IdempotencyScope: "orders.create.v1", IdempotencyKey: v2068SyntheticIdempotencyKey, IdempotencyExecutionState: "in_progress", RequestFingerprint: "sha256:393d62ce9dd265142771655db33ca26a98bc20d042eaf6aecefb53421008e80e", KeyDigest: "sha256:24023434685f439103275ad111726cee571a414baa498dcfe2fa0c3bd0725369",
	MRPPaise: fixtureInt64Pointer(3000), SlotStartsAt: time.Date(2026, 7, 19, 10, 15, 0, 0, time.UTC), SlotEndsAt: time.Date(2026, 7, 19, 11, 15, 0, 0, time.UTC), SlotCutoffAt: time.Date(2026, 7, 19, 10, 10, 0, 0, time.UTC),
	SourceFactID: "fact-v2-068-001", Producer: "v2-016", SourceAggregateID: "00000000-0000-4000-8000-000000000077", ActorKind: "workload", ActorIDDigest: "sha256:ec441ede5e6cc923d3107d13d921eb7f5aa436bdf8a428ea2d1e512a0688aa4a", ReasonCode: "fixture", FactOccurredAt: time.Date(2026, 7, 19, 10, 1, 0, 0, time.UTC), FactVerifiedAt: fixtureTimePointer(time.Date(2026, 7, 19, 10, 1, 1, 0, time.UTC)),
	SellingPricePaise: 2500, MinimumPaise: 5000, FreeThresholdPaise: 10000, ConfiguredFeePaise: 500, ImportedOnHand: 5, ActiveCommitments: 1, ConsumptionAfterObservation: 0, AvailableToSell: 4, WindowCapacity: 10, WindowBooked: 2, QuantityWholePacks: 2, FrozenTotalPaise: 5500, AmountDuePaise: 5500,
	ListingAddable: true, ProviderActive: true, SlotEligible: true, Serviceable: true, PickerTaskExists: true, WindowIsBooked: true,
}

func TestFixtureEvaluatorsRejectCorruptCartTotalsAndFees(t *testing.T) {
	t.Parallel()

	fixture := decodeStrictFixture[fixtureCartQuoteCase](t, "v2_068_cart_quote_cases.json")
	valid := fixtureCaseByName(t, fixture.Cases, "delivery_below_free_threshold")
	if err := evaluateV2068CartQuoteFixture(expandV2068Fixture(v2068FixtureBase, valid)); err != nil {
		t.Fatalf("valid cart/quote fixture rejected: %v", err)
	}

	for _, tt := range []struct {
		name   string
		mutate func(*fixtureCartQuoteCase)
	}{
		{"total", func(item *fixtureCartQuoteCase) { item.TotalPaise++ }},
		{"fee", func(item *fixtureCartQuoteCase) { item.FeePaise++ }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			corrupt := valid
			tt.mutate(&corrupt)
			if err := evaluateV2068CartQuoteFixture(expandV2068Fixture(v2068FixtureBase, corrupt)); err == nil {
				t.Fatalf("cart/quote evaluator accepted corrupt %s", tt.name)
			}
		})
	}
}

func TestFixtureEvaluatorRejectsCorruptStockAvailability(t *testing.T) {
	t.Parallel()

	fixture := decodeStrictFixture[fixtureStockCase](t, "v2_068_stock_cases.json")
	valid := fixtureCaseByName(t, fixture.Cases, "import_rebase")
	if err := evaluateV2068StockFixture(expandV2068Fixture(v2068FixtureBase, valid)); err != nil {
		t.Fatalf("valid stock fixture rejected: %v", err)
	}
	corrupt := valid
	corrupt.Available = 99
	if err := evaluateV2068StockFixture(expandV2068Fixture(v2068FixtureBase, corrupt)); err == nil {
		t.Fatal("stock evaluator accepted corrupt availability")
	}
}

func TestFixtureEvaluatorRejectsCorruptAdmissionOutcome(t *testing.T) {
	t.Parallel()

	fixture := decodeStrictFixture[fixtureAdmissionCase](t, "v2_068_admission_cases.json")
	valid := fixtureCaseByName(t, fixture.Cases, "razorpay")
	if err := evaluateV2068AdmissionFixture(expandV2068Fixture(v2068FixtureBase, valid)); err != nil {
		t.Fatalf("valid admission fixture rejected: %v", err)
	}

	for _, tt := range []struct {
		name   string
		mutate func(*fixtureAdmissionCase)
	}{
		{"state", func(item *fixtureAdmissionCase) { item.ExpectedState = "scheduled" }},
		{"problem", func(item *fixtureAdmissionCase) { item.ExpectedProblem = ProblemStockCommitmentConflict }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			corrupt := valid
			tt.mutate(&corrupt)
			if err := evaluateV2068AdmissionFixture(expandV2068Fixture(v2068FixtureBase, corrupt)); err == nil {
				t.Fatalf("admission evaluator accepted corrupt expected %s", tt.name)
			}
		})
	}
}

func TestFixtureEvaluatorRejectsCorruptLifecycleOutcome(t *testing.T) {
	t.Parallel()

	fixture := decodeStrictFixture[fixtureLifecycleCase](t, "v2_068_lifecycle_cases.json")
	valid := fixtureCaseByName(t, fixture.Cases, "cancel_release")
	if err := evaluateV2068LifecycleFixture(expandV2068Fixture(v2068FixtureBase, valid)); err != nil {
		t.Fatalf("valid lifecycle fixture rejected: %v", err)
	}

	for _, tt := range []struct {
		name   string
		mutate func(*fixtureLifecycleCase)
	}{
		{"state", func(item *fixtureLifecycleCase) { item.ExpectedState = "scheduled" }},
		{"release", func(item *fixtureLifecycleCase) { item.ExpectedRelease = false }},
		{"projection", func(item *fixtureLifecycleCase) { item.ExpectedProjection = "cart" }},
		{"problem", func(item *fixtureLifecycleCase) { item.ExpectedProblem = "state.invalid_transition" }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			corrupt := valid
			tt.mutate(&corrupt)
			if err := evaluateV2068LifecycleFixture(expandV2068Fixture(v2068FixtureBase, corrupt)); err == nil {
				t.Fatalf("lifecycle evaluator accepted corrupt expected %s", tt.name)
			}
		})
	}
}

func TestFixturesDecodeStrictlyAndCoverPlanCases(t *testing.T) {
	t.Parallel()

	seen := map[string]bool{}
	covered := map[string]bool{}

	cart := decodeStrictFixture[fixtureCartQuoteCase](t, "v2_068_cart_quote_cases.json")
	for _, item := range cart.Cases {
		validateFixtureCase(t, seen, item.Name, item.ExpectedProblem)
		if !v2068QuantityPattern.MatchString(item.Quantity) {
			t.Errorf("%s quantity %q is not canonical N.000", item.Name, item.Quantity)
		}
		if err := evaluateV2068CartQuoteFixture(expandV2068Fixture(v2068FixtureBase, item)); err != nil {
			t.Errorf("%s outcome is not executable: %v", item.Name, err)
		}
		covered[item.Name] = true
	}
	stock := decodeStrictFixture[fixtureStockCase](t, "v2_068_stock_cases.json")
	for _, item := range stock.Cases {
		validateFixtureCase(t, seen, item.Name, item.ExpectedProblem)
		if err := evaluateV2068StockFixture(expandV2068Fixture(v2068FixtureBase, item)); err != nil {
			t.Errorf("%s outcome is not executable: %v", item.Name, err)
		}
		covered[item.Name] = true
	}
	admission := decodeStrictFixture[fixtureAdmissionCase](t, "v2_068_admission_cases.json")
	for _, item := range admission.Cases {
		validateFixtureCase(t, seen, item.Name, item.ExpectedProblem)
		if err := evaluateV2068AdmissionFixture(expandV2068Fixture(v2068FixtureBase, item)); err != nil {
			t.Errorf("%s outcome is not executable: %v", item.Name, err)
		}
		covered[item.Name] = true
	}
	lifecycle := decodeStrictFixture[fixtureLifecycleCase](t, "v2_068_lifecycle_cases.json")
	for _, item := range lifecycle.Cases {
		validateFixtureCase(t, seen, item.Name, item.ExpectedProblem)
		if err := evaluateV2068LifecycleFixture(expandV2068Fixture(v2068FixtureBase, item)); err != nil {
			t.Errorf("%s outcome is not executable: %v", item.Name, err)
		}
		covered[item.Name] = true
	}

	for _, name := range []string{
		"same_key_replay", "cart_revision_conflict", "quote_stale", "quote_expired", "quote_consumed",
		"pickup_cod", "pickup_pay_at_pickup", "delivery_cod", "razorpay", "minimum_not_met",
		"delivery_below_free_threshold", "delivery_at_free_threshold", "pickup_fee_zero", "zero_stock",
		"stock_capped", "import_rebase", "import_rebase_overcommitted", "transaction_rollback",
		"cancel_release", "razorpay_expiry", "delivery_completion_consumption", "reorder_current_catalog",
		"stale_order_version_rejected", "invalid_transition_rejected", "cancellation_window_closed_rejected",
		"reorder_disabled_rejected",
	} {
		if !covered[name] {
			t.Errorf("fixtures do not cover %s", name)
		}
	}
}

func TestFixtureDecoderRejectsUnknownFields(t *testing.T) {
	t.Parallel()

	data := []byte(`{"schema_version":"1","unknown":true,"cases":[]}`)
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var fixture fixtureEnvelope[fixtureCartQuoteCase]
	if err := decoder.Decode(&fixture); err == nil {
		t.Fatal("strict fixture decoder accepted an unknown field")
	}
}

func TestFixtureBaseIsCompleteCanonicalAndPrivate(t *testing.T) {
	t.Parallel()

	for name, id := range map[string]string{
		"tenant": v2068FixtureBase.TenantID, "store": v2068FixtureBase.StoreID,
		"outlet": v2068FixtureBase.OutletID, "customer": v2068FixtureBase.CustomerID,
		"cart": v2068FixtureBase.CartID, "listing": v2068FixtureBase.ListingID,
		"quote": v2068FixtureBase.QuoteID, "slot": v2068FixtureBase.SlotID,
		"order": v2068FixtureBase.OrderID, "line": v2068FixtureBase.LineID,
		"source aggregate": v2068FixtureBase.SourceAggregateID,
	} {
		if !v2068UUIDPattern.MatchString(id) {
			t.Errorf("%s ID %q is not a canonical UUID", name, id)
		}
	}
	if v2068FixtureBase.IdempotencyKey != v2068SyntheticIdempotencyKey {
		t.Fatalf("fixture idempotency key = %q", v2068FixtureBase.IdempotencyKey)
	}
	if !v2068QuantityPattern.MatchString(fmt.Sprintf("%d.000", v2068FixtureBase.QuantityWholePacks)) {
		t.Fatal("fixture base quantity is not canonical N.000")
	}
	if v2068FixtureBase.MRPPaise == nil || v2068FixtureBase.FactVerifiedAt == nil ||
		v2068FixtureBase.Now.IsZero() || v2068FixtureBase.SourceObservedAt.IsZero() ||
		v2068FixtureBase.CartVersion == 0 || v2068FixtureBase.OrderVersion == 0 ||
		v2068FixtureBase.SellingPricePaise <= 0 || v2068FixtureBase.MinimumPaise <= 0 {
		t.Fatal("fixture base omits an authoritative fact")
	}

	for surface, facts := range map[string]map[string]any{
		"response": {"order_id": v2068FixtureBase.OrderID, "version": v2068FixtureBase.OrderVersion},
		"log":      {"reason_code": v2068FixtureBase.ReasonCode, "actor_id_digest": v2068FixtureBase.ActorIDDigest},
		"evidence": {"request_fingerprint": v2068FixtureBase.RequestFingerprint, "key_digest": v2068FixtureBase.KeyDigest},
	} {
		data, err := json.Marshal(facts)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(data, []byte(v2068SyntheticIdempotencyKey)) {
			t.Errorf("%s facts copy the synthetic raw idempotency key", surface)
		}
	}
}

func expandV2068Fixture[T any](base v2068FixtureFacts, override T) v2068ExpandedFixture[T] {
	expanded := v2068ExpandedFixture[T]{
		Facts:                base,
		Override:             override,
		ExpectedCartRevision: base.CartVersion,
		QuoteExpiresAt:       base.Now.Add(time.Nanosecond),
		ReorderEnabled:       true,
	}
	switch item := any(override).(type) {
	case fixtureCartQuoteCase:
		expanded.Name = item.Name
		expanded.Quantity = item.Quantity
		expanded.SubtotalPaise = item.SubtotalPaise
		expanded.FeePaise = item.FeePaise
		expanded.TotalPaise = item.TotalPaise
		expanded.ExpectedProblem = item.ExpectedProblem
		expanded.Facts.QuantityWholePacks = parseFixtureWholePacks(item.Quantity)
		expanded.Facts.FrozenTotalPaise = item.TotalPaise
		expanded.Facts.AmountDuePaise = item.TotalPaise
		switch item.Name {
		case "cart_revision_conflict":
			expanded.ExpectedCartRevision = base.CartVersion - 1
		case "cart_quantity_capped":
			expanded.Facts.AvailableToSell = expanded.Facts.QuantityWholePacks - 1
		case "pickup_fee_zero":
			expanded.Facts.FulfilmentMode = "pickup"
		case "quote_stale":
			expanded.QuoteStale = true
		case "quote_expired":
			expanded.QuoteExpiresAt = base.Now.Add(-time.Nanosecond)
		case "quote_consumed":
			expanded.QuoteConsumed = true
		}
	case fixtureStockCase:
		expanded.Name = item.Name
		expanded.ExpectedProblem = item.ExpectedProblem
		expanded.Facts.ImportedOnHand = item.Imported
		expanded.Facts.ActiveCommitments = item.Active
		expanded.Facts.ConsumptionAfterObservation = item.ConsumedAfterObservation
		expanded.Facts.AvailableToSell = item.Available
		switch item.Name {
		case "zero_stock":
			expanded.StockOperation = "checkout"
		case "stock_capped":
			expanded.StockOperation = "cart"
			expanded.Facts.QuantityWholePacks = item.Available + 1
		case "import_rebase", "import_rebase_overcommitted":
			expanded.StockOperation = "rebase"
		case "picker_unavailable_suppresses":
			expanded.StockOperation = "picker_unavailable"
			expanded.Facts.PickerTaskExists = false
		}
	case fixtureAdmissionCase:
		expanded.Name = item.Name
		expanded.Facts.PaymentMode = item.Mode
		expanded.Facts.FulfilmentMode = item.Fulfilment
		expanded.SameKeyReplay = item.SameKeyReplay
		expanded.ExpectedState = item.ExpectedState
		expanded.ExpectedProblem = item.ExpectedProblem
		switch item.Name {
		case "last_stock_loser":
			expanded.StockConflict = true
			expanded.Facts.AvailableToSell = 0
		case "last_capacity_loser":
			expanded.CapacityConflict = true
			expanded.Facts.WindowBooked = expanded.Facts.WindowCapacity
		case "transaction_rollback":
			expanded.Rollback = true
			expanded.StockConflict = true
		}
	case fixtureLifecycleCase:
		expanded.Name = item.Name
		expanded.LifecycleFact = item.Fact
		expanded.ExpectedState = item.ExpectedState
		expanded.ExpectedRelease = item.ExpectedRelease
		expanded.ExpectedProjection = item.ExpectedProjection
		expanded.ExpectedProblem = item.ExpectedProblem
		switch item.Name {
		case "cancel_release":
			expanded.Facts.OrderState = "scheduled"
			expanded.Facts.WindowIsBooked = true
		case "cancel_release_replay":
			expanded.Facts.OrderState = "cancelled"
			expanded.Facts.WindowIsBooked = false
		case "razorpay_expiry":
			expanded.Facts.OrderState = "awaiting_payment"
			expanded.Facts.PaymentMode = "razorpay"
		case "picked_consumes":
			expanded.Facts.OrderState = "scheduled"
		case "unavailable_releases", "all_unavailable_cancels":
			expanded.Facts.OrderState = "picking"
		case "delivery_completion_consumption":
			expanded.Facts.OrderState = "out_for_delivery"
		case "reorder_current_catalog":
			expanded.Facts.OrderState = "delivered"
		case "stale_order_version_rejected":
			expanded.Facts.OrderState = "scheduled"
			expanded.Facts.ExpectedOrderVersion = base.OrderVersion + 1
		case "invalid_transition_rejected":
			expanded.Facts.OrderState = "scheduled"
		case "cancellation_window_closed_rejected":
			expanded.Facts.OrderState = "picking"
		case "reorder_disabled_rejected":
			expanded.Facts.OrderState = "delivered"
			expanded.ReorderEnabled = false
		}
	}
	return expanded
}

func evaluateV2068CartQuoteFixture(fixture v2068ExpandedFixture[fixtureCartQuoteCase]) error {
	if fixture.Quantity == "" || fixture.Facts.QuantityWholePacks <= 0 {
		return fmt.Errorf("quantity %q is not positive whole packs", fixture.Quantity)
	}
	if fixture.SubtotalPaise < 0 || fixture.FeePaise < 0 || fixture.TotalPaise < 0 {
		return fmt.Errorf("paise values must be nonnegative")
	}
	if fixture.SubtotalPaise > math.MaxInt64-fixture.FeePaise {
		return fmt.Errorf("subtotal plus fee overflows paise")
	}
	if fixture.TotalPaise != fixture.SubtotalPaise+fixture.FeePaise {
		return fmt.Errorf("total %d does not equal subtotal %d plus fee %d", fixture.TotalPaise, fixture.SubtotalPaise, fixture.FeePaise)
	}

	derivedFee := fixture.Facts.ConfiguredFeePaise
	derivedProblem := ""
	switch {
	case fixture.ExpectedCartRevision != fixture.Facts.CartVersion:
		derivedFee = 0
		derivedProblem = ProblemCartRevisionConflict
	case fixture.Facts.QuantityWholePacks > fixture.Facts.AvailableToSell:
		derivedFee = 0
		derivedProblem = ProblemCartQuantityCapped
	case fixture.Facts.FulfilmentMode == "pickup":
		derivedFee = 0
	case fixture.SubtotalPaise >= fixture.Facts.FreeThresholdPaise:
		derivedFee = 0
	}
	if derivedProblem == "" {
		switch {
		case fixture.SubtotalPaise < fixture.Facts.MinimumPaise:
			derivedProblem = ProblemMinimumNotMet
		case fixture.QuoteStale:
			derivedProblem = ProblemQuoteStale
		case !fixture.QuoteExpiresAt.After(fixture.Facts.Now):
			derivedProblem = ProblemQuoteExpired
		case fixture.QuoteConsumed:
			derivedProblem = ProblemQuoteConsumed
		}
	}
	if fixture.FeePaise != derivedFee {
		return fmt.Errorf("fee %d, want %d", fixture.FeePaise, derivedFee)
	}
	if fixture.ExpectedProblem != derivedProblem {
		return fmt.Errorf("problem %q, want %q", fixture.ExpectedProblem, derivedProblem)
	}
	return nil
}

func evaluateV2068StockFixture(fixture v2068ExpandedFixture[fixtureStockCase]) error {
	for name, value := range map[string]int64{
		"imported":                   fixture.Facts.ImportedOnHand,
		"active":                     fixture.Facts.ActiveCommitments,
		"consumed_after_observation": fixture.Facts.ConsumptionAfterObservation,
		"available":                  fixture.Facts.AvailableToSell,
	} {
		if value < 0 {
			return fmt.Errorf("%s must be nonnegative", name)
		}
	}
	if fixture.Facts.ActiveCommitments > math.MaxInt64-fixture.Facts.ConsumptionAfterObservation {
		return fmt.Errorf("active plus consumed stock overflows")
	}
	committedAndConsumed := fixture.Facts.ActiveCommitments + fixture.Facts.ConsumptionAfterObservation
	rawAvailable := fixture.Facts.ImportedOnHand - committedAndConsumed
	derivedAvailable := rawAvailable
	if derivedAvailable < 0 || fixture.StockOperation == "picker_unavailable" {
		derivedAvailable = 0
	}
	if fixture.Facts.AvailableToSell != derivedAvailable {
		return fmt.Errorf("available %d, want %d", fixture.Facts.AvailableToSell, derivedAvailable)
	}

	derivedProblem := ""
	switch fixture.StockOperation {
	case "checkout":
		if fixture.Facts.QuantityWholePacks > derivedAvailable {
			derivedProblem = ProblemStockChanged
		}
	case "cart":
		if fixture.Facts.QuantityWholePacks > derivedAvailable {
			derivedProblem = ProblemCartQuantityCapped
		}
	case "rebase":
		if rawAvailable < 0 {
			derivedProblem = ProblemStockRebaseOvercommitted
		}
	case "picker_unavailable":
		if fixture.Facts.PickerTaskExists {
			return fmt.Errorf("picker-unavailable expansion did not suppress the picker task")
		}
	default:
		return fmt.Errorf("unknown stock operation %q", fixture.StockOperation)
	}
	if fixture.ExpectedProblem != derivedProblem {
		return fmt.Errorf("problem %q, want %q", fixture.ExpectedProblem, derivedProblem)
	}
	return nil
}

func evaluateV2068AdmissionFixture(fixture v2068ExpandedFixture[fixtureAdmissionCase]) error {
	derivedState := ""
	derivedProblem := ""
	switch {
	case fixture.Rollback && fixture.StockConflict:
		derivedProblem = ProblemStockCommitmentConflict
	case fixture.StockConflict || fixture.Facts.AvailableToSell < fixture.Facts.QuantityWholePacks:
		derivedProblem = ProblemStockCommitmentConflict
	case fixture.CapacityConflict || fixture.Facts.WindowBooked >= fixture.Facts.WindowCapacity:
		derivedProblem = ProblemWindowFull
	case fixture.Facts.PaymentMode == "cod" && fixture.Facts.FulfilmentMode == "pickup":
		derivedProblem = ProblemPaymentModeUnavailable
	case fixture.Facts.PaymentMode == "razorpay":
		derivedState = "awaiting_payment"
	case fixture.Facts.PaymentMode == "cod" && fixture.Facts.FulfilmentMode == "delivery":
		derivedState = "scheduled"
	case fixture.Facts.PaymentMode == "pay_at_pickup" && fixture.Facts.FulfilmentMode == "pickup":
		derivedState = "scheduled"
	default:
		derivedProblem = ProblemPaymentModeUnavailable
	}
	if fixture.SameKeyReplay && derivedProblem == "" {
		// Replay preserves the originally derived state and creates no second outcome.
		derivedState = "scheduled"
	}
	if fixture.ExpectedState != derivedState || fixture.ExpectedProblem != derivedProblem {
		return fmt.Errorf("outcome state=%q problem=%q, want state=%q problem=%q", fixture.ExpectedState, fixture.ExpectedProblem, derivedState, derivedProblem)
	}
	return nil
}

func evaluateV2068LifecycleFixture(fixture v2068ExpandedFixture[fixtureLifecycleCase]) error {
	state := fixture.Facts.OrderState
	release := false
	projection := "order"
	problem := ""
	switch fixture.LifecycleFact {
	case "customer_cancel":
		if state == "cancelled" {
			state = "cancelled"
		} else if state == "scheduled" {
			state = "cancelled"
			release = fixture.Facts.WindowIsBooked
		} else {
			problem = "state.invalid_transition"
		}
	case "payment_expired":
		if state == "awaiting_payment" && fixture.Facts.PaymentMode == "razorpay" {
			state = "payment_expired"
			release = true
		} else {
			problem = "state.invalid_transition"
		}
	case "line_picked":
		if state == "scheduled" || state == "picking" {
			state = "picking"
		} else {
			problem = "state.invalid_transition"
		}
	case "line_unavailable":
		if state == "picking" {
			state = "picking"
			release = true
		} else {
			problem = "state.invalid_transition"
		}
	case "all_lines_unavailable":
		if state == "picking" {
			state = "unable_to_fulfil"
			release = true
		} else {
			problem = "state.invalid_transition"
		}
	case "delivered":
		if state == "out_for_delivery" {
			state = "delivered"
		} else {
			problem = "state.invalid_transition"
		}
	case "reorder":
		state = ""
		projection = "cart"
		if !fixture.ReorderEnabled {
			problem = "order.action_disabled"
		}
	case "payment_capture":
		if fixture.Facts.ExpectedOrderVersion != fixture.Facts.OrderVersion {
			problem = "object.version_conflict"
		}
	case "customer_cancel_after_first_pick":
		problem = "order.cancellation_window_closed"
	default:
		return fmt.Errorf("unknown lifecycle fact %q", fixture.LifecycleFact)
	}
	if fixture.ExpectedState != state || fixture.ExpectedRelease != release ||
		fixture.ExpectedProjection != projection || fixture.ExpectedProblem != problem {
		return fmt.Errorf(
			"outcome state=%q release=%t projection=%q problem=%q, want state=%q release=%t projection=%q problem=%q",
			fixture.ExpectedState, fixture.ExpectedRelease, fixture.ExpectedProjection, fixture.ExpectedProblem,
			state, release, projection, problem,
		)
	}
	return nil
}

func parseFixtureWholePacks(quantity string) int64 {
	if !v2068QuantityPattern.MatchString(quantity) {
		return 0
	}
	value, err := strconv.ParseInt(strings.TrimSuffix(quantity, ".000"), 10, 64)
	if err != nil {
		return 0
	}
	return value
}

func decodeStrictFixture[T any](t *testing.T, name string) fixtureEnvelope[T] {
	t.Helper()
	path := filepath.Join("testdata", name)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	validateFixtureJSONPrivacy(t, name, data)

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var fixture fixtureEnvelope[T]
	if err := decoder.Decode(&fixture); err != nil {
		t.Fatalf("decode %s: %v", name, err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		t.Fatalf("%s contains trailing JSON", name)
	}
	if fixture.SchemaVersion != "1" || len(fixture.Cases) == 0 {
		t.Fatalf("%s has invalid envelope", name)
	}
	return fixture
}

func validateFixtureCase(t *testing.T, seen map[string]bool, name, problem string) {
	t.Helper()
	if name == "" || seen[name] {
		t.Fatalf("fixture case name is empty or duplicated: %q", name)
	}
	seen[name] = true
	allowed := map[string]bool{"": true}
	for _, code := range []string{
		"cart.revision_conflict", "cart.listing_not_addable", "cart.quantity_capped", "cart.reconcile_required",
		"checkout.quote_stale", "checkout.quote_expired", "checkout.quote_consumed", "checkout.minimum_not_met",
		"checkout.unserviceable", "checkout.payment_mode_unavailable", "checkout.stock_changed",
		"fulfilment_window.full", "fulfilment_window.cutoff_passed", "stock.commitment_conflict",
		"stock.rebase_overcommitted", "object.version_conflict", "state.invalid_transition",
		"order.cancellation_window_closed", "order.action_disabled",
	} {
		allowed[code] = true
	}
	if !allowed[problem] {
		t.Fatalf("fixture %s uses unknown expected problem %q", name, problem)
	}
}

func validateFixtureJSONPrivacy(t *testing.T, name string, data []byte) {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		t.Fatalf("decode raw %s: %v", name, err)
	}
	walkFixtureJSON(t, name, "", value)
	if bytes.Contains(data, []byte(v2068SyntheticIdempotencyKey)) {
		t.Fatalf("%s copies the synthetic idempotency key into a case", name)
	}
}

func walkFixtureJSON(t *testing.T, file, key string, value any) {
	t.Helper()
	lowerKey := strings.ToLower(key)
	for _, forbidden := range []string{"phone", "address", "coordinate", "latitude", "longitude", "provider_payload"} {
		if strings.Contains(lowerKey, forbidden) {
			t.Fatalf("%s contains forbidden fixture field %q", file, key)
		}
	}
	if strings.HasSuffix(lowerKey, "_paise") {
		number, ok := value.(json.Number)
		if !ok {
			t.Fatalf("%s field %s is not an integer paise number", file, key)
		}
		if _, err := strconv.ParseInt(number.String(), 10, 64); err != nil {
			t.Fatalf("%s field %s is not integer paise: %v", file, key, err)
		}
	}
	switch typed := value.(type) {
	case map[string]any:
		for childKey, child := range typed {
			walkFixtureJSON(t, file, childKey, child)
		}
	case []any:
		for _, child := range typed {
			walkFixtureJSON(t, file, key, child)
		}
	case string:
		if strings.Contains(typed, v2068SyntheticIdempotencyKey) {
			t.Fatalf("%s leaks synthetic idempotency key", file)
		}
	}
}

func fixtureInt64Pointer(value int64) *int64 {
	return &value
}

func fixtureTimePointer(value time.Time) *time.Time {
	return &value
}

func fixtureCaseByName[T any](t *testing.T, cases []T, name string) T {
	t.Helper()
	for _, item := range cases {
		field := reflect.ValueOf(item).FieldByName("Name")
		if field.IsValid() && field.Kind() == reflect.String && field.String() == name {
			return item
		}
	}
	t.Fatalf("fixture case %q not found", name)
	var zero T
	return zero
}

func TestFixtureStructsRemainStrict(t *testing.T) {
	t.Parallel()

	for _, typ := range []reflect.Type{
		reflect.TypeOf(fixtureCartQuoteCase{}), reflect.TypeOf(fixtureStockCase{}),
		reflect.TypeOf(fixtureAdmissionCase{}), reflect.TypeOf(fixtureLifecycleCase{}),
	} {
		seen := map[string]bool{}
		for i := 0; i < typ.NumField(); i++ {
			name := strings.Split(typ.Field(i).Tag.Get("json"), ",")[0]
			if name == "" || seen[name] {
				t.Fatalf("%s has empty or duplicate JSON field %q", typ.Name(), name)
			}
			seen[name] = true
		}
	}
}
