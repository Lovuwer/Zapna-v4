package uploads

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/xuri/excelize/v2"
	"github.com/zapna/core/internal/safecast"
)

const spreadsheetMainNamespace = "http://schemas.openxmlformats.org/spreadsheetml/2006/main"

type SheetSafetyReason string

const (
	SheetContentTypeMismatch  SheetSafetyReason = "sheet_content_type_mismatch"
	SheetArchiveUnsafe        SheetSafetyReason = "sheet_archive_unsafe"
	SheetHidden               SheetSafetyReason = "sheet_hidden"
	SheetFormula              SheetSafetyReason = "sheet_formula"
	SheetVBA                  SheetSafetyReason = "sheet_vba"
	SheetExternalRelationship SheetSafetyReason = "sheet_external_relationship"
)

type SheetSafetyResult struct {
	Safe       bool
	Reason     SheetSafetyReason
	RowsParsed int
}

func (result SheetSafetyResult) String() string {
	return fmt.Sprintf("safe=%t reason=%s rows_parsed=%d", result.Safe, result.Reason, result.RowsParsed)
}

func InspectStockSheetSafety(source io.Reader, authoritativeContentType string, kinds ...UploadKind) (SheetSafetyResult, error) {
	if source == nil {
		return SheetSafetyResult{}, ErrUploadConfiguration
	}
	kind := KindStockSheet
	if len(kinds) > 1 || len(kinds) == 1 && !isSheetKind(kinds[0]) {
		return SheetSafetyResult{}, ErrUploadConfiguration
	}
	if len(kinds) == 1 {
		kind = kinds[0]
	}
	body, err := io.ReadAll(io.LimitReader(source, MaxStockSheetBytes+1))
	if err != nil {
		return SheetSafetyResult{}, fmt.Errorf("%w: read stock sheet", ErrUploadDependency)
	}
	if int64(len(body)) > MaxStockSheetBytes {
		return unsafeSheet(SheetArchiveUnsafe), nil
	}
	switch authoritativeContentType {
	case MIMETextCSV:
		detected, validation := DetectUploadContent(bytes.NewReader(body), kind)
		if !validation.OK() || detected.ContentType != MIMETextCSV {
			return unsafeSheet(SheetContentTypeMismatch), nil
		}
		return SheetSafetyResult{Safe: true}, nil
	case MIMEXLSX:
		if !looksLikeZIP(body) {
			return unsafeSheet(SheetContentTypeMismatch), nil
		}
		return inspectXLSXSafety(body), nil
	default:
		return unsafeSheet(SheetContentTypeMismatch), nil
	}
}

func inspectXLSXSafety(body []byte) SheetSafetyResult {
	if err := validateXLSXContainer(body); err != nil {
		return unsafeSheet(SheetArchiveUnsafe)
	}
	reader, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil || len(reader.File) == 0 || len(reader.File) > xlsxMaximumEntries {
		return unsafeSheet(SheetArchiveUnsafe)
	}
	if reason := inspectActualXLSXEntries(reader.File); reason != "" {
		return unsafeSheet(reason)
	}
	workbook, err := excelize.OpenReader(bytes.NewReader(body), excelize.Options{RawCellValue: true})
	if err != nil {
		return unsafeSheet(SheetArchiveUnsafe)
	}
	defer workbook.Close()
	sheets := workbook.GetSheetList()
	if len(sheets) == 0 {
		return unsafeSheet(SheetArchiveUnsafe)
	}
	for _, sheet := range sheets {
		visible, err := workbook.GetSheetVisible(sheet)
		if err != nil {
			return unsafeSheet(SheetArchiveUnsafe)
		}
		if !visible {
			return unsafeSheet(SheetHidden)
		}
	}
	return SheetSafetyResult{Safe: true}
}

func inspectActualXLSXEntries(files []*zip.File) SheetSafetyReason {
	var totalActual uint64
	var totalCompressed uint64
	for _, file := range files {
		name, err := canonicalZIPEntryName(file.Name)
		if err != nil {
			return SheetArchiveUnsafe
		}
		if strings.EqualFold(name, "xl/vbaProject.bin") || strings.Contains(strings.ToLower(name), "vbaproject") {
			return SheetVBA
		}
		actual, err := countActualZIPEntry(file, xlsxMaximumEntryUncompressed)
		if err != nil || actual > xlsxMaximumEntryUncompressed || math.MaxUint64-totalActual < actual {
			return SheetArchiveUnsafe
		}
		totalActual += actual
		if totalActual > xlsxMaximumTotalUncompressed || math.MaxUint64-totalCompressed < file.CompressedSize64 {
			return SheetArchiveUnsafe
		}
		totalCompressed += file.CompressedSize64
	}
	if totalActual > 0 && (totalCompressed == 0 || totalActual > totalCompressed*xlsxMaximumExpansionRatio) {
		return SheetArchiveUnsafe
	}
	for _, file := range files {
		name := strings.ToLower(file.Name)
		switch {
		case strings.HasSuffix(name, ".rels"):
			if unsafe, err := xlsxRelationshipIsExternal(file); err != nil {
				return SheetArchiveUnsafe
			} else if unsafe {
				return SheetExternalRelationship
			}
		case name == "xl/calcchain.xml":
			return SheetFormula
		case strings.HasPrefix(name, "xl/") && strings.HasSuffix(name, ".xml"):
			if formula, err := xlsxXMLHasFormula(file); err != nil {
				return SheetArchiveUnsafe
			} else if formula {
				return SheetFormula
			}
		}
	}
	return ""
}

func countActualZIPEntry(file *zip.File, maximum uint64) (uint64, error) {
	reader, err := file.Open()
	if err != nil {
		return 0, err
	}
	limit, err := safecast.FromUint64[int64](maximum)
	if err != nil || limit == math.MaxInt64 {
		_ = reader.Close()
		return 0, safecast.ErrOutOfRange
	}
	count, readErr := io.Copy(io.Discard, io.LimitReader(reader, limit+1))
	closeErr := reader.Close()
	if readErr != nil {
		return 0, readErr
	}
	if closeErr != nil {
		return 0, closeErr
	}
	return safecast.FromInt64[uint64](count)
}

func xlsxRelationshipIsExternal(file *zip.File) (bool, error) {
	return inspectXLSXStartElements(file, func(element xml.StartElement) bool {
		return element.Name.Local == "Relationship" && strings.EqualFold(xmlAttribute(element, "TargetMode"), "External")
	})
}

func xlsxXMLHasFormula(file *zip.File) (bool, error) {
	return inspectXLSXStartElements(file, func(element xml.StartElement) bool {
		if formulaXMLName(element.Name.Local) {
			return true
		}
		for _, attribute := range element.Attr {
			if formulaXMLName(attribute.Name.Local) {
				return true
			}
		}
		return false
	})
}

func formulaXMLName(local string) bool {
	local = strings.ToLower(strings.TrimSpace(local))
	return local == "f" || local == "definedname" || strings.Contains(local, "formula")
}

func inspectXLSXStartElements(file *zip.File, match func(xml.StartElement) bool) (bool, error) {
	reader, err := file.Open()
	if err != nil {
		return false, err
	}
	defer reader.Close()
	decoder := xml.NewDecoder(io.LimitReader(reader, int64(xlsxMaximumEntryUncompressed)+1))
	tokens := 0
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		tokens++
		if tokens > 1_000_000 {
			return false, fmt.Errorf("XLSX safety XML token limit")
		}
		if start, ok := token.(xml.StartElement); ok && match(start) {
			return true, nil
		}
	}
}

func unsafeSheet(reason SheetSafetyReason) SheetSafetyResult {
	return SheetSafetyResult{Reason: reason}
}
