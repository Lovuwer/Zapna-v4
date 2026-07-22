package orderlifecycle

const (
	ProblemRequestValidationFailed  = "request.validation_failed"
	ProblemObjectVersionConflict    = "object.version_conflict"
	ProblemStateInvalidTransition   = "state.invalid_transition"
	ProblemCancellationWindowClosed = "order.cancellation_window_closed"
	ProblemActionDisabled           = "order.action_disabled"
)
