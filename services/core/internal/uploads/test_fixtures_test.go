package uploads

import "time"

const (
	testTenantID   = "11111111-1111-4111-8111-111111111111"
	testStoreID    = "22222222-2222-4222-8222-222222222222"
	testOutletID   = "33333333-3333-4333-8333-333333333333"
	testUploadID   = "44444444-4444-4444-8444-444444444444"
	testUploaderID = "55555555-5555-4555-8555-555555555555"
)

func testScope() Scope {
	return Scope{TenantID: testTenantID, StoreID: testStoreID, OutletID: testOutletID}
}

func validCreationInput(kind UploadKind) CreationInput {
	input := CreationInput{
		Scope:            testScope(),
		Kind:             kind,
		OriginalFilename: "stock.csv",
		ContentType:      MIMETextCSV,
		SizeBytes:        1024,
		SHA256:           "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
	}
	if kind == KindProductImage {
		input.OriginalFilename = "product.webp"
		input.ContentType = MIMEImageWebP
	}
	return input
}

func validFinalizeInput(kind UploadKind) FinalizeInput {
	creation := validCreationInput(kind)
	return FinalizeInput{
		Creation:            creation,
		DetectedContentType: creation.ContentType,
		FinalSizeBytes:      creation.SizeBytes,
		ContentSHA256:       creation.SHA256,
	}
}

func status(state LifecycleState, scan ScanState, processing ProcessingState) UploadStatus {
	return UploadStatus{State: state, ScanState: scan, ProcessingState: processing}
}

func readyMetadata(kind UploadKind) SafeMetadata {
	return SafeMetadata{
		Scope:               testScope(),
		UploadID:            testUploadID,
		Kind:                kind,
		State:               StateReady,
		OriginalFilename:    "safe-display.csv",
		DeclaredContentType: MIMETextCSV,
		DetectedContentType: MIMETextCSV,
		FinalSizeBytes:      1024,
		ContentSHA256:       "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		ScanState:           ScanClean,
		ProcessingState:     ProcessingComplete,
		UploadedByActorID:   testUploaderID,
		CreatedAt:           time.Unix(1, 0).UTC(),
		UpdatedAt:           time.Unix(2, 0).UTC(),
		ReadyAt:             time.Unix(2, 0).UTC(),
	}
}

func fullyEnabledGuards() GuardSnapshot {
	return ResolveGuardSnapshot([]GuardPolicyRow{
		{Key: GuardStockSheetEnabled, Enabled: true},
		{Key: GuardFreshProduceSheetEnabled, Enabled: true},
		{Key: GuardProductImageEnabled, Enabled: true},
		{Key: GuardScanEnforce, Enabled: true},
		{Key: GuardPublicVariantsEnabled, Enabled: true},
		{Key: GuardEmergencyPause, Enabled: false},
	}, nil)
}

func allowedPolicyInput(action PolicyAction) PolicyInput {
	return PolicyInput{
		Action:               action,
		Kind:                 KindStockSheet,
		Status:               status(StateRequested, ScanNotRequired, ProcessingNotStarted),
		Guards:               fullyEnabledGuards(),
		ScopeMatched:         true,
		CapabilityAuthorized: true,
		IdempotencyProtected: true,
		AuditAvailable:       true,
		ActorID:              testUploaderID,
		UploadedByActorID:    testUploaderID,
	}
}
