package orderlifecycle

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

type LineFacts struct {
	LineID               string
	ProductName          string
	Revision             uint64
	State                LineState
	Quantity             int64
	FrozenUnitPricePaise int64
	FrozenLineTotalPaise int64
}

type StatusEventFacts struct {
	OccurredAt time.Time
	Previous   OrderState
	Next       OrderState
	Reason     string
}

type OrderFacts struct {
	OrderID                 string
	Version                 uint64
	State                   OrderState
	PaymentMode             PaymentMode
	PaymentState            PaymentState
	RefundState             RefundState
	FulfilmentMode          FulfilmentMode
	ExpiresAt               *time.Time
	FirstPickedAt           *time.Time
	CODCollectedAt          *time.Time
	PickupPaymentReceivedAt *time.Time
	PickingReleaseAt        time.Time
	PickerTaskExists        bool
	WindowBooked            bool
	FrozenTotalPaise        int64
	FrozenDeliveryFeePaise  int64
	AmountDuePaise          int64
	CapturedPaise           int64
	AllocatedRefundPaise    int64
	RefundedPaise           int64
	Lines                   []LineFacts
	Timeline                []StatusEventFacts
}

func (f OrderFacts) Validate() error {
	switch {
	case strings.TrimSpace(f.OrderID) == "":
		return errors.New("order ID is required")
	case f.FrozenTotalPaise < 0:
		return errors.New("frozen total paise cannot be negative")
	case f.FrozenDeliveryFeePaise < 0:
		return errors.New("frozen delivery fee paise cannot be negative")
	case f.AmountDuePaise < 0:
		return errors.New("amount due paise cannot be negative")
	case f.CapturedPaise < 0:
		return errors.New("captured paise cannot be negative")
	case f.AllocatedRefundPaise < 0:
		return errors.New("allocated refund paise cannot be negative")
	case f.AllocatedRefundPaise > f.CapturedPaise:
		return errors.New("allocated refund paise exceeds captured paise")
	case f.RefundedPaise < 0:
		return errors.New("refunded paise cannot be negative")
	case f.RefundedPaise > f.AllocatedRefundPaise:
		return errors.New("refunded paise exceeds allocated refund paise")
	case f.State == StateAwaitingPayment && (f.ExpiresAt == nil || f.ExpiresAt.IsZero()):
		return errors.New("awaiting payment expiry is required")
	}

	switch f.State {
	case StateAwaitingPayment, StateConfirmed, StateScheduled, StatePicking, StatePacked,
		StateRiderAccepted, StateOutForDelivery, StateReadyForPickup, StateDelivered,
		StateCollected, StatePaymentExpired, StateCancelled, StateDeliveryFailed, StateUnableToFulfil:
	default:
		return errors.New("unknown order state")
	}
	switch f.PaymentMode {
	case PaymentModeRazorpay, PaymentModeCOD, PaymentModePayAtPickup:
	default:
		return errors.New("unknown payment mode")
	}
	switch f.PaymentState {
	case PaymentStateNotRequired, PaymentStateAwaitingCapture, PaymentStateCaptured, PaymentStateFailed:
	default:
		return errors.New("unknown payment state")
	}
	switch f.RefundState {
	case RefundStateNone, RefundStatePending, RefundStateRefunded, RefundStateFailed:
	default:
		return errors.New("unknown refund state")
	}
	switch f.FulfilmentMode {
	case FulfilmentModeDelivery, FulfilmentModePickup:
	default:
		return errors.New("unknown fulfilment mode")
	}
	if len(f.Lines) == 0 {
		return errors.New("at least one line is required")
	}

	lineIDs := make(map[string]struct{}, len(f.Lines))
	for i, line := range f.Lines {
		switch {
		case strings.TrimSpace(line.LineID) == "":
			return fmt.Errorf("line %d: line ID is required", i)
		case line.Revision == 0:
			return fmt.Errorf("line %q: revision is required", line.LineID)
		case line.Quantity <= 0:
			return fmt.Errorf("line %q: quantity must be positive", line.LineID)
		case line.FrozenUnitPricePaise < 0:
			return fmt.Errorf("line %q: frozen unit price paise cannot be negative", line.LineID)
		case line.FrozenLineTotalPaise < 0:
			return fmt.Errorf("line %q: frozen line total paise cannot be negative", line.LineID)
		}
		switch line.State {
		case LineStatePending, LineStatePicked, LineStateUnavailable:
		default:
			return fmt.Errorf("line %q: unknown line state", line.LineID)
		}
		if _, exists := lineIDs[line.LineID]; exists {
			return fmt.Errorf("duplicate line ID %q", line.LineID)
		}
		lineIDs[line.LineID] = struct{}{}
	}
	return nil
}

type FactMetadata struct {
	FactID               string
	Producer             string
	SourceAggregateID    string
	SourceVersion        uint64
	ExpectedOrderVersion uint64
	OccurredAt           time.Time
	VerifiedAt           *time.Time
	ActorKind            string
	ActorIDDigest        string
	ReasonCode           string
}

func (m FactMetadata) Validate() error {
	switch {
	case strings.TrimSpace(m.FactID) == "":
		return errors.New("fact ID is required")
	case strings.TrimSpace(m.Producer) == "":
		return errors.New("producer is required")
	case strings.TrimSpace(m.SourceAggregateID) == "":
		return errors.New("source aggregate ID is required")
	case m.SourceVersion == 0:
		return errors.New("source version is required")
	case m.ExpectedOrderVersion == 0:
		return errors.New("expected order version is required")
	case m.OccurredAt.IsZero():
		return errors.New("occurrence time is required")
	default:
		return nil
	}
}

type AdmissionFacts struct {
	PaymentMode PaymentMode
}
