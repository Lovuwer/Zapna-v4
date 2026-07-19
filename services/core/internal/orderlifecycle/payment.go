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
	Kind        PaymentFactKind
	AmountPaise int64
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
		return decidePaymentFact(order, command)
	case PaymentExpire:
		if command.Fact != nil {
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
		return decideRefundFact(order, command.Fact.AmountPaise, RefundStatePending)
	case PaymentRefundSucceeded:
		return decideRefundFact(order, command.Fact.AmountPaise, RefundStateRefunded)
	case PaymentRefundFailed:
		return decideRefundFact(order, command.Fact.AmountPaise, RefundStateFailed)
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
		if order.ExpiresAt == nil || !command.Meta.OccurredAt.Before(*order.ExpiresAt) {
			return reject(ProblemStateInvalidTransition)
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

func decideRefundFact(order OrderFacts, amountPaise int64, next RefundState) Decision {
	if amountPaise <= 0 || amountPaise > order.CapturedPaise {
		return reject(ProblemRequestValidationFailed)
	}
	if order.PaymentState != PaymentStateCaptured || order.RefundState == next ||
		order.RefundState == RefundStateRefunded {
		return reject(ProblemStateInvalidTransition)
	}
	return accept("", nil, Effect{Kind: EffectSetRefundState, RefundState: next})
}

func decidePaymentExpiry(order OrderFacts, command PaymentCommand) Decision {
	if order.State != StateAwaitingPayment || order.ExpiresAt == nil ||
		command.Meta.OccurredAt.Before(*order.ExpiresAt) {
		return reject(ProblemStateInvalidTransition)
	}

	effects := []Effect{{Kind: EffectReleaseAllStock}}
	if order.WindowBooked {
		effects = append(effects, Effect{Kind: EffectReleaseWindow})
	}
	if order.PickerTaskExists {
		effects = append(effects, Effect{Kind: EffectCancelPickingTask})
	}
	return accept(StatePaymentExpired, []StateTransition{{
		Previous: StateAwaitingPayment,
		Next:     StatePaymentExpired,
		Reason:   "payment.expired",
	}}, effects...)
}
