package catalogimport

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/db"
)

type ApplyOutcomeReadSession struct {
	tx      db.Tx
	queries *db.Queries
	scope   Scope
	pgScope postgresScope
}

func BindApplyOutcomeRead(ctx context.Context, tx db.Tx, scope Scope) (*ApplyOutcomeReadSession, error) {
	if ctx == nil || tx == nil {
		return nil, ErrImportRunNotFound
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	normalized, err := scope.normalize()
	if err != nil {
		return nil, err
	}
	pgTenant, err := postgresUUID(normalized.TenantID)
	if err != nil {
		return nil, err
	}
	pgStore, err := postgresUUID(normalized.StoreID)
	if err != nil {
		return nil, err
	}
	pgOutlet, err := postgresUUID(normalized.OutletID)
	if err != nil {
		return nil, err
	}
	if err := verifyApplyOutcomeTransactionScope(ctx, tx, normalized); err != nil {
		return nil, err
	}
	return &ApplyOutcomeReadSession{
		tx: tx, queries: db.New(nil), scope: normalized,
		pgScope: postgresScope{tenantID: pgTenant, storeID: pgStore, outletID: pgOutlet},
	}, nil
}

func (session *ApplyOutcomeReadSession) Read(ctx context.Context, query ApplyOutcomeReadQuery) (ApplyOutcomeRead, error) {
	if ctx == nil || session == nil || session.tx == nil || session.queries == nil {
		return ApplyOutcomeRead{}, ErrImportRunNotFound
	}
	if err := ctx.Err(); err != nil {
		return ApplyOutcomeRead{}, err
	}
	importRunID, err := normalizeUUID("import_run_id", query.ImportRunID)
	if err != nil {
		return ApplyOutcomeRead{}, err
	}
	if err := verifyApplyOutcomeTransactionScope(ctx, session.tx, session.scope); err != nil {
		return ApplyOutcomeRead{}, err
	}
	pgImportRunID, err := postgresUUID(importRunID)
	if err != nil {
		return ApplyOutcomeRead{}, err
	}
	row, err := session.queries.ReadCatalogImportApplyOutcome(ctx, session.tx, db.ReadCatalogImportApplyOutcomeParams{
		TenantID: session.pgScope.tenantID, StoreID: session.pgScope.storeID,
		OutletID: session.pgScope.outletID, ImportRunID: pgImportRunID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ApplyOutcomeRead{}, ErrImportRunNotFound
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ApplyOutcomeRead{}, ctxErr
		}
		return ApplyOutcomeRead{}, err
	}
	return normalizeApplyOutcomeRead(rawApplyOutcomeRow(row))
}

func (store *PostgresStore) ReadApplyOutcome(ctx context.Context, scope Scope, query ApplyOutcomeReadQuery) (ApplyOutcomeRead, error) {
	var result ApplyOutcomeRead
	err := store.withTenant(ctx, scope, func(ctx context.Context, tx db.Tx, _ *db.Queries, _ postgresScope) error {
		session, err := BindApplyOutcomeRead(ctx, tx, scope)
		if err != nil {
			return err
		}
		result, err = session.Read(ctx, query)
		return err
	})
	return result, err
}

func verifyApplyOutcomeTransactionScope(ctx context.Context, tx db.Tx, scope Scope) error {
	var tenantID string
	if err := tx.QueryRow(ctx, "SELECT COALESCE(current_setting('app.tenant_id', true), '')").Scan(&tenantID); err != nil {
		return err
	}
	if tenantID != scope.TenantID {
		return ErrImportRunNotFound
	}
	var outletID pgtype.UUID
	if err := tx.QueryRow(ctx, `SELECT outlet_id
		FROM outlet
		WHERE tenant_id=$1::uuid AND store_id=$2::uuid AND outlet_id=$3::uuid`,
		scope.TenantID, scope.StoreID, scope.OutletID).Scan(&outletID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrImportRunNotFound
		}
		return err
	}
	if postgresUUIDString(outletID) != scope.OutletID {
		return ErrImportRunNotFound
	}
	return nil
}

func rawApplyOutcomeRow(row db.ReadCatalogImportApplyOutcomeRow) applyOutcomeRawRow {
	return applyOutcomeRawRow{
		importRunID: postgresUUIDString(row.ImportRunID), importRunState: row.ImportRunState,
		importRunVersion: row.ImportRunVersion, selectedEvidenceCount: row.SelectedEvidenceCount,
		selectedApplyLedgerCount: row.SelectedApplyLedgerCount, linkedReceiptCount: row.LinkedReceiptCount,
		applyLedgerID: uuidValue(row.ApplyLedgerID), applyState: textValue(row.ApplyState),
		applyLedgerVersion: int8Value(row.ApplyLedgerVersion), approvedRows: int4Value(row.ApprovedRowCount),
		createdProducts: int4Value(row.CreatedProductCount), updatedListings: int4Value(row.UpdatedListingCount),
		updatedStock: int4Value(row.UpdatedStockCount), stockRebaseExceptions: int4Value(row.StockRebaseExceptionCount),
		identityBindingSetHash:  textValue(row.IdentityBindingSetHash),
		catalogPublishRowsHash:  textValue(row.CatalogPublishRowsHash),
		catalogPublishInputHash: textValue(row.CatalogPublishInputHash),
		applyBeforeHash:         textValue(row.ApplyBeforeHash), applyAfterHash: textValue(row.ApplyAfterHash),
		catalogPublishLedgerID:         uuidValue(row.CatalogPublishLedgerID),
		receiptPublishLedgerID:         uuidValue(row.ReceiptPublishLedgerID),
		receiptApplyLedgerID:           uuidValue(row.ReceiptApplyLedgerID),
		receiptSourceImportRunID:       uuidValue(row.ReceiptSourceImportRunID),
		receiptClassification:          textValue(row.ReceiptClassification),
		receiptIdentityBindingSetHash:  textValue(row.ReceiptIdentityBindingSetHash),
		receiptCatalogPublishInputHash: textValue(row.ReceiptCatalogPublishInputHash),
		receiptBeforeHash:              textValue(row.ReceiptBeforeHash), receiptAfterHash: textValue(row.ReceiptAfterHash),
		receiptApprovedRows:         int4Value(row.ReceiptApprovedRowCount),
		receiptProductCreated:       int4Value(row.ReceiptProductCreatedCount),
		receiptListingUpdated:       int4Value(row.ReceiptListingUpdatedCount),
		receiptListingFanoutUpdated: int4Value(row.ReceiptListingFanoutUpdatedCount),
		receiptStockCreated:         int4Value(row.ReceiptStockCreatedCount),
		receiptStockUpdated:         int4Value(row.ReceiptStockUpdatedCount),
		receiptListingRows:          int4Value(row.ReceiptListingRowCount),
		receiptStockRows:            int4Value(row.ReceiptStockRowCount),
	}
}

func textValue(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	result := value.String
	return &result
}

func int8Value(value pgtype.Int8) *int64 {
	if !value.Valid {
		return nil
	}
	result := value.Int64
	return &result
}

func int4Value(value pgtype.Int4) *int32 {
	if !value.Valid {
		return nil
	}
	result := value.Int32
	return &result
}

func uuidValue(value pgtype.UUID) *string {
	if !value.Valid {
		return nil
	}
	result := postgresUUIDString(value)
	if result == "" {
		return nil
	}
	return &result
}
