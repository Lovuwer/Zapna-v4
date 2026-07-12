package importparser

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
)

const csvSourceSheet = "csv"

var errInputTooLarge = errors.New("input too large")

type CSVInput struct {
	Reader    io.ReadSeeker
	SizeBytes int64
}

type CSVParseOptions struct {
	Identity ParserIdentity
	Limits   ParserLimits
}

type CSVParseResult struct {
	Encoding             string
	SourceColumns        []string
	Rows                 []ParsedRow
	RowCountTotal        int
	RowCountStaged       int
	RowCountError        int
	RowCountIgnoredBlank int
	LastInputOffset      int64
}

type ParsedRow struct {
	SourceSheet        string
	SourceRow          uint64
	SourceColumns      []string
	RawValues          []string
	AdvisoryCandidates []AdvisoryCandidate
	FieldErrors        []ParsedFieldError
	RowState           RowState
	RowHash            EvidenceDigest
	CandidateDigest    CandidateEvidenceDigest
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

func ParseCSV(input CSVInput, options CSVParseOptions) (CSVParseResult, error) {
	limits := options.Limits
	if limits == (ParserLimits{}) {
		limits = DefaultParserLimits()
	}
	if input.SizeBytes < 0 || input.SizeBytes > limits.MaxFileBytes {
		return CSVParseResult{}, newParserProblem(ProblemFileTooLarge, ErrorReasonFileTooLarge)
	}
	decoded, err := decodeTextInput(input.Reader, limits.MaxFileBytes)
	if err != nil {
		if errors.Is(err, errInputTooLarge) {
			return CSVParseResult{}, newParserProblem(ProblemFileTooLarge, ErrorReasonFileTooLarge)
		}
		return CSVParseResult{}, newCSVError(CSVErrorEncodingUnsupported, ErrorReasonCSVEncodingUnsupported, 0, 0, 0)
	}

	reader := csv.NewReader(decoded.Reader)
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = false
	reader.TrimLeadingSpace = false
	reader.ReuseRecord = false

	result := CSVParseResult{Encoding: string(decoded.Encoding)}
	var assembler recordAssembler
	headerFound := false
	logicalRecord := uint64(0)
	for {
		record, readErr := reader.Read()
		result.LastInputOffset = reader.InputOffset()
		if errors.Is(readErr, io.EOF) {
			break
		}
		logicalRecord++
		if readErr != nil {
			line, column := csvErrorPosition(readErr)
			return CSVParseResult{}, newCSVError(CSVErrorMalformed, ErrorReasonCSVMalformed, logicalRecord, line, column)
		}
		if !headerFound {
			if recordIsBlank(record) {
				continue
			}
			assembler, err = newRecordAssembler(record, options.Identity)
			if err != nil {
				return CSVParseResult{}, err
			}
			result.SourceColumns = slices.Clone(record)
			reader.FieldsPerRecord = len(record)
			headerFound = true
			continue
		}

		result.RowCountTotal++
		if result.RowCountTotal > limits.MaxRows {
			return CSVParseResult{}, newParserProblem(ProblemTooManyRows, ErrorReasonTooManyRows)
		}
		if recordIsBlank(record) {
			result.RowCountIgnoredBlank++
			continue
		}
		row, err := assembler.assemble(csvSourceSheet, logicalRecord, record)
		if err != nil {
			return CSVParseResult{}, err
		}
		result.Rows = append(result.Rows, row)
		if row.RowState == RowStateParserError {
			result.RowCountError++
		} else {
			result.RowCountStaged++
		}
	}
	if !headerFound || result.RowCountStaged+result.RowCountError == 0 {
		return CSVParseResult{}, newParserProblem(ProblemNoDataRows, ErrorReasonNoDataRows)
	}
	return result, nil
}

func recordIsBlank(record []string) bool {
	if len(record) == 0 {
		return true
	}
	for _, value := range record {
		if !stringsTrimmedEmpty(value) {
			return false
		}
	}
	return true
}

func csvErrorPosition(err error) (int, int) {
	var parseError *csv.ParseError
	if !errors.As(err, &parseError) {
		return 0, 0
	}
	return parseError.Line, parseError.Column
}
