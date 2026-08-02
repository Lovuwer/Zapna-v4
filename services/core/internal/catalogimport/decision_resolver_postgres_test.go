package catalogimport

import (
	"errors"
	"testing"

	"github.com/zapna/core/internal/db"
)

func scopedDecisionCoordinateTestRow() db.ListCatalogImportDecisionCoordinatesRow {
	parseRunID := postgresUUIDFromStringUnchecked("44444444-4444-4444-8444-444444444444")
	return db.ListCatalogImportDecisionCoordinatesRow{
		DecisionID:       postgresUUIDFromStringUnchecked("11111111-1111-4111-8111-111111111111"),
		ImportRunID:      postgresUUIDFromStringUnchecked("22222222-2222-4222-8222-222222222222"),
		StagedRowID:      postgresUUIDFromStringUnchecked("33333333-3333-4333-8333-333333333333"),
		ParseRunID:       parseRunID,
		RunParseRunID:    parseRunID,
		StagedParseRunID: parseRunID,
	}
}

func TestDecodeScopedDecisionCoordinateRejectsDuplicateRows(t *testing.T) {
	row := scopedDecisionCoordinateTestRow()
	_, err := decodeScopedDecisionCoordinates([]db.ListCatalogImportDecisionCoordinatesRow{row, row})
	if !errors.Is(err, ErrDecisionCoordinateCorrupt) {
		t.Fatalf("error = %v, want coordinate corruption", err)
	}
}

func TestDecodeScopedDecisionCoordinateRejectsMissingParentFacts(t *testing.T) {
	row := scopedDecisionCoordinateTestRow()
	row.RunParseRunID.Valid = false
	_, err := decodeScopedDecisionCoordinates([]db.ListCatalogImportDecisionCoordinatesRow{row})
	if !errors.Is(err, ErrDecisionCoordinateCorrupt) {
		t.Fatalf("error = %v, want coordinate corruption", err)
	}
}

func TestDecodeScopedDecisionCoordinateRejectsParseRunMismatch(t *testing.T) {
	row := scopedDecisionCoordinateTestRow()
	row.StagedParseRunID = postgresUUIDFromStringUnchecked("55555555-5555-4555-8555-555555555555")
	_, err := decodeScopedDecisionCoordinates([]db.ListCatalogImportDecisionCoordinatesRow{row})
	if !errors.Is(err, ErrDecisionCoordinateCorrupt) {
		t.Fatalf("error = %v, want coordinate corruption", err)
	}
}

func TestDecodeScopedDecisionCoordinateRejectsMalformedUUID(t *testing.T) {
	row := scopedDecisionCoordinateTestRow()
	row.DecisionID.Valid = false
	_, err := decodeScopedDecisionCoordinates([]db.ListCatalogImportDecisionCoordinatesRow{row})
	if !errors.Is(err, ErrDecisionCoordinateCorrupt) {
		t.Fatalf("error = %v, want coordinate corruption", err)
	}
}

func TestDecodeScopedDecisionCoordinateRejectsReservedNilUUID(t *testing.T) {
	row := scopedDecisionCoordinateTestRow()
	row.DecisionID = postgresUUIDFromStringUnchecked("00000000-0000-0000-0000-000000000000")
	_, err := decodeScopedDecisionCoordinates([]db.ListCatalogImportDecisionCoordinatesRow{row})
	if !errors.Is(err, ErrDecisionCoordinateCorrupt) {
		t.Fatalf("error = %v, want coordinate corruption", err)
	}
}

func TestDecodeScopedDecisionCoordinateReturnsOnlyCanonicalTriple(t *testing.T) {
	row := scopedDecisionCoordinateTestRow()
	got, err := decodeScopedDecisionCoordinates([]db.ListCatalogImportDecisionCoordinatesRow{row})
	if err != nil {
		t.Fatal(err)
	}
	want := ScopedDecisionCoordinate{
		DecisionID:  "11111111-1111-4111-8111-111111111111",
		ImportRunID: "22222222-2222-4222-8222-222222222222",
		StagedRowID: "33333333-3333-4333-8333-333333333333",
	}
	if got != want {
		t.Fatalf("coordinate = %#v, want %#v", got, want)
	}
}
