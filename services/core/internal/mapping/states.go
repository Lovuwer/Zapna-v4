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
