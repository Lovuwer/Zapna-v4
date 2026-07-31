package importparser

import (
	"context"
	"errors"
	"testing"

	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
)

type parseRunSampleTransactionReader interface {
	SampleInputTx(
		context.Context,
		coredb.Tx,
		ParseRunReadRequest,
		string,
		int,
		audit.TxWriter,
		audit.Entry,
	) (ParseRunSample, error)
}

func TestParseRunSampleInputTxRequiresCallerOwnedTransaction(t *testing.T) {
	store := NewPostgresParseRunReadStore(nil, nil)
	_, err := store.SampleInputTx(
		context.Background(),
		nil,
		ParseRunReadRequest{},
		"00000000-0000-4000-8000-000000000001",
		1,
		nil,
		audit.Entry{},
	)
	if !errors.Is(err, ErrParseRunReadConfiguration) {
		t.Fatalf("nil transaction error = %v, want configuration error", err)
	}
}

var _ parseRunSampleTransactionReader = (*PostgresParseRunReadStore)(nil)
