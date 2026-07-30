package mapping

import "slices"

func (state RunState) Valid() bool {
	return slices.Contains([]RunState{
		RunStateCreated, RunStateDeterministicSuggested, RunStateProviderPending,
		RunStateProviderSuggested, RunStateReviewReady, RunStateFailedSchema,
		RunStateFailedProvider, RunStateRejectedSuspicious, RunStateCancelled,
		RunStateExpired,
	}, state)
}

func (state ReviewState) Valid() bool {
	return slices.Contains([]ReviewState{
		ReviewStateSuggested, ReviewStateAccepted, ReviewStateEdited,
		ReviewStateRejected, ReviewStateExpired,
	}, state)
}

func (state ProfileState) Valid() bool {
	return slices.Contains([]ProfileState{
		ProfileStateCandidate, ProfileStateApproved, ProfileStateActive,
		ProfileStateSuperseded, ProfileStateRevoked, ProfileStateExpired,
	}, state)
}

func (key ProviderKey) Valid() bool {
	return key == ProviderNone || key == ProviderFake || key == ProviderGemini
}

func CanTransitionRun(from, to RunState) bool {
	if !from.Valid() || !to.Valid() || from == to {
		return false
	}
	allowed := map[RunState][]RunState{
		RunStateCreated: {
			RunStateDeterministicSuggested, RunStateRejectedSuspicious,
			RunStateCancelled, RunStateExpired,
		},
		RunStateDeterministicSuggested: {
			RunStateProviderPending, RunStateReviewReady, RunStateCancelled,
			RunStateExpired,
		},
		RunStateProviderPending: {
			RunStateProviderSuggested, RunStateFailedSchema,
			RunStateFailedProvider, RunStateRejectedSuspicious,
			RunStateReviewReady, RunStateCancelled, RunStateExpired,
		},
		RunStateProviderSuggested: {RunStateReviewReady, RunStateExpired},
	}
	return slices.Contains(allowed[from], to)
}

func CanTransitionProfile(from, to ProfileState) bool {
	if !from.Valid() || !to.Valid() || from == to {
		return false
	}
	allowed := map[ProfileState][]ProfileState{
		ProfileStateCandidate:  {ProfileStateApproved, ProfileStateRevoked, ProfileStateExpired},
		ProfileStateApproved:   {ProfileStateActive, ProfileStateRevoked, ProfileStateExpired},
		ProfileStateActive:     {ProfileStateSuperseded, ProfileStateRevoked},
		ProfileStateSuperseded: {ProfileStateRevoked, ProfileStateExpired},
	}
	return slices.Contains(allowed[from], to)
}
