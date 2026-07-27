package api

import (
	"encoding/json"
	"net/http"
	"reflect"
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
		{"/v1/internal/uploads/{upload_id}/ready-for-parse", "getUploadReadyForParse", "upload.ready_for_parse.read", "StockSheetReadinessEnvelope"},
		{"/v1/internal/uploads/{upload_id}/ready-image", "getUploadReadyImage", "upload.ready_image.read", "ProductImageReadinessEnvelope"},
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
			operation["x-zapna-auth-audience"] != "internal" || operation["x-zapna-object-auth"] != PredicateServiceTenantScopeRoute ||
			operation["x-zapna-internal"] != true || operation["x-zapna-hidden"] != true {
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
	stockSheetSchema := components["StockSheetReadiness"].(map[string]any)
	wantStockSheetFields := []string{
		"upload_id", "tenant_id", "store_id", "outlet_id", "kind", "sha256",
		"detected_content_type", "final_size_bytes", "ready_at", "state",
	}
	assertSchemaFieldsExactly(t, stockSheetSchema, wantStockSheetFields)
	kindSchema := stockSheetSchema["properties"].(map[string]any)["kind"].(map[string]any)
	if want := []any{"stock_sheet", "fresh_produce_sheet"}; !reflect.DeepEqual(kindSchema["enum"], want) ||
		kindSchema["x-zapna-enum-mode"] != "closed" {
		t.Fatalf("StockSheetReadiness.kind = %#v, want exact closed sheet kinds", kindSchema)
	}
	for _, forbidden := range []string{
		"provider", "endpoint", "bucket", "object_key", "version_id",
		"kms", "credential", "cache", "origin",
	} {
		assertSchemaFieldAbsent(t, stockSheetSchema, forbidden)
	}
	for _, schemaName := range []string{"StockSheetReadiness", "ProductImageReadiness", "ImageVariantReadiness"} {
		encoded, _ := json.Marshal(components[schemaName])
		for _, forbidden := range []string{"original_filename", "storage_ref", "transfer", "scan_state", "scanner", "exif", "raw"} {
			if strings.Contains(strings.ToLower(string(encoded)), forbidden) {
				t.Fatalf("schema %s leaked %q: %s", schemaName, forbidden, encoded)
			}
		}
	}
}

func assertSchemaFieldsExactly(t *testing.T, schema map[string]any, want []string) {
	t.Helper()
	properties, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatalf("schema properties = %#v", schema["properties"])
	}
	if len(properties) != len(want) {
		t.Fatalf("schema fields = %#v, want exactly %v", properties, want)
	}
	for _, field := range want {
		if _, ok := properties[field]; !ok {
			t.Fatalf("schema missing allowed field %q: %#v", field, properties)
		}
	}
}

func assertSchemaFieldAbsent(t *testing.T, schema map[string]any, forbidden string) {
	t.Helper()
	properties, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatalf("schema properties = %#v", schema["properties"])
	}
	for field := range properties {
		if strings.Contains(strings.ToLower(field), forbidden) {
			t.Fatalf("schema leaked provider field containing %q: %s", forbidden, field)
		}
	}
}

func TestOpenAPIRouteVisibilityBooleansMatchRuntimeRecords(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	for _, record := range RuntimeRouteRecords(testBuildInfo()) {
		item, ok := paths[record.Path].(map[string]any)
		if !ok {
			t.Fatalf("OpenAPI missing runtime path %s", record.Path)
		}
		operation, ok := item[strings.ToLower(record.Method)].(map[string]any)
		if !ok {
			t.Fatalf("OpenAPI missing runtime operation %s %s", record.Method, record.Path)
		}
		if operation["x-zapna-auth-class"] != record.AuthClass || operation["x-zapna-auth-audience"] != record.AuthAudience ||
			operation["x-zapna-internal"] != record.Internal || operation["x-zapna-hidden"] != record.Hidden {
			t.Fatalf("visibility mismatch %s %s: operation=%#v record=%#v", record.Method, record.Path, operation, record)
		}
	}
}

func TestOpenAPIUploadProblemContractsMatchCentralRegistry(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument: %v", err)
	}
	contracts, ok := doc["x-zapna-problem-contracts"].(map[string]any)
	if !ok {
		t.Fatal("OpenAPI missing x-zapna-problem-contracts")
	}
	for _, spec := range uploadProblemCodeSpecs() {
		contract, ok := contracts[spec.Code].(map[string]any)
		if !ok || contract["status"] != spec.Status || contract["retryable"] != spec.Retryable {
			t.Fatalf("problem contract %s = %#v, want status=%d retryable=%t", spec.Code, contract, spec.Status, spec.Retryable)
		}
	}
}

func TestUploadCreateOperationExamplesExcludeEphemeralTransferMaterial(t *testing.T) {
	doc, err := BuildOpenAPIDocument(testBuildInfo())
	if err != nil {
		t.Fatalf("BuildOpenAPIDocument: %v", err)
	}
	paths := doc["paths"].(map[string]any)
	for _, path := range []string{"/v1/uploads/stock-sheets", "/v1/uploads/fresh-produce-sheets", "/v1/uploads/product-images"} {
		operation := paths[path].(map[string]any)["post"].(map[string]any)
		operationExample, _ := json.Marshal(operation["x-zapna-example"])
		for _, forbidden := range []string{"transfer", "url", "policy", "fields"} {
			if strings.Contains(strings.ToLower(string(operationExample)), forbidden) {
				t.Fatalf("%s operation example leaked %q: %s", path, forbidden, operationExample)
			}
		}
		created := operation["responses"].(map[string]any)["201"].(map[string]any)
		createdExample, _ := json.Marshal(created)
		if !strings.Contains(strings.ToLower(string(createdExample)), "transfer") {
			t.Fatalf("%s immediate create response lost transfer example: %s", path, createdExample)
		}
	}
}
