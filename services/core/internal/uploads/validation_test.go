package uploads

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/uploadcontract"
)

func TestValidationContractConstantsAreExactAndImmutable(t *testing.T) {
	assertExactValues(t, "upload kinds", UploadKinds(), []UploadKind{KindStockSheet, KindFreshProduceSheet, KindProductImage})
	assertExactValues(t, "lifecycle states", LifecycleStates(), []LifecycleState{
		StateRequested, StateUploaded, StateFinalizePending, StateScanQueued, StateScanning, StateProcessing,
		StateReady, StateCancelled, StateFailedValidation, StateFailedProcessing, StateQuarantined, StateDeleted,
	})
	assertExactValues(t, "scan states", ScanStates(), []ScanState{ScanNotRequired, ScanQueued, ScanClean, ScanInfected, ScanFailed})
	assertExactValues(t, "processing states", ProcessingStates(), []ProcessingState{
		ProcessingNotStarted, ProcessingQueued, ProcessingInProgress, ProcessingBlockedByPolicy, ProcessingComplete, ProcessingFailed,
	})

	if MaxStockSheetBytes != 15_728_640 || MaxProductImageBytes != 10_485_760 {
		t.Fatalf("size limits = %d/%d", MaxStockSheetBytes, MaxProductImageBytes)
	}
	assertExactValues(t, "stock sheet MIME", AllowedContentTypes(KindStockSheet), []string{MIMETextCSV, MIMEXLSX})
	assertExactValues(t, "product image MIME", AllowedContentTypes(KindProductImage), []string{MIMEImageJPEG, MIMEImagePNG, MIMEImageWebP})

	mutable := UploadKinds()
	mutable[0] = "tampered"
	if UploadKinds()[0] != KindStockSheet {
		t.Fatal("UploadKinds exposed mutable registry state")
	}
	mutableStates := LifecycleStates()
	mutableStates[0] = "tampered"
	if LifecycleStates()[0] != StateRequested {
		t.Fatal("LifecycleStates exposed mutable registry state")
	}
	mutableMIME := AllowedContentTypes(KindStockSheet)
	mutableMIME[0] = "tampered"
	if AllowedContentTypes(KindStockSheet)[0] != MIMETextCSV {
		t.Fatal("AllowedContentTypes exposed mutable registry state")
	}
	mutableVariants := ImageVariantSpecs()
	mutableVariants[0].MaxLongEdge = 1
	if ImageVariantSpecs()[0].MaxLongEdge != 256 {
		t.Fatal("ImageVariantSpecs exposed mutable registry state")
	}
}

func TestValidationCreationInputEnforcesKindTypeSizeChecksumFilenameAndScope(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*CreationInput)
		code   ProblemCode
		reason string
	}{
		{name: "unknown kind", mutate: func(v *CreationInput) { v.Kind = "document" }, code: ProblemKindNotAllowed, reason: "unsupported_kind"},
		{name: "wrong MIME", mutate: func(v *CreationInput) { v.ContentType = "application/pdf" }, code: ProblemContentTypeNotAllowed, reason: "unsupported_content_type"},
		{name: "zero size", mutate: func(v *CreationInput) { v.SizeBytes = 0 }, code: ProblemSizeLimitExceeded, reason: "invalid_size"},
		{name: "over limit", mutate: func(v *CreationInput) { v.SizeBytes = MaxStockSheetBytes + 1 }, code: ProblemSizeLimitExceeded, reason: "size_limit_exceeded"},
		{name: "uppercase checksum", mutate: func(v *CreationInput) { v.SHA256 = strings.ToUpper(v.SHA256) }, code: ProblemChecksumMismatch, reason: "invalid_sha256"},
		{name: "short checksum", mutate: func(v *CreationInput) { v.SHA256 = strings.Repeat("a", 63) }, code: ProblemChecksumMismatch, reason: "invalid_sha256"},
		{name: "incomplete scope", mutate: func(v *CreationInput) { v.Scope.OutletID = "" }, code: ProblemWrongStoreOrOutlet, reason: "incomplete_scope"},
		{name: "invalid UTF-8", mutate: func(v *CreationInput) { v.OriginalFilename = string([]byte{0xff}) }, code: ProblemRequestValidationFailed, reason: "invalid_utf8"},
		{name: "oversized filename", mutate: func(v *CreationInput) { v.OriginalFilename = strings.Repeat("a", MaxDisplayFilenameBytes+1) }, code: ProblemRequestValidationFailed, reason: "filename_too_long"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := validCreationInput(KindStockSheet)
			test.mutate(&input)
			assertIssue(t, ValidateCreationInput(input), test.code, test.reason)
		})
	}

	for _, kind := range UploadKinds() {
		input := validCreationInput(kind)
		input.SizeBytes = MaxBytesForKind(kind)
		if result := ValidateCreationInput(input); !result.OK() {
			t.Fatalf("exact %s limit rejected: %#v", kind, result.Issues)
		}
	}
}

func TestValidationScopeRequiresExactTenantStoreOutletEquality(t *testing.T) {
	expected := testScope()
	if result := ValidateScope(expected, expected); !result.OK() {
		t.Fatalf("exact scope rejected: %#v", result.Issues)
	}
	for _, actual := range []Scope{
		{TenantID: "other", StoreID: expected.StoreID, OutletID: expected.OutletID},
		{TenantID: expected.TenantID, StoreID: "other", OutletID: expected.OutletID},
		{TenantID: expected.TenantID, StoreID: expected.StoreID, OutletID: "other"},
		{TenantID: expected.TenantID, StoreID: expected.StoreID},
	} {
		assertIssue(t, ValidateScope(expected, actual), ProblemWrongStoreOrOutlet, "scope_mismatch")
	}
}

func TestValidationFinalizeInputUsesServerFactsAndRejectsDisagreement(t *testing.T) {
	valid := validFinalizeInput(KindStockSheet)
	if result := ValidateFinalizeInput(valid); !result.OK() {
		t.Fatalf("valid finalize input rejected: %#v", result.Issues)
	}

	tests := []struct {
		name   string
		mutate func(*FinalizeInput)
		code   ProblemCode
		reason string
	}{
		{name: "detected type mismatch", mutate: func(v *FinalizeInput) { v.DetectedContentType = MIMEXLSX }, code: ProblemContentTypeNotAllowed, reason: "declared_detected_mismatch"},
		{name: "unsupported detected type", mutate: func(v *FinalizeInput) { v.DetectedContentType = "application/zip" }, code: ProblemContentTypeNotAllowed, reason: "unsupported_detected_content_type"},
		{name: "size mismatch", mutate: func(v *FinalizeInput) { v.FinalSizeBytes++ }, code: ProblemSizeLimitExceeded, reason: "declared_size_mismatch"},
		{name: "actual over limit", mutate: func(v *FinalizeInput) {
			v.Creation.SizeBytes = MaxStockSheetBytes + 1
			v.FinalSizeBytes = MaxStockSheetBytes + 1
		}, code: ProblemSizeLimitExceeded, reason: "size_limit_exceeded"},
		{name: "checksum mismatch", mutate: func(v *FinalizeInput) { v.ContentSHA256 = strings.Repeat("f", 64) }, code: ProblemChecksumMismatch, reason: "checksum_mismatch"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := valid
			test.mutate(&input)
			assertIssue(t, ValidateFinalizeInput(input), test.code, test.reason)
		})
	}
}

func TestValidationDisplayFilenameIsSanitizedAndBoundedByUTF8Bytes(t *testing.T) {
	got, result := SanitizeDisplayFilename(" C:\\private\\catalog\\stock.csv ")
	if !result.OK() || got != "stock.csv" {
		t.Fatalf("SanitizeDisplayFilename = %q, %#v", got, result.Issues)
	}

	exact255 := strings.Repeat("é", 127) + "a"
	if len(exact255) != MaxDisplayFilenameBytes {
		t.Fatalf("test filename bytes = %d", len(exact255))
	}
	if _, result := SanitizeDisplayFilename(exact255); !result.OK() {
		t.Fatalf("255-byte UTF-8 filename rejected: %#v", result.Issues)
	}
	if _, result := SanitizeDisplayFilename(exact255 + "b"); result.OK() {
		t.Fatal("256-byte UTF-8 filename accepted")
	}
	if _, result := SanitizeDisplayFilename("bad\x00name.csv"); result.OK() {
		t.Fatal("control-bearing filename accepted")
	}
}

func TestValidationImageLimitsAndVariantPlansMatchContract(t *testing.T) {
	if MaxImagePixels != 40_000_000 || MaxImageDimension != 8192 || DefaultJPEGQuality != 85 {
		t.Fatalf("image limits = pixels:%d dimension:%d quality:%d", MaxImagePixels, MaxImageDimension, DefaultJPEGQuality)
	}
	assertExactValues(t, "variant specs", ImageVariantSpecs(), []ImageVariantSpec{
		{Name: VariantThumbnail, MaxLongEdge: 256},
		{Name: VariantListing, MaxLongEdge: 800},
		{Name: VariantDetail, MaxLongEdge: 1600},
	})

	for _, dimensions := range [][2]int{{8000, 5000}, {8192, 1}, {1, 8192}} {
		if result := ValidateImageDimensions(dimensions[0], dimensions[1]); !result.OK() {
			t.Fatalf("valid dimensions %v rejected: %#v", dimensions, result.Issues)
		}
	}
	for _, dimensions := range [][2]int{{0, 1}, {8193, 1}, {8001, 5000}, {int(^uint(0) >> 1), 2}} {
		if result := ValidateImageDimensions(dimensions[0], dimensions[1]); result.OK() {
			t.Fatalf("invalid dimensions %v accepted", dimensions)
		}
	}

	plan, result := PlanImageVariant(4000, 2000, VariantListing, false)
	if !result.OK() || plan.Width != 800 || plan.Height != 400 || plan.ContentType != MIMEImageJPEG || plan.JPEGQuality != 85 {
		t.Fatalf("JPEG variant plan = %#v, issues %#v", plan, result.Issues)
	}
	alphaPlan, result := PlanImageVariant(100, 50, VariantThumbnail, true)
	if !result.OK() || alphaPlan.Width != 100 || alphaPlan.Height != 50 || alphaPlan.ContentType != MIMEImagePNG || alphaPlan.JPEGQuality != 0 {
		t.Fatalf("alpha variant plan = %#v, issues %#v", alphaPlan, result.Issues)
	}
}

func TestValidationSafeMetadataShapingUsesAnAllowlistAndPrivacySafeErrors(t *testing.T) {
	source := MetadataSource{
		Scope:               testScope(),
		UploadID:            testUploadID,
		Kind:                KindStockSheet,
		State:               StateReady,
		OriginalFilename:    "stock.csv",
		DeclaredContentType: MIMETextCSV,
		DetectedContentType: MIMETextCSV,
		FinalSizeBytes:      1024,
		ContentSHA256:       strings.Repeat("a", 64),
		ScanState:           ScanClean,
		ProcessingState:     ProcessingComplete,
		UploadedByActorID:   testUploaderID,
		CreatedAt:           time.Unix(1, 0).UTC(),
		UpdatedAt:           time.Unix(2, 0).UTC(),
		ReadyAt:             time.Unix(2, 0).UTC(),
	}
	metadata, result := ShapeSafeMetadata(source)
	if !result.OK() {
		t.Fatalf("safe metadata source rejected: %#v", result.Issues)
	}
	encoded, err := json.Marshal(metadata)
	if err != nil {
		t.Fatal(err)
	}
	lower := strings.ToLower(string(encoded))
	for _, forbidden := range []string{"storage", "object_key", "signed", "url", "scanner", "raw", "contents", "secret", "token"} {
		if strings.Contains(lower, forbidden) {
			t.Fatalf("safe metadata JSON contains forbidden token %q: %s", forbidden, encoded)
		}
	}

	unsafe := validCreationInput(KindStockSheet)
	unsafe.OriginalFilename = "C:\\Users\\person@example.com\\secret.csv?X-Amz-Signature=private"
	unsafe.SHA256 = "INVALID"
	encodedIssue, err := json.Marshal(ValidateCreationInput(unsafe))
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"person@example.com", "X-Amz-Signature", "secret.csv", "INVALID"} {
		if strings.Contains(string(encodedIssue), secret) {
			t.Fatalf("validation output echoed rejected input %q: %s", secret, encodedIssue)
		}
	}
}

func TestValidationUploadProblemCodesAliasCanonicalWireContract(t *testing.T) {
	want := uploadcontract.ProblemSpecs()
	got := ProblemCodes()
	if len(got) != len(want) {
		t.Fatalf("ProblemCodes length = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != ProblemCode(want[i].Code) {
			t.Fatalf("ProblemCodes[%d] = %q, want %q", i, got[i], want[i].Code)
		}
	}
	got[0] = "tampered"
	if ProblemCodes()[0] != ProblemKindNotAllowed {
		t.Fatal("ProblemCodes exposed mutable registry state")
	}
}

func assertIssue(t *testing.T, result ValidationResult, code ProblemCode, reason string) {
	t.Helper()
	if result.OK() || len(result.Issues) != 1 {
		t.Fatalf("result = %#v, want one issue", result)
	}
	issue := result.Issues[0]
	if issue.ProblemCode != code || issue.ReasonCode != reason {
		t.Fatalf("issue = %#v, want code %q reason %q", issue, code, reason)
	}
}

func assertExactValues[T any](t *testing.T, name string, got []T, want []T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = %#v, want %#v", name, got, want)
	}
}
