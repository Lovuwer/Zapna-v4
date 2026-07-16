package uploads

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zapna/core/internal/audit"
)

func TestVariantOriginReturnsOnlyFullyVerifiedEligibleVariant(t *testing.T) {
	body := []byte("verified-image-body")
	candidate := variantOriginCandidateForTest(body)
	store := &variantOriginMemoryStore{candidates: []variantOriginCandidate{candidate}, guards: fullyEnabledGuards()}
	providerBody := &variantOriginProviderBody{Reader: bytes.NewReader(body)}
	storage := &variantOriginStorageStub{object: processedVariantObject{
		ContentType: MIMEImagePNG, ContentLength: int64(len(body)), SHA256: candidate.SHA256,
		ETag: `"strong-etag"`, Body: providerBody,
	}}
	spoolDir := t.TempDir()
	service := mustVariantOriginService(t, store, storage, spoolDir)

	result, err := service.Open(context.Background(), VariantOriginRequest{OpaqueRef: candidate.OpaqueReference, RequestID: uuid.NewString()})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if result.ContentType != MIMEImagePNG || result.ContentLength != int64(len(body)) || result.SHA256 != candidate.SHA256 ||
		result.ETag != `"strong-etag"` || result.CacheControl != "public, max-age=0, s-maxage=3600, must-revalidate" || result.Body == nil {
		t.Fatalf("origin result = %#v", result)
	}
	if providerBody.closeCount != 1 {
		t.Fatalf("provider body was not closed before success: %d", providerBody.closeCount)
	}
	if len(store.audits) != 1 || store.requests[0].Scope != testScope() || store.requests[0].ActorType != "service" ||
		store.requests[0].ActorID != VariantOriginActorID {
		t.Fatalf("audit/request = %#v / %#v", store.audits, store.requests)
	}
	entry := store.audits[0]
	if entry.TargetID == candidate.UploadID || entry.TargetID == candidate.VariantID || entry.SafeNew["variant_ref_hash"] == candidate.OpaqueReference {
		t.Fatalf("audit disclosed raw authority: %#v", entry)
	}
	if storage.openContext.Scope != candidate.Scope || storage.openContext.UploadID != candidate.UploadID ||
		storage.openContext.VariantName != candidate.VariantName || storage.openContext.SHA256 != candidate.SHA256 ||
		storage.openContext.PublicRef != candidate.PublicReference || storage.openContext.OpaqueRef != candidate.OpaqueReference ||
		storage.maximumBytes != MaxProductImageBytes || !bytes.Equal(storage.sealed, candidate.SealedStorageReference) {
		t.Fatalf("storage authority = %#v max=%d", storage.openContext, storage.maximumBytes)
	}
	got, err := io.ReadAll(result.Body)
	if err != nil || !bytes.Equal(got, body) {
		t.Fatalf("read verified body = %q, %v", got, err)
	}
	if err := result.Body.Close(); err != nil {
		t.Fatalf("close verified body: %v", err)
	}
	entries, err := os.ReadDir(spoolDir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("spool cleanup entries=%v error=%v", entries, err)
	}
}

func TestVariantOriginRejectsMalformedRequestsBeforeTenantLookup(t *testing.T) {
	for _, request := range []VariantOriginRequest{
		{},
		{OpaqueRef: strings.Repeat("a", 64)},
		{OpaqueRef: "ABC", RequestID: uuid.NewString()},
		{OpaqueRef: strings.Repeat("a", 63), RequestID: uuid.NewString()},
		{OpaqueRef: strings.Repeat("a", 64), RequestID: "not-a-uuid"},
		{OpaqueRef: strings.Repeat("a", 64), RequestID: "{11111111-1111-4111-8111-111111111111}"},
	} {
		store := &variantOriginMemoryStore{guards: fullyEnabledGuards()}
		storage := &variantOriginStorageStub{}
		service := mustVariantOriginService(t, store, storage, t.TempDir())
		result, err := service.Open(context.Background(), request)
		if !errors.Is(err, ErrVariantOriginDenied) || result.Body != nil {
			t.Fatalf("request=%#v result=%#v error=%v", request, result, err)
		}
		if len(store.requests) != 0 || storage.openCount != 0 {
			t.Fatalf("malformed request reached store/storage: %d/%d", len(store.requests), storage.openCount)
		}
	}
}

func TestVariantOriginEligibilityFailsClosedBeforeProvider(t *testing.T) {
	body := []byte("eligible")
	tests := []struct {
		name   string
		mutate func(*variantOriginCandidate, *GuardSnapshot)
	}{
		{name: "wrong configured scope", mutate: func(candidate *variantOriginCandidate, _ *GuardSnapshot) { candidate.Scope.OutletID = uuid.NewString() }},
		{name: "wrong kind", mutate: func(candidate *variantOriginCandidate, _ *GuardSnapshot) { candidate.Kind = KindStockSheet }},
		{name: "scan pending", mutate: func(candidate *variantOriginCandidate, _ *GuardSnapshot) { candidate.ScanState = ScanQueued }},
		{name: "scan infected", mutate: func(candidate *variantOriginCandidate, _ *GuardSnapshot) { candidate.ScanState = ScanInfected }},
		{name: "scan failed", mutate: func(candidate *variantOriginCandidate, _ *GuardSnapshot) { candidate.ScanState = ScanFailed }},
		{name: "processing queued", mutate: func(candidate *variantOriginCandidate, _ *GuardSnapshot) {
			candidate.ProcessingState = ProcessingQueued
		}},
		{name: "processing failed", mutate: func(candidate *variantOriginCandidate, _ *GuardSnapshot) {
			candidate.ProcessingState = ProcessingFailed
		}},
		{name: "cancelled", mutate: func(candidate *variantOriginCandidate, _ *GuardSnapshot) { candidate.State = StateCancelled }},
		{name: "quarantined", mutate: func(candidate *variantOriginCandidate, _ *GuardSnapshot) { candidate.State = StateQuarantined }},
		{name: "deleted", mutate: func(candidate *variantOriginCandidate, _ *GuardSnapshot) { candidate.State = StateDeleted }},
		{name: "missing sealed authority", mutate: func(candidate *variantOriginCandidate, _ *GuardSnapshot) { candidate.SealedStorageReference = nil }},
		{name: "partial sealed authority", mutate: func(candidate *variantOriginCandidate, _ *GuardSnapshot) {
			candidate.SealedStorageReference = bytes.Repeat([]byte{1}, 63)
		}},
		{name: "public reference mismatch", mutate: func(candidate *variantOriginCandidate, _ *GuardSnapshot) {
			candidate.PublicReference = "/variants/staging/" + strings.Repeat("b", 64)
		}},
		{name: "guard disabled", mutate: func(_ *variantOriginCandidate, guards *GuardSnapshot) { *guards = CompiledGuardDefaults() }},
		{name: "guard unhealthy", mutate: func(_ *variantOriginCandidate, guards *GuardSnapshot) {
			*guards = ResolveGuardSnapshot(nil, errors.New("policy unavailable"))
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := variantOriginCandidateForTest(body)
			guards := fullyEnabledGuards()
			test.mutate(&candidate, &guards)
			store := &variantOriginMemoryStore{candidates: []variantOriginCandidate{candidate}, guards: guards}
			storage := &variantOriginStorageStub{}
			service := mustVariantOriginService(t, store, storage, t.TempDir())
			result, err := service.Open(context.Background(), VariantOriginRequest{OpaqueRef: strings.Repeat("a", 64), RequestID: uuid.NewString()})
			if !errors.Is(err, ErrVariantOriginDenied) || result.Body != nil {
				t.Fatalf("result=%#v error=%v", result, err)
			}
			if storage.openCount != 0 || len(store.audits) != 0 {
				t.Fatalf("provider/audit reached = %d/%d", storage.openCount, len(store.audits))
			}
		})
	}
}

func TestVariantOriginRequiresExactlyOneCandidateAndAuditBeforeBytes(t *testing.T) {
	body := []byte("eligible")
	candidate := variantOriginCandidateForTest(body)
	for _, test := range []struct {
		name       string
		candidates []variantOriginCandidate
		auditErr   error
	}{
		{name: "missing"},
		{name: "duplicate corrupted store", candidates: []variantOriginCandidate{candidate, candidate}},
		{name: "audit failure", candidates: []variantOriginCandidate{candidate}, auditErr: errors.New("audit unavailable")},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &variantOriginMemoryStore{candidates: test.candidates, guards: fullyEnabledGuards(), auditErr: test.auditErr}
			storage := &variantOriginStorageStub{}
			service := mustVariantOriginService(t, store, storage, t.TempDir())
			result, err := service.Open(context.Background(), VariantOriginRequest{OpaqueRef: candidate.OpaqueReference, RequestID: uuid.NewString()})
			if !errors.Is(err, ErrVariantOriginDenied) || result.Body != nil {
				t.Fatalf("result=%#v error=%v", result, err)
			}
			if storage.openCount != 0 || len(store.audits) != 0 {
				t.Fatalf("provider/audits = %d/%d", storage.openCount, len(store.audits))
			}
		})
	}
}

func TestVariantOriginMapsProviderAndVerificationFailuresWithoutLeakingAuthority(t *testing.T) {
	body := []byte("eligible")
	candidate := variantOriginCandidateForTest(body)
	for _, test := range []struct {
		name    string
		object  processedVariantObject
		openErr error
	}{
		{name: "provider error", openErr: errors.New("private bucket/key/version credential detail")},
		{name: "context mismatch", openErr: errStorageReferenceInvalid},
		{name: "oversized declared body", object: processedVariantObject{ContentType: MIMEImagePNG, ContentLength: MaxProductImageBytes + 1, SHA256: candidate.SHA256, ETag: `"etag"`, Body: &variantOriginProviderBody{Reader: bytes.NewReader(body)}}},
		{name: "checksum metadata mismatch", object: processedVariantObject{ContentType: MIMEImagePNG, ContentLength: int64(len(body)), SHA256: strings.Repeat("b", 64), ETag: `"etag"`, Body: &variantOriginProviderBody{Reader: bytes.NewReader(body)}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			providerBody := &variantOriginProviderBody{Reader: bytes.NewReader(body)}
			object := test.object
			if object.Body == nil {
				object = processedVariantObject{ContentType: MIMEImagePNG, ContentLength: int64(len(body)), SHA256: candidate.SHA256, ETag: `"etag"`, Body: providerBody}
			}
			storage := &variantOriginStorageStub{object: object, openErr: test.openErr}
			store := &variantOriginMemoryStore{candidates: []variantOriginCandidate{candidate}, guards: fullyEnabledGuards()}
			service := mustVariantOriginService(t, store, storage, t.TempDir())
			result, err := service.Open(context.Background(), VariantOriginRequest{OpaqueRef: candidate.OpaqueReference, RequestID: uuid.NewString()})
			if !errors.Is(err, ErrVariantOriginVerification) || result.Body != nil {
				t.Fatalf("result=%#v error=%v", result, err)
			}
			if strings.Contains(err.Error(), "bucket") || strings.Contains(err.Error(), "key") || strings.Contains(err.Error(), "version") || strings.Contains(err.Error(), candidate.OpaqueReference) {
				t.Fatalf("authority leaked in error: %v", err)
			}
			if test.openErr != nil && providerBody.closeCount != 1 {
				t.Fatalf("body returned with provider error close count=%d", providerBody.closeCount)
			}
		})
	}
}

func mustVariantOriginService(t *testing.T, store VariantOriginStore, storage UploadStorage, spoolDirectory string) *VariantOriginService {
	t.Helper()
	service, err := NewVariantOriginService(VariantOriginServiceConfig{
		Store: store, Storage: storage, Scope: testScope(), ActorID: VariantOriginActorID,
		SpoolDirectory: spoolDirectory, Now: func() time.Time { return time.Unix(100, 0).UTC() },
	})
	if err != nil {
		t.Fatalf("NewVariantOriginService: %v", err)
	}
	return service
}

func variantOriginCandidateForTest(body []byte) variantOriginCandidate {
	digest := sha256.Sum256(body)
	ref := strings.Repeat("a", 64)
	return variantOriginCandidate{
		Scope: testScope(), UploadID: testUploadID, Kind: KindProductImage, State: StateReady,
		ScanState: ScanClean, ProcessingState: ProcessingComplete,
		VariantID: uuid.NewString(), VariantName: VariantListing, SHA256: hex.EncodeToString(digest[:]),
		PublicReference: "/variants/staging/" + ref, OpaqueReference: ref,
		SealedStorageReference: bytes.Repeat([]byte{0x91}, 96),
	}
}

type variantOriginMemoryStore struct {
	candidates []variantOriginCandidate
	guards     GuardSnapshot
	auditErr   error
	audits     []audit.Entry
	requests   []UploadRequestContext
}

func (store *variantOriginMemoryStore) WithVariantOriginTenant(ctx context.Context, request UploadRequestContext, fn func(context.Context, variantOriginTransaction) error) error {
	store.requests = append(store.requests, request)
	before := append([]audit.Entry(nil), store.audits...)
	if err := fn(ctx, store); err != nil {
		store.audits = before
		return err
	}
	return nil
}

func (store *variantOriginMemoryStore) ListVariantOriginCandidates(context.Context, Scope, string) ([]variantOriginCandidate, error) {
	return append([]variantOriginCandidate(nil), store.candidates...), nil
}

func (store *variantOriginMemoryStore) GuardSnapshot(context.Context, Scope) GuardSnapshot {
	return store.guards
}

func (store *variantOriginMemoryStore) WriteAudit(_ context.Context, entry audit.Entry) error {
	if store.auditErr != nil {
		return store.auditErr
	}
	store.audits = append(store.audits, entry)
	return nil
}

type variantOriginStorageStub struct {
	UploadStorage
	object       processedVariantObject
	openErr      error
	openCount    int
	openContext  variantStorageReferenceContext
	sealed       []byte
	maximumBytes int64
}

func (storage *variantOriginStorageStub) OpenProcessedVariant(_ context.Context, referenceContext variantStorageReferenceContext, sealed []byte, maximumBytes int64) (processedVariantObject, error) {
	storage.openCount++
	storage.openContext = referenceContext
	storage.sealed = append([]byte(nil), sealed...)
	storage.maximumBytes = maximumBytes
	return storage.object, storage.openErr
}

type variantOriginProviderBody struct {
	io.Reader
	closeErr   error
	closeCount int
}

func (body *variantOriginProviderBody) Close() error {
	body.closeCount++
	return body.closeErr
}
