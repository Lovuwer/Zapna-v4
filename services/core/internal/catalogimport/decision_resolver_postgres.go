package catalogimport

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/db"
)

func (store *PostgresStore) ResolveScopedDecisionCoordinate(
	ctx context.Context,
	scope Scope,
	decisionID string,
) (ScopedDecisionCoordinate, error) {
	var coordinate ScopedDecisionCoordinate
	err := store.withTenant(ctx, scope, func(ctx context.Context, tx db.Tx, queries *db.Queries, ids postgresScope) error {
		parsedDecisionID, err := postgresUUID(decisionID)
		if err != nil {
			return err
		}
		rows, err := queries.ListCatalogImportDecisionCoordinates(ctx, tx, db.ListCatalogImportDecisionCoordinatesParams{
			TenantID: ids.tenantID, StoreID: ids.storeID, OutletID: ids.outletID, DecisionID: parsedDecisionID,
		})
		if err != nil {
			return err
		}
		coordinate, err = decodeScopedDecisionCoordinates(rows)
		return err
	})
	return coordinate, err
}

func decodeScopedDecisionCoordinates(rows []db.ListCatalogImportDecisionCoordinatesRow) (ScopedDecisionCoordinate, error) {
	if len(rows) == 0 {
		return ScopedDecisionCoordinate{}, ErrDecisionCoordinateNotFound
	}
	if len(rows) != 1 {
		return ScopedDecisionCoordinate{}, ErrDecisionCoordinateCorrupt
	}
	row := rows[0]
	decisionID, ok := canonicalPersistedUUID(row.DecisionID)
	if !ok {
		return ScopedDecisionCoordinate{}, ErrDecisionCoordinateCorrupt
	}
	importRunID, ok := canonicalPersistedUUID(row.ImportRunID)
	if !ok {
		return ScopedDecisionCoordinate{}, ErrDecisionCoordinateCorrupt
	}
	stagedRowID, ok := canonicalPersistedUUID(row.StagedRowID)
	if !ok {
		return ScopedDecisionCoordinate{}, ErrDecisionCoordinateCorrupt
	}
	parseRunID, ok := canonicalPersistedUUID(row.ParseRunID)
	if !ok {
		return ScopedDecisionCoordinate{}, ErrDecisionCoordinateCorrupt
	}
	runParseRunID, ok := canonicalPersistedUUID(row.RunParseRunID)
	if !ok || runParseRunID != parseRunID {
		return ScopedDecisionCoordinate{}, ErrDecisionCoordinateCorrupt
	}
	stagedParseRunID, ok := canonicalPersistedUUID(row.StagedParseRunID)
	if !ok || stagedParseRunID != parseRunID {
		return ScopedDecisionCoordinate{}, ErrDecisionCoordinateCorrupt
	}
	return ScopedDecisionCoordinate{DecisionID: decisionID, ImportRunID: importRunID, StagedRowID: stagedRowID}, nil
}

func canonicalPersistedUUID(value pgtype.UUID) (string, bool) {
	if !value.Valid {
		return "", false
	}
	parsed := uuid.UUID(value.Bytes)
	if parsed == uuid.Nil {
		return "", false
	}
	return parsed.String(), true
}
