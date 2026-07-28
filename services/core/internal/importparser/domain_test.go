package importparser

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDomainErrorBoundaryRejectsHostileMetadata(t *testing.T) {
	const rawMarker = "phone_919876543210_address_42_market_road"

	t.Run("arbitrary problem code", func(t *testing.T) {
		if got := ProblemCode(rawMarker).Error(); strings.Contains(got, rawMarker) {
			t.Fatalf("arbitrary problem code leaked caller data: %q", got)
		}
	})

	t.Run("constructor metadata", func(t *testing.T) {
		for _, err := range []FieldError{
			NewFieldError(ProblemCode(rawMarker), rawMarker, rawMarker),
			NewFieldError(ProblemDuplicateHeaders, rawMarker, "normalized_header_collision"),
			NewFieldError(ProblemDuplicateHeaders, "headers[1]", rawMarker),
		} {
			if got := err.Error(); strings.Contains(got, rawMarker) {
				t.Errorf("field error leaked caller data: %q", got)
			}
		}
	})

	t.Run("read-only metadata", func(t *testing.T) {
		err := hostileMetadataError(rawMarker)
		if code, ok := ProblemCodeOf(err); ok || code != "" {
			t.Errorf("ProblemCodeOf(hostile) = %q, %t", code, ok)
		}
		if path, ok := FieldPathOf(err); ok || path != "" {
			t.Errorf("FieldPathOf(hostile) = %q, %t", path, ok)
		}
		if reason, ok := ErrorReasonOf(err); ok || reason != "" {
			t.Errorf("ErrorReasonOf(hostile) = %q, %t", reason, ok)
		}
	})

	t.Run("concrete error state", func(t *testing.T) {
		_, normalizationErr := NormalizeMoneyPaise("raw_money_marker")
		for _, value := range []any{
			FieldError{},
			normalizationErr,
		} {
			typ := reflect.TypeOf(value)
			for index := 0; index < typ.NumField(); index++ {
				if typ.Field(index).IsExported() {
					t.Errorf("%s exposes writable field %s", typ, typ.Field(index).Name)
				}
			}
		}
	})
}

type hostileMetadataError string

func (err hostileMetadataError) Error() string { return string(err) }

func (err hostileMetadataError) ProblemCode() ProblemCode { return ProblemCode(err) }

func (err hostileMetadataError) SafeFieldPath() string { return string(err) }

func (err hostileMetadataError) SafeReason() ErrorReason { return ErrorReason(err) }

func TestDomainErrorBoundaryExposesSafeReadOnlyMetadata(t *testing.T) {
	err := NewFieldError(ProblemDuplicateHeaders, "headers[2]", "normalized_header_collision")
	if code, ok := ProblemCodeOf(err); !ok || code != ProblemDuplicateHeaders {
		t.Fatalf("ProblemCodeOf() = %q, %t", code, ok)
	}
	if path, ok := FieldPathOf(err); !ok || path != "headers[2]" {
		t.Fatalf("FieldPathOf() = %q, %t", path, ok)
	}
	if reason, ok := ErrorReasonOf(err); !ok || reason != "normalized_header_collision" {
		t.Fatalf("ErrorReasonOf() = %q, %t", reason, ok)
	}
	if !errors.Is(err, ProblemDuplicateHeaders) || !IsProblem(err, ProblemDuplicateHeaders) {
		t.Fatal("normal field error lost errors.Is problem inspection")
	}

	_, normalizationErr := NormalizeMoneyPaise("raw_money_marker")
	if reason, ok := ErrorReasonOf(normalizationErr); !ok || reason != "invalid_money" {
		t.Fatalf("normalization ErrorReasonOf() = %q, %t", reason, ok)
	}
	if _, ok := ProblemCodeOf(normalizationErr); ok {
		t.Fatal("normalization error unexpectedly claimed a public problem code")
	}
}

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
	if empty.AllowsParseStart() || empty.AllowsXLSX() || empty.AllowsSafeRawValues() {
		t.Fatal("empty guard snapshot allowed new protected parser behavior")
	}
	if !empty.AllowsWorkerCheckpoint() {
		t.Fatal("ordinary parser disablement interrupted an already leased worker")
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

	for _, priorState := range RunStates() {
		if priorState == RunStateStaged {
			continue
		}
		unstagedPrior := prior
		unstagedPrior.State = priorState
		if got := EvaluateSupersession(unstagedPrior, newer); got.Allowed {
			t.Errorf("EvaluateSupersession() allowed prior state %q", priorState)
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
	fieldPath, _ := FieldPathOf(fieldErr)
	reason, _ := ErrorReasonOf(fieldErr)
	if fieldPath != "headers[2]" || reason != ErrorReasonNormalizedHeaderCollision {
		t.Fatalf("NewFieldError() = %#v", fieldErr)
	}
	if strings.Contains(fieldErr.Error(), rawMarker) {
		t.Fatalf("safe error leaked raw marker: %q", fieldErr.Error())
	}
	unsafe := NewFieldError(ProblemDuplicateHeaders, "headers[contact@example.invalid]", rawMarker)
	unsafePath, _ := FieldPathOf(unsafe)
	unsafeReason, _ := ErrorReasonOf(unsafe)
	if unsafePath != "field" || unsafeReason != ErrorReasonInvalidFieldPath || strings.Contains(unsafe.Error(), rawMarker) {
		t.Fatalf("unsafe field error was not scrubbed: %#v / %q", unsafe, unsafe.Error())
	}
}

func TestImportKindRegistryAndCandidateDigest(t *testing.T) {
	want := []ImportKind{ImportKindStockSheet, ImportKindFreshProduceSheet}
	got := ImportKinds()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ImportKinds() = %#v, want %#v", got, want)
	}
	got[0] = "mutated"
	if !reflect.DeepEqual(ImportKinds(), want) {
		t.Fatal("ImportKinds() returned mutable registry storage")
	}
	for _, kind := range []ImportKind{"", "unknown", "product_image"} {
		if _, err := NewKindParserIdentity("v2-033-parser-v1", HeaderDictionaryVersionV1, kind); err == nil {
			t.Fatalf("NewKindParserIdentity accepted %q", kind)
		}
	}
	stock, err := NewKindParserIdentity("v2-033-parser-v1", HeaderDictionaryVersionV1, ImportKindStockSheet)
	if err != nil {
		t.Fatalf("stock identity: %v", err)
	}
	fresh, err := NewKindParserIdentity("v2-033-parser-v1", HeaderDictionaryVersionV1, ImportKindFreshProduceSheet)
	if err != nil {
		t.Fatalf("fresh identity: %v", err)
	}
	if stock.ImportKind != ImportKindStockSheet || stock.MRPRequirement != MRPRequirementConditional ||
		fresh.ImportKind != ImportKindFreshProduceSheet || fresh.MRPRequirement != MRPRequirementOptional {
		t.Fatalf("kind identity metadata stock=%#v fresh=%#v", stock, fresh)
	}
	candidates := []AdvisoryCandidate{{Candidate: CandidateDisplayName, SourceHeader: "ItemDesc", NormalizedValue: ptr("Tea"), ReasonCode: ReasonTextV1}}
	stockDigest, _ := CandidateDigest(stock, candidates)
	freshDigest, _ := CandidateDigest(fresh, candidates)
	if stockDigest == freshDigest {
		t.Fatal("candidate digest did not bind import kind")
	}
	forgedFresh := stock
	forgedFresh.ImportKind = ImportKindFreshProduceSheet
	forgedFresh.MRPRequirement = MRPRequirementOptional
	forgedFreshDigest, _ := CandidateDigest(forgedFresh, candidates)
	if stockDigest == forgedFreshDigest {
		t.Error("candidate digest trusted a forged kind identity fingerprint")
	}
	legacy, _ := NewParserIdentity("v2-033-parser-v1", HeaderDictionaryVersionV1)
	legacyDigest, _ := CandidateDigest(legacy, candidates)
	if want := CandidateEvidenceDigest("sha256:959f108397c5fc70bceaf184acd261965bb78bceaae411705202a03d6ea59661"); legacyDigest != want {
		t.Fatalf("legacy zero-kind candidate digest = %q, want %q", legacyDigest, want)
	}
	evidence := RowEvidence{SourceSheet: "csv", SourceRow: 2, OriginalHeaders: []string{"ItemDesc"}, RawValues: []string{"Tea"}}
	first, _ := RowHash(evidence)
	second, _ := RowHash(evidence)
	if first != second {
		t.Fatal("source row hash changed independently of source evidence")
	}
}

func stringsOf[T ~string](values []T) []string {
	result := make([]string, len(values))
	for index, value := range values {
		result[index] = string(value)
	}
	return result
}
