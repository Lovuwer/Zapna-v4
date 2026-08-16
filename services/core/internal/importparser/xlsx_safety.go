package importparser

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/url"
	"path"
	"strings"
	"unicode"
)

const (
	maxXLSXEntries       = 10_000
	maxXLSXExpansionRate = 4
	maxXLSXXMLBytes      = int64(16 * 1024 * 1024)
	maxXLSXXMLDepth      = 256
	minXLSXXMLTokenLimit = 100_000
)

const (
	xlsxContentWorkbook  = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"
	xlsxContentWorksheet = "application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"
	xlsxContentTable     = "application/vnd.openxmlformats-officedocument.spreadsheetml.table+xml"
	xlsxContentStyles    = "application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"
	xlsxContentStrings   = "application/vnd.openxmlformats-officedocument.spreadsheetml.sharedStrings+xml"
	xlsxContentTheme     = "application/vnd.openxmlformats-officedocument.theme+xml"
	xlsxContentCoreProps = "application/vnd.openxmlformats-package.core-properties+xml"
	xlsxContentExtProps  = "application/vnd.openxmlformats-officedocument.extended-properties+xml"
	xlsxContentDrawing   = "application/vnd.openxmlformats-officedocument.drawing+xml"
	xlsxContentPerson    = "application/vnd.ms-excel.person+xml"
)

type xlsxRelationshipKind string

const (
	xlsxRelationshipOfficeDocument xlsxRelationshipKind = "officeDocument"
	xlsxRelationshipWorksheet      xlsxRelationshipKind = "worksheet"
	xlsxRelationshipTable          xlsxRelationshipKind = "table"
	xlsxRelationshipStyles         xlsxRelationshipKind = "styles"
	xlsxRelationshipSharedStrings  xlsxRelationshipKind = "sharedStrings"
	xlsxRelationshipTheme          xlsxRelationshipKind = "theme"
	xlsxRelationshipCoreProperties xlsxRelationshipKind = "core-properties"
	xlsxRelationshipExtendedProps  xlsxRelationshipKind = "extended-properties"
	xlsxRelationshipDrawing        xlsxRelationshipKind = "drawing"
	xlsxRelationshipPerson         xlsxRelationshipKind = "person"
)

type xlsxRelationship struct {
	id             string
	typeValue      string
	target         string
	targetModeSeen bool
	kind           xlsxRelationshipKind
	resolvedTarget string
}

type xlsxSheetReference struct {
	relationshipID string
	hidden         bool
}

type xlsxPartFacts struct {
	cells           int
	formula         bool
	definedName     bool
	dde             bool
	sheetReferences []xlsxSheetReference
}

type xlsxPackageModel struct {
	parts         map[string]*zip.File
	contentTypes  map[string]string
	relationships map[string][]xlsxRelationship
	facts         map[string]*xlsxPartFacts
	worksheets    map[string]struct{}
	tables        map[string]struct{}
	inertMetadata map[string]struct{}
}

type xlsxXMLBudget struct {
	tokens int
	limit  int
}

func preflightXLSX(ctx context.Context, source []byte, limits ParserLimits) error {
	model, err := buildXLSXPackageModel(ctx, source, limits)
	if err != nil {
		return err
	}
	return model.validateActiveContent(limits)
}

func buildXLSXPackageModel(ctx context.Context, source []byte, limits ParserLimits) (xlsxPackageModel, error) {
	archive, err := zip.NewReader(bytes.NewReader(source), int64(len(source)))
	if err != nil || len(archive.File) == 0 || len(archive.File) > maxXLSXEntries || limits.MaxFileBytes <= 0 || limits.MaxCells <= 0 {
		return xlsxPackageModel{}, unsafeXLSXProblem()
	}
	model := xlsxPackageModel{
		parts:         make(map[string]*zip.File, len(archive.File)),
		contentTypes:  make(map[string]string),
		relationships: make(map[string][]xlsxRelationship),
		facts:         make(map[string]*xlsxPartFacts),
		worksheets:    make(map[string]struct{}),
		tables:        make(map[string]struct{}),
		inertMetadata: make(map[string]struct{}),
	}
	maxCompressed := uint64(limits.MaxFileBytes)                          // #nosec G115 -- positive bounded parser limit
	maxUncompressed := uint64(limits.MaxFileBytes * maxXLSXExpansionRate) // #nosec G115 -- positive 50 MiB parser limit multiplied by four
	var compressedTotal, uncompressedTotal uint64
	for _, entry := range archive.File {
		if err := ctx.Err(); err != nil {
			return xlsxPackageModel{}, err
		}
		name := entry.Name
		clean := path.Clean(name)
		key := strings.ToLower(clean)
		if invalidXLSXPartName(name, clean) {
			return xlsxPackageModel{}, unsafeXLSXProblem()
		}
		if _, duplicate := model.parts[key]; duplicate {
			return xlsxPackageModel{}, unsafeXLSXProblem()
		}
		if entry.CompressedSize64 > maxCompressed-compressedTotal || entry.UncompressedSize64 > maxUncompressed-uncompressedTotal {
			return xlsxPackageModel{}, unsafeXLSXProblem()
		}
		compressedTotal += entry.CompressedSize64
		uncompressedTotal += entry.UncompressedSize64
		if unsafeXLSXPartName(key) {
			return xlsxPackageModel{}, unsafeXLSXProblem()
		}
		model.parts[key] = entry
	}
	if _, ok := model.parts["[content_types].xml"]; !ok {
		return xlsxPackageModel{}, unsafeXLSXProblem()
	}

	budget := &xlsxXMLBudget{limit: limits.MaxCells*8 + minXLSXXMLTokenLimit}
	for name, entry := range model.parts {
		if !strings.HasSuffix(name, ".xml") && !strings.HasSuffix(name, ".rels") {
			continue
		}
		facts := &xlsxPartFacts{}
		model.facts[name] = facts
		if err := scanXLSXXMLPart(ctx, entry, budget, func(start xml.StartElement) error {
			return model.inspectStartElement(name, start, facts)
		}); err != nil {
			return xlsxPackageModel{}, err
		}
	}
	if model.contentTypes["xl/workbook.xml"] != xlsxContentWorkbook {
		return xlsxPackageModel{}, unsafeXLSXProblem()
	}
	if err := model.resolveRelationshipGraph(); err != nil {
		return xlsxPackageModel{}, err
	}
	return model, nil
}

func invalidXLSXPartName(name, clean string) bool {
	return name == "" || strings.ContainsAny(name, "\\:%") || strings.HasPrefix(name, "/") || clean != name || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") || containsControlRune(name)
}

func (model *xlsxPackageModel) inspectStartElement(part string, start xml.StartElement, facts *xlsxPartFacts) error {
	local := strings.ToLower(start.Name.Local)
	switch {
	case part == "[content_types].xml" && (local == "override" || local == "default"):
		return model.recordContentType(local, start.Attr)
	case strings.HasSuffix(part, ".rels") && local == "relationship":
		owner, ok := relationshipOwner(part)
		if !ok {
			return unsafeXLSXProblem()
		}
		relationship, err := parseXLSXRelationship(start.Attr)
		if err != nil {
			return err
		}
		model.relationships[owner] = append(model.relationships[owner], relationship)
	}
	if local == "c" {
		facts.cells++
	}
	if isXLSXFormulaElement(local) {
		facts.formula = true
	}
	if local == "definedname" {
		facts.definedName = true
	}
	if strings.Contains(local, "dde") {
		facts.dde = true
	}
	if part == "xl/workbook.xml" && local == "sheet" {
		reference, err := parseXLSXSheetReference(start.Attr)
		if err != nil {
			return err
		}
		facts.sheetReferences = append(facts.sheetReferences, reference)
	}
	return nil
}

func (model *xlsxPackageModel) recordContentType(local string, attributes []xml.Attr) error {
	values, err := exactXMLAttributes(attributes, map[string]bool{"partname": true, "contenttype": true, "extension": true})
	if err != nil || values["contenttype"] == "" || values["contenttype"] != strings.TrimSpace(values["contenttype"]) || unsafeXLSXContentType(values["contenttype"]) {
		return unsafeXLSXProblem()
	}
	if local == "default" {
		if values["extension"] == "" || values["extension"] != strings.TrimSpace(values["extension"]) {
			return unsafeXLSXProblem()
		}
		return nil
	}
	partName := values["partname"]
	if partName != strings.TrimSpace(partName) || !strings.HasPrefix(partName, "/") || invalidXLSXPartName(strings.TrimPrefix(partName, "/"), path.Clean(strings.TrimPrefix(partName, "/"))) {
		return unsafeXLSXProblem()
	}
	key := strings.ToLower(strings.TrimPrefix(partName, "/"))
	entry, exists := model.parts[key]
	if !exists || entry.Name != strings.TrimPrefix(partName, "/") {
		return unsafeXLSXProblem()
	}
	if _, duplicate := model.contentTypes[key]; duplicate {
		return unsafeXLSXProblem()
	}
	model.contentTypes[key] = values["contenttype"]
	return nil
}

func parseXLSXRelationship(attributes []xml.Attr) (xlsxRelationship, error) {
	values, err := exactXMLAttributes(attributes, map[string]bool{"id": true, "type": true, "target": true, "targetmode": true})
	if err != nil || values["id"] == "" || values["type"] == "" || values["target"] == "" || values["id"] != strings.TrimSpace(values["id"]) || values["type"] != strings.TrimSpace(values["type"]) || values["target"] != strings.TrimSpace(values["target"]) {
		return xlsxRelationship{}, unsafeXLSXProblem()
	}
	_, targetModeSeen := values["targetmode"]
	return xlsxRelationship{id: values["id"], typeValue: values["type"], target: values["target"], targetModeSeen: targetModeSeen}, nil
}

func parseXLSXSheetReference(attributes []xml.Attr) (xlsxSheetReference, error) {
	values, err := exactXMLAttributes(attributes, map[string]bool{"name": true, "sheetid": true, "id": true, "state": true})
	if err != nil || values["name"] == "" || values["sheetid"] == "" || values["id"] == "" || values["sheetid"] != strings.TrimSpace(values["sheetid"]) || values["id"] != strings.TrimSpace(values["id"]) || values["state"] != strings.TrimSpace(values["state"]) {
		return xlsxSheetReference{}, unsafeXLSXProblem()
	}
	state := strings.ToLower(strings.TrimSpace(values["state"]))
	if state != "" && state != "visible" && state != "hidden" && state != "veryhidden" {
		return xlsxSheetReference{}, unsafeXLSXProblem()
	}
	return xlsxSheetReference{relationshipID: values["id"], hidden: state == "hidden" || state == "veryhidden"}, nil
}

func exactXMLAttributes(attributes []xml.Attr, allowed map[string]bool) (map[string]string, error) {
	values := make(map[string]string, len(attributes))
	for _, attribute := range attributes {
		name := strings.ToLower(attribute.Name.Local)
		if !allowed[name] {
			return nil, unsafeXLSXProblem()
		}
		if _, duplicate := values[name]; duplicate {
			return nil, unsafeXLSXProblem()
		}
		values[name] = attribute.Value
	}
	return values, nil
}

func (model *xlsxPackageModel) resolveRelationshipGraph() error {
	for owner, relationships := range model.relationships {
		seenIDs := make(map[string]struct{}, len(relationships))
		for index := range relationships {
			relationship := &relationships[index]
			if _, duplicate := seenIDs[relationship.id]; duplicate || relationship.targetModeSeen {
				return unsafeXLSXProblem()
			}
			seenIDs[relationship.id] = struct{}{}
			kind, ok := allowedXLSXRelationshipType(relationship.typeValue)
			if !ok {
				return unsafeXLSXProblem()
			}
			resolved, err := resolveXLSXRelationshipTarget(owner, relationship.target, model.parts)
			if err != nil {
				return err
			}
			relationship.kind = kind
			relationship.resolvedTarget = resolved
			if !model.validRelationshipDestination(owner, *relationship) {
				return unsafeXLSXProblem()
			}
		}
		model.relationships[owner] = relationships
	}

	rootRelationships := model.relationships[""]
	workbookPart := ""
	for _, relationship := range rootRelationships {
		if relationship.kind == xlsxRelationshipOfficeDocument {
			if workbookPart != "" {
				return unsafeXLSXProblem()
			}
			workbookPart = relationship.resolvedTarget
		}
	}
	if workbookPart != "xl/workbook.xml" || model.contentTypes[workbookPart] != xlsxContentWorkbook {
		return unsafeXLSXProblem()
	}
	workbookFacts := model.facts[workbookPart]
	if workbookFacts == nil || workbookFacts.definedName || workbookFacts.dde || len(workbookFacts.sheetReferences) == 0 {
		return unsafeXLSXProblem()
	}
	workbookRelationships := make(map[string]xlsxRelationship)
	for _, relationship := range model.relationships[workbookPart] {
		workbookRelationships[relationship.id] = relationship
	}
	referenced := make(map[string]struct{}, len(workbookFacts.sheetReferences))
	for _, sheet := range workbookFacts.sheetReferences {
		if sheet.hidden {
			return unsafeXLSXProblem()
		}
		relationship, ok := workbookRelationships[sheet.relationshipID]
		if !ok || relationship.kind != xlsxRelationshipWorksheet || model.contentTypes[relationship.resolvedTarget] != xlsxContentWorksheet {
			return unsafeXLSXProblem()
		}
		if _, duplicate := referenced[sheet.relationshipID]; duplicate {
			return unsafeXLSXProblem()
		}
		referenced[sheet.relationshipID] = struct{}{}
		model.worksheets[relationship.resolvedTarget] = struct{}{}
	}
	for _, relationship := range model.relationships[workbookPart] {
		if relationship.kind == xlsxRelationshipWorksheet {
			if _, ok := referenced[relationship.id]; !ok {
				return unsafeXLSXProblem()
			}
		}
	}
	for worksheet := range model.worksheets {
		for _, relationship := range model.relationships[worksheet] {
			if relationship.kind == xlsxRelationshipTable {
				if model.contentTypes[relationship.resolvedTarget] != xlsxContentTable {
					return unsafeXLSXProblem()
				}
				model.tables[relationship.resolvedTarget] = struct{}{}
			}
			if relationship.kind == xlsxRelationshipDrawing {
				model.inertMetadata[relationship.resolvedTarget] = struct{}{}
			}
		}
	}
	for _, relationship := range model.relationships[workbookPart] {
		if relationship.kind == xlsxRelationshipPerson {
			model.inertMetadata[relationship.resolvedTarget] = struct{}{}
		}
	}
	return nil
}

func (model xlsxPackageModel) validateActiveContent(limits ParserLimits) error {
	cells := 0
	for worksheet := range model.worksheets {
		facts := model.facts[worksheet]
		if facts == nil || facts.formula || facts.dde {
			return unsafeXLSXProblem()
		}
		cells += facts.cells
		if cells > limits.MaxCells {
			return newCSVError(CSVErrorCellLimitExceeded, ErrorReasonCellLimitExceeded, 0, 0, 0)
		}
	}
	for table := range model.tables {
		facts := model.facts[table]
		if facts == nil || facts.formula || facts.dde {
			return unsafeXLSXProblem()
		}
	}
	for metadata := range model.inertMetadata {
		facts := model.facts[metadata]
		if facts == nil || facts.formula || facts.dde {
			return unsafeXLSXProblem()
		}
	}
	return nil
}

func resolveXLSXRelationshipTarget(owner, target string, parts map[string]*zip.File) (string, error) {
	if target == "" || strings.ContainsAny(target, "\\%") || strings.HasPrefix(target, "//") || containsControlRune(target) {
		return "", unsafeXLSXProblem()
	}
	parsed, err := url.Parse(target)
	if err != nil || parsed.IsAbs() || parsed.Scheme != "" || parsed.Host != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return "", unsafeXLSXProblem()
	}
	packageAbsolute := strings.HasPrefix(target, "/")
	cleanTarget := target
	base := ""
	if packageAbsolute {
		cleanTarget = strings.TrimPrefix(target, "/")
		if cleanTarget == "" || strings.HasPrefix(cleanTarget, "/") {
			return "", unsafeXLSXProblem()
		}
	} else if owner != "" {
		base = path.Dir(owner)
	}
	resolved := path.Clean(path.Join(base, cleanTarget))
	if resolved == "." || resolved == ".." || path.IsAbs(resolved) || strings.HasPrefix(resolved, "../") {
		return "", unsafeXLSXProblem()
	}
	key := strings.ToLower(resolved)
	entry, ok := parts[key]
	if !ok || entry.Name != resolved {
		return "", unsafeXLSXProblem()
	}
	return key, nil
}

func (model xlsxPackageModel) validRelationshipDestination(owner string, relationship xlsxRelationship) bool {
	expectedContentType := map[xlsxRelationshipKind]string{
		xlsxRelationshipOfficeDocument: xlsxContentWorkbook,
		xlsxRelationshipWorksheet:      xlsxContentWorksheet,
		xlsxRelationshipTable:          xlsxContentTable,
		xlsxRelationshipStyles:         xlsxContentStyles,
		xlsxRelationshipSharedStrings:  xlsxContentStrings,
		xlsxRelationshipTheme:          xlsxContentTheme,
		xlsxRelationshipCoreProperties: xlsxContentCoreProps,
		xlsxRelationshipExtendedProps:  xlsxContentExtProps,
		xlsxRelationshipDrawing:        xlsxContentDrawing,
		xlsxRelationshipPerson:         xlsxContentPerson,
	}[relationship.kind]
	if expectedContentType == "" || model.contentTypes[relationship.resolvedTarget] != expectedContentType {
		return false
	}
	switch relationship.kind {
	case xlsxRelationshipOfficeDocument, xlsxRelationshipCoreProperties, xlsxRelationshipExtendedProps:
		return owner == ""
	case xlsxRelationshipWorksheet, xlsxRelationshipStyles, xlsxRelationshipSharedStrings, xlsxRelationshipTheme:
		return owner == "xl/workbook.xml"
	case xlsxRelationshipTable:
		return model.contentTypes[owner] == xlsxContentWorksheet
	case xlsxRelationshipDrawing:
		return model.contentTypes[owner] == xlsxContentWorksheet
	case xlsxRelationshipPerson:
		return owner == "xl/workbook.xml"
	default:
		return false
	}
}

func isXLSXFormulaElement(localName string) bool {
	switch localName {
	case "f", "formula", "formula1", "formula2", "calculatedcolumnformula", "totalsrowformula":
		return true
	default:
		return false
	}
}

func relationshipOwner(relationshipPart string) (string, bool) {
	if relationshipPart == "_rels/.rels" {
		return "", true
	}
	directory := path.Dir(relationshipPart)
	if path.Base(directory) != "_rels" || !strings.HasSuffix(relationshipPart, ".rels") {
		return "", false
	}
	ownerBase := strings.TrimSuffix(path.Base(relationshipPart), ".rels")
	if ownerBase == "" {
		return "", false
	}
	return strings.ToLower(path.Join(path.Dir(directory), ownerBase)), true
}

func allowedXLSXRelationshipType(typeValue string) (xlsxRelationshipKind, bool) {
	allowed := map[string]xlsxRelationshipKind{
		"http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument":      xlsxRelationshipOfficeDocument,
		"http://schemas.openxmlformats.org/officeDocument/2006/relationships/worksheet":           xlsxRelationshipWorksheet,
		"http://schemas.openxmlformats.org/officeDocument/2006/relationships/table":               xlsxRelationshipTable,
		"http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles":              xlsxRelationshipStyles,
		"http://schemas.openxmlformats.org/officeDocument/2006/relationships/sharedStrings":       xlsxRelationshipSharedStrings,
		"http://schemas.openxmlformats.org/officeDocument/2006/relationships/theme":               xlsxRelationshipTheme,
		"http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties":   xlsxRelationshipCoreProperties,
		"http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties": xlsxRelationshipExtendedProps,
		"http://schemas.openxmlformats.org/officeDocument/2006/relationships/drawing":             xlsxRelationshipDrawing,
		"http://schemas.microsoft.com/office/2017/10/relationships/person":                        xlsxRelationshipPerson,
	}
	kind, ok := allowed[typeValue]
	return kind, ok
}

func scanXLSXXMLPart(ctx context.Context, entry *zip.File, budget *xlsxXMLBudget, inspect func(xml.StartElement) error) (returnErr error) {
	if entry.UncompressedSize64 > uint64(maxXLSXXMLBytes) { // #nosec G115 -- fixed positive 16 MiB limit
		return unsafeXLSXProblem()
	}
	reader, err := entry.Open()
	if err != nil {
		return unsafeXLSXProblem()
	}
	defer func() {
		if err := reader.Close(); returnErr == nil && err != nil {
			returnErr = unsafeXLSXProblem()
		}
	}()
	decoder := xml.NewDecoder(io.LimitReader(reader, maxXLSXXMLBytes+1))
	depth := 0
	for {
		token, decodeErr := decoder.Token()
		if errors.Is(decodeErr, io.EOF) {
			break
		}
		if decodeErr != nil {
			return unsafeXLSXProblem()
		}
		budget.tokens++
		if budget.tokens > budget.limit {
			return unsafeXLSXProblem()
		}
		if budget.tokens&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		switch typed := token.(type) {
		case xml.StartElement:
			depth++
			if depth > maxXLSXXMLDepth {
				return unsafeXLSXProblem()
			}
			if err := inspect(typed); err != nil {
				return err
			}
		case xml.EndElement:
			depth--
			if depth < 0 {
				return unsafeXLSXProblem()
			}
		}
	}
	if depth != 0 {
		return unsafeXLSXProblem()
	}
	return nil
}

func unsafeXLSXPartName(name string) bool {
	unsafeMarkers := []string{"vbaproject", "externallinks", "connections", "querytables", "embeddings", "oleobjects", "activex", "controls", "ddelinks", "macrosheets", "dialogsheet", "chartsheet"}
	for _, marker := range unsafeMarkers {
		if strings.Contains(name, marker) {
			return true
		}
	}
	return false
}

func unsafeXLSXContentType(contentType string) bool {
	value := strings.ToLower(contentType)
	for _, marker := range []string{"macro", "vba", "activex", "control", "external", "ole", "embedded", "query", "connection", "dde", "dialogsheet", "chartsheet", "macrosheet"} {
		if strings.Contains(value, marker) {
			return true
		}
	}
	return false
}

func containsControlRune(value string) bool {
	for _, current := range value {
		if unicode.IsControl(current) {
			return true
		}
	}
	return false
}

func unsafeXLSXProblem() error {
	return newParserProblem(ProblemUnsafeXLSXFeatures, ErrorReasonXLSXUnsafe)
}
