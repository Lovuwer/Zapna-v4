package mapping

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	coredb "github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/importparser"
)

func TestActiveProfileReadSessionReturnsExactActiveCoordinate(t *testing.T) {
	request := validMappingRequestContext()
	profileID := uuid.NewString()
	db := &activeProfileReadDB{row: activeProfileDBRow{
		tenantID: request.Scope.TenantID, storeID: request.Scope.StoreID,
		outletID: request.Scope.OutletID, profileID: profileID,
		parseRunID: uuid.NewString(), kind: string(importparser.ImportKindStockSheet),
		profileVersion: 7, fieldMap: `{"display_name":"column:1","selling_price_paise":"column:2","stock_quantity":"column:3"}`,
		createdFromRunID: uuid.NewString(), approvedBy: request.ActorID,
		state: string(ProfileStateActive), stateVersion: 2,
		createdAt: time.Unix(10, 0).UTC(), updatedAt: time.Unix(11, 0).UTC(),
	}}
	session := NewActiveProfileReadSession(db)
	coordinate, err := session.ReadActiveProfile(
		context.Background(), request, importparser.ImportKindStockSheet, profileID, 7,
	)
	if err != nil {
		t.Fatal(err)
	}
	if coordinate.ProfileID != profileID || coordinate.ParseRunID != db.row.parseRunID || coordinate.ProfileVersion != 7 ||
		coordinate.ImportKind != importparser.ImportKindStockSheet ||
		len(coordinate.FieldMap) != 3 ||
		coordinate.FieldMap[TargetDisplayName] != "column:1" {
		t.Fatalf("coordinate = %#v", coordinate)
	}
	if !strings.Contains(db.query, "mapping_profile_id = $4::uuid") ||
		!strings.Contains(db.query, "import_kind = $5::text") ||
		!strings.Contains(db.query, "profile_version = $6::bigint") ||
		!strings.Contains(db.query, "state = 'active'") {
		t.Fatalf("query does not retain exact active predicates: %s", db.query)
	}
	if len(db.args) != 6 || db.args[0] != request.Scope.TenantID ||
		db.args[1] != request.Scope.StoreID || db.args[2] != request.Scope.OutletID ||
		db.args[3] != profileID || db.args[4] != string(importparser.ImportKindStockSheet) ||
		db.args[5] != int64(7) {
		t.Fatalf("query args = %#v", db.args)
	}
	if db.execCalls != 0 || db.beginCalls != 0 {
		t.Fatalf("session took transaction ownership: exec=%d begin=%d", db.execCalls, db.beginCalls)
	}
}

func TestActiveProfileReadSessionConcealsMissingInactiveAndWrongScopeProfiles(t *testing.T) {
	request := validMappingRequestContext()
	profileID := uuid.NewString()
	for name, row := range map[string]activeProfileDBRow{
		"missing": {},
		"inactive": {
			tenantID: request.Scope.TenantID, storeID: request.Scope.StoreID,
			outletID: request.Scope.OutletID, profileID: profileID,
			parseRunID: uuid.NewString(), kind: string(importparser.ImportKindStockSheet),
			profileVersion: 1, fieldMap: `{"display_name":"column:1","selling_price_paise":"column:2","stock_quantity":"column:3"}`,
			createdFromRunID: uuid.NewString(), approvedBy: request.ActorID,
			state: string(ProfileStateRevoked), stateVersion: 2,
			createdAt: time.Unix(10, 0).UTC(), updatedAt: time.Unix(11, 0).UTC(),
		},
		"wrong scope": {
			tenantID: uuid.NewString(), storeID: request.Scope.StoreID,
			outletID: request.Scope.OutletID, profileID: profileID,
			parseRunID: uuid.NewString(), kind: string(importparser.ImportKindStockSheet),
			profileVersion: 1, fieldMap: `{"display_name":"column:1","selling_price_paise":"column:2","stock_quantity":"column:3"}`,
			createdFromRunID: uuid.NewString(), approvedBy: request.ActorID,
			state: string(ProfileStateActive), stateVersion: 1,
			createdAt: time.Unix(10, 0).UTC(), updatedAt: time.Unix(11, 0).UTC(),
		},
	} {
		db := &activeProfileReadDB{row: row}
		if name == "missing" {
			db.rowErr = pgx.ErrNoRows
		}
		_, err := NewActiveProfileReadSession(db).ReadActiveProfile(
			context.Background(), request, importparser.ImportKindStockSheet, profileID, 1,
		)
		if !errors.Is(err, ErrMappingNotFound) {
			t.Fatalf("%s error = %v, want concealed not found", name, err)
		}
	}
}

func TestActiveProfileReadSessionRejectsNonCanonicalProfileFieldSources(t *testing.T) {
	request := validMappingRequestContext()
	profileID := uuid.NewString()
	for source := range map[string]struct{}{
		"header": {},
		"row":    {},
		"zero":   {},
	} {
		fieldMap := `{"display_name":"column:1","selling_price_paise":"column:2","stock_quantity":"column:3"}`
		switch source {
		case "header":
			fieldMap = `{"display_name":"Price","selling_price_paise":"column:2","stock_quantity":"column:3"}`
		case "row":
			fieldMap = `{"display_name":"row:` + uuid.NewString() + `","selling_price_paise":"column:2","stock_quantity":"column:3"}`
		case "zero":
			fieldMap = `{"display_name":"column:0","selling_price_paise":"column:2","stock_quantity":"column:3"}`
		}
		db := &activeProfileReadDB{row: activeProfileDBRow{
			tenantID: request.Scope.TenantID, storeID: request.Scope.StoreID,
			outletID: request.Scope.OutletID, profileID: profileID,
			parseRunID: uuid.NewString(), kind: string(importparser.ImportKindStockSheet),
			profileVersion: 1, fieldMap: fieldMap,
			createdFromRunID: uuid.NewString(), approvedBy: request.ActorID,
			state: string(ProfileStateActive), stateVersion: 1,
			createdAt: time.Unix(10, 0).UTC(), updatedAt: time.Unix(11, 0).UTC(),
		}}
		_, err := NewActiveProfileReadSession(db).ReadActiveProfile(
			context.Background(), request, importparser.ImportKindStockSheet, profileID, 1,
		)
		if !errors.Is(err, ErrMappingConfiguration) {
			t.Fatalf("%s source error = %v, want configuration failure", source, err)
		}
	}
}

func TestActiveProfileReadSessionValidatesInputsBeforeDatabaseLookup(t *testing.T) {
	db := &activeProfileReadDB{}
	request := validMappingRequestContext()
	profileID := uuid.NewString()
	cases := []struct {
		name string
		kind importparser.ImportKind
		id   string
		ver  int64
		want error
	}{
		{"unknown kind", importparser.ImportKind("unknown"), profileID, 1, ErrInvalidImportKind},
		{"bad id", importparser.ImportKindStockSheet, "not-a-uuid", 1, ErrMappingRequest},
		{"zero version", importparser.ImportKindStockSheet, profileID, 0, ErrMappingRequest},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewActiveProfileReadSession(db).ReadActiveProfile(
				context.Background(), request, test.kind, test.id, test.ver,
			)
			if !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
			if db.query != "" {
				t.Fatalf("invalid request reached database: %q", db.query)
			}
		})
	}
}

type activeProfileReadDB struct {
	query      string
	args       []any
	row        activeProfileDBRow
	rowErr     error
	execCalls  int
	beginCalls int
}

func (db *activeProfileReadDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	db.execCalls++
	return pgconn.CommandTag{}, nil
}

func (*activeProfileReadDB) Query(context.Context, string, ...any) (coredb.Rows, error) {
	return nil, nil
}

func (db *activeProfileReadDB) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	db.query, db.args = query, append([]any(nil), args...)
	return activeProfileReadRow{value: db.row, err: db.rowErr}
}

type activeProfileDBRow struct {
	tenantID, storeID, outletID, profileID, parseRunID, kind string
	profileVersion                                           int64
	fieldMap, createdFromRunID, state, approvedBy            string
	stateVersion                                             int64
	createdAt, updatedAt                                     time.Time
}

type activeProfileReadRow struct {
	value activeProfileDBRow
	err   error
}

func (row activeProfileReadRow) Scan(dest ...any) error {
	if row.err != nil {
		return row.err
	}
	if len(dest) != 14 {
		return errors.New("unexpected active profile projection")
	}
	values := []any{
		row.value.tenantID, row.value.storeID, row.value.outletID,
		row.value.profileID, row.value.parseRunID, row.value.kind,
		row.value.profileVersion, []byte(row.value.fieldMap), row.value.createdFromRunID,
		sql.NullString{String: row.value.approvedBy, Valid: row.value.approvedBy != ""},
		row.value.state, row.value.stateVersion, row.value.createdAt, row.value.updatedAt,
	}
	for index, value := range values {
		switch target := dest[index].(type) {
		case *string:
			*target = value.(string)
		case *int64:
			*target = value.(int64)
		case *[]byte:
			*target = append((*target)[:0], value.([]byte)...)
		case *sql.NullString:
			*target = value.(sql.NullString)
		case *time.Time:
			*target = value.(time.Time)
		default:
			return errors.New("unsupported active profile scan target")
		}
	}
	return nil
}
