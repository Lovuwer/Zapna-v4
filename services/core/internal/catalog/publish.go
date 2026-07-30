package catalog

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	publishApplyMaxRows      = 1000
	PublishApplyMaxBodyBytes = 2 * 1024 * 1024
	publishApplyOperationID  = "publishCatalog"
	publishApplyCapability   = "catalog.publish.apply"
	publishApplyAuditTarget  = "catalog_publish_ledger"
	publishApprovalTimeDrift = time.Millisecond
)

type PublishEntityKind string

const (
	PublishEntityCategory PublishEntityKind = "category"
	PublishEntityProduct  PublishEntityKind = "product"
	PublishEntityListing  PublishEntityKind = "listing"
	PublishEntityStock    PublishEntityKind = "stock"
)

var (
	publishSafeHashPattern                = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)
	publishSafeActorRefPattern            = regexp.MustCompile(`^[a-z_]+:[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`)
	errPublishApprovalRejected            = errors.New("catalog publish approval rejected")
	errPublishApprovalEvidenceUnavailable = errors.New("catalog publish approval evidence unavailable")
	errPublishImageNotReady               = errors.New("catalog publish image not ready")
	errPublishStaleVersion                = errors.New("catalog publish stale version")
	errPublishCompatibilityUnavailable    = errors.New("catalog publish compatibility facts unavailable")
)

type publishApplyCompatibilityContextKey struct{}

type publishApplyCompatibilityContext struct {
	rowsHash string
	command  PublishApplyCommand
}

func contextWithPublishApplyCompatibility(ctx context.Context, request PublishApplyRequest) context.Context {
	facts := make([]PublishApplyCompatibilityFacts, len(request.Rows))
	for index := range request.Rows {
		facts[index] = request.Rows[index].Compatibility
	}
	return context.WithValue(ctx, publishApplyCompatibilityContextKey{}, publishApplyCompatibilityContext{
		rowsHash: computePublishWireRowsHash(request.Rows),
		command:  PublishApplyCommand{Compatibility: facts},
	})
}

func resolvePublishApplyCompatibility(
	ctx context.Context,
	request PublishApplyRequest,
	resolver PublishApplyCommandResolver,
) (PublishApplyRequest, error) {
	var command PublishApplyCommand
	if resolver != nil {
		var err error
		command, err = resolver.ResolvePublishApplyCommand(ctx, request)
		if err != nil {
			return PublishApplyRequest{}, errPublishCompatibilityUnavailable
		}
	} else {
		resolved, ok := ctx.Value(publishApplyCompatibilityContextKey{}).(publishApplyCompatibilityContext)
		if !ok || resolved.rowsHash != computePublishWireRowsHash(request.Rows) {
			return PublishApplyRequest{}, errPublishCompatibilityUnavailable
		}
		command = resolved.command
	}
	if len(command.Compatibility) != len(request.Rows) {
		return PublishApplyRequest{}, errPublishCompatibilityUnavailable
	}
	for index, facts := range command.Compatibility {
		if !facts.CatalogKind.Valid() || !facts.PrimaryImageState.Valid() {
			return PublishApplyRequest{}, errPublishCompatibilityUnavailable
		}
		request.Rows[index].Compatibility = facts
	}
	return request, nil
}

type PublishApplyScopeResolver func(*http.Request) (PublishApplyScope, error)

type PublishApplyHTTPConfig struct {
	DataSource       PublishApplyDataSource
	CommandResolver  PublishApplyCommandResolver
	GuardSnapshot    CatalogGuardSnapshot
	ScopeResolver    PublishApplyScopeResolver
	ApprovalVerifier PublishApprovalVerifier
	AuditWriter      audit.Writer
	Now              func() time.Time
	NewLedgerID      func() string
}

func NewPublishApplyHTTPHandler(config PublishApplyHTTPConfig) http.Handler {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	if config.ScopeResolver == nil {
		config.ScopeResolver = DefaultPublishApplyScopeResolver
	}
	if config.NewLedgerID == nil {
		config.NewLedgerID = newPublishLedgerID
	}
	return publishApplyHTTPHandler{config: config}
}

type publishApplyHTTPHandler struct {
	config PublishApplyHTTPConfig
}

type PublishApprovalVerifier interface {
	VerifyApprovedPublish(context.Context, PublishApprovalVerification) error
}

type PublishApprovalVerification struct {
	Scope   PublishApplyScope
	Request PublishApplyRequest
}

type PublishApprovalEvidenceStore interface {
	ReadApprovedPublish(context.Context, PublishApprovalLookup) (PublishApprovedApplyRecord, error)
}

type PublishApprovalLookup struct {
	TenantID            string
	StoreID             string
	OutletID            string
	SourceImportRunID   string
	ApprovedEvidenceRef string
	RequestID           string
	ActorID             string
}

type PublishApprovedApplyRecord struct {
	TenantID             string
	StoreID              string
	OutletID             string
	SourceImportRunID    string
	ApprovedEvidenceRef  string
	ApprovedEvidenceHash string
	ApprovedRowsHash     string
	ApprovedByActorID    string
	ApprovedAt           time.Time
	ApprovedRowCount     int
	State                string
}

const PublishApprovalStateApproved = "approved"

type StoredPublishApprovalVerifier struct {
	store PublishApprovalEvidenceStore
}

func NewStoredPublishApprovalVerifier(store PublishApprovalEvidenceStore) StoredPublishApprovalVerifier {
	return StoredPublishApprovalVerifier{store: store}
}

func (v StoredPublishApprovalVerifier) VerifyApprovedPublish(ctx context.Context, verification PublishApprovalVerification) error {
	if v.store == nil {
		return fmt.Errorf("%w: verifier unavailable", errPublishApprovalEvidenceUnavailable)
	}
	scope := verification.Scope
	request := verification.Request
	record, err := v.store.ReadApprovedPublish(ctx, PublishApprovalLookup{
		TenantID:            scope.TenantID,
		StoreID:             request.StoreID,
		OutletID:            request.OutletID,
		SourceImportRunID:   request.SourceImportRunID,
		ApprovedEvidenceRef: request.ApprovedEvidenceRef,
		RequestID:           scope.RequestID,
		ActorID:             scope.ActorID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: record unavailable", errPublishApprovalRejected)
		}
		return fmt.Errorf("%w: %v", errPublishApprovalEvidenceUnavailable, err)
	}
	if strings.TrimSpace(record.State) != PublishApprovalStateApproved ||
		strings.TrimSpace(record.TenantID) != scope.TenantID ||
		strings.TrimSpace(record.StoreID) != request.StoreID ||
		strings.TrimSpace(record.OutletID) != request.OutletID ||
		strings.TrimSpace(record.SourceImportRunID) != request.SourceImportRunID ||
		strings.TrimSpace(record.ApprovedEvidenceRef) != request.ApprovedEvidenceRef ||
		strings.TrimSpace(record.ApprovedEvidenceHash) != request.ApprovedEvidenceHash ||
		strings.TrimSpace(record.ApprovedRowsHash) != ComputePublishApprovedRowsHash(request.Rows) ||
		strings.TrimSpace(record.ApprovedByActorID) != request.ApprovedByActorID ||
		!safePublishApprovalActorRef(record.ApprovedByActorID) ||
		publishActorRefsMatch(record.ApprovedByActorID, scope.ActorID) ||
		!publishApprovalTimesMatch(record.ApprovedAt, request.ApprovedAt) ||
		record.ApprovedRowCount != len(request.Rows) {
		return fmt.Errorf("%w: record mismatch", errPublishApprovalRejected)
	}
	return nil
}

func (h publishApplyHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != "/v1/internal/catalog/publish" {
		writeCatalogProblem(w, r, "object.not_found", nil, nil)
		return
	}
	h.servePublish(w, r)
}

func (h publishApplyHTTPHandler) servePublish(w http.ResponseWriter, r *http.Request) {
	decision := EvaluateGuard(GuardedActionPublishApply, h.config.GuardSnapshot)
	if !decision.Allowed {
		writeCatalogProblem(w, r, string(decision.ProblemCode), nil, map[string]any{
			"guard":       string(decision.GuardName),
			"reason_code": decision.ReasonCode,
		})
		return
	}
	if h.config.DataSource == nil {
		writeCatalogProblem(w, r, "system.dependency_unready", nil, map[string]any{"reason_code": "catalog_publish_store_missing"})
		return
	}
	scope, err := h.config.ScopeResolver(r)
	if err != nil {
		writeCatalogProblem(w, r, problemCodeFromError(err), nil, nil)
		return
	}
	scope, code := validatePublishApplyScope(scope)
	if code != "" {
		writeCatalogProblem(w, r, code, nil, nil)
		return
	}
	request, ok := h.decodeRequest(w, r)
	if !ok {
		return
	}
	request = normalizePublishApplyRequest(request, r)
	if result := validatePublishApplyRequest(request, scope, h.config.Now()); !result.OK() {
		h.writeRejectedAudit(w, r, scope, request, publishApplyValidationIssue(firstValidationIssue(result)), "validation_failed")
		return
	}
	request, err = resolvePublishApplyCompatibility(r.Context(), request, h.config.CommandResolver)
	if err != nil {
		writeCatalogProblem(w, r, "system.dependency_unready", nil, map[string]any{"reason_code": "catalog_publish_compatibility_unavailable"})
		return
	}

	fixtures, params, result := h.prepareApplyRows(request, scope)
	if !result.OK() {
		h.writeRejectedAudit(w, r, scope, request, publishApplyValidationIssue(firstValidationIssue(result)), "validation_failed")
		return
	}
	if err := h.verifyApprovedPublish(r.Context(), scope, request); err != nil {
		if errors.Is(err, errPublishApprovalEvidenceUnavailable) {
			writeCatalogProblem(w, r, "system.dependency_unready", nil, map[string]any{"reason_code": "catalog_publish_approval_evidence_unavailable"})
			return
		}
		h.writeRejectedAudit(w, r, scope, request, ValidationIssue{
			ProblemCode: ProblemPublishNotApproved,
			Field:       "approved_evidence_hash",
			ReasonCode:  "approval_verification_failed",
		}, "approval_verification_failed")
		return
	}

	ledgerID := strings.TrimSpace(h.config.NewLedgerID())
	if !api.IsUUID(ledgerID) {
		writeCatalogProblem(w, r, "system.internal", nil, map[string]any{"reason_code": "publish_ledger_id_invalid"})
		return
	}
	warnings := publishApplyWarnings(params.products)
	classification := PublishClassificationApplied
	rowCounts := PublishApplyRowCounts{
		Category: publishRowCount(len(params.categories)),
		Product:  publishRowCount(len(params.products)),
		Listing:  publishRowCount(len(params.listings)),
		Stock:    publishRowCount(len(params.stocks)),
	}

	appliedAt := h.config.Now().UTC()
	var beforeHash string
	var afterHash string
	var responseBody []byte
	mutationCounts := PublishMutationCounts{}
	err = h.config.DataSource.WithTenant(r.Context(), publishTenantContext(scope), func(ctx context.Context, queries PublishApplyQueries) error {
		catalogScope := CatalogScope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID}
		var err error
		if err := queries.LockCatalogPublishScope(ctx, catalogScope); err != nil {
			return err
		}
		if err := h.verifyApprovedPublishForApply(ctx, queries, scope, request); err != nil {
			return err
		}
		productIDs := publishProductIDs(params.products)
		lockedProducts, err := queries.LockCatalogProducts(ctx, coredb.LockCatalogProductsParams{
			TenantID:   catalogScope.TenantID,
			StoreID:    catalogScope.StoreID,
			OutletID:   catalogScope.OutletID,
			ProductIDs: productIDs,
		})
		if err != nil {
			return err
		}
		productsBefore := make(map[string]coredb.CatalogProduct, len(lockedProducts))
		for _, product := range lockedProducts {
			productsBefore[product.ProductID] = product
		}
		siblings, err := queries.ListCatalogProductSiblingListingIDs(ctx, coredb.ListCatalogProductSiblingListingIDsParams{
			TenantID:   catalogScope.TenantID,
			StoreID:    catalogScope.StoreID,
			OutletID:   catalogScope.OutletID,
			ProductIDs: productIDs,
		})
		if err != nil {
			return err
		}
		inputListingIDs := make(map[string]struct{}, len(params.listings))
		allListingIDs := make([]string, 0, len(params.listings)+len(siblings))
		for _, listing := range params.listings {
			inputListingIDs[listing.ListingID] = struct{}{}
			allListingIDs = append(allListingIDs, listing.ListingID)
		}
		for _, sibling := range siblings {
			allListingIDs = append(allListingIDs, sibling.ListingID)
		}
		allListingIDs = sortedUniqueStrings(allListingIDs)
		lockedListings, err := queries.LockCatalogListings(ctx, coredb.LockCatalogListingsParams{
			TenantID:   catalogScope.TenantID,
			StoreID:    catalogScope.StoreID,
			OutletID:   catalogScope.OutletID,
			ListingIDs: allListingIDs,
		})
		if err != nil {
			return err
		}
		listingsBefore := make(map[string]coredb.CatalogListing, len(lockedListings))
		for _, listing := range lockedListings {
			listingsBefore[listing.ListingID] = listing
		}
		beforeHash, err = queries.ReadCatalogPublishStateHash(ctx, catalogScope)
		if err != nil {
			return err
		}
		for index, fixture := range fixtures {
			if fixture.Listing.PrimaryImageState != PrimaryImageStateReady {
				continue
			}
			readiness, err := queries.ResolveProductImageReadiness(
				ctx,
				catalogScope,
				fixture.Product.ImageUploadID,
				ImageReadinessPurposeCatalogPublish,
			)
			if err != nil {
				return err
			}
			if result := ValidatePublishCompatibility(CatalogPublicationEligibilityInput{
				Fixture:        fixture,
				ImageReadiness: readiness,
			}); !result.OK() {
				return fmt.Errorf("%w: row %d", errPublishImageNotReady, index)
			}
		}
		for _, category := range params.categories {
			exists, err := queries.CatalogPublishEntityExists(ctx, catalogScope, PublishEntityCategory, category.CategoryID)
			if err != nil {
				return err
			}
			mutationCounts.add(PublishEntityCategory, exists)
			if _, err := queries.UpsertCatalogCategory(ctx, category); err != nil {
				return err
			}
		}
		productCompatibilityChanged := make(map[string]bool, len(params.products))
		for _, product := range params.products {
			prior, exists := productsBefore[product.ProductID]
			mutationCounts.add(PublishEntityProduct, exists)
			productCompatibilityChanged[product.ProductID] = exists && publishProductCompatibilityChanged(prior, product)
			if _, err := queries.UpsertCatalogProduct(ctx, product); err != nil {
				return err
			}
		}
		for _, listing := range params.listings {
			_, exists := listingsBefore[listing.ListingID]
			mutationCounts.add(PublishEntityListing, exists)
			listing.ForceVisibleVersionBump = productCompatibilityChanged[listing.ProductID]
			if _, err := queries.UpsertCatalogListing(ctx, listing); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return errPublishStaleVersion
				}
				return err
			}
		}
		siblingsByProduct := publishNonInputSiblingsByProduct(siblings, inputListingIDs)
		for _, productID := range productIDs {
			if !productCompatibilityChanged[productID] {
				continue
			}
			siblingIDs := siblingsByProduct[productID]
			if len(siblingIDs) == 0 {
				continue
			}
			expectedVersions := make([]int64, len(siblingIDs))
			for index, listingID := range siblingIDs {
				prior, ok := listingsBefore[listingID]
				if !ok {
					return errPublishStaleVersion
				}
				expectedVersions[index] = prior.Version
			}
			updated, err := queries.UpdateCatalogSiblingListingsForProductCompatibility(ctx, coredb.UpdateCatalogSiblingListingsForProductCompatibilityParams{
				ListingIDs:       siblingIDs,
				ExpectedVersions: expectedVersions,
				TenantID:         catalogScope.TenantID,
				StoreID:          catalogScope.StoreID,
				OutletID:         catalogScope.OutletID,
				ProductID:        productID,
			})
			if err != nil {
				return err
			}
			if len(updated) != len(siblingIDs) {
				return errPublishStaleVersion
			}
			mutationCounts.listingFanoutUpdated += int32(len(updated))
		}
		for _, stock := range params.stocks {
			exists, err := queries.CatalogPublishEntityExists(ctx, catalogScope, PublishEntityStock, stock.ListingID)
			if err != nil {
				return err
			}
			mutationCounts.add(PublishEntityStock, exists)
			if _, err := queries.UpsertStockSnapshot(ctx, stock); err != nil {
				return err
			}
		}
		afterHash, err = queries.ReadCatalogPublishStateHash(ctx, catalogScope)
		if err != nil {
			return err
		}
		_, err = queries.InsertCatalogPublishLedger(ctx, publishLedgerParams(scope, request, ledgerID, classification, rowCounts, mutationCounts, beforeHash, afterHash))
		if err != nil {
			return err
		}
		if err := queries.AppendAudit(ctx, h.acceptedAuditEntry(scope, request, ledgerID, classification, rowCounts, mutationCounts, beforeHash, afterHash)); err != nil {
			return err
		}
		envelope := PublishApplyEnvelope{
			Data: PublishApplyResponse{
				PublishLedgerID:   ledgerID,
				SourceImportRunID: request.SourceImportRunID,
				Classification:    classification,
				BeforeHash:        beforeHash,
				AfterHash:         afterHash,
				RowCounts:         rowCounts,
				MutationCounts:    mutationCounts,
				Warnings:          warnings,
				AppliedAt:         appliedAt.Format(time.RFC3339),
			},
			Meta: catalogResponseMeta(w, r, appliedAt),
		}
		responseBody, err = json.Marshal(envelope)
		if err != nil {
			return err
		}
		responseBody = append(responseBody, '\n')
		completion, ok := idempotency.StoredResponseCompletionFromContext(ctx, http.StatusAccepted, responseBody)
		if !ok {
			return idempotency.ErrStoredResponseCompletionMismatch
		}
		if err := queries.CompleteStoredResponse(ctx, completion); err != nil {
			return err
		}
		return idempotency.PrepareStoredResponseCompletion(ctx, completion)
	})
	if errors.Is(err, errPublishApprovalRejected) {
		h.writeRejectedAudit(w, r, scope, request, ValidationIssue{
			ProblemCode: ProblemPublishNotApproved,
			Field:       "approved_evidence_hash",
			ReasonCode:  "approval_verification_failed",
		}, "approval_verification_failed")
		return
	}
	if errors.Is(err, errPublishApprovalEvidenceUnavailable) {
		writeCatalogProblem(w, r, "system.dependency_unready", nil, map[string]any{"reason_code": "catalog_publish_approval_evidence_unavailable"})
		return
	}
	if errors.Is(err, errPublishImageNotReady) {
		writeCatalogProblem(w, r, string(ProblemListingNotPublished), nil, nil)
		return
	}
	if errors.Is(err, errPublishStaleVersion) {
		writeCatalogProblem(w, r, string(ProblemStaleVersion), nil, nil)
		return
	}
	if err != nil {
		writeCatalogDBProblem(w, r, err)
		return
	}

	if err := idempotency.CommitStoredResponseCompletion(r.Context()); err != nil {
		writeCatalogProblem(w, r, "system.internal", nil, nil)
		return
	}
	writeCatalogJSONBytes(w, r, http.StatusAccepted, responseBody)
}

func writeCatalogJSONBytes(w http.ResponseWriter, r *http.Request, status int, body []byte) {
	requestID := catalogRequestID(w, r)
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
		RequestID:     requestID,
		APIVersion:    apiversioning.DefaultAPIVersion,
		SchemaVersion: apiversioning.DefaultSchemaVersion,
	})
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func (h publishApplyHTTPHandler) decodeRequest(w http.ResponseWriter, r *http.Request) (PublishApplyRequest, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, PublishApplyMaxBodyBytes+1))
	if err != nil {
		writeCatalogProblem(w, r, "request.invalid_json", nil, nil)
		return PublishApplyRequest{}, false
	}
	if int64(len(body)) > PublishApplyMaxBodyBytes {
		writeCatalogProblem(w, r, "request.body_too_large", nil, nil)
		return PublishApplyRequest{}, false
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	var request PublishApplyRequest
	if err := decoder.Decode(&request); err != nil {
		writeCatalogProblem(w, r, "request.invalid_json", nil, nil)
		return PublishApplyRequest{}, false
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		writeCatalogProblem(w, r, "request.invalid_json", nil, nil)
		return PublishApplyRequest{}, false
	}
	return request, true
}

func DefaultPublishApplyScopeResolver(r *http.Request) (PublishApplyScope, error) {
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	return PublishApplyScope{
		TenantID:  strings.TrimSpace(r.Header.Get("X-Zapna-Tenant-ID")),
		StoreID:   strings.TrimSpace(r.Header.Get(StoreIDHeader)),
		OutletID:  strings.TrimSpace(r.Header.Get(OutletIDHeader)),
		RequestID: requestID,
		ActorID:   strings.TrimSpace(r.Header.Get(ActorIDHeader)),
	}, nil
}

func validatePublishApplyScope(scope PublishApplyScope) (PublishApplyScope, string) {
	scope.TenantID = strings.TrimSpace(scope.TenantID)
	scope.StoreID = strings.TrimSpace(scope.StoreID)
	scope.OutletID = strings.TrimSpace(scope.OutletID)
	scope.RequestID = strings.TrimSpace(scope.RequestID)
	scope.ActorID = strings.TrimSpace(scope.ActorID)
	if scope.TenantID == "" || scope.StoreID == "" || scope.OutletID == "" || scope.RequestID == "" || scope.ActorID == "" {
		return PublishApplyScope{}, "tenant.required"
	}
	if !api.IsUUID(scope.TenantID) || !api.IsUUID(scope.StoreID) || !api.IsUUID(scope.OutletID) {
		return PublishApplyScope{}, "request.validation_failed"
	}
	if !safePublishActorRef(scope.ActorID) {
		return PublishApplyScope{}, "request.validation_failed"
	}
	if scope.TenantID == coredb.PlatformTenantID {
		return PublishApplyScope{}, "tenant.context_ambiguous"
	}
	for _, candidate := range scope.CandidateTenantIDs {
		candidate = strings.TrimSpace(candidate)
		if candidate != "" && (!api.IsUUID(candidate) || candidate != scope.TenantID) {
			return PublishApplyScope{}, "tenant.context_ambiguous"
		}
	}
	return scope, ""
}

func publishTenantContext(scope PublishApplyScope) coredb.TenantContext {
	return coredb.TenantContext{
		TenantID:           scope.TenantID,
		CandidateTenantIDs: append([]string(nil), scope.CandidateTenantIDs...),
		RequestID:          scope.RequestID,
		ActorID:            scope.ActorID,
	}
}

func normalizePublishApplyRequest(request PublishApplyRequest, r *http.Request) PublishApplyRequest {
	request.StoreID = strings.TrimSpace(request.StoreID)
	request.OutletID = strings.TrimSpace(request.OutletID)
	request.SourceImportRunID = strings.TrimSpace(request.SourceImportRunID)
	request.ApprovedEvidenceRef = strings.TrimSpace(request.ApprovedEvidenceRef)
	request.ApprovedEvidenceHash = strings.TrimSpace(request.ApprovedEvidenceHash)
	request.ApprovedByActorID = strings.TrimSpace(request.ApprovedByActorID)
	request.IdempotencyKeyHash = strings.TrimSpace(request.IdempotencyKeyHash)
	headerHash := audit.SafeIdempotencyReference(strings.TrimSpace(r.Header.Get(idempotency.Header)))
	if headerHash != "" {
		if request.IdempotencyKeyHash != "" && request.IdempotencyKeyHash != headerHash {
			request.idempotencyHashMismatch = true
		}
		request.IdempotencyKeyHash = headerHash
	}
	for i := range request.Rows {
		normalizePublishApplyRow(&request.Rows[i])
	}
	return request
}

func normalizePublishApplyRow(row *PublishApplyRow) {
	row.Category.CategoryID = strings.TrimSpace(row.Category.CategoryID)
	row.Category.ParentCategoryID = strings.TrimSpace(row.Category.ParentCategoryID)
	row.Category.DisplayName = strings.TrimSpace(row.Category.DisplayName)
	row.Category.Status = strings.TrimSpace(row.Category.Status)
	row.Product.ProductID = strings.TrimSpace(row.Product.ProductID)
	row.Product.DisplayName = strings.TrimSpace(row.Product.DisplayName)
	row.Product.Brand = strings.TrimSpace(row.Product.Brand)
	row.Product.PackSize = strings.TrimSpace(row.Product.PackSize)
	row.Product.UnitOfMeasure = strings.TrimSpace(row.Product.UnitOfMeasure)
	row.Product.Barcode = strings.TrimSpace(row.Product.Barcode)
	row.Product.LocalSKU = strings.TrimSpace(row.Product.LocalSKU)
	row.Product.ImageUploadID = strings.TrimSpace(row.Product.ImageUploadID)
	row.Product.Status = strings.TrimSpace(row.Product.Status)
	row.Listing.ListingID = strings.TrimSpace(row.Listing.ListingID)
	row.Listing.ProductID = strings.TrimSpace(row.Listing.ProductID)
	row.Listing.CategoryID = strings.TrimSpace(row.Listing.CategoryID)
	row.Listing.Status = strings.TrimSpace(row.Listing.Status)
	row.Stock.StockSnapshotID = strings.TrimSpace(row.Stock.StockSnapshotID)
	row.Stock.ListingID = strings.TrimSpace(row.Stock.ListingID)
	row.Stock.QuantityAvailable = strings.TrimSpace(row.Stock.QuantityAvailable)
	row.Stock.StockState = strings.TrimSpace(row.Stock.StockState)
}

func validatePublishApplyRequest(request PublishApplyRequest, scope PublishApplyScope, now time.Time) ValidationResult {
	if request.StoreID != scope.StoreID || request.OutletID != scope.OutletID {
		return problem(ProblemWrongStoreOrOutlet, "scope", "request_scope_mismatch")
	}
	if !api.IsUUID(request.SourceImportRunID) {
		return problem(ProblemPublishNotApproved, "source_import_run_id", "invalid_source_import_run_id")
	}
	sourceAuthority := ValidateSourceAuthority(SourceAuthorityInput{
		Kind:        SourceAuthorityApprovedV2025Apply,
		Intent:      SourceIntentPublishApply,
		Approved:    request.Approved,
		SafeRef:     sourceImportRunSafeRef(request.SourceImportRunID),
		ApproverRef: request.ApprovedEvidenceRef,
	})
	if !sourceAuthority.OK() {
		return sourceAuthority
	}
	if !publishSafeHashPattern.MatchString(request.ApprovedEvidenceHash) {
		return problem(ProblemPublishNotApproved, "approved_evidence_hash", "unsafe_approved_evidence_hash")
	}
	if request.idempotencyHashMismatch {
		return problem(ProblemPublishNotApproved, "idempotency_key_hash", "idempotency_hash_mismatch")
	}
	if !publishSafeHashPattern.MatchString(request.IdempotencyKeyHash) {
		return problem(ProblemPublishNotApproved, "idempotency_key_hash", "unsafe_idempotency_hash")
	}
	if !safePublishApprovalActorRef(request.ApprovedByActorID) {
		return problem(ProblemPublishNotApproved, "approved_by_actor_id", "unsafe_approved_actor_ref")
	}
	if request.ApprovedAt.IsZero() || request.ApprovedAt.After(now.Add(1*time.Minute)) {
		return problem(ProblemPublishNotApproved, "approved_at", "approval_timestamp_invalid")
	}
	if request.Rows == nil || len(request.Rows) == 0 || len(request.Rows) > publishApplyMaxRows {
		return problem(ProblemCode("request.validation_failed"), "rows", "approved_rows_required")
	}
	return okResult()
}

func (counts *PublishMutationCounts) add(kind PublishEntityKind, existed bool) {
	target := &counts.Created
	if existed {
		target = &counts.Updated
	}
	switch kind {
	case PublishEntityCategory:
		target.Category++
	case PublishEntityProduct:
		target.Product++
	case PublishEntityListing:
		target.Listing++
	case PublishEntityStock:
		target.Stock++
	}
}

type publishApplyParams struct {
	categories []coredb.UpsertCatalogCategoryParams
	products   []coredb.UpsertCatalogProductParams
	listings   []coredb.UpsertCatalogListingParams
	stocks     []coredb.UpsertStockSnapshotParams
}

func (h publishApplyHTTPHandler) prepareApplyRows(request PublishApplyRequest, scope PublishApplyScope) ([]CatalogFixture, publishApplyParams, ValidationResult) {
	fixtures := make([]CatalogFixture, 0, len(request.Rows))
	params := publishApplyParams{
		categories: make([]coredb.UpsertCatalogCategoryParams, 0, len(request.Rows)),
		products:   make([]coredb.UpsertCatalogProductParams, 0, len(request.Rows)),
		listings:   make([]coredb.UpsertCatalogListingParams, 0, len(request.Rows)),
		stocks:     make([]coredb.UpsertStockSnapshotParams, 0, len(request.Rows)),
	}
	catalogScope := CatalogScope{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID}
	for _, row := range request.Rows {
		if result := validatePublishRowShape(row); !result.OK() {
			return nil, publishApplyParams{}, result
		}
		mrp, ok := paisePointer(row.Listing.MRPPaise)
		if !ok {
			return nil, publishApplyParams{}, problem(ProblemPriceAboveMRP, "mrp_paise", "paise_out_of_storage_range")
		}
		selling, ok := paisePointer(row.Listing.SellingPricePaise)
		if !ok {
			return nil, publishApplyParams{}, problem(ProblemPriceAboveMRP, "selling_price_paise", "paise_out_of_storage_range")
		}
		fixture := CatalogFixture{
			Category: CatalogCategory{
				Scope:      catalogScope,
				CategoryID: row.Category.CategoryID,
				Status:     CategoryStatus(row.Category.Status),
			},
			Product: CatalogProduct{
				Scope:         catalogScope,
				ProductID:     row.Product.ProductID,
				ImageUploadID: row.Product.ImageUploadID,
				CatalogKind:   row.Compatibility.CatalogKind,
				Status:        ProductStatus(row.Product.Status),
			},
			Listing: CatalogListing{
				Scope:             catalogScope,
				ListingID:         row.Listing.ListingID,
				ProductID:         row.Listing.ProductID,
				CategoryID:        row.Listing.CategoryID,
				MRPpaise:          mrp,
				SellingPricePaise: selling,
				IsOrderable:       row.Listing.IsOrderable,
				PrimaryImageState: row.Compatibility.PrimaryImageState,
				Status:            ListingStatus(row.Listing.Status),
				SourceImportRunID: request.SourceImportRunID,
				Version:           row.Listing.Version,
			},
			Stock: CatalogStockSnapshot{
				Scope:             catalogScope,
				StockSnapshotID:   row.Stock.StockSnapshotID,
				ListingID:         row.Stock.ListingID,
				QuantityAvailable: row.Stock.QuantityAvailable,
				StockState:        StockState(row.Stock.StockState),
				SourceImportRunID: request.SourceImportRunID,
				Version:           row.Stock.Version,
			},
		}
		if result := ValidatePublishInput(fixture); !result.OK() {
			return nil, publishApplyParams{}, result
		}
		fixtures = append(fixtures, fixture)
		params.categories = append(params.categories, coredb.UpsertCatalogCategoryParams{
			TenantID:         scope.TenantID,
			StoreID:          scope.StoreID,
			OutletID:         scope.OutletID,
			CategoryID:       row.Category.CategoryID,
			ParentCategoryID: nullableUUID(row.Category.ParentCategoryID),
			DisplayName:      row.Category.DisplayName,
			SortOrder:        row.Category.SortOrder,
			Status:           row.Category.Status,
		})
		params.products = append(params.products, coredb.UpsertCatalogProductParams{
			TenantID:      scope.TenantID,
			StoreID:       scope.StoreID,
			OutletID:      scope.OutletID,
			ProductID:     row.Product.ProductID,
			DisplayName:   row.Product.DisplayName,
			Brand:         nullableStringParam(row.Product.Brand),
			PackSize:      row.Product.PackSize,
			UnitOfMeasure: row.Product.UnitOfMeasure,
			Barcode:       nullableStringParam(row.Product.Barcode),
			LocalSKU:      nullableStringParam(row.Product.LocalSKU),
			ImageUploadID: nullableUUID(row.Product.ImageUploadID),
			CatalogKind:   string(row.Compatibility.CatalogKind),
			Status:        row.Product.Status,
		})
		params.listings = append(params.listings, coredb.UpsertCatalogListingParams{
			TenantID:          scope.TenantID,
			StoreID:           scope.StoreID,
			OutletID:          scope.OutletID,
			ListingID:         row.Listing.ListingID,
			ProductID:         row.Listing.ProductID,
			CategoryID:        row.Listing.CategoryID,
			MRPpaise:          nullablePaiseInt32(mrp),
			SellingPricePaise: nullablePaiseInt32(selling),
			IsOrderable:       row.Listing.IsOrderable,
			PrimaryImageState: string(row.Compatibility.PrimaryImageState),
			Status:            row.Listing.Status,
			SourceImportRunID: request.SourceImportRunID,
			Version:           row.Listing.Version,
		})
		params.stocks = append(params.stocks, coredb.UpsertStockSnapshotParams{
			TenantID:          scope.TenantID,
			StoreID:           scope.StoreID,
			OutletID:          scope.OutletID,
			StockSnapshotID:   row.Stock.StockSnapshotID,
			ListingID:         row.Stock.ListingID,
			QuantityAvailable: row.Stock.QuantityAvailable,
			StockState:        row.Stock.StockState,
			SourceImportRunID: request.SourceImportRunID,
			FreshnessAt:       row.Stock.FreshnessAt.UTC(),
			Version:           row.Stock.Version,
		})
	}
	var conflict string
	if params.categories, conflict = normalizePublishEntities(params.categories, func(value coredb.UpsertCatalogCategoryParams) string {
		return value.CategoryID
	}); conflict != "" {
		return nil, publishApplyParams{}, duplicatePublishEntityProblem("category")
	}
	if params.products, conflict = normalizePublishEntities(params.products, func(value coredb.UpsertCatalogProductParams) string {
		return value.ProductID
	}); conflict != "" {
		return nil, publishApplyParams{}, duplicatePublishEntityProblem("product")
	}
	if params.listings, conflict = normalizePublishEntities(params.listings, func(value coredb.UpsertCatalogListingParams) string {
		return value.ListingID
	}); conflict != "" {
		return nil, publishApplyParams{}, duplicatePublishEntityProblem("listing")
	}
	if params.stocks, conflict = normalizePublishEntities(params.stocks, func(value coredb.UpsertStockSnapshotParams) string {
		return value.StockSnapshotID
	}); conflict != "" {
		return nil, publishApplyParams{}, duplicatePublishEntityProblem("stock")
	}
	if conflictingStockListing(params.stocks) {
		return nil, publishApplyParams{}, duplicatePublishEntityProblem("stock_listing")
	}
	if fixtures, conflict = normalizePublishEntities(fixtures, func(value CatalogFixture) string {
		return value.Listing.ListingID
	}); conflict != "" {
		return nil, publishApplyParams{}, duplicatePublishEntityProblem("row")
	}
	return fixtures, params, okResult()
}

func normalizePublishEntities[T any](values []T, entityID func(T) string) ([]T, string) {
	byID := make(map[string]T, len(values))
	for _, value := range values {
		id := entityID(value)
		if prior, exists := byID[id]; exists && !reflect.DeepEqual(prior, value) {
			return nil, id
		}
		byID[id] = value
	}
	normalized := make([]T, 0, len(byID))
	for _, value := range byID {
		normalized = append(normalized, value)
	}
	sort.Slice(normalized, func(left int, right int) bool {
		return entityID(normalized[left]) < entityID(normalized[right])
	})
	return normalized, ""
}

func conflictingStockListing(stocks []coredb.UpsertStockSnapshotParams) bool {
	byListing := make(map[string]string, len(stocks))
	for _, stock := range stocks {
		if prior, exists := byListing[stock.ListingID]; exists && prior != stock.StockSnapshotID {
			return true
		}
		byListing[stock.ListingID] = stock.StockSnapshotID
	}
	return false
}

func duplicatePublishEntityProblem(kind string) ValidationResult {
	return problem(ProblemCode("request.validation_failed"), "rows", "conflicting_duplicate_"+kind)
}

func validatePublishRowShape(row PublishApplyRow) ValidationResult {
	for _, field := range []struct {
		name  string
		value string
	}{
		{name: "category.category_id", value: row.Category.CategoryID},
		{name: "product.product_id", value: row.Product.ProductID},
		{name: "listing.listing_id", value: row.Listing.ListingID},
		{name: "listing.product_id", value: row.Listing.ProductID},
		{name: "listing.category_id", value: row.Listing.CategoryID},
		{name: "stock.stock_snapshot_id", value: row.Stock.StockSnapshotID},
		{name: "stock.listing_id", value: row.Stock.ListingID},
	} {
		if !api.IsUUID(field.value) {
			return problem(ProblemListingNotPublished, field.name, "invalid_uuid")
		}
	}
	for _, field := range []struct {
		name  string
		value string
	}{
		{name: "category.parent_category_id", value: row.Category.ParentCategoryID},
		{name: "product.image_upload_id", value: row.Product.ImageUploadID},
	} {
		if field.value != "" && !api.IsUUID(field.value) {
			return problem(ProblemListingNotPublished, field.name, "invalid_uuid")
		}
	}
	if strings.TrimSpace(row.Category.DisplayName) == "" ||
		strings.TrimSpace(row.Product.DisplayName) == "" ||
		strings.TrimSpace(row.Product.PackSize) == "" ||
		strings.TrimSpace(row.Product.UnitOfMeasure) == "" {
		return problem(ProblemListingNotPublished, "display", "required_catalog_display_fields_missing")
	}
	if row.Listing.Version <= 0 || row.Stock.Version <= 0 {
		return problem(ProblemStaleVersion, "version", "positive_version_required")
	}
	if row.Stock.FreshnessAt.IsZero() {
		return problem(ProblemStockUnavailable, "freshness_at", "freshness_required")
	}
	return okResult()
}

func (h publishApplyHTTPHandler) writeRejectedAudit(w http.ResponseWriter, r *http.Request, scope PublishApplyScope, request PublishApplyRequest, issue ValidationIssue, defaultReason string) {
	reason := strings.TrimSpace(issue.ReasonCode)
	if reason == "" {
		reason = defaultReason
	}
	entry := audit.Entry{
		TenantID:          scope.TenantID,
		RequestID:         catalogRequestID(w, r),
		ActorType:         "service",
		ActorID:           scope.ActorID,
		Capability:        publishApplyCapability,
		Action:            "catalog.publish.rejected",
		TargetType:        "source_import_run",
		TargetID:          safeAuditUUID(request.SourceImportRunID),
		Decision:          "deny",
		Reason:            reason,
		IdempotencyScope:  "catalog.publish.apply.v1",
		IdempotencyKey:    safeAuditHash(request.IdempotencyKeyHash),
		SafeNew:           publishRejectedAuditFacts(request, reason),
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         h.config.Now().UTC(),
		OperationID:       publishApplyOperationID,
		HighRiskAbortable: true,
	}
	if err := audit.RequiredWrite(r.Context(), h.config.AuditWriter, entry); err != nil {
		writeCatalogProblem(w, r, "audit.write_unavailable", nil, nil)
		return
	}
	writeCatalogProblem(w, r, string(issue.ProblemCode), []api.ProblemField{{Name: issue.Field, Reason: reason}}, nil)
}

func (h publishApplyHTTPHandler) acceptedAuditEntry(scope PublishApplyScope, request PublishApplyRequest, ledgerID string, classification string, rowCounts PublishApplyRowCounts, mutationCounts PublishMutationCounts, beforeHash string, afterHash string) audit.Entry {
	return audit.Entry{
		TenantID:          scope.TenantID,
		RequestID:         scope.RequestID,
		ActorType:         "service",
		ActorID:           scope.ActorID,
		Capability:        publishApplyCapability,
		Action:            "catalog.publish.accepted",
		TargetType:        publishApplyAuditTarget,
		TargetID:          ledgerID,
		Decision:          "allow",
		Reason:            classification,
		IdempotencyScope:  "catalog.publish.apply.v1",
		IdempotencyKey:    request.IdempotencyKeyHash,
		SafeNew:           publishAuditFacts(request, beforeHash, afterHash, classification, rowCounts, mutationCounts),
		RetentionClass:    audit.RetentionClassOperationalAudit,
		CreatedAt:         h.config.Now().UTC(),
		OperationID:       publishApplyOperationID,
		HighRiskAbortable: true,
	}
}

func publishLedgerParams(scope PublishApplyScope, request PublishApplyRequest, ledgerID string, classification string, rowCounts PublishApplyRowCounts, mutationCounts PublishMutationCounts, beforeHash string, afterHash string) coredb.InsertCatalogPublishLedgerParams {
	return coredb.InsertCatalogPublishLedgerParams{
		TenantID:                  scope.TenantID,
		StoreID:                   scope.StoreID,
		OutletID:                  scope.OutletID,
		PublishLedgerID:           ledgerID,
		SourceImportRunID:         request.SourceImportRunID,
		ActorID:                   scope.ActorID,
		ApprovedByActorID:         request.ApprovedByActorID,
		ApprovedAt:                request.ApprovedAt.UTC(),
		Classification:            classification,
		BeforeHash:                publishLedgerHashOrFallback(beforeHash, "before:"+ledgerID),
		AfterHash:                 publishLedgerHashOrFallback(afterHash, "after:"+ledgerID),
		CategoryRowCount:          rowCounts.Category,
		ProductRowCount:           rowCounts.Product,
		ListingRowCount:           rowCounts.Listing,
		StockRowCount:             rowCounts.Stock,
		CategoryCreatedCount:      mutationCounts.Created.Category,
		CategoryUpdatedCount:      mutationCounts.Updated.Category,
		ProductCreatedCount:       mutationCounts.Created.Product,
		ProductUpdatedCount:       mutationCounts.Updated.Product,
		ListingCreatedCount:       mutationCounts.Created.Listing,
		ListingUpdatedCount:       mutationCounts.Updated.Listing,
		ListingFanoutUpdatedCount: mutationCounts.ListingFanoutUpdatedCount(),
		StockCreatedCount:         mutationCounts.Created.Stock,
		StockUpdatedCount:         mutationCounts.Updated.Stock,
		ApprovedRowCount:          publishRowCount(len(request.Rows)),
		IdempotencyKeyHash:        request.IdempotencyKeyHash,
	}
}

func publishLedgerHashOrFallback(value string, material string) string {
	value = strings.TrimSpace(value)
	if publishSafeHashPattern.MatchString(value) {
		return value
	}
	return publishSafeHash("catalog_publish_ledger:" + material)
}

func publishAuditFacts(request PublishApplyRequest, beforeHash string, afterHash string, classification string, rowCounts PublishApplyRowCounts, mutationCounts PublishMutationCounts) map[string]any {
	return map[string]any{
		"source_import_run_id":         request.SourceImportRunID,
		"approved_evidence_ref":        request.ApprovedEvidenceRef,
		"approved_evidence_hash":       request.ApprovedEvidenceHash,
		"approved_by_actor_id":         request.ApprovedByActorID,
		"classification":               classification,
		"before_hash":                  beforeHash,
		"after_hash":                   afterHash,
		"approved_row_count":           len(request.Rows),
		"category_row_count":           rowCounts.Category,
		"product_row_count":            rowCounts.Product,
		"listing_row_count":            rowCounts.Listing,
		"stock_row_count":              rowCounts.Stock,
		"category_created_count":       mutationCounts.Created.Category,
		"category_updated_count":       mutationCounts.Updated.Category,
		"product_created_count":        mutationCounts.Created.Product,
		"product_updated_count":        mutationCounts.Updated.Product,
		"listing_created_count":        mutationCounts.Created.Listing,
		"listing_updated_count":        mutationCounts.Updated.Listing,
		"listing_fanout_updated_count": mutationCounts.ListingFanoutUpdatedCount(),
		"stock_created_count":          mutationCounts.Created.Stock,
		"stock_updated_count":          mutationCounts.Updated.Stock,
	}
}

func publishRejectedAuditFacts(request PublishApplyRequest, reason string) map[string]any {
	facts := map[string]any{
		"classification":     PublishClassificationRepairRequired,
		"approved_row_count": len(request.Rows),
		"reason_code":        reason,
	}
	if sourceImportRunID := safeAuditUUID(request.SourceImportRunID); sourceImportRunID != "" {
		facts["source_import_run_id"] = sourceImportRunID
	}
	if evidenceHash := safeAuditHash(request.ApprovedEvidenceHash); evidenceHash != "" {
		facts["approved_evidence_hash"] = evidenceHash
	}
	return facts
}

func safeAuditUUID(value string) string {
	value = strings.TrimSpace(value)
	if api.IsUUID(value) {
		return value
	}
	return ""
}

func safeAuditHash(value string) string {
	value = strings.TrimSpace(value)
	if publishSafeHashPattern.MatchString(value) {
		return value
	}
	return ""
}

func safePublishActorRef(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if api.IsUUID(value) || publishSafeHashPattern.MatchString(value) {
		return true
	}
	if !publishSafeActorRefPattern.MatchString(value) {
		return false
	}
	if strings.ContainsAny(value, "@/\\ \t\r\n") {
		return false
	}
	return true
}

func safePublishApprovalActorRef(value string) bool {
	value = strings.TrimSpace(value)
	if api.IsUUID(value) {
		return true
	}
	if !publishSafeActorRefPattern.MatchString(value) {
		return false
	}
	prefix, _, ok := strings.Cut(value, ":")
	if !ok {
		return false
	}
	switch prefix {
	case "owner", "manager", "operator", "tenant_member", "platform_member", "human":
		return true
	default:
		return false
	}
}

func publishActorRefsMatch(left string, right string) bool {
	return strings.EqualFold(strings.TrimSpace(left), strings.TrimSpace(right))
}

func (h publishApplyHTTPHandler) verifyApprovedPublish(ctx context.Context, scope PublishApplyScope, request PublishApplyRequest) error {
	if h.config.ApprovalVerifier == nil {
		return errors.New("catalog publish approval verifier unavailable")
	}
	return h.config.ApprovalVerifier.VerifyApprovedPublish(ctx, PublishApprovalVerification{
		Scope:   scope,
		Request: request,
	})
}

func (h publishApplyHTTPHandler) verifyApprovedPublishForApply(ctx context.Context, store PublishApprovalEvidenceStore, scope PublishApplyScope, request PublishApplyRequest) error {
	if store == nil {
		return fmt.Errorf("%w: catalog publish approval store unavailable", errPublishApprovalEvidenceUnavailable)
	}
	if err := NewStoredPublishApprovalVerifier(store).VerifyApprovedPublish(ctx, PublishApprovalVerification{
		Scope:   scope,
		Request: request,
	}); err != nil {
		if errors.Is(err, errPublishApprovalEvidenceUnavailable) {
			return err
		}
		return fmt.Errorf("%w: %v", errPublishApprovalRejected, err)
	}
	return nil
}

func firstValidationIssue(result ValidationResult) ValidationIssue {
	if len(result.Issues) == 0 {
		return ValidationIssue{ProblemCode: ProblemPublishNotApproved, ReasonCode: "validation_failed"}
	}
	return result.Issues[0]
}

func publishApplyValidationIssue(issue ValidationIssue) ValidationIssue {
	if issue.ProblemCode == ProblemListingNotPublished {
		issue.ProblemCode = ProblemCode("request.validation_failed")
	}
	return issue
}

func publishApprovalTimesMatch(stored time.Time, requested time.Time) bool {
	stored = stored.UTC()
	requested = requested.UTC()
	delta := stored.Sub(requested)
	if delta < 0 {
		delta = -delta
	}
	return delta <= publishApprovalTimeDrift
}

func paisePointer(value *int64) (*Paise, bool) {
	if value == nil {
		return nil, true
	}
	if *value < 0 || *value > math.MaxInt32 {
		return nil, false
	}
	paise := Paise(*value)
	return &paise, true
}

func nullablePaiseInt32(value *Paise) sql.NullInt32 {
	if value == nil {
		return sql.NullInt32{}
	}
	// Callers receive Paise only from paisePointer, which rejects values outside int32 storage range.
	return sql.NullInt32{Int32: int32(*value), Valid: true} // #nosec G115 -- Paise is range-checked before persistence.
}

func publishRowCount(value int) int32 {
	if value < 0 || value > publishApplyMaxRows {
		return 0
	}
	return int32(value) // #nosec G115 -- validated request rows and each derived entity slice are capped at 1,000.
}

func publishProductIDs(products []coredb.UpsertCatalogProductParams) []string {
	productIDs := make([]string, len(products))
	for index, product := range products {
		productIDs[index] = product.ProductID
	}
	return sortedUniqueStrings(productIDs)
}

func sortedUniqueStrings(values []string) []string {
	if len(values) == 0 {
		return []string{}
	}
	sorted := append([]string(nil), values...)
	sort.Strings(sorted)
	unique := sorted[:0]
	for _, value := range sorted {
		if len(unique) == 0 || unique[len(unique)-1] != value {
			unique = append(unique, value)
		}
	}
	return unique
}

func publishNonInputSiblingsByProduct(
	siblings []coredb.CatalogProductSiblingListingID,
	inputListingIDs map[string]struct{},
) map[string][]string {
	byProduct := make(map[string][]string)
	for _, sibling := range siblings {
		if _, isInput := inputListingIDs[sibling.ListingID]; isInput {
			continue
		}
		byProduct[sibling.ProductID] = append(byProduct[sibling.ProductID], sibling.ListingID)
	}
	for productID, listingIDs := range byProduct {
		byProduct[productID] = sortedUniqueStrings(listingIDs)
	}
	return byProduct
}

func publishProductCompatibilityChanged(
	prior coredb.CatalogProduct,
	next coredb.UpsertCatalogProductParams,
) bool {
	return prior.CatalogKind != next.CatalogKind ||
		prior.ImageUploadID.Valid != next.ImageUploadID.Valid ||
		prior.ImageUploadID.String != next.ImageUploadID.String
}

func nullableUUID(value string) sql.NullString {
	if strings.TrimSpace(value) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: strings.TrimSpace(value), Valid: true}
}

func nullableStringParam(value string) sql.NullString {
	if strings.TrimSpace(value) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: strings.TrimSpace(value), Valid: true}
}

type publishStateItem struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Payload string `json:"payload"`
}

func publishStateHash(items []publishStateItem) string {
	sort.Slice(items, func(i, j int) bool {
		if items[i].Kind != items[j].Kind {
			return items[i].Kind < items[j].Kind
		}
		if items[i].ID != items[j].ID {
			return items[i].ID < items[j].ID
		}
		return items[i].Payload < items[j].Payload
	})
	data, _ := json.Marshal(items)
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func ComputePublishApprovedRowsHash(rows []PublishApplyRow) string {
	type approvedProduct struct {
		Product     PublishProductInput
		CatalogKind CatalogKind
	}
	type approvedListing struct {
		Listing           PublishListingInput
		PrimaryImageState PrimaryImageState
	}
	categories := make([]PublishCategoryInput, 0, len(rows))
	products := make([]approvedProduct, 0, len(rows))
	listings := make([]approvedListing, 0, len(rows))
	stocks := make([]PublishStockInput, 0, len(rows))
	for _, row := range rows {
		categories = append(categories, row.Category)
		products = append(products, approvedProduct{Product: row.Product, CatalogKind: row.Compatibility.CatalogKind})
		listings = append(listings, approvedListing{Listing: row.Listing, PrimaryImageState: row.Compatibility.PrimaryImageState})
		stocks = append(stocks, row.Stock)
	}
	var conflict string
	categories, conflict = normalizePublishEntities(categories, func(value PublishCategoryInput) string { return value.CategoryID })
	if conflict != "" {
		return publishSafeHash("v2-024:conflicting-approved-category:" + conflict)
	}
	products, conflict = normalizePublishEntities(products, func(value approvedProduct) string { return value.Product.ProductID })
	if conflict != "" {
		return publishSafeHash("v2-024:conflicting-approved-product:" + conflict)
	}
	listings, conflict = normalizePublishEntities(listings, func(value approvedListing) string { return value.Listing.ListingID })
	if conflict != "" {
		return publishSafeHash("v2-024:conflicting-approved-listing:" + conflict)
	}
	stocks, conflict = normalizePublishEntities(stocks, func(value PublishStockInput) string { return value.StockSnapshotID })
	if conflict != "" {
		return publishSafeHash("v2-024:conflicting-approved-stock:" + conflict)
	}
	data, _ := json.Marshal(struct {
		Categories []PublishCategoryInput
		Products   []approvedProduct
		Listings   []approvedListing
		Stocks     []PublishStockInput
	}{
		Categories: categories,
		Products:   products,
		Listings:   listings,
		Stocks:     stocks,
	})
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func computePublishWireRowsHash(rows []PublishApplyRow) string {
	data, _ := json.Marshal(rows)
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func publishApplyAfterHash(request PublishApplyRequest, params publishApplyParams, rowCounts PublishApplyRowCounts) string {
	type hashInput struct {
		StoreID           string
		OutletID          string
		SourceImportRunID string
		ApprovedRef       string
		RowCounts         PublishApplyRowCounts
		Categories        []coredb.UpsertCatalogCategoryParams
		Products          []coredb.UpsertCatalogProductParams
		Listings          []coredb.UpsertCatalogListingParams
		Stocks            []coredb.UpsertStockSnapshotParams
	}
	data, _ := json.Marshal(hashInput{
		StoreID:           request.StoreID,
		OutletID:          request.OutletID,
		SourceImportRunID: request.SourceImportRunID,
		ApprovedRef:       request.ApprovedEvidenceRef,
		RowCounts:         rowCounts,
		Categories:        params.categories,
		Products:          params.products,
		Listings:          params.listings,
		Stocks:            params.stocks,
	})
	sum := sha256.Sum256(data)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func publishSafeHash(material string) string {
	sum := sha256.Sum256([]byte(material))
	return "sha256:" + hex.EncodeToString(sum[:])
}

func sourceImportRunSafeRef(sourceImportRunID string) string {
	firstSegment, _, _ := strings.Cut(strings.TrimSpace(sourceImportRunID), "-")
	if firstSegment == "" {
		firstSegment = "unknown"
	}
	return "import_run:run_" + firstSegment
}

func publishApplyWarnings(products []coredb.UpsertCatalogProductParams) []PublishApplyWarning {
	warnings := []PublishApplyWarning{}
	barcodeSeen := map[string]struct{}{}
	localSKUSeen := map[string]struct{}{}
	var duplicateBarcode int
	var duplicateLocalSKU int
	for _, product := range products {
		if product.Barcode.Valid {
			key := strings.ToLower(product.Barcode.String)
			if _, exists := barcodeSeen[key]; exists {
				duplicateBarcode++
			}
			barcodeSeen[key] = struct{}{}
		}
		if product.LocalSKU.Valid {
			key := strings.ToLower(product.LocalSKU.String)
			if _, exists := localSKUSeen[key]; exists {
				duplicateLocalSKU++
			}
			localSKUSeen[key] = struct{}{}
		}
	}
	if duplicateBarcode > 0 {
		warnings = append(warnings, PublishApplyWarning{Code: string(WarningDuplicateBarcode), Count: duplicateBarcode, Detail: "same_request_duplicate_barcode"})
	}
	if duplicateLocalSKU > 0 {
		warnings = append(warnings, PublishApplyWarning{Code: string(WarningDuplicateLocalSKU), Count: duplicateLocalSKU, Detail: "same_request_duplicate_local_sku"})
	}
	return warnings
}

func newPublishLedgerID() string {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return ""
	}
	bytes[6] = (bytes[6] & 0x0f) | 0x40
	bytes[8] = (bytes[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", bytes[0:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:16])
}

type MemoryPublishApplyDataSource struct {
	mu               sync.Mutex
	applyCount       int
	categories       []coredb.UpsertCatalogCategoryParams
	products         []coredb.UpsertCatalogProductParams
	listings         []coredb.UpsertCatalogListingParams
	stocks           []coredb.UpsertStockSnapshotParams
	ledgers          []coredb.CatalogPublishLedger
	audits           []audit.Entry
	approvals        map[string]PublishApprovedApplyRecord
	listingSeq       map[string]int64
	stockSeq         map[string]int64
	scopeLocks       []CatalogScope
	transactionTrace []string
	storedReplays    map[string]idempotency.Record
	err              error
}

func NewMemoryPublishApplyDataSource() *MemoryPublishApplyDataSource {
	return &MemoryPublishApplyDataSource{
		approvals:     map[string]PublishApprovedApplyRecord{},
		listingSeq:    map[string]int64{},
		stockSeq:      map[string]int64{},
		storedReplays: map[string]idempotency.Record{},
	}
}

func (s *MemoryPublishApplyDataSource) WithTenant(ctx context.Context, _ coredb.TenantContext, fn func(context.Context, PublishApplyQueries) error) error {
	if s == nil {
		return errors.New("catalog publish memory datasource is nil")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	tx := &memoryPublishApplyQueries{
		parent:                s,
		listingSeq:            cloneInt64Map(s.listingSeq),
		stockSeq:              cloneInt64Map(s.stockSeq),
		ledgerClassifications: map[string]string{},
		storedReplays:         map[string]idempotency.Record{},
	}
	if err := fn(ctx, tx); err != nil {
		return err
	}
	s.categories = append(s.categories, tx.categories...)
	s.products = append(s.products, tx.products...)
	s.listings = append(s.listings, tx.listings...)
	s.stocks = append(s.stocks, tx.stocks...)
	s.ledgers = append(s.ledgers, tx.ledgers...)
	for ledgerID, classification := range tx.ledgerClassifications {
		for index := range s.ledgers {
			if s.ledgers[index].PublishLedgerID == ledgerID {
				s.ledgers[index].Classification = classification
			}
		}
	}
	s.audits = append(s.audits, tx.audits...)
	s.listingSeq = tx.listingSeq
	s.stockSeq = tx.stockSeq
	s.transactionTrace = append(s.transactionTrace, tx.transactionTrace...)
	for key, replay := range tx.storedReplays {
		s.storedReplays[key] = replay
	}
	s.applyCount++
	return nil
}

func (s *MemoryPublishApplyDataSource) SetApprovedPublish(record PublishApprovedApplyRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.approvals == nil {
		s.approvals = map[string]PublishApprovedApplyRecord{}
	}
	s.approvals[publishApprovalRecordKey(record.TenantID, record.StoreID, record.OutletID, record.SourceImportRunID, record.ApprovedEvidenceRef)] = record
}

func (s *MemoryPublishApplyDataSource) ReadApprovedPublish(_ context.Context, lookup PublishApprovalLookup) (PublishApprovedApplyRecord, error) {
	if s == nil {
		return PublishApprovedApplyRecord{}, errors.New("catalog publish approval store is nil")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	record, ok := s.approvals[publishApprovalRecordKey(lookup.TenantID, lookup.StoreID, lookup.OutletID, lookup.SourceImportRunID, lookup.ApprovedEvidenceRef)]
	if !ok {
		return PublishApprovedApplyRecord{}, sql.ErrNoRows
	}
	return record, nil
}

func (s *MemoryPublishApplyDataSource) SetError(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.err = err
}

func (s *MemoryPublishApplyDataSource) ApplyCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.applyCount
}

func (s *MemoryPublishApplyDataSource) Ledgers() []coredb.CatalogPublishLedger {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]coredb.CatalogPublishLedger(nil), s.ledgers...)
}

func (s *MemoryPublishApplyDataSource) ScopeLocks() []CatalogScope {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]CatalogScope(nil), s.scopeLocks...)
}

func (s *MemoryPublishApplyDataSource) AuditEntries() []audit.Entry {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]audit.Entry(nil), s.audits...)
}

type memoryPublishApplyQueries struct {
	parent                *MemoryPublishApplyDataSource
	categories            []coredb.UpsertCatalogCategoryParams
	products              []coredb.UpsertCatalogProductParams
	listings              []coredb.UpsertCatalogListingParams
	stocks                []coredb.UpsertStockSnapshotParams
	ledgers               []coredb.CatalogPublishLedger
	audits                []audit.Entry
	listingSeq            map[string]int64
	stockSeq              map[string]int64
	scopeLocked           bool
	stateHashReads        int
	transactionTrace      []string
	ledgerClassifications map[string]string
	storedReplays         map[string]idempotency.Record
}

func (q *memoryPublishApplyQueries) LockCatalogPublishScope(_ context.Context, scope CatalogScope) error {
	if q == nil || q.parent == nil {
		return errors.New("catalog publish memory datasource is nil")
	}
	q.scopeLocked = true
	q.parent.scopeLocks = append(q.parent.scopeLocks, scope)
	q.transactionTrace = append(q.transactionTrace, "scope_lock")
	return nil
}

func (q *memoryPublishApplyQueries) LockCatalogProducts(
	_ context.Context,
	arg coredb.LockCatalogProductsParams,
) ([]coredb.CatalogProduct, error) {
	q.transactionTrace = append(q.transactionTrace, "product_locks:"+strings.Join(arg.ProductIDs, ","))
	products := latestPublishProducts(q.parent.products)
	result := make([]coredb.CatalogProduct, 0, len(arg.ProductIDs))
	for _, productID := range arg.ProductIDs {
		if product, ok := products[productID]; ok {
			result = append(result, publishProductRow(product))
		}
	}
	return result, nil
}

func (q *memoryPublishApplyQueries) ListCatalogProductSiblingListingIDs(
	_ context.Context,
	arg coredb.ListCatalogProductSiblingListingIDsParams,
) ([]coredb.CatalogProductSiblingListingID, error) {
	q.transactionTrace = append(q.transactionTrace, "sibling_discovery:"+strings.Join(arg.ProductIDs, ","))
	productIDs := make(map[string]struct{}, len(arg.ProductIDs))
	for _, productID := range arg.ProductIDs {
		productIDs[productID] = struct{}{}
	}
	listings := latestPublishListings(q.parent.listings)
	result := make([]coredb.CatalogProductSiblingListingID, 0)
	for _, listing := range listings {
		if _, ok := productIDs[listing.ProductID]; ok {
			result = append(result, coredb.CatalogProductSiblingListingID{
				ProductID: listing.ProductID,
				ListingID: listing.ListingID,
			})
		}
	}
	sort.Slice(result, func(left int, right int) bool {
		if result[left].ProductID == result[right].ProductID {
			return result[left].ListingID < result[right].ListingID
		}
		return result[left].ProductID < result[right].ProductID
	})
	return result, nil
}

func (q *memoryPublishApplyQueries) LockCatalogListings(
	_ context.Context,
	arg coredb.LockCatalogListingsParams,
) ([]coredb.CatalogListing, error) {
	q.transactionTrace = append(q.transactionTrace, "listing_locks:"+strings.Join(arg.ListingIDs, ","))
	listings := latestPublishListings(q.parent.listings)
	result := make([]coredb.CatalogListing, 0, len(arg.ListingIDs))
	for _, listingID := range arg.ListingIDs {
		if listing, ok := listings[listingID]; ok {
			result = append(result, publishListingRow(listing))
		}
	}
	return result, nil
}

func (q *memoryPublishApplyQueries) ReadApprovedPublish(_ context.Context, lookup PublishApprovalLookup) (PublishApprovedApplyRecord, error) {
	if q == nil || q.parent == nil {
		return PublishApprovedApplyRecord{}, errors.New("catalog publish approval store is nil")
	}
	record, ok := q.parent.approvals[publishApprovalRecordKey(lookup.TenantID, lookup.StoreID, lookup.OutletID, lookup.SourceImportRunID, lookup.ApprovedEvidenceRef)]
	if !ok {
		return PublishApprovedApplyRecord{}, sql.ErrNoRows
	}
	return record, nil
}

func (q *memoryPublishApplyQueries) ReadCatalogPublishStateHash(_ context.Context, _ CatalogScope) (string, error) {
	if q == nil || !q.scopeLocked {
		return "", errors.New("catalog publish scope lock required before state hash")
	}
	label := "before_hash"
	if q.stateHashReads > 0 {
		label = "after_hash"
	}
	q.stateHashReads++
	q.transactionTrace = append(q.transactionTrace, label)
	items := []publishStateItem{}
	if q.parent != nil {
		for _, category := range q.parent.categories {
			items = append(items, publishStateItem{Kind: "category", ID: category.CategoryID, Payload: publishStatePayload(category)})
		}
		for _, product := range q.parent.products {
			items = append(items, publishStateItem{Kind: "product", ID: product.ProductID, Payload: publishStatePayload(product)})
		}
		for _, listing := range q.parent.listings {
			items = append(items, publishStateItem{Kind: "listing", ID: listing.ListingID, Payload: publishStatePayload(listing)})
		}
		for _, stock := range q.parent.stocks {
			items = append(items, publishStateItem{Kind: "stock", ID: stock.ListingID, Payload: publishStatePayload(stock)})
		}
	}
	for _, category := range q.categories {
		items = append(items, publishStateItem{Kind: "category", ID: category.CategoryID, Payload: publishStatePayload(category)})
	}
	for _, product := range q.products {
		items = append(items, publishStateItem{Kind: "product", ID: product.ProductID, Payload: publishStatePayload(product)})
	}
	for _, listing := range q.listings {
		items = append(items, publishStateItem{Kind: "listing", ID: listing.ListingID, Payload: publishStatePayload(listing)})
	}
	for _, stock := range q.stocks {
		items = append(items, publishStateItem{Kind: "stock", ID: stock.ListingID, Payload: publishStatePayload(stock)})
	}
	return publishStateHash(items), nil
}

func (q *memoryPublishApplyQueries) CatalogPublishEntityExists(_ context.Context, _ CatalogScope, kind PublishEntityKind, id string) (bool, error) {
	if q == nil || !q.scopeLocked {
		return false, errors.New("catalog publish scope lock required before existence check")
	}
	switch kind {
	case PublishEntityCategory:
		for _, row := range q.parent.categories {
			if row.CategoryID == id {
				return true, nil
			}
		}
		for _, row := range q.categories {
			if row.CategoryID == id {
				return true, nil
			}
		}
	case PublishEntityProduct:
		for _, row := range q.parent.products {
			if row.ProductID == id {
				return true, nil
			}
		}
		for _, row := range q.products {
			if row.ProductID == id {
				return true, nil
			}
		}
	case PublishEntityListing:
		for _, row := range q.parent.listings {
			if row.ListingID == id {
				return true, nil
			}
		}
		for _, row := range q.listings {
			if row.ListingID == id {
				return true, nil
			}
		}
	case PublishEntityStock:
		for _, row := range q.parent.stocks {
			if row.ListingID == id {
				return true, nil
			}
		}
		for _, row := range q.stocks {
			if row.ListingID == id {
				return true, nil
			}
		}
	default:
		return false, errors.New("catalog publish entity kind unsupported")
	}
	return false, nil
}

func (q *memoryPublishApplyQueries) UpsertCatalogCategory(_ context.Context, arg coredb.UpsertCatalogCategoryParams) (coredb.CatalogCategory, error) {
	q.categories = append(q.categories, arg)
	return coredb.CatalogCategory{
		TenantID:         arg.TenantID,
		StoreID:          arg.StoreID,
		OutletID:         arg.OutletID,
		CategoryID:       arg.CategoryID,
		ParentCategoryID: arg.ParentCategoryID,
		DisplayName:      arg.DisplayName,
		SortOrder:        arg.SortOrder,
		Status:           arg.Status,
	}, nil
}

func (q *memoryPublishApplyQueries) UpsertCatalogProduct(_ context.Context, arg coredb.UpsertCatalogProductParams) (coredb.CatalogProduct, error) {
	q.transactionTrace = append(q.transactionTrace, "upsert_product:"+arg.ProductID)
	q.products = append(q.products, arg)
	return publishProductRow(arg), nil
}

func (q *memoryPublishApplyQueries) UpsertCatalogListing(_ context.Context, arg coredb.UpsertCatalogListingParams) (coredb.CatalogListing, error) {
	q.transactionTrace = append(q.transactionTrace, "upsert_listing:"+arg.ListingID)
	current, exists := latestPublishListing(append(q.parent.listings, q.listings...), arg.ListingID)
	if exists && current.Version != arg.Version {
		return coredb.CatalogListing{}, sql.ErrNoRows
	}
	if !exists {
		arg.Version = 1
	} else if publishListingVisibleChanged(current, arg) || arg.ForceVisibleVersionBump {
		arg.Version = current.Version + 1
	} else {
		arg.Version = current.Version
	}
	q.listingSeq[arg.ListingID] = arg.Version
	q.listings = append(q.listings, arg)
	return publishListingRow(arg), nil
}

func (q *memoryPublishApplyQueries) UpdateCatalogSiblingListingsForProductCompatibility(
	_ context.Context,
	arg coredb.UpdateCatalogSiblingListingsForProductCompatibilityParams,
) ([]coredb.CatalogListing, error) {
	q.transactionTrace = append(q.transactionTrace, "fanout:"+arg.ProductID+":"+strings.Join(arg.ListingIDs, ","))
	if len(arg.ListingIDs) != len(arg.ExpectedVersions) {
		return []coredb.CatalogListing{}, nil
	}
	allListings := append(append([]coredb.UpsertCatalogListingParams(nil), q.parent.listings...), q.listings...)
	updates := make([]coredb.UpsertCatalogListingParams, len(arg.ListingIDs))
	for index, listingID := range arg.ListingIDs {
		listing, ok := latestPublishListing(allListings, listingID)
		if !ok ||
			listing.TenantID != arg.TenantID ||
			listing.StoreID != arg.StoreID ||
			listing.OutletID != arg.OutletID ||
			listing.ProductID != arg.ProductID ||
			listing.Version != arg.ExpectedVersions[index] {
			return []coredb.CatalogListing{}, nil
		}
		listing.Version++
		updates[index] = listing
	}
	result := make([]coredb.CatalogListing, len(updates))
	for index, update := range updates {
		q.listings = append(q.listings, update)
		q.listingSeq[update.ListingID] = update.Version
		result[index] = publishListingRow(update)
	}
	return result, nil
}

func (q *memoryPublishApplyQueries) UpsertStockSnapshot(_ context.Context, arg coredb.UpsertStockSnapshotParams) (coredb.StockSnapshot, error) {
	arg.Version = q.nextStockVersion(arg.ListingID)
	q.stocks = append(q.stocks, arg)
	return coredb.StockSnapshot{
		TenantID:          arg.TenantID,
		StoreID:           arg.StoreID,
		OutletID:          arg.OutletID,
		StockSnapshotID:   arg.StockSnapshotID,
		ListingID:         arg.ListingID,
		QuantityAvailable: arg.QuantityAvailable,
		StockState:        arg.StockState,
		SourceImportRunID: arg.SourceImportRunID,
		FreshnessAt:       arg.FreshnessAt,
		Version:           arg.Version,
	}, nil
}

func (q *memoryPublishApplyQueries) InsertCatalogPublishLedger(_ context.Context, arg coredb.InsertCatalogPublishLedgerParams) (coredb.CatalogPublishLedger, error) {
	q.transactionTrace = append(q.transactionTrace, "ledger")
	ledger := coredb.CatalogPublishLedger{
		TenantID:                  arg.TenantID,
		StoreID:                   arg.StoreID,
		OutletID:                  arg.OutletID,
		PublishLedgerID:           arg.PublishLedgerID,
		SourceImportRunID:         arg.SourceImportRunID,
		ActorID:                   arg.ActorID,
		ApprovedByActorID:         arg.ApprovedByActorID,
		ApprovedAt:                arg.ApprovedAt,
		Classification:            arg.Classification,
		BeforeHash:                arg.BeforeHash,
		AfterHash:                 arg.AfterHash,
		CategoryRowCount:          arg.CategoryRowCount,
		ProductRowCount:           arg.ProductRowCount,
		ListingRowCount:           arg.ListingRowCount,
		StockRowCount:             arg.StockRowCount,
		CategoryCreatedCount:      arg.CategoryCreatedCount,
		CategoryUpdatedCount:      arg.CategoryUpdatedCount,
		ProductCreatedCount:       arg.ProductCreatedCount,
		ProductUpdatedCount:       arg.ProductUpdatedCount,
		ListingCreatedCount:       arg.ListingCreatedCount,
		ListingUpdatedCount:       arg.ListingUpdatedCount,
		ListingFanoutUpdatedCount: arg.ListingFanoutUpdatedCount,
		StockCreatedCount:         arg.StockCreatedCount,
		StockUpdatedCount:         arg.StockUpdatedCount,
		ApprovedRowCount:          arg.ApprovedRowCount,
		IdempotencyKeyHash:        arg.IdempotencyKeyHash,
	}
	q.ledgers = append(q.ledgers, ledger)
	return ledger, nil
}

func (q *memoryPublishApplyQueries) GetCatalogPublishLedgerForRecovery(
	_ context.Context,
	arg coredb.GetCatalogPublishLedgerForRecoveryParams,
) (coredb.CatalogPublishLedger, error) {
	for index := len(q.ledgers) - 1; index >= 0; index-- {
		ledger := q.ledgers[index]
		if publishRecoveryLedgerMatchesScope(ledger, arg.TenantID, arg.StoreID, arg.OutletID, arg.PublishLedgerID) {
			return q.effectivePublishLedger(ledger), nil
		}
	}
	for index := len(q.parent.ledgers) - 1; index >= 0; index-- {
		ledger := q.parent.ledgers[index]
		if publishRecoveryLedgerMatchesScope(ledger, arg.TenantID, arg.StoreID, arg.OutletID, arg.PublishLedgerID) {
			return q.effectivePublishLedger(ledger), nil
		}
	}
	return coredb.CatalogPublishLedger{}, sql.ErrNoRows
}

func (q *memoryPublishApplyQueries) ReclassifyCatalogPublishLedgerRepairRequired(
	ctx context.Context,
	arg coredb.ReclassifyCatalogPublishLedgerRepairRequiredParams,
) (coredb.CatalogPublishLedger, error) {
	return q.transitionPublishLedger(ctx, arg, PublishClassificationApplied, PublishClassificationRepairRequired)
}

func (q *memoryPublishApplyQueries) RecoverCatalogPublishLedgerApplied(
	ctx context.Context,
	arg coredb.RecoverCatalogPublishLedgerAppliedParams,
) (coredb.CatalogPublishLedger, error) {
	return q.transitionPublishLedger(ctx, arg, PublishClassificationRepairRequired, PublishClassificationApplied)
}

func (q *memoryPublishApplyQueries) LoadStoredReplay(
	_ context.Context,
	tenantID string,
	scope string,
	key string,
	requestHash string,
) (idempotency.Record, error) {
	replayKey := publishStoredReplayKey(tenantID, scope, key, requestHash)
	if replay, ok := q.storedReplays[replayKey]; ok {
		return replay, nil
	}
	if replay, ok := q.parent.storedReplays[replayKey]; ok {
		return replay, nil
	}
	return idempotency.Record{}, idempotency.ErrRecordNotFound
}

func (q *memoryPublishApplyQueries) AppendAudit(_ context.Context, entry audit.Entry) error {
	if err := audit.ValidateEntry(entry); err != nil {
		return err
	}
	q.audits = append(q.audits, entry)
	q.transactionTrace = append(q.transactionTrace, "audit")
	return nil
}

func (q *memoryPublishApplyQueries) ResolveProductImageReadiness(
	_ context.Context,
	_ CatalogScope,
	uploadID string,
	_ ImageReadinessPurpose,
) (ImageReadiness, error) {
	q.transactionTrace = append(q.transactionTrace, "image_readiness:"+uploadID)
	if !api.IsUUID(uploadID) {
		return ImageReadiness{Reason: ImageReadinessNotFound}, nil
	}
	return ImageReadiness{Ready: true, Reason: ImageReadinessReady}, nil
}

func (q *memoryPublishApplyQueries) CompleteStoredResponse(
	_ context.Context,
	completion idempotency.StoredResponseCompletion,
) error {
	q.transactionTrace = append(q.transactionTrace, "stored_response")
	q.storedReplays[publishStoredReplayKey(
		completion.TenantID,
		completion.Scope,
		completion.Key,
		completion.RequestHash,
	)] = idempotency.Record{
		TenantID:       completion.TenantID,
		Scope:          completion.Scope,
		Key:            completion.Key,
		RequestHash:    completion.RequestHash,
		ResponseStatus: completion.ResponseStatus,
		ResponseBody:   append([]byte(nil), completion.ResponseBody...),
		State:          idempotency.StateCompleted,
	}
	return nil
}

func (q *memoryPublishApplyQueries) transitionPublishLedger(
	ctx context.Context,
	arg coredb.CatalogPublishLedgerTransitionParams,
	from string,
	to string,
) (coredb.CatalogPublishLedger, error) {
	ledger, err := q.GetCatalogPublishLedgerForRecovery(ctx, coredb.GetCatalogPublishLedgerForRecoveryParams{
		TenantID:        arg.TenantID,
		StoreID:         arg.StoreID,
		OutletID:        arg.OutletID,
		PublishLedgerID: arg.PublishLedgerID,
	})
	if err != nil {
		return coredb.CatalogPublishLedger{}, err
	}
	if ledger.Classification != from ||
		ledger.SourceImportRunID != arg.SourceImportRunID ||
		ledger.IdempotencyKeyHash != arg.IdempotencyKeyHash ||
		ledger.BeforeHash != arg.BeforeHash ||
		ledger.AfterHash != arg.AfterHash ||
		ledger.ApprovedRowCount != arg.ApprovedRowCount ||
		ledger.ListingFanoutUpdatedCount != arg.ListingFanoutUpdatedCount {
		return coredb.CatalogPublishLedger{}, sql.ErrNoRows
	}
	q.ledgerClassifications[ledger.PublishLedgerID] = to
	ledger.Classification = to
	return ledger, nil
}

func (q *memoryPublishApplyQueries) effectivePublishLedger(ledger coredb.CatalogPublishLedger) coredb.CatalogPublishLedger {
	if classification, ok := q.ledgerClassifications[ledger.PublishLedgerID]; ok {
		ledger.Classification = classification
	}
	return ledger
}

func publishRecoveryLedgerMatchesScope(
	ledger coredb.CatalogPublishLedger,
	tenantID string,
	storeID string,
	outletID string,
	ledgerID string,
) bool {
	return ledger.TenantID == tenantID &&
		ledger.StoreID == storeID &&
		ledger.OutletID == outletID &&
		ledger.PublishLedgerID == ledgerID
}

func publishStoredReplayKey(tenantID string, scope string, key string, requestHash string) string {
	return tenantID + "\x00" + scope + "\x00" + key + "\x00" + requestHash
}

func latestPublishProducts(rows []coredb.UpsertCatalogProductParams) map[string]coredb.UpsertCatalogProductParams {
	result := make(map[string]coredb.UpsertCatalogProductParams)
	for _, row := range rows {
		result[row.ProductID] = row
	}
	return result
}

func latestPublishListings(rows []coredb.UpsertCatalogListingParams) map[string]coredb.UpsertCatalogListingParams {
	result := make(map[string]coredb.UpsertCatalogListingParams)
	for _, row := range rows {
		result[row.ListingID] = row
	}
	return result
}

func latestPublishListing(
	rows []coredb.UpsertCatalogListingParams,
	listingID string,
) (coredb.UpsertCatalogListingParams, bool) {
	for index := len(rows) - 1; index >= 0; index-- {
		if rows[index].ListingID == listingID {
			return rows[index], true
		}
	}
	return coredb.UpsertCatalogListingParams{}, false
}

func publishProductRow(arg coredb.UpsertCatalogProductParams) coredb.CatalogProduct {
	return coredb.CatalogProduct{
		TenantID:      arg.TenantID,
		StoreID:       arg.StoreID,
		OutletID:      arg.OutletID,
		ProductID:     arg.ProductID,
		DisplayName:   arg.DisplayName,
		Brand:         arg.Brand,
		PackSize:      arg.PackSize,
		UnitOfMeasure: arg.UnitOfMeasure,
		Barcode:       arg.Barcode,
		LocalSKU:      arg.LocalSKU,
		ImageUploadID: arg.ImageUploadID,
		CatalogKind:   arg.CatalogKind,
		Status:        arg.Status,
	}
}

func publishListingRow(arg coredb.UpsertCatalogListingParams) coredb.CatalogListing {
	return coredb.CatalogListing{
		TenantID:          arg.TenantID,
		StoreID:           arg.StoreID,
		OutletID:          arg.OutletID,
		ListingID:         arg.ListingID,
		ProductID:         arg.ProductID,
		CategoryID:        arg.CategoryID,
		MRPpaise:          arg.MRPpaise,
		SellingPricePaise: arg.SellingPricePaise,
		IsOrderable:       arg.IsOrderable,
		PrimaryImageState: arg.PrimaryImageState,
		Status:            arg.Status,
		SourceImportRunID: arg.SourceImportRunID,
		Version:           arg.Version,
	}
}

func publishListingVisibleChanged(
	prior coredb.UpsertCatalogListingParams,
	next coredb.UpsertCatalogListingParams,
) bool {
	return prior.ProductID != next.ProductID ||
		prior.CategoryID != next.CategoryID ||
		prior.MRPpaise != next.MRPpaise ||
		prior.SellingPricePaise != next.SellingPricePaise ||
		prior.IsOrderable != next.IsOrderable ||
		prior.PrimaryImageState != next.PrimaryImageState ||
		prior.Status != next.Status
}

func (q *memoryPublishApplyQueries) nextListingVersion(listingID string) int64 {
	version := q.listingSeq[listingID]
	if version <= 0 {
		version = 1
	} else {
		version++
	}
	q.listingSeq[listingID] = version
	return version
}

func (q *memoryPublishApplyQueries) nextStockVersion(listingID string) int64 {
	version := q.stockSeq[listingID]
	if version <= 0 {
		version = 1
	} else {
		version++
	}
	q.stockSeq[listingID] = version
	return version
}

func cloneInt64Map(input map[string]int64) map[string]int64 {
	output := make(map[string]int64, len(input))
	for key, value := range input {
		output[key] = value
	}
	return output
}

func publishStatePayload(value any) string {
	data, _ := json.Marshal(value)
	return string(data)
}

func publishApprovalRecordKey(tenantID string, storeID string, outletID string, sourceImportRunID string, approvedEvidenceRef string) string {
	return strings.Join([]string{
		strings.TrimSpace(tenantID),
		strings.TrimSpace(storeID),
		strings.TrimSpace(outletID),
		strings.TrimSpace(sourceImportRunID),
		strings.TrimSpace(approvedEvidenceRef),
	}, "\x00")
}
