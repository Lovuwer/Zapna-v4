package importparser

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	coredb "github.com/zapna/core/internal/db"
)

const (
	ParseRunRiverJobKind = "import_parser_parse_run"
	ParseRunRiverQueue   = "import_parser"
)

// ParseRunRiverJobArgs is the stable Plan 09 enqueue contract consumed by the
// Plan 11 worker. It contains no tenant, storage, checksum, or byte authority.
type ParseRunRiverJobArgs struct {
	ParseRunID     string               `json:"parse_run_id"`
	RequestRef     string               `json:"request_ref"`
	IdempotencyRef string               `json:"idempotency_ref"`
	TableSelection *ParseTableSelection `json:"table_selection,omitempty"`
}

func (ParseRunRiverJobArgs) Kind() string { return ParseRunRiverJobKind }

type RiverParseRunEnqueuer struct {
	client *river.Client[pgx.Tx]
}

func NewRiverParseRunEnqueuer() (*RiverParseRunEnqueuer, error) {
	// InsertTx needs only the caller-owned pgx transaction. Production injects
	// the registered Plan 11 client through NewRiverParseRunEnqueuerWithClient.
	client, err := river.NewClient(riverpgxv5.New(nil), &river.Config{})
	if err != nil {
		return nil, err
	}
	return &RiverParseRunEnqueuer{client: client}, nil
}

func NewRiverParseRunEnqueuerWithClient(client *river.Client[pgx.Tx]) (*RiverParseRunEnqueuer, error) {
	if client == nil {
		return nil, ErrParseRunConfiguration
	}
	return &RiverParseRunEnqueuer{client: client}, nil
}

func (enqueuer *RiverParseRunEnqueuer) EnqueueParseRunTx(ctx context.Context, tx coredb.Tx, job ParseRunJob) error {
	if enqueuer == nil || enqueuer.client == nil || tx == nil {
		return ErrParseRunConfiguration
	}
	pgxTx, ok := tx.(pgx.Tx)
	if !ok {
		return errors.New("parse-run enqueue requires a pgx transaction")
	}
	if strings.TrimSpace(job.ParseRunID) == "" || strings.TrimSpace(job.RequestRef) == "" || strings.TrimSpace(job.IdempotencyRef) == "" {
		return ErrParseRunConfiguration
	}
	_, err := enqueuer.client.InsertTx(ctx, pgxTx, ParseRunRiverJobArgs{
		ParseRunID: job.ParseRunID, RequestRef: job.RequestRef, IdempotencyRef: job.IdempotencyRef, TableSelection: job.TableSelection,
	}, &river.InsertOpts{Queue: ParseRunRiverQueue})
	return err
}
