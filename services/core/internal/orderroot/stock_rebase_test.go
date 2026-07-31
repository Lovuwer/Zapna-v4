package orderroot

import (
	"encoding/json"
	"math"
	"os"
	"testing"
	"time"
)

var (
	v2068RebaseNow      = time.Date(2026, 7, 31, 10, 0, 0, 0, time.UTC)
	v2068RebaseObserved = time.Date(2026, 7, 31, 9, 0, 0, 0, time.UTC)
)

type v2068StockRebaseFixture struct {
	Name          string `json:"name"`
	Imported      string `json:"imported"`
	Commitments   string `json:"commitments"`
	Consumption   string `json:"consumption"`
	Suppressed    bool   `json:"suppressed"`
	Available     int64  `json:"available"`
	Projected     int64  `json:"projected"`
	Overcommitted bool   `json:"overcommitted"`
}

func TestV2068StockRebase(t *testing.T) {
	t.Run("fixtures", func(t *testing.T) {
		testV2068StockRebaseFixtures(t)
	})
	t.Run("replay conflict and monotonicity", func(t *testing.T) {
		testV2068StockRebaseReplayConflictAndMonotonicity(t)
	})
	t.Run("invalid facts", func(t *testing.T) {
		testV2068StockRebaseRejectsInvalidFacts(t)
	})
	t.Run("accepted normalized precisions", func(t *testing.T) {
		testV2068StockRebaseAcceptsNormalizedPrecisions(t)
	})
	t.Run("consumption boundary", func(t *testing.T) {
		testV2068StockConsumptionBoundary(t)
	})
}

func testV2068StockRebaseFixtures(t *testing.T) {
	content, err := os.ReadFile("testdata/v2_068_stock_rebase_cases.json")
	if err != nil {
		t.Fatalf("read V2-068 rebase fixtures: %v", err)
	}
	var fixtures []v2068StockRebaseFixture
	if err := json.Unmarshal(content, &fixtures); err != nil {
		t.Fatalf("decode V2-068 rebase fixtures: %v", err)
	}
	if len(fixtures) == 0 {
		t.Fatal("V2-068 rebase fixture inventory is empty")
	}
	for _, fixture := range fixtures {
		t.Run(fixture.Name, func(t *testing.T) {
			decision, err := DecideStockRebase(StockRebaseInput{
				ImportedOnHand:                            fixture.Imported,
				ActiveUnfulfilledCommitments:              fixture.Commitments,
				FulfilledConsumptionAfterSourceObservedAt: fixture.Consumption,
				OnlineSuppressed:                          fixture.Suppressed,
				AccountVersion:                            1,
				ProjectionVersion:                         3,
				Source:                                    v2068SourceFact("apply:fixture", 1, v2068RebaseObserved),
			}, v2068RebaseNow)
			if err != nil {
				t.Fatalf("decide stock rebase: %v", err)
			}
			if decision.AvailableToSell != fixture.Available ||
				decision.ProjectedAvailableToSell != fixture.Projected ||
				decision.Overcommitted != fixture.Overcommitted ||
				decision.ActiveUnfulfilledCommitments != mustV2068Quantity(t, fixture.Commitments) ||
				decision.FulfilledConsumptionAfterSourceObservedAt != mustV2068Quantity(t, fixture.Consumption) {
				t.Fatalf("decision = %+v, fixture = %+v", decision, fixture)
			}
			if fixture.Suppressed && decision.ProjectedStockState != "paused" {
				t.Fatalf("suppressed projection state = %q, want paused", decision.ProjectedStockState)
			}
		})
	}
}

func testV2068StockRebaseReplayConflictAndMonotonicity(t *testing.T) {
	current := v2068SourceFact("apply:stable", 4, v2068RebaseObserved)
	base := StockRebaseInput{
		CurrentSource: CurrentStockSource{
			Known:          true,
			ImportedOnHand: "8.000",
			Fact:           current,
		},
		ImportedOnHand:                            "8.000",
		ActiveUnfulfilledCommitments:              "2.000",
		FulfilledConsumptionAfterSourceObservedAt: "1.000",
		AccountVersion:                            7,
		ProjectionVersion:                         9,
		Source:                                    current,
	}
	replay, err := DecideStockRebase(base, v2068RebaseNow)
	if err != nil {
		t.Fatalf("identical replay: %v", err)
	}
	if !replay.Replay || replay.AccountVersion != 7 || replay.ProjectionVersion != 9 {
		t.Fatalf("replay changed versions: %+v", replay)
	}

	conflict := base
	conflict.ImportedOnHand = "9.000"
	if _, err := DecideStockRebase(conflict, v2068RebaseNow); !IsStockRebaseProblem(err, StockRebaseFactConflict) {
		t.Fatalf("conflicting fact error = %v", err)
	}

	stale := base
	stale.Source = v2068SourceFact("apply:new-id", 4, v2068RebaseObserved.Add(time.Minute))
	if _, err := DecideStockRebase(stale, v2068RebaseNow); !IsStockRebaseProblem(err, StockRebaseNonMonotonicSource) {
		t.Fatalf("non-monotonic source error = %v", err)
	}
}

func testV2068StockRebaseRejectsInvalidFacts(t *testing.T) {
	base := StockRebaseInput{
		ImportedOnHand:                            "8.000",
		ActiveUnfulfilledCommitments:              "2.000",
		FulfilledConsumptionAfterSourceObservedAt: "1.000",
		AccountVersion:                            1,
		ProjectionVersion:                         1,
		Source:                                    v2068SourceFact("apply:valid", 1, v2068RebaseObserved),
	}
	tests := []struct {
		name    string
		mutate  func(*StockRebaseInput)
		problem StockRebaseProblem
	}{
		{"fractional imported stock", func(input *StockRebaseInput) { input.ImportedOnHand = "8.125" }, StockRebaseInvalidQuantity},
		{"negative commitment", func(input *StockRebaseInput) { input.ActiveUnfulfilledCommitments = "-1.000" }, StockRebaseInvalidQuantity},
		{"incomplete provenance", func(input *StockRebaseInput) { input.Source.ProvenanceHash = "" }, StockRebaseIncompleteProvenance},
		{"ambiguous observation", func(input *StockRebaseInput) { input.Source.ObservationPrecision = "unknown" }, StockRebaseAmbiguousObservation},
		{"non UTC observation", func(input *StockRebaseInput) {
			input.Source.ObservedAt = input.Source.ObservedAt.In(time.FixedZone("IST", 19800))
		}, StockRebaseAmbiguousObservation},
		{"missing server receipt", func(input *StockRebaseInput) {
			input.Source.ServerReceivedAt = time.Time{}
		}, StockRebaseAmbiguousObservation},
		{"non UTC server receipt", func(input *StockRebaseInput) {
			input.Source.ServerReceivedAt = input.Source.ServerReceivedAt.In(time.FixedZone("IST", 19800))
		}, StockRebaseAmbiguousObservation},
		{"future observation", func(input *StockRebaseInput) { input.Source.ObservedAt = v2068RebaseNow.Add(time.Nanosecond) }, StockRebaseFutureObservation},
		{"observation after receipt", func(input *StockRebaseInput) {
			input.Source.ObservedAt = input.Source.ServerReceivedAt.Add(time.Nanosecond)
		}, StockRebaseFutureObservation},
		{"future server receipt", func(input *StockRebaseInput) {
			input.Source.ServerReceivedAt = v2068RebaseNow.Add(time.Nanosecond)
		}, StockRebaseFutureObservation},
		{"quantity representation overflow", func(input *StockRebaseInput) {
			input.ActiveUnfulfilledCommitments = "9223372036854775807.000"
		}, StockRebaseInvalidQuantity},
		{"account version overflow", func(input *StockRebaseInput) { input.AccountVersion = math.MaxInt64 }, StockRebaseArithmeticOverflow},
		{"unknown current source with imported stock", func(input *StockRebaseInput) {
			input.CurrentSource.ImportedOnHand = "1.000"
		}, StockRebaseInvalidCurrentAccount},
		{"unknown current source with populated fact", func(input *StockRebaseInput) {
			input.CurrentSource.Fact = v2068SourceFact("apply:stale", 100, v2068RebaseObserved.Add(-time.Hour))
		}, StockRebaseInvalidCurrentAccount},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			input := base
			testCase.mutate(&input)
			if _, err := DecideStockRebase(input, v2068RebaseNow); !IsStockRebaseProblem(err, testCase.problem) {
				t.Fatalf("error = %v, want %s", err, testCase.problem)
			}
		})
	}
}

func testV2068StockRebaseAcceptsNormalizedPrecisions(t *testing.T) {
	for _, precision := range []string{"date", "minute", "second", "instant"} {
		t.Run(precision, func(t *testing.T) {
			input := StockRebaseInput{
				ImportedOnHand:                            "8.000",
				ActiveUnfulfilledCommitments:              "2.000",
				FulfilledConsumptionAfterSourceObservedAt: "1.000",
				AccountVersion:                            1,
				ProjectionVersion:                         1,
				Source:                                    v2068SourceFact("apply:"+precision, 1, v2068RebaseObserved),
			}
			input.Source.ObservationPrecision = precision
			if _, err := DecideStockRebase(input, v2068RebaseNow); err != nil {
				t.Fatalf("normalized %s precision: %v", precision, err)
			}
		})
	}
}

func testV2068StockConsumptionBoundary(t *testing.T) {
	observedAt := v2068RebaseObserved
	total, err := SumConsumptionStrictlyAfter(observedAt, []StockConsumptionFact{
		{OccurredAt: observedAt.Add(-time.Nanosecond), Quantity: "2.000"},
		{OccurredAt: observedAt, Quantity: "3.000"},
		{OccurredAt: observedAt.Add(time.Nanosecond), Quantity: "4.000"},
	})
	if err != nil {
		t.Fatalf("sum post-observation consumption: %v", err)
	}
	if total != 4 {
		t.Fatalf("post-observation consumption = %d, want 4", total)
	}
	overflowFacts := make([]StockConsumptionFact, 1001)
	for index := range overflowFacts {
		overflowFacts[index] = StockConsumptionFact{
			OccurredAt: observedAt.Add(time.Nanosecond),
			Quantity:   "9223372036854775.000",
		}
	}
	if _, err := SumConsumptionStrictlyAfter(observedAt, overflowFacts); !IsStockRebaseProblem(err, StockRebaseArithmeticOverflow) {
		t.Fatalf("consumption overflow error = %v", err)
	}
}

func v2068SourceFact(id string, version int64, observedAt time.Time) StockSourceFact {
	return StockSourceFact{
		ObservedAt:           observedAt,
		ServerReceivedAt:     observedAt.Add(30 * time.Minute),
		ObservationPrecision: "instant",
		ProvenanceKind:       "source_field",
		ProvenanceHash:       "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		FactID:               id,
		Version:              version,
	}
}

func mustV2068Quantity(t *testing.T, value string) int64 {
	t.Helper()
	quantity, err := parseWholePackQuantity(value)
	if err != nil {
		t.Fatalf("parse fixture quantity %q: %v", value, err)
	}
	return quantity
}
