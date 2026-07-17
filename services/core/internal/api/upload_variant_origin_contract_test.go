package api

import (
	"net/http"
	"testing"

	"github.com/zapna/core/internal/buildinfo"
)

func TestVariantOriginRoutesAreExactHiddenInternalServiceContracts(t *testing.T) {
	want := map[string]string{
		"/v1/internal/uploads/variant-origin/{variant_ref}": "getUploadVariantOrigin",
	}
	seen := map[string]bool{}
	for _, record := range RuntimeRouteRecords(buildinfo.Default()) {
		if record.Path == "/v1/internal/uploads/variant-authorize/{variant_ref}" {
			t.Fatalf("retired authorize-only route remains in the runtime registry: %#v", record)
		}
		operationID, ok := want[record.Path]
		if !ok {
			continue
		}
		seen[record.Path] = true
		if record.Method != http.MethodGet || record.OperationID != operationID ||
			record.Capability != "upload.variant_origin.read" || record.AuthClass != AuthClassServiceToken ||
			record.AuthAudience != "internal" || !record.Internal || !record.Hidden ||
			record.TenantSource != TenantSourceWorkerSource || record.GeneratedClientTag != "internal-uploads" ||
			record.RateLimitPolicyKey != "upload.variant_origin.image.v1" || record.PackageExportName != operationID {
			t.Fatalf("variant-origin route record = %#v", record)
		}
	}
	for path := range want {
		if !seen[path] {
			t.Fatalf("missing variant-origin route record %s", path)
		}
	}
}
