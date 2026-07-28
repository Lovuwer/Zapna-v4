package importparser

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
	textunicode "golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

type ParsedRowConsumer interface {
	Consume(context.Context, ParsedRow) error
	Commit(context.Context) error
	Abort(context.Context, error)
}

type parsedRowTransaction struct {
	context  context.Context
	cancel   context.CancelFunc
	consumer ParsedRowConsumer
}

func beginParsedRowTransaction(ctx context.Context, timeout time.Duration, consumer ParsedRowConsumer) parsedRowTransaction {
	if ctx == nil {
		ctx = context.Background()
	}
	parseContext, cancel := context.WithTimeout(ctx, timeout)
	return parsedRowTransaction{context: parseContext, cancel: cancel, consumer: consumer}
}

func (transaction parsedRowTransaction) finish(err error) {
	if err != nil {
		transaction.consumer.Abort(context.WithoutCancel(transaction.context), err)
	}
	transaction.cancel()
}

func (transaction parsedRowTransaction) consume(row ParsedRow) error {
	return transaction.consumer.Consume(transaction.context, row)
}

func (transaction parsedRowTransaction) commit() error {
	return transaction.consumer.Commit(transaction.context)
}

type ParsedRow struct {
	SourceSheet         string
	SourceRow           uint64
	SourceColumns       []string
	RawValues           []string
	AdvisoryCandidates  []AdvisoryCandidate
	FieldErrors         []ParsedFieldError
	RowState            RowState
	RowHash             EvidenceDigest
	CandidateDigest     CandidateEvidenceDigest
	ImportKind          ImportKind
	MRPRequirement      MRPRequirement
	MRPCandidatePresent bool
}

type ParsedFieldError struct {
	fieldPath string
	reason    ErrorReason
}

func newParsedFieldError(index int, reason ErrorReason) ParsedFieldError {
	if !validErrorReason(reason) {
		reason = ErrorReasonInvalidMetadata
	}
	return ParsedFieldError{fieldPath: indexedField("raw_values", index), reason: reason}
}

func (err ParsedFieldError) Error() string {
	return fmt.Sprintf("import_parser.row_field_invalid field=%s reason=%s", err.fieldPath, err.reason)
}

func (err ParsedFieldError) SafeFieldPath() string { return err.fieldPath }

func (err ParsedFieldError) SafeReason() ErrorReason { return err.reason }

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
	errUnsafeTextControl  = errors.New("unsafe text control")
)

type decodedInput struct {
	Reader   io.Reader
	Encoding sourceEncoding
}

func decodeTextInput(ctx context.Context, reader io.ReadSeeker, maxBytes int64) (decodedInput, error) {
	if err := ctx.Err(); err != nil {
		return decodedInput{}, err
	}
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
		if err := validateUTF8Pass(ctx, reader, 3, maxBytes); err != nil {
			return decodedInput{}, err
		}
		return decodedReader(reader, 3, encodingUTF8, nil)
	case len(prefix) >= 2 && prefix[0] == 0xff && prefix[1] == 0xfe:
		if err := validateUTF16Pass(ctx, reader, 2, maxBytes, true); err != nil {
			return decodedInput{}, err
		}
		return decodedReader(reader, 2, encodingUTF16LE, textunicode.UTF16(textunicode.LittleEndian, textunicode.IgnoreBOM).NewDecoder())
	case len(prefix) >= 2 && prefix[0] == 0xfe && prefix[1] == 0xff:
		if err := validateUTF16Pass(ctx, reader, 2, maxBytes, false); err != nil {
			return decodedInput{}, err
		}
		return decodedReader(reader, 2, encodingUTF16BE, textunicode.UTF16(textunicode.BigEndian, textunicode.IgnoreBOM).NewDecoder())
	default:
		utf8Err := validateUTF8Pass(ctx, reader, 0, maxBytes)
		if utf8Err == nil {
			return decodedReader(reader, 0, encodingUTF8, nil)
		}
		if errors.Is(utf8Err, errLossyText) || errors.Is(utf8Err, errInputTooLarge) {
			return decodedInput{}, utf8Err
		}
		if err := validateWindows1252Pass(ctx, reader, maxBytes); err != nil {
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

func validateUTF8Pass(ctx context.Context, reader io.ReadSeeker, offset, maxBytes int64) error {
	if _, err := reader.Seek(offset, io.SeekStart); err != nil {
		return errInvalidUTF8
	}
	limited := &io.LimitedReader{R: reader, N: maxBytes - offset + 1}
	buffered := bufio.NewReader(limited)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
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
		if !allowedDecodedRune(value) {
			return errUnsafeTextControl
		}
	}
	if limited.N == 0 {
		return errInputTooLarge
	}
	return nil
}

func validateWindows1252Pass(ctx context.Context, reader io.ReadSeeker, maxBytes int64) error {
	if _, err := reader.Seek(0, io.SeekStart); err != nil {
		return errInvalidWindows1252
	}
	limited := &io.LimitedReader{R: reader, N: maxBytes + 1}
	buffer := make([]byte, 32*1024)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		read, err := limited.Read(buffer)
		for _, value := range buffer[:read] {
			switch value {
			case 0x81, 0x8d, 0x8f, 0x90, 0x9d:
				return errInvalidWindows1252
			}
			if !allowedDecodedRune(charmap.Windows1252.DecodeByte(value)) {
				return errUnsafeTextControl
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

func validateUTF16Pass(ctx context.Context, reader io.ReadSeeker, offset, maxBytes int64, littleEndian bool) error {
	if _, err := reader.Seek(offset, io.SeekStart); err != nil {
		return errInvalidUTF16
	}
	limited := &io.LimitedReader{R: reader, N: maxBytes - offset + 1}
	var pendingHigh uint16
	var pair [2]byte
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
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
		if pendingHigh != 0 {
			if unit < 0xdc00 || unit > 0xdfff {
				return errInvalidUTF16
			}
			if !allowedDecodedRune(utf16.DecodeRune(rune(pendingHigh), rune(unit))) {
				return errUnsafeTextControl
			}
			pendingHigh = 0
			continue
		}
		if unit == uint16(utf8.RuneError) {
			return errLossyText
		}
		if 0xd800 <= unit && unit <= 0xdbff {
			pendingHigh = unit
		} else if 0xdc00 <= unit && unit <= 0xdfff {
			return errInvalidUTF16
		} else if !allowedDecodedRune(rune(unit)) {
			return errUnsafeTextControl
		}
	}
	if pendingHigh != 0 {
		return errInvalidUTF16
	}
	if limited.N == 0 {
		return errInputTooLarge
	}
	return nil
}

type recordAssembler struct {
	headers             []string
	candidates          []HeaderCandidate
	identity            ParserIdentity
	kind                ImportKind
	requirement         MRPRequirement
	mrpCandidatePresent bool
	kindAware           bool
}

func newRecordAssembler(headers []string, identity ParserIdentity) (recordAssembler, error) {
	return buildRecordAssembler(headers, identity, "", "", false)
}

func newKindRecordAssembler(headers []string, identity ParserIdentity, kind ImportKind) (recordAssembler, error) {
	requirement, ok := mrpRequirementFor(kind)
	if !ok || identity.ImportKind != kind || identity.MRPRequirement != requirement {
		return recordAssembler{}, newCSVError(CSVErrorParserContract, ErrorReasonCSVParserContract, 0, 0, 0)
	}
	return buildRecordAssembler(headers, identity, kind, requirement, true)
}

func buildRecordAssembler(headers []string, identity ParserIdentity, kind ImportKind, requirement MRPRequirement, kindAware bool) (recordAssembler, error) {
	if identity.Version == "" || identity.Fingerprint == "" {
		return recordAssembler{}, newCSVError(CSVErrorParserContract, ErrorReasonCSVParserContract, 0, 0, 0)
	}
	hasNamedHeader := false
	for _, header := range headers {
		if NormalizeHeaderIdentity(header) != "" {
			hasNamedHeader = true
			break
		}
	}
	if !hasNamedHeader {
		return recordAssembler{}, newParserProblem(ProblemNoDataRows, ErrorReasonMissingHeader)
	}
	analysis, err := DefaultHeaderDictionary().Analyze(headers)
	if err != nil {
		return recordAssembler{}, err
	}
	mrpCandidatePresent := false
	for _, header := range analysis.Candidates {
		if slices.Contains(header.Candidates, CandidateMRPPaise) {
			mrpCandidatePresent = true
			break
		}
	}
	return recordAssembler{
		headers: slices.Clone(headers), candidates: analysis.Candidates, identity: identity,
		kind: kind, requirement: requirement, mrpCandidatePresent: mrpCandidatePresent, kindAware: kindAware,
	}, nil
}

func (assembler recordAssembler) assemble(sheet string, sourceRow uint64, rawValues []string) (ParsedRow, error) {
	if len(rawValues) != len(assembler.headers) {
		return ParsedRow{}, newCSVError(CSVErrorParserContract, ErrorReasonHeaderValueAlignment, sourceRow, 0, 1)
	}
	row := ParsedRow{
		SourceSheet:   sheet,
		SourceRow:     sourceRow,
		SourceColumns: slices.Clone(assembler.headers),
		RawValues:     slices.Clone(rawValues),
		RowState:      RowStateStaged,
	}
	if assembler.kindAware {
		row.ImportKind = assembler.kind
		row.MRPRequirement = assembler.requirement
		row.MRPCandidatePresent = assembler.mrpCandidatePresent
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
			if assembler.kindAware && candidateKey == CandidateStockQuantity && candidate.NormalizedValue != nil && quantityHasFraction(*candidate.NormalizedValue) {
				row.FieldErrors = append(row.FieldErrors, newParsedFieldError(index, ErrorReasonWholePackQuantityRequired))
			}
		}
	}
	if len(row.FieldErrors) > 0 {
		row.RowState = RowStateParserError
	}
	return assembler.finishRow(row)
}

func (assembler recordAssembler) ignoredBlank(sheet string, sourceRow uint64) (ParsedRow, error) {
	row := ParsedRow{
		SourceSheet: sheet, SourceRow: sourceRow,
		SourceColumns: slices.Clone(assembler.headers), RawValues: make([]string, len(assembler.headers)),
		RowState: RowStateIgnoredBlank,
	}
	if assembler.kindAware {
		row.ImportKind = assembler.kind
		row.MRPRequirement = assembler.requirement
		row.MRPCandidatePresent = assembler.mrpCandidatePresent
	}
	return assembler.finishRow(row)
}

func quantityHasFraction(value string) bool {
	dot := strings.LastIndexByte(value, '.')
	return dot >= 0 && value[dot+1:] != "000"
}

func (assembler recordAssembler) finishRow(row ParsedRow) (ParsedRow, error) {
	rowHash, err := RowHash(RowEvidence{SourceSheet: row.SourceSheet, SourceRow: row.SourceRow, OriginalHeaders: row.SourceColumns, RawValues: row.RawValues})
	if err != nil {
		return ParsedRow{}, newCSVError(CSVErrorParserContract, ErrorReasonCSVParserContract, row.SourceRow, 0, 0)
	}
	row.RowHash = rowHash
	candidateDigest, err := CandidateDigest(assembler.identity, row.AdvisoryCandidates)
	if err != nil {
		return ParsedRow{}, newCSVError(CSVErrorParserContract, ErrorReasonCSVParserContract, row.SourceRow, 0, 0)
	}
	row.CandidateDigest = candidateDigest
	return row, nil
}

func stringsTrimmedEmpty(value string) bool {
	return strings.TrimSpace(value) == ""
}

func allowedDecodedRune(value rune) bool {
	return value == '\t' || value == '\n' || value == '\r' || value != utf8.RuneError && !unicode.IsControl(value)
}
