package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	coredb "github.com/zapna/core/internal/db"
)

const (
	readTestTenantID  = "11111111-1111-4111-8111-111111111111"
	readTestStoreID   = "22222222-2222-4222-8222-222222222222"
	readTestOutletID  = "33333333-3333-4333-8333-333333333333"
	readTestActorID   = "44444444-4444-4444-8444-444444444444"
	readTestRequestID = "55555555-5555-4555-8555-555555555555"
)

func TestCatalogReadCategoriesGuardDisabledDoesNotQuery(t *testing.T) {
	store := &fakePublishedReadStore{}
	handler := NewPublishedReadHTTPHandler(PublishedReadHTTPConfig{
		DataSource:    store,
		GuardSnapshot: DefaultCatalogGuardSnapshot(),
		ScopeResolver: fixedReadScope(validReadScope()),
		Now:           readTestNow,
	})

	response := serveCatalogRead(handler, http.MethodGet, "/v1/catalog/categories")

	assertCatalogProblem(t, response, http.StatusNotFound, string(ProblemFeatureDisabled))
	if store.withTenantCalls != 0 {
		t.Fatalf("disabled published-read guard queried store %d times", store.withTenantCalls)
	}
}

func TestCatalogReadCategoriesUseTenantScopeAndActiveStableOrdering(t *testing.T) {
	store := &fakePublishedReadStore{
		categories: []coredb.CatalogCategory{
			{TenantID: readTestTenantID, StoreID: readTestStoreID, OutletID: readTestOutletID, CategoryID: "11111111-aaaa-4aaa-8aaa-111111111111", DisplayName: "Atta", SortOrder: 10, Status: "active"},
			{TenantID: readTestTenantID, StoreID: readTestStoreID, OutletID: readTestOutletID, CategoryID: "33333333-aaaa-4aaa-8aaa-333333333333", DisplayName: "Hidden", SortOrder: 0, Status: "hidden"},
			{TenantID: readTestTenantID, StoreID: readTestStoreID, OutletID: readTestOutletID, CategoryID: "22222222-aaaa-4aaa-8aaa-222222222222", ParentCategoryID: sql.NullString{String: "11111111-aaaa-4aaa-8aaa-111111111111", Valid: true}, DisplayName: "Rice", SortOrder: 20, Status: "active"},
		},
	}
	handler := NewPublishedReadHTTPHandler(PublishedReadHTTPConfig{
		DataSource:             store,
		GuardSnapshot:          enabledPublishedReadGuards(),
		ScopeResolver:          fixedReadScope(validReadScope()),
		Now:                    readTestNow,
		PaginationCursorSecret: []byte("catalog-read-test-secret"),
	})

	response := serveCatalogRead(handler, http.MethodGet, "/v1/catalog/categories?limit=1")

	if response.Code != http.StatusOK {
		t.Fatalf("categories status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if store.withTenantCalls != 1 || store.categoryCalls != 1 {
		t.Fatalf("categories store calls = withTenant:%d category:%d", store.withTenantCalls, store.categoryCalls)
	}
	assertTenantScope(t, store.tenantContext)
	if store.categoryParams.TenantID != readTestTenantID ||
		store.categoryParams.StoreID != readTestStoreID ||
		store.categoryParams.OutletID != readTestOutletID ||
		store.categoryParams.LimitCount != 2 ||
		store.categoryParams.AfterSortOrder.Valid {
		t.Fatalf("category params = %#v", store.categoryParams)
	}

	var envelope CatalogCategoryListEnvelope
	decodeCatalogJSON(t, response, &envelope)
	if len(envelope.Data.Categories) != 1 {
		t.Fatalf("category count = %d, want active-only page 1: %#v", len(envelope.Data.Categories), envelope.Data.Categories)
	}
	if envelope.Data.Categories[0].CategoryID != "11111111-aaaa-4aaa-8aaa-111111111111" {
		t.Fatalf("categories not sorted active rows: %#v", envelope.Data.Categories)
	}
	if !envelope.Data.Page.HasMore || envelope.Data.Page.NextCursor == "" || envelope.Data.Page.Sort != catalogCategorySort {
		t.Fatalf("category page metadata = %#v, want signed cursor with stable sort", envelope.Data.Page)
	}

	store.categories = []coredb.CatalogCategory{
		{TenantID: readTestTenantID, StoreID: readTestStoreID, OutletID: readTestOutletID, CategoryID: "22222222-aaaa-4aaa-8aaa-222222222222", ParentCategoryID: sql.NullString{String: "11111111-aaaa-4aaa-8aaa-111111111111", Valid: true}, DisplayName: "Rice", SortOrder: 20, Status: "active"},
	}
	secondPage := serveCatalogRead(handler, http.MethodGet, "/v1/catalog/categories?limit=1&cursor="+envelope.Data.Page.NextCursor)
	if secondPage.Code != http.StatusOK {
		t.Fatalf("second category page status = %d, want 200: %s", secondPage.Code, secondPage.Body.String())
	}
	var secondEnvelope CatalogCategoryListEnvelope
	decodeCatalogJSON(t, secondPage, &secondEnvelope)
	if len(secondEnvelope.Data.Categories) != 1 || secondEnvelope.Data.Categories[0].CategoryID != "22222222-aaaa-4aaa-8aaa-222222222222" {
		t.Fatalf("second category page = %#v, want Rice row", secondEnvelope.Data.Categories)
	}
	if secondEnvelope.Data.Categories[0].ParentCategoryID == nil || *secondEnvelope.Data.Categories[0].ParentCategoryID != "11111111-aaaa-4aaa-8aaa-111111111111" {
		t.Fatalf("parent category id = %#v", secondEnvelope.Data.Categories[0].ParentCategoryID)
	}
	if !store.categoryParams.AfterSortOrder.Valid ||
		store.categoryParams.AfterSortOrder.Int32 != 10 ||
		store.categoryParams.AfterDisplayName != "Atta" ||
		store.categoryParams.AfterCategoryID != "11111111-aaaa-4aaa-8aaa-111111111111" ||
		store.categoryParams.LimitCount != 2 {
		t.Fatalf("second page category params = %#v, want cursor tuple and limit+1", store.categoryParams)
	}
}

func TestCatalogReadCategoriesPreserveDatabaseKeysetOrderForCursor(t *testing.T) {
	first := coredb.CatalogCategory{TenantID: readTestTenantID, StoreID: readTestStoreID, OutletID: readTestOutletID, CategoryID: "11111111-aaaa-4aaa-8aaa-111111111111", DisplayName: "zeta", SortOrder: 10, Status: "active"}
	second := coredb.CatalogCategory{TenantID: readTestTenantID, StoreID: readTestStoreID, OutletID: readTestOutletID, CategoryID: "22222222-aaaa-4aaa-8aaa-222222222222", DisplayName: "Alpha", SortOrder: 10, Status: "active"}
	store := &fakePublishedReadStore{categories: []coredb.CatalogCategory{first, second}}
	handler := NewPublishedReadHTTPHandler(PublishedReadHTTPConfig{
		DataSource:             store,
		GuardSnapshot:          enabledPublishedReadGuards(),
		ScopeResolver:          fixedReadScope(validReadScope()),
		Now:                    readTestNow,
		PaginationCursorSecret: []byte("catalog-read-test-secret"),
	})

	response := serveCatalogRead(handler, http.MethodGet, "/v1/catalog/categories?limit=1")

	if response.Code != http.StatusOK {
		t.Fatalf("category page status = %d, want 200: %s", response.Code, response.Body.String())
	}
	var envelope CatalogCategoryListEnvelope
	decodeCatalogJSON(t, response, &envelope)
	if len(envelope.Data.Categories) != 1 || envelope.Data.Categories[0].CategoryID != first.CategoryID {
		t.Fatalf("category page reordered DB keyset rows: %#v", envelope.Data.Categories)
	}
	if !envelope.Data.Page.HasMore || envelope.Data.Page.NextCursor == "" {
		t.Fatalf("category page metadata = %#v, want cursor", envelope.Data.Page)
	}

	store.categories = nil
	secondPage := serveCatalogRead(handler, http.MethodGet, "/v1/catalog/categories?limit=1&cursor="+envelope.Data.Page.NextCursor)
	if secondPage.Code != http.StatusOK {
		t.Fatalf("second category page status = %d, want 200: %s", secondPage.Code, secondPage.Body.String())
	}
	if !store.categoryParams.AfterSortOrder.Valid ||
		store.categoryParams.AfterSortOrder.Int32 != first.SortOrder ||
		store.categoryParams.AfterDisplayName != first.DisplayName ||
		store.categoryParams.AfterCategoryID != first.CategoryID {
		t.Fatalf("category cursor params = %#v, want DB-order last row tuple", store.categoryParams)
	}
}

func TestCatalogReadCategoriesHonorsDocumentedMaxLimit(t *testing.T) {
	store := &fakePublishedReadStore{
		categories: []coredb.CatalogCategory{
			{TenantID: readTestTenantID, StoreID: readTestStoreID, OutletID: readTestOutletID, CategoryID: "11111111-aaaa-4aaa-8aaa-111111111111", DisplayName: "Atta", SortOrder: 10, Status: "active"},
		},
	}
	handler := NewPublishedReadHTTPHandler(PublishedReadHTTPConfig{
		DataSource:             store,
		GuardSnapshot:          enabledPublishedReadGuards(),
		ScopeResolver:          fixedReadScope(validReadScope()),
		Now:                    readTestNow,
		PaginationCursorSecret: []byte("catalog-read-test-secret"),
	})

	response := serveCatalogRead(handler, http.MethodGet, "/v1/catalog/categories?limit=250")

	if response.Code != http.StatusOK {
		t.Fatalf("category status = %d, want 200: %s", response.Code, response.Body.String())
	}
	var envelope CatalogCategoryListEnvelope
	decodeCatalogJSON(t, response, &envelope)
	if envelope.Data.Page.Limit != catalogCategoryMaxLimit {
		t.Fatalf("category page limit = %d, want documented max %d", envelope.Data.Page.Limit, catalogCategoryMaxLimit)
	}
	if store.categoryParams.LimitCount != int32(catalogCategoryMaxLimit+1) {
		t.Fatalf("category DB limit = %d, want max+1", store.categoryParams.LimitCount)
	}
}

func TestCatalogReadRejectsMissingOrAmbiguousTenantScopeBeforeQuery(t *testing.T) {
	for _, test := range []struct {
		name  string
		scope PublishedReadScope
		code  string
	}{
		{name: "missing tenant", scope: PublishedReadScope{StoreID: readTestStoreID, OutletID: readTestOutletID, RequestID: readTestRequestID, ActorID: readTestActorID}, code: "tenant.required"},
		{name: "missing outlet", scope: PublishedReadScope{TenantID: readTestTenantID, StoreID: readTestStoreID, RequestID: readTestRequestID, ActorID: readTestActorID}, code: "tenant.required"},
		{name: "ambiguous tenant", scope: PublishedReadScope{TenantID: readTestTenantID, StoreID: readTestStoreID, OutletID: readTestOutletID, RequestID: readTestRequestID, ActorID: readTestActorID, CandidateTenantIDs: []string{readTestTenantID, "66666666-6666-4666-8666-666666666666"}}, code: "tenant.context_ambiguous"},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &fakePublishedReadStore{}
			handler := NewPublishedReadHTTPHandler(PublishedReadHTTPConfig{
				DataSource:    store,
				GuardSnapshot: enabledPublishedReadGuards(),
				ScopeResolver: fixedReadScope(test.scope),
				Now:           readTestNow,
			})

			response := serveCatalogRead(handler, http.MethodGet, "/v1/catalog/categories")

			assertCatalogProblem(t, response, problemStatus(test.code), test.code)
			if store.withTenantCalls != 0 {
				t.Fatalf("invalid scope queried store %d times", store.withTenantCalls)
			}
		})
	}
}

func TestCatalogReadRejectsMalformedIDsBeforeQuery(t *testing.T) {
	for _, test := range []struct {
		name   string
		scope  PublishedReadScope
		target string
	}{
		{name: "bad store", scope: PublishedReadScope{TenantID: readTestTenantID, StoreID: "not-a-uuid", OutletID: readTestOutletID, RequestID: readTestRequestID, ActorID: readTestActorID}, target: "/v1/catalog/categories"},
		{name: "bad outlet", scope: PublishedReadScope{TenantID: readTestTenantID, StoreID: readTestStoreID, OutletID: "not-a-uuid", RequestID: readTestRequestID, ActorID: readTestActorID}, target: "/v1/catalog/categories"},
		{name: "bad category filter", scope: validReadScope(), target: "/v1/catalog/listings?category_id=not-a-uuid"},
		{name: "bad listing path", scope: validReadScope(), target: "/v1/catalog/listings/not-a-uuid"},
		{name: "oversized category cursor", scope: validReadScope(), target: "/v1/catalog/categories?cursor=" + strings.Repeat("x", catalogCursorMaxLength+1)},
		{name: "oversized listing cursor", scope: validReadScope(), target: "/v1/catalog/listings?cursor=" + strings.Repeat("x", catalogCursorMaxLength+1)},
		{name: "oversized listing search", scope: validReadScope(), target: "/v1/catalog/listings?search=" + strings.Repeat("x", catalogSearchMaxLength+1)},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &fakePublishedReadStore{}
			handler := NewPublishedReadHTTPHandler(PublishedReadHTTPConfig{
				DataSource:             store,
				GuardSnapshot:          enabledPublishedReadGuards(),
				ScopeResolver:          fixedReadScope(test.scope),
				Now:                    readTestNow,
				PaginationCursorSecret: []byte("catalog-read-test-secret"),
			})

			response := serveCatalogRead(handler, http.MethodGet, test.target)

			assertCatalogProblem(t, response, http.StatusBadRequest, "request.validation_failed")
			if store.withTenantCalls != 0 || store.categoryCalls != 0 || store.listingCalls != 0 || store.detailCalls != 0 {
				t.Fatalf("malformed request queried store: withTenant=%d categories=%d listings=%d detail=%d", store.withTenantCalls, store.categoryCalls, store.listingCalls, store.detailCalls)
			}
		})
	}
}

func TestCatalogReadListingsUsePublishedRowsPricePaiseStockAndSignedCursor(t *testing.T) {
	first := publishedListing("11111111-bbbb-4bbb-8bbb-111111111111", "Basmati Rice", 10)
	first.Brand = sql.NullString{String: "Zapna", Valid: true}
	first.MRPpaise = sql.NullInt32{Int32: 12000, Valid: true}
	first.SellingPricePaise = sql.NullInt32{Int32: 9900, Valid: true}
	first.QuantityAvailable = sql.NullString{String: "4.000", Valid: true}
	first.StockState = sql.NullString{String: "in_stock", Valid: true}
	first.StockVersion = sql.NullInt64{Int64: 7, Valid: true}
	first.FreshnessAt = sql.NullTime{Time: readTestNow(), Valid: true}
	second := publishedListing("22222222-bbbb-4bbb-8bbb-222222222222", "Basmati Rice Premium", 20)
	hidden := publishedListing("33333333-bbbb-4bbb-8bbb-333333333333", "Hidden", 30)
	hidden.ListingStatus = "hidden"
	store := &fakePublishedReadStore{listings: []coredb.PublishedCatalogListing{first, hidden, second}}
	handler := NewPublishedReadHTTPHandler(PublishedReadHTTPConfig{
		DataSource:             store,
		GuardSnapshot:          enabledPublishedReadGuards(),
		ScopeResolver:          fixedReadScope(validReadScope()),
		Now:                    readTestNow,
		PaginationCursorSecret: []byte("catalog-read-test-secret"),
	})

	response := serveCatalogRead(handler, http.MethodGet, "/v1/catalog/listings?category_id="+first.CategoryID+"&search=basmati&limit=1")

	if response.Code != http.StatusOK {
		t.Fatalf("listings status = %d, want 200: %s", response.Code, response.Body.String())
	}
	if store.listingCalls != 1 {
		t.Fatalf("listing calls = %d, want 1", store.listingCalls)
	}
	if store.listParams.TenantID != readTestTenantID || store.listParams.StoreID != readTestStoreID || store.listParams.OutletID != readTestOutletID ||
		store.listParams.CategoryID != first.CategoryID || store.listParams.SearchText != "basmati" || store.listParams.LimitCount != 2 {
		t.Fatalf("list params = %#v", store.listParams)
	}

	var envelope CatalogListingListEnvelope
	decodeCatalogJSON(t, response, &envelope)
	if len(envelope.Data.Listings) != 1 {
		t.Fatalf("listing count = %d, want limit page 1: %#v", len(envelope.Data.Listings), envelope.Data.Listings)
	}
	got := envelope.Data.Listings[0]
	if got.ListingID != first.ListingID || got.Price.MRPPaise == nil || *got.Price.MRPPaise != 12000 ||
		got.Price.SellingPricePaise == nil || *got.Price.SellingPricePaise != 9900 {
		t.Fatalf("listing price/data = %#v", got)
	}
	if got.Stock.QuantityAvailable == nil || *got.Stock.QuantityAvailable != "4.000" || got.Stock.State != "in_stock" ||
		got.Stock.Version == nil || *got.Stock.Version != 7 {
		t.Fatalf("listing stock = %#v", got.Stock)
	}
	if !envelope.Data.Page.HasMore || envelope.Data.Page.NextCursor == "" || envelope.Data.Page.Sort == "unstable" {
		t.Fatalf("page metadata = %#v, want signed cursor with stable sort", envelope.Data.Page)
	}
	body := response.Body.String()
	for _, forbidden := range []string{"barcode", "local_sku", "object_key", "signed_url", "pending_upload", "staged_row", "gemini", "pos_projection", "search_projection", "client_cache", "notification_hint"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("listing response leaked forbidden source or private field %q: %s", forbidden, body)
		}
	}

	store.listings = nil
	secondPage := serveCatalogRead(handler, http.MethodGet, "/v1/catalog/listings?category_id="+first.CategoryID+"&search=basmati&limit=1&cursor="+envelope.Data.Page.NextCursor)
	if secondPage.Code != http.StatusOK {
		t.Fatalf("second page status = %d, want 200: %s", secondPage.Code, secondPage.Body.String())
	}
	if store.listParams.AfterListingID != first.ListingID || store.listParams.AfterProductDisplayName != first.ProductDisplayName ||
		!store.listParams.AfterCategorySortOrder.Valid || store.listParams.AfterCategorySortOrder.Int32 != first.CategorySortOrder {
		t.Fatalf("cursor was not decoded into stable DB params: %#v", store.listParams)
	}
}

func TestCatalogReadListingsPreserveDatabaseKeysetOrderForCursor(t *testing.T) {
	first := publishedListing("11111111-bbbb-4bbb-8bbb-111111111111", "zeta rice", 10)
	second := publishedListing("22222222-bbbb-4bbb-8bbb-222222222222", "Alpha rice", 10)
	store := &fakePublishedReadStore{listings: []coredb.PublishedCatalogListing{first, second}}
	handler := NewPublishedReadHTTPHandler(PublishedReadHTTPConfig{
		DataSource:             store,
		GuardSnapshot:          enabledPublishedReadGuards(),
		ScopeResolver:          fixedReadScope(validReadScope()),
		Now:                    readTestNow,
		PaginationCursorSecret: []byte("catalog-read-test-secret"),
	})

	response := serveCatalogRead(handler, http.MethodGet, "/v1/catalog/listings?limit=1")

	if response.Code != http.StatusOK {
		t.Fatalf("listing page status = %d, want 200: %s", response.Code, response.Body.String())
	}
	var envelope CatalogListingListEnvelope
	decodeCatalogJSON(t, response, &envelope)
	if len(envelope.Data.Listings) != 1 || envelope.Data.Listings[0].ListingID != first.ListingID {
		t.Fatalf("listing page reordered DB keyset rows: %#v", envelope.Data.Listings)
	}
	if !envelope.Data.Page.HasMore || envelope.Data.Page.NextCursor == "" {
		t.Fatalf("listing page metadata = %#v, want cursor", envelope.Data.Page)
	}

	store.listings = nil
	secondPage := serveCatalogRead(handler, http.MethodGet, "/v1/catalog/listings?limit=1&cursor="+envelope.Data.Page.NextCursor)
	if secondPage.Code != http.StatusOK {
		t.Fatalf("second listing page status = %d, want 200: %s", secondPage.Code, secondPage.Body.String())
	}
	if !store.listParams.AfterCategorySortOrder.Valid ||
		store.listParams.AfterCategorySortOrder.Int32 != first.CategorySortOrder ||
		store.listParams.AfterProductDisplayName != first.ProductDisplayName ||
		store.listParams.AfterListingID != first.ListingID {
		t.Fatalf("listing cursor params = %#v, want DB-order last row tuple", store.listParams)
	}
}

func TestCatalogReadListingDetailClassifiesMissesAndReturnsSafeSourceRefs(t *testing.T) {
	for _, test := range []struct {
		name       string
		reason     ListingReadMissReason
		wantCode   string
		wantStatus int
	}{
		{name: "not found", reason: ListingReadMissNotFound, wantCode: string(ProblemListingNotFound), wantStatus: http.StatusNotFound},
		{name: "not published", reason: ListingReadMissNotPublished, wantCode: string(ProblemListingNotPublished), wantStatus: http.StatusNotFound},
		{name: "wrong outlet", reason: ListingReadMissWrongStoreOrOutlet, wantCode: string(ProblemWrongStoreOrOutlet), wantStatus: http.StatusNotFound},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &fakePublishedReadStore{detailErr: pgx.ErrNoRows, missReason: test.reason}
			handler := NewPublishedReadHTTPHandler(PublishedReadHTTPConfig{
				DataSource:    store,
				GuardSnapshot: enabledPublishedReadGuards(),
				ScopeResolver: fixedReadScope(validReadScope()),
				Now:           readTestNow,
			})

			response := serveCatalogRead(handler, http.MethodGet, "/v1/catalog/listings/11111111-bbbb-4bbb-8bbb-111111111111")

			assertCatalogProblem(t, response, test.wantStatus, test.wantCode)
			if store.detailCalls != 1 || store.classifyCalls != 1 {
				t.Fatalf("detail/classify calls = %d/%d, want 1/1", store.detailCalls, store.classifyCalls)
			}
		})
	}

	detail := publishedListing("11111111-bbbb-4bbb-8bbb-111111111111", "Basmati Rice", 10)
	detail.ListingSourceImportRunID = "77777777-7777-4777-8777-777777777777"
	detail.StockSourceImportRunID = sql.NullString{String: "88888888-8888-4888-8888-888888888888", Valid: true}
	detail.ImageUploadID = sql.NullString{String: "99999999-9999-4999-8999-999999999999", Valid: true}
	store := &fakePublishedReadStore{detail: detail}
	handler := NewPublishedReadHTTPHandler(PublishedReadHTTPConfig{
		DataSource:    store,
		GuardSnapshot: enabledPublishedReadGuards(),
		ScopeResolver: fixedReadScope(validReadScope()),
		Now:           readTestNow,
	})

	response := serveCatalogRead(handler, http.MethodGet, "/v1/catalog/listings/"+detail.ListingID)

	if response.Code != http.StatusOK {
		t.Fatalf("detail status = %d, want 200: %s", response.Code, response.Body.String())
	}
	var envelope CatalogListingDetailEnvelope
	decodeCatalogJSON(t, response, &envelope)
	got := envelope.Data.Listing
	if got.ListingID != detail.ListingID || got.Product.ImageUploadID == nil || *got.Product.ImageUploadID != "99999999-9999-4999-8999-999999999999" {
		t.Fatalf("detail listing/product = %#v", got)
	}
	if len(got.SourceRefs) != 2 ||
		got.SourceRefs[0] != (CatalogSourceRef{Kind: "listing_import_run", ID: "77777777-7777-4777-8777-777777777777"}) ||
		got.SourceRefs[1] != (CatalogSourceRef{Kind: "stock_import_run", ID: "88888888-8888-4888-8888-888888888888"}) {
		t.Fatalf("source refs = %#v, want safe import run refs", got.SourceRefs)
	}
	body := response.Body.String()
	for _, forbidden := range []string{"object_key", "signed_url", "raw_row", "prompt", "provider_payload", "phone", "email"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("detail response leaked forbidden value %q: %s", forbidden, body)
		}
	}
}

type fakePublishedReadStore struct {
	categories []coredb.CatalogCategory
	listings   []coredb.PublishedCatalogListing
	detail     coredb.PublishedCatalogListing
	detailErr  error
	missReason ListingReadMissReason

	withTenantCalls int
	categoryCalls   int
	listingCalls    int
	detailCalls     int
	classifyCalls   int

	tenantContext  coredb.TenantContext
	categoryParams coredb.ListPublishedCategoriesParams
	listParams     coredb.ListPublishedListingsParams
	detailParams   coredb.GetPublishedListingDetailParams
}

func (f *fakePublishedReadStore) WithTenant(ctx context.Context, tenant coredb.TenantContext, fn func(context.Context, PublishedReadQueries) error) error {
	f.withTenantCalls++
	f.tenantContext = tenant
	return fn(ctx, f)
}

func (f *fakePublishedReadStore) ListPublishedCategories(_ context.Context, arg coredb.ListPublishedCategoriesParams) ([]coredb.CatalogCategory, error) {
	f.categoryCalls++
	f.categoryParams = arg
	return append([]coredb.CatalogCategory(nil), f.categories...), nil
}

func (f *fakePublishedReadStore) ListPublishedListings(_ context.Context, arg coredb.ListPublishedListingsParams) ([]coredb.PublishedCatalogListing, error) {
	f.listingCalls++
	f.listParams = arg
	return append([]coredb.PublishedCatalogListing(nil), f.listings...), nil
}

func (f *fakePublishedReadStore) GetPublishedListingDetail(_ context.Context, arg coredb.GetPublishedListingDetailParams) (coredb.PublishedCatalogListing, error) {
	f.detailCalls++
	f.detailParams = arg
	if f.detailErr != nil {
		return coredb.PublishedCatalogListing{}, f.detailErr
	}
	return f.detail, nil
}

func (f *fakePublishedReadStore) ClassifyListingReadMiss(_ context.Context, arg coredb.GetPublishedListingDetailParams) (ListingReadMissReason, error) {
	f.classifyCalls++
	f.detailParams = arg
	if f.missReason == "" {
		return ListingReadMissNotFound, nil
	}
	return f.missReason, nil
}

func publishedListing(listingID string, name string, categorySort int32) coredb.PublishedCatalogListing {
	return coredb.PublishedCatalogListing{
		TenantID:                 readTestTenantID,
		StoreID:                  readTestStoreID,
		OutletID:                 readTestOutletID,
		ListingID:                listingID,
		ProductID:                "aaaaaaaa-bbbb-4ccc-8ddd-eeeeeeeeeeee",
		ProductDisplayName:       name,
		PackSize:                 "1 kg",
		UnitOfMeasure:            "kg",
		Barcode:                  sql.NullString{String: "8900000000000", Valid: true},
		LocalSKU:                 sql.NullString{String: "SKU-PRIVATE", Valid: true},
		CategoryID:               "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa",
		CategoryDisplayName:      "Staples",
		CategorySortOrder:        categorySort,
		IsOrderable:              true,
		ListingStatus:            "published",
		ListingVersion:           3,
		ListingSourceImportRunID: "77777777-7777-4777-8777-777777777777",
		StockSourceImportRunID:   sql.NullString{String: "88888888-8888-4888-8888-888888888888", Valid: true},
		ImageUploadID:            sql.NullString{String: "99999999-9999-4999-8999-999999999999", Valid: true},
		QuantityAvailable:        sql.NullString{String: "2.000", Valid: true},
		StockState:               sql.NullString{String: "in_stock", Valid: true},
		StockVersion:             sql.NullInt64{Int64: 1, Valid: true},
		FreshnessAt:              sql.NullTime{Time: readTestNow(), Valid: true},
	}
}

func serveCatalogRead(handler http.Handler, method string, target string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, nil)
	request.Header.Set("X-Request-ID", readTestRequestID)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func fixedReadScope(scope PublishedReadScope) PublishedReadScopeResolver {
	return func(*http.Request) (PublishedReadScope, error) {
		return scope, nil
	}
}

func validReadScope() PublishedReadScope {
	return PublishedReadScope{
		TenantID:  readTestTenantID,
		StoreID:   readTestStoreID,
		OutletID:  readTestOutletID,
		RequestID: readTestRequestID,
		ActorID:   readTestActorID,
	}
}

func enabledPublishedReadGuards() CatalogGuardSnapshot {
	return CatalogGuardSnapshot{
		SnapshotAvailable:         true,
		PublishedReadsEnabled:     true,
		SecurityBoundaryInvariant: true,
	}
}

func readTestNow() time.Time {
	return time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC)
}

func assertTenantScope(t *testing.T, tenant coredb.TenantContext) {
	t.Helper()
	if tenant.TenantID != readTestTenantID || tenant.RequestID != readTestRequestID || tenant.ActorID != readTestActorID {
		t.Fatalf("tenant context = %#v", tenant)
	}
}

func decodeCatalogJSON(t *testing.T, response *httptest.ResponseRecorder, target any) {
	t.Helper()
	if err := json.Unmarshal(response.Body.Bytes(), target); err != nil {
		t.Fatalf("response is not JSON: %v; body=%s", err, response.Body.String())
	}
}

func assertCatalogProblem(t *testing.T, response *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if response.Code != wantStatus {
		t.Fatalf("status = %d, want %d: %s", response.Code, wantStatus, response.Body.String())
	}
	var problem struct {
		Code string `json:"code"`
	}
	decodeCatalogJSON(t, response, &problem)
	if problem.Code != wantCode {
		t.Fatalf("problem code = %q, want %q: %s", problem.Code, wantCode, response.Body.String())
	}
}

func problemStatus(code string) int {
	switch code {
	case "tenant.context_ambiguous":
		return http.StatusForbidden
	default:
		return http.StatusBadRequest
	}
}

var _ PublishedReadDataSource = (*fakePublishedReadStore)(nil)
var _ PublishedReadQueries = (*fakePublishedReadStore)(nil)
var _ = errors.Is
