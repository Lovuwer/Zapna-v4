package orderlifecycle

type CancellationCommand struct {
	Meta   FactMetadata
	Guards Guards
}

func DecideCancellation(order OrderFacts, command CancellationCommand) Decision {
	if order.Validate() != nil || command.Meta.Validate() != nil {
		return reject(ProblemRequestValidationFailed)
	}
	if command.Meta.ExpectedOrderVersion != order.Version {
		return reject(ProblemObjectVersionConflict)
	}
	if !validPaymentProjection(order, nil) {
		return reject(ProblemRequestValidationFailed)
	}
	if !command.Guards.CustomerCancelEnabled {
		return reject(ProblemActionDisabled)
	}
	if order.FirstPickedAt != nil {
		return reject(ProblemCancellationWindowClosed)
	}
	if !cancellationStateEligible(order.State) {
		return reject(ProblemStateInvalidTransition)
	}

	effects := []Effect{{Kind: EffectReleaseAllStock}}
	if order.WindowBooked {
		effects = append(effects, Effect{Kind: EffectReleaseWindow})
	}
	if order.PickerTaskExists {
		effects = append(effects, Effect{Kind: EffectCancelPickingTask})
	}
	switch order.PaymentMode {
	case PaymentModeRazorpay:
		if order.PaymentState == PaymentStateCaptured && order.CapturedPaise > 0 {
			effects = append(effects, Effect{
				Kind:          EffectRequestRefundIntent,
				RefundTrigger: "customer_cancel_before_first_picked",
			})
		}
	case PaymentModeCOD, PaymentModePayAtPickup:
		if order.AmountDuePaise > 0 {
			effects = append(effects, Effect{
				Kind:        EffectDecreaseAmountDue,
				AmountPaise: order.AmountDuePaise,
			})
		}
	}

	return accept(StateCancelled, []StateTransition{{
		Previous: order.State,
		Next:     StateCancelled,
		Reason:   "customer.cancelled",
	}}, effects...)
}

func cancellationStateEligible(state OrderState) bool {
	switch state {
	case StateAwaitingPayment, StateConfirmed, StateScheduled, StatePicking:
		return true
	default:
		return false
	}
}
