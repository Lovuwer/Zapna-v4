package httpserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/idempotency"
)

func TestCatalogReadRoutesBuildPublicRouteInventory(t *testing.T) {
	inventory, err := publicRouteInventory(testBuildInfo())
	if err != nil {
		t.Fatalf("publicRouteInventory returned error: %v", err)
	}

	required := map[string]bool{
		"GET /v1/catalog/categories":            false,
		"GET /v1/catalog/listings":              false,
		"GET /v1/catalog/listings/{listing_id}": false,
	}
	for _, route := range inventory.Routes {
		key := route.Method + " " + route.RoutePattern
		if _, ok := required[key]; ok {
			required[key] = true
		}
	}
	for key, found := range required {
		if !found {
			t.Fatalf("public route inventory missing catalog read route %s", key)
		}
	}
}

func TestCatalogPublishRouteIsInternalOnly(t *testing.T) {
	records := apiRouteRecordMapForTest(t)
	record, ok := records[routeKey(http.MethodPost, "/v1/internal/catalog/publish")]
	if !ok {
		t.Fatalf("runtime route records missing V2-024 publish route")
	}
	if !record.Internal || record.AuthClass != "service_token" || record.IdempotencyScope == "" {
		t.Fatalf("publish route must be internal service-token and idempotent: %#v", record)
	}
}

func TestCatalogPublishInternalRouteAppliesThroughServerControls(t *testing.T) {
	store := catalog.NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRouteRequest()
	store.SetApprovedPublish(catalogPublishRouteApprovalRecord(request))
	writer := &audit.MemoryWriter{}
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                         api.EnvironmentLocal,
		Listener:                            api.ListenerInternal,
		CatalogPublishDataSource:            store,
		CatalogPublishRouteSecurityResolver: catalogPublishRouteSecurityResolverForTest(),
		CatalogGuardSnapshot:                catalogPublishGuardSnapshotForTest(),
		CatalogPublishApprovalVerifier:      catalog.NewStoredPublishApprovalVerifier(store),
		IdempotencyStore:                    idempotency.NewMemoryStoreWithClock(fixedCatalogPublishRouteNow),
		IdempotencyAuditWriter:              writer,
		Now:                                 fixedCatalogPublishRouteNow,
	})

	response := serveCatalogPublishRoute(t, handler, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("publish route status = %d, want 202: %s", response.Code, response.Body.String())
	}
	if store.ApplyCount() != 1 {
		t.Fatalf("publish route apply count = %d, want 1", store.ApplyCount())
	}
	accepted := false
	for _, entry := range store.AuditEntries() {
		if entry.Action == "catalog.publish.accepted" {
			accepted = true
		}
	}
	if !accepted {
		t.Fatalf("publish route audit entries = %#v, want catalog.publish.accepted", store.AuditEntries())
	}
}

func TestCatalogPublishInternalRouteAcceptsBatchAboveDefaultBodyLimit(t *testing.T) {
	store := catalog.NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRouteRequest()
	request.Rows = repeatedCatalogPublishRouteRows(request.Rows[0], 128)
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal publish route request: %v", err)
	}
	if len(body) <= int(idempotency.DefaultMaxRequestBodyBytes) {
		t.Fatalf("publish batch body = %d bytes, want above default idempotency cap %d", len(body), idempotency.DefaultMaxRequestBodyBytes)
	}
	store.SetApprovedPublish(catalogPublishRouteApprovalRecord(request))
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                         api.EnvironmentLocal,
		Listener:                            api.ListenerInternal,
		CatalogPublishDataSource:            store,
		CatalogPublishRouteSecurityResolver: catalogPublishRouteSecurityResolverForTest(),
		CatalogGuardSnapshot:                catalogPublishGuardSnapshotForTest(),
		CatalogPublishApprovalVerifier:      catalog.NewStoredPublishApprovalVerifier(store),
		IdempotencyStore:                    idempotency.NewMemoryStoreWithClock(fixedCatalogPublishRouteNow),
		IdempotencyAuditWriter:              &audit.MemoryWriter{},
		Now:                                 fixedCatalogPublishRouteNow,
	})

	response := serveCatalogPublishRoute(t, handler, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("publish route status = %d, want 202 for %d-byte body: %s", response.Code, len(body), response.Body.String())
	}
	if store.ApplyCount() != 1 {
		t.Fatalf("publish route apply count = %d, want 1", store.ApplyCount())
	}
}

func TestCatalogPublishWrongStoreOutletReturnsDomainProblemAfterRouteAuth(t *testing.T) {
	store := catalog.NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRouteRequest()
	request.StoreID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                         api.EnvironmentLocal,
		Listener:                            api.ListenerInternal,
		CatalogPublishDataSource:            store,
		CatalogPublishRouteSecurityResolver: catalogPublishRouteSecurityResolverForTest(),
		CatalogGuardSnapshot:                catalogPublishGuardSnapshotForTest(),
		CatalogPublishApprovalVerifier:      catalog.NewStoredPublishApprovalVerifier(store),
		IdempotencyStore:                    idempotency.NewMemoryStoreWithClock(fixedCatalogPublishRouteNow),
		IdempotencyAuditWriter:              &audit.MemoryWriter{},
		Now:                                 fixedCatalogPublishRouteNow,
	})

	response := serveCatalogPublishRoute(t, handler, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404: body=%s audit_entries=%#v", response.Code, response.Body.String(), store.AuditEntries())
	}
	assertRouteProblem(t, response, http.StatusNotFound, string(catalog.ProblemWrongStoreOrOutlet))
	if store.ApplyCount() != 0 {
		t.Fatalf("wrong store publish route applied %d times, want 0", store.ApplyCount())
	}
}

func TestCatalogPublishPublicListenerHidesRouteWithoutApply(t *testing.T) {
	store := catalog.NewMemoryPublishApplyDataSource()
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                    api.EnvironmentLocal,
		Listener:                       api.ListenerPublic,
		CatalogPublishDataSource:       store,
		CatalogGuardSnapshot:           catalogPublishGuardSnapshotForTest(),
		CatalogPublishApprovalVerifier: catalog.NewStoredPublishApprovalVerifier(store),
		IdempotencyStore:               idempotency.NewMemoryStoreWithClock(fixedCatalogPublishRouteNow),
		IdempotencyAuditWriter:         &audit.MemoryWriter{},
		Now:                            fixedCatalogPublishRouteNow,
	})

	response := serveCatalogPublishRoute(t, handler, validCatalogPublishRouteRequest())

	if response.Code != http.StatusNotFound {
		t.Fatalf("public publish route status = %d, want 404: %s", response.Code, response.Body.String())
	}
	if store.ApplyCount() != 0 {
		t.Fatalf("public listener must not apply rows, got %d applies", store.ApplyCount())
	}
}

func apiRouteRecordMapForTest(t *testing.T) map[string]api.RouteRecord {
	t.Helper()
	result := map[string]api.RouteRecord{}
	for _, record := range api.RuntimeRouteRecords(testBuildInfo()) {
		result[routeKey(record.Method, record.Path)] = record
	}
	return result
}

func serveCatalogPublishRoute(t *testing.T, handler http.Handler, publishRequest catalog.PublishApplyRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(publishRequest)
	if err != nil {
		t.Fatalf("marshal publish route request: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/publish", bytes.NewReader(body))
	request.Header.Set(api.RequestIDHeader, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	request.Header.Set("X-Zapna-Tenant-ID", "11111111-1111-4111-8111-111111111111")
	request.Header.Set(idempotency.Header, "publish-route-idempotency-key")
	request.Header.Set("Authorization", "Bearer publish-route-token")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func catalogPublishRouteSecurityResolverForTest() RouteSecurityResolver {
	return func(_ *http.Request, record api.RouteRecord) (RouteSecurityContext, error) {
		return RouteSecurityContext{
			Actor: authz.Actor{
				ID:                  "service:local-route-actor",
				Type:                "service",
				TenantID:            "11111111-1111-4111-8111-111111111111",
				Capabilities:        []string{record.Capability},
				MembershipTenantIDs: []string{"11111111-1111-4111-8111-111111111111"},
			},
			TenantInput: authz.TenantResolutionInput{
				AuthenticatedTenantID: "11111111-1111-4111-8111-111111111111",
				ObjectTenantID:        "11111111-1111-4111-8111-111111111111",
				WorkerSourceTenantID:  "11111111-1111-4111-8111-111111111111",
			},
			Object: authz.Object{
				ID:                 "33333333-3333-4333-8333-333333333333",
				Type:               "catalog_publish_scope",
				TenantID:           "11111111-1111-4111-8111-111111111111",
				ProviderAccountRef: "22222222-2222-4222-8222-222222222222",
				Exists:             true,
			},
		}, nil
	}
}

func assertRouteProblem(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status {
		t.Fatalf("status = %d, want %d: %s", response.Code, status, response.Body.String())
	}
	var problem api.Problem
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("problem response is not JSON: %v; body=%s", err, response.Body.String())
	}
	if problem.Code != code {
		t.Fatalf("problem code = %q, want %q; body=%s", problem.Code, code, response.Body.String())
	}
}

func validCatalogPublishRouteRequest() catalog.PublishApplyRequest {
	mrp := int64(12000)
	selling := int64(9900)
	request := catalog.PublishApplyRequest{
		StoreID:             "22222222-2222-4222-8222-222222222222",
		OutletID:            "33333333-3333-4333-8333-333333333333",
		SourceImportRunID:   "44444444-4444-4444-8444-444444444444",
		Approved:            true,
		ApprovedEvidenceRef: "approval:approval-001",
		ApprovedByActorID:   "55555555-5555-4555-8555-555555555555",
		ApprovedAt:          fixedCatalogPublishRouteNow().Add(-time.Minute),
		Rows: []catalog.PublishApplyRow{{
			Category: catalog.PublishCategoryInput{
				CategoryID:  "66666666-6666-4666-8666-666666666666",
				DisplayName: "Staples",
				SortOrder:   10,
				Status:      string(catalog.CategoryStatusActive),
			},
			Product: catalog.PublishProductInput{
				ProductID:     "77777777-7777-4777-8777-777777777777",
				DisplayName:   "Basmati Rice",
				Brand:         "Zapna",
				PackSize:      "1 kg",
				UnitOfMeasure: "kg",
				Barcode:       "8901234567890",
				LocalSKU:      "RICE-001",
				Status:        string(catalog.ProductStatusPublished),
			},
			Listing: catalog.PublishListingInput{
				ListingID:         "88888888-8888-4888-8888-888888888888",
				ProductID:         "77777777-7777-4777-8777-777777777777",
				CategoryID:        "66666666-6666-4666-8666-666666666666",
				MRPPaise:          &mrp,
				SellingPricePaise: &selling,
				IsOrderable:       true,
				Status:            string(catalog.ListingStatusPublished),
				Version:           1,
			},
			Stock: catalog.PublishStockInput{
				StockSnapshotID:   "99999999-9999-4999-8999-999999999999",
				ListingID:         "88888888-8888-4888-8888-888888888888",
				QuantityAvailable: "4.000",
				StockState:        string(catalog.StockStateInStock),
				FreshnessAt:       fixedCatalogPublishRouteNow().Add(-2 * time.Minute),
				Version:           1,
			},
		}},
	}
	request.ApprovedEvidenceHash = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	return request
}

func catalogPublishRouteApprovalRecord(request catalog.PublishApplyRequest) catalog.PublishApprovedApplyRecord {
	return catalog.PublishApprovedApplyRecord{
		TenantID:             "11111111-1111-4111-8111-111111111111",
		StoreID:              request.StoreID,
		OutletID:             request.OutletID,
		SourceImportRunID:    request.SourceImportRunID,
		ApprovedEvidenceRef:  request.ApprovedEvidenceRef,
		ApprovedEvidenceHash: request.ApprovedEvidenceHash,
		ApprovedRowsHash:     catalog.ComputePublishApprovedRowsHash(request.Rows),
		ApprovedByActorID:    request.ApprovedByActorID,
		ApprovedAt:           request.ApprovedAt.UTC(),
		ApprovedRowCount:     len(request.Rows),
		State:                catalog.PublishApprovalStateApproved,
	}
}

func repeatedCatalogPublishRouteRows(row catalog.PublishApplyRow, count int) []catalog.PublishApplyRow {
	rows := make([]catalog.PublishApplyRow, count)
	for i := range rows {
		rows[i] = row
	}
	return rows
}

func catalogPublishGuardSnapshotForTest() catalog.CatalogGuardSnapshot {
	return catalog.CatalogGuardSnapshot{
		SnapshotAvailable:         true,
		PublishApplyEnabled:       true,
		SecurityBoundaryInvariant: true,
	}
}

func fixedCatalogPublishRouteNow() time.Time {
	return time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC)
}
