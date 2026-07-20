package picking

type ProblemCode string

const (
	ProblemReleaseNotReached      ProblemCode = "picker.release_not_reached"
	ProblemClaimConflict          ProblemCode = "picker.claim_conflict"
	ProblemObjectNotFound         ProblemCode = "object.not_found"
	ProblemObjectVersionConflict  ProblemCode = "object.version_conflict"
	ProblemStateInvalidTransition ProblemCode = "state.invalid_transition"
	ProblemPermissionDenied       ProblemCode = "permission.denied"
)

type Problem struct {
	Code ProblemCode
}

func (problem Problem) Error() string {
	return string(problem.Code)
}

func newProblem(code ProblemCode) error {
	return Problem{Code: code}
}
