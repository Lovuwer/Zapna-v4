package orderlifecycle

type PaymentCommandKind string

const (
	PaymentApplyFact PaymentCommandKind = "apply_fact"
	PaymentExpire    PaymentCommandKind = "expire"
)

type PaymentFactKind string

const (
	PaymentCaptureVerified PaymentFactKind = "capture_verified"
	PaymentCaptureFailed   PaymentFactKind = "capture_failed"
	PaymentRefundPending   PaymentFactKind = "refund_pending"
	PaymentRefundSucceeded PaymentFactKind = "refund_succeeded"
	PaymentRefundFailed    PaymentFactKind = "refund_failed"
)

type PaymentFact struct {
	Kind          PaymentFactKind
	AmountPaise   int64
	RefundedPaise int64
}

type PaymentCommand struct {
	Kind PaymentCommandKind
	Meta FactMetadata
	Fact *PaymentFact
}

func DecidePayment(order OrderFacts, command PaymentCommand) Decision {
	if order.Validate() != nil || command.Meta.Validate() != nil {
		return reject(ProblemRequestValidationFailed)
	}
	if command.Meta.ExpectedOrderVersion != order.Version {
		return reject(ProblemObjectVersionConflict)
	}

	switch command.Kind {
	case PaymentApplyFact:
		if command.Fact == nil {
			return reject(ProblemRequestValidationFailed)
		}
		if command.Meta.Producer != "v2-012" {
			return reject(ProblemRequestValidationFailed)
		}
		if command.Fact.Kind == PaymentCaptureVerified && order.PaymentState == PaymentStateCaptured {
			return reject(ProblemStateInvalidTransition)
		}
		if !validPaymentProjection(order, command.Fact) {
			return reject(ProblemRequestValidationFailed)
		}
		return decidePaymentFact(order, command)
	case PaymentExpire:
		if command.Fact != nil {
			return reject(ProblemRequestValidationFailed)
		}
		if command.Meta.Producer != "v2-068" {
			return reject(ProblemRequestValidationFailed)
		}
		return decidePaymentExpiry(order, command)
	default:
		return reject(ProblemRequestValidationFailed)
	}
}

func decidePaymentFact(order OrderFacts, command PaymentCommand) Decision {
	if command.Meta.VerifiedAt == nil || command.Meta.VerifiedAt.IsZero() {
		return reject(ProblemRequestValidationFailed)
	}
	if order.PaymentMode != PaymentModeRazorpay {
		return reject(ProblemStateInvalidTransition)
	}

	switch command.Fact.Kind {
	case PaymentCaptureVerified:
		return decideCaptureVerified(order, command)
	case PaymentCaptureFailed:
		if command.Fact.AmountPaise != 0 {
			return reject(ProblemRequestValidationFailed)
		}
		if order.State != StateAwaitingPayment || order.PaymentState == PaymentStateFailed {
			return reject(ProblemStateInvalidTransition)
		}
		return accept("", nil, Effect{Kind: EffectSetPaymentState, PaymentState: PaymentStateFailed})
	case PaymentRefundPending:
		return decideRefundFact(order, *command.Fact)
	case PaymentRefundSucceeded:
		return decideRefundFact(order, *command.Fact)
	case PaymentRefundFailed:
		return decideRefundFact(order, *command.Fact)
	default:
		return reject(ProblemRequestValidationFailed)
	}
}

func decideCaptureVerified(order OrderFacts, command PaymentCommand) Decision {
	if command.Fact.AmountPaise <= 0 || command.Fact.AmountPaise != order.FrozenTotalPaise {
		return reject(ProblemRequestValidationFailed)
	}
	if order.PaymentState == PaymentStateCaptured {
		return reject(ProblemStateInvalidTransition)
	}

	effects := []Effect{
		{Kind: EffectSetPaymentState, PaymentState: PaymentStateCaptured},
		{Kind: EffectSetCapturedPaise, AmountPaise: command.Fact.AmountPaise},
	}
	switch order.State {
	case StateAwaitingPayment:
		if order.ExpiresAt == nil {
			return reject(ProblemRequestValidationFailed)
		}
		if !command.Meta.OccurredAt.Before(*order.ExpiresAt) {
			effects = append(effects, releasePaymentCommitments(order)...)
			effects = append(effects, Effect{
				Kind:          EffectRequestRefundIntent,
				RefundTrigger: "late_capture_after_closed_order",
			})
			return accept(StatePaymentExpired, []StateTransition{{
				Previous: StateAwaitingPayment,
				Next:     StatePaymentExpired,
				Reason:   "payment.expired",
			}}, effects...)
		}
		return accept(StateScheduled, []StateTransition{
			{Previous: StateAwaitingPayment, Next: StateConfirmed, Reason: "payment.capture_verified"},
			{Previous: StateConfirmed, Next: StateScheduled, Reason: "payment.capture_verified"},
		}, effects...)
	case StatePaymentExpired, StateCancelled:
		effects = append(effects, Effect{
			Kind:          EffectRequestRefundIntent,
			RefundTrigger: "late_capture_after_closed_order",
		})
		return accept("", nil, effects...)
	default:
		return reject(ProblemStateInvalidTransition)
	}
}

func decideRefundFact(order OrderFacts, fact PaymentFact) Decision {
	next := RefundStatePending
	if fact.RefundedPaise == order.AllocatedRefundPaise {
		next = RefundStateRefunded
	} else if fact.Kind == PaymentRefundFailed {
		next = RefundStateFailed
	}
	if order.RefundState == next && order.RefundedPaise == fact.RefundedPaise {
		return accept("", nil)
	}
	return accept("", nil, Effect{
		Kind:          EffectSetRefundState,
		RefundState:   next,
		RefundedPaise: fact.RefundedPaise,
	})
}

func decidePaymentExpiry(order OrderFacts, command PaymentCommand) Decision {
	if order.State != StateAwaitingPayment {
		return reject(ProblemStateInvalidTransition)
	}
	if order.PaymentMode != PaymentModeRazorpay ||
		(order.PaymentState != PaymentStateAwaitingCapture && order.PaymentState != PaymentStateFailed) ||
		order.CapturedPaise != 0 ||
		order.AllocatedRefundPaise != 0 ||
		order.RefundState != RefundStateNone {
		return reject(ProblemRequestValidationFailed)
	}
	if order.ExpiresAt == nil || command.Meta.OccurredAt.Before(*order.ExpiresAt) {
		return reject(ProblemStateInvalidTransition)
	}

	return accept(StatePaymentExpired, []StateTransition{{
		Previous: StateAwaitingPayment,
		Next:     StatePaymentExpired,
		Reason:   "payment.expired",
	}}, releasePaymentCommitments(order)...)
}

func releasePaymentCommitments(order OrderFacts) []Effect {
	effects := []Effect{{Kind: EffectReleaseAllStock}}
	if order.WindowBooked {
		effects = append(effects, Effect{Kind: EffectReleaseWindow})
	}
	if order.PickerTaskExists {
		effects = append(effects, Effect{Kind: EffectCancelPickingTask})
	}
	return effects
}

func validPaymentProjection(order OrderFacts, fact *PaymentFact) bool {
	switch order.PaymentMode {
	case PaymentModeCOD, PaymentModePayAtPickup:
		return order.PaymentState == PaymentStateNotRequired &&
			order.CapturedPaise == 0 &&
			order.AllocatedRefundPaise == 0 &&
			order.RefundedPaise == 0 &&
			order.RefundState == RefundStateNone
	case PaymentModeRazorpay:
	default:
		return false
	}

	switch order.PaymentState {
	case PaymentStateAwaitingCapture, PaymentStateFailed:
		if order.CapturedPaise != 0 || order.AllocatedRefundPaise != 0 ||
			order.RefundedPaise != 0 || order.RefundState != RefundStateNone {
			return false
		}
	case PaymentStateCaptured:
		if order.CapturedPaise <= 0 || order.CapturedPaise != order.FrozenTotalPaise {
			return false
		}
	default:
		return false
	}
	if order.RefundState != RefundStateNone && order.AllocatedRefundPaise == 0 {
		return false
	}
	if fact == nil {
		return true
	}

	switch fact.Kind {
	case PaymentCaptureFailed:
		return order.PaymentState == PaymentStateAwaitingCapture && fact.RefundedPaise == 0
	case PaymentCaptureVerified:
		return order.CapturedPaise == 0 &&
			fact.RefundedPaise == 0 &&
			(order.PaymentState == PaymentStateAwaitingCapture || order.PaymentState == PaymentStateFailed)
	case PaymentRefundPending, PaymentRefundSucceeded, PaymentRefundFailed:
		if order.PaymentState != PaymentStateCaptured ||
			order.CapturedPaise <= 0 ||
			order.AllocatedRefundPaise <= 0 ||
			fact.AmountPaise <= 0 ||
			fact.AmountPaise > order.AllocatedRefundPaise ||
			fact.RefundedPaise < order.RefundedPaise ||
			fact.RefundedPaise > order.AllocatedRefundPaise {
			return false
		}
		if fact.Kind != PaymentRefundSucceeded {
			return fact.RefundedPaise == order.RefundedPaise
		}
		increase := fact.RefundedPaise - order.RefundedPaise
		return increase == 0 || increase == fact.AmountPaise
	default:
		return true
	}
}
