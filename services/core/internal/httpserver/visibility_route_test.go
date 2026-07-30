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

func TestCatalogVisibilityRouteIsOperatorScopedAndIdempotent(t *testing.T) {
	record, ok := apiRouteRecordMapForTest(t)[routeKey(http.MethodPost, "/v1/operator/catalog/listings/{listing_id}/visibility")]
	if !ok {
		t.Fatal("runtime route records missing V2-024 operator visibility route")
	}
	if record.Internal || record.AuthClass != api.AuthClassBearer || record.AuthAudience != "operator" ||
		record.TenantSource != api.TenantSourceJWTMembership || record.Capability != "catalog.visibility.write" ||
		record.ObjectPredicate != authz.PredicateOperatorTenantMembership ||
		record.IdempotencyScope != "catalog.operator_visibility.v1" || record.AuditEvent != "catalog.visibility.updated" {
		t.Fatalf("visibility route metadata = %#v", record)
	}
	for _, capability := range []string{"catalog.visibility.hide", "catalog.visibility.unhide", "catalog.visibility.pause"} {
		found := false
		for _, candidate := range record.Capabilities {
			if candidate == capability {
				found = true
			}
		}
		if !found {
			t.Fatalf("visibility route capabilities = %#v, want %q", record.Capabilities, capability)
		}
	}
}

func TestCatalogVisibilityRouteReplaysAndRejectsKeyReuse(t *testing.T) {
	state := catalogVisibilityRouteState()
	store := catalog.NewMemoryVisibilityDataSource()
	store.SetListing(state)
	idempotencyStore := &capturingIdempotencyStore{MemoryStore: idempotency.NewMemoryStore()}
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                            api.EnvironmentLocal,
		Listener:                               api.ListenerPublic,
		CatalogVisibilityDataSource:            store,
		CatalogVisibilityRouteSecurityResolver: catalogVisibilityRouteSecurityResolverForTest(catalogVisibilityCapabilities()),
		CatalogGuardSnapshot:                   catalogVisibilityGuardForTest(),
		IdempotencyStore:                       idempotencyStore,
		IdempotencyAuditWriter:                 &audit.MemoryWriter{},
		Now:                                    fixedCatalogSnapshotRouteNow,
	})

	request := catalogVisibilityRouteRequest(state, catalog.VisibilityActionHide)
	first := serveCatalogVisibilityRoute(t, handler, request, "visibility-route-replay-key")
	replay := serveCatalogVisibilityRoute(t, handler, request, "visibility-route-replay-key")
	conflicting := request
	conflicting.ReasonCode = "incident_response"
	conflict := serveCatalogVisibilityRoute(t, handler, conflicting, "visibility-route-replay-key")

	if first.Code != http.StatusOK {
		t.Fatalf("visibility first response = %d, want 200: %s", first.Code, first.Body.String())
	}
	if replay.Code != http.StatusOK || replay.Header().Get("X-Zapna-Idempotency-Replayed") != "true" || replay.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("visibility replay = %d / %q / %q: %s", replay.Code, replay.Header().Get("X-Zapna-Idempotency-Replayed"), replay.Header().Get("Idempotency-Replayed"), replay.Body.String())
	}
	assertRouteProblem(t, conflict, http.StatusConflict, "idempotency.key_reuse")
	if store.UpdateCount() != 1 {
		t.Fatalf("visibility updates = %d, want one after completed replay", store.UpdateCount())
	}
}

func TestCatalogVisibilityRouteReplaysWhenIdempotencyHashEchoIsAdded(t *testing.T) {
	state := catalogVisibilityRouteState()
	store := catalog.NewMemoryVisibilityDataSource()
	store.SetListing(state)
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                            api.EnvironmentLocal,
		Listener:                               api.ListenerPublic,
		CatalogVisibilityDataSource:            store,
		CatalogVisibilityRouteSecurityResolver: catalogVisibilityRouteSecurityResolverForTest(catalogVisibilityCapabilities()),
		CatalogGuardSnapshot:                   catalogVisibilityGuardForTest(),
		IdempotencyStore:                       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter:                 &audit.MemoryWriter{},
		Now:                                    fixedCatalogSnapshotRouteNow,
	})
	const key = "visibility-route-hash-echo-key"
	request := catalogVisibilityRouteRequest(state, catalog.VisibilityActionHide)
	first := serveCatalogVisibilityRoute(t, handler, request, key)
	request.IdempotencyKeyHash = audit.SafeIdempotencyReference(key)
	replay := serveCatalogVisibilityRoute(t, handler, request, key)

	if first.Code != http.StatusOK {
		t.Fatalf("visibility first response = %d, want 200: %s", first.Code, first.Body.String())
	}
	if replay.Code != http.StatusOK || replay.Header().Get("X-Zapna-Idempotency-Replayed") != "true" {
		t.Fatalf("visibility hash-echo replay = %d / %q: %s", replay.Code, replay.Header().Get("X-Zapna-Idempotency-Replayed"), replay.Body.String())
	}
	if store.UpdateCount() != 1 {
		t.Fatalf("visibility updates = %d, want one after hash-echo replay", store.UpdateCount())
	}
}

func TestCatalogVisibilityRouteRequiresIdempotencyKey(t *testing.T) {
	state := catalogVisibilityRouteState()
	store := catalog.NewMemoryVisibilityDataSource()
	store.SetListing(state)
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                            api.EnvironmentLocal,
		Listener:                               api.ListenerPublic,
		CatalogVisibilityDataSource:            store,
		CatalogVisibilityRouteSecurityResolver: catalogVisibilityRouteSecurityResolverForTest(catalogVisibilityCapabilities()),
		CatalogGuardSnapshot:                   catalogVisibilityGuardForTest(),
		IdempotencyStore:                       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter:                 &audit.MemoryWriter{},
		Now:                                    fixedCatalogSnapshotRouteNow,
	})
	request := catalogVisibilityRouteRequest(state, catalog.VisibilityActionHide)
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal visibility request: %v", err)
	}
	r := httptest.NewRequest(http.MethodPost, "/v1/operator/catalog/listings/"+request.ListingID+"/visibility", bytes.NewReader(body))
	r.Header.Set(api.RequestIDHeader, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	r.Header.Set("Authorization", "Bearer visibility-route-token")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, r)

	assertRouteProblem(t, response, http.StatusBadRequest, "idempotency.key_missing")
	if store.UpdateCount() != 0 {
		t.Fatalf("missing idempotency key changed %d listings", store.UpdateCount())
	}
}

func TestCatalogVisibilityRouteDeniesActionCapabilityBeforeIdempotency(t *testing.T) {
	state := catalogVisibilityRouteState()
	store := catalog.NewMemoryVisibilityDataSource()
	store.SetListing(state)
	idempotencyStore := &capturingIdempotencyStore{MemoryStore: idempotency.NewMemoryStore()}
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                            api.EnvironmentLocal,
		Listener:                               api.ListenerPublic,
		CatalogVisibilityDataSource:            store,
		CatalogVisibilityRouteSecurityResolver: catalogVisibilityRouteSecurityResolverForTest([]string{"catalog.visibility.write"}),
		CatalogGuardSnapshot:                   catalogVisibilityGuardForTest(),
		IdempotencyStore:                       idempotencyStore,
		IdempotencyAuditWriter:                 &audit.MemoryWriter{},
		Now:                                    fixedCatalogSnapshotRouteNow,
	})

	response := serveCatalogVisibilityRoute(t, handler, catalogVisibilityRouteRequest(state, catalog.VisibilityActionHide), "visibility-route-capability-key")
	assertRouteProblem(t, response, http.StatusForbidden, "auth.capability_denied")
	if store.UpdateCount() != 0 || len(idempotencyStore.began) != 0 {
		t.Fatalf("capability denial must happen before idempotency/mutation: updates=%d idempotency=%#v", store.UpdateCount(), idempotencyStore.began)
	}
}

func TestCatalogVisibilityRouteRejectsDisabledGuardWithoutMutation(t *testing.T) {
	state := catalogVisibilityRouteState()
	store := catalog.NewMemoryVisibilityDataSource()
	store.SetListing(state)
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                            api.EnvironmentLocal,
		Listener:                               api.ListenerPublic,
		CatalogVisibilityDataSource:            store,
		CatalogVisibilityRouteSecurityResolver: catalogVisibilityRouteSecurityResolverForTest(catalogVisibilityCapabilities()),
		CatalogGuardSnapshot:                   catalog.CatalogGuardSnapshot{SnapshotAvailable: true, SecurityBoundaryInvariant: true},
		IdempotencyStore:                       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter:                 &audit.MemoryWriter{},
		Now:                                    fixedCatalogSnapshotRouteNow,
	})

	response := serveCatalogVisibilityRoute(t, handler, catalogVisibilityRouteRequest(state, catalog.VisibilityActionHide), "visibility-route-disabled-key")
	assertRouteProblem(t, response, http.StatusNotFound, string(catalog.ProblemFeatureDisabled))
	if store.UpdateCount() != 0 {
		t.Fatalf("disabled visibility guard changed %d listings", store.UpdateCount())
	}
}

func TestCatalogVisibilityRouteProductionDefaultsToFeatureDisabledBeforeMissingResolver(t *testing.T) {
	state := catalogVisibilityRouteState()
	store := catalog.NewMemoryVisibilityDataSource()
	store.SetListing(state)
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                 api.EnvironmentProduction,
		Listener:                    api.ListenerPublic,
		CatalogVisibilityDataSource: store,
		CatalogGuardSnapshot:        catalog.CatalogGuardSnapshot{SnapshotAvailable: true, SecurityBoundaryInvariant: true},
		IdempotencyStore:            idempotency.NewMemoryStore(),
		IdempotencyAuditWriter:      &audit.MemoryWriter{},
		Now:                         fixedCatalogSnapshotRouteNow,
	})

	response := serveCatalogVisibilityRoute(t, handler, catalogVisibilityRouteRequest(state, catalog.VisibilityActionHide), "visibility-route-production-disabled-key")
	assertRouteProblem(t, response, http.StatusNotFound, string(catalog.ProblemFeatureDisabled))
	if response.Header().Get("RateLimit-Limit") == "" {
		t.Fatalf("production disabled visibility response bypassed route rate limiting: %#v", response.Header())
	}
	if store.UpdateCount() != 0 {
		t.Fatalf("production disabled visibility guard changed %d listings", store.UpdateCount())
	}
}

func TestCatalogVisibilityRouteRejectsUntrustedObjectScopeBeforeMutation(t *testing.T) {
	state := catalogVisibilityRouteState()
	store := catalog.NewMemoryVisibilityDataSource()
	store.SetListing(state)
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                 api.EnvironmentLocal,
		Listener:                    api.ListenerPublic,
		CatalogVisibilityDataSource: store,
		CatalogVisibilityRouteSecurityResolver: func(_ *http.Request, _ api.RouteRecord) (RouteSecurityContext, error) {
			return RouteSecurityContext{
				Actor: authz.Actor{
					ID:                  "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb",
					Type:                "tenant_member",
					TenantID:            state.Listing.TenantID,
					Capabilities:        catalogVisibilityCapabilities(),
					MembershipTenantIDs: []string{state.Listing.TenantID},
				},
				TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: state.Listing.TenantID, ObjectTenantID: state.Listing.TenantID},
				Object:      authz.Object{ID: "catalog-visibility", Type: "catalog", TenantID: state.Listing.TenantID, Exists: true},
			}, nil
		},
		CatalogGuardSnapshot:   catalogVisibilityGuardForTest(),
		IdempotencyStore:       idempotency.NewMemoryStore(),
		IdempotencyAuditWriter: &audit.MemoryWriter{},
		Now:                    fixedCatalogSnapshotRouteNow,
	})

	response := serveCatalogVisibilityRoute(t, handler, catalogVisibilityRouteRequest(state, catalog.VisibilityActionHide), "visibility-route-untrusted-scope-key")
	assertRouteProblem(t, response, http.StatusForbidden, "tenant.context_ambiguous")
	if store.UpdateCount() != 0 {
		t.Fatalf("untrusted scope changed %d listings", store.UpdateCount())
	}
}

func catalogVisibilityRouteState() catalog.VisibilityListingState {
	state := catalog.VisibilityListingState{ProductStatus: catalog.ProductStatusPublished, CategoryStatus: catalog.CategoryStatusActive, ProductImageUploadID: "88888888-8888-4888-8888-888888888888", StockQuantity: "4.000", StockSourceImportRunID: "99999999-9999-4999-8999-999999999999"}
	state.Listing.TenantID = "11111111-1111-4111-8111-111111111111"
	state.Listing.StoreID = "22222222-2222-4222-8222-222222222222"
	state.Listing.OutletID = "33333333-3333-4333-8333-333333333333"
	state.Listing.ListingID = "44444444-4444-4444-8444-444444444444"
	state.Listing.ProductID = "55555555-5555-4555-8555-555555555555"
	state.Listing.CategoryID = "66666666-6666-4666-8666-666666666666"
	state.Listing.IsOrderable = true
	state.Listing.Status = string(catalog.ListingStatusPublished)
	state.Listing.SourceImportRunID = "77777777-7777-4777-8777-777777777777"
	state.Listing.Version = 42
	return state
}

func catalogVisibilityRouteRequest(state catalog.VisibilityListingState, action catalog.VisibilityAction) catalog.VisibilityRequest {
	return catalog.VisibilityRequest{
		StoreID:                state.Listing.StoreID,
		OutletID:               state.Listing.OutletID,
		ListingID:              state.Listing.ListingID,
		Action:                 string(action),
		ReasonCode:             "inventory_review",
		ExpectedListingVersion: state.Listing.Version,
	}
}

func catalogVisibilityRouteSecurityResolverForTest(capabilities []string) RouteSecurityResolver {
	return func(_ *http.Request, _ api.RouteRecord) (RouteSecurityContext, error) {
		return RouteSecurityContext{
			Actor:       authz.Actor{ID: "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb", Type: "tenant_member", TenantID: "11111111-1111-4111-8111-111111111111", Capabilities: capabilities, MembershipTenantIDs: []string{"11111111-1111-4111-8111-111111111111"}},
			TenantInput: authz.TenantResolutionInput{AuthenticatedTenantID: "11111111-1111-4111-8111-111111111111", ObjectTenantID: "11111111-1111-4111-8111-111111111111"},
			Object:      authz.Object{ID: "33333333-3333-4333-8333-333333333333", Type: "catalog_visibility_scope", TenantID: "11111111-1111-4111-8111-111111111111", ProviderAccountRef: "22222222-2222-4222-8222-222222222222", Exists: true},
		}, nil
	}
}

func catalogVisibilityCapabilities() []string {
	return []string{"catalog.visibility.write", "catalog.visibility.hide", "catalog.visibility.unhide", "catalog.visibility.pause"}
}

func catalogVisibilityGuardForTest() catalog.CatalogGuardSnapshot {
	return catalog.CatalogGuardSnapshot{SnapshotAvailable: true, OperatorVisibilityEnabled: true, SecurityBoundaryInvariant: true}
}

func serveCatalogVisibilityRoute(t *testing.T, handler http.Handler, request catalog.VisibilityRequest, idempotencyKey string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal visibility request: %v", err)
	}
	r := httptest.NewRequest(http.MethodPost, "/v1/operator/catalog/listings/"+request.ListingID+"/visibility", bytes.NewReader(body))
	r.Header.Set(api.RequestIDHeader, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	r.Header.Set(idempotency.Header, idempotencyKey)
	r.Header.Set("Authorization", "Bearer visibility-route-token")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, r)
	return response
}
