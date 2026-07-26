package uploads

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"hash/crc32"
	"io"
	"math"
	"mime"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/zapna/core/internal/safecast"
)

const (
	xlsxMaximumEntries               = 4096
	xlsxMaximumEntryUncompressed     = uint64(32 * 1024 * 1024)
	xlsxMaximumTotalUncompressed     = uint64(128 * 1024 * 1024)
	xlsxMaximumExpansionRatio        = uint64(20)
	xlsxMetadataXMLLimit             = int64(1024 * 1024)
	xlsxMetadataXMLMaximumTokens     = 16_384
	xlsxMetadataXMLMaximumDepth      = 16
	xlsxMetadataXMLMaximumAttributes = 32
	xlsxMetadataXMLMaximumValueBytes = 8 * 1024
)

const (
	xlsxContentTypesNamespace      = "http://schemas.openxmlformats.org/package/2006/content-types"
	xlsxRelationshipsNamespace     = "http://schemas.openxmlformats.org/package/2006/relationships"
	xlsxWorkbookContentType        = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"
	xlsxOfficeDocumentRelationship = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"
)

type DetectedUploadContent struct {
	ContentType string
	SizeBytes   int64
	SHA256      string
}

func DetectUploadContent(reader io.Reader, kind UploadKind) (DetectedUploadContent, ValidationResult) {
	policy, ok := policyForKind(kind)
	if !ok || reader == nil {
		return DetectedUploadContent{}, invalid(ProblemContentTypeNotAllowed, "content", "unsupported_kind_or_content")
	}
	body, err := io.ReadAll(io.LimitReader(reader, policy.maxBytes+1))
	if err != nil {
		return DetectedUploadContent{}, invalid(ProblemInternal, "content", "content_read_failed")
	}
	if int64(len(body)) > policy.maxBytes {
		return DetectedUploadContent{}, invalid(ProblemSizeLimitExceeded, "content", "size_limit_exceeded")
	}
	if len(body) == 0 {
		return DetectedUploadContent{}, invalid(ProblemContentTypeNotAllowed, "content", "empty_content")
	}

	contentType := ""
	switch kind {
	case KindStockSheet, KindFreshProduceSheet:
		switch {
		case looksLikeZIP(body):
			if err := validateXLSXContainer(body); err == nil {
				contentType = MIMEXLSX
			}
		case validCSVContainer(body):
			contentType = MIMETextCSV
		}
	case KindProductImage:
		switch {
		case looksLikeJPEG(body) && validateJPEGContainer(body):
			contentType = MIMEImageJPEG
		case looksLikePNG(body) && validatePNGContainer(body):
			contentType = MIMEImagePNG
		case looksLikeWebP(body) && validateWebPContainer(body):
			contentType = MIMEImageWebP
		}
	}
	if contentType == "" {
		return DetectedUploadContent{}, invalid(ProblemContentTypeNotAllowed, "content", "invalid_or_ambiguous_container")
	}
	digest := sha256.Sum256(body)
	return DetectedUploadContent{
		ContentType: contentType,
		SizeBytes:   int64(len(body)),
		SHA256:      hex.EncodeToString(digest[:]),
	}, validResult()
}

func validCSVContainer(body []byte) bool {
	if hasConflictingBinarySignature(body) {
		return false
	}
	if bytes.HasPrefix(body, []byte{0xef, 0xbb, 0xbf}) {
		body = body[3:]
	}
	return len(body) > 0 && utf8.Valid(body) && !bytes.ContainsRune(body, '\x00')
}

func hasConflictingBinarySignature(body []byte) bool {
	return bytes.Contains(body, []byte{'P', 'K', 0x03, 0x04}) ||
		bytes.Contains(body, []byte{'P', 'K', 0x05, 0x06}) ||
		bytes.Contains(body, []byte{'P', 'K', 0x07, 0x08}) ||
		bytes.Contains(body, []byte{0xff, 0xd8}) ||
		bytes.Contains(body, []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}) ||
		containsWebPSignature(body)
}

func containsWebPSignature(body []byte) bool {
	for offset := 0; offset+12 <= len(body); {
		relative := bytes.Index(body[offset:], []byte("RIFF"))
		if relative < 0 {
			return false
		}
		candidate := offset + relative
		if candidate+12 <= len(body) && bytes.Equal(body[candidate+8:candidate+12], []byte("WEBP")) {
			return true
		}
		offset = candidate + 4
	}
	return false
}

func looksLikeZIP(body []byte) bool {
	return len(body) >= 4 && bytes.Equal(body[:4], []byte{'P', 'K', 0x03, 0x04})
}

func looksLikeJPEG(body []byte) bool {
	return len(body) >= 4 && body[0] == 0xff && body[1] == 0xd8
}

func validateJPEGContainer(body []byte) bool {
	position := 2
	sawScan := false
	for position < len(body) {
		if body[position] != 0xff {
			return false
		}
		markerStart := position
		for position < len(body) && body[position] == 0xff {
			position++
		}
		if position >= len(body) {
			return false
		}
		marker := body[position]
		position++
		switch {
		case marker == 0xd9:
			return sawScan && position == len(body)
		case marker == 0xd8 || marker == 0x00:
			return false
		case marker >= 0xd0 && marker <= 0xd7:
			if !sawScan {
				return false
			}
			continue
		case marker == 0x01:
			continue
		}
		if position+2 > len(body) {
			return false
		}
		segmentLength := int(binary.BigEndian.Uint16(body[position : position+2]))
		if segmentLength < 2 || position+segmentLength > len(body) {
			return false
		}
		position += segmentLength
		if marker != 0xda {
			continue
		}
		sawScan = true
		for position < len(body) {
			if body[position] != 0xff {
				position++
				continue
			}
			candidateStart := position
			for position < len(body) && body[position] == 0xff {
				position++
			}
			if position >= len(body) {
				return false
			}
			candidate := body[position]
			if candidate == 0x00 || (candidate >= 0xd0 && candidate <= 0xd7) {
				position++
				continue
			}
			position = candidateStart
			break
		}
		if position == markerStart {
			return false
		}
	}
	return false
}

func looksLikePNG(body []byte) bool {
	return len(body) >= 8 && bytes.Equal(body[:8], []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
}

func validatePNGContainer(body []byte) bool {
	if !looksLikePNG(body) {
		return false
	}
	position := 8
	chunkIndex := 0
	sawIDAT := false
	for position < len(body) {
		if position+12 > len(body) {
			return false
		}
		length := uint64(binary.BigEndian.Uint32(body[position : position+4]))
		if length > uint64(len(body)) || uint64(position)+12+length > uint64(len(body)) {
			return false
		}
		chunkType := body[position+4 : position+8]
		for _, value := range chunkType {
			if (value < 'A' || value > 'Z') && (value < 'a' || value > 'z') {
				return false
			}
		}
		dataStart := position + 8
		dataLength, err := safecast.FromUint64[int](length)
		if err != nil {
			return false
		}
		dataEnd := dataStart + dataLength
		wantCRC := binary.BigEndian.Uint32(body[dataEnd : dataEnd+4])
		actualCRC := crc32.ChecksumIEEE(body[position+4 : dataEnd])
		if wantCRC != actualCRC {
			return false
		}
		chunkName := string(chunkType)
		if chunkIndex == 0 && (chunkName != "IHDR" || length != 13) {
			return false
		}
		if chunkName == "IDAT" {
			sawIDAT = true
		}
		position = dataEnd + 4
		chunkIndex++
		if chunkName == "IEND" {
			return length == 0 && sawIDAT && position == len(body)
		}
	}
	return false
}

func looksLikeWebP(body []byte) bool {
	return len(body) >= 12 && string(body[:4]) == "RIFF" && string(body[8:12]) == "WEBP"
}

func validateWebPContainer(body []byte) bool {
	if !looksLikeWebP(body) || uint64(binary.LittleEndian.Uint32(body[4:8]))+8 != uint64(len(body)) {
		return false
	}
	position := 12
	chunkIndex := 0
	sawImage := false
	extended := false
	for position < len(body) {
		if position+8 > len(body) {
			return false
		}
		chunkType := string(body[position : position+4])
		length := uint64(binary.LittleEndian.Uint32(body[position+4 : position+8]))
		dataStart := position + 8
		if length > uint64(len(body)) || uint64(dataStart)+length > uint64(len(body)) {
			return false
		}
		dataLength, err := safecast.FromUint64[int](length)
		if err != nil {
			return false
		}
		dataEnd := dataStart + dataLength
		if chunkIndex == 0 {
			switch chunkType {
			case "VP8 ", "VP8L":
				if !validWebPImageChunk(chunkType, body[dataStart:dataEnd]) {
					return false
				}
				sawImage = true
			case "VP8X":
				if length != 10 {
					return false
				}
				extended = true
			default:
				return false
			}
		} else {
			if !extended {
				// A simple WebP is exactly one VP8 or VP8L image chunk. Extra
				// chunks require the extended VP8X container form.
				return false
			}
			switch chunkType {
			case "VP8 ", "VP8L":
				if sawImage || !validWebPImageChunk(chunkType, body[dataStart:dataEnd]) {
					return false
				}
				sawImage = true
			case "VP8X":
				// VP8X is the unique first chunk in an extended container.
				return false
			}
		}
		position = dataEnd
		if length%2 == 1 {
			if position >= len(body) || body[position] != 0 {
				return false
			}
			position++
		}
		chunkIndex++
	}
	return position == len(body) && sawImage
}

func validWebPImageChunk(chunkType string, payload []byte) bool {
	switch chunkType {
	case "VP8 ":
		return len(payload) >= 10 && bytes.Equal(payload[3:6], []byte{0x9d, 0x01, 0x2a})
	case "VP8L":
		return len(payload) >= 5 && payload[0] == 0x2f
	default:
		return false
	}
}

func validateXLSXContainer(body []byte) error {
	centralOffset, entryCount, err := exactZIPCentralDirectory(body)
	if err != nil {
		return err
	}
	reader, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil || len(reader.File) != entryCount || len(reader.File) == 0 || len(reader.File) > xlsxMaximumEntries {
		return errors.New("invalid XLSX central directory")
	}

	files := make(map[string]*zip.File, len(reader.File))
	var totalCompressed uint64
	var totalUncompressed uint64
	for _, file := range reader.File {
		name, err := canonicalZIPEntryName(file.Name)
		if err != nil || file.NonUTF8 || file.Method != zip.Store && file.Method != zip.Deflate || hasZIP64Extra(file.Extra) {
			return errors.New("invalid XLSX entry")
		}
		if _, duplicate := files[name]; duplicate {
			return errors.New("duplicate XLSX entry")
		}
		if file.UncompressedSize64 > xlsxMaximumEntryUncompressed ||
			math.MaxUint64-totalUncompressed < file.UncompressedSize64 ||
			math.MaxUint64-totalCompressed < file.CompressedSize64 {
			return errors.New("XLSX entry size limit")
		}
		totalUncompressed += file.UncompressedSize64
		totalCompressed += file.CompressedSize64
		if totalUncompressed > xlsxMaximumTotalUncompressed {
			return errors.New("XLSX total size limit")
		}
		files[name] = file
	}
	if totalUncompressed > 0 && (totalCompressed == 0 || totalUncompressed > totalCompressed*xlsxMaximumExpansionRatio) {
		return errors.New("XLSX expansion ratio limit")
	}
	if err := validateZIPLocalRecords(body, centralOffset, files); err != nil {
		return err
	}
	if _, ok := files["xl/workbook.xml"]; !ok {
		return errors.New("XLSX workbook missing")
	}
	for name := range files {
		if strings.EqualFold(name, "xl/workbook.xml") && name != "xl/workbook.xml" {
			return errors.New("ambiguous XLSX workbook")
		}
	}
	contentTypes, ok := files["[Content_Types].xml"]
	if !ok {
		return errors.New("XLSX content types missing")
	}
	relationships, ok := files["_rels/.rels"]
	if !ok {
		return errors.New("XLSX root relationships missing")
	}
	if err := validateXLSXContentTypes(contentTypes); err != nil {
		return err
	}
	return validateXLSXRootRelationships(relationships)
}

func exactZIPCentralDirectory(body []byte) (int, int, error) {
	if len(body) < 22 || !looksLikeZIP(body) {
		return 0, 0, errors.New("invalid ZIP boundary")
	}
	minimum := maxInt(0, len(body)-(22+math.MaxUint16))
	for offset := len(body) - 22; offset >= minimum; offset-- {
		if !bytes.Equal(body[offset:offset+4], []byte{'P', 'K', 0x05, 0x06}) {
			continue
		}
		commentLength := int(binary.LittleEndian.Uint16(body[offset+20 : offset+22]))
		if offset+22+commentLength != len(body) {
			continue
		}
		if binary.LittleEndian.Uint16(body[offset+4:offset+6]) != 0 ||
			binary.LittleEndian.Uint16(body[offset+6:offset+8]) != 0 {
			return 0, 0, errors.New("multi-disk ZIP is forbidden")
		}
		entriesOnDisk := binary.LittleEndian.Uint16(body[offset+8 : offset+10])
		entriesTotal := binary.LittleEndian.Uint16(body[offset+10 : offset+12])
		if entriesOnDisk != entriesTotal || entriesTotal == math.MaxUint16 {
			return 0, 0, errors.New("ZIP64 or inconsistent entry count")
		}
		centralSize := binary.LittleEndian.Uint32(body[offset+12 : offset+16])
		centralOffset := binary.LittleEndian.Uint32(body[offset+16 : offset+20])
		offsetValue, err := safecast.FromInt[uint64](offset)
		if err != nil || centralSize == math.MaxUint32 || centralOffset == math.MaxUint32 ||
			uint64(centralOffset)+uint64(centralSize) != offsetValue {
			return 0, 0, errors.New("noncanonical ZIP central directory")
		}
		return int(centralOffset), int(entriesTotal), nil
	}
	return 0, 0, errors.New("ZIP end record missing or trailing data present")
}

func canonicalZIPEntryName(name string) (string, error) {
	if name == "" || !utf8.ValidString(name) || strings.ContainsAny(name, "\\\x00") ||
		strings.HasPrefix(name, "/") || strings.Contains(name, ":") {
		return "", errors.New("invalid ZIP entry name")
	}
	clean := path.Clean(name)
	if strings.HasSuffix(name, "/") {
		clean += "/"
	}
	if clean != name || clean == ".." || strings.HasPrefix(clean, "../") {
		return "", errors.New("noncanonical ZIP entry name")
	}
	return clean, nil
}

func hasZIP64Extra(extra []byte) bool {
	for len(extra) >= 4 {
		fieldID := binary.LittleEndian.Uint16(extra[:2])
		fieldLength := int(binary.LittleEndian.Uint16(extra[2:4]))
		extra = extra[4:]
		if fieldLength > len(extra) {
			return true
		}
		if fieldID == 0x0001 {
			return true
		}
		extra = extra[fieldLength:]
	}
	return len(extra) != 0
}

func validateZIPLocalRecords(body []byte, centralOffset int, files map[string]*zip.File) error {
	position := 0
	seen := make(map[string]struct{}, len(files))
	for position < centralOffset {
		if position+30 > centralOffset || !bytes.Equal(body[position:position+4], []byte{'P', 'K', 0x03, 0x04}) {
			return errors.New("invalid ZIP local header")
		}
		flags := binary.LittleEndian.Uint16(body[position+6 : position+8])
		method := binary.LittleEndian.Uint16(body[position+8 : position+10])
		localCRC := binary.LittleEndian.Uint32(body[position+14 : position+18])
		localCompressed := binary.LittleEndian.Uint32(body[position+18 : position+22])
		localUncompressed := binary.LittleEndian.Uint32(body[position+22 : position+26])
		nameLength := int(binary.LittleEndian.Uint16(body[position+26 : position+28]))
		extraLength := int(binary.LittleEndian.Uint16(body[position+28 : position+30]))
		dataOffset := position + 30 + nameLength + extraLength
		if dataOffset > centralOffset {
			return errors.New("invalid ZIP local header bounds")
		}
		name, err := canonicalZIPEntryName(string(body[position+30 : position+30+nameLength]))
		if err != nil {
			return err
		}
		file, ok := files[name]
		if !ok {
			return errors.New("local ZIP entry absent from central directory")
		}
		if _, duplicate := seen[name]; duplicate {
			return errors.New("duplicate local ZIP entry")
		}
		seen[name] = struct{}{}
		actualDataOffset, err := file.DataOffset()
		if err != nil || actualDataOffset != int64(dataOffset) || flags != file.Flags || flags&0x1 != 0 || method != file.Method ||
			hasZIP64Extra(body[position+30+nameLength:dataOffset]) {
			return errors.New("local and central ZIP metadata mismatch")
		}
		usesDescriptor := flags&0x8 != 0
		if !usesDescriptor && (localCRC != file.CRC32 ||
			uint64(localCompressed) != file.CompressedSize64 ||
			uint64(localUncompressed) != file.UncompressedSize64) {
			return errors.New("local and central ZIP sizes mismatch")
		}
		if usesDescriptor && (localCRC != 0 || localCompressed != 0 || localUncompressed != 0) {
			return errors.New("noncanonical ZIP data descriptor header")
		}
		available, err := safecast.FromInt[uint64](centralOffset - dataOffset)
		if err != nil || file.CompressedSize64 > available {
			return errors.New("ZIP compressed data exceeds central boundary")
		}
		compressedSize, err := safecast.FromUint64[int](file.CompressedSize64)
		if err != nil {
			return errors.New("ZIP compressed data exceeds central boundary")
		}
		position = dataOffset + compressedSize
		if usesDescriptor {
			if position+12 > centralOffset {
				return errors.New("truncated ZIP data descriptor")
			}
			if bytes.Equal(body[position:position+4], []byte{'P', 'K', 0x07, 0x08}) {
				position += 4
			}
			if position+12 > centralOffset ||
				binary.LittleEndian.Uint32(body[position:position+4]) != file.CRC32 ||
				uint64(binary.LittleEndian.Uint32(body[position+4:position+8])) != file.CompressedSize64 ||
				uint64(binary.LittleEndian.Uint32(body[position+8:position+12])) != file.UncompressedSize64 {
				return errors.New("ZIP data descriptor mismatch")
			}
			position += 12
		}
	}
	if position != centralOffset || len(seen) != len(files) {
		return errors.New("ZIP local record coverage mismatch")
	}
	return nil
}

func readBoundedZIPEntry(file *zip.File) ([]byte, error) {
	reader, err := file.Open()
	if err != nil {
		return nil, err
	}
	body, readErr := io.ReadAll(io.LimitReader(reader, xlsxMetadataXMLLimit+1))
	closeErr := reader.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if int64(len(body)) > xlsxMetadataXMLLimit {
		return nil, errors.New("XLSX metadata XML byte limit")
	}
	return body, nil
}

func validateXLSXContentTypes(file *zip.File) error {
	body, err := readBoundedZIPEntry(file)
	if err != nil {
		return err
	}
	count := 0
	err = walkStrictXML(body, xml.Name{Space: xlsxContentTypesNamespace, Local: "Types"}, func(element xml.StartElement) error {
		if element.Name.Space != xlsxContentTypesNamespace ||
			(element.Name.Local != "Default" && element.Name.Local != "Override") {
			return nil
		}
		contentType := xmlAttribute(element, "ContentType")
		mediaType, _, parseErr := mime.ParseMediaType(contentType)
		if parseErr != nil {
			return errors.New("invalid Office package content type")
		}
		if element.Name.Local == "Default" && officeMainMediaType(mediaType) {
			return errors.New("default-mapped Office main part forbidden")
		}
		if element.Name.Local == "Override" {
			partName := xmlAttribute(element, "PartName")
			if officeMainMediaType(mediaType) && (partName != "/xl/workbook.xml" || contentType != xlsxWorkbookContentType) {
				return errors.New("alternate Office main part forbidden")
			}
			if partName == "/xl/workbook.xml" {
				if contentType != xlsxWorkbookContentType {
					return errors.New("wrong XLSX workbook content type")
				}
				count++
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if count != 1 {
		return errors.New("XLSX workbook content type declaration invalid")
	}
	return nil
}

func validateXLSXRootRelationships(file *zip.File) error {
	body, err := readBoundedZIPEntry(file)
	if err != nil {
		return err
	}
	count := 0
	err = walkStrictXML(body, xml.Name{Space: xlsxRelationshipsNamespace, Local: "Relationships"}, func(element xml.StartElement) error {
		if element.Name.Space == xlsxRelationshipsNamespace && element.Name.Local == "Relationship" &&
			xmlAttribute(element, "Type") == xlsxOfficeDocumentRelationship {
			if xmlAttribute(element, "Target") != "xl/workbook.xml" {
				return errors.New("wrong XLSX workbook relationship target")
			}
			targetMode := xmlAttribute(element, "TargetMode")
			if targetMode != "" && targetMode != "Internal" {
				return errors.New("external XLSX workbook relationship")
			}
			count++
		}
		return nil
	})
	if err != nil {
		return err
	}
	if count != 1 {
		return errors.New("XLSX root office-document relationship invalid")
	}
	return nil
}

func officeMainMediaType(mediaType string) bool {
	mediaType = strings.ToLower(mediaType)
	if strings.HasPrefix(mediaType, "application/vnd.openxmlformats-officedocument.") {
		return strings.HasSuffix(mediaType, ".main+xml")
	}
	return strings.HasPrefix(mediaType, "application/vnd.ms-") &&
		(strings.HasSuffix(mediaType, ".main+xml") || strings.HasSuffix(mediaType, ".main"))
}

func walkStrictXML(body []byte, expectedRoot xml.Name, onStart func(xml.StartElement) error) error {
	decoder := xml.NewDecoder(bytes.NewReader(body))
	decoder.Strict = true
	depth := 0
	rootSeen := false
	rootClosed := false
	tokens := 0
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		tokens++
		if tokens > xlsxMetadataXMLMaximumTokens {
			return errors.New("XLSX metadata XML token limit")
		}
		switch value := token.(type) {
		case xml.StartElement:
			if rootClosed || len(value.Attr) > xlsxMetadataXMLMaximumAttributes {
				return errors.New("invalid XLSX metadata XML structure")
			}
			depth++
			if depth == 1 && value.Name != expectedRoot {
				return errors.New("unexpected XLSX metadata XML root")
			}
			rootSeen = true
			if depth > xlsxMetadataXMLMaximumDepth {
				return errors.New("XLSX metadata XML depth limit")
			}
			for _, attribute := range value.Attr {
				if len(attribute.Value) > xlsxMetadataXMLMaximumValueBytes {
					return errors.New("XLSX metadata XML attribute limit")
				}
			}
			if err := onStart(value); err != nil {
				return err
			}
		case xml.EndElement:
			depth--
			if depth < 0 {
				return errors.New("invalid XLSX metadata XML depth")
			}
			if depth == 0 {
				rootClosed = true
			}
		case xml.CharData:
			if len(value) > xlsxMetadataXMLMaximumValueBytes ||
				(rootClosed && strings.TrimSpace(string(value)) != "") {
				return errors.New("XLSX metadata XML text limit or trailing data")
			}
		case xml.Directive, xml.Comment:
			return errors.New("XLSX metadata XML directive forbidden")
		case xml.ProcInst:
			if value.Target != "xml" || rootSeen {
				return errors.New("XLSX metadata XML processing instruction forbidden")
			}
		}
	}
	if !rootSeen || !rootClosed || depth != 0 {
		return errors.New("incomplete XLSX metadata XML")
	}
	return nil
}

func xmlAttribute(element xml.StartElement, localName string) string {
	for _, attribute := range element.Attr {
		if attribute.Name.Local == localName {
			return attribute.Value
		}
	}
	return ""
}
