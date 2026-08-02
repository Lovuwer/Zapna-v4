package mapping

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
)

type structuredOutput struct {
	SchemaVersion string                  `json:"schema_version"`
	Suggestions   *[]structuredSuggestion `json:"suggestions"`
}

type structuredSuggestion struct {
	Type           SuggestionType `json:"type"`
	SourceRef      string         `json:"source_ref"`
	Target         TargetField    `json:"target"`
	SuggestedValue string         `json:"suggested_value"`
	Confidence     int            `json:"confidence"`
	ReasonCode     ReasonCode     `json:"reason_code"`
}

func DecodeStructuredOutput(raw []byte, input ProviderInput) ([]Suggestion, error) {
	if len(raw) == 0 || len(raw) > 1<<20 {
		return nil, ErrStructuredOutputInvalid
	}
	if err := rejectDuplicateJSONKeys(raw); err != nil {
		return nil, ErrStructuredOutputInvalid
	}
	var output structuredOutput
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&output); err != nil {
		return nil, ErrStructuredOutputInvalid
	}
	if err := requireJSONEOF(decoder); err != nil {
		return nil, ErrStructuredOutputInvalid
	}
	if output.SchemaVersion != ResponseSchemaVersionV1 ||
		output.Suggestions == nil ||
		len(*output.Suggestions) > 1024 {
		return nil, ErrStructuredOutputInvalid
	}
	suggestions := *output.Suggestions
	allowedRefs := make(map[string]struct{}, len(input.columns))
	for _, column := range input.columns {
		allowedRefs[column.SourceRef] = struct{}{}
	}
	seen := make(map[string]struct{}, len(suggestions))
	result := make([]Suggestion, 0, len(suggestions))
	for _, proposed := range suggestions {
		if !providerSuggestionAllowed(proposed, input, allowedRefs) {
			return nil, ErrStructuredOutputInvalid
		}
		key := proposed.SourceRef + "\x00" + string(proposed.Type) + "\x00" + string(proposed.Target)
		if _, duplicate := seen[key]; duplicate {
			return nil, ErrStructuredOutputInvalid
		}
		seen[key] = struct{}{}
		suggestion := Suggestion{
			Type: proposed.Type, SourceRef: proposed.SourceRef,
			Target: proposed.Target, SuggestedValue: proposed.SuggestedValue,
			Confidence: proposed.Confidence, ReasonCode: proposed.ReasonCode,
			ImportKind: input.importKind,
		}
		if err := ValidateSuggestion(suggestion); err != nil {
			return nil, ErrStructuredOutputInvalid
		}
		result = append(result, suggestion)
	}
	return result, nil
}

func rejectDuplicateJSONKeys(raw []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := consumeUniqueJSONValue(decoder); err != nil {
		return err
	}
	return requireJSONEOF(decoder)
}

func consumeUniqueJSONValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delimiter, isDelimiter := token.(json.Delim)
	if !isDelimiter {
		return nil
	}
	switch delimiter {
	case '{':
		seen := make(map[string]struct{})
		for decoder.More() {
			keyToken, keyErr := decoder.Token()
			if keyErr != nil {
				return keyErr
			}
			key, ok := keyToken.(string)
			if !ok {
				return errors.New("invalid object key")
			}
			canonicalKey := strings.ToLower(key)
			if key != canonicalKey {
				return errors.New("non-canonical object key")
			}
			if _, duplicate := seen[canonicalKey]; duplicate {
				return errors.New("duplicate object key")
			}
			seen[canonicalKey] = struct{}{}
			if valueErr := consumeUniqueJSONValue(decoder); valueErr != nil {
				return valueErr
			}
		}
		closing, closingErr := decoder.Token()
		if closingErr != nil || closing != json.Delim('}') {
			return errors.New("invalid object")
		}
	case '[':
		for decoder.More() {
			if valueErr := consumeUniqueJSONValue(decoder); valueErr != nil {
				return valueErr
			}
		}
		closing, closingErr := decoder.Token()
		if closingErr != nil || closing != json.Delim(']') {
			return errors.New("invalid array")
		}
	default:
		return errors.New("unexpected delimiter")
	}
	return nil
}

func providerSuggestionAllowed(
	proposed structuredSuggestion,
	input ProviderInput,
	columnRefs map[string]struct{},
) bool {
	switch proposed.Type {
	case SuggestionTypeColumnMapping:
		_, ok := columnRefs[proposed.SourceRef]
		return ok && slices.Contains(input.allowedTargets, proposed.Target) &&
			(proposed.ReasonCode == ReasonProviderHeaderMatch ||
				proposed.ReasonCode == ReasonProviderHeaderAmbiguous) &&
			proposed.SuggestedValue == ""
	case SuggestionTypeRowWarning:
		_, ok := input.allowedValues[proposed.SourceRef]
		return ok && proposed.Target == "" && proposed.SuggestedValue == "" &&
			proposed.ReasonCode == ReasonProviderRowSuspicious
	case SuggestionTypeDisplayName, SuggestionTypeCategory, SuggestionTypePackUOM:
		valuesByTarget, ok := input.allowedValues[proposed.SourceRef]
		if !ok || !slices.Contains(input.allowedTargets, proposed.Target) ||
			proposed.ReasonCode != ReasonProviderNormalizedValue {
			return false
		}
		allowed, ok := valuesByTarget[proposed.Target]
		if !ok {
			return false
		}
		_, ok = allowed[proposed.SuggestedValue]
		return ok
	default:
		return false
	}
}

func requireJSONEOF(decoder *json.Decoder) error {
	var extra any
	err := decoder.Decode(&extra)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return errors.New("trailing JSON")
}
