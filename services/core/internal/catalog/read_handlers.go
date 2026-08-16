package catalog

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/observability"
	"github.com/zapna/core/internal/pagination"
)

const (
	catalogAPIVersion               = "v1"
	catalogCategoryDefaultLimit     = 100
	catalogCategoryMaxLimit         = 200
	catalogListingDefaultLimit      = 25
	catalogListingMaxLimit          = 100
	catalogListingDefaultScanBudget = 500
	catalogSearchMaxLength          = 80
	catalogCursorMaxLength          = 2048
	catalogReadCursorMaxAge         = 24 * time.Hour
	catalogCategoriesOperationID    = "listCatalogCategories"
	catalogListingsOperationID      = "listCatalogListings"
	catalogListingDetailOperationID = "getCatalogListing"
	catalogCategorySort             = "sort_order ASC, display_name ASC, category_id ASC"
	catalogListingSort              = "category_sort_order ASC, product_display_name ASC, listing_id ASC"
)

type PublishedReadDataSource interface {
	WithTenant(context.Context, coredb.TenantContext, func(context.Context, PublishedReadQueries) error) error
}

type PublishedReadQueries interface {
	ListPublishedCategories(context.Context, coredb.ListPublishedCategoriesParams) ([]coredb.CatalogCategory, error)
	ListPublishedListings(context.Context, coredb.ListPublishedListingsParams) ([]coredb.PublishedCatalogListing, error)
	GetPublishedListingDetail(context.Context, coredb.GetPublishedListingDetailParams) (coredb.PublishedCatalogListing, error)
	ClassifyListingReadMiss(context.Context, coredb.GetPublishedListingDetailParams) (ListingReadMissReason, error)
	ResolveProductImageReadinessBatch(context.Context, CatalogScope, []string, ImageReadinessPurpose) (map[string]ImageReadiness, error)
	ResolveProductImageReadiness(context.Context, CatalogScope, string, ImageReadinessPurpose) (ImageReadiness, error)
}

type PublishedReadScopeResolver func(*http.Request) (PublishedReadScope, error)

type PublishedReadHTTPConfig struct {
	DataSource             PublishedReadDataSource
	GuardSnapshot          CatalogGuardSnapshot
	ScopeResolver          PublishedReadScopeResolver
	Now                    func() time.Time
	PaginationCursorSecret []byte
	ListingScanBudget      int
}

func NewPublishedReadHTTPHandler(config PublishedReadHTTPConfig) http.Handler {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	if config.ScopeResolver == nil {
		config.ScopeResolver = DefaultPublishedReadScopeResolver
	}
	if config.ListingScanBudget <= 0 {
		config.ListingScanBudget = catalogListingDefaultScanBudget
	}
	return publishedReadHTTPHandler{config: config}
}

type PublishedReadPostgresRuntime struct {
	ImageReadinessResolver TransactionalImageReadinessResolver
}

func NewPublishedReadPostgresDataSource(beginner any, runtime ...PublishedReadPostgresRuntime) PublishedReadDataSource {
	var dependencies PublishedReadPostgresRuntime
	if len(runtime) == 1 {
		dependencies = runtime[0]
	}
	return publishedReadPostgresDataSource{beginner: beginner, runtime: dependencies}
}

type publishedReadHTTPHandler struct {
	config PublishedReadHTTPConfig
}

func (h publishedReadHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/v1/catalog/categories":
		h.serveCategories(w, r)
	case r.Method == http.MethodGet && r.URL.Path == "/v1/catalog/listings":
		h.serveListings(w, r)
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/catalog/listings/"):
		h.serveListingDetail(w, r)
	default:
		writeCatalogProblem(w, r, "object.not_found", nil, nil)
	}
}

func (h publishedReadHTTPHandler) serveCategories(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.authorizeRead(w, r)
	if !ok {
		return
	}
	if len(h.config.PaginationCursorSecret) == 0 {
		writeCatalogProblem(w, r, "system.dependency_unready", nil, map[string]any{"reason_code": "pagination_cursor_secret_missing"})
		return
	}
	query := r.URL.Query()
	limit := pagination.NormalizeLimit(queryInt(query.Get("limit")), catalogCategoryDefaultLimit, catalogCategoryMaxLimit)
	filterHash := pagination.FilterHash(map[string]string{})
	var after CatalogCategoryResponse
	hasCursor := false
	if cursor := strings.TrimSpace(query.Get("cursor")); cursor != "" {
		if len(cursor) > catalogCursorMaxLength {
			writeCatalogProblem(w, r, "request.validation_failed", nil, map[string]any{"reason_code": "cursor_too_long"})
			return
		}
		cursorParams, err := h.decodeCategoryCursor(cursor, scope, filterHash)
		if err != nil {
			writeCatalogProblem(w, r, "request.validation_failed", nil, map[string]any{"reason_code": "invalid_cursor"})
			return
		}
		after = cursorParams
		hasCursor = true
	}
	var rows []coredb.CatalogCategory
	params := coredb.ListPublishedCategoriesParams{
		TenantID:   scope.TenantID,
		StoreID:    scope.StoreID,
		OutletID:   scope.OutletID,
		LimitCount: catalogPageLimitCount(limit, catalogCategoryMaxLimit),
	}
	if hasCursor {
		params.AfterSortOrder = sql.NullInt32{Int32: after.SortOrder, Valid: true}
		params.AfterDisplayName = after.DisplayName
		params.AfterCategoryID = after.CategoryID
	}
	err := h.config.DataSource.WithTenant(r.Context(), tenantContext(scope), func(ctx context.Context, queries PublishedReadQueries) error {
		var err error
		rows, err = queries.ListPublishedCategories(ctx, params)
		return err
	})
	if err != nil {
		writeCatalogDBProblem(w, r, err)
		return
	}
	categories := categoryResponses(rows, scope)
	hasMore := len(categories) > limit
	if hasMore {
		categories = categories[:limit]
	}
	nextCursor := ""
	if hasMore && len(categories) > 0 {
		nextCursor = h.encodeCategoryCursor(scope, filterHash, categories[len(categories)-1])
		if nextCursor == "" {
			writeCatalogProblem(w, r, "system.dependency_unready", nil, map[string]any{"reason_code": "pagination_cursor_encode_failed"})
			return
		}
	}
	response := CatalogCategoryListEnvelope{
		Data: CatalogCategoryListResponse{
			Categories: categories,
			Page: CatalogPageMetadata{
				Limit:      limit,
				NextCursor: nextCursor,
				HasMore:    hasMore,
				Sort:       catalogCategorySort,
			},
		},
		Meta: catalogResponseMeta(w, r, h.config.Now()),
	}
	writeCatalogJSON(w, r, http.StatusOK, response)
}

func (h publishedReadHTTPHandler) serveListings(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.authorizeRead(w, r)
	if !ok {
		return
	}
	if len(h.config.PaginationCursorSecret) == 0 {
		writeCatalogProblem(w, r, "system.dependency_unready", nil, map[string]any{"reason_code": "pagination_cursor_secret_missing"})
		return
	}
	query := r.URL.Query()
	limit := pagination.NormalizeLimit(queryInt(query.Get("limit")), catalogListingDefaultLimit, catalogListingMaxLimit)
	categoryID := strings.TrimSpace(query.Get("category_id"))
	if categoryID != "" && !api.IsUUID(categoryID) {
		writeCatalogProblem(w, r, "request.validation_failed", nil, map[string]any{"reason_code": "invalid_category_id"})
		return
	}
	searchText := strings.TrimSpace(query.Get("search"))
	if len(searchText) > catalogSearchMaxLength {
		writeCatalogProblem(w, r, "request.validation_failed", nil, map[string]any{"reason_code": "search_too_long"})
		return
	}
	filterHash := pagination.FilterHash(map[string]string{
		"category_id": categoryID,
		"search":      searchText,
	})
	params := coredb.ListPublishedListingsParams{
		TenantID:   scope.TenantID,
		StoreID:    scope.StoreID,
		OutletID:   scope.OutletID,
		CategoryID: categoryID,
		SearchText: searchText,
		LimitCount: catalogPageLimitCount(limit, catalogListingMaxLimit),
	}
	if cursor := strings.TrimSpace(query.Get("cursor")); cursor != "" {
		if len(cursor) > catalogCursorMaxLength {
			writeCatalogProblem(w, r, "request.validation_failed", nil, map[string]any{"reason_code": "cursor_too_long"})
			return
		}
		cursorParams, err := h.decodeListingCursor(cursor, scope, filterHash)
		if err != nil {
			writeCatalogProblem(w, r, "request.validation_failed", nil, map[string]any{"reason_code": "invalid_cursor"})
			return
		}
		params.AfterCategorySortOrder = cursorParams.AfterCategorySortOrder
		params.AfterProductDisplayName = cursorParams.AfterProductDisplayName
		params.AfterListingID = cursorParams.AfterListingID
	}

	var listings []coredb.PublishedCatalogListing
	var primaryImageRefs map[string]string
	var lastScanned coredb.PublishedCatalogListing
	var hasMore bool
	err := h.config.DataSource.WithTenant(r.Context(), tenantContext(scope), func(ctx context.Context, queries PublishedReadQueries) error {
		var err error
		listings, primaryImageRefs, lastScanned, hasMore, err = h.scanPublishedListings(ctx, queries, scope, params, limit)
		return err
	})
	if err != nil {
		writeCatalogDBProblem(w, r, err)
		return
	}
	nextCursor := ""
	if hasMore && lastScanned.ListingID != "" {
		nextCursor = h.encodeListingCursor(scope, filterHash, lastScanned)
		if nextCursor == "" {
			writeCatalogProblem(w, r, "system.dependency_unready", nil, map[string]any{"reason_code": "pagination_cursor_encode_failed"})
			return
		}
	}
	response := CatalogListingListEnvelope{
		Data: CatalogListingListResponse{
			Listings: listingSummaries(listings, primaryImageRefs),
			Page: CatalogPageMetadata{
				Limit:      limit,
				NextCursor: nextCursor,
				HasMore:    hasMore,
				Sort:       catalogListingSort,
			},
		},
		Meta: catalogResponseMeta(w, r, h.config.Now()),
	}
	writeCatalogJSON(w, r, http.StatusOK, response)
}

func (h publishedReadHTTPHandler) serveListingDetail(w http.ResponseWriter, r *http.Request) {
	listingID := strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/v1/catalog/listings/"))
	if listingID == "" || strings.Contains(listingID, "/") {
		writeCatalogProblem(w, r, string(ProblemListingNotFound), nil, nil)
		return
	}
	scope, ok := h.authorizeRead(w, r)
	if !ok {
		return
	}
	if !api.IsUUID(listingID) {
		writeCatalogProblem(w, r, "request.validation_failed", nil, map[string]any{"reason_code": "invalid_listing_id"})
		return
	}
	params := coredb.GetPublishedListingDetailParams{
		TenantID:  scope.TenantID,
		StoreID:   scope.StoreID,
		OutletID:  scope.OutletID,
		ListingID: listingID,
	}
	var listing coredb.PublishedCatalogListing
	var imageReadiness ImageReadiness
	var missReason ListingReadMissReason
	err := h.config.DataSource.WithTenant(r.Context(), tenantContext(scope), func(ctx context.Context, queries PublishedReadQueries) error {
		var err error
		listing, err = queries.GetPublishedListingDetail(ctx, params)
		if errors.Is(err, pgx.ErrNoRows) {
			missReason, err = queries.ClassifyListingReadMiss(ctx, params)
			if err != nil {
				return err
			}
			return nil
		}
		if err != nil {
			return err
		}
		var ready bool
		imageReadiness, ready = publishedListingReady(ctx, queries, scope, listing, ImageReadinessPurposeCustomerDetail)
		if !ready {
			missReason = ListingReadMissNotFound
		}
		return nil
	})
	if err != nil {
		writeCatalogDBProblem(w, r, err)
		return
	}
	if missReason != "" {
		writeCatalogProblem(w, r, problemForMissReason(missReason), nil, nil)
		return
	}
	if !listingRowPublishedInScope(listing, scope) {
		writeCatalogProblem(w, r, string(ProblemListingNotFound), nil, nil)
		return
	}
	response := CatalogListingDetailEnvelope{
		Data: CatalogListingDetailResponse{Listing: listingDetail(listing, imageReadiness.PrimaryImageRef)},
		Meta: catalogResponseMeta(w, r, h.config.Now()),
	}
	writeCatalogJSON(w, r, http.StatusOK, response)
}

func (h publishedReadHTTPHandler) scanPublishedListings(
	ctx context.Context,
	queries PublishedReadQueries,
	scope PublishedReadScope,
	params coredb.ListPublishedListingsParams,
	limit int,
) ([]coredb.PublishedCatalogListing, map[string]string, coredb.PublishedCatalogListing, bool, error) {
	budget := h.config.ListingScanBudget
	if budget <= 0 || budget > catalogListingDefaultScanBudget {
		budget = catalogListingDefaultScanBudget
	}
	result := make([]coredb.PublishedCatalogListing, 0, limit)
	primaryImageRefs := make(map[string]string, limit)
	var lastScanned coredb.PublishedCatalogListing
	scanned := 0
	for scanned < budget {
		batchLimit := limit
		if remaining := budget - scanned; batchLimit > remaining {
			batchLimit = remaining
		}
		params.LimitCount = catalogPageLimitCount(batchLimit, catalogListingMaxLimit)
		rows, err := queries.ListPublishedListings(ctx, params)
		if err != nil {
			return nil, nil, coredb.PublishedCatalogListing{}, false, err
		}
		maxRows := batchLimit + 1
		if len(rows) > maxRows {
			rows = rows[:maxRows]
		}
		hasSentinel := len(rows) > batchLimit
		candidates := rows
		if hasSentinel {
			candidates = rows[:batchLimit]
		}
		if len(candidates) == 0 {
			return result, primaryImageRefs, lastScanned, false, nil
		}
		readiness := publishedListingReadinessBatch(ctx, queries, scope, candidates, ImageReadinessPurposeCustomerList)
		for index, candidate := range candidates {
			lastScanned = candidate
			scanned++
			if readiness[index].Ready && readiness[index].PrimaryImageRef != "" {
				result = append(result, candidate)
				primaryImageRefs[candidate.ListingID] = readiness[index].PrimaryImageRef
				if len(result) == limit {
					return result, primaryImageRefs, lastScanned, index+1 < len(candidates) || hasSentinel, nil
				}
			}
		}
		if !hasSentinel {
			return result, primaryImageRefs, lastScanned, false, nil
		}
		params.AfterCategorySortOrder = sql.NullInt32{Int32: lastScanned.CategorySortOrder, Valid: true}
		params.AfterProductDisplayName = lastScanned.ProductDisplayName
		params.AfterListingID = lastScanned.ListingID
	}
	return result, primaryImageRefs, lastScanned, true, nil
}

func publishedListingReadinessBatch(
	ctx context.Context,
	queries PublishedReadQueries,
	scope PublishedReadScope,
	rows []coredb.PublishedCatalogListing,
	purpose ImageReadinessPurpose,
) []ImageReadiness {
	eligible := make([]ImageReadiness, len(rows))
	fixtures := make([]CatalogFixture, len(rows))
	uploadIDs := make([]string, 0, len(rows))
	for index, row := range rows {
		fixture := publishedListingFixture(row)
		fixtures[index] = fixture
		if !listingRowPublishedInScope(row, scope) || !ValidatePublishedReadEligibility(fixture).OK() {
			continue
		}
		uploadIDs = append(uploadIDs, fixture.Product.ImageUploadID)
	}
	if len(uploadIDs) == 0 {
		return eligible
	}
	readiness, err := queries.ResolveProductImageReadinessBatch(
		ctx,
		CatalogScope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID},
		sortedUniqueStrings(uploadIDs),
		purpose,
	)
	if err != nil {
		return eligible
	}
	for index, fixture := range fixtures {
		if !listingRowPublishedInScope(rows[index], scope) || !ValidatePublishedReadEligibility(fixture).OK() {
			continue
		}
		decision, ok := readiness[fixture.Product.ImageUploadID]
		if !ok {
			continue
		}
		if decision.PrimaryImageRef != "" && ValidatePublishCompatibility(CatalogPublicationEligibilityInput{
			Fixture:        fixture,
			ImageReadiness: decision,
		}).OK() {
			eligible[index] = decision
		}
	}
	return eligible
}

func publishedListingReady(
	ctx context.Context,
	queries PublishedReadQueries,
	scope PublishedReadScope,
	row coredb.PublishedCatalogListing,
	purpose ImageReadinessPurpose,
) (ImageReadiness, bool) {
	fixture := publishedListingFixture(row)
	if !listingRowPublishedInScope(row, scope) || !ValidatePublishedReadEligibility(fixture).OK() {
		return ImageReadiness{}, false
	}
	readiness, err := queries.ResolveProductImageReadiness(
		ctx,
		CatalogScope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID},
		fixture.Product.ImageUploadID,
		purpose,
	)
	if err != nil {
		return ImageReadiness{}, false
	}
	return readiness, readiness.PrimaryImageRef != "" && ValidatePublishCompatibility(CatalogPublicationEligibilityInput{
		Fixture:        fixture,
		ImageReadiness: readiness,
	}).OK()
}

func publishedListingFixture(row coredb.PublishedCatalogListing) CatalogFixture {
	scope := CatalogScope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID}
	stockState := StockStateUnknown
	if row.StockState.Valid {
		stockState = StockState(row.StockState.String)
	}
	stockSourceImportRunID := ""
	if row.StockSourceImportRunID.Valid {
		stockSourceImportRunID = row.StockSourceImportRunID.String
	}
	quantityAvailable := ""
	if row.QuantityAvailable.Valid {
		quantityAvailable = row.QuantityAvailable.String
	}
	stockVersion := int64(0)
	if row.StockVersion.Valid {
		stockVersion = row.StockVersion.Int64
	}
	imageUploadID := ""
	if row.ImageUploadID.Valid {
		imageUploadID = row.ImageUploadID.String
	}
	return CatalogFixture{
		Category: CatalogCategory{
			Scope:      scope,
			CategoryID: row.CategoryID,
			Status:     CategoryStatusActive,
		},
		Product: CatalogProduct{
			Scope:         scope,
			ProductID:     row.ProductID,
			CatalogKind:   CatalogKind(row.CatalogKind),
			ImageUploadID: imageUploadID,
			Status:        ProductStatusPublished,
		},
		Listing: CatalogListing{
			Scope:             scope,
			ListingID:         row.ListingID,
			ProductID:         row.ProductID,
			CategoryID:        row.CategoryID,
			MRPpaise:          paiseFromNullInt32(row.MRPpaise),
			SellingPricePaise: paiseFromNullInt32(row.SellingPricePaise),
			IsOrderable:       row.IsOrderable,
			PrimaryImageState: PrimaryImageState(row.PrimaryImageState),
			Status:            ListingStatus(row.ListingStatus),
			SourceImportRunID: row.ListingSourceImportRunID,
			Version:           row.ListingVersion,
		},
		Stock: CatalogStockSnapshot{
			Scope:             scope,
			ListingID:         row.ListingID,
			QuantityAvailable: quantityAvailable,
			StockState:        stockState,
			SourceImportRunID: stockSourceImportRunID,
			Version:           stockVersion,
		},
	}
}

func (h publishedReadHTTPHandler) authorizeRead(w http.ResponseWriter, r *http.Request) (PublishedReadScope, bool) {
	decision := EvaluateGuard(GuardedActionPublishedRead, h.config.GuardSnapshot)
	if !decision.Allowed {
		writeCatalogProblem(w, r, string(decision.ProblemCode), nil, map[string]any{
			"guard":       string(decision.GuardName),
			"reason_code": decision.ReasonCode,
		})
		return PublishedReadScope{}, false
	}
	if h.config.DataSource == nil {
		writeCatalogProblem(w, r, "system.dependency_unready", nil, map[string]any{"reason_code": "catalog_read_store_missing"})
		return PublishedReadScope{}, false
	}
	scope, err := h.config.ScopeResolver(r)
	if err != nil {
		code := problemCodeFromError(err)
		writeCatalogProblem(w, r, code, nil, nil)
		return PublishedReadScope{}, false
	}
	scope, code := validatePublishedReadScope(scope)
	if code != "" {
		writeCatalogProblem(w, r, code, nil, nil)
		return PublishedReadScope{}, false
	}
	return scope, true
}

func DefaultPublishedReadScopeResolver(r *http.Request) (PublishedReadScope, error) {
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	return PublishedReadScope{
		TenantID:  strings.TrimSpace(r.Header.Get("X-Zapna-Tenant-ID")),
		StoreID:   firstReadScopeValue(r.Header.Get(StoreIDHeader), r.URL.Query().Get("store_id")),
		OutletID:  firstReadScopeValue(r.Header.Get(OutletIDHeader), r.URL.Query().Get("outlet_id")),
		RequestID: requestID,
		ActorID:   strings.TrimSpace(r.Header.Get(ActorIDHeader)),
	}, nil
}

func firstReadScopeValue(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func validatePublishedReadScope(scope PublishedReadScope) (PublishedReadScope, string) {
	scope.TenantID = strings.TrimSpace(scope.TenantID)
	scope.StoreID = strings.TrimSpace(scope.StoreID)
	scope.OutletID = strings.TrimSpace(scope.OutletID)
	scope.RequestID = strings.TrimSpace(scope.RequestID)
	scope.ActorID = strings.TrimSpace(scope.ActorID)
	if scope.TenantID == "" || scope.StoreID == "" || scope.OutletID == "" || scope.RequestID == "" || scope.ActorID == "" {
		return PublishedReadScope{}, "tenant.required"
	}
	if !api.IsUUID(scope.TenantID) || !api.IsUUID(scope.StoreID) || !api.IsUUID(scope.OutletID) {
		return PublishedReadScope{}, "request.validation_failed"
	}
	if scope.TenantID == coredb.PlatformTenantID {
		return PublishedReadScope{}, "tenant.context_ambiguous"
	}
	for _, candidate := range scope.CandidateTenantIDs {
		candidate = strings.TrimSpace(candidate)
		if candidate != "" && (!api.IsUUID(candidate) || candidate != scope.TenantID) {
			return PublishedReadScope{}, "tenant.context_ambiguous"
		}
	}
	return scope, ""
}

func tenantContext(scope PublishedReadScope) coredb.TenantContext {
	return coredb.TenantContext{
		TenantID:           scope.TenantID,
		CandidateTenantIDs: append([]string(nil), scope.CandidateTenantIDs...),
		RequestID:          scope.RequestID,
		ActorID:            scope.ActorID,
	}
}

func categoryResponses(rows []coredb.CatalogCategory, scope PublishedReadScope) []CatalogCategoryResponse {
	result := []CatalogCategoryResponse{}
	for _, row := range rows {
		if row.TenantID != scope.TenantID || row.StoreID != scope.StoreID || row.OutletID != scope.OutletID || row.Status != "active" {
			continue
		}
		var parent *string
		if row.ParentCategoryID.Valid {
			parent = &row.ParentCategoryID.String
		}
		result = append(result, CatalogCategoryResponse{
			CategoryID:       row.CategoryID,
			ParentCategoryID: parent,
			DisplayName:      row.DisplayName,
			SortOrder:        row.SortOrder,
		})
	}
	return result
}

func listingRows(rows []coredb.PublishedCatalogListing, scope PublishedReadScope) []coredb.PublishedCatalogListing {
	result := []coredb.PublishedCatalogListing{}
	for _, row := range rows {
		if !listingRowPublishedInScope(row, scope) {
			continue
		}
		result = append(result, row)
	}
	return result
}

func listingRowPublishedInScope(row coredb.PublishedCatalogListing, scope PublishedReadScope) bool {
	return row.TenantID == scope.TenantID &&
		row.StoreID == scope.StoreID &&
		row.OutletID == scope.OutletID &&
		row.ListingStatus == "published"
}

func listingSummaries(rows []coredb.PublishedCatalogListing, primaryImageRefs map[string]string) []CatalogListingSummary {
	result := make([]CatalogListingSummary, 0, len(rows))
	for _, row := range rows {
		result = append(result, listingSummary(row, primaryImageRefs[row.ListingID]))
	}
	return result
}

func listingSummary(row coredb.PublishedCatalogListing, primaryImageRef string) CatalogListingSummary {
	return CatalogListingSummary{
		ListingID: row.ListingID,
		Product: CatalogListingProductResponse{
			ProductID:       row.ProductID,
			DisplayName:     row.ProductDisplayName,
			Brand:           nullableString(row.Brand),
			PackSize:        row.PackSize,
			UnitOfMeasure:   row.UnitOfMeasure,
			ImageUploadID:   nullableString(row.ImageUploadID),
			PrimaryImageRef: primaryImageRef,
		},
		Category: CatalogListingCategoryResponse{
			CategoryID:  row.CategoryID,
			DisplayName: row.CategoryDisplayName,
		},
		Price: CatalogListingPriceResponse{
			MRPPaise:            nullableInt32(row.MRPpaise),
			SellingPricePaise:   nullableInt32(row.SellingPricePaise),
			DisplayMRP:          displayCatalogINR(row.MRPpaise),
			DisplaySellingPrice: displayCatalogINR(row.SellingPricePaise),
		},
		Stock:          stockResponse(row),
		IsOrderable:    row.IsOrderable,
		ListingVersion: row.ListingVersion,
	}
}

func displayCatalogINR(value sql.NullInt32) string {
	if !value.Valid || value.Int32 < 0 {
		return ""
	}
	return fmt.Sprintf("₹%d.%02d", value.Int32/100, value.Int32%100)
}

func listingDetail(row coredb.PublishedCatalogListing, primaryImageRef string) CatalogListingDetail {
	return CatalogListingDetail{
		CatalogListingSummary: listingSummary(row, primaryImageRef),
		SourceRefs:            sourceRefs(row),
	}
}

func stockResponse(row coredb.PublishedCatalogListing) CatalogListingStockResponse {
	state := "unknown"
	if row.StockState.Valid && strings.TrimSpace(row.StockState.String) != "" {
		state = row.StockState.String
	}
	return CatalogListingStockResponse{
		QuantityAvailable: nullableString(row.QuantityAvailable),
		State:             state,
		Version:           nullableInt64(row.StockVersion),
		FreshnessAt:       nullableTime(row.FreshnessAt),
	}
}

func sourceRefs(row coredb.PublishedCatalogListing) []CatalogSourceRef {
	refs := []CatalogSourceRef{}
	if strings.TrimSpace(row.ListingSourceImportRunID) != "" {
		refs = append(refs, CatalogSourceRef{Kind: "listing_import_run", ID: strings.TrimSpace(row.ListingSourceImportRunID)})
	}
	if row.StockSourceImportRunID.Valid && strings.TrimSpace(row.StockSourceImportRunID.String) != "" {
		refs = append(refs, CatalogSourceRef{Kind: "stock_import_run", ID: strings.TrimSpace(row.StockSourceImportRunID.String)})
	}
	return refs
}

func nullableString(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	result := value.String
	return &result
}

func nullableInt32(value sql.NullInt32) *int32 {
	if !value.Valid {
		return nil
	}
	result := value.Int32
	return &result
}

func nullableInt64(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	result := value.Int64
	return &result
}

func nullableTime(value sql.NullTime) *string {
	if !value.Valid {
		return nil
	}
	result := value.Time.UTC().Format(time.RFC3339)
	return &result
}

func (h publishedReadHTTPHandler) decodeCategoryCursor(cursor string, scope PublishedReadScope, filterHash string) (CatalogCategoryResponse, error) {
	payload, err := pagination.DecodeCursor(cursor, h.config.PaginationCursorSecret, catalogCategoriesOperationID, catalogTenantHash(scope), filterHash, catalogReadCursorMaxAge, h.config.Now())
	if err != nil {
		return CatalogCategoryResponse{}, err
	}
	if len(payload.LastRowTuple) != 3 {
		return CatalogCategoryResponse{}, pagination.ErrCursorInvalid
	}
	sortOrder, err := strconv.ParseInt(payload.LastRowTuple[0], 10, 32)
	if err != nil {
		return CatalogCategoryResponse{}, pagination.ErrCursorInvalid
	}
	return CatalogCategoryResponse{
		SortOrder:   int32(sortOrder),
		DisplayName: payload.LastRowTuple[1],
		CategoryID:  payload.LastRowTuple[2],
	}, nil
}

func (h publishedReadHTTPHandler) encodeCategoryCursor(scope PublishedReadScope, filterHash string, last CatalogCategoryResponse) string {
	token, err := pagination.EncodeCursor(pagination.CursorPayload{
		OperationID:  catalogCategoriesOperationID,
		TenantHash:   catalogTenantHash(scope),
		FilterHash:   filterHash,
		SortTuple:    []string{"sort_order", "display_name", "category_id"},
		LastRowTuple: []string{strconv.Itoa(int(last.SortOrder)), last.DisplayName, last.CategoryID},
		IssuedAtUnix: h.config.Now().Unix(),
	}, h.config.PaginationCursorSecret)
	if err != nil {
		return ""
	}
	return token
}

func (h publishedReadHTTPHandler) decodeListingCursor(cursor string, scope PublishedReadScope, filterHash string) (coredb.ListPublishedListingsParams, error) {
	payload, err := pagination.DecodeCursor(cursor, h.config.PaginationCursorSecret, catalogListingsOperationID, catalogTenantHash(scope), filterHash, catalogReadCursorMaxAge, h.config.Now())
	if err != nil {
		return coredb.ListPublishedListingsParams{}, err
	}
	if len(payload.LastRowTuple) != 3 {
		return coredb.ListPublishedListingsParams{}, pagination.ErrCursorInvalid
	}
	sortOrder, err := strconv.ParseInt(payload.LastRowTuple[0], 10, 32)
	if err != nil {
		return coredb.ListPublishedListingsParams{}, pagination.ErrCursorInvalid
	}
	return coredb.ListPublishedListingsParams{
		AfterCategorySortOrder:  sql.NullInt32{Int32: int32(sortOrder), Valid: true},
		AfterProductDisplayName: payload.LastRowTuple[1],
		AfterListingID:          payload.LastRowTuple[2],
	}, nil
}

func (h publishedReadHTTPHandler) encodeListingCursor(scope PublishedReadScope, filterHash string, last coredb.PublishedCatalogListing) string {
	token, err := pagination.EncodeCursor(pagination.CursorPayload{
		OperationID:  catalogListingsOperationID,
		TenantHash:   catalogTenantHash(scope),
		FilterHash:   filterHash,
		SortTuple:    []string{"category_sort_order", "product_display_name", "listing_id"},
		LastRowTuple: []string{strconv.Itoa(int(last.CategorySortOrder)), last.ProductDisplayName, last.ListingID},
		IssuedAtUnix: h.config.Now().Unix(),
	}, h.config.PaginationCursorSecret)
	if err != nil {
		return ""
	}
	return token
}

func catalogTenantHash(scope PublishedReadScope) string {
	sum := sha256.Sum256([]byte("catalog-read:" + scope.TenantID + "\x00" + scope.StoreID + "\x00" + scope.OutletID))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func problemForMissReason(reason ListingReadMissReason) string {
	switch reason {
	case ListingReadMissWrongStoreOrOutlet:
		return string(ProblemListingNotFound)
	case ListingReadMissNotPublished:
		return string(ProblemListingNotPublished)
	default:
		return string(ProblemListingNotFound)
	}
}

func problemCodeFromError(err error) string {
	if err == nil {
		return ""
	}
	if code := coredb.ErrorCode(err); code != "" {
		return code
	}
	code := strings.TrimSpace(err.Error())
	switch code {
	case "tenant.required", "tenant.context_ambiguous", "request.validation_failed":
		return code
	default:
		return "system.internal"
	}
}

func writeCatalogDBProblem(w http.ResponseWriter, r *http.Request, err error) {
	writeCatalogProblem(w, r, problemCodeFromError(err), nil, nil)
}

func writeCatalogProblem(w http.ResponseWriter, r *http.Request, code string, fields []api.ProblemField, meta map[string]any) {
	recordCatalogProblemMetrics(r, code, fields)
	problem := api.NewProblem(code, catalogRequestID(w, r), fields, meta)
	apiversioning.ApplyProblemHeaders(w.Header(), problem.RequestID)
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}

func recordCatalogProblemMetrics(r *http.Request, code string, fields []api.ProblemField) {
	if r == nil {
		return
	}
	reason := catalogOperationalMetricReason(code)
	path := r.URL.Path
	if path == "/v1/internal/catalog/publish" && catalogPublishApplyFailureProblem(code) {
		_ = observability.RecordStorefrontMetric("catalog_import_apply_failures_total", map[string]string{"reason_code": reason})
	}
	if code == "tenant.required" || code == "tenant.context_ambiguous" {
		_ = observability.RecordStorefrontMetric("catalog_rls_denied_total", map[string]string{"reason_code": "tenant_context_denied"})
	}
	if code == string(ProblemPriceAboveMRP) {
		_ = observability.RecordStorefrontMetric("catalog_mrp_violation_total", map[string]string{"reason_code": "price_above_mrp"})
	}
	for _, field := range fields {
		if catalogQuantityPrecisionProblem(code, field) {
			_ = observability.RecordStorefrontMetric("catalog_quantity_precision_rejections_total", map[string]string{"reason_code": "fixed_scale_required"})
			break
		}
	}
}

func catalogPublishApplyFailureProblem(code string) bool {
	return strings.TrimSpace(code) == "system.internal"
}

func catalogQuantityPrecisionProblem(code string, field api.ProblemField) bool {
	if field.Reason == "fixed_scale_required" {
		return true
	}
	if code != string(ProblemStockUnavailable) {
		return false
	}
	return (field.Name == "quantity_available" && field.Reason == "invalid_available_quantity") ||
		(field.Name == "requested_quantity" && field.Reason == "invalid_requested_quantity")
}

func catalogOperationalMetricReason(code string) string {
	switch strings.TrimSpace(code) {
	case "audit_write_failed", "feature_disabled", "fixed_scale_required", "invalid_request", "not_found", "not_published", "price_above_mrp", "publish_not_approved", "request_rejected", "rls_denied", "scope_invalid", "stale_version", "stock_unavailable", "stock_unknown", "tenant_context_denied", "updated", "wrong_store_or_outlet", "emergency_pause_new_orders", "guard_disabled", "guard_snapshot_unavailable", "security_boundary_invariant_failed", "checkout_revalidation_required", "ordering_disabled", "snapshot_unavailable", "security_boundary_weakened", "checkout_revalidation_disabled":
		return strings.TrimSpace(code)
	case string(ProblemListingNotFound), "object.not_found":
		return "not_found"
	case string(ProblemListingNotPublished):
		return "not_published"
	case string(ProblemPriceAboveMRP):
		return "price_above_mrp"
	case string(ProblemStockUnavailable):
		return "stock_unavailable"
	case string(ProblemStockUnknown):
		return "stock_unknown"
	case string(ProblemStaleVersion):
		return "stale_version"
	case string(ProblemWrongStoreOrOutlet):
		return "wrong_store_or_outlet"
	case string(ProblemPublishNotApproved):
		return "publish_not_approved"
	case string(ProblemFeatureDisabled):
		return "feature_disabled"
	case "tenant.required", "tenant.context_ambiguous":
		return "tenant_context_denied"
	case "audit.write_unavailable":
		return "audit_write_failed"
	default:
		return "request_rejected"
	}
}

func writeCatalogJSON(w http.ResponseWriter, r *http.Request, status int, body any) {
	requestID := catalogRequestID(w, r)
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID:     requestID,
		APIVersion:    apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func catalogResponseMeta(w http.ResponseWriter, r *http.Request, now time.Time) api.ResponseMeta {
	return api.NewSuccessEnvelope(map[string]any{}, catalogRequestID(w, r), catalogAPIVersion, now).Meta
}

func catalogRequestID(w http.ResponseWriter, r *http.Request) string {
	value := w.Header().Get(api.RequestIDHeader)
	if strings.TrimSpace(value) == "" {
		value, _ = api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
		w.Header().Set(api.RequestIDHeader, value)
	}
	return value
}

func queryInt(value string) int {
	result, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0
	}
	return result
}

func catalogPageLimitCount(limit int, maximum int) int32 {
	if maximum <= 0 {
		maximum = catalogListingMaxLimit
	}
	if limit <= 0 || limit > maximum {
		limit = maximum
	}
	return int32(limit) + 1 // #nosec G115 -- limit is clamped to the catalog maximum (200).
}

type publishedReadPostgresDataSource struct {
	beginner any
	runtime  PublishedReadPostgresRuntime
}

func (s publishedReadPostgresDataSource) WithTenant(ctx context.Context, tenant coredb.TenantContext, fn func(context.Context, PublishedReadQueries) error) error {
	return coredb.WithTenant(ctx, s.beginner, tenant, func(ctx context.Context, tx coredb.Tx) error {
		return fn(ctx, postgresPublishedReadQueries{
			V2024Queries: coredb.NewV2024Queries(tx),
			tx:           tx,
			runtime:      s.runtime,
		})
	})
}

type postgresPublishedReadQueries struct {
	*coredb.V2024Queries
	tx      coredb.Tx
	runtime PublishedReadPostgresRuntime
}

func (q postgresPublishedReadQueries) ResolveProductImageReadinessBatch(
	ctx context.Context,
	scope CatalogScope,
	uploadIDs []string,
	purpose ImageReadinessPurpose,
) (map[string]ImageReadiness, error) {
	if q.runtime.ImageReadinessResolver == nil {
		return nil, ErrImageReadinessUnavailable
	}
	return q.runtime.ImageReadinessResolver.ResolveBatch(ctx, q.tx, scope, uploadIDs, purpose)
}

func (q postgresPublishedReadQueries) ResolveProductImageReadiness(
	ctx context.Context,
	scope CatalogScope,
	uploadID string,
	purpose ImageReadinessPurpose,
) (ImageReadiness, error) {
	if q.runtime.ImageReadinessResolver == nil {
		return ImageReadiness{}, ErrImageReadinessUnavailable
	}
	return q.runtime.ImageReadinessResolver.Resolve(ctx, q.tx, scope, uploadID, purpose)
}

func (q postgresPublishedReadQueries) ClassifyListingReadMiss(ctx context.Context, arg coredb.GetPublishedListingDetailParams) (ListingReadMissReason, error) {
	state, err := q.ReadCatalogListingPublicationState(ctx, coredb.CatalogListingLookupParams(arg))
	if err == nil {
		if state.ListingStatus != "published" || !state.ProductStatus.Valid || state.ProductStatus.String != "published" ||
			!state.CategoryStatus.Valid || state.CategoryStatus.String != "active" {
			return ListingReadMissNotPublished, nil
		}
		return ListingReadMissNotFound, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	return ListingReadMissNotFound, nil
}
