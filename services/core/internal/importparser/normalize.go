package importparser

import (
	"math/big"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	moneyPattern    = regexp.MustCompile(`^[0-9]+(?:\.[0-9]{1,2})?$`)
	quantityPattern = regexp.MustCompile(`^-?[0-9]+(?:\.[0-9]{1,3})?$`)
	absentValues    = map[string]struct{}{"": {}, "-": {}, "--": {}, "n/a": {}, "na": {}, "null": {}}
)

func NormalizeText(raw string) (string, bool) {
	value := norm.NFC.String(raw)
	value = strings.Map(func(character rune) rune {
		if unicode.IsControl(character) && !unicode.IsSpace(character) {
			return -1
		}
		return character
	}, value)
	value = strings.Join(strings.Fields(value), " ")
	if _, absent := absentValues[strings.ToLower(value)]; absent {
		return "", false
	}
	return value, true
}

func NormalizeMoneyPaise(raw string) (*string, error) {
	value, present := NormalizeText(raw)
	if !present {
		return nil, nil
	}
	if !moneyPattern.MatchString(value) {
		return nil, NormalizationError{Candidate: CandidateSellingPricePaise, Reason: "invalid_money"}
	}
	parts := strings.SplitN(value, ".", 2)
	rupees, ok := new(big.Int).SetString(parts[0], 10)
	if !ok {
		return nil, NormalizationError{Candidate: CandidateSellingPricePaise, Reason: "invalid_money"}
	}
	paise := new(big.Int).Mul(rupees, big.NewInt(100))
	if len(parts) == 2 {
		fraction := parts[1]
		if len(fraction) == 1 {
			fraction += "0"
		}
		fractionPaise, ok := new(big.Int).SetString(fraction, 10)
		if !ok {
			return nil, NormalizationError{Candidate: CandidateSellingPricePaise, Reason: "invalid_money"}
		}
		paise.Add(paise, fractionPaise)
	}
	result := paise.String()
	return &result, nil
}

func NormalizeQuantity(raw string) (*string, error) {
	value, present := NormalizeText(raw)
	if !present {
		return nil, nil
	}
	if !quantityPattern.MatchString(value) {
		return nil, NormalizationError{Candidate: CandidateStockQuantity, Reason: "invalid_quantity"}
	}
	negative := strings.HasPrefix(value, "-")
	unsigned := strings.TrimPrefix(value, "-")
	parts := strings.SplitN(unsigned, ".", 2)
	integer := strings.TrimLeft(parts[0], "0")
	if integer == "" {
		integer = "0"
	}
	fraction := ""
	if len(parts) == 2 {
		fraction = parts[1]
	}
	fraction += strings.Repeat("0", 3-len(fraction))
	if integer == "0" && fraction == "000" {
		negative = false
	}
	result := integer + "." + fraction
	if negative {
		result = "-" + result
	}
	return &result, nil
}

func NormalizeCandidate(candidate CandidateKey, sourceHeader, raw string) (AdvisoryCandidate, error) {
	if !validCandidateKey(candidate) {
		return AdvisoryCandidate{}, NormalizationError{Candidate: candidate, Reason: "unsupported_candidate"}
	}
	result := AdvisoryCandidate{Candidate: candidate, SourceHeader: sourceHeader}
	var err error
	switch candidate {
	case CandidateMRPPaise, CandidateSellingPricePaise:
		result.NormalizedValue, err = NormalizeMoneyPaise(raw)
		result.ReasonCode = ReasonMoneyPaiseV1
	case CandidateStockQuantity:
		result.NormalizedValue, err = NormalizeQuantity(raw)
		result.ReasonCode = ReasonQuantityFixedScaleV1
	default:
		value, present := NormalizeText(raw)
		if present {
			result.NormalizedValue = &value
		}
		result.ReasonCode = ReasonTextV1
	}
	if err != nil {
		return AdvisoryCandidate{}, NormalizationError{Candidate: candidate, Reason: normalizationFailureReason(candidate)}
	}
	if result.NormalizedValue == nil {
		result.ReasonCode = ReasonAbsentV1
	}
	return result, nil
}

func normalizationFailureReason(candidate CandidateKey) string {
	if candidate == CandidateStockQuantity {
		return "invalid_quantity"
	}
	return "invalid_money"
}
