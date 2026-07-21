package orderroot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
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

var v2068FixtureBase = struct {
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
}{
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
		covered[item.Name] = true
	}
	stock := decodeStrictFixture[fixtureStockCase](t, "v2_068_stock_cases.json")
	for _, item := range stock.Cases {
		validateFixtureCase(t, seen, item.Name, item.ExpectedProblem)
		covered[item.Name] = true
	}
	admission := decodeStrictFixture[fixtureAdmissionCase](t, "v2_068_admission_cases.json")
	for _, item := range admission.Cases {
		validateFixtureCase(t, seen, item.Name, item.ExpectedProblem)
		covered[item.Name] = true
	}
	lifecycle := decodeStrictFixture[fixtureLifecycleCase](t, "v2_068_lifecycle_cases.json")
	for _, item := range lifecycle.Cases {
		validateFixtureCase(t, seen, item.Name, item.ExpectedProblem)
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
