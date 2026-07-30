package mapping

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/zapna/core/internal/importparser"
)

const ResponseSchemaVersionV1 = "v2-035-mapping-output-v1"

var (
	ErrProviderUnavailable     = errors.New("mapping.provider_unavailable")
	ErrProviderTimeout         = errors.New("mapping.provider_timeout")
	ErrStructuredOutputInvalid = errors.New("mapping.structured_output_invalid")
	ErrPromptInjectionDetected = errors.New("mapping.prompt_injection_detected")
	ErrProviderConfiguration   = errors.New("mapping.provider_configuration_invalid")
)

type ProviderColumn struct {
	SourceRef string `json:"source_ref"`
	Header    string `json:"header"`
}

type ProviderInput struct {
	importKind        importparser.ImportKind
	parseRunID        string
	sampleHash        string
	inputSnapshotHash string
	columns           []ProviderColumn
	allowedTargets    []TargetField
}

func NewProviderInput(sample importparser.ParseRunSample, columns []ProviderColumn, allowedTargets []TargetField) (ProviderInput, error) {
	if sample.ParseRunID == "" || sample.SampleHash == "" || sample.InputSnapshotHash == "" {
		return ProviderInput{}, ErrProviderConfiguration
	}
	if _, err := RequirementsFor(sample.ImportKind); err != nil {
		return ProviderInput{}, ErrProviderConfiguration
	}
	return ProviderInput{
		importKind: sample.ImportKind, parseRunID: sample.ParseRunID,
		sampleHash: sample.SampleHash, inputSnapshotHash: sample.InputSnapshotHash,
		columns: append([]ProviderColumn(nil), columns...),
		allowedTargets: append([]TargetField(nil), allowedTargets...),
	}, nil
}

func marshalProviderInput(input ProviderInput) ([]byte, error) {
	return json.Marshal(struct {
		ImportKind     importparser.ImportKind `json:"import_kind"`
		SchemaVersion  string                  `json:"schema_version"`
		RulesVersion   string                  `json:"rules_version"`
		Columns        []ProviderColumn        `json:"columns"`
		AllowedTargets []TargetField           `json:"allowed_targets"`
	}{
		ImportKind: input.importKind, SchemaVersion: ResponseSchemaVersionV1,
		RulesVersion: DeterministicRulesVersionV1, Columns: input.columns,
		AllowedTargets: input.allowedTargets,
	})
}

type Provider interface {
	Key() ProviderKey
	Suggest(context.Context, ProviderInput) ([]Suggestion, error)
}
