package httpserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/catalog"
	"github.com/zapna/core/internal/idempotency"
)

func TestPrimaryImageRouteIsOperatorScopedAndIdempotent(t *testing.T) {
	record, ok := apiRouteRecordMapForTest(t)[routeKey(http.MethodPost, "/v1/operator/catalog/listings/{listing_id}/primary-image")]
	if !ok {
		t.Fatal("runtime route records missing primary-image attachment route")
	}
	if record.Internal || record.AuthClass != api.AuthClassBearer ||
		record.AuthAudience != "operator" ||
		record.TenantSource != api.TenantSourceJWTMembership ||
		record.Capability != authz.CapabilityCatalogImportApply ||
		record.ObjectPredicate != authz.PredicateOperatorTenantMembership ||
		record.IdempotencyScope != "catalog.primary_image.attach.v1" ||
		record.AuditEvent != "catalog.primary_image.attached" {
		t.Fatalf("primary-image route metadata = %#v", record)
	}
}

func TestPrimaryImageOperatorCatalogRouteUsesExistingReadCapability(t *testing.T) {
	record, ok := apiRouteRecordMapForTest(t)[routeKey(http.MethodGet, "/v1/operator/catalog/listings")]
	if !ok {
		t.Fatal("runtime route records missing operator catalog route")
	}
	if record.Internal || record.AuthClass != api.AuthClassBearer ||
		record.AuthAudience != "operator" ||
		record.TenantSource != api.TenantSourceJWTMembership ||
		record.Capability != authz.CapabilityCatalogImportRunRead ||
		record.ObjectPredicate != authz.PredicateOperatorTenantMembership ||
		record.IdempotencyScope != "" {
		t.Fatalf("operator catalog route metadata = %#v", record)
	}
}

func TestPrimaryImageRouteRequiresIdempotencyBeforeDependencyAccess(t *testing.T) {
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                            api.EnvironmentLocal,
		Listener:                               api.ListenerPublic,
		CatalogVisibilityRouteSecurityResolver: catalogVisibilityRouteSecurityResolverForTest([]string{authz.CapabilityCatalogImportApply}),
		CatalogGuardSnapshot:                   catalogVisibilityGuardForTest(),
		IdempotencyStore:                       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter:                 &audit.MemoryWriter{},
		Now:                                    fixedCatalogSnapshotRouteNow,
	})
	request := catalog.PrimaryImageRequest{
		StoreID:                "22222222-2222-4222-8222-222222222222",
		OutletID:               "33333333-3333-4333-8333-333333333333",
		ListingID:              "44444444-4444-4444-8444-444444444444",
		ImageUploadID:          "88888888-8888-4888-8888-888888888888",
		ExpectedListingVersion: 42,
	}
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal primary-image request: %v", err)
	}
	httpRequest := httptest.NewRequest(
		http.MethodPost,
		"/v1/operator/catalog/listings/"+request.ListingID+"/primary-image",
		bytes.NewReader(body),
	)
	httpRequest.Header.Set(api.RequestIDHeader, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	httpRequest.Header.Set("Authorization", "Bearer operator-token")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httpRequest)

	assertRouteProblem(t, response, http.StatusBadRequest, "idempotency.key_missing")
}
