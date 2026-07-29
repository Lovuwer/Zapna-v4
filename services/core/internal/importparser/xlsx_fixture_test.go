package importparser

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

type xlsxFixtureSheet struct {
	name                   string
	state                  string
	rows                   [][]string
	xml                    string
	partName               string
	relationshipTarget     string
	relationshipType       string
	relationshipTargetMode string
}

type xlsxFixtureSpec struct {
	sheets            []xlsxFixtureSheet
	extraEntries      map[string]string
	extraContentTypes string
	extraWorkbookRels string
	workbookExtra     string
	duplicateEntries  []string
}

func generatedXLSXFixture(t *testing.T, spec xlsxFixtureSpec) []byte {
	t.Helper()
	if len(spec.sheets) == 0 {
		spec.sheets = []xlsxFixtureSheet{{name: "Stock"}}
	}
	contentTypes := `<?xml version="1.0" encoding="UTF-8"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>`
	workbook := `<?xml version="1.0" encoding="UTF-8"?><workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>`
	rels := `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`
	entries := map[string]string{
		"_rels/.rels": `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/></Relationships>`,
	}
	for index, sheet := range spec.sheets {
		id := index + 1
		partName := sheet.partName
		if partName == "" {
			partName = fmt.Sprintf("xl/worksheets/sheet%d.xml", id)
		}
		target := sheet.relationshipTarget
		if target == "" {
			target = strings.TrimPrefix(partName, "xl/")
		}
		relationshipType := sheet.relationshipType
		if relationshipType == "" {
			relationshipType = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet"
		}
		targetMode := ""
		if sheet.relationshipTargetMode != "" {
			targetMode = ` TargetMode="` + fixtureXMLEscape(sheet.relationshipTargetMode) + `"`
		}
		state := ""
		if sheet.state != "" {
			state = ` state="` + fixtureXMLEscape(sheet.state) + `"`
		}
		workbook += fmt.Sprintf(`<sheet name="%s" sheetId="%d"%s r:id="rId%d"/>`, fixtureXMLEscape(sheet.name), id, state, id)
		rels += fmt.Sprintf(`<Relationship Id="rId%d" Type="%s" Target="%s"%s/>`, id, fixtureXMLEscape(relationshipType), fixtureXMLEscape(target), targetMode)
		contentTypes += fmt.Sprintf(`<Override PartName="/%s" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>`, fixtureXMLEscape(partName))
		xml := sheet.xml
		if xml == "" {
			xml = fixtureWorksheetXML(sheet.rows)
		}
		entries[partName] = xml
	}
	entries["[Content_Types].xml"] = contentTypes + spec.extraContentTypes + `</Types>`
	entries["xl/workbook.xml"] = workbook + `</sheets>` + spec.workbookExtra + `</workbook>`
	entries["xl/_rels/workbook.xml.rels"] = rels + spec.extraWorkbookRels + `</Relationships>`
	for name, content := range spec.extraEntries {
		entries[name] = content
	}

	names := make([]string, 0, len(entries))
	for name := range entries {
		names = append(names, name)
	}
	sort.Strings(names)
	var output bytes.Buffer
	writer := zip.NewWriter(&output)
	for _, name := range names {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatalf("create XLSX entry %s: %v", name, err)
		}
		if _, err := entry.Write([]byte(entries[name])); err != nil {
			t.Fatalf("write XLSX entry %s: %v", name, err)
		}
	}
	for _, name := range spec.duplicateEntries {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatalf("create duplicate XLSX entry %s: %v", name, err)
		}
		if _, err := entry.Write([]byte(`<duplicate/>`)); err != nil {
			t.Fatalf("write duplicate XLSX entry %s: %v", name, err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close XLSX fixture: %v", err)
	}
	return output.Bytes()
}

func generatedExcelizeTableFixture(t *testing.T) []byte {
	t.Helper()
	workbook := excelize.NewFile()
	defer workbook.Close()
	if err := workbook.SetSheetName("Sheet1", "Stock"); err != nil {
		t.Fatalf("rename generated table sheet: %v", err)
	}
	for cell, value := range map[string]string{"A1": "ItemDesc", "B1": "Rate", "A2": "Tea", "B2": "10.50"} {
		if err := workbook.SetCellStr("Stock", cell, value); err != nil {
			t.Fatalf("set generated table cell %s: %v", cell, err)
		}
	}
	if err := workbook.AddTable("Stock", &excelize.Table{Range: "A1:B2", Name: "StockTable"}); err != nil {
		t.Fatalf("add generated table: %v", err)
	}
	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		t.Fatalf("write generated table workbook: %v", err)
	}
	return buffer.Bytes()
}

func fixtureWorksheetWithCells(cells int) string {
	var xml strings.Builder
	xml.Grow(cells*4 + 150)
	xml.WriteString(`<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row>`)
	for index := 0; index < cells; index++ {
		xml.WriteString(`<c/>`)
	}
	xml.WriteString(`</row></sheetData></worksheet>`)
	return xml.String()
}

func fixtureWorksheetWithDataRows(dataRows int) string {
	var xml strings.Builder
	xml.Grow(dataRows*75 + 250)
	xml.WriteString(`<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>ItemDesc</t></is></c></row>`)
	for row := 2; row <= dataRows+1; row++ {
		xml.WriteString(fmt.Sprintf(`<row r="%d"><c r="A%d" t="inlineStr"><is><t>Tea</t></is></c></row>`, row, row))
	}
	xml.WriteString(`</sheetData></worksheet>`)
	return xml.String()
}

func fixtureWorksheetXML(rows [][]string) string {
	var xml strings.Builder
	xml.WriteString(`<?xml version="1.0" encoding="UTF-8"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>`)
	for rowIndex, row := range rows {
		xml.WriteString(fmt.Sprintf(`<row r="%d">`, rowIndex+1))
		for columnIndex, value := range row {
			ref := fixtureColumnName(columnIndex+1) + fmt.Sprint(rowIndex+1)
			if strings.HasPrefix(value, "=") {
				xml.WriteString(fmt.Sprintf(`<c r="%s"><f>%s</f><v>0</v></c>`, ref, fixtureXMLEscape(strings.TrimPrefix(value, "="))))
				continue
			}
			xml.WriteString(fmt.Sprintf(`<c r="%s" t="inlineStr"><is><t>%s</t></is></c>`, ref, fixtureXMLEscape(value)))
		}
		xml.WriteString(`</row>`)
	}
	xml.WriteString(`</sheetData></worksheet>`)
	return xml.String()
}

func fixtureColumnName(column int) string {
	var result string
	for column > 0 {
		column--
		result = string(rune('A'+column%26)) + result
		column /= 26
	}
	return result
}

func fixtureXMLEscape(value string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
	return replacer.Replace(value)
}

type xlsxFixtureManifest struct {
	Version            int                        `json:"version"`
	ParserVersion      string                     `json:"parser_version"`
	PilotFixtureStatus string                     `json:"pilot_fixture_status"`
	Fixtures           []xlsxFixtureManifestEntry `json:"fixtures"`
}

type xlsxFixtureManifestEntry struct {
	Kind         string         `json:"kind,omitempty"`
	File         string         `json:"file"`
	SHA256       string         `json:"sha256"`
	Total        int            `json:"total"`
	Staged       int            `json:"staged"`
	Errors       int            `json:"errors"`
	ExpectedCode string         `json:"expected_code,omitempty"`
	Rows         []csvRowOracle `json:"rows,omitempty"`
}

func TestXLSXManifestChecksumsAndExactOutcomes(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("testdata", "xlsx", "manifest.json"))
	if err != nil {
		t.Fatalf("read XLSX manifest: %v", err)
	}
	var manifest xlsxFixtureManifest
	if err := json.Unmarshal(content, &manifest); err != nil {
		t.Fatalf("parse XLSX manifest: %v", err)
	}
	if manifest.Version != 1 || manifest.ParserVersion != string(xlsxTestIdentity(t).Version) || manifest.PilotFixtureStatus != "external_evidence" {
		t.Fatalf("manifest identity/status = %#v", manifest)
	}
	catalog := xlsxFixtureCatalog(t)
	if len(catalog) != len(manifest.Fixtures) {
		t.Fatalf("manifest/catalog count = %d/%d", len(manifest.Fixtures), len(catalog))
	}
	for _, entry := range manifest.Fixtures {
		fixture, ok := catalog[entry.File]
		if !ok {
			t.Errorf("manifest fixture %s has no generator", entry.File)
			continue
		}
		sum := sha256.Sum256(fixture)
		if got := hex.EncodeToString(sum[:]); got != entry.SHA256 {
			t.Errorf("%s checksum = %s, want %s", entry.File, got, entry.SHA256)
		}
		result, consumer, parseErr := parseXLSXManifestFixture(t, fixture, entry.Kind)
		actualCode := ""
		if code, ok := ProblemCodeOf(parseErr); ok {
			actualCode = string(code)
		} else if code, ok := CSVErrorCodeOf(parseErr); ok {
			actualCode = string(code)
		}
		if actualCode != entry.ExpectedCode || result.RowCountTotal != entry.Total || result.RowCountStaged != entry.Staged || result.RowCountError != entry.Errors {
			t.Errorf("%s outcome = %d/%d/%d code=%q, want %d/%d/%d code=%q", entry.File, result.RowCountTotal, result.RowCountStaged, result.RowCountError, actualCode, entry.Total, entry.Staged, entry.Errors, entry.ExpectedCode)
		}
		if validImportKind(ImportKind(entry.Kind)) {
			tracked, readErr := os.ReadFile(filepath.Join("testdata", "xlsx", entry.File))
			if readErr != nil {
				t.Errorf("%s kind fixture must be tracked: %v", entry.File, readErr)
			} else if !bytes.Equal(tracked, fixture) {
				t.Errorf("%s tracked bytes differ from the deterministic generator", entry.File)
			}
			gotRows := kindRowOracle(consumer.rows)
			if !reflect.DeepEqual(gotRows, entry.Rows) {
				t.Errorf("%s row oracle = %#v, want %#v", entry.File, gotRows, entry.Rows)
			}
		}
	}
}

func parseXLSXManifestFixture(t *testing.T, fixture []byte, kind string) (XLSXParseResult, *recordingParsedRowConsumer, error) {
	t.Helper()
	if !validImportKind(ImportKind(kind)) {
		return parseXLSXFixture(t, fixture, DefaultParserLimits())
	}
	identity, err := NewKindParserIdentity("v2-033-xlsx-v1", HeaderDictionaryVersionV1, ImportKind(kind))
	if err != nil {
		t.Fatal(err)
	}
	consumer := &recordingParsedRowConsumer{retain: true}
	result, parseErr := ParseXLSXWithKind(context.Background(), XLSXInput{Reader: bytes.NewReader(fixture), SizeBytes: int64(len(fixture))}, ImportKind(kind), XLSXParseOptions{Identity: identity, Consumer: consumer})
	return result, consumer, parseErr
}

func TestXLSXKindManifestMutationDeterminism(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("testdata", "xlsx", "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	var manifest xlsxFixtureManifest
	if err := json.Unmarshal(content, &manifest); err != nil {
		t.Fatal(err)
	}
	var entry xlsxFixtureManifestEntry
	for _, candidate := range manifest.Fixtures {
		if candidate.File == "stock_kind.xlsx" {
			entry = candidate
		}
	}
	fixture := xlsxFixtureCatalog(t)[entry.File]
	result, consumer, err := parseXLSXManifestFixture(t, fixture, entry.Kind)
	if err != nil || !xlsxKindManifestMatches(entry, fixture, result, consumer.rows) {
		t.Fatalf("baseline manifest entry did not match: %v", err)
	}
	mutations := map[string]func(*xlsxFixtureManifestEntry){
		"kind":             func(value *xlsxFixtureManifestEntry) { value.Kind = string(ImportKindFreshProduceSheet) },
		"checksum":         func(value *xlsxFixtureManifestEntry) { value.SHA256 = strings.Repeat("0", 64) },
		"row state":        func(value *xlsxFixtureManifestEntry) { value.Rows[0].RowState = RowStateStaged },
		"safe reason":      func(value *xlsxFixtureManifestEntry) { value.Rows[0].SafeReasons[0] = ErrorReasonInvalidQuantity },
		"row hash":         func(value *xlsxFixtureManifestEntry) { value.Rows[0].RowHash = "sha256:mutated" },
		"candidate digest": func(value *xlsxFixtureManifestEntry) { value.Rows[0].CandidateDigest = "sha256:mutated" },
	}
	for name, mutate := range mutations {
		t.Run(name, func(t *testing.T) {
			changed := entry
			changed.Rows = append([]csvRowOracle(nil), entry.Rows...)
			changed.Rows[0].SafeReasons = append([]ErrorReason(nil), entry.Rows[0].SafeReasons...)
			mutate(&changed)
			if xlsxKindManifestMatches(changed, fixture, result, consumer.rows) {
				t.Fatal("mutated manifest still matched")
			}
		})
	}
	mutatedBytes := append([]byte(nil), fixture...)
	mutatedBytes[len(mutatedBytes)-1] ^= 1
	if xlsxKindManifestMatches(entry, mutatedBytes, result, consumer.rows) {
		t.Fatal("mutated fixture bytes still matched")
	}
}

func xlsxKindManifestMatches(entry xlsxFixtureManifestEntry, fixture []byte, result XLSXParseResult, rows []ParsedRow) bool {
	sum := sha256.Sum256(fixture)
	if !validImportKind(ImportKind(entry.Kind)) || hex.EncodeToString(sum[:]) != entry.SHA256 ||
		result.RowCountTotal != entry.Total || result.RowCountStaged != entry.Staged || result.RowCountError != entry.Errors ||
		!reflect.DeepEqual(kindRowOracle(rows), entry.Rows) {
		return false
	}
	for _, row := range rows {
		if row.ImportKind != ImportKind(entry.Kind) {
			return false
		}
	}
	return true
}

func xlsxFixtureCatalog(t *testing.T) map[string][]byte {
	t.Helper()
	sheets := make([]xlsxFixtureSheet, 11)
	for index := range sheets {
		sheets[index] = xlsxFixtureSheet{name: "Sheet" + fixtureColumnName(index+1), rows: [][]string{{"ItemDesc"}, {"Tea"}}}
	}
	return map[string][]byte{
		"clean.xlsx":              generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc", "Rate", "Bal"}, {"Tea", "10.50", "2"}}}}}),
		"common_headers.xlsx":     generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock List", rows: [][]string{{"ItemDesc", "Rate", "Bal"}, {"Chana Dal", "75.50", "12.250"}}}}}),
		"stock_kind.xlsx":         generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc", "MRP", "Rate", "Bal"}, {"Chana Dal", "80.00", "75.50", "12.250"}}}}}),
		"fresh_produce_kind.xlsx": generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Produce", rows: [][]string{{"ItemDesc", "Rate", "Bal"}, {"Tomato", "20.00", "004.000"}}}}}),
		"hidden.xlsx":             generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc"}, {"Tea"}}}, {name: "Private", state: "hidden"}}}),
		"very_hidden.xlsx":        generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock"}, {name: "Private", state: "veryHidden"}}}),
		"formula.xlsx":            generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc", "Rate"}, {"Tea", "=1+1"}}}}}),
		"macro.xlsx":              generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock"}}, extraEntries: map[string]string{"xl/vbaProject.bin": "synthetic"}, extraContentTypes: `<Override PartName="/xl/vbaProject.bin" ContentType="application/vnd.ms-office.vbaProject"/>`}),
		"external.xlsx":           generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock"}}, extraWorkbookRels: `<Relationship Id="rId99" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/externalLink" Target="https://example.invalid/private" TargetMode="External"/>`}),
		"malformed.xlsx":          []byte("not-an-ooxml-package"),
		"no_data.xlsx":            generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc"}}}}}),
		"duplicate_headers.xlsx":  generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"Rate", " rate "}, {"10", "20"}}}}}),
		"sheet_limit.xlsx":        generatedXLSXFixture(t, xlsxFixtureSpec{sheets: sheets}),
		"cell_limit.xlsx":         generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", xml: fixtureWorksheetWithCells(1_000_001)}}}),
	}
}
