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
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/safecast"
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
		row, err := coredb.New(tx).GetImportParseRunV2(ctx, tx, coredb.GetImportParseRunV2Params{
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
	limitCount, conversionErr := safecast.FromInt[int32](limit)
	if conversionErr != nil || limitCount < 1 {
		return nil, ErrParseRunReadRequest
	}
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
				AfterStagedRowID: readAfterUUID(after.StagedRowID), LimitCount: limitCount,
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
			AfterSourceRowNumber: after.SourceRowNumber, AfterStagedRowID: readAfterUUID(after.StagedRowID), LimitCount: limitCount,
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

func (store *PostgresParseRunReadStore) SampleInput(ctx context.Context, request ParseRunReadRequest, parseRunID string, limit int, writer audit.TxWriter, entry audit.Entry) (sample ParseRunSample, err error) {
	limitCount, conversionErr := safecast.FromInt[int32](limit)
	if conversionErr != nil || limitCount < 1 {
		return ParseRunSample{}, ErrParseRunReadRequest
	}
	err = store.withTenantAudit(ctx, request, writer, entry, func(ctx context.Context, tx coredb.Tx) error {
		sample, err = store.sampleInputTx(ctx, tx, request, parseRunID, limit, limitCount)
		return err
	})
	return sample, err
}

// SampleInputTx lets an accepted downstream owner consume the audited V2-033
// scrubbed sample inside its existing tenant transaction. It intentionally
// exposes neither raw staged values nor a transaction opener, preserving
// V2-033 as the sole sample-construction and redaction authority.
func (store *PostgresParseRunReadStore) SampleInputTx(
	ctx context.Context,
	tx coredb.Tx,
	request ParseRunReadRequest,
	parseRunID string,
	limit int,
	writer audit.TxWriter,
	entry audit.Entry,
) (ParseRunSample, error) {
	limitCount, conversionErr := safecast.FromInt[int32](limit)
	if store == nil || tx == nil || writer == nil || conversionErr != nil || limitCount < 1 {
		return ParseRunSample{}, ErrParseRunReadRequest
	}
	sample, err := store.sampleInputTx(ctx, tx, request, parseRunID, limit, limitCount)
	if err != nil {
		return ParseRunSample{}, err
	}
	if err := audit.RequiredWriteTx(ctx, writer, tx, entry); err != nil {
		return ParseRunSample{}, ErrParseRunReadAudit
	}
	return sample, nil
}

func (store *PostgresParseRunReadStore) sampleInputTx(
	ctx context.Context,
	tx coredb.Tx,
	request ParseRunReadRequest,
	parseRunID string,
	limit int,
	limitCount int32,
) (ParseRunSample, error) {
	queries := coredb.New(tx)
	lineageRow, err := queries.GetImportParserHandoffCountsV2(ctx, tx, downstreamCountsParams(request, parseRunID))
	if errors.Is(err, pgx.ErrNoRows) {
		return ParseRunSample{}, ErrParseRunReadNotFound
	}
	if err != nil {
		return ParseRunSample{}, err
	}
	lineage, err := parseRunDownstreamLineageFromDB(lineageRow)
	if err != nil {
		return ParseRunSample{}, err
	}
	rows, err := queries.ListImportParserScrubbedSampleInput(ctx, tx, coredb.ListImportParserScrubbedSampleInputParams{
		TenantID: parseRunUUID(request.Scope.TenantID), StoreID: parseRunUUID(request.Scope.StoreID), OutletID: parseRunUUID(request.Scope.OutletID),
		ParseRunID: parseRunUUID(parseRunID), LimitCount: limitCount,
	})
	if err != nil {
		return ParseRunSample{}, err
	}
	if len(rows) >= limit {
		return ParseRunSample{}, ErrParseRunHandoffIntegrity
	}
	inputs := make([]ParseRunSampleInput, 0, len(rows))
	for _, row := range rows {
		input, err := parseRunSampleInputFromDB(row)
		if err != nil {
			return ParseRunSample{}, err
		}
		if input.RowState != RowStateStaged {
			continue
		}
		inputs = append(inputs, input)
		if len(inputs) == parseRunSampleMaxRows {
			break
		}
	}
	return buildScrubbedSample(lineage, inputs)
}

func (store *PostgresParseRunReadStore) HandoffInput(ctx context.Context, request ParseRunReadRequest, parseRunID string, limit int, writer audit.TxWriter, entry audit.Entry) (handoff ParseRunHandoff, err error) {
	limitCount, conversionErr := safecast.FromInt[int32](limit)
	if conversionErr != nil || limitCount < 1 {
		return ParseRunHandoff{}, ErrParseRunReadRequest
	}
	err = store.withTenantAudit(ctx, request, writer, entry, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.New(tx)
		lineageRow, err := queries.GetImportParserHandoffCountsV2(ctx, tx, downstreamCountsParams(request, parseRunID))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrParseRunReadNotFound
		}
		if err != nil {
			return err
		}
		lineage, err := parseRunDownstreamLineageFromDB(lineageRow)
		if err != nil {
			return err
		}
		rows, err := queries.ListImportParserHandoffRefs(ctx, tx, coredb.ListImportParserHandoffRefsParams{
			TenantID: parseRunUUID(request.Scope.TenantID), StoreID: parseRunUUID(request.Scope.StoreID), OutletID: parseRunUUID(request.Scope.OutletID),
			ParseRunID: parseRunUUID(parseRunID), LimitCount: limitCount,
		})
		if err != nil {
			return err
		}
		if len(rows) >= limit {
			return ErrParseRunHandoffIntegrity
		}
		inputs := make([]ParseRunHandoffInput, 0, len(rows))
		for _, row := range rows {
			input, err := parseRunHandoffInputFromDB(row)
			if err != nil {
				return err
			}
			if input.RowState == RowStateStaged {
				inputs = append(inputs, input)
			}
		}
		rowRefCount, conversionErr := safecast.FromInt[int32](len(inputs))
		if conversionErr != nil {
			return ErrParseRunHandoffIntegrity
		}
		lineage.RowRefCount = rowRefCount
		handoff, err = buildStagedHandoff(lineage, inputs)
		return err
	})
	return handoff, err
}

func (store *PostgresParseRunReadStore) withTenantAudit(ctx context.Context, request ParseRunReadRequest, writer audit.TxWriter, entry audit.Entry, read func(context.Context, coredb.Tx) error) error {
	return store.withTenant(ctx, store.runtime, request, func(ctx context.Context, tx coredb.Tx) error {
		if read == nil {
			return ErrParseRunReadConfiguration
		}
		if err := read(ctx, tx); err != nil {
			return err
		}
		if err := audit.RequiredWriteTx(ctx, writer, tx, entry); err != nil {
			return ErrParseRunReadAudit
		}
		return nil
	})
}

func downstreamCountsParams(request ParseRunReadRequest, parseRunID string) coredb.GetImportParserHandoffCountsV2Params {
	return coredb.GetImportParserHandoffCountsV2Params{
		TenantID: parseRunUUID(request.Scope.TenantID), StoreID: parseRunUUID(request.Scope.StoreID),
		OutletID: parseRunUUID(request.Scope.OutletID), ParseRunID: parseRunUUID(parseRunID),
	}
}

func parseRunDownstreamLineageFromDB(row coredb.GetImportParserHandoffCountsV2Row) (ParseRunDownstreamLineage, error) {
	parseRunID, ok := readUUID(row.ParseRunID)
	if !ok {
		return ParseRunDownstreamLineage{}, ErrParseRunReadDependency
	}
	lineage := ParseRunDownstreamLineage{
		ParseRunID: parseRunID, UploadSHA256: row.UploadSha256, ParserVersion: row.ParserVersion, SourceFormat: SourceFormat(row.SourceFormat), ImportKind: ImportKind(row.ImportKind),
		RowCountTotal: row.RowCountTotal, RowCountStaged: row.RowCountStaged, RowCountError: row.RowCountError, RowRefCount: row.RowRefCount,
	}
	if !validDownstreamLineage(lineage) {
		return ParseRunDownstreamLineage{}, ErrParseRunReadDependency
	}
	return lineage, nil
}

func parseRunSampleInputFromDB(row coredb.ListImportParserScrubbedSampleInputRow) (ParseRunSampleInput, error) {
	id, ok := readUUID(row.StagedRowID)
	if !ok {
		return ParseRunSampleInput{}, ErrParseRunReadDependency
	}
	var source []string
	var normalized map[string]*string
	var safeErrors []SafeParserError
	if json.Unmarshal(row.SourceColumnsJson, &source) != nil || json.Unmarshal(row.NormalizedValuesJson, &normalized) != nil || json.Unmarshal(row.ParserErrorsJson, &safeErrors) != nil {
		return ParseRunSampleInput{}, ErrParseRunReadDependency
	}
	return ParseRunSampleInput{
		StagedRowID: id, SourceSheetName: row.SourceSheetName, SourceRowNumber: row.SourceRowNumber,
		SourceColumns: source, NormalizedValues: normalized, ParserErrors: safeErrors, RowHash: row.RowHash, RowState: RowState(row.RowState),
	}, nil
}

func parseRunHandoffInputFromDB(row coredb.ListImportParserHandoffRefsRow) (ParseRunHandoffInput, error) {
	id, ok := readUUID(row.StagedRowID)
	if !ok {
		return ParseRunHandoffInput{}, ErrParseRunReadDependency
	}
	var normalized map[string]*string
	var safeErrors []SafeParserError
	if json.Unmarshal(row.NormalizedValuesJson, &normalized) != nil || json.Unmarshal(row.ParserErrorsJson, &safeErrors) != nil {
		return ParseRunHandoffInput{}, ErrParseRunReadDependency
	}
	return ParseRunHandoffInput{StagedRowID: id, NormalizedValues: normalized, ParserErrors: safeErrors, RowHash: row.RowHash, RowState: RowState(row.RowState)}, nil
}

func (store *PostgresParseRunReadStore) withTenant(ctx context.Context, beginner coredb.Beginner, request ParseRunReadRequest, fn func(context.Context, coredb.Tx) error) error {
	if store == nil || beginner == nil || fn == nil {
		return ErrParseRunReadConfiguration
	}
	return coredb.WithTenant(ctx, beginner, coredb.TenantContext{
		TenantID: request.Scope.TenantID, RequestID: request.RequestID, ActorID: request.ActorID,
	}, fn)
}

func parseRunSummaryFromDB(row coredb.GetImportParseRunV2Row) (ParseRunSummary, error) {
	parseRunID, ok := readUUID(row.ResultParseRunID)
	if !ok {
		return ParseRunSummary{}, ErrParseRunReadDependency
	}
	uploadID, ok := readUUID(row.UploadID)
	if !ok || !slices.Contains(RunStates(), RunState(row.State)) || !slices.Contains(SourceFormats(), SourceFormat(row.SourceFormat)) ||
		!validImportKind(ImportKind(row.ImportKind)) || !strings.HasPrefix(row.UploadSha256, "sha256:") {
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
		State: RunState(row.State), SourceFormat: SourceFormat(row.SourceFormat), ImportKind: ImportKind(row.ImportKind), RowCountTotal: row.RowCountTotal,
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
