package catalog

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/authz"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/observability"
)

const (
	visibilityPathPrefix       = "/v1/operator/catalog/listings/"
	visibilityPathSuffix       = "/visibility"
	visibilityOperationID      = "updateCatalogListingVisibility"
	visibilityRouteCapability  = "catalog.visibility.write"
	visibilityHideCapability   = "catalog.visibility.hide"
	visibilityUnhideCapability = "catalog.visibility.unhide"
	visibilityPauseCapability  = "catalog.visibility.pause"
	visibilityIdempotencyScope = "catalog.operator_visibility.v1"
)

var visibilityReasonCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)

type VisibilityDataSource interface {
	WithTenant(context.Context, coredb.TenantContext, func(context.Context, VisibilityQueries) error) error
}

type VisibilityQueries interface {
	ReadListingVisibility(context.Context, VisibilityLookupParams) (VisibilityListingState, error)
	ClassifyVisibilityMiss(context.Context, VisibilityMissInput) (VisibilityMissReason, error)
	UpdateListingVisibility(context.Context, coredb.UpdateListingVisibilityParams) (coredb.CatalogListing, error)
}

type VisibilityScopeResolver func(*http.Request) (VisibilityScope, error)

type VisibilityHTTPConfig struct {
	DataSource    VisibilityDataSource
	GuardSnapshot CatalogGuardSnapshot
	ScopeResolver VisibilityScopeResolver
	AuditWriter   audit.Writer
	Now           func() time.Time
}

func NewVisibilityHTTPHandler(config VisibilityHTTPConfig) http.Handler {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	if config.ScopeResolver == nil {
		config.ScopeResolver = DefaultVisibilityScopeResolver
	}
	return visibilityHTTPHandler{config: config}
}

func NewVisibilityPostgresDataSource(beginner any) VisibilityDataSource {
	return visibilityPostgresDataSource{beginner: beginner}
}

type visibilityHTTPHandler struct {
	config VisibilityHTTPConfig
}

type visibilityFailure struct {
	code   string
	reason string
	fields []api.ProblemField
	state  *VisibilityListingState
	action VisibilityAction
}

type visibilityAuditWriteError struct {
	err error
}

func (e visibilityAuditWriteError) Error() string { return e.err.Error() }
func (e visibilityAuditWriteError) Unwrap() error { return e.err }

func (h visibilityHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || !strings.HasPrefix(r.URL.Path, visibilityPathPrefix) || !strings.HasSuffix(r.URL.Path, visibilityPathSuffix) {
		writeCatalogProblem(w, r, "object.not_found", nil, nil)
		return
	}
	listingID := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, visibilityPathPrefix), visibilityPathSuffix)
	if strings.TrimSpace(listingID) == "" || strings.Contains(listingID, "/") {
		recordCatalogVisibilityMetric("denied", "unknown", "invalid_listing_id")
		writeCatalogProblem(w, r, string(ProblemListingNotFound), nil, nil)
		return
	}
	h.serveVisibility(w, r, strings.TrimSpace(listingID))
}

func (h visibilityHTTPHandler) serveVisibility(w http.ResponseWriter, r *http.Request, listingID string) {
	scope, err := h.config.ScopeResolver(r)
	if err != nil {
		recordCatalogVisibilityMetric("denied", "unknown", "scope_invalid")
		writeCatalogProblem(w, r, problemCodeFromError(err), nil, nil)
		return
	}
	scope, code := validateVisibilityScope(scope)
	if code != "" {
		recordCatalogVisibilityMetric("denied", "unknown", "scope_invalid")
		writeCatalogProblem(w, r, code, nil, nil)
		return
	}
	request, ok := h.decodeRequest(w, r)
	if !ok {
		recordCatalogVisibilityMetric("denied", "unknown", "invalid_request")
		return
	}
	request = normalizeVisibilityRequest(request, r, listingID)
	if failure := validateVisibilityRequest(request, scope, listingID); failure.code != "" {
		h.reject(w, r, scope, request, failure)
		return
	}
	action := VisibilityAction(request.Action)
	recordCatalogVisibilityMetric("attempted", string(action), "none")
	if required := VisibilityActionCapability(action); required == "" || !(authz.Actor{Capabilities: scope.ActorCapabilities}).HasCapability(required) {
		h.reject(w, r, scope, request, visibilityFailure{code: "auth.capability_denied", reason: "capability_denied", action: action})
		return
	}

	decision := EvaluateGuard(GuardedActionOperatorVisibility, h.config.GuardSnapshot)
	if !decision.Allowed {
		h.reject(w, r, scope, request, visibilityFailure{code: string(decision.ProblemCode), reason: visibilityMetricReason(decision.ReasonCode), action: action})
		return
	}
	if h.config.DataSource == nil {
		recordCatalogVisibilityMetric("error", string(action), "datasource_missing")
		writeCatalogProblem(w, r, "system.dependency_unready", nil, map[string]any{"reason_code": "catalog_visibility_store_missing"})
		return
	}

	lookup := VisibilityLookupParams{TenantID: scope.TenantID, StoreID: scope.StoreID, OutletID: scope.OutletID, ListingID: listingID}
	var before VisibilityListingState
	var updated coredb.CatalogListing
	var failure visibilityFailure
	err = h.config.DataSource.WithTenant(r.Context(), visibilityTenantContext(scope), func(ctx context.Context, queries VisibilityQueries) error {
		var err error
		before, err = queries.ReadListingVisibility(ctx, lookup)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			failure, err = classifyVisibilityFailure(ctx, queries, VisibilityMissInput{Lookup: lookup, ExpectedListingVersion: request.ExpectedListingVersion, Action: action})
			return err
		}
		if err != nil {
			return err
		}
		if before.Listing.Version != request.ExpectedListingVersion {
			failure = visibilityFailure{code: string(ProblemStaleVersion), reason: "stale_version", state: &before, action: action}
			return nil
		}
		targetStatus, targetOrderable, ok := visibilityTarget(action)
		if !ok {
			failure = visibilityFailure{code: "request.validation_failed", reason: "unsupported_action", state: &before, action: action}
			return nil
		}
		if result := ValidateOperatorVisibilityAction(VisibilityActionRequest{Listing: catalogListingFromVisibilityState(before), Action: action, TargetStatus: targetStatus, TargetOrderable: targetOrderable}); !result.OK() {
			failure = visibilityFailureFromValidation(result, &before, action)
			return nil
		}
		if action == VisibilityActionUnhide {
			if result := validateVisibilityUnhide(before); !result.OK() {
				failure = visibilityFailureFromValidation(result, &before, action)
				return nil
			}
		}
		updated, err = queries.UpdateListingVisibility(ctx, coredb.UpdateListingVisibilityParams{
			TenantID:       scope.TenantID,
			StoreID:        scope.StoreID,
			OutletID:       scope.OutletID,
			ListingID:      listingID,
			CurrentVersion: request.ExpectedListingVersion,
			Status:         string(targetStatus),
			IsOrderable:    targetOrderable,
			UpdatedAt:      h.config.Now().UTC(),
		})
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			failure, err = classifyVisibilityFailure(ctx, queries, VisibilityMissInput{Lookup: lookup, ExpectedListingVersion: request.ExpectedListingVersion, Action: action})
			return err
		}
		if err != nil {
			return err
		}
		entry := h.visibilityAuditEntry(w, r, scope, request, "catalog.visibility.updated", before.Listing.ListingID, "allow", "updated")
		entry.SafeOld = visibilityOldAuditFacts(before)
		entry.SafeNew = visibilityNewAuditFacts(scope, request, action, updated, entry.TraceID)
		if err := writeVisibilityAudit(ctx, queries, h.config.AuditWriter, entry); err != nil {
			return visibilityAuditWriteError{err: err}
		}
		return nil
	})
	if err != nil {
		var auditErr visibilityAuditWriteError
		if errors.As(err, &auditErr) {
			recordCatalogVisibilityMetric("audit_failed", string(action), "audit_write_failed")
			writeCatalogProblem(w, r, "audit.write_unavailable", nil, nil)
			return
		}
		recordCatalogVisibilityMetric("error", string(action), "datasource_error")
		writeCatalogDBProblem(w, r, err)
		return
	}
	if failure.code != "" {
		h.reject(w, r, scope, request, failure)
		return
	}

	recordCatalogVisibilityMetric("success", string(action), "none")
	writeCatalogJSON(w, r, http.StatusOK, VisibilityEnvelope{
		Data: VisibilityResponse{
			Listing: VisibilityListingResponse{
				ListingID:         updated.ListingID,
				PreviousStatus:    before.Listing.Status,
				Status:            updated.Status,
				IsOrderable:       updated.IsOrderable,
				Version:           updated.Version,
				SourceImportRunID: updated.SourceImportRunID,
			},
			AuditEventRef: visibilityAuditEventRef(scope, request, action, updated.Version),
		},
		Meta: catalogResponseMeta(w, r, h.config.Now()),
	})
}

func (h visibilityHTTPHandler) decodeRequest(w http.ResponseWriter, r *http.Request) (VisibilityRequest, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, VisibilityMaxBodyBytes+1))
	if err != nil {
		writeCatalogProblem(w, r, "request.invalid_json", nil, nil)
		return VisibilityRequest{}, false
	}
	if int64(len(body)) > VisibilityMaxBodyBytes {
		writeCatalogProblem(w, r, "request.body_too_large", nil, nil)
		return VisibilityRequest{}, false
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	var request VisibilityRequest
	if err := decoder.Decode(&request); err != nil {
		writeCatalogProblem(w, r, "request.invalid_json", nil, nil)
		return VisibilityRequest{}, false
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		writeCatalogProblem(w, r, "request.invalid_json", nil, nil)
		return VisibilityRequest{}, false
	}
	return request, true
}

func DefaultVisibilityScopeResolver(r *http.Request) (VisibilityScope, error) {
	requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
	return VisibilityScope{
		TenantID:  strings.TrimSpace(r.Header.Get("X-Zapna-Tenant-ID")),
		StoreID:   strings.TrimSpace(r.Header.Get(StoreIDHeader)),
		OutletID:  strings.TrimSpace(r.Header.Get(OutletIDHeader)),
		RequestID: requestID,
		ActorID:   strings.TrimSpace(r.Header.Get(ActorIDHeader)),
	}, nil
}

func validateVisibilityScope(scope VisibilityScope) (VisibilityScope, string) {
	scope.TenantID = strings.TrimSpace(scope.TenantID)
	scope.StoreID = strings.TrimSpace(scope.StoreID)
	scope.OutletID = strings.TrimSpace(scope.OutletID)
	scope.RequestID = strings.TrimSpace(scope.RequestID)
	scope.ActorID = strings.TrimSpace(scope.ActorID)
	if scope.TenantID == "" || scope.StoreID == "" || scope.OutletID == "" || scope.RequestID == "" || scope.ActorID == "" {
		return VisibilityScope{}, "tenant.required"
	}
	if !api.IsUUID(scope.TenantID) || !api.IsUUID(scope.StoreID) || !api.IsUUID(scope.OutletID) {
		return VisibilityScope{}, "request.validation_failed"
	}
	if !safePublishActorRef(scope.ActorID) {
		return VisibilityScope{}, "request.validation_failed"
	}
	if scope.TenantID == coredb.PlatformTenantID {
		return VisibilityScope{}, "tenant.context_ambiguous"
	}
	for _, candidate := range scope.CandidateTenantIDs {
		candidate = strings.TrimSpace(candidate)
		if candidate != "" && (!api.IsUUID(candidate) || candidate != scope.TenantID) {
			return VisibilityScope{}, "tenant.context_ambiguous"
		}
	}
	return scope, ""
}

func visibilityTenantContext(scope VisibilityScope) coredb.TenantContext {
	return coredb.TenantContext{TenantID: scope.TenantID, CandidateTenantIDs: append([]string(nil), scope.CandidateTenantIDs...), RequestID: scope.RequestID, ActorID: scope.ActorID}
}

func normalizeVisibilityRequest(request VisibilityRequest, r *http.Request, listingID string) VisibilityRequest {
	request.StoreID = strings.TrimSpace(request.StoreID)
	request.OutletID = strings.TrimSpace(request.OutletID)
	request.ListingID = strings.TrimSpace(request.ListingID)
	request.Action = strings.TrimSpace(request.Action)
	request.ReasonCode = strings.TrimSpace(request.ReasonCode)
	request.IdempotencyKeyHash = strings.TrimSpace(request.IdempotencyKeyHash)
	headerHash := audit.SafeIdempotencyReference(strings.TrimSpace(r.Header.Get(idempotency.Header)))
	if headerHash != "" {
		if request.IdempotencyKeyHash != "" && request.IdempotencyKeyHash != headerHash {
			request.idempotencyHashMismatch = true
		}
		request.idempotencyKeyHash = headerHash
	}
	request.pathListingID = listingID
	if request.ListingID == "" {
		request.ListingID = listingID
	}
	return request
}

func validateVisibilityRequest(request VisibilityRequest, scope VisibilityScope, pathListingID string) visibilityFailure {
	action := VisibilityAction(request.Action)
	if request.StoreID != scope.StoreID || request.OutletID != scope.OutletID {
		return visibilityFailure{code: string(ProblemWrongStoreOrOutlet), reason: "request_scope_mismatch", action: action}
	}
	if request.ListingID != pathListingID {
		return visibilityFailure{code: string(ProblemListingNotFound), reason: "path_body_listing_mismatch", action: action}
	}
	if !api.IsUUID(request.StoreID) || !api.IsUUID(request.OutletID) || !api.IsUUID(request.ListingID) {
		return visibilityFailure{code: "request.validation_failed", reason: "invalid_visibility_scope", action: action}
	}
	if request.ExpectedListingVersion <= 0 {
		return visibilityFailure{code: "request.validation_failed", reason: "expected_listing_version_required", action: action}
	}
	if VisibilityActionCapability(action) == "" {
		return visibilityFailure{code: "request.validation_failed", reason: "unsupported_action", action: action}
	}
	if !visibilityReasonCodePattern.MatchString(request.ReasonCode) || !IsVisibilityReasonCode(request.ReasonCode) {
		return visibilityFailure{code: "request.validation_failed", reason: "invalid_reason_code", action: action}
	}
	if request.idempotencyHashMismatch {
		return visibilityFailure{code: "request.validation_failed", reason: "idempotency_hash_mismatch", action: action}
	}
	return visibilityFailure{}
}

func VisibilityActionCapability(action VisibilityAction) string {
	switch action {
	case VisibilityActionHide:
		return visibilityHideCapability
	case VisibilityActionUnhide:
		return visibilityUnhideCapability
	case VisibilityActionPause:
		return visibilityPauseCapability
	default:
		return ""
	}
}

func visibilityTarget(action VisibilityAction) (ListingStatus, bool, bool) {
	switch action {
	case VisibilityActionHide:
		return ListingStatusHidden, false, true
	case VisibilityActionUnhide:
		return ListingStatusPublished, true, true
	case VisibilityActionPause:
		return ListingStatusPublished, false, true
	default:
		return "", false, false
	}
}

func catalogListingFromVisibilityState(state VisibilityListingState) CatalogListing {
	return CatalogListing{
		Scope:     CatalogScope{TenantID: state.Listing.TenantID, StoreID: state.Listing.StoreID, OutletID: state.Listing.OutletID},
		ListingID: state.Listing.ListingID, ProductID: state.Listing.ProductID, CategoryID: state.Listing.CategoryID,
		MRPpaise: paiseFromNullInt32(state.Listing.MRPpaise), SellingPricePaise: paiseFromNullInt32(state.Listing.SellingPricePaise),
		IsOrderable: state.Listing.IsOrderable, Status: ListingStatus(state.Listing.Status), SourceImportRunID: state.Listing.SourceImportRunID, Version: state.Listing.Version,
	}
}

func validateVisibilityUnhide(state VisibilityListingState) ValidationResult {
	if state.ProductStatus != ProductStatusPublished || state.CategoryStatus != CategoryStatusActive || !state.Listing.SellingPricePaise.Valid {
		return problem(ProblemListingNotPublished, "listing", "unhide_published_dependencies_required")
	}
	return validateListingMoney(catalogListingFromVisibilityState(state))
}

func visibilityFailureFromValidation(result ValidationResult, state *VisibilityListingState, action VisibilityAction) visibilityFailure {
	issue := firstValidationIssue(result)
	code := string(issue.ProblemCode)
	if code == "" {
		code = "request.validation_failed"
	}
	return visibilityFailure{code: code, reason: visibilityMetricReason(issue.ReasonCode), fields: []api.ProblemField{{Name: issue.Field, Reason: issue.ReasonCode}}, state: state, action: action}
}

func classifyVisibilityFailure(ctx context.Context, queries VisibilityQueries, input VisibilityMissInput) (visibilityFailure, error) {
	reason, err := queries.ClassifyVisibilityMiss(ctx, input)
	if err != nil {
		return visibilityFailure{}, err
	}
	return visibilityFailure{code: visibilityProblemForMiss(reason), reason: string(reason), action: input.Action}, nil
}

func visibilityProblemForMiss(reason VisibilityMissReason) string {
	switch reason {
	case VisibilityMissWrongStoreOrOutlet:
		return string(ProblemWrongStoreOrOutlet)
	case VisibilityMissStaleVersion:
		return string(ProblemStaleVersion)
	case VisibilityMissPriceAboveMRP:
		return string(ProblemPriceAboveMRP)
	case VisibilityMissNotPublished:
		return string(ProblemListingNotPublished)
	default:
		return string(ProblemListingNotFound)
	}
}

func (h visibilityHTTPHandler) reject(w http.ResponseWriter, r *http.Request, scope VisibilityScope, request VisibilityRequest, failure visibilityFailure) {
	action := failure.action
	if action == "" {
		action = VisibilityAction(request.Action)
	}
	recordCatalogVisibilityMetric("denied", string(action), visibilityMetricReason(failure.reason))
	if err := h.writeVisibilityRejectedAudit(w, r, scope, request, failure); err != nil {
		recordCatalogVisibilityMetric("audit_failed", string(action), "audit_write_failed")
		writeCatalogProblem(w, r, "audit.write_unavailable", nil, nil)
		return
	}
	details := map[string]any{"reason_code": failure.reason}
	writeCatalogProblem(w, r, failure.code, failure.fields, details)
}

func (h visibilityHTTPHandler) writeVisibilityRejectedAudit(w http.ResponseWriter, r *http.Request, scope VisibilityScope, request VisibilityRequest, failure visibilityFailure) error {
	action := failure.action
	if action == "" {
		action = VisibilityAction(request.Action)
	}
	targetID := safeAuditUUID(request.pathListingID)
	entry := h.visibilityAuditEntry(w, r, scope, request, "catalog.visibility.rejected", targetID, "deny", visibilityMetricReason(failure.reason))
	if failure.state != nil {
		entry.SafeOld = visibilityOldAuditFacts(*failure.state)
	}
	entry.SafeNew = visibilityRejectedAuditFacts(scope, request, action, failure)
	return audit.RequiredWrite(r.Context(), h.config.AuditWriter, entry)
}

func (h visibilityHTTPHandler) visibilityAuditEntry(w http.ResponseWriter, r *http.Request, scope VisibilityScope, request VisibilityRequest, action string, targetID string, decision string, reason string) audit.Entry {
	return audit.Entry{
		TenantID: scope.TenantID, RequestID: catalogRequestID(w, r), TraceID: audit.HashValue("correlation_id", strings.TrimSpace(r.Header.Get("X-Correlation-ID"))),
		ActorType: "operator", ActorID: scope.ActorID, Capability: visibilityRouteCapability, Action: action,
		TargetType: "catalog_listing", TargetID: targetID, Decision: decision, Reason: reason,
		IdempotencyScope: visibilityIdempotencyScope, IdempotencyKey: safeAuditHash(request.idempotencyKeyHash),
		RetentionClass: audit.RetentionClassOperationalAudit, CreatedAt: h.config.Now().UTC(), OperationID: visibilityOperationID, HighRiskAbortable: true,
	}
}

func visibilityOldAuditFacts(state VisibilityListingState) map[string]any {
	return map[string]any{"status": state.Listing.Status, "is_orderable": state.Listing.IsOrderable, "version": state.Listing.Version}
}

func visibilityNewAuditFacts(scope VisibilityScope, request VisibilityRequest, action VisibilityAction, updated coredb.CatalogListing, correlationHash string) map[string]any {
	facts := map[string]any{
		"tenant_id": scope.TenantID, "store_id": scope.StoreID, "outlet_id": scope.OutletID, "listing_id": updated.ListingID,
		"status": updated.Status, "is_orderable": updated.IsOrderable, "version": updated.Version,
		"action": string(action), "reason_code": request.ReasonCode, "source_import_run_id": safeAuditUUID(updated.SourceImportRunID),
		"request_id": scope.RequestID, "idempotency_key_hash": safeAuditHash(request.idempotencyKeyHash),
	}
	if correlationHash != "" {
		facts["correlation_id_hash"] = correlationHash
	}
	return facts
}

func visibilityRejectedAuditFacts(scope VisibilityScope, request VisibilityRequest, action VisibilityAction, failure visibilityFailure) map[string]any {
	return map[string]any{
		"tenant_id": scope.TenantID, "store_id": scope.StoreID, "outlet_id": scope.OutletID, "listing_id": safeAuditUUID(request.pathListingID),
		"action": visibilityMetricAction(string(action)), "reason_code": safeVisibilityReasonCode(request.ReasonCode), "failure_reason": visibilityMetricReason(failure.reason), "problem_code": failure.code,
		"request_id": scope.RequestID, "idempotency_key_hash": safeAuditHash(request.idempotencyKeyHash), "classification": "rejected",
	}
}

func safeVisibilityReasonCode(value string) string {
	if IsVisibilityReasonCode(value) {
		return value
	}
	return "invalid_reason_code"
}

func visibilityAuditEventRef(scope VisibilityScope, request VisibilityRequest, action VisibilityAction, version int64) string {
	return audit.HashValue("catalog_visibility_audit_event", strings.Join([]string{scope.RequestID, request.ListingID, string(action), strconv.FormatInt(version, 10)}, ":"))
}

func recordCatalogVisibilityMetric(outcome string, action string, reason string) {
	outcome = visibilityMetricOutcome(outcome)
	action = visibilityMetricAction(action)
	reason = visibilityMetricReason(reason)
	_ = observability.RecordStorefrontMetric("storefront_api_catalog_visibility_total", map[string]string{
		"outcome": outcome, "action": action, "reason_code": reason,
	})
	_ = observability.RecordStorefrontMetric("catalog_visibility_actions_total", map[string]string{
		"outcome": outcome, "action": action, "reason_code": reason,
	})
	if outcome == "audit_failed" {
		_ = observability.RecordStorefrontMetric("catalog_visibility_audit_failures_total", map[string]string{"reason_code": reason})
	}
}

func visibilityMetricOutcome(value string) string {
	switch value {
	case "attempted", "success", "denied", "error", "audit_failed":
		return value
	default:
		return "error"
	}
}

func visibilityMetricAction(value string) string {
	switch VisibilityAction(value) {
	case VisibilityActionHide, VisibilityActionUnhide, VisibilityActionPause:
		return value
	default:
		return "unknown"
	}
}

func visibilityMetricReason(value string) string {
	switch strings.TrimSpace(value) {
	case "none", "updated", "guard_disabled", "guard_snapshot_unavailable", "security_boundary_invariant_failed", "scope_invalid", "invalid_request", "invalid_listing_id", "request_scope_mismatch", "path_body_listing_mismatch", "invalid_visibility_scope", "expected_listing_version_required", "unsupported_action", "invalid_reason_code", "idempotency_hash_mismatch", "capability_denied", "not_found", "not_published", "wrong_store_or_outlet", "stale_version", "price_above_mrp", "datasource_missing", "datasource_error", "audit_write_failed", "unhide_published_dependencies_required":
		return strings.TrimSpace(value)
	default:
		return "other"
	}
}

type visibilityPostgresDataSource struct{ beginner any }

func (s visibilityPostgresDataSource) WithTenant(ctx context.Context, tenant coredb.TenantContext, fn func(context.Context, VisibilityQueries) error) error {
	return coredb.WithTenant(ctx, s.beginner, tenant, func(ctx context.Context, tx coredb.Tx) error {
		return fn(ctx, postgresVisibilityQueries{V2024Queries: coredb.NewV2024Queries(tx), tx: tx})
	})
}

type postgresVisibilityQueries struct {
	*coredb.V2024Queries
	tx coredb.Tx
}

type visibilityTransactionQueries interface {
	Transaction() coredb.Tx
}

func (q postgresVisibilityQueries) Transaction() coredb.Tx {
	return q.tx
}

func writeVisibilityAudit(ctx context.Context, queries VisibilityQueries, writer audit.Writer, entry audit.Entry) error {
	if transactionQueries, ok := queries.(visibilityTransactionQueries); ok {
		txWriter, ok := writer.(audit.TxWriter)
		if !ok {
			return audit.RequiredWriteTx(ctx, nil, transactionQueries.Transaction(), entry)
		}
		return audit.RequiredWriteTx(ctx, txWriter, transactionQueries.Transaction(), entry)
	}
	return audit.RequiredWrite(ctx, writer, entry)
}

func (q postgresVisibilityQueries) ReadListingVisibility(ctx context.Context, arg VisibilityLookupParams) (VisibilityListingState, error) {
	var state VisibilityListingState
	var productStatus sql.NullString
	var categoryStatus sql.NullString
	err := q.tx.QueryRow(ctx, `
		SELECT l.tenant_id::text, l.store_id::text, l.outlet_id::text, l.listing_id::text,
		       l.product_id::text, l.category_id::text, l.mrp_paise, l.selling_price_paise,
		       l.is_orderable, l.status, l.source_import_run_id::text, l.version, l.created_at, l.updated_at,
		       p.status, c.status
		FROM listing l
		LEFT JOIN product p ON p.tenant_id = l.tenant_id AND p.store_id = l.store_id AND p.outlet_id = l.outlet_id AND p.product_id = l.product_id
		LEFT JOIN category c ON c.tenant_id = l.tenant_id AND c.store_id = l.store_id AND c.outlet_id = l.outlet_id AND c.category_id = l.category_id
		WHERE l.tenant_id = $1::uuid AND l.store_id = $2::uuid AND l.outlet_id = $3::uuid AND l.listing_id = $4::uuid
	`, arg.TenantID, arg.StoreID, arg.OutletID, arg.ListingID).Scan(
		&state.Listing.TenantID, &state.Listing.StoreID, &state.Listing.OutletID, &state.Listing.ListingID,
		&state.Listing.ProductID, &state.Listing.CategoryID, &state.Listing.MRPpaise, &state.Listing.SellingPricePaise,
		&state.Listing.IsOrderable, &state.Listing.Status, &state.Listing.SourceImportRunID, &state.Listing.Version, &state.Listing.CreatedAt, &state.Listing.UpdatedAt,
		&productStatus, &categoryStatus,
	)
	if err != nil {
		return VisibilityListingState{}, err
	}
	if productStatus.Valid {
		state.ProductStatus = ProductStatus(strings.TrimSpace(productStatus.String))
	}
	if categoryStatus.Valid {
		state.CategoryStatus = CategoryStatus(strings.TrimSpace(categoryStatus.String))
	}
	return state, nil
}

func (q postgresVisibilityQueries) ClassifyVisibilityMiss(ctx context.Context, input VisibilityMissInput) (VisibilityMissReason, error) {
	state, err := q.ReadListingVisibility(ctx, input.Lookup)
	if err == nil {
		return visibilityMissForState(state, input), nil
	}
	if !errors.Is(err, pgx.ErrNoRows) && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}
	var count int
	err = q.tx.QueryRow(ctx, `SELECT count(*) FROM listing WHERE tenant_id = $1::uuid AND listing_id = $2::uuid`, input.Lookup.TenantID, input.Lookup.ListingID).Scan(&count)
	if err != nil {
		return "", err
	}
	if count > 0 {
		return VisibilityMissWrongStoreOrOutlet, nil
	}
	return VisibilityMissNotFound, nil
}

func visibilityMissForState(state VisibilityListingState, input VisibilityMissInput) VisibilityMissReason {
	if state.Listing.Version != input.ExpectedListingVersion {
		return VisibilityMissStaleVersion
	}
	status, orderable, ok := visibilityTarget(input.Action)
	if !ok || !ValidateOperatorVisibilityAction(VisibilityActionRequest{Listing: catalogListingFromVisibilityState(state), Action: input.Action, TargetStatus: status, TargetOrderable: orderable}).OK() {
		return VisibilityMissNotPublished
	}
	if input.Action == VisibilityActionUnhide {
		if result := validateVisibilityUnhide(state); !result.OK() {
			if firstValidationIssue(result).ProblemCode == ProblemPriceAboveMRP {
				return VisibilityMissPriceAboveMRP
			}
			return VisibilityMissNotPublished
		}
	}
	return VisibilityMissNotPublished
}

type MemoryVisibilityDataSource struct {
	mu          sync.Mutex
	rows        map[string]VisibilityListingState
	err         error
	updateCount int
}

func NewMemoryVisibilityDataSource() *MemoryVisibilityDataSource {
	return &MemoryVisibilityDataSource{rows: map[string]VisibilityListingState{}}
}

func (s *MemoryVisibilityDataSource) WithTenant(ctx context.Context, _ coredb.TenantContext, fn func(context.Context, VisibilityQueries) error) error {
	if s == nil {
		return errors.New("catalog visibility memory datasource is nil")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.err != nil {
		return s.err
	}
	staged := cloneVisibilityRows(s.rows)
	queries := &memoryVisibilityQueries{rows: staged}
	if err := fn(ctx, queries); err != nil {
		return err
	}
	s.rows = staged
	s.updateCount += queries.updateCount
	return nil
}

func (s *MemoryVisibilityDataSource) SetListing(state VisibilityListingState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rows == nil {
		s.rows = map[string]VisibilityListingState{}
	}
	s.rows[state.Listing.ListingID] = state
}

func (s *MemoryVisibilityDataSource) SetError(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.err = err
}

func (s *MemoryVisibilityDataSource) Listing(listingID string) (VisibilityListingState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.rows[listingID]
	return state, ok
}

func (s *MemoryVisibilityDataSource) UpdateCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.updateCount
}

type memoryVisibilityQueries struct {
	rows        map[string]VisibilityListingState
	updateCount int
}

func (q *memoryVisibilityQueries) ReadListingVisibility(_ context.Context, arg VisibilityLookupParams) (VisibilityListingState, error) {
	state, ok := q.rows[arg.ListingID]
	if !ok || state.Listing.TenantID != arg.TenantID || state.Listing.StoreID != arg.StoreID || state.Listing.OutletID != arg.OutletID {
		return VisibilityListingState{}, pgx.ErrNoRows
	}
	return state, nil
}

func (q *memoryVisibilityQueries) ClassifyVisibilityMiss(_ context.Context, input VisibilityMissInput) (VisibilityMissReason, error) {
	if state, ok := q.rows[input.Lookup.ListingID]; ok && state.Listing.TenantID == input.Lookup.TenantID {
		if state.Listing.StoreID != input.Lookup.StoreID || state.Listing.OutletID != input.Lookup.OutletID {
			return VisibilityMissWrongStoreOrOutlet, nil
		}
		return visibilityMissForState(state, input), nil
	}
	return VisibilityMissNotFound, nil
}

func (q *memoryVisibilityQueries) UpdateListingVisibility(_ context.Context, arg coredb.UpdateListingVisibilityParams) (coredb.CatalogListing, error) {
	state, ok := q.rows[arg.ListingID]
	if !ok || state.Listing.TenantID != arg.TenantID || state.Listing.StoreID != arg.StoreID || state.Listing.OutletID != arg.OutletID || state.Listing.Version != arg.CurrentVersion {
		return coredb.CatalogListing{}, pgx.ErrNoRows
	}
	if !visibilityMemoryTransitionAllowed(state, arg) {
		return coredb.CatalogListing{}, pgx.ErrNoRows
	}
	state.Listing.Status = arg.Status
	state.Listing.IsOrderable = arg.IsOrderable
	state.Listing.Version++
	state.Listing.UpdatedAt = arg.UpdatedAt
	q.rows[arg.ListingID] = state
	q.updateCount++
	return state.Listing, nil
}

func visibilityMemoryTransitionAllowed(state VisibilityListingState, arg coredb.UpdateListingVisibilityParams) bool {
	if arg.Status == string(ListingStatusPublished) && (!state.Listing.SellingPricePaise.Valid || state.ProductStatus != ProductStatusPublished || state.CategoryStatus != CategoryStatusActive) {
		return false
	}
	return (state.Listing.Status == string(ListingStatusPublished) && arg.Status == string(ListingStatusHidden) && !arg.IsOrderable) ||
		(state.Listing.Status == string(ListingStatusHidden) && arg.Status == string(ListingStatusPublished) && arg.IsOrderable) ||
		(state.Listing.Status == string(ListingStatusPublished) && state.Listing.IsOrderable && arg.Status == string(ListingStatusPublished) && !arg.IsOrderable)
}

func cloneVisibilityRows(rows map[string]VisibilityListingState) map[string]VisibilityListingState {
	cloned := make(map[string]VisibilityListingState, len(rows))
	for listingID, state := range rows {
		cloned[listingID] = state
	}
	return cloned
}
