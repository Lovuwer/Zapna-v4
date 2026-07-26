package uploads

import (
	"archive/zip"
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestSheetSafetyAcceptsCSVWithoutParsingStockRows(t *testing.T) {
	body := []byte("sku,qty\nopaque,\"unterminated\n")
	result, err := InspectStockSheetSafety(bytes.NewReader(body), MIMETextCSV)
	if err != nil || !result.Safe || result.Reason != "" {
		t.Fatalf("CSV safety result=%#v error=%v", result, err)
	}
	if result.RowsParsed != 0 {
		t.Fatalf("sheet safety parsed %d stock rows", result.RowsParsed)
	}
}

func TestSheetSafetyRejectsUnsafeWorkbookFeaturesWithBoundedReasons(t *testing.T) {
	for _, test := range []struct {
		name   string
		body   func(*testing.T) []byte
		reason SheetSafetyReason
	}{
		{name: "hidden sheet", body: buildHiddenSheetFixture, reason: SheetHidden},
		{name: "formula", body: buildFormulaSheetFixture, reason: SheetFormula},
		{name: "formula-bearing calc chain", body: func(t *testing.T) []byte {
			return appendXLSXTestEntries(t, buildSafeSheetFixture(t), map[string][]byte{
				"xl/calcChain.xml": []byte(`<calcChain xmlns="` + spreadsheetMainNamespace + `"><c r="A1" i="1"/></calcChain>`),
			})
		}, reason: SheetFormula},
		{name: "data validation formula", body: func(t *testing.T) []byte {
			return appendXLSXTestEntries(t, buildSafeSheetFixture(t), map[string][]byte{
				"xl/custom/data-validation.xml": []byte(`<dataValidations xmlns="` + spreadsheetMainNamespace + `"><dataValidation><formula1>1+1</formula1><formula2>2+2</formula2></dataValidation></dataValidations>`),
			})
		}, reason: SheetFormula},
		{name: "chart formula namespace", body: func(t *testing.T) []byte {
			return appendXLSXTestEntries(t, buildSafeSheetFixture(t), map[string][]byte{
				"xl/charts/chart1.xml": []byte(`<c:chartSpace xmlns:c="http://schemas.openxmlformats.org/drawingml/2006/chart"><c:f>Sheet1!$A$1</c:f></c:chartSpace>`),
			})
		}, reason: SheetFormula},
		{name: "formula attribute", body: func(t *testing.T) []byte {
			return appendXLSXTestEntries(t, buildSafeSheetFixture(t), map[string][]byte{
				"xl/pivot/calculated.xml": []byte(`<calculated formula="1+1"/>`),
			})
		}, reason: SheetFormula},
		{name: "VBA", body: func(t *testing.T) []byte {
			return appendXLSXTestEntries(t, buildSafeSheetFixture(t), map[string][]byte{"xl/vbaProject.bin": []byte("opaque macro")})
		}, reason: SheetVBA},
		{name: "external relationship", body: func(t *testing.T) []byte {
			return appendXLSXTestEntries(t, buildSafeSheetFixture(t), map[string][]byte{
				"xl/worksheets/_rels/sheet1.xml.rels": []byte(`<Relationships xmlns="` + xlsxRelationshipsNamespace + `"><Relationship Id="rIdExternal" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" Target="https://attacker.invalid/private" TargetMode="External"/></Relationships>`),
			})
		}, reason: SheetExternalRelationship},
	} {
		for _, kind := range []UploadKind{KindStockSheet, KindFreshProduceSheet} {
			t.Run(test.name+"/"+string(kind), func(t *testing.T) {
				result, err := InspectStockSheetSafety(bytes.NewReader(test.body(t)), MIMEXLSX, kind)
				if err != nil || result.Safe || result.Reason != test.reason {
					t.Fatalf("sheet safety result=%#v error=%v, want %s", result, err, test.reason)
				}
				if result.RowsParsed != 0 || bytes.Contains([]byte(result.String()), []byte("attacker.invalid")) {
					t.Fatalf("unsafe sheet result leaked source data: %s", result.String())
				}
			})
		}
	}
}

func TestSheetSafetyRejectsContainerAndDetectedTypeMismatch(t *testing.T) {
	for _, test := range []struct {
		name   string
		body   []byte
		mime   string
		reason SheetSafetyReason
	}{
		{name: "CSV declared as XLSX", body: []byte("sku,qty\na,1\n"), mime: MIMEXLSX, reason: SheetContentTypeMismatch},
		{name: "XLSX declared as CSV", body: buildSafeSheetFixture(t), mime: MIMETextCSV, reason: SheetContentTypeMismatch},
		{name: "trailing XLSX data", body: append(buildSafeSheetFixture(t), 0), mime: MIMEXLSX, reason: SheetArchiveUnsafe},
	} {
		for _, kind := range []UploadKind{KindStockSheet, KindFreshProduceSheet} {
			t.Run(test.name+"/"+string(kind), func(t *testing.T) {
				result, err := InspectStockSheetSafety(bytes.NewReader(test.body), test.mime, kind)
				if err != nil || result.Safe || result.Reason != test.reason {
					t.Fatalf("sheet safety result=%#v error=%v, want %s", result, err, test.reason)
				}
			})
		}
	}
}

func buildSafeSheetFixture(t *testing.T) []byte {
	t.Helper()
	workbook := excelize.NewFile()
	t.Cleanup(func() { _ = workbook.Close() })
	if err := workbook.SetCellValue("Sheet1", "A1", "opaque"); err != nil {
		t.Fatal(err)
	}
	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func buildHiddenSheetFixture(t *testing.T) []byte {
	t.Helper()
	workbook := excelize.NewFile()
	t.Cleanup(func() { _ = workbook.Close() })
	if _, err := workbook.NewSheet("Sheet2"); err != nil {
		t.Fatal(err)
	}
	if err := workbook.SetSheetVisible("Sheet2", false); err != nil {
		t.Fatal(err)
	}
	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func buildFormulaSheetFixture(t *testing.T) []byte {
	t.Helper()
	workbook := excelize.NewFile()
	t.Cleanup(func() { _ = workbook.Close() })
	if err := workbook.SetCellFormula("Sheet1", "A1", "1+1"); err != nil {
		t.Fatal(err)
	}
	buffer, err := workbook.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func appendXLSXTestEntries(t *testing.T, body []byte, additions map[string][]byte) []byte {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	writer := zip.NewWriter(&output)
	for _, file := range reader.File {
		entryReader, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		data := new(bytes.Buffer)
		if _, err := data.ReadFrom(entryReader); err != nil {
			_ = entryReader.Close()
			t.Fatal(err)
		}
		if err := entryReader.Close(); err != nil {
			t.Fatal(err)
		}
		header := &zip.FileHeader{Name: file.Name, Method: file.Method}
		entry, err := writer.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(data.Bytes()); err != nil {
			t.Fatal(err)
		}
	}
	for name, data := range additions {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}
