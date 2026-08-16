package catalogimport

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/zapna/core/internal/db"
	"github.com/zapna/core/internal/importparser"
	"github.com/zapna/core/internal/mapping"
)

func TestTrustedPreviewRowDerivesFactsAndNeverAutomaticallyAccepts(t *testing.T) {
	stagedID, err := postgresUUID("11111111-1111-4111-8111-111111111111")
	if err != nil {
		t.Fatal(err)
	}
	row, err := trustedPreviewRow(context.Background(), nil, postgresScope{}, db.ListImportStagedRowsSafeRow{
		StagedRowID:          stagedID,
		SourceSheetName:      "Products",
		SourceRowNumber:      7,
		NormalizedValuesJson: []byte(`{"item_code":"SKU-7","product_name":"Tea"}`),
		ParserErrorsJson:     []byte(`[]`),
		RowHash:              validHash(),
		RowState:             "staged",
	})
	if err != nil {
		t.Fatal(err)
	}
	if row.Decision != DecisionHold || row.DecisionVersion != 1 {
		t.Fatalf("trusted staging facts automatically accepted: %#v", row)
	}
	if row.Candidate.Fields[CandidateFieldItemCode] != "SKU-7" ||
		row.Candidate.Fields[CandidateFieldProductName] != "Tea" {
		t.Fatalf("trusted candidate not derived from staging: %#v", row.Candidate)
	}
	if row.Observation != nil || len(row.DuplicateCandidates) != 0 {
		t.Fatalf("caller-derived facts leaked into trusted row: %#v", row)
	}
}

func TestTrustedPreviewRowFailsClosedWithoutMappingAuthority(t *testing.T) {
	tests := []struct {
		name       string
		normalized string
	}{
		{name: "malformed", normalized: `{"item_code":`},
		{name: "nested candidate envelope", normalized: `{"fields":{"item_code":"SKU-7"}}`},
		{name: "trailing document", normalized: `{"item_code":"SKU-7"} {}`},
		{name: "unknown candidate field", normalized: `{"forged":"value"}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := trustedPreviewRow(context.Background(), nil, postgresScope{}, db.ListImportStagedRowsSafeRow{
				NormalizedValuesJson: []byte(test.normalized),
				ParserErrorsJson:     []byte(`[]`),
			})
			assertProblemCode(t, err, ProblemMappingProfileRequired)
		})
	}
}

func TestTrustedPreviewRowDerivesParserIssue(t *testing.T) {
	row, err := trustedPreviewRow(context.Background(), nil, postgresScope{}, db.ListImportStagedRowsSafeRow{
		NormalizedValuesJson: []byte(`{"item_code":"SKU-7"}`),
		ParserErrorsJson:     []byte(`[{"code":"source.invalid"}]`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(row.Issues) != 1 || row.Issues[0] != IssueMissingRequiredField {
		t.Fatalf("parser errors were not derived as a blocking issue: %#v", row.Issues)
	}
}

func TestTrustedProfilePreviewRowDerivesKindSpecificFieldsFromSafeSourceValues(t *testing.T) {
	tests := []struct {
		name          string
		kind          importparser.ImportKind
		profileFields map[mapping.TargetField]string
		sourceValues  map[string]string
		want          map[CandidateField]string
	}{
		{
			name: "stock sheet",
			kind: importparser.ImportKindStockSheet,
			profileFields: map[mapping.TargetField]string{
				mapping.TargetDisplayName:       "column:1",
				mapping.TargetSellingPricePaise: "column:2",
				mapping.TargetStockQuantity:     "column:3",
				mapping.TargetItemCode:          "column:4",
			},
			sourceValues: map[string]string{
				"column:1": "Tea", "column:2": "10.50", "column:3": "2", "column:4": "SKU-7",
			},
			want: map[CandidateField]string{
				CandidateFieldProductName:       "Tea",
				CandidateFieldCatalogKind:       "packaged",
				CandidateFieldSellingPricePaise: "1050",
				CandidateFieldStockQuantity:     "2.000",
				CandidateFieldItemCode:          "SKU-7",
			},
		},
		{
			name: "fresh produce sheet",
			kind: importparser.ImportKindFreshProduceSheet,
			profileFields: map[mapping.TargetField]string{
				mapping.TargetDisplayName:       "column:1",
				mapping.TargetPackSize:          "column:2",
				mapping.TargetUnit:              "column:3",
				mapping.TargetSellingPricePaise: "column:4",
				mapping.TargetStockQuantity:     "column:5",
			},
			sourceValues: map[string]string{
				"column:1": "Tomato", "column:2": "500", "column:3": "g", "column:4": "12.50", "column:5": "3",
			},
			want: map[CandidateField]string{
				CandidateFieldProductName:       "Tomato",
				CandidateFieldCatalogKind:       "fresh_produce",
				CandidateFieldPackSize:          "500",
				CandidateFieldUnitOfMeasure:     "g",
				CandidateFieldSellingPricePaise: "1250",
				CandidateFieldStockQuantity:     "3.000",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			row, err := trustedProfilePreviewRow(
				context.Background(), nil, postgresScope{}, db.ListImportStagedRowsSafeRow{
					StagedRowID:      mustPostgresUUID(t, "11111111-1111-4111-8111-111111111111"),
					SourceSheetName:  "Products",
					SourceRowNumber:  7,
					ParserErrorsJson: []byte(`[{}]`),
					RowHash:          validHash(),
					RowState:         "staged",
				},
				mapping.ActiveProfileCoordinate{
					ProfileID: "22222222-2222-4222-8222-222222222222", ParseRunID: "33333333-3333-4333-8333-333333333333",
					ProfileVersion: 4, ImportKind: test.kind, FieldMap: test.profileFields,
				}, test.sourceValues,
			)
			if err != nil {
				t.Fatal(err)
			}
			if row.Decision != DecisionHold || row.DecisionVersion != 1 {
				t.Fatalf("profile row was not held at version one: %#v", row)
			}
			if row.Coordinate.SourceSheetName != "Products" || row.Coordinate.SourceRowNumber != 7 ||
				row.Coordinate.RowSHA256 != validHash() || row.Coordinate.StagedRowID != "11111111-1111-4111-8111-111111111111" {
				t.Fatalf("server coordinate/hash not preserved: %#v", row.Coordinate)
			}
			if len(row.Issues) != 1 || row.Issues[0] != IssueMissingRequiredField {
				t.Fatalf("server parser issue not preserved: %#v", row.Issues)
			}
			for field, want := range test.want {
				if row.Candidate.Fields[field] != want {
					t.Fatalf("candidate[%s] = %q, want %q (%#v)", field, row.Candidate.Fields[field], want, row.Candidate.Fields)
				}
			}
		})
	}
}

func TestTrustedProfilePreviewRowKeepsParserErrorHeldWhenPackagedStockIsFractional(t *testing.T) {
	baseRow := db.ListImportStagedRowsSafeRow{
		StagedRowID:      mustPostgresUUID(t, "11111111-1111-4111-8111-111111111111"),
		SourceSheetName:  "Products",
		SourceRowNumber:  7,
		ParserErrorsJson: []byte(`[{"code":"import_parser.whole_pack_quantity_required","field_path":"raw_values[2]"}]`),
		RowHash:          validHash(),
		RowState:         "parser_error",
	}
	profile := mapping.ActiveProfileCoordinate{
		ProfileID: "22222222-2222-4222-8222-222222222222", ParseRunID: "33333333-3333-4333-8333-333333333333",
		ProfileVersion: 1, ImportKind: importparser.ImportKindStockSheet,
		FieldMap: map[mapping.TargetField]string{
			mapping.TargetDisplayName:       "column:1",
			mapping.TargetSellingPricePaise: "column:2",
			mapping.TargetStockQuantity:     "column:3",
			mapping.TargetItemCode:          "column:4",
		},
	}
	sourceValues := map[string]string{
		"column:1": "Tea", "column:2": "10.50", "column:3": "12.500", "column:4": "SKU-7",
	}
	row, err := trustedProfilePreviewRow(
		context.Background(), nil, postgresScope{}, baseRow, profile, sourceValues,
	)
	if err != nil {
		t.Fatal(err)
	}
	if row.Decision != DecisionHold || row.DecisionVersion != 1 {
		t.Fatalf("parser-error row was not held at version one: %#v", row)
	}
	if len(row.Issues) != 1 || row.Issues[0] != IssueMissingRequiredField {
		t.Fatalf("parser error was not preserved as a blocking issue: %#v", row.Issues)
	}
	if _, exists := row.Candidate.Fields[CandidateFieldStockQuantity]; exists {
		t.Fatalf("invalid packaged stock leaked into candidate: %#v", row.Candidate.Fields)
	}
	for field, want := range map[CandidateField]string{
		CandidateFieldProductName:       "Tea",
		CandidateFieldCatalogKind:       "packaged",
		CandidateFieldSellingPricePaise: "1050",
		CandidateFieldItemCode:          "SKU-7",
	} {
		if row.Candidate.Fields[field] != want {
			t.Fatalf("candidate[%s] = %q, want %q (%#v)", field, row.Candidate.Fields[field], want, row.Candidate.Fields)
		}
	}

	baseRow.RowState = "staged"
	_, err = trustedProfilePreviewRow(context.Background(), nil, postgresScope{}, baseRow, profile, sourceValues)
	assertProblemCode(t, err, ProblemMappingProfileRequired)
}

func TestTrustedProfilePreviewRowKeepsParserInvalidMappedNumbersHeld(t *testing.T) {
	for _, test := range []struct {
		name         string
		target       mapping.TargetField
		candidate    CandidateField
		raw          string
		parserCode   string
		parserColumn string
	}{
		{
			name: "invalid money", target: mapping.TargetSellingPricePaise,
			candidate: CandidateFieldSellingPricePaise, raw: "not-money",
			parserCode: "import_parser.invalid_money", parserColumn: "raw_values[1]",
		},
		{
			name: "invalid quantity", target: mapping.TargetStockQuantity,
			candidate: CandidateFieldStockQuantity, raw: "-2.500",
			parserCode: "import_parser.invalid_quantity", parserColumn: "raw_values[1]",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			row, err := trustedProfilePreviewRow(
				context.Background(), nil, postgresScope{}, db.ListImportStagedRowsSafeRow{
					StagedRowID:      mustPostgresUUID(t, "11111111-1111-4111-8111-111111111111"),
					SourceSheetName:  "Products",
					SourceRowNumber:  7,
					ParserErrorsJson: []byte(`[{"code":"` + test.parserCode + `","field_path":"` + test.parserColumn + `"}]`),
					RowHash:          validHash(),
					RowState:         "parser_error",
				},
				mapping.ActiveProfileCoordinate{
					ProfileID: "22222222-2222-4222-8222-222222222222", ParseRunID: "33333333-3333-4333-8333-333333333333",
					ProfileVersion: 1, ImportKind: importparser.ImportKindStockSheet,
					FieldMap: map[mapping.TargetField]string{
						mapping.TargetDisplayName: "column:1",
						test.target:               "column:2",
					},
				},
				map[string]string{"column:1": "Tea", "column:2": test.raw},
			)
			if err != nil {
				t.Fatal(err)
			}
			if row.Decision != DecisionHold || len(row.Issues) != 1 ||
				row.Issues[0] != IssueMissingRequiredField {
				t.Fatalf("parser-invalid row was not held: %#v", row)
			}
			if _, exists := row.Candidate.Fields[test.candidate]; exists {
				t.Fatalf("invalid mapped value leaked into candidate: %#v", row.Candidate.Fields)
			}
			if row.Candidate.Fields[CandidateFieldProductName] != "Tea" {
				t.Fatalf("valid mapped fields were lost: %#v", row.Candidate.Fields)
			}
		})
	}
}

func TestTrustedProfilePreviewRowFailsClosedForMissingOrNonCanonicalSourceValues(t *testing.T) {
	profile := mapping.ActiveProfileCoordinate{
		ProfileID: "22222222-2222-4222-8222-222222222222", ParseRunID: "33333333-3333-4333-8333-333333333333",
		ProfileVersion: 1, ImportKind: importparser.ImportKindStockSheet,
		FieldMap: map[mapping.TargetField]string{mapping.TargetDisplayName: "column:1"},
	}
	baseRow := db.ListImportStagedRowsSafeRow{
		StagedRowID:     mustPostgresUUID(t, "11111111-1111-4111-8111-111111111111"),
		SourceSheetName: "Products", SourceRowNumber: 7, ParserErrorsJson: []byte(`[]`), RowHash: validHash(), RowState: "staged",
	}
	for _, test := range []struct {
		name         string
		fieldMap     map[mapping.TargetField]string
		sourceValues map[string]string
	}{
		{name: "missing value", fieldMap: profile.FieldMap, sourceValues: map[string]string{}},
		{name: "non canonical source ref", fieldMap: map[mapping.TargetField]string{mapping.TargetDisplayName: "column:01"}, sourceValues: map[string]string{"column:01": "Tea"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			profile.FieldMap = test.fieldMap
			_, err := trustedProfilePreviewRow(context.Background(), nil, postgresScope{}, baseRow, profile, test.sourceValues)
			assertProblemCode(t, err, ProblemMappingProfileRequired)
		})
	}
}

func mustPostgresUUID(t *testing.T, value string) pgtype.UUID {
	t.Helper()
	parsed, err := postgresUUID(value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}
