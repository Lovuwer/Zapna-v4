package catalogimport

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

type previewFixture struct {
	Version         string         `json:"version"`
	Input           PreviewInput   `json:"input"`
	ExpectedSummary PreviewSummary `json:"expected_summary"`
}

func TestPreviewFixtureBuildsDeterministically(t *testing.T) {
	fixture := loadPreviewFixture(t)
	if fixture.Version != "v1" {
		t.Fatalf("fixture version = %q, want v1", fixture.Version)
	}
	preview, err := BuildPreview(fixture.Input)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(preview.Summary, fixture.ExpectedSummary) {
		t.Fatalf("summary = %#v, want %#v", preview.Summary, fixture.ExpectedSummary)
	}
	if !validSHA256Digest(preview.PreviewHash) || !validSHA256Digest(preview.ApprovedRowsHash) {
		t.Fatalf("preview hashes are not canonical: preview=%q approved=%q", preview.PreviewHash, preview.ApprovedRowsHash)
	}
	if len(preview.Rows) != 10 {
		t.Fatalf("row count = %d, want 10", len(preview.Rows))
	}
	for index := 1; index < len(preview.Rows); index++ {
		if compareRowCoordinate(preview.Rows[index-1].Coordinate, preview.Rows[index].Coordinate) >= 0 {
			t.Fatalf("rows are not in stable coordinate order at %d: %#v then %#v", index, preview.Rows[index-1].Coordinate, preview.Rows[index].Coordinate)
		}
	}
	if got := preview.Rows[0].Candidate.Fields[CandidateFieldProductName]; got != "Basmati Rice" {
		t.Fatalf("normalized product name = %q", got)
	}
	if got := preview.Rows[0].Candidate.Fields[CandidateFieldStockQuantity]; got != "4.000" {
		t.Fatalf("normalized whole-pack quantity = %q", got)
	}
	if got := preview.Rows[0].Candidate.Fields[CandidateFieldSellingPricePaise]; got != "9900" {
		t.Fatalf("normalized paise = %q", got)
	}
	for _, row := range preview.Rows {
		if row.Decision == DecisionAccept || row.Decision == DecisionEditAccept {
			if !validSHA256Digest(row.ApprovedRowHash) {
				t.Errorf("approved row %s has invalid hash %q", row.Coordinate.StagedRowID, row.ApprovedRowHash)
			}
		} else if row.ApprovedRowHash != "" {
			t.Errorf("non-approved row %s has approved hash %q", row.Coordinate.StagedRowID, row.ApprovedRowHash)
		}
		if !slices.IsSorted(row.Issues) {
			t.Errorf("issues are not sorted for row %s: %#v", row.Coordinate.StagedRowID, row.Issues)
		}
		if !slices.IsSortedFunc(row.DuplicateCandidates, compareRowCoordinate) {
			t.Errorf("duplicates are not sorted for row %s: %#v", row.Coordinate.StagedRowID, row.DuplicateCandidates)
		}
	}
}

func TestBuildPreviewPreservesDecisionIDForApprovalIdentity(t *testing.T) {
	input := validPreviewInput()
	input.Rows[0].DecisionID = "77777777-7777-4777-8777-777777777777"
	input.Rows[0].Decision = DecisionAccept

	preview, err := BuildPreview(input)
	if err != nil {
		t.Fatal(err)
	}
	if got := preview.Rows[0].DecisionID; got != input.Rows[0].DecisionID {
		t.Fatalf("BuildPreview decision id=%q want=%q", got, input.Rows[0].DecisionID)
	}
}

func TestPreviewHashStableUnderInputMapAndTimeRepresentationOrder(t *testing.T) {
	fixture := loadPreviewFixture(t)
	first, err := BuildPreview(fixture.Input)
	if err != nil {
		t.Fatal(err)
	}

	reordered := loadPreviewFixture(t).Input
	slices.Reverse(reordered.Rows)
	for index := range reordered.Rows {
		keys := make([]CandidateField, 0, len(reordered.Rows[index].Candidate.Fields))
		for key := range reordered.Rows[index].Candidate.Fields {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		slices.Reverse(keys)
		fields := make(map[CandidateField]string, len(keys))
		for _, key := range keys {
			fields[key] = reordered.Rows[index].Candidate.Fields[key]
		}
		reordered.Rows[index].Candidate.Fields = fields
		if reordered.Rows[index].Observation != nil {
			reordered.Rows[index].Observation.NormalizedAt = reordered.Rows[index].Observation.NormalizedAt.In(time.FixedZone("normalized-display", 0))
			reordered.Rows[index].Observation.ServerReceivedAt = reordered.Rows[index].Observation.ServerReceivedAt.In(time.FixedZone("receipt-display", 0))
		}
	}
	second, err := BuildPreview(reordered)
	if err != nil {
		t.Fatal(err)
	}
	if first.PreviewHash != second.PreviewHash ||
		first.ApprovedRowsHash != second.ApprovedRowsHash ||
		!reflect.DeepEqual(first.Summary, second.Summary) {
		t.Fatalf("reordering changed preview: first=%#v second=%#v", first, second)
	}
}

func TestRowCoordinateUsesV2033SheetNameOrdering(t *testing.T) {
	coordinates := []RowCoordinate{
		decodeRowCoordinate(t, `{"source_sheet_name":"NA","source_row_number":2,"staged_row_id":"30000000-0000-4000-8000-000000000003","row_sha256":"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`),
		decodeRowCoordinate(t, `{"source_sheet_name":"A\u030A","source_row_number":2,"staged_row_id":"20000000-0000-4000-8000-000000000002","row_sha256":"sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"}`),
		decodeRowCoordinate(t, `{"source_sheet_name":" Stock  Ledger ","source_row_number":2,"staged_row_id":"10000000-0000-4000-8000-000000000001","row_sha256":"sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"}`),
	}
	slices.SortFunc(coordinates, compareRowCoordinate)
	got := make([]string, len(coordinates))
	for index := range coordinates {
		got[index] = rowCoordinateSheetName(t, coordinates[index])
	}
	if want := []string{" Stock  Ledger ", "A\u030A", "NA"}; !slices.Equal(got, want) {
		t.Fatalf("bytewise UTF-8 sheet ordering = %#v, want %#v", got, want)
	}
}

func TestPreviewAllowsV2033DuplicateSheetRowPositions(t *testing.T) {
	input := loadPreviewFixture(t).Input
	first := &input.Rows[0].Coordinate
	second := &input.Rows[1].Coordinate
	secondStagedRowID := second.StagedRowID
	setRowCoordinateSheetName(t, first, "Stock")
	setRowCoordinateSheetName(t, second, "Stock")
	second.SourceRowNumber = first.SourceRowNumber
	for rowIndex := range input.Rows {
		for duplicateIndex := range input.Rows[rowIndex].DuplicateCandidates {
			duplicate := &input.Rows[rowIndex].DuplicateCandidates[duplicateIndex]
			if duplicate.StagedRowID == secondStagedRowID {
				setRowCoordinateSheetName(t, duplicate, "Stock")
				duplicate.SourceRowNumber = first.SourceRowNumber
			}
		}
	}
	if _, err := BuildPreview(input); err != nil {
		t.Fatalf("distinct staged rows at the same V2-033 sheet/row position were rejected: %v", err)
	}
}

func TestRowCoordinatePreservesAndHashesExactV2033SheetName(t *testing.T) {
	hashes := make(map[string]string)
	for _, sheetName := range []string{"NA", " Stock  Ledger ", "Stock Ledger", "A\u030A", "Å", " \t ", strings.Repeat("a", 128)} {
		t.Run(sheetName, func(t *testing.T) {
			coordinate := decodeRowCoordinate(t, `{"source_sheet_name":"Stock","source_row_number":2,"staged_row_id":"10000000-0000-4000-8000-000000000001","row_sha256":"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`)
			setRowCoordinateSheetName(t, &coordinate, sheetName)
			normalized, err := normalizeRowCoordinate(coordinate)
			if err != nil {
				t.Fatalf("normalizeRowCoordinate(%q) error = %v", sheetName, err)
			}
			if normalized.SourceSheetName != sheetName {
				t.Fatalf("sheet name = %q, want exact %q", normalized.SourceSheetName, sheetName)
			}
			canonical, err := normalized.canonicalBytes()
			if err != nil {
				t.Fatal(err)
			}
			hash, err := domainHash("test.catalog-import.row-coordinate", canonical)
			if err != nil {
				t.Fatal(err)
			}
			hashes[sheetName] = hash
		})
	}
	for _, pair := range [][2]string{
		{" Stock  Ledger ", "Stock Ledger"},
		{"A\u030A", "Å"},
	} {
		if hashes[pair[0]] == hashes[pair[1]] {
			t.Fatalf("distinct V2-033 sheet names %q and %q collapsed in coordinate hash", pair[0], pair[1])
		}
	}
}

func TestRowCoordinateRejectsOnlyV2033InvalidSheetNames(t *testing.T) {
	for _, sheetName := range []string{"", " ", "   ", strings.Repeat("a", 129)} {
		t.Run(sheetName, func(t *testing.T) {
			coordinate := decodeRowCoordinate(t, `{"source_sheet_name":"Stock","source_row_number":2,"staged_row_id":"10000000-0000-4000-8000-000000000001","row_sha256":"sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"}`)
			setRowCoordinateSheetName(t, &coordinate, sheetName)
			if _, err := normalizeRowCoordinate(coordinate); !errors.Is(err, ErrInvalidDomainValue) {
				t.Fatalf("normalizeRowCoordinate(%q) error = %v, want ErrInvalidDomainValue", sheetName, err)
			}
		})
	}
}

func TestPreviewHashDriftsForEveryApprovalBoundField(t *testing.T) {
	baselineFixture := loadPreviewFixture(t)
	baseline, err := BuildPreview(baselineFixture.Input)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name   string
		mutate func(*PreviewInput)
	}{
		{
			name: "row edit",
			mutate: func(input *PreviewInput) {
				input.Rows[previewAcceptedRowIndex(input)].Candidate.Fields[CandidateFieldProductName] = "Edited product"
			},
		},
		{
			name: "decision version",
			mutate: func(input *PreviewInput) {
				input.Rows[previewAcceptedRowIndex(input)].DecisionVersion++
			},
		},
		{
			name: "provenance evidence hash",
			mutate: func(input *PreviewInput) {
				input.Rows[previewAcceptedRowIndex(input)].Observation.EvidenceHash = testDigest("b")
			},
		},
		{
			name: "mapping version",
			mutate: func(input *PreviewInput) {
				input.MappingProfile.Version++
			},
		},
		{
			name: "image readiness",
			mutate: func(input *PreviewInput) {
				input.Rows[previewAcceptedRowIndex(input)].Candidate.Fields[CandidateFieldImageReadinessHash] = testDigest("d")
			},
		},
		{
			name: "staged evidence",
			mutate: func(input *PreviewInput) {
				index := previewAcceptedRowIndex(input)
				stagedRowID := input.Rows[index].Coordinate.StagedRowID
				input.Rows[index].Coordinate.RowSHA256 = testDigest("0")
				for rowIndex := range input.Rows {
					for duplicateIndex := range input.Rows[rowIndex].DuplicateCandidates {
						duplicate := &input.Rows[rowIndex].DuplicateCandidates[duplicateIndex]
						if duplicate.StagedRowID == stagedRowID {
							duplicate.RowSHA256 = testDigest("0")
						}
					}
				}
			},
		},
	}
	for _, testCase := range tests {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			input := loadPreviewFixture(t).Input
			testCase.mutate(&input)
			got, err := BuildPreview(input)
			if err != nil {
				t.Fatal(err)
			}
			if got.PreviewHash == baseline.PreviewHash {
				t.Fatal("preview hash did not drift")
			}
			if got.ApprovedRowsHash == baseline.ApprovedRowsHash {
				t.Fatal("approved rows hash did not drift")
			}
		})
	}
}

func TestPreviewBindsExplicitMappingAbsence(t *testing.T) {
	withMappingFixture := loadPreviewFixture(t)
	withMapping, err := BuildPreview(withMappingFixture.Input)
	if err != nil {
		t.Fatal(err)
	}
	withoutMappingInput := loadPreviewFixture(t).Input
	withoutMappingInput.MappingProfile = nil
	withoutMapping, err := BuildPreview(withoutMappingInput)
	if err != nil {
		t.Fatal(err)
	}
	if withMapping.PreviewHash == withoutMapping.PreviewHash ||
		withMapping.ApprovedRowsHash == withoutMapping.ApprovedRowsHash {
		t.Fatal("explicit mapping absence was not approval-bound")
	}
}

func TestCandidateUsesV2024PaiseAndWholePackQuantity(t *testing.T) {
	base := NormalizedCandidate{Fields: map[CandidateField]string{
		CandidateFieldProductName:       "Product",
		CandidateFieldSellingPricePaise: "2147483647",
		CandidateFieldStockQuantity:     "4",
	}}
	got, err := NormalizeCandidate(base)
	if err != nil {
		t.Fatal(err)
	}
	if got.Fields[CandidateFieldSellingPricePaise] != "2147483647" ||
		got.Fields[CandidateFieldStockQuantity] != "4.000" {
		t.Fatalf("candidate normalization = %#v", got.Fields)
	}
	for name, mutate := range map[string]func(map[CandidateField]string){
		"paise storage overflow": func(fields map[CandidateField]string) {
			fields[CandidateFieldSellingPricePaise] = "2147483648"
		},
		"paise parse overflow": func(fields map[CandidateField]string) {
			fields[CandidateFieldSellingPricePaise] = "9223372036854775808"
		},
		"fractional pack": func(fields map[CandidateField]string) {
			fields[CandidateFieldStockQuantity] = "4.500"
		},
		"quantity overflow": func(fields map[CandidateField]string) {
			fields[CandidateFieldStockQuantity] = "9223372036854775.808"
		},
		"negative quantity": func(fields map[CandidateField]string) {
			fields[CandidateFieldStockQuantity] = "-1"
		},
	} {
		t.Run(name, func(t *testing.T) {
			fields := map[CandidateField]string{
				CandidateFieldProductName:       base.Fields[CandidateFieldProductName],
				CandidateFieldSellingPricePaise: base.Fields[CandidateFieldSellingPricePaise],
				CandidateFieldStockQuantity:     base.Fields[CandidateFieldStockQuantity],
			}
			mutate(fields)
			if _, err := NormalizeCandidate(NormalizedCandidate{Fields: fields}); !errors.Is(err, ErrInvalidDomainValue) {
				t.Fatalf("NormalizeCandidate error = %v, want ErrInvalidDomainValue", err)
			}
		})
	}
}

func TestPreviewRejectsInvalidClosedFixtureValues(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*PreviewInput)
	}{
		{
			name: "unknown candidate field",
			mutate: func(input *PreviewInput) {
				input.Rows[0].Candidate.Fields["raw_customer_phone"] = "9999999999"
			},
		},
		{
			name: "unknown issue",
			mutate: func(input *PreviewInput) {
				input.Rows[0].Issues = append(input.Rows[0].Issues, "catalog_import.review_later")
			},
		},
		{
			name: "duplicate staged row",
			mutate: func(input *PreviewInput) {
				input.Rows[1].Coordinate.StagedRowID = input.Rows[0].Coordinate.StagedRowID
			},
		},
		{
			name: "malformed staged hash",
			mutate: func(input *PreviewInput) {
				input.Rows[0].Coordinate.RowSHA256 = "sha256:not-a-digest"
			},
		},
		{
			name: "accepted stock without provenance",
			mutate: func(input *PreviewInput) {
				input.Rows[previewAcceptedRowIndex(input)].Observation = nil
			},
		},
		{
			name: "accepted stock missing quantity",
			mutate: func(input *PreviewInput) {
				delete(input.Rows[previewAcceptedRowIndex(input)].Candidate.Fields, CandidateFieldStockQuantity)
			},
		},
	}
	for _, testCase := range tests {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			input := loadPreviewFixture(t).Input
			testCase.mutate(&input)
			if _, err := BuildPreview(input); !errors.Is(err, ErrInvalidDomainValue) {
				t.Fatalf("BuildPreview error = %v, want ErrInvalidDomainValue", err)
			}
		})
	}
}

func TestCatalogOnlyPreviewExplicitlyCarriesNoStockMutations(t *testing.T) {
	input := loadPreviewFixture(t).Input
	input.StockMutationMode = StockMutationModeCatalogOnly
	for index := range input.Rows {
		delete(input.Rows[index].Candidate.Fields, CandidateFieldStockQuantity)
		input.Rows[index].Observation = nil
	}
	if _, err := BuildPreview(input); err != nil {
		t.Fatalf("explicit catalog-only generation rejected: %v", err)
	}
	input.Rows[0].Candidate.Fields[CandidateFieldStockQuantity] = "1.000"
	if _, err := BuildPreview(input); !errors.Is(err, ErrInvalidDomainValue) {
		t.Fatalf("catalog-only stock mutation error = %v, want ErrInvalidDomainValue", err)
	}
}

func TestPreviewFixtureLoaderRejectsUnknownFieldsAndTrailingJSON(t *testing.T) {
	content, err := os.ReadFile("testdata/v2_025_preview_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	unknown := strings.Replace(string(content), `"version": "v1"`, `"version": "v1", "tenant_coordinate": "secret"`, 1)
	if _, err := decodePreviewFixture(strings.NewReader(unknown)); err == nil {
		t.Fatal("fixture with unknown field was accepted")
	}
	if _, err := decodePreviewFixture(strings.NewReader(string(content) + `{}`)); err == nil {
		t.Fatal("fixture with trailing JSON was accepted")
	}
}

func previewAcceptedRowIndex(input *PreviewInput) int {
	for index := range input.Rows {
		if input.Rows[index].Decision == DecisionAccept {
			return index
		}
	}
	return -1
}

func loadPreviewFixture(t *testing.T) previewFixture {
	t.Helper()
	file, err := os.Open("testdata/v2_025_preview_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	fixture, err := decodePreviewFixture(file)
	if err != nil {
		t.Fatal(err)
	}
	return fixture
}

func decodePreviewFixture(reader io.Reader) (previewFixture, error) {
	var fixture previewFixture
	decoder := json.NewDecoder(reader)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&fixture); err != nil {
		return previewFixture{}, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return previewFixture{}, errors.New("preview fixture contains trailing JSON")
	}
	return fixture, nil
}

func decodeRowCoordinate(t *testing.T, encoded string) RowCoordinate {
	t.Helper()
	var coordinate RowCoordinate
	decoder := json.NewDecoder(strings.NewReader(encoded))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&coordinate); err != nil {
		t.Fatal(err)
	}
	return coordinate
}

func rowCoordinateSheetName(t *testing.T, coordinate RowCoordinate) string {
	t.Helper()
	value := reflect.ValueOf(coordinate).FieldByName("SourceSheetName")
	if !value.IsValid() || value.Kind() != reflect.String {
		t.Fatal("RowCoordinate does not expose V2-033 SourceSheetName")
	}
	return value.String()
}

func setRowCoordinateSheetName(t *testing.T, coordinate *RowCoordinate, sheetName string) {
	t.Helper()
	value := reflect.ValueOf(coordinate).Elem().FieldByName("SourceSheetName")
	if !value.IsValid() || !value.CanSet() || value.Kind() != reflect.String {
		t.Fatal("RowCoordinate does not expose mutable construction field SourceSheetName")
	}
	value.SetString(sheetName)
}
