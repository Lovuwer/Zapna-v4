package mapping

import (
	"context"
	"errors"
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
	ImportKind     string           `json:"import_kind"`
	SchemaVersion  string           `json:"schema_version"`
	RulesVersion   string           `json:"rules_version"`
	Columns        []ProviderColumn `json:"columns"`
	AllowedTargets []TargetField    `json:"allowed_targets"`
}

type Provider interface {
	Key() ProviderKey
	Suggest(context.Context, ProviderInput) ([]Suggestion, error)
}
