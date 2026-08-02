package catalog

// This adapter deliberately consumes an already-bound published confirmation
// read session. The caller owns the transaction and the V2-025 outcome binder;
// this layer performs no database work, nested transaction, or HTTP hop.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
)

type PublishedConfirmationReader interface {
	Read(context.Context, PublishedReadScope, ApplyOutcomeReadQuery) (CatalogPublishedImportConfirmationEnvelope, error)
}

type PublishedConfirmationHTTPConfig struct {
	Reader        PublishedConfirmationReader
	ScopeResolver PublishedReadScopeResolver
	GuardSnapshot CatalogGuardSnapshot
	Now           func() time.Time
}

type publishedConfirmationHTTPHandler struct {
	config PublishedConfirmationHTTPConfig
}

func NewPublishedConfirmationHTTPHandler(config PublishedConfirmationHTTPConfig) http.Handler {
	if config.Now == nil {
		config.Now = func() time.Time { return time.Now().UTC() }
	}
	return publishedConfirmationHTTPHandler{config: config}
}

func (handler publishedConfirmationHTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requestID, _ := api.ResolveRequestID(requestIDFromPublishedConfirmationRequest(r))
	if r == nil || r.Method != http.MethodGet {
		writePublishedConfirmationProblem(w, requestID, "object.not_found")
		return
	}
	if !EvaluateGuard(GuardedActionPublishedRead, handler.config.GuardSnapshot).Allowed {
		writePublishedConfirmationProblem(w, requestID, ErrPublishedConfirmationFeatureDisabled.Error())
		return
	}
	if handler.config.Reader == nil || handler.config.ScopeResolver == nil {
		writePublishedConfirmationProblem(w, requestID, ErrPublishedConfirmationDependency.Error())
		return
	}
	scope, err := handler.config.ScopeResolver(r)
	if err != nil {
		writePublishedConfirmationProblem(w, requestID, publishedConfirmationScopeProblem(err))
		return
	}
	scope, code := validatePublishedReadScope(scope)
	if code != "" {
		writePublishedConfirmationProblem(w, requestID, code)
		return
	}
	runID := strings.TrimSpace(chi.URLParam(r, "import_run_id"))
	if runID == "" {
		runID = publishedConfirmationPathRunID(r.URL.Path)
	}
	if !api.IsUUID(runID) {
		writePublishedConfirmationProblem(w, requestID, "request.validation_failed")
		return
	}
	runID = strings.ToLower(runID)
	result, err := handler.config.Reader.Read(r.Context(), scope, ApplyOutcomeReadQuery{ImportRunID: runID})
	if err != nil {
		writePublishedConfirmationProblem(w, requestID, publishedConfirmationProblem(err))
		return
	}
	if result.ImportRunID != runID || !validPublishedConfirmationHTTPEnvelope(result) {
		writePublishedConfirmationProblem(w, requestID, ErrPublishedConfirmationDependency.Error())
		return
	}
	apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{RequestID: requestID, APIVersion: "v1", SchemaVersion: "1.0.0"})
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(struct {
		Data CatalogPublishedImportConfirmationEnvelope `json:"data"`
		Meta api.ResponseMeta                           `json:"meta"`
	}{Data: result, Meta: api.ResponseMeta{RequestID: requestID, ServedAt: handler.config.Now().UTC().Format(time.RFC3339Nano), APIVersion: "v1", SchemaVersion: "1.0.0"}})
}

func validPublishedConfirmationHTTPEnvelope(result CatalogPublishedImportConfirmationEnvelope) bool {
	if !canonicalConfirmationUUID(result.ImportRunID) || result.Version == 0 ||
		len(result.Problems) != 0 || !validPublishedConfirmationHTTPCounts(result.Counts) {
		return false
	}
	switch result.ConfirmationState {
	case ConfirmationStateNotApplied:
		if result.ProjectionState != ProjectionStateNotObserved || result.CatalogPublishLedgerID != nil {
			return false
		}
		switch result.ImportRunState {
		case ConfirmationImportRunCreated, ConfirmationImportRunValidating,
			ConfirmationImportRunPreviewReady, ConfirmationImportRunReviewInProgress,
			ConfirmationImportRunValidationFailed, ConfirmationImportRunCancelled,
			ConfirmationImportRunSuperseded:
			return result.ApplyState == nil && result.ApplyLedgerID == nil && result.Counts == nil
		case ConfirmationImportRunApprovalRevoked:
			return result.ApplyState != nil &&
				*result.ApplyState == ConfirmationApplyApprovalRevoked &&
				validPublishedConfirmationHTTPID(result.ApplyLedgerID) &&
				publishedConfirmationHTTPOnlyApprovedRows(result.Counts)
		default:
			return false
		}
	case ConfirmationStatePending:
		return (result.ImportRunState == ConfirmationImportRunApproved ||
			result.ImportRunState == ConfirmationImportRunApplying) &&
			result.ApplyState != nil && *result.ApplyState == ConfirmationApplyPending &&
			validPublishedConfirmationHTTPID(result.ApplyLedgerID) &&
			result.CatalogPublishLedgerID == nil &&
			result.ProjectionState == ProjectionStateNotObserved &&
			publishedConfirmationHTTPOnlyApprovedRows(result.Counts)
	case ConfirmationStateConfirmed:
		return result.ImportRunState == ConfirmationImportRunApplied &&
			result.ApplyState != nil &&
			(*result.ApplyState == ConfirmationApplyApplied ||
				*result.ApplyState == ConfirmationApplyRolledForward) &&
			validPublishedConfirmationHTTPID(result.ApplyLedgerID) &&
			validPublishedConfirmationHTTPID(result.CatalogPublishLedgerID) &&
			(result.ProjectionState == ProjectionStateCurrent ||
				result.ProjectionState == ProjectionStatePartiallySuperseded ||
				result.ProjectionState == ProjectionStateSuperseded) &&
			publishedConfirmationHTTPCompleteCounts(result.Counts)
	case ConfirmationStateFailed:
		return result.ImportRunState == ConfirmationImportRunApplyFailed &&
			result.ApplyState != nil && *result.ApplyState == ConfirmationApplyFailed &&
			validPublishedConfirmationHTTPID(result.ApplyLedgerID) &&
			result.ProjectionState == ProjectionStateNotObserved
	case ConfirmationStateRepairRequired:
		return result.ImportRunState == ConfirmationImportRunRepairRequired &&
			result.ApplyState != nil && *result.ApplyState == ConfirmationApplyRepairRequired &&
			validPublishedConfirmationHTTPID(result.ApplyLedgerID) &&
			result.ProjectionState == ProjectionStateNotObserved
	default:
		return false
	}
}

func validPublishedConfirmationHTTPID(value *string) bool {
	return value != nil && canonicalConfirmationUUID(*value)
}

func validPublishedConfirmationHTTPCounts(counts *CatalogPublishedImportConfirmationCounts) bool {
	if counts == nil {
		return true
	}
	for _, count := range []*int32{
		counts.ApprovedRows, counts.CreatedProducts, counts.UpdatedListings,
		counts.UpdatedStock, counts.ExpectedPublishedListings,
		counts.ExpectedPublishedStock, counts.ObservedCurrentListings,
		counts.ObservedCurrentStock, counts.StockRebaseExceptions,
	} {
		if count != nil && *count < 0 {
			return false
		}
	}
	return true
}

func publishedConfirmationHTTPOnlyApprovedRows(counts *CatalogPublishedImportConfirmationCounts) bool {
	return counts != nil && counts.ApprovedRows != nil &&
		counts.CreatedProducts == nil && counts.UpdatedListings == nil &&
		counts.UpdatedStock == nil && counts.ExpectedPublishedListings == nil &&
		counts.ExpectedPublishedStock == nil && counts.ObservedCurrentListings == nil &&
		counts.ObservedCurrentStock == nil && counts.StockRebaseExceptions == nil
}

func publishedConfirmationHTTPCompleteCounts(counts *CatalogPublishedImportConfirmationCounts) bool {
	return counts != nil && counts.ApprovedRows != nil &&
		counts.CreatedProducts != nil && counts.UpdatedListings != nil &&
		counts.UpdatedStock != nil && counts.ExpectedPublishedListings != nil &&
		counts.ExpectedPublishedStock != nil && counts.ObservedCurrentListings != nil &&
		counts.ObservedCurrentStock != nil && counts.StockRebaseExceptions != nil
}

func publishedConfirmationProblem(err error) string {
	switch {
	case errors.Is(err, ErrPublishedConfirmationNotFound):
		return "object.not_found"
	case errors.Is(err, ErrPublishedConfirmationFeatureDisabled):
		return "catalog.feature_disabled"
	case strings.TrimSpace(err.Error()) == "request.validation_failed":
		return "request.validation_failed"
	case errors.Is(err, ErrPublishedConfirmationDependency):
		return "system.dependency_unready"
	default:
		return "system.dependency_unready"
	}
}

func publishedConfirmationScopeProblem(err error) string {
	if strings.Contains(err.Error(), "tenant.required") || strings.Contains(err.Error(), "tenant.context_ambiguous") {
		return "object.not_found"
	}
	return "request.validation_failed"
}

func requestIDFromPublishedConfirmationRequest(r *http.Request) string {
	if r == nil {
		return ""
	}
	return strings.TrimSpace(r.Header.Get(api.RequestIDHeader))
}

func publishedConfirmationPathRunID(path string) string {
	const prefix = "/v1/operator/imports/"
	const suffix = "/published-confirmation"
	if !strings.HasPrefix(path, prefix) || !strings.HasSuffix(path, suffix) {
		return ""
	}
	return strings.TrimSuffix(strings.TrimPrefix(path, prefix), suffix)
}

func writePublishedConfirmationProblem(w http.ResponseWriter, requestID, code string) {
	problem := api.NewProblem(code, requestID, nil, nil)
	apiversioning.ApplyProblemHeaders(w.Header(), requestID)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}
