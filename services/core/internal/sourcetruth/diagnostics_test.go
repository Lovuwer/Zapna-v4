package sourcetruth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/audit"
)

const (
	testDiagnosticsCaseID = "33333333-3333-4333-8333-333333333333"
	testDiagnosticsActor  = "44444444-4444-4444-8444-444444444444"
)

func TestDiagnosticsDeniesFlagOffMissingCaseAndWrongScope(t *testing.T) {
	reader := &recordingSupportEventReader{}
	request := validDiagnosticsRequest()
	request.Flags.DiagnosticsEnabled = false
	if _, err := BuildDiagnostics(context.Background(), reader, request); !errors.Is(err, ErrDiagnosticsDisabled) {
		t.Fatalf("disabled diagnostics error = %v, want ErrDiagnosticsDisabled", err)
	}

	if _, err := BuildDiagnostics(context.Background(), nil, request); !errors.Is(err, ErrDiagnosticsDisabled) {
		t.Fatalf("disabled diagnostics with no reader error = %v, want ErrDiagnosticsDisabled", err)
	}

	request = validDiagnosticsRequest()
	request.SupportCaseID = ""
	if _, err := BuildDiagnostics(context.Background(), reader, request); err == nil {
		t.Fatalf("BuildDiagnostics accepted missing support case")
	}

	request = validDiagnosticsRequest()
	request.SupportCaseOutletID = "55555555-5555-4555-8555-555555555555"
	if _, err := BuildDiagnostics(context.Background(), reader, request); err == nil {
		t.Fatalf("BuildDiagnostics accepted mismatched support case outlet")
	}
}

func TestDiagnosticsAllowsReadOnlyWhenSnapshotUnavailable(t *testing.T) {
	reader := &recordingSupportEventReader{}
	request := validDiagnosticsRequest()
	request.Flags.SnapshotAvailable = false

	if _, err := BuildDiagnostics(context.Background(), reader, request); err != nil {
		t.Fatalf("BuildDiagnostics returned error for read-only diagnostics while snapshot unavailable: %v", err)
	}
	if reader.filter.ActorID != testDiagnosticsActor {
		t.Fatalf("support event filter actor_id = %q, want %q", reader.filter.ActorID, testDiagnosticsActor)
	}
}

func TestDiagnosticsReturnsBoundedPrivacySafeSummary(t *testing.T) {
	now := time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC)
	reader := &recordingSupportEventReader{events: []GuardrailEvent{
		{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2029, GuardrailCode: GuardrailSourceFileNotCheckoutAuthority, Result: CheckResultBlocked, SafeRef: "upload:batch-001", CreatedAt: now.Add(-2 * time.Minute)},
		{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, GuardrailCode: GuardrailPublishedCatalogRequiredCheckout, Result: CheckResultPassed, SafeRef: "listing:listing-001", CreatedAt: now.Add(-time.Minute)},
		{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2035, GuardrailCode: GuardrailAINotPublishAuthority, Result: CheckResultBlocked, SafeRef: "mapping_run:map-001", CreatedAt: now},
	}}
	request := validDiagnosticsRequest()
	request.Now = now
	request.Flags.ImportEmergencyPause = true

	summary, err := BuildDiagnostics(context.Background(), reader, request)
	if err != nil {
		t.Fatalf("BuildDiagnostics returned error: %v", err)
	}
	if reader.filter.SupportCaseID != testDiagnosticsCaseID ||
		reader.filter.SupportCaseStoreID != testCheckStoreID ||
		reader.filter.SupportCaseOutletID != testCheckOutletID ||
		reader.filter.ActorID != testDiagnosticsActor ||
		reader.filter.Limit <= 0 {
		t.Fatalf("support event filter = %#v", reader.filter)
	}
	if summary.StoreID != testCheckStoreID || summary.OutletID != testCheckOutletID {
		t.Fatalf("scope = store:%s outlet:%s", summary.StoreID, summary.OutletID)
	}
	if summary.PauseStatus != DiagnosticsPauseActive || summary.DerivedAuthorityState != AuthorityStateImportPaused {
		t.Fatalf("pause/state = %s/%s", summary.PauseStatus, summary.DerivedAuthorityState)
	}
	if len(summary.EventCounts) != 3 || len(summary.LatestSafeRefs) != 3 || len(summary.NextActions) == 0 {
		t.Fatalf("summary missing counts/refs/actions: %#v", summary)
	}
	body, err := json.Marshal(summary)
	if err != nil {
		t.Fatalf("marshal summary: %v", err)
	}
	for _, forbidden := range []string{"customer@example.com", "9876543210", "raw_row", "raw prompt", "provider_payload", "signed_url", "object_key", "pay_"} {
		if strings.Contains(strings.ToLower(string(body)), strings.ToLower(forbidden)) {
			t.Fatalf("diagnostics leaked forbidden fragment %q in %s", forbidden, string(body))
		}
	}
}

func TestDiagnosticsDerivesIntermediateAuthorityStateFromRecentEvents(t *testing.T) {
	now := time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name  string
		event GuardrailEvent
		want  AuthorityState
	}{
		{
			name:  "uploaded source evidence",
			event: GuardrailEvent{SourceSpec: SourceSpecV2029, GuardrailCode: GuardrailSourceFileNotCheckoutAuthority, Result: CheckResultBlocked, SafeRef: "upload:batch-001", CreatedAt: now},
			want:  AuthorityStateSourceEvidenceUploaded,
		},
		{
			name:  "staged source evidence",
			event: GuardrailEvent{SourceSpec: SourceSpecV2033, GuardrailCode: GuardrailStagedRowNotCheckoutAuthority, Result: CheckResultBlocked, SafeRef: "parse_run:parse-001", CreatedAt: now},
			want:  AuthorityStateSourceEvidenceStaged,
		},
		{
			name:  "mapping suggested",
			event: GuardrailEvent{SourceSpec: SourceSpecV2035, GuardrailCode: GuardrailAINotPublishAuthority, Result: CheckResultBlocked, SafeRef: "mapping_run:map-001", CreatedAt: now},
			want:  AuthorityStateMappingSuggested,
		},
		{
			name:  "approval pending",
			event: GuardrailEvent{SourceSpec: SourceSpecV2025, GuardrailCode: GuardrailApprovalRequiredBeforeApply, Result: CheckResultBlocked, SafeRef: "import_run:import-001", CreatedAt: now},
			want:  AuthorityStatePublishReviewPending,
		},
		{
			name:  "approval present not applied",
			event: GuardrailEvent{SourceSpec: SourceSpecV2025, GuardrailCode: GuardrailApprovalRequiredBeforeApply, Result: CheckResultPassed, SafeRef: "import_run:import-001", CreatedAt: now},
			want:  AuthorityStatePublishApprovedNotApply,
		},
		{
			name:  "published authority",
			event: GuardrailEvent{SourceSpec: SourceSpecV2024, GuardrailCode: GuardrailPublishedCatalogRequiredCheckout, Result: CheckResultPassed, SafeRef: "listing:listing-001", CreatedAt: now},
			want:  AuthorityStateZapnaPublishedAuthority,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := validDiagnosticsRequest()
			request.Now = now
			reader := &recordingSupportEventReader{events: []GuardrailEvent{
				{SourceSpec: SourceSpecV2024, GuardrailCode: GuardrailPublishedCatalogRequiredCheckout, Result: CheckResultPassed, SafeRef: "listing:old", CreatedAt: now.Add(-time.Hour)},
				test.event,
			}}

			summary, err := BuildDiagnostics(context.Background(), reader, request)
			if err != nil {
				t.Fatalf("BuildDiagnostics returned error: %v", err)
			}
			if summary.DerivedAuthorityState != test.want {
				t.Fatalf("derived state = %s, want %s; summary=%#v", summary.DerivedAuthorityState, test.want, summary)
			}
		})
	}
}

func TestDiagnosticsDerivesCurrentAuthorityStateBeyondRecentCountsAndIgnoresWarnings(t *testing.T) {
	now := time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC)
	reader := &recordingSupportEventReader{
		events: []GuardrailEvent{
			{SourceSpec: SourceSpecV2024, GuardrailCode: GuardrailPhase2POSNotPhase1Blocker, Result: CheckResultWarned, SafeRef: "listing:phase2-pos-check", CreatedAt: now},
		},
		authorityEvent: GuardrailEvent{SourceSpec: SourceSpecV2024, GuardrailCode: GuardrailPublishedCatalogRequiredCheckout, Result: CheckResultPassed, SafeRef: "listing:listing-001", CreatedAt: now.Add(-30 * 24 * time.Hour)},
		authorityOK:    true,
	}
	request := validDiagnosticsRequest()
	request.Now = now

	summary, err := BuildDiagnostics(context.Background(), reader, request)
	if err != nil {
		t.Fatalf("BuildDiagnostics returned error: %v", err)
	}
	if summary.DerivedAuthorityState != AuthorityStateZapnaPublishedAuthority {
		t.Fatalf("derived state = %s, want %s; summary=%#v", summary.DerivedAuthorityState, AuthorityStateZapnaPublishedAuthority, summary)
	}
	if len(summary.EventCounts) != 1 || summary.EventCounts[0].GuardrailCode != GuardrailPhase2POSNotPhase1Blocker {
		t.Fatalf("recent event counts were not limited to recent diagnostics events: %#v", summary.EventCounts)
	}
	if reader.authorityFilter.Limit != 1 || !reader.authorityFilter.Before.Equal(now.UTC().Add(time.Second)) {
		t.Fatalf("authority filter = %#v, want single latest event before now+1s", reader.authorityFilter)
	}
}

func TestDiagnosticsCapsEventCountsToAPIContract(t *testing.T) {
	now := time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC)
	events := make([]GuardrailEvent, 0, 40)
	results := []CheckResultKind{CheckResultPassed, CheckResultBlocked, CheckResultWarned}
	for _, sourceSpec := range SourceSpecs() {
		for _, guardrailCode := range GuardrailCodes() {
			for _, result := range results {
				events = append(events, GuardrailEvent{SourceSpec: sourceSpec, GuardrailCode: guardrailCode, Result: result, SafeRef: "listing:listing-001", CreatedAt: now})
				if len(events) == 40 {
					break
				}
			}
			if len(events) == 40 {
				break
			}
		}
		if len(events) == 40 {
			break
		}
	}
	reader := &recordingSupportEventReader{events: events}
	request := validDiagnosticsRequest()
	request.Now = now

	summary, err := BuildDiagnostics(context.Background(), reader, request)
	if err != nil {
		t.Fatalf("BuildDiagnostics returned error: %v", err)
	}
	if len(summary.EventCounts) != 32 {
		t.Fatalf("event counts = %d, want OpenAPI maxItems cap 32", len(summary.EventCounts))
	}
}

func TestDiagnosticsCapsPerBucketEventCountToAPIContract(t *testing.T) {
	now := time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC)
	events := make([]GuardrailEvent, 0, 125)
	for range 125 {
		events = append(events, GuardrailEvent{
			SourceSpec:    SourceSpecV2024,
			GuardrailCode: GuardrailPublishedCatalogRequiredCheckout,
			Result:        CheckResultPassed,
			SafeRef:       "listing:listing-001",
			CreatedAt:     now,
		})
	}
	reader := &recordingSupportEventReader{events: events}
	request := validDiagnosticsRequest()
	request.Now = now

	summary, err := BuildDiagnostics(context.Background(), reader, request)
	if err != nil {
		t.Fatalf("BuildDiagnostics returned error: %v", err)
	}
	if len(summary.EventCounts) != 1 {
		t.Fatalf("event count buckets = %d, want 1: %#v", len(summary.EventCounts), summary.EventCounts)
	}
	if summary.EventCounts[0].Count != 100 {
		t.Fatalf("event count = %d, want OpenAPI maximum cap 100", summary.EventCounts[0].Count)
	}
}

func TestDiagnosticsReadAuditUsesSafeCaseReferenceAndBoundedCounts(t *testing.T) {
	writer := &audit.MemoryWriter{}
	summary := DiagnosticsResponse{
		StoreID:               testCheckStoreID,
		OutletID:              testCheckOutletID,
		DerivedAuthorityState: AuthorityStateImportPaused,
		PauseStatus:           DiagnosticsPauseActive,
		EventCounts: []DiagnosticsEventCount{
			{GuardrailCode: GuardrailSourceFileNotCheckoutAuthority, Result: CheckResultBlocked, Count: 2},
		},
		LatestSafeRefs: []string{"upload:batch-001"},
	}
	err := WriteDiagnosticsReadAudit(context.Background(), writer, DiagnosticsAuditInput{
		RequestID:     testDiagnosticsCaseID,
		ActorID:       testDiagnosticsActor,
		StoreID:       testCheckStoreID,
		OutletID:      testCheckOutletID,
		SupportCaseID: testDiagnosticsCaseID,
		Summary:       summary,
		CreatedAt:     time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("WriteDiagnosticsReadAudit returned error: %v", err)
	}
	if len(writer.Entries) != 1 {
		t.Fatalf("audit entries = %d, want 1", len(writer.Entries))
	}
	entry := writer.Entries[0]
	if entry.Action != "source_truth.diagnostics.read" ||
		entry.Capability != CapabilitySourceTruthDiagnosticsRead ||
		entry.TargetID != "case:33333333-3333-4333-8333-333333333333" ||
		entry.Decision != "allow" {
		t.Fatalf("audit entry = %#v", entry)
	}
	body, _ := json.Marshal(entry.SafeNew)
	if strings.Contains(string(body), testCheckStoreID) || strings.Contains(string(body), "customer@example.com") {
		t.Fatalf("audit safe_new leaked raw scoped/customer data: %s", string(body))
	}
}

func TestDiagnosticsHTTPHandlerIsReadOnlyCaseBoundAndAudited(t *testing.T) {
	now := time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC)
	reader := &recordingSupportEventReader{events: []GuardrailEvent{
		{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, GuardrailCode: GuardrailPublishedCatalogRequiredCheckout, Result: CheckResultPassed, SafeRef: "listing:listing-001", CreatedAt: now},
	}}
	writer := &audit.MemoryWriter{}
	handler := NewDiagnosticsHTTPHandler(func() time.Time { return now }, reader, writer, SourceTruthFlags{
		SnapshotAvailable:  true,
		DiagnosticsEnabled: true,
	})
	request := httptest.NewRequest(http.MethodGet, "/v1/support/source-truth/diagnostics/"+testCheckStoreID+"/"+testCheckOutletID+"?case_id="+testDiagnosticsCaseID, nil)
	request.Header.Set("X-Request-ID", "55555555-5555-4555-8555-555555555555")
	request.Header.Set(DiagnosticsActorIDHeader, testDiagnosticsActor)
	request = withDiagnosticsRouteParams(request, testCheckStoreID, testCheckOutletID)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", response.Code, response.Body.String())
	}
	var envelope DiagnosticsEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("diagnostics response is not JSON envelope: %v; body=%s", err, response.Body.String())
	}
	if envelope.Data.StoreID != testCheckStoreID || len(envelope.Data.LatestSafeRefs) != 1 {
		t.Fatalf("envelope = %#v", envelope)
	}
	if len(writer.Entries) != 1 {
		t.Fatalf("audit entries = %d, want 1", len(writer.Entries))
	}
}

func validDiagnosticsRequest() DiagnosticsRequest {
	return DiagnosticsRequest{
		StoreID:             testCheckStoreID,
		OutletID:            testCheckOutletID,
		SupportCaseID:       testDiagnosticsCaseID,
		SupportCaseStoreID:  testCheckStoreID,
		SupportCaseOutletID: testCheckOutletID,
		RequestID:           "55555555-5555-4555-8555-555555555555",
		ActorID:             testDiagnosticsActor,
		Flags: SourceTruthFlags{
			SnapshotAvailable:  true,
			DiagnosticsEnabled: true,
		},
		Now: time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC),
	}
}

type recordingSupportEventReader struct {
	events          []GuardrailEvent
	authorityEvent  GuardrailEvent
	authorityOK     bool
	filter          GuardrailEventListFilter
	authorityFilter GuardrailEventListFilter
	err             error
	authorityErr    error
}

func (r *recordingSupportEventReader) ListSupportEvents(_ context.Context, filter GuardrailEventListFilter) ([]GuardrailEvent, error) {
	r.filter = filter
	return r.events, r.err
}

func (r *recordingSupportEventReader) LatestSupportAuthorityEvent(_ context.Context, filter GuardrailEventListFilter) (GuardrailEvent, bool, error) {
	r.authorityFilter = filter
	if !r.authorityOK && r.authorityErr == nil {
		event, ok := latestDiagnosticsAuthorityEvent(r.events)
		return event, ok, nil
	}
	return r.authorityEvent, r.authorityOK, r.authorityErr
}

func withDiagnosticsRouteParams(r *http.Request, storeID string, outletID string) *http.Request {
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("store_id", storeID)
	routeContext.URLParams.Add("outlet_id", outletID)
	return r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, routeContext))
}
