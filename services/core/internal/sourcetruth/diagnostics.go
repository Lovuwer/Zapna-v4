package sourcetruth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/apiversioning"
	"github.com/zapna/core/internal/audit"
)

const (
	CapabilitySourceTruthDiagnosticsRead = "source_truth.diagnostics.read"
	DiagnosticsActorIDHeader             = "X-Zapna-Actor-ID"
	DiagnosticsSupportCaseIDHeader       = "X-Zapna-Support-Case-ID"
	DiagnosticsSupportCaseStoreHeader    = "X-Zapna-Support-Case-Store-ID"
	DiagnosticsSupportCaseOutletHeader   = "X-Zapna-Support-Case-Outlet-ID"

	DiagnosticsPauseActive   = "active"
	DiagnosticsPauseInactive = "inactive"

	diagnosticsEventCountsLimit = 32
	diagnosticsEventCountLimit  = 100
)

var (
	ErrDiagnosticsDisabled    = errors.New("source truth diagnostics disabled")
	ErrDiagnosticsUnavailable = errors.New("source truth diagnostics unavailable")
)

type GuardrailSupportEventReader interface {
	ListSupportEvents(context.Context, GuardrailEventListFilter) ([]GuardrailEvent, error)
}

type GuardrailSupportAuthorityEventReader interface {
	LatestSupportAuthorityEvent(context.Context, GuardrailEventListFilter) (GuardrailEvent, bool, error)
}

type DiagnosticsRequest struct {
	StoreID             string
	OutletID            string
	SupportCaseID       string
	SupportCaseStoreID  string
	SupportCaseOutletID string
	RequestID           string
	ActorID             string
	Flags               SourceTruthFlags
	Now                 time.Time
	Limit               int32
}

type DiagnosticsResponse struct {
	StoreID               string                  `json:"store_id"`
	OutletID              string                  `json:"outlet_id"`
	DerivedAuthorityState AuthorityState          `json:"derived_authority_state"`
	EventCounts           []DiagnosticsEventCount `json:"event_counts"`
	LatestSafeRefs        []string                `json:"latest_safe_refs"`
	PauseStatus           string                  `json:"pause_status"`
	NextActions           []string                `json:"next_actions"`
}

type DiagnosticsEventCount struct {
	GuardrailCode GuardrailCode   `json:"guardrail_code"`
	Result        CheckResultKind `json:"result"`
	SourceSpec    SourceSpec      `json:"source_spec"`
	Count         int             `json:"count"`
}

type DiagnosticsEnvelope struct {
	Data DiagnosticsResponse `json:"data"`
	Meta api.ResponseMeta    `json:"meta"`
}

type DiagnosticsAuditInput struct {
	RequestID     string
	ActorID       string
	StoreID       string
	OutletID      string
	SupportCaseID string
	Summary       DiagnosticsResponse
	CreatedAt     time.Time
}

func BuildDiagnostics(ctx context.Context, reader GuardrailSupportEventReader, request DiagnosticsRequest) (DiagnosticsResponse, error) {
	if err := validateDiagnosticsRequest(request); err != nil {
		return DiagnosticsResponse{}, err
	}
	if reader == nil {
		return DiagnosticsResponse{}, ErrDiagnosticsUnavailable
	}
	now := request.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	limit := request.Limit
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	events, err := reader.ListSupportEvents(ctx, GuardrailEventListFilter{
		StoreID:             strings.TrimSpace(request.StoreID),
		OutletID:            strings.TrimSpace(request.OutletID),
		SupportCaseID:       strings.TrimSpace(request.SupportCaseID),
		SupportCaseStoreID:  strings.TrimSpace(request.SupportCaseStoreID),
		SupportCaseOutletID: strings.TrimSpace(request.SupportCaseOutletID),
		RequestID:           strings.TrimSpace(request.RequestID),
		ActorID:             strings.TrimSpace(request.ActorID),
		Since:               now.UTC().Add(-24 * time.Hour),
		Before:              now.UTC().Add(time.Second),
		Limit:               limit,
	})
	if err != nil {
		return DiagnosticsResponse{}, err
	}
	authorityEvents := events
	if authorityReader, ok := reader.(GuardrailSupportAuthorityEventReader); ok {
		event, found, err := authorityReader.LatestSupportAuthorityEvent(ctx, GuardrailEventListFilter{
			StoreID:             strings.TrimSpace(request.StoreID),
			OutletID:            strings.TrimSpace(request.OutletID),
			SupportCaseID:       strings.TrimSpace(request.SupportCaseID),
			SupportCaseStoreID:  strings.TrimSpace(request.SupportCaseStoreID),
			SupportCaseOutletID: strings.TrimSpace(request.SupportCaseOutletID),
			RequestID:           strings.TrimSpace(request.RequestID),
			ActorID:             strings.TrimSpace(request.ActorID),
			Before:              now.UTC().Add(time.Second),
			Limit:               1,
		})
		if err != nil {
			return DiagnosticsResponse{}, err
		}
		if found {
			authorityEvents = []GuardrailEvent{event}
		} else {
			authorityEvents = nil
		}
	}
	return diagnosticsSummary(request, events, authorityEvents), nil
}

func validateDiagnosticsRequest(request DiagnosticsRequest) error {
	if !request.Flags.DiagnosticsEnabled {
		return ErrDiagnosticsDisabled
	}
	for _, required := range []struct {
		field string
		value string
	}{
		{field: "store_id", value: request.StoreID},
		{field: "outlet_id", value: request.OutletID},
		{field: "support_case_id", value: request.SupportCaseID},
		{field: "support_case_store_id", value: request.SupportCaseStoreID},
		{field: "support_case_outlet_id", value: request.SupportCaseOutletID},
		{field: "request_id", value: request.RequestID},
		{field: "actor_id", value: request.ActorID},
	} {
		if !uuidPattern.MatchString(strings.TrimSpace(required.value)) {
			return ValidationError{Field: required.field, Message: required.field + " must be a UUID"}
		}
	}
	if strings.TrimSpace(request.StoreID) != strings.TrimSpace(request.SupportCaseStoreID) {
		return ValidationError{Field: "support_case_store_id", Message: "support case store scope must match requested store"}
	}
	if strings.TrimSpace(request.OutletID) != strings.TrimSpace(request.SupportCaseOutletID) {
		return ValidationError{Field: "support_case_outlet_id", Message: "support case outlet scope must match requested outlet"}
	}
	return nil
}

func diagnosticsSummary(request DiagnosticsRequest, events []GuardrailEvent, authorityEvents []GuardrailEvent) DiagnosticsResponse {
	countsByKey := make(map[string]DiagnosticsEventCount)
	latest := make([]GuardrailEvent, 0, len(events))
	hasBlocked := false
	for _, event := range events {
		key := string(event.GuardrailCode) + "\x00" + string(event.Result) + "\x00" + string(event.SourceSpec)
		count := countsByKey[key]
		if count.GuardrailCode == "" {
			count = DiagnosticsEventCount{GuardrailCode: event.GuardrailCode, Result: event.Result, SourceSpec: event.SourceSpec}
		}
		if count.Count < diagnosticsEventCountLimit {
			count.Count++
		}
		countsByKey[key] = count
		if event.Result == CheckResultBlocked {
			hasBlocked = true
		}
		if strings.TrimSpace(event.SafeRef) != "" {
			latest = append(latest, event)
		}
	}
	counts := make([]DiagnosticsEventCount, 0, len(countsByKey))
	for _, count := range countsByKey {
		counts = append(counts, count)
	}
	sort.Slice(counts, func(i, j int) bool {
		left := string(counts[i].GuardrailCode) + string(counts[i].Result) + string(counts[i].SourceSpec)
		right := string(counts[j].GuardrailCode) + string(counts[j].Result) + string(counts[j].SourceSpec)
		return left < right
	})
	if len(counts) > diagnosticsEventCountsLimit {
		counts = counts[:diagnosticsEventCountsLimit]
	}
	sort.Slice(latest, func(i, j int) bool {
		return latest[i].CreatedAt.After(latest[j].CreatedAt)
	})
	pauseStatus := DiagnosticsPauseInactive
	derived := deriveDiagnosticsAuthorityState(request, authorityEvents)
	if request.Flags.ImportEmergencyPause {
		pauseStatus = DiagnosticsPauseActive
	}

	return DiagnosticsResponse{
		StoreID:               strings.TrimSpace(request.StoreID),
		OutletID:              strings.TrimSpace(request.OutletID),
		DerivedAuthorityState: derived,
		EventCounts:           counts,
		LatestSafeRefs:        latestSafeRefs(latest, 10),
		PauseStatus:           pauseStatus,
		NextActions:           diagnosticsNextActions(request.Flags.ImportEmergencyPause, hasBlocked),
	}
}

func deriveDiagnosticsAuthorityState(request DiagnosticsRequest, events []GuardrailEvent) AuthorityState {
	if request.Flags.ImportEmergencyPause {
		return AuthorityStateImportPaused
	}
	latestEvent, ok := latestDiagnosticsAuthorityEvent(events)
	if !ok {
		return AuthorityStatePublishReviewPending
	}
	switch latestEvent.SourceSpec {
	case SourceSpecV2029:
		return AuthorityStateSourceEvidenceUploaded
	case SourceSpecV2033:
		return AuthorityStateSourceEvidenceStaged
	case SourceSpecV2035:
		return AuthorityStateMappingSuggested
	case SourceSpecV2025:
		if latestEvent.GuardrailCode == GuardrailApprovalRequiredBeforeApply && latestEvent.Result == CheckResultPassed {
			return AuthorityStatePublishApprovedNotApply
		}
		return AuthorityStatePublishReviewPending
	case SourceSpecV2024:
		if latestEvent.GuardrailCode == GuardrailPublishedCatalogRequiredCheckout && latestEvent.Result == CheckResultPassed {
			return AuthorityStateZapnaPublishedAuthority
		}
		return AuthorityStatePublishReviewPending
	default:
		return AuthorityStatePublishReviewPending
	}
}

func latestDiagnosticsAuthorityEvent(events []GuardrailEvent) (GuardrailEvent, bool) {
	var latest GuardrailEvent
	found := false
	for _, event := range events {
		if !diagnosticsAuthorityEventChangesState(event) {
			continue
		}
		if !found || event.CreatedAt.After(latest.CreatedAt) {
			latest = event
			found = true
		}
	}
	return latest, found
}

func diagnosticsAuthorityEventChangesState(event GuardrailEvent) bool {
	switch event.SourceSpec {
	case SourceSpecV2029, SourceSpecV2033, SourceSpecV2035:
		return true
	case SourceSpecV2025:
		return event.GuardrailCode == GuardrailApprovalRequiredBeforeApply
	case SourceSpecV2024:
		return event.GuardrailCode == GuardrailPublishedCatalogRequiredCheckout && event.Result == CheckResultPassed
	default:
		return false
	}
}

func latestSafeRefs(events []GuardrailEvent, limit int) []string {
	seen := make(map[string]struct{})
	refs := make([]string, 0, limit)
	for _, event := range events {
		safeRef := strings.TrimSpace(event.SafeRef)
		if safeRef == "" {
			continue
		}
		if _, ok := seen[safeRef]; ok {
			continue
		}
		seen[safeRef] = struct{}{}
		refs = append(refs, safeRef)
		if len(refs) == limit {
			break
		}
	}
	return refs
}

func diagnosticsNextActions(paused bool, hasBlocked bool) []string {
	if paused {
		return []string{"pause_active_review_existing_events", "keep_published_checkout_authority", "use_repair_path_after_case_review"}
	}
	if hasBlocked {
		return []string{"review_blocked_guardrail_evidence", "keep_pending_imports_invisible", "confirm_v2_025_approval_before_apply"}
	}
	return []string{"continue_guarded_import_flow", "confirm_published_catalog_for_checkout"}
}

func WriteDiagnosticsReadAudit(ctx context.Context, writer audit.Writer, input DiagnosticsAuditInput) error {
	createdAt := input.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	safeNew := map[string]any{
		"case_ref":                "case:" + strings.TrimSpace(input.SupportCaseID),
		"derived_authority_state": string(input.Summary.DerivedAuthorityState),
		"pause_status":            input.Summary.PauseStatus,
		"event_count_total":       boundedEventCountTotal(input.Summary.EventCounts),
		"blocked_count":           boundedEventCountByResult(input.Summary.EventCounts, CheckResultBlocked),
		"count_buckets":           boundedCountBuckets(input.Summary.EventCounts),
	}
	entry := audit.Entry{
		TenantID:       strings.TrimSpace(input.StoreID),
		RequestID:      strings.TrimSpace(input.RequestID),
		ActorType:      "support",
		ActorID:        strings.TrimSpace(input.ActorID),
		Capability:     CapabilitySourceTruthDiagnosticsRead,
		Action:         "source_truth.diagnostics.read",
		TargetType:     "source_truth_diagnostics",
		TargetID:       "case:" + strings.TrimSpace(input.SupportCaseID),
		Decision:       "allow",
		Reason:         "case_bound_support_read",
		SafeNew:        safeNew,
		RetentionClass: audit.RetentionClassSecurity,
		CreatedAt:      createdAt,
		OperationID:    "getSourceTruthDiagnostics",
	}
	return audit.RequiredWrite(ctx, writer, entry)
}

func boundedEventCountTotal(counts []DiagnosticsEventCount) int {
	total := 0
	for _, count := range counts {
		total += count.Count
	}
	if total > 100 {
		return 100
	}
	return total
}

func boundedEventCountByResult(counts []DiagnosticsEventCount, result CheckResultKind) int {
	total := 0
	for _, count := range counts {
		if count.Result == result {
			total += count.Count
		}
	}
	if total > 100 {
		return 100
	}
	return total
}

func boundedCountBuckets(counts []DiagnosticsEventCount) []map[string]any {
	buckets := make([]map[string]any, 0, len(counts))
	for _, count := range counts {
		value := count.Count
		if value > 100 {
			value = 100
		}
		buckets = append(buckets, map[string]any{
			"guardrail_code": string(count.GuardrailCode),
			"result":         string(count.Result),
			"source_spec":    string(count.SourceSpec),
			"count":          value,
		})
	}
	return buckets
}

func NewDiagnosticsHTTPHandler(now func() time.Time, reader GuardrailSupportEventReader, auditWriter audit.Writer, flags SourceTruthFlags) http.HandlerFunc {
	return NewDiagnosticsHTTPHandlerWithActor(now, reader, auditWriter, flags, nil)
}

func NewDiagnosticsHTTPHandlerWithActor(now func() time.Time, reader GuardrailSupportEventReader, auditWriter audit.Writer, flags SourceTruthFlags, actorResolver CheckActorResolver) http.HandlerFunc {
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return func(w http.ResponseWriter, r *http.Request) {
		requestID, _ := api.ResolveRequestID(r.Header.Get(api.RequestIDHeader))
		w.Header().Set(api.RequestIDHeader, requestID)

		storeID := strings.TrimSpace(chi.URLParam(r, "store_id"))
		outletID := strings.TrimSpace(chi.URLParam(r, "outlet_id"))
		supportCaseID := firstNonEmpty(r.URL.Query().Get("case_id"), r.Header.Get(DiagnosticsSupportCaseIDHeader))
		supportCaseStoreID := firstNonEmpty(r.Header.Get(DiagnosticsSupportCaseStoreHeader), storeID)
		supportCaseOutletID := firstNonEmpty(r.Header.Get(DiagnosticsSupportCaseOutletHeader), outletID)
		actorID := strings.TrimSpace(r.Header.Get(DiagnosticsActorIDHeader))
		if actorResolver != nil {
			actorID = strings.TrimSpace(actorResolver(r))
		}

		summary, err := BuildDiagnostics(r.Context(), reader, DiagnosticsRequest{
			StoreID:             storeID,
			OutletID:            outletID,
			SupportCaseID:       supportCaseID,
			SupportCaseStoreID:  supportCaseStoreID,
			SupportCaseOutletID: supportCaseOutletID,
			RequestID:           requestID,
			ActorID:             actorID,
			Flags:               flags,
			Now:                 now(),
		})
		if err != nil {
			writeDiagnosticsProblem(w, requestID, diagnosticsProblemCode(err), diagnosticsProblemFields(err))
			return
		}
		if err := WriteDiagnosticsReadAudit(r.Context(), auditWriter, DiagnosticsAuditInput{
			RequestID:     requestID,
			ActorID:       actorID,
			StoreID:       storeID,
			OutletID:      outletID,
			SupportCaseID: supportCaseID,
			Summary:       summary,
			CreatedAt:     now().UTC(),
		}); err != nil {
			writeDiagnosticsProblem(w, requestID, "audit.write_unavailable", nil)
			return
		}
		recordSourceTruthDiagnosticsMetrics("passed", flags)

		apiversioning.ApplyJSONHeaders(w.Header(), apiversioning.VersionHeaderContext{
			RequestID:     requestID,
			APIVersion:    apiversioning.DefaultAPIVersion,
			SchemaVersion: apiversioning.DefaultSchemaVersion,
		})
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(DiagnosticsEnvelope{
			Data: summary,
			Meta: api.ResponseMeta{
				RequestID:     requestID,
				ServedAt:      now().UTC().Format("2006-01-02T15:04:05.000Z"),
				APIVersion:    apiversioning.DefaultAPIVersion,
				SchemaVersion: apiversioning.DefaultSchemaVersion,
			},
		})
	}
}

func diagnosticsProblemCode(err error) string {
	switch {
	case errors.Is(err, ErrDiagnosticsDisabled):
		return "source_truth.diagnostics.disabled"
	case errors.Is(err, ErrDiagnosticsUnavailable), errors.Is(err, ErrGuardrailEventStoreUnavailable):
		return "system.dependency_unready"
	case IsValidationError(err), errors.Is(err, ErrGuardrailEventInvalid):
		return "request.validation_failed"
	default:
		return "system.internal"
	}
}

func diagnosticsProblemFields(err error) []api.ProblemField {
	var validation ValidationError
	if errors.As(err, &validation) {
		return []api.ProblemField{{Name: validation.Field, Reason: validation.Message}}
	}
	return nil
}

func writeDiagnosticsProblem(w http.ResponseWriter, requestID string, code string, fields []api.ProblemField) {
	problem := api.NewProblem(code, requestID, fields, nil)
	apiversioning.ApplyProblemHeaders(w.Header(), requestID)
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func (r DiagnosticsResponse) String() string {
	body, err := json.Marshal(r)
	if err != nil {
		return fmt.Sprintf("%#v", struct {
			StoreID               string
			OutletID              string
			DerivedAuthorityState AuthorityState
			PauseStatus           string
		}{r.StoreID, r.OutletID, r.DerivedAuthorityState, r.PauseStatus})
	}
	return string(body)
}
