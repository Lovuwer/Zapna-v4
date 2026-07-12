package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestUploadReadinessRouteRecordsAreDistinctHiddenServiceContracts(t *testing.T) {
	records := RuntimeRouteRecords(testBuildInfo())
	byPath := map[string]RouteRecord{}
	for _, record := range records {
		byPath[record.Path] = record
	}
	tests := []struct {
		path, operationID, capability, response string
	}{
		{"/v1/internal/uploads/{upload_id}/ready-for-parse", "readyForParseUpload", "upload.ready_for_parse.read", "StockSheetReadinessEnvelope"},
		{"/v1/internal/uploads/{upload_id}/ready-image", "readyImageUpload", "upload.ready_image.read", "ProductImageReadinessEnvelope"},
	}
	for _, test := range tests {
		record := byPath[test.path]
		if record.Method != http.MethodGet || record.OperationID != test.operationID || record.Capability != test.capability ||
			record.ResponseSchema != test.response || record.AuthClass != AuthClassServiceToken || record.AuthAudience != "internal" ||
			record.TenantSource != TenantSourceWorkerSource || record.ObjectPredicate != PredicateServiceTenantScopeRoute ||
			!record.Internal || !record.Hidden || record.IdempotencyScope != "" || record.RateLimitPolicyKey == "" || record.AuditEvent == "" {
			t.Fatalf("readiness route %s = %#v", test.path, record)
		}
	}
	if byPath[tests[0].path].Capability == byPath[tests[1].path].Capability {
		t.Fatal("readiness routes share a capability")
	}
}

func TestUploadReadinessOpenAPIIsVersionedNarrowAndCapabilitySeparated(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	for _, test := range []struct {
		path, capability, schema string
	}{
		{"/v1/internal/uploads/{upload_id}/ready-for-parse", "upload.ready_for_parse.read", "StockSheetReadinessEnvelope"},
		{"/v1/internal/uploads/{upload_id}/ready-image", "upload.ready_image.read", "ProductImageReadinessEnvelope"},
	} {
		pathItem, ok := paths[test.path].(map[string]any)
		if !ok {
			t.Fatalf("missing readiness path %s", test.path)
		}
		operation, ok := pathItem["get"].(map[string]any)
		if !ok {
			t.Fatalf("missing readiness operation %s", test.path)
		}
		if operation["x-zapna-capability"] != test.capability || operation["x-zapna-auth-class"] != AuthClassServiceToken ||
			operation["x-zapna-auth-audience"] != "internal" || operation["x-zapna-object-auth"] != PredicateServiceTenantScopeRoute {
			t.Fatalf("readiness security metadata %s = %#v", test.path, operation)
		}
		parameters := operation["parameters"].([]any)
		for _, header := range []string{"X-Internal-API-Version", "X-Zapna-Tenant-ID", "X-Zapna-Store-ID", "X-Zapna-Outlet-ID"} {
			found := false
			for _, item := range parameters {
				parameter := item.(map[string]any)
				if parameter["in"] == "header" && parameter["name"] == header && parameter["required"] == true {
					found = true
					if header == "X-Internal-API-Version" {
						schema := parameter["schema"].(map[string]any)
						if enum, ok := schema["enum"].([]any); !ok || len(enum) != 1 || enum[0] != "1" || schema["x-zapna-enum-mode"] != "closed" {
							t.Fatalf("internal version schema = %#v", schema)
						}
					}
				}
			}
			if !found {
				t.Fatalf("%s missing required header %s", test.path, header)
			}
		}
		responses := operation["responses"].(map[string]any)
		success := responses["200"].(map[string]any)
		encoded, _ := json.Marshal(success)
		if !strings.Contains(string(encoded), test.schema) {
			t.Fatalf("%s response schema = %s", test.path, encoded)
		}
	}
	components := doc["components"].(map[string]any)["schemas"].(map[string]any)
	for _, schemaName := range []string{"StockSheetReadiness", "ProductImageReadiness", "ImageVariantReadiness"} {
		encoded, _ := json.Marshal(components[schemaName])
		for _, forbidden := range []string{"original_filename", "storage_ref", "transfer", "scan_state", "scanner", "exif", "raw"} {
			if strings.Contains(strings.ToLower(string(encoded)), forbidden) {
				t.Fatalf("schema %s leaked %q: %s", schemaName, forbidden, encoded)
			}
		}
	}
}
