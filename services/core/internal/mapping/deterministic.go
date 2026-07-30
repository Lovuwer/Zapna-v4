package mapping

import (
	"errors"
	"sort"

	"github.com/zapna/core/internal/importparser"
)

const DeterministicRulesVersionV1 = "v2-035-deterministic-v1"

type ReasonCode string

const (
	ReasonHeaderExact             ReasonCode = "header_dictionary_exact_v1"
	ReasonHeaderAmbiguous         ReasonCode = "header_dictionary_ambiguous_v1"
	ReasonFreshProduceMRPOptional ReasonCode = "fresh_produce_mrp_optional_v1"
	ReasonNormalizedCandidate     ReasonCode = "normalized_candidate_v1"
	ReasonParserWarning           ReasonCode = "parser_warning_v1"
	ReasonProviderHeaderMatch     ReasonCode = "provider_header_match_v1"
	ReasonProviderHeaderAmbiguous ReasonCode = "provider_header_ambiguous_v1"
	ReasonProviderRowSuspicious   ReasonCode = "provider_row_suspicious_v1"
	ReasonProviderNormalizedValue ReasonCode = "provider_normalized_value_v1"
)

func DeterministicSuggestions(input DeterministicInput) ([]Suggestion, error) {
	if input.parseRunID == "" || input.sampleHash == "" || input.inputSnapshotHash == "" {
		return nil, ErrInvalidSuggestion
	}
	if _, err := RequirementsFor(input.importKind); err != nil {
		return nil, err
	}
	seenRefs := make(map[string]struct{}, len(input.columns))
	result := make([]Suggestion, 0, len(input.columns))
	for _, column := range input.columns {
		if column.SourceRef == "" {
			return nil, ErrInvalidSuggestion
		}
		if _, exists := seenRefs[column.SourceRef]; exists {
			return nil, errors.New("mapping.duplicate_source_ref")
		}
		seenRefs[column.SourceRef] = struct{}{}

		candidates := append([]string(nil), candidateStrings(column.Header.Candidates)...)
		sort.Strings(candidates)
		for _, candidateValue := range candidates {
			target, ok := targetForCandidateString(candidateValue)
			if !ok {
				return nil, ErrInvalidSuggestion
			}
			reason := ReasonHeaderExact
			confidence := 100
			if len(candidates) > 1 {
				reason = ReasonHeaderAmbiguous
				confidence = 60
			}
			if input.importKind == importparser.ImportKindFreshProduceSheet && target == TargetMRPPaise {
				reason = ReasonFreshProduceMRPOptional
			}
			result = append(result, Suggestion{
				Type: SuggestionTypeColumnMapping, SourceRef: column.SourceRef,
				Target: target, Confidence: confidence, ReasonCode: reason,
				ImportKind: input.importKind,
			})
		}
	}
	for _, row := range input.rows {
		if len(row.ParserErrorCodes) > 0 {
			for _, code := range row.ParserErrorCodes {
				if code == "" {
					return nil, ErrInvalidSuggestion
				}
			}
			if row.SourceRef == "" {
				return nil, ErrInvalidSuggestion
			}
			result = append(result, Suggestion{
				Type: SuggestionTypeRowWarning, SourceRef: row.SourceRef,
				Confidence: 100, ReasonCode: ReasonParserWarning,
				ImportKind: input.importKind,
			})
		}
		targets := make([]TargetField, 0, len(row.Values))
		for target := range row.Values {
			targets = append(targets, target)
		}
		sort.Slice(targets, func(i, j int) bool { return targets[i] < targets[j] })
		for _, target := range targets {
			suggestionType, ok := normalizedSuggestionType(target)
			if !ok {
				continue
			}
			result = append(result, Suggestion{
				Type: suggestionType, SourceRef: row.SourceRef, Target: target,
				SuggestedValue: row.Values[target], Confidence: 100,
				ReasonCode: ReasonNormalizedCandidate, ImportKind: input.importKind,
			})
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].SourceRef != result[j].SourceRef {
			return result[i].SourceRef < result[j].SourceRef
		}
		return result[i].Target < result[j].Target
	})
	return result, nil
}

func normalizedSuggestionType(target TargetField) (SuggestionType, bool) {
	switch target {
	case TargetDisplayName:
		return SuggestionTypeDisplayName, true
	case TargetCategory:
		return SuggestionTypeCategory, true
	case TargetPackSize, TargetUnit:
		return SuggestionTypePackUOM, true
	default:
		return "", false
	}
}

func candidateStrings(candidates []importparser.CandidateKey) []string {
	values := make([]string, len(candidates))
	for index, candidate := range candidates {
		values[index] = string(candidate)
	}
	return values
}

func targetForCandidateString(candidate string) (TargetField, bool) {
	return targetForCandidate(importparser.CandidateKey(candidate))
}
