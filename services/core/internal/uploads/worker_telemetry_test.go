package uploads

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUploadProcessTelemetryIsBoundedAndPIISafeByConstruction(t *testing.T) {
	signal := UploadWorkerSignal{
		Kind: KindProductImage, Stage: UploadWorkerStageScan,
		Outcome: UploadWorkerOutcomeLimit, Alert: true,
	}
	if !validUploadWorkerSignal(signal) {
		t.Fatal("valid bounded worker signal rejected")
	}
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
}
