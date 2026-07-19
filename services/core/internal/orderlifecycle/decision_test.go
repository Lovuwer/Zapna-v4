package orderlifecycle

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func validFactMetadata() FactMetadata {
	return FactMetadata{
		FactID:               "fact-1",
		Producer:             "v2-012",
		SourceAggregateID:    "payment-1",
		SourceVersion:        1,
		ExpectedOrderVersion: 2,
		OccurredAt:           time.Date(2026, 7, 19, 10, 0, 0, 0, time.UTC),
	}
}

func TestFactMetadataValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(*FactMetadata)
		want   string
	}{
		{"valid", func(*FactMetadata) {}, ""},
		{"missing fact ID", func(m *FactMetadata) { m.FactID = "" }, "fact ID"},
		{"missing producer", func(m *FactMetadata) { m.Producer = "" }, "producer"},
		{"missing source aggregate ID", func(m *FactMetadata) { m.SourceAggregateID = "" }, "source aggregate ID"},
		{"missing source version", func(m *FactMetadata) { m.SourceVersion = 0 }, "source version"},
		{"missing expected order version", func(m *FactMetadata) { m.ExpectedOrderVersion = 0 }, "expected order version"},
		{"missing occurrence time", func(m *FactMetadata) { m.OccurredAt = time.Time{} }, "occurrence time"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			meta := validFactMetadata()
			tt.mutate(&meta)
			err := meta.Validate()
			if tt.want == "" {
				if err != nil {
					t.Fatalf("Validate() error = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() error = %v, want error containing %q", err, tt.want)
			}
		})
	}
}

func TestDecideAdmission(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		mode PaymentMode
		want Decision
	}{
		{
			name: "Razorpay awaits payment",
			mode: PaymentModeRazorpay,
			want: accept(StateAwaitingPayment, []StateTransition{{
				Next:   StateAwaitingPayment,
				Reason: "admitted_awaiting_payment",
			}}),
		},
		{
			name: "COD schedules immediately",
			mode: PaymentModeCOD,
			want: accept(StateScheduled, []StateTransition{
				{Next: StateConfirmed, Reason: "admitted_confirmed"},
				{Previous: StateConfirmed, Next: StateScheduled, Reason: "admitted_scheduled"},
			}),
		},
		{
			name: "pay at pickup schedules immediately",
			mode: PaymentModePayAtPickup,
			want: accept(StateScheduled, []StateTransition{
				{Next: StateConfirmed, Reason: "admitted_confirmed"},
				{Previous: StateConfirmed, Next: StateScheduled, Reason: "admitted_scheduled"},
			}),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := DecideAdmission(AdmissionFacts{PaymentMode: tt.mode}); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("DecideAdmission() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestDecideAdmissionRejectsInvalidMode(t *testing.T) {
	t.Parallel()

	got := DecideAdmission(AdmissionFacts{PaymentMode: "bank_transfer"})
	want := reject(ProblemRequestValidationFailed)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("DecideAdmission() = %#v, want %#v", got, want)
	}
}

func TestDecisionValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		decision Decision
		want     string
	}{
		{"accepted", accept(StateScheduled, []StateTransition{{Next: StateScheduled, Reason: "scheduled"}}), ""},
		{"rejected", reject(ProblemStateInvalidTransition), ""},
		{"accepted with rejection", Decision{Accepted: true, RejectionCode: ProblemStateInvalidTransition}, "accepted decision"},
		{"rejected with effect", Decision{RejectionCode: ProblemStateInvalidTransition, Effects: []Effect{{Kind: EffectReleaseWindow}}}, "rejected decision"},
		{"rejected with timeline", Decision{RejectionCode: ProblemStateInvalidTransition, Timeline: []StateTransition{{Next: StateCancelled}}}, "rejected decision"},
		{"rejected with next state", Decision{RejectionCode: ProblemStateInvalidTransition, NextState: StateCancelled}, "rejected decision"},
		{"missing outcome", Decision{}, "rejection code"},
		{"accepted state without timeline", Decision{Accepted: true, NextState: StatePacked}, "without timeline"},
		{"accepted projection without state", Decision{Accepted: true, Effects: []Effect{{Kind: EffectSetRefundState}}}, ""},
		{"timeline final state mismatch", Decision{Accepted: true, NextState: StatePacked, Timeline: []StateTransition{{Next: StatePicking}}}, "final timeline state"},
		{"broken timeline chain", Decision{Accepted: true, NextState: StatePacked, Timeline: []StateTransition{
			{Previous: StateScheduled, Next: StatePicking},
			{Previous: StateConfirmed, Next: StatePacked},
		}}, "timeline chain"},
		{"negative effect paise", Decision{Accepted: true, Effects: []Effect{{Kind: EffectDecreaseAmountDue, AmountPaise: -1}}}, "negative paise"},
		{"zero due decrement", Decision{Accepted: true, Effects: []Effect{{Kind: EffectDecreaseAmountDue}}}, "positive decrement"},
		{"zero nonmoney effect", Decision{Accepted: true, Effects: []Effect{{Kind: EffectReleaseWindow}}}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.decision.Validate()
			if tt.want == "" {
				if err != nil {
					t.Fatalf("Validate() error = %v, want nil", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Validate() error = %v, want error containing %q", err, tt.want)
			}
		})
	}
}

func TestContractProblemCodesAndGuards(t *testing.T) {
	t.Parallel()

	if ProblemCancellationWindowClosed != "order.cancellation_window_closed" {
		t.Fatalf("ProblemCancellationWindowClosed = %q", ProblemCancellationWindowClosed)
	}
	if ProblemActionDisabled != "order.action_disabled" {
		t.Fatalf("ProblemActionDisabled = %q", ProblemActionDisabled)
	}
	guards := Guards{CustomerCancelEnabled: true, ReorderEnabled: true}
	if !guards.CustomerCancelEnabled || !guards.ReorderEnabled {
		t.Fatalf("guards = %#v, want both enabled", guards)
	}
}

func TestSharedContractExposesNoRawPIIOrRuntimeFields(t *testing.T) {
	t.Parallel()

	disallowed := []string{"phone", "address", "email", "otp", "token", "provider", "tenant", "repository", "transaction", "lock"}
	types := []reflect.Type{
		reflect.TypeOf(FactMetadata{}),
		reflect.TypeOf(AdmissionFacts{}),
		reflect.TypeOf(Decision{}),
		reflect.TypeOf(Effect{}),
	}
	for _, typ := range types {
		for i := 0; i < typ.NumField(); i++ {
			name := strings.ToLower(typ.Field(i).Name)
			for _, fragment := range disallowed {
				if strings.Contains(name, fragment) {
					t.Errorf("%s exposes disallowed field %s", typ.Name(), typ.Field(i).Name)
				}
			}
		}
	}
}
