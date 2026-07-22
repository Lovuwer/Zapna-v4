package orderlifecycle

import "strings"

type PickingFactKind string

const (
	PickingPickerClaimed   PickingFactKind = "picker_claimed"
	PickingLinePicked      PickingFactKind = "line_picked"
	PickingLineUnavailable PickingFactKind = "line_unavailable"
	PickingPacked          PickingFactKind = "packed"
)

type PickingFact struct {
	Kind     PickingFactKind
	LineID   string
	Revision uint64
}

type PickingCommand struct {
	Meta FactMetadata
	Fact PickingFact
}

func DecidePicking(order OrderFacts, command PickingCommand) Decision {
	if order.Validate() != nil || command.Meta.Validate() != nil ||
		command.Meta.Producer != "v2-016" || !validPickingFact(command.Fact) {
		return reject(ProblemRequestValidationFailed)
	}
	if command.Meta.ExpectedOrderVersion != order.Version {
		return reject(ProblemObjectVersionConflict)
	}
	if !validPaymentProjection(order, nil) ||
		(order.PaymentMode == PaymentModeRazorpay && order.PaymentState != PaymentStateCaptured) {
		return reject(ProblemRequestValidationFailed)
	}

	switch command.Fact.Kind {
	case PickingPickerClaimed:
		if order.State != StateScheduled {
			return reject(ProblemStateInvalidTransition)
		}
		return accept(StatePicking, []StateTransition{{
			Previous: StateScheduled,
			Next:     StatePicking,
			Reason:   "picker.claimed",
		}})
	case PickingPacked:
		return decidePacked(order)
	}

	if order.State != StatePicking {
		return reject(ProblemStateInvalidTransition)
	}
	line, found := pickingLine(order, command.Fact.LineID)
	if !found {
		return reject(ProblemRequestValidationFailed)
	}
	if line.Revision != command.Fact.Revision {
		return reject(ProblemObjectVersionConflict)
	}
	if line.State != LineStatePending {
		return reject(ProblemStateInvalidTransition)
	}

	if command.Fact.Kind == PickingLinePicked {
		effects := []Effect{
			{Kind: EffectSetLineState, LineID: line.LineID, LineRevision: line.Revision, LineState: LineStatePicked},
			{Kind: EffectConsumeStockLine, LineID: line.LineID, LineRevision: line.Revision},
		}
		if order.FirstPickedAt == nil {
			effects = append(effects, Effect{Kind: EffectSetFirstPickedAt, OccurredAt: command.Meta.OccurredAt})
		}
		return accept("", nil, effects...)
	}

	effects := []Effect{
		{Kind: EffectSetLineState, LineID: line.LineID, LineRevision: line.Revision, LineState: LineStateUnavailable},
		{Kind: EffectReleaseStockLine, LineID: line.LineID, LineRevision: line.Revision},
		{Kind: EffectSetListingAvailabilityZero, LineID: line.LineID, LineRevision: line.Revision},
	}
	if allLinesUnavailable(order, line.LineID) {
		if order.WindowBooked {
			effects = append(effects, Effect{Kind: EffectReleaseWindow})
		}
		if order.PickerTaskExists {
			effects = append(effects, Effect{Kind: EffectCancelPickingTask})
		}
		if order.PaymentMode == PaymentModeRazorpay {
			effects = append(effects, Effect{
				Kind:          EffectRequestRefundIntent,
				RefundTrigger: "all_lines_unavailable",
			})
		} else if order.AmountDuePaise > 0 {
			effects = append(effects, Effect{
				Kind:        EffectDecreaseAmountDue,
				AmountPaise: order.AmountDuePaise,
			})
		}
		return accept(StateUnableToFulfil, []StateTransition{{
			Previous: StatePicking,
			Next:     StateUnableToFulfil,
			Reason:   "picker.all_lines_unavailable",
		}}, effects...)
	}

	if order.PaymentMode == PaymentModeRazorpay {
		effects = append(effects, Effect{
			Kind:          EffectRequestRefundIntent,
			LineID:        line.LineID,
			LineRevision:  line.Revision,
			RefundTrigger: "picker_line_unavailable",
		})
	} else if line.FrozenLineTotalPaise > 0 {
		if line.FrozenLineTotalPaise > order.AmountDuePaise {
			return reject(ProblemRequestValidationFailed)
		}
		effects = append(effects, Effect{
			Kind:        EffectDecreaseAmountDue,
			AmountPaise: line.FrozenLineTotalPaise,
		})
	}
	return accept("", nil, effects...)
}

func validPickingFact(fact PickingFact) bool {
	switch fact.Kind {
	case PickingLinePicked, PickingLineUnavailable:
		return strings.TrimSpace(fact.LineID) != "" && fact.Revision > 0
	case PickingPickerClaimed, PickingPacked:
		return strings.TrimSpace(fact.LineID) == "" && fact.Revision == 0
	default:
		return false
	}
}

func pickingLine(order OrderFacts, lineID string) (LineFacts, bool) {
	for _, line := range order.Lines {
		if line.LineID == lineID {
			return line, true
		}
	}
	return LineFacts{}, false
}

func allLinesUnavailable(order OrderFacts, unavailableLineID string) bool {
	for _, line := range order.Lines {
		if line.LineID != unavailableLineID && line.State != LineStateUnavailable {
			return false
		}
	}
	return true
}

func decidePacked(order OrderFacts) Decision {
	if order.State != StatePicking {
		return reject(ProblemStateInvalidTransition)
	}
	picked := false
	for _, line := range order.Lines {
		switch line.State {
		case LineStatePicked:
			picked = true
		case LineStateUnavailable:
		default:
			return reject(ProblemStateInvalidTransition)
		}
	}
	if !picked {
		return reject(ProblemStateInvalidTransition)
	}
	return accept(StatePacked, []StateTransition{{
		Previous: StatePicking,
		Next:     StatePacked,
		Reason:   "picker.packed",
	}})
}
