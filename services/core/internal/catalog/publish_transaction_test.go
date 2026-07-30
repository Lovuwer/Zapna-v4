package catalog

import (
	"context"
	"errors"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

func TestCatalogPublishTransactionStagesCatalogBeforeProjectionAndFinalize(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	store.SetApprovedPublish(testApprovedPublishRecord(request))

	err := store.WithTenant(context.Background(), publishTenantContext(testCatalogPublishScope()), func(ctx context.Context, queries PublishApplyQueries) error {
		publisher := newCatalogPublishTransaction(queries, fixedPublishNow, func() string { return publishLedgerID })
		prepared, err := publisher.Prepare(ctx, testCatalogPublishCommand(request))
		if err != nil {
			return err
		}
		if err := publisher.ApplyCatalog(ctx, prepared); err != nil {
			return err
		}

		bootstrap, err := queries.ReadCatalogStockProjection(ctx, prepared.catalogScope(), publishListingID)
		if err != nil {
			return err
		}
		if bootstrap.QuantityAvailable != "0.000" ||
			bootstrap.StockState != string(StockStateUnknown) ||
			bootstrap.SourceImportRunID != catalogStockBootstrapSourceImportRunID ||
			!bootstrap.FreshnessAt.Equal(catalogStockBootstrapFreshness) ||
			bootstrap.Version != 1 {
			t.Fatalf("bootstrap stock = %#v, want zero/unknown version one", bootstrap)
		}

		projected, err := queries.UpsertStockSnapshot(ctx, prepared.params.stocks[0])
		if err != nil {
			return err
		}
		if projected.Version != 2 {
			t.Fatalf("projected stock version = %d, want bootstrap rebase version 2", projected.Version)
		}
		verification, err := NewCatalogStockProjectionVerification(
			prepared.catalogScope(),
			[]CatalogStockProjectionResult{catalogStockProjectionResult(projected)},
		)
		if err != nil {
			return err
		}
		response, err := publisher.Finalize(ctx, prepared, verification)
		if err != nil {
			return err
		}
		if response.PublishLedgerID != publishLedgerID || response.Classification != PublishClassificationApplied {
			t.Fatalf("final response = %#v", response)
		}
		if _, err := publisher.Finalize(ctx, prepared, verification); !errors.Is(err, ErrCatalogPublishInvalidStage) {
			t.Fatalf("second finalize error = %v, want invalid stage", err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("staged publish: %v", err)
	}
	if got := len(store.Ledgers()); got != 1 {
		t.Fatalf("ledger count = %d, want 1", got)
	}
}

func TestCatalogPublishTransactionRejectsDirectBootstrapFinalizeAndRollsBack(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	store.SetApprovedPublish(testApprovedPublishRecord(request))

	err := store.WithTenant(context.Background(), publishTenantContext(testCatalogPublishScope()), func(ctx context.Context, queries PublishApplyQueries) error {
		publisher := newCatalogPublishTransaction(queries, fixedPublishNow, func() string { return publishLedgerID })
		prepared, err := publisher.Prepare(ctx, testCatalogPublishCommand(request))
		if err != nil {
			return err
		}
		if err := publisher.ApplyCatalog(ctx, prepared); err != nil {
			return err
		}
		bootstrap, err := queries.ReadCatalogStockProjection(ctx, prepared.catalogScope(), publishListingID)
		if err != nil {
			return err
		}
		mismatched, err := NewCatalogStockProjectionVerification(
			prepared.catalogScope(),
			[]CatalogStockProjectionResult{catalogStockProjectionResult(bootstrap)},
		)
		if err != nil {
			return err
		}
		if _, err := publisher.Finalize(ctx, prepared, mismatched); !errors.Is(err, ErrCatalogPublishProjectionMismatch) {
			t.Fatalf("mismatched finalize error = %v, want %v", err, ErrCatalogPublishProjectionMismatch)
		}
		return ErrCatalogPublishProjectionMismatch
	})
	if !errors.Is(err, ErrCatalogPublishProjectionMismatch) {
		t.Fatalf("transaction error = %v, want projection mismatch", err)
	}
	if len(store.Ledgers()) != 0 || len(store.AuditEntries()) != 0 || len(store.stocks) != 0 || len(store.listings) != 0 {
		t.Fatalf("failed staged publish persisted state: ledgers=%d audits=%d stocks=%d listings=%d",
			len(store.Ledgers()), len(store.AuditEntries()), len(store.stocks), len(store.listings))
	}
}

func TestCatalogPublishTransactionPreparedValueIsSingleUseAndTransactionBound(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	queries := newMemoryPublishApplyQueriesForTest(store)
	first := newCatalogPublishTransaction(queries, fixedPublishNow, func() string { return publishLedgerID })
	second := newCatalogPublishTransaction(queries, fixedPublishNow, func() string { return publishLedgerID })

	prepared, err := first.Prepare(context.Background(), testCatalogPublishCommand(request))
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	if err := second.ApplyCatalog(context.Background(), prepared); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("cross-transaction apply error = %v, want invalid stage", err)
	}
	if err := first.ApplyCatalog(context.Background(), prepared); err != nil {
		t.Fatalf("apply catalog: %v", err)
	}
	if err := first.ApplyCatalog(context.Background(), prepared); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("second apply error = %v, want invalid stage", err)
	}
	if _, err := second.Finalize(context.Background(), prepared, CatalogStockProjectionVerification{}); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("cross-transaction finalize error = %v, want invalid stage", err)
	}
}

func TestCatalogPublishTransactionCopyCannotBypassSingleUseLifecycle(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	queries := newMemoryPublishApplyQueriesForTest(store)
	publisher := newCatalogPublishTransaction(queries, fixedPublishNow, func() string { return publishLedgerID })
	prepared, err := publisher.Prepare(context.Background(), testCatalogPublishCommand(request))
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}

	applyCopy := *prepared
	if err := publisher.ApplyCatalog(context.Background(), &applyCopy); err != nil {
		t.Fatalf("apply through copied handle: %v", err)
	}
	if err := publisher.ApplyCatalog(context.Background(), prepared); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("original handle repeated apply error = %v, want invalid stage", err)
	}

	projectionCopy := *prepared
	verification, err := publisher.applyLegacyStockProjection(context.Background(), &projectionCopy)
	if err != nil {
		t.Fatalf("legacy projection through copied handle: %v", err)
	}
	if _, err := publisher.applyLegacyStockProjection(context.Background(), prepared); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("original handle repeated legacy projection error = %v, want invalid stage", err)
	}

	finalizeCopy := *prepared
	response, err := publisher.Finalize(context.Background(), &finalizeCopy, verification)
	if err != nil {
		t.Fatalf("finalize through copied handle: %v", err)
	}
	if response.MutationCounts.Created.Category != 1 ||
		response.MutationCounts.Created.Product != 1 ||
		response.MutationCounts.Created.Listing != 1 ||
		response.MutationCounts.Created.Stock != 1 {
		t.Fatalf("copied-handle mutation counts = %#v, want shared created counts", response.MutationCounts)
	}
	if _, err := publisher.Finalize(context.Background(), prepared, verification); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("original handle repeated finalize error = %v, want invalid stage", err)
	}
}

func TestCatalogPublishTransactionConcurrentApplyAllowsOneWriter(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	queries := newMemoryPublishApplyQueriesForTest(store)
	barrier := &catalogPublishStageBarrierQueries{
		PublishApplyQueries: queries,
		applyEntered:        make(chan struct{}),
		applyRelease:        make(chan struct{}),
	}
	applyReleased := false
	defer func() {
		if !applyReleased {
			close(barrier.applyRelease)
		}
	}()
	publisher := newCatalogPublishTransaction(barrier, fixedPublishNow, func() string { return publishLedgerID })
	prepared, err := publisher.Prepare(context.Background(), testCatalogPublishCommand(request))
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	firstResult := make(chan error, 1)
	go func() {
		firstResult <- publisher.ApplyCatalog(context.Background(), prepared)
	}()
	<-barrier.applyEntered

	if err := publisher.ApplyCatalog(context.Background(), prepared); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("competing apply error = %v, want invalid stage", err)
	}
	if calls := barrier.applyCalls.Load(); calls != 1 {
		t.Fatalf("query entries before first apply release = %d, want exactly one", calls)
	}
	close(barrier.applyRelease)
	applyReleased = true
	if err := <-firstResult; err != nil {
		t.Fatalf("winning apply: %v", err)
	}
}

func TestCatalogPublishTransactionConcurrentFinalizeAllowsOneReceiptWriter(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	queries := newMemoryPublishApplyQueriesForTest(store)
	barrier := &catalogPublishStageBarrierQueries{PublishApplyQueries: queries}
	publisher := newCatalogPublishTransaction(barrier, fixedPublishNow, func() string { return publishLedgerID })
	prepared, err := publisher.Prepare(context.Background(), testCatalogPublishCommand(request))
	if err != nil {
		t.Fatalf("prepare: %v", err)
	}
	if err := publisher.ApplyCatalog(context.Background(), prepared); err != nil {
		t.Fatalf("apply catalog: %v", err)
	}
	projected, err := barrier.UpsertStockSnapshot(context.Background(), prepared.params.stocks[0])
	if err != nil {
		t.Fatalf("project stock: %v", err)
	}
	verification, err := NewCatalogStockProjectionVerification(
		prepared.catalogScope(),
		[]CatalogStockProjectionResult{catalogStockProjectionResult(projected)},
	)
	if err != nil {
		t.Fatalf("projection verification: %v", err)
	}
	barrier.finalizeEntered = make(chan struct{})
	barrier.finalizeRelease = make(chan struct{})
	finalizeReleased := false
	defer func() {
		if !finalizeReleased {
			close(barrier.finalizeRelease)
		}
	}()
	firstResult := make(chan error, 1)
	go func() {
		_, err := publisher.Finalize(context.Background(), prepared, verification)
		firstResult <- err
	}()
	<-barrier.finalizeEntered

	if _, err := publisher.Finalize(context.Background(), prepared, verification); !errors.Is(err, ErrCatalogPublishInvalidStage) {
		t.Fatalf("competing finalize error = %v, want invalid stage", err)
	}
	if calls := barrier.finalizeCalls.Load(); calls != 1 {
		t.Fatalf("projection reads before first finalize release = %d, want exactly one", calls)
	}
	close(barrier.finalizeRelease)
	finalizeReleased = true
	if err := <-firstResult; err != nil {
		t.Fatalf("winning finalize: %v", err)
	}
}

type catalogPublishStageBarrierQueries struct {
	PublishApplyQueries
	applyEntered    chan struct{}
	applyRelease    chan struct{}
	applyCalls      atomic.Int32
	finalizeEntered chan struct{}
	finalizeRelease chan struct{}
	finalizeCalls   atomic.Int32
}

func (queries *catalogPublishStageBarrierQueries) CatalogPublishEntityExists(
	ctx context.Context,
	scope CatalogScope,
	kind PublishEntityKind,
	id string,
) (bool, error) {
	if queries.applyEntered != nil {
		if queries.applyCalls.Add(1) == 1 {
			close(queries.applyEntered)
			<-queries.applyRelease
		}
	}
	return queries.PublishApplyQueries.CatalogPublishEntityExists(ctx, scope, kind, id)
}

func (queries *catalogPublishStageBarrierQueries) ReadCatalogStockProjection(
	ctx context.Context,
	scope CatalogScope,
	listingID string,
) (coredb.StockSnapshot, error) {
	if queries.finalizeEntered != nil {
		if queries.finalizeCalls.Add(1) == 1 {
			close(queries.finalizeEntered)
			<-queries.finalizeRelease
		}
	}
	return queries.PublishApplyQueries.ReadCatalogStockProjection(ctx, scope, listingID)
}

func TestCatalogPublishTransactionPublicSurfaceCannotMutateLegacyStock(t *testing.T) {
	transactionType := reflect.TypeOf(&CatalogPublishTransaction{})
	for _, forbidden := range []string{"UpsertStockSnapshot", "ApplyLegacyStockProjection", "Queries", "Tx"} {
		if _, ok := transactionType.MethodByName(forbidden); ok {
			t.Fatalf("composed transaction exposes forbidden stock/SQL method %q", forbidden)
		}
	}
}

func TestCatalogPublishTransactionLaterErrorRollsBackFinalizedWork(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	laterFailure := errors.New("later owner failed")

	err := store.WithTenant(context.Background(), publishTenantContext(testCatalogPublishScope()), func(ctx context.Context, queries PublishApplyQueries) error {
		publisher := newCatalogPublishTransaction(queries, fixedPublishNow, func() string { return publishLedgerID })
		prepared, err := publisher.Prepare(ctx, testCatalogPublishCommand(request))
		if err != nil {
			return err
		}
		if err := publisher.ApplyCatalog(ctx, prepared); err != nil {
			return err
		}
		projected, err := queries.UpsertStockSnapshot(ctx, prepared.params.stocks[0])
		if err != nil {
			return err
		}
		verification, err := NewCatalogStockProjectionVerification(
			prepared.catalogScope(),
			[]CatalogStockProjectionResult{catalogStockProjectionResult(projected)},
		)
		if err != nil {
			return err
		}
		if _, err := publisher.Finalize(ctx, prepared, verification); err != nil {
			return err
		}
		return laterFailure
	})
	if !errors.Is(err, laterFailure) {
		t.Fatalf("transaction error = %v, want %v", err, laterFailure)
	}
	if len(store.Ledgers()) != 0 || len(store.AuditEntries()) != 0 || len(store.stocks) != 0 || len(store.listings) != 0 {
		t.Fatalf("later failure persisted finalized state")
	}
}

func TestCatalogPublishTransactionAuditFailureRollsBackCatalogAndReceipt(t *testing.T) {
	store := NewMemoryPublishApplyDataSource()
	request := validCatalogPublishRequest()
	store.SetApprovedPublish(testApprovedPublishRecord(request))
	auditFailure := errors.New("catalog audit unavailable")

	err := store.WithTenant(context.Background(), publishTenantContext(testCatalogPublishScope()), func(ctx context.Context, queries PublishApplyQueries) error {
		failingQueries := catalogPublishAuditFailQueries{PublishApplyQueries: queries, err: auditFailure}
		publisher := newCatalogPublishTransaction(failingQueries, fixedPublishNow, func() string { return publishLedgerID })
		prepared, err := publisher.Prepare(ctx, testCatalogPublishCommand(request))
		if err != nil {
			return err
		}
		if err := publisher.ApplyCatalog(ctx, prepared); err != nil {
			return err
		}
		projected, err := failingQueries.UpsertStockSnapshot(ctx, prepared.params.stocks[0])
		if err != nil {
			return err
		}
		verification, err := NewCatalogStockProjectionVerification(
			prepared.catalogScope(),
			[]CatalogStockProjectionResult{catalogStockProjectionResult(projected)},
		)
		if err != nil {
			return err
		}
		_, err = publisher.Finalize(ctx, prepared, verification)
		return err
	})
	if !errors.Is(err, auditFailure) {
		t.Fatalf("transaction error = %v, want %v", err, auditFailure)
	}
	if len(store.Ledgers()) != 0 || len(store.AuditEntries()) != 0 || len(store.stocks) != 0 || len(store.listings) != 0 {
		t.Fatal("audit failure persisted staged catalog or receipt")
	}
}

type catalogPublishAuditFailQueries struct {
	PublishApplyQueries
	err error
}

func (queries catalogPublishAuditFailQueries) AppendAudit(context.Context, audit.Entry) error {
	return queries.err
}

func testCatalogPublishScope() PublishApplyScope {
	scope, err := testPublishScopeResolver(nil)
	if err != nil {
		panic(err)
	}
	return scope
}

func testCatalogPublishCommand(request PublishApplyRequest) CatalogPublishCommand {
	request.IdempotencyKeyHash = publishIdempotencyRef
	return catalogPublishCommandFromLegacy(testCatalogPublishScope(), request)
}

func newMemoryPublishApplyQueriesForTest(store *MemoryPublishApplyDataSource) *memoryPublishApplyQueries {
	return &memoryPublishApplyQueries{
		parent:                store,
		listingSeq:            cloneInt64Map(store.listingSeq),
		stockSeq:              cloneInt64Map(store.stockSeq),
		ledgerClassifications: map[string]string{},
		storedReplays:         map[string]idempotency.Record{},
	}
}
