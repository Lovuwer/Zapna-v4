package commercialconfig

import (
	"context"
	"errors"
	"fmt"

	"github.com/zapna/core/internal/db"
)

type postgresReader struct {
	database db.Beginner
}

type transactionReader struct {
	tx db.Tx
}

func NewPostgresReader(database db.Beginner) Reader {
	return postgresReader{database: database}
}

func NewTransactionReader(tx db.Tx) Reader {
	return transactionReader{tx: tx}
}

func NewPostgresCurrentSnapshotReader(database db.Beginner) CurrentSnapshotReader {
	return postgresReader{database: database}
}

func NewTransactionCurrentSnapshotReader(tx db.Tx) CurrentSnapshotReader {
	return transactionReader{tx: tx}
}

func (reader postgresReader) ReadCurrent(ctx context.Context, query ReadCurrentQuery) (Facts, error) {
	if err := validateReadCurrentQuery(query); err != nil {
		return Facts{}, wrapCurrentReadError(query.RequestID, err)
	}
	if reader.database == nil {
		return Facts{}, wrapCurrentReadError(query.RequestID, ErrCurrentRead)
	}

	var facts Facts
	err := db.WithTenant(ctx, reader.database, db.TenantContext{
		TenantID:  query.Scope.TenantID,
		RequestID: query.RequestID,
		ActorID:   query.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var err error
		facts, err = readCurrent(ctx, tx, query)
		return err
	})
	if err != nil {
		return Facts{}, wrapCurrentReadError(query.RequestID, safeCurrentReadError(err))
	}
	return facts, nil
}

func (reader postgresReader) ReadCurrentSnapshot(
	ctx context.Context,
	query ReadCurrentQuery,
) (CurrentSnapshot, error) {
	if err := validateReadCurrentQuery(query); err != nil {
		return CurrentSnapshot{}, wrapCurrentReadError(query.RequestID, err)
	}
	if reader.database == nil {
		return CurrentSnapshot{}, wrapCurrentReadError(query.RequestID, ErrCurrentRead)
	}

	var snapshot CurrentSnapshot
	err := db.WithTenant(ctx, reader.database, db.TenantContext{
		TenantID: query.Scope.TenantID, RequestID: query.RequestID, ActorID: query.ActorID,
	}, func(ctx context.Context, tx db.Tx) error {
		var err error
		snapshot, err = readCurrentSnapshot(ctx, tx, query.Scope)
		return err
	})
	if err != nil {
		return CurrentSnapshot{}, wrapCurrentReadError(query.RequestID, safeCurrentReadError(err))
	}
	return snapshot, nil
}

func (reader transactionReader) ReadCurrent(ctx context.Context, query ReadCurrentQuery) (Facts, error) {
	if err := validateReadCurrentQuery(query); err != nil {
		return Facts{}, wrapCurrentReadError(query.RequestID, err)
	}
	if reader.tx == nil {
		return Facts{}, wrapCurrentReadError(query.RequestID, ErrCurrentRead)
	}
	facts, err := readCurrent(ctx, reader.tx, query)
	if err != nil {
		return Facts{}, wrapCurrentReadError(query.RequestID, safeCurrentReadError(err))
	}
	return facts, nil
}

func (reader transactionReader) ReadCurrentSnapshot(
	ctx context.Context,
	query ReadCurrentQuery,
) (CurrentSnapshot, error) {
	if err := validateReadCurrentQuery(query); err != nil {
		return CurrentSnapshot{}, wrapCurrentReadError(query.RequestID, err)
	}
	if reader.tx == nil {
		return CurrentSnapshot{}, wrapCurrentReadError(query.RequestID, ErrCurrentRead)
	}
	snapshot, err := readCurrentSnapshot(ctx, reader.tx, query.Scope)
	if err != nil {
		return CurrentSnapshot{}, wrapCurrentReadError(query.RequestID, safeCurrentReadError(err))
	}
	return snapshot, nil
}

func readCurrent(ctx context.Context, tx db.Tx, query ReadCurrentQuery) (Facts, error) {
	snapshot, err := readCurrentSnapshot(ctx, tx, query.Scope)
	if err != nil {
		return Facts{}, err
	}
	if !snapshot.OutletExists || !snapshot.Configured {
		return Facts{}, ErrCurrentNotFound
	}
	return snapshot.Facts, nil
}

func safeCurrentReadError(err error) error {
	for _, stable := range []error{
		ErrInvalidScope,
		ErrInvalidReadQuery,
		ErrCurrentNotFound,
		ErrCurrentCorrupt,
		ErrCurrentRead,
	} {
		if errors.Is(err, stable) {
			return stable
		}
	}
	if errors.Is(err, context.Canceled) {
		return fmt.Errorf("%w: %w", ErrCurrentRead, context.Canceled)
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrCurrentRead, context.DeadlineExceeded)
	}
	return ErrCurrentRead
}

func wrapCurrentReadError(requestID string, err error) error {
	return fmt.Errorf("read current commercial configuration request %q: %w", requestID, err)
}
