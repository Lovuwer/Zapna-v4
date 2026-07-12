package importparser

import (
	"bufio"
	"errors"
	"io"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
	textunicode "golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

type sourceEncoding string

const (
	encodingUTF8        sourceEncoding = "utf-8"
	encodingUTF16LE     sourceEncoding = "utf-16le"
	encodingUTF16BE     sourceEncoding = "utf-16be"
	encodingWindows1252 sourceEncoding = "windows-1252"
)

var (
	errInvalidUTF8        = errors.New("invalid utf-8")
	errLossyText          = errors.New("lossy text")
	errInvalidWindows1252 = errors.New("invalid windows-1252")
	errInvalidUTF16       = errors.New("invalid utf-16")
)

type decodedInput struct {
	Reader   io.Reader
	Encoding sourceEncoding
}

func decodeTextInput(reader io.ReadSeeker, maxBytes int64) (decodedInput, error) {
	if reader == nil {
		return decodedInput{}, errInvalidUTF8
	}
	prefix := make([]byte, 3)
	if _, err := reader.Seek(0, io.SeekStart); err != nil {
		return decodedInput{}, errInvalidUTF8
	}
	read, err := io.ReadFull(reader, prefix)
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF) {
		return decodedInput{}, errInvalidUTF8
	}
	prefix = prefix[:read]

	switch {
	case len(prefix) >= 3 && slices.Equal(prefix[:3], []byte{0xef, 0xbb, 0xbf}):
		if err := validateUTF8Pass(reader, 3, maxBytes); err != nil {
			return decodedInput{}, err
		}
		return decodedReader(reader, 3, encodingUTF8, nil)
	case len(prefix) >= 2 && prefix[0] == 0xff && prefix[1] == 0xfe:
		if err := validateUTF16Pass(reader, 2, maxBytes, true); err != nil {
			return decodedInput{}, err
		}
		return decodedReader(reader, 2, encodingUTF16LE, textunicode.UTF16(textunicode.LittleEndian, textunicode.IgnoreBOM).NewDecoder())
	case len(prefix) >= 2 && prefix[0] == 0xfe && prefix[1] == 0xff:
		if err := validateUTF16Pass(reader, 2, maxBytes, false); err != nil {
			return decodedInput{}, err
		}
		return decodedReader(reader, 2, encodingUTF16BE, textunicode.UTF16(textunicode.BigEndian, textunicode.IgnoreBOM).NewDecoder())
	default:
		utf8Err := validateUTF8Pass(reader, 0, maxBytes)
		if utf8Err == nil {
			return decodedReader(reader, 0, encodingUTF8, nil)
		}
		if errors.Is(utf8Err, errLossyText) || errors.Is(utf8Err, errInputTooLarge) {
			return decodedInput{}, utf8Err
		}
		if err := validateWindows1252Pass(reader, maxBytes); err != nil {
			return decodedInput{}, err
		}
		return decodedReader(reader, 0, encodingWindows1252, charmap.Windows1252.NewDecoder())
	}
}

func decodedReader(reader io.ReadSeeker, offset int64, encoding sourceEncoding, decoder transform.Transformer) (decodedInput, error) {
	if _, err := reader.Seek(offset, io.SeekStart); err != nil {
		return decodedInput{}, err
	}
	if decoder == nil {
		return decodedInput{Reader: reader, Encoding: encoding}, nil
	}
	return decodedInput{Reader: transform.NewReader(reader, decoder), Encoding: encoding}, nil
}

func validateUTF8Pass(reader io.ReadSeeker, offset, maxBytes int64) error {
	if _, err := reader.Seek(offset, io.SeekStart); err != nil {
		return errInvalidUTF8
	}
	limited := &io.LimitedReader{R: reader, N: maxBytes - offset + 1}
	buffered := bufio.NewReader(limited)
	for {
		value, size, err := buffered.ReadRune()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil || value == utf8.RuneError && size == 1 {
			return errInvalidUTF8
		}
		if value == utf8.RuneError {
			return errLossyText
		}
	}
	if limited.N == 0 {
		return errInputTooLarge
	}
	return nil
}

func validateWindows1252Pass(reader io.ReadSeeker, maxBytes int64) error {
	if _, err := reader.Seek(0, io.SeekStart); err != nil {
		return errInvalidWindows1252
	}
	limited := &io.LimitedReader{R: reader, N: maxBytes + 1}
	buffer := make([]byte, 32*1024)
	for {
		read, err := limited.Read(buffer)
		for _, value := range buffer[:read] {
			switch value {
			case 0x81, 0x8d, 0x8f, 0x90, 0x9d:
				return errInvalidWindows1252
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return errInvalidWindows1252
		}
	}
	if limited.N == 0 {
		return errInputTooLarge
	}
	return nil
}

func validateUTF16Pass(reader io.ReadSeeker, offset, maxBytes int64, littleEndian bool) error {
	if _, err := reader.Seek(offset, io.SeekStart); err != nil {
		return errInvalidUTF16
	}
	limited := &io.LimitedReader{R: reader, N: maxBytes - offset + 1}
	var pendingHigh bool
	var pair [2]byte
	for {
		_, err := io.ReadFull(limited, pair[:])
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return errInvalidUTF16
		}
		unit := uint16(pair[0])<<8 | uint16(pair[1])
		if littleEndian {
			unit = uint16(pair[1])<<8 | uint16(pair[0])
		}
		if pendingHigh {
			if unit < 0xdc00 || unit > 0xdfff {
				return errInvalidUTF16
			}
			pendingHigh = false
			continue
		}
		if unit == uint16(utf8.RuneError) {
			return errLossyText
		}
		if 0xd800 <= unit && unit <= 0xdbff {
			pendingHigh = true
		} else if 0xdc00 <= unit && unit <= 0xdfff {
			return errInvalidUTF16
		}
	}
	if pendingHigh {
		return errInvalidUTF16
	}
	if limited.N == 0 {
		return errInputTooLarge
	}
	return nil
}

type recordAssembler struct {
	headers    []string
	candidates []HeaderCandidate
	identity   ParserIdentity
}

func newRecordAssembler(headers []string, identity ParserIdentity) (recordAssembler, error) {
	if identity.Version == "" || identity.Fingerprint == "" {
		return recordAssembler{}, newCSVError(CSVErrorParserContract, ErrorReasonCSVParserContract, 0, 0, 0)
	}
	for _, header := range headers {
		if stringsTrimmedEmpty(header) {
			return recordAssembler{}, newParserProblem(ProblemNoDataRows, ErrorReasonMissingHeader)
		}
	}
	analysis, err := DefaultHeaderDictionary().Analyze(headers)
	if err != nil {
		return recordAssembler{}, err
	}
	return recordAssembler{headers: slices.Clone(headers), candidates: analysis.Candidates, identity: identity}, nil
}

func (assembler recordAssembler) assemble(sheet string, sourceRow uint64, rawValues []string) (ParsedRow, error) {
	row := ParsedRow{
		SourceSheet:   sheet,
		SourceRow:     sourceRow,
		SourceColumns: slices.Clone(assembler.headers),
		RawValues:     slices.Clone(rawValues),
		RowState:      RowStateStaged,
	}
	for index, header := range assembler.candidates {
		for _, candidateKey := range header.Candidates {
			candidate, err := NormalizeCandidate(candidateKey, header.SourceHeader, rawValues[index])
			if err != nil {
				reason, ok := ErrorReasonOf(err)
				if !ok {
					reason = ErrorReasonInvalidMetadata
				}
				row.FieldErrors = append(row.FieldErrors, newParsedFieldError(index, reason))
				continue
			}
			row.AdvisoryCandidates = append(row.AdvisoryCandidates, candidate)
		}
	}
	if len(row.FieldErrors) > 0 {
		row.RowState = RowStateParserError
	}
	rowHash, err := RowHash(RowEvidence{SourceSheet: sheet, SourceRow: sourceRow, OriginalHeaders: row.SourceColumns, RawValues: row.RawValues})
	if err != nil {
		return ParsedRow{}, newCSVError(CSVErrorParserContract, ErrorReasonCSVParserContract, sourceRow, 0, 0)
	}
	row.RowHash = rowHash
	candidateDigest, err := CandidateDigest(assembler.identity, row.AdvisoryCandidates)
	if err != nil {
		return ParsedRow{}, newCSVError(CSVErrorParserContract, ErrorReasonCSVParserContract, sourceRow, 0, 0)
	}
	row.CandidateDigest = candidateDigest
	return row, nil
}

func stringsTrimmedEmpty(value string) bool {
	return strings.TrimSpace(value) == ""
}
