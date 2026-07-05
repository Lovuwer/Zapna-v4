package apiversioning

import (
	"testing"
	"time"
)

func TestRouteLifecycleAllowsEvidenceBackedTransitions(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	deprecatedAt := now.AddDate(0, 0, -181)
	sunsetAt := now.AddDate(0, 0, -31)

	cases := []struct {
		name     string
		from     RouteLifecycleStatus
		to       RouteLifecycleStatus
		evidence RouteTransitionEvidence
	}{
		{
			name: "proposed to active",
			from: RouteStatusProposed,
			to:   RouteStatusActive,
			evidence: RouteTransitionEvidence{
				NamespaceRowExists:        true,
				OpenAPISchemaExists:       true,
				AuthIdempotencyClassified: true,
				ContractTestsPassed:       true,
			},
		},
		{
			name: "active to deprecated",
			from: RouteStatusActive,
			to:   RouteStatusDeprecated,
			evidence: RouteTransitionEvidence{
				ReplacementRoute:     "/v2/customer/orders",
				MobileImpactAnalyzed: true,
				DeprecatedAt:         &deprecatedAt,
			},
		},
		{
			name: "deprecated rollback to active",
			from: RouteStatusDeprecated,
			to:   RouteStatusActive,
			evidence: RouteTransitionEvidence{
				RollbackReason:            "Rollback for partner migration delay.",
				DeprecationHeadersRemoved: true,
			},
		},
		{
			name: "deprecated to sunset",
			from: RouteStatusDeprecated,
			to:   RouteStatusSunset,
			evidence: RouteTransitionEvidence{
				DeprecatedAt:             &deprecatedAt,
				ReleaseOwnerApproved:     true,
				APIPlatformOwnerApproved: true,
				SunsetGateEvidence:       passingRouteSunsetGateEvidence(now),
			},
		},
		{
			name: "sunset rollback to deprecated",
			from: RouteStatusSunset,
			to:   RouteStatusDeprecated,
			evidence: RouteTransitionEvidence{
				RollbackReason:              "Restore alias for rollback drill.",
				ControllerRestoredOrAliased: true,
			},
		},
		{
			name: "sunset to archived",
			from: RouteStatusSunset,
			to:   RouteStatusArchived,
			evidence: RouteTransitionEvidence{
				SunsetAt:                     &sunsetAt,
				NoProductionCallersFor30Days: true,
			},
		},
		{
			name: "active emergency sunset",
			from: RouteStatusActive,
			to:   RouteStatusSunset,
			evidence: RouteTransitionEvidence{
				EmergencyExceptionID:     "exception-1",
				IncidentID:               "INC-050",
				FallbackPlan:             "Disable affected mobile policy and route traffic.",
				UserImpactNote:           "Security incident response.",
				SecuritySREApproved:      true,
				APIPlatformOwnerApproved: true,
				PostIncidentReviewDueAt:  ptrTime(now.AddDate(0, 0, 4)),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateRouteLifecycleTransition(tc.from, tc.to, tc.evidence, now); err != nil {
				t.Fatalf("ValidateRouteLifecycleTransition returned error: %v", err)
			}
		})
	}
}

func TestRouteLifecycleRejectsForbiddenAndUnderEvidencedTransitions(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)
	tooRecentDeprecatedAt := now.AddDate(0, 0, -179)

	cases := []struct {
		name     string
		from     RouteLifecycleStatus
		to       RouteLifecycleStatus
		evidence RouteTransitionEvidence
	}{
		{name: "proposed to sunset", from: RouteStatusProposed, to: RouteStatusSunset},
		{name: "active to archived", from: RouteStatusActive, to: RouteStatusArchived},
		{name: "deprecated to archived", from: RouteStatusDeprecated, to: RouteStatusArchived},
		{
			name: "proposed to active missing contract tests",
			from: RouteStatusProposed,
			to:   RouteStatusActive,
			evidence: RouteTransitionEvidence{
				NamespaceRowExists:        true,
				OpenAPISchemaExists:       true,
				AuthIdempotencyClassified: true,
			},
		},
		{
			name: "active to deprecated missing successor and doc",
			from: RouteStatusActive,
			to:   RouteStatusDeprecated,
			evidence: RouteTransitionEvidence{
				MobileImpactAnalyzed: true,
				DeprecatedAt:         &tooRecentDeprecatedAt,
			},
		},
		{
			name: "deprecated to sunset before 180 days",
			from: RouteStatusDeprecated,
			to:   RouteStatusSunset,
			evidence: RouteTransitionEvidence{
				DeprecatedAt:              &tooRecentDeprecatedAt,
				TelemetryGatesPassed:      true,
				NoBlockingOldClientCohort: true,
				ReleaseOwnerApproved:      true,
				APIPlatformOwnerApproved:  true,
			},
		},
		{
			name: "deprecated to sunset cannot use self-attested telemetry booleans without restricted gate evidence",
			from: RouteStatusDeprecated,
			to:   RouteStatusSunset,
			evidence: RouteTransitionEvidence{
				DeprecatedAt:              ptrTime(now.AddDate(0, 0, -181)),
				NoBlockingOldClientCohort: true,
				ReleaseOwnerApproved:      true,
				APIPlatformOwnerApproved:  true,
			},
		},
		{
			name: "active emergency sunset missing security approval",
			from: RouteStatusActive,
			to:   RouteStatusSunset,
			evidence: RouteTransitionEvidence{
				EmergencyExceptionID:     "exception-1",
				IncidentID:               "INC-050",
				FallbackPlan:             "Disable affected mobile policy and route traffic.",
				UserImpactNote:           "Security incident response.",
				APIPlatformOwnerApproved: true,
				PostIncidentReviewDueAt:  ptrTime(now.AddDate(0, 0, 4)),
			},
		},
		{
			name: "active emergency sunset review too late",
			from: RouteStatusActive,
			to:   RouteStatusSunset,
			evidence: RouteTransitionEvidence{
				EmergencyExceptionID:     "exception-1",
				IncidentID:               "INC-050",
				FallbackPlan:             "Disable affected mobile policy and route traffic.",
				UserImpactNote:           "Security incident response.",
				SecuritySREApproved:      true,
				APIPlatformOwnerApproved: true,
				PostIncidentReviewDueAt:  ptrTime(now.AddDate(0, 0, 10)),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateRouteLifecycleTransition(tc.from, tc.to, tc.evidence, now); err == nil {
				t.Fatalf("ValidateRouteLifecycleTransition succeeded, expected error")
			}
		})
	}
}

func passingRouteSunsetGateEvidence(now time.Time) SunsetGateEvidence {
	return SunsetGateEvidence{
		Pass:                       true,
		ConsecutiveCompleteUTCDays: 14,
		QueryWindowStart:           now.AddDate(0, 0, -14).Truncate(24 * time.Hour),
		QueryWindowEnd:             now.Truncate(24 * time.Hour),
		PrivacyThresholdMet:        true,
		RoundedCountsOnly:          true,
		DashboardQueryIDs:          []string{"dash-compatible-install-share-v2-050", "dash-unsupported-client-request-share-v2-050"},
		EvidenceIDs:                []string{"hll-threshold-pass-v2-050", "route-sunset-gate-pass-v2-050"},
	}
}

func ptrTime(value time.Time) *time.Time {
	return &value
}
