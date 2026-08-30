package importparser

import (
	"context"
	"encoding/csv"
	"errors"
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
	Identity        ParserIdentity
	Limits          ParserLimits
	Consumer        ParsedRowConsumer
	HeaderRowNumber uint64
}

type CSVParseResult struct {
	Encoding             string
	SourceColumns        []string
	RowCountTotal        int
	RowCountStaged       int
	RowCountError        int
	RowCountIgnoredBlank int
	LastInputOffset      int64
}

func ParseCSV(ctx context.Context, input CSVInput, options CSVParseOptions) (result CSVParseResult, returnErr error) {
	return parseCSV(ctx, input, "", false, options)
}

func ParseCSVWithKind(ctx context.Context, input CSVInput, kind ImportKind, options CSVParseOptions) (CSVParseResult, error) {
	if !validImportKind(kind) || options.Identity.ImportKind != kind {
		return CSVParseResult{}, newCSVError(CSVErrorParserContract, ErrorReasonCSVParserContract, 0, 0, 0)
	}
	return parseCSV(ctx, input, kind, true, options)
}

func parseCSV(ctx context.Context, input CSVInput, kind ImportKind, kindAware bool, options CSVParseOptions) (result CSVParseResult, returnErr error) {
	limits := options.Limits
	if limits == (ParserLimits{}) {
		limits = DefaultParserLimits()
	}
	if options.Consumer == nil {
		return CSVParseResult{}, newCSVError(CSVErrorParserContract, ErrorReasonCSVParserContract, 0, 0, 0)
	}
	if limits.Timeout <= 0 {
		limits.Timeout = DefaultParserLimits().Timeout
	}
	transaction := beginParsedRowTransaction(ctx, limits.Timeout, options.Consumer)
	parseContext := transaction.context
	defer func() { transaction.finish(returnErr) }()
	if err := parseContext.Err(); err != nil {
		return CSVParseResult{}, newCSVError(CSVErrorTimeout, ErrorReasonCSVTimeout, 0, 0, 0)
	}
	if input.SizeBytes < 0 || input.SizeBytes > limits.MaxFileBytes {
		return CSVParseResult{}, newParserProblem(ProblemFileTooLarge, ErrorReasonFileTooLarge)
	}
	decoded, err := decodeTextInput(parseContext, input.Reader, limits.MaxFileBytes)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return CSVParseResult{}, newCSVError(CSVErrorTimeout, ErrorReasonCSVTimeout, 0, 0, 0)
		}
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

	result = CSVParseResult{Encoding: string(decoded.Encoding)}
	var assembler recordAssembler
	headerFound := false
	logicalRecord := uint64(0)
	cellsInspected := 0
	for {
		if err := parseContext.Err(); err != nil {
			return CSVParseResult{}, newCSVError(CSVErrorTimeout, ErrorReasonCSVTimeout, logicalRecord, 0, 0)
		}
		record, readErr := reader.Read()
		result.LastInputOffset = reader.InputOffset()
		if err := parseContext.Err(); err != nil {
			return CSVParseResult{}, newCSVError(CSVErrorTimeout, ErrorReasonCSVTimeout, logicalRecord, 0, 0)
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		logicalRecord++
		if readErr != nil {
			line, column := csvErrorPosition(readErr)
			return CSVParseResult{}, newCSVError(CSVErrorMalformed, ErrorReasonCSVMalformed, logicalRecord, line, column)
		}
		physicalLine, _ := reader.FieldPos(0)
		if !headerFound {
			if options.HeaderRowNumber > 0 && logicalRecord < options.HeaderRowNumber {
				continue
			}
			if recordIsBlank(record) || (options.HeaderRowNumber > 0 && logicalRecord != options.HeaderRowNumber) {
				if options.HeaderRowNumber > 0 {
					return CSVParseResult{}, newParserProblem(ProblemNoDataRows, ErrorReasonNoDataRows)
				}
				continue
			}
			if kindAware {
				assembler, err = newKindRecordAssembler(record, options.Identity, kind)
			} else {
				assembler, err = newRecordAssembler(record, options.Identity)
			}
			if err != nil {
				return CSVParseResult{}, err
			}
			result.SourceColumns = slices.Clone(record)
			cellsInspected += len(record)
			if cellsInspected > limits.MaxCells {
				return CSVParseResult{}, newCSVError(CSVErrorCellLimitExceeded, ErrorReasonCellLimitExceeded, logicalRecord, physicalLine, 1)
			}
			reader.FieldsPerRecord = len(record)
			headerFound = true
			continue
		}

		result.RowCountTotal++
		if result.RowCountTotal > limits.MaxRows {
			return CSVParseResult{}, newParserProblem(ProblemTooManyRows, ErrorReasonTooManyRows)
		}
		cellsInspected += len(record)
		if cellsInspected > limits.MaxCells {
			return CSVParseResult{}, newCSVError(CSVErrorCellLimitExceeded, ErrorReasonCellLimitExceeded, logicalRecord, physicalLine, 1)
		}
		if recordIsBlank(record) {
			row, err := assembler.ignoredBlank(csvSourceSheet, uint64(physicalLine)) // #nosec G115 -- encoding/csv reports a positive physical line bounded by the 50,000-row parser limit
			if err != nil {
				return CSVParseResult{}, err
			}
			if err := transaction.consume(row); err != nil {
				return CSVParseResult{}, classifyConsumerError(parseContext, err, logicalRecord, physicalLine, 1)
			}
			result.RowCountIgnoredBlank++
			continue
		}
		row, err := assembler.assemble(csvSourceSheet, uint64(physicalLine), record) // #nosec G115 -- encoding/csv reports a positive physical line bounded by the 50,000-row parser limit
		if err != nil {
			return CSVParseResult{}, err
		}
		if err := transaction.consume(row); err != nil {
			return CSVParseResult{}, classifyConsumerError(parseContext, err, logicalRecord, physicalLine, 1)
		}
		if row.RowState == RowStateParserError {
			result.RowCountError++
		} else {
			result.RowCountStaged++
		}
	}
	if !headerFound || result.RowCountStaged+result.RowCountError == 0 {
		return CSVParseResult{}, newParserProblem(ProblemNoDataRows, ErrorReasonNoDataRows)
	}
	if err := transaction.commit(); err != nil {
		return CSVParseResult{}, classifyConsumerError(parseContext, err, logicalRecord, 0, 0)
	}
	return result, nil
}

func classifyConsumerError(parseContext context.Context, err error, logicalRecord uint64, line, column int) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(parseContext.Err(), context.Canceled) || errors.Is(parseContext.Err(), context.DeadlineExceeded) {
		return newCSVError(CSVErrorTimeout, ErrorReasonCSVTimeout, logicalRecord, line, column)
	}
	return newCSVError(CSVErrorParserContract, ErrorReasonCSVParserContract, logicalRecord, line, column)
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
