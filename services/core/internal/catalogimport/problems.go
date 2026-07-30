package catalogimport

import (
	"errors"
	"fmt"
)

var ErrInvalidProblem = errors.New("catalog_import.invalid_problem")

type ProblemCode string

const (
	ProblemParseRunNotStaged            ProblemCode = "catalog_import.parse_run_not_staged"
	ProblemMappingProfileRequired       ProblemCode = "catalog_import.mapping_profile_required"
	ProblemValidationFailed             ProblemCode = "catalog_import.validation_failed"
	ProblemPriceAboveMRP                ProblemCode = "catalog_import.price_above_mrp"
	ProblemMissingRequiredField         ProblemCode = "catalog_import.missing_required_field"
	ProblemDuplicateIdentity            ProblemCode = "catalog_import.duplicate_identity"
	ProblemUnsafeImage                  ProblemCode = "catalog_import.unsafe_image"
	ProblemPreviewStale                 ProblemCode = "catalog_import.preview_stale"
	ProblemApprovalRequired             ProblemCode = "catalog_import.approval_required"
	ProblemApplyFailed                  ProblemCode = "catalog_import.apply_failed"
	ProblemStockObservationTimeRequired ProblemCode = "catalog_import.stock_observation_time_required"
	ProblemStockRebaseConflict          ProblemCode = "catalog_import.stock_rebase_conflict"
	ProblemFeatureDisabled              ProblemCode = "catalog_import.feature_disabled"
)

func ProblemCodes() []ProblemCode {
	return []ProblemCode{
		ProblemParseRunNotStaged,
		ProblemMappingProfileRequired,
		ProblemValidationFailed,
		ProblemPriceAboveMRP,
		ProblemMissingRequiredField,
		ProblemDuplicateIdentity,
		ProblemUnsafeImage,
		ProblemPreviewStale,
		ProblemApprovalRequired,
		ProblemApplyFailed,
		ProblemStockObservationTimeRequired,
		ProblemStockRebaseConflict,
		ProblemFeatureDisabled,
	}
}

func (code ProblemCode) Error() string {
	return string(code)
}

func (code ProblemCode) Valid() bool {
	switch code {
	case ProblemParseRunNotStaged,
		ProblemMappingProfileRequired,
		ProblemValidationFailed,
		ProblemPriceAboveMRP,
		ProblemMissingRequiredField,
		ProblemDuplicateIdentity,
		ProblemUnsafeImage,
		ProblemPreviewStale,
		ProblemApprovalRequired,
		ProblemApplyFailed,
		ProblemStockObservationTimeRequired,
		ProblemStockRebaseConflict,
		ProblemFeatureDisabled:
		return true
	default:
		return false
	}
}

type ProblemField string

const (
	ProblemFieldParseRun          ProblemField = "parse_run"
	ProblemFieldMappingProfile    ProblemField = "mapping_profile"
	ProblemFieldRow               ProblemField = "row"
	ProblemFieldPrice             ProblemField = "price"
	ProblemFieldImage             ProblemField = "image"
	ProblemFieldPreview           ProblemField = "preview"
	ProblemFieldApproval          ProblemField = "approval"
	ProblemFieldApply             ProblemField = "apply"
	ProblemFieldSourceObservation ProblemField = "source_observation"
	ProblemFieldStockRebase       ProblemField = "stock_rebase"
	ProblemFieldGuard             ProblemField = "guard"
)

func (field ProblemField) Valid() bool {
	switch field {
	case ProblemFieldParseRun,
		ProblemFieldMappingProfile,
		ProblemFieldRow,
		ProblemFieldPrice,
		ProblemFieldImage,
		ProblemFieldPreview,
		ProblemFieldApproval,
		ProblemFieldApply,
		ProblemFieldSourceObservation,
		ProblemFieldStockRebase,
		ProblemFieldGuard:
		return true
	default:
		return false
	}
}

type ProblemReason string

const (
	ProblemReasonParseRunNotStaged   ProblemReason = "parse_run_not_staged"
	ProblemReasonMappingRequired     ProblemReason = "mapping_profile_required"
	ProblemReasonValidationFailed    ProblemReason = "validation_failed"
	ProblemReasonPriceAboveMRP       ProblemReason = "price_above_mrp"
	ProblemReasonRequiredField       ProblemReason = "missing_required_field"
	ProblemReasonDuplicateIdentity   ProblemReason = "duplicate_identity"
	ProblemReasonUnsafeImage         ProblemReason = "unsafe_image"
	ProblemReasonPreviewStale        ProblemReason = "preview_stale"
	ProblemReasonApprovalRequired    ProblemReason = "approval_required"
	ProblemReasonApplyFailed         ProblemReason = "apply_failed"
	ProblemReasonObservationRequired ProblemReason = "stock_observation_time_required"
	ProblemReasonStockRebaseConflict ProblemReason = "stock_rebase_conflict"
	ProblemReasonGuardDisabled       ProblemReason = "guard_disabled"
	ProblemReasonEmergencyPaused     ProblemReason = "emergency_paused"
	ProblemReasonUnknownAction       ProblemReason = "unknown_action"
)

func (reason ProblemReason) Valid() bool {
	switch reason {
	case ProblemReasonParseRunNotStaged,
		ProblemReasonMappingRequired,
		ProblemReasonValidationFailed,
		ProblemReasonPriceAboveMRP,
		ProblemReasonRequiredField,
		ProblemReasonDuplicateIdentity,
		ProblemReasonUnsafeImage,
		ProblemReasonPreviewStale,
		ProblemReasonApprovalRequired,
		ProblemReasonApplyFailed,
		ProblemReasonObservationRequired,
		ProblemReasonStockRebaseConflict,
		ProblemReasonGuardDisabled,
		ProblemReasonEmergencyPaused,
		ProblemReasonUnknownAction:
		return true
	default:
		return false
	}
}

type Problem struct {
	code   ProblemCode
	field  ProblemField
	reason ProblemReason
}

func NewProblem(code ProblemCode, field ProblemField, reason ProblemReason) (Problem, error) {
	if !code.Valid() || !field.Valid() || !reason.Valid() {
		return Problem{}, fmt.Errorf("%w: invalid closed problem metadata", ErrInvalidProblem)
	}
	return Problem{code: code, field: field, reason: reason}, nil
}

func (problem Problem) Error() string {
	if !problem.code.Valid() {
		return ErrInvalidProblem.Error()
	}
	return problem.code.Error()
}

func (problem Problem) Unwrap() error {
	if !problem.code.Valid() {
		return ErrInvalidProblem
	}
	return problem.code
}

func (problem Problem) Code() ProblemCode {
	if !problem.code.Valid() {
		return ""
	}
	return problem.code
}

func (problem Problem) SafeFacts() map[string]string {
	if !problem.code.Valid() || !problem.field.Valid() || !problem.reason.Valid() {
		return map[string]string{}
	}
	return map[string]string{
		"field":  string(problem.field),
		"reason": string(problem.reason),
	}
}
