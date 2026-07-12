package importparser

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"path"
	"strings"
	"unicode"
)

const (
	maxXLSXEntries       = 10_000
	maxXLSXExpansionRate = 4
	minXLSXXMLTokenLimit = 100_000
)

func preflightXLSX(ctx context.Context, source []byte, limits ParserLimits) error {
	archive, err := zip.NewReader(bytes.NewReader(source), int64(len(source)))
	if err != nil {
		return unsafeXLSXProblem()
	}
	if len(archive.File) == 0 || len(archive.File) > maxXLSXEntries {
		return unsafeXLSXProblem()
	}
	seen := make(map[string]struct{}, len(archive.File))
	var compressedTotal, uncompressedTotal uint64
	contentTypesFound := false
	workbookFound := false
	cells := 0
	tokens := 0
	tokenLimit := limits.MaxCells*8 + minXLSXXMLTokenLimit
	maxUncompressed := uint64(limits.MaxFileBytes * maxXLSXExpansionRate) // #nosec G115 -- positive 50 MiB parser limit multiplied by four cannot overflow uint64
	maxCompressed := uint64(limits.MaxFileBytes)                          // #nosec G115 -- limits.MaxFileBytes is a positive bounded parser limit
	for _, entry := range archive.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		name := entry.Name
		clean := path.Clean(name)
		key := strings.ToLower(clean)
		if name == "" || strings.ContainsAny(name, "\\:%") || strings.HasPrefix(name, "/") || clean != name || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || containsControlRune(name) {
			return unsafeXLSXProblem()
		}
		if _, duplicate := seen[key]; duplicate {
			return unsafeXLSXProblem()
		}
		seen[key] = struct{}{}
		if entry.CompressedSize64 > maxCompressed-compressedTotal || entry.UncompressedSize64 > maxUncompressed-uncompressedTotal {
			return unsafeXLSXProblem()
		}
		compressedTotal += entry.CompressedSize64
		uncompressedTotal += entry.UncompressedSize64
		if unsafeXLSXPartName(key) {
			return unsafeXLSXProblem()
		}
		if key == "[content_types].xml" {
			contentTypesFound = true
		}
		if key == "xl/workbook.xml" {
			workbookFound = true
		}
		if !strings.HasSuffix(key, ".xml") && !strings.HasSuffix(key, ".rels") {
			continue
		}
		reader, err := entry.Open()
		if err != nil {
			return unsafeXLSXProblem()
		}
		decoder := xml.NewDecoder(io.LimitReader(reader, int64(entry.UncompressedSize64)+1)) // #nosec G115 -- aggregate entry size was bounded below MaxInt64 above
		for {
			token, decodeErr := decoder.Token()
			if errors.Is(decodeErr, io.EOF) {
				break
			}
			if decodeErr != nil {
				return closeXLSXEntry(reader, unsafeXLSXProblem())
			}
			tokens++
			if tokens > tokenLimit {
				return closeXLSXEntry(reader, unsafeXLSXProblem())
			}
			if tokens&4095 == 0 {
				if err := ctx.Err(); err != nil {
					return closeXLSXEntry(reader, err)
				}
			}
			start, ok := token.(xml.StartElement)
			if !ok {
				continue
			}
			local := strings.ToLower(start.Name.Local)
			if strings.HasPrefix(key, "xl/worksheets/") {
				if local == "f" {
					return closeXLSXEntry(reader, unsafeXLSXProblem())
				}
				if local == "c" {
					cells++
					if cells > limits.MaxCells {
						return closeXLSXEntry(reader, newCSVError(CSVErrorCellLimitExceeded, ErrorReasonCellLimitExceeded, 0, 0, 0))
					}
				}
			}
			if key == "xl/workbook.xml" && local == "sheet" && attributeIsUnsafeSheetState(start.Attr) {
				return closeXLSXEntry(reader, unsafeXLSXProblem())
			}
			if key == "[content_types].xml" && contentTypeIsUnsafe(start.Attr) {
				return closeXLSXEntry(reader, unsafeXLSXProblem())
			}
			if strings.HasSuffix(key, ".rels") && relationshipIsUnsafe(start.Attr) {
				return closeXLSXEntry(reader, unsafeXLSXProblem())
			}
		}
		if err := reader.Close(); err != nil {
			return unsafeXLSXProblem()
		}
	}
	if !contentTypesFound || !workbookFound {
		return unsafeXLSXProblem()
	}
	return nil
}

func closeXLSXEntry(reader io.Closer, result error) error {
	if err := reader.Close(); err != nil && result == nil {
		return unsafeXLSXProblem()
	}
	return result
}

func containsControlRune(value string) bool {
	for _, current := range value {
		if unicode.IsControl(current) {
			return true
		}
	}
	return false
}

func unsafeXLSXPartName(name string) bool {
	return strings.Contains(name, "vbaproject") || strings.Contains(name, "/externallinks/") ||
		strings.Contains(name, "/connections") || strings.Contains(name, "/querytables/") ||
		strings.Contains(name, "/embeddings/") || strings.Contains(name, "/oleobjects/")
}

func attributeIsUnsafeSheetState(attributes []xml.Attr) bool {
	for _, attribute := range attributes {
		if strings.EqualFold(attribute.Name.Local, "state") {
			state := strings.ToLower(strings.TrimSpace(attribute.Value))
			return state == "hidden" || state == "veryhidden"
		}
	}
	return false
}

func contentTypeIsUnsafe(attributes []xml.Attr) bool {
	for _, attribute := range attributes {
		value := strings.ToLower(attribute.Value)
		if strings.Contains(value, "macroenabled") || strings.Contains(value, "vba") || strings.Contains(value, "oleobject") {
			return true
		}
	}
	return false
}

func relationshipIsUnsafe(attributes []xml.Attr) bool {
	for _, attribute := range attributes {
		value := strings.ToLower(strings.TrimSpace(attribute.Value))
		if strings.EqualFold(attribute.Name.Local, "TargetMode") && value == "external" {
			return true
		}
		if strings.EqualFold(attribute.Name.Local, "Type") && (strings.Contains(value, "externallink") || strings.Contains(value, "connections") || strings.Contains(value, "oleobject") || strings.Contains(value, "package")) {
			return true
		}
	}
	return false
}

func unsafeXLSXProblem() error {
	return newParserProblem(ProblemUnsafeXLSXFeatures, ErrorReasonXLSXUnsafe)
}
