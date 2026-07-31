package orderroot

import (
	"errors"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/zapna/core/internal/catalog"
)

type StockRebaseProblem string

const (
	StockRebaseInvalidQuantity       StockRebaseProblem = "stock.rebase_invalid_quantity"
	StockRebaseIncompleteProvenance  StockRebaseProblem = "stock.rebase_incomplete_provenance"
	StockRebaseAmbiguousObservation  StockRebaseProblem = "stock.rebase_ambiguous_observation"
	StockRebaseFutureObservation     StockRebaseProblem = "stock.rebase_future_observation"
	StockRebaseNonMonotonicSource    StockRebaseProblem = "stock.rebase_non_monotonic_source"
	StockRebaseFactConflict          StockRebaseProblem = "stock.rebase_fact_conflict"
	StockRebaseArithmeticOverflow    StockRebaseProblem = "stock.rebase_arithmetic_overflow"
	StockRebaseInvalidCurrentAccount StockRebaseProblem = "stock.rebase_invalid_current_account"
)

type StockRebaseError struct {
	Problem StockRebaseProblem
}

func (err *StockRebaseError) Error() string {
	return string(err.Problem)
}

func IsStockRebaseProblem(err error, problem StockRebaseProblem) bool {
	var rebaseErr *StockRebaseError
	return errors.As(err, &rebaseErr) && rebaseErr.Problem == problem
}

type StockSourceFact struct {
	ObservedAt           time.Time
	ObservationPrecision string
	ProvenanceKind       string
	ProvenanceHash       string
	FactID               string
	Version              int64
}

type CurrentStockSource struct {
	Known          bool
	ImportedOnHand string
	Fact           StockSourceFact
}

type StockRebaseInput struct {
	CurrentSource                             CurrentStockSource
	ImportedOnHand                            string
	ActiveUnfulfilledCommitments              string
	FulfilledConsumptionAfterSourceObservedAt string
	OnlineSuppressed                          bool
	AccountVersion                            int64
	ProjectionVersion                         int64
	Source                                    StockSourceFact
}

type StockRebaseDecision struct {
	ImportedOnHand                            int64
	ActiveUnfulfilledCommitments              int64
	FulfilledConsumptionAfterSourceObservedAt int64
	AvailableToSell                           int64
	ProjectedAvailableToSell                  int64
	ProjectedQuantity                         string
	ProjectedStockState                       string
	OnlineSuppressed                          bool
	Overcommitted                             bool
	Replay                                    bool
	AccountVersion                            int64
	ProjectionVersion                         int64
	Source                                    StockSourceFact
}

type StockConsumptionFact struct {
	OccurredAt time.Time
	Quantity   string
}

var (
	wholePackQuantityPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.000$`)
	stockSourceHashPattern   = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	stockSourceFactPattern   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9:._-]{0,255}$`)
)

func validStockObservationPrecision(precision string) bool {
	switch precision {
	case "date", "minute", "second", "instant":
		return true
	default:
		return false
	}
}

func DecideStockRebase(input StockRebaseInput, now time.Time) (StockRebaseDecision, error) {
	imported, err := parseWholePackQuantity(input.ImportedOnHand)
	if err != nil {
		return StockRebaseDecision{}, stockRebaseError(StockRebaseInvalidQuantity)
	}
	commitments, err := parseWholePackQuantity(input.ActiveUnfulfilledCommitments)
	if err != nil {
		return StockRebaseDecision{}, stockRebaseError(StockRebaseInvalidQuantity)
	}
	consumption, err := parseWholePackQuantity(input.FulfilledConsumptionAfterSourceObservedAt)
	if err != nil {
		return StockRebaseDecision{}, stockRebaseError(StockRebaseInvalidQuantity)
	}
	if input.AccountVersion <= 0 || input.ProjectionVersion <= 0 {
		return StockRebaseDecision{}, stockRebaseError(StockRebaseInvalidCurrentAccount)
	}
	if err := validateIncomingStockSourceFact(input.Source, now); err != nil {
		return StockRebaseDecision{}, err
	}

	currentImported := int64(0)
	if input.CurrentSource.Known {
		currentImported, err = parseWholePackQuantity(input.CurrentSource.ImportedOnHand)
		if err != nil {
			return StockRebaseDecision{}, stockRebaseError(StockRebaseInvalidCurrentAccount)
		}
		if err := validatePersistedStockSourceFact(input.CurrentSource.Fact, now); err != nil {
			return StockRebaseDecision{}, stockRebaseError(StockRebaseInvalidCurrentAccount)
		}
		if input.Source.FactID == input.CurrentSource.Fact.FactID {
			if imported != currentImported || !sameStockSourceFact(input.Source, input.CurrentSource.Fact) {
				return StockRebaseDecision{}, stockRebaseError(StockRebaseFactConflict)
			}
			return buildStockRebaseDecision(
				imported,
				commitments,
				consumption,
				input.OnlineSuppressed,
				input.AccountVersion,
				input.ProjectionVersion,
				input.Source,
				true,
			)
		}
		if input.Source.Version <= input.CurrentSource.Fact.Version ||
			input.Source.ObservedAt.Before(input.CurrentSource.Fact.ObservedAt) {
			return StockRebaseDecision{}, stockRebaseError(StockRebaseNonMonotonicSource)
		}
	} else {
		if input.CurrentSource.ImportedOnHand != "" &&
			input.CurrentSource.ImportedOnHand != "0.000" {
			return StockRebaseDecision{}, stockRebaseError(StockRebaseInvalidCurrentAccount)
		}
		if input.CurrentSource.Fact != (StockSourceFact{}) {
			return StockRebaseDecision{}, stockRebaseError(StockRebaseInvalidCurrentAccount)
		}
	}

	if commitments > math.MaxInt64-consumption {
		return StockRebaseDecision{}, stockRebaseError(StockRebaseArithmeticOverflow)
	}
	if input.AccountVersion == math.MaxInt64 || input.ProjectionVersion == math.MaxInt64 {
		return StockRebaseDecision{}, stockRebaseError(StockRebaseArithmeticOverflow)
	}
	return buildStockRebaseDecision(
		imported,
		commitments,
		consumption,
		input.OnlineSuppressed,
		input.AccountVersion+1,
		input.ProjectionVersion+1,
		input.Source,
		false,
	)
}

func buildStockRebaseDecision(
	imported int64,
	commitments int64,
	consumption int64,
	suppressed bool,
	accountVersion int64,
	projectionVersion int64,
	source StockSourceFact,
	replay bool,
) (StockRebaseDecision, error) {
	if commitments > math.MaxInt64-consumption {
		return StockRebaseDecision{}, stockRebaseError(StockRebaseArithmeticOverflow)
	}
	deductions := commitments + consumption
	raw := imported - deductions
	available := raw
	if available < 0 {
		available = 0
	}
	projected := available
	if suppressed {
		projected = 0
	}
	state := "out_of_stock"
	if suppressed {
		state = "paused"
	} else if projected > 0 {
		state = "in_stock"
	}
	return StockRebaseDecision{
		ImportedOnHand:                            imported,
		ActiveUnfulfilledCommitments:              commitments,
		FulfilledConsumptionAfterSourceObservedAt: consumption,
		AvailableToSell:                           available,
		ProjectedAvailableToSell:                  projected,
		ProjectedQuantity:                         formatWholePackQuantity(projected),
		ProjectedStockState:                       state,
		OnlineSuppressed:                          suppressed,
		Overcommitted:                             raw < 0,
		Replay:                                    replay,
		AccountVersion:                            accountVersion,
		ProjectionVersion:                         projectionVersion,
		Source:                                    source,
	}, nil
}

func validateIncomingStockSourceFact(fact StockSourceFact, now time.Time) error {
	if fact.ObservedAt.IsZero() ||
		!validStockObservationPrecision(fact.ObservationPrecision) ||
		fact.ObservedAt.Location() != time.UTC {
		return stockRebaseError(StockRebaseAmbiguousObservation)
	}
	return validatePersistedStockSourceFact(fact, now)
}

func validatePersistedStockSourceFact(fact StockSourceFact, now time.Time) error {
	if fact.ObservedAt.IsZero() || fact.ObservedAt.Location() != time.UTC {
		return stockRebaseError(StockRebaseAmbiguousObservation)
	}
	if fact.ObservedAt.After(now.UTC()) {
		return stockRebaseError(StockRebaseFutureObservation)
	}
	switch fact.ProvenanceKind {
	case "source_field", "source_export_metadata", "operator_attested":
	default:
		return stockRebaseError(StockRebaseIncompleteProvenance)
	}
	if !stockSourceHashPattern.MatchString(fact.ProvenanceHash) ||
		!stockSourceFactPattern.MatchString(fact.FactID) ||
		fact.Version <= 0 {
		return stockRebaseError(StockRebaseIncompleteProvenance)
	}
	return nil
}

func sameStockSourceFact(left, right StockSourceFact) bool {
	return left.ObservedAt.Equal(right.ObservedAt) &&
		left.ProvenanceKind == right.ProvenanceKind &&
		left.ProvenanceHash == right.ProvenanceHash &&
		left.FactID == right.FactID &&
		left.Version == right.Version
}

func parseWholePackQuantity(value string) (int64, error) {
	if _, err := catalog.ParseQuantity(value); err != nil {
		return 0, stockRebaseError(StockRebaseInvalidQuantity)
	}
	if !wholePackQuantityPattern.MatchString(value) {
		return 0, stockRebaseError(StockRebaseInvalidQuantity)
	}
	whole, _, _ := strings.Cut(value, ".")
	parsed, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, stockRebaseError(StockRebaseInvalidQuantity)
	}
	return parsed, nil
}

func SumConsumptionStrictlyAfter(
	observedAt time.Time,
	facts []StockConsumptionFact,
) (int64, error) {
	if observedAt.IsZero() {
		return 0, stockRebaseError(StockRebaseAmbiguousObservation)
	}
	total := int64(0)
	for _, fact := range facts {
		if fact.OccurredAt.IsZero() {
			return 0, stockRebaseError(StockRebaseAmbiguousObservation)
		}
		quantity, err := parseWholePackQuantity(fact.Quantity)
		if err != nil {
			return 0, err
		}
		if !fact.OccurredAt.After(observedAt) {
			continue
		}
		if total > math.MaxInt64-quantity {
			return 0, stockRebaseError(StockRebaseArithmeticOverflow)
		}
		total += quantity
	}
	return total, nil
}

func formatWholePackQuantity(value int64) string {
	return strconv.FormatInt(value, 10) + ".000"
}

func stockRebaseError(problem StockRebaseProblem) error {
	return &StockRebaseError{Problem: problem}
}
