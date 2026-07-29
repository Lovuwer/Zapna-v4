package catalog

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/observability"
)

const (
	snapshotPathPrefix       = "/v1/internal/catalog/listings/"
	snapshotPathSuffix       = "/snapshot"
	snapshotOperationID      = "createCatalogListingSnapshot"
	snapshotCapability       = "catalog.checkout.snapshot"
	snapshotIdempotencyScope = "catalog.checkout.snapshot.v1"
)

type SnapshotDataSource interface {
	WithTenant(context.Context, coredb.TenantContext, func(context.Context, SnapshotQueries) error) error
}

type SnapshotQueries interface {
	ReadCheckoutListingSnapshot(context.Context, coredb.ReadCheckoutListingSnapshotParams) (coredb.CheckoutListingSnapshot, error)
	ClassifyCheckoutSnapshotMiss(context.Context, coredb.ReadCheckoutListingSnapshotParams) (SnapshotMissReason, error)
	ResolveProductImageReadiness(context.Context, CatalogScope, string, ImageReadinessPurpose) (ImageReadiness, error)
}

type SnapshotScopeResolver func(*http.Request) (SnapshotScope, error)

type SnapshotHTTPConfig struct {
	DataSource    SnapshotDataSource
	GuardSnapshot CatalogGuardSnapshot
	ScopeResolver SnapshotScopeResolver
	AuditWriter   audit.Writer
	Now           func() time.Time
}

func NewSnapshotHTTPHandler(config SnapshotHTTPConfig) http.Handler {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	if config.ScopeResolver == nil {
		config.ScopeResolver = DefaultSnapshotScopeResolver
	}
	return snapshotHTTPHandler{config: config}
}

type SnapshotPostgresRuntime struct {
	ImageReadinessResolver TransactionalImageReadinessResolver
}

func NewSnapshotPostgresDataSource(beginner any, runtime ...SnapshotPostgresRuntime) SnapshotDataSource {
	var resolved SnapshotPostgresRuntime
	if len(runtime) > 0 {
		resolved = runtime[0]
	}
	return snapshotPostgresDataSource{beginner: beginner, runtime: resolved}
}

type snapshotHTTPHandler struct {
	config SnapshotHTTPConfig
}

func (h snapshotHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !strings.HasPrefix(r.URL.Path, snapshotPathPrefix) || !strings.HasSuffix(r.URL.Path, snapshotPathSuffix) {
		writeCatalogProblem(w, r, "object.not_found", nil, nil)
		return
	}
	listingID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, snapshotPathPrefix), snapshotPathSuffix)
	if strings.TrimSpace(listingID) == "" || strings.Contains(listingID, "/") {
		recordCatalogSnapshotMetric("rejected", "invalid_listing_id")
		writeCatalogProblem(w, r, string(ProblemListingNotFound), nil, nil)
		return
	}
	h.serveSnapshot(w, r, strings.TrimSpace(listingID))
}

func (h snapshotHTTPHandler) serveSnapshot(w http.ResponseWriter, r *http.Request, listingID string) {
	scope, err := h.config.ScopeResolver(r)
	if err != nil {
		recordCatalogSnapshotMetric("rejected", "scope_invalid")
		writeCatalogProblem(w, r, problemCodeFromError(err), nil, nil)
		return
	}
	scope, code := validateSnapshotScope(scope)
	if code != "" {
		recordCatalogSnapshotMetric("rejected", "scope_invalid")
		writeCatalogProblem(w, r, code, nil, nil)
		return
	}
	request, ok := h.decodeRequest(w, r)
	if !ok {
		recordCatalogSnapshotMetric("rejected", "invalid_request")
		return
	}
	request = normalizeSnapshotRequest(request, r, listingID)
	if result := validateSnapshotRequest(request, scope, listingID); !result.OK() {
		h.writeSnapshotValidationProblem(w, r, scope, request, result)
		return
	}
	decision := EvaluateGuard(GuardedActionCheckoutSnapshot, h.config.GuardSnapshot)
	if !decision.Allowed {
		reason := snapshotReasonCode(decision.ReasonCode)
		recordCatalogSnapshotMetric("blocked", reason)
		if !h.writeSnapshotRejectedAudit(w, r, scope, request, string(decision.ProblemCode), reason) {
			return
		}
		writeCatalogProblem(w, r, string(decision.ProblemCode), nil, map[string]any{
			"guard":       string(decision.GuardName),
			"reason_code": decision.ReasonCode,
		})
		return
	}
	if h.config.DataSource == nil {
		recordCatalogSnapshotMetric("error", "datasource_missing")
		writeCatalogProblem(w, r, "system.dependency_unready", nil, map[string]any{"reason_code": "catalog_snapshot_store_missing"})
		return
	}

	params := coredb.ReadCheckoutListingSnapshotParams{
		TenantID:               scope.TenantID,
		StoreID:                scope.StoreID,
		OutletID:               scope.OutletID,
		ListingID:              listingID,
		ExpectedListingVersion: request.ExpectedListingVersion,
	}
	var row coredb.CheckoutListingSnapshot
	var missReason SnapshotMissReason
	var validation ValidationResult
	readinessDenied := false
	err = h.config.DataSource.WithTenant(r.Context(), snapshotTenantContext(scope), func(ctx context.Context, queries SnapshotQueries) error {
		var err error
		row, err = queries.ReadCheckoutListingSnapshot(ctx, params)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			missReason, err = queries.ClassifyCheckoutSnapshotMiss(ctx, params)
			return err
		}
		if err != nil {
			return err
		}
		if !snapshotRowInScope(row, scope, listingID) {
			readinessDenied = true
			return nil
		}
		fixture := catalogFixtureFromSnapshotRow(row)
		if !validateStaticCompatibility(fixture).OK() {
			readinessDenied = true
			return nil
		}
		validation = ValidateCheckoutSnapshotEligibility(CheckoutSnapshotRequest{
			Context:                fixture,
			RequestedQuantity:      request.RequestedQuantity,
			ExpectedListingVersion: request.ExpectedListingVersion,
			ExpectedStockVersion:   request.ExpectedStockVersion,
		})
		if !validation.OK() {
			return nil
		}
		readiness, resolveErr := queries.ResolveProductImageReadiness(
			ctx,
			fixture.Listing.Scope,
			fixture.Product.ImageUploadID,
			ImageReadinessPurposeCheckoutSnapshot,
		)
		if resolveErr != nil || !ValidateCheckoutCompatibility(CatalogPublicationEligibilityInput{
			Fixture:        fixture,
			ImageReadiness: readiness,
		}).OK() {
			readinessDenied = true
			return nil
		}
		return nil
	})
	if err != nil {
		recordCatalogSnapshotMetric("error", "datasource_error")
		writeCatalogDBProblem(w, r, err)
		return
	}
	if missReason != "" {
		code := problemForSnapshotMissReason(missReason)
		reason := snapshotProblemReason(code)
		recordCatalogSnapshotMetric("rejected", reason)
		if !h.writeSnapshotRejectedAudit(w, r, scope, request, code, reason) {
			return
		}
		writeCatalogProblem(w, r, code, nil, nil)
		return
	}
	if readinessDenied {
		recordCatalogSnapshotMetric("rejected", "listing_not_found")
		if !h.writeSnapshotRejectedAudit(w, r, scope, request, string(ProblemListingNotFound), "listing_not_found") {
			return
		}
		writeCatalogProblem(w, r, string(ProblemListingNotFound), nil, nil)
		return
	}
	if !snapshotRowInScope(row, scope, listingID) {
		recordCatalogSnapshotMetric("rejected", "wrong_store_or_outlet")
		if !h.writeSnapshotRejectedAudit(w, r, scope, request, string(ProblemWrongStoreOrOutlet), "wrong_store_or_outlet") {
			return
		}
		writeCatalogProblem(w, r, string(ProblemWrongStoreOrOutlet), nil, nil)
		return
	}
	if !validation.OK() {
		h.writeSnapshotValidationProblem(w, r, scope, request, validation)
		return
	}

	snapshot := snapshotFromRow(row)
	if !h.writeSnapshotCreatedAudit(w, r, scope, request, snapshot) {
		return
	}
	response := SnapshotEnvelope{
		Data: SnapshotResponse{Snapshot: snapshot},
		Meta: catalogResponseMeta(w, r, h.config.Now()),
	}
	recordCatalogSnapshotMetric("success", "none")
	writeCatalogJSON(w, r, http.StatusOK, response)
}

func (h snapshotHTTPHandler) decodeRequest(w http.ResponseWriter, r *http.Request) (SnapshotRequest, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, SnapshotMaxBodyBytes+1))
	if err != nil {
		writeCatalogProblem(w, r, "request.invalid_json", nil, nil)
		return SnapshotRequest{}, false
	}
	if int64(len(body)) > SnapshotMaxBodyBytes {
		writeCatalogProblem(w, r, "request.body_too_large", nil, nil)
		return SnapshotRequest{}, false
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	var request SnapshotRequest
	if err := decoder.Decode(&request); err != nil {
		writeCatalogProblem(w, r, "request.invalid_json", nil, nil)
		return SnapshotRequest{}, false
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		writeCatalogProblem(w, r, "request.invalid_json", nil, nil)
		return SnapshotRequest{}, false
	}
	return request, true
}

func DefaultSnapshotScopeResolver(r *http.Request) (SnapshotScope, error) {
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	return SnapshotScope{
		TenantID:  strings.TrimSpace(r.Header.Get("X-Zapna-Tenant-ID")),
		StoreID:   strings.TrimSpace(r.Header.Get(StoreIDHeader)),
		OutletID:  strings.TrimSpace(r.Header.Get(OutletIDHeader)),
		RequestID: requestID,
		ActorID:   strings.TrimSpace(r.Header.Get(ActorIDHeader)),
	}, nil
}

func validateSnapshotScope(scope SnapshotScope) (SnapshotScope, string) {
	scope.TenantID = strings.TrimSpace(scope.TenantID)
	scope.StoreID = strings.TrimSpace(scope.StoreID)
	scope.OutletID = strings.TrimSpace(scope.OutletID)
	scope.RequestID = strings.TrimSpace(scope.RequestID)
	scope.ActorID = strings.TrimSpace(scope.ActorID)
	if scope.TenantID == "" || scope.StoreID == "" || scope.OutletID == "" || scope.RequestID == "" || scope.ActorID == "" {
		return SnapshotScope{}, "tenant.required"
	}
	if !api.IsUUID(scope.TenantID) || !api.IsUUID(scope.StoreID) || !api.IsUUID(scope.OutletID) {
		return SnapshotScope{}, "request.validation_failed"
	}
	if !safePublishActorRef(scope.ActorID) {
		return SnapshotScope{}, "request.validation_failed"
	}
	if scope.TenantID == coredb.PlatformTenantID {
		return SnapshotScope{}, "tenant.context_ambiguous"
	}
	for _, candidate := range scope.CandidateTenantIDs {
		candidate = strings.TrimSpace(candidate)
		if candidate != "" && (!api.IsUUID(candidate) || candidate != scope.TenantID) {
			return SnapshotScope{}, "tenant.context_ambiguous"
		}
	}
	return scope, ""
}

func snapshotTenantContext(scope SnapshotScope) coredb.TenantContext {
	return coredb.TenantContext{
		TenantID:           scope.TenantID,
		CandidateTenantIDs: append([]string(nil), scope.CandidateTenantIDs...),
		RequestID:          scope.RequestID,
		ActorID:            scope.ActorID,
	}
}

func normalizeSnapshotRequest(request SnapshotRequest, r *http.Request, listingID string) SnapshotRequest {
	request.StoreID = strings.TrimSpace(request.StoreID)
	request.OutletID = strings.TrimSpace(request.OutletID)
	request.ListingID = strings.TrimSpace(request.ListingID)
	request.RequestedQuantity = strings.TrimSpace(request.RequestedQuantity)
	request.SourceAuthority = strings.TrimSpace(request.SourceAuthority)
	if request.SourceAuthority == "" {
		request.SourceAuthority = string(SourceAuthorityZapnaPublishedCatalog)
	}
	request.SourceRef = strings.TrimSpace(request.SourceRef)
	if request.SourceRef == "" {
		request.SourceRef = snapshotListingSafeRef(listingID)
	}
	request.IdempotencyKeyHash = strings.TrimSpace(request.IdempotencyKeyHash)
	headerHash := audit.SafeIdempotencyReference(strings.TrimSpace(r.Header.Get(idempotency.Header)))
	if headerHash != "" {
		if request.IdempotencyKeyHash != "" && request.IdempotencyKeyHash != headerHash {
			request.idempotencyHashMismatch = true
		}
		request.IdempotencyKeyHash = headerHash
	}
	return request
}

func validateSnapshotRequest(request SnapshotRequest, scope SnapshotScope, pathListingID string) ValidationResult {
	if request.StoreID != scope.StoreID || request.OutletID != scope.OutletID {
		return problem(ProblemWrongStoreOrOutlet, "scope", "request_scope_mismatch")
	}
	if request.ListingID != pathListingID {
		return problem(ProblemListingNotFound, "listing_id", "path_body_listing_mismatch")
	}
	if !api.IsUUID(request.StoreID) || !api.IsUUID(request.OutletID) || !api.IsUUID(request.ListingID) {
		return problem(ProblemCode("request.validation_failed"), "listing_id", "invalid_snapshot_scope")
	}
	if request.ExpectedListingVersion < 0 || request.ExpectedStockVersion < 0 {
		return problem(ProblemCode("request.validation_failed"), "expected_version", "negative_expected_version")
	}
	if _, err := ParseQuantity(request.RequestedQuantity); err != nil {
		return problem(ProblemStockUnavailable, "requested_quantity", "invalid_requested_quantity")
	}
	if request.idempotencyHashMismatch {
		return problem(ProblemCode("request.validation_failed"), "idempotency_key_hash", "idempotency_hash_mismatch")
	}
	sourceAuthority := ValidateSourceAuthority(SourceAuthorityInput{
		Kind:    SourceAuthorityKind(request.SourceAuthority),
		Intent:  SourceIntentCheckout,
		SafeRef: request.SourceRef,
	})
	if !sourceAuthority.OK() {
		return sourceAuthority
	}
	return okResult()
}

func (h snapshotHTTPHandler) writeSnapshotValidationProblem(w http.ResponseWriter, r *http.Request, scope SnapshotScope, request SnapshotRequest, result ValidationResult) {
	issue := firstValidationIssue(result)
	fields := []api.ProblemField{{Name: issue.Field, Reason: issue.ReasonCode}}
	code := string(issue.ProblemCode)
	reason := snapshotProblemReason(code)
	if strings.TrimSpace(issue.ReasonCode) != "" {
		reason = issue.ReasonCode
	}
	recordCatalogSnapshotMetric("rejected", snapshotProblemReason(code))
	if !h.writeSnapshotRejectedAudit(w, r, scope, request, code, reason) {
		return
	}
	writeCatalogProblem(w, r, code, fields, map[string]any{"reason_code": issue.ReasonCode})
}

func (h snapshotHTTPHandler) writeSnapshotRejectedAudit(w http.ResponseWriter, r *http.Request, scope SnapshotScope, request SnapshotRequest, code string, reason string) bool {
	entry := h.snapshotAuditEntry(w, r, scope, request, "catalog.checkout.snapshot.rejected", safeAuditUUID(request.ListingID), "deny", reason)
	entry.SafeNew = snapshotRejectedAuditFacts(request, code, reason)
	if err := audit.RequiredWrite(r.Context(), h.config.AuditWriter, entry); err != nil {
		writeCatalogProblem(w, r, "audit.write_unavailable", nil, nil)
		return false
	}
	return true
}

func (h snapshotHTTPHandler) writeSnapshotCreatedAudit(w http.ResponseWriter, r *http.Request, scope SnapshotScope, request SnapshotRequest, snapshot CatalogSnapshot) bool {
	entry := h.snapshotAuditEntry(w, r, scope, request, "catalog.checkout.snapshot.created", safeAuditUUID(snapshot.ListingID), "allow", "snapshot_created")
	entry.SafeNew = snapshotCreatedAuditFacts(request, snapshot)
	if err := audit.RequiredWrite(r.Context(), h.config.AuditWriter, entry); err != nil {
		writeCatalogProblem(w, r, "audit.write_unavailable", nil, nil)
		return false
	}
	return true
}

func (h snapshotHTTPHandler) snapshotAuditEntry(w http.ResponseWriter, r *http.Request, scope SnapshotScope, request SnapshotRequest, action string, targetID string, decision string, reason string) audit.Entry {
	return audit.Entry{
		TenantID:          scope.TenantID,
		RequestID:         catalogRequestID(w, r),
		ActorType:         "service",
		ActorID:           scope.ActorID,
		Capability:        snapshotCapability,
		Action:            action,
		TargetType:        "catalog_listing",
		TargetID:          targetID,
		Decision:          decision,
		Reason:            reason,
		IdempotencyScope:  snapshotIdempotencyScope,
		IdempotencyKey:    safeAuditHash(request.IdempotencyKeyHash),
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         h.config.Now().UTC(),
		OperationID:       snapshotOperationID,
		HighRiskAbortable: true,
	}
}

func snapshotRejectedAuditFacts(request SnapshotRequest, code string, reason string) map[string]any {
	facts := snapshotRequestAuditFacts(request)
	facts["problem_code"] = code
	facts["reason_code"] = reason
	facts["classification"] = "rejected"
	return facts
}

func snapshotCreatedAuditFacts(request SnapshotRequest, snapshot CatalogSnapshot) map[string]any {
	facts := snapshotRequestAuditFacts(request)
	facts["classification"] = "created"
	facts["snapshot_hash"] = safeAuditHash(snapshot.SnapshotHash)
	facts["listing_version"] = snapshot.ListingVersion
	if snapshot.Stock.Version != nil {
		facts["stock_version"] = *snapshot.Stock.Version
	}
	if strings.TrimSpace(snapshot.Stock.State) != "" {
		facts["stock_state"] = snapshot.Stock.State
	}
	if snapshot.Stock.QuantityAvailable != nil {
		facts["quantity_available"] = *snapshot.Stock.QuantityAvailable
	}
	if snapshot.Price.MRPPaise != nil {
		facts["mrp_paise"] = *snapshot.Price.MRPPaise
	}
	if snapshot.Price.SellingPricePaise != nil {
		facts["selling_price_paise"] = *snapshot.Price.SellingPricePaise
	}
	for _, ref := range snapshot.SourceRefs {
		switch ref.Kind {
		case "listing_import_run":
			if value := safeAuditUUID(ref.ID); value != "" {
				facts["listing_source_import_run_id"] = value
			}
		case "stock_import_run":
			if value := safeAuditUUID(ref.ID); value != "" {
				facts["stock_source_import_run_id"] = value
			}
		}
	}
	return facts
}

func snapshotRequestAuditFacts(request SnapshotRequest) map[string]any {
	facts := map[string]any{
		"source_authority":         request.SourceAuthority,
		"source_ref":               request.SourceRef,
		"requested_quantity":       request.RequestedQuantity,
		"expected_listing_version": request.ExpectedListingVersion,
		"expected_stock_version":   request.ExpectedStockVersion,
	}
	if storeID := safeAuditUUID(request.StoreID); storeID != "" {
		facts["store_id"] = storeID
	}
	if outletID := safeAuditUUID(request.OutletID); outletID != "" {
		facts["outlet_id"] = outletID
	}
	if listingID := safeAuditUUID(request.ListingID); listingID != "" {
		facts["listing_id"] = listingID
	}
	return facts
}

func catalogFixtureFromSnapshotRow(row coredb.CheckoutListingSnapshot) CatalogFixture {
	scope := CatalogScope{TenantID: row.TenantID, StoreID: row.StoreID, OutletID: row.OutletID}
	imageUploadID := ""
	if row.ImageUploadID.Valid {
		imageUploadID = strings.TrimSpace(row.ImageUploadID.String)
	}
	mrp := paiseFromNullInt32(row.MRPpaise)
	selling := paiseFromNullInt32(row.SellingPricePaise)
	stockState := StockStateUnknown
	if row.StockState.Valid && strings.TrimSpace(row.StockState.String) != "" {
		stockState = StockState(strings.TrimSpace(row.StockState.String))
	}
	quantity := "0.000"
	if row.QuantityAvailable.Valid && strings.TrimSpace(row.QuantityAvailable.String) != "" {
		quantity = strings.TrimSpace(row.QuantityAvailable.String)
	}
	stockVersion := int64(0)
	if row.StockVersion.Valid {
		stockVersion = row.StockVersion.Int64
	}
	stockSourceImportRunID := ""
	if row.StockSourceImportRunID.Valid {
		stockSourceImportRunID = strings.TrimSpace(row.StockSourceImportRunID.String)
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
			MRPpaise:          mrp,
			SellingPricePaise: selling,
			IsOrderable:       row.IsOrderable,
			PrimaryImageState: PrimaryImageState(row.PrimaryImageState),
			Status:            ListingStatus(row.ListingStatus),
			SourceImportRunID: strings.TrimSpace(row.ListingSourceImportRunID),
			Version:           row.ListingVersion,
		},
		Stock: CatalogStockSnapshot{
			Scope:             scope,
			ListingID:         row.ListingID,
			QuantityAvailable: quantity,
			StockState:        stockState,
			SourceImportRunID: stockSourceImportRunID,
			Version:           stockVersion,
		},
	}
}

func snapshotFromRow(row coredb.CheckoutListingSnapshot) CatalogSnapshot {
	snapshot := CatalogSnapshot{
		ListingID: row.ListingID,
		Product: SnapshotProductResponse{
			ProductID:     row.ProductID,
			DisplayName:   row.ProductDisplayName,
			Brand:         nullableString(row.Brand),
			PackSize:      row.PackSize,
			UnitOfMeasure: row.UnitOfMeasure,
			Barcode:       nullableString(row.Barcode),
			LocalSKU:      nullableString(row.LocalSKU),
			ImageUploadID: nullableString(row.ImageUploadID),
		},
		Category: CatalogListingCategoryResponse{
			CategoryID:  row.CategoryID,
			DisplayName: row.CategoryDisplayName,
		},
		Price: CatalogListingPriceResponse{
			MRPPaise:          nullableInt32(row.MRPpaise),
			SellingPricePaise: nullableInt32(row.SellingPricePaise),
		},
		Stock:          stockResponse(row),
		IsOrderable:    row.IsOrderable,
		ListingVersion: row.ListingVersion,
		SourceRefs:     sourceRefs(row),
	}
	snapshot.SnapshotHash = computeSnapshotHash(snapshot)
	return snapshot
}

func computeSnapshotHash(snapshot CatalogSnapshot) string {
	hashInput := snapshot
	hashInput.SnapshotHash = ""
	data, _ := json.Marshal(hashInput)
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func paiseFromNullInt32(value sql.NullInt32) *Paise {
	if !value.Valid {
		return nil
	}
	paise := Paise(value.Int32)
	return &paise
}

func snapshotRowInScope(row coredb.CheckoutListingSnapshot, scope SnapshotScope, listingID string) bool {
	return row.TenantID == scope.TenantID &&
		row.StoreID == scope.StoreID &&
		row.OutletID == scope.OutletID &&
		row.ListingID == listingID
}

func problemForSnapshotMissReason(reason SnapshotMissReason) string {
	switch reason {
	case SnapshotMissWrongStoreOrOutlet:
		return string(ProblemWrongStoreOrOutlet)
	case SnapshotMissNotPublished:
		return string(ProblemListingNotPublished)
	case SnapshotMissStaleVersion:
		return string(ProblemStaleVersion)
	default:
		return string(ProblemListingNotFound)
	}
}

func snapshotProblemReason(code string) string {
	switch code {
	case string(ProblemListingNotFound):
		return "listing_not_found"
	case string(ProblemListingNotPublished):
		return "listing_not_published"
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
	case string(ProblemFeatureDisabled):
		return "feature_disabled"
	case "request.invalid_json":
		return "invalid_json"
	case "request.body_too_large":
		return "body_too_large"
	case "request.validation_failed":
		return "validation_failed"
	default:
		return "internal"
	}
}

func snapshotReasonCode(value string) string {
	switch strings.TrimSpace(value) {
	case "emergency_pause_new_orders":
		return "emergency_pause_new_orders"
	case "guard_disabled", "guard_snapshot_unavailable", "security_boundary_invariant_failed", "checkout_revalidation_required", "ordering_disabled", "snapshot_unavailable", "security_boundary_weakened", "checkout_revalidation_disabled":
		return strings.TrimSpace(value)
	default:
		return "feature_disabled"
	}
}

func recordCatalogSnapshotMetric(outcome string, reason string) {
	outcome = strings.TrimSpace(outcome)
	reason = strings.TrimSpace(reason)
	if outcome == "" {
		outcome = "error"
	}
	if reason == "" {
		reason = "none"
	}
	_ = observability.RecordStorefrontMetric("storefront_api_catalog_snapshot_total", map[string]string{
		"outcome":     outcome,
		"reason_code": reason,
	})
	if outcome == "rejected" || outcome == "blocked" {
		_ = observability.RecordStorefrontMetric("catalog_checkout_snapshot_rejections_total", map[string]string{
			"reason_code": catalogOperationalMetricReason(reason),
		})
	}
}

func snapshotListingSafeRef(listingID string) string {
	firstSegment, _, _ := strings.Cut(strings.TrimSpace(listingID), "-")
	if firstSegment == "" {
		firstSegment = "unknown"
	}
	return "listing:listing_" + firstSegment
}

type snapshotPostgresDataSource struct {
	beginner any
	runtime  SnapshotPostgresRuntime
}

func (s snapshotPostgresDataSource) WithTenant(ctx context.Context, tenant coredb.TenantContext, fn func(context.Context, SnapshotQueries) error) error {
	return coredb.WithTenant(ctx, s.beginner, tenant, func(ctx context.Context, tx coredb.Tx) error {
		return fn(ctx, postgresSnapshotQueries{V2024Queries: coredb.NewV2024Queries(tx), tx: tx, runtime: s.runtime})
	})
}

type postgresSnapshotQueries struct {
	*coredb.V2024Queries
	tx      coredb.Tx
	runtime SnapshotPostgresRuntime
}

func (q postgresSnapshotQueries) ResolveProductImageReadiness(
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

func (q postgresSnapshotQueries) ClassifyCheckoutSnapshotMiss(ctx context.Context, arg coredb.ReadCheckoutListingSnapshotParams) (SnapshotMissReason, error) {
	state, err := q.ReadCatalogCheckoutClassificationState(ctx, coredb.CatalogListingLookupParams{
		TenantID: arg.TenantID, StoreID: arg.StoreID, OutletID: arg.OutletID, ListingID: arg.ListingID,
	})
	if err == nil {
		if state.ListingStatus != "published" || !state.IsOrderable || !state.ProductStatus.Valid || state.ProductStatus.String != "published" ||
			!state.CategoryStatus.Valid || state.CategoryStatus.String != "active" {
			return SnapshotMissNotPublished, nil
		}
		if arg.ExpectedListingVersion != 0 && state.ListingVersion != arg.ExpectedListingVersion {
			return SnapshotMissStaleVersion, nil
		}
		return SnapshotMissNotFound, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}

	count, err := q.CountTenantCatalogListingByID(ctx, coredb.CountTenantCatalogListingByIDParams{
		TenantID: arg.TenantID, ListingID: arg.ListingID,
	})
	if err != nil {
		return "", err
	}
	if count > 0 {
		return SnapshotMissWrongStoreOrOutlet, nil
	}
	return SnapshotMissNotFound, nil
}

type MemorySnapshotDataSource struct {
	mu             sync.Mutex
	rows           map[string]coredb.CheckoutListingSnapshot
	err            error
	readiness      ImageReadiness
	readinessErr   error
	readCount      int
	readinessCount int
}

func NewMemorySnapshotDataSource() *MemorySnapshotDataSource {
	return &MemorySnapshotDataSource{
		rows:      map[string]coredb.CheckoutListingSnapshot{},
		readiness: ImageReadiness{Ready: true, Reason: ImageReadinessReady},
	}
}

func (s *MemorySnapshotDataSource) WithTenant(ctx context.Context, _ coredb.TenantContext, fn func(context.Context, SnapshotQueries) error) error {
	if s == nil {
		return errors.New("catalog snapshot memory datasource is nil")
	}
	s.mu.Lock()
	err := s.err
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return fn(ctx, &memorySnapshotQueries{parent: s})
}

func (s *MemorySnapshotDataSource) SetSnapshot(row coredb.CheckoutListingSnapshot) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rows == nil {
		s.rows = map[string]coredb.CheckoutListingSnapshot{}
	}
	s.rows[row.ListingID] = row
}

func (s *MemorySnapshotDataSource) SetError(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.err = err
}

func (s *MemorySnapshotDataSource) ReadCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readCount
}

func (s *MemorySnapshotDataSource) SetImageReadiness(readiness ImageReadiness, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.readiness = readiness
	s.readinessErr = err
}

func (s *MemorySnapshotDataSource) ReadinessCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.readinessCount
}

type memorySnapshotQueries struct {
	parent *MemorySnapshotDataSource
}

func (q *memorySnapshotQueries) ReadCheckoutListingSnapshot(_ context.Context, arg coredb.ReadCheckoutListingSnapshotParams) (coredb.CheckoutListingSnapshot, error) {
	if q == nil || q.parent == nil {
		return coredb.CheckoutListingSnapshot{}, errors.New("catalog snapshot memory datasource is nil")
	}
	q.parent.mu.Lock()
	defer q.parent.mu.Unlock()
	q.parent.readCount++
	row, ok := q.parent.rows[arg.ListingID]
	if !ok || row.TenantID != arg.TenantID || row.StoreID != arg.StoreID || row.OutletID != arg.OutletID {
		return coredb.CheckoutListingSnapshot{}, pgx.ErrNoRows
	}
	return row, nil
}

func (q *memorySnapshotQueries) ClassifyCheckoutSnapshotMiss(_ context.Context, arg coredb.ReadCheckoutListingSnapshotParams) (SnapshotMissReason, error) {
	if q == nil || q.parent == nil {
		return "", errors.New("catalog snapshot memory datasource is nil")
	}
	q.parent.mu.Lock()
	defer q.parent.mu.Unlock()
	for _, row := range q.parent.rows {
		if row.TenantID == arg.TenantID && row.ListingID == arg.ListingID &&
			(row.StoreID != arg.StoreID || row.OutletID != arg.OutletID) {
			return SnapshotMissWrongStoreOrOutlet, nil
		}
	}
	return SnapshotMissNotFound, nil
}

func (q *memorySnapshotQueries) ResolveProductImageReadiness(
	_ context.Context,
	_ CatalogScope,
	_ string,
	_ ImageReadinessPurpose,
) (ImageReadiness, error) {
	if q == nil || q.parent == nil {
		return ImageReadiness{}, ErrImageReadinessUnavailable
	}
	q.parent.mu.Lock()
	defer q.parent.mu.Unlock()
	q.parent.readinessCount++
	return q.parent.readiness, q.parent.readinessErr
}
