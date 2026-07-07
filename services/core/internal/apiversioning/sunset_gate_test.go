package apiversioning

import (
	"slices"
	"testing"
	"time"
)

func TestSunsetGateRequiresFourteenCompleteUTCDaysAndPrivacyThresholds(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	start := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	observations := []SunsetGateObservation{}
	for day := 0; day < 14; day++ {
		gateDay := start.AddDate(0, 0, day)
		observations = append(observations,
			activeInstallObservation(gateDay, MobileAppCustomer, MobilePlatformAndroid, "2.7.1", "1.14.2", 100, true),
			activeInstallObservation(gateDay, MobileAppCustomer, MobilePlatformIOS, "2.7.1", "1.14.2", 120, true),
			routeRequestObservation(gateDay, MobileAppCustomer, MobilePlatformAndroid, 10000, 0, true),
			routeRequestObservation(gateDay, MobileAppCustomer, MobilePlatformIOS, 10000, 0, true),
		)
	}
	observations = append(observations, activeInstallObservation(now.Truncate(24*time.Hour), MobileAppCustomer, MobilePlatformAndroid, "0.1.0", "0.1.0", 100, true))

	result := EvaluateSunsetGate(SunsetGateInput{
		Now:          now,
		RoutePattern: "/v1/customer/orders",
		Method:       "GET",
		AffectedSurfaces: []SunsetGateSurface{
			{App: MobileAppCustomer, Platform: MobilePlatformAndroid, MinCompatibleNativeVersion: mustParseSemVerValue("2.4.0"), MinCompatibleAPIClientVersion: mustParseSemVerValue("1.10.0")},
			{App: MobileAppCustomer, Platform: MobilePlatformIOS, MinCompatibleNativeVersion: mustParseSemVerValue("2.4.0"), MinCompatibleAPIClientVersion: mustParseSemVerValue("1.10.0")},
		},
		Observations:          observations,
		ReleaseOwnerApproved:  true,
		APIPlatformApproved:   true,
		MobileImpactMatrixSet: true,
		DashboardQueryIDs:     []string{"dash-compatible-share", "dash-unsupported-share"},
		EvidenceIDs:           []string{"hll-threshold-evidence"},
	})
	if !result.Pass {
		t.Fatalf("sunset gate should pass with fourteen complete compliant days: %#v", result)
	}
	if result.ConsecutiveCompleteUTCDays != 14 {
		t.Fatalf("consecutive days = %d, want 14", result.ConsecutiveCompleteUTCDays)
	}
	if result.QueryWindowEnd.Equal(now.Truncate(24 * time.Hour).Add(24 * time.Hour)) {
		t.Fatalf("current partial UTC day must not be counted: %#v", result)
	}
}

func TestSunsetGateBlocksMissingTelemetryUnsupportedShareAndApprovals(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	start := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	observations := []SunsetGateObservation{}
	for day := 0; day < 14; day++ {
		gateDay := start.AddDate(0, 0, day)
		unsupported := int64(0)
		if day == 13 {
			unsupported = 20
		}
		observations = append(observations,
			activeInstallObservation(gateDay, MobileAppCustomer, MobilePlatformAndroid, "2.7.1", "1.14.2", 100, true),
			routeRequestObservation(gateDay, MobileAppCustomer, MobilePlatformAndroid, 1000, unsupported, true),
		)
	}

	result := EvaluateSunsetGate(SunsetGateInput{
		Now:          now,
		RoutePattern: "/v1/customer/orders",
		Method:       "GET",
		AffectedSurfaces: []SunsetGateSurface{
			{App: MobileAppCustomer, Platform: MobilePlatformAndroid, MinCompatibleNativeVersion: mustParseSemVerValue("2.4.0"), MinCompatibleAPIClientVersion: mustParseSemVerValue("1.10.0")},
		},
		Observations:          observations,
		ReleaseOwnerApproved:  false,
		APIPlatformApproved:   true,
		MobileImpactMatrixSet: true,
		DashboardQueryIDs:     []string{"dash-compatible-share", "dash-unsupported-share"},
		EvidenceIDs:           []string{"hll-threshold-evidence"},
	})
	if result.Pass {
		t.Fatalf("sunset gate must block unsupported-client share and missing release approval")
	}
	if !slices.Contains(result.BlockReasons, "release_owner_approval_missing") ||
		!slices.Contains(result.BlockReasons, "unsupported_client_request_share_above_threshold") {
		t.Fatalf("block reasons = %#v", result.BlockReasons)
	}
}

func TestSunsetGateUsesTrailingFourteenDayActiveInstallDenominator(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	windowEnd := now.Truncate(24 * time.Hour)
	observations := []SunsetGateObservation{}
	for day := windowEnd.AddDate(0, 0, -14); day.Before(windowEnd); day = day.AddDate(0, 0, 1) {
		observations = append(observations,
			SunsetGateObservation{
				SourceWindowStart:               day.AddDate(0, 0, -14),
				SourceWindowEnd:                 day,
				App:                             MobileAppCustomer,
				Platform:                        MobilePlatformAndroid,
				RoutePattern:                    "/v1/_meta/routes",
				Method:                          "GET",
				CohortType:                      CompatibilityCohortActiveInstall,
				NativeVersion:                   "2.7.1",
				APIClientVersion:                "1.14.2",
				DistinctInstallCountRounded:     100,
				ActiveInstallHLLCardinality:     100,
				CompatibleInstallHLLCardinality: 100,
				PrivacyThresholdMet:             true,
			},
			SunsetGateObservation{
				SourceWindowStart:       day,
				SourceWindowEnd:         day.AddDate(0, 0, 1),
				App:                     MobileAppCustomer,
				Platform:                MobilePlatformAndroid,
				RoutePattern:            "/v1/_meta/routes",
				Method:                  "GET",
				CohortType:              CompatibilityCohortRouteRequest,
				RequestCount:            1000,
				UnsupportedRequestCount: 0,
				PrivacyThresholdMet:     true,
			},
		)
	}

	result := EvaluateSunsetGate(SunsetGateInput{
		Now:                   now,
		RoutePattern:          "/v1/_meta/routes",
		Method:                "GET",
		AffectedSurfaces:      []SunsetGateSurface{{App: MobileAppCustomer, Platform: MobilePlatformAndroid, MinCompatibleNativeVersion: mustParseSemVerValue("2.7.0"), MinCompatibleAPIClientVersion: mustParseSemVerValue("1.14.0")}},
		Observations:          observations,
		ReleaseOwnerApproved:  true,
		APIPlatformApproved:   true,
		MobileImpactMatrixSet: true,
		DashboardQueryIDs:     []string{"dash-compatible-install-share-v2-050"},
		EvidenceIDs:           []string{"restricted-hll-gate-pass-v2-050"},
	})
	if !result.Pass {
		t.Fatalf("sunset gate should pass using trailing 14-day active-install denominator: %#v", result)
	}
}

func TestSunsetGateBlocksRoundedCountsWithoutRestrictedHLLCardinality(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	windowEnd := now.Truncate(24 * time.Hour)
	observations := []SunsetGateObservation{}
	for day := windowEnd.AddDate(0, 0, -14); day.Before(windowEnd); day = day.AddDate(0, 0, 1) {
		observations = append(observations,
			SunsetGateObservation{
				SourceWindowStart:           day.AddDate(0, 0, -14),
				SourceWindowEnd:             day,
				App:                         MobileAppCustomer,
				Platform:                    MobilePlatformAndroid,
				RoutePattern:                "/v1/_meta/version-policy",
				Method:                      "GET",
				CohortType:                  CompatibilityCohortActiveInstall,
				NativeVersion:               "2.7.1",
				APIClientVersion:            "1.14.2",
				DistinctInstallCountRounded: 100,
				PrivacyThresholdMet:         true,
			},
			SunsetGateObservation{
				SourceWindowStart:       day,
				SourceWindowEnd:         day.AddDate(0, 0, 1),
				App:                     MobileAppCustomer,
				Platform:                MobilePlatformAndroid,
				RoutePattern:            "/v1/customer/orders",
				Method:                  "GET",
				CohortType:              CompatibilityCohortRouteRequest,
				RequestCount:            1000,
				UnsupportedRequestCount: 0,
				PrivacyThresholdMet:     true,
			},
		)
	}
	result := EvaluateSunsetGate(SunsetGateInput{
		Now:                   now,
		RoutePattern:          "/v1/customer/orders",
		Method:                "GET",
		AffectedSurfaces:      []SunsetGateSurface{{App: MobileAppCustomer, Platform: MobilePlatformAndroid, MinCompatibleNativeVersion: mustParseSemVerValue("2.7.0"), MinCompatibleAPIClientVersion: mustParseSemVerValue("1.14.0")}},
		Observations:          observations,
		ReleaseOwnerApproved:  true,
		APIPlatformApproved:   true,
		MobileImpactMatrixSet: true,
		DashboardQueryIDs:     []string{"dash-compatible-install-share-v2-050"},
		EvidenceIDs:           []string{"restricted-hll-gate-pass-v2-050"},
	})
	if result.Pass || !slices.Contains(result.BlockReasons, "restricted_hll_cardinality_missing") {
		t.Fatalf("sunset gate must require restricted HLL cardinality, got %#v", result)
	}
}

func TestSunsetGateEvidencePayloadCarriesApprovalStateForConsecutiveRuns(t *testing.T) {
	result := SunsetGateResult{
		Pass:                       true,
		ConsecutiveCompleteUTCDays: 14,
		QueryWindowStart:           time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC),
		QueryWindowEnd:             time.Date(2026, 6, 29, 0, 0, 0, 0, time.UTC),
		DashboardQueryIDs:          []string{"dash-compatible-share"},
		EvidenceIDs:                []string{"restricted-hll-pass"},
		ReleaseOwnerApproved:       true,
		APIPlatformOwnerApproved:   true,
	}

	payload := SunsetGateEvidencePayload("sunset-gate-001", result)
	if payload["release_owner_approved"] != true || payload["api_platform_owner_approved"] != true {
		t.Fatalf("sunset evidence payload dropped approval state: %#v", payload)
	}
}

func activeInstallObservation(day time.Time, app, platform, native, client string, distinct int64, privacy bool) SunsetGateObservation {
	return SunsetGateObservation{
		SourceWindowStart:               day.AddDate(0, 0, -14),
		SourceWindowEnd:                 day,
		App:                             app,
		Platform:                        platform,
		RoutePattern:                    "/v1/customer/orders",
		Method:                          "GET",
		CohortType:                      CompatibilityCohortActiveInstall,
		NativeVersion:                   native,
		APIClientVersion:                client,
		DistinctInstallCountRounded:     distinct,
		ActiveInstallHLLCardinality:     distinct,
		CompatibleInstallHLLCardinality: distinct,
		PrivacyThresholdMet:             privacy,
		DashboardCellRestrictedPassID:   "restricted-pass",
	}
}

func routeRequestObservation(day time.Time, app, platform string, total, unsupported int64, privacy bool) SunsetGateObservation {
	return SunsetGateObservation{
		SourceWindowStart:           day,
		SourceWindowEnd:             day.Add(24 * time.Hour),
		App:                         app,
		Platform:                    platform,
		RoutePattern:                "/v1/customer/orders",
		Method:                      "GET",
		CohortType:                  CompatibilityCohortRouteRequest,
		RequestCount:                total,
		UnsupportedRequestCount:     unsupported,
		DistinctInstallCountRounded: 100,
		PrivacyThresholdMet:         privacy,
	}
}
