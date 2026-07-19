package orderlifecycle

type DeliveryFactKind string

const (
	DeliveryRiderClaimed DeliveryFactKind = "rider_claimed"
	DeliveryStarted      DeliveryFactKind = "delivery_started"
	DeliveryCODCollected DeliveryFactKind = "cod_collected"
	DeliveryDelivered    DeliveryFactKind = "delivered"
	DeliveryFailed       DeliveryFactKind = "delivery_failed"
)

type PickupFactKind string

const (
	PickupReady           PickupFactKind = "ready_for_pickup"
	PickupPaymentReceived PickupFactKind = "payment_received"
	PickupCollected       PickupFactKind = "collected"
)

type DeliveryFact struct {
	Kind DeliveryFactKind
}

type PickupFact struct {
	Kind PickupFactKind
}

type FulfilmentCommand struct {
	Meta     FactMetadata
	Delivery *DeliveryFact
	Pickup   *PickupFact
}

func DecideFulfilment(order OrderFacts, command FulfilmentCommand) Decision {
	if order.Validate() != nil || command.Meta.Validate() != nil ||
		(command.Delivery == nil) == (command.Pickup == nil) {
		return reject(ProblemRequestValidationFailed)
	}
	if command.Meta.ExpectedOrderVersion != order.Version {
		return reject(ProblemObjectVersionConflict)
	}
	if !validPaymentProjection(order, nil) ||
		(order.PaymentMode == PaymentModeRazorpay && order.PaymentState != PaymentStateCaptured) {
		return reject(ProblemRequestValidationFailed)
	}
	if command.Delivery != nil {
		if order.FulfilmentMode != FulfilmentModeDelivery ||
			command.Meta.Producer != "v2-028" ||
			(order.PaymentMode != PaymentModeRazorpay && order.PaymentMode != PaymentModeCOD) ||
			!validDeliveryFact(command.Delivery.Kind) {
			return reject(ProblemRequestValidationFailed)
		}
		return decideDelivery(order, command)
	}
	if order.FulfilmentMode != FulfilmentModePickup ||
		command.Meta.Producer != "v2-016" ||
		(order.PaymentMode != PaymentModeRazorpay && order.PaymentMode != PaymentModePayAtPickup) ||
		!validPickupFact(command.Pickup.Kind) {
		return reject(ProblemRequestValidationFailed)
	}
	return decidePickup(order, command)
}

func decideDelivery(order OrderFacts, command FulfilmentCommand) Decision {
	switch command.Delivery.Kind {
	case DeliveryRiderClaimed:
		if order.State == StatePacked {
			return fulfilmentDecision(StatePacked, StateRiderAccepted, "rider.claimed")
		}
	case DeliveryStarted:
		if order.State == StateRiderAccepted {
			return fulfilmentDecision(StateRiderAccepted, StateOutForDelivery, "rider.delivery_started")
		}
	case DeliveryCODCollected:
		if order.State == StateOutForDelivery && order.PaymentMode == PaymentModeCOD &&
			order.CODCollectedAt == nil {
			return accept("", nil, Effect{
				Kind:       EffectSetCODCollectedAt,
				OccurredAt: command.Meta.OccurredAt,
			})
		}
	case DeliveryDelivered:
		if order.State == StateOutForDelivery &&
			(order.PaymentMode != PaymentModeCOD ||
				(order.CODCollectedAt != nil && !order.CODCollectedAt.IsZero() &&
					!order.CODCollectedAt.After(command.Meta.OccurredAt))) {
			return accept(StateDelivered, []StateTransition{{
				Previous: StateOutForDelivery,
				Next:     StateDelivered,
				Reason:   "rider.delivered",
			}}, Effect{Kind: EffectEmitCompletionFact, CompletionKind: "order.delivered"})
		}
	case DeliveryFailed:
		if order.State == StateRiderAccepted || order.State == StateOutForDelivery {
			return fulfilmentDecision(order.State, StateDeliveryFailed, "rider.delivery_failed")
		}
	}
	return reject(ProblemStateInvalidTransition)
}

func decidePickup(order OrderFacts, command FulfilmentCommand) Decision {
	switch command.Pickup.Kind {
	case PickupReady:
		if order.State == StatePacked {
			return fulfilmentDecision(StatePacked, StateReadyForPickup, "picker.ready_for_pickup")
		}
	case PickupPaymentReceived:
		if order.State == StateReadyForPickup &&
			order.PaymentMode == PaymentModePayAtPickup &&
			order.PickupPaymentReceivedAt == nil {
			return accept("", nil, Effect{
				Kind:       EffectSetPickupPaymentReceived,
				OccurredAt: command.Meta.OccurredAt,
			})
		}
	case PickupCollected:
		if order.State == StateReadyForPickup &&
			(order.PaymentMode != PaymentModePayAtPickup ||
				(order.PickupPaymentReceivedAt != nil && !order.PickupPaymentReceivedAt.IsZero() &&
					!order.PickupPaymentReceivedAt.After(command.Meta.OccurredAt))) {
			return accept(StateCollected, []StateTransition{{
				Previous: StateReadyForPickup,
				Next:     StateCollected,
				Reason:   "picker.collected",
			}}, Effect{Kind: EffectEmitCompletionFact, CompletionKind: "order.collected"})
		}
	}
	return reject(ProblemStateInvalidTransition)
}

func validDeliveryFact(kind DeliveryFactKind) bool {
	switch kind {
	case DeliveryRiderClaimed, DeliveryStarted, DeliveryCODCollected, DeliveryDelivered, DeliveryFailed:
		return true
	default:
		return false
	}
}

func validPickupFact(kind PickupFactKind) bool {
	switch kind {
	case PickupReady, PickupPaymentReceived, PickupCollected:
		return true
	default:
		return false
	}
}

func fulfilmentDecision(previous, next OrderState, reason string) Decision {
	return accept(next, []StateTransition{{Previous: previous, Next: next, Reason: reason}})
}
