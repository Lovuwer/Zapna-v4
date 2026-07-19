package orderlifecycle

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestDecidePaymentCapture(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 19, 12, 5, 0, 0, time.UTC)
	order := paymentTestOrder(now.Add(5 * time.Minute))

	got := DecidePayment(order, PaymentCommand{
		Kind: PaymentApplyFact,
		Meta: paymentTestMeta(order, now, true),
		Fact: &PaymentFact{Kind: PaymentCaptureVerified, AmountPaise: order.FrozenTotalPaise},
	})

	want := Decision{
		Accepted:  true,
		NextState: StateScheduled,
		Timeline: []StateTransition{
			{Previous: StateAwaitingPayment, Next: StateConfirmed, Reason: "payment.capture_verified"},
			{Previous: StateConfirmed, Next: StateScheduled, Reason: "payment.capture_verified"},
		},
		Effects: []Effect{
			{Kind: EffectSetPaymentState, PaymentState: PaymentStateCaptured},
			{Kind: EffectSetCapturedPaise, AmountPaise: order.FrozenTotalPaise},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DecidePayment() = %#v, want %#v", got, want)
	}

	next := applyPaymentTestDecision(order, got)
	if next.State != StateScheduled || next.PaymentState != PaymentStateCaptured ||
		next.CapturedPaise != order.FrozenTotalPaise || next.WindowBooked != order.WindowBooked ||
		!next.PickerTaskExists {
		t.Fatalf("next snapshot = %#v", next)
	}
}

func TestDecidePaymentFailureAndRefundFacts(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 19, 12, 5, 0, 0, time.UTC)

	tests := []struct {
		name        string
		order       OrderFacts
		fact        PaymentFact
		wantPayment PaymentState
		wantRefund  RefundState
	}{
		{
			name:        "capture failure is orthogonal to lifecycle",
			order:       paymentTestOrder(now.Add(5 * time.Minute)),
			fact:        PaymentFact{Kind: PaymentCaptureFailed},
			wantPayment: PaymentStateFailed,
			wantRefund:  RefundStateNone,
		},
		{
			name:        "refund pending",
			order:       capturedPaymentTestOrder(),
			fact:        PaymentFact{Kind: PaymentRefundPending, AmountPaise: 1250},
			wantPayment: PaymentStateCaptured,
			wantRefund:  RefundStatePending,
		},
		{
			name:        "refund succeeded",
			order:       capturedPaymentTestOrder(),
			fact:        PaymentFact{Kind: PaymentRefundSucceeded, AmountPaise: 1250},
			wantPayment: PaymentStateCaptured,
			wantRefund:  RefundStateRefunded,
		},
		{
			name:        "refund failed",
			order:       capturedPaymentTestOrder(),
			fact:        PaymentFact{Kind: PaymentRefundFailed, AmountPaise: 1250},
			wantPayment: PaymentStateCaptured,
			wantRefund:  RefundStateFailed,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := DecidePayment(tt.order, PaymentCommand{
				Kind: PaymentApplyFact,
				Meta: paymentTestMeta(tt.order, now, true),
				Fact: &tt.fact,
			})
			if !got.Accepted || got.NextState != "" || len(got.Timeline) != 0 || len(got.Effects) != 1 {
				t.Fatalf("DecidePayment() = %#v", got)
			}
			next := applyPaymentTestDecision(tt.order, got)
			if next.State != tt.order.State || next.PaymentState != tt.wantPayment || next.RefundState != tt.wantRefund {
				t.Fatalf("next snapshot = %#v", next)
			}
			if got.Effects[0].Kind == EffectRequestRefundIntent {
				t.Fatalf("provider result must not request another refund: %#v", got)
			}
		})
	}
}

func TestDecidePaymentValidation(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 19, 12, 5, 0, 0, time.UTC)
	valid := paymentTestOrder(now.Add(5 * time.Minute))

	tests := []struct {
		name    string
		order   OrderFacts
		command PaymentCommand
		code    string
	}{
		{
			name:    "apply requires fact",
			order:   valid,
			command: PaymentCommand{Kind: PaymentApplyFact, Meta: paymentTestMeta(valid, now, true)},
			code:    ProblemRequestValidationFailed,
		},
		{
			name:  "expiry forbids fact",
			order: valid,
			command: PaymentCommand{
				Kind: PaymentExpire,
				Meta: paymentTestMeta(valid, now, false),
				Fact: &PaymentFact{Kind: PaymentCaptureFailed},
			},
			code: ProblemRequestValidationFailed,
		},
		{
			name:  "expected version must match",
			order: valid,
			command: PaymentCommand{
				Kind: PaymentApplyFact,
				Meta: func() FactMetadata {
					meta := paymentTestMeta(valid, now, true)
					meta.ExpectedOrderVersion++
					return meta
				}(),
				Fact: &PaymentFact{Kind: PaymentCaptureVerified, AmountPaise: valid.FrozenTotalPaise},
			},
			code: ProblemObjectVersionConflict,
		},
		{
			name:  "provider fact requires verification",
			order: valid,
			command: PaymentCommand{
				Kind: PaymentApplyFact,
				Meta: paymentTestMeta(valid, now, false),
				Fact: &PaymentFact{Kind: PaymentCaptureVerified, AmountPaise: valid.FrozenTotalPaise},
			},
			code: ProblemRequestValidationFailed,
		},
		{
			name:  "capture amount must equal frozen total",
			order: valid,
			command: PaymentCommand{
				Kind: PaymentApplyFact,
				Meta: paymentTestMeta(valid, now, true),
				Fact: &PaymentFact{Kind: PaymentCaptureVerified, AmountPaise: valid.FrozenTotalPaise - 1},
			},
			code: ProblemRequestValidationFailed,
		},
		{
			name:  "refund amount must be positive",
			order: capturedPaymentTestOrder(),
			command: PaymentCommand{
				Kind: PaymentApplyFact,
				Meta: paymentTestMeta(capturedPaymentTestOrder(), now, true),
				Fact: &PaymentFact{Kind: PaymentRefundPending},
			},
			code: ProblemRequestValidationFailed,
		},
		{
			name: "COD rejects provider fact",
			order: func() OrderFacts {
				order := valid
				order.State = StateScheduled
				order.ExpiresAt = nil
				order.PaymentMode = PaymentModeCOD
				order.PaymentState = PaymentStateNotRequired
				return order
			}(),
			command: func() PaymentCommand {
				order := valid
				order.State = StateScheduled
				order.ExpiresAt = nil
				order.PaymentMode = PaymentModeCOD
				order.PaymentState = PaymentStateNotRequired
				return PaymentCommand{
					Kind: PaymentApplyFact,
					Meta: paymentTestMeta(order, now, true),
					Fact: &PaymentFact{Kind: PaymentCaptureVerified, AmountPaise: order.FrozenTotalPaise},
				}
			}(),
			code: ProblemStateInvalidTransition,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := DecidePayment(tt.order, tt.command)
			if got.Accepted || got.RejectionCode != tt.code || len(got.Effects) != 0 {
				t.Fatalf("DecidePayment() = %#v, want rejection %q", got, tt.code)
			}
		})
	}
}

func TestDecidePaymentExpiry(t *testing.T) {
	t.Parallel()
	expiresAt := time.Date(2026, 7, 19, 12, 10, 0, 0, time.UTC)
	order := paymentTestOrder(expiresAt)

	before := DecidePayment(order, PaymentCommand{
		Kind: PaymentExpire,
		Meta: paymentTestMeta(order, expiresAt.Add(-time.Nanosecond), false),
	})
	if before.RejectionCode != ProblemStateInvalidTransition || len(before.Effects) != 0 {
		t.Fatalf("before expiry = %#v", before)
	}

	for _, occurredAt := range []time.Time{expiresAt, expiresAt.Add(time.Minute)} {
		got := DecidePayment(order, PaymentCommand{
			Kind: PaymentExpire,
			Meta: paymentTestMeta(order, occurredAt, false),
		})
		wantEffects := []Effect{
			{Kind: EffectReleaseAllStock},
			{Kind: EffectReleaseWindow},
			{Kind: EffectCancelPickingTask},
		}
		if !got.Accepted || got.NextState != StatePaymentExpired ||
			!reflect.DeepEqual(got.Effects, wantEffects) || len(got.Timeline) != 1 ||
			got.Timeline[0] != (StateTransition{
				Previous: StateAwaitingPayment,
				Next:     StatePaymentExpired,
				Reason:   "payment.expired",
			}) {
			t.Fatalf("expiry at %s = %#v", occurredAt, got)
		}
		next := applyPaymentTestDecision(order, got)
		if next.State != StatePaymentExpired || next.WindowBooked || next.PickerTaskExists ||
			next.PaymentState != PaymentStateAwaitingCapture || next.CapturedPaise != 0 {
			t.Fatalf("expiry snapshot = %#v", next)
		}
	}
}

func TestPaymentCancellationSequences(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("testdata/payment/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 3 {
		t.Fatalf("fixture count = %d, want 3", len(files))
	}
	for _, path := range files {
		path := path
		t.Run(filepath.Base(path), func(t *testing.T) {
			t.Parallel()
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var fixture paymentSequenceFixture
			if err := json.Unmarshal(data, &fixture); err != nil {
				t.Fatal(err)
			}
			runPaymentSequenceFixture(t, fixture)
		})
	}
}

type paymentSequenceFixture struct {
	Name           string                `json:"name"`
	InitialState   OrderState            `json:"initial_state"`
	InitialPayment PaymentState          `json:"initial_payment_state"`
	ExpiresAt      time.Time             `json:"expires_at"`
	Steps          []paymentSequenceStep `json:"steps"`
}

type paymentSequenceStep struct {
	Kind          string       `json:"kind"`
	OccurredAt    time.Time    `json:"occurred_at"`
	Accepted      bool         `json:"accepted"`
	RejectionCode string       `json:"rejection_code"`
	State         OrderState   `json:"state"`
	PaymentState  PaymentState `json:"payment_state"`
	CapturedPaise int64        `json:"captured_paise"`
	RefundTrigger string       `json:"refund_trigger"`
}

func runPaymentSequenceFixture(t *testing.T, fixture paymentSequenceFixture) {
	t.Helper()
	order := paymentTestOrder(fixture.ExpiresAt)
	order.State = fixture.InitialState
	order.PaymentState = fixture.InitialPayment
	if order.PaymentState == PaymentStateCaptured {
		order.CapturedPaise = order.FrozenTotalPaise
	}
	if order.State != StateAwaitingPayment {
		order.ExpiresAt = nil
	}

	for _, step := range fixture.Steps {
		var decision Decision
		switch step.Kind {
		case "capture":
			decision = DecidePayment(order, PaymentCommand{
				Kind: PaymentApplyFact,
				Meta: paymentTestMeta(order, step.OccurredAt, true),
				Fact: &PaymentFact{Kind: PaymentCaptureVerified, AmountPaise: order.FrozenTotalPaise},
			})
		case "expire":
			decision = DecidePayment(order, PaymentCommand{
				Kind: PaymentExpire,
				Meta: paymentTestMeta(order, step.OccurredAt, false),
			})
		case "cancel":
			decision = DecideCancellation(order, CancellationCommand{
				Meta:   paymentTestMeta(order, step.OccurredAt, false),
				Guards: Guards{CustomerCancelEnabled: true},
			})
		default:
			t.Fatalf("unknown fixture step %q", step.Kind)
		}

		if decision.Accepted != step.Accepted || decision.RejectionCode != step.RejectionCode {
			t.Fatalf("%s %s: decision = %#v", fixture.Name, step.Kind, decision)
		}
		if !decision.Accepted {
			continue
		}
		order = applyPaymentTestDecision(order, decision)
		if order.State != step.State || order.PaymentState != step.PaymentState ||
			order.CapturedPaise != step.CapturedPaise ||
			refundTrigger(decision) != step.RefundTrigger {
			t.Fatalf("%s %s: snapshot = %#v, decision = %#v", fixture.Name, step.Kind, order, decision)
		}
		order.Version++
	}
}

func paymentTestOrder(expiresAt time.Time) OrderFacts {
	return OrderFacts{
		OrderID:                "order-1",
		Version:                1,
		State:                  StateAwaitingPayment,
		PaymentMode:            PaymentModeRazorpay,
		PaymentState:           PaymentStateAwaitingCapture,
		RefundState:            RefundStateNone,
		FulfilmentMode:         FulfilmentModeDelivery,
		ExpiresAt:              &expiresAt,
		PickerTaskExists:       true,
		WindowBooked:           true,
		FrozenTotalPaise:       2500,
		FrozenDeliveryFeePaise: 500,
		AmountDuePaise:         2500,
		Lines: []LineFacts{{
			LineID:               "line-1",
			ProductName:          "Rice",
			Revision:             1,
			State:                LineStatePending,
			Quantity:             1,
			FrozenUnitPricePaise: 2000,
			FrozenLineTotalPaise: 2000,
		}},
	}
}

func capturedPaymentTestOrder() OrderFacts {
	order := paymentTestOrder(time.Date(2026, 7, 19, 12, 10, 0, 0, time.UTC))
	order.State = StateScheduled
	order.ExpiresAt = nil
	order.PaymentState = PaymentStateCaptured
	order.CapturedPaise = order.FrozenTotalPaise
	return order
}

func paymentTestMeta(order OrderFacts, occurredAt time.Time, verified bool) FactMetadata {
	meta := FactMetadata{
		FactID:               "fact-1",
		Producer:             "v2-012",
		SourceAggregateID:    "payment-1",
		SourceVersion:        1,
		ExpectedOrderVersion: order.Version,
		OccurredAt:           occurredAt,
	}
	if verified {
		meta.VerifiedAt = &occurredAt
	}
	return meta
}

func applyPaymentTestDecision(order OrderFacts, decision Decision) OrderFacts {
	if decision.NextState != "" {
		order.State = decision.NextState
	}
	for _, effect := range decision.Effects {
		switch effect.Kind {
		case EffectSetPaymentState:
			order.PaymentState = effect.PaymentState
		case EffectSetRefundState:
			order.RefundState = effect.RefundState
		case EffectSetCapturedPaise:
			order.CapturedPaise = effect.AmountPaise
		case EffectDecreaseAmountDue:
			order.AmountDuePaise -= effect.AmountPaise
		case EffectReleaseWindow:
			order.WindowBooked = false
		case EffectCancelPickingTask:
			order.PickerTaskExists = false
		}
	}
	return order
}

func refundTrigger(decision Decision) string {
	for _, effect := range decision.Effects {
		if effect.Kind == EffectRequestRefundIntent {
			return effect.RefundTrigger
		}
	}
	return ""
}
