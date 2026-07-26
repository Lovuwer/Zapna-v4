package uploads

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUploadProcessTelemetryIsBoundedAndPIISafeByConstruction(t *testing.T) {
	for _, kind := range []UploadKind{KindStockSheet, KindFreshProduceSheet, KindProductImage} {
		if !validUploadWorkerSignal(UploadWorkerSignal{
			Kind: kind, Stage: UploadWorkerStageScan, Outcome: UploadWorkerOutcomeLimit, Alert: true,
		}) {
			t.Fatalf("valid bounded worker signal rejected for %s", kind)
		}
	}
	signal := UploadWorkerSignal{Kind: KindFreshProduceSheet, Stage: UploadWorkerStageScan, Outcome: UploadWorkerOutcomeLimit, Alert: true}
	encoded, err := json.Marshal(signal)
	if err != nil {
		t.Fatal(err)
	}
	for _, forbidden := range []string{"upload_id", "tenant", "filename", "storage", "threat", "formula", "relationship", "EICAR"} {
		if strings.Contains(strings.ToLower(string(encoded)), strings.ToLower(forbidden)) {
			t.Fatalf("worker telemetry exposed forbidden material %q: %s", forbidden, encoded)
		}
	}
	if validUploadWorkerSignal(UploadWorkerSignal{Kind: KindProductImage, Stage: "raw_provider", Outcome: UploadWorkerOutcomeLimit}) {
		t.Fatal("unknown telemetry stage accepted")
	}
	if validUploadWorkerSignal(UploadWorkerSignal{Kind: "unknown", Stage: UploadWorkerStageScan, Outcome: UploadWorkerOutcomeLimit}) {
		t.Fatal("unknown telemetry kind accepted")
	}
}
