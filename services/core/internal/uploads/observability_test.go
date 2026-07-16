package uploads

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/zapna/core/internal/observability"
)

func TestUploadObservabilityRecordsBoundedHTTPAndWorkerSignals(t *testing.T) {
	observability.ResetStorefrontRuntimeTelemetryForTest()
	observability.ResetRuntimeTraceSpansForTest()
	t.Cleanup(observability.ResetStorefrontRuntimeTelemetryForTest)
	t.Cleanup(observability.ResetRuntimeTraceSpansForTest)

	recorder, err := NewUploadObservability("test")
	if err != nil {
		t.Fatalf("NewUploadObservability: %v", err)
	}
	ctx := observability.ContextWithTraceparent(context.Background(), "00-11111111111111111111111111111111-1111111111111111-01")
	recorder.RecordUploadHTTPEvent(ctx, UploadHTTPEvent{
		Operation: UploadOperationCreate, Kind: KindStockSheet, Result: UploadResultAccepted,
		ProblemCode: "none", RequestID: "11111111-1111-4111-8111-111111111111",
	})
	recorder.RecordUploadHTTPEvent(ctx, UploadHTTPEvent{
		Operation: UploadOperationFinalize, Kind: KindStockSheet, Result: UploadResultRejected,
		ProblemCode: string(ProblemChecksumMismatch), RequestID: "11111111-1111-4111-8111-111111111111",
	})
	recorder.RecordUploadWorkerSignal(ctx, UploadWorkerSignal{
		Kind: KindProductImage, Stage: UploadWorkerStageScan, Outcome: UploadWorkerOutcomeInfected, Alert: true,
	})

	metricNames := map[string]bool{}
	for _, sample := range observability.StorefrontMetricSamples() {
		metricNames[sample.Name] = true
		for _, forbidden := range []string{"upload_id", "tenant_id", "store_id", "outlet_id", "filename", "checksum", "url"} {
			if _, exists := sample.Labels[forbidden]; exists {
				t.Fatalf("metric %s exposed forbidden label %s", sample.Name, forbidden)
			}
		}
	}
	for _, name := range []string{"upload_requests_total", "upload_finalize_rejections_total", "upload_scan_transitions_total"} {
		if !metricNames[name] {
			t.Fatalf("missing runtime metric %s: %#v", name, metricNames)
		}
	}
	traceNames := map[string]bool{}
	for _, span := range observability.RuntimeTraceSpans() {
		traceNames[span.Name] = true
		if _, exists := span.Attributes["upload_id"]; exists {
			t.Fatalf("trace %s exposed upload ID", span.Name)
		}
	}
	for _, name := range []string{"upload.create", "upload.finalize", "upload.scan"} {
		if !traceNames[name] {
			t.Fatalf("missing runtime trace %s: %#v", name, traceNames)
		}
	}
}

func TestUploadObservabilityRejectsUnknownEnvironmentAndSignalValues(t *testing.T) {
	if _, err := NewUploadObservability("tenant-controlled"); err == nil {
		t.Fatal("unbounded environment accepted")
	}
	recorder, err := NewUploadObservability("test")
	if err != nil {
		t.Fatal(err)
	}
	observability.ResetStorefrontRuntimeTelemetryForTest()
	t.Cleanup(observability.ResetStorefrontRuntimeTelemetryForTest)
	recorder.RecordUploadHTTPEvent(context.Background(), UploadHTTPEvent{
		Operation: "customer-operation", Kind: KindStockSheet, Result: UploadResultAccepted,
		ProblemCode: "none", RequestID: "11111111-1111-4111-8111-111111111111",
	})
	recorder.RecordUploadWorkerSignal(context.Background(), UploadWorkerSignal{
		Kind: "customer-kind", Stage: UploadWorkerStageScan, Outcome: UploadWorkerOutcomeClean,
	})
	if samples := observability.StorefrontMetricSamples(); len(samples) != 0 {
		t.Fatalf("invalid telemetry recorded: %#v", samples)
	}
}

func TestUploadHandlersEmitBoundedCreateAndFinalizeEvents(t *testing.T) {
	recorder := &recordingUploadHTTPEventRecorder{}
	creator := newUploadServiceForTest(t, newMemoryUploadTransactions(healthyCreateGuards()), &recordingUploadStorage{})
	createHandlers := NewHTTPHandlers(HTTPHandlerConfig{
		Creator: creator, ResolveRequest: fixedUploadRequestResolver, Observability: recorder,
	})
	createRouter := chi.NewRouter()
	createRouter.Post("/v1/uploads/stock-sheets", createHandlers.CreateStockSheet)
	body := `{"original_filename":"stock.csv","content_type":"text/csv","size_bytes":17,"sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`
	performUploadRequest(createRouter, http.MethodPost, "/v1/uploads/stock-sheets", body, false)
	performUploadRequest(createRouter, http.MethodPost, "/v1/uploads/stock-sheets", body, true)

	finalizeStore := newMemoryFinalizationStore(finalizeRequestedRecord(), healthyCreateGuards())
	finalizeHandlers := NewHTTPHandlers(HTTPHandlerConfig{
		Finalizer:      newUploadFinalizerForTest(finalizeStore, newFinalizerStorage([]byte("PK\x03\x04not-an-xlsx"))),
		ResolveRequest: fixedUploadRequestResolver,
		Observability:  recorder,
	})
	finalizeRouter := chi.NewRouter()
	finalizeRouter.Post("/v1/uploads/{upload_id}/finalize", finalizeHandlers.Finalize)
	performUploadRequest(finalizeRouter, http.MethodPost, "/v1/uploads/"+finalizeStore.record.UploadID+"/finalize", `{}`, false)

	if len(recorder.events) != 3 {
		t.Fatalf("events = %#v", recorder.events)
	}
	want := []UploadHTTPEvent{
		{Operation: UploadOperationCreate, Kind: KindStockSheet, Result: UploadResultRejected, ProblemCode: "idempotency.key_missing"},
		{Operation: UploadOperationCreate, Kind: KindStockSheet, Result: UploadResultAccepted, ProblemCode: "none"},
		{Operation: UploadOperationFinalize, Kind: KindStockSheet, Result: UploadResultRejected, ProblemCode: string(ProblemContentTypeNotAllowed)},
	}
	for index := range want {
		got := recorder.events[index]
		if got.Operation != want[index].Operation || got.Kind != want[index].Kind || got.Result != want[index].Result || got.ProblemCode != want[index].ProblemCode || got.RequestID == "" {
			t.Fatalf("event[%d] = %#v, want %#v with request ID", index, got, want[index])
		}
	}
}

type recordingUploadHTTPEventRecorder struct {
	events []UploadHTTPEvent
}

func TestUploadReadinessHandlerEmitsBoundedOutcome(t *testing.T) {
	readyAt := time.Date(2026, 7, 12, 12, 0, 0, 0, time.UTC)
	record := readyUploadRecord(KindStockSheet, readyAt)
	store := &memoryReadinessStore{record: record, guards: readinessImageGuards(true)}
	recorder := &recordingUploadHTTPEventRecorder{}
	handlers := NewReadinessHTTPHandlers(ReadinessHTTPHandlerConfig{
		Readiness: NewUploadReadinessService(store, time.Now), ResolveRequest: fixedUploadRequestResolver,
		Observability: recorder,
	})
	router := chi.NewRouter()
	router.Get("/v1/internal/uploads/{upload_id}/ready-for-parse", handlers.ReadyForParse)
	request := httptest.NewRequest(http.MethodGet, "/v1/internal/uploads/"+record.UploadID+"/ready-for-parse", nil)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusOK || len(recorder.events) != 1 {
		t.Fatalf("status/events = %d/%#v", response.Code, recorder.events)
	}
	event := recorder.events[0]
	if event.Operation != UploadOperationReadiness || event.Kind != KindStockSheet || event.Result != UploadResultReady || event.ProblemCode != "none" || event.RequestID == "" {
		t.Fatalf("event = %#v", event)
	}
}

func TestObservedUploadStorageRecordsOnlyBoundedOutcomes(t *testing.T) {
	observability.ResetStorefrontRuntimeTelemetryForTest()
	t.Cleanup(observability.ResetStorefrontRuntimeTelemetryForTest)
	telemetry, err := NewUploadObservability("test")
	if err != nil {
		t.Fatal(err)
	}
	storage := &recordingUploadStorage{signErrors: []error{ErrUploadTransferUnavailable}}
	observed, err := NewObservedUploadStorage(storage, telemetry)
	if err != nil {
		t.Fatalf("NewObservedUploadStorage: %v", err)
	}
	request := validCreateUploadCommand()
	referenceContext := pendingStorageReferenceContext(request.Creation.Scope, "11111111-1111-4111-8111-111111111111", KindStockSheet)
	sealed, err := observed.CreatePendingReference(context.Background(), referenceContext)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = observed.SignTransferTarget(context.Background(), referenceContext, sealed, uploadTransferConstraints{})
	_, _ = observed.OpenProcessedVariant(context.Background(), variantStorageReferenceContext{}, nil, 1)
	samples := observability.StorefrontMetricSamples()
	if len(samples) != 3 {
		t.Fatalf("storage metric samples = %#v", samples)
	}
	kindCounts := map[string]int{}
	for _, sample := range samples {
		if sample.Name != "upload_storage_operations_total" || len(sample.Labels) != 4 {
			t.Fatalf("storage metric sample = %#v", sample)
		}
		kindCounts[sample.Labels["kind"]]++
	}
	if kindCounts[string(KindStockSheet)] != 2 || kindCounts[string(KindProductImage)] != 1 || len(kindCounts) != 2 {
		t.Fatalf("storage metric kind counts = %#v", kindCounts)
	}
}

func TestUploadCreateGuardRecordsEmergencyPauseGauge(t *testing.T) {
	observability.ResetStorefrontRuntimeTelemetryForTest()
	t.Cleanup(observability.ResetStorefrontRuntimeTelemetryForTest)
	telemetry, err := NewUploadObservability("test")
	if err != nil {
		t.Fatal(err)
	}
	paused := healthyCreateGuards()
	paused.values[guardEmergencyPause] = true
	service := NewUploadService(UploadServiceConfig{
		Transactions: newMemoryUploadTransactions(paused), Storage: &recordingUploadStorage{}, GuardTelemetry: telemetry,
	})
	if _, err := service.Create(context.Background(), validCreateUploadCommand()); !errors.Is(err, ErrUploadGuardDisabled) {
		t.Fatalf("paused create error = %v", err)
	}
	samples := observability.StorefrontMetricSamples()
	if len(samples) != 1 || samples[0].Name != "upload_emergency_pause_active" || samples[0].Sum != 1 || len(samples[0].Labels) != 1 {
		t.Fatalf("pause gauge samples = %#v", samples)
	}
}

func (recorder *recordingUploadHTTPEventRecorder) RecordUploadHTTPEvent(_ context.Context, event UploadHTTPEvent) {
	recorder.events = append(recorder.events, event)
}
