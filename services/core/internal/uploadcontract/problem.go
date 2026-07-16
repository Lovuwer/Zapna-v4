package uploadcontract

import "net/http"

// ProblemCode is a stable upload-domain wire code shared by domain policy and
// the central API problem registry.
type ProblemCode string

func (code ProblemCode) Error() string { return string(code) }

const (
	ProblemKindNotAllowed        ProblemCode = "upload.kind_not_allowed"
	ProblemContentTypeNotAllowed ProblemCode = "upload.content_type_not_allowed"
	ProblemSizeLimitExceeded     ProblemCode = "upload.size_limit_exceeded"
	ProblemChecksumMismatch      ProblemCode = "upload.checksum_mismatch"
	ProblemNotFinalized          ProblemCode = "upload.not_finalized"
	ProblemScanPending           ProblemCode = "upload.scan_pending"
	ProblemQuarantined           ProblemCode = "upload.quarantined"
	ProblemDeleted               ProblemCode = "upload.deleted"
	ProblemWrongStoreOrOutlet    ProblemCode = "upload.wrong_store_or_outlet"
	ProblemFeatureDisabled       ProblemCode = "upload.feature_disabled"
)

// ProblemSpec defines the privacy-safe HTTP contract for one stable upload
// problem. Details are intentionally generic and contain no object, actor, or
// provider data.
type ProblemSpec struct {
	Code      ProblemCode
	Title     string
	Status    int
	Retryable bool
	Detail    string
}

var problemSpecs = [...]ProblemSpec{
	{Code: ProblemKindNotAllowed, Title: "Upload kind not allowed", Status: http.StatusUnprocessableEntity, Detail: "The upload kind is not allowed."},
	{Code: ProblemContentTypeNotAllowed, Title: "Upload content type not allowed", Status: http.StatusUnsupportedMediaType, Detail: "The upload content type is not allowed."},
	{Code: ProblemSizeLimitExceeded, Title: "Upload size limit exceeded", Status: http.StatusRequestEntityTooLarge, Detail: "The upload exceeds the allowed size."},
	{Code: ProblemChecksumMismatch, Title: "Upload checksum mismatch", Status: http.StatusUnprocessableEntity, Detail: "The upload checksum does not match."},
	{Code: ProblemNotFinalized, Title: "Upload not finalized", Status: http.StatusConflict, Retryable: true, Detail: "The upload has not been finalized."},
	{Code: ProblemScanPending, Title: "Upload scan pending", Status: http.StatusConflict, Retryable: true, Detail: "The upload scan is not complete."},
	{Code: ProblemQuarantined, Title: "Upload quarantined", Status: http.StatusConflict, Detail: "The upload is quarantined."},
	{Code: ProblemDeleted, Title: "Not found", Status: http.StatusNotFound, Detail: "The requested upload was not found."},
	{Code: ProblemWrongStoreOrOutlet, Title: "Not found", Status: http.StatusNotFound, Detail: "The requested upload was not found."},
	{Code: ProblemFeatureDisabled, Title: "Upload temporarily unavailable", Status: http.StatusServiceUnavailable, Retryable: true, Detail: "New upload work is temporarily unavailable."},
}

// ProblemSpecs returns a defensive copy so callers cannot mutate the canonical
// upload problem registry.
func ProblemSpecs() []ProblemSpec {
	return append([]ProblemSpec(nil), problemSpecs[:]...)
}
