package uploads

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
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
	xlsxTrailing := append(buildXLSXFixture(t, nil), 0)
	xlsxDuplicate := buildXLSXFixture(t, map[string][]byte{
		"[Content_Types].xml": []byte(validContentTypesXML),
	})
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
		{name: "jpeg trailing", kind: KindProductImage, body: append(buildJPEGFixture(), 0)},
		{name: "png bad crc", kind: KindProductImage, body: pngBadCRC},
		{name: "webp conflicting length", kind: KindProductImage, body: webpBadLength},
		{name: "xlsx trailing", kind: KindStockSheet, body: xlsxTrailing},
		{name: "xlsx duplicate normalized entry", kind: KindStockSheet, body: xlsxDuplicate},
		{name: "xlsx expansion ratio", kind: KindStockSheet, body: xlsxBomb},
		{name: "fake zip", kind: KindStockSheet, body: []byte("PK\x03\x04not-a-zip")},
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
	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)
	entries := []struct {
		name string
		body []byte
	}{
		{name: "[Content_Types].xml", body: []byte(validContentTypesXML)},
		{name: "_rels/.rels", body: []byte(validRootRelationshipsXML)},
		{name: "xl/workbook.xml", body: []byte(`<workbook xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"/>`)},
	}
	for name, body := range additions {
		entries = append(entries, struct {
			name string
			body []byte
		}{name: name, body: body})
	}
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
