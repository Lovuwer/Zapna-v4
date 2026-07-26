package commercialconfig

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/db"
)

const readCurrentSQL = `
	SELECT tenant_id::text, store_id::text, outlet_id::text,
		version, minimum_order_subtotal_paise, delivery_fee_paise,
		free_delivery_subtotal_threshold_paise
	FROM public.commerce_configuration_revision
	WHERE tenant_id = $1::uuid AND store_id = $2::uuid AND outlet_id = $3::uuid
	ORDER BY version DESC
	LIMIT 1
`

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

func readCurrent(ctx context.Context, tx db.Tx, query ReadCurrentQuery) (Facts, error) {
	var facts Facts
	err := tx.QueryRow(
		ctx,
		readCurrentSQL,
		query.Scope.TenantID,
		query.Scope.StoreID,
		query.Scope.OutletID,
	).Scan(
		&facts.Scope.TenantID,
		&facts.Scope.StoreID,
		&facts.Scope.OutletID,
		&facts.Version,
		&facts.MinimumOrderSubtotalPaise,
		&facts.DeliveryFeePaise,
		&facts.FreeDeliverySubtotalThresholdPaise,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Facts{}, ErrCurrentNotFound
		}
		return Facts{}, err
	}
	if !facts.Scope.Matches(query.Scope) || facts.Validate() != nil {
		return Facts{}, ErrCurrentCorrupt
	}
	return facts, nil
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
