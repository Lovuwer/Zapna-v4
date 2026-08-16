package importparser

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/text/unicode/norm"
)

func TestHeaderDictionaryResolvesVersionedUnicodeAliasesWithoutMappingAuthority(t *testing.T) {
	dictionary := DefaultHeaderDictionary()
	if dictionary.Version() != HeaderDictionaryVersionV1 {
		t.Fatalf("dictionary version = %q", dictionary.Version())
	}
	tests := []struct {
		header string
		want   []CandidateKey
	}{
		{header: "\ufeff ItemDesc ", want: []CandidateKey{CandidateDisplayName}},
		{header: " \ufeffItemDesc ", want: []CandidateKey{CandidateDisplayName}},
		{header: "RATE", want: []CandidateKey{CandidateSellingPricePaise}},
		{header: "Standard Selling Rate", want: []CandidateKey{CandidateSellingPricePaise}},
		{header: "Bal", want: []CandidateKey{CandidateStockQuantity}},
		{header: "Opening Stock", want: []CandidateKey{CandidateStockQuantity}},
		{header: "SKU", want: []CandidateKey{CandidateItemCode}},
		{header: "PLU", want: []CandidateKey{CandidateBarcode}},
		{header: "selling-price", want: []CandidateKey{CandidateSellingPricePaise}},
		{header: "HSN/SAC", want: []CandidateKey{CandidateTaxHints}},
		{header: "Name", want: []CandidateKey{CandidateItemCode, CandidateDisplayName}},
		{header: "अज्ञात स्तंभ", want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.header, func(t *testing.T) {
			got := dictionary.Resolve(tt.header)
			if !reflect.DeepEqual(got.Candidates, tt.want) {
				t.Fatalf("Resolve(%q).Candidates = %#v, want %#v", tt.header, got.Candidates, tt.want)
			}
			if got.SourceHeader != tt.header {
				t.Fatalf("Resolve(%q).SourceHeader = %q; original not preserved", tt.header, got.SourceHeader)
			}
		})
	}

	decomposed := "Cafe\u0301 Name"
	composed := "Café Name"
	if NormalizeHeaderIdentity(decomposed) != NormalizeHeaderIdentity(composed) || !norm.NFC.IsNormalString(NormalizeHeaderIdentity(decomposed)) {
		t.Fatal("header identity is not NFC-stable")
	}
	if NormalizeHeaderIdentity(" Selling___Price ") != NormalizeHeaderIdentity("selling price") {
		t.Fatal("header identity did not fold punctuation/whitespace/case")
	}
}

func TestHeaderAnalysisRejectsNormalizedDuplicatesAndPreservesUnknownEvidence(t *testing.T) {
	dictionary := DefaultHeaderDictionary()
	headers := []string{"Item Code", "Unknown व्यापारी स्तंभ", " selling-price "}
	analysis, err := dictionary.Analyze(headers)
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if !reflect.DeepEqual(analysis.OriginalHeaders, headers) {
		t.Fatalf("original headers = %#v, want %#v", analysis.OriginalHeaders, headers)
	}
	if !reflect.DeepEqual(analysis.UnknownHeaderIndexes, []int{1}) {
		t.Fatalf("unknown header indexes = %#v, want [1]", analysis.UnknownHeaderIndexes)
	}

	rawMarker := "Contact: +919876543210"
	_, err = dictionary.Analyze([]string{"Rate", " rate! ", rawMarker})
	if err == nil {
		t.Fatal("Analyze() accepted normalized duplicate headers")
	}
	if !IsProblem(err, ProblemDuplicateHeaders) || strings.Contains(err.Error(), "Rate") || strings.Contains(err.Error(), rawMarker) {
		t.Fatalf("duplicate error was not code/path safe: %q", err)
	}
}

func TestNormalizeTextPreservesNonEnglishAndUsesConsistentAbsentSentinel(t *testing.T) {
	value, present := NormalizeText("  Cafe\u0301   चाय  ")
	if !present || value != "Café चाय" || !norm.NFC.IsNormalString(value) {
		t.Fatalf("NormalizeText() = %q, %t", value, present)
	}
	for _, raw := range []string{"", " ", "-", "--", "N/A", "na", "NULL"} {
		if value, present := NormalizeText(raw); present || value != "" {
			t.Errorf("NormalizeText(%q) = %q, %t; want absent", raw, value, present)
		}
	}
}

func TestNormalizeMoneyUsesExactBase10NonnegativePaise(t *testing.T) {
	tests := []struct {
		raw  string
		want *string
	}{
		{raw: "0", want: ptr("0")},
		{raw: "1", want: ptr("100")},
		{raw: "1.2", want: ptr("120")},
		{raw: "001.20", want: ptr("120")},
		{raw: "0.01", want: ptr("1")},
		{raw: "999999999999999999999999999999.99", want: ptr("99999999999999999999999999999999")},
		{raw: "N/A", want: nil},
	}
	for _, tt := range tests {
		got, err := NormalizeMoneyPaise(tt.raw)
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("NormalizeMoneyPaise(%q) = %#v, %v; want %#v", tt.raw, got, err, tt.want)
		}
	}
	for _, raw := range []string{"-1", "-0.01", "1.001", "0.009", "₹1.00", "1,000.00", "raw_money_marker"} {
		if _, err := NormalizeMoneyPaise(raw); err == nil || strings.Contains(err.Error(), raw) {
			t.Errorf("NormalizeMoneyPaise(%q) error = %v; want safe rejection", raw, err)
		}
	}
}

func TestNormalizeQuantityUsesFixedScaleWithoutMissingToZero(t *testing.T) {
	tests := []struct {
		raw  string
		want *string
	}{
		{raw: "0", want: ptr("0.000")},
		{raw: "4", want: ptr("4.000")},
		{raw: "4.1", want: ptr("4.100")},
		{raw: "004.125", want: ptr("4.125")},
		{raw: "-2.5", want: ptr("-2.500")},
		{raw: "999999999999999999999999.999", want: ptr("999999999999999999999999.999")},
		{raw: "", want: nil},
		{raw: "N/A", want: nil},
	}
	for _, tt := range tests {
		got, err := NormalizeQuantity(tt.raw)
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("NormalizeQuantity(%q) = %#v, %v; want %#v", tt.raw, got, err, tt.want)
		}
	}
	for _, raw := range []string{"1.0001", "+1", "raw_quantity_marker", "1e3"} {
		if _, err := NormalizeQuantity(raw); err == nil || strings.Contains(err.Error(), raw) {
			t.Errorf("NormalizeQuantity(%q) error = %v; want safe rejection", raw, err)
		}
	}
}

func TestNormalizeCandidateJSONIsAdvisoryAndPrivacyBounded(t *testing.T) {
	candidate, err := NormalizeCandidate(CandidateSellingPricePaise, "Rate", "12.50")
	if err != nil {
		t.Fatalf("NormalizeCandidate() error = %v", err)
	}
	if candidate.Candidate != CandidateSellingPricePaise || candidate.SourceHeader != "Rate" || candidate.NormalizedValue == nil || *candidate.NormalizedValue != "1250" || candidate.ReasonCode != ReasonMoneyPaiseV1 {
		t.Fatalf("NormalizeCandidate() = %#v", candidate)
	}
	payload, err := json.Marshal(candidate)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	for _, forbidden := range []string{"confidence", "approval", "category_decision", "duplicate_rejection", "publish_eligibility"} {
		if strings.Contains(string(payload), forbidden) {
			t.Fatalf("advisory JSON contains forbidden authority field %q: %s", forbidden, payload)
		}
	}

	absent, err := NormalizeCandidate(CandidateStockQuantity, "Bal", "N/A")
	if err != nil || absent.NormalizedValue != nil || absent.ReasonCode != ReasonAbsentV1 {
		t.Fatalf("NormalizeCandidate(absent) = %#v, %v", absent, err)
	}
	rawMarker := "+919876543210"
	if _, err := NormalizeCandidate(CandidateSellingPricePaise, "Rate", rawMarker); err == nil || strings.Contains(err.Error(), rawMarker) {
		t.Fatalf("normalization error leaked raw marker: %v", err)
	}
	if _, err := NormalizeCandidate(CandidateKey(rawMarker), "Unknown", "value"); err == nil || strings.Contains(err.Error(), rawMarker) {
		t.Fatalf("unsupported candidate error leaked raw marker: %v", err)
	}
}

func TestHashSourceEvidenceIsOrderedStableAndParserVersionIndependent(t *testing.T) {
	evidence := RowEvidence{
		SourceSheet:     "csv",
		SourceRow:       2,
		OriginalHeaders: []string{"ItemDesc", "Rate", "Bal"},
		RawValues:       []string{"Café चाय", "12.50", "4"},
	}
	first, err := RowHash(evidence)
	if err != nil {
		t.Fatalf("RowHash() error = %v", err)
	}
	second, err := RowHash(evidence)
	if err != nil || first != second || !strings.HasPrefix(string(first), "sha256:") {
		t.Fatalf("RowHash() unstable: %q / %q / %v", first, second, err)
	}

	identity1, _ := NewParserIdentity("parser-v1", HeaderDictionaryVersionV1)
	identity2, _ := NewParserIdentity("parser-v2", HeaderDictionaryVersionV1)
	if got, _ := RowHash(evidence); got != first {
		t.Fatalf("parser identity changed source hash: %q != %q", got, first)
	}
	candidates := []AdvisoryCandidate{{Candidate: CandidateSellingPricePaise, SourceHeader: "Rate", NormalizedValue: ptr("1250"), ReasonCode: ReasonMoneyPaiseV1}}
	digest1, err := CandidateDigest(identity1, candidates)
	if err != nil {
		t.Fatalf("CandidateDigest(v1) error = %v", err)
	}
	digest2, err := CandidateDigest(identity2, candidates)
	if err != nil {
		t.Fatalf("CandidateDigest(v2) error = %v", err)
	}
	if digest1 == digest2 || string(digest1) == string(first) || string(digest2) == string(first) {
		t.Fatalf("candidate/source digests were not separated: row=%q candidate1=%q candidate2=%q", first, digest1, digest2)
	}

	reordered := evidence
	reordered.OriginalHeaders = []string{"Rate", "ItemDesc", "Bal"}
	reordered.RawValues = []string{"12.50", "Café चाय", "4"}
	if got, _ := RowHash(reordered); got == first {
		t.Fatal("RowHash() ignored ordered source evidence")
	}
	if _, err := RowHash(RowEvidence{SourceSheet: "csv", SourceRow: 0}); err == nil {
		t.Fatal("RowHash() accepted zero-based source row")
	}
	if _, err := RowHash(RowEvidence{SourceSheet: "csv", SourceRow: 1, OriginalHeaders: []string{"a"}, RawValues: nil}); err == nil {
		t.Fatal("RowHash() accepted misaligned headers/raw values")
	}
}

func ptr(value string) *string { return &value }
