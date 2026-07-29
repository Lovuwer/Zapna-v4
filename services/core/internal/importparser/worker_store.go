package importparser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/audit"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/safecast"
	"github.com/zapna/core/internal/uploads"
)

const parseRunWorkerResolveAction = "v2_033_import_parse_run_resolve"

type PostgresParseRunWorkerStore struct {
	beginner    coredb.Beginner
	idempotency *idempotency.PostgresStore
	audit       audit.TxWriter
}

func NewPostgresParseRunWorkerStore(beginner coredb.Beginner) *PostgresParseRunWorkerStore {
	return &PostgresParseRunWorkerStore{
		beginner: beginner, idempotency: idempotency.NewPostgresStore(beginner), audit: audit.NewPostgresWriter(beginner),
	}
}

func (store *PostgresParseRunWorkerStore) ResolveParseRun(ctx context.Context, parseRunID, requestID, actorID string) (ParseRunWorkerAuthority, error) {
	if !store.valid() || !canonicalWorkerUUID(parseRunID) || !canonicalWorkerUUID(requestID) || actorID != ParseRunWorkerActor {
		return ParseRunWorkerAuthority{}, ErrParseRunWorkerConfiguration
	}
	var authority ParseRunWorkerAuthority
	err := coredb.WithPlatformGlobal(ctx, store.beginner, coredb.PlatformContext{
		TenantID: coredb.PlatformTenantID, Action: parseRunWorkerResolveAction, RequestID: requestID, ActorID: actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		queries := coredb.New(tx)
		if err := queries.SetImportParseRunWorkerContext(ctx, tx, parseRunID); err != nil {
			return err
		}
		row, err := queries.ResolveImportParseRunWorkerScopeV2(ctx, tx, parseRunUUID(parseRunID))
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrParseRunWorkerAuthority
		}
		if err != nil {
			return err
		}
		authority, err = workerAuthority(
			row.TenantID, row.StoreID, row.OutletID, row.ResultParseRunID, row.UploadID,
			row.UploadSha256, row.ParserVersion, row.SourceFormat, row.ImportKind, row.State, row.Version,
		)
		return err
	})
	return authority, err
}

func (store *PostgresParseRunWorkerStore) WithParseRunTenant(
	ctx context.Context,
	authority ParseRunWorkerAuthority,
	requestID, actorID string,
	fn func(context.Context, ParseRunWorkerTransaction) error,
) error {
	if !store.valid() || !authority.validFor(authority.ParseRunID) || !canonicalWorkerUUID(requestID) || actorID != ParseRunWorkerActor || fn == nil {
		return ErrParseRunWorkerConfiguration
	}
	return coredb.WithTenant(ctx, store.beginner, coredb.TenantContext{
		TenantID: authority.Scope.TenantID, RequestID: requestID, ActorID: actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1::text || ':' || $2::text || ':' || $3::text || ':' || $4::text, 0))`,
			authority.Scope.TenantID, authority.Scope.StoreID, authority.Scope.OutletID, authority.UploadID); err != nil {
			return err
		}
		return fn(ctx, postgresParseRunWorkerTransaction{
			tx: tx, queries: coredb.New(tx), idempotency: store.idempotency, audit: store.audit,
		})
	})
}

func (store *PostgresParseRunWorkerStore) RecordTerminal(
	ctx context.Context,
	authority ParseRunWorkerAuthority,
	requestID, actorID string,
	terminal RunState,
) error {
	if !store.valid() || !authority.validFor(authority.ParseRunID) || !canonicalWorkerUUID(requestID) || actorID != ParseRunWorkerActor {
		return ErrParseRunWorkerConfiguration
	}
	return coredb.WithTenant(ctx, store.beginner, coredb.TenantContext{
		TenantID: authority.Scope.TenantID, RequestID: requestID, ActorID: actorID,
	}, func(ctx context.Context, tx coredb.Tx) error {
		unit := postgresParseRunWorkerTransaction{tx: tx, queries: coredb.New(tx), idempotency: store.idempotency, audit: store.audit}
		current, err := unit.ReloadParseRun(ctx, authority)
		if err != nil {
			return err
		}
		if !current.sameIdentity(authority) {
			return ErrParseRunWorkerAuthority
		}
		now := time.Now().UTC()
		record := parseRunWorkerIdempotencyRecord(authority, requestID, now)
		begin, err := unit.BeginIdempotency(ctx, record)
		if err != nil {
			return err
		}
		if begin.Outcome == idempotency.BeginReplay {
			if current.State == terminal {
				return nil
			}
			return ErrParseRunWorkerAuthority
		}
		if begin.Outcome != idempotency.BeginStarted {
			return errParseRunWorkerInProgress
		}
		if current.State != terminal && current.State == RunStateCreated && (terminal == RunStateFailedUnsafeFile || terminal == RunStateFailedParserError) {
			current, err = unit.Transition(ctx, current, RunStateUploadVerified)
			if err != nil {
				return err
			}
		}
		if current.State != terminal {
			if !CanTransition(current.State, terminal) {
				return ErrParseRunWorkerAuthority
			}
			current, err = unit.Transition(ctx, current, terminal)
			if err != nil {
				return err
			}
		}
		if err := unit.WriteAudit(ctx, parseRunWorkerTerminalAudit(authority, terminal, requestID, record.Key, now)); err != nil {
			return err
		}
		return unit.idempotency.CompleteTx(ctx, unit.tx, authority.Scope.TenantID, ParseRunWorkerIdempotencyScope, record.Key, 200, []byte(`{"terminal_state":"`+string(terminal)+`"}`))
	})
}

func (store *PostgresParseRunWorkerStore) valid() bool {
	return store != nil && store.beginner != nil && store.idempotency != nil && store.audit != nil
}

type postgresParseRunWorkerTransaction struct {
	tx          coredb.Tx
	queries     *coredb.Queries
	idempotency *idempotency.PostgresStore
	audit       audit.TxWriter
}

func (transaction postgresParseRunWorkerTransaction) ReloadParseRun(ctx context.Context, expected ParseRunWorkerAuthority) (ParseRunWorkerAuthority, error) {
	row, err := transaction.queries.GetImportParseRunV2(ctx, transaction.tx, coredb.GetImportParseRunV2Params{
		TenantID: parseRunUUID(expected.Scope.TenantID), StoreID: parseRunUUID(expected.Scope.StoreID),
		OutletID: parseRunUUID(expected.Scope.OutletID), ParseRunID: parseRunUUID(expected.ParseRunID),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ParseRunWorkerAuthority{}, ErrParseRunWorkerAuthority
	}
	if err != nil {
		return ParseRunWorkerAuthority{}, err
	}
	return workerAuthority(
		row.TenantID, row.StoreID, row.OutletID, row.ResultParseRunID, row.UploadID,
		row.UploadSha256, row.ParserVersion, row.SourceFormat, row.ImportKind, row.State, row.Version,
	)
}

func (transaction postgresParseRunWorkerTransaction) GuardSnapshot(ctx context.Context, scope uploads.Scope) (GuardSnapshot, error) {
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

func (transaction postgresParseRunWorkerTransaction) BeginIdempotency(ctx context.Context, record idempotency.Record) (idempotency.BeginResult, error) {
	return transaction.idempotency.BeginTx(ctx, transaction.tx, record)
}

func (transaction postgresParseRunWorkerTransaction) Transition(ctx context.Context, current ParseRunWorkerAuthority, to RunState) (ParseRunWorkerAuthority, error) {
	if !CanTransition(current.State, to) {
		return ParseRunWorkerAuthority{}, ErrParseRunWorkerAuthority
	}
	row, err := transaction.queries.TransitionImportParseRunV2(ctx, transaction.tx, coredb.TransitionImportParseRunV2Params{
		TenantID: parseRunUUID(current.Scope.TenantID), StoreID: parseRunUUID(current.Scope.StoreID),
		OutletID: parseRunUUID(current.Scope.OutletID), ParseRunID: parseRunUUID(current.ParseRunID),
		FromState: string(current.State), ToState: string(to), ExpectedVersion: current.Version,
	})
	if err != nil {
		return ParseRunWorkerAuthority{}, err
	}
	return workerAuthority(
		row.TenantID, row.StoreID, row.OutletID, row.ResultParseRunID, row.UploadID,
		row.UploadSha256, row.ParserVersion, row.SourceFormat, row.ImportKind, row.State, row.Version,
	)
}

func (transaction postgresParseRunWorkerTransaction) InsertRow(ctx context.Context, authority ParseRunWorkerAuthority, row ParsedRow) error {
	sourceRowNumber, err := parseRunSourceRowNumber(row.SourceRow)
	if err != nil {
		return err
	}
	sourceColumns, rawValues, normalizedValues, parserErrors, err := persistedParsedRow(row)
	if err != nil {
		return err
	}
	inserted, err := transaction.queries.InsertImportStagedRow(ctx, transaction.tx, coredb.InsertImportStagedRowParams{
		TenantID: parseRunUUID(authority.Scope.TenantID), StoreID: parseRunUUID(authority.Scope.StoreID),
		OutletID: parseRunUUID(authority.Scope.OutletID), ParseRunID: parseRunUUID(authority.ParseRunID), StagedRowID: parseRunUUID(uuid.NewString()),
		SourceSheetName: row.SourceSheet, SourceRowNumber: sourceRowNumber, SourceColumnsJson: sourceColumns,
		RawValuesJson: rawValues, NormalizedValuesJson: normalizedValues, ParserErrorsJson: parserErrors,
		RowHash: string(row.RowHash), RowState: string(row.RowState),
	})
	if err != nil {
		return err
	}
	return requireParseRunUUID(inserted.ParseRunID, authority.ParseRunID)
}

func (transaction postgresParseRunWorkerTransaction) Finalize(ctx context.Context, current ParseRunWorkerAuthority, total int) (ParseRunWorkerAuthority, error) {
	if total < 0 || total > int(^uint32(0)>>1) {
		return ParseRunWorkerAuthority{}, ErrParseRunWorkerAuthority
	}
	row, err := transaction.queries.FinalizeImportParseRunCountsV2(ctx, transaction.tx, coredb.FinalizeImportParseRunCountsV2Params{
		TenantID: parseRunUUID(current.Scope.TenantID), StoreID: parseRunUUID(current.Scope.StoreID),
		OutletID: parseRunUUID(current.Scope.OutletID), ParseRunID: parseRunUUID(current.ParseRunID),
		ExpectedVersion: current.Version, RowCountTotal: int32(total),
	})
	if err != nil {
		return ParseRunWorkerAuthority{}, err
	}
	return workerAuthority(
		row.TenantID, row.StoreID, row.OutletID, row.ResultParseRunID, row.UploadID,
		row.UploadSha256, row.ParserVersion, row.SourceFormat, row.ImportKind, row.State, row.Version,
	)
}

func (transaction postgresParseRunWorkerTransaction) CompleteIdempotency(ctx context.Context, tenantID, scope, key string) error {
	return transaction.idempotency.CompleteTx(ctx, transaction.tx, tenantID, scope, key, 200, []byte(`{"worker_processed":true}`))
}

func (transaction postgresParseRunWorkerTransaction) WriteAudit(ctx context.Context, entry audit.Entry) error {
	return audit.RequiredWriteTx(ctx, transaction.audit, transaction.tx, entry)
}

func workerAuthority(tenantID, storeID, outletID, parseRunID, uploadID pgtype.UUID, checksum, parserVersion, format, importKind, state string, version int64) (ParseRunWorkerAuthority, error) {
	values := []pgtype.UUID{tenantID, storeID, outletID, parseRunID, uploadID}
	ids := make([]string, len(values))
	for index, value := range values {
		if !value.Valid {
			return ParseRunWorkerAuthority{}, ErrParseRunWorkerAuthority
		}
		ids[index] = uuid.UUID(value.Bytes).String()
	}
	checksum, ok := strings.CutPrefix(checksum, "sha256:")
	if !ok {
		return ParseRunWorkerAuthority{}, ErrParseRunWorkerAuthority
	}
	authority := ParseRunWorkerAuthority{
		ParseRunID: ids[3], Scope: uploads.Scope{TenantID: ids[0], StoreID: ids[1], OutletID: ids[2]}, UploadID: ids[4],
		UploadSHA256: checksum, ParserVersion: parserVersion, SourceFormat: SourceFormat(format), ImportKind: ImportKind(importKind), State: RunState(state), Version: version,
	}
	if !authority.validFor(authority.ParseRunID) {
		return ParseRunWorkerAuthority{}, ErrParseRunWorkerAuthority
	}
	return authority, nil
}

func persistedParsedRow(row ParsedRow) ([]byte, []byte, []byte, []byte, error) {
	if _, err := parseRunSourceRowNumber(row.SourceRow); err != nil || len(row.RawValues) > len(row.SourceColumns) {
		return nil, nil, nil, nil, ErrParseRunWorkerAuthority
	}
	raw := make(map[string]string, len(row.SourceColumns))
	for index, header := range row.SourceColumns {
		key := strings.TrimSpace(header)
		if key == "" {
			key = fmt.Sprintf("column_%d", index+1)
		}
		if _, exists := raw[key]; exists {
			key = fmt.Sprintf("column_%d", index+1)
			for suffix := 2; ; suffix++ {
				if _, exists := raw[key]; !exists {
					break
				}
				key = fmt.Sprintf("column_%d_%d", index+1, suffix)
			}
		}
		value := ""
		if index < len(row.RawValues) {
			value = row.RawValues[index]
		}
		raw[key] = value
	}
	normalized := make(map[string]any, len(row.AdvisoryCandidates))
	for _, candidate := range row.AdvisoryCandidates {
		if !validCandidateKey(candidate.Candidate) {
			return nil, nil, nil, nil, ErrParseRunWorkerAuthority
		}
		normalized[string(candidate.Candidate)] = candidate.NormalizedValue
	}
	safeErrors := make([]map[string]string, 0, len(row.FieldErrors))
	for _, fieldError := range row.FieldErrors {
		safeErrors = append(safeErrors, map[string]string{
			"code": "import_parser." + string(fieldError.SafeReason()), "field_path": fieldError.SafeFieldPath(),
		})
	}
	encoded := make([][]byte, 4)
	for index, value := range []any{row.SourceColumns, raw, normalized, safeErrors} {
		data, err := json.Marshal(value)
		if err != nil {
			return nil, nil, nil, nil, err
		}
		encoded[index] = data
	}
	return encoded[0], encoded[1], encoded[2], encoded[3], nil
}

func parseRunSourceRowNumber(value uint64) (int32, error) {
	sourceRowNumber, err := safecast.FromUint64[int32](value)
	if err != nil || sourceRowNumber < 1 {
		return 0, ErrParseRunWorkerAuthority
	}
	return sourceRowNumber, nil
}
