package main

import (
	"context"

	"github.com/zapna/core/internal/mapping"
	"github.com/zapna/core/internal/observability"
)

// operatorImportMappingEventRecorder emits only bounded provider-job
// dimensions. Run references are intentionally excluded from metrics.
type operatorImportMappingEventRecorder struct{}

func newOperatorImportMappingEventRecorder() mapping.MappingEventRecorder {
	return operatorImportMappingEventRecorder{}
}

func (operatorImportMappingEventRecorder) RecordMappingEvent(_ context.Context, event mapping.MappingRuntimeEvent) {
	if event.Validate() != nil {
		return
	}
	labels := map[string]string{
		"provider": string(event.ProviderKey),
		"model":    event.ModelID,
		"schema":   event.ResponseSchemaVersion,
		"rules":    event.DeterministicRulesVersion,
		"outcome":  string(event.Outcome),
		"retry":    string(event.RetryClass),
	}
	// Telemetry is best effort and must never alter provider-job completion.
	_ = observability.RecordStorefrontMetric("mapping_provider_jobs_total", labels)
	_ = observability.RecordStorefrontHistogram("mapping_provider_duration_seconds", labels, event.Duration.Seconds())
}

var _ mapping.MappingEventRecorder = operatorImportMappingEventRecorder{}
