package uploadrc

import "errors"

type CandidateFailureStage string

const (
	CandidateFailureConfiguration CandidateFailureStage = "configuration"
	CandidateFailureBootstrap     CandidateFailureStage = "bootstrap"
	CandidateFailureCreate        CandidateFailureStage = "create"
	CandidateFailureTransfer      CandidateFailureStage = "transfer"
	CandidateFailureFinalize      CandidateFailureStage = "finalize"
	CandidateFailureEvidence      CandidateFailureStage = "evidence"
	CandidateFailureUnknown       CandidateFailureStage = "unknown"
)

type candidateFailureError struct {
	stage          CandidateFailureStage
	classification error
	cause          error
}

func (failure *candidateFailureError) Error() string {
	return "cache candidate failed at " + string(failure.stage)
}

func (failure *candidateFailureError) Unwrap() []error {
	values := make([]error, 0, 2)
	if failure.classification != nil {
		values = append(values, failure.classification)
	}
	if failure.cause != nil {
		values = append(values, failure.cause)
	}
	return values
}

func candidateFailure(stage CandidateFailureStage, classification error, cause error) error {
	return &candidateFailureError{stage: allowlistedCandidateFailureStage(stage), classification: classification, cause: cause}
}

func CandidateFailureStageOf(err error) CandidateFailureStage {
	var failure *candidateFailureError
	if errors.As(err, &failure) {
		return allowlistedCandidateFailureStage(failure.stage)
	}
	if errors.Is(err, ErrCandidateConfiguration) {
		return CandidateFailureConfiguration
	}
	return CandidateFailureUnknown
}

func allowlistedCandidateFailureStage(stage CandidateFailureStage) CandidateFailureStage {
	switch stage {
	case CandidateFailureConfiguration, CandidateFailureBootstrap, CandidateFailureCreate,
		CandidateFailureTransfer, CandidateFailureFinalize, CandidateFailureEvidence:
		return stage
	default:
		return CandidateFailureUnknown
	}
}
