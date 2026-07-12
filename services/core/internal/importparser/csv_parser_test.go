package importparser

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

func TestCSVFixturesParseCleanAndCommonHeaders(t *testing.T) {
	clean := parseCSVFixture(t, "clean.csv")
	if clean.RowCountTotal != 2 || clean.RowCountStaged != 2 || clean.RowCountError != 0 || len(clean.Rows) != 2 {
		t.Fatalf("clean counts = total:%d staged:%d error:%d rows:%d", clean.RowCountTotal, clean.RowCountStaged, clean.RowCountError, len(clean.Rows))
	}
	if clean.Rows[0].SourceRow != 2 || clean.Rows[1].SourceRow != 3 {
		t.Fatalf("clean source rows = %d, %d", clean.Rows[0].SourceRow, clean.Rows[1].SourceRow)
	}
	if got := clean.Rows[0].RawValues[1]; got != "Masala, Tea" {
		t.Fatalf("quoted comma value = %q", got)
	}
	if got := clean.Rows[1].RawValues[1]; got != "Line one\nLine two" {
		t.Fatalf("quoted newline value = %q", got)
	}

	common := parseCSVFixture(t, "common_headers.csv")
	if len(common.Rows) != 1 {
		t.Fatalf("common header rows = %d", len(common.Rows))
	}
	want := map[CandidateKey]string{
		CandidateDisplayName:       "चना दाल",
		CandidateSellingPricePaise: "7550",
		CandidateStockQuantity:     "12.250",
	}
	for _, candidate := range common.Rows[0].AdvisoryCandidates {
		if candidate.NormalizedValue != nil {
			if expected, ok := want[candidate.Candidate]; ok && *candidate.NormalizedValue == expected {
				delete(want, candidate.Candidate)
			}
		}
	}
	if len(want) != 0 {
		t.Fatalf("common header candidates missing = %#v", want)
	}
}

func TestCSVQuotedRecordsCRLFAndBlankRows(t *testing.T) {
	content := "\r\nItemDesc,Rate,Bal\r\n\"Tea, premium\",10.50,2\r\n,,\r\n\"line one\r\nline two\",20,3\r\n"
	result, err := parseCSVString(content)
	if err != nil {
		t.Fatalf("ParseCSV(CRLF) error = %v", err)
	}
	if result.RowCountTotal != 3 || result.RowCountStaged != 2 || result.RowCountIgnoredBlank != 1 || len(result.Rows) != 2 {
		t.Fatalf("CRLF counts = %#v", result)
	}
	if result.Rows[0].SourceRow != 2 || result.Rows[1].SourceRow != 4 {
		t.Fatalf("CRLF logical source rows = %d, %d", result.Rows[0].SourceRow, result.Rows[1].SourceRow)
	}
	if result.Rows[1].RawValues[0] != "line one\nline two" {
		t.Fatalf("CRLF quoted newline = %q", result.Rows[1].RawValues[0])
	}
}

func TestCSVDuplicateHeadersFailBeforeRowsAndDuplicateRowsStage(t *testing.T) {
	duplicateHeaders := readCSVFixture(t, "duplicate_headers.csv")
	result, err := parseCSVBytes(duplicateHeaders, int64(len(duplicateHeaders)))
	if !IsProblem(err, ProblemDuplicateHeaders) || len(result.Rows) != 0 {
		t.Fatalf("duplicate headers result/error = %#v / %v", result, err)
	}

	duplicates := parseCSVFixture(t, "duplicate_rows.csv")
	if duplicates.RowCountStaged != 2 || len(duplicates.Rows) != 2 {
		t.Fatalf("duplicate rows were not staged independently: %#v", duplicates)
	}
	if reflect.DeepEqual(duplicates.Rows[0].RawValues, duplicates.Rows[1].RawValues) == false {
		t.Fatal("duplicate fixture rows are not equal")
	}
	if duplicates.Rows[0].RowHash == duplicates.Rows[1].RowHash {
		t.Fatal("source-row identity did not distinguish duplicate row evidence")
	}
}

func TestCSVNoDataBlankHeaderAndMalformedQuotesFailSafely(t *testing.T) {
	for name, content := range map[string][]byte{
		"header only":          readCSVFixture(t, "no_data.csv"),
		"blank header":         []byte(",,\nvalue,1,2\n"),
		"unicode blank header": []byte("\u00a0,\u2003\nvalue,1\n"),
		"missing":              nil,
	} {
		t.Run(name, func(t *testing.T) {
			result, err := parseCSVBytes(content, int64(len(content)))
			if !IsProblem(err, ProblemNoDataRows) || len(result.Rows) != 0 {
				t.Fatalf("result/error = %#v / %v", result, err)
			}
		})
	}

	const rawMarker = "+919876543210 42 Market Road"
	result, err := parseCSVBytes([]byte("ItemDesc,Rate\n\""+rawMarker+",10\n"), int64(len("ItemDesc,Rate\n\""+rawMarker+",10\n")))
	if code, ok := CSVErrorCodeOf(err); !ok || code != CSVErrorMalformed || len(result.Rows) != 0 {
		t.Fatalf("malformed result/code/error = %#v / %q / %v", result, code, err)
	}
	if strings.Contains(err.Error(), rawMarker) {
		t.Fatalf("malformed CSV error leaked raw marker: %v", err)
	}
}

func TestCSVEncodingBOMAndStrictWindows1252(t *testing.T) {
	utf8BOM := append([]byte{0xef, 0xbb, 0xbf}, []byte("ItemDesc,Rate\nCafé,1.00\n")...)
	assertCSVName(t, utf8BOM, "Café")

	for _, endian := range []unicode.Endianness{unicode.LittleEndian, unicode.BigEndian} {
		encoder := unicode.UTF16(endian, unicode.UseBOM).NewEncoder()
		encoded, _, err := transform.Bytes(encoder, []byte("ItemDesc,Rate\nचाय,1.00\n"))
		if err != nil {
			t.Fatalf("encode UTF-16: %v", err)
		}
		assertCSVName(t, encoded, "चाय")
	}

	windows1252 := append([]byte("ItemDesc,Rate\nCaf"), 0xe9)
	windows1252 = append(windows1252, []byte(",1.00\n")...)
	assertCSVName(t, windows1252, "Café")

	for name, content := range map[string][]byte{
		"undefined cp1252": append([]byte("ItemDesc,Rate\nBad"), []byte{0x81, ',', '1', '\n'}...),
		"lossy fixture":    readCSVFixture(t, "bad_encoding.bin"),
	} {
		t.Run(name, func(t *testing.T) {
			result, err := parseCSVBytes(content, int64(len(content)))
			if code, ok := CSVErrorCodeOf(err); !ok || code != CSVErrorEncodingUnsupported || len(result.Rows) != 0 {
				t.Fatalf("encoding result/code/error = %#v / %q / %v", result, code, err)
			}
		})
	}
}

func TestCSVLimitExactBytesAndRows(t *testing.T) {
	content := []byte("ItemDesc,Rate\nTea,1.00\n")
	limits := DefaultParserLimits()
	if _, err := parseCSVBytes(content, limits.MaxFileBytes); err != nil {
		t.Fatalf("exact 50 MiB declared boundary rejected: %v", err)
	}
	if result, err := parseCSVBytes(content, limits.MaxFileBytes+1); !IsProblem(err, ProblemFileTooLarge) || len(result.Rows) != 0 {
		t.Fatalf("oversize result/error = %#v / %v", result, err)
	}

	var generated strings.Builder
	generated.WriteString("ItemDesc,Rate,Bal\n")
	for row := 1; row <= limits.MaxRows+1; row++ {
		fmt.Fprintf(&generated, "Item %d,1.00,1\n", row)
	}
	result, err := parseCSVString(generated.String())
	if !IsProblem(err, ProblemTooManyRows) || len(result.Rows) != 0 {
		t.Fatalf("50,001-row result/error = rows:%d / %v", len(result.Rows), err)
	}
}

func TestCSVDeterminismAndStreamingSource(t *testing.T) {
	content := readCSVFixture(t, "clean.csv")
	first, err := parseCSVBytes(content, int64(len(content)))
	if err != nil {
		t.Fatalf("first ParseCSV error = %v", err)
	}
	second, err := parseCSVBytes(content, int64(len(content)))
	if err != nil {
		t.Fatalf("second ParseCSV error = %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatal("CSV parse output is not deterministic")
	}

	source, err := os.ReadFile("csv_parser.go")
	if err != nil {
		t.Fatalf("read csv_parser.go: %v", err)
	}
	text := string(source)
	if strings.Contains(text, "ReadAll") || !strings.Contains(text, ".InputOffset()") || !strings.Contains(text, ".Read()") {
		t.Fatalf("CSV parser source does not prove streaming Read/InputOffset contract")
	}
}

func TestCSVManifestChecksumsAndOracles(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("testdata", "csv", "manifest.json"))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	var manifest csvFixtureManifest
	if err := json.Unmarshal(content, &manifest); err != nil {
		t.Fatalf("parse manifest: %v", err)
	}
	if manifest.Version != 1 || manifest.ParserVersion != string(csvTestIdentity(t).Version) || manifest.PilotFixtureStatus != "external_evidence" {
		t.Fatalf("manifest identity/status = %#v", manifest)
	}
	for _, fixture := range manifest.Fixtures {
		data := readCSVFixture(t, fixture.File)
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); got != fixture.SHA256 {
			t.Errorf("%s checksum = %s, want %s", fixture.File, got, fixture.SHA256)
		}
		if fixture.Kind == "generator" {
			continue
		}
		if fixture.ExpectedCode == "" {
			result, err := parseCSVBytes(data, int64(len(data)))
			if err != nil {
				t.Errorf("%s parse error = %v", fixture.File, err)
				continue
			}
			if result.RowCountTotal != fixture.Total || result.RowCountStaged != fixture.Staged || result.RowCountError != fixture.Errors {
				t.Errorf("%s counts = %d/%d/%d, want %d/%d/%d", fixture.File, result.RowCountTotal, result.RowCountStaged, result.RowCountError, fixture.Total, fixture.Staged, fixture.Errors)
			}
			if got := rowOracle(result.Rows); !reflect.DeepEqual(got, fixture.Rows) {
				t.Errorf("%s row oracle = %#v, want %#v", fixture.File, got, fixture.Rows)
			}
			continue
		}
		_, parseErr := parseCSVBytes(data, int64(len(data)))
		actualCode := ""
		if code, ok := ProblemCodeOf(parseErr); ok {
			actualCode = string(code)
		} else if code, ok := CSVErrorCodeOf(parseErr); ok {
			actualCode = string(code)
		}
		if actualCode != fixture.ExpectedCode {
			t.Errorf("%s safe code = %q, want %q", fixture.File, actualCode, fixture.ExpectedCode)
		}
	}
}

type csvFixtureManifest struct {
	Version            int                       `json:"version"`
	ParserVersion      string                    `json:"parser_version"`
	PilotFixtureStatus string                    `json:"pilot_fixture_status"`
	Fixtures           []csvFixtureManifestEntry `json:"fixtures"`
}

type csvFixtureManifestEntry struct {
	Kind         string         `json:"kind,omitempty"`
	File         string         `json:"file"`
	SHA256       string         `json:"sha256"`
	Total        int            `json:"total"`
	Staged       int            `json:"staged"`
	Errors       int            `json:"errors"`
	ExpectedCode string         `json:"expected_code,omitempty"`
	Rows         []csvRowOracle `json:"rows,omitempty"`
}

type csvRowOracle struct {
	SourceRow       uint64 `json:"source_row"`
	RowHash         string `json:"row_hash"`
	CandidateDigest string `json:"candidate_digest"`
}

func rowOracle(rows []ParsedRow) []csvRowOracle {
	result := make([]csvRowOracle, len(rows))
	for index, row := range rows {
		result[index] = csvRowOracle{SourceRow: row.SourceRow, RowHash: string(row.RowHash), CandidateDigest: string(row.CandidateDigest)}
	}
	return result
}

func parseCSVFixture(t *testing.T, name string) CSVParseResult {
	t.Helper()
	content := readCSVFixture(t, name)
	result, err := parseCSVBytes(content, int64(len(content)))
	if err != nil {
		t.Fatalf("ParseCSV(%s) error = %v", name, err)
	}
	return result
}

func readCSVFixture(t *testing.T, name string) []byte {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", "csv", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return content
}

func parseCSVString(content string) (CSVParseResult, error) {
	return parseCSVBytes([]byte(content), int64(len(content)))
}

func parseCSVBytes(content []byte, declaredSize int64) (CSVParseResult, error) {
	return ParseCSV(CSVInput{Reader: bytes.NewReader(content), SizeBytes: declaredSize}, CSVParseOptions{Identity: csvTestIdentity(nil)})
}

func csvTestIdentity(t *testing.T) ParserIdentity {
	identity, err := NewParserIdentity("v2-033-csv-v1", HeaderDictionaryVersionV1)
	if err != nil {
		if t != nil {
			t.Fatalf("NewParserIdentity: %v", err)
		}
		panic(err)
	}
	return identity
}

func assertCSVName(t *testing.T, content []byte, want string) {
	t.Helper()
	result, err := parseCSVBytes(content, int64(len(content)))
	if err != nil {
		t.Fatalf("ParseCSV encoding error = %v", err)
	}
	if len(result.Rows) != 1 || result.Rows[0].RawValues[0] != want {
		t.Fatalf("decoded row = %#v, want name %q", result.Rows, want)
	}
}

func TestCSVErrorsDoNotWrapRawInput(t *testing.T) {
	const rawMarker = "+919876543210 42 Market Road"
	result, err := parseCSVString("ItemDesc,Rate\n" + rawMarker + ",not-money\n")
	if err != nil && (strings.Contains(err.Error(), rawMarker) || errors.Is(err, io.EOF)) {
		t.Fatalf("CSV error leaked or exposed raw parser error: %v", err)
	}
	if len(result.Rows) != 1 || result.Rows[0].RowState != RowStateParserError || len(result.Rows[0].FieldErrors) != 1 {
		t.Fatalf("invalid money row evidence = %#v", result)
	}
	fieldErr := result.Rows[0].FieldErrors[0]
	if strings.Contains(fieldErr.Error(), rawMarker) {
		t.Fatalf("row field error leaked raw marker: %v", fieldErr)
	}
	if path, ok := FieldPathOf(fieldErr); !ok || path != "raw_values[1]" {
		t.Fatalf("row field path = %q, %t", path, ok)
	}
	if reason, ok := ErrorReasonOf(fieldErr); !ok || reason != ErrorReasonInvalidMoney {
		t.Fatalf("row field reason = %q, %t", reason, ok)
	}
}
