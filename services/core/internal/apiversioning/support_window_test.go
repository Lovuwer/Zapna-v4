package apiversioning

import (
	"testing"
	"time"
)

func TestSupportWindowUsesTwoCompatibleCyclesPlus180Days(t *testing.T) {
	supportStartedAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cycles := []MobileReleaseCycle{
		{
			App: "customer", Platform: "android", RuntimeVersion: "2.4.0", APIClientVersion: "1.10.0",
			ProductionReleaseSequence: 11, ReleasedAt: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			App: "customer", Platform: "android", RuntimeVersion: "2.5.0", APIClientVersion: "1.11.0",
			ProductionReleaseSequence: 12, ReleasedAt: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
		},
	}

	window, ok, err := ComputeMobileAPIClientSupportWindow(cycles, supportStartedAt, "1.10.0", "2.4.0", false)
	if err != nil {
		t.Fatalf("ComputeMobileAPIClientSupportWindow returned error: %v", err)
	}
	if !ok {
		t.Fatalf("expected support window to close after two compatible cycles")
	}
	want := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	if !window.Equal(want) {
		t.Fatalf("support window = %s, want %s", window, want)
	}
}

func TestSupportWindowStaysOpenWithFewerThanTwoCompatibleCyclesOrTelemetryGap(t *testing.T) {
	supportStartedAt := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cycles := []MobileReleaseCycle{
		{
			App: "rider", Platform: "ios", RuntimeVersion: "2.4.0", APIClientVersion: "1.10.0",
			ProductionReleaseSequence: 3, ReleasedAt: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
		},
	}

	if _, ok, err := ComputeMobileAPIClientSupportWindow(cycles, supportStartedAt, "1.10.0", "2.4.0", false); err != nil || ok {
		t.Fatalf("one compatible cycle should keep support open, ok=%t err=%v", ok, err)
	}
	if _, ok, err := ComputeMobileAPIClientSupportWindow(append(cycles, MobileReleaseCycle{
		App: "rider", Platform: "ios", RuntimeVersion: "2.4.0", APIClientVersion: "1.10.0",
		ProductionReleaseSequence: 4, ReleasedAt: time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC),
	}), supportStartedAt, "1.10.0", "2.4.0", true); err != nil || ok {
		t.Fatalf("telemetry gap should keep support open, ok=%t err=%v", ok, err)
	}
}

func TestNativeForceUpgradeGracePeriod(t *testing.T) {
	startedAt := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

	if ForceUpgradeAllowedAt(startedAt, 30, time.Date(2026, 6, 30, 23, 59, 59, 0, time.UTC), false) {
		t.Fatalf("force upgrade should not be allowed before 30 calendar days")
	}
	if !ForceUpgradeAllowedAt(startedAt, 30, time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), false) {
		t.Fatalf("force upgrade should be allowed after grace deadline")
	}
	if !ForceUpgradeAllowedAt(startedAt, 30, time.Date(2026, 6, 2, 0, 0, 0, 0, time.UTC), true) {
		t.Fatalf("emergency enforce should bypass native grace timing")
	}
}
