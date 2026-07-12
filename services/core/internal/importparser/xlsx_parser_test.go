package importparser

import (
	"bytes"
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestXLSXCleanAndCommonHeadersStreamSharedRowContract(t *testing.T) {
	tests := []struct {
		name   string
		sheet  string
		rows   [][]string
		values map[CandidateKey]string
	}{
		{name: "clean", sheet: "Stock", rows: [][]string{{"ItemDesc", "Rate", "Bal"}, {"Tea", "10.50", "2"}}},
		{name: "common headers", sheet: "Stock List", rows: [][]string{{"ItemDesc", "Rate", "Bal"}, {"Chana Dal", "75.50", "12.250"}}, values: map[CandidateKey]string{CandidateDisplayName: "Chana Dal", CandidateSellingPricePaise: "7550", CandidateStockQuantity: "12.250"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: test.sheet, rows: test.rows}}})
			result, consumer, err := parseXLSXFixture(t, fixture, DefaultParserLimits())
			if err != nil || result.RowCountStaged != 1 || len(consumer.rows) != 1 || consumer.rows[0].SourceSheet != test.sheet || consumer.rows[0].SourceRow != 2 || !consumer.committed || consumer.aborted {
				t.Fatalf("result=%#v consumer=%#v err=%v", result, consumer, err)
			}
			for _, candidate := range consumer.rows[0].AdvisoryCandidates {
				if expected, ok := test.values[candidate.Candidate]; ok && candidate.NormalizedValue != nil && *candidate.NormalizedValue == expected {
					delete(test.values, candidate.Candidate)
				}
			}
			if len(test.values) != 0 {
				t.Fatalf("missing normalized candidates: %#v", test.values)
			}
		})
	}
}

func TestXLSXHiddenAndVeryHiddenSheetsFailWholeTransaction(t *testing.T) {
	for _, state := range []string{"hidden", "veryHidden"} {
		t.Run(state, func(t *testing.T) {
			fixture := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{
				{name: "Stock", rows: [][]string{{"ItemDesc"}, {"Tea"}}},
				{name: "Private", state: state, rows: [][]string{{"ItemDesc"}, {"Synthetic marker"}}},
			}})
			assertUnsafeXLSX(t, fixture)
		})
	}
}

func TestXLSXFormulaMacroExternalAndObjectPartsFailClosed(t *testing.T) {
	tests := map[string]xlsxFixtureSpec{
		"formula":         {sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc", "Rate"}, {"Tea", "=1+1"}}}}},
		"macro":           {sheets: []xlsxFixtureSheet{{name: "Stock"}}, extraEntries: map[string]string{"xl/vbaProject.bin": "synthetic"}, extraContentTypes: `<Override PartName="/xl/vbaProject.bin" ContentType="application/vnd.ms-office.vbaProject"/>`},
		"external":        {sheets: []xlsxFixtureSheet{{name: "Stock"}}, extraWorkbookRels: `<Relationship Id="rId99" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/externalLink" Target="https://example.invalid/private" TargetMode="External"/>`},
		"connection":      {sheets: []xlsxFixtureSheet{{name: "Stock"}}, extraEntries: map[string]string{"xl/connections.xml": `<connections/>`}},
		"query table":     {sheets: []xlsxFixtureSheet{{name: "Stock"}}, extraEntries: map[string]string{"xl/queryTables/queryTable1.xml": `<queryTable/>`}},
		"embedded object": {sheets: []xlsxFixtureSheet{{name: "Stock"}}, extraEntries: map[string]string{"xl/embeddings/object1.bin": "object"}},
	}
	for name, spec := range tests {
		t.Run(name, func(t *testing.T) { assertUnsafeXLSX(t, generatedXLSXFixture(t, spec)) })
	}
}

func TestXLSXMalformedTraversalDuplicateAndExpansionFailClosed(t *testing.T) {
	assertUnsafeXLSX(t, []byte("not-an-ooxml-package"))
	assertUnsafeXLSX(t, generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock"}}, extraEntries: map[string]string{"../escape.xml": `<escape/>`}}))
	assertUnsafeXLSX(t, generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock"}}, duplicateEntries: []string{"xl/workbook.xml"}}))

	expanding := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock"}}, extraEntries: map[string]string{"xl/media/compressed.bin": strings.Repeat("x", 1<<20)}})
	limits := DefaultParserLimits()
	limits.MaxFileBytes = int64(len(expanding) + 1)
	_, consumer, err := parseXLSXFixture(t, expanding, limits)
	if !IsProblem(err, ProblemUnsafeXLSXFeatures) || !consumer.aborted {
		t.Fatalf("expansion error=%v consumer=%#v", err, consumer)
	}
}

func TestXLSXNoDataAndDuplicateHeadersFailBeforeCommit(t *testing.T) {
	tests := []struct {
		name string
		rows [][]string
		code ProblemCode
	}{
		{name: "no data", rows: [][]string{{"ItemDesc", "Rate"}}, code: ProblemNoDataRows},
		{name: "duplicate headers", rows: [][]string{{"Rate", " rate "}, {"10", "20"}}, code: ProblemDuplicateHeaders},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fixture := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: test.rows}}})
			_, consumer, err := parseXLSXFixture(t, fixture, DefaultParserLimits())
			if !IsProblem(err, test.code) || !consumer.aborted || consumer.committed || len(consumer.rows) != 0 {
				t.Fatalf("consumer=%#v err=%v", consumer, err)
			}
		})
	}
}

func TestXLSXRowWidthMustMatchHeaders(t *testing.T) {
	fixture := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc", "Rate"}, {"Tea"}}}}})
	_, consumer, err := parseXLSXFixture(t, fixture, DefaultParserLimits())
	if code, ok := CSVErrorCodeOf(err); !ok || code != CSVErrorParserContract || !consumer.aborted || consumer.committed {
		t.Fatalf("row-width code=%q/%t consumer=%#v err=%v", code, ok, consumer, err)
	}
}

func TestXLSXLimitSheetsCellsRowsAndActualBytes(t *testing.T) {
	sheets := make([]xlsxFixtureSheet, 11)
	for index := range sheets {
		sheets[index] = xlsxFixtureSheet{name: "Sheet" + fixtureColumnName(index+1), rows: [][]string{{"ItemDesc"}, {"Tea"}}}
	}
	assertUnsafeXLSX(t, generatedXLSXFixture(t, xlsxFixtureSpec{sheets: sheets}))

	cellLimit := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", xml: fixtureWorksheetWithCells(1_000_001)}}})
	_, _, err := parseXLSXFixture(t, cellLimit, DefaultParserLimits())
	if code, ok := CSVErrorCodeOf(err); !ok || code != CSVErrorCellLimitExceeded {
		t.Fatalf("cell-limit code=%q/%t err=%v", code, ok, err)
	}

	rows := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", xml: fixtureWorksheetWithDataRows(50_001)}}})
	if _, _, err := parseXLSXFixture(t, rows, DefaultParserLimits()); !IsProblem(err, ProblemTooManyRows) {
		t.Fatalf("row-limit error=%v", err)
	}

	clean := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc"}, {"Tea"}}}}})
	limits := DefaultParserLimits()
	limits.MaxFileBytes = int64(len(clean))
	over := append(append([]byte(nil), clean...), 'x')
	consumer := &recordingParsedRowConsumer{}
	_, err = ParseXLSX(context.Background(), XLSXInput{Reader: bytes.NewReader(over), SizeBytes: int64(len(clean))}, XLSXParseOptions{Identity: xlsxTestIdentity(t), Limits: limits, Consumer: consumer})
	if !IsProblem(err, ProblemFileTooLarge) || !consumer.aborted {
		t.Fatalf("actual-byte-limit error=%v consumer=%#v", err, consumer)
	}
}

func TestXLSXLimitContextAndConfiguredDeadlineAbort(t *testing.T) {
	fixture := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc"}, {"Tea"}}}}})
	tests := map[string]struct {
		ctx    context.Context
		reader *delayedReadSeeker
		limits ParserLimits
	}{
		"caller": func() struct {
			ctx    context.Context
			reader *delayedReadSeeker
			limits ParserLimits
		} {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			return struct {
				ctx    context.Context
				reader *delayedReadSeeker
				limits ParserLimits
			}{ctx: ctx, reader: &delayedReadSeeker{Reader: bytes.NewReader(fixture)}, limits: DefaultParserLimits()}
		}(),
		"configured": {ctx: context.Background(), reader: &delayedReadSeeker{Reader: bytes.NewReader(fixture), Delay: 5 * time.Millisecond}, limits: func() ParserLimits { limits := DefaultParserLimits(); limits.Timeout = time.Millisecond; return limits }()},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			consumer := &recordingParsedRowConsumer{}
			_, err := ParseXLSX(test.ctx, XLSXInput{Reader: test.reader, SizeBytes: int64(len(fixture))}, XLSXParseOptions{Identity: xlsxTestIdentity(t), Limits: test.limits, Consumer: consumer})
			if code, ok := CSVErrorCodeOf(err); !ok || code != CSVErrorTimeout || !consumer.aborted || consumer.committed {
				t.Fatalf("timeout code=%q/%t consumer=%#v err=%v", code, ok, consumer, err)
			}
		})
	}
}

func TestXLSXCleanupUsesBoundedStreamingCalls(t *testing.T) {
	fixture := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc"}, {"Tea"}}}}})
	tempRoot := t.TempDir()
	consumer := &recordingParsedRowConsumer{retain: true}
	_, err := ParseXLSX(context.Background(), XLSXInput{Reader: bytes.NewReader(fixture), SizeBytes: int64(len(fixture))}, XLSXParseOptions{Identity: xlsxTestIdentity(t), Consumer: consumer, tempRoot: tempRoot})
	if err != nil {
		t.Fatalf("cleanup parse: %v", err)
	}
	entries, err := os.ReadDir(tempRoot)
	if err != nil || len(entries) != 0 {
		t.Fatalf("temporary resources remain: %v / %#v", err, entries)
	}
	source, err := os.ReadFile("xlsx_parser.go")
	if err != nil {
		t.Fatalf("read parser source: %v", err)
	}
	text := string(source)
	for _, forbidden := range []string{"GetRows(", "CalcCellValue("} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("forbidden call %s", forbidden)
		}
	}
	for _, required := range []string{"RawCellValue: true", ".Rows(", ".Columns()", ".Close()", "GetSheetVisible"} {
		if !strings.Contains(text, required) {
			t.Fatalf("missing streaming/cleanup call %s", required)
		}
	}
}

func TestXLSXConsumerFailureAbortsWithoutCommit(t *testing.T) {
	fixture := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc"}, {"Tea"}}}}})
	consumer := &recordingParsedRowConsumer{retain: true, consumeErr: errors.New("consumer unavailable")}
	_, err := ParseXLSX(context.Background(), XLSXInput{Reader: bytes.NewReader(fixture), SizeBytes: int64(len(fixture))}, XLSXParseOptions{Identity: xlsxTestIdentity(t), Consumer: consumer})
	if code, ok := CSVErrorCodeOf(err); !ok || code != CSVErrorParserContract || !consumer.aborted || consumer.committed || len(consumer.rows) != 0 {
		t.Fatalf("consumer code=%q/%t consumer=%#v err=%v", code, ok, consumer, err)
	}
}

func parseXLSXFixture(t *testing.T, fixture []byte, limits ParserLimits) (XLSXParseResult, *recordingParsedRowConsumer, error) {
	t.Helper()
	consumer := &recordingParsedRowConsumer{retain: true}
	result, err := ParseXLSX(context.Background(), XLSXInput{Reader: bytes.NewReader(fixture), SizeBytes: int64(len(fixture))}, XLSXParseOptions{Identity: xlsxTestIdentity(t), Limits: limits, Consumer: consumer})
	return result, consumer, err
}

func assertUnsafeXLSX(t *testing.T, fixture []byte) {
	t.Helper()
	_, consumer, err := parseXLSXFixture(t, fixture, DefaultParserLimits())
	if !IsProblem(err, ProblemUnsafeXLSXFeatures) || !consumer.aborted || consumer.committed || !reflect.DeepEqual(consumer.rows, []ParsedRow(nil)) {
		t.Fatalf("unsafe consumer=%#v err=%v", consumer, err)
	}
}

func xlsxTestIdentity(t *testing.T) ParserIdentity {
	t.Helper()
	identity, err := NewParserIdentity("v2-033-xlsx-v1", HeaderDictionaryVersionV1)
	if err != nil {
		t.Fatalf("NewParserIdentity: %v", err)
	}
	return identity
}
