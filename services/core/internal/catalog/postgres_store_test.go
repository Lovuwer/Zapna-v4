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
	queries := newPublishApplyPostgresQueries(tx, PublishApplyPostgresRuntime{
		ImageReadinessResolver:  resolver,
		StoredResponseCompleter: completer,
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
	if resolver.tx != tx {
		t.Fatalf("readiness transaction = %p, want exact caller transaction %p", resolver.tx, tx)
	}
	if completer.tx != tx {
		t.Fatalf("completion transaction = %p, want exact caller transaction %p", completer.tx, tx)
	}
	if resolver.calls != 1 || completer.calls != 1 {
		t.Fatalf("runtime calls readiness=%d completion=%d, want 1/1", resolver.calls, completer.calls)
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
