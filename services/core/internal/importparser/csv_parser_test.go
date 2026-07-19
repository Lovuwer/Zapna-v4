package importparser

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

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
	if result.RowCountTotal != 3 || result.RowCountStaged != 2 || result.RowCountIgnoredBlank != 1 || len(result.Rows) != 3 {
		t.Fatalf("CRLF counts = %#v", result)
	}
	if result.Rows[0].SourceRow != 3 || result.Rows[1].SourceRow != 4 || result.Rows[1].RowState != RowStateIgnoredBlank || result.Rows[2].SourceRow != 5 {
		t.Fatalf("CRLF logical source rows = %#v", result.Rows)
	}
	if result.Rows[2].RawValues[0] != "line one\nline two" {
		t.Fatalf("CRLF quoted newline = %q", result.Rows[2].RawValues[0])
	}
}

func TestCSVPhysicalSourceLinesDriveEvidence(t *testing.T) {
	content := "\n\nItemDesc,Rate\r\nTea,1.00\r\n\"multi\r\nline\",2.00\r\nAfter,3.00\r\n"
	result, err := parseCSVString(content)
	if err != nil {
		t.Fatalf("ParseCSV physical lines error = %v", err)
	}
	want := []uint64{4, 5, 7}
	for index, row := range result.Rows {
		if row.SourceRow != want[index] {
			t.Errorf("row %d source line = %d, want %d", index, row.SourceRow, want[index])
		}
	}
}

func TestCSVHeaderBlankPositionsRemainUnknownEvidence(t *testing.T) {
	headers := []string{"ItemDesc", "", "Rate", " "}
	analysis, err := DefaultHeaderDictionary().Analyze(headers)
	if err != nil {
		t.Fatalf("Analyze blank positions error = %v", err)
	}
	if !reflect.DeepEqual(analysis.OriginalHeaders, headers) || !reflect.DeepEqual(analysis.UnknownHeaderIndexes, []int{1, 3}) {
		t.Fatalf("blank header analysis = %#v", analysis)
	}
	result, err := parseCSVString("ItemDesc,,Rate, \nTea,evidence,1.00,more\n")
	if err != nil || len(result.Rows) != 1 || !reflect.DeepEqual(result.SourceColumns, headers) {
		t.Fatalf("blank-position parse = %#v / %v", result, err)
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

func TestCSVEncodingRejectsBinaryControlsAndKeepsPrintableCP1252(t *testing.T) {
	for _, control := range []byte{0x00, 0x01, 0x7f} {
		content := append([]byte("ItemDesc,Rate\nBad"), control)
		content = append(content, []byte("Value,1.00\n")...)
		if _, err := parseCSVBytes(content, int64(len(content))); err == nil {
			t.Errorf("control byte 0x%02x was accepted", control)
		}
	}
	printable := append([]byte("ItemDesc,Rate\n"), []byte{'E', 'u', 'r', 'o', 0x80, ' ', 0x91, 'T', 'e', 'a', 0x92, ',', '1', '.', '0', '0', '\n'}...)
	result, err := parseCSVBytes(printable, int64(len(printable)))
	if err != nil || len(result.Rows) != 1 || result.Rows[0].RawValues[0] != "Euro€ ‘Tea’" {
		t.Fatalf("printable CP1252 = %#v / %v", result, err)
	}
}

func TestCSVLimitMaxCellsCountsHeaderAndDataBeforeAssembly(t *testing.T) {
	content := []byte("ItemDesc,Rate\nTea,1.00\nCoffee,2.00\n")
	limits := DefaultParserLimits()
	limits.MaxCells = 5
	consumer := &recordingParsedRowConsumer{retain: true}
	result, err := ParseCSV(context.Background(), CSVInput{Reader: bytes.NewReader(content), SizeBytes: int64(len(content))}, CSVParseOptions{Identity: csvTestIdentity(t), Limits: limits, Consumer: consumer})
	if err == nil || len(consumer.rows) != 0 {
		t.Fatalf("cell limit result/error = %#v / %v", result, err)
	}
}

func TestCSVLimitExactBytesAndRows(t *testing.T) {
	spec := loadCSVGeneratorSpec(t)
	limits := DefaultParserLimits()
	exact := generateSizedCSV(t, spec, limits.MaxFileBytes)
	if int64(len(exact)) != limits.MaxFileBytes {
		t.Fatalf("exact byte fixture size = %d", len(exact))
	}
	if _, err := parseCSVBytes(exact, int64(len(exact))); err != nil {
		t.Fatalf("actual exact 50 MiB boundary rejected: %v", err)
	}
	over := generateSizedCSV(t, spec, limits.MaxFileBytes+1)
	if result, err := parseCSVBytes(over, int64(len(over))); !IsProblem(err, ProblemFileTooLarge) || len(result.Rows) != 0 {
		t.Fatalf("oversize result/error = %#v / %v", result, err)
	}

	exactRows := generateRowCSV(spec, limits.MaxRows)
	if result, err := parseCSVBytesWithRetention(exactRows, int64(len(exactRows)), false); err != nil || result.RowCountStaged != limits.MaxRows {
		t.Fatalf("50,000-row result/error = %#v / %v", result.CSVParseResult, err)
	}
	overRows := generateRowCSV(spec, limits.MaxRows+1)
	result, err := parseCSVBytesWithRetention(overRows, int64(len(overRows)), false)
	if !IsProblem(err, ProblemTooManyRows) || len(result.Rows) != 0 {
		t.Fatalf("50,001-row result/error = rows:%d / %v", len(result.Rows), err)
	}
}

func TestCSVTimeoutUsesCallerAndConfiguredDeadline(t *testing.T) {
	content := []byte("ItemDesc,Rate\nTea,1.00\n")
	for name, setup := range map[string]func() (context.Context, ParserLimits, io.ReadSeeker){
		"caller": func() (context.Context, ParserLimits, io.ReadSeeker) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			return ctx, DefaultParserLimits(), bytes.NewReader(content)
		},
		"configured": func() (context.Context, ParserLimits, io.ReadSeeker) {
			limits := DefaultParserLimits()
			limits.Timeout = time.Millisecond
			return context.Background(), limits, &delayedReadSeeker{Reader: bytes.NewReader(content), Delay: 5 * time.Millisecond}
		},
	} {
		t.Run(name, func(t *testing.T) {
			consumer := &recordingParsedRowConsumer{}
			ctx, limits, reader := setup()
			_, err := ParseCSV(ctx, CSVInput{Reader: reader, SizeBytes: int64(len(content))}, CSVParseOptions{Identity: csvTestIdentity(t), Limits: limits, Consumer: consumer})
			if code, ok := CSVErrorCodeOf(err); !ok || code != CSVErrorTimeout || !consumer.aborted || consumer.committed {
				t.Fatalf("timeout code/consumer = %q/%t %#v err=%v", code, ok, consumer, err)
			}
		})
	}
}

type delayedReadSeeker struct {
	Reader *bytes.Reader
	Delay  time.Duration
}

func (reader *delayedReadSeeker) Read(buffer []byte) (int, error) {
	time.Sleep(reader.Delay)
	return reader.Reader.Read(buffer)
}

func (reader *delayedReadSeeker) Seek(offset int64, whence int) (int64, error) {
	return reader.Reader.Seek(offset, whence)
}

func TestCSVTransactionalConsumerCommitsOrAbortsProvisionalRows(t *testing.T) {
	content := []byte("ItemDesc,Rate\nTea,1.00\nCoffee,2.00\n")
	success := &recordingParsedRowConsumer{retain: true}
	result, err := ParseCSV(context.Background(), CSVInput{Reader: bytes.NewReader(content), SizeBytes: int64(len(content))}, CSVParseOptions{Identity: csvTestIdentity(t), Consumer: success})
	if err != nil || !success.committed || success.aborted || len(success.rows) != 2 || result.RowCountStaged != 2 {
		t.Fatalf("successful transaction = %#v result=%#v err=%v", success, result, err)
	}

	failing := &recordingParsedRowConsumer{retain: true}
	limits := DefaultParserLimits()
	limits.MaxCells = 5
	_, err = ParseCSV(context.Background(), CSVInput{Reader: bytes.NewReader(content), SizeBytes: int64(len(content))}, CSVParseOptions{Identity: csvTestIdentity(t), Limits: limits, Consumer: failing})
	if code, ok := CSVErrorCodeOf(err); !ok || code != CSVErrorCellLimitExceeded || !failing.aborted || failing.committed || failing.consumed != 1 || len(failing.rows) != 0 {
		t.Fatalf("aborted transaction code=%q/%t consumer=%#v err=%v", code, ok, failing, err)
	}
}

func TestCSVConsumerErrorsClassifyCancellationAndAbort(t *testing.T) {
	content := []byte("ItemDesc,Rate\nTea,1.00\n")
	ordinaryError := errors.New("consumer unavailable")
	tests := []struct {
		name           string
		consumeError   error
		commitError    error
		expectedCode   CSVErrorCode
		commitAttempts int
	}{
		{name: "consume direct canceled", consumeError: context.Canceled, expectedCode: CSVErrorTimeout},
		{name: "consume wrapped canceled", consumeError: fmt.Errorf("wrapped: %w", context.Canceled), expectedCode: CSVErrorTimeout},
		{name: "consume direct deadline", consumeError: context.DeadlineExceeded, expectedCode: CSVErrorTimeout},
		{name: "consume wrapped deadline", consumeError: fmt.Errorf("wrapped: %w", context.DeadlineExceeded), expectedCode: CSVErrorTimeout},
		{name: "consume ordinary", consumeError: ordinaryError, expectedCode: CSVErrorParserContract},
		{name: "commit direct canceled", commitError: context.Canceled, expectedCode: CSVErrorTimeout, commitAttempts: 1},
		{name: "commit wrapped canceled", commitError: fmt.Errorf("wrapped: %w", context.Canceled), expectedCode: CSVErrorTimeout, commitAttempts: 1},
		{name: "commit direct deadline", commitError: context.DeadlineExceeded, expectedCode: CSVErrorTimeout, commitAttempts: 1},
		{name: "commit wrapped deadline", commitError: fmt.Errorf("wrapped: %w", context.DeadlineExceeded), expectedCode: CSVErrorTimeout, commitAttempts: 1},
		{name: "commit ordinary", commitError: ordinaryError, expectedCode: CSVErrorParserContract, commitAttempts: 1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			consumer := &recordingParsedRowConsumer{consumeErr: test.consumeError, commitErr: test.commitError}
			_, err := ParseCSV(context.Background(), CSVInput{Reader: bytes.NewReader(content), SizeBytes: int64(len(content))}, CSVParseOptions{Identity: csvTestIdentity(t), Consumer: consumer})
			code, ok := CSVErrorCodeOf(err)
			if !ok || code != test.expectedCode || !consumer.aborted || consumer.committed || consumer.commitAttempts != test.commitAttempts {
				t.Fatalf("error code=%q/%t consumer=%#v err=%v", code, ok, consumer, err)
			}
		})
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
	if strings.Contains(text, "ReadAll") || !strings.Contains(text, ".InputOffset()") || !strings.Contains(text, ".FieldPos(0)") || !strings.Contains(text, ".Read()") {
		t.Fatalf("CSV parser source does not prove streaming Read/FieldPos/InputOffset contract")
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
			spec := loadCSVGeneratorSpec(t)
			if fixture.Total != spec.DataRows || fixture.ExpectedCode != spec.ExpectedCode {
				t.Errorf("generator manifest/spec drift = %#v / %#v", fixture, spec)
			}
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

func parseCSVFixture(t *testing.T, name string) csvTestResult {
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

func parseCSVString(content string) (csvTestResult, error) {
	return parseCSVBytes([]byte(content), int64(len(content)))
}

func parseCSVBytes(content []byte, declaredSize int64) (csvTestResult, error) {
	return parseCSVBytesWithRetention(content, declaredSize, true)
}

type csvTestResult struct {
	CSVParseResult
	Rows []ParsedRow
}

func parseCSVBytesWithRetention(content []byte, declaredSize int64, retain bool) (csvTestResult, error) {
	consumer := &recordingParsedRowConsumer{retain: retain}
	summary, err := ParseCSV(context.Background(), CSVInput{Reader: bytes.NewReader(content), SizeBytes: declaredSize}, CSVParseOptions{Identity: csvTestIdentity(nil), Consumer: consumer})
	return csvTestResult{CSVParseResult: summary, Rows: consumer.rows}, err
}

type recordingParsedRowConsumer struct {
	retain         bool
	rows           []ParsedRow
	consumed       int
	consumeErr     error
	commitAttempts int
	commitErr      error
	committed      bool
	aborted        bool
}

func (consumer *recordingParsedRowConsumer) Consume(_ context.Context, row ParsedRow) error {
	consumer.consumed++
	if consumer.consumeErr != nil {
		return consumer.consumeErr
	}
	if consumer.retain {
		consumer.rows = append(consumer.rows, row)
	}
	return nil
}

func (consumer *recordingParsedRowConsumer) Commit(context.Context) error {
	consumer.commitAttempts++
	if consumer.commitErr != nil {
		return consumer.commitErr
	}
	consumer.committed = true
	return nil
}

func (consumer *recordingParsedRowConsumer) Abort(context.Context, error) {
	consumer.aborted = true
	consumer.rows = nil
}

type csvGeneratorSpec struct {
	Version      int      `json:"version"`
	Header       []string `json:"header"`
	DataRows     int      `json:"data_rows"`
	RowTemplate  []string `json:"row_template"`
	LineEnding   string   `json:"line_ending"`
	ExpectedCode string   `json:"expected_code"`
	ByteHeader   string   `json:"byte_header"`
	ByteFill     string   `json:"byte_fill"`
}

func loadCSVGeneratorSpec(t *testing.T) csvGeneratorSpec {
	t.Helper()
	content := readCSVFixture(t, "row_limit.csv.fixture.json")
	var spec csvGeneratorSpec
	if err := json.Unmarshal(content, &spec); err != nil {
		t.Fatalf("parse generator spec: %v", err)
	}
	if spec.Version != 1 || len(spec.Header) == 0 || len(spec.Header) != len(spec.RowTemplate) || spec.LineEnding != "LF" || spec.DataRows != 50001 || spec.ExpectedCode != string(ProblemTooManyRows) || len(spec.ByteFill) != 1 {
		t.Fatalf("invalid generator spec: %#v", spec)
	}
	manifestContent := readCSVFixture(t, "manifest.json")
	var manifest csvFixtureManifest
	if err := json.Unmarshal(manifestContent, &manifest); err != nil {
		t.Fatalf("parse manifest for generator: %v", err)
	}
	sum := sha256.Sum256(content)
	wantChecksum := hex.EncodeToString(sum[:])
	bound := false
	for _, fixture := range manifest.Fixtures {
		if fixture.File == "row_limit.csv.fixture.json" {
			bound = fixture.Kind == "generator" && fixture.SHA256 == wantChecksum && fixture.Total == spec.DataRows && fixture.ExpectedCode == spec.ExpectedCode
			break
		}
	}
	if !bound {
		t.Fatal("generator spec is not checksum/count/code bound by manifest")
	}
	return spec
}

func generateRowCSV(spec csvGeneratorSpec, count int) []byte {
	var output strings.Builder
	output.WriteString(strings.Join(spec.Header, ","))
	output.WriteByte('\n')
	for row := 1; row <= count; row++ {
		values := make([]string, len(spec.RowTemplate))
		for index, template := range spec.RowTemplate {
			values[index] = strings.ReplaceAll(template, "{row}", strconv.Itoa(row))
		}
		output.WriteString(strings.Join(values, ","))
		output.WriteByte('\n')
	}
	return []byte(output.String())
}

func generateSizedCSV(t *testing.T, spec csvGeneratorSpec, size int64) []byte {
	t.Helper()
	prefix := []byte(spec.ByteHeader + "\n")
	if size <= int64(len(prefix))+1 {
		t.Fatalf("size %d too small for generated CSV", size)
	}
	content := make([]byte, int(size))
	copy(content, prefix)
	for index := len(prefix); index < len(content)-1; index++ {
		content[index] = spec.ByteFill[0]
	}
	content[len(content)-1] = '\n'
	return content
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
