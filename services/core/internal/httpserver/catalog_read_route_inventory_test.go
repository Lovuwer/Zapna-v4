package httpserver

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	"github.com/zapna/core/internal/catalog"
	coredb "github.com/zapna/core/internal/db"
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

func TestCatalogPublishProductionRouteRequiresInternalAPIVersionBeforeApply(t *testing.T) {
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment: api.EnvironmentProduction,
		Listener:    api.ListenerInternal,
	})
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/publish", nil)
	request.RemoteAddr = "10.0.0.10:12345"
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	assertProblem(t, response, http.StatusUpgradeRequired, "api.internal_version_unsupported")
}

func TestCatalogSnapshotRouteIsInternalOnly(t *testing.T) {
	records := apiRouteRecordMapForTest(t)
	record, ok := records[routeKey(http.MethodPost, "/v1/internal/catalog/listings/{listing_id}/snapshot")]
	if !ok {
		t.Fatalf("runtime route records missing V2-024 snapshot route")
	}
	if !record.Internal || record.AuthClass != "service_token" || record.IdempotencyScope == "" ||
		record.Capability != "catalog.checkout.snapshot" {
		t.Fatalf("snapshot route must be internal service-token and idempotent: %#v", record)
	}
}

func TestCatalogSnapshotInternalRouteReplaysCompletedResponse(t *testing.T) {
	row := snapshotRouteRowFixture()
	store := catalog.NewMemorySnapshotDataSource()
	store.SetSnapshot(row)
	idempotencyStore := &capturingIdempotencyStore{MemoryStore: idempotency.NewMemoryStore()}
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                          api.EnvironmentLocal,
		Listener:                             api.ListenerInternal,
		CatalogSnapshotDataSource:            store,
		CatalogSnapshotRouteSecurityResolver: catalogSnapshotRouteSecurityResolverForTest(),
		CatalogGuardSnapshot:                 catalogSnapshotGuardSnapshotForTest(),
		IdempotencyStore:                     idempotencyStore,
		IdempotencyAuditWriter:               &audit.MemoryWriter{},
		Now:                                  fixedCatalogSnapshotRouteNow,
	})

	first := serveCatalogSnapshotRoute(t, handler, row, "snapshot-route-replay-key")
	replay := serveCatalogSnapshotRoute(t, handler, row, "snapshot-route-replay-key")

	if first.Code != http.StatusOK {
		t.Fatalf("snapshot route status = %d, want 200: %s", first.Code, first.Body.String())
	}
	if replay.Code != http.StatusOK ||
		replay.Header().Get("X-Zapna-Idempotency-Replayed") != "true" ||
		replay.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("snapshot replay status/headers = %d/%q/%q began=%#v body=%s", replay.Code, replay.Header().Get("X-Zapna-Idempotency-Replayed"), replay.Header().Get("Idempotency-Replayed"), idempotencyStore.began, replay.Body.String())
	}
	if store.ReadCount() != 1 {
		t.Fatalf("snapshot route reads = %d, want one authoritative read after replay", store.ReadCount())
	}
}

func TestCatalogSnapshotPublicListenerHidesRouteWithoutRead(t *testing.T) {
	row := snapshotRouteRowFixture()
	store := catalog.NewMemorySnapshotDataSource()
	store.SetSnapshot(row)
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:               api.EnvironmentLocal,
		Listener:                  api.ListenerPublic,
		CatalogSnapshotDataSource: store,
		CatalogGuardSnapshot:      catalogSnapshotGuardSnapshotForTest(),
		IdempotencyStore:          idempotency.NewMemoryStore(),
		IdempotencyAuditWriter:    &audit.MemoryWriter{},
		Now:                       fixedCatalogSnapshotRouteNow,
	})

	response := serveCatalogSnapshotRoute(t, handler, row, "snapshot-public-hidden-key")

	if response.Code != http.StatusNotFound {
		t.Fatalf("public snapshot route status = %d, want 404: %s", response.Code, response.Body.String())
	}
	if store.ReadCount() != 0 {
		t.Fatalf("public listener must not read catalog snapshot, got %d reads", store.ReadCount())
	}
}

func TestCatalogPublishInternalRouteAppliesThroughServerControls(t *testing.T) {
	store := catalog.NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRouteRequest()
	store.SetApprovedPublish(catalogPublishRouteApprovalRecord(request))
	writer := &audit.MemoryWriter{}
	idempotencyStore := newCatalogPublishRouteIdempotencyStore()
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                         api.EnvironmentLocal,
		Listener:                            api.ListenerInternal,
		CatalogPublishDataSource:            store,
		CatalogPublishCommandResolver:       catalogPublishCommandResolverForTest(),
		CatalogPublishRouteSecurityResolver: catalogPublishRouteSecurityResolverForTest(),
		CatalogGuardSnapshot:                catalogPublishGuardSnapshotForTest(),
		CatalogPublishApprovalVerifier:      catalog.NewStoredPublishApprovalVerifier(store),
		IdempotencyStore:                    idempotencyStore,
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

	replay := serveCatalogPublishRoute(t, handler, request)
	if replay.Code != http.StatusAccepted ||
		replay.Header().Get("X-Zapna-Idempotency-Replayed") != "true" ||
		replay.Header().Get("Idempotency-Replayed") != "true" {
		t.Fatalf("publish replay status/headers = %d/%q/%q: %s",
			replay.Code,
			replay.Header().Get("X-Zapna-Idempotency-Replayed"),
			replay.Header().Get("Idempotency-Replayed"),
			replay.Body.String())
	}
	if store.ApplyCount() != 1 {
		t.Fatalf("publish replay apply count = %d, want 1", store.ApplyCount())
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
	idempotencyStore := newCatalogPublishRouteIdempotencyStore()
	handler := NewWithOptions(testBuildInfo(), Options{
		Environment:                         api.EnvironmentLocal,
		Listener:                            api.ListenerInternal,
		CatalogPublishDataSource:            store,
		CatalogPublishCommandResolver:       catalogPublishCommandResolverForTest(),
		CatalogPublishRouteSecurityResolver: catalogPublishRouteSecurityResolverForTest(),
		CatalogGuardSnapshot:                catalogPublishGuardSnapshotForTest(),
		CatalogPublishApprovalVerifier:      catalog.NewStoredPublishApprovalVerifier(store),
		IdempotencyStore:                    idempotencyStore,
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

type catalogPublishRouteIdempotencyStore struct {
	*idempotency.MemoryStore
}

func newCatalogPublishRouteIdempotencyStore() *catalogPublishRouteIdempotencyStore {
	return &catalogPublishRouteIdempotencyStore{
		MemoryStore: idempotency.NewMemoryStoreWithClock(fixedCatalogPublishRouteNow),
	}
}

func (s *catalogPublishRouteIdempotencyStore) LoadStoredReplay(
	ctx context.Context,
	tenantID string,
	scope string,
	key string,
	requestHash string,
) (idempotency.Record, error) {
	if completion, ok := idempotency.CommittedStoredResponseFromContext(ctx); ok {
		if err := s.CompleteInProgressCAS(
			ctx,
			completion.TenantID,
			completion.Scope,
			completion.Key,
			completion.RequestHash,
			completion.AttemptID,
			completion.ResponseStatus,
			completion.ResponseBody,
		); err != nil {
			return idempotency.Record{}, err
		}
	}
	return s.MemoryStore.LoadStoredReplay(ctx, tenantID, scope, key, requestHash)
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

func serveCatalogSnapshotRoute(t *testing.T, handler http.Handler, row coredb.CheckoutListingSnapshot, idempotencyKey string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(validCatalogSnapshotRouteRequest(row))
	if err != nil {
		t.Fatalf("marshal snapshot route request: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/listings/"+row.ListingID+"/snapshot", bytes.NewReader(body))
	request.Header.Set(api.RequestIDHeader, "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb")
	request.Header.Set("X-Zapna-Tenant-ID", "11111111-1111-4111-8111-111111111111")
	request.Header.Set(idempotency.Header, idempotencyKey)
	request.Header.Set("Authorization", "Bearer snapshot-route-token")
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

func catalogSnapshotRouteSecurityResolverForTest() RouteSecurityResolver {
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
				Type:               "catalog_snapshot_scope",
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
				ImageUploadID: "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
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

func catalogPublishCommandResolverForTest() catalog.PublishApplyCommandResolver {
	return catalog.PublishApplyCommandResolverFunc(func(_ context.Context, request catalog.PublishApplyRequest) (catalog.PublishApplyCommand, error) {
		facts := make([]catalog.PublishApplyCompatibilityFacts, len(request.Rows))
		for index := range request.Rows {
			// Compatibility is deliberately non-wire. This fixture resolver stands
			// in for the trusted V2-025 command seam and must not read facts from
			// the decoded HTTP body.
			facts[index] = catalog.PublishApplyCompatibilityFacts{
				CatalogKind:       catalog.CatalogKindPackaged,
				PrimaryImageState: catalog.PrimaryImageStateReady,
			}
		}
		return catalog.PublishApplyCommand{Compatibility: facts}, nil
	})
}

func validCatalogSnapshotRouteRequest(row coredb.CheckoutListingSnapshot) catalog.SnapshotRequest {
	return catalog.SnapshotRequest{
		StoreID:                row.StoreID,
		OutletID:               row.OutletID,
		ListingID:              row.ListingID,
		ExpectedListingVersion: row.ListingVersion,
		ExpectedStockVersion:   row.StockVersion.Int64,
		RequestedQuantity:      "1.000",
		SourceAuthority:        string(catalog.SourceAuthorityZapnaPublishedCatalog),
		SourceRef:              "listing:listing_44444444",
	}
}

func snapshotRouteRowFixture() coredb.CheckoutListingSnapshot {
	now := fixedCatalogSnapshotRouteNow().Add(-time.Minute)
	return coredb.CheckoutListingSnapshot{
		TenantID:                 "11111111-1111-4111-8111-111111111111",
		StoreID:                  "22222222-2222-4222-8222-222222222222",
		OutletID:                 "33333333-3333-4333-8333-333333333333",
		ListingID:                "44444444-4444-4444-8444-444444444444",
		ProductID:                "55555555-5555-4555-8555-555555555555",
		ProductDisplayName:       "Basmati Rice",
		Brand:                    sql.NullString{String: "Zapna", Valid: true},
		PackSize:                 "1 kg",
		UnitOfMeasure:            "kg",
		Barcode:                  sql.NullString{String: "8901234567890", Valid: true},
		LocalSKU:                 sql.NullString{String: "RICE-001", Valid: true},
		ImageUploadID:            sql.NullString{String: "66666666-6666-4666-8666-666666666666", Valid: true},
		CatalogKind:              string(catalog.CatalogKindPackaged),
		CategoryID:               "77777777-7777-4777-8777-777777777777",
		CategoryDisplayName:      "Staples",
		CategorySortOrder:        10,
		MRPpaise:                 sql.NullInt32{Int32: 12000, Valid: true},
		SellingPricePaise:        sql.NullInt32{Int32: 9900, Valid: true},
		IsOrderable:              true,
		PrimaryImageState:        string(catalog.PrimaryImageStateReady),
		ListingStatus:            string(catalog.ListingStatusPublished),
		ListingVersion:           42,
		ListingSourceImportRunID: "88888888-8888-4888-8888-888888888888",
		QuantityAvailable:        sql.NullString{String: "4.000", Valid: true},
		StockState:               sql.NullString{String: string(catalog.StockStateInStock), Valid: true},
		StockVersion:             sql.NullInt64{Int64: 7, Valid: true},
		StockSourceImportRunID:   sql.NullString{String: "99999999-9999-4999-8999-999999999999", Valid: true},
		FreshnessAt:              sql.NullTime{Time: now, Valid: true},
	}
}

func catalogPublishRouteApprovalRecord(request catalog.PublishApplyRequest) catalog.PublishApprovedApplyRecord {
	// Compatibility facts are trusted command output and are intentionally not
	// accepted from the HTTP body. Seed the approval hash from the resolved
	// command projection so verification remains bound to the post-resolution
	// rows while the wire fixture stays compatibility-free.
	approvedRows := append([]catalog.PublishApplyRow(nil), request.Rows...)
	for index := range approvedRows {
		approvedRows[index].Compatibility = catalog.PublishApplyCompatibilityFacts{
			CatalogKind:       catalog.CatalogKindPackaged,
			PrimaryImageState: catalog.PrimaryImageStateReady,
		}
	}
	return catalog.PublishApprovedApplyRecord{
		TenantID:             "11111111-1111-4111-8111-111111111111",
		StoreID:              request.StoreID,
		OutletID:             request.OutletID,
		SourceImportRunID:    request.SourceImportRunID,
		ApprovedEvidenceRef:  request.ApprovedEvidenceRef,
		ApprovedEvidenceHash: request.ApprovedEvidenceHash,
		ApprovedRowsHash:     catalog.ComputePublishApprovedRowsHash(approvedRows),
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

func catalogSnapshotGuardSnapshotForTest() catalog.CatalogGuardSnapshot {
	return catalog.CatalogGuardSnapshot{
		SnapshotAvailable:          true,
		OrderingEnabled:            true,
		SecurityBoundaryInvariant:  true,
		CheckoutRevalidationNeeded: true,
	}
}

func fixedCatalogPublishRouteNow() time.Time {
	return time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC)
}

func fixedCatalogSnapshotRouteNow() time.Time {
	return time.Date(2026, 7, 10, 12, 0, 0, 0, time.UTC)
}
