package uploads

import "context"

type UploadWorkerStage string
type UploadWorkerOutcome string

const (
	UploadWorkerStageScan       UploadWorkerStage   = "scan"
	UploadWorkerStageSheet      UploadWorkerStage   = "sheet_safety"
	UploadWorkerStageImage      UploadWorkerStage   = "image_processing"
	UploadWorkerStagePolicy     UploadWorkerStage   = "variant_policy"
	UploadWorkerOutcomeClean    UploadWorkerOutcome = "clean"
	UploadWorkerOutcomeInfected UploadWorkerOutcome = "infected"
	UploadWorkerOutcomeLimit    UploadWorkerOutcome = "limit_exceeded"
	UploadWorkerOutcomeRetry    UploadWorkerOutcome = "retry"
	UploadWorkerOutcomeFailed   UploadWorkerOutcome = "failed"
	UploadWorkerOutcomeReady    UploadWorkerOutcome = "ready"
	UploadWorkerOutcomeBlocked  UploadWorkerOutcome = "blocked"
)

// UploadWorkerSignal is an allowlisted telemetry value. It intentionally has
// no upload ID, tenant ID, file name, provider reply, threat name, cell value,
// relationship, formula, or storage reference field.
type UploadWorkerSignal struct {
	Kind    UploadKind
	Stage   UploadWorkerStage
	Outcome UploadWorkerOutcome
	Alert   bool
}

type UploadWorkerTelemetry interface {
	RecordUploadWorkerSignal(context.Context, UploadWorkerSignal)
}

type UploadWorkerTelemetryFunc func(context.Context, UploadWorkerSignal)

func (record UploadWorkerTelemetryFunc) RecordUploadWorkerSignal(ctx context.Context, signal UploadWorkerSignal) {
	if record != nil {
		record(ctx, signal)
	}
}

func validUploadWorkerSignal(signal UploadWorkerSignal) bool {
	if signal.Kind != KindStockSheet && signal.Kind != KindProductImage {
		return false
	}
	switch signal.Stage {
	case UploadWorkerStageScan, UploadWorkerStageSheet, UploadWorkerStageImage, UploadWorkerStagePolicy:
	default:
		return false
	}
	switch signal.Outcome {
	case UploadWorkerOutcomeClean, UploadWorkerOutcomeInfected, UploadWorkerOutcomeLimit,
		UploadWorkerOutcomeRetry, UploadWorkerOutcomeFailed, UploadWorkerOutcomeReady,
		UploadWorkerOutcomeBlocked:
		return true
	default:
		return false
	}
}
