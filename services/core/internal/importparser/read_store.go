package importparser

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	coredb "github.com/zapna/core/internal/db"
)

type PostgresParseRunReadStore struct {
	runtime coredb.Beginner
	raw     coredb.Beginner
}

func NewPostgresParseRunReadStore(runtime, raw coredb.Beginner) *PostgresParseRunReadStore {
	return &PostgresParseRunReadStore{runtime: runtime, raw: raw}
}

func (store *PostgresParseRunReadStore) Summary(ctx context.Context, request ParseRunReadRequest, parseRunID string) (summary ParseRunSummary, err error) {
	err = store.withTenant(ctx, store.runtime, request, func(ctx context.Context, tx coredb.Tx) error {
		row, err := coredb.New(tx).GetImportParseRun(ctx, tx, coredb.GetImportParseRunParams{
			TenantID: parseRunUUID(request.Scope.TenantID), StoreID: parseRunUUID(request.Scope.StoreID),
			OutletID: parseRunUUID(request.Scope.OutletID), ParseRunID: parseRunUUID(parseRunID),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrParseRunReadNotFound
		}
		if err != nil {
			return err
		}
		summary, err = parseRunSummaryFromDB(row)
		return err
	})
	return summary, err
}

func (store *PostgresParseRunReadStore) GuardSnapshot(ctx context.Context, request ParseRunReadRequest) (snapshot GuardSnapshot, err error) {
	err = store.withTenant(ctx, store.runtime, request, func(ctx context.Context, tx coredb.Tx) error {
		rows, err := coredb.New(tx).GetImportParserGuardSnapshot(ctx, tx, coredb.GetImportParserGuardSnapshotParams{
			TenantID: parseRunUUID(request.Scope.TenantID), StoreID: parseRunUUID(request.Scope.StoreID), OutletID: parseRunUUID(request.Scope.OutletID),
		})
		if err != nil {
			return err
		}
		snapshot = make(GuardSnapshot, len(rows))
		for _, row := range rows {
			snapshot[GuardKey(row.GuardKey)] = row.Enabled
		}
		return nil
	})
	return snapshot, err
}

func (store *PostgresParseRunReadStore) Rows(ctx context.Context, request ParseRunReadRequest, parseRunID string, after ParseRunRowsCursor, limit int, raw bool) (rows []ParseRunReadRow, err error) {
	beginner := store.runtime
	if raw {
		beginner = store.raw
	}
	if beginner == nil {
		return nil, ErrParseRunReadDependency
	}
	err = store.withTenant(ctx, beginner, request, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.New(tx)
		if raw {
			dbRows, err := queries.ListImportStagedRowsElevatedRaw(ctx, tx, coredb.ListImportStagedRowsElevatedRawParams{
				TenantID: parseRunUUID(request.Scope.TenantID), StoreID: parseRunUUID(request.Scope.StoreID), OutletID: parseRunUUID(request.Scope.OutletID),
				ParseRunID: parseRunUUID(parseRunID), ActorID: parseRunUUID(request.ActorID), RequestID: request.RequestID,
				AfterSourceSheetName: after.SourceSheetName, AfterSourceRowNumber: after.SourceRowNumber,
				AfterStagedRowID: readAfterUUID(after.StagedRowID), LimitCount: int32(limit),
			})
			if err != nil {
				return err
			}
			rows = make([]ParseRunReadRow, 0, len(dbRows))
			for _, row := range dbRows {
				converted, err := parseRunRawRowFromDB(row)
				if err != nil {
					return err
				}
				rows = append(rows, converted)
			}
			return nil
		}
		dbRows, err := queries.ListImportStagedRowsSafe(ctx, tx, coredb.ListImportStagedRowsSafeParams{
			TenantID: parseRunUUID(request.Scope.TenantID), StoreID: parseRunUUID(request.Scope.StoreID), OutletID: parseRunUUID(request.Scope.OutletID),
			ParseRunID: parseRunUUID(parseRunID), AfterSourceSheetName: after.SourceSheetName,
			AfterSourceRowNumber: after.SourceRowNumber, AfterStagedRowID: readAfterUUID(after.StagedRowID), LimitCount: int32(limit),
		})
		if err != nil {
			return err
		}
		rows = make([]ParseRunReadRow, 0, len(dbRows))
		for _, row := range dbRows {
			converted, err := parseRunSafeRowFromDB(row)
			if err != nil {
				return err
			}
			rows = append(rows, converted)
		}
		return nil
	})
	return rows, err
}

func (store *PostgresParseRunReadStore) withTenant(ctx context.Context, beginner coredb.Beginner, request ParseRunReadRequest, fn func(context.Context, coredb.Tx) error) error {
	if store == nil || beginner == nil || fn == nil {
		return ErrParseRunReadConfiguration
	}
	return coredb.WithTenant(ctx, beginner, coredb.TenantContext{
		TenantID: request.Scope.TenantID, RequestID: request.RequestID, ActorID: request.ActorID,
	}, fn)
}

func parseRunSummaryFromDB(row coredb.GetImportParseRunRow) (ParseRunSummary, error) {
	parseRunID, ok := readUUID(row.ResultParseRunID)
	if !ok {
		return ParseRunSummary{}, ErrParseRunReadDependency
	}
	uploadID, ok := readUUID(row.UploadID)
	if !ok || !slices.Contains(RunStates(), RunState(row.State)) || !slices.Contains(SourceFormats(), SourceFormat(row.SourceFormat)) || !strings.HasPrefix(row.UploadSha256, "sha256:") {
		return ParseRunSummary{}, ErrParseRunReadDependency
	}
	createdAt, ok := readTime(row.CreatedAt)
	if !ok {
		return ParseRunSummary{}, ErrParseRunReadDependency
	}
	updatedAt, ok := readTime(row.UpdatedAt)
	if !ok {
		return ParseRunSummary{}, ErrParseRunReadDependency
	}
	return ParseRunSummary{
		ParseRunID: parseRunID, UploadID: uploadID, UploadSHA256: row.UploadSha256, ParserVersion: row.ParserVersion,
		State: RunState(row.State), SourceFormat: SourceFormat(row.SourceFormat), RowCountTotal: row.RowCountTotal,
		RowCountStaged: row.RowCountStaged, RowCountError: row.RowCountError,
		StartedAt: readOptionalTime(row.StartedAt), CompletedAt: readOptionalTime(row.CompletedAt), CreatedAt: createdAt, UpdatedAt: updatedAt,
	}, nil
}

func parseRunSafeRowFromDB(row coredb.ListImportStagedRowsSafeRow) (ParseRunReadRow, error) {
	id, ok := readUUID(row.StagedRowID)
	if !ok {
		return ParseRunReadRow{}, ErrParseRunReadDependency
	}
	return decodeParseRunReadRow(id, row.SourceSheetName, row.SourceRowNumber, row.SourceColumnsJson, nil, row.NormalizedValuesJson, row.ParserErrorsJson, row.RowHash, row.RowState, row.CreatedAt)
}

func parseRunRawRowFromDB(row coredb.ListImportStagedRowsElevatedRawRow) (ParseRunReadRow, error) {
	id, ok := readUUID(row.ResultStagedRowID)
	if !ok {
		return ParseRunReadRow{}, ErrParseRunReadDependency
	}
	return decodeParseRunReadRow(id, row.SourceSheetName, row.SourceRowNumber, row.SourceColumnsJson, row.RawValuesJson, row.NormalizedValuesJson, row.ParserErrorsJson, row.RowHash, row.RowState, row.CreatedAt)
}

func decodeParseRunReadRow(id, sheet string, rowNumber int32, sourceJSON, rawJSON, normalizedJSON, errorsJSON []byte, rowHash, state string, created pgtype.Timestamptz) (ParseRunReadRow, error) {
	var source []string
	var raw map[string]string
	var normalized map[string]*string
	var safeErrors []SafeParserError
	if json.Unmarshal(sourceJSON, &source) != nil || json.Unmarshal(normalizedJSON, &normalized) != nil || json.Unmarshal(errorsJSON, &safeErrors) != nil || rowNumber < 1 || sheet == "" || !slices.Contains(RowStates(), RowState(state)) {
		return ParseRunReadRow{}, ErrParseRunReadDependency
	}
	if rawJSON != nil && json.Unmarshal(rawJSON, &raw) != nil {
		return ParseRunReadRow{}, ErrParseRunReadDependency
	}
	createdAt, ok := readTime(created)
	if !ok {
		return ParseRunReadRow{}, ErrParseRunReadDependency
	}
	return ParseRunReadRow{
		StagedRowID: id, SourceSheetName: sheet, SourceRowNumber: rowNumber, SourceColumns: source,
		RawValues: raw, NormalizedValues: normalized, ParserErrors: safeErrors, RowHash: rowHash, RowState: RowState(state), CreatedAt: createdAt,
	}, nil
}

func readUUID(value pgtype.UUID) (string, bool) {
	return uuid.UUID(value.Bytes).String(), value.Valid
}

func readAfterUUID(value string) pgtype.UUID {
	if value == "" {
		return parseRunUUID("00000000-0000-0000-0000-000000000000")
	}
	return parseRunUUID(value)
}

func readTime(value pgtype.Timestamptz) (time.Time, bool) { return value.Time.UTC(), value.Valid }

func readOptionalTime(value pgtype.Timestamptz) *time.Time {
	if !value.Valid {
		return nil
	}
	t := value.Time.UTC()
	return &t
}
