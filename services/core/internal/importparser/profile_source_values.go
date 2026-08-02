package importparser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/uploads"
)

var (
	ErrProfileSourceValuesConfiguration = errors.New("profile source-values session configuration is invalid")
	ErrProfileSourceValuesUnavailable   = errors.New("profile source values are unavailable")
)

// ProfileSourceValues is the narrow source-value projection consumed by an
// approved mapping profile. It deliberately contains neither source headers
// nor the persisted raw object.
type ProfileSourceValues struct {
	StagedRowID  string
	SourceValues map[string]string
}

// ProfileSourceValuesQuery identifies the exact parse-run and the reviewed
// source subset to project. SourceRefs must be canonical one-based column:N
// references; no header or staged-row reference is accepted here.
type ProfileSourceValuesQuery struct {
	ParseRunID string
	SourceRefs []string
}

// ProfileSourceValuesSession is bound to a caller-owned tenant transaction.
// It never starts, commits, or rolls back a transaction and exposes no raw
// database projection to its caller.
type ProfileSourceValuesSession struct {
	tx    coredb.Tx
	scope uploads.Scope
}

// BindProfileSourceValues seals the trusted scope onto the caller's existing
// transaction. The parse-run and requested subset are validated by Read so a
// caller can reuse one bound session for multiple exact reads if needed.
func BindProfileSourceValues(_ context.Context, tx coredb.Tx, scope uploads.Scope) (*ProfileSourceValuesSession, error) {
	if tx == nil || !scope.CanonicalUUIDs() {
		return nil, ErrProfileSourceValuesConfiguration
	}
	return &ProfileSourceValuesSession{tx: tx, scope: scope}, nil
}

// Read resolves only the requested source refs for every eligible staged row
// in the exact parent parse run. All malformed or inconsistent persistence
// evidence fails closed before any partial result is returned.
func (session *ProfileSourceValuesSession) Read(ctx context.Context, query ProfileSourceValuesQuery) ([]ProfileSourceValues, error) {
	if session == nil || session.tx == nil || !session.scope.CanonicalUUIDs() {
		return nil, ErrProfileSourceValuesConfiguration
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	parseRunID, ok := canonicalSourceValuesUUID(query.ParseRunID)
	if !ok {
		return nil, ErrProfileSourceValuesConfiguration
	}
	refs, ok := canonicalProfileSourceRefs(query.SourceRefs)
	if !ok {
		return nil, ErrProfileSourceValuesConfiguration
	}
	rows, err := coredb.New(session.tx).ListImportProfileSourceValues(ctx, session.tx, coredb.ListImportProfileSourceValuesParams{
		TenantID: parseRunUUID(session.scope.TenantID), StoreID: parseRunUUID(session.scope.StoreID),
		OutletID: parseRunUUID(session.scope.OutletID), ParseRunID: parseRunUUID(parseRunID), SourceRefs: refs,
	})
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}
		return nil, ErrProfileSourceValuesUnavailable
	}
	if len(rows) == 0 {
		return nil, ErrProfileSourceValuesUnavailable
	}
	result := make([]ProfileSourceValues, 0, len(rows))
	seen := make(map[string]struct{}, len(rows))
	var expectedLayoutDigest string
	for _, row := range rows {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !canonicalSourceLayoutDigest(row.SourceLayoutDigest) ||
			(expectedLayoutDigest != "" && expectedLayoutDigest != row.SourceLayoutDigest) {
			return nil, ErrProfileSourceValuesUnavailable
		}
		if expectedLayoutDigest == "" {
			expectedLayoutDigest = row.SourceLayoutDigest
		}
		values, stagedRowID, valid := resolveProfileSourceValuesRow(
			row.TenantID, row.StoreID, row.OutletID, row.ParseRunID, row.StagedRowID,
			row.SourceValuesJson, row.SourceLayoutDigest, row.RowState,
			session.scope, parseRunID, refs,
		)
		if !valid {
			return nil, ErrProfileSourceValuesUnavailable
		}
		result, valid = appendProfileSourceValues(result, seen, stagedRowID, values)
		if !valid {
			return nil, ErrProfileSourceValuesUnavailable
		}
	}
	if len(result) == 0 {
		return nil, ErrProfileSourceValuesUnavailable
	}
	return result, nil
}

func appendProfileSourceValues(result []ProfileSourceValues, seen map[string]struct{}, stagedRowID string, values map[string]string) ([]ProfileSourceValues, bool) {
	if stagedRowID == "" {
		return nil, false
	}
	if _, duplicate := seen[stagedRowID]; duplicate {
		return nil, false
	}
	seen[stagedRowID] = struct{}{}
	return append(result, ProfileSourceValues{StagedRowID: stagedRowID, SourceValues: values}), true
}

// persistedSourceColumnKeys is the one persistence-key algorithm shared by
// worker writes and profile source-value reads. Header names are trimmed;
// blanks and duplicate keys receive deterministic column_N[/_suffix] names.
func persistedSourceColumnKeys(sourceColumns []string) []string {
	keys := make([]string, len(sourceColumns))
	used := make(map[string]struct{}, len(sourceColumns))
	for index, header := range sourceColumns {
		key := strings.TrimSpace(header)
		if key == "" {
			key = fmt.Sprintf("column_%d", index+1)
		}
		if _, exists := used[key]; exists {
			base := fmt.Sprintf("column_%d", index+1)
			key = base
			for suffix := 2; ; suffix++ {
				if _, exists := used[key]; !exists {
					break
				}
				key = fmt.Sprintf("%s_%d", base, suffix)
			}
		}
		used[key] = struct{}{}
		keys[index] = key
	}
	return keys
}

func persistedSourceColumnLayout(sourceColumnsJSON []byte) ([]string, bool) {
	var sourceColumns []string
	if json.Unmarshal(sourceColumnsJSON, &sourceColumns) != nil || len(sourceColumns) == 0 {
		return nil, false
	}
	return persistedSourceColumnKeys(sourceColumns), true
}

func canonicalSourceLayoutDigest(value string) bool {
	return len(value) == 64 && strings.Trim(value, "0123456789abcdef") == ""
}

func canonicalProfileSourceRefs(values []string) ([]string, bool) {
	if len(values) == 0 {
		return nil, false
	}
	result := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		index, ok := canonicalProfileColumnRef(value)
		if !ok {
			return nil, false
		}
		ref := "column:" + strconv.FormatUint(index, 10)
		if _, duplicate := seen[ref]; duplicate {
			continue
		}
		seen[ref] = struct{}{}
		result = append(result, ref)
	}
	return result, len(result) > 0
}

func canonicalProfileColumnRef(value string) (uint64, bool) {
	if !strings.HasPrefix(value, "column:") {
		return 0, false
	}
	number := strings.TrimPrefix(value, "column:")
	index, err := strconv.ParseUint(number, 10, 32)
	if err != nil || index < 1 || strconv.FormatUint(index, 10) != number {
		return 0, false
	}
	return index, true
}

func canonicalSourceValuesUUID(value string) (string, bool) {
	parsed, err := uuid.Parse(value)
	if err != nil || parsed == uuid.Nil || parsed.String() != value {
		return "", false
	}
	return parsed.String(), true
}

func resolveProfileSourceValuesRow(
	tenantID, storeID, outletID, parseRunID, stagedRowID pgtype.UUID,
	sourceValuesJSON []byte, layoutDigest, rowState string,
	scope uploads.Scope, expectedParseRunID string, refs []string,
) (map[string]string, string, bool) {
	rowTenantID, ok := sourceValuesUUIDString(tenantID)
	if !ok || rowTenantID != scope.TenantID {
		return nil, "", false
	}
	rowStoreID, ok := sourceValuesUUIDString(storeID)
	if !ok || rowStoreID != scope.StoreID {
		return nil, "", false
	}
	rowOutletID, ok := sourceValuesUUIDString(outletID)
	if !ok || rowOutletID != scope.OutletID {
		return nil, "", false
	}
	rowParseRunID, ok := sourceValuesUUIDString(parseRunID)
	if !ok || rowParseRunID != expectedParseRunID {
		return nil, "", false
	}
	rowStagedRowID, ok := sourceValuesUUIDString(stagedRowID)
	if !ok || rowStagedRowID == "" {
		return nil, "", false
	}
	if rowState != string(RowStateStaged) && rowState != string(RowStateParserError) {
		return nil, "", false
	}
	if !canonicalSourceLayoutDigest(layoutDigest) {
		return nil, "", false
	}
	var sourceValues map[string]string
	if json.Unmarshal(sourceValuesJSON, &sourceValues) != nil || len(sourceValues) != len(refs) {
		return nil, "", false
	}
	values := make(map[string]string, len(refs))
	for _, ref := range refs {
		if _, ok := canonicalProfileColumnRef(ref); !ok {
			return nil, "", false
		}
		value, exists := sourceValues[ref]
		if !exists {
			return nil, "", false
		}
		values[ref] = value
	}
	return values, rowStagedRowID, true
}

func sourceValuesUUIDString(value pgtype.UUID) (string, bool) {
	if !value.Valid {
		return "", false
	}
	parsed := uuid.UUID(value.Bytes)
	if parsed == uuid.Nil {
		return "", false
	}
	return parsed.String(), true
}
