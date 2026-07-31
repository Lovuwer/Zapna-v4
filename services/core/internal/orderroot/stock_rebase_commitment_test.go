package orderroot

import (
	"testing"
	"time"
)

func TestV2068CommitmentPreservation(t *testing.T) {
	now := time.Date(2026, 7, 31, 12, 0, 0, 0, time.UTC)
	observedAt := now.Add(-time.Hour)
	source := v2068SourceFact("apply:plan04-preservation", 2, observedAt)

	for _, testCase := range []struct {
		name        string
		imported    string
		commitments string
		consumption string
		suppressed  bool
		available   int64
		projected   int64
		state       string
		overcommit  bool
	}{
		{
			name:        "nonzero counters survive a higher import",
			imported:    "12.000",
			commitments: "3.000",
			consumption: "2.000",
			available:   7,
			projected:   7,
			state:       "in_stock",
		},
		{
			name:        "lower import clamps availability without cancelling commitments",
			imported:    "4.000",
			commitments: "5.000",
			consumption: "2.000",
			available:   0,
			projected:   0,
			state:       "out_of_stock",
			overcommit:  true,
		},
		{
			name:        "picker suppression survives an otherwise available import",
			imported:    "12.000",
			commitments: "3.000",
			consumption: "2.000",
			suppressed:  true,
			available:   7,
			projected:   0,
			state:       "paused",
		},
		{
			name:        "zero commitment lane remains exact",
			imported:    "4.000",
			commitments: "0.000",
			consumption: "0.000",
			available:   4,
			projected:   4,
			state:       "in_stock",
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			decision, err := DecideStockRebase(StockRebaseInput{
				ImportedOnHand:                            testCase.imported,
				ActiveUnfulfilledCommitments:              testCase.commitments,
				FulfilledConsumptionAfterSourceObservedAt: testCase.consumption,
				OnlineSuppressed:                          testCase.suppressed,
				AccountVersion:                            7,
				ProjectionVersion:                         11,
				Source:                                    source,
			}, now)
			if err != nil {
				t.Fatalf("decide preservation rebase: %v", err)
			}
			if decision.ActiveUnfulfilledCommitments != mustV2068Quantity(t, testCase.commitments) ||
				decision.FulfilledConsumptionAfterSourceObservedAt != mustV2068Quantity(t, testCase.consumption) {
				t.Fatalf(
					"rebase changed commitment counters: commitments=%d consumption=%d",
					decision.ActiveUnfulfilledCommitments,
					decision.FulfilledConsumptionAfterSourceObservedAt,
				)
			}
			if decision.AvailableToSell != testCase.available ||
				decision.ProjectedAvailableToSell != testCase.projected ||
				decision.ProjectedStockState != testCase.state ||
				decision.Overcommitted != testCase.overcommit ||
				decision.OnlineSuppressed != testCase.suppressed {
				t.Fatalf("preservation decision = %+v", decision)
			}
		})
	}

	t.Run("identical source replay preserves counters suppression and versions", func(t *testing.T) {
		input := StockRebaseInput{
			CurrentSource: CurrentStockSource{
				Known:          true,
				ImportedOnHand: "9.000",
				Fact:           source,
			},
			ImportedOnHand:                            "9.000",
			ActiveUnfulfilledCommitments:              "4.000",
			FulfilledConsumptionAfterSourceObservedAt: "1.000",
			OnlineSuppressed:                          true,
			AccountVersion:                            17,
			ProjectionVersion:                         19,
			Source:                                    source,
		}
		decision, err := DecideStockRebase(input, now)
		if err != nil {
			t.Fatalf("decide identical preservation replay: %v", err)
		}
		if !decision.Replay ||
			decision.AccountVersion != input.AccountVersion ||
			decision.ProjectionVersion != input.ProjectionVersion ||
			decision.ActiveUnfulfilledCommitments != 4 ||
			decision.FulfilledConsumptionAfterSourceObservedAt != 1 ||
			decision.ProjectedAvailableToSell != 0 ||
			!decision.OnlineSuppressed {
			t.Fatalf("replay did not preserve accepted state: %+v", decision)
		}
	})

	t.Run("consumption observation boundary is strict", func(t *testing.T) {
		for _, testCase := range []struct {
			name       string
			occurredAt time.Time
			want       int64
		}{
			{name: "before", occurredAt: observedAt.Add(-time.Nanosecond), want: 0},
			{name: "equal", occurredAt: observedAt, want: 0},
			{name: "after", occurredAt: observedAt.Add(time.Nanosecond), want: 3},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				total, err := SumConsumptionStrictlyAfter(observedAt, []StockConsumptionFact{{
					OccurredAt: testCase.occurredAt,
					Quantity:   "3.000",
				}})
				if err != nil {
					t.Fatalf("sum boundary consumption: %v", err)
				}
				if total != testCase.want {
					t.Fatalf("post-observation consumption = %d, want %d", total, testCase.want)
				}
			})
		}
	})

	t.Run("unknown bootstrap requires a provenance-valid apply", func(t *testing.T) {
		input := StockRebaseInput{
			ImportedOnHand:                            "4.000",
			ActiveUnfulfilledCommitments:              "0.000",
			FulfilledConsumptionAfterSourceObservedAt: "0.000",
			AccountVersion:                            1,
			ProjectionVersion:                         1,
			Source:                                    source,
		}
		invalid := input
		invalid.Source.ProvenanceHash = ""
		if _, err := DecideStockRebase(invalid, now); !IsStockRebaseProblem(err, StockRebaseIncompleteProvenance) {
			t.Fatalf("unknown bootstrap invalid provenance error = %v", err)
		}
		valid, err := DecideStockRebase(input, now)
		if err != nil {
			t.Fatalf("unknown bootstrap valid apply: %v", err)
		}
		if valid.Replay || valid.AvailableToSell != 4 || valid.Source != source {
			t.Fatalf("unknown bootstrap valid decision = %+v", valid)
		}
	})
}
