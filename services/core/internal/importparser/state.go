package importparser

const (
	RunStateCreated              RunState = "created"
	RunStateUploadVerified       RunState = "upload_verified"
	RunStateParsing              RunState = "parsing"
	RunStateStaged               RunState = "staged"
	RunStateFailedUploadNotReady RunState = "failed_upload_not_ready"
	RunStateFailedUnsafeFile     RunState = "failed_unsafe_file"
	RunStateFailedParserError    RunState = "failed_parser_error"
	RunStateCancelled            RunState = "cancelled"
	RunStateSuperseded           RunState = "superseded"
)

const (
	SourceFormatCSV  SourceFormat = "csv"
	SourceFormatXLSX SourceFormat = "xlsx"
)

const (
	RowStateStaged       RowState = "staged"
	RowStateParserError  RowState = "parser_error"
	RowStateIgnoredBlank RowState = "ignored_blank"
)

func RunStates() []RunState {
	return []RunState{
		RunStateCreated,
		RunStateUploadVerified,
		RunStateParsing,
		RunStateStaged,
		RunStateFailedUploadNotReady,
		RunStateFailedUnsafeFile,
		RunStateFailedParserError,
		RunStateCancelled,
		RunStateSuperseded,
	}
}

func SourceFormats() []SourceFormat {
	return []SourceFormat{SourceFormatCSV, SourceFormatXLSX}
}

func RowStates() []RowState {
	return []RowState{RowStateStaged, RowStateParserError, RowStateIgnoredBlank}
}

func CanTransition(from, to RunState) bool {
	switch from {
	case RunStateCreated:
		return to == RunStateUploadVerified || to == RunStateFailedUploadNotReady || to == RunStateCancelled
	case RunStateUploadVerified:
		return to == RunStateParsing || to == RunStateFailedUnsafeFile || to == RunStateFailedParserError || to == RunStateCancelled
	case RunStateParsing:
		return to == RunStateStaged || to == RunStateFailedUnsafeFile || to == RunStateFailedParserError || to == RunStateCancelled
	default:
		return false
	}
}

type RunScope struct {
	TenantID string
	StoreID  string
	OutletID string
	UploadID string
}

func (scope RunScope) valid() bool {
	return scope.TenantID != "" && scope.StoreID != "" && scope.OutletID != "" && scope.UploadID != ""
}

type RunSnapshot struct {
	ParseRunID string
	Scope      RunScope
	State      RunState
	Sequence   uint64
}

type SupersessionDecision struct {
	Allowed                  bool
	NewState                 RunState
	PriorRowsRemainImmutable bool
	PriorHandoffEligible     bool
}

func EvaluateSupersession(prior, newer RunSnapshot) SupersessionDecision {
	allowed := prior.State == RunStateStaged && prior.ParseRunID != "" && newer.ParseRunID != "" && prior.ParseRunID != newer.ParseRunID &&
		prior.Scope.valid() && prior.Scope == newer.Scope && newer.Sequence > prior.Sequence && newer.State == RunStateStaged
	if !allowed {
		return SupersessionDecision{NewState: prior.State, PriorRowsRemainImmutable: true, PriorHandoffEligible: HandoffEligible(prior.State)}
	}
	return SupersessionDecision{
		Allowed:                  true,
		NewState:                 RunStateSuperseded,
		PriorRowsRemainImmutable: true,
		PriorHandoffEligible:     false,
	}
}

func HandoffEligible(state RunState) bool { return state == RunStateStaged }
