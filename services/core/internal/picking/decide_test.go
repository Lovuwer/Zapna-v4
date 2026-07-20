package picking

import (
	"errors"
	"testing"
	"time"
)

func TestClaim(t *testing.T) {
	t.Parallel()

	releaseAt := time.Date(2026, 7, 20, 9, 0, 0, 0, time.UTC)
	state := TaskState{
		TenantID:         "tenant-a",
		OutletID:         "outlet-a",
		OrderID:          "order-a",
		TaskID:           "task-a",
		Status:           TaskStatusAvailable,
		FulfilmentMode:   FulfilmentDelivery,
		PickingReleaseAt: releaseAt,
		Version:          4,
	}
	command := TaskCommand{
		Kind:            TaskCommandClaim,
		PickerID:        "picker-a",
		ExpectedVersion: 4,
		OccurredAt:      releaseAt,
	}

	t.Run("exact release instant is eligible", func(t *testing.T) {
		t.Parallel()
		decision, err := DecideTask(releaseAt, state, command)
		if err != nil {
			t.Fatal(err)
		}
		if decision.NextState.Status != TaskStatusPicking || decision.NextState.Version != 5 {
			t.Fatalf("next state = %#v", decision.NextState)
		}
		if len(decision.Events) != 2 ||
			decision.Events[0].Type != TaskEventClaimed ||
			decision.Events[0].Sequence != 1 ||
			decision.Events[1].Type != TaskEventStarted ||
			decision.Events[1].Sequence != 2 {
			t.Fatalf("ordered events = %#v", decision.Events)
		}
		for _, event := range decision.Events {
			if event.ExpectedVersion != 4 || event.ResultVersion != 5 {
				t.Fatalf("event versions = %#v", event)
			}
		}
	})

	t.Run("release has not arrived", func(t *testing.T) {
		t.Parallel()
		_, err := DecideTask(releaseAt.Add(-time.Nanosecond), state, command)
		assertProblem(t, err, ProblemReleaseNotReached)
	})

	t.Run("stale available task version", func(t *testing.T) {
		t.Parallel()
		stale := command
		stale.ExpectedVersion--
		_, err := DecideTask(releaseAt, state, stale)
		assertProblem(t, err, ProblemObjectVersionConflict)
	})

	t.Run("claim requires picker", func(t *testing.T) {
		t.Parallel()
		withoutPicker := command
		withoutPicker.PickerID = ""
		_, err := DecideTask(releaseAt, state, withoutPicker)
		assertProblem(t, err, ProblemPermissionDenied)
	})

	t.Run("transaction clock supplies missing occurrence time", func(t *testing.T) {
		t.Parallel()
		withoutTime := command
		withoutTime.OccurredAt = time.Time{}
		decision, err := DecideTask(releaseAt, state, withoutTime)
		if err != nil {
			t.Fatal(err)
		}
		if got := decision.Events[0].OccurredAt; !got.Equal(releaseAt) {
			t.Fatalf("occurred_at = %v, want %v", got, releaseAt)
		}
	})
}

func TestClaimContendersAndRetry(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 7, 20, 9, 0, 0, 0, time.UTC)
	state := fixturePickingState()
	state.Status = TaskStatusAvailable
	state.AssignedPickerID = ""
	state.Version = 1
	first := TaskCommand{
		Kind:            TaskCommandClaim,
		PickerID:        "picker-a",
		ExpectedVersion: 1,
		OccurredAt:      now,
	}
	winner, err := DecideTask(now, state, first)
	if err != nil {
		t.Fatal(err)
	}

	loser := first
	loser.PickerID = "picker-b"
	_, err = DecideTask(now, winner.NextState, loser)
	assertProblem(t, err, ProblemClaimConflict)

	laterRetry := first
	laterRetry.OccurredAt = now.Add(time.Minute)
	got, err := DecideTask(laterRetry.OccurredAt, winner.NextState, laterRetry)
	assertProblem(t, err, ProblemClaimConflict)
	if got.NextState != (TaskState{}) || len(got.Events) != 0 || len(got.Facts) != 0 {
		t.Fatalf("same-picker retry reconstructed policy output: %#v", got)
	}
}

func TestAssignment(t *testing.T) {
	t.Parallel()

	state := fixturePickingState()
	action := fixtureAction(ActionPicked)
	tests := []struct {
		name    string
		state   TaskState
		action  Action
		problem ProblemCode
	}{
		{name: "assigned picker", state: state, action: action},
		{name: "wrong picker", state: state, action: withPicker(action, "picker-b"), problem: ProblemObjectNotFound},
		{name: "assignment absent", state: withoutAssignment(state), action: action, problem: ProblemObjectNotFound},
		{name: "stale version", state: state, action: withVersion(action, 1), problem: ProblemObjectVersionConflict},
		{name: "available task", state: withStatus(state, TaskStatusAvailable), action: action, problem: ProblemStateInvalidTransition},
		{name: "cancelled", state: withStatus(state, TaskStatusCancelled), action: action, problem: ProblemStateInvalidTransition},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			_, err := PickerInput(test.state, test.action)
			assertProblem(t, err, test.problem)
		})
	}
}

func TestCancellation(t *testing.T) {
	t.Parallel()

	state := fixturePickingState()
	command := TaskCommand{
		Kind:            TaskCommandCancel,
		ExpectedVersion: state.Version,
		OccurredAt:      time.Date(2026, 7, 20, 9, 3, 0, 0, time.UTC),
	}
	decision, err := DecideTask(command.OccurredAt, state, command)
	if err != nil {
		t.Fatal(err)
	}
	if decision.NextState.Status != TaskStatusCancelled || len(decision.Facts) != 1 ||
		decision.Facts[0].Type != FactTaskCancelled {
		t.Fatalf("cancellation decision = %#v", decision)
	}
	if _, err := PickerInput(decision.NextState, withVersion(fixtureAction(ActionPicked), decision.NextState.Version)); err == nil {
		t.Fatal("cancelled task accepted picker input")
	}

	duplicate, err := DecideTask(command.OccurredAt, decision.NextState, command)
	if err != nil {
		t.Fatal(err)
	}
	if len(duplicate.Events) != 0 || len(duplicate.Facts) != 0 || duplicate.NextState != decision.NextState {
		t.Fatalf("duplicate cancellation = %#v", duplicate)
	}

	collected := withStatus(state, TaskStatusCollected)
	_, err = DecideTask(command.OccurredAt, collected, command)
	var problem Problem
	if !errors.As(err, &problem) || problem.Code != ProblemStateInvalidTransition {
		t.Fatalf("collected cancellation problem = %v", err)
	}
}

func withPicker(action Action, pickerID string) Action {
	action.PickerID = pickerID
	return action
}

func withVersion(action Action, version int64) Action {
	action.ExpectedVersion = version
	return action
}

func withStatus(state TaskState, status TaskStatus) TaskState {
	state.Status = status
	return state
}

func withoutAssignment(state TaskState) TaskState {
	state.AssignedPickerID = ""
	return state
}
