package main

import (
	"context"
	"testing"
	"time"

	"github.com/zapna/core/internal/mapping"
)

func TestOperatorImportMappingEventRecorderAcceptsBoundedEvent(t *testing.T) {
	recorder := newOperatorImportMappingEventRecorder()
	recorder.RecordMappingEvent(context.Background(), mapping.MappingRuntimeEvent{
		Name:                      mapping.MappingEventProviderJob,
		ProviderKey:               mapping.ProviderGemini,
		ModelID:                   "gemini-2.5-flash",
		MappingRunRef:             "mapping_run:00000000-0000-4000-8000-000000000035",
		DeterministicRulesVersion: mapping.DeterministicRulesVersionV1,
		ResponseSchemaVersion:     mapping.ResponseSchemaVersionV1,
		ProviderOutcome:           mapping.ProviderOutcomeSuggested,
		Outcome:                   mapping.MappingEventOutcomeCompleted,
		RetryClass:                mapping.MappingRetryClassNone,
		Duration:                  time.Millisecond,
	})
}
