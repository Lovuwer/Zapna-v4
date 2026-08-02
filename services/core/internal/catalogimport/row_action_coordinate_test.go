package catalogimport

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/idempotency"
)

type v2025RowActionCoordinateStore struct {
	rejectingWorkflowStore
	coordinate RowActionCoordinate
	err        error
	calls      int
	scope      Scope
	query      RowActionCoordinateQuery
}

func (store *v2025RowActionCoordinateStore) ReadRowActionCoordinate(
	_ context.Context,
	scope Scope,
	query RowActionCoordinateQuery,
) (RowActionCoordinate, error) {
	store.calls++
	store.scope = scope
	store.query = query
	if store.err != nil {
		return RowActionCoordinate{}, store.err
	}
	return store.coordinate, nil
}

func TestReadRowActionCoordinateRequiresCapabilityBeforeLookup(t *testing.T) {
	store := &v2025RowActionCoordinateStore{}
	service := NewService(store, StaticGuards{ValidateEnabled: true})

	_, err := service.ReadRowActionCoordinate(context.Background(), validScope(), RowActionCoordinateQuery{
		ImportRunID: "44444444-4444-4444-8444-444444444444",
		StagedRowID: "66666666-6666-4666-8666-666666666666",
	})
	if !errors.Is(err, ErrCapabilityRequired) {
		t.Fatalf("error = %v, want capability required", err)
	}
	if store.calls != 0 {
		t.Fatalf("coordinate reader calls = %d, want 0", store.calls)
	}
}

func TestReadRowActionCoordinateRequiresValidateGuardBeforeLookup(t *testing.T) {
	store := &v2025RowActionCoordinateStore{}
	service := NewService(store, StaticGuards{}, allowingRouteAuthorizer{})

	_, err := service.ReadRowActionCoordinate(context.Background(), validScope(), RowActionCoordinateQuery{
		ImportRunID: "44444444-4444-4444-8444-444444444444",
		StagedRowID: "66666666-6666-4666-8666-666666666666",
	})
	assertProblemCode(t, err, ProblemFeatureDisabled)
	if store.calls != 0 {
		t.Fatalf("coordinate reader calls = %d, want 0", store.calls)
	}
}

func TestReadRowActionCoordinateNormalizesScopeAndPair(t *testing.T) {
	const runID = "44444444-4444-4444-8444-444444444444"
	const stagedRowID = "66666666-6666-4666-8666-666666666666"
	store := &v2025RowActionCoordinateStore{coordinate: RowActionCoordinate{
		DecisionID: "77777777-7777-4777-8777-777777777777", ImportRunID: runID,
		StagedRowID: stagedRowID, RunVersion: 4, DecisionVersion: 2,
	}}
	service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})
	scope := validScope()
	scope.TenantID = strings.ToUpper(scope.TenantID)
	scope.StoreID = strings.ToUpper(scope.StoreID)
	scope.OutletID = strings.ToUpper(scope.OutletID)

	got, err := service.ReadRowActionCoordinate(context.Background(), scope, RowActionCoordinateQuery{
		ImportRunID: strings.ToUpper(runID), StagedRowID: strings.ToUpper(stagedRowID),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got != store.coordinate {
		t.Fatalf("coordinate = %#v, want %#v", got, store.coordinate)
	}
	if store.calls != 1 || store.query.ImportRunID != runID || store.query.StagedRowID != stagedRowID {
		t.Fatalf("reader call = %d/%#v, want 1/%q/%q", store.calls, store.query, runID, stagedRowID)
	}
	if store.scope.TenantID != strings.ToLower(scope.TenantID) ||
		store.scope.StoreID != strings.ToLower(scope.StoreID) ||
		store.scope.OutletID != strings.ToLower(scope.OutletID) {
		t.Fatalf("trusted scope = %#v, want normalized UUID scope", store.scope)
	}
}

func TestReadRowActionCoordinateRejectsInvalidPairBeforeLookup(t *testing.T) {
	store := &v2025RowActionCoordinateStore{}
	service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})

	_, err := service.ReadRowActionCoordinate(context.Background(), validScope(), RowActionCoordinateQuery{
		ImportRunID: "not-a-uuid", StagedRowID: "66666666-6666-4666-8666-666666666666",
	})
	if !errors.Is(err, ErrInvalidDomainValue) {
		t.Fatalf("error = %v, want invalid domain value", err)
	}
	if store.calls != 0 {
		t.Fatalf("coordinate reader calls = %d, want 0", store.calls)
	}
}

func TestReadRowActionCoordinateReturnsStoreUnavailableWithoutReader(t *testing.T) {
	service := NewService(rejectingWorkflowStore{}, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})

	_, err := service.ReadRowActionCoordinate(context.Background(), validScope(), RowActionCoordinateQuery{
		ImportRunID: "44444444-4444-4444-8444-444444444444",
		StagedRowID: "66666666-6666-4666-8666-666666666666",
	})
	if !errors.Is(err, idempotency.ErrStoreUnavailable) {
		t.Fatalf("error = %v, want store unavailable", err)
	}
}

func TestDecodeRowActionCoordinatesConcealsAbsenceAndRejectsCorruption(t *testing.T) {
	const runID = "44444444-4444-4444-8444-444444444444"
	const stagedRowID = "66666666-6666-4666-8666-666666666666"
	const decisionID = "77777777-7777-4777-8777-777777777777"
	const parseRunID = "55555555-5555-4555-8555-555555555555"
	const otherID = "88888888-8888-4888-8888-888888888888"
	base := v2025RowActionCoordinateRow(runID, stagedRowID, decisionID, parseRunID)

	tests := []struct {
		name      string
		rows      []db.ListCatalogImportRowActionCoordinatesRow
		expected  string
		wantError error
	}{
		{name: "missing", wantError: ErrRowActionCoordinateNotFound},
		{name: "duplicate", rows: []db.ListCatalogImportRowActionCoordinatesRow{base, base}, expected: runID, wantError: ErrImportRunStateCorrupt},
		{name: "null decision", rows: []db.ListCatalogImportRowActionCoordinatesRow{{ImportRunID: base.ImportRunID, StagedRowID: base.StagedRowID, ParseRunID: base.ParseRunID, RunParseRunID: base.RunParseRunID, StagedParseRunID: base.StagedParseRunID, RunVersion: base.RunVersion, DecisionVersion: base.DecisionVersion}}, expected: runID, wantError: ErrImportRunStateCorrupt},
		{name: "reserved nil decision", rows: []db.ListCatalogImportRowActionCoordinatesRow{func() db.ListCatalogImportRowActionCoordinatesRow {
			row := base
			row.DecisionID = v2025RowActionCoordinateUUID("00000000-0000-0000-0000-000000000000")
			return row
		}()}, expected: runID, wantError: ErrImportRunStateCorrupt},
		{name: "missing run version", rows: []db.ListCatalogImportRowActionCoordinatesRow{{DecisionID: base.DecisionID, ImportRunID: base.ImportRunID, StagedRowID: base.StagedRowID, ParseRunID: base.ParseRunID, RunParseRunID: base.RunParseRunID, StagedParseRunID: base.StagedParseRunID, DecisionVersion: base.DecisionVersion}}, expected: runID, wantError: ErrImportRunStateCorrupt},
		{name: "parse mismatch", rows: []db.ListCatalogImportRowActionCoordinatesRow{func() db.ListCatalogImportRowActionCoordinatesRow {
			row := base
			row.RunParseRunID = v2025RowActionCoordinateUUID(otherID)
			return row
		}()}, expected: runID, wantError: ErrImportRunStateCorrupt},
		{name: "run mismatch", rows: []db.ListCatalogImportRowActionCoordinatesRow{base}, expected: otherID, wantError: ErrImportRunStateCorrupt},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := decodeRowActionCoordinates(test.rows, test.expected, stagedRowID)
			if !errors.Is(err, test.wantError) {
				t.Fatalf("error = %v, want %v", err, test.wantError)
			}
		})
	}

	got, err := decodeRowActionCoordinates([]db.ListCatalogImportRowActionCoordinatesRow{base}, runID, stagedRowID)
	if err != nil {
		t.Fatal(err)
	}
	want := RowActionCoordinate{DecisionID: decisionID, ImportRunID: runID, StagedRowID: stagedRowID, RunVersion: 7, DecisionVersion: 3}
	if got != want {
		t.Fatalf("coordinate = %#v, want %#v", got, want)
	}
}

func v2025RowActionCoordinateRow(runID, stagedRowID, decisionID, parseRunID string) db.ListCatalogImportRowActionCoordinatesRow {
	return db.ListCatalogImportRowActionCoordinatesRow{
		DecisionID: v2025RowActionCoordinateUUID(decisionID), ImportRunID: v2025RowActionCoordinateUUID(runID),
		StagedRowID: v2025RowActionCoordinateUUID(stagedRowID), ParseRunID: v2025RowActionCoordinateUUID(parseRunID),
		RunParseRunID: v2025RowActionCoordinateUUID(parseRunID), StagedParseRunID: v2025RowActionCoordinateUUID(parseRunID),
		RunVersion: pgtype.Int8{Int64: 7, Valid: true}, DecisionVersion: 3,
	}
}

func v2025RowActionCoordinateUUID(value string) pgtype.UUID {
	parsed, err := uuid.Parse(value)
	if err != nil {
		panic(err)
	}
	return pgtype.UUID{Bytes: [16]byte(parsed), Valid: true}
}
