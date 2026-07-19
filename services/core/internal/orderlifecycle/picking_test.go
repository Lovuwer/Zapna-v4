package orderlifecycle

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestDecidePickerClaim(t *testing.T) {
	t.Parallel()
	order := pickingTestOrder(PaymentModeRazorpay)
	order.State = StateScheduled
	at := pickingTestTime()

	got := DecidePicking(order, PickingCommand{
		Meta: pickingTestMeta(order, at),
		Fact: PickingFact{Kind: PickingPickerClaimed},
	})
	want := Decision{
		Accepted:  true,
		NextState: StatePicking,
		Timeline: []StateTransition{{
			Previous: StateScheduled,
			Next:     StatePicking,
			Reason:   "picker.claimed",
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DecidePicking() = %#v, want %#v", got, want)
	}
}

func TestDecideFirstPicked(t *testing.T) {
	t.Parallel()
	order := pickingTestOrder(PaymentModeRazorpay)
	at := pickingTestTime()

	got := DecidePicking(order, PickingCommand{
		Meta: pickingTestMeta(order, at),
		Fact: PickingFact{Kind: PickingLinePicked, LineID: "line-1", Revision: 1},
	})
	want := Decision{
		Accepted: true,
		Effects: []Effect{
			{Kind: EffectSetLineState, LineID: "line-1", LineRevision: 1, LineState: LineStatePicked},
			{Kind: EffectConsumeStockLine, LineID: "line-1", LineRevision: 1},
			{Kind: EffectSetFirstPickedAt, OccurredAt: at},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DecidePicking() = %#v, want %#v", got, want)
	}

	next := applyPickingTestDecision(order, got, at)
	wantNext := clonePickingTestOrder(order)
	wantNext.Lines[0].State = LineStatePicked
	wantNext.FirstPickedAt = &at
	if !reflect.DeepEqual(next, wantNext) {
		t.Fatalf("next snapshot = %#v, want %#v", next, wantNext)
	}

	order = next
	order.Version++
	got = DecidePicking(order, PickingCommand{
		Meta: pickingTestMeta(order, at.Add(time.Minute)),
		Fact: PickingFact{Kind: PickingLinePicked, LineID: "line-2", Revision: 1},
	})
	want = Decision{
		Accepted: true,
		Effects: []Effect{
			{Kind: EffectSetLineState, LineID: "line-2", LineRevision: 1, LineState: LineStatePicked},
			{Kind: EffectConsumeStockLine, LineID: "line-2", LineRevision: 1},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("second DecidePicking() = %#v, want %#v", got, want)
	}
}

func TestDecidePickingValidation(t *testing.T) {
	t.Parallel()
	order := pickingTestOrder(PaymentModeRazorpay)
	at := pickingTestTime()

	tests := []struct {
		name    string
		order   OrderFacts
		command PickingCommand
		code    string
	}{
		{
			name:  "wrong producer",
			order: order,
			command: func() PickingCommand {
				meta := pickingTestMeta(order, at)
				meta.Producer = "v2-068"
				return PickingCommand{Meta: meta, Fact: PickingFact{Kind: PickingLinePicked, LineID: "line-1", Revision: 1}}
			}(),
			code: ProblemRequestValidationFailed,
		},
		{
			name:  "stale order version",
			order: order,
			command: func() PickingCommand {
				meta := pickingTestMeta(order, at)
				meta.ExpectedOrderVersion++
				return PickingCommand{Meta: meta, Fact: PickingFact{Kind: PickingLinePicked, LineID: "line-1", Revision: 1}}
			}(),
			code: ProblemObjectVersionConflict,
		},
		{
			name:    "unknown kind",
			order:   order,
			command: PickingCommand{Meta: pickingTestMeta(order, at), Fact: PickingFact{Kind: "unknown"}},
			code:    ProblemRequestValidationFailed,
		},
		{
			name:    "line fact requires line ID",
			order:   order,
			command: PickingCommand{Meta: pickingTestMeta(order, at), Fact: PickingFact{Kind: PickingLinePicked, Revision: 1}},
			code:    ProblemRequestValidationFailed,
		},
		{
			name:    "line fact requires revision",
			order:   order,
			command: PickingCommand{Meta: pickingTestMeta(order, at), Fact: PickingFact{Kind: PickingLineUnavailable, LineID: "line-1"}},
			code:    ProblemRequestValidationFailed,
		},
		{
			name:    "claim forbids line fields",
			order:   order,
			command: PickingCommand{Meta: pickingTestMeta(order, at), Fact: PickingFact{Kind: PickingPickerClaimed, LineID: "line-1", Revision: 1}},
			code:    ProblemRequestValidationFailed,
		},
		{
			name:    "pack forbids line fields",
			order:   order,
			command: PickingCommand{Meta: pickingTestMeta(order, at), Fact: PickingFact{Kind: PickingPacked, LineID: "line-1", Revision: 1}},
			code:    ProblemRequestValidationFailed,
		},
		{
			name:  "line revision must match",
			order: order,
			command: PickingCommand{
				Meta: pickingTestMeta(order, at),
				Fact: PickingFact{Kind: PickingLinePicked, LineID: "line-1", Revision: 2},
			},
			code: ProblemObjectVersionConflict,
		},
		{
			name: "line must be pending",
			order: func() OrderFacts {
				order := clonePickingTestOrder(order)
				order.Lines[0].State = LineStatePicked
				return order
			}(),
			command: PickingCommand{
				Meta: pickingTestMeta(order, at),
				Fact: PickingFact{Kind: PickingLinePicked, LineID: "line-1", Revision: 1},
			},
			code: ProblemStateInvalidTransition,
		},
		{
			name: "cancelled order",
			order: func() OrderFacts {
				order := order
				order.State = StateCancelled
				return order
			}(),
			command: PickingCommand{
				Meta: pickingTestMeta(order, at),
				Fact: PickingFact{Kind: PickingLinePicked, LineID: "line-1", Revision: 1},
			},
			code: ProblemStateInvalidTransition,
		},
		{
			name: "payment expired order",
			order: func() OrderFacts {
				order := order
				order.State = StatePaymentExpired
				return order
			}(),
			command: PickingCommand{
				Meta: pickingTestMeta(order, at),
				Fact: PickingFact{Kind: PickingLinePicked, LineID: "line-1", Revision: 1},
			},
			code: ProblemStateInvalidTransition,
		},
		{
			name: "unable to fulfil order",
			order: func() OrderFacts {
				order := order
				order.State = StateUnableToFulfil
				return order
			}(),
			command: PickingCommand{
				Meta: pickingTestMeta(order, at),
				Fact: PickingFact{Kind: PickingLinePicked, LineID: "line-1", Revision: 1},
			},
			code: ProblemStateInvalidTransition,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			before := clonePickingTestOrder(tt.order)
			command := tt.command
			command.Meta.ExpectedOrderVersion = tt.order.Version
			if tt.name == "stale order version" {
				command.Meta.ExpectedOrderVersion++
			}
			got := DecidePicking(tt.order, command)
			want := Decision{RejectionCode: tt.code}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("DecidePicking() = %#v, want %#v", got, want)
			}
			if !reflect.DeepEqual(tt.order, before) {
				t.Fatalf("rejected command mutated order: before=%#v after=%#v", before, tt.order)
			}
		})
	}
}

func TestDecidePickingRejectsUnsafeFinancialProjections(t *testing.T) {
	t.Parallel()
	at := pickingTestTime()

	tests := []struct {
		name  string
		order OrderFacts
	}{
		{
			name: "Razorpay is not captured",
			order: func() OrderFacts {
				order := pickingTestOrder(PaymentModeRazorpay)
				order.PaymentState = PaymentStateAwaitingCapture
				order.CapturedPaise = 0
				return order
			}(),
		},
		{
			name: "Razorpay captured amount is inconsistent",
			order: func() OrderFacts {
				order := pickingTestOrder(PaymentModeRazorpay)
				order.CapturedPaise--
				return order
			}(),
		},
		{
			name: "manual payment mode has captured projection",
			order: func() OrderFacts {
				order := pickingTestOrder(PaymentModeCOD)
				order.PaymentState = PaymentStateCaptured
				order.CapturedPaise = order.FrozenTotalPaise
				return order
			}(),
		},
		{
			name: "manual payment mode has refund projection",
			order: func() OrderFacts {
				order := pickingTestOrder(PaymentModePayAtPickup)
				order.RefundState = RefundStatePending
				return order
			}(),
		},
		{
			name: "frozen line total exceeds current amount due",
			order: func() OrderFacts {
				order := pickingTestOrder(PaymentModeCOD)
				order.AmountDuePaise = order.Lines[0].FrozenLineTotalPaise - 1
				return order
			}(),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			before := clonePickingTestOrder(tt.order)
			got := DecidePicking(tt.order, PickingCommand{
				Meta: pickingTestMeta(tt.order, at),
				Fact: PickingFact{Kind: PickingLineUnavailable, LineID: "line-1", Revision: 1},
			})
			want := Decision{RejectionCode: ProblemRequestValidationFailed}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("DecidePicking() = %#v, want %#v", got, want)
			}
			if !reflect.DeepEqual(tt.order, before) {
				t.Fatalf("rejected command mutated snapshot: before=%#v after=%#v", before, tt.order)
			}
		})
	}
}

func TestDecidePartialUnavailable(t *testing.T) {
	t.Parallel()
	at := pickingTestTime()
	tests := []struct {
		name        string
		mode        PaymentMode
		wantEffects []Effect
		wantDue     int64
	}{
		{
			name: "captured Razorpay emits typed line trigger",
			mode: PaymentModeRazorpay,
			wantEffects: []Effect{
				{Kind: EffectSetLineState, LineID: "line-1", LineRevision: 1, LineState: LineStateUnavailable},
				{Kind: EffectReleaseStockLine, LineID: "line-1", LineRevision: 1},
				{Kind: EffectSetListingAvailabilityZero, LineID: "line-1", LineRevision: 1},
				{Kind: EffectRequestRefundIntent, LineID: "line-1", LineRevision: 1, RefundTrigger: "picker_line_unavailable"},
			},
			wantDue: 2500,
		},
		{
			name: "COD reduces due by frozen line total",
			mode: PaymentModeCOD,
			wantEffects: []Effect{
				{Kind: EffectSetLineState, LineID: "line-1", LineRevision: 1, LineState: LineStateUnavailable},
				{Kind: EffectReleaseStockLine, LineID: "line-1", LineRevision: 1},
				{Kind: EffectSetListingAvailabilityZero, LineID: "line-1", LineRevision: 1},
				{Kind: EffectDecreaseAmountDue, AmountPaise: 1000},
			},
			wantDue: 1500,
		},
		{
			name: "pay at pickup reduces due by frozen line total",
			mode: PaymentModePayAtPickup,
			wantEffects: []Effect{
				{Kind: EffectSetLineState, LineID: "line-1", LineRevision: 1, LineState: LineStateUnavailable},
				{Kind: EffectReleaseStockLine, LineID: "line-1", LineRevision: 1},
				{Kind: EffectSetListingAvailabilityZero, LineID: "line-1", LineRevision: 1},
				{Kind: EffectDecreaseAmountDue, AmountPaise: 1000},
			},
			wantDue: 1500,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			order := pickingTestOrder(tt.mode)
			got := DecidePicking(order, PickingCommand{
				Meta: pickingTestMeta(order, at),
				Fact: PickingFact{Kind: PickingLineUnavailable, LineID: "line-1", Revision: 1},
			})
			want := Decision{Accepted: true, Effects: tt.wantEffects}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("DecidePicking() = %#v, want %#v", got, want)
			}
			next := applyPickingTestDecision(order, got, at)
			wantNext := clonePickingTestOrder(order)
			wantNext.Lines[0].State = LineStateUnavailable
			wantNext.AmountDuePaise = tt.wantDue
			if !reflect.DeepEqual(next, wantNext) {
				t.Fatalf("next snapshot = %#v, want %#v", next, wantNext)
			}
			if next.FrozenDeliveryFeePaise != order.FrozenDeliveryFeePaise {
				t.Fatalf("frozen fee changed from %d to %d", order.FrozenDeliveryFeePaise, next.FrozenDeliveryFeePaise)
			}
		})
	}
}

func TestDecideAllLinesUnavailable(t *testing.T) {
	t.Parallel()
	at := pickingTestTime()
	tests := []struct {
		name        string
		mode        PaymentMode
		resources   bool
		wantEffects []Effect
		wantDue     int64
	}{
		{
			name:      "captured Razorpay emits only final trigger",
			mode:      PaymentModeRazorpay,
			resources: true,
			wantEffects: []Effect{
				{Kind: EffectSetLineState, LineID: "line-2", LineRevision: 1, LineState: LineStateUnavailable},
				{Kind: EffectReleaseStockLine, LineID: "line-2", LineRevision: 1},
				{Kind: EffectSetListingAvailabilityZero, LineID: "line-2", LineRevision: 1},
				{Kind: EffectReleaseWindow},
				{Kind: EffectCancelPickingTask},
				{Kind: EffectRequestRefundIntent, RefundTrigger: "all_lines_unavailable"},
			},
			wantDue: 2500,
		},
		{
			name:      "COD closes exact remaining due",
			mode:      PaymentModeCOD,
			resources: true,
			wantEffects: []Effect{
				{Kind: EffectSetLineState, LineID: "line-2", LineRevision: 1, LineState: LineStateUnavailable},
				{Kind: EffectReleaseStockLine, LineID: "line-2", LineRevision: 1},
				{Kind: EffectSetListingAvailabilityZero, LineID: "line-2", LineRevision: 1},
				{Kind: EffectReleaseWindow},
				{Kind: EffectCancelPickingTask},
				{Kind: EffectDecreaseAmountDue, AmountPaise: 1500},
			},
			wantDue: 0,
		},
		{
			name:      "pay at pickup omits absent resources",
			mode:      PaymentModePayAtPickup,
			resources: false,
			wantEffects: []Effect{
				{Kind: EffectSetLineState, LineID: "line-2", LineRevision: 1, LineState: LineStateUnavailable},
				{Kind: EffectReleaseStockLine, LineID: "line-2", LineRevision: 1},
				{Kind: EffectSetListingAvailabilityZero, LineID: "line-2", LineRevision: 1},
				{Kind: EffectDecreaseAmountDue, AmountPaise: 1500},
			},
			wantDue: 0,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			order := pickingTestOrder(tt.mode)
			order.Lines[0].State = LineStateUnavailable
			if tt.mode != PaymentModeRazorpay {
				order.AmountDuePaise = 1500
			}
			order.WindowBooked = tt.resources
			order.PickerTaskExists = tt.resources

			got := DecidePicking(order, PickingCommand{
				Meta: pickingTestMeta(order, at),
				Fact: PickingFact{Kind: PickingLineUnavailable, LineID: "line-2", Revision: 1},
			})
			want := Decision{
				Accepted:  true,
				NextState: StateUnableToFulfil,
				Timeline: []StateTransition{{
					Previous: StatePicking,
					Next:     StateUnableToFulfil,
					Reason:   "picker.all_lines_unavailable",
				}},
				Effects: tt.wantEffects,
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("DecidePicking() = %#v, want %#v", got, want)
			}
			next := applyPickingTestDecision(order, got, at)
			wantNext := clonePickingTestOrder(order)
			wantNext.State = StateUnableToFulfil
			wantNext.Lines[1].State = LineStateUnavailable
			wantNext.AmountDuePaise = tt.wantDue
			wantNext.WindowBooked = false
			wantNext.PickerTaskExists = false
			wantNext.Timeline = []StatusEventFacts{{
				OccurredAt: at,
				Previous:   StatePicking,
				Next:       StateUnableToFulfil,
				Reason:     "picker.all_lines_unavailable",
			}}
			if !reflect.DeepEqual(next, wantNext) {
				t.Fatalf("next snapshot = %#v, want %#v", next, wantNext)
			}
		})
	}
}

func TestDecidePacked(t *testing.T) {
	t.Parallel()
	at := pickingTestTime()
	for _, mode := range []FulfilmentMode{FulfilmentModeDelivery, FulfilmentModePickup} {
		mode := mode
		t.Run(string(mode), func(t *testing.T) {
			t.Parallel()
			order := pickingTestOrder(PaymentModeRazorpay)
			order.FulfilmentMode = mode
			order.Lines[0].State = LineStatePicked
			order.Lines[1].State = LineStateUnavailable

			got := DecidePicking(order, PickingCommand{
				Meta: pickingTestMeta(order, at),
				Fact: PickingFact{Kind: PickingPacked},
			})
			want := Decision{
				Accepted:  true,
				NextState: StatePacked,
				Timeline: []StateTransition{{
					Previous: StatePicking,
					Next:     StatePacked,
					Reason:   "picker.packed",
				}},
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("DecidePicking() = %#v, want %#v", got, want)
			}
		})
	}
}

func TestDecidePackedRejectsInvalidLineProjection(t *testing.T) {
	t.Parallel()
	at := pickingTestTime()
	tests := []struct {
		name  string
		order OrderFacts
	}{
		{name: "pending line", order: pickingTestOrder(PaymentModeRazorpay)},
		{
			name: "no picked line",
			order: func() OrderFacts {
				order := pickingTestOrder(PaymentModeRazorpay)
				order.Lines[0].State = LineStateUnavailable
				order.Lines[1].State = LineStateUnavailable
				return order
			}(),
		},
		{
			name: "wrong order state",
			order: func() OrderFacts {
				order := pickingTestOrder(PaymentModeRazorpay)
				order.State = StateScheduled
				order.Lines[0].State = LineStatePicked
				order.Lines[1].State = LineStateUnavailable
				return order
			}(),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := DecidePicking(tt.order, PickingCommand{
				Meta: pickingTestMeta(tt.order, at),
				Fact: PickingFact{Kind: PickingPacked},
			})
			want := Decision{RejectionCode: ProblemStateInvalidTransition}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("DecidePicking() = %#v, want %#v", got, want)
			}
		})
	}
}

func TestPickingSequences(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("testdata/picking/*.json")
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
			var fixture pickingSequenceFixture
			if err := json.Unmarshal(data, &fixture); err != nil {
				t.Fatal(err)
			}
			runPickingSequenceFixture(t, fixture)
		})
	}
}

type pickingSequenceFixture struct {
	Name        string                `json:"name"`
	PaymentMode PaymentMode           `json:"payment_mode"`
	Steps       []pickingSequenceStep `json:"steps"`
}

type pickingSequenceStep struct {
	Kind          string                    `json:"kind"`
	LineID        string                    `json:"line_id"`
	Revision      uint64                    `json:"revision"`
	OccurredAt    time.Time                 `json:"occurred_at"`
	Accepted      bool                      `json:"accepted"`
	RejectionCode string                    `json:"rejection_code"`
	NextState     OrderState                `json:"next_state"`
	Effects       []EffectKind              `json:"effect_kinds"`
	RefundTrigger string                    `json:"refund_trigger"`
	State         OrderState                `json:"state"`
	FirstPickedAt *time.Time                `json:"first_picked_at"`
	AmountDue     int64                     `json:"amount_due_paise"`
	WindowBooked  bool                      `json:"window_booked"`
	PickerTask    bool                      `json:"picker_task_exists"`
	LineStates    []LineState               `json:"line_states"`
	LineRevisions []uint64                  `json:"line_revisions"`
	Timeline      []pickingSequenceTimeline `json:"timeline"`
}

type pickingSequenceTimeline struct {
	OccurredAt time.Time  `json:"occurred_at"`
	Previous   OrderState `json:"previous"`
	Next       OrderState `json:"next"`
	Reason     string     `json:"reason"`
}

func runPickingSequenceFixture(t *testing.T, fixture pickingSequenceFixture) {
	t.Helper()
	order := pickingTestOrder(fixture.PaymentMode)
	for _, step := range fixture.Steps {
		before := clonePickingTestOrder(order)
		var got Decision
		switch step.Kind {
		case "cancel":
			got = DecideCancellation(order, CancellationCommand{
				Meta:   pickingTestMeta(order, step.OccurredAt),
				Guards: Guards{CustomerCancelEnabled: true},
			})
		case "line_picked":
			got = DecidePicking(order, PickingCommand{
				Meta: pickingTestMeta(order, step.OccurredAt),
				Fact: PickingFact{Kind: PickingLinePicked, LineID: step.LineID, Revision: step.Revision},
			})
		case "line_unavailable":
			got = DecidePicking(order, PickingCommand{
				Meta: pickingTestMeta(order, step.OccurredAt),
				Fact: PickingFact{Kind: PickingLineUnavailable, LineID: step.LineID, Revision: step.Revision},
			})
		default:
			t.Fatalf("unknown fixture step %q", step.Kind)
		}
		if got.Accepted != step.Accepted || got.RejectionCode != step.RejectionCode ||
			got.NextState != step.NextState || !reflect.DeepEqual(effectKinds(got), step.Effects) ||
			refundTrigger(got) != step.RefundTrigger {
			t.Fatalf("%s %s: decision = %#v", fixture.Name, step.Kind, got)
		}
		if !reflect.DeepEqual(order, before) {
			t.Fatalf("%s %s mutated immutable input: before=%#v after=%#v", fixture.Name, step.Kind, before, order)
		}
		if got.Accepted {
			order = applyPickingTestDecision(before, got, step.OccurredAt)
			order.Version++
		}
		want := clonePickingTestOrder(before)
		want.Version = order.Version
		want.State = step.State
		want.FirstPickedAt = step.FirstPickedAt
		want.AmountDuePaise = step.AmountDue
		want.WindowBooked = step.WindowBooked
		want.PickerTaskExists = step.PickerTask
		if len(step.LineStates) != len(want.Lines) {
			t.Fatalf("%s %s: line state count = %d", fixture.Name, step.Kind, len(step.LineStates))
		}
		if len(step.LineRevisions) != len(want.Lines) {
			t.Fatalf("%s %s: line revision count = %d", fixture.Name, step.Kind, len(step.LineRevisions))
		}
		for i := range want.Lines {
			want.Lines[i].State = step.LineStates[i]
			want.Lines[i].Revision = step.LineRevisions[i]
		}
		if step.Timeline == nil {
			want.Timeline = nil
		} else {
			want.Timeline = make([]StatusEventFacts, len(step.Timeline))
			for i, event := range step.Timeline {
				want.Timeline[i] = StatusEventFacts{
					OccurredAt: event.OccurredAt,
					Previous:   event.Previous,
					Next:       event.Next,
					Reason:     event.Reason,
				}
			}
		}
		if !reflect.DeepEqual(order, want) {
			t.Fatalf("%s %s: full snapshot = %#v, want %#v", fixture.Name, step.Kind, order, want)
		}
	}
}

func pickingTestOrder(mode PaymentMode) OrderFacts {
	order := OrderFacts{
		OrderID:                "order-1",
		Version:                1,
		State:                  StatePicking,
		PaymentMode:            mode,
		PaymentState:           PaymentStateNotRequired,
		RefundState:            RefundStateNone,
		FulfilmentMode:         FulfilmentModeDelivery,
		PickerTaskExists:       true,
		WindowBooked:           true,
		FrozenTotalPaise:       2500,
		FrozenDeliveryFeePaise: 500,
		AmountDuePaise:         2500,
		Lines: []LineFacts{
			{
				LineID:               "line-1",
				ProductName:          "Rice",
				Revision:             1,
				State:                LineStatePending,
				Quantity:             1,
				FrozenUnitPricePaise: 1000,
				FrozenLineTotalPaise: 1000,
			},
			{
				LineID:               "line-2",
				ProductName:          "Dal",
				Revision:             1,
				State:                LineStatePending,
				Quantity:             1,
				FrozenUnitPricePaise: 1000,
				FrozenLineTotalPaise: 1000,
			},
		},
	}
	if mode == PaymentModeRazorpay {
		order.PaymentState = PaymentStateCaptured
		order.CapturedPaise = order.FrozenTotalPaise
	}
	return order
}

func pickingTestMeta(order OrderFacts, occurredAt time.Time) FactMetadata {
	return FactMetadata{
		FactID:               "picking-fact-1",
		Producer:             "v2-016",
		SourceAggregateID:    "picker-task-1",
		SourceVersion:        1,
		ExpectedOrderVersion: order.Version,
		OccurredAt:           occurredAt,
	}
}

func pickingTestTime() time.Time {
	return time.Date(2026, 7, 19, 13, 0, 0, 0, time.UTC)
}

func TestApplyPickingTestDecisionTimelineAndRevision(t *testing.T) {
	t.Parallel()
	at := pickingTestTime()
	order := pickingTestOrder(PaymentModeRazorpay)
	order.State = StateScheduled

	got := applyPickingTestDecision(order, Decision{
		Accepted:  true,
		NextState: StatePicking,
		Timeline: []StateTransition{{
			Previous: StateScheduled,
			Next:     StatePicking,
			Reason:   "picker.claimed",
		}},
		Effects: []Effect{{
			Kind:         EffectSetLineState,
			LineID:       "line-1",
			LineRevision: 1,
			LineState:    LineStatePicked,
		}},
	}, at)

	want := clonePickingTestOrder(order)
	want.State = StatePicking
	want.Lines[0].State = LineStatePicked
	want.Timeline = []StatusEventFacts{{
		OccurredAt: at,
		Previous:   StateScheduled,
		Next:       StatePicking,
		Reason:     "picker.claimed",
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("applied snapshot = %#v, want %#v", got, want)
	}
	if got.Lines[0].Revision != 1 {
		t.Fatalf("line revision = %d, want unchanged accepted revision 1", got.Lines[0].Revision)
	}
}

func clonePickingTestOrder(order OrderFacts) OrderFacts {
	order.Lines = append([]LineFacts(nil), order.Lines...)
	order.Timeline = append([]StatusEventFacts(nil), order.Timeline...)
	order.ExpiresAt = clonePickingTestTime(order.ExpiresAt)
	order.FirstPickedAt = clonePickingTestTime(order.FirstPickedAt)
	order.CODCollectedAt = clonePickingTestTime(order.CODCollectedAt)
	order.PickupPaymentReceivedAt = clonePickingTestTime(order.PickupPaymentReceivedAt)
	return order
}

func clonePickingTestTime(value *time.Time) *time.Time {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}

func applyPickingTestDecision(order OrderFacts, decision Decision, occurredAt time.Time) OrderFacts {
	order = clonePickingTestOrder(order)
	if decision.NextState != "" {
		order.State = decision.NextState
	}
	for _, transition := range decision.Timeline {
		order.Timeline = append(order.Timeline, StatusEventFacts{
			OccurredAt: occurredAt,
			Previous:   transition.Previous,
			Next:       transition.Next,
			Reason:     transition.Reason,
		})
	}
	for _, effect := range decision.Effects {
		switch effect.Kind {
		case EffectSetLineState:
			for i := range order.Lines {
				if order.Lines[i].LineID == effect.LineID {
					order.Lines[i].State = effect.LineState
				}
			}
		case EffectSetFirstPickedAt:
			at := effect.OccurredAt
			order.FirstPickedAt = &at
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
