package importparser

import (
	"errors"
	"fmt"
	"regexp"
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
)

func (code ProblemCode) Error() string { return string(code) }

func PublicProblemCodes() []ProblemCode {
	return []ProblemCode{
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
}

var (
	safeFieldPathPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(?:\[[0-9]+\])?(?:\.[a-z][a-z0-9_]*(?:\[[0-9]+\])?)*$`)
	safeReasonPattern    = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
)

type FieldError struct {
	Code       ProblemCode
	FieldPath  string
	ReasonCode string
}

func NewFieldError(code ProblemCode, fieldPath, reasonCode string) FieldError {
	if !safeFieldPathPattern.MatchString(fieldPath) || !safeReasonPattern.MatchString(reasonCode) {
		return FieldError{Code: code, FieldPath: "field", ReasonCode: "invalid_field_path"}
	}
	return FieldError{Code: code, FieldPath: fieldPath, ReasonCode: reasonCode}
}

func (err FieldError) Error() string {
	return fmt.Sprintf("%s field=%s reason=%s", err.Code, err.FieldPath, err.ReasonCode)
}

func (err FieldError) Unwrap() error { return err.Code }

func IsProblem(err error, code ProblemCode) bool { return errors.Is(err, code) }

type NormalizationError struct {
	Candidate CandidateKey
	Reason    string
}

func (err NormalizationError) Error() string {
	candidate := "unknown"
	if validCandidateKey(err.Candidate) {
		candidate = string(err.Candidate)
	}
	return fmt.Sprintf("import_parser.normalization_failed candidate=%s reason=%s", candidate, err.Reason)
}
