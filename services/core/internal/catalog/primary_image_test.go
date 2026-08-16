package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

func TestPrimaryImageReadyUploadMakesPublishedListingOrderable(t *testing.T) {
	store := primaryImageStoreFixture()
	writer := &audit.MemoryWriter{}
	handler := primaryImageHandlerForTest(store, writer)

	response := servePrimaryImage(t, handler, store.listing.Version)
	if response.Code != http.StatusOK {
		t.Fatalf("primary image status = %d, want 200: %s", response.Code, response.Body.String())
	}

	var envelope PrimaryImageEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode primary image response: %v", err)
	}
	got := envelope.Data.Listing
	if got.ListingID != store.listing.ListingID ||
		got.ProductID != store.product.ProductID ||
		got.ImageUploadID != primaryImageUploadID ||
		got.PrimaryImageRef != "images/products/safe.webp" ||
		got.PrimaryImageState != string(PrimaryImageStateReady) ||
		!got.IsOrderable ||
		got.Version != 43 {
		t.Fatalf("primary image listing = %#v", got)
	}
	if !store.product.ImageUploadID.Valid || store.product.ImageUploadID.String != primaryImageUploadID {
		t.Fatalf("product image upload = %#v", store.product.ImageUploadID)
	}
	if len(writer.Entries) != 1 ||
		writer.Entries[0].Action != "catalog.primary_image.attached" ||
		writer.Entries[0].Capability != primaryImageCapability {
		t.Fatalf("primary image audit entries = %#v", writer.Entries)
	}
}

func TestPrimaryImageReadyUploadPreservesHiddenListing(t *testing.T) {
	store := primaryImageStoreFixture()
	store.listing.Status = string(ListingStatusHidden)
	handler := primaryImageHandlerForTest(store, &audit.MemoryWriter{})

	response := servePrimaryImage(t, handler, store.listing.Version)
	if response.Code != http.StatusOK {
		t.Fatalf("primary image status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if store.listing.Status != string(ListingStatusHidden) || store.listing.IsOrderable {
		t.Fatalf("hidden listing became sellable: %#v", store.listing)
	}
	if store.listing.PrimaryImageState != string(PrimaryImageStateReady) {
		t.Fatalf("hidden listing image state = %q", store.listing.PrimaryImageState)
	}
}

func TestPrimaryImageRejectsUnsafeUploadWithoutMutation(t *testing.T) {
	store := primaryImageStoreFixture()
	store.readiness = ImageReadiness{Ready: false, Reason: ImageReadinessQuarantined}
	handler := primaryImageHandlerForTest(store, &audit.MemoryWriter{})

	response := servePrimaryImage(t, handler, store.listing.Version)
	assertPrimaryImageProblem(t, response, http.StatusNotFound, string(ProblemListingNotPublished))
	if store.productUpdates != 0 || store.listingUpdates != 0 {
		t.Fatalf("unsafe upload mutated product=%d listing=%d", store.productUpdates, store.listingUpdates)
	}
	if store.listing.PrimaryImageState != string(PrimaryImageStatePending) || store.listing.IsOrderable {
		t.Fatalf("unsafe upload changed listing: %#v", store.listing)
	}
}

func TestPrimaryImageRejectsStaleListingVersion(t *testing.T) {
	store := primaryImageStoreFixture()
	handler := primaryImageHandlerForTest(store, &audit.MemoryWriter{})

	response := servePrimaryImage(t, handler, store.listing.Version-1)
	assertPrimaryImageProblem(t, response, http.StatusConflict, string(ProblemStaleVersion))
	if store.productUpdates != 0 || store.listingUpdates != 0 {
		t.Fatalf("stale request mutated product=%d listing=%d", store.productUpdates, store.listingUpdates)
	}
}

func TestPrimaryImageCatalogListsImagePendingImports(t *testing.T) {
	store := primaryImageStoreFixture()
	handler := NewOperatorCatalogHTTPHandler(OperatorCatalogHTTPConfig{
		DataSource: store, GuardSnapshot: visibilityGuardForTest(),
		ScopeResolver: visibilityScopeResolverForTest(authz.CapabilityCatalogImportRunRead),
		Now:           fixedVisibilityNow,
	})
	request := httptest.NewRequest(http.MethodGet, "/v1/operator/catalog/listings?limit=20", nil)
	request.Header.Set(api.RequestIDHeader, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("operator catalog status = %d, want 200: %s", response.Code, response.Body.String())
	}
	var envelope OperatorCatalogEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode operator catalog: %v", err)
	}
	if len(envelope.Data.Listings) != 1 {
		t.Fatalf("operator catalog listings = %#v", envelope.Data.Listings)
	}
	got := envelope.Data.Listings[0]
	if got.ListingID != store.listing.ListingID || got.DisplayName != store.product.DisplayName ||
		got.PrimaryImageState != string(PrimaryImageStatePending) || got.IsOrderable ||
		got.Version != store.listing.Version || got.AvailableStock != "4.000" ||
		got.CategoryID != store.listing.CategoryID ||
		got.CategoryName != "Staples" ||
		got.StockSnapshotID != store.stock.StockSnapshotID ||
		got.StockVersion != store.stock.Version {
		t.Fatalf("operator catalog listing = %#v", got)
	}
}

const primaryImageUploadID = "88888888-8888-4888-8888-888888888888"

type primaryImageMemoryStore struct {
	product        coredb.CatalogProduct
	listing        coredb.CatalogListing
	stock          coredb.StockSnapshot
	readiness      ImageReadiness
	productUpdates int
	listingUpdates int
}

func primaryImageStoreFixture() *primaryImageMemoryStore {
	state := visibilityStateFixture()
	state.Listing.PrimaryImageState = string(PrimaryImageStatePending)
	state.Listing.IsOrderable = false
	store := &primaryImageMemoryStore{
		product: coredb.CatalogProduct{
			TenantID: state.Listing.TenantID, StoreID: state.Listing.StoreID, OutletID: state.Listing.OutletID,
			ProductID: state.Listing.ProductID, DisplayName: "Pilot rice", Brand: sql.NullString{String: "Zapna Pilot", Valid: true},
			PackSize: "1", UnitOfMeasure: "kg", LocalSKU: sql.NullString{String: "PILOT-1", Valid: true},
			CatalogKind: string(CatalogKindPackaged), Status: string(ProductStatusPublished),
		},
		listing: state.Listing,
		readiness: ImageReadiness{
			Ready: true, Reason: ImageReadinessReady, PrimaryImageRef: "images/products/safe.webp",
		},
	}
	store.stock = coredb.StockSnapshot{
		TenantID: store.listing.TenantID, StoreID: store.listing.StoreID, OutletID: store.listing.OutletID,
		StockSnapshotID: "99999999-9999-4999-8999-999999999999",
		ListingID:       store.listing.ListingID, Version: 7,
	}
	return store
}

func (s *primaryImageMemoryStore) WithTenant(ctx context.Context, _ coredb.TenantContext, fn func(context.Context, PrimaryImageQueries) error) error {
	productBefore, listingBefore := s.product, s.listing
	productUpdatesBefore, listingUpdatesBefore := s.productUpdates, s.listingUpdates
	if err := fn(ctx, s); err != nil {
		s.product, s.listing = productBefore, listingBefore
		s.productUpdates, s.listingUpdates = productUpdatesBefore, listingUpdatesBefore
		return err
	}
	return nil
}

func (s *primaryImageMemoryStore) LockPrimaryImageScope(context.Context, CatalogScope) error {
	return nil
}

func (s *primaryImageMemoryStore) LockPrimaryImageListing(_ context.Context, scope CatalogScope, listingID string) (coredb.CatalogListing, error) {
	if scope.TenantID != s.listing.TenantID || scope.StoreID != s.listing.StoreID ||
		scope.OutletID != s.listing.OutletID || listingID != s.listing.ListingID {
		return coredb.CatalogListing{}, sql.ErrNoRows
	}
	return s.listing, nil
}

func (s *primaryImageMemoryStore) LockPrimaryImageProduct(_ context.Context, scope CatalogScope, productID string) (coredb.CatalogProduct, error) {
	if scope.TenantID != s.product.TenantID || scope.StoreID != s.product.StoreID ||
		scope.OutletID != s.product.OutletID || productID != s.product.ProductID {
		return coredb.CatalogProduct{}, sql.ErrNoRows
	}
	return s.product, nil
}

func (s *primaryImageMemoryStore) ResolveProductImageReadiness(context.Context, CatalogScope, string, ImageReadinessPurpose) (ImageReadiness, error) {
	return s.readiness, nil
}

func (s *primaryImageMemoryStore) ReadCatalogPublishStateItems(context.Context, coredb.LockCatalogPublishScopeParams) ([]coredb.CatalogPublishStateItem, error) {
	category, _ := json.Marshal(map[string]any{
		"category_id": s.listing.CategoryID, "display_name": "Staples",
	})
	product, _ := json.Marshal(map[string]any{
		"product_id": s.product.ProductID, "display_name": s.product.DisplayName,
		"brand": s.product.Brand.String, "pack_size": s.product.PackSize,
		"unit_of_measure": s.product.UnitOfMeasure, "local_sku": s.product.LocalSKU.String,
		"image_upload_id": nil, "catalog_kind": s.product.CatalogKind, "status": s.product.Status,
	})
	listing, _ := json.Marshal(map[string]any{
		"listing_id": s.listing.ListingID, "product_id": s.listing.ProductID,
		"category_id": s.listing.CategoryID, "mrp_paise": 12000,
		"selling_price_paise": 9900, "is_orderable": s.listing.IsOrderable,
		"primary_image_state": s.listing.PrimaryImageState, "status": s.listing.Status,
		"source_import_run_id": s.listing.SourceImportRunID, "version": s.listing.Version,
	})
	stock, _ := json.Marshal(map[string]any{
		"stock_snapshot_id": s.stock.StockSnapshotID,
		"listing_id":        s.listing.ListingID, "quantity_available": 4.000,
		"stock_state": "in_stock", "source_import_run_id": s.listing.SourceImportRunID,
		"version": s.stock.Version,
	})
	return []coredb.CatalogPublishStateItem{
		{Kind: "category", ID: s.listing.CategoryID, Payload: string(category)},
		{Kind: "product", ID: s.product.ProductID, Payload: string(product)},
		{Kind: "listing", ID: s.listing.ListingID, Payload: string(listing)},
		{Kind: "stock", ID: s.listing.ListingID, Payload: string(stock)},
	}, nil
}

func (s *primaryImageMemoryStore) UpsertCatalogProduct(_ context.Context, params coredb.UpsertCatalogProductParams) (coredb.CatalogProduct, error) {
	s.productUpdates++
	s.product.ImageUploadID = params.ImageUploadID
	s.product.UpdatedAt = fixedVisibilityNow()
	return s.product, nil
}

func (s *primaryImageMemoryStore) UpsertCatalogListing(_ context.Context, params coredb.UpsertCatalogListingParams) (coredb.CatalogListing, error) {
	s.listingUpdates++
	s.listing.IsOrderable = params.IsOrderable
	s.listing.PrimaryImageState = params.PrimaryImageState
	s.listing.Status = params.Status
	if params.ForceVisibleVersionBump {
		s.listing.Version++
	}
	s.listing.UpdatedAt = fixedVisibilityNow()
	return s.listing, nil
}

func primaryImageHandlerForTest(store PrimaryImageDataSource, writer audit.Writer) http.Handler {
	return NewPrimaryImageHTTPHandler(PrimaryImageHTTPConfig{
		DataSource: store, GuardSnapshot: visibilityGuardForTest(),
		ScopeResolver: visibilityScopeResolverForTest(primaryImageCapability),
		AuditWriter:   writer, Now: fixedVisibilityNow,
	})
}

func servePrimaryImage(t *testing.T, handler http.Handler, expectedVersion int64) *httptest.ResponseRecorder {
	t.Helper()
	state := visibilityStateFixture()
	body, err := json.Marshal(PrimaryImageRequest{
		StoreID: state.Listing.StoreID, OutletID: state.Listing.OutletID,
		ListingID: state.Listing.ListingID, ImageUploadID: primaryImageUploadID,
		ExpectedListingVersion: expectedVersion,
	})
	if err != nil {
		t.Fatalf("marshal primary image request: %v", err)
	}
	request := httptest.NewRequest(
		http.MethodPost,
		"/v1/operator/catalog/listings/"+state.Listing.ListingID+"/primary-image",
		strings.NewReader(string(body)),
	)
	request.Header.Set(api.RequestIDHeader, "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa")
	request.Header.Set(idempotency.Header, "primary-image-test-key")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func assertPrimaryImageProblem(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status {
		t.Fatalf("primary image status = %d, want %d: %s", response.Code, status, response.Body.String())
	}
	var problem api.Problem
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("decode primary image problem: %v; body=%s", err, response.Body.String())
	}
	if problem.Code != code {
		t.Fatalf("primary image problem code = %q, want %q", problem.Code, code)
	}
}
