package importparser

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/uploads"
)

// ParseRunEnqueuer is implemented by the V2-004 job adapter. Plan 11 owns the
// concrete River job registration; this seam keeps creation and enqueue in the
// same tenant transaction without introducing a second queue foundation.
type ParseRunEnqueuer interface {
	EnqueueParseRunTx(context.Context, coredb.Tx, ParseRunJob) error
}

type PostgresParseRunStartStore struct {
	beginner    coredb.Beginner
	enqueuer    ParseRunEnqueuer
	idempotency *idempotency.PostgresStore
	audit       audit.TxWriter
}

func NewPostgresParseRunStartStore(beginner coredb.Beginner, enqueuer ParseRunEnqueuer) *PostgresParseRunStartStore {
	return &PostgresParseRunStartStore{
		beginner: beginner, enqueuer: enqueuer,
		idempotency: idempotency.NewPostgresStore(beginner), audit: audit.NewPostgresWriter(beginner),
	}
}

func (store *PostgresParseRunStartStore) WithParseRunTenant(
	ctx context.Context,
	request uploads.UploadRequestContext,
	fn func(context.Context, ParseRunStartTransaction) error,
) error {
	if store == nil || store.beginner == nil || store.enqueuer == nil || store.idempotency == nil || store.audit == nil || fn == nil {
		return ErrParseRunConfiguration
	}
	err := coredb.WithTenant(ctx, store.beginner, coredb.TenantContext{
		TenantID: request.Scope.TenantID, RequestID: request.RequestID, ActorID: request.ActorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		return fn(ctx, postgresParseRunStartTransaction{
			tx: tx, queries: coredb.New(tx), enqueuer: store.enqueuer,
			idempotency: store.idempotency, audit: store.audit,
		})
	})
	if err != nil {
		return err
	}
	return idempotency.CommitStoredResponseCompletion(ctx)
}

type postgresParseRunStartTransaction struct {
	tx          coredb.Tx
	queries     *coredb.Queries
	enqueuer    ParseRunEnqueuer
	idempotency *idempotency.PostgresStore
	audit       audit.TxWriter
}

func (transaction postgresParseRunStartTransaction) GuardSnapshot(ctx context.Context, scope uploads.Scope) (GuardSnapshot, error) {
	rows, err := transaction.queries.GetImportParserGuardSnapshot(ctx, transaction.tx, coredb.GetImportParserGuardSnapshotParams{
		TenantID: parseRunUUID(scope.TenantID), StoreID: parseRunUUID(scope.StoreID), OutletID: parseRunUUID(scope.OutletID),
	})
	if err != nil {
		return nil, err
	}
	snapshot := make(GuardSnapshot, len(rows))
	for _, row := range rows {
		snapshot[GuardKey(row.GuardKey)] = row.Enabled
	}
	return snapshot, nil
}

func (transaction postgresParseRunStartTransaction) CreateParseRun(ctx context.Context, record ParseRunRecord) (ParseRunCreated, error) {
	if !validImportKind(record.ImportKind) {
		return ParseRunCreated{}, errors.New("parse-run import kind is invalid")
	}
	uploadSHA256, err := storedParseRunUploadSHA256(record.UploadSHA256)
	if err != nil {
		return ParseRunCreated{}, err
	}
	created, err := transaction.queries.CreateImportParseRunV2(ctx, transaction.tx, coredb.CreateImportParseRunV2Params{
		TenantID: parseRunUUID(record.Scope.TenantID), StoreID: parseRunUUID(record.Scope.StoreID), OutletID: parseRunUUID(record.Scope.OutletID),
		ParseRunID: parseRunUUID(record.ParseRunID), UploadID: parseRunUUID(record.UploadID), UploadSha256: uploadSHA256,
		ParserVersion: record.ParserVersion, SourceFormat: string(record.SourceFormat), ImportKind: string(record.ImportKind),
		StartedByActorID: record.StartedByActorID,
	})
	if err != nil {
		return ParseRunCreated{}, err
	}
	if err := requireParseRunUUID(created.ParseRunID, record.ParseRunID); err != nil {
		return ParseRunCreated{}, err
	}
	persistedKind := ImportKind(created.ImportKind)
	if !validImportKind(persistedKind) {
		return ParseRunCreated{}, errors.New("parse-run insert returned invalid import kind")
	}
	return ParseRunCreated{ImportKind: persistedKind, Version: created.Version}, nil
}

func storedParseRunUploadSHA256(value string) (string, error) {
	if !readinessSHA256Pattern.MatchString(value) {
		return "", errors.New("parse-run upload checksum is invalid")
	}
	return "sha256:" + value, nil
}

func (transaction postgresParseRunStartTransaction) EnqueueParseRun(ctx context.Context, job ParseRunJob) error {
	if transaction.enqueuer == nil || transaction.tx == nil {
		return ErrParseRunConfiguration
	}
	return transaction.enqueuer.EnqueueParseRunTx(ctx, transaction.tx, job)
}

func (transaction postgresParseRunStartTransaction) WriteAudit(ctx context.Context, entry audit.Entry) error {
	return audit.RequiredWriteTx(ctx, transaction.audit, transaction.tx, entry)
}

func (transaction postgresParseRunStartTransaction) CompleteStoredResponse(ctx context.Context, completion idempotency.StoredResponseCompletion) error {
	if transaction.idempotency == nil || transaction.tx == nil {
		return ErrParseRunConfiguration
	}
	return transaction.idempotency.CompleteStoredResponseTx(ctx, transaction.tx, completion)
}

func parseRunUUID(value string) pgtype.UUID {
	parsed, err := uuid.Parse(value)
	if err != nil {
		return pgtype.UUID{}
	}
	return pgtype.UUID{Bytes: parsed, Valid: true}
}

func requireParseRunUUID(value pgtype.UUID, expected string) error {
	if !value.Valid {
		return errors.New("parse-run insert returned no id")
	}
	if uuid.UUID(value.Bytes).String() != expected {
		return errors.New("parse-run insert returned mismatched id")
	}
	return nil
}
