package uploads

import (
	"errors"
	"reflect"
	"testing"
)

func TestGuardKeysAndCompiledDefaultsMatchV2029Contract(t *testing.T) {
	wantKeys := []GuardKey{
		GuardStockSheetEnabled,
		GuardFreshProduceSheetEnabled,
		GuardProductImageEnabled,
		GuardScanEnforce,
		GuardPublicVariantsEnabled,
		GuardEmergencyPause,
	}
	if got := GuardKeys(); !reflect.DeepEqual(got, wantKeys) {
		t.Fatalf("GuardKeys() = %#v, want %#v", got, wantKeys)
	}

	wantNames := []GuardKey{
		"uploads.stock_sheet.enabled",
		"uploads.fresh_produce_sheet.enabled",
		"uploads.product_image.enabled",
		"uploads.scan.enforce",
		"uploads.product_image.public_variants.enabled",
		"uploads.emergency_pause",
	}
	if !reflect.DeepEqual(wantKeys, wantNames) {
		t.Fatalf("guard constants = %#v, want exact V2-029 names %#v", wantKeys, wantNames)
	}

	assertGuardSnapshot(t, CompiledGuardDefaults(), guardSnapshotWant{
		status:             GuardSnapshotHealthy,
		stockSheetCreate:   false,
		productImageCreate: false,
		finalizeEnabled:    true,
		scanEnforced:       true,
		publicVariants:     false,
		emergencyPaused:    false,
	})
}

func TestResolveGuardSnapshotTreatsHealthyMissingRowsAsCompiledDefaults(t *testing.T) {
	got := ResolveGuardSnapshot(nil, nil)

	assertGuardSnapshot(t, got, guardSnapshotWant{
		status:             GuardSnapshotHealthy,
		stockSheetCreate:   false,
		productImageCreate: false,
		finalizeEnabled:    true,
		scanEnforced:       true,
		publicVariants:     false,
		emergencyPaused:    false,
	})
}

func TestResolveGuardSnapshotKeepsDefaultsForHealthyMissingKeys(t *testing.T) {
	got := ResolveGuardSnapshot([]GuardPolicyRow{
		{Key: GuardProductImageEnabled, Enabled: true},
	}, nil)

	assertGuardSnapshot(t, got, guardSnapshotWant{
		status:             GuardSnapshotHealthy,
		stockSheetCreate:   false,
		productImageCreate: true,
		finalizeEnabled:    true,
		scanEnforced:       true,
		publicVariants:     false,
		emergencyPaused:    false,
	})
}

func TestResolveGuardSnapshotAppliesCompleteOverridesInAnyOrder(t *testing.T) {
	rows := []GuardPolicyRow{
		{Key: GuardPublicVariantsEnabled, Enabled: true},
		{Key: GuardStockSheetEnabled, Enabled: true},
		{Key: GuardEmergencyPause, Enabled: true},
		{Key: GuardScanEnforce, Enabled: true},
		{Key: GuardProductImageEnabled, Enabled: true},
	}

	got := ResolveGuardSnapshot(rows, nil)

	assertGuardSnapshot(t, got, guardSnapshotWant{
		status:             GuardSnapshotHealthy,
		stockSheetCreate:   false,
		productImageCreate: false,
		finalizeEnabled:    false,
		scanEnforced:       true,
		publicVariants:     true,
		emergencyPaused:    true,
	})
}

func TestResolveGuardSnapshotRejectsDisabledMandatoryScanEnforcement(t *testing.T) {
	got := ResolveGuardSnapshot([]GuardPolicyRow{
		{Key: GuardStockSheetEnabled, Enabled: true},
		{Key: GuardScanEnforce, Enabled: false},
	}, nil)

	assertFailClosedGuardSnapshot(t, got, GuardSnapshotMalformed)
}

func TestResolveGuardSnapshotFailsClosedOnDependencyError(t *testing.T) {
	rows := []GuardPolicyRow{
		{Key: GuardStockSheetEnabled, Enabled: true},
		{Key: GuardProductImageEnabled, Enabled: true},
		{Key: GuardScanEnforce, Enabled: false},
		{Key: GuardPublicVariantsEnabled, Enabled: true},
	}

	got := ResolveGuardSnapshot(rows, errors.New("database unavailable"))

	assertFailClosedGuardSnapshot(t, got, GuardSnapshotDependencyUnavailable)
}

func TestResolveGuardSnapshotFailsClosedOnDuplicateRows(t *testing.T) {
	for _, duplicateValue := range []bool{false, true} {
		t.Run(map[bool]string{false: "conflicting", true: "identical"}[duplicateValue], func(t *testing.T) {
			rows := []GuardPolicyRow{
				{Key: GuardStockSheetEnabled, Enabled: true},
				{Key: GuardStockSheetEnabled, Enabled: duplicateValue},
			}

			got := ResolveGuardSnapshot(rows, nil)

			assertFailClosedGuardSnapshot(t, got, GuardSnapshotMalformed)
		})
	}
}

func TestResolveGuardSnapshotFailsClosedOnUnknownOrMalformedKeys(t *testing.T) {
	for _, key := range []GuardKey{
		"uploads.unknown.enabled",
		"",
		" uploads.stock_sheet.enabled",
		"uploads.stock_sheet.enabled ",
		"UPLOADS.STOCK_SHEET.ENABLED",
	} {
		t.Run(string(key), func(t *testing.T) {
			rows := []GuardPolicyRow{
				{Key: GuardProductImageEnabled, Enabled: true},
				{Key: key, Enabled: true},
			}

			got := ResolveGuardSnapshot(rows, nil)

			assertFailClosedGuardSnapshot(t, got, GuardSnapshotMalformed)
		})
	}
}

func TestGuardSnapshotZeroValueIsFailClosed(t *testing.T) {
	var snapshot GuardSnapshot

	assertFailClosedGuardSnapshot(t, snapshot, GuardSnapshotUnavailable)
}

func TestGuardSnapshotProcessingToReadyFollowsEmergencyPause(t *testing.T) {
	if !CompiledGuardDefaults().ProcessingToReadyEnabled() {
		t.Fatal("healthy unpaused defaults blocked processing-to-ready")
	}
	paused := ResolveGuardSnapshot([]GuardPolicyRow{{Key: GuardEmergencyPause, Enabled: true}}, nil)
	if paused.ProcessingToReadyEnabled() {
		t.Fatal("emergency pause allowed processing-to-ready")
	}
	if (GuardSnapshot{}).ProcessingToReadyEnabled() {
		t.Fatal("unavailable guard snapshot allowed processing-to-ready")
	}
}

func TestGuardKeysReturnsAnIndependentCopy(t *testing.T) {
	keys := GuardKeys()
	keys[0] = "tampered"

	if got := GuardKeys()[0]; got != GuardStockSheetEnabled {
		t.Fatalf("GuardKeys()[0] = %q after caller mutation, want %q", got, GuardStockSheetEnabled)
	}
}

type guardSnapshotWant struct {
	status             GuardSnapshotStatus
	stockSheetCreate   bool
	productImageCreate bool
	finalizeEnabled    bool
	scanEnforced       bool
	publicVariants     bool
	emergencyPaused    bool
}

func assertFailClosedGuardSnapshot(t *testing.T, got GuardSnapshot, status GuardSnapshotStatus) {
	t.Helper()
	assertGuardSnapshot(t, got, guardSnapshotWant{
		status:             status,
		stockSheetCreate:   false,
		productImageCreate: false,
		finalizeEnabled:    false,
		scanEnforced:       true,
		publicVariants:     false,
		emergencyPaused:    true,
	})
}

func assertGuardSnapshot(t *testing.T, got GuardSnapshot, want guardSnapshotWant) {
	t.Helper()
	if got.Status() != want.status {
		t.Errorf("Status() = %q, want %q", got.Status(), want.status)
	}
	if got.Healthy() != (want.status == GuardSnapshotHealthy) {
		t.Errorf("Healthy() = %t, want %t", got.Healthy(), want.status == GuardSnapshotHealthy)
	}
	if got.StockSheetCreateEnabled() != want.stockSheetCreate {
		t.Errorf("StockSheetCreateEnabled() = %t, want %t", got.StockSheetCreateEnabled(), want.stockSheetCreate)
	}
	if got.ProductImageCreateEnabled() != want.productImageCreate {
		t.Errorf("ProductImageCreateEnabled() = %t, want %t", got.ProductImageCreateEnabled(), want.productImageCreate)
	}
	if got.FinalizeEnabled() != want.finalizeEnabled {
		t.Errorf("FinalizeEnabled() = %t, want %t", got.FinalizeEnabled(), want.finalizeEnabled)
	}
	if got.ScanEnforced() != want.scanEnforced {
		t.Errorf("ScanEnforced() = %t, want %t", got.ScanEnforced(), want.scanEnforced)
	}
	if got.PublicVariantsEnabled() != want.publicVariants {
		t.Errorf("PublicVariantsEnabled() = %t, want %t", got.PublicVariantsEnabled(), want.publicVariants)
	}
	if got.EmergencyPaused() != want.emergencyPaused {
		t.Errorf("EmergencyPaused() = %t, want %t", got.EmergencyPaused(), want.emergencyPaused)
	}
}
