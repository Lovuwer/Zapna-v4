package apiversioning

import "time"

func ComputeMobileAPIClientSupportWindow(cycles []MobileReleaseCycle, supportStartedAt time.Time, minAPIClientVersion, minRuntimeVersion string, telemetryGap bool) (time.Time, bool, error) {
	if telemetryGap {
		return time.Time{}, false, nil
	}
	return ComputeAPIClientSupportUntil(cycles, supportStartedAt, minAPIClientVersion, minRuntimeVersion)
}

func ForceUpgradeAllowedAt(graceStartedAt time.Time, gracePeriodDays int, now time.Time, emergency bool) bool {
	if emergency {
		return true
	}
	if graceStartedAt.IsZero() {
		return false
	}
	if gracePeriodDays < 30 {
		gracePeriodDays = 30
	}
	deadline := graceStartedAt.AddDate(0, 0, gracePeriodDays)
	return !now.Before(deadline)
}
