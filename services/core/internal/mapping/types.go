package mapping

import "github.com/zapna/core/internal/importparser"

type RunState string
type ReviewState string
type ProfileState string
type ProviderOutcome string
type ProviderKey string

const (
	RunStateCreated                RunState = "created"
	RunStateDeterministicSuggested RunState = "deterministic_suggested"
	RunStateProviderPending        RunState = "provider_pending"
	RunStateProviderSuggested      RunState = "provider_suggested"
	RunStateReviewReady            RunState = "review_ready"
	RunStateFailedSchema           RunState = "failed_schema"
	RunStateFailedProvider         RunState = "failed_provider"
	RunStateRejectedSuspicious     RunState = "rejected_suspicious"
	RunStateCancelled              RunState = "cancelled"
	RunStateExpired                RunState = "expired"
)

const (
	ReviewStateSuggested ReviewState = "suggested"
	ReviewStateAccepted  ReviewState = "accepted"
	ReviewStateEdited    ReviewState = "edited"
	ReviewStateRejected  ReviewState = "rejected"
	ReviewStateExpired   ReviewState = "expired"
)

const (
	ProfileStateCandidate  ProfileState = "candidate"
	ProfileStateApproved   ProfileState = "approved"
	ProfileStateActive     ProfileState = "active"
	ProfileStateSuperseded ProfileState = "superseded"
	ProfileStateRevoked    ProfileState = "revoked"
	ProfileStateExpired    ProfileState = "expired"
)

const (
	ProviderNone   ProviderKey = "none"
	ProviderFake   ProviderKey = "fake"
	ProviderGemini ProviderKey = "gemini"
)

const (
	ProviderOutcomeNotRequested ProviderOutcome = "not_requested"
	ProviderOutcomeSuggested    ProviderOutcome = "suggested"
	ProviderOutcomeUnavailable  ProviderOutcome = "unavailable"
	ProviderOutcomeRejected     ProviderOutcome = "rejected"
	ProviderOutcomeTimedOut     ProviderOutcome = "timed_out"
)

type SuggestionType string

const (
	SuggestionTypeColumnMapping SuggestionType = "column_mapping"
	SuggestionTypeRowWarning    SuggestionType = "row_warning"
	SuggestionTypeDisplayName   SuggestionType = "display_name"
	SuggestionTypeCategory      SuggestionType = "category"
	SuggestionTypePackUOM       SuggestionType = "pack_uom"
)

type Suggestion struct {
	Type           SuggestionType
	SourceRef      string
	Target         TargetField
	SuggestedValue string
	Confidence     int
	ReasonCode     ReasonCode
	ImportKind     importparser.ImportKind
}

type ColumnSample struct {
	SourceRef string
	Header    importparser.HeaderCandidate
}

type DeterministicInput struct {
	importKind        importparser.ImportKind
	parseRunID        string
	sampleHash        string
	inputSnapshotHash string
	columns           []ColumnSample
}

func newDeterministicInput(sample importparser.ParseRunSample, columns []ColumnSample) (DeterministicInput, error) {
	if sample.ParseRunID == "" || sample.SampleHash == "" || sample.InputSnapshotHash == "" {
		return DeterministicInput{}, ErrInvalidSuggestion
	}
	if _, err := RequirementsFor(sample.ImportKind); err != nil {
		return DeterministicInput{}, err
	}
	return DeterministicInput{
		importKind: sample.ImportKind, parseRunID: sample.ParseRunID,
		sampleHash: sample.SampleHash, inputSnapshotHash: sample.InputSnapshotHash,
		columns: append([]ColumnSample(nil), columns...),
	}, nil
}
