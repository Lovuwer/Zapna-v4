package catalog

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

func TestPublishPostgresRuntimePassesSameCallerTransactionToReadinessAndCompletion(t *testing.T) {
	tx := &catalogRuntimeTestTx{}
	resolver := &catalogRuntimeReadinessRecorder{}
	completer := &catalogRuntimeCompletionRecorder{}
	verifier := &catalogRuntimeReplayRecorder{}
	queries := newPublishApplyPostgresQueries(tx, PublishApplyPostgresRuntime{
		ImageReadinessResolver:  resolver,
		StoredResponseCompleter: completer,
		StoredResponseVerifier:  verifier,
	})

	if _, err := queries.ResolveProductImageReadiness(
		context.Background(),
		CatalogScope{TenantID: publishTenantID, StoreID: publishStoreID, OutletID: publishOutletID},
		publishImageUploadID,
		ImageReadinessPurposeCatalogPublish,
	); err != nil {
		t.Fatalf("resolve product image readiness: %v", err)
	}
	completion := idempotency.StoredResponseCompletion{
		TenantID:       publishTenantID,
		Scope:          "catalog.publish.apply.v1",
		Key:            publishReplayToken,
		RequestHash:    "request-hash",
		ResponseStatus: 202,
		ResponseBody:   []byte("{\"ok\":true}\n"),
	}
	if err := queries.CompleteStoredResponse(context.Background(), completion); err != nil {
		t.Fatalf("complete stored response: %v", err)
	}
	if _, err := queries.LoadStoredReplay(
		context.Background(),
		completion.TenantID,
		completion.Scope,
		completion.Key,
		completion.RequestHash,
	); err != nil {
		t.Fatalf("load stored replay: %v", err)
	}
	if resolver.tx != tx {
		t.Fatalf("readiness transaction = %p, want exact caller transaction %p", resolver.tx, tx)
	}
	if completer.tx != tx {
		t.Fatalf("completion transaction = %p, want exact caller transaction %p", completer.tx, tx)
	}
	if verifier.tx != tx {
		t.Fatalf("replay verification transaction = %p, want exact caller transaction %p", verifier.tx, tx)
	}
	if resolver.calls != 1 || completer.calls != 1 || verifier.calls != 1 {
		t.Fatalf("runtime calls readiness=%d completion=%d replay=%d, want 1/1/1", resolver.calls, completer.calls, verifier.calls)
	}
}

func TestBindCatalogPublishTransactionUsesExactCallerTransactionWithoutBeginningAnother(t *testing.T) {
	tx := &catalogRuntimeTestTx{}
	publisher, err := BindCatalogPublishTransaction(tx)
	if err != nil {
		t.Fatalf("bind catalog publish transaction: %v", err)
	}
	queries, ok := publisher.queries.(publishApplyPostgresQueries)
	if !ok {
		t.Fatalf("bound query type = %T, want publishApplyPostgresQueries", publisher.queries)
	}
	if queries.tx != tx {
		t.Fatalf("bound transaction = %p, want exact caller transaction %p", queries.tx, tx)
	}
	if _, err := BindCatalogPublishTransaction(nil); err == nil {
		t.Fatal("nil caller transaction was accepted")
	}
}

func TestCatalogReadRuntimesPassExactCallerTransactionAndRejectNilResolver(t *testing.T) {
	tx := &catalogRuntimeTestTx{}
	resolver := &catalogRuntimeReadinessRecorder{}
	scope := CatalogScope{TenantID: publishTenantID, StoreID: publishStoreID, OutletID: publishOutletID}

	readQueries := postgresPublishedReadQueries{
		tx:      tx,
		runtime: PublishedReadPostgresRuntime{ImageReadinessResolver: resolver},
	}
	if _, err := readQueries.ResolveProductImageReadinessBatch(
		context.Background(), scope, []string{publishImageUploadID}, ImageReadinessPurposeCustomerList,
	); err != nil {
		t.Fatalf("resolve list image readiness: %v", err)
	}
	if _, err := readQueries.ResolveProductImageReadiness(
		context.Background(), scope, publishImageUploadID, ImageReadinessPurposeCustomerDetail,
	); err != nil {
		t.Fatalf("resolve detail image readiness: %v", err)
	}
	snapshotQueries := postgresSnapshotQueries{
		tx:      tx,
		runtime: SnapshotPostgresRuntime{ImageReadinessResolver: resolver},
	}
	if _, err := snapshotQueries.ResolveProductImageReadiness(
		context.Background(), scope, publishImageUploadID, ImageReadinessPurposeCheckoutSnapshot,
	); err != nil {
		t.Fatalf("resolve snapshot image readiness: %v", err)
	}
	visibilityQueries := postgresVisibilityQueries{
		tx:      tx,
		runtime: VisibilityPostgresRuntime{ImageReadinessResolver: resolver},
	}
	if _, err := visibilityQueries.ResolveProductImageReadiness(
		context.Background(), scope, publishImageUploadID, ImageReadinessPurposeVisibility,
	); err != nil {
		t.Fatalf("resolve visibility image readiness: %v", err)
	}

	if resolver.tx != tx {
		t.Fatalf("readiness transaction = %p, want exact caller transaction %p", resolver.tx, tx)
	}
	if resolver.calls != 4 {
		t.Fatalf("readiness runtime calls = %d, want list/detail/snapshot/visibility", resolver.calls)
	}

	if _, err := (postgresPublishedReadQueries{tx: tx}).ResolveProductImageReadiness(
		context.Background(), scope, publishImageUploadID, ImageReadinessPurposeCustomerDetail,
	); !errors.Is(err, ErrImageReadinessUnavailable) {
		t.Fatalf("nil detail resolver error = %v, want %v", err, ErrImageReadinessUnavailable)
	}
	if _, err := (postgresSnapshotQueries{tx: tx}).ResolveProductImageReadiness(
		context.Background(), scope, publishImageUploadID, ImageReadinessPurposeCheckoutSnapshot,
	); !errors.Is(err, ErrImageReadinessUnavailable) {
		t.Fatalf("nil snapshot resolver error = %v, want %v", err, ErrImageReadinessUnavailable)
	}
	if _, err := (postgresVisibilityQueries{tx: tx}).ResolveProductImageReadiness(
		context.Background(), scope, publishImageUploadID, ImageReadinessPurposeVisibility,
	); !errors.Is(err, ErrImageReadinessUnavailable) {
		t.Fatalf("nil visibility resolver error = %v, want %v", err, ErrImageReadinessUnavailable)
	}
}

type catalogRuntimeReadinessRecorder struct {
	tx    coredb.Tx
	calls int
}

func (r *catalogRuntimeReadinessRecorder) Resolve(
	_ context.Context,
	tx coredb.Tx,
	_ CatalogScope,
	_ string,
	_ ImageReadinessPurpose,
) (ImageReadiness, error) {
	r.tx = tx
	r.calls++
	return ImageReadiness{Ready: true, Reason: ImageReadinessReady}, nil
}

func (r *catalogRuntimeReadinessRecorder) ResolveBatch(
	_ context.Context,
	tx coredb.Tx,
	_ CatalogScope,
	uploadIDs []string,
	_ ImageReadinessPurpose,
) (map[string]ImageReadiness, error) {
	r.tx = tx
	r.calls++
	result := make(map[string]ImageReadiness, len(uploadIDs))
	for _, uploadID := range uploadIDs {
		result[uploadID] = ImageReadiness{Ready: true, Reason: ImageReadinessReady}
	}
	return result, nil
}

type catalogRuntimeCompletionRecorder struct {
	tx    coredb.Tx
	calls int
}

type catalogRuntimeReplayRecorder struct {
	tx    coredb.Tx
	calls int
}

func (r *catalogRuntimeReplayRecorder) LoadStoredReplayTx(
	_ context.Context,
	tx coredb.Tx,
	tenantID string,
	scope string,
	key string,
	requestHash string,
) (idempotency.Record, error) {
	r.tx = tx
	r.calls++
	return idempotency.Record{
		TenantID:    tenantID,
		Scope:       scope,
		Key:         key,
		RequestHash: requestHash,
		State:       idempotency.StateCompleted,
	}, nil
}

func (r *catalogRuntimeCompletionRecorder) CompleteStoredResponseTx(
	_ context.Context,
	tx coredb.Tx,
	_ idempotency.StoredResponseCompletion,
) error {
	r.tx = tx
	r.calls++
	return nil
}

type catalogRuntimeTestTx struct{}

func (*catalogRuntimeTestTx) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (*catalogRuntimeTestTx) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("catalog runtime test transaction query is not implemented")
}

func (*catalogRuntimeTestTx) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func (*catalogRuntimeTestTx) Commit(context.Context) error {
	return nil
}

func (*catalogRuntimeTestTx) Rollback(context.Context) error {
	return nil
}
