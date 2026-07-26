package uploads

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestFreshProducePolicyAndKindContract(t *testing.T) {
	wantKinds := []UploadKind{KindStockSheet, KindFreshProduceSheet, KindProductImage}
	gotKinds := UploadKinds()
	if !reflect.DeepEqual(gotKinds, wantKinds) {
		t.Fatalf("upload kinds = %v, want %v", gotKinds, wantKinds)
	}
	gotKinds[0] = "mutated"
	if !reflect.DeepEqual(UploadKinds(), wantKinds) {
		t.Fatal("UploadKinds returned mutable authority")
	}
	if got := AllowedContentTypes(KindFreshProduceSheet); !reflect.DeepEqual(got, []string{MIMETextCSV, MIMEXLSX}) {
		t.Fatalf("fresh content types = %v", got)
	}
	if MaxBytesForKind(KindFreshProduceSheet) != MaxStockSheetBytes {
		t.Fatalf("fresh maximum bytes = %d", MaxBytesForKind(KindFreshProduceSheet))
	}
	blocked := UploadStatus{State: StateProcessing, ScanState: ScanClean, ProcessingState: ProcessingBlockedByPolicy}
	if ValidateStateTransition(
		KindFreshProduceSheet,
		UploadStatus{State: StateProcessing, ScanState: ScanClean, ProcessingState: ProcessingInProgress},
		blocked,
	).OK() {
		t.Fatal("fresh sheet entered product-image-only blocked policy")
	}
}

func TestFreshProduceGuardIsIndependentAndDefaultOff(t *testing.T) {
	wantKeys := []GuardKey{
		GuardStockSheetEnabled,
		GuardFreshProduceSheetEnabled,
		GuardProductImageEnabled,
		GuardScanEnforce,
		GuardPublicVariantsEnabled,
		GuardEmergencyPause,
	}
	if got := GuardKeys(); !reflect.DeepEqual(got, wantKeys) {
		t.Fatalf("guard keys = %v, want %v", got, wantKeys)
	}
	if CompiledGuardDefaults().FreshProduceSheetCreateEnabled() {
		t.Fatal("fresh guard defaulted on")
	}
	snapshot := ResolveGuardSnapshot([]GuardPolicyRow{{Key: GuardFreshProduceSheetEnabled, Enabled: true}}, nil)
	if !snapshot.FreshProduceSheetCreateEnabled() || snapshot.StockSheetCreateEnabled() {
		t.Fatalf("fresh guard leaked into stock: %#v", snapshot)
	}
	decision := EvaluateGuard(PolicyCreate, KindFreshProduceSheet, snapshot)
	if !decision.Allowed {
		t.Fatalf("fresh create denied: %#v", decision)
	}
}

func TestFreshProduceContentSafetyReadinessAndRecoveryReuseStockAuthority(t *testing.T) {
	const csv = "sku,quantity\napple,4\n"
	detected, validation := DetectUploadContent(strings.NewReader(csv), KindFreshProduceSheet)
	if !validation.OK() || detected.ContentType != MIMETextCSV {
		t.Fatalf("fresh detection = %#v validation=%#v", detected, validation)
	}
	safety, err := InspectStockSheetSafety(strings.NewReader(csv), MIMETextCSV, KindFreshProduceSheet)
	if err != nil || !safety.Safe {
		t.Fatalf("fresh safety = %#v err=%v", safety, err)
	}
	if mismatch, err := InspectStockSheetSafety(strings.NewReader(csv), MIMETextCSV, KindProductImage); err == nil || mismatch.Safe {
		t.Fatalf("non-sheet detector assertion = %#v err=%v", mismatch, err)
	}

	scope := Scope{
		TenantID: "11111111-1111-4111-8111-111111111111",
		StoreID:  "22222222-2222-4222-8222-222222222222",
		OutletID: "33333333-3333-4333-8333-333333333333",
	}
	readyAt := time.Date(2026, 7, 26, 12, 0, 0, 0, time.UTC)
	readiness, err := evaluateCleanStockSheetReadiness(cleanStockSheetEligibility{
		Scope: scope, UploadID: "44444444-4444-4444-8444-444444444444", Kind: KindFreshProduceSheet,
		State: StateReady, ScanState: ScanClean, ProcessingState: ProcessingComplete,
		DetectedContentType: MIMETextCSV, FinalSizeBytes: int64(len(csv)),
		ContentSHA256: strings.Repeat("a", 64), ReadyAt: readyAt,
	}, scope, "44444444-4444-4444-8444-444444444444")
	if err != nil || readiness.Kind != KindFreshProduceSheet {
		t.Fatalf("fresh readiness = %#v err=%v", readiness, err)
	}
	freshID, err := recoveryLogicalID(recoveryObjectIdentity{
		Scope: scope, UploadID: readiness.UploadID, Kind: KindFreshProduceSheet, Present: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	stockID, err := recoveryLogicalID(recoveryObjectIdentity{
		Scope: scope, UploadID: readiness.UploadID, Kind: KindStockSheet, Present: true,
	})
	if err != nil || stockID == freshID {
		t.Fatalf("cross-kind recovery IDs stock=%q fresh=%q err=%v", stockID, freshID, err)
	}
}

func TestFreshProduceScopeStorageAndTelemetryAreKindBound(t *testing.T) {
	scope, err := createIdempotencyScope(KindFreshProduceSheet)
	if err != nil || scope != "upload.create.fresh_produce_sheet.v1" {
		t.Fatalf("fresh create scope = %q err=%v", scope, err)
	}
	referenceContext := storageReferenceContext{
		Scope: Scope{
			TenantID: "11111111-1111-4111-8111-111111111111",
			StoreID:  "22222222-2222-4222-8222-222222222222",
			OutletID: "33333333-3333-4333-8333-333333333333",
		},
		UploadID: "44444444-4444-4444-8444-444444444444",
		Kind:     KindFreshProduceSheet, Phase: storageReferenceFinalized,
	}
	if err := validateStorageReferenceContext(referenceContext); err != nil {
		t.Fatalf("fresh storage context: %v", err)
	}
	keyring := mustStorageReferenceKeyring(t, storageReferenceKey{
		ID: "fresh-primary", Material: bytes.Repeat([]byte{0x42}, 32),
	})
	sealed, err := keyring.seal(referenceContext, storageReference{
		Provider: "s3", Bucket: "private-uploads", ObjectKey: "opaque/fresh", VersionID: "version-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, otherKind := range []UploadKind{KindStockSheet, KindProductImage} {
		other := referenceContext
		other.Kind = otherKind
		if _, err := keyring.open(other, sealed); !errors.Is(err, errStorageReferenceAuthentication) {
			t.Fatalf("fresh reference opened as %s: %v", otherKind, err)
		}
	}
	if !validUploadWorkerSignal(UploadWorkerSignal{
		Kind: KindFreshProduceSheet, Stage: UploadWorkerStageSheet, Outcome: UploadWorkerOutcomeReady,
	}) {
		t.Fatal("fresh worker telemetry rejected")
	}
	if !validUploadHTTPEvent(UploadHTTPEvent{
		Operation: UploadOperationCreate, Kind: KindFreshProduceSheet, Result: UploadResultAccepted,
		ProblemCode: "none", RequestID: "55555555-5555-4555-8555-555555555555",
	}) {
		t.Fatal("fresh HTTP telemetry rejected")
	}
}
