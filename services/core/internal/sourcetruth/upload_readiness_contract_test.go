package sourcetruth

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/uploadcontract"
)

func TestSourceTruthUploadReadinessCannotBecomePublishOrCheckoutAuthority(t *testing.T) {
	readiness := uploadcontract.StockSheetReadiness{
		UploadID: "66666666-6666-4666-8666-666666666666", TenantID: "33333333-3333-4333-8333-333333333333",
		StoreID: testCheckStoreID, OutletID: testCheckOutletID, Kind: "stock_sheet",
		SHA256: strings.Repeat("a", 64), DetectedContentType: "text/csv", FinalSizeBytes: 128,
		ReadyAt: time.Date(2026, 7, 12, 12, 0, 0, 0, time.UTC), State: "ready",
	}
	encoded, err := json.Marshal(readiness)
	if err != nil {
		t.Fatalf("marshal readiness: %v", err)
	}
	wantStockSheetFields := []string{
		"upload_id", "tenant_id", "store_id", "outlet_id", "kind", "sha256",
		"detected_content_type", "final_size_bytes", "ready_at", "state",
	}
	var readinessFields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &readinessFields); err != nil {
		t.Fatalf("unmarshal readiness fixture: %v", err)
	}
	if len(readinessFields) != len(wantStockSheetFields) {
		t.Fatalf("readiness fields = %#v, want exactly %v", readinessFields, wantStockSheetFields)
	}
	for _, field := range wantStockSheetFields {
		if _, ok := readinessFields[field]; !ok {
			t.Fatalf("readiness fixture missing allowed field %q: %s", field, encoded)
		}
	}
	for _, forbidden := range []string{
		"provider", "endpoint", "bucket", "object_key", "version_id",
		"kms", "credential", "cache", "origin",
	} {
		if strings.Contains(strings.ToLower(string(encoded)), forbidden) {
			t.Fatalf("readiness fixture leaked provider field %q: %s", forbidden, encoded)
		}
	}
	for _, forbidden := range []string{"catalog", "approve", "publish", "checkout", "listing", "row", "storage", "raw"} {
		if strings.Contains(strings.ToLower(string(encoded)), forbidden) {
			t.Fatalf("readiness contract contains authority field %q: %s", forbidden, encoded)
		}
	}
	for _, proposed := range []string{ProposedActionCheckoutAuthority, ProposedActionPublishApply} {
		result, err := EvaluateCheck(CheckRequest{
			StoreID: readiness.StoreID, OutletID: readiness.OutletID, SourceSpec: SourceSpecV2029,
			CurrentState: AuthorityStateSourceEvidenceUploaded, ProposedAction: proposed,
			SafeRef: "upload:upload-readiness-001",
		})
		if err != nil {
			t.Fatalf("EvaluateCheck(%s): %v", proposed, err)
		}
		if result.Result != CheckResultBlocked {
			t.Fatalf("readiness %s result = %#v, want blocked", proposed, result)
		}
	}
}
