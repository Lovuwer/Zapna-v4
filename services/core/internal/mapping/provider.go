package mapping

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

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

type ProviderValue struct {
	Target TargetField `json:"target"`
	Value  string      `json:"value"`
}

type ProviderRow struct {
	SourceRef string          `json:"source_ref"`
	Values    []ProviderValue `json:"values"`
}

type ProviderInput struct {
	importKind        importparser.ImportKind
	parseRunID        string
	sampleHash        string
	inputSnapshotHash string
	columns           []ProviderColumn
	rows              []ProviderRow
	allowedTargets    []TargetField
	allowedValues     map[string]map[TargetField]map[string]struct{}
}

func newProviderInput(sample importparser.ParseRunSample, allowedTargets []TargetField) (ProviderInput, error) {
	columns, rows, err := deriveSampleMaterial(sample)
	if err != nil {
		return ProviderInput{}, ErrProviderConfiguration
	}
	providerColumns := make([]ProviderColumn, 0, len(columns))
	for _, column := range columns {
		providerColumns = append(providerColumns, ProviderColumn{
			SourceRef: column.SourceRef, Header: column.Header.SourceHeader,
		})
	}
	providerRows := make([]ProviderRow, 0, len(rows))
	allowedValues := make(map[string]map[TargetField]map[string]struct{}, len(rows))
	for _, row := range rows {
		values := make([]ProviderValue, 0, len(row.Values))
		allowedValues[row.SourceRef] = make(map[TargetField]map[string]struct{})
		for target, value := range row.Values {
			values = append(values, ProviderValue{Target: target, Value: value})
			allowedValues[row.SourceRef][target] = map[string]struct{}{value: {}}
		}
		slices.SortFunc(values, func(left, right ProviderValue) int {
			return strings.Compare(string(left.Target), string(right.Target))
		})
		providerRows = append(providerRows, ProviderRow{SourceRef: row.SourceRef, Values: values})
	}
	return ProviderInput{
		importKind: sample.ImportKind, parseRunID: sample.ParseRunID,
		sampleHash: sample.SampleHash, inputSnapshotHash: sample.InputSnapshotHash,
		columns: providerColumns, rows: providerRows, allowedValues: allowedValues,
		allowedTargets: append([]TargetField(nil), allowedTargets...),
	}, nil
}

func marshalProviderInput(input ProviderInput) ([]byte, error) {
	return json.Marshal(struct {
		ImportKind     importparser.ImportKind `json:"import_kind"`
		SchemaVersion  string                  `json:"schema_version"`
		RulesVersion   string                  `json:"rules_version"`
		Columns        []ProviderColumn        `json:"columns"`
		Rows           []ProviderRow           `json:"rows"`
		AllowedTargets []TargetField           `json:"allowed_targets"`
	}{
		ImportKind: input.importKind, SchemaVersion: ResponseSchemaVersionV1,
		RulesVersion: DeterministicRulesVersionV1, Columns: input.columns,
		Rows: input.rows, AllowedTargets: input.allowedTargets,
	})
}

type Provider interface {
	Key() ProviderKey
	Suggest(context.Context, ProviderInput) ([]Suggestion, error)
}
