package importparser

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDomainContractUsesExactPublicProblemsGuardsAndLimits(t *testing.T) {
	wantProblems := []ProblemCode{
		ProblemUploadNotReady,
		ProblemUnsupportedFileType,
		ProblemFileTooLarge,
		ProblemTooManyRows,
		ProblemUnsafeXLSXFeatures,
		ProblemDuplicateHeaders,
		ProblemNoDataRows,
		ProblemWrongStoreOrOutlet,
		ProblemFeatureDisabled,
	}
	wantProblemStrings := []string{
		"import_parser.upload_not_ready",
		"import_parser.unsupported_file_type",
		"import_parser.file_too_large",
		"import_parser.too_many_rows",
		"import_parser.unsafe_xlsx_features",
		"import_parser.duplicate_headers",
		"import_parser.no_data_rows",
		"import_parser.wrong_store_or_outlet",
		"import_parser.feature_disabled",
	}
	if got := stringsOf(wantProblems); !reflect.DeepEqual(got, wantProblemStrings) {
		t.Fatalf("problem codes = %#v, want %#v", got, wantProblemStrings)
	}
	if got := PublicProblemCodes(); !reflect.DeepEqual(got, wantProblems) {
		t.Fatalf("PublicProblemCodes() = %#v, want %#v", got, wantProblems)
	}

	wantGuards := []GuardDefinition{
		{Key: GuardParserEnabled, Default: false},
		{Key: GuardXLSXEnabled, Default: false},
		{Key: GuardSafeRawValuesEnabled, Default: false},
		{Key: GuardEmergencyStop, Default: false},
	}
	if got := GuardDefinitions(); !reflect.DeepEqual(got, wantGuards) {
		t.Fatalf("GuardDefinitions() = %#v, want %#v", got, wantGuards)
	}
	if got := stringsOf([]GuardKey{GuardParserEnabled, GuardXLSXEnabled, GuardSafeRawValuesEnabled, GuardEmergencyStop}); !reflect.DeepEqual(got, []string{
		"import.parser.enabled",
		"import.parser.xlsx.enabled",
		"import.parser.safe_raw_values.enabled",
		"import.parser.emergency_stop",
	}) {
		t.Fatalf("guard keys = %#v", got)
	}

	if got, want := DefaultParserLimits(), (ParserLimits{
		MaxFileBytes: 50 * 1024 * 1024,
		MaxRows:      50_000,
		MaxSheets:    10,
		MaxCells:     1_000_000,
		Timeout:      300 * time.Second,
	}); got != want {
		t.Fatalf("DefaultParserLimits() = %#v, want %#v", got, want)
	}
}

func TestDomainContractEnumeratesStatesFormatsRowsAndTransitions(t *testing.T) {
	if got := CandidateKeys(); !reflect.DeepEqual(got, []CandidateKey{
		CandidateItemCode,
		CandidateBarcode,
		CandidateDisplayName,
		CandidateBrand,
		CandidateCategory,
		CandidatePackSize,
		CandidateUnit,
		CandidateMRPPaise,
		CandidateSellingPricePaise,
		CandidateStockQuantity,
		CandidateTaxHints,
		CandidateActiveMarker,
		CandidateImageReference,
	}) {
		t.Fatalf("CandidateKeys() = %#v", got)
	}
	if got := RunStates(); !reflect.DeepEqual(got, []RunState{
		RunStateCreated,
		RunStateUploadVerified,
		RunStateParsing,
		RunStateStaged,
		RunStateFailedUploadNotReady,
		RunStateFailedUnsafeFile,
		RunStateFailedParserError,
		RunStateCancelled,
		RunStateSuperseded,
	}) {
		t.Fatalf("RunStates() = %#v", got)
	}
	if got := SourceFormats(); !reflect.DeepEqual(got, []SourceFormat{SourceFormatCSV, SourceFormatXLSX}) {
		t.Fatalf("SourceFormats() = %#v", got)
	}
	if got := RowStates(); !reflect.DeepEqual(got, []RowState{RowStateStaged, RowStateParserError, RowStateIgnoredBlank}) {
		t.Fatalf("RowStates() = %#v", got)
	}

	for _, edge := range [][2]RunState{
		{RunStateCreated, RunStateUploadVerified},
		{RunStateUploadVerified, RunStateParsing},
		{RunStateParsing, RunStateStaged},
		{RunStateCreated, RunStateFailedUploadNotReady},
		{RunStateUploadVerified, RunStateFailedUnsafeFile},
		{RunStateParsing, RunStateFailedParserError},
		{RunStateCreated, RunStateCancelled},
		{RunStateUploadVerified, RunStateCancelled},
		{RunStateParsing, RunStateCancelled},
	} {
		if !CanTransition(edge[0], edge[1]) {
			t.Errorf("CanTransition(%q, %q) = false, want true", edge[0], edge[1])
		}
	}
	for _, edge := range [][2]RunState{
		{RunStateCreated, RunStateParsing},
		{RunStateUploadVerified, RunStateStaged},
		{RunStateStaged, RunStateParsing},
		{RunStateParsing, RunStateSuperseded},
		{RunStateFailedParserError, RunStateParsing},
	} {
		if CanTransition(edge[0], edge[1]) {
			t.Errorf("CanTransition(%q, %q) = true, want false", edge[0], edge[1])
		}
	}
}

func TestDomainGuardsFailClosed(t *testing.T) {
	empty := GuardSnapshot{}
	if empty.AllowsParseStart() || empty.AllowsWorkerCheckpoint() || empty.AllowsXLSX() || empty.AllowsSafeRawValues() {
		t.Fatal("empty guard snapshot allowed protected parser behavior")
	}

	enabled := GuardSnapshot{
		GuardParserEnabled:        true,
		GuardXLSXEnabled:          true,
		GuardSafeRawValuesEnabled: true,
	}
	if !enabled.AllowsParseStart() || !enabled.AllowsWorkerCheckpoint() || !enabled.AllowsXLSX() || !enabled.AllowsSafeRawValues() {
		t.Fatal("enabled guard snapshot denied expected parser behavior")
	}
	enabled[GuardEmergencyStop] = true
	if enabled.AllowsParseStart() || enabled.AllowsWorkerCheckpoint() || enabled.AllowsXLSX() || enabled.AllowsSafeRawValues() {
		t.Fatal("emergency stop did not fail closed")
	}
}

func TestDomainSupersededRequiresNewerStagedSameScopedUpload(t *testing.T) {
	scope := RunScope{TenantID: "tenant-1", StoreID: "store-1", OutletID: "outlet-1", UploadID: "upload-1"}
	prior := RunSnapshot{ParseRunID: "run-1", Scope: scope, State: RunStateStaged, Sequence: 1}
	newer := RunSnapshot{ParseRunID: "run-2", Scope: scope, State: RunStateStaged, Sequence: 2}

	decision := EvaluateSupersession(prior, newer)
	if !decision.Allowed || decision.NewState != RunStateSuperseded || !decision.PriorRowsRemainImmutable || decision.PriorHandoffEligible {
		t.Fatalf("EvaluateSupersession() = %#v, want immutable superseded decision", decision)
	}
	if HandoffEligible(RunStateSuperseded) || !HandoffEligible(RunStateStaged) {
		t.Fatal("handoff eligibility does not distinguish staged from superseded")
	}

	cases := []RunSnapshot{
		{ParseRunID: "run-2", Scope: scope, State: RunStateParsing, Sequence: 2},
		{ParseRunID: "run-2", Scope: RunScope{TenantID: "tenant-2", StoreID: "store-1", OutletID: "outlet-1", UploadID: "upload-1"}, State: RunStateStaged, Sequence: 2},
		{ParseRunID: "run-2", Scope: RunScope{TenantID: "tenant-1", StoreID: "store-1", OutletID: "outlet-1", UploadID: "upload-2"}, State: RunStateStaged, Sequence: 2},
		{ParseRunID: "run-2", Scope: scope, State: RunStateStaged, Sequence: 1},
	}
	for _, candidate := range cases {
		if got := EvaluateSupersession(prior, candidate); got.Allowed {
			t.Errorf("EvaluateSupersession(%#v) allowed invalid newer run", candidate)
		}
	}
}

func TestDomainParserIdentityAndSafeFieldErrors(t *testing.T) {
	identity, err := NewParserIdentity("v2-033-parser-v1", HeaderDictionaryVersionV1)
	if err != nil {
		t.Fatalf("NewParserIdentity() error = %v", err)
	}
	if identity.Version != ParserVersion("v2-033-parser-v1") || !strings.HasPrefix(string(identity.Fingerprint), "sha256:") || len(identity.Fingerprint) != len("sha256:")+64 {
		t.Fatalf("NewParserIdentity() = %#v", identity)
	}
	if _, err := NewParserIdentity("", HeaderDictionaryVersionV1); err == nil {
		t.Fatal("NewParserIdentity() accepted blank version")
	}

	rawMarker := "contact@example.invalid"
	fieldErr := NewFieldError(ProblemDuplicateHeaders, "headers[2]", "normalized_header_collision")
	if fieldErr.FieldPath != "headers[2]" || fieldErr.ReasonCode != "normalized_header_collision" {
		t.Fatalf("NewFieldError() = %#v", fieldErr)
	}
	if strings.Contains(fieldErr.Error(), rawMarker) {
		t.Fatalf("safe error leaked raw marker: %q", fieldErr.Error())
	}
	unsafe := NewFieldError(ProblemDuplicateHeaders, "headers[contact@example.invalid]", rawMarker)
	if unsafe.FieldPath != "field" || unsafe.ReasonCode != "invalid_field_path" || strings.Contains(unsafe.Error(), rawMarker) {
		t.Fatalf("unsafe field error was not scrubbed: %#v / %q", unsafe, unsafe.Error())
	}
}

func stringsOf[T ~string](values []T) []string {
	result := make([]string, len(values))
	for index, value := range values {
		result[index] = string(value)
	}
	return result
}
