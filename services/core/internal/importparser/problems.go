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

var indexedHeaderPathPattern = regexp.MustCompile(`^headers\[[0-9]+\]$`)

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
	ErrorReasonUnsupportedCandidate      ErrorReason = "unsupported_candidate"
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
		return indexedHeaderPathPattern.MatchString(fieldPath)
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
		ErrorReasonUnsupportedCandidate:
		return true
	default:
		return false
	}
}

func validNormalizationErrorReason(reason ErrorReason) bool {
	return reason == ErrorReasonInvalidMoney || reason == ErrorReasonInvalidQuantity || reason == ErrorReasonUnsupportedCandidate
}
