package importparser

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"slices"

	"github.com/xuri/excelize/v2"
)

type XLSXInput struct {
	Reader    io.ReadSeeker
	SizeBytes int64
}

type XLSXParseOptions struct {
	Identity        ParserIdentity
	Limits          ParserLimits
	Consumer        ParsedRowConsumer
	SourceSheetName string
	HeaderRowNumber uint64
	tempRoot        string
}

type XLSXParseResult struct {
	SourceSheets         []string
	RowCountTotal        int
	RowCountStaged       int
	RowCountError        int
	RowCountIgnoredBlank int
	CellsInspected       int
}

func ParseXLSX(ctx context.Context, input XLSXInput, options XLSXParseOptions) (result XLSXParseResult, returnErr error) {
	return parseXLSX(ctx, input, "", false, options)
}

func ParseXLSXWithKind(ctx context.Context, input XLSXInput, kind ImportKind, options XLSXParseOptions) (XLSXParseResult, error) {
	if !validImportKind(kind) || options.Identity.ImportKind != kind {
		return XLSXParseResult{}, newCSVError(CSVErrorParserContract, ErrorReasonCSVParserContract, 0, 0, 0)
	}
	return parseXLSX(ctx, input, kind, true, options)
}

func parseXLSX(ctx context.Context, input XLSXInput, kind ImportKind, kindAware bool, options XLSXParseOptions) (result XLSXParseResult, returnErr error) {
	limits := options.Limits
	if limits == (ParserLimits{}) {
		limits = DefaultParserLimits()
	}
	if options.Consumer == nil {
		return XLSXParseResult{}, newCSVError(CSVErrorParserContract, ErrorReasonCSVParserContract, 0, 0, 0)
	}
	if limits.Timeout <= 0 {
		limits.Timeout = DefaultParserLimits().Timeout
	}
	transaction := beginParsedRowTransaction(ctx, limits.Timeout, options.Consumer)
	parseContext := transaction.context
	defer func() { transaction.finish(returnErr) }()
	if err := parseContext.Err(); err != nil {
		return XLSXParseResult{}, newCSVError(CSVErrorTimeout, ErrorReasonCSVTimeout, 0, 0, 0)
	}
	if input.SizeBytes < 0 || input.SizeBytes > limits.MaxFileBytes {
		return XLSXParseResult{}, newParserProblem(ProblemFileTooLarge, ErrorReasonFileTooLarge)
	}
	source, err := readBoundedXLSX(parseContext, input.Reader, limits.MaxFileBytes)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return XLSXParseResult{}, newCSVError(CSVErrorTimeout, ErrorReasonCSVTimeout, 0, 0, 0)
		}
		if errors.Is(err, errInputTooLarge) {
			return XLSXParseResult{}, newParserProblem(ProblemFileTooLarge, ErrorReasonFileTooLarge)
		}
		return XLSXParseResult{}, unsafeXLSXProblem()
	}
	if err := preflightXLSX(parseContext, source, limits); err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return XLSXParseResult{}, newCSVError(CSVErrorTimeout, ErrorReasonCSVTimeout, 0, 0, 0)
		}
		return XLSXParseResult{}, err
	}
	tempDir, err := os.MkdirTemp(options.tempRoot, "zapna-v2-033-xlsx-")
	if err != nil {
		return XLSXParseResult{}, unsafeXLSXProblem()
	}
	defer os.RemoveAll(tempDir)
	unzipLimit := limits.MaxFileBytes * maxXLSXExpansionRate
	xmlLimit := min(unzipLimit, maxXLSXXMLBytes)
	workbook, err := excelize.OpenReader(bytes.NewReader(source), excelize.Options{RawCellValue: true, UnzipSizeLimit: unzipLimit, UnzipXMLSizeLimit: xmlLimit, TmpDir: tempDir})
	if err != nil {
		return XLSXParseResult{}, unsafeXLSXProblem()
	}
	workbookOpen := true
	defer func() {
		if workbookOpen {
			_ = workbook.Close()
		}
	}()
	sheets := workbook.GetSheetList()
	if len(sheets) == 0 || len(sheets) > limits.MaxSheets {
		if len(sheets) > limits.MaxSheets {
			return XLSXParseResult{}, unsafeXLSXProblem()
		}
		return XLSXParseResult{}, newParserProblem(ProblemNoDataRows, ErrorReasonNoDataRows)
	}
	result.SourceSheets = slices.Clone(sheets)
	selectedSheets := sheets
	if options.SourceSheetName != "" {
		if !slices.Contains(sheets, options.SourceSheetName) {
			return XLSXParseResult{}, newParserProblem(ProblemNoDataRows, ErrorReasonNoDataRows)
		}
		selectedSheets = []string{options.SourceSheetName}
	}
	for _, sheet := range selectedSheets {
		visible, err := workbook.GetSheetVisible(sheet)
		if err != nil || !visible {
			return XLSXParseResult{}, unsafeXLSXProblem()
		}
		if err := parseXLSXSheet(parseContext, workbook, sheet, kind, kindAware, options.Identity, limits, options.HeaderRowNumber, &result, transaction); err != nil {
			return XLSXParseResult{}, err
		}
	}
	if result.RowCountStaged+result.RowCountError == 0 {
		return XLSXParseResult{}, newParserProblem(ProblemNoDataRows, ErrorReasonNoDataRows)
	}
	if err := workbook.Close(); err != nil {
		return XLSXParseResult{}, unsafeXLSXProblem()
	}
	workbookOpen = false
	if err := os.RemoveAll(tempDir); err != nil {
		return XLSXParseResult{}, unsafeXLSXProblem()
	}
	if err := transaction.commit(); err != nil {
		return XLSXParseResult{}, classifyConsumerError(parseContext, err, uint64(result.RowCountTotal), 0, 0) // #nosec G115 -- row count is non-negative and capped at 50,000
	}
	return result, nil
}

func readBoundedXLSX(ctx context.Context, reader io.ReadSeeker, maxBytes int64) ([]byte, error) {
	if reader == nil {
		return nil, io.ErrUnexpectedEOF
	}
	if _, err := reader.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	limited := &io.LimitedReader{R: reader, N: maxBytes + 1}
	var output bytes.Buffer
	buffer := make([]byte, 32*1024)
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		read, err := limited.Read(buffer)
		if read > 0 {
			output.Write(buffer[:read])
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	if int64(output.Len()) > maxBytes {
		return nil, errInputTooLarge
	}
	return output.Bytes(), nil
}

func parseXLSXSheet(ctx context.Context, workbook *excelize.File, sheet string, kind ImportKind, kindAware bool, identity ParserIdentity, limits ParserLimits, headerRowNumber uint64, result *XLSXParseResult, transaction parsedRowTransaction) (returnErr error) {
	rows, err := workbook.Rows(sheet)
	if err != nil {
		return unsafeXLSXProblem()
	}
	defer func() {
		if err := rows.Close(); returnErr == nil && err != nil {
			returnErr = unsafeXLSXProblem()
		}
	}()
	var assembler recordAssembler
	headerFound := false
	physicalRow := 0
	for rows.Next() {
		physicalRow++
		if err := ctx.Err(); err != nil {
			return newCSVError(CSVErrorTimeout, ErrorReasonCSVTimeout, uint64(result.RowCountTotal), physicalRow, 0) // #nosec G115 -- row count is non-negative and capped at 50,000
		}
		values, err := rows.Columns()
		if err != nil {
			return unsafeXLSXProblem()
		}
		result.CellsInspected += len(values)
		if result.CellsInspected > limits.MaxCells {
			return newCSVError(CSVErrorCellLimitExceeded, ErrorReasonCellLimitExceeded, uint64(result.RowCountTotal), physicalRow, 1) // #nosec G115 -- row count is non-negative and capped at 50,000
		}
		if !headerFound {
			if headerRowNumber > 0 && uint64(physicalRow) < headerRowNumber {
				continue
			}
			if recordIsBlank(values) || (headerRowNumber > 0 && uint64(physicalRow) != headerRowNumber) {
				if headerRowNumber > 0 {
					return newParserProblem(ProblemNoDataRows, ErrorReasonNoDataRows)
				}
				continue
			}
			if kindAware {
				assembler, err = newKindRecordAssembler(values, identity, kind)
			} else {
				assembler, err = newRecordAssembler(values, identity)
			}
			if err != nil {
				return err
			}
			headerFound = true
			continue
		}
		result.RowCountTotal++
		if result.RowCountTotal > limits.MaxRows {
			return newParserProblem(ProblemTooManyRows, ErrorReasonTooManyRows)
		}
		if recordIsBlank(values) {
			row, err := assembler.ignoredBlank(sheet, uint64(physicalRow)) // #nosec G115 -- XLSX physical row is positive and bounded by the file format
			if err != nil {
				return err
			}
			if err := transaction.consume(row); err != nil {
				return classifyConsumerError(ctx, err, uint64(result.RowCountTotal), physicalRow, 1) // #nosec G115 -- row count is non-negative and capped at 50,000
			}
			result.RowCountIgnoredBlank++
			continue
		}
		alignedValues, err := alignXLSXRow(values, len(assembler.headers))
		if err != nil {
			return err
		}
		row, err := assembler.assemble(sheet, uint64(physicalRow), alignedValues) // #nosec G115 -- XLSX physical row is positive and bounded by the file format
		if err != nil {
			return err
		}
		if err := transaction.consume(row); err != nil {
			return classifyConsumerError(ctx, err, uint64(result.RowCountTotal), physicalRow, 1) // #nosec G115 -- row count is non-negative and capped at 50,000
		}
		if row.RowState == RowStateParserError {
			result.RowCountError++
		} else {
			result.RowCountStaged++
		}
	}
	if !headerFound {
		return newParserProblem(ProblemNoDataRows, ErrorReasonNoDataRows)
	}
	if err := rows.Error(); err != nil {
		return unsafeXLSXProblem()
	}
	return nil
}

func alignXLSXRow(values []string, headerWidth int) ([]string, error) {
	if headerWidth <= 0 {
		return nil, newCSVError(CSVErrorParserContract, ErrorReasonHeaderValueAlignment, 0, 0, 0)
	}
	if len(values) <= headerWidth {
		aligned := make([]string, headerWidth)
		copy(aligned, values)
		return aligned, nil
	}
	for _, excess := range values[headerWidth:] {
		if !stringsTrimmedEmpty(excess) {
			return nil, newCSVError(CSVErrorParserContract, ErrorReasonHeaderValueAlignment, 0, 0, headerWidth+1)
		}
	}
	return slices.Clone(values[:headerWidth]), nil
}
