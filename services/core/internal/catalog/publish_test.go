package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/api"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

const (
	publishTenantID      = "11111111-1111-4111-8111-111111111111"
	publishStoreID       = "22222222-2222-4222-8222-222222222222"
	publishOutletID      = "33333333-3333-4333-8333-333333333333"
	publishImportRunID   = "44444444-4444-4444-8444-444444444444"
	publishActorID       = "service:v2-025-publish-worker"
	publishApprovedActor = "55555555-5555-4555-8555-555555555555"
	publishCategoryID    = "66666666-6666-4666-8666-666666666666"
	publishProductID     = "77777777-7777-4777-8777-777777777777"
	publishListingID     = "88888888-8888-4888-8888-888888888888"
	publishStockSnapshot = "99999999-9999-4999-8999-999999999999"
	publishImageUploadID = "12121212-1212-4121-8121-121212121212"
	publishOldImageID    = "13131313-1313-4131-8131-131313131313"
	publishSiblingID     = "18181818-1818-4181-8181-181818181818"
	publishLedgerID      = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	publishRequestID     = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	publishApprovalRef   = "approval:approval-001"
	publishReplayToken   = "publish-route-replay-token-001"
)

var (
	publishIdempotencyRef = audit.SafeIdempotencyReference(publishReplayToken)
)

func TestCatalogPublishDisabledGuardBlocksBeforeApply(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource:       store,
		GuardSnapshot:    DefaultCatalogGuardSnapshot(),
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      &audit.MemoryWriter{},
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})

	response := serveCatalogPublish(t, handler, validCatalogPublishRequest())

	assertPublishProblem(t, response, http.StatusNotFound, string(ProblemFeatureDisabled))
	if store.ApplyCount() != 0 {
		t.Fatalf("disabled guard must not apply rows, got %d applies", store.ApplyCount())
	}
}

func TestNullablePaiseInt32UsesValidatedStorageRange(t *testing.T) {
	maximumPaise := int64(math.MaxInt32)
	valid, ok := paisePointer(&maximumPaise)
	if !ok {
		t.Fatal("maximum int32 paise must be accepted for storage")
	}
	stored := nullablePaiseInt32(valid)
	if !stored.Valid || stored.Int32 != math.MaxInt32 {
		t.Fatalf("nullablePaiseInt32() = %#v, want maximum int32 paise", stored)
	}
	overflowPaise := maximumPaise + 1
	if _, ok := paisePointer(&overflowPaise); ok {
		t.Fatal("paise outside int32 storage range must be rejected")
	}
}

func TestCatalogPublishRequiresApprovedV2025Evidence(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	writer := &audit.MemoryWriter{}
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      writer,
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})
	request := validCatalogPublishRequest()
	request.Approved = false
	request.ApprovedEvidenceRef = ""

	response := serveCatalogPublish(t, handler, request)

	assertPublishProblem(t, response, http.StatusConflict, string(ProblemPublishNotApproved))
	if store.ApplyCount() != 0 {
		t.Fatalf("unapproved publish must not apply rows, got %d applies", store.ApplyCount())
	}
	if len(writer.Entries) != 1 || writer.Entries[0].Action != "catalog.publish.rejected" {
		t.Fatalf("rejected publish audit = %#v, want one catalog.publish.rejected entry", writer.Entries)
	}
}

func TestCatalogPublishRejectedAuditScrubsUnsafeApprovalRef(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	writer := &audit.MemoryWriter{}
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:         true,
			PublishApplyEnabled:       true,
			SecurityBoundaryInvariant: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      writer,
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})
	request := validCatalogPublishRequest()
	request.ApprovedEvidenceRef = "approval:rawrow-unsafe"

	response := serveCatalogPublish(t, handler, request)

	assertPublishProblem(t, response, http.StatusConflict, string(ProblemPublishNotApproved))
	if store.ApplyCount() != 0 {
		t.Fatalf("unsafe approval ref must not apply rows, got %d applies", store.ApplyCount())
	}
	if len(writer.Entries) != 1 || writer.Entries[0].Action != "catalog.publish.rejected" {
		t.Fatalf("unsafe approval ref audit = %#v, want one rejected entry", writer.Entries)
	}
	if _, leaked := writer.Entries[0].SafeNew["approved_evidence_ref"]; leaked {
		t.Fatalf("rejected audit must not include unsafe approval ref: %#v", writer.Entries[0].SafeNew)
	}
}

func TestCatalogPublishRejectsSpoofedIdempotencyHash(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	writer := &audit.MemoryWriter{}
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      writer,
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})
	request := validCatalogPublishRequest()
	request.IdempotencyKeyHash = audit.SafeIdempotencyReference("different-publish-key")

	response := serveCatalogPublish(t, handler, request)

	assertPublishProblem(t, response, http.StatusConflict, string(ProblemPublishNotApproved))
	if store.ApplyCount() != 0 {
		t.Fatalf("spoofed idempotency hash must not apply rows, got %d applies", store.ApplyCount())
	}
	if len(writer.Entries) != 1 || writer.Entries[0].Reason != "idempotency_hash_mismatch" {
		t.Fatalf("spoofed idempotency audit = %#v, want mismatch rejection", writer.Entries)
	}
}

func TestCatalogPublishRejectsUnsafeApprovedActorRef(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      &audit.MemoryWriter{},
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})
	request := validCatalogPublishRequest()
	request.ApprovedByActorID = "owner@example.com"

	response := serveCatalogPublish(t, handler, request)

	assertPublishProblem(t, response, http.StatusConflict, string(ProblemPublishNotApproved))
	if store.ApplyCount() != 0 {
		t.Fatalf("unsafe approved actor ref must not apply rows, got %d applies", store.ApplyCount())
	}
}

func TestCatalogPublishRejectsSelfAssertedApprovalWithoutStoredV2025Record(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	writer := &audit.MemoryWriter{}
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      writer,
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})

	response := serveCatalogPublish(t, handler, validCatalogPublishRequest())

	assertPublishProblem(t, response, http.StatusConflict, string(ProblemPublishNotApproved))
	if store.ApplyCount() != 0 {
		t.Fatalf("self-asserted publish approval must not apply rows, got %d applies", store.ApplyCount())
	}
	if len(writer.Entries) != 1 || writer.Entries[0].Reason != "approval_verification_failed" {
		t.Fatalf("self-asserted approval audit = %#v, want approval verification rejection", writer.Entries)
	}
}

func TestCatalogPublishApprovalEvidenceDependencyFailureReturnsUnavailable(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	writer := &audit.MemoryWriter{}
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: NewStoredPublishApprovalVerifier(failingApprovalEvidenceStore{err: errors.New("approval evidence database unavailable")}),
		AuditWriter:      writer,
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})

	response := serveCatalogPublish(t, handler, validCatalogPublishRequest())

	assertPublishProblem(t, response, http.StatusServiceUnavailable, "system.dependency_unready")
	if store.ApplyCount() != 0 {
		t.Fatalf("approval dependency failure applied %d times, want 0", store.ApplyCount())
	}
	if len(writer.Entries) != 0 {
		t.Fatalf("approval dependency failure must not write rejected business audit: %#v", writer.Entries)
	}
}

func TestCatalogPublishAcceptsStoredApprovalTimestampWithDatabasePrecision(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	request.ApprovedAt = request.ApprovedAt.Add(123 * time.Nanosecond)
	record := testApprovedPublishRecord(request)
	record.ApprovedAt = request.ApprovedAt.Truncate(time.Microsecond)
	store.SetApprovedPublish(record)
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      &audit.MemoryWriter{},
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})

	response := serveCatalogPublish(t, handler, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("publish status = %d, want 202 with DB-normalized approval timestamp: %s", response.Code, response.Body.String())
	}
}

func TestCatalogPublishRejectsApprovalByPublishWorker(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	request.ApprovedByActorID = publishApprovedActor
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	writer := &audit.MemoryWriter{}
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver: func(*http.Request) (PublishApplyScope, error) {
			scope, err := testPublishScopeResolver(nil)
			scope.ActorID = publishApprovedActor
			return scope, err
		},
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      writer,
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})

	response := serveCatalogPublish(t, handler, request)

	assertPublishProblem(t, response, http.StatusConflict, string(ProblemPublishNotApproved))
	if store.ApplyCount() != 0 {
		t.Fatalf("self-approved publish applied %d times, want 0", store.ApplyCount())
	}
	if len(writer.Entries) != 1 || writer.Entries[0].Reason != "approval_verification_failed" {
		t.Fatalf("self-approved publish audit = %#v, want approval verification rejection", writer.Entries)
	}
}

func TestCatalogPublishRejectsServiceApprovalActor(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	request.ApprovedByActorID = "service:v2-025-publish-worker"
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      &audit.MemoryWriter{},
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})

	response := serveCatalogPublish(t, handler, request)

	assertPublishProblem(t, response, http.StatusConflict, string(ProblemPublishNotApproved))
	if store.ApplyCount() != 0 {
		t.Fatalf("service-approved publish applied %d times, want 0", store.ApplyCount())
	}
}

func TestCatalogPublishRejectsApprovalRevokedBeforeApplyCommit(t *testing.T) {
	base := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	record := testApprovedPublishRecord(request)
	base.SetApprovedPublish(record)
	store := &revokingApprovalPublishDataSource{
		MemoryPublishApplyDataSource: base,
		record:                       record,
	}
	writer := &audit.MemoryWriter{}
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      writer,
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})

	response := serveCatalogPublish(t, handler, request)

	assertPublishProblem(t, response, http.StatusConflict, string(ProblemPublishNotApproved))
	if base.ApplyCount() != 0 {
		t.Fatalf("revoked approval publish applied %d times, want 0", base.ApplyCount())
	}
	if len(base.Ledgers()) != 0 || len(base.AuditEntries()) != 0 {
		t.Fatalf("authority rejection must not create repair ledger/audit, ledgers=%#v audits=%#v", base.Ledgers(), base.AuditEntries())
	}
	if len(writer.Entries) != 1 || writer.Entries[0].Reason != "approval_verification_failed" {
		t.Fatalf("revoked approval rejection audit = %#v, want approval verification rejection", writer.Entries)
	}
}

func TestCatalogPublishApplyApprovalDependencyFailureReturnsUnavailable(t *testing.T) {
	base := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	base.SetApprovedPublish(testApprovedPublishRecord(request))
	store := &failingTransactionApprovalPublishDataSource{
		MemoryPublishApplyDataSource: base,
		err:                          errors.New("approval evidence lookup timed out"),
	}
	writer := &audit.MemoryWriter{}
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(base),
		AuditWriter:      writer,
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})

	response := serveCatalogPublish(t, handler, request)

	assertPublishProblem(t, response, http.StatusServiceUnavailable, "system.dependency_unready")
	if base.ApplyCount() != 0 {
		t.Fatalf("approval dependency failure applied %d times, want 0", base.ApplyCount())
	}
	if len(base.Ledgers()) != 0 || len(base.AuditEntries()) != 0 {
		t.Fatalf("approval dependency failure must not create repair ledger/audit, ledgers=%#v audits=%#v", base.Ledgers(), base.AuditEntries())
	}
	if len(writer.Entries) != 0 {
		t.Fatalf("approval dependency failure must not write rejected business audit: %#v", writer.Entries)
	}
}

func TestCatalogPublishMalformedApplyRowsReturnRequestValidationFailed(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      &audit.MemoryWriter{},
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})
	request := validCatalogPublishRequest()
	request.Rows[0].Product.ProductID = "not-a-uuid"

	response := serveCatalogPublish(t, handler, request)

	assertPublishProblem(t, response, http.StatusBadRequest, "request.validation_failed")
	if store.ApplyCount() != 0 {
		t.Fatalf("malformed publish request applied %d times, want 0", store.ApplyCount())
	}
}

func TestCatalogPublishNullRowsReturnRequestValidationFailed(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      &audit.MemoryWriter{},
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})
	request := validCatalogPublishRequest()
	request.Rows = nil

	response := serveCatalogPublish(t, handler, request)

	assertPublishProblem(t, response, http.StatusBadRequest, "request.validation_failed")
	if store.ApplyCount() != 0 {
		t.Fatalf("null rows publish applied %d times, want 0", store.ApplyCount())
	}
}

func TestCatalogPublishRejectsBodyAbovePublishBatchLimit(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      &audit.MemoryWriter{},
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})
	httpRequest := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/publish", bytes.NewReader(bytes.Repeat([]byte(" "), int(PublishApplyMaxBodyBytes)+1)))
	httpRequest.Header.Set(api.RequestIDHeader, publishRequestID)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, httpRequest)

	assertPublishProblem(t, response, http.StatusRequestEntityTooLarge, "request.body_too_large")
	if store.ApplyCount() != 0 {
		t.Fatalf("oversized publish body applied %d times, want 0", store.ApplyCount())
	}
}

func TestCatalogPublishAppliesRowsLedgerAndSafeAudit(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      &audit.MemoryWriter{},
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})

	response := serveCatalogPublish(t, handler, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("publish status = %d, want 202: %s", response.Code, response.Body.String())
	}
	var envelope PublishApplyEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("publish response is not JSON: %v; body=%s", err, response.Body.String())
	}
	if envelope.Data.PublishLedgerID != publishLedgerID || envelope.Data.Classification != PublishClassificationApplied {
		t.Fatalf("publish response data = %#v", envelope.Data)
	}
	if envelope.Data.RowCounts.Category != 1 || envelope.Data.RowCounts.Product != 1 ||
		envelope.Data.RowCounts.Listing != 1 || envelope.Data.RowCounts.Stock != 1 {
		t.Fatalf("publish row counts = %#v", envelope.Data.RowCounts)
	}
	if envelope.Data.MutationCounts.Created.Category != 1 || envelope.Data.MutationCounts.Created.Product != 1 ||
		envelope.Data.MutationCounts.Created.Listing != 1 || envelope.Data.MutationCounts.Created.Stock != 1 ||
		envelope.Data.MutationCounts.Updated.Category != 0 || envelope.Data.MutationCounts.Updated.Product != 0 ||
		envelope.Data.MutationCounts.Updated.Listing != 0 || envelope.Data.MutationCounts.Updated.Stock != 0 {
		t.Fatalf("publish mutation counts = %#v", envelope.Data.MutationCounts)
	}
	if envelope.Data.BeforeHash == "" || envelope.Data.AfterHash == "" || envelope.Data.BeforeHash == envelope.Data.AfterHash {
		t.Fatalf("publish hashes must be present and distinct: before=%q after=%q", envelope.Data.BeforeHash, envelope.Data.AfterHash)
	}
	if store.ApplyCount() != 1 {
		t.Fatalf("apply count = %d, want 1", store.ApplyCount())
	}
	if len(store.stocks) != 1 || store.stocks[0].Version != 1 ||
		store.stocks[0].QuantityAvailable != request.Rows[0].Stock.QuantityAvailable ||
		store.stocks[0].StockState != request.Rows[0].Stock.StockState {
		t.Fatalf("legacy stock projection = %#v, want one version-one imported snapshot", store.stocks)
	}
	ledger := store.Ledgers()[0]
	if ledger.IdempotencyKeyHash != publishIdempotencyRef || ledger.SourceImportRunID != publishImportRunID {
		t.Fatalf("stored ledger = %#v", ledger)
	}
	if ledger.CategoryCreatedCount != 1 || ledger.ProductCreatedCount != 1 ||
		ledger.ListingCreatedCount != 1 || ledger.StockCreatedCount != 1 ||
		ledger.CategoryUpdatedCount != 0 || ledger.ProductUpdatedCount != 0 ||
		ledger.ListingUpdatedCount != 0 || ledger.StockUpdatedCount != 0 {
		t.Fatalf("stored ledger mutation counts = %#v", ledger)
	}
	if locks := store.ScopeLocks(); len(locks) != 1 || locks[0].TenantID != publishTenantID || locks[0].StoreID != publishStoreID || locks[0].OutletID != publishOutletID {
		t.Fatalf("scope locks = %#v, want one publish scope lock", locks)
	}
	entries := store.AuditEntries()
	if len(entries) != 1 || entries[0].Action != "catalog.publish.accepted" {
		t.Fatalf("accepted publish audit = %#v, want one catalog.publish.accepted entry", entries)
	}
	if _, ok := entries[0].SafeNew["approved_row_count"]; !ok {
		t.Fatalf("publish audit must contain safe counts, got %#v", entries[0].SafeNew)
	}
	if entries[0].SafeNew["category_created_count"] != int32(1) || entries[0].SafeNew["category_updated_count"] != int32(0) {
		t.Fatalf("publish audit mutation counts = %#v", entries[0].SafeNew)
	}
}

func TestCatalogPublishLegacyResponseAndAuditUseDistinctClockSamples(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	validationAt := fixedPublishNow()
	appliedAt := validationAt.Add(time.Second)
	auditAt := appliedAt.Add(time.Second)
	samples := []time.Time{validationAt, appliedAt, auditAt}
	next := 0
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      &audit.MemoryWriter{},
		Now: func() time.Time {
			if next >= len(samples) {
				t.Fatalf("publish clock sampled more than %d times", len(samples))
			}
			value := samples[next]
			next++
			return value
		},
		NewLedgerID: func() string { return publishLedgerID },
	})

	response := serveCatalogPublish(t, handler, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("publish status = %d, want 202: %s", response.Code, response.Body.String())
	}
	var envelope PublishApplyEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("publish response is not JSON: %v", err)
	}
	if envelope.Data.AppliedAt != appliedAt.Format(time.RFC3339) {
		t.Fatalf("response applied_at = %q, want %q", envelope.Data.AppliedAt, appliedAt.Format(time.RFC3339))
	}
	entries := store.AuditEntries()
	if len(entries) != 1 || !entries[0].CreatedAt.Equal(auditAt) {
		t.Fatalf("accepted audit time = %#v, want %s", entries, auditAt.Format(time.RFC3339Nano))
	}
	if next != len(samples) {
		t.Fatalf("publish clock samples = %d, want %d", next, len(samples))
	}
}

func TestCatalogPublishLocksBeforeHashAndFansOutUniqueNonInputSiblings(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	store.products = append(store.products, coredb.UpsertCatalogProductParams{
		TenantID:      publishTenantID,
		StoreID:       publishStoreID,
		OutletID:      publishOutletID,
		ProductID:     publishProductID,
		DisplayName:   "Basmati Rice",
		PackSize:      "1 kg",
		UnitOfMeasure: "kg",
		ImageUploadID: nullableUUID(publishOldImageID),
		CatalogKind:   string(CatalogKindFreshProduce),
		Status:        string(ProductStatusPublished),
	})
	store.listings = append(store.listings,
		coredb.UpsertCatalogListingParams{
			TenantID:          publishTenantID,
			StoreID:           publishStoreID,
			OutletID:          publishOutletID,
			ListingID:         publishListingID,
			ProductID:         publishProductID,
			CategoryID:        publishCategoryID,
			IsOrderable:       true,
			PrimaryImageState: string(PrimaryImageStateReady),
			Status:            string(ListingStatusPublished),
			SourceImportRunID: publishImportRunID,
			Version:           7,
		},
		coredb.UpsertCatalogListingParams{
			TenantID:          publishTenantID,
			StoreID:           publishStoreID,
			OutletID:          publishOutletID,
			ListingID:         publishSiblingID,
			ProductID:         publishProductID,
			CategoryID:        publishCategoryID,
			IsOrderable:       true,
			PrimaryImageState: string(PrimaryImageStateReady),
			Status:            string(ListingStatusPublished),
			SourceImportRunID: publishImportRunID,
			Version:           3,
		},
	)
	store.listingSeq[publishListingID] = 7
	store.listingSeq[publishSiblingID] = 3
	request := validCatalogPublishRequest()
	request.Rows[0].Listing.Version = 7
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      &audit.MemoryWriter{},
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})

	response := serveCatalogPublish(t, handler, request)

	if response.Code != http.StatusAccepted {
		t.Fatalf("publish status = %d, want 202: %s", response.Code, response.Body.String())
	}
	wantTrace := []string{
		"scope_lock",
		"product_locks:" + publishProductID,
		"sibling_discovery:" + publishProductID,
		"listing_locks:" + publishSiblingID + "," + publishListingID,
		"before_hash",
		"image_readiness:" + publishImageUploadID,
		"upsert_product:" + publishProductID,
		"upsert_listing:" + publishListingID,
		"fanout:" + publishProductID + ":" + publishSiblingID,
		"after_hash",
		"ledger",
		"audit",
		"stored_response",
	}
	if got := store.transactionTrace; !sameStringSequence(got, wantTrace) {
		t.Fatalf("publish transaction trace = %#v, want %#v", got, wantTrace)
	}
	var envelope PublishApplyEnvelope
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("publish response is not JSON: %v", err)
	}
	if strings.Contains(response.Body.String(), "listing_fanout_updated") ||
		envelope.Data.MutationCounts.Updated.Listing != 1 {
		t.Fatalf("publish v1 response changed before Plan 12 cutover: %s", response.Body.String())
	}
	ledgers := store.Ledgers()
	if len(ledgers) != 1 || ledgers[0].ListingFanoutUpdatedCount != 1 {
		t.Fatalf("publish ledger fanout = %#v, want one unique non-input sibling", ledgers)
	}
}

func TestCatalogPublishSecondApplyRecordsUpdatedMutationCounts(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	first := validCatalogPublishRequest()
	second := catalogPublishRequestForRun("44444444-4444-4444-8444-444444444445", "approval:approval-002")
	store.SetApprovedPublish(testApprovedPublishRecord(first))
	store.SetApprovedPublish(testApprovedPublishRecord(second))
	ledgerIDs := make(chan string, 2)
	ledgerIDs <- publishLedgerID
	ledgerIDs <- "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaab"
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      &audit.MemoryWriter{},
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return <-ledgerIDs },
	})

	firstResponse := serveCatalogPublish(t, handler, first)
	secondResponse := serveCatalogPublish(t, handler, second)

	if firstResponse.Code != http.StatusAccepted || secondResponse.Code != http.StatusAccepted {
		t.Fatalf("publish statuses = %d/%d bodies=%s/%s", firstResponse.Code, secondResponse.Code, firstResponse.Body.String(), secondResponse.Body.String())
	}
	var envelope PublishApplyEnvelope
	if err := json.Unmarshal(secondResponse.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("second publish response is not JSON: %v", err)
	}
	if envelope.Data.MutationCounts.Updated.Category != 1 || envelope.Data.MutationCounts.Updated.Product != 1 ||
		envelope.Data.MutationCounts.Updated.Listing != 1 || envelope.Data.MutationCounts.Updated.Stock != 1 ||
		envelope.Data.MutationCounts.Created.Category != 0 || envelope.Data.MutationCounts.Created.Product != 0 ||
		envelope.Data.MutationCounts.Created.Listing != 0 || envelope.Data.MutationCounts.Created.Stock != 0 {
		t.Fatalf("second publish mutation counts = %#v", envelope.Data.MutationCounts)
	}
	ledgers := store.Ledgers()
	if len(ledgers) != 2 {
		t.Fatalf("publish ledgers = %#v, want two", ledgers)
	}
	if ledgers[1].CategoryUpdatedCount != 1 || ledgers[1].ProductUpdatedCount != 1 ||
		ledgers[1].ListingUpdatedCount != 1 || ledgers[1].StockUpdatedCount != 1 {
		t.Fatalf("second ledger mutation counts = %#v", ledgers[1])
	}
}

func TestCatalogPublishConcurrentSameScopeMaintainsLedgerLineage(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	first := validCatalogPublishRequest()
	second := catalogPublishRequestForRun("44444444-4444-4444-8444-444444444445", "approval:approval-002")
	store.SetApprovedPublish(testApprovedPublishRecord(first))
	store.SetApprovedPublish(testApprovedPublishRecord(second))
	ledgerIDs := make(chan string, 2)
	ledgerIDs <- publishLedgerID
	ledgerIDs <- "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaab"
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      &audit.MemoryWriter{},
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return <-ledgerIDs },
	})
	responses := make(chan *httptest.ResponseRecorder, 2)

	go func() { responses <- serveCatalogPublish(t, handler, first) }()
	go func() { responses <- serveCatalogPublish(t, handler, second) }()

	for i := 0; i < 2; i++ {
		response := <-responses
		if response.Code != http.StatusAccepted {
			t.Fatalf("concurrent publish status = %d, want 202: %s", response.Code, response.Body.String())
		}
	}
	ledgers := store.Ledgers()
	if len(ledgers) != 2 {
		t.Fatalf("concurrent publish ledgers = %#v, want two", ledgers)
	}
	if ledgers[0].AfterHash != ledgers[1].BeforeHash {
		t.Fatalf("publish ledger lineage broke: first after=%q second before=%q ledgers=%#v", ledgers[0].AfterHash, ledgers[1].BeforeHash, ledgers)
	}
	if locks := store.ScopeLocks(); len(locks) != 2 {
		t.Fatalf("concurrent publish scope locks = %#v, want one lock per transaction", locks)
	}
}

func TestCatalogPublishOrdinaryTransactionFailureRollsBackWithoutRepairAuthority(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	store.SetError(errors.New("apply failed"))
	writer := &audit.MemoryWriter{}
	handler := NewPublishApplyHTTPHandler(PublishApplyHTTPConfig{
		DataSource: store,
		GuardSnapshot: CatalogGuardSnapshot{
			SnapshotAvailable:          true,
			PublishApplyEnabled:        true,
			SecurityBoundaryInvariant:  true,
			CheckoutRevalidationNeeded: true,
		},
		ScopeResolver:    testPublishScopeResolver,
		ApprovalVerifier: testPublishApprovalVerifier(store),
		AuditWriter:      writer,
		Now:              fixedPublishNow,
		NewLedgerID:      func() string { return publishLedgerID },
	})

	response := serveCatalogPublish(t, handler, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("failed publish status = %d, want 500: %s", response.Code, response.Body.String())
	}
	if entries := store.AuditEntries(); len(entries) != 0 {
		t.Fatalf("ordinary failed transaction audit entries = %#v, want none", entries)
	}
	if ledgers := store.Ledgers(); len(ledgers) != 0 {
		t.Fatalf("ordinary failed transaction ledgers = %#v, want none", ledgers)
	}
	if len(writer.Entries) != 0 {
		t.Fatalf("ordinary failed transaction fallback audit entries = %#v, want none", writer.Entries)
	}
}

func serveCatalogPublish(t *testing.T, handler http.Handler, request PublishApplyRequest) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("marshal publish request: %v", err)
	}
	httpRequest := httptest.NewRequest(http.MethodPost, "/v1/internal/catalog/publish", bytes.NewReader(body))
	httpRequest.Header.Set(api.RequestIDHeader, publishRequestID)
	httpRequest.Header.Set(idempotency.Header, publishReplayToken)
	httpRequest = httpRequest.WithContext(idempotency.ContextWithStoredResponseExecution(
		httpRequest.Context(),
		publishTenantID,
		"catalog.publish.apply.v1",
		publishReplayToken,
		request.ApprovedEvidenceHash,
		publishRequestID,
	))
	httpRequest = httpRequest.WithContext(contextWithPublishApplyCompatibility(httpRequest.Context(), request))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httpRequest)
	return response
}

func validCatalogPublishRequest() PublishApplyRequest {
	mrp := int64(12000)
	selling := int64(9900)
	request := PublishApplyRequest{
		StoreID:             publishStoreID,
		OutletID:            publishOutletID,
		SourceImportRunID:   publishImportRunID,
		Approved:            true,
		ApprovedEvidenceRef: publishApprovalRef,
		ApprovedByActorID:   publishApprovedActor,
		ApprovedAt:          fixedPublishNow().Add(-time.Minute),
		Rows: []PublishApplyRow{{
			Category: PublishCategoryInput{
				CategoryID:  publishCategoryID,
				DisplayName: "Staples",
				SortOrder:   10,
				Status:      string(CategoryStatusActive),
			},
			Product: PublishProductInput{
				ProductID:     publishProductID,
				DisplayName:   "Basmati Rice",
				Brand:         "Zapna",
				PackSize:      "1 kg",
				UnitOfMeasure: "kg",
				Barcode:       "8901234567890",
				LocalSKU:      "RICE-001",
				ImageUploadID: publishImageUploadID,
				Status:        string(ProductStatusPublished),
			},
			Listing: PublishListingInput{
				ListingID:         publishListingID,
				ProductID:         publishProductID,
				CategoryID:        publishCategoryID,
				MRPPaise:          &mrp,
				SellingPricePaise: &selling,
				IsOrderable:       true,
				Status:            string(ListingStatusPublished),
				Version:           1,
			},
			Stock: PublishStockInput{
				StockSnapshotID:   publishStockSnapshot,
				ListingID:         publishListingID,
				QuantityAvailable: "4.000",
				StockState:        string(StockStateInStock),
				FreshnessAt:       fixedPublishNow().Add(-2 * time.Minute),
				Version:           1,
			},
			Compatibility: PublishApplyCompatibilityFacts{
				CatalogKind:       CatalogKindPackaged,
				PrimaryImageState: PrimaryImageStateReady,
			},
		}},
	}
	request.ApprovedEvidenceHash = publishSafeHash("v2-025:preview:" + request.SourceImportRunID + ":" + request.ApprovedEvidenceRef)
	return request
}

func catalogPublishRequestForRun(sourceImportRunID string, approvalRef string) PublishApplyRequest {
	request := validCatalogPublishRequest()
	request.SourceImportRunID = sourceImportRunID
	request.ApprovedEvidenceRef = approvalRef
	request.ApprovedEvidenceHash = publishSafeHash("v2-025:preview:" + request.SourceImportRunID + ":" + request.ApprovedEvidenceRef)
	return request
}

func testPublishScopeResolver(*http.Request) (PublishApplyScope, error) {
	return PublishApplyScope{
		TenantID:  publishTenantID,
		StoreID:   publishStoreID,
		OutletID:  publishOutletID,
		RequestID: publishRequestID,
		ActorID:   publishActorID,
	}, nil
}

func testPublishApprovalVerifier(store PublishApprovalEvidenceStore) PublishApprovalVerifier {
	return NewStoredPublishApprovalVerifier(store)
}

type revokingApprovalPublishDataSource struct {
	*MemoryPublishApplyDataSource
	record  PublishApprovedApplyRecord
	revoked bool
}

func (s *revokingApprovalPublishDataSource) WithTenant(ctx context.Context, tenant coredb.TenantContext, fn func(context.Context, PublishApplyQueries) error) error {
	if !s.revoked {
		revoked := s.record
		revoked.State = "revoked"
		s.SetApprovedPublish(revoked)
		s.revoked = true
	}
	return s.MemoryPublishApplyDataSource.WithTenant(ctx, tenant, fn)
}

type failingApprovalEvidenceStore struct {
	err error
}

func (s failingApprovalEvidenceStore) ReadApprovedPublish(context.Context, PublishApprovalLookup) (PublishApprovedApplyRecord, error) {
	return PublishApprovedApplyRecord{}, s.err
}

type failingTransactionApprovalPublishDataSource struct {
	*MemoryPublishApplyDataSource
	err error
}

func (s *failingTransactionApprovalPublishDataSource) WithTenant(ctx context.Context, tenant coredb.TenantContext, fn func(context.Context, PublishApplyQueries) error) error {
	return s.MemoryPublishApplyDataSource.WithTenant(ctx, tenant, func(ctx context.Context, queries PublishApplyQueries) error {
		return fn(ctx, failingApprovalPublishQueries{PublishApplyQueries: queries, err: s.err})
	})
}

type failingApprovalPublishQueries struct {
	PublishApplyQueries
	err error
}

func (q failingApprovalPublishQueries) ReadApprovedPublish(context.Context, PublishApprovalLookup) (PublishApprovedApplyRecord, error) {
	return PublishApprovedApplyRecord{}, q.err
}

func testApprovedPublishRecord(request PublishApplyRequest) PublishApprovedApplyRecord {
	return PublishApprovedApplyRecord{
		TenantID:             publishTenantID,
		StoreID:              publishStoreID,
		OutletID:             publishOutletID,
		SourceImportRunID:    request.SourceImportRunID,
		ApprovedEvidenceRef:  request.ApprovedEvidenceRef,
		ApprovedEvidenceHash: request.ApprovedEvidenceHash,
		ApprovedRowsHash:     ComputePublishApprovedRowsHash(request.Rows),
		ApprovedByActorID:    request.ApprovedByActorID,
		ApprovedAt:           request.ApprovedAt.UTC(),
		ApprovedRowCount:     len(request.Rows),
		State:                PublishApprovalStateApproved,
	}
}

func fixedPublishNow() time.Time {
	return time.Date(2026, 7, 9, 12, 0, 0, 0, time.UTC)
}

func assertPublishProblem(t *testing.T, response *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if response.Code != status {
		t.Fatalf("status = %d, want %d: %s", response.Code, status, response.Body.String())
	}
	var problem api.Problem
	if err := json.Unmarshal(response.Body.Bytes(), &problem); err != nil {
		t.Fatalf("problem response is not JSON: %v; body=%s", err, response.Body.String())
	}
	if problem.Code != code {
		t.Fatalf("problem code = %q, want %q; body=%s", problem.Code, code, response.Body.String())
	}
}

func sameStringSequence(left []string, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
