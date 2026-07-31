package catalogimport

import (
	"context"
	"testing"

	"github.com/zapna/core/internal/db"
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
