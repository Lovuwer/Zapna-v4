package uploads

import (
	"github.com/zapna/core/internal/domainvalidation"
	"github.com/zapna/core/internal/uploadcontract"
)

type ProblemCode = uploadcontract.ProblemCode

const (
	ProblemKindNotAllowed        = uploadcontract.ProblemKindNotAllowed
	ProblemContentTypeNotAllowed = uploadcontract.ProblemContentTypeNotAllowed
	ProblemSizeLimitExceeded     = uploadcontract.ProblemSizeLimitExceeded
	ProblemChecksumMismatch      = uploadcontract.ProblemChecksumMismatch
	ProblemNotFinalized          = uploadcontract.ProblemNotFinalized
	ProblemScanPending           = uploadcontract.ProblemScanPending
	ProblemQuarantined           = uploadcontract.ProblemQuarantined
	ProblemDeleted               = uploadcontract.ProblemDeleted
	ProblemWrongStoreOrOutlet    = uploadcontract.ProblemWrongStoreOrOutlet
	ProblemFeatureDisabled       = uploadcontract.ProblemFeatureDisabled

	ProblemRequestValidationFailed ProblemCode = "request.validation_failed"
	ProblemStateInvalidTransition  ProblemCode = "state.invalid_transition"
	ProblemPermissionDenied        ProblemCode = "permission.denied"
	ProblemObjectNotFound          ProblemCode = "object.not_found"
	ProblemIdempotencyKeyMissing   ProblemCode = "idempotency.key_missing"
	ProblemAuditUnavailable        ProblemCode = "audit.write_unavailable"
	ProblemInternal                ProblemCode = "system.internal"
)

type ValidationIssue = domainvalidation.Issue[ProblemCode]
type ValidationResult = domainvalidation.Result[ProblemCode]

func ProblemCodes() []ProblemCode {
	specs := uploadcontract.ProblemSpecs()
	codes := make([]ProblemCode, len(specs))
	for i, spec := range specs {
		codes[i] = spec.Code
	}
	return codes
}

func validResult() ValidationResult {
	return domainvalidation.OK[ProblemCode]()
}

func invalid(code ProblemCode, field string, reason string) ValidationResult {
	return domainvalidation.Problem(code, field, reason)
}
