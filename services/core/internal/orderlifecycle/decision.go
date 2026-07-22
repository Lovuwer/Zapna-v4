package orderlifecycle

import (
	"errors"
	"fmt"
	"time"
)

type EffectKind string

const (
	EffectSetLineState               EffectKind = "set_line_state"
	EffectSetPaymentState            EffectKind = "set_payment_state"
	EffectSetRefundState             EffectKind = "set_refund_state"
	EffectSetCapturedPaise           EffectKind = "set_captured_paise"
	EffectSetFirstPickedAt           EffectKind = "set_first_picked_at"
	EffectSetCODCollectedAt          EffectKind = "set_cod_collected_at"
	EffectSetPickupPaymentReceived   EffectKind = "set_pickup_payment_received_at"
	EffectConsumeStockLine           EffectKind = "consume_stock_line"
	EffectReleaseStockLine           EffectKind = "release_stock_line"
	EffectReleaseAllStock            EffectKind = "release_all_stock"
	EffectReleaseWindow              EffectKind = "release_window"
	EffectCancelPickingTask          EffectKind = "cancel_picking_task"
	EffectSetListingAvailabilityZero EffectKind = "set_listing_availability_zero"
	EffectDecreaseAmountDue          EffectKind = "decrease_amount_due"
	EffectRequestRefundIntent        EffectKind = "request_refund_intent"
	EffectEmitCompletionFact         EffectKind = "emit_completion_fact"
)

type Effect struct {
	Kind           EffectKind
	LineID         string
	AmountPaise    int64
	RefundTrigger  string
	LineRevision   uint64
	LineState      LineState
	PaymentState   PaymentState
	RefundState    RefundState
	RefundedPaise  int64
	OccurredAt     time.Time
	CompletionKind string
}

type StateTransition struct {
	Previous OrderState
	Next     OrderState
	Reason   string
}

type Decision struct {
	Accepted      bool
	RejectionCode string
	NextState     OrderState
	Timeline      []StateTransition
	Effects       []Effect
}

func (d Decision) Validate() error {
	if d.Accepted {
		if d.RejectionCode != "" {
			return errors.New("accepted decision cannot have a rejection code")
		}
	} else {
		if d.RejectionCode == "" {
			return errors.New("rejection code is required")
		}
		if d.NextState != "" || len(d.Timeline) != 0 || len(d.Effects) != 0 {
			return errors.New("rejected decision cannot request state, timeline, or effects")
		}
	}

	for i, effect := range d.Effects {
		if effect.AmountPaise < 0 {
			return fmt.Errorf("effect %d contains negative paise", i)
		}
		if effect.RefundedPaise < 0 {
			return fmt.Errorf("effect %d contains negative refunded paise", i)
		}
		if effect.Kind == EffectDecreaseAmountDue && effect.AmountPaise == 0 {
			return fmt.Errorf("effect %d requires a positive decrement", i)
		}
	}
	if len(d.Timeline) == 0 {
		if d.NextState != "" {
			return errors.New("accepted state without timeline")
		}
		return nil
	}
	for i := 1; i < len(d.Timeline); i++ {
		if d.Timeline[i].Previous != d.Timeline[i-1].Next {
			return fmt.Errorf("timeline chain breaks at transition %d", i)
		}
	}
	if d.NextState != d.Timeline[len(d.Timeline)-1].Next {
		return errors.New("final timeline state does not match next state")
	}
	return nil
}

func accept(next OrderState, timeline []StateTransition, effects ...Effect) Decision {
	return Decision{
		Accepted:  true,
		NextState: next,
		Timeline:  timeline,
		Effects:   effects,
	}
}

func reject(code string) Decision {
	return Decision{RejectionCode: code}
}

func DecideAdmission(facts AdmissionFacts) Decision {
	switch facts.PaymentMode {
	case PaymentModeRazorpay:
		return accept(StateAwaitingPayment, []StateTransition{{
			Next:   StateAwaitingPayment,
			Reason: "admitted_awaiting_payment",
		}})
	case PaymentModeCOD, PaymentModePayAtPickup:
		return accept(StateScheduled, []StateTransition{
			{Next: StateConfirmed, Reason: "admitted_confirmed"},
			{Previous: StateConfirmed, Next: StateScheduled, Reason: "admitted_scheduled"},
		})
	default:
		return reject(ProblemRequestValidationFailed)
	}
}
