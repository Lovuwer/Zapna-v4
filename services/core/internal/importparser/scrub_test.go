package importparser

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseRunScrubRemovesSensitiveContentWithoutHashingRemovedBytes(t *testing.T) {
	lineage := ParseRunDownstreamLineage{
		ParseRunID: parseTestRunID, UploadSHA256: "sha256:" + parseTestSHA256,
		ParserVersion: "v2-033-test.1", SourceFormat: SourceFormatCSV, RowCountStaged: 1, RowRefCount: 1,
	}
	input := ParseRunSampleInput{
		StagedRowID: "66666666-6666-4666-8666-666666666661", SourceSheetName: "csv", SourceRowNumber: 2,
		SourceColumns: []string{"Item", "customer@example.test", "=HYPERLINK(secret)"},
		NormalizedValues: map[string]*string{
			"display_name":      readStringPtr("Call +919876543210 at 12 MG Road"),
			"brand":             readStringPtr("https://storage.test/object?X-Amz-Signature=secret"),
			"image_reference":   readStringPtr("s3://private/object-key"),
			"mrp_paise":         readStringPtr("12500"),
			"unknown_authority": readStringPtr("publish-now"),
		},
		ParserErrors: []SafeParserError{{Code: "import_parser.invalid_metadata", FieldPath: "raw.secret"}},
		RowHash:      "sha256:" + strings.Repeat("a", 64), RowState: RowStateStaged,
	}
	first, err := buildScrubbedSample(lineage, []ParseRunSampleInput{input})
	if err != nil {
		t.Fatal(err)
	}
	input.NormalizedValues["display_name"] = readStringPtr("Call +919999999999 at 98 Secret Lane")
	second, err := buildScrubbedSample(lineage, []ParseRunSampleInput{input})
	if err != nil {
		t.Fatal(err)
	}
	firstJSON, _ := json.Marshal(first)
	for _, forbidden := range []string{"9876543210", "customer@example", "HYPERLINK", "MG Road", "storage.test", "X-Amz", "s3://", "object-key", "publish-now", "raw.secret", "image_reference"} {
		if strings.Contains(string(firstJSON), forbidden) {
			t.Fatalf("sample leaked %q: %s", forbidden, firstJSON)
		}
	}
	if !strings.Contains(string(firstJSON), `"name":"mrp_paise","value":"12500"`) || first.SampleHash == "" || first.InputSnapshotHash == "" {
		t.Fatalf("sample omitted safe paise candidate or hashes: %s", firstJSON)
	}
	if first.Rows[0].Candidates[0].RemovedHash == "" || first.Rows[0].Candidates[0].RemovedHash != second.Rows[0].Candidates[0].RemovedHash {
		t.Fatalf("removed hash must be stable and independent of removed bytes: %#v / %#v", first.Rows[0].Candidates, second.Rows[0].Candidates)
	}
}

func TestParseRunScrubIsDeterministicAndRejectsOversizedOrFormulaCandidates(t *testing.T) {
	lineage := ParseRunDownstreamLineage{ParseRunID: parseTestRunID, UploadSHA256: "sha256:" + parseTestSHA256, ParserVersion: "v2-033-test.1", SourceFormat: SourceFormatCSV, RowCountStaged: 1, RowRefCount: 1}
	input := ParseRunSampleInput{
		StagedRowID: "66666666-6666-4666-8666-666666666661", SourceSheetName: "csv", SourceRowNumber: 2,
		SourceColumns: []string{"Item"}, NormalizedValues: map[string]*string{
			"display_name":   readStringPtr("=WEBSERVICE(\"https://secret\")"),
			"brand":          readStringPtr(strings.Repeat("x", 257)),
			"stock_quantity": readStringPtr("NaN"),
		},
		RowHash: "sha256:" + strings.Repeat("a", 64), RowState: RowStateStaged,
	}
	first, err := buildScrubbedSample(lineage, []ParseRunSampleInput{input})
	if err != nil {
		t.Fatal(err)
	}
	second, err := buildScrubbedSample(lineage, []ParseRunSampleInput{input})
	if err != nil {
		t.Fatal(err)
	}
	left, _ := json.Marshal(first)
	right, _ := json.Marshal(second)
	if string(left) != string(right) || strings.Contains(string(left), "WEBSERVICE") || strings.Contains(string(left), strings.Repeat("x", 257)) || strings.Contains(string(left), "NaN") {
		t.Fatalf("sample is not deterministic and scrubbed:\n%s\n%s", left, right)
	}
}
