package importparser

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	coredb "github.com/zapna/core/internal/db"
)

func TestParseRunSummaryPublishesPersistedVersion(t *testing.T) {
	for _, test := range []struct {
		name    string
		version int64
		wantErr bool
	}{
		{name: "positive", version: 9},
		{name: "zero", version: 0, wantErr: true},
		{name: "negative", version: -1, wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			result, err := parseRunSummaryFromDB(parseRunVersionRow(test.version))
			if test.wantErr {
				if err != ErrParseRunReadDependency {
					t.Fatalf("error = %v, want %v", err, ErrParseRunReadDependency)
				}
				return
			}
			if err != nil || result.Version != uint64(test.version) {
				t.Fatalf("summary = %#v, error = %v", result, err)
			}
		})
	}
}

func parseRunVersionRow(version int64) coredb.GetImportParseRunV2Row {
	now := time.Date(2026, 8, 2, 12, 0, 0, 0, time.UTC)
	validTime := pgtype.Timestamptz{Time: now, Valid: true}
	return coredb.GetImportParseRunV2Row{
		TenantID: parseRunUUID(parseTestTenantID), StoreID: parseRunUUID(parseTestStoreID),
		OutletID: parseRunUUID(parseTestOutletID), ResultParseRunID: parseRunUUID(parseTestRunID),
		UploadID: parseRunUUID(parseTestUploadID), UploadSha256: "sha256:" + parseTestSHA256,
		ParserVersion: "v2-033-test.1", State: string(RunStateStaged), SourceFormat: string(SourceFormatCSV),
		ImportKind: string(ImportKindStockSheet), RowCountTotal: 2, RowCountStaged: 1, RowCountError: 1,
		Version: version, CreatedAt: validTime, UpdatedAt: validTime,
	}
}
