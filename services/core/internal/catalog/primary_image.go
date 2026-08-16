package catalog

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	PrimaryImageMaxBodyBytes int64 = 64 * 1024

	primaryImagePathPrefix       = "/v1/operator/catalog/listings/"
	primaryImagePathSuffix       = "/primary-image"
	primaryImageOperationID      = "attachCatalogListingPrimaryImage"
	primaryImageCapability       = authz.CapabilityCatalogImportApply
	primaryImageIdempotencyScope = "catalog.primary_image.attach.v1"
)

type PrimaryImageRequest struct {
	StoreID                string `json:"store_id"`
	OutletID               string `json:"outlet_id"`
	ListingID              string `json:"listing_id"`
	ImageUploadID          string `json:"image_upload_id"`
	ExpectedListingVersion int64  `json:"expected_listing_version"`

	idempotencyKeyHash string
}

type PrimaryImageEnvelope struct {
	Data PrimaryImageResponse `json:"data"`
	Meta api.ResponseMeta     `json:"meta"`
}

type PrimaryImageResponse struct {
	Listing       PrimaryImageListingResponse `json:"listing"`
	AuditEventRef string                      `json:"audit_event_ref"`
}

type PrimaryImageListingResponse struct {
	ListingID         string `json:"listing_id"`
	ProductID         string `json:"product_id"`
	ImageUploadID     string `json:"image_upload_id"`
	PrimaryImageRef   string `json:"primary_image_ref"`
	PrimaryImageState string `json:"primary_image_state"`
	Status            string `json:"status"`
	IsOrderable       bool   `json:"is_orderable"`
	Version           int64  `json:"version"`
	SourceImportRunID string `json:"source_import_run_id"`
}

type PrimaryImageDataSource interface {
	WithTenant(context.Context, coredb.TenantContext, func(context.Context, PrimaryImageQueries) error) error
}

type PrimaryImageQueries interface {
	LockPrimaryImageScope(context.Context, CatalogScope) error
	LockPrimaryImageListing(context.Context, CatalogScope, string) (coredb.CatalogListing, error)
	LockPrimaryImageProduct(context.Context, CatalogScope, string) (coredb.CatalogProduct, error)
	ResolveProductImageReadiness(context.Context, CatalogScope, string, ImageReadinessPurpose) (ImageReadiness, error)
	UpsertCatalogProduct(context.Context, coredb.UpsertCatalogProductParams) (coredb.CatalogProduct, error)
	UpsertCatalogListing(context.Context, coredb.UpsertCatalogListingParams) (coredb.CatalogListing, error)
	ReadCatalogPublishStateItems(context.Context, coredb.LockCatalogPublishScopeParams) ([]coredb.CatalogPublishStateItem, error)
}

type PrimaryImageHTTPConfig struct {
	DataSource    PrimaryImageDataSource
	GuardSnapshot CatalogGuardSnapshot
	ScopeResolver VisibilityScopeResolver
	AuditWriter   audit.Writer
	Now           func() time.Time
}

type PrimaryImagePostgresRuntime struct {
	ImageReadinessResolver TransactionalImageReadinessResolver
}

type OperatorCatalogHTTPConfig struct {
	DataSource    PrimaryImageDataSource
	GuardSnapshot CatalogGuardSnapshot
	ScopeResolver VisibilityScopeResolver
	Now           func() time.Time
}

type OperatorCatalogEnvelope struct {
	Data OperatorCatalogResponse `json:"data"`
	Meta api.ResponseMeta        `json:"meta"`
}

type OperatorCatalogResponse struct {
	Listings   []OperatorCatalogListing `json:"listings"`
	NextCursor string                   `json:"next_cursor,omitempty"`
	HasMore    bool                     `json:"has_more"`
}

type OperatorCatalogListing struct {
	ListingID         string `json:"listing_id"`
	ProductID         string `json:"product_id"`
	CategoryID        string `json:"category_id"`
	CategoryName      string `json:"category_name"`
	StockSnapshotID   string `json:"stock_snapshot_id,omitempty"`
	DisplayName       string `json:"display_name"`
	Brand             string `json:"brand,omitempty"`
	PackSize          string `json:"pack_size"`
	UnitOfMeasure     string `json:"unit_of_measure"`
	LocalSKU          string `json:"local_sku,omitempty"`
	ImageUploadID     string `json:"image_upload_id,omitempty"`
	MRPPaise          *int32 `json:"mrp_paise,omitempty"`
	SellingPricePaise *int32 `json:"selling_price_paise,omitempty"`
	AvailableStock    string `json:"available_stock,omitempty"`
	StockState        string `json:"stock_state,omitempty"`
	PrimaryImageState string `json:"primary_image_state"`
	Status            string `json:"status"`
	IsOrderable       bool   `json:"is_orderable"`
	Version           int64  `json:"version"`
	StockVersion      int64  `json:"stock_version,omitempty"`
	SourceImportRunID string `json:"source_import_run_id"`
}

func NewPrimaryImageHTTPHandler(config PrimaryImageHTTPConfig) http.Handler {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	if config.ScopeResolver == nil {
		config.ScopeResolver = DefaultVisibilityScopeResolver
	}
	return primaryImageHTTPHandler{config: config}
}

func NewOperatorCatalogHTTPHandler(config OperatorCatalogHTTPConfig) http.Handler {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	if config.ScopeResolver == nil {
		config.ScopeResolver = DefaultVisibilityScopeResolver
	}
	return operatorCatalogHTTPHandler{config: config}
}

func NewPrimaryImagePostgresDataSource(beginner any, runtime ...PrimaryImagePostgresRuntime) PrimaryImageDataSource {
	var dependencies PrimaryImagePostgresRuntime
	if len(runtime) > 0 {
		dependencies = runtime[0]
	}
	return primaryImagePostgresDataSource{beginner: beginner, runtime: dependencies}
}

type primaryImageHTTPHandler struct {
	config PrimaryImageHTTPConfig
}

type operatorCatalogHTTPHandler struct {
	config OperatorCatalogHTTPConfig
}

func (h operatorCatalogHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet || r.URL.Path != "/v1/operator/catalog/listings" {
		writeCatalogProblem(w, r, "object.not_found", nil, nil)
		return
	}
	scope, err := h.config.ScopeResolver(r)
	if err != nil {
		writeCatalogProblem(w, r, problemCodeFromError(err), nil, nil)
		return
	}
	scope, code := validateVisibilityScope(scope)
	if code != "" {
		writeCatalogProblem(w, r, code, nil, nil)
		return
	}
	if !(authz.Actor{Capabilities: scope.ActorCapabilities}).HasCapability(authz.CapabilityCatalogImportRunRead) {
		writeCatalogProblem(w, r, "auth.capability_denied", nil, nil)
		return
	}
	if decision := EvaluateGuard(GuardedActionOperatorVisibility, h.config.GuardSnapshot); !decision.Allowed {
		writeCatalogProblem(w, r, string(decision.ProblemCode), nil, map[string]any{
			"guard": string(decision.GuardName), "reason_code": decision.ReasonCode,
		})
		return
	}
	if h.config.DataSource == nil {
		writeCatalogProblem(w, r, "system.dependency_unready", nil, map[string]any{"reason_code": "operator_catalog_store_missing"})
		return
	}
	limit, after, fields := operatorCatalogPage(r)
	if len(fields) > 0 {
		writeCatalogProblem(w, r, "request.validation_failed", fields, nil)
		return
	}
	catalogScope := CatalogScope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID}
	var rows []coredb.CatalogPublishStateItem
	err = h.config.DataSource.WithTenant(r.Context(), visibilityTenantContext(scope), func(ctx context.Context, queries PrimaryImageQueries) error {
		rows, err = queries.ReadCatalogPublishStateItems(ctx, coredb.LockCatalogPublishScopeParams(catalogScope))
		return err
	})
	if err != nil {
		writeCatalogDBProblem(w, r, err)
		return
	}
	listings, err := operatorCatalogListings(rows)
	if err != nil {
		writeCatalogProblem(w, r, "system.internal", nil, nil)
		return
	}
	start := sort.Search(len(listings), func(index int) bool { return listings[index].ListingID > after })
	end := min(start+limit, len(listings))
	page := append([]OperatorCatalogListing(nil), listings[start:end]...)
	hasMore := end < len(listings)
	nextCursor := ""
	if hasMore && len(page) > 0 {
		nextCursor = page[len(page)-1].ListingID
	}
	writeCatalogJSON(w, r, http.StatusOK, OperatorCatalogEnvelope{
		Data: OperatorCatalogResponse{Listings: page, NextCursor: nextCursor, HasMore: hasMore},
		Meta: catalogResponseMeta(w, r, h.config.Now()),
	})
}

func (h primaryImageHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost ||
		!strings.HasPrefix(r.URL.Path, primaryImagePathPrefix) ||
		!strings.HasSuffix(r.URL.Path, primaryImagePathSuffix) {
		writeCatalogProblem(w, r, "object.not_found", nil, nil)
		return
	}
	listingID := strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, primaryImagePathPrefix), primaryImagePathSuffix))
	if !api.IsUUID(listingID) || strings.Contains(listingID, "/") {
		writeCatalogProblem(w, r, string(ProblemListingNotFound), nil, nil)
		return
	}
	h.attach(w, r, listingID)
}

func (h primaryImageHTTPHandler) attach(w http.ResponseWriter, r *http.Request, listingID string) {
	scope, err := h.config.ScopeResolver(r)
	if err != nil {
		writeCatalogProblem(w, r, problemCodeFromError(err), nil, nil)
		return
	}
	scope, code := validateVisibilityScope(scope)
	if code != "" {
		writeCatalogProblem(w, r, code, nil, nil)
		return
	}
	request, ok := decodePrimaryImageRequest(w, r)
	if !ok {
		return
	}
	request = normalizePrimaryImageRequest(request, r, listingID)
	if fields := validatePrimaryImageRequest(request, scope, listingID); len(fields) > 0 {
		writeCatalogProblem(w, r, "request.validation_failed", fields, nil)
		return
	}
	if !(authz.Actor{Capabilities: scope.ActorCapabilities}).HasCapability(primaryImageCapability) {
		writeCatalogProblem(w, r, "auth.capability_denied", nil, nil)
		return
	}
	if decision := EvaluateGuard(GuardedActionOperatorVisibility, h.config.GuardSnapshot); !decision.Allowed {
		writeCatalogProblem(w, r, string(decision.ProblemCode), nil, map[string]any{
			"guard":       string(decision.GuardName),
			"reason_code": decision.ReasonCode,
		})
		return
	}
	if h.config.DataSource == nil {
		writeCatalogProblem(w, r, "system.dependency_unready", nil, map[string]any{"reason_code": "catalog_primary_image_store_missing"})
		return
	}

	catalogScope := CatalogScope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID}
	var previousProduct coredb.CatalogProduct
	var previousListing coredb.CatalogListing
	var updated coredb.CatalogListing
	var readiness ImageReadiness
	err = h.config.DataSource.WithTenant(r.Context(), visibilityTenantContext(scope), func(ctx context.Context, queries PrimaryImageQueries) error {
		if err := queries.LockPrimaryImageScope(ctx, catalogScope); err != nil {
			return err
		}
		previousListing, err = queries.LockPrimaryImageListing(ctx, catalogScope, listingID)
		if err != nil {
			return err
		}
		if previousListing.Version != request.ExpectedListingVersion {
			return errPrimaryImageStaleVersion
		}
		previousProduct, err = queries.LockPrimaryImageProduct(ctx, catalogScope, previousListing.ProductID)
		if err != nil {
			return err
		}
		if previousProduct.Status != string(ProductStatusPublished) ||
			(previousListing.Status != string(ListingStatusPublished) && previousListing.Status != string(ListingStatusHidden)) {
			return errPrimaryImageListingUnavailable
		}
		readiness, err = queries.ResolveProductImageReadiness(
			ctx,
			catalogScope,
			request.ImageUploadID,
			ImageReadinessPurposeVisibility,
		)
		if err != nil || !readiness.Ready || readiness.Reason != ImageReadinessReady || strings.TrimSpace(readiness.PrimaryImageRef) == "" {
			return errPrimaryImageNotReady
		}
		imageChanged := !previousProduct.ImageUploadID.Valid || previousProduct.ImageUploadID.String != request.ImageUploadID
		_, err = queries.UpsertCatalogProduct(ctx, coredb.UpsertCatalogProductParams{
			TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
			ProductID: previousProduct.ProductID, DisplayName: previousProduct.DisplayName,
			Brand: previousProduct.Brand, PackSize: previousProduct.PackSize,
			UnitOfMeasure: previousProduct.UnitOfMeasure, Barcode: previousProduct.Barcode,
			LocalSKU:      previousProduct.LocalSKU,
			ImageUploadID: sql.NullString{String: request.ImageUploadID, Valid: true},
			CatalogKind:   previousProduct.CatalogKind, Status: previousProduct.Status,
		})
		if err != nil {
			return err
		}
		updated, err = queries.UpsertCatalogListing(ctx, coredb.UpsertCatalogListingParams{
			TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
			ListingID: previousListing.ListingID, ProductID: previousListing.ProductID,
			CategoryID: previousListing.CategoryID, MRPpaise: previousListing.MRPpaise,
			SellingPricePaise: previousListing.SellingPricePaise,
			IsOrderable:       previousListing.Status == string(ListingStatusPublished),
			PrimaryImageState: string(PrimaryImageStateReady), Status: previousListing.Status,
			SourceImportRunID: previousListing.SourceImportRunID,
			Version:           previousListing.Version, ForceVisibleVersionBump: imageChanged,
		})
		if err != nil {
			return err
		}
		entry := primaryImageAuditEntry(h.config.Now, w, r, scope, request, updated)
		if err := writePrimaryImageAudit(ctx, queries, h.config.AuditWriter, entry); err != nil {
			return primaryImageAuditWriteError{err: err}
		}
		return nil
	})
	if err != nil {
		var auditErr primaryImageAuditWriteError
		switch {
		case errors.As(err, &auditErr):
			writeCatalogProblem(w, r, "audit.write_unavailable", nil, nil)
		case errors.Is(err, errPrimaryImageStaleVersion):
			writeCatalogProblem(w, r, string(ProblemStaleVersion), nil, nil)
		case errors.Is(err, errPrimaryImageNotReady):
			writeCatalogProblem(w, r, string(ProblemListingNotPublished), []api.ProblemField{{Name: "image_upload_id", Reason: "primary_image_not_ready"}}, nil)
		case errors.Is(err, errPrimaryImageListingUnavailable), errors.Is(err, pgx.ErrNoRows), errors.Is(err, sql.ErrNoRows):
			writeCatalogProblem(w, r, string(ProblemListingNotFound), nil, nil)
		default:
			writeCatalogDBProblem(w, r, err)
		}
		return
	}

	writeCatalogJSON(w, r, http.StatusOK, PrimaryImageEnvelope{
		Data: PrimaryImageResponse{
			Listing: PrimaryImageListingResponse{
				ListingID: updated.ListingID, ProductID: updated.ProductID,
				ImageUploadID: request.ImageUploadID, PrimaryImageRef: readiness.PrimaryImageRef,
				PrimaryImageState: updated.PrimaryImageState, Status: updated.Status,
				IsOrderable: updated.IsOrderable, Version: updated.Version,
				SourceImportRunID: updated.SourceImportRunID,
			},
			AuditEventRef: audit.HashValue("catalog_primary_image_audit_event", strings.Join([]string{
				scope.RequestID, updated.ListingID, request.ImageUploadID, strconv.FormatInt(updated.Version, 10),
			}, ":")),
		},
		Meta: catalogResponseMeta(w, r, h.config.Now()),
	})
}

var (
	errPrimaryImageStaleVersion       = errors.New("catalog primary image stale version")
	errPrimaryImageNotReady           = errors.New("catalog primary image not ready")
	errPrimaryImageListingUnavailable = errors.New("catalog primary image listing unavailable")
)

type primaryImageAuditWriteError struct{ err error }

func (e primaryImageAuditWriteError) Error() string { return e.err.Error() }
func (e primaryImageAuditWriteError) Unwrap() error { return e.err }

func decodePrimaryImageRequest(w http.ResponseWriter, r *http.Request) (PrimaryImageRequest, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, PrimaryImageMaxBodyBytes+1))
	if err != nil {
		writeCatalogProblem(w, r, "request.invalid_json", nil, nil)
		return PrimaryImageRequest{}, false
	}
	if int64(len(body)) > PrimaryImageMaxBodyBytes {
		writeCatalogProblem(w, r, "request.body_too_large", nil, nil)
		return PrimaryImageRequest{}, false
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	var request PrimaryImageRequest
	if decoder.Decode(&request) != nil || decoder.Decode(&struct{}{}) != io.EOF {
		writeCatalogProblem(w, r, "request.invalid_json", nil, nil)
		return PrimaryImageRequest{}, false
	}
	return request, true
}

func normalizePrimaryImageRequest(request PrimaryImageRequest, r *http.Request, listingID string) PrimaryImageRequest {
	request.StoreID = strings.TrimSpace(request.StoreID)
	request.OutletID = strings.TrimSpace(request.OutletID)
	request.ListingID = strings.TrimSpace(request.ListingID)
	request.ImageUploadID = strings.TrimSpace(request.ImageUploadID)
	if request.ListingID == "" {
		request.ListingID = listingID
	}
	request.idempotencyKeyHash = audit.SafeIdempotencyReference(strings.TrimSpace(r.Header.Get(idempotency.Header)))
	return request
}

func validatePrimaryImageRequest(request PrimaryImageRequest, scope VisibilityScope, listingID string) []api.ProblemField {
	fields := make([]api.ProblemField, 0, 5)
	if request.StoreID != scope.StoreID {
		fields = append(fields, api.ProblemField{Name: "store_id", Reason: "request_scope_mismatch"})
	}
	if request.OutletID != scope.OutletID {
		fields = append(fields, api.ProblemField{Name: "outlet_id", Reason: "request_scope_mismatch"})
	}
	if request.ListingID != listingID || !api.IsUUID(request.ListingID) {
		fields = append(fields, api.ProblemField{Name: "listing_id", Reason: "path_body_listing_mismatch"})
	}
	if !api.IsUUID(request.ImageUploadID) {
		fields = append(fields, api.ProblemField{Name: "image_upload_id", Reason: "invalid_uuid"})
	}
	if request.ExpectedListingVersion < 1 {
		fields = append(fields, api.ProblemField{Name: "expected_listing_version", Reason: "positive_version_required"})
	}
	return fields
}

func operatorCatalogPage(r *http.Request) (int, string, []api.ProblemField) {
	limit := 50
	fields := make([]api.ProblemField, 0, 2)
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 200 {
			fields = append(fields, api.ProblemField{Name: "limit", Reason: "range_1_200_required"})
		} else {
			limit = value
		}
	}
	after := strings.TrimSpace(r.URL.Query().Get("after_listing_id"))
	if after != "" && !api.IsUUID(after) {
		fields = append(fields, api.ProblemField{Name: "after_listing_id", Reason: "invalid_uuid"})
	}
	return limit, after, fields
}

type operatorCatalogProductState struct {
	ProductID     string  `json:"product_id"`
	DisplayName   string  `json:"display_name"`
	Brand         *string `json:"brand"`
	PackSize      string  `json:"pack_size"`
	UnitOfMeasure string  `json:"unit_of_measure"`
	LocalSKU      *string `json:"local_sku"`
	ImageUploadID *string `json:"image_upload_id"`
}

type operatorCatalogCategoryState struct {
	CategoryID  string `json:"category_id"`
	DisplayName string `json:"display_name"`
}

type operatorCatalogListingState struct {
	ListingID         string `json:"listing_id"`
	ProductID         string `json:"product_id"`
	CategoryID        string `json:"category_id"`
	MRPPaise          *int32 `json:"mrp_paise"`
	SellingPricePaise *int32 `json:"selling_price_paise"`
	IsOrderable       bool   `json:"is_orderable"`
	PrimaryImageState string `json:"primary_image_state"`
	Status            string `json:"status"`
	SourceImportRunID string `json:"source_import_run_id"`
	Version           int64  `json:"version"`
}

type operatorCatalogStockState struct {
	StockSnapshotID   string      `json:"stock_snapshot_id"`
	ListingID         string      `json:"listing_id"`
	QuantityAvailable json.Number `json:"quantity_available"`
	StockState        string      `json:"stock_state"`
	Version           int64       `json:"version"`
}

func operatorCatalogListings(rows []coredb.CatalogPublishStateItem) ([]OperatorCatalogListing, error) {
	categories := make(map[string]operatorCatalogCategoryState)
	products := make(map[string]operatorCatalogProductState)
	listings := make([]operatorCatalogListingState, 0)
	stocks := make(map[string]operatorCatalogStockState)
	for _, row := range rows {
		decoder := json.NewDecoder(strings.NewReader(row.Payload))
		decoder.UseNumber()
		switch row.Kind {
		case "category":
			var value operatorCatalogCategoryState
			if err := decoder.Decode(&value); err != nil || value.CategoryID != row.ID ||
				!api.IsUUID(value.CategoryID) || strings.TrimSpace(value.DisplayName) == "" {
				return nil, errors.New("operator catalog category state invalid")
			}
			categories[value.CategoryID] = value
		case "product":
			var value operatorCatalogProductState
			if err := decoder.Decode(&value); err != nil || value.ProductID != row.ID || !api.IsUUID(value.ProductID) {
				return nil, errors.New("operator catalog product state invalid")
			}
			products[value.ProductID] = value
		case "listing":
			var value operatorCatalogListingState
			if err := decoder.Decode(&value); err != nil || value.ListingID != row.ID ||
				!api.IsUUID(value.ListingID) || !api.IsUUID(value.ProductID) || !api.IsUUID(value.CategoryID) ||
				value.Version < 1 ||
				!knownListingStatus(ListingStatus(value.Status)) ||
				!PrimaryImageState(value.PrimaryImageState).Valid() {
				return nil, errors.New("operator catalog listing state invalid")
			}
			listings = append(listings, value)
		case "stock":
			var value operatorCatalogStockState
			if err := decoder.Decode(&value); err != nil || value.ListingID != row.ID ||
				!api.IsUUID(value.ListingID) || !api.IsUUID(value.StockSnapshotID) || value.Version < 1 {
				return nil, errors.New("operator catalog stock state invalid")
			}
			stocks[value.ListingID] = value
		}
	}
	sort.Slice(listings, func(left, right int) bool { return listings[left].ListingID < listings[right].ListingID })
	result := make([]OperatorCatalogListing, 0, len(listings))
	for _, listing := range listings {
		product, ok := products[listing.ProductID]
		if !ok || strings.TrimSpace(product.DisplayName) == "" {
			return nil, errors.New("operator catalog product state missing")
		}
		category, ok := categories[listing.CategoryID]
		if !ok || strings.TrimSpace(category.DisplayName) == "" {
			return nil, errors.New("operator catalog category state missing")
		}
		row := OperatorCatalogListing{
			ListingID: listing.ListingID, ProductID: listing.ProductID, CategoryID: listing.CategoryID,
			CategoryName: category.DisplayName,
			DisplayName: product.DisplayName, PackSize: product.PackSize,
			UnitOfMeasure: product.UnitOfMeasure, MRPPaise: listing.MRPPaise,
			SellingPricePaise: listing.SellingPricePaise,
			PrimaryImageState: listing.PrimaryImageState, Status: listing.Status,
			IsOrderable: listing.IsOrderable, Version: listing.Version,
			SourceImportRunID: listing.SourceImportRunID,
		}
		if product.Brand != nil {
			row.Brand = strings.TrimSpace(*product.Brand)
		}
		if product.LocalSKU != nil {
			row.LocalSKU = strings.TrimSpace(*product.LocalSKU)
		}
		if product.ImageUploadID != nil {
			row.ImageUploadID = strings.TrimSpace(*product.ImageUploadID)
		}
		if stock, ok := stocks[listing.ListingID]; ok {
			quantity, err := strconv.ParseFloat(stock.QuantityAvailable.String(), 64)
			if err != nil || quantity < 0 {
				return nil, errors.New("operator catalog stock quantity invalid")
			}
			row.AvailableStock = strconv.FormatFloat(quantity, 'f', 3, 64)
			row.StockState = stock.StockState
			row.StockSnapshotID = stock.StockSnapshotID
			row.StockVersion = stock.Version
		}
		result = append(result, row)
	}
	return result, nil
}

func primaryImageAuditEntry(
	now func() time.Time,
	w http.ResponseWriter,
	r *http.Request,
	scope VisibilityScope,
	request PrimaryImageRequest,
	updated coredb.CatalogListing,
) audit.Entry {
	return audit.Entry{
		TenantID: scope.TenantID, RequestID: catalogRequestID(w, r),
		TraceID:   audit.HashValue("correlation_id", strings.TrimSpace(r.Header.Get("X-Correlation-ID"))),
		ActorType: "operator", ActorID: scope.ActorID, Capability: primaryImageCapability,
		Action: "catalog.primary_image.attached", TargetType: "catalog_listing", TargetID: updated.ListingID,
		Decision: "allow", Reason: "image_ready", IdempotencyScope: primaryImageIdempotencyScope,
		IdempotencyKey: safeAuditHash(request.idempotencyKeyHash),
		RetentionClass: audit.RetentionClassOperationalAudit, CreatedAt: now().UTC(),
		OperationID: primaryImageOperationID, HighRiskAbortable: true,
		SafeNew: map[string]any{
			"tenant_id": scope.TenantID, "store_id": scope.StoreID, "outlet_id": scope.OutletID,
			"listing_id": updated.ListingID, "product_id": updated.ProductID,
			"image_upload_id": request.ImageUploadID, "primary_image_state": updated.PrimaryImageState,
			"status": updated.Status, "is_orderable": updated.IsOrderable, "version": updated.Version,
			"source_import_run_id": safeAuditUUID(updated.SourceImportRunID),
		},
	}
}

type primaryImageTransactionQueries interface {
	Transaction() coredb.Tx
}

func writePrimaryImageAudit(ctx context.Context, queries PrimaryImageQueries, writer audit.Writer, entry audit.Entry) error {
	if transactionQueries, ok := queries.(primaryImageTransactionQueries); ok {
		txWriter, _ := writer.(audit.TxWriter)
		return audit.RequiredWriteTx(ctx, txWriter, transactionQueries.Transaction(), entry)
	}
	return audit.RequiredWrite(ctx, writer, entry)
}

type primaryImagePostgresDataSource struct {
	beginner any
	runtime  PrimaryImagePostgresRuntime
}

func (s primaryImagePostgresDataSource) WithTenant(ctx context.Context, tenant coredb.TenantContext, fn func(context.Context, PrimaryImageQueries) error) error {
	return coredb.WithTenant(ctx, s.beginner, tenant, func(ctx context.Context, tx coredb.Tx) error {
		return fn(ctx, postgresPrimaryImageQueries{
			V2024Queries: coredb.NewV2024Queries(tx),
			tx:           tx, runtime: s.runtime,
		})
	})
}

type postgresPrimaryImageQueries struct {
	*coredb.V2024Queries
	tx      coredb.Tx
	runtime PrimaryImagePostgresRuntime
}

func (q postgresPrimaryImageQueries) Transaction() coredb.Tx { return q.tx }

func (q postgresPrimaryImageQueries) LockPrimaryImageScope(ctx context.Context, scope CatalogScope) error {
	_, err := q.LockCatalogPublishScope(ctx, coredb.LockCatalogPublishScopeParams(scope))
	return err
}

func (q postgresPrimaryImageQueries) LockPrimaryImageListing(ctx context.Context, scope CatalogScope, listingID string) (coredb.CatalogListing, error) {
	rows, err := q.LockCatalogListings(ctx, coredb.LockCatalogListingsParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
		ListingIDs: []string{listingID},
	})
	if err != nil {
		return coredb.CatalogListing{}, err
	}
	if len(rows) != 1 || rows[0].ListingID != listingID {
		return coredb.CatalogListing{}, pgx.ErrNoRows
	}
	return rows[0], nil
}

func (q postgresPrimaryImageQueries) LockPrimaryImageProduct(ctx context.Context, scope CatalogScope, productID string) (coredb.CatalogProduct, error) {
	rows, err := q.LockCatalogProducts(ctx, coredb.LockCatalogProductsParams{
		TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID,
		ProductIDs: []string{productID},
	})
	if err != nil {
		return coredb.CatalogProduct{}, err
	}
	if len(rows) != 1 || rows[0].ProductID != productID {
		return coredb.CatalogProduct{}, pgx.ErrNoRows
	}
	return rows[0], nil
}

func (q postgresPrimaryImageQueries) ResolveProductImageReadiness(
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
