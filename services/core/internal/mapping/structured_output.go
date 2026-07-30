package mapping

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"slices"

	"github.com/zapna/core/internal/importparser"
)

type structuredOutput struct {
	SchemaVersion string                 `json:"schema_version"`
	Suggestions   []structuredSuggestion `json:"suggestions"`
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
	var output structuredOutput
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&output); err != nil {
		return nil, ErrStructuredOutputInvalid
	}
	if err := requireJSONEOF(decoder); err != nil {
		return nil, ErrStructuredOutputInvalid
	}
	if output.SchemaVersion != ResponseSchemaVersionV1 || len(output.Suggestions) > 1024 {
		return nil, ErrStructuredOutputInvalid
	}
	allowedRefs := make(map[string]struct{}, len(input.Columns))
	for _, column := range input.Columns {
		allowedRefs[column.SourceRef] = struct{}{}
	}
	seen := make(map[string]struct{}, len(output.Suggestions))
	result := make([]Suggestion, 0, len(output.Suggestions))
	for _, proposed := range output.Suggestions {
		if _, ok := allowedRefs[proposed.SourceRef]; !ok ||
			!slices.Contains(input.AllowedTargets, proposed.Target) ||
			proposed.Type != SuggestionTypeColumnMapping ||
			proposed.SuggestedValue != "" {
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
			ImportKind: importparser.ImportKind(input.ImportKind),
		}
		if err := ValidateSuggestion(suggestion); err != nil {
			return nil, ErrStructuredOutputInvalid
		}
		result = append(result, suggestion)
	}
	return result, nil
}

func requireJSONEOF(decoder *json.Decoder) error {
	var extra any
	err := decoder.Decode(&extra)
	if errors.Is(err, io.EOF) {
		return nil
	}
	return errors.New("trailing JSON")
}
