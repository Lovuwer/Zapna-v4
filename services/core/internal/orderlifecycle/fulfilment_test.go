package orderlifecycle

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestDecideDeliveryFacts(t *testing.T) {
	t.Parallel()
	at := fulfilmentTestTime()
	codCollectedAt := at.Add(-time.Minute)

	tests := []struct {
		name  string
		order OrderFacts
		fact  DeliveryFact
		want  Decision
	}{
		{
			name:  "rider claim",
			order: fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, StatePacked),
			fact:  DeliveryFact{Kind: DeliveryRiderClaimed},
			want:  fulfilmentTransition(StatePacked, StateRiderAccepted, "rider.claimed"),
		},
		{
			name:  "delivery start",
			order: fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, StateRiderAccepted),
			fact:  DeliveryFact{Kind: DeliveryStarted},
			want:  fulfilmentTransition(StateRiderAccepted, StateOutForDelivery, "rider.delivery_started"),
		},
		{
			name:  "prepaid delivered",
			order: fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, StateOutForDelivery),
			fact:  DeliveryFact{Kind: DeliveryDelivered},
			want:  completionDecision(StateOutForDelivery, StateDelivered, "rider.delivered", "order.delivered"),
		},
		{
			name:  "COD collected",
			order: fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeCOD, StateOutForDelivery),
			fact:  DeliveryFact{Kind: DeliveryCODCollected},
			want:  accept("", nil, Effect{Kind: EffectSetCODCollectedAt, OccurredAt: at}),
		},
		{
			name: "COD delivered after collection",
			order: func() OrderFacts {
				order := fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeCOD, StateOutForDelivery)
				order.CODCollectedAt = &codCollectedAt
				return order
			}(),
			fact: DeliveryFact{Kind: DeliveryDelivered},
			want: completionDecision(StateOutForDelivery, StateDelivered, "rider.delivered", "order.delivered"),
		},
		{
			name:  "failure after claim",
			order: fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, StateRiderAccepted),
			fact:  DeliveryFact{Kind: DeliveryFailed},
			want:  fulfilmentTransition(StateRiderAccepted, StateDeliveryFailed, "rider.delivery_failed"),
		},
		{
			name:  "failure after start",
			order: fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, StateOutForDelivery),
			fact:  DeliveryFact{Kind: DeliveryFailed},
			want:  fulfilmentTransition(StateOutForDelivery, StateDeliveryFailed, "rider.delivery_failed"),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			before := cloneFulfilmentOrder(tt.order)
			got := DecideFulfilment(tt.order, FulfilmentCommand{
				Meta:     fulfilmentMeta(tt.order, "v2-028", at),
				Delivery: &tt.fact,
			})
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("DecideFulfilment() = %#v, want %#v", got, tt.want)
			}
			if !reflect.DeepEqual(tt.order, before) {
				t.Fatalf("DecideFulfilment mutated input: %#v", tt.order)
			}
		})
	}
}

func TestDecideDeliveryFactsRejectsInvalidCommands(t *testing.T) {
	t.Parallel()
	at := fulfilmentTestTime()
	valid := fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeCOD, StateOutForDelivery)
	delivery := DeliveryFact{Kind: DeliveryDelivered}
	pickup := PickupFact{Kind: PickupCollected}

	tests := []struct {
		name    string
		order   OrderFacts
		command FulfilmentCommand
		code    string
	}{
		{"missing payload", valid, FulfilmentCommand{Meta: fulfilmentMeta(valid, "v2-028", at)}, ProblemRequestValidationFailed},
		{"two payloads", valid, FulfilmentCommand{Meta: fulfilmentMeta(valid, "v2-028", at), Delivery: &delivery, Pickup: &pickup}, ProblemRequestValidationFailed},
		{"unknown kind", valid, FulfilmentCommand{Meta: fulfilmentMeta(valid, "v2-028", at), Delivery: &DeliveryFact{Kind: "return_disposition_recorded"}}, ProblemRequestValidationFailed},
		{"wrong producer", valid, FulfilmentCommand{Meta: fulfilmentMeta(valid, "v2-016", at), Delivery: &delivery}, ProblemRequestValidationFailed},
		{"pickup mode", fulfilmentTestOrder(FulfilmentModePickup, PaymentModePayAtPickup, StateReadyForPickup), FulfilmentCommand{Meta: fulfilmentMeta(fulfilmentTestOrder(FulfilmentModePickup, PaymentModePayAtPickup, StateReadyForPickup), "v2-028", at), Delivery: &delivery}, ProblemRequestValidationFailed},
		{"pay at pickup delivery", fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModePayAtPickup, StateOutForDelivery), FulfilmentCommand{Meta: fulfilmentMeta(fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModePayAtPickup, StateOutForDelivery), "v2-028", at), Delivery: &delivery}, ProblemRequestValidationFailed},
		{"COD missing collection", valid, FulfilmentCommand{Meta: fulfilmentMeta(valid, "v2-028", at), Delivery: &delivery}, ProblemStateInvalidTransition},
		{"terminal replay", fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, StateDelivered), FulfilmentCommand{Meta: fulfilmentMeta(fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeRazorpay, StateDelivered), "v2-028", at), Delivery: &delivery}, ProblemStateInvalidTransition},
	}
	stale := fulfilmentMeta(valid, "v2-028", at)
	stale.ExpectedOrderVersion++
	tests = append(tests, struct {
		name    string
		order   OrderFacts
		command FulfilmentCommand
		code    string
	}{"stale order version", valid, FulfilmentCommand{Meta: stale, Delivery: &delivery}, ProblemObjectVersionConflict})

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := DecideFulfilment(tt.order, tt.command)
			if got.Accepted || got.RejectionCode != tt.code || len(got.Effects) != 0 {
				t.Fatalf("DecideFulfilment() = %#v, want rejection %q", got, tt.code)
			}
		})
	}
}

func TestDecidePickupFacts(t *testing.T) {
	t.Parallel()
	at := fulfilmentTestTime()
	paidAt := at.Add(-time.Minute)

	tests := []struct {
		name  string
		order OrderFacts
		fact  PickupFact
		want  Decision
	}{
		{
			name:  "ready",
			order: fulfilmentTestOrder(FulfilmentModePickup, PaymentModePayAtPickup, StatePacked),
			fact:  PickupFact{Kind: PickupReady},
			want:  fulfilmentTransition(StatePacked, StateReadyForPickup, "picker.ready_for_pickup"),
		},
		{
			name:  "payment received",
			order: fulfilmentTestOrder(FulfilmentModePickup, PaymentModePayAtPickup, StateReadyForPickup),
			fact:  PickupFact{Kind: PickupPaymentReceived},
			want:  accept("", nil, Effect{Kind: EffectSetPickupPaymentReceived, OccurredAt: at}),
		},
		{
			name: "paid pickup collected",
			order: func() OrderFacts {
				order := fulfilmentTestOrder(FulfilmentModePickup, PaymentModePayAtPickup, StateReadyForPickup)
				order.PickupPaymentReceivedAt = &paidAt
				return order
			}(),
			fact: PickupFact{Kind: PickupCollected},
			want: completionDecision(StateReadyForPickup, StateCollected, "picker.collected", "order.collected"),
		},
		{
			name:  "prepaid pickup collected",
			order: fulfilmentTestOrder(FulfilmentModePickup, PaymentModeRazorpay, StateReadyForPickup),
			fact:  PickupFact{Kind: PickupCollected},
			want:  completionDecision(StateReadyForPickup, StateCollected, "picker.collected", "order.collected"),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := DecideFulfilment(tt.order, FulfilmentCommand{
				Meta:   fulfilmentMeta(tt.order, "v2-016", at),
				Pickup: &tt.fact,
			})
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("DecideFulfilment() = %#v, want %#v", got, tt.want)
			}
			next := applyFulfilmentTestDecision(tt.order, got)
			if tt.fact.Kind == PickupPaymentReceived &&
				(next.PickupPaymentReceivedAt == nil || !next.PickupPaymentReceivedAt.Equal(at)) {
				t.Fatalf("pickup payment timestamp = %v, want %s", next.PickupPaymentReceivedAt, at)
			}
		})
	}
}

func TestDecidePickupFactsRejectsInvalidCommands(t *testing.T) {
	t.Parallel()
	at := fulfilmentTestTime()
	order := fulfilmentTestOrder(FulfilmentModePickup, PaymentModePayAtPickup, StateReadyForPickup)

	tests := []struct {
		name  string
		order OrderFacts
		fact  PickupFact
		meta  FactMetadata
		code  string
	}{
		{"collection before payment", order, PickupFact{Kind: PickupCollected}, fulfilmentMeta(order, "v2-016", at), ProblemStateInvalidTransition},
		{"wrong producer", order, PickupFact{Kind: PickupCollected}, fulfilmentMeta(order, "v2-028", at), ProblemRequestValidationFailed},
		{"unknown fact", order, PickupFact{Kind: "otp_verified"}, fulfilmentMeta(order, "v2-016", at), ProblemRequestValidationFailed},
		{
			name:  "COD pickup",
			order: fulfilmentTestOrder(FulfilmentModePickup, PaymentModeCOD, StateReadyForPickup),
			fact:  PickupFact{Kind: PickupCollected},
			meta:  fulfilmentMeta(fulfilmentTestOrder(FulfilmentModePickup, PaymentModeCOD, StateReadyForPickup), "v2-016", at),
			code:  ProblemRequestValidationFailed,
		},
		{
			name:  "terminal replay",
			order: fulfilmentTestOrder(FulfilmentModePickup, PaymentModeRazorpay, StateCollected),
			fact:  PickupFact{Kind: PickupCollected},
			meta:  fulfilmentMeta(fulfilmentTestOrder(FulfilmentModePickup, PaymentModeRazorpay, StateCollected), "v2-016", at),
			code:  ProblemStateInvalidTransition,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := DecideFulfilment(tt.order, FulfilmentCommand{Meta: tt.meta, Pickup: &tt.fact})
			if got.Accepted || got.RejectionCode != tt.code {
				t.Fatalf("DecideFulfilment() = %#v, want rejection %q", got, tt.code)
			}
		})
	}
}

func TestDecideFulfilmentRejectsUncapturedRazorpay(t *testing.T) {
	t.Parallel()
	at := fulfilmentTestTime()
	tests := []struct {
		name    string
		mode    FulfilmentMode
		state   OrderState
		payment PaymentState
		command func(OrderFacts) FulfilmentCommand
	}{
		{
			name:    "delivery awaiting capture",
			mode:    FulfilmentModeDelivery,
			state:   StatePacked,
			payment: PaymentStateAwaitingCapture,
			command: func(order OrderFacts) FulfilmentCommand {
				return FulfilmentCommand{
					Meta:     fulfilmentMeta(order, "v2-028", at),
					Delivery: &DeliveryFact{Kind: DeliveryRiderClaimed},
				}
			},
		},
		{
			name:    "delivery failed capture",
			mode:    FulfilmentModeDelivery,
			state:   StatePacked,
			payment: PaymentStateFailed,
			command: func(order OrderFacts) FulfilmentCommand {
				return FulfilmentCommand{
					Meta:     fulfilmentMeta(order, "v2-028", at),
					Delivery: &DeliveryFact{Kind: DeliveryRiderClaimed},
				}
			},
		},
		{
			name:    "pickup awaiting capture",
			mode:    FulfilmentModePickup,
			state:   StatePacked,
			payment: PaymentStateAwaitingCapture,
			command: func(order OrderFacts) FulfilmentCommand {
				return FulfilmentCommand{
					Meta:   fulfilmentMeta(order, "v2-016", at),
					Pickup: &PickupFact{Kind: PickupReady},
				}
			},
		},
		{
			name:    "pickup failed capture",
			mode:    FulfilmentModePickup,
			state:   StatePacked,
			payment: PaymentStateFailed,
			command: func(order OrderFacts) FulfilmentCommand {
				return FulfilmentCommand{
					Meta:   fulfilmentMeta(order, "v2-016", at),
					Pickup: &PickupFact{Kind: PickupReady},
				}
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			order := fulfilmentTestOrder(tt.mode, PaymentModeRazorpay, tt.state)
			order.PaymentState = tt.payment
			order.CapturedPaise = 0
			before := cloneFulfilmentOrder(order)

			got := DecideFulfilment(order, tt.command(order))

			if want := reject(ProblemRequestValidationFailed); !reflect.DeepEqual(got, want) {
				t.Fatalf("DecideFulfilment() = %#v, want %#v", got, want)
			}
			if !reflect.DeepEqual(order, before) {
				t.Fatalf("DecideFulfilment mutated rejected snapshot: %#v", order)
			}
		})
	}
}

func TestFulfilmentTimestampSnapshots(t *testing.T) {
	t.Parallel()
	at := fulfilmentTestTime()
	order := fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeCOD, StateOutForDelivery)
	got := DecideFulfilment(order, FulfilmentCommand{
		Meta:     fulfilmentMeta(order, "v2-028", at),
		Delivery: &DeliveryFact{Kind: DeliveryCODCollected},
	})
	next := applyFulfilmentTestDecision(order, got)
	want := cloneFulfilmentOrder(order)
	want.CODCollectedAt = &at
	if !reflect.DeepEqual(next, want) {
		t.Fatalf("next snapshot = %#v, want %#v", next, want)
	}
}

func TestDecideCompletionRejectsInvalidReceiptTimes(t *testing.T) {
	t.Parallel()
	at := fulfilmentTestTime()
	zero := time.Time{}
	future := at.Add(time.Second)

	tests := []struct {
		name    string
		order   OrderFacts
		command func(OrderFacts) FulfilmentCommand
	}{
		{
			name: "COD zero collection timestamp",
			order: func() OrderFacts {
				order := fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeCOD, StateOutForDelivery)
				order.CODCollectedAt = &zero
				return order
			}(),
			command: func(order OrderFacts) FulfilmentCommand {
				return FulfilmentCommand{
					Meta:     fulfilmentMeta(order, "v2-028", at),
					Delivery: &DeliveryFact{Kind: DeliveryDelivered},
				}
			},
		},
		{
			name: "COD collection after delivery fact",
			order: func() OrderFacts {
				order := fulfilmentTestOrder(FulfilmentModeDelivery, PaymentModeCOD, StateOutForDelivery)
				order.CODCollectedAt = &future
				return order
			}(),
			command: func(order OrderFacts) FulfilmentCommand {
				return FulfilmentCommand{
					Meta:     fulfilmentMeta(order, "v2-028", at),
					Delivery: &DeliveryFact{Kind: DeliveryDelivered},
				}
			},
		},
		{
			name: "pay-at-pickup zero receipt timestamp",
			order: func() OrderFacts {
				order := fulfilmentTestOrder(FulfilmentModePickup, PaymentModePayAtPickup, StateReadyForPickup)
				order.PickupPaymentReceivedAt = &zero
				return order
			}(),
			command: func(order OrderFacts) FulfilmentCommand {
				return FulfilmentCommand{
					Meta:   fulfilmentMeta(order, "v2-016", at),
					Pickup: &PickupFact{Kind: PickupCollected},
				}
			},
		},
		{
			name: "pay-at-pickup receipt after collection fact",
			order: func() OrderFacts {
				order := fulfilmentTestOrder(FulfilmentModePickup, PaymentModePayAtPickup, StateReadyForPickup)
				order.PickupPaymentReceivedAt = &future
				return order
			}(),
			command: func(order OrderFacts) FulfilmentCommand {
				return FulfilmentCommand{
					Meta:   fulfilmentMeta(order, "v2-016", at),
					Pickup: &PickupFact{Kind: PickupCollected},
				}
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			before := cloneFulfilmentOrder(tt.order)
			got := DecideFulfilment(tt.order, tt.command(tt.order))
			if want := reject(ProblemStateInvalidTransition); !reflect.DeepEqual(got, want) {
				t.Fatalf("DecideFulfilment() = %#v, want %#v", got, want)
			}
			if !reflect.DeepEqual(tt.order, before) {
				t.Fatalf("rejected completion mutated snapshot: %#v", tt.order)
			}
		})
	}
}

func TestFulfilmentFixtures(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"delivery.json", "pickup.json"} {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			data, err := os.ReadFile(filepath.Join("testdata", "fulfilment", name))
			if err != nil {
				t.Fatal(err)
			}
			var fixture struct {
				Mode        FulfilmentMode `json:"mode"`
				PaymentMode PaymentMode    `json:"payment_mode"`
				Initial     OrderState     `json:"initial_state"`
				Steps       []struct {
					Producer   string     `json:"producer"`
					Fact       string     `json:"fact"`
					Accepted   bool       `json:"accepted"`
					Next       OrderState `json:"next_state"`
					Completion string     `json:"completion_kind"`
				} `json:"steps"`
			}
			if err := json.Unmarshal(data, &fixture); err != nil {
				t.Fatal(err)
			}
			order := fulfilmentTestOrder(fixture.Mode, fixture.PaymentMode, fixture.Initial)
			for _, step := range fixture.Steps {
				var command FulfilmentCommand
				command.Meta = fulfilmentMeta(order, step.Producer, fulfilmentTestTime())
				if fixture.Mode == FulfilmentModeDelivery {
					command.Delivery = &DeliveryFact{Kind: DeliveryFactKind(step.Fact)}
				} else {
					command.Pickup = &PickupFact{Kind: PickupFactKind(step.Fact)}
				}
				got := DecideFulfilment(order, command)
				if got.Accepted != step.Accepted || got.NextState != step.Next {
					t.Fatalf("%s step %q = %#v", name, step.Fact, got)
				}
				if step.Completion != "" &&
					(len(got.Effects) != 1 || got.Effects[0].CompletionKind != step.Completion) {
					t.Fatalf("%s completion = %#v, want %q", name, got.Effects, step.Completion)
				}
				if got.Accepted {
					order = applyFulfilmentTestDecision(order, got)
					order.Version++
				}
			}
		})
	}
}

func fulfilmentTestOrder(mode FulfilmentMode, payment PaymentMode, state OrderState) OrderFacts {
	order := OrderFacts{
		OrderID:                "order-1",
		Version:                7,
		State:                  state,
		PaymentMode:            payment,
		PaymentState:           PaymentStateNotRequired,
		RefundState:            RefundStateNone,
		FulfilmentMode:         mode,
		PickingReleaseAt:       time.Date(2026, 7, 19, 11, 0, 0, 0, time.UTC),
		PickerTaskExists:       true,
		WindowBooked:           true,
		FrozenTotalPaise:       2500,
		FrozenDeliveryFeePaise: 500,
		AmountDuePaise:         2500,
		Lines: []LineFacts{{
			LineID:               "line-1",
			ProductName:          "Whole milk",
			Revision:             1,
			State:                LineStatePicked,
			Quantity:             2,
			FrozenUnitPricePaise: 1000,
			FrozenLineTotalPaise: 2000,
		}},
	}
	if payment == PaymentModeRazorpay {
		order.PaymentState = PaymentStateCaptured
		order.CapturedPaise = 2500
	}
	return order
}

func fulfilmentMeta(order OrderFacts, producer string, at time.Time) FactMetadata {
	return FactMetadata{
		FactID:               "fulfilment-fact-1",
		Producer:             producer,
		SourceAggregateID:    "task-1",
		SourceVersion:        1,
		ExpectedOrderVersion: order.Version,
		OccurredAt:           at,
	}
}

func fulfilmentTestTime() time.Time {
	return time.Date(2026, 7, 19, 14, 0, 0, 0, time.UTC)
}

func fulfilmentTransition(previous, next OrderState, reason string) Decision {
	return accept(next, []StateTransition{{Previous: previous, Next: next, Reason: reason}})
}

func completionDecision(previous, next OrderState, reason, kind string) Decision {
	return accept(next, []StateTransition{{Previous: previous, Next: next, Reason: reason}},
		Effect{Kind: EffectEmitCompletionFact, CompletionKind: kind})
}

func cloneFulfilmentOrder(order OrderFacts) OrderFacts {
	order.Lines = append([]LineFacts(nil), order.Lines...)
	order.Timeline = append([]StatusEventFacts(nil), order.Timeline...)
	order.CODCollectedAt = cloneFulfilmentTime(order.CODCollectedAt)
	order.PickupPaymentReceivedAt = cloneFulfilmentTime(order.PickupPaymentReceivedAt)
	return order
}

func cloneFulfilmentTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}

func applyFulfilmentTestDecision(order OrderFacts, decision Decision) OrderFacts {
	order = cloneFulfilmentOrder(order)
	if decision.NextState != "" {
		order.State = decision.NextState
	}
	for _, effect := range decision.Effects {
		at := effect.OccurredAt
		switch effect.Kind {
		case EffectSetCODCollectedAt:
			order.CODCollectedAt = &at
		case EffectSetPickupPaymentReceived:
			order.PickupPaymentReceivedAt = &at
		}
	}
	return order
}
