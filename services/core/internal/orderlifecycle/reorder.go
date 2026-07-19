package orderlifecycle

type ReorderDecision struct {
	Allowed       bool
	RejectionCode string
	SourceOrderID string
}

func EvaluateReorder(order OrderFacts, guards Guards) ReorderDecision {
	if order.Validate() != nil {
		return ReorderDecision{RejectionCode: ProblemRequestValidationFailed}
	}
	if !guards.ReorderEnabled {
		return ReorderDecision{RejectionCode: ProblemActionDisabled}
	}
	return ReorderDecision{Allowed: true, SourceOrderID: order.OrderID}
}
