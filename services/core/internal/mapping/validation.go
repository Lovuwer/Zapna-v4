package mapping

import (
	"errors"
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/zapna/core/internal/importparser"
)

var (
	ErrInvalidImportKind    = errors.New("mapping.invalid_import_kind")
	ErrInvalidSuggestion    = errors.New("mapping.invalid_suggestion")
	ErrRequiredFieldMissing = errors.New("mapping.required_field_missing")
)

type ProfileRequirements struct {
	ImportKind importparser.ImportKind
	Required   []TargetField
	Optional   []TargetField
}

func RequirementsFor(kind importparser.ImportKind) (ProfileRequirements, error) {
	switch kind {
	case importparser.ImportKindStockSheet:
		return ProfileRequirements{
			ImportKind: kind,
			Required: []TargetField{
				TargetDisplayName, TargetSellingPricePaise, TargetStockQuantity,
			},
			Optional: []TargetField{
				TargetItemCode, TargetBarcode, TargetBrand, TargetCategory,
				TargetPackSize, TargetUnit, TargetMRPPaise, TargetTaxHints,
				TargetActiveMarker, TargetImageReference,
			},
		}, nil
	case importparser.ImportKindFreshProduceSheet:
		return ProfileRequirements{
			ImportKind: kind,
			Required: []TargetField{
				TargetDisplayName, TargetPackSize, TargetUnit,
				TargetSellingPricePaise, TargetStockQuantity,
			},
			Optional: []TargetField{
				TargetItemCode, TargetBarcode, TargetBrand, TargetCategory,
				TargetMRPPaise, TargetTaxHints, TargetActiveMarker,
				TargetImageReference,
			},
		}, nil
	default:
		return ProfileRequirements{}, ErrInvalidImportKind
	}
}

func ValidateProfile(kind importparser.ImportKind, fields []TargetField) error {
	requirements, err := RequirementsFor(kind)
	if err != nil {
		return err
	}
	seen := make(map[TargetField]struct{}, len(fields))
	for _, field := range fields {
		if !field.Valid() {
			return fmt.Errorf("%w: target", ErrInvalidSuggestion)
		}
		if _, exists := seen[field]; exists {
			return fmt.Errorf("%w: duplicate_target", ErrInvalidSuggestion)
		}
		seen[field] = struct{}{}
	}
	for _, required := range requirements.Required {
		if _, exists := seen[required]; !exists {
			return fmt.Errorf("%w: %s", ErrRequiredFieldMissing, required)
		}
	}
	return nil
}

func validSuggestionType(value SuggestionType) bool {
	return slices.Contains([]SuggestionType{
		SuggestionTypeColumnMapping, SuggestionTypeRowWarning,
		SuggestionTypeDisplayName, SuggestionTypeCategory, SuggestionTypePackUOM,
	}, value)
}

func ValidateSuggestion(suggestion Suggestion) error {
	if !validSuggestionType(suggestion.Type) || suggestion.SourceRef == "" ||
		suggestion.Confidence < 0 ||
		suggestion.Confidence > 100 || !validReasonCode(suggestion.ReasonCode) ||
		len(suggestion.SuggestedValue) > 512 ||
		!utf8.ValidString(suggestion.SuggestedValue) {
		return ErrInvalidSuggestion
	}
	sourceKind, _, _, err := mappingSourceRef(suggestion.SourceRef)
	if err != nil {
		return ErrInvalidSuggestion
	}
	switch suggestion.Type {
	case SuggestionTypeColumnMapping:
		if sourceKind != "column" ||
			!suggestion.Target.Valid() ||
			suggestion.SuggestedValue != "" {
			return ErrInvalidSuggestion
		}
	case SuggestionTypeRowWarning:
		if sourceKind != "staged_row" ||
			suggestion.Target != "" ||
			suggestion.SuggestedValue != "" {
			return ErrInvalidSuggestion
		}
	case SuggestionTypeDisplayName:
		if sourceKind != "staged_row" ||
			suggestion.Target != TargetDisplayName ||
			suggestion.SuggestedValue == "" {
			return ErrInvalidSuggestion
		}
	case SuggestionTypeCategory:
		if sourceKind != "staged_row" ||
			suggestion.Target != TargetCategory ||
			suggestion.SuggestedValue == "" {
			return ErrInvalidSuggestion
		}
	case SuggestionTypePackUOM:
		if sourceKind != "staged_row" ||
			(suggestion.Target != TargetPackSize &&
				suggestion.Target != TargetUnit) ||
			suggestion.SuggestedValue == "" {
			return ErrInvalidSuggestion
		}
	}
	if _, err := RequirementsFor(suggestion.ImportKind); err != nil {
		return err
	}
	return nil
}

func validReasonCode(reason ReasonCode) bool {
	return slices.Contains([]ReasonCode{
		ReasonHeaderExact, ReasonHeaderAmbiguous, ReasonFreshProduceMRPOptional,
		ReasonNormalizedCandidate, ReasonParserWarning, ReasonProviderHeaderMatch,
		ReasonProviderHeaderAmbiguous, ReasonProviderRowSuspicious,
		ReasonProviderNormalizedValue,
	}, reason)
}
