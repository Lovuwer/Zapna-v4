package apiversioning

import (
	"net/http"
	"testing"
	"time"
)

func TestCompatibilityDecisionPrecedence(t *testing.T) {
	now := time.Date(2026, 6, 28, 12, 0, 0, 0, time.UTC)
	base := CompatibilityInput{
		Mobile:      testMobileHeaders("2.7.1", "2.7.0", "1.14.2", "production"),
		Policy:      testCompatibilityPolicy(now),
		Route:       &RouteContext{Pattern: "/v1/customer/orders", Method: http.MethodGet, Status: RouteStatusActive},
		Environment: EnvironmentProduction,
		Registered:  true,
		Now:         now,
	}

	for _, tc := range []struct {
		name   string
		mutate func(*CompatibilityInput)
		want   CompatibilityDecisionKind
	}{
		{
			name: "kill switch beats sunset and version blocks",
			mutate: func(input *CompatibilityInput) {
				input.KillSwitchBlocked = true
				input.Route.Status = RouteStatusSunset
				input.Mobile.NativeVersion = mustParseSemVerForTest(t, "1.0.0")
				input.Mobile.RuntimeVersion = mustParseSemVerForTest(t, "1.0.0")
				input.Mobile.APIClientVersion = mustParseSemVerForTest(t, "1.0.0")
			},
			want: DecisionKillSwitchBlocked,
		},
		{
			name: "sunset beats runtime client and native checks",
			mutate: func(input *CompatibilityInput) {
				input.Route.Status = RouteStatusSunset
				input.Mobile.NativeVersion = mustParseSemVerForTest(t, "1.0.0")
				input.Mobile.RuntimeVersion = mustParseSemVerForTest(t, "1.0.0")
				input.Mobile.APIClientVersion = mustParseSemVerForTest(t, "1.0.0")
			},
			want: DecisionRouteSunset,
		},
		{
			name: "runtime beats api client and native force upgrade",
			mutate: func(input *CompatibilityInput) {
				input.Mobile.NativeVersion = mustParseSemVerForTest(t, "1.0.0")
				input.Mobile.RuntimeVersion = mustParseSemVerForTest(t, "1.0.0")
				input.Mobile.APIClientVersion = mustParseSemVerForTest(t, "1.0.0")
			},
			want: DecisionRuntimeBlocked,
		},
		{
			name: "api client beats native force upgrade",
			mutate: func(input *CompatibilityInput) {
				input.Mobile.NativeVersion = mustParseSemVerForTest(t, "1.0.0")
				input.Mobile.APIClientVersion = mustParseSemVerForTest(t, "1.0.0")
			},
			want: DecisionUnsupportedAPIClient,
		},
		{
			name: "native below minimum after grace force upgrades",
			mutate: func(input *CompatibilityInput) {
				input.Mobile.NativeVersion = mustParseSemVerForTest(t, "2.3.9")
			},
			want: DecisionForceUpgrade,
		},
		{
			name: "native below minimum within grace warns with deadline",
			mutate: func(input *CompatibilityInput) {
				input.Mobile.NativeVersion = mustParseSemVerForTest(t, "2.3.9")
				input.Policy.GraceStartedAt = now.AddDate(0, 0, -5)
			},
			want: DecisionDeadlineUpgrade,
		},
		{
			name: "native below recommended soft upgrades",
			mutate: func(input *CompatibilityInput) {
				input.Mobile.NativeVersion = mustParseSemVerForTest(t, "2.5.0")
			},
			want: DecisionSoftUpgrade,
		},
		{
			name: "deprecated route allows with warning metadata",
			mutate: func(input *CompatibilityInput) {
				input.Route.Status = RouteStatusDeprecated
			},
			want: DecisionAllow,
		},
		{
			name:   "registered compatible app allows",
			mutate: func(input *CompatibilityInput) {},
			want:   DecisionAllow,
		},
		{
			name: "unregistered production app kill switches",
			mutate: func(input *CompatibilityInput) {
				input.Registered = false
			},
			want: DecisionKillSwitchBlocked,
		},
		{
			name: "unregistered local app allows",
			mutate: func(input *CompatibilityInput) {
				input.Registered = false
				input.Environment = EnvironmentLocal
			},
			want: DecisionAllow,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := base
			policy := *base.Policy
			route := *base.Route
			input.Policy = &policy
			input.Route = &route
			tc.mutate(&input)

			decision, err := EvaluateCompatibility(input)
			if err != nil {
				t.Fatalf("EvaluateCompatibility returned error: %v", err)
			}
			if decision.Decision != tc.want {
				t.Fatalf("decision = %s, want %s: %#v", decision.Decision, tc.want, decision)
			}
			if decision.Decision == DecisionDeadlineUpgrade && decision.GraceDeadlineAt == nil {
				t.Fatalf("deadline decision missing grace deadline: %#v", decision)
			}
			if route.Status == RouteStatusDeprecated && !decision.DeprecatedRoute {
				t.Fatalf("deprecated route should set warning metadata: %#v", decision)
			}
		})
	}
}

func TestCompatibilitySkipsRouteSpecificRowsForVersionPolicy(t *testing.T) {
	now := time.Date(2026, 6, 28, 12, 0, 0, 0, time.UTC)
	input := CompatibilityInput{
		Mobile:      testMobileHeaders("2.7.1", "2.7.0", "1.14.2", "production"),
		Policy:      testCompatibilityPolicy(now),
		Route:       &RouteContext{Pattern: "/v1/_meta/version-policy", Method: http.MethodGet, Status: RouteStatusSunset},
		Environment: EnvironmentProduction,
		Registered:  true,
		Now:         now,
	}

	decision, err := EvaluateCompatibility(input)
	if err != nil {
		t.Fatalf("EvaluateCompatibility returned error: %v", err)
	}
	if decision.Decision != DecisionAllow {
		t.Fatalf("version-policy route-specific row decision = %s, want allow", decision.Decision)
	}
}

func TestCompatibilityRouteSpecificMinimumsOverridePolicyOnProtectedRoutes(t *testing.T) {
	now := time.Date(2026, 6, 28, 12, 0, 0, 0, time.UTC)
	base := CompatibilityInput{
		Mobile:      testMobileHeaders("2.7.1", "2.7.0", "1.14.2", "production"),
		Policy:      testCompatibilityPolicy(now),
		Route:       &RouteContext{Pattern: "/v1/customer/orders", Method: http.MethodGet, Status: RouteStatusActive},
		Environment: EnvironmentProduction,
		Registered:  true,
		Now:         now,
	}

	t.Run("route api-client minimum beats native checks", func(t *testing.T) {
		input := base
		input.RouteMinimums = RouteCompatibilityMinimums{
			MinSupportedAPIClientVersion: mustParseSemVerValue("1.20.0"),
		}

		decision, err := EvaluateCompatibility(input)
		if err != nil {
			t.Fatalf("EvaluateCompatibility returned error: %v", err)
		}
		if decision.Decision != DecisionUnsupportedAPIClient {
			t.Fatalf("decision = %s, want %s", decision.Decision, DecisionUnsupportedAPIClient)
		}
	})

	t.Run("route runtime minimum beats api-client and native checks", func(t *testing.T) {
		input := base
		input.RouteMinimums = RouteCompatibilityMinimums{
			MinSupportedRuntimeVersion:   mustParseSemVerValue("2.8.0"),
			MinSupportedAPIClientVersion: mustParseSemVerValue("1.20.0"),
		}

		decision, err := EvaluateCompatibility(input)
		if err != nil {
			t.Fatalf("EvaluateCompatibility returned error: %v", err)
		}
		if decision.Decision != DecisionRuntimeBlocked {
			t.Fatalf("decision = %s, want %s", decision.Decision, DecisionRuntimeBlocked)
		}
	})

	t.Run("version-policy skips route-specific minimums", func(t *testing.T) {
		input := base
		input.Route = &RouteContext{Pattern: "/v1/_meta/version-policy", Method: http.MethodGet, Status: RouteStatusActive}
		input.RouteMinimums = RouteCompatibilityMinimums{
			MinSupportedRuntimeVersion:   mustParseSemVerValue("2.8.0"),
			MinSupportedAPIClientVersion: mustParseSemVerValue("1.20.0"),
		}

		decision, err := EvaluateCompatibility(input)
		if err != nil {
			t.Fatalf("EvaluateCompatibility returned error: %v", err)
		}
		if decision.Decision != DecisionAllow {
			t.Fatalf("decision = %s, want %s", decision.Decision, DecisionAllow)
		}
	})
}

func TestRouteCompatibilityMinimumsFromMobileImpactMatrix(t *testing.T) {
	for _, tc := range []struct {
		name       string
		body       string
		wantRun    string
		wantClient string
	}{
		{
			name:    "affected surfaces envelope",
			body:    `{"affected_surfaces":[{"app":"customer","platform":"android","min_compatible_runtime_version":"2.8.0","min_compatible_api_client_version":"1.20.0"}]}`,
			wantRun: "2.8.0", wantClient: "1.20.0",
		},
		{
			name:    "nested app platform matrix",
			body:    `{"customer":{"android":{"min_supported_runtime_version":"2.9.0","min_supported_api_client_version":"1.21.0"}}}`,
			wantRun: "2.9.0", wantClient: "1.21.0",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			minimums, err := RouteCompatibilityMinimumsFromMobileImpactMatrix([]byte(tc.body), MobileAppCustomer, MobilePlatformAndroid)
			if err != nil {
				t.Fatalf("RouteCompatibilityMinimumsFromMobileImpactMatrix returned error: %v", err)
			}
			if minimums.MinSupportedRuntimeVersion.String() != tc.wantRun || minimums.MinSupportedAPIClientVersion.String() != tc.wantClient {
				t.Fatalf("minimums = %#v, want runtime %s client %s", minimums, tc.wantRun, tc.wantClient)
			}
		})
	}
}

func TestCompatibilityStateTreatsProductionRolloutAsRegisteredProductionRelease(t *testing.T) {
	statuses := compatibleReleaseStatuses(EnvironmentProduction, MobileChannelProduction)
	if !containsString(statuses, "production_rollout") {
		t.Fatalf("production release statuses = %#v, want production_rollout while approved rollout traffic is active", statuses)
	}
	if !containsString(statuses, "production_active") {
		t.Fatalf("production release statuses = %#v, want production_active", statuses)
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func testMobileHeaders(native, runtime, client, channel string) MobileHeaders {
	return MobileHeaders{
		App:              MobileAppCustomer,
		Platform:         MobilePlatformAndroid,
		NativeVersion:    mustParseSemVerValue(native),
		BuildNumber:      "207010",
		RuntimeVersion:   mustParseSemVerValue(runtime),
		UpdateChannel:    channel,
		APIClientVersion: mustParseSemVerValue(client),
	}
}

func testCompatibilityPolicy(now time.Time) *CompatibilityPolicy {
	return &CompatibilityPolicy{
		PolicyID:                     "policy-1",
		MinSupportedNativeVersion:    mustParseSemVerValue("2.4.0"),
		RecommendedNativeVersion:     mustParseSemVerValue("2.7.1"),
		MinSupportedRuntimeVersion:   mustParseSemVerValue("2.4.0"),
		MinSupportedAPIClientVersion: mustParseSemVerValue("1.10.0"),
		GraceStartedAt:               now.AddDate(0, 0, -60),
		GracePeriodDays:              30,
		DecisionMode:                 DecisionModeEnforce,
		StoreURL:                     "https://play.google.com/store/apps/details?id=in.zapna.customer",
		ReleaseNotesURL:              "https://docs.zapna.invalid/apps/customer/releases/2.7.1",
	}
}

func mustParseSemVerValue(input string) SemVer {
	version, err := ParseSemVer(input)
	if err != nil {
		panic(err)
	}
	return version
}
