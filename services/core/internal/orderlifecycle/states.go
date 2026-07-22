package orderlifecycle

type OrderState string

const (
	StateAwaitingPayment OrderState = "awaiting_payment"
	StateConfirmed       OrderState = "confirmed"
	StateScheduled       OrderState = "scheduled"
	StatePicking         OrderState = "picking"
	StatePacked          OrderState = "packed"
	StateRiderAccepted   OrderState = "rider_accepted"
	StateOutForDelivery  OrderState = "out_for_delivery"
	StateReadyForPickup  OrderState = "ready_for_pickup"
	StateDelivered       OrderState = "delivered"
	StateCollected       OrderState = "collected"
	StatePaymentExpired  OrderState = "payment_expired"
	StateCancelled       OrderState = "cancelled"
	StateDeliveryFailed  OrderState = "delivery_failed"
	StateUnableToFulfil  OrderState = "unable_to_fulfil"
)

func (s OrderState) Terminal() bool {
	switch s {
	case StateDelivered, StateCollected, StatePaymentExpired, StateCancelled, StateDeliveryFailed, StateUnableToFulfil:
		return true
	default:
		return false
	}
}

type LineState string

const (
	LineStatePending     LineState = "pending"
	LineStatePicked      LineState = "picked"
	LineStateUnavailable LineState = "unavailable"
)

type PaymentMode string

const (
	PaymentModeRazorpay    PaymentMode = "razorpay"
	PaymentModeCOD         PaymentMode = "cod"
	PaymentModePayAtPickup PaymentMode = "pay_at_pickup"
)

type FulfilmentMode string

const (
	FulfilmentModeDelivery FulfilmentMode = "delivery"
	FulfilmentModePickup   FulfilmentMode = "pickup"
)

type PaymentState string

const (
	PaymentStateNotRequired     PaymentState = "not_required"
	PaymentStateAwaitingCapture PaymentState = "awaiting_capture"
	PaymentStateCaptured        PaymentState = "captured"
	PaymentStateFailed          PaymentState = "failed"
)

type RefundState string

const (
	RefundStateNone     RefundState = "none"
	RefundStatePending  RefundState = "refund_pending"
	RefundStateRefunded RefundState = "refunded"
	RefundStateFailed   RefundState = "refund_failed"
)
