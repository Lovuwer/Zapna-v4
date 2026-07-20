package picking

import "time"

func DecideTask(now time.Time, state TaskState, command TaskCommand) (TaskDecision, error) {
	if !state.Status.Valid() || !state.FulfilmentMode.Valid() || !command.Kind.Valid() {
		return TaskDecision{}, newProblem(ProblemStateInvalidTransition)
	}
	switch command.Kind {
	case TaskCommandClaim:
		return decideClaim(now, state, command)
	case TaskCommandCancel:
		return decideCancellation(now, state, command)
	default:
		return TaskDecision{}, newProblem(ProblemStateInvalidTransition)
	}
}

func PickerInput(state TaskState, action Action) (PickingInput, error) {
	if !state.Status.Valid() || !state.FulfilmentMode.Valid() || !action.Kind.Valid() {
		return PickingInput{}, newProblem(ProblemStateInvalidTransition)
	}
	if state.AssignedPickerID == "" || action.PickerID != state.AssignedPickerID {
		return PickingInput{}, newProblem(ProblemPermissionDenied)
	}
	if state.Status == TaskStatusAvailable ||
		state.Status == TaskStatusCancelled ||
		state.Status == TaskStatusCollected {
		return PickingInput{}, newProblem(ProblemStateInvalidTransition)
	}
	if state.Version != action.ExpectedVersion {
		return PickingInput{}, newProblem(ProblemObjectVersionConflict)
	}
	if (action.Kind == ActionPicked || action.Kind == ActionUnavailable) && action.LineID == "" {
		return PickingInput{}, newProblem(ProblemStateInvalidTransition)
	}
	return PickingInput{
		Kind:            action.Kind,
		TenantID:        state.TenantID,
		OutletID:        state.OutletID,
		OrderID:         state.OrderID,
		TaskID:          state.TaskID,
		LineID:          action.LineID,
		PickerID:        action.PickerID,
		ExpectedVersion: action.ExpectedVersion,
		OccurredAt:      action.OccurredAt.UTC(),
		FulfilmentMode:  state.FulfilmentMode,
	}, nil
}

func decideClaim(now time.Time, state TaskState, command TaskCommand) (TaskDecision, error) {
	if command.PickerID == "" {
		return TaskDecision{}, newProblem(ProblemPermissionDenied)
	}
	if state.Status != TaskStatusAvailable {
		if command.IsReplay && state.Status == TaskStatusPicking &&
			command.PickerID == state.AssignedPickerID &&
			command.ExpectedVersion+1 == state.Version {
			decision := claimDecision(now, state, command)
			decision.NextState = state
			decision.Replay = true
			return decision, nil
		}
		if state.Status == TaskStatusClaimed || state.Status == TaskStatusPicking {
			return TaskDecision{}, newProblem(ProblemClaimConflict)
		}
		return TaskDecision{}, newProblem(ProblemStateInvalidTransition)
	}
	if state.Version != command.ExpectedVersion {
		return TaskDecision{}, newProblem(ProblemObjectVersionConflict)
	}
	if now.Before(state.PickingReleaseAt) {
		return TaskDecision{}, newProblem(ProblemReleaseNotReached)
	}
	return claimDecision(now, state, command), nil
}

func claimDecision(now time.Time, state TaskState, command TaskCommand) TaskDecision {
	next := state
	next.AssignedPickerID = command.PickerID
	next.Status = TaskStatusPicking
	next.Version = command.ExpectedVersion + 1

	occurredAt := commandOccurredAt(now, command)
	common := TaskEvent{
		TenantID:        state.TenantID,
		OutletID:        state.OutletID,
		OrderID:         state.OrderID,
		TaskID:          state.TaskID,
		PickerID:        command.PickerID,
		ExpectedVersion: command.ExpectedVersion,
		ResultVersion:   next.Version,
		OccurredAt:      occurredAt,
		FulfilmentMode:  state.FulfilmentMode,
	}
	claimed := common
	claimed.Type = TaskEventClaimed
	claimed.Sequence = 1
	started := common
	started.Type = TaskEventStarted
	started.Sequence = 2

	return TaskDecision{
		NextState: next,
		Events:    []TaskEvent{claimed, started},
		Facts: []Fact{{
			Type:            FactTaskClaimed,
			TenantID:        state.TenantID,
			OutletID:        state.OutletID,
			OrderID:         state.OrderID,
			TaskID:          state.TaskID,
			PickerID:        command.PickerID,
			ExpectedVersion: command.ExpectedVersion,
			ResultVersion:   next.Version,
			OccurredAt:      occurredAt,
			FulfilmentMode:  state.FulfilmentMode,
		}},
	}
}

func decideCancellation(now time.Time, state TaskState, command TaskCommand) (TaskDecision, error) {
	if state.Status == TaskStatusCancelled {
		return TaskDecision{NextState: state, Replay: true}, nil
	}
	if state.Version != command.ExpectedVersion {
		return TaskDecision{}, newProblem(ProblemObjectVersionConflict)
	}
	switch state.Status {
	case TaskStatusAvailable, TaskStatusClaimed, TaskStatusPicking:
	default:
		return TaskDecision{}, newProblem(ProblemStateInvalidTransition)
	}

	next := state
	next.Status = TaskStatusCancelled
	next.Version++
	occurredAt := commandOccurredAt(now, command)
	return TaskDecision{
		NextState: next,
		Events: []TaskEvent{{
			Type:            TaskEventCancelled,
			Sequence:        1,
			TenantID:        state.TenantID,
			OutletID:        state.OutletID,
			OrderID:         state.OrderID,
			TaskID:          state.TaskID,
			PickerID:        state.AssignedPickerID,
			ExpectedVersion: command.ExpectedVersion,
			ResultVersion:   next.Version,
			OccurredAt:      occurredAt,
			FulfilmentMode:  state.FulfilmentMode,
		}},
		Facts: []Fact{{
			Type:            FactTaskCancelled,
			TenantID:        state.TenantID,
			OutletID:        state.OutletID,
			OrderID:         state.OrderID,
			TaskID:          state.TaskID,
			PickerID:        state.AssignedPickerID,
			ExpectedVersion: command.ExpectedVersion,
			ResultVersion:   next.Version,
			OccurredAt:      occurredAt,
			FulfilmentMode:  state.FulfilmentMode,
		}},
	}, nil
}

func commandOccurredAt(now time.Time, command TaskCommand) time.Time {
	if !command.OccurredAt.IsZero() {
		return command.OccurredAt.UTC()
	}
	return now.UTC()
}
