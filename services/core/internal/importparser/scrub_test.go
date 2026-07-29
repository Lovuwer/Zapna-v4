package importparser

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestParseRunScrubRemovesSensitiveContentWithoutHashingRemovedBytes(t *testing.T) {
	lineage := ParseRunDownstreamLineage{
		ParseRunID: parseTestRunID, UploadSHA256: "sha256:" + parseTestSHA256,
		ParserVersion: "v2-033-test.1", SourceFormat: SourceFormatCSV, ImportKind: ImportKindStockSheet, RowCountStaged: 1, RowRefCount: 1,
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
	lineage := ParseRunDownstreamLineage{ParseRunID: parseTestRunID, UploadSHA256: "sha256:" + parseTestSHA256, ParserVersion: "v2-033-test.1", SourceFormat: SourceFormatCSV, ImportKind: ImportKindStockSheet, RowCountStaged: 1, RowRefCount: 1}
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

func TestParseRunDownstreamImportKindSeparatesHashesWithoutChangingRowEvidence(t *testing.T) {
	lineage := ParseRunDownstreamLineage{
		ParseRunID: parseTestRunID, UploadSHA256: "sha256:" + parseTestSHA256, ParserVersion: "v2-033-test.1",
		SourceFormat: SourceFormatCSV, ImportKind: ImportKindStockSheet, RowCountTotal: 1, RowCountStaged: 1, RowRefCount: 1,
	}
	rowHash := "sha256:" + strings.Repeat("a", 64)
	sampleInput := []ParseRunSampleInput{{
		StagedRowID: "66666666-6666-4666-8666-666666666661", SourceSheetName: "csv", SourceRowNumber: 2,
		SourceColumns: []string{"Item"}, RowHash: rowHash, RowState: RowStateStaged,
	}}
	handoffInput := []ParseRunHandoffInput{{
		StagedRowID: "66666666-6666-4666-8666-666666666661", RowHash: rowHash, RowState: RowStateStaged,
	}}
	stockSample, err := buildScrubbedSample(lineage, sampleInput)
	if err != nil {
		t.Fatal(err)
	}
	stockHandoff, err := buildStagedHandoff(lineage, handoffInput)
	if err != nil {
		t.Fatal(err)
	}
	lineage.ImportKind = ImportKindFreshProduceSheet
	freshSample, err := buildScrubbedSample(lineage, sampleInput)
	if err != nil {
		t.Fatal(err)
	}
	freshHandoff, err := buildStagedHandoff(lineage, handoffInput)
	if err != nil {
		t.Fatal(err)
	}
	if stockSample.ImportKind != ImportKindStockSheet || freshSample.ImportKind != ImportKindFreshProduceSheet ||
		stockHandoff.ImportKind != ImportKindStockSheet || freshHandoff.ImportKind != ImportKindFreshProduceSheet {
		t.Fatalf("downstream kinds = %q/%q/%q/%q", stockSample.ImportKind, freshSample.ImportKind, stockHandoff.ImportKind, freshHandoff.ImportKind)
	}
	if stockSample.SampleHash == freshSample.SampleHash || stockSample.InputSnapshotHash == freshSample.InputSnapshotHash ||
		stockHandoff.HandoffHash == freshHandoff.HandoffHash {
		t.Fatal("cross-kind downstream hashes alias")
	}
	if stockSample.Rows[0].RowHash != freshSample.Rows[0].RowHash || stockHandoff.Rows[0].StagedRowRef != freshHandoff.Rows[0].StagedRowRef {
		t.Fatal("kind changed immutable row evidence")
	}
}

func TestParseRunScrubFailClosedBoundaryProtectsSampleAndHandoff(t *testing.T) {
	lineage := ParseRunDownstreamLineage{
		ParseRunID: parseTestRunID, UploadSHA256: "sha256:" + parseTestSHA256,
		ParserVersion: "v2-033-test.1", SourceFormat: SourceFormatCSV, ImportKind: ImportKindStockSheet,
		RowCountTotal: 1, RowCountStaged: 1, RowRefCount: 1,
	}
	rowHash := "sha256:" + strings.Repeat("b", 64)
	values := map[string]*string{
		string(CandidateItemCode):          readStringPtr("pay_1234567890abcdef"),
		string(CandidateBarcode):           readStringPtr("8901234567890"),
		string(CandidateDisplayName):       readStringPtr("+91 (98765) 43210"),
		string(CandidateBrand):             readStringPtr("2345-6789-1234"),
		string(CandidateCategory):          readStringPtr("merchant.name@upi"),
		string(CandidatePackSize):          readStringPtr("buyer@example.test"),
		string(CandidateUnit):              readStringPtr("221B Baker Street, Bengaluru 560001"),
		string(CandidateMRPPaise):          readStringPtr("4111 1111 1111 1111"),
		string(CandidateSellingPricePaise): readStringPtr("eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.signature"),
		string(CandidateStockQuantity):     readStringPtr("cmd|'/C calc'!A0"),
		string(CandidateTaxHints):          readStringPtr("bucket.example.test/private/stock.csv"),
		string(CandidateActiveMarker):      readStringPtr("AKIAIOSFODNN7EXAMPLE"),
		string(CandidateImageReference):    readStringPtr("private-bucket/images/item.png"),
	}
	headers := []string{
		"EAN", "+91 (98765) 43210", "2345-6789-1234", "merchant.name@upi", "buyer@example.test",
		"4111 1111 1111 1111", "AKIAIOSFODNN7EXAMPLE", "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.signature",
		"bucket.example.test/private/stock.csv", "'=HYPERLINK(\"//evil.test\")", "cmd|'/C calc'!A0",
		"221B Baker Street, Bengaluru 560001", strings.Repeat("x", 257),
	}
	sample, err := buildScrubbedSample(lineage, []ParseRunSampleInput{{
		StagedRowID: "66666666-6666-4666-8666-666666666661", SourceSheetName: "csv", SourceRowNumber: 2,
		SourceColumns: headers, NormalizedValues: values, RowHash: rowHash, RowState: RowStateStaged,
	}})
	if err != nil {
		t.Fatal(err)
	}
	handoff, err := buildStagedHandoff(lineage, []ParseRunHandoffInput{{
		StagedRowID: "66666666-6666-4666-8666-666666666661", NormalizedValues: values,
		RowHash: rowHash, RowState: RowStateStaged,
	}})
	if err != nil {
		t.Fatal(err)
	}
	sampleJSON, _ := json.Marshal(sample)
	handoffJSON, _ := json.Marshal(handoff)
	for _, forbidden := range []string{
		"98765", "2345-6789", "merchant.name@upi", "buyer@example", "Baker Street", "4111 1111",
		"pay_123", "eyJhbGci", "AKIA", "bucket.example", "HYPERLINK", "cmd|", strings.Repeat("x", 257), "image_reference",
	} {
		if strings.Contains(string(sampleJSON), forbidden) || strings.Contains(string(handoffJSON), forbidden) {
			t.Fatalf("downstream response leaked %q:\n%s\n%s", forbidden, sampleJSON, handoffJSON)
		}
	}
	if got := downstreamValue(sample.Rows[0].Candidates, string(CandidateBarcode)); got == nil || got.Value != "8901234567890" {
		t.Fatalf("valid EAN barcode was removed: %#v", sample.Rows[0].Candidates)
	}
	if len(sample.Rows[0].Candidates) != len(handoff.Rows[0].Candidates) {
		t.Fatalf("sample and handoff used different candidate boundaries: %#v / %#v", sample.Rows[0].Candidates, handoff.Rows[0].Candidates)
	}
	for index := range sample.Rows[0].Candidates {
		left, right := sample.Rows[0].Candidates[index], handoff.Rows[0].Candidates[index]
		if left != right || (left.Name != string(CandidateBarcode) && (left.RemovedCode == "" || left.RemovedHash == "")) {
			t.Fatalf("candidate boundary mismatch or fail-open value: %#v / %#v", left, right)
		}
	}
	changed := cloneCandidateValues(values)
	changed[string(CandidateDisplayName)] = readStringPtr("+91 (99999) 99999")
	second, err := buildScrubbedSample(lineage, []ParseRunSampleInput{{
		StagedRowID: "66666666-6666-4666-8666-666666666661", SourceSheetName: "csv", SourceRowNumber: 2,
		SourceColumns: headers, NormalizedValues: changed, RowHash: rowHash, RowState: RowStateStaged,
	}})
	if err != nil {
		t.Fatal(err)
	}
	firstRemoved := downstreamValue(sample.Rows[0].Candidates, string(CandidateDisplayName))
	secondRemoved := downstreamValue(second.Rows[0].Candidates, string(CandidateDisplayName))
	if firstRemoved == nil || secondRemoved == nil || firstRemoved.RemovedHash != secondRemoved.RemovedHash {
		t.Fatalf("removed hash depended on removed bytes: %#v / %#v", firstRemoved, secondRemoved)
	}
}

func TestParseRunScrubRejectsStructuralReferencesAddressesAndOpaqueTokens(t *testing.T) {
	lineage := ParseRunDownstreamLineage{
		ParseRunID: parseTestRunID, UploadSHA256: "sha256:" + parseTestSHA256,
		ParserVersion: "v2-033-test.1", SourceFormat: SourceFormatCSV, ImportKind: ImportKindStockSheet,
		RowCountTotal: 1, RowCountStaged: 1, RowRefCount: 1,
	}
	for _, unsafe := range []string{
		"Flat 4B, 12 MG Rd, Pune 411001",
		"ftp://evil.xyz/secret",
		"evil.xyz",
		"evil.xyz/secret",
		"cdn.example.xyz/secret",
		"10.0.0.1",
		"//server/share",
		"//10.0.0.1/x",
		"q7N2vK8mR4xT9pL3cF6hJ1sW5yB0dG2u",
		"dQw4w9WgXcQ:APA91bG7h.K2mN8pQ4rS6tV0xY3zA5cD9eF1gH",
		"212345678909",
	} {
		t.Run(unsafe, func(t *testing.T) {
			values := map[string]*string{string(CandidateDisplayName): readStringPtr(unsafe)}
			rowHash := "sha256:" + strings.Repeat("c", 64)
			sample, err := buildScrubbedSample(lineage, []ParseRunSampleInput{{
				StagedRowID: "66666666-6666-4666-8666-666666666661", SourceSheetName: "csv", SourceRowNumber: 2,
				SourceColumns: []string{unsafe}, NormalizedValues: values, RowHash: rowHash, RowState: RowStateStaged,
			}})
			if err != nil {
				t.Fatal(err)
			}
			handoff, err := buildStagedHandoff(lineage, []ParseRunHandoffInput{{
				StagedRowID: "66666666-6666-4666-8666-666666666661", NormalizedValues: values,
				RowHash: rowHash, RowState: RowStateStaged,
			}})
			if err != nil {
				t.Fatal(err)
			}
			sampleJSON, _ := json.Marshal(sample)
			handoffJSON, _ := json.Marshal(handoff)
			if strings.Contains(string(sampleJSON), unsafe) || strings.Contains(string(handoffJSON), unsafe) {
				t.Fatalf("structural privacy fixture leaked:\n%s\n%s", sampleJSON, handoffJSON)
			}
			candidate := downstreamValue(sample.Rows[0].Candidates, string(CandidateDisplayName))
			if candidate == nil || candidate.RemovedCode == "" || candidate.RemovedHash == "" || sample.Rows[0].Headers[0].RemovedCode == "" {
				t.Fatalf("fixture did not fail closed at both header and candidate boundaries: %#v / %#v", sample.Rows[0].Headers, sample.Rows[0].Candidates)
			}
		})
	}
}

func TestParseRunScrubBarcodeAllowlistPreservesRetailIdentifiers(t *testing.T) {
	lineage := ParseRunDownstreamLineage{
		ParseRunID: parseTestRunID, UploadSHA256: "sha256:" + parseTestSHA256,
		ParserVersion: "v2-033-test.1", SourceFormat: SourceFormatCSV, ImportKind: ImportKindStockSheet,
		RowCountTotal: 1, RowCountStaged: 1, RowRefCount: 1,
	}
	for _, test := range []struct {
		name  string
		value string
		safe  bool
	}{
		{name: "UPC-A", value: "036000291452", safe: true},
		{name: "variable-weight UPC-A", value: "212345678909", safe: true},
		{name: "four-digit PLU", value: "4011", safe: true},
		{name: "five-digit PLU", value: "94011", safe: true},
		{name: "EAN-13", value: "8901234567890", safe: true},
		{name: "invalid EAN checksum", value: "8901234567891"},
		{name: "Aadhaar-shaped digits", value: "234567891234"},
		{name: "phone-shaped digits", value: "9876543210"},
		{name: "card-shaped digits", value: "4111111111111111"},
	} {
		t.Run(test.name, func(t *testing.T) {
			values := map[string]*string{string(CandidateBarcode): readStringPtr(test.value)}
			rowHash := "sha256:" + strings.Repeat("d", 64)
			sample, err := buildScrubbedSample(lineage, []ParseRunSampleInput{{
				StagedRowID: "66666666-6666-4666-8666-666666666661", SourceSheetName: "csv", SourceRowNumber: 2,
				SourceColumns: []string{"Barcode"}, NormalizedValues: values, RowHash: rowHash, RowState: RowStateStaged,
			}})
			if err != nil {
				t.Fatal(err)
			}
			handoff, err := buildStagedHandoff(lineage, []ParseRunHandoffInput{{
				StagedRowID: "66666666-6666-4666-8666-666666666661", NormalizedValues: values,
				RowHash: rowHash, RowState: RowStateStaged,
			}})
			if err != nil {
				t.Fatal(err)
			}
			left := downstreamValue(sample.Rows[0].Candidates, string(CandidateBarcode))
			right := downstreamValue(handoff.Rows[0].Candidates, string(CandidateBarcode))
			if left == nil || right == nil || *left != *right {
				t.Fatalf("sample/handoff barcode boundary mismatch: %#v / %#v", left, right)
			}
			if test.safe && left.Value != test.value {
				t.Fatalf("safe retail identifier was removed: %#v", left)
			}
			if !test.safe && (left.Value != "" || left.RemovedCode == "" || left.RemovedHash == "") {
				t.Fatalf("unsafe numeric identifier did not fail closed: %#v", left)
			}
		})
	}
}

func downstreamValue(values []SafeDownstreamValue, name string) *SafeDownstreamValue {
	for index := range values {
		if values[index].Name == name {
			return &values[index]
		}
	}
	return nil
}

func cloneCandidateValues(values map[string]*string) map[string]*string {
	cloned := make(map[string]*string, len(values))
	for key, value := range values {
		cloned[key] = value
	}
	return cloned
}
