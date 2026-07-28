package importparser

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
)

type ProblemCode string

const (
	ProblemUploadNotReady      ProblemCode = "import_parser.upload_not_ready"
	ProblemUnsupportedFileType ProblemCode = "import_parser.unsupported_file_type"
	ProblemFileTooLarge        ProblemCode = "import_parser.file_too_large"
	ProblemTooManyRows         ProblemCode = "import_parser.too_many_rows"
	ProblemUnsafeXLSXFeatures  ProblemCode = "import_parser.unsafe_xlsx_features"
	ProblemDuplicateHeaders    ProblemCode = "import_parser.duplicate_headers"
	ProblemNoDataRows          ProblemCode = "import_parser.no_data_rows"
	ProblemWrongStoreOrOutlet  ProblemCode = "import_parser.wrong_store_or_outlet"
	ProblemFeatureDisabled     ProblemCode = "import_parser.feature_disabled"
	problemUnknown             ProblemCode = "import_parser.unknown"
)

func (code ProblemCode) Error() string {
	if !validProblemCode(code) {
		return string(problemUnknown)
	}
	return string(code)
}

func (code ProblemCode) ProblemCode() ProblemCode { return code }

var publicProblemCodes = []ProblemCode{
	ProblemUploadNotReady,
	ProblemUnsupportedFileType,
	ProblemFileTooLarge,
	ProblemTooManyRows,
	ProblemUnsafeXLSXFeatures,
	ProblemDuplicateHeaders,
	ProblemNoDataRows,
	ProblemWrongStoreOrOutlet,
	ProblemFeatureDisabled,
}

func PublicProblemCodes() []ProblemCode {
	return slices.Clone(publicProblemCodes)
}

var indexedFieldPathPattern = regexp.MustCompile(`^(?:headers|raw_values)\[[0-9]+\]$`)

type ErrorReason string

const (
	ErrorReasonInvalidFieldPath          ErrorReason = "invalid_field_path"
	ErrorReasonInvalidMetadata           ErrorReason = "invalid_error_metadata"
	ErrorReasonNormalizedHeaderCollision ErrorReason = "normalized_header_collision"
	ErrorReasonMissingSourceSheet        ErrorReason = "missing_source_sheet"
	ErrorReasonRowMustBeOneBased         ErrorReason = "row_must_be_one_based"
	ErrorReasonHeaderValueAlignment      ErrorReason = "header_value_alignment"
	ErrorReasonInvalidMoney              ErrorReason = "invalid_money"
	ErrorReasonInvalidQuantity           ErrorReason = "invalid_quantity"
	ErrorReasonWholePackQuantityRequired ErrorReason = "whole_pack_quantity_required"
	ErrorReasonUnsupportedCandidate      ErrorReason = "unsupported_candidate"
	ErrorReasonCSVEncodingUnsupported    ErrorReason = "csv_encoding_unsupported"
	ErrorReasonCSVMalformed              ErrorReason = "csv_malformed"
	ErrorReasonCSVParserContract         ErrorReason = "csv_parser_contract_invalid"
	ErrorReasonMissingHeader             ErrorReason = "missing_header"
	ErrorReasonNoDataRows                ErrorReason = "no_data_rows"
	ErrorReasonFileTooLarge              ErrorReason = "file_too_large"
	ErrorReasonTooManyRows               ErrorReason = "too_many_rows"
	ErrorReasonCellLimitExceeded         ErrorReason = "cell_limit_exceeded"
	ErrorReasonCSVTimeout                ErrorReason = "csv_timeout"
	ErrorReasonXLSXUnsafe                ErrorReason = "xlsx_unsafe"
)

type FieldError struct {
	code      ProblemCode
	fieldPath string
	reason    ErrorReason
}

func NewFieldError(code ProblemCode, fieldPath, reasonCode string) FieldError {
	if !validProblemCode(code) {
		return FieldError{code: problemUnknown, fieldPath: "field", reason: ErrorReasonInvalidMetadata}
	}
	if !validFieldPath(fieldPath) {
		return FieldError{code: code, fieldPath: "field", reason: ErrorReasonInvalidFieldPath}
	}
	reason := ErrorReason(reasonCode)
	if !validErrorReason(reason) {
		return FieldError{code: code, fieldPath: "field", reason: ErrorReasonInvalidMetadata}
	}
	return FieldError{code: code, fieldPath: fieldPath, reason: reason}
}

func (err FieldError) Error() string {
	return fmt.Sprintf("%s field=%s reason=%s", err.code.Error(), err.fieldPath, err.reason)
}

func (err FieldError) Unwrap() error { return err.code }

func (err FieldError) ProblemCode() ProblemCode { return err.code }

func (err FieldError) SafeFieldPath() string { return err.fieldPath }

func (err FieldError) SafeReason() ErrorReason { return err.reason }

func IsProblem(err error, code ProblemCode) bool {
	return validProblemCode(code) && errors.Is(err, code)
}

func ProblemCodeOf(err error) (ProblemCode, bool) {
	var coded interface{ ProblemCode() ProblemCode }
	if !errors.As(err, &coded) {
		return "", false
	}
	code := coded.ProblemCode()
	if !validProblemCode(code) {
		return "", false
	}
	return code, true
}

func FieldPathOf(err error) (string, bool) {
	var detailed interface{ SafeFieldPath() string }
	if !errors.As(err, &detailed) {
		return "", false
	}
	fieldPath := detailed.SafeFieldPath()
	if !validFieldPath(fieldPath) {
		return "", false
	}
	return fieldPath, true
}

func ErrorReasonOf(err error) (ErrorReason, bool) {
	var reasoned interface{ SafeReason() ErrorReason }
	if !errors.As(err, &reasoned) {
		return "", false
	}
	reason := reasoned.SafeReason()
	if !validErrorReason(reason) {
		return "", false
	}
	return reason, true
}

type CSVErrorCode string

const (
	CSVErrorEncodingUnsupported CSVErrorCode = "import_parser.encoding_unsupported"
	CSVErrorMalformed           CSVErrorCode = "import_parser.csv_malformed"
	CSVErrorParserContract      CSVErrorCode = "import_parser.parser_contract_invalid"
	CSVErrorCellLimitExceeded   CSVErrorCode = "import_parser.cell_limit_exceeded"
	CSVErrorTimeout             CSVErrorCode = "import_parser.timeout"
)

type csvError struct {
	code          CSVErrorCode
	reason        ErrorReason
	logicalRecord uint64
	line          int
	column        int
}

func newCSVError(code CSVErrorCode, reason ErrorReason, logicalRecord uint64, line, column int) csvError {
	if !validCSVErrorCode(code) {
		code = CSVErrorParserContract
	}
	if !validErrorReason(reason) {
		reason = ErrorReasonInvalidMetadata
	}
	return csvError{code: code, reason: reason, logicalRecord: logicalRecord, line: line, column: column}
}

func (err csvError) Error() string {
	return fmt.Sprintf("%s reason=%s record=%d line=%d column=%d", err.code, err.reason, err.logicalRecord, err.line, err.column)
}

func (err csvError) CSVErrorCode() CSVErrorCode { return err.code }

func (err csvError) SafeReason() ErrorReason { return err.reason }

func CSVErrorCodeOf(err error) (CSVErrorCode, bool) {
	var coded interface{ CSVErrorCode() CSVErrorCode }
	if !errors.As(err, &coded) {
		return "", false
	}
	code := coded.CSVErrorCode()
	if !validCSVErrorCode(code) {
		return "", false
	}
	return code, true
}

type parserProblem struct {
	code   ProblemCode
	reason ErrorReason
}

func newParserProblem(code ProblemCode, reason ErrorReason) parserProblem {
	if !validProblemCode(code) {
		code = problemUnknown
	}
	if !validErrorReason(reason) {
		reason = ErrorReasonInvalidMetadata
	}
	return parserProblem{code: code, reason: reason}
}

func (err parserProblem) Error() string {
	return fmt.Sprintf("%s reason=%s", err.code.Error(), err.reason)
}

func (err parserProblem) Unwrap() error { return err.code }

func (err parserProblem) ProblemCode() ProblemCode { return err.code }

func (err parserProblem) SafeReason() ErrorReason { return err.reason }

type normalizationError struct {
	candidate CandidateKey
	reason    ErrorReason
}

func newNormalizationError(candidate CandidateKey, reason ErrorReason) normalizationError {
	if !validCandidateKey(candidate) {
		candidate = ""
	}
	if !validNormalizationErrorReason(reason) {
		reason = ErrorReasonInvalidMetadata
	}
	return normalizationError{candidate: candidate, reason: reason}
}

func (err normalizationError) Error() string {
	candidate := "unknown"
	if validCandidateKey(err.candidate) {
		candidate = string(err.candidate)
	}
	return fmt.Sprintf("import_parser.normalization_failed candidate=%s reason=%s", candidate, err.reason)
}

func (err normalizationError) SafeReason() ErrorReason { return err.reason }

func validProblemCode(code ProblemCode) bool {
	return slices.Contains(publicProblemCodes, code)
}

func validFieldPath(fieldPath string) bool {
	switch fieldPath {
	case "field", "source_sheet", "source_row", "raw_values":
		return true
	default:
		return indexedFieldPathPattern.MatchString(fieldPath)
	}
}

func validErrorReason(reason ErrorReason) bool {
	switch reason {
	case ErrorReasonInvalidFieldPath,
		ErrorReasonInvalidMetadata,
		ErrorReasonNormalizedHeaderCollision,
		ErrorReasonMissingSourceSheet,
		ErrorReasonRowMustBeOneBased,
		ErrorReasonHeaderValueAlignment,
		ErrorReasonInvalidMoney,
		ErrorReasonInvalidQuantity,
		ErrorReasonWholePackQuantityRequired,
		ErrorReasonUnsupportedCandidate,
		ErrorReasonCSVEncodingUnsupported,
		ErrorReasonCSVMalformed,
		ErrorReasonCSVParserContract,
		ErrorReasonMissingHeader,
		ErrorReasonNoDataRows,
		ErrorReasonFileTooLarge,
		ErrorReasonTooManyRows,
		ErrorReasonCellLimitExceeded,
		ErrorReasonCSVTimeout,
		ErrorReasonXLSXUnsafe:
		return true
	default:
		return false
	}
}

func validNormalizationErrorReason(reason ErrorReason) bool {
	return reason == ErrorReasonInvalidMoney || reason == ErrorReasonInvalidQuantity || reason == ErrorReasonUnsupportedCandidate
}

func validCSVErrorCode(code CSVErrorCode) bool {
	return code == CSVErrorEncodingUnsupported || code == CSVErrorMalformed || code == CSVErrorParserContract || code == CSVErrorCellLimitExceeded || code == CSVErrorTimeout
}
