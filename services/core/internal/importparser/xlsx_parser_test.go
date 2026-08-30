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
		{name: "erp stock headers", sheet: "Stock List", rows: [][]string{{"Item Name", "Standard Selling Rate", "Opening Stock"}, {"Chana Dal", "75.50", "12.250"}}, values: map[CandidateKey]string{CandidateDisplayName: "Chana Dal", CandidateSellingPricePaise: "7550", CandidateStockQuantity: "12.250"}},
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

func TestXLSXHonorsOperatorSelectedSheetAndHeaderRow(t *testing.T) {
	fixture := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{
		{name: "Wrong", rows: [][]string{{"ItemDesc", "Rate", "Bal"}, {"Wrong tea", "10", "1"}}},
		{name: "Stock", rows: [][]string{{"report title"}, {"generated"}, {"ItemDesc", "Rate", "Bal"}, {"Chosen tea", "20", "2"}}},
	}})
	consumer := &recordingParsedRowConsumer{retain: true}
	result, err := ParseXLSX(context.Background(), XLSXInput{Reader: bytes.NewReader(fixture), SizeBytes: int64(len(fixture))}, XLSXParseOptions{
		Identity: xlsxTestIdentity(t), Consumer: consumer, SourceSheetName: "Stock", HeaderRowNumber: 3,
	})
	if err != nil || result.RowCountStaged != 1 || len(consumer.rows) != 1 {
		t.Fatalf("result=%#v rows=%#v err=%v", result, consumer.rows, err)
	}
	if consumer.rows[0].SourceSheet != "Stock" || consumer.rows[0].SourceRow != 4 || consumer.rows[0].RawValues[0] != "Chosen tea" {
		t.Fatalf("selected row=%#v", consumer.rows[0])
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

func TestXLSXFormulaAndActiveContentCannotRelocateAroundPreflight(t *testing.T) {
	worksheetRelationships := func(body string) string {
		return `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + body + `</Relationships>`
	}
	tests := map[string]xlsxFixtureSpec{
		"relocated worksheet formula": {sheets: []xlsxFixtureSheet{{name: "Stock", partName: "xl/sheets/stock.xml", relationshipTarget: "sheets/stock.xml", rows: [][]string{{"ItemDesc", "Rate"}, {"Tea", "=1+1"}}}}},
		"xlm macro sheet":             {sheets: []xlsxFixtureSheet{{name: "Stock", relationshipType: "http://schemas.openxmlformats.org/officeDocument/2006/relationships/macrosheet", rows: [][]string{{"ItemDesc"}, {"Tea"}}}}},
		"activex":                     {sheets: []xlsxFixtureSheet{{name: "Stock"}}, extraWorkbookRels: `<Relationship Id="rId99" Type="http://schemas.microsoft.com/office/2006/relationships/activeXControlBinary" Target="activeX/activeX1.bin"/>`, extraEntries: map[string]string{"xl/activeX/activeX1.bin": "synthetic"}},
		"control":                     {sheets: []xlsxFixtureSheet{{name: "Stock"}}, extraWorkbookRels: `<Relationship Id="rId99" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/control" Target="controls/control1.xml"/>`, extraEntries: map[string]string{"xl/controls/control1.xml": `<control/>`}},
		"table calculated formula": {
			sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc"}, {"Tea"}}}},
			extraEntries: map[string]string{
				"xl/worksheets/_rels/sheet1.xml.rels": worksheetRelationships(`<Relationship Id="rIdTable" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/table" Target="../tables/table1.xml"/>`),
				"xl/tables/table1.xml":                `<table xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><tableColumns><tableColumn id="1" name="Price"><calculatedColumnFormula>SyntheticSecret+1</calculatedColumnFormula></tableColumn></tableColumns></table>`,
			},
			extraContentTypes: `<Override PartName="/xl/tables/table1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.table+xml"/>`,
		},
		"defined name": {sheets: []xlsxFixtureSheet{{name: "Stock"}}, workbookExtra: `<definedNames><definedName name="SyntheticSecret">Stock!$A$1</definedName></definedNames>`},
		"dde link":     {sheets: []xlsxFixtureSheet{{name: "Stock"}}, extraWorkbookRels: `<Relationship Id="rId99" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/ddeLink" Target="ddeLinks/ddeLink1.xml"/>`, extraEntries: map[string]string{"xl/ddeLinks/ddeLink1.xml": `<ddeLink/>`}},
	}
	for name, spec := range tests {
		t.Run(name, func(t *testing.T) { assertUnsafeXLSX(t, generatedXLSXFixture(t, spec)) })
	}
}

func TestXLSXExactFormulaElementsFailInResolvedWorksheet(t *testing.T) {
	for _, element := range []string{"f", "formula", "formula1", "formula2", "calculatedColumnFormula", "totalsRowFormula"} {
		t.Run(element, func(t *testing.T) {
			xml := fixtureWorksheetXML([][]string{{"ItemDesc"}, {"Tea"}})
			xml = strings.Replace(xml, `</worksheet>`, `<conditionalFormatting><cfRule><`+element+`>SyntheticSecret</`+element+`></cfRule></conditionalFormatting></worksheet>`, 1)
			assertPreflightUnsafeXLSX(t, generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", xml: xml}}}))
		})
	}
	t.Run("non formula control", func(t *testing.T) {
		xml := fixtureWorksheetXML([][]string{{"ItemDesc"}, {"Tea"}})
		xml = strings.Replace(xml, `</worksheet>`, `<formulaValue>SyntheticSecret</formulaValue></worksheet>`, 1)
		fixture := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", xml: xml}}})
		result, _, err := parseXLSXFixture(t, fixture, DefaultParserLimits())
		if err != nil || result.RowCountStaged != 1 {
			t.Fatalf("non-formula control result=%#v err=%v", result, err)
		}
	})
}

func TestXLSXExcelizeGeneratedSafeTableUsesStandardRelativeRelationship(t *testing.T) {
	fixture := generatedExcelizeTableFixture(t)
	result, consumer, err := parseXLSXFixture(t, fixture, DefaultParserLimits())
	if err != nil || result.RowCountStaged != 1 || len(consumer.rows) != 1 || !consumer.committed || consumer.aborted {
		t.Fatalf("generated safe table result=%#v consumer=%#v err=%v", result, consumer, err)
	}
}

func TestXLSXBenignDrawingAndPersonMetadataDoesNotRejectPilotWorkbook(t *testing.T) {
	fixture := generatedXLSXFixture(t, xlsxFixtureSpec{
		sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc"}, {"Tea"}}}},
		extraEntries: map[string]string{
			"xl/worksheets/_rels/sheet1.xml.rels": `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rIdDrawing" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/drawing" Target="../drawings/drawing1.xml"/></Relationships>`,
			"xl/drawings/drawing1.xml":            `<?xml version="1.0" encoding="UTF-8"?><xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing"/>`,
			"xl/persons/person.xml":               `<?xml version="1.0" encoding="UTF-8"?><personList xmlns="http://schemas.microsoft.com/office/spreadsheetml/2018/threadedcomments"/>`,
		},
		extraContentTypes: `<Override PartName="/xl/drawings/drawing1.xml" ContentType="application/vnd.openxmlformats-officedocument.drawing+xml"/><Override PartName="/xl/persons/person.xml" ContentType="application/vnd.ms-excel.person+xml"/>`,
		extraWorkbookRels: `<Relationship Id="rIdPerson" Type="http://schemas.microsoft.com/office/2017/10/relationships/person" Target="persons/person.xml"/>`,
	})

	result, consumer, err := parseXLSXFixture(t, fixture, DefaultParserLimits())
	if err != nil || result.RowCountStaged != 1 || len(consumer.rows) != 1 || !consumer.committed || consumer.aborted {
		t.Fatalf("benign metadata result=%#v consumer=%#v err=%v", result, consumer, err)
	}
}

func TestXLSXBenignMetadataRelationshipsRemainNarrowlyBound(t *testing.T) {
	drawingEntry := map[string]string{
		"xl/drawings/drawing1.xml": `<?xml version="1.0" encoding="UTF-8"?><xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing"/>`,
	}
	personEntry := map[string]string{
		"xl/persons/person.xml": `<?xml version="1.0" encoding="UTF-8"?><personList xmlns="http://schemas.microsoft.com/office/spreadsheetml/2018/threadedcomments"/>`,
	}
	drawingContentType := `<Override PartName="/xl/drawings/drawing1.xml" ContentType="application/vnd.openxmlformats-officedocument.drawing+xml"/>`
	personContentType := `<Override PartName="/xl/persons/person.xml" ContentType="application/vnd.ms-excel.person+xml"/>`
	drawingRelationship := `<Relationship Id="rIdDrawing" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/drawing" Target="../drawings/drawing1.xml"/>`
	personRelationship := `<Relationship Id="rIdPerson" Type="http://schemas.microsoft.com/office/2017/10/relationships/person" Target="persons/person.xml"/>`

	tests := map[string]xlsxFixtureSpec{
		"drawing must originate from worksheet": {
			sheets:            []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc"}, {"Tea"}}}},
			extraEntries:      drawingEntry,
			extraContentTypes: drawingContentType,
			extraWorkbookRels: `<Relationship Id="rIdDrawing" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/drawing" Target="drawings/drawing1.xml"/>`,
		},
		"person must originate from workbook": {
			sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc"}, {"Tea"}}}},
			extraEntries: map[string]string{
				"xl/worksheets/_rels/sheet1.xml.rels": `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rIdPerson" Type="http://schemas.microsoft.com/office/2017/10/relationships/person" Target="../persons/person.xml"/></Relationships>`,
				"xl/persons/person.xml":               personEntry["xl/persons/person.xml"],
			},
			extraContentTypes: personContentType,
		},
		"drawing formula remains unsafe": {
			sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc"}, {"Tea"}}}},
			extraEntries: map[string]string{
				"xl/worksheets/_rels/sheet1.xml.rels": `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + drawingRelationship + `</Relationships>`,
				"xl/drawings/drawing1.xml":            `<xdr:wsDr xmlns:xdr="http://schemas.openxmlformats.org/drawingml/2006/spreadsheetDrawing"><formula>1+1</formula></xdr:wsDr>`,
			},
			extraContentTypes: drawingContentType,
		},
		"person DDE metadata remains unsafe": {
			sheets:            []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc"}, {"Tea"}}}},
			extraEntries:      map[string]string{"xl/persons/person.xml": `<personList><ddeValue>synthetic</ddeValue></personList>`},
			extraContentTypes: personContentType,
			extraWorkbookRels: personRelationship,
		},
		"drawing content type remains exact": {
			sheets: []xlsxFixtureSheet{{name: "Stock", rows: [][]string{{"ItemDesc"}, {"Tea"}}}},
			extraEntries: map[string]string{
				"xl/worksheets/_rels/sheet1.xml.rels": `<?xml version="1.0" encoding="UTF-8"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + drawingRelationship + `</Relationships>`,
				"xl/drawings/drawing1.xml":            drawingEntry["xl/drawings/drawing1.xml"],
			},
			extraContentTypes: `<Override PartName="/xl/drawings/drawing1.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.table+xml"/>`,
		},
	}
	for name, spec := range tests {
		t.Run(name, func(t *testing.T) {
			assertPreflightUnsafeXLSX(t, generatedXLSXFixture(t, spec))
		})
	}
}

func TestXLSXXMLLimitAndNestingDepthFailClosed(t *testing.T) {
	hugeXML := `<?xml version="1.0"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData><row><c t="inlineStr"><is><t>` + strings.Repeat("x", 16*1024*1024+1) + `</t></is></c></row></sheetData></worksheet>`
	assertUnsafeXLSX(t, generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", xml: hugeXML}}}))
	deepXML := `<?xml version="1.0"?><worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main">` + strings.Repeat(`<x>`, 300) + strings.Repeat(`</x>`, 300) + `</worksheet>`
	assertUnsafeXLSX(t, generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", xml: deepXML}}}))
}

func TestXLSXRelationshipTargetsResolveFailClosed(t *testing.T) {
	invalid := map[string]xlsxFixtureSheet{
		"external":          {name: "Stock", relationshipTarget: "https://example.invalid/sheet.xml"},
		"absolute escape":   {name: "Stock", relationshipTarget: "/../../outside.xml"},
		"scheme":            {name: "Stock", relationshipTarget: "file:worksheets/sheet1.xml"},
		"drive":             {name: "Stock", relationshipTarget: "C:/worksheets/sheet1.xml"},
		"host":              {name: "Stock", relationshipTarget: "//example.invalid/sheet.xml"},
		"unc":               {name: "Stock", relationshipTarget: `\\server\share\sheet.xml`},
		"backslash":         {name: "Stock", relationshipTarget: `worksheets\sheet1.xml`},
		"control":           {name: "Stock", relationshipTarget: "worksheets/\x01sheet.xml"},
		"query":             {name: "Stock", relationshipTarget: "worksheets/sheet1.xml?x=1"},
		"fragment":          {name: "Stock", relationshipTarget: "worksheets/sheet1.xml#x"},
		"root escape":       {name: "Stock", relationshipTarget: "../../outside.xml"},
		"missing":           {name: "Stock", relationshipTarget: "worksheets/missing.xml"},
		"target mode":       {name: "Stock", relationshipTargetMode: "Internal"},
		"external mode":     {name: "Stock", relationshipTargetMode: "External"},
		"target case":       {name: "Stock", relationshipTarget: "WORKSHEETS/sheet1.xml"},
		"target whitespace": {name: "Stock", relationshipTarget: " worksheets/sheet1.xml"},
		"type case":         {name: "Stock", relationshipType: "http://schemas.openxmlformats.org/officeDocument/2006/relationships/Worksheet"},
	}
	for name, sheet := range invalid {
		t.Run(name, func(t *testing.T) {
			assertPreflightUnsafeXLSX(t, generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{sheet}}))
		})
	}
	t.Run("duplicate id", func(t *testing.T) {
		assertPreflightUnsafeXLSX(t, generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock"}}, extraWorkbookRels: `<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet" Target="worksheets/sheet1.xml"/>`}))
	})
	t.Run("wrong destination content type", func(t *testing.T) {
		fixture := generatedXLSXFixture(t, xlsxFixtureSpec{
			sheets:            []xlsxFixtureSheet{{name: "Stock", relationshipTarget: "styles.xml"}},
			extraEntries:      map[string]string{"xl/styles.xml": `<styleSheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"/>`},
			extraContentTypes: `<Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>`,
		})
		assertPreflightUnsafeXLSX(t, fixture)
	})
	t.Run("valid relative relocated", func(t *testing.T) {
		fixture := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", partName: "xl/sheets/stock.xml", relationshipTarget: "sheets/stock.xml", rows: [][]string{{"ItemDesc"}, {"Tea"}}}}})
		result, _, err := parseXLSXFixture(t, fixture, DefaultParserLimits())
		if err != nil || result.RowCountStaged != 1 {
			t.Fatalf("valid relative result=%#v err=%v", result, err)
		}
	})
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

func TestXLSXKindTemplateAndInvalidKind(t *testing.T) {
	fixture := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Produce", rows: [][]string{{"ItemDesc", "Rate", "Bal", "Unmapped Pilot Column"}, {"Tomato", "20", "12.250", " preserve exactly "}}}}})
	identity, err := NewKindParserIdentity("v2-033-xlsx-v1", HeaderDictionaryVersionV1, ImportKindFreshProduceSheet)
	if err != nil {
		t.Fatal(err)
	}
	consumer := &recordingParsedRowConsumer{retain: true}
	_, err = ParseXLSXWithKind(context.Background(), XLSXInput{Reader: bytes.NewReader(fixture), SizeBytes: int64(len(fixture))}, ImportKindFreshProduceSheet, XLSXParseOptions{Identity: identity, Consumer: consumer})
	if err != nil || len(consumer.rows) != 1 {
		t.Fatalf("parse rows=%#v err=%v", consumer.rows, err)
	}
	row := consumer.rows[0]
	if row.MRPRequirement != MRPRequirementOptional || row.MRPCandidatePresent || row.RawValues[3] != " preserve exactly " ||
		row.RowState != RowStateParserError || len(row.FieldErrors) != 1 || row.FieldErrors[0].SafeReason() != ErrorReasonWholePackQuantityRequired {
		t.Fatalf("fresh row=%#v", row)
	}
	for _, kind := range []ImportKind{"", "unknown", "product_image", ImportKindStockSheet} {
		rejected := &recordingParsedRowConsumer{retain: true}
		_, parseErr := ParseXLSXWithKind(context.Background(), XLSXInput{Reader: bytes.NewReader(fixture), SizeBytes: int64(len(fixture))}, kind, XLSXParseOptions{Identity: identity, Consumer: rejected})
		if parseErr == nil || len(rejected.rows) != 0 || rejected.committed || rejected.aborted {
			t.Fatalf("kind=%q consumer=%#v err=%v", kind, rejected, parseErr)
		}
	}
}

func TestXLSXForgedIdentityCandidateDigestBindsKind(t *testing.T) {
	fixture := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Produce", rows: [][]string{{"ItemDesc", "Rate", "Bal"}, {"Tomato", "20", "4"}}}}})
	base, err := NewParserIdentity("v2-033-xlsx-v1", HeaderDictionaryVersionV1)
	if err != nil {
		t.Fatal(err)
	}
	parse := func(kind ImportKind, requirement MRPRequirement) ParsedRow {
		t.Helper()
		identity := base
		identity.ImportKind = kind
		identity.MRPRequirement = requirement
		consumer := &recordingParsedRowConsumer{retain: true}
		_, err := ParseXLSXWithKind(context.Background(), XLSXInput{Reader: bytes.NewReader(fixture), SizeBytes: int64(len(fixture))}, kind, XLSXParseOptions{Identity: identity, Consumer: consumer})
		if err != nil || len(consumer.rows) != 1 {
			t.Fatalf("kind=%q rows=%#v err=%v", kind, consumer.rows, err)
		}
		return consumer.rows[0]
	}
	stock := parse(ImportKindStockSheet, MRPRequirementConditional)
	fresh := parse(ImportKindFreshProduceSheet, MRPRequirementOptional)
	if stock.CandidateDigest == fresh.CandidateDigest {
		t.Fatalf("forged identity produced cross-kind candidate digest %q", stock.CandidateDigest)
	}
}

func TestXLSXRowsAlignToHeadersBeforeHashAndNormalization(t *testing.T) {
	parseRows := func(t *testing.T, rows [][]string) (*recordingParsedRowConsumer, error) {
		t.Helper()
		fixture := generatedXLSXFixture(t, xlsxFixtureSpec{sheets: []xlsxFixtureSheet{{name: "Stock", rows: rows}}})
		_, consumer, err := parseXLSXFixture(t, fixture, DefaultParserLimits())
		return consumer, err
	}
	short, err := parseRows(t, [][]string{{"ItemDesc", "Rate"}, {"Tea"}})
	if err != nil || !reflect.DeepEqual(short.rows[0].RawValues, []string{"Tea", ""}) {
		t.Fatalf("short row=%#v err=%v", short, err)
	}
	explicit, err := parseRows(t, [][]string{{"ItemDesc", "Rate"}, {"Tea", ""}})
	if err != nil || short.rows[0].RowHash != explicit.rows[0].RowHash {
		t.Fatalf("stable padded hash short=%#v explicit=%#v err=%v", short.rows, explicit.rows, err)
	}
	middle, err := parseRows(t, [][]string{{"ItemDesc", "Brand", "Bal"}, {"Tea", "", "2"}})
	if err != nil || !reflect.DeepEqual(middle.rows[0].RawValues, []string{"Tea", "", "2"}) {
		t.Fatalf("middle blank=%#v err=%v", middle, err)
	}
	blankExcess, err := parseRows(t, [][]string{{"ItemDesc", "Rate"}, {"Tea", "10", ""}})
	if err != nil || !reflect.DeepEqual(blankExcess.rows[0].RawValues, []string{"Tea", "10"}) {
		t.Fatalf("blank excess=%#v err=%v", blankExcess, err)
	}
	nonblankExcess, err := parseRows(t, [][]string{{"ItemDesc", "Rate"}, {"Tea", "10", "unexpected"}})
	if code, ok := CSVErrorCodeOf(err); !ok || code != CSVErrorParserContract || !nonblankExcess.aborted || nonblankExcess.committed {
		t.Fatalf("nonblank excess code=%q/%t consumer=%#v err=%v", code, ok, nonblankExcess, err)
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

func assertPreflightUnsafeXLSX(t *testing.T, fixture []byte) {
	t.Helper()
	if err := preflightXLSX(context.Background(), fixture, DefaultParserLimits()); !IsProblem(err, ProblemUnsafeXLSXFeatures) {
		t.Fatalf("preflight error=%v", err)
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
