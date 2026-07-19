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
	expiresAt := time.Date(2026, 7, 19, 12, 10, 0, 0, time.UTC)
	now := expiresAt.Add(-time.Nanosecond)
	order := paymentTestOrder(expiresAt)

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
	wantNext := order
	wantNext.State = StateScheduled
	wantNext.PaymentState = PaymentStateCaptured
	wantNext.CapturedPaise = order.FrozenTotalPaise
	if !reflect.DeepEqual(next, wantNext) {
		t.Fatalf("next snapshot = %#v, want %#v", next, wantNext)
	}
}

func TestDecidePaymentCaptureAtOrAfterExpiry(t *testing.T) {
	t.Parallel()
	expiresAt := time.Date(2026, 7, 19, 12, 10, 0, 0, time.UTC)

	tests := []struct {
		name             string
		occurredAt       time.Time
		windowBooked     bool
		pickerTaskExists bool
		wantEffects      []Effect
	}{
		{
			name:             "at deadline releases booked resources",
			occurredAt:       expiresAt,
			windowBooked:     true,
			pickerTaskExists: true,
			wantEffects: []Effect{
				{Kind: EffectSetPaymentState, PaymentState: PaymentStateCaptured},
				{Kind: EffectSetCapturedPaise, AmountPaise: 2500},
				{Kind: EffectReleaseAllStock},
				{Kind: EffectReleaseWindow},
				{Kind: EffectCancelPickingTask},
				{Kind: EffectRequestRefundIntent, RefundTrigger: "late_capture_after_closed_order"},
			},
		},
		{
			name:             "after deadline omits nonexistent resources",
			occurredAt:       expiresAt.Add(time.Minute),
			windowBooked:     false,
			pickerTaskExists: false,
			wantEffects: []Effect{
				{Kind: EffectSetPaymentState, PaymentState: PaymentStateCaptured},
				{Kind: EffectSetCapturedPaise, AmountPaise: 2500},
				{Kind: EffectReleaseAllStock},
				{Kind: EffectRequestRefundIntent, RefundTrigger: "late_capture_after_closed_order"},
			},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			order := paymentTestOrder(expiresAt)
			order.WindowBooked = tt.windowBooked
			order.PickerTaskExists = tt.pickerTaskExists
			got := DecidePayment(order, PaymentCommand{
				Kind: PaymentApplyFact,
				Meta: paymentTestMeta(order, tt.occurredAt, true),
				Fact: &PaymentFact{Kind: PaymentCaptureVerified, AmountPaise: order.FrozenTotalPaise},
			})
			if !got.Accepted || got.NextState != StatePaymentExpired ||
				len(got.Timeline) != 1 || got.Timeline[0] != (StateTransition{
				Previous: StateAwaitingPayment,
				Next:     StatePaymentExpired,
				Reason:   "payment.expired",
			}) || !reflect.DeepEqual(got.Effects, tt.wantEffects) {
				t.Fatalf("DecidePayment() = %#v", got)
			}
			next := applyPaymentTestDecision(order, got)
			if next.State != StatePaymentExpired || next.PaymentState != PaymentStateCaptured ||
				next.CapturedPaise != order.FrozenTotalPaise || next.WindowBooked ||
				next.PickerTaskExists || refundTrigger(got) != "late_capture_after_closed_order" {
				t.Fatalf("next snapshot = %#v, decision = %#v", next, got)
			}
		})
	}
}

func TestDecidePaymentFailureAndRefundFacts(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 19, 12, 5, 0, 0, time.UTC)

	tests := []struct {
		name       string
		order      OrderFacts
		fact       PaymentFact
		wantRefund RefundState
	}{
		{
			name:       "capture failure is orthogonal to lifecycle",
			order:      paymentTestOrder(now.Add(5 * time.Minute)),
			fact:       PaymentFact{Kind: PaymentCaptureFailed},
			wantRefund: RefundStateNone,
		},
		{
			name:       "refund pending",
			order:      capturedPaymentTestOrder(),
			fact:       PaymentFact{Kind: PaymentRefundPending, AmountPaise: 1250},
			wantRefund: RefundStatePending,
		},
		{
			name:       "refund succeeded",
			order:      capturedPaymentTestOrder(),
			fact:       PaymentFact{Kind: PaymentRefundSucceeded, AmountPaise: 1250, RefundedPaise: 1250},
			wantRefund: RefundStateRefunded,
		},
		{
			name:       "refund failed",
			order:      capturedPaymentTestOrder(),
			fact:       PaymentFact{Kind: PaymentRefundFailed, AmountPaise: 1250},
			wantRefund: RefundStateFailed,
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
			wantDecision := Decision{Accepted: true}
			wantNext := tt.order
			switch tt.fact.Kind {
			case PaymentCaptureFailed:
				wantDecision.Effects = []Effect{{
					Kind:         EffectSetPaymentState,
					PaymentState: PaymentStateFailed,
				}}
				wantNext.PaymentState = PaymentStateFailed
			case PaymentRefundPending, PaymentRefundSucceeded, PaymentRefundFailed:
				wantDecision.Effects = []Effect{{
					Kind:          EffectSetRefundState,
					RefundState:   tt.wantRefund,
					RefundedPaise: tt.fact.RefundedPaise,
				}}
				wantNext.RefundState = tt.wantRefund
				wantNext.RefundedPaise = tt.fact.RefundedPaise
			}
			if !reflect.DeepEqual(got, wantDecision) {
				t.Fatalf("DecidePayment() = %#v, want %#v", got, wantDecision)
			}
			next := applyPaymentTestDecision(tt.order, got)
			if !reflect.DeepEqual(next, wantNext) {
				t.Fatalf("next snapshot = %#v, want %#v", next, wantNext)
			}
		})
	}
}

func TestDecidePaymentRejectsWrongProducer(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 19, 12, 5, 0, 0, time.UTC)
	order := paymentTestOrder(now.Add(5 * time.Minute))
	before := order
	meta := paymentTestMeta(order, now, true)
	meta.Producer = "v2-068"

	got := DecidePayment(order, PaymentCommand{
		Kind: PaymentApplyFact,
		Meta: meta,
		Fact: &PaymentFact{Kind: PaymentCaptureVerified, AmountPaise: order.FrozenTotalPaise},
	})

	want := Decision{RejectionCode: ProblemRequestValidationFailed}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DecidePayment() = %#v, want %#v", got, want)
	}
	if !reflect.DeepEqual(order, before) {
		t.Fatalf("rejected payment fact changed snapshot: before=%#v after=%#v", before, order)
	}
}

func TestDecidePaymentExpiryProducerMatrix(t *testing.T) {
	t.Parallel()
	expiresAt := time.Date(2026, 7, 19, 12, 10, 0, 0, time.UTC)
	order := paymentTestOrder(expiresAt)

	tests := []struct {
		name     string
		producer string
		accepted bool
	}{
		{name: "v2-068", producer: "v2-068", accepted: true},
		{name: "v2-012", producer: "v2-012"},
		{name: "unrelated", producer: "v2-016"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			meta := paymentTestMeta(order, expiresAt, false)
			meta.Producer = tt.producer
			got := DecidePayment(order, PaymentCommand{Kind: PaymentExpire, Meta: meta})
			if got.Accepted != tt.accepted {
				t.Fatalf("DecidePayment() = %#v, accepted want %v", got, tt.accepted)
			}
			if !tt.accepted && (got.RejectionCode != ProblemRequestValidationFailed ||
				got.NextState != "" || len(got.Timeline) != 0 || len(got.Effects) != 0) {
				t.Fatalf("DecidePayment() = %#v, want validation rejection without effects", got)
			}
		})
	}
}

func TestDecidePaymentSequentialRefundObligations(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 19, 12, 5, 0, 0, time.UTC)
	order := capturedPaymentTestOrder()
	order.AllocatedRefundPaise = 1000

	apply := func(fact PaymentFact, want Decision) {
		t.Helper()
		got := DecidePayment(order, PaymentCommand{
			Kind: PaymentApplyFact,
			Meta: paymentTestMeta(order, now, true),
			Fact: &fact,
		})
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("DecidePayment(%#v) = %#v, want %#v", fact, got, want)
		}
		order = applyPaymentTestDecision(order, got)
	}

	apply(PaymentFact{Kind: PaymentRefundPending, AmountPaise: 1000, RefundedPaise: 0}, Decision{
		Accepted: true,
		Effects: []Effect{{
			Kind: EffectSetRefundState, RefundState: RefundStatePending, RefundedPaise: 0,
		}},
	})
	apply(PaymentFact{Kind: PaymentRefundSucceeded, AmountPaise: 1000, RefundedPaise: 1000}, Decision{
		Accepted: true,
		Effects: []Effect{{
			Kind: EffectSetRefundState, RefundState: RefundStateRefunded, RefundedPaise: 1000,
		}},
	})

	order.AllocatedRefundPaise = 2000
	apply(PaymentFact{Kind: PaymentRefundPending, AmountPaise: 1000, RefundedPaise: 1000}, Decision{
		Accepted: true,
		Effects: []Effect{{
			Kind: EffectSetRefundState, RefundState: RefundStatePending, RefundedPaise: 1000,
		}},
	})
	apply(PaymentFact{Kind: PaymentRefundSucceeded, AmountPaise: 1000, RefundedPaise: 2000}, Decision{
		Accepted: true,
		Effects: []Effect{{
			Kind: EffectSetRefundState, RefundState: RefundStateRefunded, RefundedPaise: 2000,
		}},
	})
	apply(PaymentFact{Kind: PaymentRefundSucceeded, AmountPaise: 1000, RefundedPaise: 2000}, Decision{
		Accepted: true,
	})
}

func TestDecidePaymentOutOfOrderRefundAggregates(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 19, 12, 5, 0, 0, time.UTC)
	order := capturedPaymentTestOrder()
	order.AllocatedRefundPaise = 2000
	order.RefundState = RefundStatePending

	apply := func(fact PaymentFact, want Decision) {
		t.Helper()
		before := order
		got := DecidePayment(order, PaymentCommand{
			Kind: PaymentApplyFact,
			Meta: paymentTestMeta(order, now, true),
			Fact: &fact,
		})
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("DecidePayment(%#v) = %#v, want %#v", fact, got, want)
		}
		order = applyPaymentTestDecision(order, got)
		if len(want.Effects) == 0 && !reflect.DeepEqual(order, before) {
			t.Fatalf("no-op fact changed snapshot: before=%#v after=%#v", before, order)
		}
	}

	// Obligation B may be delivered before A. The aggregate total is authoritative.
	apply(PaymentFact{Kind: PaymentRefundSucceeded, AmountPaise: 1000, RefundedPaise: 2000}, Decision{
		Accepted: true,
		Effects: []Effect{{
			Kind: EffectSetRefundState, RefundState: RefundStateRefunded, RefundedPaise: 2000,
		}},
	})
	apply(PaymentFact{Kind: PaymentRefundSucceeded, AmountPaise: 1000, RefundedPaise: 1000}, Decision{
		Accepted: true,
	})
	apply(PaymentFact{Kind: PaymentRefundPending, AmountPaise: 1000, RefundedPaise: 1000}, Decision{
		Accepted: true,
	})
	apply(PaymentFact{Kind: PaymentRefundFailed, AmountPaise: 1000, RefundedPaise: 1000}, Decision{
		Accepted: true,
	})
}

func TestDecidePaymentCurrentRefundPendingAndFailureFacts(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 19, 12, 5, 0, 0, time.UTC)

	tests := []struct {
		name string
		from RefundState
		kind PaymentFactKind
		want Decision
	}{
		{
			name: "later allocation pending changes prior completed state",
			from: RefundStateRefunded,
			kind: PaymentRefundPending,
			want: Decision{Accepted: true, Effects: []Effect{{
				Kind: EffectSetRefundState, RefundState: RefundStatePending, RefundedPaise: 1000,
			}}},
		},
		{
			name: "duplicate pending is no-op",
			from: RefundStatePending,
			kind: PaymentRefundPending,
			want: Decision{Accepted: true},
		},
		{
			name: "current failure updates aggregate state",
			from: RefundStatePending,
			kind: PaymentRefundFailed,
			want: Decision{Accepted: true, Effects: []Effect{{
				Kind: EffectSetRefundState, RefundState: RefundStateFailed, RefundedPaise: 1000,
			}}},
		},
		{
			name: "duplicate failure is no-op",
			from: RefundStateFailed,
			kind: PaymentRefundFailed,
			want: Decision{Accepted: true},
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			order := capturedPaymentTestOrder()
			order.AllocatedRefundPaise = 2000
			order.RefundedPaise = 1000
			order.RefundState = tt.from
			got := DecidePayment(order, PaymentCommand{
				Kind: PaymentApplyFact,
				Meta: paymentTestMeta(order, now, true),
				Fact: &PaymentFact{Kind: tt.kind, AmountPaise: 1000, RefundedPaise: 1000},
			})
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("DecidePayment() = %#v, want %#v", got, tt.want)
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
				Meta: paymentExpiryTestMeta(valid, now),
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

func TestDecidePaymentProjectionValidation(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 7, 19, 12, 5, 0, 0, time.UTC)
	awaiting := paymentTestOrder(now.Add(5 * time.Minute))
	captured := capturedPaymentTestOrder()

	tests := []struct {
		name  string
		order OrderFacts
		fact  PaymentFact
	}{
		{
			name: "manual mode rejects captured projection",
			order: func() OrderFacts {
				order := manualPaymentTestOrder(PaymentModeCOD)
				order.CapturedPaise = 1
				return order
			}(),
			fact: PaymentFact{Kind: PaymentCaptureVerified, AmountPaise: 2500},
		},
		{
			name: "manual mode rejects refund projection",
			order: func() OrderFacts {
				order := manualPaymentTestOrder(PaymentModePayAtPickup)
				order.RefundState = RefundStatePending
				return order
			}(),
			fact: PaymentFact{Kind: PaymentCaptureFailed},
		},
		{
			name: "capture failure requires awaiting capture",
			order: func() OrderFacts {
				order := awaiting
				order.PaymentState = PaymentStateCaptured
				order.CapturedPaise = order.FrozenTotalPaise
				return order
			}(),
			fact: PaymentFact{Kind: PaymentCaptureFailed},
		},
		{
			name: "verified capture rejects preexisting captured paise",
			order: func() OrderFacts {
				order := awaiting
				order.CapturedPaise = 1
				return order
			}(),
			fact: PaymentFact{Kind: PaymentCaptureVerified, AmountPaise: awaiting.FrozenTotalPaise},
		},
		{
			name: "refund requires allocated liability",
			order: func() OrderFacts {
				order := captured
				order.AllocatedRefundPaise = 0
				return order
			}(),
			fact: PaymentFact{Kind: PaymentRefundPending, AmountPaise: 1},
		},
		{
			name:  "refund cannot exceed allocated liability",
			order: captured,
			fact:  PaymentFact{Kind: PaymentRefundPending, AmountPaise: captured.AllocatedRefundPaise + 1},
		},
		{
			name:  "succeeded aggregate cannot exceed allocation",
			order: captured,
			fact: PaymentFact{
				Kind:          PaymentRefundSucceeded,
				AmountPaise:   captured.AllocatedRefundPaise,
				RefundedPaise: captured.AllocatedRefundPaise + 1,
			},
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
			if got.Accepted || got.RejectionCode != ProblemRequestValidationFailed ||
				got.NextState != "" || len(got.Timeline) != 0 || len(got.Effects) != 0 {
				t.Fatalf("DecidePayment() = %#v, want projection validation rejection", got)
			}
		})
	}
}

func TestValidPaymentProjectionRejectsImpossibleCapturedOrRefundSnapshots(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		order OrderFacts
	}{
		{
			name: "captured paise must equal frozen total",
			order: func() OrderFacts {
				order := capturedPaymentTestOrder()
				order.CapturedPaise--
				return order
			}(),
		},
		{
			name: "refund state requires allocated liability",
			order: func() OrderFacts {
				order := capturedPaymentTestOrder()
				order.RefundState = RefundStatePending
				order.AllocatedRefundPaise = 0
				return order
			}(),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if validPaymentProjection(tt.order, nil) {
				t.Fatalf("validPaymentProjection(%#v, nil) = true, want false", tt.order)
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
		Meta: paymentExpiryTestMeta(order, expiresAt.Add(-time.Nanosecond)),
	})
	if before.RejectionCode != ProblemStateInvalidTransition || len(before.Effects) != 0 {
		t.Fatalf("before expiry = %#v", before)
	}

	for _, occurredAt := range []time.Time{expiresAt, expiresAt.Add(time.Minute)} {
		got := DecidePayment(order, PaymentCommand{
			Kind: PaymentExpire,
			Meta: paymentExpiryTestMeta(order, occurredAt),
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

func TestDecidePaymentExpiryRejectsImpossibleProjection(t *testing.T) {
	t.Parallel()
	expiresAt := time.Date(2026, 7, 19, 12, 10, 0, 0, time.UTC)
	valid := paymentTestOrder(expiresAt)

	tests := []struct {
		name  string
		order OrderFacts
	}{
		{
			name: "COD",
			order: func() OrderFacts {
				order := valid
				order.PaymentMode = PaymentModeCOD
				order.PaymentState = PaymentStateNotRequired
				return order
			}(),
		},
		{
			name: "pay at pickup",
			order: func() OrderFacts {
				order := valid
				order.PaymentMode = PaymentModePayAtPickup
				order.PaymentState = PaymentStateNotRequired
				return order
			}(),
		},
		{
			name: "Razorpay captured",
			order: func() OrderFacts {
				order := valid
				order.PaymentState = PaymentStateCaptured
				order.CapturedPaise = order.FrozenTotalPaise
				return order
			}(),
		},
		{
			name: "captured paise with awaiting capture",
			order: func() OrderFacts {
				order := valid
				order.CapturedPaise = 1
				return order
			}(),
		},
		{
			name: "allocated refund with awaiting capture",
			order: func() OrderFacts {
				order := valid
				order.CapturedPaise = 1
				order.AllocatedRefundPaise = 1
				return order
			}(),
		},
		{
			name: "refund projection with awaiting capture",
			order: func() OrderFacts {
				order := valid
				order.RefundState = RefundStatePending
				return order
			}(),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			before := tt.order
			got := DecidePayment(tt.order, PaymentCommand{
				Kind: PaymentExpire,
				Meta: paymentExpiryTestMeta(tt.order, expiresAt),
			})
			if got.Accepted || got.RejectionCode != ProblemRequestValidationFailed ||
				got.NextState != "" || len(got.Timeline) != 0 || len(got.Effects) != 0 {
				t.Fatalf("DecidePayment() = %#v, want validation rejection without effects", got)
			}
			if !reflect.DeepEqual(tt.order, before) {
				t.Fatalf("rejected expiry changed snapshot: before=%#v after=%#v", before, tt.order)
			}
		})
	}
}

func TestDecidePaymentExpiryAcceptsFailedCaptureProjection(t *testing.T) {
	t.Parallel()
	expiresAt := time.Date(2026, 7, 19, 12, 10, 0, 0, time.UTC)
	order := paymentTestOrder(expiresAt)
	order.PaymentState = PaymentStateFailed

	got := DecidePayment(order, PaymentCommand{
		Kind: PaymentExpire,
		Meta: paymentExpiryTestMeta(order, expiresAt),
	})
	if !got.Accepted || got.NextState != StatePaymentExpired {
		t.Fatalf("DecidePayment() = %#v, want accepted payment_expired", got)
	}
}

func TestPaymentCancellationSequences(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("testdata/payment/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 4 {
		t.Fatalf("fixture count = %d, want 4", len(files))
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
	Name                        string                `json:"name"`
	InitialState                OrderState            `json:"initial_state"`
	InitialPayment              PaymentState          `json:"initial_payment_state"`
	InitialRefund               RefundState           `json:"initial_refund_state"`
	InitialCapturedPaise        int64                 `json:"initial_captured_paise"`
	InitialAllocatedRefundPaise int64                 `json:"initial_allocated_refund_paise"`
	InitialRefundedPaise        int64                 `json:"initial_refunded_paise"`
	ExpiresAt                   time.Time             `json:"expires_at"`
	DefersLaterPickedToPlan05   bool                  `json:"defers_later_picked_to_plan_05"`
	Steps                       []paymentSequenceStep `json:"steps"`
}

type paymentSequenceStep struct {
	Kind          string                  `json:"kind"`
	OccurredAt    time.Time               `json:"occurred_at"`
	Accepted      bool                    `json:"accepted"`
	RejectionCode string                  `json:"rejection_code"`
	NextState     OrderState              `json:"next_state"`
	EffectKinds   []EffectKind            `json:"effect_kinds"`
	RefundTrigger string                  `json:"refund_trigger"`
	AmountPaise   int64                   `json:"amount_paise"`
	RefundedPaise int64                   `json:"refunded_paise"`
	Snapshot      paymentSequenceSnapshot `json:"snapshot"`
}

type paymentSequenceSnapshot struct {
	Version              uint64       `json:"version"`
	State                OrderState   `json:"state"`
	PaymentState         PaymentState `json:"payment_state"`
	RefundState          RefundState  `json:"refund_state"`
	CapturedPaise        int64        `json:"captured_paise"`
	AllocatedRefundPaise int64        `json:"allocated_refund_paise"`
	RefundedPaise        int64        `json:"refunded_paise"`
	AmountDuePaise       int64        `json:"amount_due_paise"`
	WindowBooked         bool         `json:"window_booked"`
	PickerTaskExists     bool         `json:"picker_task_exists"`
}

func runPaymentSequenceFixture(t *testing.T, fixture paymentSequenceFixture) {
	t.Helper()
	order := paymentTestOrder(fixture.ExpiresAt)
	order.State = fixture.InitialState
	order.PaymentState = fixture.InitialPayment
	if fixture.InitialRefund != "" {
		order.RefundState = fixture.InitialRefund
	}
	order.CapturedPaise = fixture.InitialCapturedPaise
	order.AllocatedRefundPaise = fixture.InitialAllocatedRefundPaise
	order.RefundedPaise = fixture.InitialRefundedPaise
	if order.State != StateAwaitingPayment {
		order.ExpiresAt = nil
	}
	if fixture.Name == "cancellation commits before first picked" && !fixture.DefersLaterPickedToPlan05 {
		t.Fatal("cancellation winner fixture must explicitly defer later Picked rejection to Plan 05")
	}

	for _, step := range fixture.Steps {
		before := order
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
				Meta: paymentExpiryTestMeta(order, step.OccurredAt),
			})
		case "cancel":
			decision = DecideCancellation(order, CancellationCommand{
				Meta:   paymentTestMeta(order, step.OccurredAt, false),
				Guards: Guards{CustomerCancelEnabled: true},
			})
		case "refund_pending":
			decision = DecidePayment(order, PaymentCommand{
				Kind: PaymentApplyFact,
				Meta: paymentTestMeta(order, step.OccurredAt, true),
				Fact: &PaymentFact{
					Kind:          PaymentRefundPending,
					AmountPaise:   step.AmountPaise,
					RefundedPaise: step.RefundedPaise,
				},
			})
		case "refund_succeeded":
			decision = DecidePayment(order, PaymentCommand{
				Kind: PaymentApplyFact,
				Meta: paymentTestMeta(order, step.OccurredAt, true),
				Fact: &PaymentFact{
					Kind:          PaymentRefundSucceeded,
					AmountPaise:   step.AmountPaise,
					RefundedPaise: step.RefundedPaise,
				},
			})
		default:
			t.Fatalf("unknown fixture step %q", step.Kind)
		}

		if decision.Accepted != step.Accepted || decision.RejectionCode != step.RejectionCode {
			t.Fatalf("%s %s: decision = %#v", fixture.Name, step.Kind, decision)
		}
		if !decision.Accepted {
			if decision.NextState != "" || len(decision.Timeline) != 0 || len(decision.Effects) != 0 {
				t.Fatalf("%s %s: rejected decision has mutations: %#v", fixture.Name, step.Kind, decision)
			}
			if !reflect.DeepEqual(order, before) {
				t.Fatalf("%s %s: rejected snapshot changed: before=%#v after=%#v", fixture.Name, step.Kind, before, order)
			}
			assertPaymentSequenceSnapshot(t, before, order, step.Snapshot)
			continue
		}
		if decision.NextState != step.NextState || !reflect.DeepEqual(effectKinds(decision), step.EffectKinds) ||
			refundTrigger(decision) != step.RefundTrigger {
			t.Fatalf("%s %s: decision = %#v", fixture.Name, step.Kind, decision)
		}
		order = applyPaymentTestDecision(order, decision)
		order.Version++
		assertPaymentSequenceSnapshot(t, before, order, step.Snapshot)
	}
}

func assertPaymentSequenceSnapshot(t *testing.T, before, got OrderFacts, want paymentSequenceSnapshot) {
	t.Helper()
	expected := before
	expected.Version = want.Version
	expected.State = want.State
	expected.PaymentState = want.PaymentState
	expected.RefundState = want.RefundState
	expected.CapturedPaise = want.CapturedPaise
	expected.AllocatedRefundPaise = want.AllocatedRefundPaise
	expected.RefundedPaise = want.RefundedPaise
	expected.AmountDuePaise = want.AmountDuePaise
	expected.WindowBooked = want.WindowBooked
	expected.PickerTaskExists = want.PickerTaskExists
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("full snapshot = %#v, want %#v", got, expected)
	}
}

func effectKinds(decision Decision) []EffectKind {
	kinds := make([]EffectKind, len(decision.Effects))
	for i, effect := range decision.Effects {
		kinds[i] = effect.Kind
	}
	return kinds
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
	order.AllocatedRefundPaise = 1250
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

func paymentExpiryTestMeta(order OrderFacts, occurredAt time.Time) FactMetadata {
	meta := paymentTestMeta(order, occurredAt, false)
	meta.Producer = "v2-068"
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
			order.RefundedPaise = effect.RefundedPaise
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
