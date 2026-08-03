//go:build gemini_smoke

package mapping

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"
)

func TestGeminiProviderRealSmoke(t *testing.T) {
	const model = "gemini-3.5-flash"

	apiKey := strings.TrimSpace(os.Getenv("ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_API_KEY"))
	if apiKey == "" {
		t.Fatal("ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_API_KEY is required")
	}
	provider, err := NewGeminiProvider(GeminiConfig{
		Model:         model,
		AllowedModels: []string{model},
		APIKey:        apiKey,
		Timeout:       30 * time.Second,
	})
	if err != nil {
		t.Fatalf("configure real Gemini smoke provider: %v", err)
	}
	harness, err := NewMappingSmokeHarness(MappingSmokeHarnessConfig{
		Provider: provider,
		ModelID: model,
		Timeout:  30 * time.Second,
	})
	if err != nil {
		t.Fatalf("configure real Gemini smoke harness: %v", err)
	}
	result, err := harness.Run(context.Background())
	t.Logf(
		"provider=%s model=%s schema=%s rules=%s outcome=%s suggestions=%d sample_digest_prefix=%s input_digest_prefix=%s latency_ms=%d",
		result.ProviderKey,
		result.ModelID,
		result.ResponseSchemaVersion,
		result.DeterministicRulesVersion,
		result.Outcome,
		result.SuggestionCount,
		result.SampleDigestPrefix,
		result.InputDigestPrefix,
		result.Duration.Milliseconds(),
	)
	if err != nil {
		t.Fatalf("real Gemini smoke failed: %v", err)
	}
	if result.Outcome != MappingEventOutcomeCompleted {
		t.Fatalf("real Gemini smoke outcome=%s", result.Outcome)
	}
}
