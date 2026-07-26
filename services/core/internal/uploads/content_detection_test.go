package uploads

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"strings"
	"testing"
)

func TestUploadContentDetectionAcceptsExactSupportedContainers(t *testing.T) {
	validXLSX := buildXLSXFixture(t, nil)
	validPNG := buildPNGFixture()
	validWebP := buildWebPFixture()
	validJPEG := buildJPEGFixture()
	for _, test := range []struct {
		name     string
		kind     UploadKind
		body     []byte
		wantMIME string
	}{
		{name: "csv", kind: KindStockSheet, body: []byte("\xef\xbb\xbfsku,qty\nopaque,1\n"), wantMIME: MIMETextCSV},
		{name: "xlsx", kind: KindStockSheet, body: validXLSX, wantMIME: MIMEXLSX},
		{name: "fresh csv", kind: KindFreshProduceSheet, body: []byte("\xef\xbb\xbfsku,qty\nopaque,1\n"), wantMIME: MIMETextCSV},
		{name: "fresh xlsx", kind: KindFreshProduceSheet, body: validXLSX, wantMIME: MIMEXLSX},
		{name: "jpeg", kind: KindProductImage, body: validJPEG, wantMIME: MIMEImageJPEG},
		{name: "png", kind: KindProductImage, body: validPNG, wantMIME: MIMEImagePNG},
		{name: "webp", kind: KindProductImage, body: validWebP, wantMIME: MIMEImageWebP},
	} {
		t.Run(test.name, func(t *testing.T) {
			detected, result := DetectUploadContent(bytes.NewReader(test.body), test.kind)
			if !result.OK() {
				t.Fatalf("detection failed: %#v", result.Issues)
			}
			if detected.ContentType != test.wantMIME || detected.SizeBytes != int64(len(test.body)) || len(detected.SHA256) != 64 {
				t.Fatalf("detected = %#v", detected)
			}
		})
	}
}

func TestUploadContentDetectionRejectsSpoofingPolyglotsAndTrailingData(t *testing.T) {
	pngBadCRC := buildPNGFixture()
	pngBadCRC[len(pngBadCRC)-5] ^= 0x01
	webpBadLength := buildWebPFixture()
	binary.LittleEndian.PutUint32(webpBadLength[4:8], uint32(len(webpBadLength)))
	webpEmptyExtendedImage := buildExtendedWebPFixture("VP8 ", nil)
	webpDuplicateSimpleImage := appendWebPImageChunk(buildWebPFixture(), "VP8L", []byte{0x2f, 0x00, 0x00, 0x00, 0x00})
	xlsxTrailing := append(buildXLSXFixture(t, nil), 0)
	xlsxDuplicate := buildXLSXFixtureWithDuplicate(t, "[Content_Types].xml", []byte(validContentTypesXML))
	xlsxBomb := buildXLSXFixture(t, map[string][]byte{
		"xl/padding.bin": bytes.Repeat([]byte{0}, 1<<20),
	})
	for _, test := range []struct {
		name string
		kind UploadKind
		body []byte
	}{
		{name: "csv nul", kind: KindStockSheet, body: []byte("sku\x00,qty\n")},
		{name: "csv image signature", kind: KindStockSheet, body: buildPNGFixture()},
		{name: "csv embedded zip local header", kind: KindStockSheet, body: []byte("sku,qty\nopaque,1\nPK\x03\x04archive")},
		{name: "csv suffixed zip directory", kind: KindStockSheet, body: []byte("sku,qty\nopaque,1\nPK\x05\x06")},
		{name: "csv embedded webp header", kind: KindStockSheet, body: []byte("sku,qty\nRIFF1234WEBP,1\n")},
		{name: "jpeg trailing", kind: KindProductImage, body: append(buildJPEGFixture(), 0)},
		{name: "png bad crc", kind: KindProductImage, body: pngBadCRC},
		{name: "webp conflicting length", kind: KindProductImage, body: webpBadLength},
		{name: "webp empty extended image chunk", kind: KindProductImage, body: webpEmptyExtendedImage},
		{name: "webp duplicate simple image chunk", kind: KindProductImage, body: webpDuplicateSimpleImage},
		{name: "xlsx trailing", kind: KindStockSheet, body: xlsxTrailing},
		{name: "xlsx duplicate normalized entry", kind: KindStockSheet, body: xlsxDuplicate},
		{name: "xlsx expansion ratio", kind: KindStockSheet, body: xlsxBomb},
		{name: "fake zip", kind: KindStockSheet, body: []byte("PK\x03\x04not-a-zip")},
		{name: "fresh csv nul", kind: KindFreshProduceSheet, body: []byte("sku\x00,qty\n")},
		{name: "fresh csv image signature", kind: KindFreshProduceSheet, body: buildPNGFixture()},
		{name: "fresh csv embedded zip local header", kind: KindFreshProduceSheet, body: []byte("sku,qty\nopaque,1\nPK\x03\x04archive")},
		{name: "fresh csv suffixed zip directory", kind: KindFreshProduceSheet, body: []byte("sku,qty\nopaque,1\nPK\x05\x06")},
		{name: "fresh csv embedded webp header", kind: KindFreshProduceSheet, body: []byte("sku,qty\nRIFF1234WEBP,1\n")},
		{name: "fresh xlsx trailing", kind: KindFreshProduceSheet, body: xlsxTrailing},
		{name: "fresh xlsx duplicate normalized entry", kind: KindFreshProduceSheet, body: xlsxDuplicate},
		{name: "fresh xlsx expansion ratio", kind: KindFreshProduceSheet, body: xlsxBomb},
		{name: "fresh fake zip", kind: KindFreshProduceSheet, body: []byte("PK\x03\x04not-a-zip")},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, result := DetectUploadContent(bytes.NewReader(test.body), test.kind)
			if result.OK() {
				t.Fatal("malformed container was accepted")
			}
			if result.Issues[0].ProblemCode != ProblemContentTypeNotAllowed {
				t.Fatalf("problem = %#v", result.Issues)
			}
		})
	}
}

func TestUploadContentDetectionAcceptsCSVWithUnrelatedRIFFAndWEBPText(t *testing.T) {
	body := []byte("sku,description\n1,RIFF inventory text then unrelated WEBP label\n")
	detected, result := DetectUploadContent(bytes.NewReader(body), KindStockSheet)
	if !result.OK() || detected.ContentType != MIMETextCSV {
		t.Fatalf("detected=%#v issues=%#v", detected, result.Issues)
	}
}

func TestUploadContentDetectionRejectsKindLimitBeforeParsing(t *testing.T) {
	body := bytes.Repeat([]byte{'a'}, int(MaxProductImageBytes)+1)
	_, result := DetectUploadContent(bytes.NewReader(body), KindProductImage)
	if result.OK() || result.Issues[0].ProblemCode != ProblemSizeLimitExceeded {
		t.Fatalf("oversize result = %#v", result.Issues)
	}
}

const validContentTypesXML = `<?xml version="1.0" encoding="UTF-8"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/>
</Types>`

const validRootRelationshipsXML = `<?xml version="1.0" encoding="UTF-8"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="xl/workbook.xml"/>
</Relationships>`

func buildXLSXFixture(t *testing.T, additions map[string][]byte) []byte {
	t.Helper()
	entries := buildXLSXFixtureEntries()
	replaced := make(map[string]bool, len(additions))
	for index := range entries {
		if body, ok := additions[entries[index].name]; ok {
			entries[index].body = body
			replaced[entries[index].name] = true
		}
	}
	for name, body := range additions {
		if replaced[name] {
			continue
		}
		entries = append(entries, struct {
			name string
			body []byte
		}{name: name, body: body})
	}
	return buildXLSXEntries(t, entries)
}

func buildXLSXFixtureWithDuplicate(t *testing.T, name string, body []byte) []byte {
	t.Helper()
	base := buildXLSXFixtureEntries()
	base = append(base, struct {
		name string
		body []byte
	}{name: name, body: body})
	return buildXLSXEntries(t, base)
}

func buildXLSXFixtureEntries() []struct {
	name string
	body []byte
} {
	return []struct {
		name string
		body []byte
	}{
		{name: "[Content_Types].xml", body: []byte(validContentTypesXML)},
		{name: "_rels/.rels", body: []byte(validRootRelationshipsXML)},
		{name: "xl/workbook.xml", body: []byte(`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"/>`)},
	}
}

func buildXLSXEntries(t *testing.T, entries []struct {
	name string
	body []byte
}) []byte {
	t.Helper()
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, entry := range entries {
		file, err := writer.Create(entry.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(entry.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func buildXLSXFixtureWithStoredContentTypes(t *testing.T, contentTypes []byte) []byte {
	t.Helper()
	entries := buildXLSXFixtureEntries()
	entries[0].body = contentTypes
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	for _, entry := range entries {
		header := &zip.FileHeader{Name: entry.name, Method: zip.Deflate}
		if entry.name == "[Content_Types].xml" {
			header.Method = zip.Store
		}
		file, err := writer.CreateHeader(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write(entry.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func buildJPEGFixture() []byte {
	return []byte{
		0xff, 0xd8,
		0xff, 0xe0, 0x00, 0x04, 'J', 'F',
		0xff, 0xda, 0x00, 0x08, 0x01, 0x01, 0x00, 0x00, 0x3f, 0x00,
		0x11, 0x22, 0xff, 0x00, 0x33,
		0xff, 0xd9,
	}
}

func buildPNGFixture() []byte {
	var buffer bytes.Buffer
	buffer.Write([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	writePNGChunk(&buffer, "IHDR", []byte{
		0, 0, 0, 1, 0, 0, 0, 1,
		8, 6, 0, 0, 0,
	})
	writePNGChunk(&buffer, "IDAT", []byte{0x78, 0x9c, 0x63, 0x00, 0x00, 0x00, 0x01, 0x00, 0x01})
	writePNGChunk(&buffer, "IEND", nil)
	return buffer.Bytes()
}

func writePNGChunk(buffer *bytes.Buffer, chunkType string, data []byte) {
	_ = binary.Write(buffer, binary.BigEndian, uint32(len(data)))
	buffer.WriteString(chunkType)
	buffer.Write(data)
	crc := crc32.NewIEEE()
	_, _ = crc.Write([]byte(chunkType))
	_, _ = crc.Write(data)
	_ = binary.Write(buffer, binary.BigEndian, crc.Sum32())
}

func buildWebPFixture() []byte {
	payload := []byte{0x2f, 0x00, 0x00, 0x00, 0x00}
	var buffer bytes.Buffer
	buffer.WriteString("RIFF")
	_ = binary.Write(&buffer, binary.LittleEndian, uint32(4+8+len(payload)+1))
	buffer.WriteString("WEBP")
	buffer.WriteString("VP8L")
	_ = binary.Write(&buffer, binary.LittleEndian, uint32(len(payload)))
	buffer.Write(payload)
	buffer.WriteByte(0)
	return buffer.Bytes()
}

func appendWebPImageChunk(container []byte, chunkType string, payload []byte) []byte {
	result := append([]byte(nil), container...)
	var chunk bytes.Buffer
	chunk.WriteString(chunkType)
	_ = binary.Write(&chunk, binary.LittleEndian, uint32(len(payload)))
	chunk.Write(payload)
	if len(payload)%2 == 1 {
		chunk.WriteByte(0)
	}
	result = append(result, chunk.Bytes()...)
	binary.LittleEndian.PutUint32(result[4:8], uint32(len(result)-8))
	return result
}

func buildExtendedWebPFixture(imageChunk string, imagePayload []byte) []byte {
	var chunks bytes.Buffer
	chunks.WriteString("VP8X")
	_ = binary.Write(&chunks, binary.LittleEndian, uint32(10))
	chunks.Write(make([]byte, 10))
	chunks.WriteString(imageChunk)
	_ = binary.Write(&chunks, binary.LittleEndian, uint32(len(imagePayload)))
	chunks.Write(imagePayload)
	if len(imagePayload)%2 == 1 {
		chunks.WriteByte(0)
	}

	var container bytes.Buffer
	container.WriteString("RIFF")
	_ = binary.Write(&container, binary.LittleEndian, uint32(4+chunks.Len()))
	container.WriteString("WEBP")
	container.Write(chunks.Bytes())
	return container.Bytes()
}

func TestStrictXLSXMetadataXMLRejectsDirectiveAndWrongWorkbookTarget(t *testing.T) {
	for name, additions := range map[string]map[string][]byte{
		"directive": {
			"[Content_Types].xml": []byte(strings.Replace(validContentTypesXML, "<Types", "<!DOCTYPE Types><Types", 1)),
		},
		"wrong target": {
			"_rels/.rels": []byte(strings.Replace(validRootRelationshipsXML, "xl/workbook.xml", "xl/other.xml", 1)),
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, result := DetectUploadContent(bytes.NewReader(buildXLSXFixture(t, additions)), KindStockSheet)
			if result.OK() {
				t.Fatal("unsafe XLSX metadata XML was accepted")
			}
		})
	}
}

func TestStrictXLSXMetadataRejectsWrapperRootsAndAlternateOfficeMainParts(t *testing.T) {
	wordMain := "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"
	for name, additions := range map[string]map[string][]byte{
		"wrapped content types root": {
			"[Content_Types].xml": []byte(`<Wrapper xmlns="urn:attacker"><Types xmlns="` + xlsxContentTypesNamespace + `"><Override PartName="/xl/workbook.xml" ContentType="` + xlsxWorkbookContentType + `"/></Types></Wrapper>`),
		},
		"wrapped relationships root": {
			"_rels/.rels": []byte(`<Wrapper xmlns="urn:attacker"><Relationships xmlns="` + xlsxRelationshipsNamespace + `"><Relationship Id="rId1" Type="` + xlsxOfficeDocumentRelationship + `" Target="xl/workbook.xml"/></Relationships></Wrapper>`),
		},
		"word main part injection": {
			"[Content_Types].xml": []byte(`<Types xmlns="` + xlsxContentTypesNamespace + `"><Override PartName="/xl/workbook.xml" ContentType="` + xlsxWorkbookContentType + `"/><Override PartName="/word/document.xml" ContentType="` + wordMain + `"/></Types>`),
			"word/document.xml":   []byte(`<document xmlns="http://schemas.openxmlformats.org/wordprocessingml/2006/main"/>`),
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, result := DetectUploadContent(bytes.NewReader(buildXLSXFixture(t, additions)), KindStockSheet)
			if result.OK() {
				t.Fatal("hybrid or wrapped XLSX metadata was accepted")
			}
		})
	}
}

func TestStrictXLSXMetadataRejectsInjectedXLSBMainPart(t *testing.T) {
	body := buildXLSXFixture(t, map[string][]byte{
		"[Content_Types].xml": []byte(`<Types xmlns="` + xlsxContentTypesNamespace + `"><Override PartName="/xl/workbook.xml" ContentType="` + xlsxWorkbookContentType + `"/><Override PartName="/xl/workbook.bin" ContentType="application/vnd.ms-excel.sheet.binary.macroEnabled.main"/></Types>`),
		"xl/workbook.bin":     []byte("opaque-xlsb-main-part"),
	})
	if _, result := DetectUploadContent(bytes.NewReader(body), KindStockSheet); result.OK() {
		t.Fatal("XLSX with injected XLSB main part was accepted")
	}
}

func TestStrictXLSXMetadataRejectsDefaultMappedXLSBMainPart(t *testing.T) {
	for name, contentType := range map[string]string{
		"canonical lowercase": "application/vnd.ms-excel.sheet.binary.macroEnabled.main",
		"uppercase tokens":    "APPLICATION/VND.MS-EXCEL.SHEET.BINARY.MACROENABLED.MAIN",
		"media parameter":     "application/vnd.ms-excel.sheet.binary.macroEnabled.main; profile=alternate",
	} {
		t.Run(name, func(t *testing.T) {
			body := buildXLSXFixture(t, map[string][]byte{
				"[Content_Types].xml": []byte(`<Types xmlns="` + xlsxContentTypesNamespace + `"><Default Extension="bin" ContentType="` + contentType + `"/><Override PartName="/xl/workbook.xml" ContentType="` + xlsxWorkbookContentType + `"/></Types>`),
				"xl/workbook.bin":     []byte("opaque-xlsb-main-part"),
			})
			if _, result := DetectUploadContent(bytes.NewReader(body), KindStockSheet); result.OK() {
				t.Fatal("XLSX with default-mapped XLSB main part was accepted")
			}
		})
	}
}

func TestStrictXLSXContainerRejectsLocalCentralFlagMismatch(t *testing.T) {
	body := buildXLSXFixture(t, nil)
	mutated := append([]byte(nil), body...)
	flags := binary.LittleEndian.Uint16(mutated[6:8])
	binary.LittleEndian.PutUint16(mutated[6:8], flags^0x0800)
	if _, result := DetectUploadContent(bytes.NewReader(mutated), KindStockSheet); result.OK() {
		t.Fatal("XLSX with inconsistent local and central flags was accepted")
	}
}

func TestStrictXLSXContainerRejectsEntryAndXMLResourceExhaustion(t *testing.T) {
	t.Run("more than 4096 entries", func(t *testing.T) {
		additions := make(map[string][]byte, xlsxMaximumEntries)
		for index := 0; index < xlsxMaximumEntries; index++ {
			additions[fmt.Sprintf("xl/padding/%04d.bin", index)] = nil
		}
		_, result := DetectUploadContent(bytes.NewReader(buildXLSXFixture(t, additions)), KindStockSheet)
		if result.OK() {
			t.Fatal("XLSX entry-count overflow was accepted")
		}
	})

	deep := strings.Repeat("<Level>", xlsxMetadataXMLMaximumDepth+1) +
		`<Override PartName="/xl/workbook.xml" ContentType="` + xlsxWorkbookContentType + `"/>` +
		strings.Repeat("</Level>", xlsxMetadataXMLMaximumDepth+1)
	attributes := strings.Repeat(` a="x"`, xlsxMetadataXMLMaximumAttributes+1)
	largeValue := strings.Repeat("x", xlsxMetadataXMLMaximumValueBytes+1)
	manyTokens := strings.Repeat(`<Default Extension="x" ContentType="x"/>`, xlsxMetadataXMLMaximumTokens/2+1)
	for _, test := range []struct {
		name                 string
		xml                  string
		storeContentTypes    bool
		wantContainerFailure string
	}{
		{name: "decompression bytes", xml: `<Types xmlns="` + xlsxContentTypesNamespace + `">` + strings.Repeat(" ", int(xlsxMetadataXMLLimit)+1) + `</Types>`, storeContentTypes: true, wantContainerFailure: "XLSX metadata XML byte limit"},
		{name: "depth", xml: `<Types xmlns="` + xlsxContentTypesNamespace + `">` + deep + `</Types>`},
		{name: "attributes", xml: `<Types xmlns="` + xlsxContentTypesNamespace + `"` + attributes + `></Types>`},
		{name: "attribute value", xml: `<Types xmlns="` + xlsxContentTypesNamespace + `"><Override PartName="/xl/workbook.xml" ContentType="` + largeValue + `"/></Types>`},
		{name: "tokens", xml: `<Types xmlns="` + xlsxContentTypesNamespace + `">` + manyTokens + `</Types>`, storeContentTypes: true, wantContainerFailure: "XLSX metadata XML token limit"},
		{name: "trailing XML", xml: validContentTypesXML + `<Types xmlns="` + xlsxContentTypesNamespace + `"/>`},
	} {
		t.Run(test.name, func(t *testing.T) {
			body := buildXLSXFixture(t, map[string][]byte{"[Content_Types].xml": []byte(test.xml)})
			if test.storeContentTypes {
				body = buildXLSXFixtureWithStoredContentTypes(t, []byte(test.xml))
			}
			if test.wantContainerFailure != "" {
				err := validateXLSXContainer(body)
				if err == nil || err.Error() != test.wantContainerFailure {
					t.Fatalf("container failure = %v, want %q", err, test.wantContainerFailure)
				}
			}
			_, result := DetectUploadContent(bytes.NewReader(body), KindStockSheet)
			if result.OK() {
				t.Fatal("unsafe XLSX metadata resource profile was accepted")
			}
		})
	}
}
