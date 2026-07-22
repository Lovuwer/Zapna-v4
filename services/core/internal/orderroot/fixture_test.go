package orderroot

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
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
	"unicode/utf8"

	"github.com/zapna/core/internal/orderlifecycle"
)

const v2068SyntheticIdempotencyKey = "test-only-v2-068-idem-001"

var (
	v2068UUIDPattern                 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	v2068QuantityPattern             = regexp.MustCompile(`^(0|[1-9][0-9]*)\.000$`)
	v2068CanonicalFingerprintPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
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
	TenantID, StoreID, OutletID, CustomerID, CartID, ListingID, QuoteID, SlotID, OrderID, LineID, OtherLineID string
	OrderState, PaymentMode, PaymentState, RefundState, FulfilmentMode, LineState                             string
	DisplayName, PackDisplay, ListingState, ServiceabilityDecisionID, ServiceabilityReason                    string
	WindowDecisionID, WindowState, IdempotencyScope, IdempotencyKey, IdempotencyExecutionState                string
	RequestFingerprint, KeyDigest, SourceFactID, Producer, SourceAggregateID                                  string
	ActorKind, ActorIDDigest, ReasonCode                                                                      string
	Now, SourceObservedAt, PickingReleaseAt, FactOccurredAt, SlotStartsAt, SlotEndsAt, SlotCutoffAt           time.Time
	FactVerifiedAt                                                                                            *time.Time
	MRPPaise                                                                                                  *int64
	CartVersion, CatalogVersion, StockVersion, QuoteVersion, CustomerContextVersion                           uint64
	ServiceabilityVersion, SlotVersion, OrderVersion, LineRevision, SourceVersion                             uint64
	ExpectedOrderVersion                                                                                      uint64
	SellingPricePaise, MinimumPaise, FreeThresholdPaise, ConfiguredFeePaise                                   int64
	ImportedOnHand, ActiveCommitments, ConsumptionAfterObservation, AvailableToSell                           int64
	WindowCapacity, WindowBooked, QuantityWholePacks, FrozenTotalPaise, AmountDuePaise                        int64
	CapturedPaise, AllocatedRefundPaise, RefundedPaise                                                        int64
	ListingAddable, ProviderActive, SlotEligible, Serviceable, PickerTaskExists, WindowIsBooked               bool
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

type v2068LifecycleDeciders struct {
	DecideCancellation func(orderlifecycle.OrderFacts, orderlifecycle.CancellationCommand) orderlifecycle.Decision
	DecidePayment      func(orderlifecycle.OrderFacts, orderlifecycle.PaymentCommand) orderlifecycle.Decision
	DecidePicking      func(orderlifecycle.OrderFacts, orderlifecycle.PickingCommand) orderlifecycle.Decision
	DecideFulfilment   func(orderlifecycle.OrderFacts, orderlifecycle.FulfilmentCommand) orderlifecycle.Decision
	EvaluateReorder    func(orderlifecycle.OrderFacts, orderlifecycle.Guards) orderlifecycle.ReorderDecision
}

type v2068LifecycleOutcome struct {
	state      string
	release    bool
	projection string
	problem    string
}

type v2068FixtureReplayKey struct {
	TenantID            string
	Scope               string
	IdempotencyIdentity string
}

type v2068FixtureReplayResult[T any] struct {
	Value           T
	Replayed        bool
	RecordedEffects int
	NewEffects      int
}

type v2068FixtureReplaySeam[T any] interface {
	Execute(
		key v2068FixtureReplayKey,
		fingerprint string,
		apply func() (value T, recordedEffects, newEffects int, err error),
	) (v2068FixtureReplayResult[T], error)
}

type v2068FixtureAppliedFactKey struct {
	TenantID     string
	Producer     string
	SourceFactID string
}

type v2068FixtureAppliedFactCoordinates struct {
	OrderID              string
	FactType             string
	SourceAggregateID    string
	SourceVersion        uint64
	ExpectedOrderVersion uint64
	Fingerprint          string
}

type v2068FixtureAppliedFactResult[T any] struct {
	Value           T
	Replayed        bool
	RecordedEffects int
	NewEffects      int
}

type v2068FixtureAppliedFactSeam[T any] interface {
	Execute(
		key v2068FixtureAppliedFactKey,
		coordinates v2068FixtureAppliedFactCoordinates,
		apply func() (value T, newEffects int, err error),
	) (v2068FixtureAppliedFactResult[T], error)
}

type v2068FixtureLayeredReplayResult struct {
	Value           v2068LifecycleOutcome
	RequestReplayed bool
	FactReplayed    bool
	RecordedEffects int
	NewEffects      int
}

type v2068FixtureCancellationReplayLayers struct {
	RequestAInitial v2068FixtureLayeredReplayResult
	RequestAReplay  v2068FixtureLayeredReplayResult
	RequestBInitial v2068FixtureLayeredReplayResult
	RequestBReplay  v2068FixtureLayeredReplayResult
}

type v2068FixtureAppliedFactRecord[T any] struct {
	coordinates     v2068FixtureAppliedFactCoordinates
	value           T
	recordedEffects int
}

type v2068InMemoryFixtureAppliedFactSeam[T any] struct {
	records map[v2068FixtureAppliedFactKey]v2068FixtureAppliedFactRecord[T]
}

func newV2068FixtureAppliedFactSeam[T any]() v2068FixtureAppliedFactSeam[T] {
	return &v2068InMemoryFixtureAppliedFactSeam[T]{
		records: make(map[v2068FixtureAppliedFactKey]v2068FixtureAppliedFactRecord[T]),
	}
}

func (seam *v2068InMemoryFixtureAppliedFactSeam[T]) Execute(
	key v2068FixtureAppliedFactKey,
	coordinates v2068FixtureAppliedFactCoordinates,
	apply func() (value T, newEffects int, err error),
) (v2068FixtureAppliedFactResult[T], error) {
	if strings.TrimSpace(key.TenantID) == "" || strings.TrimSpace(key.Producer) == "" || strings.TrimSpace(key.SourceFactID) == "" {
		return v2068FixtureAppliedFactResult[T]{}, fmt.Errorf("applied-fact key must be complete")
	}
	if strings.TrimSpace(coordinates.OrderID) == "" ||
		strings.TrimSpace(coordinates.FactType) == "" ||
		strings.TrimSpace(coordinates.SourceAggregateID) == "" ||
		coordinates.SourceVersion == 0 ||
		coordinates.ExpectedOrderVersion == 0 {
		return v2068FixtureAppliedFactResult[T]{}, fmt.Errorf("applied-fact coordinates must be complete with positive versions")
	}
	if !v2068CanonicalFingerprintPattern.MatchString(coordinates.Fingerprint) {
		return v2068FixtureAppliedFactResult[T]{}, fmt.Errorf("applied-fact fingerprint must be canonical lowercase hex")
	}
	if stored, ok := seam.records[key]; ok {
		if !reflect.DeepEqual(stored.coordinates, coordinates) {
			return v2068FixtureAppliedFactResult[T]{}, fmt.Errorf("applied-fact coordinate conflict")
		}
		return v2068FixtureAppliedFactResult[T]{
			Value:           stored.value,
			Replayed:        true,
			RecordedEffects: stored.recordedEffects,
		}, nil
	}
	if apply == nil {
		return v2068FixtureAppliedFactResult[T]{}, fmt.Errorf("applied-fact callback is required")
	}
	value, newEffects, err := apply()
	if err != nil {
		return v2068FixtureAppliedFactResult[T]{}, err
	}
	if newEffects < 0 {
		return v2068FixtureAppliedFactResult[T]{}, fmt.Errorf("new effect count cannot be negative")
	}
	seam.records[key] = v2068FixtureAppliedFactRecord[T]{
		coordinates:     coordinates,
		value:           value,
		recordedEffects: newEffects,
	}
	return v2068FixtureAppliedFactResult[T]{
		Value:           value,
		RecordedEffects: newEffects,
		NewEffects:      newEffects,
	}, nil
}

func v2068CanonicalFactFingerprint(meta orderlifecycle.FactMetadata, factType string) (string, error) {
	if err := meta.Validate(); err != nil {
		return "", fmt.Errorf("validate fact metadata for fingerprint: %w", err)
	}
	if strings.TrimSpace(factType) == "" {
		return "", fmt.Errorf("fact type is required for fingerprint")
	}
	verifiedAt := "<nil>"
	if meta.VerifiedAt != nil {
		if meta.VerifiedAt.IsZero() {
			return "", fmt.Errorf("verified-at timestamp cannot be zero")
		}
		verifiedAt = meta.VerifiedAt.UTC().Format(time.RFC3339Nano)
	}
	values := []string{
		meta.FactID,
		meta.Producer,
		factType,
		meta.SourceAggregateID,
		strconv.FormatUint(meta.SourceVersion, 10),
		strconv.FormatUint(meta.ExpectedOrderVersion, 10),
		meta.OccurredAt.UTC().Format(time.RFC3339Nano),
		verifiedAt,
		meta.ActorKind,
		meta.ActorIDDigest,
		meta.ReasonCode,
	}
	digest := sha256.New()
	var length [4]byte
	for index, value := range values {
		if !utf8.ValidString(value) {
			return "", fmt.Errorf("fact fingerprint value %d is not valid UTF-8", index)
		}
		if uint64(len(value)) > uint64(^uint32(0)) {
			return "", fmt.Errorf("fact fingerprint value %d exceeds uint32 length", index)
		}
		binary.BigEndian.PutUint32(length[:], uint32(len(value)))
		_, _ = digest.Write(length[:])
		_, _ = digest.Write([]byte(value))
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

type v2068FixtureReplayRecord[T any] struct {
	fingerprint     string
	value           T
	recordedEffects int
}

type v2068FixtureRequestReplayIdentity struct {
	TenantID            string
	Scope               string
	IdempotencyIdentity string
}

type v2068InMemoryFixtureReplaySeam[T any] struct {
	records map[v2068FixtureRequestReplayIdentity]v2068FixtureReplayRecord[T]
}

func newV2068FixtureReplaySeam[T any]() v2068FixtureReplaySeam[T] {
	return &v2068InMemoryFixtureReplaySeam[T]{
		records: make(map[v2068FixtureRequestReplayIdentity]v2068FixtureReplayRecord[T]),
	}
}

func (seam *v2068InMemoryFixtureReplaySeam[T]) Execute(
	key v2068FixtureReplayKey,
	fingerprint string,
	apply func() (value T, recordedEffects, newEffects int, err error),
) (v2068FixtureReplayResult[T], error) {
	if key.TenantID == "" || key.Scope == "" || key.IdempotencyIdentity == "" || fingerprint == "" {
		return v2068FixtureReplayResult[T]{}, fmt.Errorf("replay key and fingerprint must be complete")
	}
	identity := v2068FixtureRequestReplayIdentity{
		TenantID:            key.TenantID,
		Scope:               key.Scope,
		IdempotencyIdentity: key.IdempotencyIdentity,
	}
	if stored, ok := seam.records[identity]; ok {
		if stored.fingerprint != fingerprint {
			return v2068FixtureReplayResult[T]{}, fmt.Errorf("replay fingerprint collision")
		}
		return v2068FixtureReplayResult[T]{
			Value:           stored.value,
			Replayed:        true,
			RecordedEffects: stored.recordedEffects,
		}, nil
	}
	if apply == nil {
		return v2068FixtureReplayResult[T]{}, fmt.Errorf("replay apply callback is required")
	}
	value, recordedEffects, newEffects, err := apply()
	if err != nil {
		return v2068FixtureReplayResult[T]{}, err
	}
	if recordedEffects < 0 || newEffects < 0 {
		return v2068FixtureReplayResult[T]{}, fmt.Errorf("recorded and new effect counts cannot be negative")
	}
	seam.records[identity] = v2068FixtureReplayRecord[T]{
		fingerprint:     fingerprint,
		value:           value,
		recordedEffects: recordedEffects,
	}
	return v2068FixtureReplayResult[T]{
		Value:           value,
		RecordedEffects: recordedEffects,
		NewEffects:      newEffects,
	}, nil
}

var v2068FixtureBase = v2068FixtureFacts{
	TenantID: "00000000-0000-4000-8000-000000000068", StoreID: "00000000-0000-4000-8000-000000000069", OutletID: "00000000-0000-4000-8000-000000000070", CustomerID: "00000000-0000-4000-8000-000000000071",
	CartID: "00000000-0000-4000-8000-000000000072", ListingID: "00000000-0000-4000-8000-000000000073", QuoteID: "00000000-0000-4000-8000-000000000075", SlotID: "00000000-0000-4000-8000-000000000076", OrderID: "00000000-0000-4000-8000-000000000077", LineID: "00000000-0000-4000-8000-000000000078", OtherLineID: "00000000-0000-4000-8000-000000000079",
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
		{"subtotal", func(item *fixtureCartQuoteCase) {
			item.SubtotalPaise = 6000
			item.TotalPaise = 6500
		}},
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

func TestFixtureAdmissionEvaluatorDelegatesEligibleCasesToV2003(t *testing.T) {
	t.Parallel()

	fixture := decodeStrictFixture[fixtureAdmissionCase](t, "v2_068_admission_cases.json")
	totalCalls := 0
	for _, item := range fixture.Cases {
		t.Run(item.Name, func(t *testing.T) {
			caseCalls := 0
			err := evaluateV2068AdmissionFixtureWith(
				expandV2068Fixture(v2068FixtureBase, item),
				func(facts orderlifecycle.AdmissionFacts) orderlifecycle.Decision {
					caseCalls++
					totalCalls++
					if string(facts.PaymentMode) != item.Mode {
						t.Fatalf("DecideAdmission payment mode = %q, want %q", facts.PaymentMode, item.Mode)
					}
					return orderlifecycle.DecideAdmission(facts)
				},
			)
			if err != nil {
				t.Fatalf("execute admission fixture: %v", err)
			}
			wantCalls := 1
			if item.ExpectedProblem != "" {
				wantCalls = 0
			}
			if caseCalls != wantCalls {
				t.Fatalf("DecideAdmission calls = %d, want %d", caseCalls, wantCalls)
			}
		})
	}
	if totalCalls != 4 {
		t.Fatalf("DecideAdmission total calls = %d, want 4 successful fixtures including one call for same-key replay", totalCalls)
	}
}

func TestFixtureAdmissionEvaluatorRejectsTamperedV2003Decision(t *testing.T) {
	t.Parallel()

	fixture := decodeStrictFixture[fixtureAdmissionCase](t, "v2_068_admission_cases.json")
	valid := expandV2068Fixture(v2068FixtureBase, fixtureCaseByName(t, fixture.Cases, "delivery_cod"))
	for _, test := range []struct {
		name   string
		mutate func(*orderlifecycle.Decision)
	}{
		{
			name: "timeline reason with unchanged final state",
			mutate: func(decision *orderlifecycle.Decision) {
				decision.Timeline = append([]orderlifecycle.StateTransition(nil), decision.Timeline...)
				decision.Timeline[0].Reason = "tampered_admission_reason"
			},
		},
		{
			name: "accepted final state",
			mutate: func(decision *orderlifecycle.Decision) {
				decision.Timeline = append([]orderlifecycle.StateTransition(nil), decision.Timeline...)
				decision.NextState = orderlifecycle.StatePacked
				decision.Timeline[len(decision.Timeline)-1].Next = orderlifecycle.StatePacked
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := evaluateV2068AdmissionFixtureWith(valid, func(facts orderlifecycle.AdmissionFacts) orderlifecycle.Decision {
				decision := orderlifecycle.DecideAdmission(facts)
				test.mutate(&decision)
				return decision
			}); err == nil {
				t.Fatalf("admission evaluator accepted tampered V2-003 %s", test.name)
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

func TestFixtureLifecycleEvaluatorDelegatesEveryCaseToV2003(t *testing.T) {
	t.Parallel()

	var calls struct {
		cancellation int
		payment      int
		picking      int
		fulfilment   int
		reorder      int
	}
	deciders := v2068LifecycleDeciders{
		DecideCancellation: func(order orderlifecycle.OrderFacts, command orderlifecycle.CancellationCommand) orderlifecycle.Decision {
			calls.cancellation++
			return orderlifecycle.DecideCancellation(order, command)
		},
		DecidePayment: func(order orderlifecycle.OrderFacts, command orderlifecycle.PaymentCommand) orderlifecycle.Decision {
			calls.payment++
			return orderlifecycle.DecidePayment(order, command)
		},
		DecidePicking: func(order orderlifecycle.OrderFacts, command orderlifecycle.PickingCommand) orderlifecycle.Decision {
			calls.picking++
			return orderlifecycle.DecidePicking(order, command)
		},
		DecideFulfilment: func(order orderlifecycle.OrderFacts, command orderlifecycle.FulfilmentCommand) orderlifecycle.Decision {
			calls.fulfilment++
			return orderlifecycle.DecideFulfilment(order, command)
		},
		EvaluateReorder: func(order orderlifecycle.OrderFacts, guards orderlifecycle.Guards) orderlifecycle.ReorderDecision {
			calls.reorder++
			return orderlifecycle.EvaluateReorder(order, guards)
		},
	}

	fixture := decodeStrictFixture[fixtureLifecycleCase](t, "v2_068_lifecycle_cases.json")
	if len(fixture.Cases) != 12 {
		t.Fatalf("lifecycle fixture has %d cases, want 12", len(fixture.Cases))
	}
	for _, item := range fixture.Cases {
		if err := evaluateV2068LifecycleFixtureWith(expandV2068Fixture(v2068FixtureBase, item), deciders); err != nil {
			t.Errorf("%s did not execute through V2-003: %v", item.Name, err)
		}
	}
	for name, count := range map[string]struct {
		got  int
		want int
	}{
		"DecideCancellation": {calls.cancellation, 3},
		"DecidePayment":      {calls.payment, 2},
		"DecidePicking":      {calls.picking, 4},
		"DecideFulfilment":   {calls.fulfilment, 3},
		"EvaluateReorder":    {calls.reorder, 2},
	} {
		if count.got != count.want {
			t.Errorf("%s calls = %d, want %d", name, count.got, count.want)
		}
	}
}

func TestFixtureLifecycleEvaluatorRejectsInvalidProducersThroughV2003(t *testing.T) {
	t.Parallel()

	deciders := v2068LifecycleDeciders{
		DecideCancellation: orderlifecycle.DecideCancellation,
		DecidePayment:      orderlifecycle.DecidePayment,
		DecidePicking:      orderlifecycle.DecidePicking,
		DecideFulfilment:   orderlifecycle.DecideFulfilment,
		EvaluateReorder:    orderlifecycle.EvaluateReorder,
	}
	fixture := decodeStrictFixture[fixtureLifecycleCase](t, "v2_068_lifecycle_cases.json")
	for _, tt := range []struct {
		name            string
		caseName        string
		invalidProducer string
	}{
		{"payment expiry", "razorpay_expiry", "v2-012"},
		{"picking", "picked_consumes", "v2-028"},
		{"delivery", "delivery_completion_consumption", "v2-016"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			item := fixtureCaseByName(t, fixture.Cases, tt.caseName)
			expanded := expandV2068Fixture(v2068FixtureBase, item)
			expanded.Facts.Producer = tt.invalidProducer
			if err := evaluateV2068LifecycleFixtureWith(expanded, deciders); err == nil {
				t.Fatalf("lifecycle evaluator accepted invalid producer %q", tt.invalidProducer)
			}
		})
	}
}

func TestFixtureReplaySeamReturnsStoredValueAndRejectsFingerprintChange(t *testing.T) {
	t.Parallel()

	seam := newV2068FixtureReplaySeam[v2068LifecycleOutcome]()
	key := v2068FixtureReplayKey{
		TenantID:            v2068FixtureBase.TenantID,
		Scope:               "orders.cancel.v1",
		IdempotencyIdentity: v2068FixtureBase.KeyDigest,
	}
	want := v2068LifecycleOutcome{state: "cancelled", release: true, projection: "order"}
	calls := 0
	derivedFactID := ""
	apply := func() (v2068LifecycleOutcome, int, int, error) {
		calls++
		derivedFactID = v2068FixtureBase.SourceFactID
		return want, 3, 3, nil
	}
	first, err := seam.Execute(key, v2068FixtureBase.RequestFingerprint, apply)
	if err != nil {
		t.Fatal(err)
	}
	if first.Value != want || first.Replayed || first.RecordedEffects != 3 || first.NewEffects != 3 {
		t.Fatalf("first execution = %#v, want value %#v replayed=false recorded_effects=3 new_effects=3", first, want)
	}
	replay, err := seam.Execute(key, v2068FixtureBase.RequestFingerprint, func() (v2068LifecycleOutcome, int, int, error) {
		calls++
		derivedFactID = v2068FixtureBase.SourceFactID + ":would-be-changed"
		return v2068LifecycleOutcome{}, 0, 0, fmt.Errorf("completed request replay must not derive a fact")
	})
	if err != nil {
		t.Fatal(err)
	}
	if replay.Value != want || !replay.Replayed || replay.RecordedEffects != 3 || replay.NewEffects != 0 || calls != 1 || derivedFactID != v2068FixtureBase.SourceFactID {
		t.Fatalf("replay = %#v calls=%d derived_fact=%q, want stored value before fact derivation, replayed=true, zero effects, one callback", replay, calls, derivedFactID)
	}
	if _, err := seam.Execute(key, "sha256:changed-fingerprint", apply); err == nil {
		t.Fatal("replay seam accepted the same identity with a changed fingerprint")
	}
	if calls != 1 {
		t.Fatalf("fingerprint conflict invoked callback; calls=%d, want 1", calls)
	}
}

func TestFixtureReplaySeamReturnsRecordedCardinalityDespiteCurrentAttemptDrift(t *testing.T) {
	t.Parallel()

	seam := newV2068FixtureReplaySeam[v2068LifecycleOutcome]()
	key := v2068FixtureReplayKey{
		TenantID:            v2068FixtureBase.TenantID,
		Scope:               v2068FixtureBase.IdempotencyScope,
		IdempotencyIdentity: v2068FixtureBase.KeyDigest,
	}
	want := v2068LifecycleOutcome{state: "cancelled", release: true, projection: "order"}
	currentAttemptEffects := 3
	first, err := seam.Execute(key, v2068FixtureBase.RequestFingerprint, func() (v2068LifecycleOutcome, int, int, error) {
		return want, currentAttemptEffects, currentAttemptEffects, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	currentAttemptEffects = 99
	replay, err := seam.Execute(key, v2068FixtureBase.RequestFingerprint, func() (v2068LifecycleOutcome, int, int, error) {
		t.Fatal("replay callback executed")
		return v2068LifecycleOutcome{}, currentAttemptEffects, currentAttemptEffects, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if first.RecordedEffects != 3 || first.NewEffects != 3 || replay.RecordedEffects != 3 || replay.NewEffects != 0 {
		t.Fatalf("first=%#v replay=%#v, want stored recorded_effects=3 despite current attempt=99", first, replay)
	}
}

func TestFixtureCanonicalFactFingerprintVectorAndFieldSensitivity(t *testing.T) {
	t.Parallel()

	verifiedAt := time.Date(2026, 7, 19, 10, 1, 1, 0, time.UTC)
	meta := orderlifecycle.FactMetadata{
		FactID:               "fact-v2-068-001",
		Producer:             "v2-016",
		SourceAggregateID:    "picker-task-v2-068-001",
		SourceVersion:        3,
		ExpectedOrderVersion: 4,
		OccurredAt:           time.Date(2026, 7, 19, 10, 1, 0, 0, time.UTC),
		VerifiedAt:           &verifiedAt,
		ActorKind:            "workload",
		ActorIDDigest:        "sha256:ec441ede5e6cc923d3107d13d921eb7f5aa436bdf8a428ea2d1e512a0688aa4a",
		ReasonCode:           "fixture",
	}
	factType := "line_picked"

	got, err := v2068CanonicalFactFingerprint(meta, factType)
	if err != nil {
		t.Fatal(err)
	}
	const expected = "2d5c2bff40bbaff07b1882df8651dd6a48f27ae788491e5e330549469dfadf90"
	if got != expected {
		t.Fatalf("canonical fact fingerprint = %q, want independent uint32-BE vector %q", got, expected)
	}
	seam := newV2068FixtureAppliedFactSeam[string]()
	key := v2068FixtureAppliedFactKey{
		TenantID:     v2068FixtureBase.TenantID,
		Producer:     meta.Producer,
		SourceFactID: meta.FactID,
	}
	coordinates := v2068FixtureAppliedFactCoordinates{
		OrderID:              v2068FixtureBase.OrderID,
		FactType:             factType,
		SourceAggregateID:    meta.SourceAggregateID,
		SourceVersion:        meta.SourceVersion,
		ExpectedOrderVersion: meta.ExpectedOrderVersion,
		Fingerprint:          got,
	}
	applyCalls := 0
	apply := func() (string, int, error) {
		applyCalls++
		return "recorded", 1, nil
	}
	if _, err := seam.Execute(key, coordinates, apply); err != nil {
		t.Fatal(err)
	}

	for _, mutation := range []struct {
		name   string
		mutate func(*orderlifecycle.FactMetadata, *string)
	}{
		{"FactID", func(value *orderlifecycle.FactMetadata, _ *string) { value.FactID += ":changed" }},
		{"Producer", func(value *orderlifecycle.FactMetadata, _ *string) { value.Producer += ":changed" }},
		{"factType", func(_ *orderlifecycle.FactMetadata, value *string) { *value += ":changed" }},
		{"SourceAggregateID", func(value *orderlifecycle.FactMetadata, _ *string) { value.SourceAggregateID += ":changed" }},
		{"SourceVersion", func(value *orderlifecycle.FactMetadata, _ *string) { value.SourceVersion++ }},
		{"ExpectedOrderVersion", func(value *orderlifecycle.FactMetadata, _ *string) { value.ExpectedOrderVersion++ }},
		{"OccurredAt", func(value *orderlifecycle.FactMetadata, _ *string) {
			value.OccurredAt = value.OccurredAt.Add(time.Nanosecond)
		}},
		{"VerifiedAt", func(value *orderlifecycle.FactMetadata, _ *string) {
			changed := value.VerifiedAt.Add(time.Nanosecond)
			value.VerifiedAt = &changed
		}},
		{"ActorKind", func(value *orderlifecycle.FactMetadata, _ *string) { value.ActorKind += ":changed" }},
		{"ActorIDDigest", func(value *orderlifecycle.FactMetadata, _ *string) { value.ActorIDDigest += ":changed" }},
		{"ReasonCode", func(value *orderlifecycle.FactMetadata, _ *string) { value.ReasonCode += ":changed" }},
	} {
		t.Run(mutation.name, func(t *testing.T) {
			changedMeta := meta
			changedFactType := factType
			mutation.mutate(&changedMeta, &changedFactType)
			changed, err := v2068CanonicalFactFingerprint(changedMeta, changedFactType)
			if err != nil {
				t.Fatal(err)
			}
			if changed == got {
				t.Fatalf("mutating %s did not change canonical fact fingerprint %q", mutation.name, got)
			}
			changedCoordinates := coordinates
			changedCoordinates.FactType = changedFactType
			changedCoordinates.SourceAggregateID = changedMeta.SourceAggregateID
			changedCoordinates.SourceVersion = changedMeta.SourceVersion
			changedCoordinates.ExpectedOrderVersion = changedMeta.ExpectedOrderVersion
			changedCoordinates.Fingerprint = changed
			if _, err := seam.Execute(key, changedCoordinates, apply); err == nil {
				t.Fatalf("applied-fact seam accepted same-key %s metadata drift", mutation.name)
			}
			if applyCalls != 1 {
				t.Fatalf("same-key %s metadata drift invoked callback; calls=%d, want 1", mutation.name, applyCalls)
			}
		})
	}

	india := time.FixedZone("fixture-ist", 5*60*60+30*60)
	equivalent := meta
	equivalent.OccurredAt = meta.OccurredAt.In(india)
	equivalentVerifiedAt := meta.VerifiedAt.In(india)
	equivalent.VerifiedAt = &equivalentVerifiedAt
	equivalentDigest, err := v2068CanonicalFactFingerprint(equivalent, factType)
	if err != nil {
		t.Fatal(err)
	}
	if equivalentDigest != got {
		t.Fatalf("equivalent non-UTC instants produced %q, want %q", equivalentDigest, got)
	}

	nilVerifiedAt := meta
	nilVerifiedAt.VerifiedAt = nil
	nilDigest, err := v2068CanonicalFactFingerprint(nilVerifiedAt, factType)
	if err != nil {
		t.Fatal(err)
	}
	if nilDigest == got {
		t.Fatalf("nil and non-nil VerifiedAt produced the same fingerprint %q", got)
	}
}

func TestFixtureAppliedFactSeamStoresOutcomeAndRejectsCoordinateDrift(t *testing.T) {
	t.Parallel()

	seam := newV2068FixtureAppliedFactSeam[v2068LifecycleOutcome]()
	factType := "line_picked"
	meta := orderlifecycle.FactMetadata{
		FactID:               v2068FixtureBase.SourceFactID,
		Producer:             "v2-016",
		SourceAggregateID:    "picker-task-v2-068-001",
		SourceVersion:        v2068FixtureBase.SourceVersion,
		ExpectedOrderVersion: v2068FixtureBase.ExpectedOrderVersion,
		OccurredAt:           v2068FixtureBase.FactOccurredAt,
		VerifiedAt:           v2068FixtureBase.FactVerifiedAt,
		ActorKind:            v2068FixtureBase.ActorKind,
		ActorIDDigest:        v2068FixtureBase.ActorIDDigest,
		ReasonCode:           v2068FixtureBase.ReasonCode,
	}
	key := v2068FixtureAppliedFactKey{
		TenantID:     v2068FixtureBase.TenantID,
		Producer:     meta.Producer,
		SourceFactID: meta.FactID,
	}
	fingerprint, err := v2068CanonicalFactFingerprint(meta, factType)
	if err != nil {
		t.Fatal(err)
	}
	coordinates := v2068FixtureAppliedFactCoordinates{
		OrderID:              v2068FixtureBase.OrderID,
		FactType:             factType,
		SourceAggregateID:    meta.SourceAggregateID,
		SourceVersion:        meta.SourceVersion,
		ExpectedOrderVersion: meta.ExpectedOrderVersion,
		Fingerprint:          fingerprint,
	}
	if !v2068CanonicalFingerprintPattern.MatchString(coordinates.Fingerprint) || strings.HasPrefix(coordinates.Fingerprint, "sha256:") {
		t.Fatalf("fact fingerprint %q is not canonical lowercase 64-hex", coordinates.Fingerprint)
	}
	if coordinates.Fingerprint == strings.TrimPrefix(v2068FixtureBase.RequestFingerprint, "sha256:") {
		t.Fatal("applied-fact fingerprint reused the V2-004 request fingerprint")
	}
	want := v2068LifecycleOutcome{state: "picking", projection: "order"}
	calls := 0
	apply := func() (v2068LifecycleOutcome, int, error) {
		calls++
		return want, 3, nil
	}
	first, err := seam.Execute(key, coordinates, apply)
	if err != nil {
		t.Fatal(err)
	}
	if first.Value != want || first.Replayed || first.RecordedEffects != 3 || first.NewEffects != 3 || calls != 1 {
		t.Fatalf("first applied fact = %#v calls=%d, want stored outcome, replayed=false, recorded_effects=3, new_effects=3, calls=1", first, calls)
	}
	replay, err := seam.Execute(key, coordinates, apply)
	if err != nil {
		t.Fatal(err)
	}
	if replay.Value != want || !replay.Replayed || replay.RecordedEffects != 3 || replay.NewEffects != 0 || calls != 1 {
		t.Fatalf("same applied fact = %#v calls=%d, want stored outcome, replayed=true, recorded_effects=3, new_effects=0, calls=1", replay, calls)
	}

	changedMeta := meta
	changedMeta.ReasonCode = meta.ReasonCode + ":changed"
	changedFact := coordinates
	changedFact.Fingerprint, err = v2068CanonicalFactFingerprint(changedMeta, factType)
	if err != nil {
		t.Fatal(err)
	}
	if !v2068CanonicalFingerprintPattern.MatchString(changedFact.Fingerprint) || changedFact.Fingerprint == coordinates.Fingerprint {
		t.Fatalf("changed fact metadata produced invalid or unchanged canonical fingerprint %q", changedFact.Fingerprint)
	}
	if _, err := seam.Execute(key, changedFact, apply); err == nil {
		t.Fatal("applied-fact seam accepted the same identity with changed reason metadata")
	}
	if calls != 1 {
		t.Fatalf("fact metadata conflict invoked callback; calls=%d, want 1", calls)
	}

	for _, conflict := range []struct {
		name   string
		mutate func(*v2068FixtureAppliedFactCoordinates)
	}{
		{"order ID", func(value *v2068FixtureAppliedFactCoordinates) { value.OrderID = v2068FixtureBase.OtherLineID }},
		{"fact type", func(value *v2068FixtureAppliedFactCoordinates) { value.FactType = "line_unavailable" }},
		{"source aggregate", func(value *v2068FixtureAppliedFactCoordinates) {
			value.SourceAggregateID = "picker-task-v2-068-collision"
		}},
		{"source version", func(value *v2068FixtureAppliedFactCoordinates) { value.SourceVersion++ }},
		{"expected order version", func(value *v2068FixtureAppliedFactCoordinates) { value.ExpectedOrderVersion++ }},
		{"fingerprint", func(value *v2068FixtureAppliedFactCoordinates) { value.Fingerprint = strings.Repeat("f", 64) }},
		{"request fingerprint", func(value *v2068FixtureAppliedFactCoordinates) {
			value.Fingerprint = strings.TrimPrefix(v2068FixtureBase.RequestFingerprint, "sha256:")
		}},
	} {
		t.Run("rejects changed "+conflict.name, func(t *testing.T) {
			changed := coordinates
			conflict.mutate(&changed)
			if _, err := seam.Execute(key, changed, apply); err == nil {
				t.Fatalf("applied-fact seam accepted changed %s for the same canonical identity", conflict.name)
			}
			if calls != 1 {
				t.Fatalf("%s conflict invoked callback; calls=%d, want 1", conflict.name, calls)
			}
		})
	}
	noncanonicalKey := key
	noncanonicalKey.SourceFactID = key.SourceFactID + ":noncanonical"
	noncanonicalCoordinates := coordinates
	noncanonicalCoordinates.Fingerprint = v2068FixtureBase.RequestFingerprint
	if _, err := seam.Execute(noncanonicalKey, noncanonicalCoordinates, apply); err == nil {
		t.Fatal("applied-fact seam accepted a noncanonical prefixed fingerprint")
	}
	if calls != 1 {
		t.Fatalf("noncanonical fingerprint invoked callback; calls=%d, want 1", calls)
	}

	differentProducer := key
	differentProducer.Producer = "v2-028"
	differentProducerMeta := meta
	differentProducerMeta.Producer = differentProducer.Producer
	differentProducerCoordinates := coordinates
	differentProducerCoordinates.Fingerprint, err = v2068CanonicalFactFingerprint(differentProducerMeta, factType)
	if err != nil {
		t.Fatal(err)
	}
	producerResult, err := seam.Execute(differentProducer, differentProducerCoordinates, apply)
	if err != nil {
		t.Fatal(err)
	}
	if producerResult.Value != want || producerResult.Replayed || producerResult.RecordedEffects != 3 || producerResult.NewEffects != 3 || calls != 2 {
		t.Fatalf("different producer result = %#v calls=%d, want distinct applied fact with outcome/effects and calls=2", producerResult, calls)
	}

	differentFact := key
	differentFact.SourceFactID = key.SourceFactID + ":next"
	differentFactMeta := meta
	differentFactMeta.FactID = differentFact.SourceFactID
	differentFactCoordinates := coordinates
	differentFactCoordinates.Fingerprint, err = v2068CanonicalFactFingerprint(differentFactMeta, factType)
	if err != nil {
		t.Fatal(err)
	}
	factResult, err := seam.Execute(differentFact, differentFactCoordinates, apply)
	if err != nil {
		t.Fatal(err)
	}
	if factResult.Value != want || factResult.Replayed || factResult.RecordedEffects != 3 || factResult.NewEffects != 3 || calls != 3 {
		t.Fatalf("different source fact result = %#v calls=%d, want distinct applied fact with outcome/effects and calls=3", factResult, calls)
	}
}

func TestFixtureCancellationExpansionUsesDedicatedScopeAndReplayExecutesOnce(t *testing.T) {
	t.Parallel()

	fixture := decodeStrictFixture[fixtureLifecycleCase](t, "v2_068_lifecycle_cases.json")
	for _, name := range []string{"cancel_release", "cancel_release_replay"} {
		item := fixtureCaseByName(t, fixture.Cases, name)
		expanded := expandV2068Fixture(v2068FixtureBase, item)
		if expanded.Facts.IdempotencyScope != "orders.cancel.v1" {
			t.Errorf("%s idempotency scope = %q, want orders.cancel.v1", name, expanded.Facts.IdempotencyScope)
		}
	}

	item := fixtureCaseByName(t, fixture.Cases, "cancel_release_replay")
	expanded := expandV2068Fixture(v2068FixtureBase, item)
	calls := 0
	deciders := v2068RealLifecycleDeciders()
	deciders.DecideCancellation = func(order orderlifecycle.OrderFacts, command orderlifecycle.CancellationCommand) orderlifecycle.Decision {
		calls++
		return orderlifecycle.DecideCancellation(order, command)
	}
	if err := evaluateV2068LifecycleFixtureWith(expanded, deciders); err != nil {
		t.Fatalf("evaluate cancellation replay: %v", err)
	}
	if calls != 1 {
		t.Fatalf("cancellation replay calls = %d, want 1", calls)
	}
}

func TestFixtureCancellationComposesDistinctRequestAndAppliedFactReplayLayers(t *testing.T) {
	t.Parallel()

	fixture := decodeStrictFixture[fixtureLifecycleCase](t, "v2_068_lifecycle_cases.json")
	item := fixtureCaseByName(t, fixture.Cases, "cancel_release_replay")
	expanded := expandV2068Fixture(v2068FixtureBase, item)
	requestB := v2068FixtureReplayKey{
		TenantID:            expanded.Facts.TenantID,
		Scope:               expanded.Facts.IdempotencyScope,
		IdempotencyIdentity: "sha256:" + strings.Repeat("b", 64),
	}
	requestBFingerprint := expanded.Facts.RequestFingerprint
	if requestB.IdempotencyIdentity == expanded.Facts.KeyDigest {
		t.Fatal("request identity B must differ from request identity A in key digest")
	}

	calls := 0
	layers, err := evaluateV2068CancellationReplayLayers(
		expanded,
		requestB,
		requestBFingerprint,
		func(order orderlifecycle.OrderFacts, command orderlifecycle.CancellationCommand) orderlifecycle.Decision {
			calls++
			return orderlifecycle.DecideCancellation(order, command)
		},
	)
	if err != nil {
		t.Fatalf("compose cancellation replay layers: %v", err)
	}
	if calls != 1 {
		t.Fatalf("V2-003 cancellation calls = %d, want 1 across both request identities and replays", calls)
	}

	aInitial := layers.RequestAInitial
	if aInitial.RequestReplayed || aInitial.FactReplayed || aInitial.RecordedEffects <= 0 || aInitial.NewEffects != aInitial.RecordedEffects {
		t.Fatalf("request A initial = %#v, want new request/new fact with positive recorded and new effects", aInitial)
	}
	aReplay := layers.RequestAReplay
	if !aReplay.RequestReplayed || aReplay.RecordedEffects != aInitial.RecordedEffects || aReplay.NewEffects != 0 || aReplay.Value != aInitial.Value {
		t.Fatalf("request A replay = %#v, want stored A outcome/cardinality and zero new effects", aReplay)
	}
	bInitial := layers.RequestBInitial
	if bInitial.RequestReplayed || !bInitial.FactReplayed || bInitial.RecordedEffects != aInitial.RecordedEffects || bInitial.NewEffects != 0 || bInitial.Value != aInitial.Value {
		t.Fatalf("request B initial = %#v, want new request over replayed fact with A outcome/cardinality and zero new effects", bInitial)
	}
	bReplay := layers.RequestBReplay
	if !bReplay.RequestReplayed || bReplay.RecordedEffects != aInitial.RecordedEffects || bReplay.NewEffects != 0 || bReplay.Value != bInitial.Value {
		t.Fatalf("request B replay = %#v, want stored B outcome/cardinality and zero new effects", bReplay)
	}
}

func TestFixtureAdmissionReplayDerivesStateFromPaymentMode(t *testing.T) {
	t.Parallel()

	fixture := decodeStrictFixture[fixtureAdmissionCase](t, "v2_068_admission_cases.json")
	replay := fixtureCaseByName(t, fixture.Cases, "same_key_replay")
	replay.Mode = "razorpay"
	replay.ExpectedState = "awaiting_payment"
	if err := evaluateV2068AdmissionFixture(expandV2068Fixture(v2068FixtureBase, replay)); err != nil {
		t.Fatalf("Razorpay replay should preserve the originally derived awaiting-payment state: %v", err)
	}
}

func TestFixtureLifecycleEvaluatorRejectsTamperedV2003Decisions(t *testing.T) {
	t.Parallel()

	fixture := decodeStrictFixture[fixtureLifecycleCase](t, "v2_068_lifecycle_cases.json")
	tests := []struct {
		name     string
		caseName string
		mutate   func(*v2068LifecycleDeciders)
	}{
		{
			name:     "cancellation timeline starts from wrong state",
			caseName: "cancel_release",
			mutate: func(deciders *v2068LifecycleDeciders) {
				deciders.DecideCancellation = func(order orderlifecycle.OrderFacts, command orderlifecycle.CancellationCommand) orderlifecycle.Decision {
					decision := orderlifecycle.DecideCancellation(order, command)
					decision.Timeline[0].Previous = orderlifecycle.StatePacked
					return decision
				}
			},
		},
		{
			name:     "cancellation changes the transition reason",
			caseName: "cancel_release",
			mutate: func(deciders *v2068LifecycleDeciders) {
				deciders.DecideCancellation = func(order orderlifecycle.OrderFacts, command orderlifecycle.CancellationCommand) orderlifecycle.Decision {
					decision := orderlifecycle.DecideCancellation(order, command)
					decision.Timeline[0].Reason = "customer.cancelled.tampered"
					return decision
				}
			},
		},
		{
			name:     "cancellation inserts an extra valid transition",
			caseName: "cancel_release",
			mutate: func(deciders *v2068LifecycleDeciders) {
				deciders.DecideCancellation = func(order orderlifecycle.OrderFacts, command orderlifecycle.CancellationCommand) orderlifecycle.Decision {
					decision := orderlifecycle.DecideCancellation(order, command)
					decision.Timeline = []orderlifecycle.StateTransition{
						{
							Previous: orderlifecycle.StateScheduled,
							Next:     orderlifecycle.StateConfirmed,
							Reason:   "fixture.injected_confirmed",
						},
						{
							Previous: orderlifecycle.StateConfirmed,
							Next:     orderlifecycle.StateCancelled,
							Reason:   "customer.cancelled",
						},
					}
					return decision
				}
			},
		},
		{
			name:     "cancellation duplicates release all stock",
			caseName: "cancel_release",
			mutate: func(deciders *v2068LifecycleDeciders) {
				deciders.DecideCancellation = func(order orderlifecycle.OrderFacts, command orderlifecycle.CancellationCommand) orderlifecycle.Decision {
					decision := orderlifecycle.DecideCancellation(order, command)
					decision.Effects = append(decision.Effects, orderlifecycle.Effect{Kind: orderlifecycle.EffectReleaseAllStock})
					return decision
				}
			},
		},
		{
			name:     "picking omits stock consumption",
			caseName: "picked_consumes",
			mutate: func(deciders *v2068LifecycleDeciders) {
				deciders.DecidePicking = func(order orderlifecycle.OrderFacts, command orderlifecycle.PickingCommand) orderlifecycle.Decision {
					decision := orderlifecycle.DecidePicking(order, command)
					if command.Fact.Kind == orderlifecycle.PickingLinePicked {
						decision.Effects = withoutV2068Effect(decision.Effects, orderlifecycle.EffectConsumeStockLine)
					}
					return decision
				}
			},
		},
		{
			name:     "delivery omits completion",
			caseName: "delivery_completion_consumption",
			mutate: func(deciders *v2068LifecycleDeciders) {
				deciders.DecideFulfilment = func(order orderlifecycle.OrderFacts, command orderlifecycle.FulfilmentCommand) orderlifecycle.Decision {
					decision := orderlifecycle.DecideFulfilment(order, command)
					if command.Delivery != nil && command.Delivery.Kind == orderlifecycle.DeliveryDelivered {
						decision.Effects = withoutV2068Effect(decision.Effects, orderlifecycle.EffectEmitCompletionFact)
					}
					return decision
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			deciders := v2068RealLifecycleDeciders()
			tt.mutate(&deciders)
			item := fixtureCaseByName(t, fixture.Cases, tt.caseName)
			if err := evaluateV2068LifecycleFixtureWith(expandV2068Fixture(v2068FixtureBase, item), deciders); err == nil {
				t.Fatal("lifecycle evaluator accepted a tampered V2-003 decision")
			}
		})
	}
}

func TestFixtureLifecycleEvaluatorPreservesProducerSourceAggregate(t *testing.T) {
	t.Parallel()

	fixture := decodeStrictFixture[fixtureLifecycleCase](t, "v2_068_lifecycle_cases.json")
	item := fixtureCaseByName(t, fixture.Cases, "picked_consumes")
	expanded := expandV2068Fixture(v2068FixtureBase, item)
	wantSourceAggregateID := "picker-task-v2-068-001"
	expanded.Facts.SourceAggregateID = wantSourceAggregateID
	captured := make([]string, 0, 2)
	deciders := v2068RealLifecycleDeciders()
	deciders.DecidePicking = func(order orderlifecycle.OrderFacts, command orderlifecycle.PickingCommand) orderlifecycle.Decision {
		captured = append(captured, command.Meta.SourceAggregateID)
		return orderlifecycle.DecidePicking(order, command)
	}
	if err := evaluateV2068LifecycleFixtureWith(expanded, deciders); err != nil {
		t.Fatalf("evaluate picker facts with producer source aggregate: %v", err)
	}
	if len(captured) != 2 {
		t.Fatalf("captured %d picker source aggregates, want 2", len(captured))
	}
	for i, got := range captured {
		if got != wantSourceAggregateID {
			t.Errorf("picker source aggregate %d = %q, want %q", i, got, wantSourceAggregateID)
		}
	}
}

func TestFixtureCartEvaluatorRejectsSellingPriceAboveMRP(t *testing.T) {
	t.Parallel()

	fixture := decodeStrictFixture[fixtureCartQuoteCase](t, "v2_068_cart_quote_cases.json")
	item := fixtureCaseByName(t, fixture.Cases, "delivery_below_free_threshold")
	base := v2068FixtureBase
	mrp := int64(1)
	base.MRPPaise = &mrp
	if err := evaluateV2068CartQuoteFixture(expandV2068Fixture(base, item)); err == nil {
		t.Fatal("cart evaluator accepted selling price above MRP")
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
		"other line":       v2068FixtureBase.OtherLineID,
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
			expanded.Facts.Producer = "customer"
			expanded.Facts.ActorKind = "customer"
			expanded.Facts.IdempotencyScope = "orders.cancel.v1"
			expanded.Facts.OrderState = "scheduled"
			expanded.Facts.WindowIsBooked = true
		case "cancel_release_replay":
			expanded.Facts.Producer = "customer"
			expanded.Facts.ActorKind = "customer"
			expanded.Facts.IdempotencyScope = "orders.cancel.v1"
			expanded.Facts.OrderState = "cancelled"
			expanded.Facts.WindowIsBooked = false
		case "razorpay_expiry":
			expanded.Facts.Producer = "v2-068"
			expanded.Facts.OrderState = "awaiting_payment"
			expanded.Facts.PaymentMode = "razorpay"
			expanded.Facts.PaymentState = "awaiting_capture"
		case "picked_consumes":
			expanded.Facts.Producer = "v2-016"
			expanded.Facts.OrderState = "scheduled"
		case "unavailable_releases", "all_unavailable_cancels":
			expanded.Facts.Producer = "v2-016"
			expanded.Facts.OrderState = "picking"
		case "delivery_completion_consumption":
			expanded.Facts.Producer = "v2-028"
			expanded.Facts.OrderState = "out_for_delivery"
		case "reorder_current_catalog":
			expanded.Facts.Producer = "v2-068"
			expanded.Facts.ActorKind = "customer"
			expanded.Facts.OrderState = "delivered"
		case "stale_order_version_rejected":
			expanded.Facts.Producer = "v2-012"
			expanded.Facts.OrderState = "scheduled"
			expanded.Facts.ExpectedOrderVersion = base.OrderVersion + 1
		case "invalid_transition_rejected":
			expanded.Facts.Producer = "v2-028"
			expanded.Facts.OrderState = "scheduled"
		case "cancellation_window_closed_rejected":
			expanded.Facts.Producer = "customer"
			expanded.Facts.ActorKind = "customer"
			expanded.Facts.OrderState = "picking"
		case "reorder_disabled_rejected":
			expanded.Facts.Producer = "v2-068"
			expanded.Facts.ActorKind = "customer"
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
	if fixture.Facts.MRPPaise != nil {
		if *fixture.Facts.MRPPaise < 0 {
			return fmt.Errorf("MRP must be nonnegative")
		}
		if fixture.Facts.SellingPricePaise > *fixture.Facts.MRPPaise {
			return fmt.Errorf("selling price %d exceeds MRP %d", fixture.Facts.SellingPricePaise, *fixture.Facts.MRPPaise)
		}
	}
	derivedSubtotal, err := checkedMultiplyPaise(Paise(fixture.Facts.SellingPricePaise), Quantity(fixture.Facts.QuantityWholePacks))
	if err != nil {
		return fmt.Errorf("derive subtotal: %w", err)
	}
	if fixture.SubtotalPaise != int64(derivedSubtotal) {
		return fmt.Errorf("subtotal %d, want %d", fixture.SubtotalPaise, derivedSubtotal)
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
	return evaluateV2068AdmissionFixtureWith(fixture, orderlifecycle.DecideAdmission)
}

func evaluateV2068AdmissionFixtureWith(
	fixture v2068ExpandedFixture[fixtureAdmissionCase],
	decideAdmission func(orderlifecycle.AdmissionFacts) orderlifecycle.Decision,
) error {
	derivedProblem := ""
	switch {
	case fixture.Rollback && fixture.StockConflict:
		derivedProblem = ProblemStockCommitmentConflict
	case fixture.StockConflict || fixture.Facts.AvailableToSell < fixture.Facts.QuantityWholePacks:
		derivedProblem = ProblemStockCommitmentConflict
	case fixture.CapacityConflict || fixture.Facts.WindowBooked >= fixture.Facts.WindowCapacity:
		derivedProblem = ProblemWindowFull
	case fixture.Facts.FulfilmentMode != "delivery" && fixture.Facts.FulfilmentMode != "pickup":
		derivedProblem = ProblemPaymentModeUnavailable
	case fixture.Facts.PaymentMode == "cod" && fixture.Facts.FulfilmentMode == "pickup":
		derivedProblem = ProblemPaymentModeUnavailable
	case fixture.Facts.PaymentMode == "pay_at_pickup" && fixture.Facts.FulfilmentMode != "pickup":
		derivedProblem = ProblemPaymentModeUnavailable
	}
	if derivedProblem != "" {
		if fixture.ExpectedState != "" || fixture.ExpectedProblem != derivedProblem {
			return fmt.Errorf("outcome state=%q problem=%q, want state=%q problem=%q", "", derivedProblem, fixture.ExpectedState, fixture.ExpectedProblem)
		}
		return nil
	}
	paymentMode, err := v2068PaymentMode(fixture.Facts.PaymentMode)
	if err != nil {
		if fixture.ExpectedState != "" || fixture.ExpectedProblem != ProblemPaymentModeUnavailable {
			return fmt.Errorf("outcome state=%q problem=%q, want state=%q problem=%q", "", ProblemPaymentModeUnavailable, fixture.ExpectedState, fixture.ExpectedProblem)
		}
		return nil
	}
	if decideAdmission == nil {
		return fmt.Errorf("V2-003 admission decider is required")
	}
	decision := decideAdmission(orderlifecycle.AdmissionFacts{PaymentMode: paymentMode})
	if err := decision.Validate(); err != nil {
		return fmt.Errorf("validate V2-003 admission decision: %w", err)
	}
	if !decision.Accepted {
		return fmt.Errorf("V2-003 rejected eligible admission with %q", decision.RejectionCode)
	}
	if len(decision.Effects) != 0 {
		return fmt.Errorf("V2-003 admission returned %d effects, want none", len(decision.Effects))
	}
	if err := validateV2068AdmissionTimeline(decision); err != nil {
		return err
	}
	derivedState := string(decision.NextState)
	if fixture.SameKeyReplay {
		seam := newV2068FixtureReplaySeam[string]()
		key := v2068FixtureReplayKey{
			TenantID:            fixture.Facts.TenantID,
			Scope:               fixture.Facts.IdempotencyScope,
			IdempotencyIdentity: fixture.Facts.KeyDigest,
		}
		first, err := seam.Execute(key, fixture.Facts.RequestFingerprint, func() (string, int, int, error) {
			return derivedState, 1, 1, nil
		})
		if err != nil {
			return fmt.Errorf("store admission replay outcome: %w", err)
		}
		replay, err := seam.Execute(key, fixture.Facts.RequestFingerprint, func() (string, int, int, error) {
			return "", 0, 0, fmt.Errorf("admission replay callback must not execute")
		})
		if err != nil {
			return fmt.Errorf("replay admission outcome: %w", err)
		}
		if first.Replayed || first.RecordedEffects != 1 || first.NewEffects != 1 || !replay.Replayed || replay.RecordedEffects != 1 || replay.NewEffects != 0 || replay.Value != first.Value {
			return fmt.Errorf("admission replay did not preserve the stored outcome")
		}
		derivedState = replay.Value
	}
	if fixture.ExpectedState != derivedState || fixture.ExpectedProblem != derivedProblem {
		return fmt.Errorf("outcome state=%q problem=%q, want state=%q problem=%q", derivedState, derivedProblem, fixture.ExpectedState, fixture.ExpectedProblem)
	}
	return nil
}

func validateV2068AdmissionTimeline(decision orderlifecycle.Decision) error {
	var expected []orderlifecycle.StateTransition
	switch decision.NextState {
	case orderlifecycle.StateAwaitingPayment:
		expected = []orderlifecycle.StateTransition{{
			Next:   orderlifecycle.StateAwaitingPayment,
			Reason: "admitted_awaiting_payment",
		}}
	case orderlifecycle.StateScheduled:
		expected = []orderlifecycle.StateTransition{
			{Next: orderlifecycle.StateConfirmed, Reason: "admitted_confirmed"},
			{Previous: orderlifecycle.StateConfirmed, Next: orderlifecycle.StateScheduled, Reason: "admitted_scheduled"},
		}
	default:
		return fmt.Errorf("V2-003 admission returned unexpected state %q", decision.NextState)
	}
	if !reflect.DeepEqual(decision.Timeline, expected) {
		return fmt.Errorf("V2-003 admission timeline = %#v, want %#v", decision.Timeline, expected)
	}
	return nil
}

func evaluateV2068LifecycleFixture(fixture v2068ExpandedFixture[fixtureLifecycleCase]) error {
	return evaluateV2068LifecycleFixtureWith(fixture, v2068LifecycleDeciders{
		DecideCancellation: orderlifecycle.DecideCancellation,
		DecidePayment:      orderlifecycle.DecidePayment,
		DecidePicking:      orderlifecycle.DecidePicking,
		DecideFulfilment:   orderlifecycle.DecideFulfilment,
		EvaluateReorder:    orderlifecycle.EvaluateReorder,
	})
}

func evaluateV2068LifecycleFixtureWith(fixture v2068ExpandedFixture[fixtureLifecycleCase], deciders v2068LifecycleDeciders) error {
	if deciders.DecideCancellation == nil || deciders.DecidePayment == nil || deciders.DecidePicking == nil ||
		deciders.DecideFulfilment == nil || deciders.EvaluateReorder == nil {
		return fmt.Errorf("all V2-003 lifecycle deciders are required")
	}
	order, err := v2068LifecycleOrder(fixture)
	if err != nil {
		return err
	}

	var outcome v2068LifecycleOutcome
	switch fixture.LifecycleFact {
	case "customer_cancel":
		outcome, err = evaluateV2068Cancellation(fixture, order, deciders)
	case "payment_expired", "payment_capture":
		outcome, err = evaluateV2068Payment(fixture, order, deciders)
	case "line_picked", "line_unavailable", "all_lines_unavailable":
		outcome, err = evaluateV2068Picking(fixture, order, deciders)
	case "delivered":
		outcome, err = evaluateV2068Fulfilment(fixture, order, deciders)
	case "reorder":
		outcome, err = evaluateV2068Reorder(fixture, order, deciders)
	case "customer_cancel_after_first_pick":
		outcome, err = evaluateV2068Cancellation(fixture, order, deciders)
	default:
		return fmt.Errorf("unknown lifecycle fact %q", fixture.LifecycleFact)
	}
	if err != nil {
		return err
	}
	if fixture.ExpectedState != outcome.state || fixture.ExpectedRelease != outcome.release ||
		fixture.ExpectedProjection != outcome.projection || fixture.ExpectedProblem != outcome.problem {
		return fmt.Errorf(
			"fixture outcome state=%q release=%t projection=%q problem=%q; V2-003 derived state=%q release=%t projection=%q problem=%q",
			fixture.ExpectedState, fixture.ExpectedRelease, fixture.ExpectedProjection, fixture.ExpectedProblem,
			outcome.state, outcome.release, outcome.projection, outcome.problem,
		)
	}
	return nil
}

func evaluateV2068CancellationReplayLayers(
	fixture v2068ExpandedFixture[fixtureLifecycleCase],
	requestB v2068FixtureReplayKey,
	requestBFingerprint string,
	decideCancellation func(orderlifecycle.OrderFacts, orderlifecycle.CancellationCommand) orderlifecycle.Decision,
) (v2068FixtureCancellationReplayLayers, error) {
	if decideCancellation == nil {
		return v2068FixtureCancellationReplayLayers{}, fmt.Errorf("V2-003 cancellation decider is required")
	}
	order, err := v2068LifecycleOrder(fixture)
	if err != nil {
		return v2068FixtureCancellationReplayLayers{}, err
	}
	order.State = orderlifecycle.StateScheduled
	order.WindowBooked = true
	command := orderlifecycle.CancellationCommand{
		Meta: v2068FactMetadata(fixture, order, fixture.Facts.SourceFactID, order.Version, fixture.Facts.FactOccurredAt, false),
		Guards: orderlifecycle.Guards{
			CustomerCancelEnabled: true,
			ReorderEnabled:        fixture.ReorderEnabled,
		},
	}
	requestA := v2068FixtureReplayKey{
		TenantID:            fixture.Facts.TenantID,
		Scope:               fixture.Facts.IdempotencyScope,
		IdempotencyIdentity: fixture.Facts.KeyDigest,
	}
	if requestB.TenantID != requestA.TenantID || requestB.Scope != requestA.Scope {
		return v2068FixtureCancellationReplayLayers{}, fmt.Errorf("request identity B must preserve request A tenant and scope")
	}
	if requestB.IdempotencyIdentity == requestA.IdempotencyIdentity {
		return v2068FixtureCancellationReplayLayers{}, fmt.Errorf("request identity B must differ from request identity A in key digest")
	}
	if requestBFingerprint != fixture.Facts.RequestFingerprint {
		return v2068FixtureCancellationReplayLayers{}, fmt.Errorf("request identity B must preserve request A fingerprint for the identical body")
	}
	factKey := v2068FixtureAppliedFactKey{
		TenantID:     fixture.Facts.TenantID,
		Producer:     fixture.Facts.Producer,
		SourceFactID: fixture.Facts.SourceFactID,
	}
	factFingerprint, err := v2068CanonicalFactFingerprint(command.Meta, fixture.LifecycleFact)
	if err != nil {
		return v2068FixtureCancellationReplayLayers{}, fmt.Errorf("fingerprint cancellation fact: %w", err)
	}
	factCoordinates := v2068FixtureAppliedFactCoordinates{
		OrderID:              order.OrderID,
		FactType:             fixture.LifecycleFact,
		SourceAggregateID:    fixture.Facts.SourceAggregateID,
		SourceVersion:        fixture.Facts.SourceVersion,
		ExpectedOrderVersion: fixture.Facts.ExpectedOrderVersion,
		Fingerprint:          factFingerprint,
	}
	if !v2068CanonicalFingerprintPattern.MatchString(factCoordinates.Fingerprint) || strings.HasPrefix(factCoordinates.Fingerprint, "sha256:") {
		return v2068FixtureCancellationReplayLayers{}, fmt.Errorf("cancellation fact fingerprint is not canonical lowercase 64-hex")
	}
	if factCoordinates.Fingerprint == strings.TrimPrefix(fixture.Facts.RequestFingerprint, "sha256:") {
		return v2068FixtureCancellationReplayLayers{}, fmt.Errorf("cancellation fact fingerprint reused the request fingerprint")
	}

	requestSeam := newV2068FixtureReplaySeam[v2068LifecycleOutcome]()
	appliedFactSeam := newV2068FixtureAppliedFactSeam[v2068LifecycleOutcome]()
	execute := func(key v2068FixtureReplayKey, fingerprint string) (v2068FixtureLayeredReplayResult, error) {
		var appliedResult v2068FixtureAppliedFactResult[v2068LifecycleOutcome]
		appliedCallbackRan := false
		requestResult, err := requestSeam.Execute(key, fingerprint, func() (v2068LifecycleOutcome, int, int, error) {
			appliedCallbackRan = true
			var applyErr error
			appliedResult, applyErr = appliedFactSeam.Execute(factKey, factCoordinates, func() (v2068LifecycleOutcome, int, error) {
				decision := decideCancellation(order, command)
				outcome, applied, reduceErr := v2068DecisionOutcome(
					order,
					decision,
					command.Meta.OccurredAt,
					v2068CancellationTimeline(),
					v2068CancellationEffects(order),
				)
				return outcome, len(applied), reduceErr
			})
			if applyErr != nil {
				return v2068LifecycleOutcome{}, 0, 0, applyErr
			}
			return appliedResult.Value, appliedResult.RecordedEffects, appliedResult.NewEffects, nil
		})
		if err != nil {
			return v2068FixtureLayeredReplayResult{}, err
		}
		if requestResult.Replayed {
			return v2068FixtureLayeredReplayResult{
				Value:           requestResult.Value,
				RequestReplayed: true,
				RecordedEffects: requestResult.RecordedEffects,
			}, nil
		}
		if !appliedCallbackRan {
			return v2068FixtureLayeredReplayResult{}, fmt.Errorf("new cancellation request did not inspect the applied fact")
		}
		if appliedResult.RecordedEffects <= 0 || requestResult.RecordedEffects != appliedResult.RecordedEffects {
			return v2068FixtureLayeredReplayResult{}, fmt.Errorf("cancellation fact did not record effects")
		}
		return v2068FixtureLayeredReplayResult{
			Value:           requestResult.Value,
			FactReplayed:    appliedResult.Replayed,
			RecordedEffects: requestResult.RecordedEffects,
			NewEffects:      requestResult.NewEffects,
		}, nil
	}

	var layers v2068FixtureCancellationReplayLayers
	if layers.RequestAInitial, err = execute(requestA, fixture.Facts.RequestFingerprint); err != nil {
		return v2068FixtureCancellationReplayLayers{}, fmt.Errorf("apply request A: %w", err)
	}
	if layers.RequestAReplay, err = execute(requestA, fixture.Facts.RequestFingerprint); err != nil {
		return v2068FixtureCancellationReplayLayers{}, fmt.Errorf("replay request A: %w", err)
	}
	if layers.RequestBInitial, err = execute(requestB, requestBFingerprint); err != nil {
		return v2068FixtureCancellationReplayLayers{}, fmt.Errorf("apply request B: %w", err)
	}
	if layers.RequestBReplay, err = execute(requestB, requestBFingerprint); err != nil {
		return v2068FixtureCancellationReplayLayers{}, fmt.Errorf("replay request B: %w", err)
	}
	return layers, nil
}

func evaluateV2068Cancellation(
	fixture v2068ExpandedFixture[fixtureLifecycleCase],
	order orderlifecycle.OrderFacts,
	deciders v2068LifecycleDeciders,
) (v2068LifecycleOutcome, error) {
	if fixture.Name == "cancel_release_replay" {
		order.State = orderlifecycle.StateScheduled
		order.WindowBooked = true
	}
	command := orderlifecycle.CancellationCommand{
		Meta: v2068FactMetadata(fixture, order, fixture.Facts.SourceFactID, order.Version, fixture.Facts.FactOccurredAt, false),
		Guards: orderlifecycle.Guards{
			CustomerCancelEnabled: true,
			ReorderEnabled:        fixture.ReorderEnabled,
		},
	}
	if fixture.Name == "cancel_release_replay" {
		requestB := v2068FixtureReplayKey{
			TenantID:            fixture.Facts.TenantID,
			Scope:               fixture.Facts.IdempotencyScope,
			IdempotencyIdentity: "sha256:" + strings.Repeat("d", 64),
		}
		layers, err := evaluateV2068CancellationReplayLayers(
			fixture,
			requestB,
			fixture.Facts.RequestFingerprint,
			deciders.DecideCancellation,
		)
		if err != nil {
			return v2068LifecycleOutcome{}, err
		}
		if layers.RequestAInitial.NewEffects <= 0 ||
			!layers.RequestAReplay.RequestReplayed || layers.RequestAReplay.NewEffects != 0 ||
			layers.RequestBInitial.RequestReplayed || !layers.RequestBInitial.FactReplayed || layers.RequestBInitial.NewEffects != 0 ||
			!layers.RequestBReplay.RequestReplayed || layers.RequestBReplay.NewEffects != 0 {
			return v2068LifecycleOutcome{}, fmt.Errorf("cancellation replay layers did not preserve request/fact semantics")
		}
		outcome := layers.RequestBReplay.Value
		outcome.release = layers.RequestBReplay.NewEffects > 0 && outcome.release
		return outcome, nil
	}
	decision := deciders.DecideCancellation(order, command)
	expectedEffects := v2068CancellationEffects(order)
	expectedTimeline := v2068CancellationTimeline()
	if fixture.Name == "cancellation_window_closed_rejected" {
		expectedEffects = nil
		expectedTimeline = nil
	}
	outcome, _, err := v2068DecisionOutcome(order, decision, command.Meta.OccurredAt, expectedTimeline, expectedEffects)
	return outcome, err
}

func evaluateV2068Payment(
	fixture v2068ExpandedFixture[fixtureLifecycleCase],
	order orderlifecycle.OrderFacts,
	deciders v2068LifecycleDeciders,
) (v2068LifecycleOutcome, error) {
	command := orderlifecycle.PaymentCommand{
		Meta: v2068FactMetadata(
			fixture,
			order,
			fixture.Facts.SourceFactID,
			order.Version,
			fixture.Facts.FactOccurredAt,
			fixture.LifecycleFact == "payment_capture",
		),
	}
	if fixture.LifecycleFact == "payment_expired" {
		command.Kind = orderlifecycle.PaymentExpire
	} else {
		command.Kind = orderlifecycle.PaymentApplyFact
		command.Meta.ExpectedOrderVersion = fixture.Facts.ExpectedOrderVersion
		command.Fact = &orderlifecycle.PaymentFact{
			Kind:        orderlifecycle.PaymentCaptureVerified,
			AmountPaise: order.FrozenTotalPaise,
		}
	}
	decision := deciders.DecidePayment(order, command)
	expectedEffects := []orderlifecycle.Effect(nil)
	expectedTimeline := []orderlifecycle.StateTransition(nil)
	if fixture.LifecycleFact == "payment_expired" {
		expectedEffects = v2068ReleaseCommitmentEffects(order)
		expectedTimeline = []orderlifecycle.StateTransition{{
			Previous: orderlifecycle.StateAwaitingPayment,
			Next:     orderlifecycle.StatePaymentExpired,
			Reason:   "payment.expired",
		}}
	}
	outcome, _, err := v2068DecisionOutcome(order, decision, command.Meta.OccurredAt, expectedTimeline, expectedEffects)
	return outcome, err
}

func evaluateV2068Picking(
	fixture v2068ExpandedFixture[fixtureLifecycleCase],
	order orderlifecycle.OrderFacts,
	deciders v2068LifecycleDeciders,
) (v2068LifecycleOutcome, error) {
	if fixture.LifecycleFact == "line_picked" {
		prepareMeta := v2068FactMetadata(
			fixture,
			order,
			fixture.Facts.SourceFactID+":picker_claimed",
			order.Version,
			fixture.Facts.FactOccurredAt.Add(-time.Second),
			false,
		)
		prepare := deciders.DecidePicking(order, orderlifecycle.PickingCommand{
			Meta: prepareMeta,
			Fact: orderlifecycle.PickingFact{Kind: orderlifecycle.PickingPickerClaimed},
		})
		var err error
		order, _, err = reduceV2068LifecycleDecision(
			order,
			prepare,
			prepareMeta.OccurredAt,
			[]orderlifecycle.StateTransition{{
				Previous: orderlifecycle.StateScheduled,
				Next:     orderlifecycle.StatePicking,
				Reason:   "picker.claimed",
			}},
			nil,
		)
		if err != nil {
			return v2068LifecycleOutcome{}, fmt.Errorf("reduce picker-claim preparation: %w", err)
		}
	}
	kind := orderlifecycle.PickingLinePicked
	if fixture.LifecycleFact != "line_picked" {
		kind = orderlifecycle.PickingLineUnavailable
	}
	meta := v2068FactMetadata(fixture, order, fixture.Facts.SourceFactID, order.Version, fixture.Facts.FactOccurredAt, false)
	decision := deciders.DecidePicking(order, orderlifecycle.PickingCommand{
		Meta: meta,
		Fact: orderlifecycle.PickingFact{
			Kind:     kind,
			LineID:   fixture.Facts.LineID,
			Revision: fixture.Facts.LineRevision,
		},
	})
	expectedEffects := v2068PickingEffects(fixture, order, meta.OccurredAt)
	expectedTimeline := []orderlifecycle.StateTransition(nil)
	if fixture.Name == "all_unavailable_cancels" {
		expectedTimeline = []orderlifecycle.StateTransition{{
			Previous: orderlifecycle.StatePicking,
			Next:     orderlifecycle.StateUnableToFulfil,
			Reason:   "picker.all_lines_unavailable",
		}}
	}
	outcome, _, err := v2068DecisionOutcome(order, decision, meta.OccurredAt, expectedTimeline, expectedEffects)
	return outcome, err
}

func evaluateV2068Fulfilment(
	fixture v2068ExpandedFixture[fixtureLifecycleCase],
	order orderlifecycle.OrderFacts,
	deciders v2068LifecycleDeciders,
) (v2068LifecycleOutcome, error) {
	if fixture.Name == "delivery_completion_consumption" {
		prepareMeta := v2068FactMetadata(
			fixture,
			order,
			fixture.Facts.SourceFactID+":cod_collected",
			order.Version,
			fixture.Facts.FactOccurredAt.Add(-time.Second),
			false,
		)
		prepare := deciders.DecideFulfilment(order, orderlifecycle.FulfilmentCommand{
			Meta:     prepareMeta,
			Delivery: &orderlifecycle.DeliveryFact{Kind: orderlifecycle.DeliveryCODCollected},
		})
		var err error
		order, _, err = reduceV2068LifecycleDecision(
			order,
			prepare,
			prepareMeta.OccurredAt,
			nil,
			[]orderlifecycle.Effect{{
				Kind:       orderlifecycle.EffectSetCODCollectedAt,
				OccurredAt: prepareMeta.OccurredAt,
			}},
		)
		if err != nil {
			return v2068LifecycleOutcome{}, fmt.Errorf("reduce COD-collection preparation: %w", err)
		}
	}
	meta := v2068FactMetadata(fixture, order, fixture.Facts.SourceFactID, order.Version, fixture.Facts.FactOccurredAt, false)
	decision := deciders.DecideFulfilment(order, orderlifecycle.FulfilmentCommand{
		Meta:     meta,
		Delivery: &orderlifecycle.DeliveryFact{Kind: orderlifecycle.DeliveryDelivered},
	})
	expectedEffects := []orderlifecycle.Effect(nil)
	expectedTimeline := []orderlifecycle.StateTransition(nil)
	if fixture.Name == "delivery_completion_consumption" {
		expectedEffects = []orderlifecycle.Effect{{
			Kind:           orderlifecycle.EffectEmitCompletionFact,
			CompletionKind: "order.delivered",
		}}
		expectedTimeline = []orderlifecycle.StateTransition{{
			Previous: orderlifecycle.StateOutForDelivery,
			Next:     orderlifecycle.StateDelivered,
			Reason:   "rider.delivered",
		}}
	}
	outcome, _, err := v2068DecisionOutcome(order, decision, meta.OccurredAt, expectedTimeline, expectedEffects)
	return outcome, err
}

func evaluateV2068Reorder(
	fixture v2068ExpandedFixture[fixtureLifecycleCase],
	order orderlifecycle.OrderFacts,
	deciders v2068LifecycleDeciders,
) (v2068LifecycleOutcome, error) {
	decision := deciders.EvaluateReorder(order, orderlifecycle.Guards{ReorderEnabled: fixture.ReorderEnabled})
	if decision.Allowed && (decision.RejectionCode != "" || decision.SourceOrderID != order.OrderID) {
		return v2068LifecycleOutcome{}, fmt.Errorf("invalid accepted reorder decision: %#v", decision)
	}
	if !decision.Allowed && (decision.RejectionCode == "" || decision.SourceOrderID != "") {
		return v2068LifecycleOutcome{}, fmt.Errorf("invalid rejected reorder decision: %#v", decision)
	}
	return v2068LifecycleOutcome{
		state:      "",
		projection: "cart",
		problem:    decision.RejectionCode,
	}, nil
}

func v2068LifecycleOrder(fixture v2068ExpandedFixture[fixtureLifecycleCase]) (orderlifecycle.OrderFacts, error) {
	state, err := v2068OrderState(fixture.Facts.OrderState)
	if err != nil {
		return orderlifecycle.OrderFacts{}, err
	}
	paymentMode, err := v2068PaymentMode(fixture.Facts.PaymentMode)
	if err != nil {
		return orderlifecycle.OrderFacts{}, err
	}
	paymentState, err := v2068PaymentState(fixture.Facts.PaymentState)
	if err != nil {
		return orderlifecycle.OrderFacts{}, err
	}
	refundState, err := v2068RefundState(fixture.Facts.RefundState)
	if err != nil {
		return orderlifecycle.OrderFacts{}, err
	}
	fulfilmentMode, err := v2068FulfilmentMode(fixture.Facts.FulfilmentMode)
	if err != nil {
		return orderlifecycle.OrderFacts{}, err
	}
	lineState, err := v2068LineState(fixture.Facts.LineState)
	if err != nil {
		return orderlifecycle.OrderFacts{}, err
	}
	lineTotal, err := checkedMultiplyPaise(
		Paise(fixture.Facts.SellingPricePaise),
		Quantity(fixture.Facts.QuantityWholePacks),
	)
	if err != nil {
		return orderlifecycle.OrderFacts{}, fmt.Errorf("map fixture line total: %w", err)
	}

	lines := []orderlifecycle.LineFacts{{
		LineID:               fixture.Facts.LineID,
		ProductName:          fixture.Facts.DisplayName,
		Revision:             fixture.Facts.LineRevision,
		State:                lineState,
		Quantity:             fixture.Facts.QuantityWholePacks,
		FrozenUnitPricePaise: fixture.Facts.SellingPricePaise,
		FrozenLineTotalPaise: int64(lineTotal),
	}}
	if fixture.Name == "unavailable_releases" {
		lines[0].Quantity = 1
		lines[0].FrozenLineTotalPaise = fixture.Facts.SellingPricePaise
		lines = append(lines, orderlifecycle.LineFacts{
			LineID:               fixture.Facts.OtherLineID,
			ProductName:          fixture.Facts.DisplayName + " 2",
			Revision:             fixture.Facts.LineRevision,
			State:                orderlifecycle.LineStatePending,
			Quantity:             1,
			FrozenUnitPricePaise: fixture.Facts.SellingPricePaise,
			FrozenLineTotalPaise: fixture.Facts.SellingPricePaise,
		})
	}
	order := orderlifecycle.OrderFacts{
		OrderID:                fixture.Facts.OrderID,
		Version:                fixture.Facts.OrderVersion,
		State:                  state,
		PaymentMode:            paymentMode,
		PaymentState:           paymentState,
		RefundState:            refundState,
		FulfilmentMode:         fulfilmentMode,
		PickingReleaseAt:       fixture.Facts.PickingReleaseAt,
		PickerTaskExists:       fixture.Facts.PickerTaskExists,
		WindowBooked:           fixture.Facts.WindowIsBooked,
		FrozenTotalPaise:       fixture.Facts.FrozenTotalPaise,
		FrozenDeliveryFeePaise: fixture.Facts.ConfiguredFeePaise,
		AmountDuePaise:         fixture.Facts.AmountDuePaise,
		CapturedPaise:          fixture.Facts.CapturedPaise,
		AllocatedRefundPaise:   fixture.Facts.AllocatedRefundPaise,
		RefundedPaise:          fixture.Facts.RefundedPaise,
		Lines:                  lines,
	}
	if state == orderlifecycle.StateAwaitingPayment {
		expiresAt := fixture.Facts.Now
		order.ExpiresAt = &expiresAt
	}
	if fixture.LifecycleFact == "customer_cancel_after_first_pick" {
		firstPickedAt := fixture.Facts.FactOccurredAt.Add(-time.Second)
		order.FirstPickedAt = &firstPickedAt
	}
	if err := order.Validate(); err != nil {
		return orderlifecycle.OrderFacts{}, fmt.Errorf("map fixture order: %w", err)
	}
	return order, nil
}

func v2068FactMetadata(
	fixture v2068ExpandedFixture[fixtureLifecycleCase],
	order orderlifecycle.OrderFacts,
	factID string,
	expectedVersion uint64,
	occurredAt time.Time,
	verified bool,
) orderlifecycle.FactMetadata {
	meta := orderlifecycle.FactMetadata{
		FactID:               factID,
		Producer:             fixture.Facts.Producer,
		SourceAggregateID:    fixture.Facts.SourceAggregateID,
		SourceVersion:        fixture.Facts.SourceVersion,
		ExpectedOrderVersion: expectedVersion,
		OccurredAt:           occurredAt,
		ActorKind:            fixture.Facts.ActorKind,
		ActorIDDigest:        fixture.Facts.ActorIDDigest,
		ReasonCode:           fixture.Facts.ReasonCode,
	}
	if verified {
		meta.VerifiedAt = fixture.Facts.FactVerifiedAt
	}
	return meta
}

func v2068DecisionOutcome(
	order orderlifecycle.OrderFacts,
	decision orderlifecycle.Decision,
	occurredAt time.Time,
	expectedTimeline []orderlifecycle.StateTransition,
	expectedEffects []orderlifecycle.Effect,
) (v2068LifecycleOutcome, []orderlifecycle.Effect, error) {
	next, applied, err := reduceV2068LifecycleDecision(order, decision, occurredAt, expectedTimeline, expectedEffects)
	if err != nil {
		return v2068LifecycleOutcome{}, nil, err
	}
	outcome, err := v2068OrderOutcome(next, decision.RejectionCode, applied)
	return outcome, applied, err
}

func v2068OrderOutcome(
	order orderlifecycle.OrderFacts,
	problem string,
	applied []orderlifecycle.Effect,
) (v2068LifecycleOutcome, error) {
	projection := orderlifecycle.ProjectCustomer(order, orderlifecycle.Guards{
		CustomerCancelEnabled: true,
		ReorderEnabled:        true,
	})
	if projection.OrderID != order.OrderID || projection.Version != order.Version || projection.Status == "" {
		return v2068LifecycleOutcome{}, fmt.Errorf("V2-003 customer projection failed for state %q", order.State)
	}
	return v2068LifecycleOutcome{
		state:      string(order.State),
		release:    v2068EffectsReleaseStock(applied),
		projection: "order",
		problem:    problem,
	}, nil
}

func reduceV2068LifecycleDecision(
	order orderlifecycle.OrderFacts,
	decision orderlifecycle.Decision,
	occurredAt time.Time,
	expectedTimeline []orderlifecycle.StateTransition,
	expectedEffects []orderlifecycle.Effect,
) (orderlifecycle.OrderFacts, []orderlifecycle.Effect, error) {
	if err := decision.Validate(); err != nil {
		return orderlifecycle.OrderFacts{}, nil, fmt.Errorf("validate V2-003 decision: %w", err)
	}
	if len(decision.Effects) != len(expectedEffects) {
		return orderlifecycle.OrderFacts{}, nil, fmt.Errorf(
			"V2-003 decision returned %d effects, want %d",
			len(decision.Effects),
			len(expectedEffects),
		)
	}
	for i := range expectedEffects {
		if !reflect.DeepEqual(decision.Effects[i], expectedEffects[i]) {
			return orderlifecycle.OrderFacts{}, nil, fmt.Errorf(
				"V2-003 effect %d = %#v, want %#v",
				i,
				decision.Effects[i],
				expectedEffects[i],
			)
		}
	}
	if len(decision.Timeline) != len(expectedTimeline) {
		return orderlifecycle.OrderFacts{}, nil, fmt.Errorf(
			"V2-003 decision returned %d timeline transitions, want %d",
			len(decision.Timeline),
			len(expectedTimeline),
		)
	}
	for i := range expectedTimeline {
		if !reflect.DeepEqual(decision.Timeline[i], expectedTimeline[i]) {
			return orderlifecycle.OrderFacts{}, nil, fmt.Errorf(
				"V2-003 timeline transition %d = %#v, want %#v",
				i,
				decision.Timeline[i],
				expectedTimeline[i],
			)
		}
	}
	if !decision.Accepted {
		return order, nil, nil
	}
	if decision.NextState != "" {
		order.State = decision.NextState
	}
	for _, transition := range decision.Timeline {
		order.Timeline = append(order.Timeline, orderlifecycle.StatusEventFacts{
			OccurredAt: occurredAt,
			Previous:   transition.Previous,
			Next:       transition.Next,
			Reason:     transition.Reason,
		})
	}
	applied := make([]orderlifecycle.Effect, 0, len(decision.Effects))
	for _, effect := range decision.Effects {
		switch effect.Kind {
		case orderlifecycle.EffectSetLineState:
			found := false
			for i := range order.Lines {
				if order.Lines[i].LineID == effect.LineID && order.Lines[i].Revision == effect.LineRevision {
					order.Lines[i].State = effect.LineState
					found = true
				}
			}
			if !found {
				return orderlifecycle.OrderFacts{}, nil, fmt.Errorf("line-state effect references unknown line %q revision %d", effect.LineID, effect.LineRevision)
			}
		case orderlifecycle.EffectSetPaymentState:
			order.PaymentState = effect.PaymentState
		case orderlifecycle.EffectSetRefundState:
			order.RefundState = effect.RefundState
			order.RefundedPaise = effect.RefundedPaise
		case orderlifecycle.EffectSetCapturedPaise:
			order.CapturedPaise = effect.AmountPaise
		case orderlifecycle.EffectSetFirstPickedAt:
			value := effect.OccurredAt
			order.FirstPickedAt = &value
		case orderlifecycle.EffectSetCODCollectedAt:
			value := effect.OccurredAt
			order.CODCollectedAt = &value
		case orderlifecycle.EffectSetPickupPaymentReceived:
			value := effect.OccurredAt
			order.PickupPaymentReceivedAt = &value
		case orderlifecycle.EffectReleaseWindow:
			order.WindowBooked = false
		case orderlifecycle.EffectCancelPickingTask:
			order.PickerTaskExists = false
		case orderlifecycle.EffectDecreaseAmountDue:
			if effect.AmountPaise > order.AmountDuePaise {
				return orderlifecycle.OrderFacts{}, nil, fmt.Errorf("amount-due effect exceeds remaining amount")
			}
			order.AmountDuePaise -= effect.AmountPaise
		case orderlifecycle.EffectConsumeStockLine,
			orderlifecycle.EffectReleaseStockLine,
			orderlifecycle.EffectReleaseAllStock,
			orderlifecycle.EffectSetListingAvailabilityZero,
			orderlifecycle.EffectRequestRefundIntent,
			orderlifecycle.EffectEmitCompletionFact:
		default:
			return orderlifecycle.OrderFacts{}, nil, fmt.Errorf("unsupported V2-003 effect %q", effect.Kind)
		}
		applied = append(applied, effect)
	}
	order.Version++
	if err := order.Validate(); err != nil {
		return orderlifecycle.OrderFacts{}, nil, fmt.Errorf("reduce V2-003 decision: %w", err)
	}
	return order, applied, nil
}

func v2068EffectsReleaseStock(effects []orderlifecycle.Effect) bool {
	for _, effect := range effects {
		if effect.Kind == orderlifecycle.EffectReleaseAllStock || effect.Kind == orderlifecycle.EffectReleaseStockLine {
			return true
		}
	}
	return false
}

func v2068ReleaseCommitmentEffects(order orderlifecycle.OrderFacts) []orderlifecycle.Effect {
	effects := []orderlifecycle.Effect{{Kind: orderlifecycle.EffectReleaseAllStock}}
	if order.WindowBooked {
		effects = append(effects, orderlifecycle.Effect{Kind: orderlifecycle.EffectReleaseWindow})
	}
	if order.PickerTaskExists {
		effects = append(effects, orderlifecycle.Effect{Kind: orderlifecycle.EffectCancelPickingTask})
	}
	return effects
}

func v2068CancellationTimeline() []orderlifecycle.StateTransition {
	return []orderlifecycle.StateTransition{{
		Previous: orderlifecycle.StateScheduled,
		Next:     orderlifecycle.StateCancelled,
		Reason:   "customer.cancelled",
	}}
}

func v2068CancellationEffects(order orderlifecycle.OrderFacts) []orderlifecycle.Effect {
	effects := v2068ReleaseCommitmentEffects(order)
	if order.PaymentMode == orderlifecycle.PaymentModeRazorpay &&
		order.PaymentState == orderlifecycle.PaymentStateCaptured && order.CapturedPaise > 0 {
		effects = append(effects, orderlifecycle.Effect{
			Kind:          orderlifecycle.EffectRequestRefundIntent,
			RefundTrigger: "customer_cancel_before_first_picked",
		})
	}
	if (order.PaymentMode == orderlifecycle.PaymentModeCOD || order.PaymentMode == orderlifecycle.PaymentModePayAtPickup) &&
		order.AmountDuePaise > 0 {
		effects = append(effects, orderlifecycle.Effect{
			Kind:        orderlifecycle.EffectDecreaseAmountDue,
			AmountPaise: order.AmountDuePaise,
		})
	}
	return effects
}

func v2068PickingEffects(
	fixture v2068ExpandedFixture[fixtureLifecycleCase],
	order orderlifecycle.OrderFacts,
	occurredAt time.Time,
) []orderlifecycle.Effect {
	line, found := v2068LifecycleLine(order, fixture.Facts.LineID, fixture.Facts.LineRevision)
	if !found {
		return nil
	}
	switch fixture.Name {
	case "picked_consumes":
		return []orderlifecycle.Effect{
			{Kind: orderlifecycle.EffectSetLineState, LineID: line.LineID, LineRevision: line.Revision, LineState: orderlifecycle.LineStatePicked},
			{Kind: orderlifecycle.EffectConsumeStockLine, LineID: line.LineID, LineRevision: line.Revision},
			{Kind: orderlifecycle.EffectSetFirstPickedAt, OccurredAt: occurredAt},
		}
	case "unavailable_releases":
		return []orderlifecycle.Effect{
			{Kind: orderlifecycle.EffectSetLineState, LineID: line.LineID, LineRevision: line.Revision, LineState: orderlifecycle.LineStateUnavailable},
			{Kind: orderlifecycle.EffectReleaseStockLine, LineID: line.LineID, LineRevision: line.Revision},
			{Kind: orderlifecycle.EffectSetListingAvailabilityZero, LineID: line.LineID, LineRevision: line.Revision},
			{Kind: orderlifecycle.EffectDecreaseAmountDue, AmountPaise: line.FrozenLineTotalPaise},
		}
	case "all_unavailable_cancels":
		effects := []orderlifecycle.Effect{
			{Kind: orderlifecycle.EffectSetLineState, LineID: line.LineID, LineRevision: line.Revision, LineState: orderlifecycle.LineStateUnavailable},
			{Kind: orderlifecycle.EffectReleaseStockLine, LineID: line.LineID, LineRevision: line.Revision},
			{Kind: orderlifecycle.EffectSetListingAvailabilityZero, LineID: line.LineID, LineRevision: line.Revision},
		}
		if order.WindowBooked {
			effects = append(effects, orderlifecycle.Effect{Kind: orderlifecycle.EffectReleaseWindow})
		}
		if order.PickerTaskExists {
			effects = append(effects, orderlifecycle.Effect{Kind: orderlifecycle.EffectCancelPickingTask})
		}
		return append(effects, orderlifecycle.Effect{
			Kind:        orderlifecycle.EffectDecreaseAmountDue,
			AmountPaise: order.AmountDuePaise,
		})
	default:
		return nil
	}
}

func v2068LifecycleLine(order orderlifecycle.OrderFacts, lineID string, revision uint64) (orderlifecycle.LineFacts, bool) {
	for _, line := range order.Lines {
		if line.LineID == lineID && line.Revision == revision {
			return line, true
		}
	}
	return orderlifecycle.LineFacts{}, false
}

func v2068OrderState(value string) (orderlifecycle.OrderState, error) {
	switch value {
	case "awaiting_payment":
		return orderlifecycle.StateAwaitingPayment, nil
	case "scheduled":
		return orderlifecycle.StateScheduled, nil
	case "picking":
		return orderlifecycle.StatePicking, nil
	case "out_for_delivery":
		return orderlifecycle.StateOutForDelivery, nil
	case "delivered":
		return orderlifecycle.StateDelivered, nil
	case "cancelled":
		return orderlifecycle.StateCancelled, nil
	default:
		return "", fmt.Errorf("unknown fixture order state %q", value)
	}
}

func v2068PaymentMode(value string) (orderlifecycle.PaymentMode, error) {
	switch value {
	case "razorpay":
		return orderlifecycle.PaymentModeRazorpay, nil
	case "cod":
		return orderlifecycle.PaymentModeCOD, nil
	case "pay_at_pickup":
		return orderlifecycle.PaymentModePayAtPickup, nil
	default:
		return "", fmt.Errorf("unknown fixture payment mode %q", value)
	}
}

func v2068PaymentState(value string) (orderlifecycle.PaymentState, error) {
	switch value {
	case "not_required":
		return orderlifecycle.PaymentStateNotRequired, nil
	case "awaiting_capture":
		return orderlifecycle.PaymentStateAwaitingCapture, nil
	case "captured":
		return orderlifecycle.PaymentStateCaptured, nil
	case "failed":
		return orderlifecycle.PaymentStateFailed, nil
	default:
		return "", fmt.Errorf("unknown fixture payment state %q", value)
	}
}

func v2068RefundState(value string) (orderlifecycle.RefundState, error) {
	switch value {
	case "none":
		return orderlifecycle.RefundStateNone, nil
	case "refund_pending":
		return orderlifecycle.RefundStatePending, nil
	case "refunded":
		return orderlifecycle.RefundStateRefunded, nil
	case "refund_failed":
		return orderlifecycle.RefundStateFailed, nil
	default:
		return "", fmt.Errorf("unknown fixture refund state %q", value)
	}
}

func v2068FulfilmentMode(value string) (orderlifecycle.FulfilmentMode, error) {
	switch value {
	case "delivery":
		return orderlifecycle.FulfilmentModeDelivery, nil
	case "pickup":
		return orderlifecycle.FulfilmentModePickup, nil
	default:
		return "", fmt.Errorf("unknown fixture fulfilment mode %q", value)
	}
}

func v2068LineState(value string) (orderlifecycle.LineState, error) {
	switch value {
	case "pending":
		return orderlifecycle.LineStatePending, nil
	case "picked":
		return orderlifecycle.LineStatePicked, nil
	case "unavailable":
		return orderlifecycle.LineStateUnavailable, nil
	default:
		return "", fmt.Errorf("unknown fixture line state %q", value)
	}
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

func v2068RealLifecycleDeciders() v2068LifecycleDeciders {
	return v2068LifecycleDeciders{
		DecideCancellation: orderlifecycle.DecideCancellation,
		DecidePayment:      orderlifecycle.DecidePayment,
		DecidePicking:      orderlifecycle.DecidePicking,
		DecideFulfilment:   orderlifecycle.DecideFulfilment,
		EvaluateReorder:    orderlifecycle.EvaluateReorder,
	}
}

func withoutV2068Effect(effects []orderlifecycle.Effect, forbidden orderlifecycle.EffectKind) []orderlifecycle.Effect {
	filtered := make([]orderlifecycle.Effect, 0, len(effects))
	for _, effect := range effects {
		if effect.Kind != forbidden {
			filtered = append(filtered, effect)
		}
	}
	return filtered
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
