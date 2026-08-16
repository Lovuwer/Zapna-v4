package orderroot

import (
	"errors"
	"testing"
)

func TestLifecycleModelRunsPartialUnavailableCODOrderToDelivery(t *testing.T) {
	t.Parallel()
	state := LifecycleSnapshot{
		Status: OrderStatusConfirmed,
		CODDue: 7500,
		Total:  7500,
		Lines: map[string]LifecycleLine{
			"line-a": {State: LineStateReserved, TotalPaise: 5000},
			"line-b": {State: LineStateReserved, TotalPaise: 2500},
		},
		PickerState: PickerTaskAvailable,
	}
	steps := []LifecycleAction{
		{Kind: ActionPickerClaim, ActorID: "picker-a"},
		{Kind: ActionLinePicked, ActorID: "picker-a", LineID: "line-a"},
		{Kind: ActionLineUnavailable, ActorID: "picker-a", LineID: "line-b"},
		{Kind: ActionPack, ActorID: "picker-a"},
		{Kind: ActionRiderClaim, ActorID: "rider-a"},
		{Kind: ActionRiderPickup, ActorID: "rider-a"},
		{Kind: ActionOutForDelivery, ActorID: "rider-a"},
		{Kind: ActionCODCollected, ActorID: "rider-a", CODPaise: 5000},
		{Kind: ActionDelivered, ActorID: "rider-a"},
	}

	var err error
	for _, action := range steps {
		state, err = ApplyLifecycleAction(state, action)
		if err != nil {
			t.Fatalf("apply %s: %v", action.Kind, err)
		}
	}

	if state.Status != OrderStatusDelivered {
		t.Fatalf("status = %q, want delivered", state.Status)
	}
	if state.CODDue != 5000 || state.CODCollected != 5000 {
		t.Fatalf("COD due/collected = %d/%d, want 5000/5000", state.CODDue, state.CODCollected)
	}
	if state.Lines["line-a"].State != LineStateFulfilled {
		t.Fatalf("picked line state = %q, want fulfilled", state.Lines["line-a"].State)
	}
	if state.Lines["line-b"].State != LineStateUnavailable {
		t.Fatalf("unavailable line state = %q", state.Lines["line-b"].State)
	}
}

func TestLifecycleModelAllUnavailableCancelsWithoutDeliveryTask(t *testing.T) {
	t.Parallel()
	state := LifecycleSnapshot{
		Status:      OrderStatusConfirmed,
		CODDue:      2500,
		Total:       2500,
		Lines:       map[string]LifecycleLine{"line-a": {State: LineStateReserved, TotalPaise: 2500}},
		PickerState: PickerTaskAvailable,
	}
	var err error
	state, err = ApplyLifecycleAction(state, LifecycleAction{Kind: ActionPickerClaim, ActorID: "picker-a"})
	if err != nil {
		t.Fatal(err)
	}
	state, err = ApplyLifecycleAction(state, LifecycleAction{
		Kind: ActionLineUnavailable, ActorID: "picker-a", LineID: "line-a",
	})
	if err != nil {
		t.Fatal(err)
	}

	if state.Status != OrderStatusCancelled || state.CODDue != 0 {
		t.Fatalf("status/COD = %q/%d, want cancelled/0", state.Status, state.CODDue)
	}
	if state.DeliveryState != "" {
		t.Fatalf("delivery state = %q, want absent", state.DeliveryState)
	}
	if _, err := ApplyLifecycleAction(state, LifecycleAction{Kind: ActionPack, ActorID: "picker-a"}); !errors.Is(err, ErrLifecycleTransition) {
		t.Fatalf("pack after all-unavailable error = %v", err)
	}
}

func TestLifecycleModelEnforcesClaimOwnershipAndExactCOD(t *testing.T) {
	t.Parallel()
	state := LifecycleSnapshot{
		Status:      OrderStatusConfirmed,
		CODDue:      5000,
		Total:       5000,
		Lines:       map[string]LifecycleLine{"line-a": {State: LineStateReserved, TotalPaise: 5000}},
		PickerState: PickerTaskAvailable,
	}
	state, _ = ApplyLifecycleAction(state, LifecycleAction{Kind: ActionPickerClaim, ActorID: "picker-a"})
	if _, err := ApplyLifecycleAction(state, LifecycleAction{
		Kind: ActionLinePicked, ActorID: "picker-b", LineID: "line-a",
	}); !errors.Is(err, ErrLifecycleActorMismatch) {
		t.Fatalf("other picker error = %v", err)
	}
	state, _ = ApplyLifecycleAction(state, LifecycleAction{Kind: ActionLinePicked, ActorID: "picker-a", LineID: "line-a"})
	state, _ = ApplyLifecycleAction(state, LifecycleAction{Kind: ActionPack, ActorID: "picker-a"})
	state, _ = ApplyLifecycleAction(state, LifecycleAction{Kind: ActionRiderClaim, ActorID: "rider-a"})
	state, _ = ApplyLifecycleAction(state, LifecycleAction{Kind: ActionRiderPickup, ActorID: "rider-a"})
	state, _ = ApplyLifecycleAction(state, LifecycleAction{Kind: ActionOutForDelivery, ActorID: "rider-a"})

	if _, err := ApplyLifecycleAction(state, LifecycleAction{
		Kind: ActionCODCollected, ActorID: "rider-a", CODPaise: 4999,
	}); !errors.Is(err, ErrLifecycleCODMismatch) {
		t.Fatalf("wrong COD error = %v", err)
	}
	if _, err := ApplyLifecycleAction(state, LifecycleAction{
		Kind: ActionDelivered, ActorID: "rider-a",
	}); !errors.Is(err, ErrLifecycleCODRequired) {
		t.Fatalf("delivery before COD error = %v", err)
	}
}
