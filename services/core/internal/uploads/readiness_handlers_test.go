package uploads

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
	"github.com/zapna/core/internal/testsupport/uploadfixture"
)

func TestUploadReadinessReturnsNarrowAuditedConsumerProjections(t *testing.T) {
	readyAt := time.Date(2026, 7, 12, 12, 0, 0, 0, time.UTC)
	stock := readyUploadRecord(KindStockSheet, readyAt)
	stockStore := &memoryReadinessStore{record: stock, guards: healthyCreateGuards()}
	stockResult, err := NewUploadReadinessService(stockStore, func() time.Time { return readyAt.Add(time.Minute) }).ReadyForParse(
		context.Background(), validFinalizeCommand().Request, stock.UploadID,
	)
	if err != nil {
		t.Fatalf("ReadyForParse: %v", err)
	}
	if stockResult.UploadID != stock.UploadID || stockResult.Scope != stock.Scope || stockResult.Kind != KindStockSheet ||
		stockResult.State != StateReady || stockResult.ReadyAt != readyAt || stockResult.ContentSHA256 != stock.ContentSHA256 {
		t.Fatalf("stock readiness = %#v", stockResult)
	}
	assertReadinessAudit(t, stockStore.audits, "upload.ready_for_parse.read", "upload.ready_for_parse.read")

	image := readyUploadRecord(KindProductImage, readyAt)
	imageStore := &memoryReadinessStore{
		record: image,
		guards: readinessImageGuards(true),
		variants: []ImageReadinessVariant{
			{Name: VariantThumbnail, Width: 160, Height: 120, SafePublicRef: "/media/thumbnail.jpg"},
			{Name: VariantListing, Width: 800, Height: 600, SafePublicRef: "/media/listing.jpg"},
			{Name: VariantDetail, Width: 1600, Height: 1200, SafePublicRef: "/media/detail.jpg"},
		},
	}
	imageResult, err := NewUploadReadinessService(imageStore, func() time.Time { return readyAt.Add(time.Minute) }).ReadyImage(
		context.Background(), validFinalizeCommand().Request, image.UploadID,
	)
	if err != nil {
		t.Fatalf("ReadyImage: %v", err)
	}
	if imageResult.UploadID != image.UploadID || imageResult.Scope != image.Scope || imageResult.ReadyAt != readyAt || len(imageResult.Variants) != 3 {
		t.Fatalf("image readiness = %#v", imageResult)
	}
	for index, name := range []VariantName{VariantThumbnail, VariantListing, VariantDetail} {
		if imageResult.Variants[index].Name != name || imageResult.Variants[index].Width <= 0 ||
			imageResult.Variants[index].Height <= 0 || imageResult.Variants[index].SafePublicRef == "" {
			t.Fatalf("image variant[%d] = %#v", index, imageResult.Variants[index])
		}
	}
	assertReadinessAudit(t, imageStore.audits, "upload.ready_image.read", "upload.ready_image.read")
}

func TestUploadReadinessAcceptsCanonicalServiceActorIdentity(t *testing.T) {
	store := &memoryReadinessStore{record: readyUploadRecord(KindStockSheet, time.Now().UTC()), guards: healthyCreateGuards()}
	request := validFinalizeCommand().Request
	request.ActorType = "service"
	request.ActorID = "service:v2-033-parser"

	if _, err := NewUploadReadinessService(store, time.Now).ReadyForParse(
		context.Background(), request, store.record.UploadID,
	); err != nil {
		t.Fatalf("ReadyForParse with canonical service actor: %v", err)
	}
}

func TestUploadReadinessFailsClosedForUnsafeKindStateScopeGuardAndAudit(t *testing.T) {
	readyAt := time.Date(2026, 7, 12, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name       string
		kind       UploadKind
		state      LifecycleState
		scan       ScanState
		process    ProcessingState
		wrongScope bool
		image      bool
		guards     GuardSnapshot
		auditFail  bool
		want       error
	}{
		{name: "parse wrong kind", kind: KindProductImage, state: StateReady, scan: ScanClean, process: ProcessingComplete, want: ErrUploadNotFound},
		{name: "image wrong kind", kind: KindStockSheet, state: StateReady, scan: ScanClean, process: ProcessingComplete, image: true, want: ErrUploadNotFound},
		{name: "scan pending", kind: KindStockSheet, state: StateScanning, scan: ScanQueued, process: ProcessingNotStarted, want: ProblemScanPending},
		{name: "quarantined", kind: KindStockSheet, state: StateQuarantined, scan: ScanInfected, process: ProcessingNotStarted, want: ProblemQuarantined},
		{name: "failed validation", kind: KindStockSheet, state: StateFailedValidation, scan: ScanFailed, process: ProcessingFailed, want: ProblemNotFinalized},
		{name: "deleted", kind: KindStockSheet, state: StateDeleted, scan: ScanClean, process: ProcessingComplete, want: ErrUploadNotFound},
		{name: "wrong scope", kind: KindStockSheet, state: StateReady, scan: ScanClean, process: ProcessingComplete, wrongScope: true, want: ErrUploadNotFound},
		{name: "public variants disabled", kind: KindProductImage, state: StateReady, scan: ScanClean, process: ProcessingComplete, image: true,
			guards: readinessImageGuards(false), want: ProblemFeatureDisabled},
		{name: "guard unavailable", kind: KindProductImage, state: StateReady, scan: ScanClean, process: ProcessingComplete, image: true, want: ErrUploadDependency},
		{name: "audit unavailable", kind: KindStockSheet, state: StateReady, scan: ScanClean, process: ProcessingComplete, auditFail: true, want: ErrUploadDependency},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			record := readyUploadRecord(test.kind, readyAt)
			record.State, record.ScanState, record.ProcessingState = test.state, test.scan, test.process
			store := &memoryReadinessStore{record: record, guards: test.guards, auditFail: test.auditFail}
			if !test.image && test.guards == (GuardSnapshot{}) {
				store.guards = healthyCreateGuards()
			}
			if test.image && test.state == StateReady && test.scan == ScanClean && test.process == ProcessingComplete {
				store.variants = completeImageReadinessVariants()
			}
			request := validFinalizeCommand().Request
			if test.wrongScope {
				request.Scope.OutletID = "00000000-0000-4000-8000-000000000098"
			}
			service := NewUploadReadinessService(store, time.Now)
			var err error
			if test.image {
				_, err = service.ReadyImage(context.Background(), request, record.UploadID)
			} else {
				_, err = service.ReadyForParse(context.Background(), request, record.UploadID)
			}
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
			if len(store.audits) != 0 {
				t.Fatalf("failed readiness persisted audit: %#v", store.audits)
			}
		})
	}
}

func TestUploadReadinessHandlersExposeOnlyVersionedSafeFields(t *testing.T) {
	readyAt := time.Date(2026, 7, 12, 12, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		name      string
		kind      UploadKind
		path      string
		register  func(*chi.Mux, *ReadinessHTTPHandlers)
		forbidden []string
	}{
		{name: "stock", kind: KindStockSheet, path: "/v1/internal/uploads/00000000-0000-4000-8000-000000000029/ready-for-parse",
			register: func(router *chi.Mux, handlers *ReadinessHTTPHandlers) {
				router.Get("/v1/internal/uploads/{upload_id}/ready-for-parse", handlers.ReadyForParse)
			},
			forbidden: []string{"original_filename", "declared_content_type", "scan_state", "processing_state", "storage", "object_key", "rows", "scanner"}},
		{name: "fresh produce", kind: KindFreshProduceSheet, path: "/v1/internal/uploads/00000000-0000-4000-8000-000000000029/ready-for-parse",
			register: func(router *chi.Mux, handlers *ReadinessHTTPHandlers) {
				router.Get("/v1/internal/uploads/{upload_id}/ready-for-parse", handlers.ReadyForParse)
			},
			forbidden: []string{"original_filename", "declared_content_type", "scan_state", "processing_state", "storage", "object_key", "rows", "scanner"}},
		{name: "image", kind: KindProductImage, path: "/v1/internal/uploads/00000000-0000-4000-8000-000000000029/ready-image",
			register: func(router *chi.Mux, handlers *ReadinessHTTPHandlers) {
				router.Get("/v1/internal/uploads/{upload_id}/ready-image", handlers.ReadyImage)
			},
			forbidden: []string{"raw", "exif", "scanner", "storage_ref", "transfer"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			record := readyUploadRecord(test.kind, readyAt)
			record.UploadID = "00000000-0000-4000-8000-000000000029"
			store := &memoryReadinessStore{record: record, guards: readinessImageGuards(true), variants: completeImageReadinessVariants()}
			recorder := &recordingUploadHTTPEventRecorder{}
			handlers := NewReadinessHTTPHandlers(ReadinessHTTPHandlerConfig{
				Readiness: NewUploadReadinessService(store, time.Now), ResolveRequest: fixedUploadRequestResolver, Observability: recorder,
			})
			router := chi.NewRouter()
			test.register(router, handlers)
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			request.Header.Set("X-Request-ID", validFinalizeCommand().Request.RequestID)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusOK || response.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("status/cache = %d/%q body=%s", response.Code, response.Header().Get("Cache-Control"), response.Body)
			}
			var envelope map[string]any
			if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if envelope["data"] == nil || envelope["meta"] == nil {
				t.Fatalf("envelope = %#v", envelope)
			}
			body := strings.ToLower(response.Body.String())
			for _, forbidden := range test.forbidden {
				if strings.Contains(body, forbidden) {
					t.Fatalf("response leaked %q: %s", forbidden, body)
				}
			}
			if len(recorder.events) != 1 || recorder.events[0].Kind != test.kind {
				t.Fatalf("readiness telemetry = %#v, want kind %s", recorder.events, test.kind)
			}
		})
	}
}

func TestUploadReadinessRejectsMalformedOrSignedVariantReferences(t *testing.T) {
	readyAt := time.Date(2026, 7, 12, 12, 0, 0, 0, time.UTC)
	for _, test := range []struct {
		name   string
		mutate func([]ImageReadinessVariant) []ImageReadinessVariant
	}{
		{name: "missing", mutate: func(values []ImageReadinessVariant) []ImageReadinessVariant { return values[:2] }},
		{name: "duplicate", mutate: func(values []ImageReadinessVariant) []ImageReadinessVariant {
			values[2].Name = VariantListing
			return values
		}},
		{name: "oversized dimensions", mutate: func(values []ImageReadinessVariant) []ImageReadinessVariant { values[0].Width = 257; return values }},
		{name: "signed query", mutate: func(values []ImageReadinessVariant) []ImageReadinessVariant {
			values[0].SafePublicRef = "https://media.example.test/thumb?signature=secret"
			return values
		}},
		{name: "insecure absolute URL", mutate: func(values []ImageReadinessVariant) []ImageReadinessVariant {
			values[0].SafePublicRef = "http://media.example.test/thumb"
			return values
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			variants := test.mutate(completeImageReadinessVariants())
			store := &memoryReadinessStore{record: readyUploadRecord(KindProductImage, readyAt), guards: readinessImageGuards(true), variants: variants}
			_, err := NewUploadReadinessService(store, time.Now).ReadyImage(context.Background(), validFinalizeCommand().Request, store.record.UploadID)
			if !errors.Is(err, ErrUploadDependency) || len(store.audits) != 0 {
				t.Fatalf("malformed variants error/audits = %v/%#v", err, store.audits)
			}
		})
	}
}

func TestUploadReadinessPreservesExistingReadyRecoveryDuringEmergencyPause(t *testing.T) {
	readyAt := time.Date(2026, 7, 12, 12, 0, 0, 0, time.UTC)
	for _, kind := range []UploadKind{KindStockSheet, KindFreshProduceSheet} {
		store := &memoryReadinessStore{
			record: readyUploadRecord(kind, readyAt),
			guards: ResolveGuardSnapshot([]GuardPolicyRow{{Key: GuardEmergencyPause, Enabled: true}}, nil),
		}
		if _, err := NewUploadReadinessService(store, time.Now).ReadyForParse(context.Background(), validFinalizeCommand().Request, store.record.UploadID); err != nil {
			t.Fatalf("paused %s recovery read: %v", kind, err)
		}
	}
	imageStore := &memoryReadinessStore{
		record: readyUploadRecord(KindProductImage, readyAt), variants: completeImageReadinessVariants(),
		guards: ResolveGuardSnapshot([]GuardPolicyRow{
			{Key: GuardPublicVariantsEnabled, Enabled: true},
			{Key: GuardEmergencyPause, Enabled: true},
		}, nil),
	}
	if _, err := NewUploadReadinessService(imageStore, time.Now).ReadyImage(context.Background(), validFinalizeCommand().Request, imageStore.record.UploadID); err != nil {
		t.Fatalf("paused image recovery read: %v", err)
	}
}

func readyUploadRecord(kind UploadKind, readyAt time.Time) uploadRecord {
	record := finalizeRequestedRecord()
	record.Kind = kind
	record.State = StateReady
	record.ScanState = ScanClean
	record.ProcessingState = ProcessingComplete
	record.DetectedContentType = "text/csv"
	if kind == KindProductImage {
		record.DetectedContentType = "image/jpeg"
	}
	record.FinalSizeBytes = 128
	record.ContentSHA256 = strings.Repeat("a", 64)
	record.ReadyAt = readyAt
	return record
}

func completeImageReadinessVariants() []ImageReadinessVariant {
	fixture, err := uploadfixture.NewReadyProductImage(
		"44444444-4444-4444-8444-444444444444",
		time.Date(2026, 7, 29, 10, 0, 0, 0, time.UTC),
	)
	if err != nil {
		panic(err)
	}
	variants := make([]ImageReadinessVariant, len(fixture.Variants))
	for index, variant := range fixture.Variants {
		variants[index] = ImageReadinessVariant{
			Name: VariantName(variant.Name), Width: variant.Width,
			Height: variant.Height, SafePublicRef: variant.SafePublicRef,
		}
	}
	return variants
}

func readinessImageGuards(enabled bool) GuardSnapshot {
	return ResolveGuardSnapshot([]GuardPolicyRow{{Key: GuardPublicVariantsEnabled, Enabled: enabled}}, nil)
}

func assertReadinessAudit(t *testing.T, entries []audit.Entry, action string, capability string) {
	t.Helper()
	if len(entries) != 1 || entries[0].Action != action || entries[0].Capability != capability ||
		entries[0].TargetType != uploadResourceType || entries[0].Decision != "allow" {
		t.Fatalf("readiness audits = %#v", entries)
	}
	for _, forbidden := range []string{"original_filename", "storage_ref", "public_reference", "sha256", "scanner"} {
		encoded, _ := json.Marshal(entries[0])
		if strings.Contains(strings.ToLower(string(encoded)), forbidden) {
			t.Fatalf("audit leaked %q: %s", forbidden, encoded)
		}
	}
}

type memoryReadinessStore struct {
	record    uploadRecord
	guards    GuardSnapshot
	variants  []ImageReadinessVariant
	audits    []audit.Entry
	auditFail bool
}

func (store *memoryReadinessStore) WithReadinessTenant(ctx context.Context, _ UploadRequestContext, fn func(context.Context, uploadReadinessTransaction) error) error {
	before := append([]audit.Entry(nil), store.audits...)
	if err := fn(ctx, store); err != nil {
		store.audits = before
		return err
	}
	return nil
}

func (store *memoryReadinessStore) MaintenanceSnapshot(context.Context, Scope) UploadMaintenanceSnapshot {
	return ResolveUploadMaintenanceSnapshot(false, false, nil)
}

func (store *memoryReadinessStore) GetSafeMetadata(_ context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	if uploadID != store.record.UploadID || !scope.Matches(store.record.Scope) || store.record.State == StateDeleted {
		return uploadRecord{}, ErrUploadNotFound
	}
	return store.record, nil
}

func (store *memoryReadinessStore) GetStockSheetReadiness(_ context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	if !isSheetKind(store.record.Kind) || store.record.State != StateReady || store.record.ScanState != ScanClean ||
		store.record.ProcessingState != ProcessingComplete {
		return uploadRecord{}, ErrUploadNotFound
	}
	return store.GetSafeMetadata(context.Background(), scope, uploadID)
}

func (store *memoryReadinessStore) GetProductImageReadiness(_ context.Context, scope Scope, uploadID string) (uploadRecord, error) {
	if store.record.Kind != KindProductImage || store.record.State != StateReady || store.record.ScanState != ScanClean ||
		store.record.ProcessingState != ProcessingComplete || len(store.variants) != 3 {
		return uploadRecord{}, ErrUploadNotFound
	}
	return store.GetSafeMetadata(context.Background(), scope, uploadID)
}

func (store *memoryReadinessStore) ListProductImageVariants(_ context.Context, scope Scope, uploadID string) ([]ImageReadinessVariant, error) {
	if uploadID != store.record.UploadID || !scope.Matches(store.record.Scope) {
		return nil, ErrUploadNotFound
	}
	return append([]ImageReadinessVariant(nil), store.variants...), nil
}

func (store *memoryReadinessStore) GuardSnapshot(_ context.Context, _ Scope) GuardSnapshot {
	return store.guards
}

func (store *memoryReadinessStore) WriteAudit(_ context.Context, entry audit.Entry) error {
	if store.auditFail {
		return errors.New("audit unavailable")
	}
	store.audits = append(store.audits, entry)
	return nil
}
